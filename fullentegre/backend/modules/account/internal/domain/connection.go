// ROL:     DOMAIN
//          PlatformConnection aggregate. Bir iş ortağının (firma veya müşteri) bir
//          pazaryeri/kargo servisiyle API bağlantısı. Kimlik bilgileri şifreli
//          olarak saklanır (ADR-0022). Dışa bağımlı değil (ADR-0005).
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// ConnectionID, bağlantının kimliği.
type ConnectionID string

// ConnectionStatus, bağlantının doğrulama durumu.
type ConnectionStatus string

// Dört durum. `failed` ile `disconnected` ayrı tutuluyor: biri doğrulamanın
// başarısız olması, diğeri kullanıcının bilinçli kararı. Arayüz ikisini de
// "bağlı değil" gösteriyor ama kullanıcıya söylenen şey farklı — bilinçli
// kestiği bir bağlantı için "doğrulama başarısız" yazmak yanlış bilgi olur.
const (
	StatusUntested     ConnectionStatus = "untested"
	StatusOK           ConnectionStatus = "ok"
	StatusFailed       ConnectionStatus = "failed"
	StatusDisconnected ConnectionStatus = "disconnected"
)

// ValidStatus, verilen durumun tanımlı dörtten biri olup olmadığını söyler.
func ValidStatus(s ConnectionStatus) bool {
	switch s {
	case StatusUntested, StatusOK, StatusFailed, StatusDisconnected:
		return true
	default:
		return false
	}
}

// PlatformConnection, bir iş ortağının bir platform ile API bağlantısı. Kimlik
// bilgileri şifreli BYTEA olarak saklanır; domain şifreleme/çözmeyi bilmez,
// yalnız baytları taşır.
type PlatformConnection struct {
	id                ConnectionID
	businessPartnerID string
	platform          Platform
	credentials       []byte // AES-256-GCM şifreli JSON
	status            ConnectionStatus
}

// NewConnection, yeni bir bağlantı oluşturur ve doğrular.
func NewConnection(
	id ConnectionID,
	businessPartnerID string,
	platform Platform,
	encryptedCredentials []byte,
) (*PlatformConnection, error) {
	if id == "" {
		return nil, apperr.Invalid("connection.id_required", "bağlantı kimliği boş olamaz")
	}
	if businessPartnerID == "" {
		return nil, apperr.Invalid("connection.business_partner_required", "iş ortağı kimliği boş olamaz")
	}
	if !platform.Valid() {
		return nil, apperr.Invalid("connection.invalid_platform", "tanımsız platform")
	}
	// Bağlantı kurulamayan platformlar iki sebepten reddediliyor ve sebebi
	// kullanıcıya ayrı ayrı söyleniyor.
	switch platform.Availability() {
	case AvailabilityComingSoon:
		return nil, apperr.Invalid("connection.coming_soon",
			"bu platform henüz desteklenmiyor")
	case AvailabilityDeferred:
		return nil, apperr.Invalid("connection.not_supported_yet",
			"bu platform tarayıcı üzerinden yetki verme gerektiriyor ve henüz desteklenmiyor")
	}
	if len(encryptedCredentials) == 0 {
		return nil, apperr.Invalid("connection.credentials_required", "kimlik bilgisi boş olamaz")
	}

	return &PlatformConnection{
		id:                id,
		businessPartnerID: businessPartnerID,
		platform:          platform,
		credentials:       encryptedCredentials,
		status:            StatusUntested,
	}, nil
}

// RehydrateConnection, veritabanından okunan kaydı yükler. Doğrulama yapmaz.
func RehydrateConnection(
	id ConnectionID,
	businessPartnerID string,
	platform Platform,
	credentials []byte,
	status ConnectionStatus,
) *PlatformConnection {
	return &PlatformConnection{
		id:                id,
		businessPartnerID: businessPartnerID,
		platform:          platform,
		credentials:       credentials,
		status:            status,
	}
}

// UpdateCredentials, kimlik bilgilerini değiştirir. Durumu untested'a döner.
func (c *PlatformConnection) UpdateCredentials(encrypted []byte) error {
	if len(encrypted) == 0 {
		return apperr.Invalid("connection.credentials_required", "kimlik bilgisi boş olamaz")
	}
	c.credentials = encrypted
	c.status = StatusUntested
	return nil
}

// RewrapCredentials, AYNI kimlik bilgisinin yeniden şifrelenmiş hâlini koyar.
// UpdateCredentials'tan farkı durumu değiştirmemesi: içerik aynı, yalnız
// şifreli biçimi yenilendi (eski biçimden kayda bağlı biçime geçiş).
func (c *PlatformConnection) RewrapCredentials(encrypted []byte) error {
	if len(encrypted) == 0 {
		return apperr.Invalid("connection.credentials_required", "kimlik bilgisi boş olamaz")
	}
	c.credentials = encrypted
	return nil
}

// MarkOK, bağlantı testinin başarılı olduğunu işaretler.
func (c *PlatformConnection) MarkOK() { c.status = StatusOK }

// MarkFailed, bağlantı testinin başarısız olduğunu işaretler.
func (c *PlatformConnection) MarkFailed() { c.status = StatusFailed }

// Disconnect, kullanıcının bağlantıyı kesmesini işler. Kimlik bilgileri
// SİLİNMEZ: kullanıcı tek adımda yeniden bağlanabilsin diye şifreli olarak
// kalıyor. Durum `failed` değil `disconnected` oluyor; bu bir hata değil,
// kullanıcının kararı.
func (c *PlatformConnection) Disconnect() { c.status = StatusDisconnected }

// --- Getter'lar ---

// IsConnected, bağlantının kullanılabilir olup olmadığını söyler. Yalnız
// doğrulanmış bağlantı kullanılabilir; kesilmiş, denenmemiş ve başarısız
// olanlar kullanılamaz.
func (c *PlatformConnection) IsConnected() bool { return c.status == StatusOK }

func (c *PlatformConnection) ID() ConnectionID          { return c.id }
func (c *PlatformConnection) BusinessPartnerID() string { return c.businessPartnerID }
func (c *PlatformConnection) Platform() Platform        { return c.platform }
func (c *PlatformConnection) Credentials() []byte       { return c.credentials }
func (c *PlatformConnection) Status() ConnectionStatus  { return c.status }
