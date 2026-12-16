// ROL:     DOMAIN
//          "Satıcı / Pazaryeri Ürünleri" ekranının sol kenarını ve
//          sekmelerini besleyen sorgunun sınaması.
// KALIP:   -

package query

import (
	"context"
	"errors"
	"testing"

	"fullentegre/modules/listing/internal/application"
)

// sahteMagazaBaglantilari, doğrulanmış bağlantıları taklit eder.
type sahteMagazaBaglantilari struct {
	firma     string
	firmaHata error
	liste     []application.MarketplaceConnection
}

func (b sahteMagazaBaglantilari) List(context.Context) (
	[]application.MarketplaceConnection, error) {
	return b.liste, nil
}

func (b sahteMagazaBaglantilari) OwnerPartnerID(context.Context) (
	string, error) {
	if b.firmaHata != nil {
		return "", b.firmaHata
	}
	return b.firma, nil
}

// sahteSaticiDefteri, satıcı adlarının kaynağı.
type sahteSaticiDefteri struct{ kayitlar []application.NamedRecord }

func (d sahteSaticiDefteri) List(context.Context) (
	[]application.NamedRecord, error) {
	return d.kayitlar, nil
}

// sahteOkunabilirKanal, ilan okuma adaptörü olan bir kanal.
type sahteOkunabilirKanal struct{ kanal string }

func (c sahteOkunabilirKanal) Channel() string { return c.kanal }

func (c sahteOkunabilirKanal) ListAll(context.Context, map[string]string,
	func(application.ChannelListingRecord) error) error {
	return nil
}

func magazaSorgusu(b sahteMagazaBaglantilari,
	d sahteSaticiDefteri, kanallar ...string) *ListChannelStoresHandler {

	cats := make([]application.ChannelListingCatalog, 0, len(kanallar))
	for _, k := range kanallar {
		cats = append(cats, sahteOkunabilirKanal{kanal: k})
	}
	return NewListChannelStoresHandler(b, d, cats)
}

// FİRMA KİMLİĞİ YANITTA DÖNÜYOR.
//
// Yaşanmış hata: ekran tıklanan MAĞAZANIN kimliğini `seller_id` olarak
// gönderiyordu. Oysa gelen kutusu satırlarının sahibi her zaman firma
// (ADR-0048 §4); mağaza kimliği `target_partner_id`. İkisi
// karıştırılınca firmanın kendi sekmesi dışındaki her sekme boş
// görünüyordu — müşteri satıcının kimliğiyle sorulan sorgu hiçbir satır
// bulmuyor. Ekranın firmayı başka bir kaynaktan öğrenme imkânı yok.
func TestChannelStoresFirmaKimligiDonuyor(t *testing.T) {
	h := magazaSorgusu(
		sahteMagazaBaglantilari{
			firma: "firma-1",
			liste: []application.MarketplaceConnection{
				{PartnerID: "firma-1", Channel: "trendyol"},
			},
		},
		sahteSaticiDefteri{kayitlar: []application.NamedRecord{
			{ID: "firma-1", Name: "Yazan Teknoloji"},
		}},
		"trendyol")

	out, err := h.Handle(context.Background(), &ListChannelStoresRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if out.OwnerPartnerID != "firma-1" {
		t.Errorf("firma kimliği %q, beklenen %q",
			out.OwnerPartnerID, "firma-1")
	}
}

// FİRMA KAYDI YOKSA LİSTE YİNE DÖNÜYOR.
//
// Mağazalarını hiç göremeyen bir ekran, eksik bir alandan çok daha
// ağır bir cevap olurdu.
func TestChannelStoresFirmaYokkaListeDuruyor(t *testing.T) {
	h := magazaSorgusu(
		sahteMagazaBaglantilari{
			firmaHata: errors.New("firma kaydı yok"),
			liste: []application.MarketplaceConnection{
				{PartnerID: "magaza-1", Channel: "trendyol"},
			},
		},
		sahteSaticiDefteri{}, "trendyol")

	out, err := h.Handle(context.Background(), &ListChannelStoresRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if out.OwnerPartnerID != "" {
		t.Errorf("firma kimliği dolu geldi: %q", out.OwnerPartnerID)
	}
	if len(out.Channels) != 1 {
		t.Fatalf("kanal sayısı %d, beklenen 1", len(out.Channels))
	}
}

// İLAN OKUMA ADAPTÖRÜ OLMAYAN KANAL LİSTEDE YOK.
//
// Bağlantı kurulmuş olabilir ama o pazaryerinin ilan okuma kodu henüz
// yazılmamış olabilir; listelenirse kullanıcı hiç dolmayacak bir
// sekmeye tıklar ve sebebini hiçbir yerde göremez.
func TestChannelStoresOkunamayanKanaliGostermiyor(t *testing.T) {
	h := magazaSorgusu(
		sahteMagazaBaglantilari{
			firma: "firma-1",
			liste: []application.MarketplaceConnection{
				{PartnerID: "firma-1", Channel: "trendyol"},
				{PartnerID: "firma-1", Channel: "ciceksepeti"},
			},
		},
		sahteSaticiDefteri{}, "trendyol")

	out, _ := h.Handle(context.Background(), &ListChannelStoresRequest{})
	if len(out.Channels) != 1 || out.Channels[0].Channel != "trendyol" {
		t.Fatalf("kanallar: %+v", out.Channels)
	}
}

// MAĞAZALAR ADA GÖRE SIRALI VE HER KANALDA KENDİ HESABI OLANLAR.
//
// Sıra sabit olmazsa sekmeler istekten isteğe yer değiştiriyor.
func TestChannelStoresMagazalariSiraliVeKanalaGoreVeriyor(t *testing.T) {
	h := magazaSorgusu(
		sahteMagazaBaglantilari{
			firma: "firma-1",
			liste: []application.MarketplaceConnection{
				{PartnerID: "firma-1", Channel: "trendyol"},
				{PartnerID: "magaza-2", Channel: "trendyol"},
				{PartnerID: "magaza-2", Channel: "n11"},
			},
		},
		sahteSaticiDefteri{kayitlar: []application.NamedRecord{
			{ID: "firma-1", Name: "Yazan Teknoloji"},
			{ID: "magaza-2", Name: "F&Y Teknoloji"},
		}},
		"trendyol", "n11")

	out, _ := h.Handle(context.Background(), &ListChannelStoresRequest{})
	if len(out.Channels) != 2 {
		t.Fatalf("kanal sayısı %d, beklenen 2", len(out.Channels))
	}
	// Kanallar da kod sırasında: n11, trendyol.
	if out.Channels[0].Channel != "n11" {
		t.Errorf("ilk kanal %q", out.Channels[0].Channel)
	}
	if len(out.Channels[0].Stores) != 1 {
		t.Errorf("n11 mağaza sayısı %d, beklenen 1",
			len(out.Channels[0].Stores))
	}
	ty := out.Channels[1].Stores
	if len(ty) != 2 {
		t.Fatalf("trendyol mağaza sayısı %d, beklenen 2", len(ty))
	}
	if ty[0].Name != "F&Y Teknoloji" || ty[1].Name != "Yazan Teknoloji" {
		t.Errorf("sıra bozuk: %q, %q", ty[0].Name, ty[1].Name)
	}
}
