// ROL:     INBOUND PORT
//          Handler'ların döndürdüğü ortak yanıt tipi ve domain -> yanıt
//          dönüşümü. Düz Go struct'ı; dış dünyaya (HTTP/JSON) taşınır.
// KALIP:   DTO (Data Transfer Object)

package application

import "fullentegre/modules/partners/internal/domain"

// BusinessPartnerResponse, bir iş ortağının dışa dönen gösterimi.
type BusinessPartnerResponse struct {
	ID           string `json:"id"`
	Role         string `json:"role"`
	Title        string `json:"title"`
	TaxOffice    string `json:"tax_office"`
	TaxNumber    string `json:"tax_number"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
	Address      string `json:"address"`
	Active       bool   `json:"active"`

	// ChannelSellerName, iş ortağının kanallardaki mağazalarının toplandığı
	// ad. Boş olabilir; sipariş paneli gruplamayı buna göre yapacak.
	ChannelSellerName string `json:"channel_seller_name"`
}

// CustomerList, müşteri listesi yanıtı. JSON'da düz dizi olarak döner.
type CustomerList []BusinessPartnerResponse

// Empty, gövdesi olmayan (204) yanıtlar için.
type Empty struct{}

// ToResponse, domain nesnesini dışa dönen yanıta çevirir. command/ ve query/
// alt paketleri kullandığı için dışa açık.
func ToResponse(p *domain.BusinessPartner) *BusinessPartnerResponse {
	return &BusinessPartnerResponse{
		ID:           string(p.ID()),
		Role:         string(p.Role()),
		Title:        p.Title(),
		TaxOffice:    p.TaxOffice(),
		TaxNumber:    p.TaxNumber(),
		ContactName:  p.ContactName(),
		ContactPhone: p.ContactPhone(),
		ContactEmail: p.ContactEmail(),
		Address:      p.Address(),
		Active:       p.IsActive(),

		ChannelSellerName: p.ChannelSellerName(),
	}
}
