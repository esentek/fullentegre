// ROL:     DOMAIN
//          İlan kimliği testleri: hedef satıcının anahtarın parçası
//          olduğu doğrulanıyor (change 20 · 3.5).
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"fullentegre/modules/listing/internal/domain"
)

// publication, testte kısa yoldan ilan kurar.
func publication(t *testing.T, id, variantID, channel,
	partnerID string) domain.ChannelPublication {
	t.Helper()

	p, err := domain.NewChannelPublication(id, "satici-1", variantID,
		channel)
	if err != nil {
		t.Fatalf("ilan kurulamadı: %v", err)
	}
	p.TargetPartnerID = partnerID
	return *p
}

// AYNI VARYANT × KANAL İÇİN İKİ SATICININ İLANI AYRI.
//
// ESKİ ŞEMANIN HATASI BUYDU: anahtar (varyant, kanal) idi, satıcı yoktu.
// Aynı varyantı iki satıcı kendi mağazasında satıyorsa ikisi tek satırı
// paylaşıyordu; birinin pazaryeri kimliği ötekinin üstüne yazıyordu.
func TestTwoSellersListingsDoNotOverwrite(t *testing.T) {
	t.Parallel()

	const (
		variantID = "varyant-1"
		kanal     = "trendyol"
		saticiA   = "ortak-a"
		saticiB   = "ortak-b"
	)

	ilanlar := []domain.ChannelPublication{
		publication(t, "ilan-a", variantID, kanal, saticiA),
		publication(t, "ilan-b", variantID, kanal, saticiB),
	}

	// ANAHTARLAR AYRI: aynı varyant ve aynı kanal olmasına rağmen.
	if ilanlar[0].Key() == ilanlar[1].Key() {
		t.Fatal("iki satıcının ilanı aynı anahtarı taşıyor")
	}

	bulunanA := domain.FindPublication(ilanlar, domain.PublicationKey{
		VariantID: variantID, Channel: kanal, TargetPartnerID: saticiA,
	})
	bulunanB := domain.FindPublication(ilanlar, domain.PublicationKey{
		VariantID: variantID, Channel: kanal, TargetPartnerID: saticiB,
	})
	if bulunanA == nil || bulunanB == nil {
		t.Fatal("ilanlardan biri bulunamadı")
	}
	if bulunanA.ID != "ilan-a" || bulunanB.ID != "ilan-b" {
		t.Fatalf("yanlış ilan döndü: %q ve %q", bulunanA.ID, bulunanB.ID)
	}

	simdi := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	bulunanA.MarkExternalState("TY-A", "approved", "", nil, nil, nil, simdi)
	bulunanB.MarkExternalState("TY-B", "pendingApproval", "",
		[]string{"Marka onayı bekleniyor"}, nil, nil, simdi)

	// BİRİNİN DURUMU ÖTEKİNİ DEĞİŞTİRMEDİ.
	if ilanlar[0].ExternalID != "TY-A" {
		t.Errorf("birinci ilanın kimliği %q", ilanlar[0].ExternalID)
	}
	if ilanlar[1].ExternalID != "TY-B" {
		t.Errorf("ikinci ilanın kimliği %q", ilanlar[1].ExternalID)
	}
	if ilanlar[0].ExternalStatus != "approved" {
		t.Errorf("birinci ilanın statüsü %q", ilanlar[0].ExternalStatus)
	}
	if ilanlar[1].ExternalStatus != "pendingApproval" {
		t.Errorf("ikinci ilanın statüsü %q", ilanlar[1].ExternalStatus)
	}
	if ilanlar[0].LastError != "" {
		t.Errorf("birinci ilana hata metni bulaştı: %q",
			ilanlar[0].LastError)
	}
}

// HEDEF SATICISI FARKLI OLAN İLAN BULUNMUYOR.
//
// Yalnız varyant ve kanala bakılsaydı başka bir satıcının ilanı dönerdi
// ve o satıra yazmak başkasının verisini ezerdi (ADR-0036, kayıt
// sahipliği).
func TestFindPublicationRequiresTargetPartner(t *testing.T) {
	t.Parallel()

	ilanlar := []domain.ChannelPublication{
		publication(t, "ilan-a", "varyant-1", "trendyol", "ortak-a"),
	}

	bulunan := domain.FindPublication(ilanlar, domain.PublicationKey{
		VariantID:       "varyant-1",
		Channel:         "trendyol",
		TargetPartnerID: "ortak-b",
	})
	if bulunan != nil {
		t.Fatalf("başka satıcının ilanı döndü: %q", bulunan.ID)
	}
}

// KİMLİK BOŞ GELİRSE ESKİSİ KORUNUYOR.
//
// Bazı uçlar statüyü verip pazaryeri kimliğini vermiyor. Boş değeri
// yazmak ilanı güncellenemez hâle getirirdi.
func TestMarkExternalStateKeepsIDWhenAbsent(t *testing.T) {
	t.Parallel()

	p := publication(t, "ilan-a", "varyant-1", "trendyol", "ortak-a")
	simdi := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	p.MarkExternalState("TY-1", "approved", "", nil, nil,
		[]byte(`{"a":1}`), simdi)
	p.MarkExternalState("", "archived", "", nil, nil, nil,
		simdi.Add(time.Hour))

	if p.ExternalID != "TY-1" {
		t.Errorf("pazaryeri kimliği %q, korunması gerekiyordu",
			p.ExternalID)
	}
	if p.ExternalStatus != "archived" {
		t.Errorf("statü %q", p.ExternalStatus)
	}
	// HAM CEVAP DA BOŞ GELİNCE KORUNUYOR: elde olanı atmanın faydası
	// yok.
	if string(p.RawState) != `{"a":1}` {
		t.Errorf("ham cevap %q", string(p.RawState))
	}
	if p.ExternalStatusAt == nil ||
		!p.ExternalStatusAt.Equal(simdi.Add(time.Hour)) {
		t.Errorf("statü okunma anı %v", p.ExternalStatusAt)
	}
}

// ── Kanal yayını ──────────────────────────────────────────────────────────

// ORTAK DEĞER DEĞİŞİNCE TÜRETİLMİŞ ALAN YENİLENİYOR.
func TestChannelPublicationRefreshesDerivedField(t *testing.T) {
	t.Parallel()

	p, err := domain.NewChannelPublication("p1", sellerID, "v1", "trendyol")
	if err != nil {
		t.Fatalf("kanal yayını kurulamadı: %v", err)
	}

	p.ApplyDerived(domain.ChannelFieldValues{Barcode: "8690000000001_TY"})
	if p.Values.Barcode != "8690000000001_TY" {
		t.Fatalf("türetilmiş barkod yazılmadı: %q", p.Values.Barcode)
	}

	p.ApplyDerived(domain.ChannelFieldValues{Barcode: "8690000000002_TY"})
	if p.Values.Barcode != "8690000000002_TY" {
		t.Fatalf("türetilmiş barkod yenilenmedi: %q", p.Values.Barcode)
	}
}

// ELLE YAZILAN ALAN KORUNUYOR.
//
// Bu testin kırılması, kullanıcının düzeltmesinin sessizce geri alınması
// demek: ortak barkodu değiştirdiğinde o kanal için elle yazdığı değer
// yok olur ve bunu ancak kanal panelinde fark eder.
func TestChannelPublicationKeepsOverriddenField(t *testing.T) {
	t.Parallel()

	p, _ := domain.NewChannelPublication("p1", sellerID, "v1", "hepsiburada")
	p.OverrideBarcode("0000000444554")

	p.ApplyDerived(domain.ChannelFieldValues{Barcode: "8690000000002"})

	if p.Values.Barcode != "0000000444554" {
		t.Fatalf("elle yazılan barkod ezildi: %q", p.Values.Barcode)
	}
	if !p.Overridden.Barcode {
		t.Fatalf("elle yazılmış işareti düştü")
	}
}

// İŞARET KALDIRILINCA ALAN YENİDEN TÜRETİLİYOR.
//
// Kullanıcı "ortak değere dön" diyebiliyor.
func TestChannelPublicationClearOverrideRestoresDerivation(t *testing.T) {
	t.Parallel()

	p, _ := domain.NewChannelPublication("p1", sellerID, "v1", "n11")
	p.OverrideBarcode("elle")
	p.ClearOverride(domain.ChannelFieldBarcode)

	p.ApplyDerived(domain.ChannelFieldValues{Barcode: "turetilmis"})
	if p.Values.Barcode != "turetilmis" {
		t.Fatalf("işaret kaldırıldığı hâlde türetilmedi: %q", p.Values.Barcode)
	}
}

// DEĞİŞEN ALANLAR NOT OLARAK DÖNÜYOR, aynı kalanlar dönmüyor.
//
// Bu testin kırılması SESSİZ KIRPMA demek: kullanıcı gönderdiğini sandığı
// şeyden başkasının gittiğini ancak kanal panelinde fark eder.
func TestDiffChannelValuesReportsOnlyChangedFields(t *testing.T) {
	t.Parallel()

	common := domain.ChannelFieldValues{
		Barcode: "444554", MerchantSKU: "54445",
	}
	applied := domain.ChannelFieldValues{
		Barcode: "0000000444554", MerchantSKU: "54445",
	}

	notices := domain.DiffChannelValues(common, applied,
		map[domain.ChannelField]string{
			domain.ChannelFieldBarcode: "on üç haneye tamamlandı",
		})

	if len(notices) != 1 {
		t.Fatalf("not sayısı %d, 1 bekleniyordu: %#v", len(notices), notices)
	}
	if notices[0].Field != domain.ChannelFieldBarcode {
		t.Fatalf("yanlış alan bildirildi: %s", notices[0].Field)
	}
	if notices[0].Original != "444554" ||
		notices[0].Applied != "0000000444554" {
		t.Fatalf("not değerleri yanlış: %#v", notices[0])
	}
	if notices[0].Reason == "" {
		t.Fatalf("değişikliğin sebebi boş")
	}
}

// ── Kanal öznitelikleri ───────────────────────────────────────────────────

// ZORUNLU ÖZNİTELİKLER ÜSTE DİZİLİYOR.
//
// Bir kanalın opsiyonel listesi otuzdan fazla alan olabiliyor; zorunlular
// aşağı düşerse kullanıcı neyin eksik olduğunu göremiyor.
func TestSortChannelAttributesPutsRequiredFirst(t *testing.T) {
	t.Parallel()

	sorted := domain.SortChannelAttributes([]domain.ChannelAttribute{
		{Name: "Koleksiyon", DisplayOrder: 1},
		{Name: "Cinsiyet", Required: true, DisplayOrder: 9},
	})
	if !sorted[0].Required {
		t.Fatalf("zorunlu alan üste gelmedi: %s", sorted[0].Name)
	}
}

// ZORUNLU ÖZNİTELİK EKSİKSE REDDEDİLİYOR.
func TestAttributeValuesRejectMissingRequired(t *testing.T) {
	t.Parallel()

	attrs := []domain.ChannelAttribute{
		{AttributeExternalID: "47", Name: "Renk", Required: true},
	}
	err := domain.ValidateAttributeValues("trendyol", attrs, nil, nil)
	if err == nil {
		t.Fatalf("zorunlu öznitelik eksikken kabul edildi")
	}
}

// VARYANT YAPAN ÖZNİTELİK HER VARYANT İÇİN AYRI ARANIYOR.
//
// Bu testin kırılması, bir varyantın bedeni dolu ötekinin boşken ürünün
// gönderime hazır sayılması demek. Kanal o varyantı reddeder ve ürünün
// yalnız bir kısmı yayına çıkar.
func TestAttributeValuesRequireEveryVariantForAxis(t *testing.T) {
	t.Parallel()

	attrs := []domain.ChannelAttribute{
		{AttributeExternalID: "293", Name: "Beden",
			Required: true, VariantAxis: true},
	}
	values := []domain.ChannelAttributeValue{
		{AttributeExternalID: "293", VariantID: "v1", ValueExternalID: "38"},
	}

	err := domain.ValidateAttributeValues("trendyol", attrs,
		[]string{"v1", "v2"}, values)
	if err == nil {
		t.Fatalf("bir varyantın bedeni eksikken kabul edildi")
	}

	values = append(values, domain.ChannelAttributeValue{
		AttributeExternalID: "293", VariantID: "v2", ValueExternalID: "39",
	})
	if err := domain.ValidateAttributeValues("trendyol", attrs,
		[]string{"v1", "v2"}, values); err != nil {
		t.Fatalf("iki varyant da doluyken reddedildi: %v", err)
	}
}

// SERBEST METNE KAPALI ÖZNİTELİĞE METİN YAZILAMIYOR.
//
// Bir kanalda serbest metin kaçışı HİÇ YOK: değer listede bulunamazsa
// ürün o kanala gönderilemiyor. Metni kabul edip göndermek, kanalın
// reddettiği bir isteği hazırlamak olurdu.
func TestAttributeValuesRejectCustomWhenNotAllowed(t *testing.T) {
	t.Parallel()

	attrs := []domain.ChannelAttribute{
		{AttributeExternalID: "c1", Name: "Renk", AllowsCustomValue: false},
	}
	values := []domain.ChannelAttributeValue{
		{AttributeExternalID: "c1", ValueText: "Kırmızı"},
	}
	if err := domain.ValidateAttributeValues("pazarama", attrs,
		nil, values); err == nil {
		t.Fatalf("serbest metne kapalı alanda metin kabul edildi")
	}
}

// ── Aktarım şablonu ───────────────────────────────────────────────────────

// SATICISIZ ŞABLON REDDEDİLİYOR.
//
// Şablon satıcı × kanal başına: her satıcının kendi kanal panelindeki
// depo adresi ve kargo anlaşması farklı. Satıcısız şablon hangi depodan
// çıkacağını söyleyemiyor.
func TestTransferTemplateRequiresPartner(t *testing.T) {
	t.Parallel()

	_, err := domain.NewTransferTemplate(domain.NewTransferTemplateRequest{
		ID: "t1", SellerID: sellerID, Channel: "trendyol", Name: "Standart",
	})
	if err == nil {
		t.Fatalf("satıcısız şablon kabul edildi")
	}
}

// ŞABLONU OLMAYAN HEDEF GÖNDERİME HAZIR SAYILMIYOR.
func TestChannelTargetWithoutTemplateIsRejected(t *testing.T) {
	t.Parallel()

	targets := []domain.ChannelTarget{
		{Channel: "trendyol", TargetPartnerID: "satici-1"},
	}
	if err := domain.ValidateTargets(targets); err == nil {
		t.Fatalf("şablonsuz hedef kabul edildi")
	}
}
