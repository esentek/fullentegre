// ROL:     INBOUND PORT
//          "Ürünü sil" use case'i.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// DeleteProductRequest, ürün silme isteği.
type DeleteProductRequest struct {
	ProductID string `params:"id"`
	SellerID  string `query:"seller_id"`
}

// DeleteProductHandler, ürünü siler.
//
// BAĞLI KALEM VE DEFTERİ ETKİLENMİYOR. Silinen şey satış yüzü; depodaki
// mal yerinde duruyor ve eldeki miktarı değişmiyor (ADR-0043).
//
// Kalem silme komutunun aksine burada ENGEL YOK: ürün kaydı hiçbir
// bakiyenin dayanağı değil. Kalemin silinmesi geçmişi siler, ürününki
// silmez.
//
// GÖRSELLERİN HERKESE AÇIK KOPYALARI host'tan siliniyor (en iyi çaba,
// arka planda). Yerel dosyaya dokunulmuyor.
type DeleteProductHandler struct {
	products application.ProductRepository

	// images, herkese açık kopyaları siliyor. Nil verilebilir: görsel
	// deposu kurulu değilse silinecek kopya da yok.
	images application.PublicImageRemover
}

func NewDeleteProductHandler(
	products application.ProductRepository,
	images application.PublicImageRemover,
) *DeleteProductHandler {
	return &DeleteProductHandler{products: products, images: images}
}

// Handle, ürünü siler. Yanıt gövdesi yok.
func (h *DeleteProductHandler) Handle(ctx context.Context,
	req *DeleteProductRequest) (*application.Empty, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	// Sahiplik: başka satıcının ürünü silinemiyor. Bulunamadı dönüyor;
	// var olup olmadığı sızmıyor.
	p, err := h.products.FindByID(ctx, req.SellerID, req.ProductID)
	if err != nil {
		return nil, err
	}
	if err := h.products.Delete(ctx, req.SellerID, req.ProductID); err != nil {
		return nil, err
	}
	releasePublicImages(ctx, h.products, h.images, req.SellerID, p.Images)
	return &application.Empty{}, nil
}

// publicReleaseTimeout, arka plandaki silme işinin azami süresi.
const publicReleaseTimeout = 2 * time.Minute

// removedImages, eski listede olup yenisinde OLMAYAN herkese açık
// kopyaları verir. Karşılaştırma adrese göre: aynı adres yeni listede
// duruyorsa kopya hâlâ kullanılıyor.
func removedImages(before, after []domain.ProductImage) []domain.ProductImage {
	kept := make(map[string]bool, len(after))
	for _, img := range after {
		if img.PublicURL != "" {
			kept[img.PublicURL] = true
		}
	}
	var out []domain.ProductImage
	for _, img := range before {
		if img.PublicURL != "" && !kept[img.PublicURL] {
			out = append(out, img)
		}
	}
	return out
}

// releasePublicImages, artık kullanılmayan herkese açık kopyaları host'tan
// siler.
//
// EN İYİ ÇABA VE ARKA PLANDA: kullanıcının işlemi bu adımı beklemiyor ve
// silme başarısız olsa da işlem bozulmuyor. Silinemeyen kopyanın süresi
// host'ta kendiliğinden doluyor.
//
// BAŞKA ÜRÜN AYNI ADRESİ KULLANIYORSA SİLİNMİYOR: kopyalanmış üründe iki
// ürün aynı kopyayı paylaşabiliyor.
//
// İSTEĞİN BAĞLAMINDAN KOPUK: cevap döndüğünde isteğin bağlamı iptal
// ediliyor; silme o anda yarıda kesilmesin diye bağlam koparılıp kendi
// süre sınırıyla çalışıyor.
func releasePublicImages(ctx context.Context,
	products application.ProductRepository,
	remover application.PublicImageRemover,
	sellerID string, images []domain.ProductImage) {

	if remover == nil {
		return
	}
	var targets []domain.ProductImage
	for _, img := range images {
		if img.Source == domain.ImageFromFile && img.PublicURL != "" &&
			img.PublicDeleteToken != "" {
			targets = append(targets, img)
		}
	}
	if len(targets) == 0 {
		return
	}

	detached, cancel := context.WithTimeout(context.WithoutCancel(ctx),
		publicReleaseTimeout)
	go func() {
		defer cancel()
		for _, img := range targets {
			inUse, err := products.PublicURLInUse(detached, sellerID, img.PublicURL)
			if err != nil || inUse {
				continue
			}
			_ = remover.RemovePublic(detached, img.PublicURL, img.PublicDeleteToken)
		}
	}()
}
