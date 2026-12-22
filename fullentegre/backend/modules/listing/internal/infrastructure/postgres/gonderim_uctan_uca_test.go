// ROL:     DRIVEN ADAPTER
//          Ürün gönderim boru hattının gerçek PostgreSQL ile uçtan uca
//          testi (change 20 · 9.1–9.3).
//
//          PAZARYERİ SAHTE, VERİTABANI GERÇEK: sınanan şey işin
//          kuyruğa yazılması, gönderilmesi, sonucun ilana işlenmesi ve
//          bağın ürün güncellemesinden sağ çıkması. Pazaryerinin kendi
//          davranışı adaptör testlerinde sahte sunucuya karşı
//          sınanıyor.
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/domain"
	"fullentegre/modules/listing/internal/infrastructure/gateway"
	"fullentegre/modules/listing/internal/infrastructure/postgres"
)

// ── Sahte pazaryeri ────────────────────────────────────────────────────

// sahteSaat, testin kendi ilerlettiği saat.
type sahteSaat struct{ now time.Time }

func (c *sahteSaat) Now() time.Time { return c.now }

// sahteYayinci, ürünü "gönderen" sahte adaptör.
type sahteYayinci struct {
	kanal   string
	anahtar string

	// gonderilen, son isteğin kopyası. Hangi barkodun gittiği buradan
	// okunuyor.
	gonderilen  *application.ChannelPublishRequest
	cagriSayisi int
}

func (y *sahteYayinci) Channel() string         { return y.kanal }
func (y *sahteYayinci) MaxItemsPerRequest() int { return 0 }

func (y *sahteYayinci) Publish(_ context.Context, _ map[string]string,
	req application.ChannelPublishRequest) (
	*application.DispatchHandle, error) {

	y.cagriSayisi++
	kopya := req
	y.gonderilen = &kopya
	return &application.DispatchHandle{TrackingKey: y.anahtar}, nil
}

// sahteSonuc, takip anahtarıyla sonucu "söyleyen" sahte adaptör.
type sahteSonuc struct {
	kanal string
	sonuc *application.DispatchResult
}

func (r *sahteSonuc) Channel() string               { return r.kanal }
func (r *sahteSonuc) TrackingWindow() time.Duration { return 4 * time.Hour }

func (r *sahteSonuc) ReadResult(_ context.Context, _ map[string]string,
	_ string) (*application.DispatchResult, error) {
	return r.sonuc, nil
}

// sahteIlan, ürünü kendi kodumuzla "soran" sahte adaptör.
type sahteIlan struct {
	kanal   string
	ilanlar map[string]*application.ListingState

	sorulan []string
}

func (l *sahteIlan) Channel() string { return l.kanal }

func (l *sahteIlan) ReadByCode(_ context.Context, _ map[string]string,
	barkod, _ string) (*application.ListingState, error) {

	l.sorulan = append(l.sorulan, barkod)
	return l.ilanlar[barkod], nil
}

// sahteKimlik, SATICI BAZINDA kimlik veren port'un sahtesi.
//
// Gönderim hedef satıcının anahtarıyla gidiyor: ilan satıcıya ait
// (ADR-0048) ve yanlış hesapla gönderilen ürün başka bir mağazada
// açılıyor.
type sahteKimlik struct{}

func (sahteKimlik) ForPartner(context.Context, string, string) (
	map[string]string, error) {
	return map[string]string{"api_key": "k"}, nil
}

// ── Zemin ──────────────────────────────────────────────────────────────

// gonderimZemini, boru hattı testlerinin ortak kurulumu.
type gonderimZemini struct {
	channelScenario

	dispatches *postgres.ProductDispatchRepo

	// products, Listeleme'nin Katalog köprüsü. Üretimdeki yolun aynısı
	// (ADR-0055 §2).
	products *gateway.CatalogProducts

	saat *sahteSaat
}

func setupGonderimZemini(t *testing.T) gonderimZemini {
	t.Helper()
	s := setupChannelScenario(t)
	return gonderimZemini{
		channelScenario: s,
		dispatches:      postgres.NewProductDispatchRepo(s.pool.Pool),
		products:        gateway.NewCatalogProducts(s.katalog.module),
		saat: &sahteSaat{
			now: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		},
	}
}

// gonderici, bir tur gönderim işini koşacak handler'ı kurar.
func (z gonderimZemini) gonderici(
	yayincilar []application.ChannelProductPublisher,
	ilanlar []application.ChannelListingReader,
) *command.DispatchProductsHandler {

	return command.NewDispatchProductsHandler(
		z.dispatches, z.products, z.publications, z.targets, z.values,
		z.templates, sahteKimlik{}, yayincilar, ilanlar, nil, z.saat)
}

// sonucOkuyucu, sonuç turunu koşacak handler'ı kurar.
func (z gonderimZemini) sonucOkuyucu(
	okuyucular []application.ChannelDispatchResultReader,
) *command.ReadDispatchResultsHandler {

	return command.NewReadDispatchResultsHandler(z.dispatches,
		z.publications, sahteKimlik{}, okuyucular, z.saat)
}

// kurulumYaz, ürünü iki kanala kurar ve gönderim işlerini açar.
// ŞABLON KİMLİKLERİNİ GERİ VERİYOR: aynı satıcının aynı kanalda ikinci
// kez aynı adda şablonu olamıyor, bu yüzden kurulum tekrar
// kaydedilirken var olan şablon yeniden kullanılıyor.
func (z gonderimZemini) kurulumYaz(t *testing.T, productID string,
	kanallar ...string) map[string]string {
	t.Helper()

	sablonlar := map[string]string{}
	hedefler := make([]command.ChannelTargetInput, 0, len(kanallar))
	for i, k := range kanallar {
		sablonlar[k] = z.template(t, k, partnerA)
		hedefler = append(hedefler, command.ChannelTargetInput{
			Channel:                   k,
			TargetPartnerID:           partnerA,
			TemplateID:                sablonlar[k],
			ChannelCategoryExternalID: string(rune('1' + i)),
		})
	}

	if _, err := z.saveChannels.Handle(context.Background(),
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			// GÖNDERİM İSTENİYOR: iş kayıtla AYNI İŞLEMDE açılıyor.
			Dispatch: true,
			Targets:  hedefler,
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}
	return sablonlar
}

// ── 9.1 · Gönderim, takip anahtarı ve sonucun işlenmesi ────────────────

// ÜRÜN İKİ KANALA GÖNDERİLİYOR, SONUÇ İLANA İŞLENİYOR.
//
// Bu testin kırılması, kullanıcının "pazaryerine gönder" dediği ürünün
// sessizce hiç gitmemesi ya da sonucun ekrana hiç yansımaması demek.
func TestEndToEndDispatchWritesTrackingKeyAndResult(t *testing.T) {
	z := setupGonderimZemini(t)
	ctx := context.Background()

	productID := z.threeVariantProduct(t)
	z.kurulumYaz(t, productID, "trendyol", "hepsiburada")

	// İŞ KAYITLA AYNI İŞLEMDE AÇILDI (change 20 · 6.1).
	isler, err := z.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("gönderim işleri okunamadı: %v", err)
	}
	if len(isler) != 2 {
		t.Fatalf("%d gönderim işi açıldı, 2 bekleniyordu", len(isler))
	}
	for _, is := range isler {
		if is.Status != domain.DispatchPending {
			t.Errorf("%s işi %q durumunda açıldı", is.Channel, is.Status)
		}
	}

	// GÖNDERİM TURU.
	ty := &sahteYayinci{kanal: "trendyol", anahtar: "batch-ty"}
	hb := &sahteYayinci{kanal: "hepsiburada", anahtar: "izleme-hb"}
	tyIlan := &sahteIlan{kanal: "trendyol"}
	hbIlan := &sahteIlan{kanal: "hepsiburada"}

	if err := z.gonderici(
		[]application.ChannelProductPublisher{ty, hb},
		[]application.ChannelListingReader{tyIlan, hbIlan}).
		Handle(ctx); err != nil {
		t.Fatalf("gönderim turu düştü: %v", err)
	}

	if ty.cagriSayisi != 1 || hb.cagriSayisi != 1 {
		t.Fatalf("gönderim sayıları: trendyol=%d hepsiburada=%d",
			ty.cagriSayisi, hb.cagriSayisi)
	}

	// ÜÇ VARYANT DA TEK İSTEKTE GİTTİ (ADR-0053 §2): ayrı
	// gönderilirse pazaryerinde ilan kartları bölünüyor.
	if len(ty.gonderilen.Variants) != 3 {
		t.Errorf("trendyol'a %d varyant gönderildi, 3 bekleniyordu",
			len(ty.gonderilen.Variants))
	}

	// TAKİP ANAHTARI YAZILDI.
	isler, err = z.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("gönderim işleri okunamadı: %v", err)
	}
	anahtarlar := map[string]string{}
	for _, is := range isler {
		anahtarlar[is.Channel] = is.TrackingKey
		if is.Status != domain.DispatchSent {
			t.Errorf("%s işi %q durumunda", is.Channel, is.Status)
		}
		if is.TrackingTakenAt == nil {
			t.Errorf("%s işinde anahtarın alınma anı yok", is.Channel)
		}
	}
	if anahtarlar["trendyol"] != "batch-ty" {
		t.Errorf("trendyol anahtarı %q", anahtarlar["trendyol"])
	}
	if anahtarlar["hepsiburada"] != "izleme-hb" {
		t.Errorf("hepsiburada anahtarı %q", anahtarlar["hepsiburada"])
	}

	// SONUÇ TURU: kalem başına sonuç ilana işleniyor.
	gonderilenBarkod := ty.gonderilen.Variants[0].Barcode
	tySonuc := &sahteSonuc{kanal: "trendyol",
		sonuc: &application.DispatchResult{
			Finished: true,
			Raw:      []byte(`{"status":"COMPLETED"}`),
			Items: []application.DispatchItemResult{{
				Barcode:    gonderilenBarkod,
				Accepted:   true,
				ExternalID: "TY-1",
			}},
		}}
	hbSonuc := &sahteSonuc{kanal: "hepsiburada",
		sonuc: &application.DispatchResult{
			Finished: true,
			Items: []application.DispatchItemResult{{
				Barcode:  hb.gonderilen.Variants[0].Barcode,
				Accepted: false,
				Reasons:  []string{"Marka bulunamadı"},
			}},
		}}

	if err := z.sonucOkuyucu(
		[]application.ChannelDispatchResultReader{tySonuc, hbSonuc}).
		Handle(ctx); err != nil {
		t.Fatalf("sonuç turu düştü: %v", err)
	}

	isler, err = z.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("gönderim işleri okunamadı: %v", err)
	}
	for _, is := range isler {
		// "SONUÇLANDI" BAŞARI DEMEK DEĞİL (ADR-0054 §1): hepsiburada
		// işinde kalem reddedildi ama iş yine sonuçlandı.
		if is.Status != domain.DispatchSettled {
			t.Errorf("%s işi %q durumunda", is.Channel, is.Status)
		}
		if is.Channel == "hepsiburada" && is.LastError == "" {
			t.Error("reddedilen kalemin sebebi yazılmadı")
		}
	}

	// PAZARYERİ KİMLİĞİ İLAN SATIRINA YAZILDI.
	pubs, err := z.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	bulundu := false
	for _, p := range pubs {
		if p.Channel == "trendyol" && p.ExternalID == "TY-1" {
			bulundu = true
		}
	}
	if !bulundu {
		t.Error("kabul edilen kalemin pazaryeri kimliği ilana yazılmadı")
	}
}

// ── 9.2 · Var olan ilan bulunuyor, ikinci ilan açılmıyor ───────────────

// GÖNDERİMDEN ÖNCE İLAN SORULUYOR; VARSA BAĞLANILIYOR.
//
// Bu testin kırılması, müşterinin iki yıllık ilanının yanına ikinci bir
// ilan açmak demek. Eski ilan pazaryerinde duruyor ve silinip yeniden
// açılması söz konusu değil.
func TestEndToEndExistingListingIsLinkedNotReopened(t *testing.T) {
	z := setupGonderimZemini(t)
	ctx := context.Background()

	productID := z.threeVariantProduct(t)
	z.kurulumYaz(t, productID, "trendyol")

	// PAZARYERİNDE ÜRÜNÜN HEPSİ ZATEN VAR.
	pubs, err := z.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	mevcut := map[string]*application.ListingState{}
	for i, p := range pubs {
		mevcut[p.Values.Barcode] = &application.ListingState{
			ExternalID: "TY-ESKI-" + string(rune('1'+i)),
			Status:     "approved",
		}
	}

	ty := &sahteYayinci{kanal: "trendyol", anahtar: "batch-ty"}
	ilan := &sahteIlan{kanal: "trendyol", ilanlar: mevcut}

	if err := z.gonderici(
		[]application.ChannelProductPublisher{ty},
		[]application.ChannelListingReader{ilan}).Handle(ctx); err != nil {
		t.Fatalf("gönderim turu düştü: %v", err)
	}

	// PAZARYERİNE HİÇ GÖNDERİLMEDİ.
	if ty.cagriSayisi != 0 {
		t.Errorf("%d gönderim yapıldı, hiç beklenmiyordu",
			ty.cagriSayisi)
	}
	// ÜÇ BARKOD DA SORULDU.
	if len(ilan.sorulan) != 3 {
		t.Errorf("%d barkod soruldu, 3 bekleniyordu", len(ilan.sorulan))
	}

	// VAR OLAN İLANLARA BAĞLANILDI: pazaryeri kimlikleri yazıldı.
	pubs, err = z.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	bagli := 0
	for _, p := range pubs {
		if p.ExternalID != "" && p.ExternalStatus == "approved" {
			bagli++
		}
	}
	if bagli != 3 {
		t.Errorf("%d ilan bağlandı, 3 bekleniyordu", bagli)
	}

	// İŞ SONUÇLANDI ve sebebi kullanıcıya yazıldı.
	isler, err := z.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("gönderim işleri okunamadı: %v", err)
	}
	if len(isler) != 1 || isler[0].Status != domain.DispatchSettled {
		t.Fatalf("iş durumu beklenen değil: %+v", isler)
	}
	if isler[0].LastError == "" {
		t.Error("var olan ilana bağlanıldığı kullanıcıya söylenmedi")
	}
}

// ── 9.3 · Ürün güncellenince ilan bağı korunuyor ──────────────────────

// ÜRÜN GÜNCELLENİNCE PAZARYERİ KİMLİĞİ KAYBOLMUYOR.
//
// ESKİ ŞEMANIN HATASI BUYDU: kanal satırları her kayıtta silinip
// yeniden yazılıyordu. Satırda yalnız kullanıcının girdiği değerler
// varken kaybolacak bir şey yoktu; artık pazaryerinin verdiği kimlik de
// orada duruyor. Kimlik kaybolunca ilan bir daha güncellenemiyor ve
// pazaryerinde ikinci bir ilan açılıyor (aynı hata varyantlarda da
// yaşanmıştı, ADR-0052).
func TestEndToEndProductUpdateKeepsListingLink(t *testing.T) {
	z := setupGonderimZemini(t)
	ctx := context.Background()

	productID := z.threeVariantProduct(t)
	sablonlar := z.kurulumYaz(t, productID, "trendyol")

	// İLANLARA PAZARYERİ DURUMU YAZILIYOR.
	pubs, err := z.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	for i := range pubs {
		pubs[i].MarkExternalState("TY-"+string(rune('1'+i)), "approved",
			"", nil, nil, []byte(`{"approved":true}`), z.saat.now)
		if err := z.publications.SaveState(ctx, sellerID,
			pubs[i]); err != nil {
			t.Fatalf("ilan durumu yazılamadı: %v", err)
		}
	}

	// EKRANIN YAPTIĞI: varyant kimliklerini geri göndererek yalnız
	// başlığı değiştiriyor.
	// EKRANIN YAPTIĞI: kimlikleri ve kalem bağlarını geri göndererek
	// YALNIZ BAŞLIĞI değiştiriyor.
	urun := z.katalog.urunuOku(productID)
	z.katalog.urunuGuncelle(productID, "Panduf — yeni başlık", urun,
		varyantGovdeleri(urun))

	// KURULUM YENİDEN KAYDEDİLİYOR: ekran güncellemeden sonra kanal
	// kurulumunu da yazıyor. BAYRAK KAPALI — düzeltme yeniden gönderim
	// değil.
	if _, err := z.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{{
				Channel: "trendyol", TargetPartnerID: partnerA,
				// VAR OLAN ŞABLON: ikinci kez açılamıyor.
				TemplateID:                sablonlar["trendyol"],
				ChannelCategoryExternalID: "1",
			}},
		}); err != nil {
		t.Fatalf("kanal kurulumu yeniden yazılamadı: %v", err)
	}

	// PAZARYERİ KİMLİKLERİ YERİNDE.
	pubs, err = z.publications.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("ilanlar okunamadı: %v", err)
	}
	if len(pubs) != 3 {
		t.Fatalf("%d ilan satırı var, 3 bekleniyordu", len(pubs))
	}
	for _, pub := range pubs {
		if pub.ExternalID == "" {
			t.Errorf("%s varyantının pazaryeri kimliği silinmiş",
				pub.VariantID)
		}
		if pub.ExternalStatus != "approved" {
			t.Errorf("%s varyantının ham statüsü %q", pub.VariantID,
				pub.ExternalStatus)
		}
		if len(pub.RawState) == 0 {
			t.Errorf("%s varyantının ham cevabı silinmiş", pub.VariantID)
		}
	}

	// GÖNDERİM İŞİ İKİNCİ KEZ AÇILMADI: bayrak kapalıydı.
	isler, err := z.dispatches.ForProduct(ctx, sellerID, productID)
	if err != nil {
		t.Fatalf("gönderim işleri okunamadı: %v", err)
	}
	if len(isler) != 1 {
		t.Errorf("%d gönderim işi var, 1 bekleniyordu", len(isler))
	}
}
