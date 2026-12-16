// ROL:     DRIVEN ADAPTER
//          Listeleme depolarının paylaştığı yardımcılar: hata çevirisi,
//          NULL dönüşümü ve miktarın numeric ile alışverişi.
// KALIP:   Adapter (GoF, yapısal)

package postgres

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"fullentegre/modules/listing/internal/domain"
)

// isUniqueViolation, tekil indeks ihlalini yakalar.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// constraintName, ihlal edilen kısıtın adını döndürür. Hangi kuralın kestiğini
// ayırt etmek için gerekiyor: aynı tabloda birden fazla tekil indeks var.
func constraintName(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return ""
}

// isInvalidUUIDText, geçersiz UUID metnini yakalar.
//
// Böyle bir kimlikle kayıt zaten var olamaz, bu yüzden "bulunamadı"
// sayılıyor; aksi halde API 404 yerine 500 dönerdi. Kalıp partners
// modülünden geliyor.
func isInvalidUUIDText(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

// nullIfEmpty, boş dizeyi NULL'a çevirir.
func nullIfEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

// emptyIfNull, NULL'u boş dizeye çevirir.
func emptyIfNull(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// quantityText, Quantity'yi PostgreSQL numeric'inin beklediği metne çevirir.
//
// Miktar ondalık NOKTA ile gidiyor ve METİN olarak gidiyor: float64'e
// çevrilirse tam değer kaybolabiliyor, defterin tek işi ise toplamak.
func quantityText(q domain.Quantity) string { return q.String() }

// readQuantity, numeric'ten gelen metni Quantity'ye çevirir.
func readQuantity(s string) (domain.Quantity, error) {
	return domain.ParseQuantity(s)
}

// optionalQuantityText, boş bırakılabilen bir miktarı NULL'a çevirir.
func optionalQuantityText(q *domain.Quantity) *string {
	if q == nil {
		return nil
	}
	s := q.String()
	return &s
}

// readOptionalQuantity, NULL olabilen numeric'i okur.
func readOptionalQuantity(s *string) (*domain.Quantity, error) {
	if s == nil {
		return nil, nil
	}
	q, err := domain.ParseQuantity(*s)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

// moneyText, Money'yi numeric metnine çevirir.
func moneyText(m *domain.Money) *string {
	if m == nil {
		return nil
	}
	s := m.String()
	return &s
}

// readMoney, NULL olabilen fiyatı okur.
func readMoney(s *string) (*domain.Money, error) {
	if s == nil {
		return nil, nil
	}
	m, err := domain.ParseMoney(*s)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// nullIfZero, sıfır miktarı NULL'a çevirir.
//
// Ambalaj alanları için: sıfır "ambalaj yok" demek ve veritabanı kısıtı
// (ck_stock_movements_pack) üçünün birden NULL olmasını bekliyor. Sıfır
// yazılsaydı kısıt "adı yok ama sayısı var" diye reddederdi.
func nullIfZero(q domain.Quantity) *string {
	if q.IsZero() {
		return nil
	}
	s := q.String()
	return &s
}

// moneyArg, boş parayı veritabanı NULL'una çeviriyor.
func moneyArg(m *domain.Money) any {
	if m == nil {
		return nil
	}
	return m.String()
}

// readMoneyOrNil, NULL parayı "değer yok" sayar.
func readMoneyOrNil(s *string) (*domain.Money, error) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, nil
	}
	m, err := domain.ParseMoney(*s)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
