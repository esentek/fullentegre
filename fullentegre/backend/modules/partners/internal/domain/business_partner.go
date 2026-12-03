// ROL:     DOMAIN
//          BusinessPartner aggregate. Firma, müşteri, tedarikçi — iş ilişkisi olan her kişi
//          veya kurum. Alanlar dışa kapalı, yapıcı doğrular, durum değiştiren
//          metot hata döner (ADR-0007, ADR-0008). Dışa bağımlı değil.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// BusinessPartnerID, iş ortağının kimliği. domain yalnız tipini tanımlar; üretimi dış katmanda
// olur (ADR-0009).
type BusinessPartnerID string

// BusinessPartner, iş ilişkisi olan bir kişi veya kurum. Firma kendisi de bir BusinessPartner'dir
// (Owner rolü). Alanlar küçük harfle başlıyor; paket dışından atama imkânsız
// (ADR-0008).
type BusinessPartner struct {
	id           BusinessPartnerID
	role         BusinessPartnerRole
	title        string
	taxOffice    string
	taxNumber    string
	contactName  string
	contactPhone string
	contactEmail string
	address      string
	active       bool

	// channelSellerName, iş ortağının kanallardaki (pazaryeri, web sitesi)
	// mağazalarının sistemde toplandığı tek ad. Aynı iş ortağının mağaza adı
	// her kanalda farklı olabiliyor — istenen ad alınmışsa değiştirilmek
	// zorunda kalınıyor — ve sipariş paneli gruplamayı unvana değil bu ada
	// göre yapacak.
	//
	// Boş bırakılabilir: iş ortağının kanalda mağazası olmayabilir ya da ad
	// sonradan girilebilir. Dolduruldu ise sistemde benzersizdir; benzersizlik
	// kuralı aggregate içinde değil, depoya sorularak uygulanıyor (bir
	// aggregate kendi dışındaki kayıtları göremez, ADR-0009).
	channelSellerName string
}

// NewBusinessPartner, yeni bir iş ortağı oluşturur ve doğrular. Geçersizse nesne değil hata
// döner; bellekte hiçbir zaman geçersiz BusinessPartner bulunmaz (ADR-0008).
func NewBusinessPartner(
	id BusinessPartnerID,
	role BusinessPartnerRole,
	title string,
	taxOffice string,
	taxNumber string,
	contactName string,
	contactPhone string,
	contactEmail string,
	address string,
	channelSellerName string,
) (*BusinessPartner, error) {
	if id == "" {
		return nil, apperr.Invalid("business_partner.id_required", "iş ortağı kimliği boş olamaz")
	}
	if !role.Valid() {
		return nil, apperr.Invalid("business_partner.invalid_role", "tanımsız iş ortağı rolü")
	}
	if title == "" {
		return nil, apperr.Invalid("business_partner.title_required", "unvan boş olamaz")
	}

	return &BusinessPartner{
		id:           id,
		role:         role,
		title:        title,
		taxOffice:    taxOffice,
		taxNumber:    taxNumber,
		contactName:  contactName,
		contactPhone: contactPhone,
		contactEmail: contactEmail,
		address:      address,
		active:       true,

		channelSellerName: channelSellerName,
	}, nil
}

// RehydrateBusinessPartner, veritabanından okunan kaydı BusinessPartner'ye çevirir. Doğrulama
// YAPMAZ: kalıcı veri zaten bir kez doğrulanmış halde yazıldı (ADR-0008).
// Yalnız infrastructure/ içinden çağrılır.
func RehydrateBusinessPartner(
	id BusinessPartnerID,
	role BusinessPartnerRole,
	title string,
	taxOffice string,
	taxNumber string,
	contactName string,
	contactPhone string,
	contactEmail string,
	address string,
	active bool,
	channelSellerName string,
) *BusinessPartner {
	return &BusinessPartner{
		id:           id,
		role:         role,
		title:        title,
		taxOffice:    taxOffice,
		taxNumber:    taxNumber,
		contactName:  contactName,
		contactPhone: contactPhone,
		contactEmail: contactEmail,
		address:      address,
		active:       active,

		channelSellerName: channelSellerName,
	}
}

// --- Durum değiştiren metotlar ---

// Update, iş ortağının düzenlenebilir alanlarını günceller. Rol ve kimlik değişmez.
func (p *BusinessPartner) Update(
	title string,
	taxOffice string,
	taxNumber string,
	contactName string,
	contactPhone string,
	contactEmail string,
	address string,
	channelSellerName string,
) error {
	if title == "" {
		return apperr.Invalid("business_partner.title_required", "unvan boş olamaz")
	}
	p.title = title
	p.taxOffice = taxOffice
	p.taxNumber = taxNumber
	p.contactName = contactName
	p.contactPhone = contactPhone
	p.contactEmail = contactEmail
	p.address = address
	// Boş değer serbest: kullanıcı adı silebilir.
	p.channelSellerName = channelSellerName
	return nil
}

// Deactivate, iş ortağını pasife alır. Owner pasife alınamaz (spec: firma kaydı
// silinemez/pasife alınamaz).
func (p *BusinessPartner) Deactivate() error {
	if p.role.IsOwner() {
		return apperr.Invalid("business_partner.owner_cannot_deactivate", "firma kaydı pasife alınamaz")
	}
	p.active = false
	return nil
}

// Activate, iş ortağını yeniden aktifleştirir.
func (p *BusinessPartner) Activate() { p.active = true }

// --- Getter'lar ---

func (p *BusinessPartner) ID() BusinessPartnerID     { return p.id }
func (p *BusinessPartner) Role() BusinessPartnerRole { return p.role }
func (p *BusinessPartner) Title() string             { return p.title }
func (p *BusinessPartner) TaxOffice() string         { return p.taxOffice }
func (p *BusinessPartner) TaxNumber() string         { return p.taxNumber }
func (p *BusinessPartner) ContactName() string       { return p.contactName }
func (p *BusinessPartner) ContactPhone() string      { return p.contactPhone }
func (p *BusinessPartner) ContactEmail() string      { return p.contactEmail }
func (p *BusinessPartner) Address() string           { return p.address }
func (p *BusinessPartner) IsActive() bool            { return p.active }

// ChannelSellerName, iş ortağının kanallardaki mağazalarının toplandığı ad.
// Boş olabilir.
func (p *BusinessPartner) ChannelSellerName() string { return p.channelSellerName }
