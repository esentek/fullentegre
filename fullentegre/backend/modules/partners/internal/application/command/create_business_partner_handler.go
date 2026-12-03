// ROL:     INBOUND PORT
//          "İş ortağı oluştur" komutu ve handler'ı. Durum değiştiren işlem
//          (command). İş kurallarını uygular: tek sahip kısıtı, vergi no
//          tekilliği.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// CreateBusinessPartnerRequest, iş ortağı oluşturma komutu.
type CreateBusinessPartnerRequest struct {
	Role         string `json:"role"`
	Title        string `json:"title"`
	TaxOffice    string `json:"tax_office"`
	TaxNumber    string `json:"tax_number"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
	Address      string `json:"address"`

	// ChannelSellerName boş bırakılabilir; dolduruldu ise sistemde
	// benzersiz olmak zorunda.
	ChannelSellerName string `json:"channel_seller_name"`
}

// CreateBusinessPartnerHandler, yalnız depo port'una bağımlı; somut veritabanını bilmez.
type CreateBusinessPartnerHandler struct {
	repo application.BusinessPartnerRepository
}

func NewCreateBusinessPartnerHandler(repo application.BusinessPartnerRepository) *CreateBusinessPartnerHandler {
	return &CreateBusinessPartnerHandler{repo: repo}
}

func (h *CreateBusinessPartnerHandler) Handle(ctx context.Context, req *CreateBusinessPartnerRequest) (*application.BusinessPartnerResponse, error) {
	if req.Title == "" {
		return nil, apperr.Invalid("business_partner.title_required", "unvan boş olamaz")
	}
	if req.Role == "" {
		return nil, apperr.Invalid("business_partner.role_required", "rol boş olamaz")
	}
	role := domain.BusinessPartnerRole(req.Role)

	// Owner için tek sahip kısıtı.
	if role.IsOwner() {
		existing, err := h.repo.FindOwner(ctx)
		if err != nil && !apperr.IsNotFound(err) {
			return nil, fmt.Errorf("sahip sorgulanamadı: %w", err)
		}
		if existing != nil {
			return nil, apperr.Conflict("business_partner.owner_exists", "yalnızca bir firma kaydı olabilir")
		}
	}

	if req.TaxNumber != "" {
		exists, err := h.repo.ExistsByTaxNumber(ctx, req.TaxNumber)
		if err != nil {
			return nil, fmt.Errorf("vergi no kontrolü yapılamadı: %w", err)
		}
		if exists {
			return nil, apperr.Conflict("business_partner.tax_number_exists", "bu vergi numarası zaten kayıtlı")
		}
	}

	// Kanal satıcı adı dolduruldu ise başka bir kayıtta kullanılmamalı:
	// sipariş paneli gruplamayı bu ada göre yapacak, aynı ad iki satıcının
	// siparişlerini birleştirirdi.
	if req.ChannelSellerName != "" {
		taken, err := h.repo.ExistsByChannelSellerName(ctx, req.ChannelSellerName, "")
		if err != nil {
			return nil, fmt.Errorf("kanal satıcı adı kontrolü yapılamadı: %w", err)
		}
		if taken {
			return nil, apperr.Conflict("business_partner.channel_seller_name_exists",
				"bu pazaryeri satıcı ismi başka bir kayıtta kullanılıyor")
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("iş ortağı kimliği üretilemedi: %w", err)
	}

	p, err := domain.NewBusinessPartner(domain.BusinessPartnerID(id.String()), role, req.Title,
		req.TaxOffice, req.TaxNumber, req.ContactName, req.ContactPhone,
		req.ContactEmail, req.Address, req.ChannelSellerName)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("iş ortağı kaydedilemedi: %w", err)
	}
	return application.ToResponse(p), nil
}
