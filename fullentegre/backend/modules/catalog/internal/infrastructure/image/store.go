// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ImageStore port'unu karşılar: yerel
//          depo ile herkese açık barındırma zincirini tek yüzde birleştirir
//          (change 19, 9. karar).
// KALIP:   Adapter (GoF, yapısal)

package image

import (
	"context"
	"path/filepath"
	"strconv"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// Store, ImageStore port'unun karşılayıcısı.
//
// İKİ PARÇA: yerel disk asıl kaynak, barındırma zinciri tek kullanımlık
// adres. İkisini ayrı tutmak ölçek büyüdüğünde zincirin yerine nesne
// depolama koymayı tek dosyalık iş yapıyor.
type Store struct {
	local *LocalStore
	host  *PublicHost
}

// NewStore, yerel depo ile barındırma zincirini birleştirir.
func NewStore(local *LocalStore, host *PublicHost) *Store {
	return &Store{local: local, host: host}
}

// Save, yüklenen dosyayı yerele yazar ve yolunu verir.
func (s *Store) Save(ctx context.Context, name string, content []byte) (
	string, string, error) {
	return s.local.Save(ctx, name, content)
}

// PublicURL, yerel dosyayı herkese açık bir adrese çevirir.
//
// DOSYA ADI YEREL ADDAN GELİYOR, kullanıcının verdiği addan değil: yerel
// adı zaten biz üretmiştik.
func (s *Store) PublicURL(ctx context.Context, localPath string) (string, error) {
	content, _, err := s.local.Read(localPath)
	if err != nil {
		return "", err
	}
	return s.host.Upload(ctx, filepath.Base(localPath), content)
}

// Verify, adresin gerçekten görsel döndürdüğünü sınar.
func (s *Store) Verify(ctx context.Context, url string) error {
	return s.host.Verify(ctx, url)
}

// EnsurePublicURLs, gönderim öncesi her görselin ayakta bir adresi
// olduğunu garanti eder.
//
// GÖNDERİMDEN ÖNCE YENİDEN DOĞRULANIYOR: adres daha önce üretilmiş olsa da
// bugün ayakta olduğu sınanıyor. Ölü bulunursa görsel YERELDEN yeniden
// yükleniyor; asıl kaynak orada duruyor.
//
// YAPIŞTIRILAN ADRESE DOKUNULMUYOR: tedarikçi listelerinden gelen görsel
// zaten tedarikçinin sunucusunda duruyor. Onu indirip yeniden yüklemek
// adresi bizim denetimimize almıyor, yalnız bir kopya daha üretiyor.
//
// HİÇBİR ADRES ÜRETİLEMEZSE GÖNDERİM HAZIRLANMIYOR: hata dönüyor ve
// sebebinde hangi görselin hangi host'ta neden elendiği yazıyor.
func (s *Store) EnsurePublicURLs(ctx context.Context,
	images []domain.ProductImage) ([]domain.ProductImage, error) {
	out := make([]domain.ProductImage, 0, len(images))

	for _, img := range images {
		if img.Source == domain.ImageFromURL {
			out = append(out, img)
			continue
		}

		content, contentType, err := s.local.Read(img.LocalPath)
		if err != nil {
			return nil, withImagePosition(img.Position, err)
		}
		if img.ContentType == "" {
			img.ContentType = contentType
		}
		if img.ByteSize == 0 {
			img.ByteSize = int64(len(content))
		}

		// Var olan adres ayaktaysa yeniden yüklemeye gerek yok.
		if img.PublicURL != "" && s.host.Verify(ctx, img.PublicURL) == nil {
			out = append(out, img)
			continue
		}

		url, err := s.host.Upload(ctx, filepath.Base(img.LocalPath), content)
		if err != nil {
			return nil, withImagePosition(img.Position, err)
		}
		img.PublicURL = url
		out = append(out, img)
	}
	return out, nil
}

// withImagePosition, hatanın hangi görsele ait olduğunu mesaja ekler.
//
// KULLANICI HANGİ GÖRSELİ DÜZELTECEĞİNİ BİLMELİ: "görsel yüklenemedi"
// tek başına on görselli bir üründe işe yaramıyor.
func withImagePosition(position int, err error) error {
	if position <= 0 {
		return err
	}
	return errImageAtPosition(position, err)
}

// imagePositionLabel, görselin sıradaki adı. İlk görsel vitrin.
func imagePositionLabel(position int) string {
	if position == 1 {
		return "vitrin görseli"
	}
	return strconv.Itoa(position) + ". görsel"
}

// Port karşılandığı derleme zamanında doğrulanıyor: port değişirse hata
// testte değil derlemede çıkıyor.
var _ application.ImageStore = (*Store)(nil)

// PathFor, görselin kimliğinden yerel yolunu çözer.
//
// Yerel yarıya geçiyor: kimlik–yol eşlemesi yerel deponun bilgisi.
func (s *Store) PathFor(name string) (string, error) {
	return s.local.PathFor(name)
}
