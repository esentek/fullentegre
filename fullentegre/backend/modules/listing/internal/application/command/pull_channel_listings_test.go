// ROL:     INBOUND PORT
//          İlan çekme ve ADAY EŞLEŞME testleri
//          (change 20 · 11.2, 11.3).
//
//          SAHTE ADAPTÖRLERLE KOŞUYOR: gerçek pazaryerine istek
//          atılmıyor, veritabanı kullanılmıyor.
// KALIP:   -

package command_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/domain"
)

// ── Sahteler ──────────────────────────────────────────────────────────

// sahteBaglantilar, doğrulanmış pazaryeri bağlantılarını taklit eder.
type sahteBaglantilar struct {
	firma string
	liste []application.MarketplaceConnection
	hata  error
}

func (b sahteBaglantilar) List(context.Context) (
	[]application.MarketplaceConnection, error) {
	return b.liste, b.hata
}

func (b sahteBaglantilar) OwnerPartnerID(context.Context) (string, error) {
	return b.firma, nil
}

// sahteKimlik, hedef satıcının kimlik bilgisini taklit eder.
type sahteKimlik struct{ hata error }

func (k sahteKimlik) ForPartner(_ context.Context, _, _ string) (
	map[string]string, error) {

	if k.hata != nil {
		return nil, k.hata
	}
	return map[string]string{"api_key": "k"}, nil
}

// sahteKanalKatalogu, mağazadaki ilanları taklit eder.
type sahteKanalKatalogu struct {
	kanal    string
	kayitlar []application.ChannelListingRecord
	hata     error

	// kesmeNoktasi, kaç kayıttan sonra hata döneceği. Sıfır = kesme
	// yok. Yarıda kalan sayfalamanın sınanması için.
	kesmeNoktasi int
}

func (k *sahteKanalKatalogu) Channel() string { return k.kanal }

func (k *sahteKanalKatalogu) ListAll(_ context.Context,
	_ map[string]string,
	yield func(application.ChannelListingRecord) error) error {

	if k.hata != nil {
		return k.hata
	}
	for i, kayit := range k.kayitlar {
		if k.kesmeNoktasi > 0 && i >= k.kesmeNoktasi {
			return errors.New("sayfa okunamadı")
		}
		if err := yield(kayit); err != nil {
			return err
		}
	}
	return nil
}

// sahteYayinDeposu, bağlı ilanların kodlarını taklit eder.
type sahteYayinDeposu struct {
	application.ChannelPublicationRepository

	kodlar map[string]struct{}
	hata   error
}

func (d *sahteYayinDeposu) PublishedCodes(_ context.Context,
	_, _, _ string) (map[string]struct{}, error) {

	if d.hata != nil {
		return nil, d.hata
	}
	if d.kodlar == nil {
		return map[string]struct{}{}, nil
	}
	return d.kodlar, nil
}

// sahteGelenKutusu, bağlanmamış ilan deposunu taklit eder.
type sahteGelenKutusu struct {
	application.UnlinkedListingRepository

	yazilan []domain.UnlinkedListing
	hata    error
}

func (d *sahteGelenKutusu) UpsertBatch(_ context.Context,
	rows []domain.UnlinkedListing) error {

	if d.hata != nil {
		return d.hata
	}
	d.yazilan = append(d.yazilan, rows...)
	return nil
}

// sahteTurDeposu, çekme turu kaydını taklit eder.
type sahteTurDeposu struct{ turlar []domain.ChannelPullRun }

func (d *sahteTurDeposu) Save(_ context.Context,
	run domain.ChannelPullRun) error {

	d.turlar = append(d.turlar, run)
	return nil
}

func (d *sahteTurDeposu) ForTarget(_ context.Context, _, _, _ string) (
	*domain.ChannelPullRun, error) {
	return nil, nil
}

// sahteVaryantKodlari, Katalog'un kod aramasını taklit eder.
type sahteVaryantKodlari struct {
	eslesmeler []application.CatalogVariantMatch
	hata       error
	cagri      int
}

func (v *sahteVaryantKodlari) FindByCodes(_ context.Context, _ string,
	_ []string) ([]application.CatalogVariantMatch, error) {

	v.cagri++
	if v.hata != nil {
		return nil, v.hata
	}
	return v.eslesmeler, nil
}

// sahteKimlikUretici, sırayla kimlik üretir.
type sahteKimlikUretici struct{ n int }

func (u *sahteKimlikUretici) NewID() string {
	u.n++
	return "id-" + strings.Repeat("x", u.n)
}

// kurulum, çekme işini sahte parçalarla kurar.
type kurulum struct {
	handler  *command.PullChannelListingsHandler
	katalog  *sahteKanalKatalogu
	kutu     *sahteGelenKutusu
	turlar   *sahteTurDeposu
	varyant  *sahteVaryantKodlari
	yayinlar *sahteYayinDeposu
}

const (
	firmaID   = "11111111-1111-1111-1111-111111111111"
	magazaID  = "22222222-2222-2222-2222-222222222222"
	testKanal = "trendyol"
)

func kur(t *testing.T, kayitlar []application.ChannelListingRecord,
	eslesmeler []application.CatalogVariantMatch) kurulum {

	t.Helper()

	k := kurulum{
		katalog: &sahteKanalKatalogu{
			kanal: testKanal, kayitlar: kayitlar,
		},
		kutu:     &sahteGelenKutusu{},
		turlar:   &sahteTurDeposu{},
		varyant:  &sahteVaryantKodlari{eslesmeler: eslesmeler},
		yayinlar: &sahteYayinDeposu{},
	}
	k.handler = command.NewPullChannelListingsHandler(
		sahteBaglantilar{
			firma: firmaID,
			liste: []application.MarketplaceConnection{
				{PartnerID: magazaID, Channel: testKanal},
			},
		},
		sahteKimlik{},
		[]application.ChannelListingCatalog{k.katalog},
		k.yayinlar, k.kutu, k.turlar, k.varyant,
		&sahteKimlikUretici{})
	return k
}

// kayit, tek bir pazaryeri ilanı üretir.
func kayit(barkod, sku string) application.ChannelListingRecord {
	return application.ChannelListingRecord{
		ExternalKey: barkod,
		ExternalID:  barkod,
		Barcode:     barkod,
		MerchantSKU: sku,
		Title:       "Pazaryeri başlığı",
		Status:      "onSale",
	}
}

// ── Testler ───────────────────────────────────────────────────────────

// BİZDE KARŞILIĞI OLMAYAN İLAN GELEN KUTUSUNA YAZILIYOR.
//
// Bu testin kırılması, change 20 · 11'in bütün sebebinin kaybolması
// demek: pazaryerinde duran ilanlar hiçbir ekranda görünmez ve
// kullanıcı onları bizde yeniden açmaya kalkar.
func TestCekmeBizdeOlmayanIlaniKaydediyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
		kayit("8690000000002", "SKU-2"),
	}, nil)

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.kutu.yazilan) != 2 {
		t.Fatalf("yazılan ilan %d, 2 bekleniyordu", len(k.kutu.yazilan))
	}

	u := k.kutu.yazilan[0]
	if u.SellerID != firmaID {
		t.Errorf("satıcı %q, firma kimliği bekleniyordu", u.SellerID)
	}
	// HEDEF SATICI ÇEKİLDİĞİ HESAPTAN: ilan o mağazada duruyor.
	if u.TargetPartnerID != magazaID {
		t.Errorf("hedef satıcı %q", u.TargetPartnerID)
	}
	// HAM STATÜ VE BAŞLIK ÇEVRİLMİYOR (ADR-0054 §1).
	if u.ExternalStatus != "onSale" {
		t.Errorf("ham statü %q, onSale bekleniyordu", u.ExternalStatus)
	}
	if u.ListingTitle != "Pazaryeri başlığı" {
		t.Errorf("başlık %q", u.ListingTitle)
	}
}

// BİZDE ZATEN BAĞLI İLAN GELEN KUTUSUNA YAZILMIYOR.
//
// Yazılsaydı aynı ilan iki listede birden görünür, kullanıcı bağlı
// olanı bir daha bağlamaya çalışırdı.
func TestCekmeZatenBagliIlaniAtliyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
		kayit("8690000000002", "SKU-2"),
	}, nil)
	// BARKODLA EŞLEŞME.
	k.yayinlar.kodlar = map[string]struct{}{
		"8690000000001": {},
	}

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.kutu.yazilan) != 1 {
		t.Fatalf("yazılan ilan %d, 1 bekleniyordu: %+v",
			len(k.kutu.yazilan), k.kutu.yazilan)
	}
	if k.kutu.yazilan[0].Barcode != "8690000000002" {
		t.Errorf("yanlış ilan yazıldı: %q", k.kutu.yazilan[0].Barcode)
	}
}

// SATICI KODUYLA DA EŞLEŞİYOR.
//
// Yalnız barkoda bakılsaydı, barkodsuz açılmış (yalnız satıcı kodu
// olan) ilanlar her turda yeniden gelen kutusuna yazılırdı.
func TestCekmeSaticiKoduylaDaAtliyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("", "SKU-1"),
	}, nil)
	k.yayinlar.kodlar = map[string]struct{}{"SKU-1": {}}

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.kutu.yazilan) != 0 {
		t.Errorf("satıcı koduyla bağlı ilan yazıldı: %+v",
			k.kutu.yazilan)
	}
}

// OTOMATİK EŞLEŞME ADAY ÜRETİYOR AMA BAĞLAMIYOR (change 20 · 11.3).
//
// BU TESTİN KIRILMASI EN PAHALI HATA: otomatik bağlanan yanlış ilan,
// yanlış ürünün stoğunu pazaryerine yazıyor. Aday olarak gösterilip
// kullanıcı onaylamadan bağ KURULMAMALI.
func TestOtomatikEslesmeAdayUretiyorBaglamiyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
	}, []application.CatalogVariantMatch{{
		ProductID: "urun-1", VariantID: "varyant-1",
		Barcode: "8690000000001", MerchantSKU: "SKU-1",
	}})

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.kutu.yazilan) != 1 {
		t.Fatalf("yazılan ilan %d, 1 bekleniyordu", len(k.kutu.yazilan))
	}

	u := k.kutu.yazilan[0]
	// ADAY VAR.
	if u.CandidateProductID != "urun-1" ||
		u.CandidateVariantID != "varyant-1" {
		t.Errorf("aday kurulmadı: %+v", u)
	}
	// BARKOD TUTTU: kullanıcı "neden bu ürün öneriliyor" sorusunun
	// cevabını bu alandan okuyor.
	if u.CandidateSource != domain.CandidateByBarcode {
		t.Errorf("aday kaynağı %q, barcode bekleniyordu",
			u.CandidateSource)
	}
	// ⚠ BAĞ KURULMADI: satır hâlâ GELEN KUTUSUNDA. Bağlansaydı
	// yayın deposuna yazılırdı ve o yol bu işte hiç çağrılmıyor.
	if !u.HasCandidate() {
		t.Error("aday işaretlenmedi")
	}
}

// AYNI KOD İKİ VARYANTA DÜŞERSE ADAY GÖSTERİLMİYOR.
//
// Barkod bizde yalnız ÜRÜN İÇİNDE tekil, kurulum genelinde değil: aynı
// malı iki ayrı adla satan iki ürün aynı barkodu taşıyabiliyor.
// Rastgele birini önermek, kullanıcıyı yanlış onaya yönlendirmek
// olurdu.
func TestBelirsizEslesmeAdayUretmiyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
	}, []application.CatalogVariantMatch{
		{ProductID: "urun-1", VariantID: "varyant-1",
			Barcode: "8690000000001"},
		{ProductID: "urun-2", VariantID: "varyant-2",
			Barcode: "8690000000001"},
	})

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	u := k.kutu.yazilan[0]
	if u.HasCandidate() {
		t.Errorf("belirsiz eşleşmede aday gösterildi: %+v", u)
	}
}

// SATICI KODU EŞLEŞMESİ DE ADAY ÜRETİYOR — BARKODDAN SONRA.
//
// Barkod ürünün evrensel kimliği, satıcı kodu bizim kendi kodumuz;
// ikisi farklı ürünü gösterirse barkod kazanıyor.
func TestSaticiKoduEslesmesiAdayUretiyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		// BARKOD BİZDE YOK, satıcı kodu var.
		kayit("8699999999999", "SKU-1"),
	}, []application.CatalogVariantMatch{{
		ProductID: "urun-1", VariantID: "varyant-1",
		MerchantSKU: "SKU-1",
	}})

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	u := k.kutu.yazilan[0]
	if u.CandidateVariantID != "varyant-1" {
		t.Fatalf("aday kurulmadı: %+v", u)
	}
	if u.CandidateSource != domain.CandidateByMerchantSKU {
		t.Errorf("aday kaynağı %q, merchant_sku bekleniyordu",
			u.CandidateSource)
	}
}

// ADAY ARAMASI TEK ÇAĞRIDA: ilan başına sorgu açılmıyor.
//
// Yüz satırlık bir öbek iki yüz çağrı ederdi.
func TestAdayAramasiTekCagrida(t *testing.T) {
	kayitlar := make([]application.ChannelListingRecord, 0, 10)
	for i := 0; i < 10; i++ {
		kayitlar = append(kayitlar,
			kayit("869000000000"+string(rune('0'+i)), "SKU"))
	}
	k := kur(t, kayitlar, nil)

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if k.varyant.cagri != 1 {
		t.Errorf("aday araması %d kez çağrıldı, 1 bekleniyordu",
			k.varyant.cagri)
	}
}

// ÇEKME BAŞARISIZ OLUNCA TUR KAYDINA HAM HATA YAZILIYOR.
//
// Ekran boş listenin sebebini buradan okuyor: "mağazada ilan yok" ile
// "ilanlar çekilemedi" kullanıcıya farklı şey söylüyor.
func TestBasarisizCekmeHamHataYaziyor(t *testing.T) {
	k := kur(t, nil, nil)
	k.katalog.hata = errors.New(
		"pazarama ilan listesi 401: invalid_token · " +
			"Oturum bilgileriniz alınamadı.")

	err := k.handler.Handle(context.Background())
	if err == nil {
		t.Fatal("çekme hatası yukarı taşınmadı")
	}

	if len(k.turlar.turlar) != 1 {
		t.Fatalf("tur kaydı %d, 1 bekleniyordu", len(k.turlar.turlar))
	}
	run := k.turlar.turlar[0]
	if run.Succeeded() {
		t.Error("başarısız tur başarılı sayıldı")
	}
	// HAM METİN: pazaryerinin kendi cevabı çevrilmeden duruyor
	// (ADR-0054 §1, §4).
	if !strings.Contains(run.LastError, "invalid_token") ||
		!strings.Contains(run.LastError, "Oturum bilgileriniz") {
		t.Errorf("hata metni çevrilmiş ya da kaybolmuş: %q",
			run.LastError)
	}
	// ⚠ İLANLAR SİLİNMEDİ: bu iş hiçbir yerde toplu silme yapmıyor.
	if len(k.kutu.yazilan) != 0 {
		t.Errorf("başarısız tur ilan yazdı: %+v", k.kutu.yazilan)
	}
}

// BAŞARILI TURDA HATA BOŞ VE OKUNAN SAYISI YAZILI.
func TestBasariliTurSayiYaziyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
		kayit("8690000000002", "SKU-2"),
	}, nil)

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.turlar.turlar) != 1 {
		t.Fatalf("tur kaydı %d", len(k.turlar.turlar))
	}
	run := k.turlar.turlar[0]
	if !run.Succeeded() {
		t.Errorf("başarılı tur hata taşıyor: %q", run.LastError)
	}
	if run.ListingCount != 2 {
		t.Errorf("okunan ilan %d, 2 bekleniyordu", run.ListingCount)
	}
}

// SAYFALAMA YARIDA KALSA DA OKUNANLAR YAZILIYOR.
//
// İlk sayfası gelip ikincisi düşen bir mağazada o sayfayı atmanın
// karşılığı yok; eksik olan bir sonraki turda zaten yeniden okunuyor.
func TestYaridaKalanCekmeOkunanlariYaziyor(t *testing.T) {
	kayitlar := []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
		kayit("8690000000002", "SKU-2"),
		kayit("8690000000003", "SKU-3"),
	}
	k := kur(t, kayitlar, nil)
	k.katalog.kesmeNoktasi = 2

	if err := k.handler.Handle(context.Background()); err == nil {
		t.Fatal("yarıda kalan çekme hata döndürmedi")
	}
	if len(k.kutu.yazilan) != 2 {
		t.Errorf("yazılan ilan %d, 2 bekleniyordu: %+v",
			len(k.kutu.yazilan), k.kutu.yazilan)
	}
}

// ADAPTÖRÜ OLMAYAN KANAL TURU DURDURMUYOR.
//
// Bağlantı var ama o pazaryerinin ilan okuma kodu henüz yazılmamış
// olabilir. Hata yazmak, kullanıcıya düzeltemeyeceği bir şey söylemek
// olurdu.
func TestAdaptoruOlmayanKanalAtlaniyor(t *testing.T) {
	kutu := &sahteGelenKutusu{}
	h := command.NewPullChannelListingsHandler(
		sahteBaglantilar{
			firma: firmaID,
			liste: []application.MarketplaceConnection{
				{PartnerID: magazaID, Channel: "ideasoft"},
			},
		},
		sahteKimlik{},
		[]application.ChannelListingCatalog{
			&sahteKanalKatalogu{kanal: testKanal},
		},
		&sahteYayinDeposu{}, kutu, &sahteTurDeposu{},
		&sahteVaryantKodlari{}, &sahteKimlikUretici{})

	if err := h.Handle(context.Background()); err != nil {
		t.Fatalf("tanınmayan kanal hata verdi: %v", err)
	}
	if len(kutu.yazilan) != 0 {
		t.Errorf("tanınmayan kanaldan ilan yazıldı: %+v", kutu.yazilan)
	}
}

// KATALOG'A ULAŞILAMAZSA TUR DURUYOR.
//
// Bütün öbek adaysız yazılsaydı kullanıcı "hiçbiri eşleşmemiş" diye
// okurdu — oysa eşleşme denenmedi bile. Sessiz yanlış bilgi, bir turun
// gecikmesinden kötü.
func TestAdayAramasiDusunceTurDuruyor(t *testing.T) {
	k := kur(t, []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
	}, nil)
	k.varyant.hata = errors.New("katalog okunamadı")

	if err := k.handler.Handle(context.Background()); err == nil {
		t.Fatal("katalog hatası yutuldu")
	}
	if len(k.kutu.yazilan) != 0 {
		t.Errorf("aday aranamazken ilan yazıldı: %+v", k.kutu.yazilan)
	}
}

// GÖRSEL ADRESİ SATIRA TAŞINIYOR.
//
// İLK CANLI ÇALIŞTIRMADA ÇIKTI: adaptörler görseli doğru okuyordu
// (Trendyol `images[].url`, n11 `imageUrls[]`) ama çekme işi onu gelen
// kutusu satırına KOPYALAMIYORDU ve on bin ilanın tamamı görselsiz
// kaydedilmişti. Ekranın görsel kolonu baştan sona boş kalıyordu.
func TestCekmeGorselAdresiniTasiyor(t *testing.T) {
	kayitlar := []application.ChannelListingRecord{
		kayit("8690000000001", "SKU-1"),
	}
	kayitlar[0].ImageURL = "https://cdn.ornek/1_org_zoom.jpg"

	k := kur(t, kayitlar, nil)

	if err := k.handler.Handle(context.Background()); err != nil {
		t.Fatalf("çekme hatası: %v", err)
	}
	if len(k.kutu.yazilan) != 1 {
		t.Fatalf("yazılan ilan %d", len(k.kutu.yazilan))
	}
	if k.kutu.yazilan[0].ImageURL != "https://cdn.ornek/1_org_zoom.jpg" {
		t.Errorf("görsel adresi %q, taşınması bekleniyordu",
			k.kutu.yazilan[0].ImageURL)
	}
}
