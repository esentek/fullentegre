// ROL:     DRIVEN ADAPTER
//          Dört kanalın gönderim adaptörü testleri: gönderim, sonuç
//          okuma, ilan durumu ve izin matrisi (change 20 · 5.17, 5.18).
//
//          SAHTE HTTP SUNUCUSUYLA KOŞUYOR (httptest): gerçek pazaryerine
//          istek atılmıyor. İzin matrisi testleri sunucusuz koşuyor.
// KALIP:   -

package channel_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/infrastructure/channel"
)

// PORT UYUMU DERLEME ANINDA KANITLANIYOR.
var (
	_ application.ChannelProductPublisher = (*channel.TrendyolPublisher)(nil)
	_ application.ChannelProductPublisher = (*channel.HepsiburadaPublisher)(nil)
	_ application.ChannelProductPublisher = (*channel.N11Publisher)(nil)
	_ application.ChannelProductPublisher = (*channel.PazaramaPublisher)(nil)

	_ application.ChannelDispatchResultReader = (*channel.TrendyolDispatchResult)(nil)
	_ application.ChannelDispatchResultReader = (*channel.HepsiburadaDispatchResult)(nil)
	_ application.ChannelDispatchResultReader = (*channel.N11DispatchResult)(nil)
	_ application.ChannelDispatchResultReader = (*channel.PazaramaDispatchResult)(nil)

	_ application.ChannelListingReader = (*channel.TrendyolListing)(nil)
	_ application.ChannelListingReader = (*channel.HepsiburadaListing)(nil)
	_ application.ChannelListingReader = (*channel.N11Listing)(nil)
	_ application.ChannelListingReader = (*channel.PazaramaListing)(nil)

	_ application.ChannelListingActions = (*channel.TrendyolListingActions)(nil)
	_ application.ChannelListingActions = (*channel.HepsiburadaListingActions)(nil)
	_ application.ChannelListingActions = (*channel.N11ListingActions)(nil)
	_ application.ChannelListingActions = (*channel.PazaramaListingActions)(nil)
)

// ── Yardımcılar ───────────────────────────────────────────────────────

// tyCreds, Trendyol test kimlikleri.
//
// GERÇEK DEĞİL: sahte sunucu kimliğe bakmıyor; değerler yalnız
// adaptörün zorunlu alan kontrolünü geçmek için duruyor.
func tyCreds() map[string]string {
	return map[string]string{
		"supplier_id": "1", "api_key": "k", "api_secret": "s",
	}
}

func hbCreds() map[string]string {
	return map[string]string{
		"store_id": "m1", "username": "u", "password": "p",
	}
}

func n11Creds() map[string]string {
	return map[string]string{"app_key": "k", "app_secret": "s"}
}

func pzCreds() map[string]string {
	return map[string]string{"client_id": "k", "client_secret": "s"}
}

// pzTokenServer, Pazarama jeton ucunu da karşılayan sahte sunucu.
//
// JETON AYRI UÇ: Pazarama her çağrıdan önce jeton alıyor. Sunucu hem
// jetonu hem asıl ucu karşılıyor; SetBaseURL ikisini de aynı adrese
// yönlendiriyor.
func pzTokenServer(t *testing.T,
	handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/connect/token") {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w,
					`{"access_token":"jeton"}`)
				return
			}
			handler(w, r)
		}))
}

// sampleRequest, dört kanala da verilen ortak gönderim yükü.
func sampleRequest() application.ChannelPublishRequest {
	return application.ChannelPublishRequest{
		GroupCode:   "GRUP-1",
		Title:       "Deneme Ürünü Uzun Başlık",
		Description: "Açıklama",
		BrandName:   "Nike",
		BrandID:     "1001",
		CategoryID:  "4567",
		ImageURLs:   []string{"https://ornek/1.jpg"},
		Template: map[string]string{
			"shipment_template":      "Standart",
			"preparing_day":          "3",
			"desi":                   "2",
			"cargo_provider":         "ARASMP",
			"shipment_address_id":    "111",
			"returning_address_id":   "222",
			"delivery_duration":      "1",
			"warranty_period":        "24",
			"dispatch_time":          "2",
			"cargo_company_1":        "Yurtiçi Kargo",
			"shipping_address_label": "Ana Depo",
		},
		Variants: []application.ChannelPublishVariant{
			{
				VariantID:   "v1",
				Barcode:     "8690000000001",
				MerchantSKU: "sku-1",
				ListPrice:   "199,90",
				SalePrice:   "149,90",
				VATRate:     "20",
				Stock:       "10",
				Attributes: []application.ChannelPublishAttribute{
					{ExternalID: "338", ValueExternalID: "686",
						ValueText: "Siyah"},
				},
			},
			{
				VariantID:   "v2",
				Barcode:     "8690000000002",
				MerchantSKU: "sku-2",
				ListPrice:   "199,90",
				SalePrice:   "149,90",
				VATRate:     "20",
				Stock:       "5",
				Attributes: []application.ChannelPublishAttribute{
					{ExternalID: "338", ValueExternalID: "687",
						ValueText: "Beyaz"},
				},
			},
		},
	}
}

// ── 5.17 Gönderim ve sonuç okuma ──────────────────────────────────────

// TRENDYOL GÖNDERİMİ V2 YOLUNA GİDİYOR ve istemci kimliği başlığını
// taşıyor.
//
// V1 15 EKİM 2026'DA EMEKLİYE AYRILDI: eski yola giden gönderim sessizce
// çalışmayı bırakıyor. Başlık eksikse istek 403 alıyor.
func TestTrendyolPublishUsesV2PathAndUserAgent(t *testing.T) {
	t.Parallel()

	var gotPath, gotAgent string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotAgent = r.Header.Get("User-Agent")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"batchRequestId":"batch-1"}`)
		}))
	defer server.Close()

	p := channel.NewTrendyolPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)

	handle, err := p.Publish(context.Background(), tyCreds(),
		sampleRequest())
	if err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}
	if handle.TrackingKey != "batch-1" {
		t.Errorf("takip anahtarı %q", handle.TrackingKey)
	}
	if !strings.Contains(gotPath, "/v2/products") {
		t.Errorf("yol %q, v2 bekleniyordu", gotPath)
	}
	if gotAgent == "" {
		t.Error("istemci kimliği başlığı gönderilmedi")
	}
	items, _ := gotBody["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("%d kalem gönderildi, 2 bekleniyordu", len(items))
	}
	// VARYANTLAR TEK İSTEKTE: ayrı gönderilirse pazaryerinde ilan
	// kartları bölünüyor.
	first, _ := items[0].(map[string]any)
	if first["productMainId"] != "GRUP-1" {
		t.Errorf("grup kodu %v", first["productMainId"])
	}
}

// AKTARIM ŞABLONUNDAKİ DEĞERLER GÖNDERİM GÖVDESİNE GİRİYOR.
//
// Şablon alanı soruluyor ama gövdeye konmuyorsa kullanıcı doldurduğu
// kutunun işe yaradığını sanıyor; önceki hâlinde Trendyol gövdesi
// şablonu hiç okumuyordu.
func TestTrendyolPublishCarriesTemplateFields(t *testing.T) {
	t.Parallel()

	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"batchRequestId":"batch-1"}`)
		}))
	defer server.Close()

	p := channel.NewTrendyolPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)
	if _, err := p.Publish(context.Background(), tyCreds(),
		sampleRequest()); err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}

	items, _ := gotBody["items"].([]any)
	if len(items) == 0 {
		t.Fatal("kalem gönderilmedi")
	}
	first, _ := items[0].(map[string]any)

	if first["dimensionalWeight"] != float64(2) {
		t.Errorf("desi %v, 2 bekleniyordu", first["dimensionalWeight"])
	}
	if first["shipmentAddressId"] != float64(111) {
		t.Errorf("sevkiyat adresi %v", first["shipmentAddressId"])
	}
	if first["returningAddressId"] != float64(222) {
		t.Errorf("iade adresi %v", first["returningAddressId"])
	}
	// KARGO KODU DİZİ İÇİNDE: belgedeki örnek gövde böyle.
	kargo, _ := first["cargoProviders"].([]any)
	if len(kargo) != 1 || kargo[0] != "ARASMP" {
		t.Errorf("kargo firması %v", first["cargoProviders"])
	}
	// SEVKİYAT SÜRESİ ZARF İÇİNDE.
	opt, _ := first["deliveryOption"].(map[string]any)
	if opt == nil || opt["deliveryDuration"] != float64(1) {
		t.Errorf("sevkiyat süresi %v", first["deliveryOption"])
	}
}

// ŞABLONDA BOŞ BIRAKILAN ALAN GÖNDERİLMİYOR.
//
// Sıfır adres kimliği göndermek pazaryerindeki varsayılan adresi
// eziyor; boş alan ile sıfır ayrı şeyler.
func TestTrendyolPublishOmitsEmptyTemplateFields(t *testing.T) {
	t.Parallel()

	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"batchRequestId":"batch-1"}`)
		}))
	defer server.Close()

	req := sampleRequest()
	req.Template = map[string]string{"cargo_provider": "ARASMP"}

	p := channel.NewTrendyolPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)
	if _, err := p.Publish(context.Background(), tyCreds(), req); err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}

	items, _ := gotBody["items"].([]any)
	first, _ := items[0].(map[string]any)
	for _, k := range []string{"shipmentAddressId", "returningAddressId",
		"deliveryOption", "dimensionalWeight"} {
		if _, var1 := first[k]; var1 {
			t.Errorf("%s boş olduğu hâlde gönderildi: %v", k, first[k])
		}
	}
}

// HEPSİBURADA GARANTİ SÜRESİNİ VE DESİYİ ŞABLONDAN ALIYOR.
//
// Dört kanal içinde garanti süresini ürün gövdesinde isteyen tek kanal
// bu; desiyi de `kg` adıyla taşıyor.
func TestHepsiburadaPublishCarriesWarrantyAndDesi(t *testing.T) {
	t.Parallel()

	var items []map[string]any
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseMultipartForm(1 << 20); err == nil {
				f, _, ferr := r.FormFile("file")
				if ferr == nil {
					defer func() { _ = f.Close() }()
					_ = json.NewDecoder(f).Decode(&items)
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w,
				`{"success":true,"code":0,"trackingId":"izleme-1"}`)
		}))
	defer server.Close()

	p := channel.NewHepsiburadaPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)
	if _, err := p.Publish(context.Background(), hbCreds(),
		sampleRequest()); err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("kalem gönderilmedi")
	}
	attrs, _ := items[0]["attributes"].(map[string]any)
	if attrs["GarantiSuresi"] != "24" {
		t.Errorf("garanti süresi %v, 24 bekleniyordu",
			attrs["GarantiSuresi"])
	}
	if attrs["kg"] != "2" {
		t.Errorf("desi %v, 2 bekleniyordu", attrs["kg"])
	}
}

// TRENDYOL "İŞ TAMAMLANDI" DERKEN KALEM REDDEDİLMİŞ OLABİLİYOR.
//
// Tek bir "başarılı mı" alanı yok: iş durumu, kalem sonucu ve ürün
// statüsü üç ayrı eksen (ADR-0054 §1).
func TestTrendyolResultCompletedWithFailedItem(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"batchRequestId":"batch-1",
				"status":"COMPLETED",
				"itemCount":2,
				"failedItemCount":1,
				"items":[
					{"requestItem":{"barcode":"8690000000001",
						"stockCode":"sku-1"},"status":"SUCCESS",
						"failureReasons":[]},
					{"requestItem":{"barcode":"8690000000002",
						"stockCode":"sku-2"},"status":"FAILED",
						"failureReasons":["Marka bulunamadı",
							"Kategori özelliği eksik"]}
				]}`)
		}))
	defer server.Close()

	r := channel.NewTrendyolDispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), tyCreds(), "batch-1")
	if err != nil {
		t.Fatalf("sonuç hatası: %v", err)
	}
	if !res.Finished {
		t.Error("iş bitmiş sayılmadı")
	}
	if len(res.Items) != 2 {
		t.Fatalf("%d kalem döndü", len(res.Items))
	}
	if !res.Items[0].Accepted {
		t.Error("başarılı kalem reddedilmiş görünüyor")
	}
	if res.Items[1].Accepted {
		t.Error("başarısız kalem kabul edilmiş görünüyor")
	}
	// HER İKİ SEBEP DE SAKLANIYOR: biri seçilirse öteki kayboluyor.
	if len(res.Items[1].Reasons) != 2 {
		t.Errorf("%d sebep saklandı, 2 bekleniyordu",
			len(res.Items[1].Reasons))
	}
	if len(res.Raw) == 0 {
		t.Error("ham gövde saklanmadı")
	}
	if r.TrackingWindow() != 4*time.Hour {
		t.Errorf("takip penceresi %v", r.TrackingWindow())
	}
}

// HEPSİBURADA GÖNDERİMİ FORM-DATA İÇİNDE JSON DOSYASI YOLLUYOR.
//
// JSON GÖVDE OLARAK GÖNDERİLİRSE uç 3002 "Dosya türü geçersiz" dönüyor.
func TestHepsiburadaPublishSendsJSONFile(t *testing.T) {
	t.Parallel()

	var contentType string
	var items []map[string]any

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			contentType = r.Header.Get("Content-Type")
			if err := r.ParseMultipartForm(1 << 20); err == nil {
				f, _, ferr := r.FormFile("file")
				if ferr == nil {
					defer func() { _ = f.Close() }()
					_ = json.NewDecoder(f).Decode(&items)
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w,
				`{"success":true,"code":0,"trackingId":"izleme-1"}`)
		}))
	defer server.Close()

	p := channel.NewHepsiburadaPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)

	handle, err := p.Publish(context.Background(), hbCreds(),
		sampleRequest())
	if err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}
	if handle.TrackingKey != "izleme-1" {
		t.Errorf("takip anahtarı %q", handle.TrackingKey)
	}
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		t.Errorf("içerik türü %q, form-data bekleniyordu", contentType)
	}
	if len(items) != 2 {
		t.Fatalf("%d kalem gönderildi", len(items))
	}
	attrs, _ := items[0]["attributes"].(map[string]any)
	// SATICI KODU BÜYÜK HARF: Hepsiburada küçük harf gönderilse de
	// büyüğe çeviriyor; kayıttaki değerle pazaryerindeki değer
	// ayrışmasın diye biz çeviriyoruz.
	if attrs["merchantSku"] != "SKU-1" {
		t.Errorf("satıcı kodu %v, büyük harf bekleniyordu",
			attrs["merchantSku"])
	}
	// FİYAT VİRGÜLLÜ: belge "130,50" biçimini istiyor.
	if price, _ := attrs["price"].(string); !strings.Contains(price, ",") {
		t.Errorf("fiyat %q, virgüllü bekleniyordu", price)
	}
	if attrs["VaryantGroupID"] != "GRUP-1" {
		t.Errorf("varyant grubu %v", attrs["VaryantGroupID"])
	}
}

// HEPSİBURADA'DA BATCH DURUMU YOK; KALEM DURUMLARINDAN TÜRETİLİYOR.
//
// Bir kalem `PROCESSING` iken iş bitmemiş sayılıyor. Ayrıca
// `importStatus` ile `productStatus` AYRI: import başarılı olup ürün
// eksik statüde kalabiliyor.
func TestHepsiburadaResultDerivesFinishedFromItems(t *testing.T) {
	t.Parallel()

	body := `{"success":true,"code":0,"data":[
		{"merchantSku":"SKU-1","importStatus":"SUCCESS",
		 "productStatus":"MISSING_INFO","hbSku":"HB1",
		 "importMessages":[{"severity":"WARNING","message":"Desi eksik"}],
		 "validationResults":[{"attributeName":"Renk",
			"message":"Değer bulunamadı"}],
		 "taskDetails":{"reason":"Görsel çözünürlüğü düşük"}},
		{"merchantSku":"SKU-2","importStatus":"PROCESSING",
		 "productStatus":"WAITING"}]}`

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, body)
		}))
	defer server.Close()

	r := channel.NewHepsiburadaDispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), hbCreds(), "izleme-1")
	if err != nil {
		t.Fatalf("sonuç hatası: %v", err)
	}
	if res.Finished {
		t.Error("bir kalem işleniyorken iş bitmiş sayıldı")
	}
	if len(res.Items) != 2 {
		t.Fatalf("%d kalem döndü", len(res.Items))
	}
	// ÜÇ AYRI KAYNAKTAN SEBEP: import mesajı, doğrulama sonucu ve
	// görev açıklaması. Üçü de saklanıyor.
	if len(res.Items[0].Reasons) != 3 {
		t.Errorf("%d sebep saklandı, 3 bekleniyordu",
			len(res.Items[0].Reasons))
	}
	// TAKİP PENCERESİ BELGELENMEMİŞ: sıfır dönüyor ve anahtar
	// kendiliğinden atılmıyor.
	if r.TrackingWindow() != 0 {
		t.Errorf("takip penceresi %v, sıfır bekleniyordu",
			r.TrackingWindow())
	}
}

// HEPSİBURADA SONUÇ YOLU İKİ ADAY: ilki 404 dönerse ikincisi
// deneniyor.
//
// GEREKİYOR, çünkü portal otomatik isteklere kapalı olduğu için doğru
// yol belgeden çözülemedi (design.md açık soru 1).
func TestHepsiburadaResultFallsBackToAlternatePath(t *testing.T) {
	t.Parallel()

	var tried []string
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			tried = append(tried, r.URL.Path)
			if strings.Contains(r.URL.Path, "/products/status/") {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"code":0,"data":[
				{"merchantSku":"SKU-1","importStatus":"SUCCESS"}]}`)
		}))
	defer server.Close()

	r := channel.NewHepsiburadaDispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), hbCreds(), "izleme-1")
	if err != nil {
		t.Fatalf("sonuç hatası: %v", err)
	}
	if len(res.Items) != 1 || !res.Items[0].Accepted {
		t.Error("ikinci yoldan okunan sonuç işlenmedi")
	}
	if len(tried) != 2 {
		t.Fatalf("%d yol denendi, 2 bekleniyordu: %v", len(tried), tried)
	}
}

// N11 SONUCUNDA İKİ AYRI SEBEP DİZİSİ BİRLEŞTİRİLİYOR.
//
// Biri kalemin kendisinde, biri içindeki `sku` nesnesinde. İkisi her
// zaman aynı değil; tekrarı atılıyor ama hiçbiri seçilip atılmıyor.
func TestN11ResultMergesBothReasonArrays(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"taskId":1095,
				"skus":{"content":[
					{"itemCode":"sku-1","status":"FAIL",
					 "reasons":["Ürün adı 15 karakterden kısa"],
					 "sku":{"reasons":["Ürün adı 15 karakterden kısa",
						"Kargo şablonu bulunamadı"]}}]},
				"createdDate":"12-08-2024 06:12:05",
				"status":"PROCESSED"}`)
		}))
	defer server.Close()

	r := channel.NewN11DispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), n11Creds(), "1095")
	if err != nil {
		t.Fatalf("sonuç hatası: %v", err)
	}
	if !res.Finished {
		t.Error("PROCESSED iş bitmiş sayılmadı")
	}
	if len(res.Items) != 1 {
		t.Fatalf("%d kalem döndü", len(res.Items))
	}
	// İKİ DİZİDE ÜÇ SATIR VAR, BİRİ TEKRAR: iki ayrı sebep kalıyor.
	if len(res.Items[0].Reasons) != 2 {
		t.Errorf("%d sebep saklandı, 2 bekleniyordu: %v",
			len(res.Items[0].Reasons), res.Items[0].Reasons)
	}
	// `itemCode` STOK KODU, barkod değil.
	if res.Items[0].MerchantSKU != "sku-1" {
		t.Errorf("satıcı kodu %q", res.Items[0].MerchantSKU)
	}
}

// N11 İLAN STATÜSÜ CEVAPTA `status` ADIYLA GELİYOR.
//
// İSTEKTEKİ ADI `productStatus`; cevabı o adla okumak boş değer
// döndürüyordu.
func TestN11ListingReadsStatusFieldName(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"content":[
				{"n11ProductId":123,"stockCode":"sku-1",
				 "status":"Active","saleStatus":"On_Sale",
				 "rejectInfo":null}],"totalElements":1}`)
		}))
	defer server.Close()

	l := channel.NewN11Listing(fakeTransport{})
	l.SetBaseURL(server.URL)

	state, err := l.ReadByCode(context.Background(), n11Creds(), "", "sku-1")
	if err != nil {
		t.Fatalf("ilan hatası: %v", err)
	}
	if state == nil {
		t.Fatal("ilan bulunamadı")
	}
	if state.Status != "Active" {
		t.Errorf("ham statü %q", state.Status)
	}
	if state.ExternalID != "123" {
		t.Errorf("pazaryeri kimliği %q", state.ExternalID)
	}
}

// PAZARAMA TEK ÜRÜN GÖNDERİMİNDE SIFIR GUID DÖNÜYOR; SONUÇ İLK CEVAPTA.
//
// Boru hattı anahtar beklerse iş sonsuza kadar "sonuç bekleniyor"da
// kalır (ADR-0054 §2).
func TestPazaramaZeroGUIDReturnsInlineResult(t *testing.T) {
	t.Parallel()

	server := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{
			"batchRequestId":"00000000-0000-0000-0000-000000000000",
			"error":{"errors":["İndirimli satış fiyatı boş olmamalıdır!"],
				"message":null}},
			"success":false,"userMessage":null}`)
	})
	defer server.Close()

	p := channel.NewPazaramaPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)
	// BEKLEME KAPATILIYOR: on saniyelik aralığı testte beklemenin
	// anlamı yok; aralığın kendisi ayrı sınanıyor.
	p.SetSendGap(0)

	req := sampleRequest()
	req.Variants = req.Variants[:1]

	handle, err := p.Publish(context.Background(), pzCreds(), req)
	if err != nil {
		t.Fatalf("gönderim hatası: %v", err)
	}
	if handle.TrackingKey != "" {
		t.Errorf("takip anahtarı %q, boş bekleniyordu",
			handle.TrackingKey)
	}
	if handle.Result == nil {
		t.Fatal("sıfır GUID'li cevapta sonuç gelmedi")
	}
	if !handle.Result.Finished {
		t.Error("inline sonuç bitmemiş görünüyor")
	}
	if len(handle.Result.Items) != 1 ||
		handle.Result.Items[0].Accepted {
		t.Error("hata dönen kalem kabul edilmiş görünüyor")
	}
	if len(handle.Result.Items[0].Reasons) != 1 {
		t.Errorf("sebep saklanmadı: %v", handle.Result.Items[0].Reasons)
	}
}

// PAZARAMA SONUCUNDA AYNI BARKOD İÇİN BİRDEN ÇOK HATA SATIRI OLABİLİYOR.
//
// Satırlar barkod altında toplanıyor; sebepler birleştiriliyor ama
// hiçbiri atılmıyor.
func TestPazaramaResultGroupsReasonsByBarcode(t *testing.T) {
	t.Parallel()

	server := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{
			"status":2,
			"batchRequestId":"8c3e7e0b-9239-4af1-a921-db94371a9db1",
			"totalCount":1,"successfulCount":0,"failedCount":1,
			"failedProducts":[
				{"productName":"X","productCode":"8690000000001",
				 "errorReason":"İndirimli satış fiyatı boş olmamalıdır!"},
				{"productName":"X","productCode":"8690000000001",
				 "errorReason":"Product'a ait attribute bulunamadı!"}]},
			"success":true}`)
	})
	defer server.Close()

	r := channel.NewPazaramaDispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), pzCreds(),
		"8c3e7e0b-9239-4af1-a921-db94371a9db1")
	if err != nil {
		t.Fatalf("sonuç hatası: %v", err)
	}
	if !res.Finished {
		t.Error("status 2 (Done) bitmiş sayılmadı")
	}
	if len(res.Items) != 1 {
		t.Fatalf("%d kalem döndü, 1 bekleniyordu", len(res.Items))
	}
	if len(res.Items[0].Reasons) != 2 {
		t.Errorf("%d sebep saklandı, 2 bekleniyordu: %v",
			len(res.Items[0].Reasons), res.Items[0].Reasons)
	}
	if r.TrackingWindow() != 4*time.Hour {
		t.Errorf("takip penceresi %v", r.TrackingWindow())
	}
}

// PAZARAMA SIFIR GUID İLE BATCH SORGUSU YAPMIYOR.
//
// Yapılsaydı uç boş dönerdi ve iş sonsuza kadar sonuç beklerdi.
func TestPazaramaResultRejectsZeroGUID(t *testing.T) {
	t.Parallel()

	r := channel.NewPazaramaDispatchResult(fakeTransport{})
	_, err := r.ReadResult(context.Background(), pzCreds(),
		"00000000-0000-0000-0000-000000000000")
	if err == nil {
		t.Fatal("sıfır GUID sorgulandı")
	}
}

// PAZARAMA İLAN STATÜSÜ KENDİ KELİMESİYLE SAKLANIYOR.
//
// Sayısal `state` kodunun tam listesi belgelenmemiş; açıklama alanı
// Pazarama'nın kullanıcıya gösterdiği kelimenin kendisi.
func TestPazaramaListingKeepsStateDescription(t *testing.T) {
	t.Parallel()

	server := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{
			"name":"deneme","code":"8690000000001",
			"state":3,"stateDescription":"Onaylandı",
			"waitingApproveExp":null,"isCatalogProduct":true},
			"success":true}`)
	})
	defer server.Close()

	l := channel.NewPazaramaListing(fakeTransport{})
	l.SetBaseURL(server.URL)

	state, err := l.ReadByCode(context.Background(), pzCreds(),
		"8690000000001", "")
	if err != nil {
		t.Fatalf("ilan hatası: %v", err)
	}
	if state == nil {
		t.Fatal("ilan bulunamadı")
	}
	if state.Status != "Onaylandı" {
		t.Errorf("ham statü %q", state.Status)
	}
}

// İLAN YOKSA HATA DEĞİL.
//
// Gönderimden önce kod soruluyor; ilan bulunmaması "ürün henüz
// açılmamış" demek.
func TestListingAbsentIsNotAnError(t *testing.T) {
	t.Parallel()

	tyServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"totalElements":0,"content":[]}`)
		}))
	defer tyServer.Close()

	l := channel.NewTrendyolListing(fakeTransport{})
	l.SetBaseURL(tyServer.URL)

	state, err := l.ReadByCode(context.Background(), tyCreds(),
		"8690000000009", "")
	if err != nil {
		t.Fatalf("olmayan ilan hata verdi: %v", err)
	}
	if state != nil {
		t.Error("olmayan ilan için kayıt döndü")
	}
}

// ── 5.18 Bilinmeyen değerler güvenli tarafa düşüyor ───────────────────

// TANINMAYAN STATÜ HATA VERMİYOR, HİÇBİR İŞE İZİN VERMİYOR.
//
// Pazaryeri yeni bir statü adı döndürdüğünde uydurulmuş izin vermek,
// kullanıcıyı pazaryerinin reddedeceği bir işe yollamak demek.
func TestUnknownStatusClosesEveryAction(t *testing.T) {
	t.Parallel()

	matrisler := map[string]application.ChannelListingActions{
		"trendyol":    channel.NewTrendyolListingActions(),
		"hepsiburada": channel.NewHepsiburadaListingActions(),
		"n11":         channel.NewN11ListingActions(),
		"pazarama":    channel.NewPazaramaListingActions(),
	}

	for ad, m := range matrisler {
		if got := m.AllowedActions("HicGorulmemisStatu"); len(got) != 0 {
			t.Errorf("%s: tanınmayan statüde %d iş açık", ad, len(got))
		}
		// SEBEP YAZILIYOR: ekran düğmeyi kapatıp bu metni gösteriyor.
		reason := m.ActionReason("HicGorulmemisStatu",
			application.ListingActionStock)
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s: tanınmayan statüde sebep metni yok", ad)
		}
		if m.Channel() != ad {
			t.Errorf("%s: kanal adı %q", ad, m.Channel())
		}
	}
}

// BİLİNMEYEN ALAN VE ENUM DEĞERİ CEVABI BOZMUYOR.
//
// Pazaryerleri cevaba habersiz alan ekliyor ve belgelenmemiş enum
// değerleri döndürüyor. Çözücü bunlarda hata verirse çalışan bir
// gönderim sessizce durur.
func TestUnknownFieldsAndEnumsDoNotFail(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"batchRequestId":"batch-1",
				"status":"YENI_BIR_DURUM",
				"bizimBilmedigimizAlan":{"ic":"deger"},
				"items":[{"requestItem":{"barcode":"8690000000001",
					"stockCode":"sku-1","yeniAlan":42},
					"status":"BILINMEYEN","failureReasons":[]}]}`)
		}))
	defer server.Close()

	r := channel.NewTrendyolDispatchResult(fakeTransport{})
	r.SetBaseURL(server.URL)

	res, err := r.ReadResult(context.Background(), tyCreds(), "batch-1")
	if err != nil {
		t.Fatalf("bilinmeyen alan hata verdi: %v", err)
	}
	// GÜVENLİ TARAF: tanınmayan iş durumu "bitmedi", tanınmayan kalem
	// durumu "kabul edilmedi". İkisi de işi beklemede bırakıyor;
	// uydurulmuş bir başarı ilanı yanlış açardı.
	if res.Finished {
		t.Error("tanınmayan iş durumu bitmiş sayıldı")
	}
	if len(res.Items) != 1 || res.Items[0].Accepted {
		t.Error("tanınmayan kalem durumu kabul edilmiş sayıldı")
	}
	if len(res.Raw) == 0 {
		t.Error("ham gövde saklanmadı")
	}
}

// İZİN MATRİSLERİ BELGEDEKİ KURALLARA UYUYOR.
//
// Tek tek kontrol edilen noktalar, dört pazaryerinin de en sık
// karıştırılan kuralları.
func TestActionMatricesFollowDocumentedRules(t *testing.T) {
	t.Parallel()

	// TRENDYOL: onay sürecinde stok ve fiyat YAZILMIYOR — belge
	// "aktarılan ve ONAYLANAN ürünler" diyor.
	ty := channel.NewTrendyolListingActions()
	if hasAction(ty.AllowedActions("pendingApproval"),
		application.ListingActionStock) {
		t.Error("trendyol: onay sürecinde stok açık")
	}
	// Silme ASIL onay sürecinde yapılıyor.
	if !hasAction(ty.AllowedActions("pendingApproval"),
		application.ListingActionDelete) {
		t.Error("trendyol: onay sürecinde silme kapalı")
	}
	// Kara liste kilit DEĞİL: hiçbir iş açılmıyor.
	if len(ty.AllowedActions("blacklisted")) != 0 {
		t.Error("trendyol: kara listede iş açık")
	}

	// HEPSİBURADA: katalog sürecinde API'den güncelleme gönderilemiyor.
	hb := channel.NewHepsiburadaListingActions()
	if len(hb.AllowedActions("MATCHED_WITH_STAGED")) != 0 {
		t.Error("hepsiburada: ön katalog eşleşmesinde iş açık")
	}
	// Satışa Hazır'da içerik import'u kapalı.
	if hasAction(hb.AllowedActions("MATCHED"),
		application.ListingActionContent) {
		t.Error("hepsiburada: MATCHED statüsünde içerik açık")
	}

	// N11: yalnız Active ve Suspended güncelleniyor.
	n11 := channel.NewN11ListingActions()
	for _, statu := range []string{"InApproval", "InCatalogApproval",
		"CatalogRejected", "Prohibited", "Unlisted"} {
		acts := n11.AllowedActions(statu)
		if hasAction(acts, application.ListingActionStock) ||
			hasAction(acts, application.ListingActionContent) {
			t.Errorf("n11: %s statüsünde güncelleme açık", statu)
		}
		if !hasAction(acts, application.ListingActionDelete) {
			t.Errorf("n11: %s statüsünde silme kapalı", statu)
		}
	}

	// PAZARAMA: içerik güncelleme ucu HİÇ YOK, kalıcı silme de yok.
	pz := channel.NewPazaramaListingActions()
	acts := pz.AllowedActions("Onaylandı")
	if hasAction(acts, application.ListingActionContent) {
		t.Error("pazarama: içerik güncelleme açık (öyle bir uç yok)")
	}
	if hasAction(acts, application.ListingActionDelete) {
		t.Error("pazarama: silme açık (öyle bir uç yok)")
	}
	if !hasAction(acts, application.ListingActionStock) {
		t.Error("pazarama: onaylı üründe stok kapalı")
	}
	// Onay bekleyende fiyat ve stok reddediliyor.
	if len(pz.AllowedActions("Onay Bekliyor")) != 0 {
		t.Error("pazarama: onay bekleyende iş açık")
	}
}

// hasAction, listede o işin olup olmadığını söyler.
func hasAction(list []application.ListingAction,
	want application.ListingAction) bool {
	for _, a := range list {
		if a == want {
			return true
		}
	}
	return false
}

// PAZARAMA İKİNCİ GÖNDERİMDEN ÖNCE BEKLİYOR.
//
// Belge satıcı bazında on saniyelik aralık koyuyor. Beklemeden
// gönderilseydi ikinci istek sınıra takılır ve devre kesici açılırdı.
//
// ARALIK KISALTILARAK SINANIYOR: on saniye beklemek testi on saniye
// uzatırdı. Sınanan şey mekanizmanın çalışması, sürenin kendisi değil.
func TestPazaramaWaitsBetweenSends(t *testing.T) {
	t.Parallel()

	server := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{
			"batchRequestId":"8c3e7e0b-9239-4af1-a921-db94371a9db1"},
			"success":true}`)
	})
	defer server.Close()

	p := channel.NewPazaramaPublisher(fakeTransport{})
	p.SetBaseURL(server.URL)
	p.SetSendGap(120 * time.Millisecond)

	ctx := context.Background()
	start := time.Now()
	if _, err := p.Publish(ctx, pzCreds(), sampleRequest()); err != nil {
		t.Fatalf("birinci gönderim hatası: %v", err)
	}
	if _, err := p.Publish(ctx, pzCreds(), sampleRequest()); err != nil {
		t.Fatalf("ikinci gönderim hatası: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Errorf("iki gönderim %v sürdü, aralık beklenmemiş", elapsed)
	}
}

// ── İlan başlığı · dört kanal dört alan adı ───────────────────────────

// HER KANAL BAŞLIĞI KENDİ ALAN ADINDAN OKUYOR.
//
// Bu testin kırılması, ekrandaki "İLAN BAŞLIĞI" kolonunun o kanalda boş
// kalması demek — kolon tam olarak bu yüzden aylarca boş kaldı. Dört
// alan adı dört ayrı belgeden geliyor ve hiçbiri ötekine benzemiyor:
//
//	trendyol     title        urun_islemleri.md · Ürün Filtreleme v2
//	n11          title        urun_entegrasyonu.md · product-query
//	hepsiburada  productName  urun_guncelleme.md, urun_yonetimi.md
//	pazarama     name         13_tekli_urun_filtreleme.md
//
// BEKLENEN METİNLER BİLEREK BİRBİRİNDEN FARKLI: yanlış alandan okuyan
// bir adaptör doğru metni tesadüfen bulamıyor.
func TestListingReadersCarryMarketplaceTitle(t *testing.T) {
	t.Parallel()

	// TRENDYOL: `title`. Belgedeki örnek cevapta başlık KIRPILMIŞ
	// geliyor ("Açık Gri T-"); kırpılmış hâli olduğu gibi saklanıyor,
	// bizim tarifimizle tamamlanmıyor (ADR-0054 §1).
	tySunucu := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"totalElements":1,"content":[
				{"id":"ty-1","barcode":"8690000000001",
				 "productContentId":12715815,
				 "title":"Açık Gri T-",
				 "approved":true,"onSale":true}]}`)
		}))
	defer tySunucu.Close()

	ty := channel.NewTrendyolListing(fakeTransport{})
	ty.SetBaseURL(tySunucu.URL)

	// N11: `title`.
	n11Sunucu := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"content":[
				{"n11ProductId":123,"stockCode":"sku-1",
				 "title":"Test Ürünü Kontrol Amaçlı Gri",
				 "status":"Active","saleStatus":"On_Sale",
				 "rejectInfo":null}],"totalElements":1}`)
		}))
	defer n11Sunucu.Close()

	n11 := channel.NewN11Listing(fakeTransport{})
	n11.SetBaseURL(n11Sunucu.URL)

	// HEPSİBURADA: `productName`. `title` diye bir alanı yok.
	hbSunucu := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"data":[
				{"merchantSku":"sku-1","barcode":"8690000000001",
				 "hbSku":"HBCV00000QRS12",
				 "productName":"Hizlimarket1",
				 "taskDetails":{"reason":""}}]}`)
		}))
	defer hbSunucu.Close()

	hb := channel.NewHepsiburadaListing(fakeTransport{})
	hb.SetBaseURL(hbSunucu.URL)

	// PAZARAMA: `name`. Cevapta `displayName` de var ve bilerek
	// okunmuyor; ikisinin ne zaman ayrıştığı belgede yazılı değil.
	pzSunucu := pzTokenServer(t, func(w http.ResponseWriter,
		_ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{
			"name":"Pazarama Deneme Ürünü",
			"displayName":"BAŞKA BİR AD",
			"code":"8690000000001","state":3,
			"stateDescription":"Onaylandı"},"success":true}`)
	})
	defer pzSunucu.Close()

	pz := channel.NewPazaramaListing(fakeTransport{})
	pz.SetBaseURL(pzSunucu.URL)

	durumlar := []struct {
		kanal    string
		okuyucu  application.ChannelListingReader
		creds    map[string]string
		barkod   string
		stokKodu string
		beklenen string
	}{
		{"trendyol", ty, tyCreds(), "8690000000001", "",
			"Açık Gri T-"},
		{"n11", n11, n11Creds(), "", "sku-1",
			"Test Ürünü Kontrol Amaçlı Gri"},
		{"hepsiburada", hb, hbCreds(), "8690000000001", "sku-1",
			"Hizlimarket1"},
		{"pazarama", pz, pzCreds(), "8690000000001", "",
			"Pazarama Deneme Ürünü"},
	}

	for _, d := range durumlar {
		state, err := d.okuyucu.ReadByCode(context.Background(), d.creds,
			d.barkod, d.stokKodu)
		if err != nil {
			t.Fatalf("%s ilan hatası: %v", d.kanal, err)
		}
		if state == nil {
			t.Fatalf("%s ilanı bulunamadı", d.kanal)
		}
		if state.Title != d.beklenen {
			t.Errorf("%s başlığı %q, %q bekleniyordu — adaptör yanlış "+
				"alandan okuyor", d.kanal, state.Title, d.beklenen)
		}
	}
}
