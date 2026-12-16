// ROL:     DOMAIN
//          Kaybolan paket kuralının testleri.
// KALIP:   -

package domain

import (
	"testing"
	"time"
)

// İKİ TURDA GÖRÜNMEYEN PAKET ADAY OLUR AMA İPTAL OLMAZ.
//
// Pazaryerleri paketi geçici olarak bütün listelerden düşürebiliyor.
// Hemen iptal etmek, kullanıcının hazırladığı paketi panelde
// bulamamasına yol açar — kaybolan siparişten daha kötü bir hata.
func TestDoesNotCancelMissingPackageImmediately(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	firstMissing := now.Add(-30 * time.Second)

	if got := MissingStage(firstMissing, now); got != MissingCandidate {
		t.Errorf("süre dolmadan aday kalmalı, %v geldi", got)
	}
}

// Hiç kaybolmamış paket aday değil.
func TestSeenPackageIsNotMissingCandidate(t *testing.T) {
	now := time.Now().UTC()
	if got := MissingStage(time.Time{}, now); got != NotMissing {
		t.Errorf("hiç kaybolmamış paket aday olmamalı, %v geldi", got)
	}
}

// Bekleme süresi dolunca paket iptal sayılır.
func TestCancelsMissingPackageAfterGracePeriod(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	firstMissing := now.Add(-MissingGracePeriod - time.Second)

	if got := MissingStage(firstMissing, now); got != MissingConfirmed {
		t.Errorf("süre dolunca iptal sayılmalı, %v geldi", got)
	}
}

// Tam sınırda henüz dolmamış sayılır: eşitlik lehte yorumlanıyor.
func TestGracePeriodNotElapsedAtExactBoundary(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	firstMissing := now.Add(-MissingGracePeriod)

	if got := MissingStage(firstMissing, now); got != MissingConfirmed {
		t.Errorf("süre tam dolduğunda iptal sayılmalı, %v geldi", got)
	}
}

// YALNIZ AÇIK PAKETLER aday olur. Kapanmış paketin listelerde
// görünmemesi normaldir; kapalı uçlar her şeyi döndürmüyor.
func TestOnlyOpenPackagesCanBeMissing(t *testing.T) {
	for _, s := range []LocalStatus{
		StatusNew, StatusReadyToShip, StatusInTransit,
	} {
		if !s.CanBeMissing() {
			t.Errorf("%v açık durumda, kayıp tespitine girmeli", s)
		}
	}
	for _, s := range []LocalStatus{
		StatusDelivered, StatusCancelled, StatusReturned,
	} {
		if s.CanBeMissing() {
			t.Errorf("%v kapalı durumda, kayıp tespitine girmemeli", s)
		}
	}
}

// Zaman DIŞARIDAN veriliyor: domain saat okumuyor, karar test edilebilir.
func TestMissingDecisionTakesTimeFromCaller(t *testing.T) {
	firstMissing := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	early := firstMissing.Add(time.Second)
	late := firstMissing.Add(MissingGracePeriod + time.Minute)

	if MissingStage(firstMissing, early) == MissingStage(firstMissing, late) {
		t.Error("karar verilen zamana göre değişmeli")
	}
}

// --- İade cevap süresi ---

// SÜRE BİLDİRMEYEN PAZARYERİNDE SATIR "SÜRESİ GEÇMİŞ" OLMAZ.
//
// Hepsiburada, N11 ve Pazarama iade talebi için süre bildirmiyor. Alan
// boş diye satırı süresi geçmiş işaretlemek yanlış bilgi olurdu —
// kullanıcı olmayan bir aciliyete koşar.
func TestReturnWithoutDeadlineIsNotOverdue(t *testing.T) {
	l, _ := NewOrderLine("l1", "Ürün", "B1", "S1", 1, 100, "TRY", "")
	p, err := NewPackage("p1", "o1", StatusReturned, []OrderLine{l})
	if err != nil {
		t.Fatalf("paket kurulamadı: %v", err)
	}

	if !p.ClaimDeadline().IsZero() {
		t.Error("süre yazılmadıysa sıfır kalmalı")
	}
	if p.ClaimOverdue(time.Now().UTC().Add(100 * 24 * time.Hour)) {
		t.Error("süre bildirilmemişse satır asla süresi geçmiş sayılmamalı")
	}
}

// Süre dolunca satır süresi geçmiş sayılır.
func TestReturnIsOverdueAfterDeadline(t *testing.T) {
	l, _ := NewOrderLine("l1", "Ürün", "B1", "S1", 1, 100, "TRY", "")
	p, _ := NewPackage("p1", "o1", StatusReturned, []OrderLine{l})

	deadline := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	p.SetClaimDeadline(deadline)

	if p.ClaimOverdue(deadline.Add(-time.Minute)) {
		t.Error("süre dolmadan geçmiş sayılmamalı")
	}
	if !p.ClaimOverdue(deadline.Add(time.Minute)) {
		t.Error("süre dolunca geçmiş sayılmalı")
	}
}

// Boş süre var olanı SİLMİYOR: her durum bildirimi süre taşımıyor.
func TestEmptyDeadlineKeepsExistingOne(t *testing.T) {
	l, _ := NewOrderLine("l1", "Ürün", "B1", "S1", 1, 100, "TRY", "")
	p, _ := NewPackage("p1", "o1", StatusReturned, []OrderLine{l})

	deadline := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	p.SetClaimDeadline(deadline)
	p.SetClaimDeadline(time.Time{}) // süre taşımayan bildirim

	if !p.ClaimDeadline().Equal(deadline) {
		t.Error("boş süre yazılmış olanı silmemeli")
	}
}
