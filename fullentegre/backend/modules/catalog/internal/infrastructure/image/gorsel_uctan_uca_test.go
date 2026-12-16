// ROL:     DRIVEN ADAPTER
//          Görsel yolunun uçtan uca testi: yükleme ucu, yerel depo ve
//          barındırma zinciri bir arada (change 19, görev 13.3).
// KALIP:   -

package image

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"fullentegre/modules/catalog/internal/application/command"
	"fullentegre/modules/catalog/internal/domain"
)

// TestGorselYuklenirAdresUretilirOluAdresYenilenir, 13.3'ün üç adımını
// TEK ZİNCİRDE koşturur: yükleme ucundan geçip yerele yazılan dosya,
// onun için üretilen herkese açık adres ve o adres öldüğünde yerelden
// yapılan yeniden yükleme.
//
// Üçü ayrı ayrı test ediliyor; buradaki değer ARALARINDAKİ BAĞ. Yükleme
// ucu yerel yolu değil KİMLİK döndürüyor (change 19, 9b kararı); kimlik
// yolu çözemezse zincir sessizce kopar ve ürün kaydedilirken görselin
// yeri bulunamaz.
func TestGorselYuklenirAdresUretilirOluAdresYenilenir(t *testing.T) {
	ctx := context.Background()
	srv, doer := newFakeHostServer(t)

	local := NewLocalStore(t.TempDir())
	host := &PublicHost{client: doer, hosts: []hostOption{
		fakeHost("saglam", srv.URL+"/up/ok", lifetimeForever),
	}}
	store := NewStore(local, host)

	// ── 1 · Görsel yükleniyor ────────────────────────────────────────
	upload := command.NewUploadProductImageHandler(store)
	view, err := upload.Handle(ctx, &command.UploadProductImageRequest{
		SellerID: "11111111-1111-1111-1111-111111111111",
		FileName: "panduf.jpg",
		Content:  base64.StdEncoding.EncodeToString(jpegBytes()),
	})
	if err != nil {
		t.Fatalf("görsel yüklenemedi: %v", err)
	}

	// ── 2 · Adres üretilmiş ve doğrulanmış ───────────────────────────
	if !strings.HasSuffix(view.PublicURL, "/img/good.jpg") {
		t.Fatalf("adres üretilmedi: %q", view.PublicURL)
	}
	if view.ContentType != "image/jpeg" {
		t.Errorf("içerik tipi içerikten okunmadı: %q", view.ContentType)
	}
	// YEREL YOL SIZMIYOR: istemciye yalnız kimlik dönüyor.
	if strings.ContainsAny(view.ImageID, "/\\") {
		t.Errorf("kimlik yerine yol döndü: %q", view.ImageID)
	}

	// ── 3 · Kimlik yerel yolu çözüyor ────────────────────────────────
	localPath, err := store.PathFor(view.ImageID)
	if err != nil {
		t.Fatalf("kimlikten yol çözülemedi: %v", err)
	}

	// ── 4 · Adres ölüyor, yerelden yenileniyor ───────────────────────
	images := []domain.ProductImage{{
		Position:  1,
		Source:    domain.ImageFromFile,
		LocalPath: localPath,
		// Boş gövde döndüren adres: barındırma host'unun bilinen kusuru.
		PublicURL: srv.URL + "/img/empty.jpg",
	}}

	out, err := store.EnsurePublicURLs(ctx, images)
	if err != nil {
		t.Fatalf("ölü adres yenilenemedi: %v", err)
	}
	if !strings.HasSuffix(out[0].PublicURL, "/img/good.jpg") {
		t.Errorf("ölü adres korundu: %q", out[0].PublicURL)
	}
	if out[0].ByteSize == 0 {
		t.Error("boyut yerel kopyadan okunmadı")
	}
}
