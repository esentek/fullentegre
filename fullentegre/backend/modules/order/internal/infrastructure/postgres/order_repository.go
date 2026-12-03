// ROL:     DRIVEN ADAPTER
//          application/port.go'daki OrderRepository'yi PostgreSQL ile
//          karşılar (ADR-0006, ADR-0016). Her modül kendi şemasında yaşar.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// OrderRepo, sipariş deposunun PostgreSQL uygulaması.
type OrderRepo struct {
	pool *pgxpool.Pool
}

func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo { return &OrderRepo{pool: pool} }

// Upsert, siparişi paketleri ve kalemleriyle tek işlemde yazar.
//
// Senkron turu aynı siparişi tekrar tekrar getiriyor; bu yüzden yazma
// idempotent olmak zorunda (ADR-0019: tekrar işlemek zararsız).
//
// İKİ YAZMA YOLU VAR ve ayrımı paketin MarketplaceView'i söylüyor:
//
//	çekme turu        pazaryeri paketi sıfırdan kurdu, bizim defterimizi
//	                  bilmiyor -> lokal durum ve dolu alanlar korunuyor
//	kullanıcı komutu  paket veritabanından okundu, üzerine komut işlendi
//	                  -> aggregate ne diyorsa o yazılıyor
func (r *OrderRepo) Upsert(ctx context.Context, o *domain.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("işlem açılamadı: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no,
			 customer_full_name, customer_city, customer_district,
			 customer_address, ordered_at,
			 fulfillment_model, country_code)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (seller_id, marketplace, marketplace_order_no)
		    WHERE marketplace IS NOT NULL
		DO UPDATE SET
			customer_full_name = EXCLUDED.customer_full_name,
			customer_city      = EXCLUDED.customer_city,
			customer_district  = EXCLUDED.customer_district,
			customer_address   = EXCLUDED.customer_address,
			fulfillment_model  = EXCLUDED.fulfillment_model,
			-- SİPARİŞ TARİHİ yalnız YER TUTUCU ise düzeltiliyor. Durum
			-- ucundan doğan sipariş "şimdi" tarihiyle kurulmuştu; çekme
			-- turu gerçek tarihi getirdiğinde yerine yazılıyor. Zaten
			-- güvenilir olan tarih ezilmiyor.
			ordered_at = CASE WHEN orders.orders.ordered_at_known
			                  THEN orders.orders.ordered_at
			                  ELSE EXCLUDED.ordered_at END,
			ordered_at_known = true,
			-- Ülke kodu YALNIZ dolu gelirse yazılıyor. İki çağrıdan biri
			-- alanı taşımıyorsa yazılı kod silinmesin.
			country_code       = COALESCE(NULLIF(EXCLUDED.country_code, ''),
			                              orders.orders.country_code),
			updated_at         = now()`,
		string(o.ID()), o.SellerID(), string(o.Channel()),
		nullIfEmpty(string(o.Marketplace())), nullIfEmpty(o.MarketplaceOrderNo()),
		o.Customer().FullName, o.Customer().City, o.Customer().District,
		o.Customer().Address, o.OrderedAt().UTC(),
		string(o.FulfillmentModel()), o.CountryCode())
	if err != nil {
		return fmt.Errorf("sipariş yazılamadı: %w", err)
	}

	// Çakışmada kendi kimliğimiz yazılmamış olabilir; gerçek kimliği okuyoruz.
	orderID, err := r.resolveOrderID(ctx, tx, o)
	if err != nil {
		return err
	}

	for _, p := range o.Packages() {
		if err := upsertPackage(ctx, tx, orderID, p); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("işlem kapatılamadı: %w", err)
	}
	return nil
}

// resolveOrderID, çakışma sonrası veritabanındaki gerçek sipariş kimliğini
// bulur. Aynı sipariş ikinci kez çekildiğinde yeni bir kimlik üretiyoruz ama
// kayıt eskisi; paketler eskisine bağlanmak zorunda.
func (r *OrderRepo) resolveOrderID(ctx context.Context, tx pgx.Tx, o *domain.Order) (domain.OrderID, error) {
	if !o.Channel().Fetched() {
		return o.ID(), nil
	}
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id FROM orders.orders
		 WHERE seller_id = $1 AND marketplace = $2 AND marketplace_order_no = $3`,
		o.SellerID(), string(o.Marketplace()), o.MarketplaceOrderNo()).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("sipariş kimliği çözülemedi: %w", err)
	}
	return domain.OrderID(id), nil
}

// storedPackage, paketin veritabanındaki YAZMADAN ÖNCEKİ hâli.
//
// Senkron turu paketi sıfırdan kurduğu için bizim defterimizdeki değerleri
// bilmiyor. Yazmadan önce okunan bu satır, neyin korunacağına karar vermek
// için gerekiyor.
type storedPackage struct {
	id            string
	channelStatus string
	localStatus   domain.LocalStatus
	packageNo     string
	cargoCode     string
	carrier       string
	trackingNo    string
	deadline      time.Time
}

func upsertPackage(ctx context.Context, tx pgx.Tx, orderID domain.OrderID, p *domain.Package) error {
	cur, found, err := findPackage(ctx, tx, orderID, p)
	if err != nil {
		return err
	}

	// Yazılacak değerler. Varsayılan aggregate'in dediği: kullanıcı komutuyla
	// (hazırla / boz) gelen pakette aggregate TAM YETKİLİ — bozma kargo
	// kodunu siliyorsa silinmeli.
	next := storedPackage{
		packageNo:     p.MarketplacePackageID(),
		cargoCode:     p.CargoCode(),
		carrier:       p.CargoCarrier(),
		trackingNo:    p.TrackingNo(),
		localStatus:   p.LocalStatus(),
		channelStatus: p.ChannelStatus(),
		deadline:      p.DispatchDeadline(),
	}

	if found {
		if view := p.MarketplaceView(); view.Known {
			// SENKRON TURU. Turun bilmediği hiçbir şey silinmiyor:
			//
			//   lokal durum   kullanıcının hazırlık kaydı. Son durumu domain
			//                 hesaplıyor — pazaryeri paketlemeyi geri
			//                 aldığını söylemedikçe kayıt duruyor. Burası
			//                 düzeltilmeden önce her tur "gönderime hazır"ı
			//                 "yeni"ye çeviriyordu.
			//   dolu alanlar  paket numarası, kargo kodu, taşıyıcı, termin.
			//                 Tur bunları boş getirebiliyor; boş değer var
			//                 olanı ezmiyor.
			next.localStatus = domain.NextLocalStatus(cur.localStatus, view)

			// GEÇ GELEN RAPOR YOK SAYILIYOR. Hazırladığımız bir paket için
			// pazaryeri hâlâ "henüz paketlenmedi" diyor ama paketlemeyi
			// geri aldığını da söylemiyorsa, bu yalnız kendi uçlarının
			// gecikmesidir. Ham durumu yazarsak panelde "bizde gönderime
			// hazır, pazaryerinde paketlenecek" gibi imkânsız bir çift
			// kalıyor.
			if cur.localStatus == domain.StatusReadyToShip &&
				view.Target == domain.StatusNew && !view.Unpacked() {
				next.channelStatus = cur.channelStatus
			}

			if view.Unpacked() {
				// Pazaryeri paketi bozdu: pazaryerindeki paket artık yok,
				// numarası ve kargo kodu geçersiz. Korunurlarsa bir sonraki
				// hazırlık isteği "zaten paketlenmiş" sanıp pazaryerine hiç
				// gitmiyor ve paket orada hazırlanmamış kalıyor.
				next.packageNo, next.cargoCode, next.trackingNo = "", "", ""
			} else {
				next.packageNo = ilkDolu(next.packageNo, cur.packageNo)
				next.cargoCode = ilkDolu(next.cargoCode, cur.cargoCode)
				next.trackingNo = ilkDolu(next.trackingNo, cur.trackingNo)
			}
			next.carrier = ilkDolu(next.carrier, cur.carrier)
			if next.deadline.IsZero() {
				next.deadline = cur.deadline
			}
		}

		_, err = tx.Exec(ctx, `
			UPDATE orders.packages SET
				marketplace_package_id = $2,
				cargo_code        = $3,
				cargo_carrier     = $4,
				tracking_no       = $5,
				local_status      = $6,
				channel_status    = $7,
				dispatch_deadline = $8,
				updated_at        = now()
			 WHERE id = $1`,
			cur.id,
			nullIfEmpty(next.packageNo), nullIfEmpty(next.cargoCode),
			next.carrier, next.trackingNo,
			string(next.localStatus), next.channelStatus,
			nullIfZero(next.deadline))
		if err != nil {
			return fmt.Errorf("paket güncellenemedi: %w", err)
		}
	} else {
		cur.id = string(p.ID())
		_, err = tx.Exec(ctx, `
			INSERT INTO orders.packages
				(id, order_id, marketplace_package_id, cargo_code, cargo_carrier,
				 tracking_no, local_status, channel_status, dispatch_deadline)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			cur.id, string(orderID),
			nullIfEmpty(next.packageNo), nullIfEmpty(next.cargoCode),
			next.carrier, next.trackingNo,
			string(next.localStatus), next.channelStatus,
			nullIfZero(next.deadline))
		if err != nil {
			if isUniqueViolation(err) {
				return apperr.Conflict("package.duplicate", "bu paket zaten kayıtlı")
			}
			return fmt.Errorf("paket yazılamadı: %w", err)
		}
	}

	// Kalemler her turda yeniden yazılıyor: pazaryeri kalem iptal edebiliyor
	// ve adet değişebiliyor. Kalemin kendi kimliği bizim için anlamlı değil.
	if _, err := tx.Exec(ctx,
		`DELETE FROM orders.order_lines WHERE package_id = $1`, cur.id); err != nil {
		return fmt.Errorf("eski kalemler silinemedi: %w", err)
	}
	for _, l := range p.Lines() {
		_, err := tx.Exec(ctx, `
			INSERT INTO orders.order_lines
				(id, package_id, marketplace_line_id, product_name, barcode,
				 sku, quantity, unit_price, currency, image_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			uuid.NewString(), cur.id, l.MarketplaceLineID(), l.ProductName(),
			l.Barcode(), l.SKU(), l.Quantity(), l.UnitPrice(), l.Currency(), l.ImageURL())
		if err != nil {
			return fmt.Errorf("kalem yazılamadı: %w", err)
		}
	}
	return nil
}

// ilkDolu, boş olmayan ilk değeri verir. Senkron turunun boş getirdiği alan
// veritabanındakini ezmesin diye.
func ilkDolu(yeni, eski string) string {
	if yeni != "" {
		return yeni
	}
	return eski
}

// paketSutunlari, storedPackage'ı dolduran SELECT listesi. Üç aramanın da
// aynı kolonları okuması için tek yerde.
const paketSutunlari = `
	p.id,
	COALESCE(p.marketplace_package_id, ''),
	COALESCE(p.cargo_code, ''),
	p.cargo_carrier, p.tracking_no, p.local_status, p.channel_status,
	p.dispatch_deadline`

func scanPackage(row pgx.Row) (storedPackage, error) {
	var s storedPackage
	var dl *time.Time
	err := row.Scan(&s.id, &s.packageNo, &s.cargoCode,
		&s.carrier, &s.trackingNo, &s.localStatus, &s.channelStatus, &dl)
	s.deadline = zeroIfNull(dl)
	return s, err
}

// findPackage, paketin veritabanındaki karşılığını ÜÇ adımda arar:
//
//	1  pazaryeri paket numarasıyla
//	2  kalemlerin pazaryeri satır kimliğiyle
//	3  siparişin HENÜZ NUMARASIZ paketiyle
//
// İkinci adım Hepsiburada'nın hazırlık anı için: biz paketleme isteği
// atınca paket numarası bizim kaydımıza hemen yazılıyor, ama pazaryerinin
// kalem ucu aynı kalemleri bir süre daha "paketlenmemiş" diye listeliyor.
// O numarasız kopya 1. ve 3. adıma takılmaz; satır ikiye bölünür ve aynı
// paket panelde iki kere görünürdü. Satır kimliği iki uçta da aynı olduğu
// için eşleşme oradan kuruluyor.
func findPackage(ctx context.Context, tx pgx.Tx, orderID domain.OrderID, p *domain.Package) (storedPackage, bool, error) {
	ara := func(sql string, args ...any) (storedPackage, bool, error) {
		s, err := scanPackage(tx.QueryRow(ctx, sql, args...))
		switch {
		case err == nil:
			return s, true, nil
		case errors.Is(err, pgx.ErrNoRows):
			return storedPackage{}, false, nil
		default:
			return storedPackage{}, false, fmt.Errorf("paket aranamadı: %w", err)
		}
	}

	// 1 · Pazaryeri paket numarasıyla.
	if mp := p.MarketplacePackageID(); mp != "" {
		s, ok, err := ara(`SELECT `+paketSutunlari+`
			  FROM orders.packages p
			 WHERE p.order_id = $1 AND p.marketplace_package_id = $2`,
			string(orderID), mp)
		if err != nil || ok {
			return s, ok, err
		}
	}

	// 2 · Kalemlerin satır kimliğiyle. YALNIZ numarasız gelen paket için:
	// numarası olan paket "ben başka bir paketim" diyor demektir, onu
	// kalemlerine bakıp başka bir kayda yapıştırmak bölünmüş siparişin iki
	// parçasını birleştirir.
	if p.MarketplacePackageID() == "" {
		var satirKimlikleri []string
		for _, l := range p.Lines() {
			if l.MarketplaceLineID() != "" {
				satirKimlikleri = append(satirKimlikleri, l.MarketplaceLineID())
			}
		}
		if len(satirKimlikleri) > 0 {
			s, ok, err := ara(`SELECT `+paketSutunlari+`
				  FROM orders.packages p
				 WHERE p.order_id = $1
				   AND EXISTS (SELECT 1 FROM orders.order_lines l
				                WHERE l.package_id = p.id
				                  AND l.marketplace_line_id = ANY($2))
				 LIMIT 1`, string(orderID), satirKimlikleri)
			if err != nil || ok {
				return s, ok, err
			}
		}
	}

	// 3 · Siparişin henüz numarasız paketi. Hepsiburada'da numara paketleme
	// sonrası doğuyor; numara geldiğinde aynı kayda yazılmalı.
	return ara(`SELECT `+paketSutunlari+`
		  FROM orders.packages p
		 WHERE p.order_id = $1 AND p.marketplace_package_id IS NULL
		 LIMIT 1`, string(orderID))
}
func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func emptyIfNull(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nullIfZero(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func zeroIfNull(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// isInvalidUUID, geçersiz kimlik metnini yakalar. Böyle bir kimlikle kayıt
// zaten bulunamaz; 500 yerine 404 dönmesi gerekiyor.
func isInvalidUUID(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

// requireSeller, kayıt sahipliğini zorlar (ADR-0036). Satıcı kimliği olmadan
// sorgu çalıştırılmaz.
func requireSeller(sellerID string) error {
	if sellerID == "" {
		return apperr.Invalid("order.seller_required",
			"sorgu satıcı kimliği olmadan çalıştırılamaz")
	}
	return nil
}

var _ application.OrderRepository = (*OrderRepo)(nil)

// nullIfZeroTime, sıfır zamanı SQL NULL'una çevirir.
//
// Niçin gerekli: sıfır time.Time veritabanına "0001-01-01" diye gider ve
// geçerli bir tarihmiş gibi durur. NULL ise "değer yok" demek ve
// COALESCE ile var olanı korumayı mümkün kılıyor.
func nullIfZeroTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}
