// ROL:     INBOUND PORT
//          "Bağlantı kimlik bilgilerini güncelle" komutu ve handler'ı. Yeni
//          kimlik bilgisi şifrelenip yazılır, bağlantı durumu test
//          edilmemişe döner.
//
//          Kullanıcı yalnız değiştirdiği alanı yazıyor: form kayıtlı değerleri
//          maskeli gösterdiği için, maskeli hâliyle geri gelen alan
//          "değiştirilmedi" sayılıyor ve saklı değeri korunuyor. Böylece düz
//          metin anahtar sunucudan hiç çıkmadan güncelleme yapılabiliyor
//          (ADR-0022).
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// UpdateConnectionRequest, güncelleme komutu. ID yol parametresinden, sahibi
// olan iş ortağı gövdedeki business_partner_id alanından gelir (ADR-0036
// kural 10).
type UpdateConnectionRequest struct {
	ID                string            `json:"-" params:"id"`
	BusinessPartnerID string            `json:"business_partner_id"`
	Credentials       map[string]string `json:"credentials"`
}

type UpdateConnectionHandler struct {
	repo application.ConnectionRepository
	enc  application.Encryptor
}

func NewUpdateConnectionHandler(repo application.ConnectionRepository, enc application.Encryptor) *UpdateConnectionHandler {
	return &UpdateConnectionHandler{repo: repo, enc: enc}
}

func (h *UpdateConnectionHandler) Handle(ctx context.Context, req *UpdateConnectionRequest) (*application.ConnectionResponse, error) {
	partnerID, err := application.ParseBusinessPartnerID(req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID), partnerID)
	if err != nil {
		return nil, err
	}

	// Gelen alanlar platformun sözleşmesinde olmalı. Birleştirmeden ÖNCE
	// bakılıyor: saklı tarafta kalmış eski bir alan kullanıcının hatası değil.
	for k := range req.Credentials {
		if !conn.Platform().HasField(k) {
			return nil, apperr.Invalid("connection.unknown_field",
				"bu platform için tanımsız kimlik bilgisi alanı: "+k)
		}
	}

	merged := h.merge(conn, req.Credentials)

	// Zorunlu alanların hepsi dolu olmalı; eksikse pazaryerine gitmenin
	// anlamı yok.
	if err := requireFields(conn.Platform(), merged); err != nil {
		return nil, err
	}
	if err := conn.Platform().ValidateCredentials(merged); err != nil {
		return nil, err
	}

	// Her zaman kayda bağlı (AAD'li) biçimde yazılıyor; eski biçimdeki kayıt
	// da böylece yeni biçime geçiyor.
	encrypted, err := application.SealCredentials(h.enc, conn.ID(),
		conn.BusinessPartnerID(), merged)
	if err != nil {
		return nil, err
	}

	if err := conn.UpdateCredentials(encrypted); err != nil {
		return nil, err
	}

	if err := h.repo.Update(ctx, conn); err != nil {
		return nil, fmt.Errorf("bağlantı güncellenemedi: %w", err)
	}
	return application.ToResponse(conn), nil
}

// merge, gelen alanları saklı olanlarla birleştirir.
//
// Üç durum var:
//
//	gelmeyen alan            -> saklı değer korunur
//	maskeli hâliyle gelen    -> DEĞİŞTİRİLMEDİ, saklı değer korunur
//	yeni değerle gelen       -> yeni değer yazılır
//
// Maskeli karşılaştırma saklı değerin maskesiyle yapılıyor, "****" ile
// başlıyor mu diye bakılmıyor: gerçek bir anahtarın yıldızla başlaması
// teorik olarak mümkün ve o durumda kullanıcının yazdığı değer sessizce
// yutulurdu. Gizli alanın maskesi tamamen "****" (MaskValue); formdan aynen
// "****" gelen gizli alan dokunulmamış sayılır.
//
// Saklı tarafta kalmış ama platformun artık tanımadığı alan atılır; yoksa
// sözleşme denetimi kullanıcının elinde olmayan bir alan yüzünden düşerdi.
func (h *UpdateConnectionHandler) merge(
	conn *domain.PlatformConnection,
	incoming map[string]string,
) map[string]string {
	stored := map[string]string{}

	// Saklı değerleri çöz. Çözülemezse (anahtar değişmiş olabilir) saklı
	// taraf boş kalır ve kullanıcının gönderdiği ne varsa o yazılır.
	if len(conn.Credentials()) > 0 {
		if creds, _, err := application.OpenCredentials(h.enc, conn); err == nil {
			stored = creds
		}
	}

	p := conn.Platform()
	merged := make(map[string]string, len(stored)+len(incoming))
	for k, v := range stored {
		if p.HasField(k) {
			merged[k] = v
		}
	}

	for k, v := range incoming {
		if old, had := stored[k]; had && v == application.MaskValue(old, p.IsSecretField(k)) {
			continue // dokunulmamış: saklı değer korunuyor
		}
		merged[k] = v
	}

	return merged
}

// requireFields, platformun zorunlu alanlarının dolu olduğunu doğrular.
// Etiketi alan tanımından okuyor ki kullanıcıya teknik anahtar adı değil
// arayüzde gördüğü ad söylensin.
func requireFields(p domain.Platform, creds map[string]string) error {
	for _, f := range p.Fields() {
		if !f.Required {
			continue
		}
		if creds[f.Key] == "" {
			return apperr.Invalid("connection.field_required",
				fmt.Sprintf("%s alanı boş olamaz", f.Label))
		}
	}
	return nil
}
