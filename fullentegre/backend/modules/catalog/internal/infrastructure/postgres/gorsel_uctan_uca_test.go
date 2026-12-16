// ROL:     DRIVEN ADAPTER
//          Ürün görselinin yerel kaynağı ve herkese açık adresi gerçek
//          PostgreSQL'de saklanıyor mu.
//
//          KATALOG'DA DURUYOR, Listeleme'de değil: görsel ürünün verisi
//          ve dosya Katalog'un sorumluluğunda. Listeleme ona hiç
//          dokunmuyor, yalnız çözülmüş adresi alıyor (ADR-0055 §2).
// KALIP:   -

package postgres_test

import (
	"context"
	"path/filepath"
	"testing"

	"fullentegre/modules/catalog"
	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/modules/catalog/internal/infrastructure/image"
	"fullentegre/modules/catalog/internal/infrastructure/postgres"
	"fullentegre/pkg/database"
	"fullentegre/pkg/testdb"
)

// localOnlyImageStore, ImageStore port'unun yalnız YEREL yarısını
// karşılar: dosyayı diske yazıyor ve kimlikten yolu çözüyor.
//
// Herkese açık adres üretmeye kalkarsa test ağ istiyor demektir ve
// hatayla düşüyor — sessizce boş adres döndürmekten iyi. Adres üretimi
// ve yenilenmesi infrastructure/image altındaki uçtan uca testte, sahte
// host sunucusuna karşı sınanıyor.
type localOnlyImageStore struct {
	local *image.LocalStore
}

func (s localOnlyImageStore) Save(ctx context.Context, name string,
	content []byte) (string, string, error) {
	return s.local.Save(ctx, name, content)
}

func (s localOnlyImageStore) PathFor(name string) (string, error) {
	return s.local.PathFor(name)
}

func (s localOnlyImageStore) PublicURL(context.Context, string) (string, error) {
	return "", domain.ErrImageStoreUnavailable()
}

func (s localOnlyImageStore) Verify(context.Context, string) error {
	return domain.ErrImageStoreUnavailable()
}

var _ application.ImageStore = localOnlyImageStore{}

// gorselZemini, görsel testinin kendi kurulumu.
type gorselZemini struct {
	pool *database.Pool

	products *postgres.ProductRepo
	images   localOnlyImageStore

	createItem    *command.CreateItemHandler
	createProduct *command.CreateProductHandler

	quantity string
	category string
	brand    string
}

func setupGorselZemini(t *testing.T) gorselZemini {
	t.Helper()

	pool := testdb.Start(t, catalog.Migrations())

	items := postgres.NewItemRepo(pool.Pool)
	units := postgres.NewUnitRepo(pool.Pool)
	products := postgres.NewProductRepo(pool.Pool)
	categories := postgres.NewProductCategoryRepo(pool.Pool)
	settings := postgres.NewCategorySettingsRepo(pool.Pool)
	tree := postgres.NewSourceCategoryRepo(pool.Pool)
	ids := categoryIDGenerator{pool: pool}
	images := localOnlyImageStore{local: image.NewLocalStore(t.TempDir())}

	z := gorselZemini{
		pool:       pool,
		products:   products,
		images:     images,
		createItem: command.NewCreateItemHandler(items, units, ids),
		createProduct: command.NewCreateProductHandler(products, items,
			categories, settings, tree, images, ids),
	}
	z.quantity = z.insertUnit(t)
	z.category = z.insertCategory(t)
	z.brand = z.insertBrand(t)
	return z
}

func (z gorselZemini) insertUnit(t *testing.T) string {
	t.Helper()
	var id string
	err := z.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.units (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'adet')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("birim açılamadı: %v", err)
	}
	return id
}

// insertBrand, markayı açar. MARKA ZORUNLU ve yabancı anahtarı var.
func (z gorselZemini) insertBrand(t *testing.T) string {
	t.Helper()
	var id string
	err := z.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.brands (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'Deneme Marka')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("marka açılamadı: %v", err)
	}
	return id
}

// insertCategory, sistem kategorisini açar. KATEGORİ ZORUNLU.
func (z gorselZemini) insertCategory(t *testing.T) string {
	t.Helper()
	var id string
	err := z.pool.Pool.QueryRow(context.Background(), `
		INSERT INTO catalog.product_categories (id, seller_id, name)
		VALUES (gen_random_uuid(), $1, 'Deneme Kategori')
		RETURNING id::text`, sellerID).Scan(&id)
	if err != nil {
		t.Fatalf("kategori açılamadı: %v", err)
	}
	return id
}

// YÜKLENEN GÖRSELİN YEREL KAYNAĞI VE HERKESE AÇIK ADRESİ SAKLANIYOR.
//
// ASIL KAYNAK YEREL DOSYA: kanala verilen adres tek kullanımlık ve
// süresi dolunca yeniden üretilmek zorunda. Yerel yol kaydedilmezse ölü
// adres yenilenemez ve görsel bir daha hiçbir kanala gidemez.
func TestEndToEndUploadedImageKeepsLocalSourceAndPublicURL(t *testing.T) {
	z := setupGorselZemini(t)
	ctx := context.Background()

	content := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 400)...)
	localPath, contentType, err := z.images.Save(ctx, "panduf.jpg", content)
	if err != nil {
		t.Fatalf("görsel yerele yazılamadı: %v", err)
	}
	imageID := filepath.Base(localPath)

	item, err := z.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Panduf kalemi", StockCode: "PNDF-9",
		UnitID: z.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	resp, err := z.createProduct.Handle(ctx, &command.CreateProductRequest{
		SellerID: sellerID, OwnerPartnerID: sellerID,
		Title: "Panduf", Description: "Deneme açıklaması",
		CategoryID: z.category, BrandID: z.brand,
		Variants: []command.ProductVariantInput{{
			Barcode: "8690000000077", SalePrice: "100",
			Items: []command.ProductItemInput{
				{ItemID: item.ID, Quantity: "1"}},
		}},
		Images: []command.ProductImageInput{{
			Source: "file", ImageID: imageID,
			PublicURL: "https://ornek/panduf.jpg", ContentType: contentType,
			ByteSize: int64(len(content)),
		}},
	})
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}

	p, err := z.products.FindByID(ctx, sellerID, resp.ID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	if len(p.Images) != 1 {
		t.Fatalf("görsel sayısı %d, 1 bekleniyordu", len(p.Images))
	}
	img := p.Images[0]
	if img.Source != domain.ImageFromFile {
		t.Errorf("kaynak %q, \"file\" bekleniyordu", img.Source)
	}
	if img.LocalPath != localPath {
		t.Errorf("yerel yol saklanmadı: %q", img.LocalPath)
	}
	if img.PublicURL != "https://ornek/panduf.jpg" {
		t.Errorf("herkese açık adres saklanmadı: %q", img.PublicURL)
	}
	if img.ContentType != contentType {
		t.Errorf("içerik tipi saklanmadı: %q", img.ContentType)
	}
}

// ÜRÜN LİSTESİ VİTRİN GÖRSELİNİ VE VARYANT SAYISINI TEK SORGUDA VERİYOR.
//
// VİTRİN = POSITION'I EN KÜÇÜK OLAN görsel. Ekran satırda tek bir küçük
// resim çiziyor; görsellerin tamamı yalnız tek ürün sorgusunda dönüyor.
//
// SATIR BAŞINA SORGU AÇILMIYOR: adres aynı sorgudaki LATERAL alt
// sorgudan geliyor. Ürün başına ayrı sorgu açılsaydı yüz ürünlük sayfa
// yüz sorgu ederdi.
func TestEndToEndProductListCarriesCoverImageAndVariantCount(t *testing.T) {
	z := setupGorselZemini(t)
	ctx := context.Background()

	content := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 400)...)
	localPath, contentType, err := z.images.Save(ctx, "vitrin.jpg", content)
	if err != nil {
		t.Fatalf("görsel yerele yazılamadı: %v", err)
	}
	imageID := filepath.Base(localPath)

	item, err := z.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Panduf kalemi", StockCode: "PNDF-7",
		UnitID: z.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}

	varyant := func(barkod string) command.ProductVariantInput {
		return command.ProductVariantInput{
			Barcode: barkod, SalePrice: "100",
			Items: []command.ProductItemInput{
				{ItemID: item.ID, Quantity: "1"}},
		}
	}

	resp, err := z.createProduct.Handle(ctx, &command.CreateProductRequest{
		SellerID: sellerID, OwnerPartnerID: sellerID,
		Title: "Panduf", Description: "Deneme açıklaması",
		CategoryID: z.category, BrandID: z.brand,
		Variants: []command.ProductVariantInput{
			varyant("8690000000081"), varyant("8690000000082"),
		},
		// İLK GÖRSEL YÜKLENEN DOSYA: özgün adresi yok, herkese açık
		// adresi var. Vitrin adresi o yüzden COALESCE ile çözülüyor.
		Images: []command.ProductImageInput{
			{Source: "file", ImageID: imageID,
				PublicURL:   "https://ornek/vitrin.jpg",
				ContentType: contentType, ByteSize: int64(len(content))},
			{Source: "url", OriginalURL: "https://ornek/ikinci.jpg"},
		},
	})
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}

	rows, _, err := z.products.List(ctx, application.ProductFilter{
		SellerID: sellerID, Limit: 10,
	})
	if err != nil {
		t.Fatalf("ürün listesi okunamadı: %v", err)
	}

	var row *application.ProductRow
	for i := range rows {
		if rows[i].ID == resp.ID {
			row = &rows[i]
		}
	}
	if row == nil {
		t.Fatalf("açılan ürün listede yok: %+v", rows)
	}
	if row.VariantCount != 2 {
		t.Errorf("varyant sayısı %d, 2 bekleniyordu", row.VariantCount)
	}
	if row.ImageURL != "https://ornek/vitrin.jpg" {
		t.Errorf("vitrin görseli %q, ilk görselin adresi bekleniyordu",
			row.ImageURL)
	}
}
