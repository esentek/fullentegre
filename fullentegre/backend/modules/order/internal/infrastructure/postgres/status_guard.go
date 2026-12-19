// ROL:     DRIVEN ADAPTER
//          application/port.go'daki OrderRepository'nin kullanıcı komutu
//          yazma yolunu (ClaimStatus, SavePackageIf) PostgreSQL ile
//          karşılar. Eşzamanlı iki komutun ve senkron turunun birbirini
//          ezmesini koşullu UPDATE ile engeller.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// ClaimStatus, paketin lokal durumunu from'dan to'ya TEK SORGUDA geçirir.
//
// Niçin tek koşullu UPDATE yetiyor: PostgreSQL aynı satırı güncelleyen
// ikinci sorguyu birincinin işlemi bitene kadar bekletiyor, sonra WHERE
// koşulunu satırın YENİ hâline göre yeniden sınıyor. Aynı anda gelen iki
// "hazırla" isteğinden yalnız biri "local_status = 'new'" koşulunu
// karşılıyor; ikincisi sıfır satır güncelliyor ve Conflict alıyor —
// pazaryerine hiç gitmiyor.
func (r *OrderRepo) ClaimStatus(ctx context.Context, sellerID string,
	id domain.PackageID, from, to domain.LocalStatus,
) error {
	if err := requireSeller(sellerID); err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE orders.packages p
		   SET local_status = $4, updated_at = now()
		  FROM orders.orders o
		 WHERE p.id = $1 AND o.id = p.order_id AND o.seller_id = $2
		   AND p.local_status = $3`,
		string(id), sellerID, string(from), string(to))
	if err != nil {
		if isInvalidUUID(err) {
			return apperr.NotFound("package.not_found", "paket bulunamadı")
		}
		return fmt.Errorf("paket durumu sahiplenilemedi: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	return r.missingOrChanged(ctx, sellerID, id)
}

// SavePackageIf, komutun sonucunu yalnız satır hâlâ expect'teyse yazar.
//
// Koşul tutmuyorsa arada senkron turu daha yeni bir durum yazmıştır; o
// korunuyor ve false dönüyor. Kalemler ve sipariş satırı ellenmiyor: komut
// onları değiştirmiyor, eski hâlleriyle yazmak senkronun getirdiğini
// ezebilirdi.
func (r *OrderRepo) SavePackageIf(ctx context.Context, sellerID string,
	p *domain.Package, expect application.PackageGuard,
) (bool, error) {
	if err := requireSeller(sellerID); err != nil {
		return false, err
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE orders.packages p
		   SET marketplace_package_id = $5,
		       cargo_code     = $6,
		       cargo_carrier  = $7,
		       tracking_no    = $8,
		       local_status   = $9,
		       channel_status = $10,
		       updated_at     = now()
		  FROM orders.orders o
		 WHERE p.id = $1 AND o.id = p.order_id AND o.seller_id = $2
		   AND p.local_status = $3 AND p.channel_status = $4`,
		string(p.ID()), sellerID,
		string(expect.LocalStatus), expect.ChannelStatus,
		nullIfEmpty(p.MarketplacePackageID()), nullIfEmpty(p.CargoCode()),
		p.CargoCarrier(), p.TrackingNo(),
		string(p.LocalStatus()), p.ChannelStatus())
	if err != nil {
		if isInvalidUUID(err) {
			return false, apperr.NotFound("package.not_found", "paket bulunamadı")
		}
		if isUniqueViolation(err) {
			return false, apperr.Conflict("package.duplicate", "bu paket zaten kayıtlı")
		}
		return false, fmt.Errorf("paket yazılamadı: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// missingOrChanged, koşullu yazma hiçbir satıra dokunmadığında sebebini
// ayırır: paket hiç yok (ya da başka satıcının) mu, yoksa durumu değişmiş mi.
func (r *OrderRepo) missingOrChanged(ctx context.Context, sellerID string, id domain.PackageID) error {
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT p.local_status
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		 WHERE p.id = $1 AND o.seller_id = $2`,
		string(id), sellerID).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return apperr.NotFound("package.not_found", "paket bulunamadı")
	case err != nil:
		return fmt.Errorf("paket aranamadı: %w", err)
	}
	return apperr.Conflict("package.status_changed",
		"paketin durumu bu sırada başka bir işlemle değişti; liste yenilenip tekrar denenmeli")
}
