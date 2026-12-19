// ROL:     INBOUND PORT
//          Handler'ların döndürdüğü ortak yanıt tipleri ve domain -> yanıt
//          dönüşümü (ADR-0040). Düz Go struct'ları; dış dünyaya (HTTP/JSON)
//          taşınır. command/ ve query/ ikisi de kullandığı için application/
//          kökünde duruyor.
// KALIP:   DTO (Data Transfer Object)

package application

import "fullentegre/modules/account/internal/domain"

// ConnectionResponse, bir platform bağlantısının dışa dönen gösterimi. Kimlik
// bilgisi taşımaz (ADR-0022).
//
// Connected ayrı bir alan olarak duruyor: "bağlı mı" kuralı (yalnız
// doğrulanmış bağlantı bağlıdır) tek yerde kalsın, her istemci durum
// dizisini kendi yorumlamasın.
type ConnectionResponse struct {
	ID                string `json:"id"`
	BusinessPartnerID string `json:"business_partner_id"`
	Platform          string `json:"platform"`
	Status            string `json:"status"`
	Connected         bool   `json:"connected"`
}

// ConnectionDetailResponse, tek bağlantının ayrıntısı. Kimlik bilgileri
// yalnızca maskeli biçimde taşınır: gizli alanlar tamamen "****", açık
// alanlar son dört karakterle (bkz. MaskValue).
type ConnectionDetailResponse struct {
	ID                string            `json:"id"`
	BusinessPartnerID string            `json:"business_partner_id"`
	Platform          string            `json:"platform"`
	Status            string            `json:"status"`
	Credentials       map[string]string `json:"credentials,omitempty"`
}

// ConnectionList, bağlantı listesi yanıtı. JSON'da düz dizi olarak döner.
type ConnectionList []ConnectionResponse

// PlatformField, bir platformun istediği kimlik bilgisi alanı.
//
// Secret ve Required arayüzün davranışını belirliyor: gizli alan okunamaz
// yazılır, zorunlu alan boşken kayıt reddedilir. Bu bilgi sunucudan geliyor ki
// alan listesi iki yerde tutulmasın — yeni bir pazaryeri eklendiğinde
// masaüstü değişmiyor.
type PlatformField struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Secret   bool   `json:"secret"`
	Required bool   `json:"required"`
}

// PlatformInfo, desteklenen bir platformun tanıtımı.
//
// Availability üç değer alıyor: ready (bağlantı kurulabilir), coming_soon
// (pazaryerinin API desteği yok), deferred (API var ama bizim tarafta
// yetkilendirme akışı yazılmadı). Kullanıcıya söylenecek şey üçünde farklı,
// o yüzden tek bir "yakında" bayrağı yetmiyor.
type PlatformInfo struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	Availability string `json:"availability"`
	CanConnect   bool   `json:"can_connect"`

	// SalesChannel, platforma ÜRÜN açılıp açılamayacağı. Kargo
	// entegrasyonu satış kanalı değil: oraya ürün gönderilmiyor.
	SalesChannel bool `json:"sales_channel"`

	// ProductUpload, ürün gönderiminin YAZILMIŞ olup olmadığı. Satış
	// kanalı olmak yetmiyor: Amazon da satış kanalı ama gönderimi yok.
	ProductUpload bool `json:"product_upload"`

	// ProductUploadNote, gönderimi olmayan pazaryerinin sebebi.
	ProductUploadNote string          `json:"product_upload_note,omitempty"`
	Guide             string          `json:"guide,omitempty"`
	Fields            []PlatformField `json:"fields,omitempty"`
}

// PlatformList, platform listesi yanıtı.
type PlatformList []PlatformInfo

// TestResult, bağlantı doğrulama yanıtı.
//
// Status dört değerden biri (VerifyOutcome): ok, bad_credentials,
// unreachable, pending_authorization. Dördü de HTTP 200 ile döner çünkü
// hiçbiri istemcinin hatası değil — doğrulamanın sonucudur. İstemci bu alana
// bakarak kullanıcıya hangi kutuyu göstereceğini seçer.
type TestResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// MaskValue, bir kimlik bilgisini maskeler.
//
//	gizli alan (Secret)  -> tamamen "****"; tek karakteri bile dışarı çıkmaz
//	açık alan            -> son dört karakter kalır, gerisi yıldız; dört
//	                        karakter ve altı tamamen maskelenir
//
// Hem okuma (kullanıcıya gösterim) hem güncelleme (alan değişti mi
// karşılaştırması) bu kuralı kullandığı için ortak yerde duruyor. İki yerde
// ayrı yazılsa biri değiştiğinde güncelleme sessizce bozulurdu.
func MaskValue(v string, secret bool) string {
	if secret || len(v) <= 4 {
		return "****"
	}
	return "****" + v[len(v)-4:]
}

// MaskCredentials, haritadaki her değeri platformun alan tanımına göre
// maskeler. Platformun tanımadığı alan gizli sayılır.
func MaskCredentials(p domain.Platform, creds map[string]string) map[string]string {
	masked := make(map[string]string, len(creds))
	for k, v := range creds {
		masked[k] = MaskValue(v, p.IsSecretField(k))
	}
	return masked
}

// Empty, gövdesi olmayan (204) yanıtlar için.
type Empty struct{}

// ToResponse, domain nesnesini dışa dönen yanıta çevirir. command/ ve query/
// alt paketleri kullandığı için dışa açık.
func ToResponse(c *domain.PlatformConnection) *ConnectionResponse {
	return &ConnectionResponse{
		ID:                string(c.ID()),
		BusinessPartnerID: c.BusinessPartnerID(),
		Platform:          string(c.Platform()),
		Status:            string(c.Status()),
		Connected:         c.IsConnected(),
	}
}
