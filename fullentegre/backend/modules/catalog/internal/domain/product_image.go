// ROL:     DOMAIN
//          Ürün görseli: kanalın erişeceği adrese dönüşen kayıt (change 19).
// KALIP:   Entity (DDD) — ürün aggregate'inin içinde yaşıyor

package domain

import "strings"

// ImageSource, görselin nereden geldiği.
type ImageSource string

const (
	// ImageFromURL, kullanıcının yapıştırdığı adres.
	//
	// OLDUĞU GİBİ KULLANILIYOR, yeniden yüklenmiyor. Tedarikçi
	// listelerinden gelen görseller zaten tedarikçinin sunucusunda
	// duruyor; indirip tekrar yüklemek hem gereksiz hem de adresi bizim
	// denetimimize almıyor.
	ImageFromURL ImageSource = "url"

	// ImageFromFile, kullanıcının yüklediği dosya.
	//
	// ASIL KAYNAK YEREL DİSK. Kanala verilen herkese açık adres TEK
	// KULLANIMLIK: ölürse yerelden yeniden üretiliyor.
	ImageFromFile ImageSource = "file"
)

// ProductImage, ÜRÜN GÖRSELİ.
//
// KANAL BİZDEN DOSYA KABUL ETMİYOR. Dördü de yalnız bir adres istiyor ve
// o adrese kendileri gidip görseli indiriyor. Bu yüzden görselin
// dışarıdan erişilebilir bir adresi olmak zorunda.
//
// GÖRSEL ÜRÜN DÜZEYİNDE, varyant düzeyinde değil: kanalların hepsi
// görseli kart düzeyinde istiyor ve varyant başına ayrı görsel kabul
// etmiyor.
type ProductImage struct {
	ID        string
	SellerID  string
	ProductID string

	// Position, sıra. İLK GÖRSEL VİTRİN görselidir ve bunu dört kanal da
	// böyle okuyor.
	Position int

	Source ImageSource

	// OriginalURL, yapıştırılan adres. Yalnız ImageFromURL kaynağında
	// dolu.
	OriginalURL string

	// LocalPath, yüklenen dosyanın yereldeki yolu. Yalnız ImageFromFile
	// kaynağında dolu ve ASIL KAYNAK budur.
	LocalPath string

	// PublicURL, kanalın erişeceği herkese açık adres.
	PublicURL string

	// PublicDeleteToken, herkese açık kopyayı barındırma servisinden
	// SİLMEYE yarayan anahtar. Yalnız silinebilir host'larda dolu (0x0.st
	// yüklemede verir); süresi kendiliğinden dolan host'larda boş.
	//
	// SUNUCUDAN ÇIKMIYOR: hiçbir API cevabında yer almıyor. Sızarsa
	// başkası görseli barındırma servisinden silebilir.
	PublicDeleteToken string

	ContentType string
	ByteSize    int64
}

// EffectiveURL, kanala verilecek adresi söyler.
//
// YAPIŞTIRILAN ADRES DOĞRUDAN GİDİYOR; yüklenen dosyada üretilmiş
// herkese açık adres gidiyor. Üretilmemişse boş dönüyor ve çağıran
// gönderimi hazırlamıyor.
func (i ProductImage) EffectiveURL() string {
	if i.Source == ImageFromURL {
		return i.OriginalURL
	}
	return i.PublicURL
}

// NeedsPublicURL, görselin herkese açık adrese ihtiyacı olup olmadığını
// söyler.
func (i ProductImage) NeedsPublicURL() bool {
	return i.Source == ImageFromFile && strings.TrimSpace(i.PublicURL) == ""
}

// ValidateImageSet, görsel listesinin kurallarını sınar.
//
// TEK KURAL: her görselin kaynağına uygun alanı dolu. Kaynağa uymayan
// alan şemada da reddediliyor; burada reddetmek hatayı veritabanına
// gitmeden yakalıyor.
//
// GÖRSEL ZORUNLU DEĞİL (ADR-0054): ürün sisteme görselsiz de
// yazılabiliyor. Görsel PAZARYERİNE GÖNDERİM için gerekiyor —
// pazaryerleri görselsiz ilan açmıyor — ve o kontrol gönderim
// hazırlanırken yapılıyor. Burada zorunlu tutmak, kullanıcıyı
// görselini bulana kadar ürünü hiç kaydedemez hâle getiriyordu.
//
// SIRA YENİDEN NUMARALANIYOR: silme sonrası boşluk kalmasın.
func ValidateImageSet(images []ProductImage) ([]ProductImage, error) {

	out := make([]ProductImage, 0, len(images))
	for i, img := range images {
		switch img.Source {
		case ImageFromURL:
			if strings.TrimSpace(img.OriginalURL) == "" {
				return nil, ErrProductImageSourceInvalid()
			}
			img.LocalPath = ""
		case ImageFromFile:
			if strings.TrimSpace(img.LocalPath) == "" {
				return nil, ErrProductImageSourceInvalid()
			}
			img.OriginalURL = ""
		default:
			return nil, ErrProductImageSourceInvalid()
		}
		img.Position = i + 1
		out = append(out, img)
	}
	return out, nil
}
