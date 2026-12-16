// ROL:     INBOUND PORT
//          Pazaryerinden çekilmiş bir ilanı elle varyanta bağlar
//          (change 20 · 6.10, 11.1).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// LinkListingRequest, ilanı varyanta bağlama isteği.
type LinkListingRequest struct {
	// UnlinkedID, bağlanacak ilanın GELEN KUTUSUNDAKİ kimliği.
	//
	// Yoldaki `:id` bu: liste ucu bu kimliği veriyor, ekran onu geri
	// gönderiyor.
	UnlinkedID string `params:"id"`

	SellerID string `json:"seller_id"`

	// ProductID, varyantın ürünü.
	//
	// ZORUNLU: ilan satırı ürün atfını KENDİ taşıyor ve depo onu
	// varyanttan türetemiyor — varyant→ürün eşlemesi Katalog'da ve iki
	// context birbirinin tablosunu okumuyor (ADR-0055 §2).
	ProductID string `json:"product_id"`

	VariantID string `json:"variant_id"`

	// TargetPartnerID, ilanın hangi satıcının mağazasında durduğu.
	//
	// ARTIK OPSİYONEL VE DOĞRULAMA İÇİN. Hedef satıcı GELEN KUTUSU
	// SATIRINDAN okunuyor: ilan hangi hesabın anahtarıyla çekildiyse o
	// mağazada duruyor ve istemci bunu sunucudan iyi bilemez
	// (ADR-0048).
	//
	// DOLU GELİRSE SATIRDAKİYLE AYNI OLMAK ZORUNDA. Sessizce yok
	// sayılsaydı kullanıcı seçtiği mağazanın yazıldığını sanırdı;
	// istekteki değerle yazılsaydı ilan hiç bulunmadığı bir hesaba
	// bağlanırdı ve stok güncellemesi her turda "ürün bulunamadı"
	// alırdı.
	TargetPartnerID string `json:"target_partner_id"`
}

// LinkListingHandler, bağlanmamış ilanı varyanta bağlar.
//
// ELLE BAĞLAMA GEREKİYOR, çünkü otomatik eşleşme her zaman mümkün
// değil: pazaryerindeki ilanın barkodu bizdeki barkoddan farklı
// olabiliyor (başka bir entegratörle açılmış ilanlarda sık) ve aynı
// barkod bizde iki ayrı üründe durabiliyor. O ilanı kullanıcının
// kendisinden başka kimse doğru ürüne bağlayamıyor.
//
// ÇEKME İŞİ ADAY GÖSTERİYOR, BAĞLAMIYOR (change 20 · 11.3): barkodu
// birebir tutan ilan ekranda önceden seçili geliyor ama bağı
// kullanıcı onaylıyor. Yanlış bağlanan ilan yanlış ürünün stoğunu
// pazaryerine yazar.
//
// BAĞ KURULMADAN STOK VE FİYAT O İLANA GİTMİYOR: gönderim ve
// güncelleme işleri yalnız yayın satırları üzerinden yürüyor.
type LinkListingHandler struct {
	// products, ürünün ve varyantın satıcıya ait olduğunu doğrulayan
	// Katalog köprüsü.
	//
	// KONTROL BURADA, DEPODA DEĞİL (ADR-0055 §2): depo eskiden
	// `catalog.product_variants`'a JOIN atıp varyantın satıcısını
	// okuyordu. Aynı soru Katalog'un dışa açık yüzünden soruluyor ve
	// orada "yok" ile "senin değil" ayrımı korunuyor (ADR-0036).
	products application.CatalogProducts

	// unlinked, gelen kutusu. Hedef satıcı, kanal ve pazaryerinin ham
	// verisi bu satırdan okunuyor.
	unlinked application.UnlinkedListingRepository

	publications application.ChannelPublicationRepository

	// ids, açılacak yayın satırının kimliğini üretiyor.
	//
	// GELEN KUTUSU SATIRININ KİMLİĞİ KULLANILMIYOR ve bu bilerek
	// böyle: o satır bir GELEN KUTUSU kaydı ("pazaryerinde şunu
	// gördük"), yayın ise bizim yönettiğimiz kayıt. Bağlama birincisini
	// tüketip ikincisini üretiyor. Gerekçenin tamamı
	// migrations/004'ün başında.
	ids application.IDGenerator
}

func NewLinkListingHandler(
	products application.CatalogProducts,
	unlinked application.UnlinkedListingRepository,
	publications application.ChannelPublicationRepository,
	ids application.IDGenerator,
) *LinkListingHandler {
	return &LinkListingHandler{
		products:     products,
		unlinked:     unlinked,
		publications: publications,
		ids:          ids,
	}
}

// Handle, bağı kurar.
func (h *LinkListingHandler) Handle(ctx context.Context,
	req *LinkListingRequest) (*application.Empty, error) {

	if strings.TrimSpace(req.SellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if strings.TrimSpace(req.ProductID) == "" {
		return nil, domain.ErrProductRequired()
	}
	if strings.TrimSpace(req.VariantID) == "" {
		return nil, domain.ErrVariantRequired()
	}

	productID := strings.TrimSpace(req.ProductID)
	variantID := strings.TrimSpace(req.VariantID)

	// İLAN BİZE Mİ AİT: gelen kutusu satırı satıcı kimliğiyle birlikte
	// okunuyor (ADR-0036). Başka bir satıcının ilanı "bulunamadı"
	// dönüyor; kaydın var olup olmadığı sızdırılmıyor.
	row, err := h.unlinked.FindByID(ctx, req.SellerID, req.UnlinkedID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrItemNotFound()
	}

	// HEDEF SATICI SATIRDAN GELİYOR. İstekte dolu geldiyse yalnız
	// doğrulanıyor: uyuşmazlık sessizce yutulmuyor.
	if istek := strings.TrimSpace(req.TargetPartnerID); istek != "" &&
		istek != strings.TrimSpace(row.TargetPartnerID) {

		return nil, domain.ErrUnlinkedListingTargetMismatch()
	}

	// ÜRÜN SATICIYA AİT Mİ, VARYANT O ÜRÜNÜN MÜ: ikisi de Katalog'dan
	// soruluyor. Sorulmazsa kullanıcı başka bir firmanın varyantına
	// ilan bağlayabilir ya da ilanı yanlış ürüne atfedebilirdi.
	p, err := h.products.ForListing(ctx, req.SellerID, productID)
	if err != nil {
		return nil, err
	}
	if !hasVariant(p, variantID) {
		return nil, domain.ErrItemNotFound()
	}

	if err := h.publications.LinkFromUnlinked(ctx, req.SellerID,
		row.ID, h.ids.NewID(), productID, variantID); err != nil {
		return nil, err
	}
	return &application.Empty{}, nil
}

// hasVariant, varyantın o ürüne ait olup olmadığını söyler.
func hasVariant(p *domain.ListedProduct, variantID string) bool {
	if p == nil {
		return false
	}
	for _, v := range p.Variants {
		if v.ID == variantID {
			return true
		}
	}
	return false
}
