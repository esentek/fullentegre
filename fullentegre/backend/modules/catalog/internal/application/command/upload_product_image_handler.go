// ROL:     INBOUND PORT
//          Yüklenen görseli yerele yazar ve herkese açık adrese çevirir
//          (change 19).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"strings"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// UploadProductImageRequest, görsel yükleme isteği.
type UploadProductImageRequest struct {
	SellerID string `json:"seller_id"`

	// FileName, kullanıcının dosya adı. YALNIZ UZANTI İÇİN okunuyor;
	// dosya adını BİZ üretiyoruz (ADR-0036 §16), yoksa yol kaçışı
	// mümkün olurdu.
	FileName string `json:"file_name"`

	// Content, dosyanın base64 gövdesi.
	//
	// NEDEN BASE64: masaüstü istemci dosyayı JSON gövdesinde gönderiyor
	// ve çok parçalı form kurmak Qt tarafında fazladan iş. Görseller
	// birkaç megabayt; bu boyutta base64'ün şişmesi (üçte bir) kabul
	// edilebilir.
	Content string `json:"content"`
}

// UploadProductImageHandler, görseli alır ve adrese çevirir.
//
// İKİ ADIM, İKİSİ DE ZORUNLU:
//   - dosya YERELE yazılıyor ve ASIL KAYNAK o oluyor
//   - kanalın erişeceği herkese açık adres üretiliyor
//
// Kanal bizden dosya kabul etmiyor; yalnız adres istiyor ve o adrese
// kendisi gidip indiriyor. Adres tek kullanımlık: ölürse yerelden
// yeniden üretiliyor.
//
// YÜKLEYEN SATICI KAYDEDİLİYOR: ürün kaydedilirken görsel kimliği bu
// kayıtla eşleştiriliyor ve başka satıcının görseli bağlanamıyor.
type UploadProductImageHandler struct {
	images   application.ImageStore
	products application.ProductRepository
}

func NewUploadProductImageHandler(
	images application.ImageStore,
	products application.ProductRepository,
) *UploadProductImageHandler {
	return &UploadProductImageHandler{images: images, products: products}
}

// Handle, görseli yükler.
func (h *UploadProductImageHandler) Handle(ctx context.Context,
	req *UploadProductImageRequest) (*application.ProductImageView, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if h.images == nil {
		return nil, domain.ErrImageStoreUnavailable()
	}

	content, err := base64.StdEncoding.DecodeString(
		stripDataURLPrefix(req.Content))
	if err != nil {
		return nil, domain.ErrProductImageSourceInvalid()
	}
	if len(content) == 0 {
		return nil, domain.ErrProductImageSourceInvalid()
	}

	// BİÇİM İÇERİKTEN DOĞRULANIYOR: uzantıya güvenilmiyor. Uzantısı
	// görsel olan ama içeriği başka bir dosya, kanalın indirme adımında
	// sessizce patlardı.
	localPath, contentType, err := h.images.Save(ctx, req.FileName, content)
	if err != nil {
		return nil, err
	}

	public, err := h.images.Publish(ctx, localPath)
	if err != nil {
		return nil, err
	}

	imageID := filepath.Base(localPath)
	if err := h.products.RecordUploadedImage(ctx, application.UploadedImage{
		ImageID:           imageID,
		SellerID:          req.SellerID,
		PublicURL:         public.URL,
		PublicDeleteToken: public.DeleteToken,
		ContentType:       contentType,
		ByteSize:          int64(len(content)),
	}); err != nil {
		// Kayıt yazılamadıysa görsel hiçbir ürüne bağlanamaz; dışarıda
		// sahipsiz kopya bırakılmıyor.
		_ = h.images.RemovePublic(ctx, public.URL, public.DeleteToken)
		return nil, err
	}

	return &application.ProductImageView{
		// ImageID, görselin KİMLİĞİ. İstemci ürünü kaydederken bunu geri
		// gönderiyor ve sunucu yerel yolu ondan çözüyor.
		//
		// YEREL YOL DÖNMÜYOR: sunucunun dosya yolu istemciye sızmamalı
		// ve istemci istediği yolu yazabilmemeli.
		//
		// filepath.Base, path.Base DEĞİL: yerel depo yolu işletim
		// sisteminin ayracıyla kuruyor. Windows'ta path.Base ters
		// bölüyü ayraç saymıyor ve bütün yolu kimlik diye döndürüyordu.
		//
		// SİLME ANAHTARI DÖNMÜYOR: sunucuda kalıyor.
		ImageID:     imageID,
		Source:      string(domain.ImageFromFile),
		PublicURL:   public.URL,
		ContentType: contentType,
		ByteSize:    int64(len(content)),
	}, nil
}

// stripDataURLPrefix, "data:image/jpeg;base64," ön ekini atar.
//
// Masaüstü ve web istemcileri dosyayı bu biçimde gönderebiliyor; ön ek
// base64 çözücüyü düşürürdü.
func stripDataURLPrefix(raw string) string {
	content := strings.TrimSpace(raw)
	if !strings.HasPrefix(content, "data:") {
		return content
	}
	if i := strings.Index(content, ","); i >= 0 {
		return content[i+1:]
	}
	return content
}
