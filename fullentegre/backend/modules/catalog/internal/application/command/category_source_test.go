// ROL:     INBOUND PORT
//          Kategori kaynağı komutlarının testi (ADR-0044).
// KALIP:   -

package command_test

import (
	"context"
	"errors"
	"testing"

	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// Kaynak değiştirilebiliyor ve seçenekler sunucudan geliyor.
func TestSetCategorySourceChangesMode(t *testing.T) {
	t.Parallel()

	settings := &fakeCategorySettingsRepo{}
	h := command.NewSetCategorySourceHandler(settings)

	v, err := h.Handle(context.Background(), &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: string(domain.SourceSmart),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if v.Mode != string(domain.SourceSmart) {
		t.Fatalf("mod değişmedi: %q", v.Mode)
	}
	// AKILLI MODDA AĞAÇ DÜZENLENEMİYOR: ekran düğmeleri buna bakıyor.
	if v.Editable {
		t.Fatalf("akıllı modda ağaç düzenlenebilir göründü")
	}
	if len(v.Options) != len(domain.AllCategorySourceModes) {
		t.Fatalf("seçenekler eksik: %#v", v.Options)
	}
	for _, s := range v.Options {
		if s.Title == "" || s.Description == "" {
			t.Fatalf("seçenek metni boş: %#v", s)
		}
	}

	// Sistem moduna dönünce ağaç yeniden düzenlenebiliyor.
	v, err = h.Handle(context.Background(), &command.SetCategorySourceRequest{
		SellerID: sellerID, Mode: string(domain.SourceSystem),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if !v.Editable {
		t.Fatalf("sistem modunda ağaç düzenlenemez göründü")
	}
}

// Tanımsız mod reddediliyor ve satıcı kimliği zorunlu (ADR-0036).
func TestSetCategorySourceRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	h := command.NewSetCategorySourceHandler(&fakeCategorySettingsRepo{})

	if _, err := h.Handle(context.Background(),
		&command.SetCategorySourceRequest{
			SellerID: sellerID, Mode: "akilli",
		}); err == nil {
		t.Fatalf("tanımsız mod kabul edildi")
	}

	if _, err := h.Handle(context.Background(),
		&command.SetCategorySourceRequest{
			Mode: string(domain.SourceSmart),
		}); err == nil {
		t.Fatalf("satıcı kimliği olmadan ayar değişti")
	}
}

// MOD DEĞİŞİMİ ÜRÜNÜN DİĞER KATEGORİSİNİ SİLMİYOR (ADR-0044 §8).
//
// Kullanıcı sistem kategorisiyle ürün açıyor, akıllı moda geçip akıllı
// kategori veriyor, sonra sisteme dönüyor: ilk kategorisi yerinde duruyor.
func TestModeChangeKeepsPreviousCategory(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	products := &fakeProductRepo{}
	settings := &fakeCategorySettingsRepo{}
	source := &fakeSourceCategoryRepo{tree: []domain.SourceCategory{
		{ExternalID: "411", Marketplace: "trendyol", Name: "Çöp Poşeti",
			Path: "Temizlik > Çöp Poşeti", Leaf: true},
	}}
	categories := &fakeProductCategoryRepo{}

	create := command.NewCreateProductHandler(products, newFakeItemRepo(it),
		categories, settings, source, nil, &counterIDGenerator{})
	update := command.NewUpdateProductHandler(products, newFakeItemRepo(it),
		categories, settings, source, nil, &counterIDGenerator{})

	// 1 · Sistem modunda ürün açılıyor, sistem kategorisi veriliyor.
	categories.add(sellerID, "kat-1", "Temizlik")
	v, err := create.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Çöp Poşeti 10'lu", CategoryID: "kat-1",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}
	productID := v.ID

	saved := products.lastSaved()
	if saved.CategoryID != "kat-1" {
		t.Fatalf("sistem kategorisi yazılmadı: %#v", saved)
	}

	// 2 · Akıllı moda geçiliyor ve akıllı kategori veriliyor.
	settings.mode = domain.SourceSmart
	if _, err := update.Handle(context.Background(),
		withProductUpdateDefaults(command.UpdateProductRequest{
			ProductID: productID, SellerID: sellerID,
			Title:                     "Çöp Poşeti 10'lu",
			SourceCategoryMarketplace: "trendyol",
			SourceCategoryExternalID:  "411",
			Variants: []command.ProductVariantInput{{
				Items: []command.ProductItemInput{
					{ItemID: it.ID, Quantity: "1"}},
			}},
		})); err != nil {
		t.Fatalf("akıllı modda güncellenemedi: %v", err)
	}

	saved = products.lastSaved()
	if saved.SourceCategoryExternalID != "411" {
		t.Fatalf("akıllı kategori yazılmadı: %#v", saved)
	}
	// ASIL SINANAN: sistem kategorisi SİLİNMEDİ.
	if saved.CategoryID != "kat-1" {
		t.Fatalf("mod değişimi sistem kategorisini sildi: %q",
			saved.CategoryID)
	}

	// 3 · Sisteme dönülüyor; akıllı kategori de yerinde duruyor.
	settings.mode = domain.SourceSystem
	if _, err := update.Handle(context.Background(),
		withProductUpdateDefaults(command.UpdateProductRequest{
			ProductID: productID, SellerID: sellerID,
			Title:      "Çöp Poşeti 10'lu",
			CategoryID: "kat-1",
			Variants: []command.ProductVariantInput{{
				Items: []command.ProductItemInput{
					{ItemID: it.ID, Quantity: "1"}},
			}},
		})); err != nil {
		t.Fatalf("sistem modunda güncellenemedi: %v", err)
	}

	saved = products.lastSaved()
	if saved.SourceCategoryExternalID != "411" {
		t.Fatalf("geri dönüşte akıllı kategori silindi: %#v", saved)
	}
	if saved.CategoryID != "kat-1" {
		t.Fatalf("sistem kategorisi kayboldu: %q", saved.CategoryID)
	}
}

// ÜRÜN YALNIZ UÇ KATEGORİYE BAĞLANIYOR (ADR-0044 §6).
//
// Pazaryerleri ilanı uç kategoriyle açıyor; üst kategori kaydetmek, ilan
// anında geçersiz olacak bir seçimi saklamak demek.
func TestRejectsProductWithNonLeafCategory(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	settings := &fakeCategorySettingsRepo{mode: domain.SourceSmart}
	source := &fakeSourceCategoryRepo{tree: []domain.SourceCategory{
		{ExternalID: "40", Marketplace: "trendyol", Name: "Temizlik",
			Path: "Temizlik", Leaf: false},
		{ExternalID: "411", Marketplace: "trendyol", Name: "Çöp Poşeti",
			Path: "Temizlik > Çöp Poşeti", Leaf: true},
	}}

	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{}, settings, source, nil, &counterIDGenerator{})

	// Üst kategori: reddediliyor ve sebebi yazılıyor.
	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "40",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	if err == nil {
		t.Fatalf("üst kategoriyle ürün kaydedildi")
	}
	if apperr.CodeOf(err) != "catalog.category_not_leaf" {
		t.Fatalf("beklenmeyen hata: %v (%v)", err, apperr.CodeOf(err))
	}

	// Uç kategori: kabul ediliyor.
	if _, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	})); err != nil {
		t.Fatalf("uç kategori reddedildi: %v", err)
	}
}

// Kaynakta olmayan kategori reddediliyor.
func TestRejectsCategoryMissingFromSource(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{},
		&fakeCategorySettingsRepo{mode: domain.SourceSmart},
		&fakeSourceCategoryRepo{}, nil, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "yok",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	if err == nil {
		t.Fatalf("kaynakta olmayan kategori kabul edildi")
	}
	if apperr.CodeOf(err) != "catalog.category_not_in_source" {
		t.Fatalf("beklenmeyen hata: %v (%v)", err, apperr.CodeOf(err))
	}
}

// KAYNAK CEVAP VERMİYORSA KAYIT REDDEDİLİYOR (ADR-0044 §9).
//
// Sessizce kategorisiz kaydetmek, kullanıcının ürünü eksik olduğunu hiç
// öğrenmemesi olurdu.
func TestRejectsProductWhenSourceUnreachable(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{},
		&fakeCategorySettingsRepo{mode: domain.SourceSmart},
		&fakeSourceCategoryRepo{failure: domain.ErrCategorySourceUnreachable(
			"connection refused")},
		nil, &counterIDGenerator{})

	_, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryMarketplace: "trendyol",
		SourceCategoryExternalID:  "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	}))
	if err == nil {
		t.Fatalf("kaynak kapalıyken ürün kaydedildi")
	}
	if apperr.CodeOf(err) != "catalog.category_source_unreachable" {
		t.Fatalf("red sebebi kategori değil: %v (%v)", err, apperr.CodeOf(err))
	}
}

// Akıllı mod açıkken kaynak hiç kurulmamışsa kategori verilemiyor.
func TestRejectsCategoryWhenSourceNotConfigured(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{},
		&fakeCategorySettingsRepo{mode: domain.SourceSmart},
		nil, nil, &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryExternalID: "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	})); err == nil {
		t.Fatalf("kaynaksız kurulumda kategori kabul edildi")
	}

	// KATEGORİSİZ ÜRÜN DE REDDEDİLİYOR (change 19).
	//
	// Kategori artık zorunlu: kanalların hepsi istiyor ve kategorisiz ürün
	// hiçbir kanala gönderilemiyor. Eskiden isteğe bağlıydı; kullanıcı
	// ürünü kaydedip kategoriyi sonra eklerdi ve gönderim anında
	// takılırdı.
	if _, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	})); err == nil {
		t.Fatalf("kategorisiz ürün kabul edildi")
	}
}

// OKUNDU İŞARETİ GERİYE GİTMİYOR.
//
// İki ekran aynı anda "okudum" derse eski olanı yeni olanı geri almamalı;
// kullanıcı kapattığı şeridi yeniden görürdü.
func TestSeenMarkerNeverMovesBackwards(t *testing.T) {
	t.Parallel()

	settings := &fakeCategorySettingsRepo{}
	h := command.NewMarkCategoryChangesSeenHandler(settings)

	if _, err := h.Handle(context.Background(),
		&command.MarkCategoryChangesSeenRequest{
			SellerID: sellerID, Sequence: 12,
		}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if settings.seen != 12 {
		t.Fatalf("işaret ilerlemedi: %d", settings.seen)
	}

	// Eski sıra geldi: işaret geri gitmiyor.
	if _, err := h.Handle(context.Background(),
		&command.MarkCategoryChangesSeenRequest{
			SellerID: sellerID, Sequence: 5,
		}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if settings.seen != 12 {
		t.Fatalf("işaret geri gitti: %d", settings.seen)
	}

	// Satıcı kimliği zorunlu (ADR-0036).
	if _, err := h.Handle(context.Background(),
		&command.MarkCategoryChangesSeenRequest{Sequence: 20}); err == nil {
		t.Fatalf("satıcı kimliği olmadan işaret ilerledi")
	}
}

// Kaynağın teknik arızası ürün kaydını düşürüyor, yutulmuyor.
func TestSourceFailureIsNotSwallowed(t *testing.T) {
	t.Parallel()

	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	h := command.NewCreateProductHandler(&fakeProductRepo{}, newFakeItemRepo(it),
		&fakeProductCategoryRepo{},
		&fakeCategorySettingsRepo{mode: domain.SourceSmart},
		&fakeSourceCategoryRepo{failure: errors.New("beklenmedik")},
		nil, &counterIDGenerator{})

	if _, err := h.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün",
		SourceCategoryExternalID: "411",
		Variants: []command.ProductVariantInput{{
			Items: []command.ProductItemInput{
				{ItemID: it.ID, Quantity: "1"}},
		}},
	})); err == nil {
		t.Fatalf("kaynak arızası yutuldu ve ürün kategorisiz kaydedildi")
	}
}
