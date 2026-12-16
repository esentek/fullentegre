// ROL:     DOMAIN
//          Gönderim işi: bir ürünün bir pazaryerinde bir satıcı adına
//          gönderimi ve o işin durumu (change 20).
// KALIP:   Entity (DDD) + State Machine

package domain

import (
	"strings"
	"time"
)

// DispatchStatus, BİZİM ürettiğimiz gönderim durumu.
//
// KÜÇÜK VE SABİT. Pazaryerinin kendi durumu bu kümede DEĞİL; o ilan
// kaydında ham olarak duruyor (ADR-0054 §1). Boru hattı buna bakıyor,
// kullanıcı pazaryerininkine.
type DispatchStatus string

const (
	// DispatchPending, iş kuyrukta ve henüz gönderilmedi.
	DispatchPending DispatchStatus = "bekliyor"

	// DispatchSent, istek kabul edildi ve takip anahtarı alındı.
	DispatchSent DispatchStatus = "gonderildi"

	// DispatchSettled, kalem sonuçları okundu ve ilana işlendi.
	//
	// BAŞARI DEMEK DEĞİL: kalemlerin hepsi reddedilmiş olabilir. İşin
	// bittiğini söylüyor, ürünün geçtiğini değil (ADR-0054 §1).
	DispatchSettled DispatchStatus = "sonuclandi"

	// DispatchFailed, ağ ya da kimlik hatası. Yeniden denenecek.
	DispatchFailed DispatchStatus = "gonderilemedi"

	// DispatchRejected, pazaryeri KALICI olarak reddetti.
	//
	// Yeniden denenmiyor: aynı veriyle aynı cevap gelir ve her deneme
	// hız sınırından yer yer.
	DispatchRejected DispatchStatus = "reddedildi"
)

// gecisler, hangi durumdan hangisine geçilebileceğini söyler.
//
// TABLO OLARAK DURUYOR, if zinciri olarak değil: geçiş kuralı tek yerde
// okunuyor ve yeni bir durum eklendiğinde nereye dokunulacağı belli.
var gecisler = map[DispatchStatus][]DispatchStatus{
	DispatchPending:  {DispatchSent, DispatchFailed, DispatchRejected},
	DispatchSent:     {DispatchSettled, DispatchFailed, DispatchRejected},
	DispatchFailed:   {DispatchPending, DispatchSent, DispatchRejected},
	DispatchSettled:  {DispatchPending},
	DispatchRejected: {DispatchPending},
}

// CanTransitionTo, geçişin geçerli olup olmadığını söyler.
func (s DispatchStatus) CanTransitionTo(hedef DispatchStatus) bool {
	for _, izinli := range gecisler[s] {
		if izinli == hedef {
			return true
		}
	}
	return false
}

// ProductDispatch, bir ürünün bir pazaryerine bir satıcı adına
// gönderilmesi işidir.
//
// İŞ BİRİMİ ÜRÜN × KANAL × HEDEF SATICI (ADR-0053 §2): kimlik bilgisi
// satıcıya, hız sınırı kanala ait. O ürünün bütün varyantları aynı işin
// içinde, tek istekte gidiyor — ayrı gönderilirse pazaryerinde ilan
// kartları bölünüyor.
type ProductDispatch struct {
	ID string

	// SellerID, kaydın sahibi FİRMA (ADR-0048). Hiçbir sorgu bu alan
	// olmadan çalışmıyor (ADR-0036).
	SellerID string

	ProductID string
	Channel   string

	// TargetPartnerID, ilanı açacak satıcı.
	TargetPartnerID string

	Status DispatchStatus

	// TrackingKey, pazaryerinin verdiği takip anahtarı.
	//
	// Pazarama tek ürün gönderiminde sıfır GUID dönüyor; o durumda sonuç
	// doğrudan gönderim cevabından okunuyor ve bu alan boş kalıyor.
	TrackingKey string

	// TrackingTakenAt, anahtarın alındığı an.
	//
	// ANAHTARIN ÖMRÜ SINIRLI: Trendyol ve Pazarama'da dört saat. Pencere
	// dolduğunda iş hata sayılmıyor, mutabakat döngüsüne devrediliyor
	// (ADR-0054 §2).
	TrackingTakenAt *time.Time

	AttemptCount int

	// NextAttemptAt, yeniden denemenin en erken zamanı.
	NextAttemptAt *time.Time

	// LastError, pazaryerinin KENDİ hata metni.
	//
	// HAM SAKLANIYOR (ADR-0054 §4): hiçbir pazaryeri hata kodu vermiyor,
	// serbest metin dönüyor ve metin tek kaynak. Çevrilirse kullanıcı
	// pazaryeri panelinde aynı cümleyi bulamıyor.
	LastError string

	// RawResult, sonuç cevabının çözülmemiş hâli.
	//
	// DOĞRULANAMAYAN ALANLAR TİPE BAĞLANMIYOR (ADR-0054 §5).
	RawResult []byte

	// CreatedAt ve UpdatedAt, işin açılma ve son değişme anı.
	//
	// DEPODAN GELİYOR, domain yazmıyor: zaman damgasını veritabanı
	// koyuyor ki iki ayrı makinenin saati ayrışsa bile sıralama tek
	// kaynaktan gelsin.
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewDispatchRequest, gönderim işi açma isteği.
type NewDispatchRequest struct {
	ID              string
	SellerID        string
	ProductID       string
	Channel         string
	TargetPartnerID string
}

// NewProductDispatch, gönderim işini kurallarını sınayarak kurar.
func NewProductDispatch(r NewDispatchRequest) (*ProductDispatch, error) {
	if strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if strings.TrimSpace(r.ProductID) == "" {
		return nil, ErrProductRequired()
	}
	if strings.TrimSpace(r.Channel) == "" {
		return nil, ErrChannelRequired()
	}
	if strings.TrimSpace(r.TargetPartnerID) == "" {
		return nil, ErrDispatchTargetRequired()
	}

	return &ProductDispatch{
		ID:              strings.TrimSpace(r.ID),
		SellerID:        strings.TrimSpace(r.SellerID),
		ProductID:       strings.TrimSpace(r.ProductID),
		Channel:         strings.TrimSpace(r.Channel),
		TargetPartnerID: strings.TrimSpace(r.TargetPartnerID),
		Status:          DispatchPending,
	}, nil
}

// MarkSent, istek kabul edildiğinde takip anahtarını yazar.
//
// ANAHTAR BOŞ OLABİLİYOR: bir pazaryeri tek ürün gönderiminde anahtar
// vermiyor ve sonucu doğrudan cevapta dönüyor. Boş anahtar hata değil.
func (d *ProductDispatch) MarkSent(key string, alinma time.Time) error {
	if err := d.gecis(DispatchSent); err != nil {
		return err
	}
	d.TrackingKey = strings.TrimSpace(key)
	d.TrackingTakenAt = &alinma
	d.LastError = ""
	return nil
}

// MarkSettled, kalem sonuçları okunup ilana işlendiğinde çağrılıyor.
//
// BAŞARI DEMEK DEĞİL: kalemlerin hepsi reddedilmiş olabilir. İşin
// bittiğini söylüyor.
func (d *ProductDispatch) MarkSettled(raw []byte) error {
	if err := d.gecis(DispatchSettled); err != nil {
		return err
	}
	d.RawResult = raw
	return nil
}

// MarkFailed, geçici hatada çağrılıyor: iş yeniden denenecek.
func (d *ProductDispatch) MarkFailed(sebep string, sonraki time.Time) error {
	if err := d.gecis(DispatchFailed); err != nil {
		return err
	}
	d.AttemptCount++
	d.LastError = strings.TrimSpace(sebep)
	d.NextAttemptAt = &sonraki
	return nil
}

// MarkRejected, pazaryerinin KALICI reddinde çağrılıyor.
//
// Yeniden deneme zamanı yazılmıyor: aynı veriyle aynı cevap gelir.
func (d *ProductDispatch) MarkRejected(sebep string) error {
	if err := d.gecis(DispatchRejected); err != nil {
		return err
	}
	d.LastError = strings.TrimSpace(sebep)
	d.NextAttemptAt = nil
	return nil
}

// Requeue, işi yeniden kuyruğa alır: kullanıcı yeniden gönderdiğinde.
func (d *ProductDispatch) Requeue() error {
	if err := d.gecis(DispatchPending); err != nil {
		return err
	}
	d.TrackingKey = ""
	d.TrackingTakenAt = nil
	d.NextAttemptAt = nil
	return nil
}

// TrackingExpired, takip anahtarının sorgulama penceresinin dolup
// dolmadığını söyler.
//
// PENCERE KANALA GÖRE DEĞİŞİYOR ve çağıran veriyor: Trendyol ve
// Pazarama dört saat, ötekilerde yazılı bile değil. Süre burada sabit
// yazılsaydı dört pazaryerinden üçü için uydurulmuş olurdu.
func (d *ProductDispatch) TrackingExpired(pencere time.Duration,
	simdi time.Time) bool {

	if d.TrackingTakenAt == nil || pencere <= 0 {
		return false
	}
	return simdi.Sub(*d.TrackingTakenAt) > pencere
}

// gecis, durum geçişini sınayıp uygular.
func (d *ProductDispatch) gecis(hedef DispatchStatus) error {
	if d.Status == hedef {
		return nil
	}
	if !d.Status.CanTransitionTo(hedef) {
		return ErrDispatchTransitionInvalid(string(d.Status), string(hedef))
	}
	d.Status = hedef
	return nil
}
