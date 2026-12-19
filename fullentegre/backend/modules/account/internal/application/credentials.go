// ROL:     INBOUND PORT
//          Kimlik bilgisini şifreleme ve çözme adımlarının ortak hâli.
//          command/ ve query/ ile module.go aynı kuralı kullansın diye
//          application/ kökünde duruyor: şifreli metin her zaman kaydına
//          (bağlantı + iş ortağı) bağlanarak yazılır ve okunur.
// KALIP:   -

package application

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// CredentialsAAD, şifreli kimlik bilgisini kaydına bağlayan ek doğrulanan
// veri. Bağlantı kimliği ve iş ortağı kimliğinden oluşur: veritabanında bir
// kaydın şifreli baytları başka bir bağlantıya ya da başka bir satıcının
// kaydına kopyalanırsa çözme başarısız olur.
func CredentialsAAD(id domain.ConnectionID, businessPartnerID string) []byte {
	return []byte("account.platform_connection:" + string(id) + ":" + businessPartnerID)
}

// SealCredentials, kimlik bilgisi haritasını JSON'a çevirip kayda bağlı
// olarak şifreler.
func SealCredentials(enc Encryptor, id domain.ConnectionID, businessPartnerID string,
	creds map[string]string) ([]byte, error) {

	plain, err := json.Marshal(creds)
	if err != nil {
		return nil, fmt.Errorf("kimlik bilgisi JSON'a çevrilemedi: %w", err)
	}
	ct, err := enc.Encrypt(plain, CredentialsAAD(id, businessPartnerID))
	if err != nil {
		return nil, fmt.Errorf("kimlik bilgisi şifrelenemedi: %w", err)
	}
	return ct, nil
}

// OpenCredentials, bağlantının kimlik bilgisini çözer.
//
// Kayıt eski (AAD'siz) biçimdeyse aynı içerik kayda bağlı olarak yeniden
// şifrelenip bağlantıya konur ve rewrapped=true döner. Kaydetmek çağıranın
// işi: yazan bir akış (doğrulama, kesme, güncelleme) kaydı zaten yazıyor;
// yalnız okuyan akış yazmaz, kayıt bir sonraki yazımda yeni biçime geçer.
func OpenCredentials(enc Encryptor, conn *domain.PlatformConnection) (
	creds map[string]string, rewrapped bool, err error) {

	plain, legacy, err := enc.Decrypt(conn.Credentials(),
		CredentialsAAD(conn.ID(), conn.BusinessPartnerID()))
	if err != nil {
		return nil, false, err
	}
	if err := json.Unmarshal(plain, &creds); err != nil {
		return nil, false, fmt.Errorf("kimlik bilgisi okunamadı: %w", err)
	}
	if legacy {
		ct, err := SealCredentials(enc, conn.ID(), conn.BusinessPartnerID(), creds)
		if err == nil && conn.RewrapCredentials(ct) == nil {
			rewrapped = true
		}
	}
	return creds, rewrapped, nil
}

// ParseBusinessPartnerID, isteğin taşıdığı iş ortağı kimliğini denetler ve
// kanonik (küçük harf, tireli) biçimini döner.
//
// Boşsa ya da UUID değilse KindInvalid (400) döner. Denetlenmezse geçersiz
// bir kimlik veritabanında tip hatasına düşüp 500 olarak dönüyordu.
// Kanonik biçim önemli: şifreli metin bu kimliğe bağlanıyor (CredentialsAAD)
// ve veritabanı kimliği her zaman kanonik biçimde geri veriyor.
func ParseBusinessPartnerID(id string) (string, error) {
	if id == "" {
		return "", apperr.Invalid("connection.business_partner_required",
			"business_partner_id gerekli")
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return "", apperr.Invalid("connection.business_partner_invalid",
			"business_partner_id geçerli bir kimlik değil")
	}
	return u.String(), nil
}
