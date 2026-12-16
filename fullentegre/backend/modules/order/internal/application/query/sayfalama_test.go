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

func newListHandler(repo *mockRepo) *ListPackagesHandler {
	return NewListPackagesHandler(repo,
		map[domain.Marketplace]application.CapabilityRegistry{})
}

// TOPLAM SAYI SAYFA BOYUNDAN BAĞIMSIZ olmalı. Şerit "1-50 / 243" yazacak;
// 243'ü dönen satır sayısından hesaplamak mümkün değil.
func TestTotalCountIgnoresPageSize(t *testing.T) {
	repo := &mockRepo{total: 243}
	h := newListHandler(repo)

	for _, size := range []int{20, 50, 100} {
		res, err := h.Handle(context.Background(), &ListPackagesRequest{
			SellerID: "satici-1", Limit: size,
		})
		if err != nil {
			t.Fatalf("limit=%d sorgusu hata verdi: %v", size, err)
		}
		if res.Total != 243 {
			t.Errorf("limit=%d iken toplam 243 kalmalı, %d geldi", size, res.Total)
		}
		if res.Limit != size {
			t.Errorf("uygulanan limit %d olmalı, %d döndü", size, res.Limit)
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
func TestAppliesDefaultPageSize(t *testing.T) {
	repo := &mockRepo{}
	h := newListHandler(repo)

	res, err := h.Handle(context.Background(), &ListPackagesRequest{SellerID: "satici-1"})
	if err != nil {
		t.Fatalf("sorgu hatası: %v", err)
	}
	if res.Limit != DefaultPageSize {
		t.Errorf("öntanımlı sayfa boyu %d olmalı, %d geldi",
			DefaultPageSize, res.Limit)
	}
	if repo.lastFilter.Limit != DefaultPageSize {
		t.Errorf("depo süzgecine öntanımlı geçmeli, %d geçti", repo.lastFilter.Limit)
	}
}

// Tavanı aşan limit tavana ÇEKİLİYOR, hata dönmüyor.
//
// Niçin hata değil: limit=999999 gönderen istemciyi kırmanın faydası yok;
// önemli olan sunucunun sınırsız sorgu çalıştırmaması.
func TestClampsPageSizeToMax(t *testing.T) {
	repo := &mockRepo{}
	h := newListHandler(repo)

	res, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 999999,
	})
	if err != nil {
		t.Fatalf("tavanı aşan limit hata dönmemeli: %v", err)
	}
	if res.Limit != MaxPageSize {
		t.Errorf("limit tavana çekilmeli (%d), %d geldi", MaxPageSize, res.Limit)
	}
	if repo.lastFilter.Limit != MaxPageSize {
		t.Errorf("depoya tavan geçmeli, %d geçti", repo.lastFilter.Limit)
	}
}

// Negatif offset sıfıra çekiliyor: SQL'e negatif OFFSET gitmiyor.
func TestClampsNegativeOffsetToZero(t *testing.T) {
	repo := &mockRepo{}
	h := newListHandler(repo)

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
func TestRejectsPagedQueryWithoutSeller(t *testing.T) {
	repo := &mockRepo{}
	h := newListHandler(repo)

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
func TestCountsIgnorePaging(t *testing.T) {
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
	h := newListHandler(repo)

	first, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 20, Offset: 0,
	})
	if err != nil {
		t.Fatalf("ilk sayfa hatası: %v", err)
	}
	third, err := h.Handle(context.Background(), &ListPackagesRequest{
		SellerID: "satici-1", Limit: 20, Offset: 40,
	})
	if err != nil {
		t.Fatalf("üçüncü sayfa hatası: %v", err)
	}

	if len(first.StatusCounts) != len(third.StatusCounts) {
		t.Fatalf("sekme sayacı adedi değişti: %d -> %d",
			len(first.StatusCounts), len(third.StatusCounts))
	}
	for i := range first.StatusCounts {
		if first.StatusCounts[i] != third.StatusCounts[i] {
			t.Errorf("sekme sayacı sayfaya göre değişti: %+v -> %+v",
				first.StatusCounts[i], third.StatusCounts[i])
		}
	}
	for i := range first.MarketplaceCounts {
		if first.MarketplaceCounts[i] != third.MarketplaceCounts[i] {
			t.Errorf("pazaryeri sayacı sayfaya göre değişti: %+v -> %+v",
				first.MarketplaceCounts[i], third.MarketplaceCounts[i])
		}
	}
	if first.Total != third.Total {
		t.Errorf("toplam sayı sayfaya göre değişti: %d -> %d", first.Total, third.Total)
	}
	if third.Offset != 40 {
		t.Errorf("uygulanan offset 40 olmalı, %d döndü", third.Offset)
	}
}
