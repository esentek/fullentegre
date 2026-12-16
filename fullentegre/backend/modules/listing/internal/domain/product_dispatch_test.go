// ROL:     DOMAIN
//          Gönderim işinin durum geçişlerinin testi (change 20).
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"fullentegre/modules/listing/internal/domain"
	"fullentegre/pkg/apperr"
)

// gonderimIstegi, zorunlu alanları dolu bir istek verir.
func gonderimIstegi() domain.NewDispatchRequest {
	return domain.NewDispatchRequest{
		ID:              "is-1",
		SellerID:        sellerID,
		ProductID:       "urun-1",
		Channel:         "trendyol",
		TargetPartnerID: "satici-1",
	}
}

// YENİ İŞ BEKLİYOR DURUMUNDA AÇILIYOR.
func TestNewDispatchStartsPending(t *testing.T) {
	t.Parallel()

	d, err := domain.NewProductDispatch(gonderimIstegi())
	if err != nil {
		t.Fatalf("iş kurulamadı: %v", err)
	}
	if d.Status != domain.DispatchPending {
		t.Errorf("durum %q, bekliyor bekleniyordu", d.Status)
	}
	if d.AttemptCount != 0 {
		t.Errorf("deneme sayısı %d, sıfır bekleniyordu", d.AttemptCount)
	}
}

// HEDEF SATICI ZORUNLU.
//
// İş birimi ürün × kanal × hedef satıcı (ADR-0053 §2): kimlik bilgisi
// satıcıya ait, hedefsiz iş hangi hesapla gideceğini bilemez.
func TestNewDispatchRejectsMissingFields(t *testing.T) {
	t.Parallel()

	cases := []struct {
		senaryo string
		kod     string
		boz     func(*domain.NewDispatchRequest)
	}{
		{"satıcı yok", "listing.owner_required",
			func(r *domain.NewDispatchRequest) { r.SellerID = "" }},
		{"ürün yok", "listing.product_required",
			func(r *domain.NewDispatchRequest) { r.ProductID = "  " }},
		{"kanal yok", "listing.channel_required",
			func(r *domain.NewDispatchRequest) { r.Channel = "" }},
		{"hedef satıcı yok", "listing.dispatch_target_required",
			func(r *domain.NewDispatchRequest) { r.TargetPartnerID = "" }},
	}
	for _, tt := range cases {
		r := gonderimIstegi()
		tt.boz(&r)
		_, err := domain.NewProductDispatch(r)
		if apperr.CodeOf(err) != tt.kod {
			t.Errorf("%s: hata %q, %q bekleniyordu",
				tt.senaryo, apperr.CodeOf(err), tt.kod)
		}
	}
}

// GÖNDERİLDİKTEN SONRA TAKİP ANAHTARI SAKLANIYOR.
func TestDispatchKeepsTrackingKey(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	simdi := time.Now()
	if err := d.MarkSent("batch-77", simdi); err != nil {
		t.Fatalf("gönderildi işaretlenemedi: %v", err)
	}
	if d.Status != domain.DispatchSent {
		t.Errorf("durum %q", d.Status)
	}
	if d.TrackingKey != "batch-77" {
		t.Errorf("takip anahtarı %q", d.TrackingKey)
	}
	if d.TrackingTakenAt == nil {
		t.Error("anahtarın alınma zamanı yazılmamış")
	}
}

// ANAHTARSIZ CEVAP HATA DEĞİL.
//
// Bir pazaryeri tek ürün gönderiminde takip anahtarı vermiyor ve sonucu
// doğrudan ilk cevapta dönüyor. Anahtar beklenirse iş sonsuza kadar
// "sonuç bekleniyor"da kalırdı.
func TestDispatchAcceptsEmptyTrackingKey(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	if err := d.MarkSent("", time.Now()); err != nil {
		t.Fatalf("anahtarsız gönderim reddedildi: %v", err)
	}
	if d.Status != domain.DispatchSent {
		t.Errorf("durum %q, gönderildi bekleniyordu", d.Status)
	}
}

// İŞ TAMAMLANDI BAŞARI DEMEK DEĞİL (ADR-0054 §1).
//
// Pazaryeri "tamamlandı" derken kalemlerin hepsi reddedilmiş olabiliyor.
// İşin durumu kalemin sonucunu söylemiyor.
func TestDispatchSettledDoesNotMeanSuccess(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	_ = d.MarkSent("batch-77", time.Now())
	ham := []byte(`{"status":"COMPLETED","failedItemCount":3}`)
	if err := d.MarkSettled(ham); err != nil {
		t.Fatalf("sonuçlandı işaretlenemedi: %v", err)
	}
	if d.Status != domain.DispatchSettled {
		t.Errorf("durum %q", d.Status)
	}
	if string(d.RawResult) != string(ham) {
		t.Error("çözülmemiş cevap saklanmamış")
	}
}

// GEÇERSİZ GEÇİŞ REDDEDİLİYOR.
//
// "Gönderildi" hâlinden doğrudan "bekliyor"a dönmek takip anahtarını
// atmak demek; o anahtar bir daha alınamıyor.
func TestDispatchRejectsInvalidTransition(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	// Bekliyor hâlindeyken doğrudan sonuçlandı olamaz: gönderilmemiş
	// bir işin sonucu yok.
	err := d.MarkSettled(nil)
	if apperr.CodeOf(err) != "listing.dispatch_transition_invalid" {
		t.Fatalf("hata %q, geçersiz geçiş bekleniyordu", apperr.CodeOf(err))
	}
	if d.Status != domain.DispatchPending {
		t.Errorf("başarısız geçiş durumu değiştirmiş: %q", d.Status)
	}
}

// GEÇİCİ HATA DENEME SAYISINI ARTIRIYOR, KALICI RET ARTIRMIYOR.
func TestDispatchFailureAndRejection(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	sonraki := time.Now().Add(time.Minute)
	if err := d.MarkFailed("bağlantı koptu", sonraki); err != nil {
		t.Fatalf("hata işaretlenemedi: %v", err)
	}
	if d.AttemptCount != 1 {
		t.Errorf("deneme sayısı %d, 1 bekleniyordu", d.AttemptCount)
	}
	if d.NextAttemptAt == nil {
		t.Error("yeniden deneme zamanı yazılmamış")
	}
	if d.LastError != "bağlantı koptu" {
		t.Errorf("hata metni %q", d.LastError)
	}

	// KALICI RETTE YENİDEN DENEME ZAMANI YOK: aynı veriyle aynı cevap
	// gelir ve her deneme hız sınırından yer yer.
	if err := d.MarkRejected("bu barkod başka üründe kullanılıyor"); err != nil {
		t.Fatalf("ret işaretlenemedi: %v", err)
	}
	if d.Status != domain.DispatchRejected {
		t.Errorf("durum %q", d.Status)
	}
	if d.NextAttemptAt != nil {
		t.Error("kalıcı rette yeniden deneme zamanı bırakılmış")
	}
}

// TAKİP ANAHTARININ PENCERESİ KANALDAN GELİYOR.
//
// Trendyol ve Pazarama'da dört saat; ötekilerde yazılı bile değil. Süre
// domain'e sabit yazılsaydı dört pazaryerinden üçü için uydurulmuş
// olurdu.
func TestDispatchTrackingWindowComesFromCaller(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	alinma := time.Now()
	_ = d.MarkSent("batch-77", alinma)

	dortSaat := 4 * time.Hour
	if d.TrackingExpired(dortSaat, alinma.Add(3*time.Hour)) {
		t.Error("üç saatte pencere dolmuş sayıldı")
	}
	if !d.TrackingExpired(dortSaat, alinma.Add(5*time.Hour)) {
		t.Error("beş saatte pencere dolmamış sayıldı")
	}

	// PENCERE VERİLMEZSE DOLMUYOR: süresi yazılı olmayan pazaryerinde
	// anahtarı kendiliğinden atmak, okunabilecek sonucu atmak demek.
	if d.TrackingExpired(0, alinma.Add(100*time.Hour)) {
		t.Error("penceresiz anahtar dolmuş sayıldı")
	}
}

// GÖNDERİLMEMİŞ İŞTE PENCERE DOLMUYOR.
func TestDispatchWithoutKeyNeverExpires(t *testing.T) {
	t.Parallel()

	d, _ := domain.NewProductDispatch(gonderimIstegi())
	if d.TrackingExpired(time.Hour, time.Now().Add(100*time.Hour)) {
		t.Error("hiç gönderilmemiş işin penceresi dolmuş sayıldı")
	}
}
