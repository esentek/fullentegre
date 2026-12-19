// ROL:     OUTBOUND PORT
//          account modülünün infrastructure'dan beklediği depo ve şifreleme
//          sözleşmeleri (ADR-0006). command/ ve query/ alt paketleri yalnız bu
//          arayüzleri çağırır; somut PostgreSQL ve AES kodunu görmezler.
// KALIP:   Repository (DDD) + Strategy (GoF, davranışsal)

package application

import (
	"context"

	"fullentegre/modules/account/internal/domain"
)

// ConnectionRepository, bağlantı deposu sözleşmesi.
type ConnectionRepository interface {
	Create(ctx context.Context, c *domain.PlatformConnection) error

	// FindByID, bağlantıyı SAHİBİYLE BİRLİKTE arar (ADR-0036 kural 10):
	// kimlik doğru ama iş ortağı farklıysa kayıt yokmuş gibi NotFound döner.
	FindByID(ctx context.Context, id domain.ConnectionID,
		businessPartnerID string) (*domain.PlatformConnection, error)
	FindByBusinessPartnerID(ctx context.Context, businessPartnerID string) ([]*domain.PlatformConnection, error)

	// FindConnectedByPlatform, bir pazaryerine bağlı ve DOĞRULANMIŞ
	// bağlantıları verir.
	//
	// SATICIDAN BAĞIMSIZ: kategori ağacı gibi kurulum geneli veriler
	// çekilirken "hangi satıcı" sorusunun cevabı yok — ağaç pazaryerinin
	// kendi ağacı ve her satıcı için aynı (ADR-0047 §2).
	FindConnectedByPlatform(ctx context.Context, platform string) (
		[]*domain.PlatformConnection, error)

	// Update ve Delete de sahiple birlikte çalışır: Update kaydın kendi
	// iş ortağı kimliğini koşula koyar, Delete parametre olarak alır.
	Update(ctx context.Context, c *domain.PlatformConnection) error
	Delete(ctx context.Context, id domain.ConnectionID, businessPartnerID string) error
}

// Encryptor, kimlik bilgisi şifreleme/çözme sözleşmesi (ADR-0022).
//
// aad (ek doğrulanan veri) şifreli metni kaydına bağlar; bkz. CredentialsAAD.
// Decrypt'in legacy dönüşü, kaydın eski (AAD'siz) biçimde olduğunu söyler:
// çağıran bir sonraki yazımda kaydı yeniden şifreler.
type Encryptor interface {
	Encrypt(plaintext, aad []byte) ([]byte, error)
	Decrypt(ciphertext, aad []byte) (plaintext []byte, legacy bool, err error)
}

// VerifyOutcome, doğrulama denemesinin sonucu. Üç hâl ayrı tutuluyor çünkü
// kullanıcıya söylenecek şey farklı (ADR-0024).
type VerifyOutcome string

const (
	// VerifyOK: pazaryeri kimliği kabul etti.
	VerifyOK VerifyOutcome = "ok"
	// VerifyBadCredentials: pazaryeri yetkisiz dedi. Kullanıcının
	// düzeltebileceği tek durum bu.
	VerifyBadCredentials VerifyOutcome = "bad_credentials"
	// VerifyUnreachable: pazaryerine ulaşılamadı ya da hizmet veremedi.
	// Bilgilerin yanlış olduğu SÖYLENMEZ.
	VerifyUnreachable VerifyOutcome = "unreachable"
	// VerifyPendingAuthorization: pazaryeri yetkisiz dedi ama o pazaryerinde
	// entegratör yetkilendirmesinin devreye girmesi zaman alıyor. Kullanıcıya
	// beklemesi söylenir.
	VerifyPendingAuthorization VerifyOutcome = "pending_authorization"
)

// VerifyResult, doğrulama sonucu ve kullanıcıya gösterilecek ayrıntı.
//
// Detail kullanıcıya gösterilir; kimlik bilgisi İÇERMEZ (ADR-0022). Pazaryeri
// yanıtından gelen ham gövde buraya konmaz — içinde anahtar geçebilir.
type VerifyResult struct {
	Outcome VerifyOutcome
	Detail  string
}

// Verified, doğrulamanın başarılı olup olmadığını söyler.
func (r VerifyResult) Verified() bool { return r.Outcome == VerifyOK }

// CredentialVerifier, bir platformun kimlik bilgilerinin geçerli olup
// olmadığını o platforma sorarak öğrenen outbound port (ADR-0006).
//
// Port'un varlık sebebi test edilebilirlik: handler somut HTTP istemcisini
// değil bu arayüzü tanıyor, böylece doğrulama use case'i ağ olmadan test
// edilebiliyor. Beş somut uygulaması ve testte altıncı bir sahtesi var; çoklu
// uygulama port'u haklı çıkarıyor.
//
// credentials düz metin (çözülmüş) kimlik bilgisi haritası. Çağıran şifreyi
// çözüp verir; adapter şifrelemeyi bilmez.
type CredentialVerifier interface {
	Verify(
		ctx context.Context,
		platform domain.Platform,
		businessPartnerID string,
		credentials map[string]string,
	) (VerifyResult, error)
}
