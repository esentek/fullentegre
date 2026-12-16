// ROL:     DOMAIN
//          Aktarım şablonu: bir satıcının bir kanaldaki gönderim
//          ayarları (change 19).
// KALIP:   Aggregate Root (DDD)

package domain

import "strings"

// TransferTemplate, AKTARIM ŞABLONU.
//
// Kargo firması, depo adresi ve hazırlık süresi her üründe yeniden
// yazılmayacak kadar sabit, ama her satıcıda farklı: satıcının kendi
// kanal panelindeki depo bilgisi ve kargo anlaşması kendine ait.
//
// ŞABLON SATICI × KANAL BAŞINA. Daha önce kullanılan sistem şablonu
// yalnız kanal başına tuttu ve tek satıcıya göre yazdı; ikinci satıcı
// eklendiğinde onun deposu ve kargosu ifade edilemiyordu.
type TransferTemplate struct {
	ID       string
	SellerID string

	// TargetPartnerID, şablonun ait olduğu SATICI.
	TargetPartnerID string

	Channel string
	Name    string

	// Fields, KANALA ÖZEL ALANLAR.
	//
	// NEDEN SERBEST ANAHTAR–DEĞER: kanallar farklı şeyler istiyor. Biri
	// kargo firması kodu ve iki depo adresi; biri üç kargo firması,
	// hazırlık süresi ve adres etiketi; biri kendi panelindeki şablonun
	// ADINI; biri yalnız desi. Ortak bir şekil tanımlamak dördünün
	// birleşimini yazmak ve her kanalda alanların çoğunu boş bırakmak
	// olurdu.
	//
	// SERBEST TORBA DEĞİL: hangi anahtarların geçerli olduğunu kanal
	// adaptörü söylüyor ve yazmadan önce doğruluyor. Daha önce kullanılan
	// sistemin hatası torbanın içine UYGULAMA DURUMU da koymaktı
	// (gönderim sonucu, hata metni); burada yalnız kullanıcı verisi var.
	Fields map[string]string
}

// NewTransferTemplateRequest, şablon kurma isteği.
type NewTransferTemplateRequest struct {
	ID              string
	SellerID        string
	TargetPartnerID string
	Channel         string
	Name            string
	Fields          map[string]string
}

// NewTransferTemplate, şablonu kurallarını sınayarak kurar.
func NewTransferTemplate(r NewTransferTemplateRequest) (
	*TransferTemplate, error) {

	if strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if strings.TrimSpace(r.TargetPartnerID) == "" {
		return nil, ErrTransferTemplatePartnerRequired()
	}
	if strings.TrimSpace(r.Channel) == "" {
		return nil, ErrChannelRequired()
	}
	name := strings.TrimSpace(r.Name)
	if name == "" {
		return nil, ErrTransferTemplateNameRequired()
	}

	fields := map[string]string{}
	for k, v := range r.Fields {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		fields[key] = strings.TrimSpace(v)
	}

	return &TransferTemplate{
		ID:              strings.TrimSpace(r.ID),
		SellerID:        strings.TrimSpace(r.SellerID),
		TargetPartnerID: strings.TrimSpace(r.TargetPartnerID),
		Channel:         strings.TrimSpace(r.Channel),
		Name:            name,
		Fields:          fields,
	}, nil
}

// ChannelTarget, bir ürünün bir kanalda bir satıcıya gönderilme seçimi.
//
// NEDEN ÜRÜN BAŞINA, varyant başına değil: üç varyantlı bir ürünü iki
// satıcıya göndermek üç varyant × iki satıcı değil, ürün × satıcı. Seçimi
// varyant satırına koymak aynı bilgiyi üç kez yazmak olurdu.
type ChannelTarget struct {
	ID        string
	SellerID  string
	ProductID string
	Channel   string

	// TargetPartnerID, ürünün gönderileceği satıcı.
	TargetPartnerID string

	// TemplateID, o satıcının o kanaldaki aktarım şablonu.
	//
	// BOŞ OLABİLİYOR ama gönderim hazırlanamıyor: ekran "şablon tanımlı
	// değil" diyor ve nereden ekleneceğini söylüyor.
	TemplateID string

	// ChannelCategoryExternalID, o kanalda seçilen kategori.
	//
	// EŞLEŞTİRMEDEN GELİYOR AMA KİLİTLİ DEĞİL: kullanıcı değiştirebiliyor.
	// Boşsa eşleştirmenin verdiği varsayılan kullanılıyor.
	ChannelCategoryExternalID string
}

// Ready, bu hedefin gönderime hazır olup olmadığını söyler.
func (t ChannelTarget) Ready() bool {
	return strings.TrimSpace(t.TemplateID) != "" &&
		strings.TrimSpace(t.ChannelCategoryExternalID) != ""
}

// ValidateTargets, kanal hedeflerinin kurallarını sınar.
//
// HER SEÇİLEN SATICIYA BİR ŞABLON: şablonu olmayan satıcı için gönderim
// hazırlanmıyor ve sebebi söyleniyor.
func ValidateTargets(targets []ChannelTarget) error {
	for _, t := range targets {
		if strings.TrimSpace(t.Channel) == "" {
			return ErrChannelRequired()
		}
		if strings.TrimSpace(t.TargetPartnerID) == "" {
			return ErrTransferTemplatePartnerRequired()
		}
		if strings.TrimSpace(t.TemplateID) == "" {
			return ErrTransferTemplateMissing(t.Channel)
		}
	}
	return nil
}
