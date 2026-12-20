// ROL:     INBOUND PORT
//          Canlı yenileme durumu sorgusunun sınaması: "güncelleniyor…"
//          göstergesi bellekteki kümeyi, "en son güncelleme" ise tur
//          kaydını yansıtıyor (hibrit tazeleme).
// KALIP:   -

package query

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/domain"
)

// sahteYenilemeDurumu, bellekteki "çekiliyor" kümesini taklit eder.
type sahteYenilemeDurumu struct{ suruyor bool }

func (s sahteYenilemeDurumu) Refreshing(_, _, _ string) bool {
	return s.suruyor
}

// sahteTurKaydi, son tur kaydını taklit eder.
type sahteTurKaydi struct{ run *domain.ChannelPullRun }

func (d *sahteTurKaydi) Save(context.Context, domain.ChannelPullRun) error {
	return nil
}

func (d *sahteTurKaydi) ForTarget(_ context.Context, _, _, _ string) (
	*domain.ChannelPullRun, error) {
	return d.run, nil
}

func durumIstegi() *StoreRefreshStatusRequest {
	return &StoreRefreshStatusRequest{
		SellerID: "firma-1", TargetPartnerID: "magaza-1",
		Channel: "trendyol",
	}
}

// ÇEKİM SÜRERKEN refreshing=true DÖNÜYOR.
//
// Masaüstü bu bayrağa bakıp "güncelleniyor…" yazıyor.
func TestDurumCekimSururkenTrue(t *testing.T) {
	h := NewStoreRefreshStatusHandler(
		sahteMagazaBaglantilari{firma: "firma-1"},
		&sahteTurKaydi{}, sahteYenilemeDurumu{suruyor: true})

	out, err := h.Handle(context.Background(), durumIstegi())
	if err != nil {
		t.Fatalf("durum sorgusu hatası: %v", err)
	}
	if !out.Refreshing {
		t.Error("çekim sürerken refreshing=false döndü")
	}
}

// ÇEKİM YOKKEN refreshing=false VE SON TUR ANI DÖNÜYOR.
func TestDurumCekimYokkenSonTur(t *testing.T) {
	an := time.Now().Add(-5 * time.Minute)
	h := NewStoreRefreshStatusHandler(
		sahteMagazaBaglantilari{firma: "firma-1"},
		&sahteTurKaydi{run: &domain.ChannelPullRun{
			LastRunAt: an, LastError: "",
		}},
		sahteYenilemeDurumu{suruyor: false})

	out, err := h.Handle(context.Background(), durumIstegi())
	if err != nil {
		t.Fatalf("durum sorgusu hatası: %v", err)
	}
	if out.Refreshing {
		t.Error("çekim yokken refreshing=true döndü")
	}
	if out.LastRunAt == "" {
		t.Error("son tur anı boş döndü")
	}
}

// SON TURUN HAM HATASI OLDUĞU GİBİ DÖNÜYOR (ADR-0054).
func TestDurumHamHatayiTasiyor(t *testing.T) {
	const hamHata = "trendyol ilan listesi 401: invalid_token"
	h := NewStoreRefreshStatusHandler(
		sahteMagazaBaglantilari{firma: "firma-1"},
		&sahteTurKaydi{run: &domain.ChannelPullRun{
			LastRunAt: time.Now(), LastError: hamHata,
		}},
		sahteYenilemeDurumu{suruyor: false})

	out, err := h.Handle(context.Background(), durumIstegi())
	if err != nil {
		t.Fatalf("durum sorgusu hatası: %v", err)
	}
	if out.LastError != hamHata {
		t.Errorf("hata metni %q, ham metin bekleniyordu", out.LastError)
	}
}

// KANAL SEÇİLMEDEN DURUM SORULAMIYOR.
func TestDurumKanalsizCalismiyor(t *testing.T) {
	h := NewStoreRefreshStatusHandler(
		sahteMagazaBaglantilari{firma: "firma-1"},
		&sahteTurKaydi{}, sahteYenilemeDurumu{})

	if _, err := h.Handle(context.Background(),
		&StoreRefreshStatusRequest{
			SellerID: "firma-1", TargetPartnerID: "magaza-1",
		}); err == nil {
		t.Fatal("kanal olmadan durum sorgusu çalıştı")
	}
}
