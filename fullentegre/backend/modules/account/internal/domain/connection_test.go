// ROL:     DOMAIN
//          PlatformConnection aggregate birim testleri (ADR-0029, 1. seviye).
// KALIP:   -

package domain_test

import (
	"testing"

	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

func TestNewConnectionStartsUntested(t *testing.T) {
	c, err := domain.NewConnection("c1", "p1", domain.PlatformTrendyol, []byte("encrypted"))
	if err != nil {
		t.Fatalf("geçerli bağlantı oluşturulamadı: %v", err)
	}
	if c.ID() != "c1" {
		t.Error("id yanlış")
	}
	if c.Platform() != domain.PlatformTrendyol {
		t.Error("platform yanlış")
	}
	if c.Status() != domain.StatusUntested {
		t.Error("yeni bağlantı untested başlamalı")
	}
}

func TestNewConnectionRejectsEmptyFields(t *testing.T) {
	cases := []struct {
		name              string
		id                domain.ConnectionID
		businessPartnerID string
		platform          domain.Platform
		creds             []byte
	}{
		{"boş id", "", "p1", domain.PlatformTrendyol, []byte("x")},
		{"boş iş ortağı", "c1", "", domain.PlatformTrendyol, []byte("x")},
		{"boş creds", "c1", "p1", domain.PlatformTrendyol, nil},
	}
	for _, d := range cases {
		t.Run(d.name, func(t *testing.T) {
			_, err := domain.NewConnection(d.id, d.businessPartnerID, d.platform, d.creds)
			if !apperr.IsInvalid(err) {
				t.Errorf("KindInvalid beklendi: %v", err)
			}
		})
	}
}

func TestNewConnectionRejectsUnknownPlatform(t *testing.T) {
	_, err := domain.NewConnection("c1", "p1", domain.Platform("bilinmeyen"), []byte("x"))
	if !apperr.IsInvalid(err) {
		t.Errorf("geçersiz platform için KindInvalid beklendi: %v", err)
	}
}

func TestNewConnectionRejectsComingSoonPlatform(t *testing.T) {
	_, err := domain.NewConnection("c1", "p1", domain.PlatformAmazon, []byte("x"))
	if !apperr.IsInvalid(err) {
		t.Errorf("coming soon platform için KindInvalid beklendi: %v", err)
	}
}

func TestUpdateCredentials(t *testing.T) {
	c, _ := domain.NewConnection("c1", "p1", domain.PlatformN11, []byte("old"))
	c.MarkOK()
	if c.Status() != domain.StatusOK {
		t.Error("MarkOK çalışmadı")
	}

	if err := c.UpdateCredentials([]byte("new")); err != nil {
		t.Fatalf("güncelleme başarısız: %v", err)
	}
	if c.Status() != domain.StatusUntested {
		t.Error("güncelleme sonrası status untested olmalı")
	}
	if string(c.Credentials()) != "new" {
		t.Error("credentials güncellenmedi")
	}
}

func TestUpdateCredentialsRejectsEmpty(t *testing.T) {
	c, _ := domain.NewConnection("c1", "p1", domain.PlatformN11, []byte("old"))
	err := c.UpdateCredentials(nil)
	if !apperr.IsInvalid(err) {
		t.Errorf("boş credentials için KindInvalid beklendi: %v", err)
	}
}

func TestPlatformFields(t *testing.T) {
	// Trendyol: satıcı kimliği, anahtar, gizli anahtar, entegratör adı.
	// Entegratör adı istemci kimliği başlığı için gerekiyor (dokümanı).
	fields := domain.PlatformTrendyol.Fields()
	if len(fields) != 4 {
		t.Errorf("Trendyol 4 alan beklenirken %d döndü", len(fields))
	}

	fields2 := domain.PlatformN11.Fields()
	if len(fields2) != 2 {
		t.Errorf("N11 2 alan beklenirken %d döndü", len(fields2))
	}

	// Kargonomi tek bir erişim jetonu istiyor; iki parçalı anahtar yok.
	kargonomi := domain.PlatformKargonomi.Fields()
	if len(kargonomi) != 1 {
		t.Fatalf("Kargonomi 1 alan beklenirken %d döndü", len(kargonomi))
	}
	if kargonomi[0].Key != "token" {
		t.Errorf("Kargonomi alanı \"token\" olmalı, %q geldi", kargonomi[0].Key)
	}
}

// Fields bir kopya döndürmeli: çağıran diziyi bozarsa içteki tanım
// etkilenmemeli.
func TestPlatformFieldsReturnsCopy(t *testing.T) {
	a := domain.PlatformN11.Fields()
	a[0].Label = "bozuldu"

	b := domain.PlatformN11.Fields()
	if b[0].Label == "bozuldu" {
		t.Error("Fields içteki tanımı döndürüyor; kopya olmalı")
	}
}

func TestPlatformMarksSecretAndRequiredFields(t *testing.T) {
	for _, f := range domain.PlatformTrendyol.Fields() {
		switch f.Key {
		case "api_key", "api_secret":
			if !f.Secret {
				t.Errorf("%s gizli olmalı", f.Key)
			}
			if !f.Required {
				t.Errorf("%s zorunlu olmalı", f.Key)
			}
		case "supplier_id":
			if f.Secret {
				t.Error("satıcı kimliği gizli olmamalı")
			}
			if !f.Required {
				t.Error("satıcı kimliği zorunlu olmalı")
			}
		case "integrator_name":
			// Boş bırakılabilir: boşsa kendi entegrasyonumuz sayılıyor.
			if f.Required {
				t.Error("entegratör adı zorunlu olmamalı")
			}
		}
	}

	required := domain.PlatformTrendyol.RequiredFields()
	if len(required) != 3 {
		t.Errorf("Trendyol'da 3 zorunlu alan beklenir, %d döndü: %v", len(required), required)
	}
}

func TestPlatformAvailability(t *testing.T) {
	cases := map[domain.Platform]domain.Availability{
		domain.PlatformTrendyol:    domain.AvailabilityReady,
		domain.PlatformHepsiburada: domain.AvailabilityReady,
		domain.PlatformN11:         domain.AvailabilityReady,
		domain.PlatformPazarama:    domain.AvailabilityReady,
		domain.PlatformKargonomi:   domain.AvailabilityReady,
		domain.PlatformAmazon:      domain.AvailabilityComingSoon,
		domain.PlatformIdefix:      domain.AvailabilityComingSoon,
		domain.PlatformPttAVM:      domain.AvailabilityComingSoon,
		// IdeaSoft'un API'si var ama yetkilendirme akışı bizde yazılmadı.
		domain.PlatformIdeaSoft: domain.AvailabilityDeferred,
	}

	for p, want := range cases {
		if got := p.Availability(); got != want {
			t.Errorf("%s: %s beklenir, %s geldi", p, want, got)
		}
		if canConnect := p.CanConnect(); canConnect != (want == domain.AvailabilityReady) {
			t.Errorf("%s: CanConnect %v beklenir", p, want == domain.AvailabilityReady)
		}
	}
}

// IsComingSoon yalnız API desteği olmayanları kapsar. IdeaSoft bu kapsamda
// DEĞİL — onun API'si var, eksik olan bizim tarafımız.
func TestPlatformIsComingSoon(t *testing.T) {
	if !domain.PlatformAmazon.IsComingSoon() {
		t.Error("Amazon coming soon olmalı")
	}
	if domain.PlatformTrendyol.IsComingSoon() {
		t.Error("Trendyol coming soon olmamalı")
	}
	if domain.PlatformIdeaSoft.IsComingSoon() {
		t.Error("IdeaSoft coming soon değil, ertelenmiş olmalı")
	}
}

func TestConnectablePlatformsHaveCredentialGuide(t *testing.T) {
	// Bağlantı kurulabilen her platformun yönlendirmesi olmalı; kullanıcı
	// anahtarı nereden alacağını aramak zorunda kalmamalı.
	for _, p := range domain.AllPlatforms() {
		if !p.CanConnect() {
			continue
		}
		if p.CredentialGuide() == "" {
			t.Errorf("%s için yönlendirme metni yok", p)
		}
	}
}

func TestDisconnectKeepsCredentials(t *testing.T) {
	c, err := domain.NewConnection("c1", "p1", domain.PlatformTrendyol, []byte("sifreli"))
	if err != nil {
		t.Fatalf("bağlantı kurulamadı: %v", err)
	}

	c.MarkOK()
	if !c.IsConnected() {
		t.Fatal("doğrulanmış bağlantı bağlı sayılmalı")
	}

	c.Disconnect()
	if c.Status() != domain.StatusDisconnected {
		t.Errorf("durum disconnected olmalı, %s geldi", c.Status())
	}
	if c.IsConnected() {
		t.Error("kesilmiş bağlantı bağlı sayılmamalı")
	}
	// Kimlik bilgisi silinmemeli: tek adımda yeniden bağlanılabilsin.
	if len(c.Credentials()) == 0 {
		t.Error("bağlantı kesilince kimlik bilgisi silinmemeli")
	}
}

func TestConnectionStatusTransitions(t *testing.T) {
	c, err := domain.NewConnection("c1", "p1", domain.PlatformN11, []byte("sifreli"))
	if err != nil {
		t.Fatalf("bağlantı kurulamadı: %v", err)
	}

	// Yeni bağlantı denenmemiş başlar.
	if c.Status() != domain.StatusUntested {
		t.Errorf("yeni bağlantı untested olmalı, %s geldi", c.Status())
	}

	c.MarkFailed()
	if c.Status() != domain.StatusFailed || c.IsConnected() {
		t.Error("başarısız bağlantı failed ve bağlı değil olmalı")
	}

	c.MarkOK()
	if c.Status() != domain.StatusOK || !c.IsConnected() {
		t.Error("doğrulanmış bağlantı ok ve bağlı olmalı")
	}

	// Kimlik bilgisi değişince doğrulama geçersiz olur.
	if err := c.UpdateCredentials([]byte("yeni")); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if c.Status() != domain.StatusUntested {
		t.Errorf("güncelleme sonrası untested olmalı, %s geldi", c.Status())
	}
}

func TestValidStatus(t *testing.T) {
	for _, s := range []domain.ConnectionStatus{
		domain.StatusUntested, domain.StatusOK,
		domain.StatusFailed, domain.StatusDisconnected,
	} {
		if !domain.ValidStatus(s) {
			t.Errorf("%s geçerli olmalı", s)
		}
	}
	if domain.ValidStatus("uydurma") {
		t.Error("tanımsız durum geçerli sayılmamalı")
	}
}

// Bağlantı kurulamayan platformlar iki ayrı kodla reddedilmeli; kullanıcıya
// söylenecek şey farklı.
func TestNewConnectionRejectsUnconnectablePlatforms(t *testing.T) {
	_, err := domain.NewConnection("c1", "p1", domain.PlatformAmazon, []byte("x"))
	if !apperr.IsInvalid(err) {
		t.Fatalf("Amazon reddedilmeli: %v", err)
	}

	_, err = domain.NewConnection("c2", "p1", domain.PlatformIdeaSoft, []byte("x"))
	if !apperr.IsInvalid(err) {
		t.Fatalf("IdeaSoft reddedilmeli: %v", err)
	}
}

// --- Trendyol entegratör adı biçimi ---

// Trendyol entegratör adının alfanumerik ve en fazla 30 karakter olmasını
// şart koşuyor. Kural burada uygulanmazsa pazaryeri 403 döner ve kullanıcı
// "bilgileriniz yanlış" sanır — oysa yanlış olan tek bir alanın biçimi.
func TestTrendyolValidatesIntegratorNameFormat(t *testing.T) {
	validNames := []string{
		"",               // boş serbest: SelfIntegration gönderilir
		"YazanTeknoloji", // tipik kullanım
		"Abc123",         // harf + rakam
		"A",              // tek karakter
	}
	for _, name := range validNames {
		creds := map[string]string{
			"supplier_id": "1", "api_key": "k", "api_secret": "s",
			"integrator_name": name,
		}
		if err := domain.PlatformTrendyol.ValidateCredentials(creds); err != nil {
			t.Errorf("%q kabul edilmeliydi: %v", name, err)
		}
	}

	invalidNames := map[string]string{
		"bosluk":              "Yazan Teknoloji",
		"turkce karakter":     "YazanTeknolojiŞ",
		"tire":                "Yazan-Teknoloji",
		"nokta":               "Yazan.Teknoloji",
		"30 karakterden uzun": "AbcdefghijAbcdefghijAbcdefghijA",
	}
	for name, value := range invalidNames {
		creds := map[string]string{
			"supplier_id": "1", "api_key": "k", "api_secret": "s",
			"integrator_name": value,
		}
		if err := domain.PlatformTrendyol.ValidateCredentials(creds); !apperr.IsInvalid(err) {
			t.Errorf("%s (%q) reddedilmeliydi: %v", name, value, err)
		}
	}
}

// Biçim kuralı olmayan platformlar kendi alanlarında her değeri kabul etmeli.
func TestPlatformsWithoutFormatRulesAcceptAnyValue(t *testing.T) {
	for _, p := range []domain.Platform{
		domain.PlatformN11, domain.PlatformPazarama, domain.PlatformKargonomi,
	} {
		creds := map[string]string{}
		for _, f := range p.Fields() {
			creds[f.Key] = "her sey / ? #"
		}
		if err := p.ValidateCredentials(creds); err != nil {
			t.Errorf("%s için biçim kuralı yok, kabul edilmeliydi: %v", p, err)
		}
	}
}

// Platformun alan listesinde olmayan anahtar reddedilir.
func TestValidateCredentialsRejectsUnknownKey(t *testing.T) {
	err := domain.PlatformN11.ValidateCredentials(map[string]string{
		"app_key": "a", "app_secret": "b", "x": "her sey",
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız alan reddedilmeli: %v", err)
	}
}

// Her değer en fazla MaxCredentialValueLength karakter olabilir.
func TestValidateCredentialsCapsValueLength(t *testing.T) {
	long := make([]rune, domain.MaxCredentialValueLength+1)
	for i := range long {
		long[i] = 'ş'
	}
	ok := string(long[:domain.MaxCredentialValueLength])

	if err := domain.PlatformKargonomi.ValidateCredentials(
		map[string]string{"token": ok}); err != nil {
		t.Errorf("sınırdaki değer kabul edilmeli: %v", err)
	}
	if err := domain.PlatformKargonomi.ValidateCredentials(
		map[string]string{"token": string(long)}); !apperr.IsInvalid(err) {
		t.Errorf("sınırı aşan değer reddedilmeli: %v", err)
	}
}

// URL yoluna yazılan alanlar: Trendyol satıcı ID yalnız rakam, Hepsiburada
// Mağaza ID GUID olmalı. Aksi hâlde değer pazaryeri isteğini başka bir uca
// yöneltebilir.
func TestPathFieldsMustMatchFormat(t *testing.T) {
	cases := []struct {
		platform domain.Platform
		key      string
		value    string
		valid    bool
	}{
		{domain.PlatformTrendyol, "supplier_id", "123456", true},
		{domain.PlatformTrendyol, "supplier_id", "12a", false},
		{domain.PlatformTrendyol, "supplier_id", "1/../2", false},
		{domain.PlatformTrendyol, "supplier_id", "１２", false}, // tam genişlik rakam
		{domain.PlatformHepsiburada, "store_id", "1a2b3c4d-0000-4000-8000-00000000ABCD", true},
		{domain.PlatformHepsiburada, "store_id", "12345", false},
		{domain.PlatformHepsiburada, "store_id", "1a2b3c4d-0000-4000-8000-00000000abc/", false},
		{domain.PlatformHepsiburada, "store_id", "../../packages/merchantid/xxxxxxxxxxx", false},
	}
	for _, d := range cases {
		err := d.platform.ValidateCredentials(map[string]string{d.key: d.value})
		if d.valid && err != nil {
			t.Errorf("%s %q kabul edilmeli: %v", d.platform, d.value, err)
		}
		if !d.valid && !apperr.IsInvalid(err) {
			t.Errorf("%s %q reddedilmeli: %v", d.platform, d.value, err)
		}
	}
}

// Gizli alan bilgisi alan tanımından okunur; tanınmayan alan gizli sayılır.
func TestIsSecretField(t *testing.T) {
	if !domain.PlatformTrendyol.IsSecretField("api_secret") {
		t.Error("api_secret gizli olmalı")
	}
	if domain.PlatformTrendyol.IsSecretField("supplier_id") {
		t.Error("supplier_id gizli olmamalı")
	}
	if !domain.PlatformTrendyol.IsSecretField("bilinmeyen") {
		t.Error("tanınmayan alan gizli sayılmalı")
	}
}
