// ROL:     DRIVEN ADAPTER
//          Ürün başına ilan sayısı ve ham statü özetinin gerçek
//          PostgreSQL ile testi (ana ürünler ekranı · İLAN kolonu).
// KALIP:   -

package postgres_test

import (
	"context"
	"testing"

	"fullentegre/modules/listing/internal/application/command"
	"fullentegre/modules/listing/internal/application/query"
)

// SAYIM ÜRÜN BAŞINA GRUPLANIYOR VE HAM STATÜ ÇEVRİLMİYOR.
//
// Bu testin kırılması, ürün listesindeki İLAN kolonunun yanlış sayı
// yazması demek: kullanıcı ürününün pazaryerinde olduğunu sanıp
// göndermeyi bir daha denemez.
//
// İLANI OLMAYAN ÜRÜN HARİTADA YOK: çağıran taraf onu sıfır sayıyor.
func TestIlanSayilariUrunBasinaGruplaniyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	ilanli := s.threeVariantProduct(t)
	ilansiz := s.katalog.urunAc("Terlik", s.quantity, s.category, s.brand,
		[]string{"8690000000041"})

	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: ilanli, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	// ÜÇ SATIRIN İKİSİ ONAYLI, BİRİ HİÇ OKUNMAMIŞ: ekran ikisini ayrı
	// yazmak zorunda, "durumu bilinmiyor" ile "onaylı" aynı şey değil.
	if _, err := s.pool.Pool.Exec(ctx, `
		UPDATE listing.channel_publications
		   SET external_status = 'APPROVED'
		 WHERE id IN (SELECT id FROM listing.channel_publications
		               WHERE seller_id = $1 AND product_id = $2
		               ORDER BY id LIMIT 2)`,
		sellerID, ilanli); err != nil {
		t.Fatalf("ham statü yazılamadı: %v", err)
	}

	counts, err := s.publications.CountsByProduct(ctx, sellerID,
		[]string{ilanli, ilansiz})
	if err != nil {
		t.Fatalf("ilan sayıları okunamadı: %v", err)
	}

	c := counts[ilanli]
	if c.Total != 3 {
		t.Errorf("toplam %d, 3 bekleniyordu", c.Total)
	}
	if c.ByStatus["APPROVED"] != 2 {
		t.Errorf("APPROVED %d, 2 bekleniyordu: %+v",
			c.ByStatus["APPROVED"], c.ByStatus)
	}
	// STATÜSÜ OKUNMAMIŞ SATIR BOŞ ANAHTARDA.
	if c.ByStatus[""] != 1 {
		t.Errorf("statüsüz satır %d, 1 bekleniyordu: %+v",
			c.ByStatus[""], c.ByStatus)
	}
	if _, ok := counts[ilansiz]; ok {
		t.Errorf("ilanı olmayan ürün haritada: %+v", counts[ilansiz])
	}
}

// SAYIM BAŞKA FİRMANIN İLANINI SAYMIYOR (ADR-0036).
//
// Sorgu yalnız ürün kimliğiyle çalışsaydı başka bir firmanın ilan sayısı
// bu firmanın ekranında görünürdü.
func TestIlanSayilariBaskaFirmayaSizmiyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	productID := s.threeVariantProduct(t)
	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: productID, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	baskaFirma := "44444444-4444-4444-4444-444444444444"
	counts, err := s.publications.CountsByProduct(ctx, baskaFirma,
		[]string{productID})
	if err != nil {
		t.Fatalf("ilan sayıları okunamadı: %v", err)
	}
	if len(counts) != 0 {
		t.Errorf("başka firmaya %d ürünün sayısı döndü: %+v",
			len(counts), counts)
	}

	// SATICI KİMLİĞİ ZORUNLU: kimlik listesiyle tek başına çalışmıyor.
	if _, err := s.publications.CountsByProduct(ctx, "",
		[]string{productID}); err == nil {
		t.Error("satıcı kimliği olmadan sayım yapıldı")
	}
}

// UÇ, İSTENEN HER ÜRÜN İÇİN SATIR DÖNÜYOR — İLANI OLMAYAN İÇİN SIFIRLA.
//
// Yanıttan düşseydi ekranın o satırdaki kolonu boş kalır, kullanıcı
// sorgunun yetişmediğini mi yoksa ilan olmadığını mı anlayamazdı.
//
// SIRA İSTEKTEKİ SIRA: ekran satırları zaten o sırada çizmiş durumda.
func TestIlanSayisiUcuIstenenHerUrunuDonuyor(t *testing.T) {
	s := setupChannelScenario(t)
	ctx := context.Background()

	ilanli := s.threeVariantProduct(t)
	ilansiz := s.katalog.urunAc("Terlik", s.quantity, s.category, s.brand,
		[]string{"8690000000041"})

	tyTemplate := s.template(t, "trendyol", partnerA)
	if _, err := s.saveChannels.Handle(ctx,
		&command.SaveChannelSetupRequest{
			ProductID: ilanli, SellerID: sellerID,
			Targets: []command.ChannelTargetInput{
				{Channel: "trendyol", TargetPartnerID: partnerA,
					TemplateID: tyTemplate, ChannelCategoryExternalID: "1"},
			},
		}); err != nil {
		t.Fatalf("kanal kurulumu yazılamadı: %v", err)
	}

	h := query.NewListListingCountsHandler(s.publications)

	resp, err := h.Handle(ctx, &query.ListListingCountsRequest{
		SellerID: sellerID,
		// BOŞLUKLU VE TEKRARLI LİSTE: ekranın yolladığı dizi elle
		// birleştiriliyor ve tekrar ya da fazladan boşluk olabiliyor.
		ProductIDs: ilansiz + " , " + ilanli + "," + ilansiz + ",",
	})
	if err != nil {
		t.Fatalf("ilan sayıları alınamadı: %v", err)
	}
	if len(resp.Counts) != 2 {
		t.Fatalf("%d satır döndü, 2 bekleniyordu: %+v",
			len(resp.Counts), resp.Counts)
	}
	if resp.Counts[0].ProductID != ilansiz || resp.Counts[0].Total != 0 {
		t.Errorf("ilk satır %+v, ilansız ürün sıfırla bekleniyordu",
			resp.Counts[0])
	}
	if resp.Counts[1].ProductID != ilanli || resp.Counts[1].Total != 3 {
		t.Errorf("ikinci satır %+v, ilanlı ürün 3 ile bekleniyordu",
			resp.Counts[1])
	}

	// ÜRÜN KİMLİĞİ YOKSA BOŞ LİSTE, HATA DEĞİL: süzgeç hiç ürün
	// bulamadığında ekran yine bu ucu çağırıyor.
	bos, err := h.Handle(ctx, &query.ListListingCountsRequest{
		SellerID: sellerID,
	})
	if err != nil {
		t.Fatalf("boş istek hata verdi: %v", err)
	}
	if len(bos.Counts) != 0 {
		t.Errorf("boş istekte %d satır döndü", len(bos.Counts))
	}
}
