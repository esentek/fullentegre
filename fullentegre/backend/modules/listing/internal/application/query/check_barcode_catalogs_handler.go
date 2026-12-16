// ROL:     INBOUND PORT
//          Barkodun kanalların kataloğunda olup olmadığını sorar
//          (change 19).
// KALIP:   Query Handler (CQRS) — YALNIZ OKUYOR

package query

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// CheckBarcodeCatalogsRequest, barkod katalog sorgusu isteği.
type CheckBarcodeCatalogsRequest struct {
	SellerID string `query:"seller_id"`

	// Barcodes, sorulacak barkodlar. Form varyant başına bir barkod
	// gönderiyor.
	Barcodes []string `query:"barcode"`

	// Channels boşsa istemcisi kurulu BÜTÜN kanallar soruluyor.
	Channels []string `query:"channel"`
}

// CheckBarcodeCatalogsHandler, barkodu kanalların kataloğunda arar.
//
// GÖNDERİM ENGELLENMİYOR, SÖYLENİYOR.
//
// Bir kanal ortak ürün kataloğu üzerinden çalışıyor ve anahtar barkod:
// aynı ürünü satanlar tek ürün sayfasında buluşuyor, o sayfada birikmiş
// yorumlar ve arama sıralaması var. Barkoda kanal son eki eklemek
// eşleşmeyi bozuyor ve sıfırdan yeni sayfa açılıyor.
//
// Hangisinin daha iyi olduğu TİCARİ BİR KARAR, teknik değil: ortak
// sayfada rekabet var ama trafik de var. Bu yüzden sonuç kullanıcıya
// söyleniyor, karar ona bırakılıyor.
type CheckBarcodeCatalogsHandler struct {
	queries     map[string]application.ChannelCatalogQuery
	credentials application.MarketplaceCredentials
}

func NewCheckBarcodeCatalogsHandler(
	queries []application.ChannelCatalogQuery,
	credentials application.MarketplaceCredentials,
) *CheckBarcodeCatalogsHandler {
	byChannel := make(map[string]application.ChannelCatalogQuery, len(queries))
	for _, q := range queries {
		if q == nil {
			continue
		}
		byChannel[q.Channel()] = q
	}
	return &CheckBarcodeCatalogsHandler{
		queries: byChannel, credentials: credentials,
	}
}

// Handle, barkodları kanalların kataloğunda arar.
//
// BİR KANALIN DÜŞMESİ DİĞERLERİNİ DURDURMUYOR: her kanalın sonucu kendi
// satırında, hatası kendi notunda. Tek hata döndürülseydi kullanıcı
// "hangisi düştü, diğerleri ne oldu" sorusunu cevaplayamazdı.
func (h *CheckBarcodeCatalogsHandler) Handle(ctx context.Context,
	req *CheckBarcodeCatalogsRequest) (
	*application.BarcodeCatalogResponse, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	barcodes := cleanBarcodes(req.Barcodes)
	out := &application.BarcodeCatalogResponse{
		Matches: []application.BarcodeCatalogMatchView{},
	}
	if len(barcodes) == 0 {
		return out, nil
	}

	for _, channel := range h.channelsToAsk(req.Channels) {
		query := h.queries[channel]

		var creds map[string]string
		if query.NeedsCredentials() {
			if h.credentials == nil {
				out.Matches = append(out.Matches,
					unavailable(channel, barcodes,
						"bu kanal için doğrulanmış bağlantı yok")...)
				continue
			}
			resolved, err := h.credentials.For(ctx, channel)
			if err != nil {
				out.Matches = append(out.Matches,
					unavailable(channel, barcodes, err.Error())...)
				continue
			}
			creds = resolved
		}

		found, err := query.LookupBarcodes(ctx, creds, barcodes)
		if err != nil {
			out.Matches = append(out.Matches,
				unavailable(channel, barcodes, err.Error())...)
			continue
		}

		for _, barcode := range barcodes {
			match := found[barcode]
			out.Matches = append(out.Matches,
				application.BarcodeCatalogMatchView{
					Channel:     channel,
					Barcode:     barcode,
					Found:       match.Found,
					SellerCount: match.SellerCount,
					Note:        match.Note,
				})
		}
	}
	return out, nil
}

// channelsToAsk, sorulacak kanalları belirler.
func (h *CheckBarcodeCatalogsHandler) channelsToAsk(requested []string) []string {
	if len(requested) == 0 {
		out := make([]string, 0, len(h.queries))
		for channel := range h.queries {
			out = append(out, channel)
		}
		return sortedStrings(out)
	}

	out := make([]string, 0, len(requested))
	for _, c := range requested {
		channel := strings.TrimSpace(c)
		if channel == "" || h.queries[channel] == nil {
			continue
		}
		out = append(out, channel)
	}
	return out
}

// unavailable, sorgulanamayan kanal için sonuç satırları üretir.
//
// SORULAMAYAN KANAL "BULUNAMADI" SAYILMIYOR: ikisi ayrı şey. Not alanı
// sebebi taşıyor ve ekran onu olduğu gibi gösteriyor.
func unavailable(channel string, barcodes []string,
	reason string) []application.BarcodeCatalogMatchView {

	out := make([]application.BarcodeCatalogMatchView, 0, len(barcodes))
	for _, barcode := range barcodes {
		out = append(out, application.BarcodeCatalogMatchView{
			Channel: channel,
			Barcode: barcode,
			Found:   false,
			Note:    "sorgulanamadı: " + reason,
		})
	}
	return out
}

// cleanBarcodes, boş ve tekrar eden barkodları eler.
func cleanBarcodes(raw []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, b := range raw {
		barcode := strings.TrimSpace(b)
		if barcode == "" || seen[barcode] {
			continue
		}
		seen[barcode] = true
		out = append(out, barcode)
	}
	return out
}

// sortedStrings, listeyi sıralar.
//
// SIRA SABİT OLMAK ZORUNDA: harita dolaşımı Go'da rastgele ve sonucun
// sırası her çağrıda değişirse ekran satırları zıplar.
func sortedStrings(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
