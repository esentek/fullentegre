// ROL:     DRIVEN ADAPTER
//          Ürün görseli komutlarının güvenlik testleri: görsel sahipliği,
//          istemcinin yazdığı adresin kullanılmaması ve üründen çıkan
//          görselin herkese açık kopyasının silinmesi.
// KALIP:   -

package command_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
)

// fakeImageStore, görsel deposunun sahtesi. Kimlik yolu "/depo/<kimlik>"
// ve silme çağrılarını kaydediyor.
type fakeImageStore struct {
	mu      sync.Mutex
	removed map[string]string // adres → anahtar
	signal  chan struct{}
}

func newFakeImageStore() *fakeImageStore {
	return &fakeImageStore{removed: map[string]string{},
		signal: make(chan struct{}, 16)}
}

func (s *fakeImageStore) Save(context.Context, string, []byte) (string, string, error) {
	return "/depo/yeni.jpg", "image/jpeg", nil
}

func (s *fakeImageStore) Publish(context.Context, string) (application.PublicImage, error) {
	return application.PublicImage{URL: "https://0x0.st/yeni.jpg", DeleteToken: "t"}, nil
}

func (s *fakeImageStore) Verify(context.Context, string) error { return nil }

func (s *fakeImageStore) EnsurePublic(_ context.Context, img domain.ProductImage) (
	domain.ProductImage, bool, error) {
	return img, false, nil
}

func (s *fakeImageStore) PathFor(name string) (string, error) { return "/depo/" + name, nil }

func (s *fakeImageStore) RemovePublic(_ context.Context, url, token string) error {
	s.mu.Lock()
	s.removed[url] = token
	s.mu.Unlock()
	s.signal <- struct{}{}
	return nil
}

// waitRemoved, arka plandaki silmenin bitmesini bekler.
func (s *fakeImageStore) waitRemoved(t *testing.T, n int) map[string]string {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-s.signal:
		case <-time.After(2 * time.Second):
			t.Fatalf("%d silme bekleniyordu, %d geldi", n, i)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for k, v := range s.removed {
		out[k] = v
	}
	return out
}

// noMoreRemovals, beklenmeyen bir silme olmadığını doğrular.
func (s *fakeImageStore) noMoreRemovals(t *testing.T) {
	t.Helper()
	select {
	case <-s.signal:
		t.Fatalf("beklenmeyen silme: %v", s.removed)
	case <-time.After(200 * time.Millisecond):
	}
}

type imageFixture struct {
	products *fakeProductRepo
	images   *fakeImageStore
	create   *command.CreateProductHandler
	update   *command.UpdateProductHandler
	remove   *command.DeleteProductHandler
	itemID   string
}

func newImageFixture(t *testing.T) imageFixture {
	t.Helper()
	it := item(t, "it-1", "Bebek bezi", "BEZ-1", unitPiece)
	products := &fakeProductRepo{}
	images := newFakeImageStore()
	ids := &counterIDGenerator{}
	categories := &fakeProductCategoryRepo{}
	categories.add(sellerID, "kat-1", "Bebek")
	return imageFixture{
		products: products, images: images, itemID: it.ID,
		create: command.NewCreateProductHandler(products, newFakeItemRepo(it),
			categories, &fakeCategorySettingsRepo{}, nil, images, ids),
		update: command.NewUpdateProductHandler(products, newFakeItemRepo(it),
			categories, &fakeCategorySettingsRepo{}, nil, images, ids),
		remove: command.NewDeleteProductHandler(products, images),
	}
}

func (f imageFixture) variants() []command.ProductVariantInput {
	return []command.ProductVariantInput{{
		Items: []command.ProductItemInput{{ItemID: f.itemID, Quantity: "1"}},
	}}
}

// BAŞKA SATICININ GÖRSELİ BAĞLANAMIYOR ve istemcinin yazdığı adres
// kullanılmıyor.
func TestCreateProductImageOwnershipAndServerURL(t *testing.T) {
	f := newImageFixture(t)
	_ = f.products.RecordUploadedImage(context.Background(), application.UploadedImage{
		ImageID: "benim.jpg", SellerID: sellerID,
		PublicURL: "https://0x0.st/benim.jpg", PublicDeleteToken: "a1"})
	_ = f.products.RecordUploadedImage(context.Background(), application.UploadedImage{
		ImageID: "yabanci.jpg", SellerID: "baska-satici",
		PublicURL: "https://0x0.st/yabanci.jpg", PublicDeleteToken: "b1"})

	_, err := f.create.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün", CategoryID: "kat-1", Variants: f.variants(),
		Images: []command.ProductImageInput{{Source: "file", ImageID: "yabanci.jpg"}},
	}))
	expectCode(t, err, "catalog.product_image_unknown", "başka satıcının görseli")

	_, err = f.create.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün", CategoryID: "kat-1", Variants: f.variants(),
		Images: []command.ProductImageInput{{Source: "file", ImageID: "benim.jpg",
			PublicURL: "http://169.254.169.254/latest/meta-data"}},
	}))
	if err != nil {
		t.Fatalf("kendi görseli bağlanamadı: %v", err)
	}
	img := f.products.lastSaved().Images[0]
	if img.PublicURL != "https://0x0.st/benim.jpg" || img.PublicDeleteToken != "a1" {
		t.Fatalf("adres sunucunun kaydından gelmedi: %+v", img)
	}

	// Yapıştırılan adreste de istemcinin public_url'i yazılmıyor.
	_, err = f.create.Handle(context.Background(), withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün", CategoryID: "kat-1", Variants: f.variants(),
		Images: []command.ProductImageInput{{Source: "url",
			OriginalURL: "https://tedarikci.example/1.jpg",
			PublicURL:   "http://10.0.0.1/ic"}},
	}))
	if err != nil {
		t.Fatalf("yapıştırılan adres reddedildi: %v", err)
	}
	if got := f.products.lastSaved().Images[0].PublicURL; got != "" {
		t.Fatalf("istemcinin adresi yazıldı: %q", got)
	}
}

// ÜRÜNDEN ÇIKARILAN GÖRSELİN KOPYASI SİLİNİYOR; kalan görsele ve başka
// üründe kullanılan adrese dokunulmuyor. Ürün silinince kalanlar da
// siliniyor.
func TestRemovedProductImagesAreDeletedFromHost(t *testing.T) {
	f := newImageFixture(t)
	ctx := context.Background()
	for _, id := range []string{"a.jpg", "b.jpg", "c.jpg"} {
		_ = f.products.RecordUploadedImage(ctx, application.UploadedImage{
			ImageID: id, SellerID: sellerID,
			PublicURL: "https://0x0.st/" + id, PublicDeleteToken: "tok-" + id})
	}
	v, err := f.create.Handle(ctx, withProductDefaults(command.CreateProductRequest{
		SellerID: sellerID, Title: "Ürün", CategoryID: "kat-1", Variants: f.variants(),
		Images: []command.ProductImageInput{
			{Source: "file", ImageID: "a.jpg"},
			{Source: "file", ImageID: "b.jpg"},
			{Source: "file", ImageID: "c.jpg"},
		},
	}))
	if err != nil {
		t.Fatalf("ürün açılamadı: %v", err)
	}

	// b başka bir üründe de kullanılıyor: silinmemeli.
	f.products.inUse = map[string]bool{"https://0x0.st/b.jpg": true}

	_, err = f.update.Handle(ctx, withProductUpdateDefaults(command.UpdateProductRequest{
		ProductID: v.ID, SellerID: sellerID, Title: "Ürün", CategoryID: "kat-1", Variants: f.variants(),
		Images: []command.ProductImageInput{{Source: "file", ImageID: "c.jpg"}},
	}))
	if err != nil {
		t.Fatalf("ürün güncellenemedi: %v", err)
	}
	removed := f.images.waitRemoved(t, 1)
	if removed["https://0x0.st/a.jpg"] != "tok-a.jpg" {
		t.Fatalf("çıkarılan görsel silinmedi: %v", removed)
	}
	f.images.noMoreRemovals(t)

	if _, err := f.remove.Handle(ctx, &command.DeleteProductRequest{
		ProductID: v.ID, SellerID: sellerID}); err != nil {
		t.Fatalf("ürün silinemedi: %v", err)
	}
	removed = f.images.waitRemoved(t, 1)
	if removed["https://0x0.st/c.jpg"] != "tok-c.jpg" {
		t.Fatalf("silinen ürünün görseli silinmedi: %v", removed)
	}
}
