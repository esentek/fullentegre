// ROL:     DRIVEN ADAPTER
//          Kanalların görsel kurallarını gönderimden önce denetler
//          (change 19, 4. karar: kanal kuralı yalnız kanal adaptöründe).
//
//          KURAL BURADA, DOMAIN'DE DEĞİL: kural kanalın kuralı, bizim
//          değil. Trendyol yarın sekiz görseli ona çıkarırsa domain
//          değişmiyor.
// KALIP:   Specification (DDD) — her kural görseli tek tek sınıyor

package image

import (
	"strconv"
	"strings"

	"fullentegre/modules/catalog/internal/domain"
)

// imageRule, tek bir kanalın görsel kuralları.
//
// Sıfır bırakılan alan "o kanalda böyle bir sınır belgelenmemiş" demek ve
// denetlenmiyor. BELGELENMEYEN SINIR KODA YAZILMIYOR: uydurulan sınır
// gideceği hâlde gitmeyen görsel üretiyor.
type imageRule struct {
	// maxImages, azami görsel sayısı.
	maxImages int

	// allowedTypes, kabul edilen içerik tipleri. Boşsa biçim sınırı yok.
	allowedTypes []string

	// requireHTTPS, adresin güvenli bağlantı gerektirip gerektirmediği.
	requireHTTPS bool

	// maxBytes, görsel başına azami boyut.
	maxBytes int64

	// maxURLLength, adresin azami karakter sayısı.
	maxURLLength int
}

// channelImageRules, dört kanalın belgelenmiş görsel kuralları.
//
// Kaynak: change 19 design.md "Kanal kuralları" tablosu.
var channelImageRules = map[string]imageRule{
	domain.MarketplaceTrendyol: {
		maxImages:    8,
		requireHTTPS: true,
	},
	domain.MarketplaceHepsiburada: {
		maxImages:    10,
		allowedTypes: []string{"image/png", "image/jpeg"},
	},
	domain.MarketplaceN11: {
		requireHTTPS: true,
		maxBytes:     10 << 20,
	},
	domain.MarketplacePazarama: {
		maxURLLength: 500,
	},
}

// ImageDecision, tek bir görselin tek bir kanaldaki durumu.
//
// SESSİZ ATMA YOK: giden görsel de gitmeyen görsel de listede duruyor ve
// gitmeyenin sebebi yazıyor.
type ImageDecision struct {
	// Position, görselin sırası. Sıra KORUNUYOR.
	Position int

	// URL, kanala gidecek adres.
	URL string

	// Showcase, görselin vitrin görseli olup olmadığı. İlk GİDEN görsel
	// vitrindir.
	Showcase bool

	// Accepted, görselin o kanala gidip gitmeyeceği.
	Accepted bool

	// Reason, gitmeyecekse sebebi. Kullanıcıya olduğu gibi gösteriliyor.
	Reason string
}

// ChannelImageReport, bir kanalın görsel denetiminin sonucu.
type ChannelImageReport struct {
	Channel   string
	Decisions []ImageDecision
}

// AcceptedURLs, kanala gidecek adresleri SIRASIYLA verir.
//
// İLK ELEMAN VİTRİN GÖRSELİ: dört kanal da ilk adresi böyle okuyor.
func (r ChannelImageReport) AcceptedURLs() []string {
	out := make([]string, 0, len(r.Decisions))
	for _, d := range r.Decisions {
		if d.Accepted {
			out = append(out, d.URL)
		}
	}
	return out
}

// Rejections, gitmeyecek görselleri sebebiyle verir.
func (r ChannelImageReport) Rejections() []ImageDecision {
	out := make([]ImageDecision, 0)
	for _, d := range r.Decisions {
		if !d.Accepted {
			out = append(out, d)
		}
	}
	return out
}

// ShowcaseURL, vitrin görselinin adresi. Giden görsel yoksa boş.
func (r ChannelImageReport) ShowcaseURL() string {
	for _, d := range r.Decisions {
		if d.Accepted {
			return d.URL
		}
	}
	return ""
}

// Publishable, kanala en az bir görsel gidip gitmediğini söyler.
//
// HİÇ GÖRSEL GİTMİYORSA GÖNDERİM HAZIRLANMIYOR: dört kanal da görselsiz
// ürün kabul etmiyor.
func (r ChannelImageReport) Publishable() bool {
	return r.ShowcaseURL() != ""
}

// CheckChannelImages, görsel listesini bir kanalın kurallarına karşı
// denetler.
//
// SIRA KORUNUYOR ve sayı sınırı sıraya göre uygulanıyor: sınır dolunca
// kalan görseller sessizce kırpılmıyor, "sınır doldu" sebebiyle listede
// duruyor.
func CheckChannelImages(channel string, images []domain.ProductImage) (
	ChannelImageReport, error) {
	rule, ok := channelImageRules[channel]
	if !ok {
		return ChannelImageReport{}, errImageRulesUnknownChannel(channel)
	}

	report := ChannelImageReport{
		Channel:   channel,
		Decisions: make([]ImageDecision, 0, len(images)),
	}

	accepted := 0
	for i, img := range images {
		position := img.Position
		if position <= 0 {
			position = i + 1
		}

		d := ImageDecision{
			Position: position,
			URL:      img.EffectiveURL(),
			Accepted: true,
		}

		switch {
		case reasonForURL(rule, d.URL) != "":
			d.Accepted = false
			d.Reason = reasonForURL(rule, d.URL)

		case reasonForContent(rule, img) != "":
			d.Accepted = false
			d.Reason = reasonForContent(rule, img)

		case rule.maxImages > 0 && accepted >= rule.maxImages:
			d.Accepted = false
			d.Reason = "kanal en fazla " + strconv.Itoa(rule.maxImages) +
				" görsel kabul ediyor; bu görsel gönderilmiyor"
		}

		if d.Accepted {
			d.Showcase = accepted == 0
			accepted++
		}
		report.Decisions = append(report.Decisions, d)
	}
	return report, nil
}

// reasonForURL, adresten kaynaklanan ret sebebini verir; yoksa boş.
func reasonForURL(rule imageRule, url string) string {
	if strings.TrimSpace(url) == "" {
		return "görselin herkese açık adresi henüz üretilmedi"
	}
	if rule.requireHTTPS && !strings.HasPrefix(strings.ToLower(url), "https://") {
		return "kanal yalnız https adres kabul ediyor"
	}
	if rule.maxURLLength > 0 && len(url) > rule.maxURLLength {
		return "adres " + strconv.Itoa(rule.maxURLLength) +
			" karakteri aşıyor (" + strconv.Itoa(len(url)) + ")"
	}
	return ""
}

// reasonForContent, biçim ve boyuttan kaynaklanan ret sebebini verir;
// yoksa boş.
//
// BİLİNMEYEN BİÇİM REDDEDİLMİYOR: yapıştırılan adreste dosyanın tipi
// bilinmiyor olabilir. Bilmediğimiz bir şeyi kanal adına reddetmek, kanalın
// kabul edeceği görseli durdurur.
func reasonForContent(rule imageRule, img domain.ProductImage) string {
	if len(rule.allowedTypes) > 0 {
		if ct := contentTypeOf(img); ct != "" && !containsType(rule.allowedTypes, ct) {
			return "kanal bu biçimi kabul etmiyor (" + ct + "); yalnız " +
				strings.Join(rule.allowedTypes, ", ") + " gidiyor"
		}
	}
	if rule.maxBytes > 0 && img.ByteSize > rule.maxBytes {
		return "görsel " + strconv.FormatInt(rule.maxBytes/(1<<20), 10) +
			" MB sınırını aşıyor"
	}
	return ""
}

// contentTypeOf, görselin içerik tipini söyler.
//
// KAYITTAKİ TİP ÖNCELİKLİ: yüklenen dosyada tip içeriğin imzasından
// okunmuştu. Yapıştırılan adreste tip bilinmiyor; o zaman adresin uzantısı
// kullanılıyor, uzantı da yoksa boş dönüyor.
func contentTypeOf(img domain.ProductImage) string {
	if ct := strings.ToLower(strings.TrimSpace(img.ContentType)); ct != "" {
		return ct
	}

	url := strings.ToLower(img.EffectiveURL())
	if i := strings.IndexAny(url, "?#"); i >= 0 {
		url = url[:i]
	}
	switch {
	case strings.HasSuffix(url, ".jpg"), strings.HasSuffix(url, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(url, ".png"):
		return "image/png"
	case strings.HasSuffix(url, ".webp"):
		return "image/webp"
	case strings.HasSuffix(url, ".gif"):
		return "image/gif"
	}
	return ""
}

// containsType, içerik tipinin listede olup olmadığını söyler.
func containsType(list []string, ct string) bool {
	for _, want := range list {
		if want == ct {
			return true
		}
	}
	return false
}
