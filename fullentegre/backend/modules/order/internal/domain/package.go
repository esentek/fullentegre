// ROL:     DOMAIN
//          Package entity. Panelde BİR SATIR. Kargoya verilecek fiziksel
//          birim; kendi kargo kodu, kendi durumu ve kendi süreci vardır.
// KALIP:   -

package domain

import (
	"time"

	"fullentegre/pkg/apperr"
)

// PackageID, paketin bizdeki kimliği. Üretimi dış katmanda (ADR-0009).
type PackageID string

// Package, siparişin aynı kutuya giren kalemleri.
//
// LOKAL DURUM BURADA YAŞIYOR, Order üstünde değil. Bölünmüş bir siparişin bir
// paketi kargoda, diğeri hazırlanmamış olabilir; "sipariş gönderime hazır
// oldu" diye bir şey yok, PAKET hazır oluyor.
//
// Paket pazaryerinde henüz var olmadan da burada var olabilir: Hepsiburada'da
// paket ancak paketleme işleminden sonra doğuyor, o ana kadar ortada yalnız
// kalemler var. Bu yüzden marketplacePackageID ve cargoCode boş olabiliyor;
// hazırlık sonrası doluyorlar.
type Package struct {
	id      PackageID
	orderID OrderID

	// marketplacePackageID, pazaryerinin paket numarası. Panelde gösterilen
	// numara budur. Henüz paket oluşmadıysa boştur.
	marketplacePackageID string

	// cargoCode, pazaryerinin ürettiği kargo kodu. Taşıyıcının takip
	// numarasıyla aynı şey değil; pazaryerine göre sipariş düşer düşmez ya da
	// paket hazırlandıktan sonra oluşur.
	cargoCode     string
	cargoCarrier  string
	trackingNo    string
	localStatus   LocalStatus
	channelStatus string // pazaryerinin HAM durum adı; çevrilmeden saklanır

	// dispatchDeadline, pazaryerinin kargoya verme için tanıdığı son an.
	// Hep UTC. Bilinmiyorsa sıfır.
	dispatchDeadline time.Time
	// claimDeadline, iade talebine cevap verilmesi gereken son an.
	// Sıfırsa pazaryeri süre bildirmiyor.
	claimDeadline time.Time

	// view, pazaryerinin bu paket hakkında SON SÖYLEDİĞİ. Yalnız çekme
	// turundan gelen pakette dolu; kullanıcı komutuyla yazılan pakette boş.
	// Ayrıntı MarketplaceView'in başında.
	view MarketplaceView

	lines []OrderLine
}

// MarketplaceView, pazaryerinin paket hakkında söyledikleri.
//
// NİÇİN AYRI BİR TİP: çekme turu paketi SIFIRDAN kuruyor — elinde bizim
// defterimizdeki lokal durum yok, kurduğu paket daima "yeni" ile başlıyor.
// Adapter'ın hesapladığı bu durum doğrudan veritabanına yazılırsa
// kullanıcının "gönderime hazır" kaydı her senkron turunda siliniyor.
//
// Bu yüzden pazaryerinin söylediği burada AYRI duruyor. Son lokal durumu
// NextLocalStatus hesaplıyor: var olan kayıt bir girdi, pazaryerinin sözü
// ikinci girdi.
type MarketplaceView struct {
	// Reported, pazaryerinden gelen HAM durum adı.
	Reported string

	// Target, ham durumun bizdeki karşılığı. Geçersizse eşleme yok:
	// pazaryerinin durumu saklanır ama lokal duruma dokunulmaz.
	Target LocalStatus

	// Coupled, pazaryerinin hazırlığı GERİ ALDIĞINI söyleyip söylemediği.
	// Yalnız o zaman bizim hazırlık kaydımız da düşer. "Henüz paketlenmedi"
	// demek geri alma değildir.
	Coupled bool

	// Known, bu paketin bir çekme turundan gelip gelmediği. Kullanıcı
	// komutuyla (hazırla / boz) yazılan pakette false; orada aggregate tam
	// yetkilidir.
	Known bool
}

// Unpacked, pazaryerinin paketlemeyi GERİ ALDIĞINI söyleyip söylemediği.
// O anda pazaryerindeki paket yok olduğu için paket numarası ve kargo kodu
// da geçersizleşiyor.
func (v MarketplaceView) Unpacked() bool {
	return v.Known && v.Coupled && v.Target == StatusNew
}

// NextLocalStatus, var olan lokal duruma pazaryerinin söylediğini uygular ve
// yeni lokal durumu verir.
//
// Saf fonksiyon: hem paketin kendi senkronu hem de depo katmanı bunu
// çağırıyor. Depo veritabanındaki durumu okuyup buraya veriyor; kural tek
// yerde, domain'de duruyor.
func NextLocalStatus(current LocalStatus, v MarketplaceView) LocalStatus {
	if !v.Known || !v.Target.Valid() {
		return current // tanımadığımız durum: lokalde oynama yok
	}

	// Gönderime hazır BİZİM kaydımız; pazaryeri bize onu veremez.
	if v.Target == StatusReadyToShip {
		return current
	}

	// Pazaryeri "hazırlanmamış" diyor. Burada ayrışıyoruz:
	//
	//   BAĞLI    pazaryeri paketlemeyi geri aldığını söyledi; biz de geri
	//            alıyoruz.
	//   BAĞIMSIZ pazaryerinin durumu bizim hazırlık kaydımızı
	//            ilgilendirmiyor. Bozmaya yalnız kullanıcı karar verir.
	if v.Target == StatusNew {
		if v.Coupled && current == StatusReadyToShip {
			return StatusNew
		}
		return current
	}

	if current.CanTransitionTo(v.Target) {
		return v.Target
	}
	return current
}

// NewPackage, yeni paketi doğrulayarak kurar. Pazaryerinden gelen paket
// daima StatusNew ile başlar; gönderime hazıra yalnız kullanıcı taşır.
func NewPackage(id PackageID, orderID OrderID, status LocalStatus, lines []OrderLine) (*Package, error) {
	if id == "" {
		return nil, apperr.Invalid("package.id_required", "paket kimliği boş olamaz")
	}
	if orderID == "" {
		return nil, apperr.Invalid("package.order_required", "paket bir siparişe bağlı olmalı")
	}
	if !status.Valid() {
		return nil, apperr.Invalid("package.invalid_status", "tanımsız paket durumu")
	}
	if len(lines) == 0 {
		return nil, apperr.Invalid("package.lines_required", "paket en az bir kalem taşımalı")
	}
	return &Package{
		id:          id,
		orderID:     orderID,
		localStatus: status,
		lines:       lines,
	}, nil
}

// NewStatusOnlyPackage, KALEMSİZ paket kurar.
//
// Niçin var: bazı pazaryeri uçları paketin tamamını değil yalnız durumunu
// bildiriyor. Hepsiburada'nın /shipped ve /delivered uçları böyle — paket
// numarası, sipariş numarası ve kargo barkodu geliyor; ürün kalemi, müşteri
// ve adres GELMİYOR (canlıda ölçüldü). O paketler /packages ucunda da yok,
// çünkü o uç yalnız gönderime hazır olanları döndürüyor.
//
// Seçenek ikiydi: paketi hiç göstermemek ya da bildiği kadarıyla göstermek.
// Birincisi panelin "Kargoda" sekmesini bütün satıcılarda boş bırakıyordu
// — sipariş var, panel yok diyor. Kalem uydurmak ise panelde yanlış ürün ve
// yanlış tutar demekti. Üçüncü yol seçildi: paket numarasıyla görünüyor,
// kalemleri boş kalıyor.
//
// PAKET NUMARASI ZORUNLU: kalemi olmayan paketin tek kimliği o. Numarasız
// kalemsiz paket panelde ayırt edilemez bir satır olurdu.
//
// NewPackage'ın kalem kuralı KALDIRILMADI; bu ayrı bir yapıcı. Normal yolda
// kalemsiz paket hâlâ hata — oradaki boşluk veri kaybı belirtisi.
func NewStatusOnlyPackage(
	id PackageID, orderID OrderID, status LocalStatus, marketplacePackageID string,
) (*Package, error) {
	if id == "" {
		return nil, apperr.Invalid("package.id_required", "paket kimliği boş olamaz")
	}
	if orderID == "" {
		return nil, apperr.Invalid("package.order_required", "paket bir siparişe bağlı olmalı")
	}
	if !status.Valid() {
		return nil, apperr.Invalid("package.invalid_status", "tanımsız paket durumu")
	}
	if marketplacePackageID == "" {
		return nil, apperr.Invalid("package.marketplace_id_required",
			"kalemsiz paket pazaryeri paket numarası olmadan kurulamaz")
	}
	return &Package{
		id:                   id,
		orderID:              orderID,
		localStatus:          status,
		marketplacePackageID: marketplacePackageID,
	}, nil
}

// RehydratePackage, veritabanından okunan paketi doğrulama YAPMADAN kurar
// (ADR-0008). Yalnız infrastructure/ içinden çağrılır.
func RehydratePackage(
	id PackageID, orderID OrderID,
	marketplacePackageID, cargoCode, cargoCarrier, trackingNo string,
	localStatus LocalStatus, channelStatus string,
	dispatchDeadline time.Time,
	lines []OrderLine,
) *Package {
	return &Package{
		id:                   id,
		orderID:              orderID,
		marketplacePackageID: marketplacePackageID,
		cargoCode:            cargoCode,
		cargoCarrier:         cargoCarrier,
		trackingNo:           trackingNo,
		localStatus:          localStatus,
		channelStatus:        channelStatus,
		dispatchDeadline:     dispatchDeadline,
		lines:                lines,
	}
}

// --- Durum değiştiren metotlar ---

// MarkReadyToShip, paketi gönderime hazır hâle getirir. Bu BİZİM kaydımız:
// deponun paketi hazırladığını söyler. Pazaryerine bildirim gerekip
// gerekmediğine application katmanı karar verir; domain bunu bilmez.
func (p *Package) MarkReadyToShip() error {
	if p.localStatus == StatusReadyToShip {
		return apperr.Invalid("package.already_ready", "paket zaten gönderime hazır")
	}
	if p.localStatus != StatusNew {
		return apperr.Invalid("package.cannot_prepare",
			"yalnız yeni durumdaki paket gönderime hazır hâle getirilebilir")
	}
	p.localStatus = StatusReadyToShip
	return nil
}

// Unpack, hazırlanmış paketi bozar ve yeni durumuna geri alır.
func (p *Package) Unpack() error {
	if p.localStatus != StatusReadyToShip {
		return apperr.Invalid("package.cannot_unpack",
			"yalnız gönderime hazır paket bozulabilir")
	}
	p.localStatus = StatusNew
	return nil
}

// SyncFromMarketplace, pazaryerinden gelen durumu pakete işler.
//
// İki şey birden yapıyor:
//   - Ham durum adını olduğu gibi saklıyor (panelde gösterilecek).
//   - Pazaryerinin söylediğini view'e yazıp lokal durumu ona göre
//     ilerletiyor.
//
// coupled, pazaryerinin hazırlığı GERİ ALDIĞINI söyleyip söylemediği.
// Hangi ham durumun "geri aldım" anlamına geldiğine adapter karar veriyor;
// "henüz paketlenmedi" ile "paketi bozdum" aynı şey değil.
func (p *Package) SyncFromMarketplace(rawStatus string, target LocalStatus, coupled bool) {
	p.channelStatus = rawStatus
	p.view = MarketplaceView{
		Reported: rawStatus, Target: target, Coupled: coupled, Known: true,
	}
	p.localStatus = NextLocalStatus(p.localStatus, p.view)
}

// SetChannelStatus, pazaryerinin ham durum adını yazar; LOKAL DURUMA
// DOKUNMAZ.
//
// Niçin SyncFromMarketplace'ten ayrı: bu, bir çekme turundan değil, bizim
// pazaryerine gönderdiğimiz işlemden geliyor. Hazırlık bildirimi başarıyla
// gittiyse pazaryerinin durumunu bir sonraki turu beklemeden biliyoruz.
// Yazılmazsa panelde "bizde gönderime hazır, pazaryerinde paketlenecek"
// gibi imkânsız bir çift görünüyor.
//
// SyncFromMarketplace kullanılamaz: o, paketi "çekme turundan geldi" diye
// işaretliyor ve depo katmanı o işareti görünce aggregate'in değerlerini
// değil veritabanındakileri koruyor.
func (p *Package) SetChannelStatus(raw string) {
	if raw != "" {
		p.channelStatus = raw
	}
}

// AssignCargo, hazırlık sonrası oluşan paket ve kargo bilgisini işler.
func (p *Package) AssignCargo(marketplacePackageID, cargoCode, carrier, trackingNo string) {
	if marketplacePackageID != "" {
		p.marketplacePackageID = marketplacePackageID
	}
	if cargoCode != "" {
		p.cargoCode = cargoCode
	}
	if carrier != "" {
		p.cargoCarrier = carrier
	}
	if trackingNo != "" {
		p.trackingNo = trackingNo
	}
}

// SetDispatchDeadline, termin süresini işler. Gelen zaman UTC olmak zorunda;
// çevrim adapter sınırında yapılıyor.
func (p *Package) SetDispatchDeadline(t time.Time) { p.dispatchDeadline = t }

// ClearMarketplacePackage, pazaryerindeki paket yok olduğunda numarasını
// siler. Bozma bildirimi gerçekten gittiğinde çağrılıyor: numara kalırsa bir
// sonraki hazırlık isteği "zaten paketlenmiş" sanıp pazaryerine hiç gitmiyor
// ve paket orada hazırlanmamış kalıyor.
func (p *Package) ClearMarketplacePackage() { p.marketplacePackageID = "" }

// ClearCargo, paket bozulduğunda geçersizleşen kargo kodunu siler.
func (p *Package) ClearCargo() {
	p.cargoCode = ""
	p.trackingNo = ""
}

// --- Getter'lar ---

func (p *Package) ID() PackageID                { return p.id }
func (p *Package) OrderID() OrderID             { return p.orderID }
func (p *Package) MarketplacePackageID() string { return p.marketplacePackageID }
func (p *Package) CargoCode() string            { return p.cargoCode }
func (p *Package) CargoCarrier() string         { return p.cargoCarrier }
func (p *Package) TrackingNo() string           { return p.trackingNo }
func (p *Package) LocalStatus() LocalStatus     { return p.localStatus }
func (p *Package) ChannelStatus() string        { return p.channelStatus }

// MarketplaceView, pazaryerinin bu paket hakkında son söylediği. Depo
// katmanı var olan kayda uygularken buna bakıyor.
func (p *Package) MarketplaceView() MarketplaceView { return p.view }

func (p *Package) DispatchDeadline() time.Time { return p.dispatchDeadline }
func (p *Package) Lines() []OrderLine          { return p.lines }

// Total, paketteki kalemlerin toplamı (kuruş).
func (p *Package) Total() int64 {
	var sum int64
	for _, l := range p.lines {
		sum += l.Total()
	}
	return sum
}

// Overdue, terminin geçip geçmediğini söyler. now UTC verilir.
func (p *Package) Overdue(now time.Time) bool {
	if p.dispatchDeadline.IsZero() {
		return false
	}
	return now.After(p.dispatchDeadline)
}

// SetCarrier, paketin taşıyıcısını değiştirir.
//
// YALNIZ TAŞIYICI DEĞİŞİYOR. Paket numarası ve kargo kodu elleniyor
// değil: pazaryerlerinin kuralı bu. Hepsiburada belgesi açıkça yazıyor —
// "Kargo değişikliğinde paket numarası ve barkod değişmez, aynı barkod
// kullanılmalıdır." Kullanıcı daha önce bastığı etiketi ya da not ettiği
// kodu kaybetmemeli.
//
// Boş ad yok sayılıyor: adı bilinmeyen bir değişiklik, panelde taşıyıcı
// sütununu boşaltmaktan iyidir.
func (p *Package) SetCarrier(name string) {
	if name != "" {
		p.cargoCarrier = name
	}
}

// SetClaimDeadline, iade talebine cevap verilmesi gereken son anı yazar.
//
// Pazaryeri süre bildirmiyorsa sıfır kalır ve panelde alan boş görünür.
func (p *Package) SetClaimDeadline(t time.Time) {
	if !t.IsZero() {
		p.claimDeadline = t.UTC()
	}
}

// ClaimDeadline, iade talebinin cevap süresi. Sıfırsa süre yok.
func (p *Package) ClaimDeadline() time.Time { return p.claimDeadline }

// ClaimOverdue, iade talebinin cevap süresinin geçip geçmediğini söyler.
//
// Niçin önemli: süresi dolan talebi pazaryeri kendiliğinden kabul
// ediyor (Trendyol'da 48 saat). Kullanıcı bunu bir bildirim olarak
// değil, işleyen bir saat olarak görmeli.
//
// Süre bildirmeyen pazaryerinde HER ZAMAN false: alan boş diye satırı
// "süresi geçmiş" işaretlemek yanlış bilgi olurdu.
func (p *Package) ClaimOverdue(now time.Time) bool {
	if p.claimDeadline.IsZero() {
		return false
	}
	return now.After(p.claimDeadline)
}
