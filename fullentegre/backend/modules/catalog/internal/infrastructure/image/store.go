// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ImageStore port'unu karşılar: yerel
//          depo ile herkese açık barındırma zincirini tek yüzde birleştirir
//          (change 19, 9. karar).
// KALIP:   Adapter (GoF, yapısal)

package image

import (
	"context"
	"log/slog"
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

// Publish, yerel dosyayı herkese açık bir adrese yükler.
//
// DOSYA ADI YEREL ADDAN GELİYOR, kullanıcının verdiği addan değil: yerel
// adı zaten biz üretmiştik.
//
// GÖMÜLÜ BİLGİLER ATILIYOR: EXIF (GPS konumu dahil), XMP, yorum ve metin
// parçaları yüklemeden önce çıkarılıyor. Yerel kopyaya dokunulmuyor.
func (s *Store) Publish(ctx context.Context, localPath string) (
	application.PublicImage, error) {
	content, _, err := s.local.Read(localPath)
	if err != nil {
		return application.PublicImage{}, err
	}
	url, token, err := s.host.Upload(ctx, filepath.Base(localPath),
		stripMetadata(content))
	if err != nil {
		return application.PublicImage{}, err
	}
	return application.PublicImage{URL: url, DeleteToken: token}, nil
}

// Verify, adresin gerçekten görsel döndürdüğünü sınar.
func (s *Store) Verify(ctx context.Context, url string) error {
	return s.host.Verify(ctx, url)
}

// RemovePublic, herkese açık kopyayı host'tan siler (en iyi çaba).
//
// Hata günlüğe yazılıyor ve çağırana dönüyor; çağıran kullanıcının
// işlemini bu yüzden bozmuyor.
func (s *Store) RemovePublic(ctx context.Context, url, deleteToken string) error {
	err := s.host.Delete(ctx, url, deleteToken)
	if err != nil {
		slog.Warn("görselin herkese açık kopyası silinemedi",
			"hata", err.Error())
	}
	return err
}

// EnsurePublic, gönderim öncesi görselin ayakta bir adresi olduğunu
// garanti eder.
//
// GÖNDERİMDEN ÖNCE YENİDEN DOĞRULANIYOR: adres daha önce üretilmiş olsa da
// bugün ayakta olduğu sınanıyor. Ayaktaysa hiçbir şey yüklenmiyor. Ölü
// bulunursa görsel YERELDEN yeniden yükleniyor; asıl kaynak orada
// duruyor. Eski kopya (anahtarı varsa) host'tan siliniyor.
//
// YAPIŞTIRILAN ADRESE DOKUNULMUYOR: tedarikçi listelerinden gelen görsel
// zaten tedarikçinin sunucusunda duruyor. Onu indirip yeniden yüklemek
// adresi bizim denetimimize almıyor, yalnız bir kopya daha üretiyor.
func (s *Store) EnsurePublic(ctx context.Context, img domain.ProductImage) (
	domain.ProductImage, bool, error) {
	if img.Source == domain.ImageFromURL {
		return img, false, nil
	}

	content, contentType, err := s.local.Read(img.LocalPath)
	if err != nil {
		return img, false, withImagePosition(img.Position, err)
	}
	if img.ContentType == "" {
		img.ContentType = contentType
	}
	if img.ByteSize == 0 {
		img.ByteSize = int64(len(content))
	}

	// Var olan adres ayaktaysa yeniden yüklemeye gerek yok.
	if img.PublicURL != "" && s.host.Verify(ctx, img.PublicURL) == nil {
		return img, false, nil
	}

	url, token, err := s.host.Upload(ctx, filepath.Base(img.LocalPath),
		stripMetadata(content))
	if err != nil {
		return img, false, withImagePosition(img.Position, err)
	}
	if img.PublicURL != "" && img.PublicDeleteToken != "" {
		_ = s.host.Delete(ctx, img.PublicURL, img.PublicDeleteToken)
	}
	img.PublicURL = url
	img.PublicDeleteToken = token
	return img, true, nil
}

// EnsurePublicURLs, görsel listesinin her birine EnsurePublic uygular.
//
// HİÇBİR ADRES ÜRETİLEMEZSE HATA: sebebinde hangi görselin hangi host'ta
// neden elendiği yazıyor.
func (s *Store) EnsurePublicURLs(ctx context.Context,
	images []domain.ProductImage) ([]domain.ProductImage, error) {
	out := make([]domain.ProductImage, 0, len(images))
	for _, img := range images {
		fresh, _, err := s.EnsurePublic(ctx, img)
		if err != nil {
			return nil, err
		}
		out = append(out, fresh)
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
