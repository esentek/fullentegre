// ROL:     INBOUND PORT
//          "İş ortağı bilgilerini güncelle" komutu ve handler'ı.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// UpdateBusinessPartnerRequest, :id ve güncellenecek alanları taşır.
type UpdateBusinessPartnerRequest struct {
	ID           string `params:"id"`
	Title        string `json:"title"`
	TaxOffice    string `json:"tax_office"`
	TaxNumber    string `json:"tax_number"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
	Address      string `json:"address"`

	// ChannelSellerName boşaltılabilir; dolduruldu ise benzersiz olmak
	// zorunda.
	ChannelSellerName string `json:"channel_seller_name"`
}

type UpdateBusinessPartnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewUpdateBusinessPartnerHandler(repo application.BusinessPartnerRepository) *UpdateBusinessPartnerHandler {
	return &UpdateBusinessPartnerHandler{repo: repo}
}

func (h *UpdateBusinessPartnerHandler) Handle(ctx context.Context, req *UpdateBusinessPartnerRequest) (*application.BusinessPartnerResponse, error) {
	p, err := h.repo.FindByID(ctx, domain.BusinessPartnerID(req.ID))
	if err != nil {
		return nil, err
	}

	if req.TaxNumber != "" && req.TaxNumber != p.TaxNumber() {
		exists, err := h.repo.ExistsByTaxNumber(ctx, req.TaxNumber)
		if err != nil {
			return nil, fmt.Errorf("vergi no kontrolü yapılamadı: %w", err)
		}
		if exists {
			return nil, apperr.Conflict("business_partner.tax_number_exists", "bu vergi numarası zaten kayıtlı")
		}
	}

	// Kanal satıcı adı değişiyorsa başka bir kayıtta kullanılmamalı. Kaydın
	// kendi adı hariç tutuluyor: kullanıcı adres düzeltirken adı aynı
	// bırakıyor ve bu çakışma sayılmamalı.
	if req.ChannelSellerName != "" && req.ChannelSellerName != p.ChannelSellerName() {
		taken, err := h.repo.ExistsByChannelSellerName(ctx,
			req.ChannelSellerName, p.ID())
		if err != nil {
			return nil, fmt.Errorf("kanal satıcı adı kontrolü yapılamadı: %w", err)
		}
		if taken {
			return nil, apperr.Conflict("business_partner.channel_seller_name_exists",
				"bu pazaryeri satıcı ismi başka bir kayıtta kullanılıyor")
		}
	}

	if err := p.Update(req.Title, req.TaxOffice, req.TaxNumber,
		req.ContactName, req.ContactPhone, req.ContactEmail, req.Address,
		req.ChannelSellerName); err != nil {
		return nil, err
	}

	if err := h.repo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("iş ortağı güncellenemedi: %w", err)
	}
	return application.ToResponse(p), nil
}
