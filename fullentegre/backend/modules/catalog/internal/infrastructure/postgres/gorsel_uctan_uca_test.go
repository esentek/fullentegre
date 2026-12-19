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

func (s localOnlyImageStore) Publish(context.Context, string) (
	application.PublicImage, error) {
	return application.PublicImage{}, domain.ErrImageStoreUnavailable()
}

func (s localOnlyImageStore) EnsurePublic(_ context.Context,
	img domain.ProductImage) (domain.ProductImage, bool, error) {
	return img, false, domain.ErrImageStoreUnavailable()
}

func (s localOnlyImageStore) RemovePublic(context.Context, string, string) error {
	return nil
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

// saveUploaded, görseli yerele yazar ve yükleme ucunun yapacağı gibi
// satıcıyla birlikte kaydeder. Herkese açık adres ve anahtar SUNUCUNUN
// ürettiği değerler gibi davranıyor.
func (z gorselZemini) saveUploaded(t *testing.T, seller, name, publicURL,
	token string) (localPath, imageID, contentType string, size int64) {
	t.Helper()
	ctx := context.Background()
	content := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 400)...)
	localPath, contentType, err := z.images.Save(ctx, name, content)
	if err != nil {
		t.Fatalf("görsel yerele yazılamadı: %v", err)
	}
	imageID = filepath.Base(localPath)
	if err := z.products.RecordUploadedImage(ctx, application.UploadedImage{
		ImageID: imageID, SellerID: seller, PublicURL: publicURL,
		PublicDeleteToken: token, ContentType: contentType,
		ByteSize: int64(len(content)),
	}); err != nil {
		t.Fatalf("yükleme kaydı yazılamadı: %v", err)
	}
	return localPath, imageID, contentType, int64(len(content))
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

	localPath, imageID, contentType, size := z.saveUploaded(t, sellerID,
		"panduf.jpg", "https://0x0.st/panduf.jpg", "anahtar-1")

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
			// İSTEMCİNİN YAZDIĞI ADRES KULLANILMIYOR: sunucu kendi
			// kaydındaki adresi yazıyor.
			PublicURL: "https://ornek/panduf.jpg", ContentType: contentType,
			ByteSize: size,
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
	if img.PublicURL != "https://0x0.st/panduf.jpg" {
		t.Errorf("sunucunun ürettiği adres saklanmadı: %q", img.PublicURL)
	}
	if img.PublicDeleteToken != "anahtar-1" {
		t.Errorf("silme anahtarı saklanmadı: %q", img.PublicDeleteToken)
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

	_, imageID, contentType, size := z.saveUploaded(t, sellerID,
		"vitrin.jpg", "https://0x0.st/vitrin.jpg", "")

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
				ContentType: contentType, ByteSize: size},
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
	if row.ImageURL != "https://0x0.st/vitrin.jpg" {
		t.Errorf("vitrin görseli %q, ilk görselin adresi bekleniyordu",
			row.ImageURL)
	}
}

// BAŞKA SATICININ YÜKLEDİĞİ GÖRSEL BAĞLANAMIYOR (ADR-0036).
//
// Görsel kimliği dosya adı; bilen biri onu kendi ürününe bağlamaya
// kalkarsa "bulunamadı" alıyor. Aynı satıcının görseli bağlanıyor.
func TestEndToEndForeignUploadedImageCannotBeAttached(t *testing.T) {
	z := setupGorselZemini(t)
	ctx := context.Background()

	_, foreignID, _, _ := z.saveUploaded(t, otherSeller, "yabanci.jpg",
		"https://0x0.st/yabanci.jpg", "yabanci-anahtar")

	item, err := z.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Panduf kalemi", StockCode: "PNDF-YBN",
		UnitID: z.quantity, ItemType: string(domain.TypeResaleGood),
	})
	if err != nil {
		t.Fatalf("kalem açılamadı: %v", err)
	}
	request := func(imageID string) *command.CreateProductRequest {
		return &command.CreateProductRequest{
			SellerID: sellerID, OwnerPartnerID: sellerID,
			Title: "Panduf", Description: "Deneme açıklaması",
			CategoryID: z.category, BrandID: z.brand,
			Variants: []command.ProductVariantInput{{
				Barcode: "8690000000099", SalePrice: "100",
				Items: []command.ProductItemInput{
					{ItemID: item.ID, Quantity: "1"}},
			}},
			Images: []command.ProductImageInput{{Source: "file", ImageID: imageID}},
		}
	}

	_, err = z.createProduct.Handle(ctx, request(foreignID))
	expectCode(t, err, "catalog.product_image_unknown",
		"başka satıcının görselini bağlama")

	// Hiç kaydı olmayan (yüklenmemiş) dosya da bağlanamıyor.
	_, err = z.createProduct.Handle(ctx, request("00000000-0000-0000-0000-000000000000.jpg"))
	expectCode(t, err, "catalog.product_image_unknown", "kaydı olmayan görsel")
}

// ADRES YENİLEME VE "HÂLÂ KULLANILIYOR MU" SORUSU SATICIYA BAĞLI.
func TestEndToEndPublicURLRefreshAndInUse(t *testing.T) {
	z := setupGorselZemini(t)
	ctx := context.Background()

	_, imageID, _, _ := z.saveUploaded(t, sellerID, "yenile.jpg",
		"https://0x0.st/eski.jpg", "eski-anahtar")
	item, err := z.createItem.Handle(ctx, &command.CreateItemRequest{
		SellerID: sellerID, Name: "Panduf kalemi", StockCode: "PNDF-YNL",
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
			Barcode: "8690000000098", SalePrice: "100",
			Items: []command.ProductItemInput{{ItemID: item.ID, Quantity: "1"}},
		}},
		Images: []command.ProductImageInput{{Source: "file", ImageID: imageID}},
	})
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}

	inUse, err := z.products.PublicURLInUse(ctx, sellerID, "https://0x0.st/eski.jpg")
	if err != nil || !inUse {
		t.Fatalf("kullanılan adres kullanılmıyor göründü: %v %v", inUse, err)
	}
	if inUse, _ := z.products.PublicURLInUse(ctx, otherSeller,
		"https://0x0.st/eski.jpg"); inUse {
		t.Error("başka satıcı adresi kullanıyor göründü")
	}

	p, err := z.products.FindByID(ctx, sellerID, resp.ID)
	if err != nil {
		t.Fatalf("ürün okunamadı: %v", err)
	}
	// Başka satıcı adresi değiştiremiyor.
	_ = z.products.SetImagePublicURL(ctx, otherSeller, p.Images[0].ID,
		"https://0x0.st/kotu.jpg", "kotu")
	if err := z.products.SetImagePublicURL(ctx, sellerID, p.Images[0].ID,
		"https://0x0.st/yeni.jpg", "yeni-anahtar"); err != nil {
		t.Fatalf("adres yenilenemedi: %v", err)
	}
	p, _ = z.products.FindByID(ctx, sellerID, resp.ID)
	if p.Images[0].PublicURL != "https://0x0.st/yeni.jpg" ||
		p.Images[0].PublicDeleteToken != "yeni-anahtar" {
		t.Errorf("adres yenilenmedi: %+v", p.Images[0])
	}
	if inUse, _ := z.products.PublicURLInUse(ctx, sellerID,
		"https://0x0.st/eski.jpg"); inUse {
		t.Error("eski adres hâlâ kullanılıyor göründü")
	}
}
