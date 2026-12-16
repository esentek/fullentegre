// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ImageStore port'unun YEREL yarısını
//          karşılar: yüklenen dosyayı diske yazar, yolunu verir ve
//          yeniden yükleme gerektiğinde geri okur (change 19, 9. karar).
//
//          ASIL KAYNAK BURASI. Kanala verilen herkese açık adres tek
//          kullanımlık; ölürse görsel buradan yeniden yükleniyor.
// KALIP:   Adapter (GoF, yapısal)

package image

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const (
	// MaxImageBytes, kabul edilen azami dosya boyutu.
	//
	// SINIR KANALIN SINIRI: n11 görsel başına 10 MB istiyor. Daha büyüğünü
	// diske yazmanın anlamı yok, hiçbir kanala gidemiyor.
	MaxImageBytes = 10 << 20

	// minImageBytes, "dosya var ama içi yok" durumunu yakalayan alt sınır.
	//
	// Ücretsiz host'lar sık sık 0 bayt döndürüyor; bir görselin imzası bile
	// bundan uzun.
	minImageBytes = 100

	// defaultDirName, yapılandırma yol vermediğinde kullanılan klasör.
	defaultDirName = "product-images"
)

// DefaultRoot, yapılandırmada yol verilmediğinde kullanılacak kök dizin.
//
// MAKUL VARSAYILAN: uygulama müşterinin kendi makinesinde çalışıyor ve
// konteyner kurulumunda ./data bağlanıyor. Yol çalışma dizinine göre
// veriliyor; kurulum başka bir yer istiyorsa yapılandırmadan geçiyor.
func DefaultRoot() string {
	return filepath.Join("data", defaultDirName)
}

// LocalStore, görsellerin yerel disk deposu.
type LocalStore struct {
	root string
}

// NewLocalStore, kök dizini verilen bir depo kurar.
//
// YOL YAPILANDIRMADAN GELİYOR: adaptör kendi yolunu seçmiyor, kurulum
// veriyor. Boş verilirse DefaultRoot kullanılıyor.
func NewLocalStore(root string) *LocalStore {
	if strings.TrimSpace(root) == "" {
		root = DefaultRoot()
	}
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return &LocalStore{root: filepath.Clean(root)}
}

// Root, deponun kök dizinini söyler.
func (s *LocalStore) Root() string { return s.root }

// Save, yüklenen dosyayı diske yazar ve yolunu verir.
//
// DOSYA ADINI BİZ ÜRETİYORUZ (ADR-0036 §16): kullanıcının verdiği ad
// yalnız bir şeye yarıyor — yol kaçışı. "../../etc/passwd.jpg" gibi bir ad
// temizlenmeye çalışılmıyor, hiç kullanılmıyor. Ad rastgele üretiliyor,
// uzantı dosyanın KENDİ içeriğinden geliyor.
//
// UZANTIYA GÜVENİLMİYOR: biçim ilk baytlardaki imzadan okunuyor. ".jpg"
// adıyla gelen bir HTML dosyası kanala gönderilirse kanal onu reddediyor
// ve sebebini söylemiyor; burada reddetmek hatayı kaynağında yakalıyor.
func (s *LocalStore) Save(ctx context.Context, name string, content []byte) (
	string, string, error) {
	_ = ctx
	_ = name

	format, err := detectFormat(content)
	if err != nil {
		return "", "", err
	}

	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return "", "", errImageWriteFailed(err)
	}

	path := filepath.Join(s.root, uuid.NewString()+format.ext)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return "", "", errImageWriteFailed(err)
	}
	return path, format.contentType, nil
}

// Read, daha önce yazılmış dosyayı geri okur.
//
// ÖLÜ ADRESİN TAMİRİ BURADAN: herkese açık adres doğrulanamazsa görsel
// yerelden yeniden yükleniyor.
func (s *LocalStore) Read(path string) ([]byte, string, error) {
	resolved, err := s.resolve(path)
	if err != nil {
		return nil, "", err
	}

	content, err := os.ReadFile(resolved)
	if err != nil {
		return nil, "", errImageLocalMissing(path)
	}

	format, err := detectFormat(content)
	if err != nil {
		return nil, "", err
	}
	return content, format.contentType, nil
}

// resolve, yolun deponun kökü içinde kaldığını doğrular.
//
// İKİNCİ SAVUNMA HATTI: adı zaten biz üretiyoruz, ama yol veritabanından
// geliyor. Kökün dışına çıkan bir yol okunmuyor.
func (s *LocalStore) resolve(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errImageLocalMissing(path)
	}

	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(s.root, filepath.Base(path))
	}
	abs = filepath.Clean(abs)

	if abs != s.root && !strings.HasPrefix(abs, s.root+string(filepath.Separator)) {
		return "", errImageLocalOutsideRoot(path)
	}
	return abs, nil
}

// imageFormat, tanıdığımız bir görsel biçimi.
type imageFormat struct {
	ext         string
	contentType string
}

// detectFormat, içeriğin ilk baytlarından biçimi okur.
//
// İMZADAN OKUNUYOR, uzantıdan değil. Dört biçimin imzası sabit ve
// belgelenmiş; belgelenmemiş bir biçim tanınmıyor ve reddediliyor.
func detectFormat(content []byte) (imageFormat, error) {
	if len(content) < minImageBytes {
		return imageFormat{}, errImageEmpty(len(content))
	}
	if len(content) > MaxImageBytes {
		return imageFormat{}, errImageTooLarge(len(content))
	}

	switch {
	case bytes.HasPrefix(content, []byte{0xFF, 0xD8, 0xFF}):
		return imageFormat{ext: ".jpg", contentType: "image/jpeg"}, nil
	case bytes.HasPrefix(content, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return imageFormat{ext: ".png", contentType: "image/png"}, nil
	case bytes.HasPrefix(content, []byte("GIF87a")), bytes.HasPrefix(content, []byte("GIF89a")):
		return imageFormat{ext: ".gif", contentType: "image/gif"}, nil
	case len(content) >= 12 && bytes.Equal(content[0:4], []byte("RIFF")) &&
		bytes.Equal(content[8:12], []byte("WEBP")):
		return imageFormat{ext: ".webp", contentType: "image/webp"}, nil
	}
	return imageFormat{}, errImageFormatUnsupported()
}

// looksLikeImage, indirilen bir gövdenin başının görsel olup olmadığını
// söyler. Verify kullanıyor: orada gövdenin tamamı okunmuyor, yalnız başı.
func looksLikeImage(head []byte) bool {
	switch {
	case bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF}):
		return true
	case bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return true
	case bytes.HasPrefix(head, []byte("GIF87a")), bytes.HasPrefix(head, []byte("GIF89a")):
		return true
	case len(head) >= 12 && bytes.Equal(head[0:4], []byte("RIFF")) &&
		bytes.Equal(head[8:12], []byte("WEBP")):
		return true
	}
	return false
}

// PathFor, görselin KİMLİĞİNDEN yerel yolunu çözer.
//
// KİMLİK DOSYA ADI, yol değil. Sunucunun dosya yolu istemciye sızmıyor
// ve istemci istediği yolu yazamıyor: ad zaten bizim ürettiğimiz bir
// kimlik ve resolve() kökün dışına çıkılmadığını ayrıca doğruluyor.
//
// Yol ayracı taşıyan ad reddediliyor: "../" ile kökün dışına çıkmayı
// denemek ancak buradan mümkün olurdu.
func (s *LocalStore) PathFor(name string) (string, error) {
	cleaned := strings.TrimSpace(name)
	if cleaned == "" {
		return "", errImageNameInvalid(name)
	}
	if strings.ContainsAny(cleaned, `/\`) || cleaned != filepath.Base(cleaned) {
		return "", errImageNameInvalid(name)
	}

	path := filepath.Join(s.root, cleaned)
	if _, err := s.resolve(path); err != nil {
		return "", err
	}
	return path, nil
}
