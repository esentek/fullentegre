// ROL:     INBOUND PORT
//          "Bağlantıyı doğrula" komutu ve handler'ı. Bağlantı durumunu
//          değiştirdiği için query değil command (ADR-0040).
//
//          Doğrulama GERÇEK: kayıtlı kimlik bilgisi çözülüp o pazaryerinin
//          kendi ucuna istek atılıyor. Önceki hâli yalnız şifrenin
//          çözülebildiğine bakıyordu; yanlış bir anahtar "çalışıyor"
//          görünebiliyordu.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"
	"fmt"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// TestConnectionRequest, doğrulama komutu. ID yol parametresinden, sahibi
// olan iş ortağı ?business_partner_id= sorgu parametresinden gelir
// (ADR-0036 kural 10).
type TestConnectionRequest struct {
	ID                string `params:"id"`
	BusinessPartnerID string `query:"business_partner_id"`
}

type TestConnectionHandler struct {
	repo     application.ConnectionRepository
	enc      application.Encryptor
	verifier application.CredentialVerifier
}

func NewTestConnectionHandler(
	repo application.ConnectionRepository,
	enc application.Encryptor,
	verifier application.CredentialVerifier,
) *TestConnectionHandler {
	return &TestConnectionHandler{repo: repo, enc: enc, verifier: verifier}
}

// Handle akışı:
//
//  1. Bağlantıyı bul.
//  2. Kimlik bilgisini çöz.
//  3. Pazaryerine doğrulama isteği at.
//  4. Sonucu bağlantının durumuna yaz ve kaydet.
//
// Dört sonuç da HTTP 200 ile dönüyor: hiçbiri istemcinin hatası değil,
// doğrulamanın sonucu. İstemci yanıttaki duruma bakarak kullanıcıya hangi
// kutuyu göstereceğini seçiyor.
func (h *TestConnectionHandler) Handle(ctx context.Context, req *TestConnectionRequest) (*application.TestResult, error) {
	partnerID, err := application.ParseBusinessPartnerID(req.BusinessPartnerID)
	if err != nil {
		return nil, err
	}
	conn, err := h.repo.FindByID(ctx, domain.ConnectionID(req.ID), partnerID)
	if err != nil {
		return nil, err
	}

	// Eski (AAD'siz) biçimdeki kayıt burada kayda bağlı biçime geçiriliyor;
	// aşağıdaki Update onu yazıyor.
	creds, _, err := application.OpenCredentials(h.enc, conn)
	if err != nil {
		// Anahtar değişmiş, kayıt bozulmuş ya da başka bir kayda ait şifreli
		// metin kopyalanmış. Kullanıcı bilgileri yeniden girerek düzeltebilir.
		conn.MarkFailed()
		_ = h.repo.Update(ctx, conn)
		return &application.TestResult{
			Status:  string(application.VerifyBadCredentials),
			Message: "Kayıtlı kimlik bilgisi okunamadı. Bilgileri yeniden girip kaydedin.",
		}, nil
	}

	res, err := h.verifier.Verify(ctx, conn.Platform(), conn.BusinessPartnerID(), creds)
	if err != nil {
		// Doğrulama hiç yapılamadı (eksik alan, tanımsız platform gibi).
		// Durum değiştirilmiyor: elimizde pazaryerinden bir cevap yok.
		return nil, err
	}

	// Sonucu kaydet. Ulaşılamama durumunda da "başarısız" yazılıyor çünkü
	// bağlantı şu an kullanılamaz; ama kullanıcıya söylenen mesaj farklı.
	if res.Verified() {
		conn.MarkOK()
	} else {
		conn.MarkFailed()
	}
	if err := h.repo.Update(ctx, conn); err != nil {
		return nil, fmt.Errorf("bağlantı durumu güncellenemedi: %w", err)
	}

	return &application.TestResult{
		Status:  string(res.Outcome),
		Message: res.Detail,
	}, nil
}
