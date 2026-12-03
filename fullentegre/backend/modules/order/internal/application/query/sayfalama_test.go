// ROL:     INBOUND PORT
//          Liste sorgusunun SAYFALAMA davranışının testleri.
//
//          Sayfalamanın iki sessiz hatası var: toplam sayının sayfaya göre
//          hesaplanması (şerit yanlış sayfa sayısı gösteriyor) ve sekme
//          sayaçlarının sayfaya göre hesaplanması (sekmede 243 varken 50
//          yazıyor). İkisi de panelde yanlış sayı demek.
// KALIP:   -

package query

import (
	"context"
	"testing"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
)

func listeKur(repo *mockRepo) *ListPackagesHandler {
	return NewListPackagesHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{})
}

// TOPLAM SAYI SAYFA BOYUNDAN BAĞIMSIZ olmalı. Şerit "1-50 / 243" yazacak;
// 243'ü dönen satır sayısından hesaplamak mümkün değil.
func TestToplamSayiSayfaBoyundanBagimsiz(t *testing.T) {
	repo := &mockRepo{total: 243}
	h := listeKur(repo)

	for _, boy := range []int{20, 50, 100} {
		res, err := h.Handle(context.Background(), &ListPackagesRequest{
			SellerID: "satici-1", Limit: boy,
		})
		if err != nil {
			t.Fatalf("limit=%d sorgusu hata verdi: %v", boy, err)
		}
		if res.Total != 243 {
			t.Errorf("limit=%d iken toplam 243 kalmalı, %d geldi", boy, res.Total)
		}
		if res.Limit != boy {
			t.Errorf("uygulanan limit %d olmalı, %d döndü", boy, res.Limit)
		}
	}

	// Toplam sayı sorgusuna sayfa boyu GEÇMEMELİ — geçerse sorgu kendi
	// sonucunu kırpar ve toplam her zaman sayfa boyu kadar çıkar.
	for i, f := range repo.countFilters {
		if f.Offset != 0 && f.Limit == 0 {
			t.Errorf("%d. sayım süzgecinde offset var ama limit yok: %+v", i+1, f)
		}
	}
}

// Sayfa boyu verilmezse öntanımlı uygulanıyor: sınırsız sorgu yok.
func TestSayfaBoyuVarsayilani(t *testing.T) {
	repo := &mockRepo{}
	h := listeKur(repo)

	res, err := h.Handle(context.Background(), &ListPackagesRequest{SellerID: "satici-1"})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if res.Limit != VarsayilanSayfaBoyu {
		t.Errorf("öntanımlı sayfa boyu %d olmalı, %d geldi",
			VarsayilanSayfaBoyu, res.Limit)
	}
	if repo.lastFilter.Limit != VarsayilanSayfaBoyu {
		t.Errorf("depo süzgecine öntanımlı geçmeli, %d geçti", repo.lastFilter.Limit)
	}
}

// Tavanı aşan limit tavana ÇEKİLİYOR, hata dönmüyor.
//
// Niçin hata değil: limit=999999 gönderen istemciyi kırmanın faydası yok;
// önemli olan sunucunun sınırsız sorgu çalıştırmaması.
func TestSayfaBoyuTavanaCekiliyor(t *testing.T) {
	repo := &mockRepo{}
	h := listeKur(repo)

	res, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 999999,
	})
	if err != nil {
		t.Fatalf("tavanı aşan limit hata dönmemeli: %v", err)
	}
	if res.Limit != EnFazlaSayfaBoyu {
		t.Errorf("limit tavana çekilmeli (%d), %d geldi", EnFazlaSayfaBoyu, res.Limit)
	}
	if repo.lastFilter.Limit != EnFazlaSayfaBoyu {
		t.Errorf("depoya tavan geçmeli, %d geçti", repo.lastFilter.Limit)
	}
}

// Negatif offset sıfıra çekiliyor: SQL'e negatif OFFSET gitmiyor.
func TestNegatifOffsetSifirlaniyor(t *testing.T) {
	repo := &mockRepo{}
	h := listeKur(repo)

	if _, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Offset: -5,
	}); err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if repo.lastFilter.Offset != 0 {
		t.Errorf("negatif offset sıfırlanmalı, %d geçti", repo.lastFilter.Offset)
	}
}

// SATICI KİMLİĞİ OLMADAN SAYFA SORGUSU REDDEDİLİYOR (ADR-0036).
//
// Sayfa sayısı da bir bilgi: "kaç siparişim var" sorusunun cevabı sahipsiz
// sorulamaz.
func TestSayfaSorgusuSaticisizReddediliyor(t *testing.T) {
	repo := &mockRepo{}
	h := listeKur(repo)

	if _, err := h.Handle(context.Background(), &ListPackagesRequest{
		Limit: 50, Offset: 100,
	}); err == nil {
		t.Fatal("satıcı kimliği olmadan sorgu reddedilmeliydi (ADR-0036)")
	}
}

// SEKME VE PAZARYERİ SAYAÇLARI SAYFADAN ETKİLENMİYOR.
//
// Kullanıcı 3. sayfaya geçince sekmede yazan sayı değişmemeli: o sayı "bu
// sekmede toplam kaç iş var" diyor, "bu sayfada kaç satır var" demiyor.
func TestSayaclarSayfadanEtkilenmiyor(t *testing.T) {
	repo := &mockRepo{
		total: 243,
		statusCounts: []application.StatusCount{
			{Status: domain.StatusNew, Count: 180},
			{Status: domain.StatusInTransit, Count: 63},
		},
		mpCounts: []application.MarketplaceCount{
			{Marketplace: domain.Trendyol, Count: 150},
			{Marketplace: domain.Hepsiburada, Count: 93},
		},
	}
	h := listeKur(repo)

	ilk, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 20, Offset: 0,
	})
	if err != nil {
		t.Fatalf("ilk sayfa hatası: %v", err)
	}
	ucuncu, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 20, Offset: 40,
	})
	if err != nil {
		t.Fatalf("üçüncü sayfa hatası: %v", err)
	}

	if len(ilk.StatusCounts) != len(ucuncu.StatusCounts) {
		t.Fatalf("sekme sayacı adedi değişti: %d -> %d",
			len(ilk.StatusCounts), len(ucuncu.StatusCounts))
	}
	for i := range ilk.StatusCounts {
		if ilk.StatusCounts[i] != ucuncu.StatusCounts[i] {
			t.Errorf("sekme sayacı sayfaya göre değişti: %+v -> %+v",
				ilk.StatusCounts[i], ucuncu.StatusCounts[i])
		}
	}
	for i := range ilk.MarketplaceCounts {
		if ilk.MarketplaceCounts[i] != ucuncu.MarketplaceCounts[i] {
			t.Errorf("pazaryeri sayacı sayfaya göre değişti: %+v -> %+v",
				ilk.MarketplaceCounts[i], ucuncu.MarketplaceCounts[i])
		}
	}
	if ilk.Total != ucuncu.Total {
		t.Errorf("toplam sayı sayfaya göre değişti: %d -> %d", ilk.Total, ucuncu.Total)
	}
	if ucuncu.Offset != 40 {
		t.Errorf("uygulanan offset 40 olmalı, %d döndü", ucuncu.Offset)
	}
}
