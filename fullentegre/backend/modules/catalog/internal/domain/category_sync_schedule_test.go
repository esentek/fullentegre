// ROL:     -
//          Çekim takvimi kuralının testleri (ADR-0047 §7).
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/domain"
)

// gece ve gunduz, testlerde okunur zaman üretir.
func gece() time.Time {
	return time.Date(2026, 12, 14, 3, 0, 0, 0, time.Local)
}

func gunduz() time.Time {
	return time.Date(2026, 12, 14, 14, 0, 0, 0, time.Local)
}

// HİÇ DENENMEMİŞ PAZARYERİ HEMEN ÇEKİLİYOR, gece kuralı dahil.
//
// İlk kurulumda ağaçların geceyi beklemesi, kullanıcının eşleştirmeye hiç
// başlayamaması olurdu.
func TestFirstSyncRunsImmediately(t *testing.T) {
	t.Parallel()

	for _, mp := range domain.AllCategoryMarketplaces {
		if !domain.IsCategorySyncDue(mp, time.Time{}, gunduz()) {
			t.Fatalf("%s ilk çekimde beklemeye alındı", mp)
		}
	}
}

// DÖRT PAZARYERİ DE GÜNLÜK AMA GECE (ADR-0047 §7).
//
// n11 DA LİSTEDE: eskiden haftada bir çekiliyordu çünkü ağacı kategori
// kategori geziliyordu. Ağacın tamamını tek istekte veren uç bulununca o
// gerekçe düştü.
//
// Bu testin kırılması, ağacın kullanıcı ekrandayken yeniden yazılması
// demek: çekim ağacı baştan kuruyor, gündüz koşarsa gezinilen liste
// altından değişiyor.
func TestAllMarketplacesAreDailyAndNightOnly(t *testing.T) {
	t.Parallel()

	ikiGunOnce := gunduz().Add(-2 * 24 * time.Hour)
	for _, mp := range domain.AllCategoryMarketplaces {
		if domain.IsCategorySyncDue(mp, ikiGunOnce, gunduz()) {
			t.Fatalf("%s gündüz çekildi", mp)
		}
		if !domain.IsCategorySyncDue(mp, ikiGunOnce, gece()) {
			t.Fatalf("%s gece de çekilmedi", mp)
		}
		// GÜNÜ DOLMADAN ÇEKİLMİYOR, gece olsa bile.
		birSaatOnce := gece().Add(-time.Hour)
		if domain.IsCategorySyncDue(mp, birSaatOnce, gece()) {
			t.Fatalf("%s günü dolmadan yeniden çekildi", mp)
		}
		if domain.CategorySyncWindowFor(mp).Interval !=
			domain.DailyCategoryInterval {
			t.Fatalf("%s günlük sayılmadı: %v", mp,
				domain.CategorySyncWindowFor(mp).Interval)
		}
	}
}

// n11 DA ERTESİ GECE YENİDEN ÇEKİLİYOR.
//
// Haftalık aralık kalsaydı n11 ağacı altı gün boyunca bayat kalır, o
// sürede silinen hedef kategoriler kırık görünmezdi.
func TestN11IsFetchedEveryNight(t *testing.T) {
	t.Parallel()

	ucGunOnce := gece().Add(-3 * 24 * time.Hour)
	if !domain.IsCategorySyncDue(domain.MarketplaceN11, ucGunOnce, gece()) {
		t.Fatalf("n11 üç gün sonra bile çekilmedi")
	}

	birGunOnce := gece().Add(-25 * time.Hour)
	if !domain.IsCategorySyncDue(domain.MarketplaceN11, birGunOnce, gece()) {
		t.Fatalf("n11 günü dolduğu hâlde çekilmedi")
	}
	if domain.IsCategorySyncDue(domain.MarketplaceN11, birGunOnce, gunduz()) {
		t.Fatalf("n11 gündüz çekildi")
	}
}

// GECE PENCERESİ 02:00–06:00.
func TestNightWindowBounds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		hour int
		want bool
	}{
		{1, false}, {2, true}, {5, true}, {6, false}, {23, false},
	}
	for _, c := range cases {
		at := time.Date(2026, 12, 14, c.hour, 30, 0, 0, time.Local)
		if got := domain.IsNightWindow(at); got != c.want {
			t.Fatalf("saat %d: %v bekleniyordu, %v geldi", c.hour, c.want, got)
		}
	}
}

// TAKVİMİ TANIMSIZ PAZARYERİ GÜNLÜK VE GECE SAYILIYOR.
//
// Varsayılanın gündüz olması, takvime eklenmesi unutulan bir
// pazaryerinin kullanıcı ekrandayken ağacı yeniden yazması demek olurdu.
// Unutulan şeyin güvenli tarafta kalması gerekiyor.
func TestUnknownMarketplaceDefaultsToDailyNight(t *testing.T) {
	t.Parallel()

	w := domain.CategorySyncWindowFor("ciceksepeti")
	if w.Interval != domain.DailyCategoryInterval {
		t.Fatalf("tanımsız pazaryeri günlük sayılmadı: %v", w.Interval)
	}
	if !w.NightOnly {
		t.Fatalf("tanımsız pazaryeri gündüz de çekilebiliyor")
	}
}
