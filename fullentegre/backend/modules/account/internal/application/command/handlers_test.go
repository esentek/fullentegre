// ROL:     INBOUND PORT
//          Command handler'larının birim testleri. Sahte depo ve sahte
//          şifreleyici ile iş kurallarını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package command

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// testPartner, testlerdeki iş ortağı. Kimlik artık UUID olmak zorunda.
const testPartner = "0190f3a0-0000-7000-8000-000000000001"

// --- Sahte depo (application.ConnectionRepository'yi karşılar) ---

type mockRepo struct {
	conns map[domain.ConnectionID]*domain.PlatformConnection
}

func newMockRepo() *mockRepo {
	return &mockRepo{conns: make(map[domain.ConnectionID]*domain.PlatformConnection)}
}

func (m *mockRepo) Create(_ context.Context, c *domain.PlatformConnection) error {
	for _, existing := range m.conns {
		if existing.BusinessPartnerID() == c.BusinessPartnerID() && existing.Platform() == c.Platform() {
			return apperr.Conflict("connection.duplicate", "bu iş ortağı×platform zaten mevcut")
		}
	}
	m.conns[c.ID()] = c
	return nil
}

// FindByID, gerçek depo gibi sahibe bakar: başka iş ortağının kaydı yok sayılır.
func (m *mockRepo) FindByID(_ context.Context, id domain.ConnectionID, businessPartnerID string) (*domain.PlatformConnection, error) {
	c, ok := m.conns[id]
	if !ok || c.BusinessPartnerID() != businessPartnerID {
		return nil, apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
	}
	return c, nil
}

// FindConnectedByPlatform, pazaryerine bağlı DOĞRULANMIŞ bağlantıları
// verir (ADR-0047 §2).
func (m *mockRepo) FindConnectedByPlatform(_ context.Context,
	platform string) ([]*domain.PlatformConnection, error) {

	var out []*domain.PlatformConnection
	for _, c := range m.conns {
		if string(c.Platform()) == platform && c.IsConnected() {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *mockRepo) FindByBusinessPartnerID(_ context.Context, businessPartnerID string) ([]*domain.PlatformConnection, error) {
	var result []*domain.PlatformConnection
	for _, c := range m.conns {
		if c.BusinessPartnerID() == businessPartnerID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockRepo) Update(_ context.Context, c *domain.PlatformConnection) error {
	m.conns[c.ID()] = c
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id domain.ConnectionID, businessPartnerID string) error {
	if c, ok := m.conns[id]; !ok || c.BusinessPartnerID() != businessPartnerID {
		return apperr.NotFound("connection.not_found", "bağlantı bulunamadı")
	}
	delete(m.conns, id)
	return nil
}

// --- Sahte şifreleyici (application.Encryptor'u karşılar) ---
//
// Gerçek AES yerine XOR: testin şifrelemeyi değil iş kuralını ölçmesi için.
// AAD davranışı taklit ediliyor: yeni biçim "V1|<aad>|<xor>"; çözerken aad
// tutmazsa hata. Öneki olmayan metin eski (AAD'siz) biçim sayılır ve
// legacy=true döner — gerçek şifreleyicinin sözleşmesi bu.

type mockEncryptor struct{}

const mockV1 = "V1|"

func (mockEncryptor) Encrypt(plaintext, aad []byte) ([]byte, error) {
	out := []byte(mockV1 + string(aad) + "|")
	return append(out, xorAll(plaintext)...), nil
}

func (mockEncryptor) Decrypt(ciphertext, aad []byte) ([]byte, bool, error) {
	if strings.HasPrefix(string(ciphertext), mockV1) {
		rest := string(ciphertext[len(mockV1):])
		want := string(aad) + "|"
		if !strings.HasPrefix(rest, want) {
			return nil, false, apperr.Invalid("test.aad_mismatch", "kayda ait değil")
		}
		return xorAll([]byte(rest[len(want):])), false, nil
	}
	return xorAll(ciphertext), true, nil
}

func xorAll(in []byte) []byte {
	out := make([]byte, len(in))
	for i, b := range in {
		out[i] = b ^ 0xAA
	}
	return out
}

// brokenEncryptor, çözme adımında hata veren şifreleyici. Anahtarın değiştiği
// durumu taklit eder.
type brokenEncryptor struct{ mockEncryptor }

func (brokenEncryptor) Decrypt([]byte, []byte) ([]byte, bool, error) {
	return nil, false, apperr.Invalid("test.decrypt_failed", "çözülemedi")
}

// sampleCreds, Trendyol'un zorunlu alanlarını doldurur.
func sampleCreds() map[string]string {
	return map[string]string{"supplier_id": "123456", "api_key": "anahtar", "api_secret": "gizli"}
}

// credsFor, platformun zorunlu alanlarını dolu bir harita döndürür. Her
// platform farklı alan istediği için tek bir örnek harita yetmiyor; eksik
// alanla kayıt artık reddediliyor.
func credsFor(p domain.Platform) map[string]string {
	switch p {
	case domain.PlatformTrendyol:
		return sampleCreds()
	case domain.PlatformHepsiburada:
		return map[string]string{"store_id": "1a2b3c4d-0000-4000-8000-00000000abcd", "username": "kullanici", "password": "servisanahtari"}
	case domain.PlatformN11:
		return map[string]string{"app_key": "appanahtar", "app_secret": "appgizli"}
	case domain.PlatformPazarama:
		return map[string]string{"client_id": "istemci", "client_secret": "istemcigizli"}
	case domain.PlatformKargonomi:
		return map[string]string{"token": "erisimjetonu"}
	}
	return nil
}

// --- Sahte doğrulayıcı (application.CredentialVerifier'ı karşılar) ---
//
// Pazaryerine hiç gidilmiyor: handler'ın sonucu durum alanına doğru yazdığını
// ölçüyoruz, HTTP davranışını değil (o verify paketinin testinde).

type mockVerifier struct {
	outcome application.VerifyOutcome
	err     error
	// çağrıldığında görülen değerler, iddia etmek için.
	seenPlatform domain.Platform
	seenPartner  string
	seenCreds    map[string]string
	calls        int
}

func (m *mockVerifier) Verify(
	_ context.Context,
	platform domain.Platform,
	businessPartnerID string,
	creds map[string]string,
) (application.VerifyResult, error) {
	m.calls++
	m.seenPlatform, m.seenPartner, m.seenCreds = platform, businessPartnerID, creds

	if m.err != nil {
		return application.VerifyResult{}, m.err
	}
	return application.VerifyResult{Outcome: m.outcome, Detail: "sahte sonuç"}, nil
}

// seedConnection, depoya bir bağlantı koyup kimliğini döndürür.
func seedConnection(t *testing.T, repo *mockRepo, platform domain.Platform, creds map[string]string) string {
	t.Helper()

	create := NewCreateConnectionHandler(repo, mockEncryptor{})
	resp, err := create.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(platform),
		Credentials:       creds,
	})
	if err != nil {
		t.Fatalf("bağlantı oluşturulamadı: %v", err)
	}
	return resp.ID
}

// --- Testler ---

func TestCreateConnection(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	resp, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformTrendyol),
		Credentials:       sampleCreds(),
	})
	if err != nil {
		t.Fatalf("bağlantı oluşturulamadı: %v", err)
	}
	if resp.Platform != string(domain.PlatformTrendyol) {
		t.Errorf("platform yanlış: %s", resp.Platform)
	}
	if resp.Status != string(domain.StatusUntested) {
		t.Errorf("yeni bağlantı test edilmemiş olmalı: %s", resp.Status)
	}
}

func TestCreateConnectionStoresCiphertext(t *testing.T) {
	repo := newMockRepo()
	h := NewCreateConnectionHandler(repo, mockEncryptor{})

	resp, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformTrendyol),
		Credentials:       sampleCreds(),
	})
	if err != nil {
		t.Fatalf("bağlantı oluşturulamadı: %v", err)
	}

	stored := repo.conns[domain.ConnectionID(resp.ID)].Credentials()
	if len(stored) == 0 {
		t.Fatal("kimlik bilgisi hiç yazılmamış")
	}
	// Düz metin depoda görünmemeli (ADR-0022).
	for _, needle := range []string{"anahtar", "gizli", "123456"} {
		if strings.Contains(string(stored), needle) {
			t.Errorf("düz metin depoda bulundu: %s", needle)
		}
	}
}

func TestBusinessPartnerIDRequired(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		Platform: string(domain.PlatformTrendyol),
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("iş ortağı kimliği boşken KindInvalid beklenir: %v", err)
	}
}

func TestPlatformRequired(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("platform boşken KindInvalid beklenir: %v", err)
	}
}

func TestComingSoonPlatformRejected(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	// Amazon, İdefix ve PttAVM için henüz API desteği yok; bağlantı kurulamaz.
	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformAmazon),
		Credentials:       sampleCreds(),
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("yakında etiketli platform KindInvalid döndürmeli: %v", err)
	}
}

func TestUnknownPlatformRejected(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          "bilinmeyen_pazaryeri",
		Credentials:       sampleCreds(),
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanınmayan platform KindInvalid döndürmeli: %v", err)
	}
}

func TestSameBusinessPartnerAndPlatformIsUnique(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})
	ctx := context.Background()

	req := &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformTrendyol),
		Credentials:       sampleCreds(),
	}
	if _, err := h.Handle(ctx, req); err != nil {
		t.Fatalf("ilk bağlantı oluşturulamadı: %v", err)
	}
	if _, err := h.Handle(ctx, req); !apperr.IsConflict(err) {
		t.Errorf("aynı iş ortağı×platform KindConflict döndürmeli: %v", err)
	}
}

func TestUpdateConnectionResetsStatus(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateConnectionHandler(repo, mockEncryptor{})
	test := NewTestConnectionHandler(repo, mockEncryptor{},
		&mockVerifier{outcome: application.VerifyOK})
	update := NewUpdateConnectionHandler(repo, mockEncryptor{})
	ctx := context.Background()

	created, err := create.Handle(ctx, &CreateConnectionRequest{
		BusinessPartnerID: testPartner, Platform: string(domain.PlatformN11), Credentials: credsFor(domain.PlatformN11),
	})
	if err != nil {
		t.Fatalf("bağlantı oluşturulamadı: %v", err)
	}

	// Önce doğrulanıp "ok" yapılıyor, sonra güncelleme durumu geri almalı.
	if _, err := test.Handle(ctx, &TestConnectionRequest{BusinessPartnerID: testPartner, ID: created.ID}); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	updated, err := update.Handle(ctx, &UpdateConnectionRequest{
		BusinessPartnerID: testPartner, ID: created.ID, Credentials: map[string]string{"app_key": "yeni", "app_secret": "yenigizli"},
	})
	if err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if updated.Status != string(domain.StatusUntested) {
		t.Errorf("güncelleme sonrası durum test edilmemiş olmalı: %s", updated.Status)
	}
}

func TestUpdateMissingConnection(t *testing.T) {
	h := NewUpdateConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &UpdateConnectionRequest{BusinessPartnerID: testPartner, ID: "yok"})
	if !apperr.IsNotFound(err) {
		t.Errorf("olmayan bağlantı KindNotFound döndürmeli: %v", err)
	}
}

func TestDeleteConnection(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateConnectionHandler(repo, mockEncryptor{})
	del := NewDeleteConnectionHandler(repo)
	ctx := context.Background()

	created, err := create.Handle(ctx, &CreateConnectionRequest{
		BusinessPartnerID: testPartner, Platform: string(domain.PlatformPazarama), Credentials: credsFor(domain.PlatformPazarama),
	})
	if err != nil {
		t.Fatalf("bağlantı oluşturulamadı: %v", err)
	}

	if _, err := del.Handle(ctx, &DeleteConnectionRequest{BusinessPartnerID: testPartner, ID: created.ID}); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}
	if _, err := repo.FindByID(ctx, domain.ConnectionID(created.ID), testPartner); !apperr.IsNotFound(err) {
		t.Error("silinen bağlantı hâlâ depoda")
	}
}

func TestDeleteMissingConnection(t *testing.T) {
	h := NewDeleteConnectionHandler(newMockRepo())

	_, err := h.Handle(context.Background(), &DeleteConnectionRequest{BusinessPartnerID: testPartner, ID: "yok"})
	if !apperr.IsNotFound(err) {
		t.Errorf("olmayan bağlantının silinmesi KindNotFound döndürmeli: %v", err)
	}
}

// Doğrulamanın dört sonucu da durum alanına doğru yazılmalı. Başarılı olan
// "ok", kalan üçü "failed" — ama kullanıcıya dönen yanıt sonucu olduğu gibi
// taşıyor ki istemci doğru mesajı gösterebilsin.
func TestTestConnectionStoresEachOutcome(t *testing.T) {
	cases := []struct {
		outcome    application.VerifyOutcome
		wantStored domain.ConnectionStatus
	}{
		{application.VerifyOK, domain.StatusOK},
		{application.VerifyBadCredentials, domain.StatusFailed},
		{application.VerifyUnreachable, domain.StatusFailed},
		{application.VerifyPendingAuthorization, domain.StatusFailed},
	}

	for _, d := range cases {
		t.Run(string(d.outcome), func(t *testing.T) {
			repo := newMockRepo()
			id := seedConnection(t, repo, domain.PlatformKargonomi,
				credsFor(domain.PlatformKargonomi))

			test := NewTestConnectionHandler(repo, mockEncryptor{},
				&mockVerifier{outcome: d.outcome})

			res, err := test.Handle(context.Background(), &TestConnectionRequest{BusinessPartnerID: testPartner, ID: id})
			if err != nil {
				t.Fatalf("doğrulama hata döndürmemeliydi: %v", err)
			}
			if res.Status != string(d.outcome) {
				t.Errorf("yanıt durumu %s olmalı, %s geldi", d.outcome, res.Status)
			}

			conn, _ := repo.FindByID(context.Background(), domain.ConnectionID(id), testPartner)
			if conn.Status() != d.wantStored {
				t.Errorf("kayıt %s olmalı, %s geldi", d.wantStored, conn.Status())
			}
		})
	}
}

// Doğrulayıcıya çözülmüş kimlik bilgisi ve doğru platform gitmeli.
func TestTestConnectionSendsDecryptedCredentialsToVerifier(t *testing.T) {
	repo := newMockRepo()
	creds := credsFor(domain.PlatformN11)
	id := seedConnection(t, repo, domain.PlatformN11, creds)

	ver := &mockVerifier{outcome: application.VerifyOK}
	test := NewTestConnectionHandler(repo, mockEncryptor{}, ver)

	if _, err := test.Handle(context.Background(), &TestConnectionRequest{BusinessPartnerID: testPartner, ID: id}); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	if ver.calls != 1 {
		t.Fatalf("doğrulayıcı bir kez çağrılmalı, %d kez çağrıldı", ver.calls)
	}
	if ver.seenPlatform != domain.PlatformN11 {
		t.Errorf("platform yanlış gitti: %s", ver.seenPlatform)
	}
	if ver.seenPartner != testPartner {
		t.Errorf("iş ortağı kimliği yanlış gitti: %s", ver.seenPartner)
	}
	// Şifreli değil, çözülmüş hâli gitmeli.
	if ver.seenCreds["app_key"] != creds["app_key"] {
		t.Errorf("çözülmüş kimlik bilgisi gitmedi: %v", ver.seenCreds)
	}
}

// Kayıtlı veri çözülemezse (anahtar değişmiş) doğrulayıcıya hiç gidilmemeli;
// kullanıcıya bilgileri yeniden girmesi söylenir.
func TestTestConnectionSkipsVerifierWhenDecryptFails(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformHepsiburada,
		credsFor(domain.PlatformHepsiburada))

	ver := &mockVerifier{outcome: application.VerifyOK}
	test := NewTestConnectionHandler(repo, brokenEncryptor{}, ver)

	res, err := test.Handle(context.Background(), &TestConnectionRequest{BusinessPartnerID: testPartner, ID: id})
	if err != nil {
		t.Fatalf("hata dönmemeli, sonuç dönmeli: %v", err)
	}
	if res.Status != string(application.VerifyBadCredentials) {
		t.Errorf("bad_credentials beklenir, %s geldi", res.Status)
	}
	if ver.calls != 0 {
		t.Error("çözülemeyen kayıt için pazaryerine gidilmemeli")
	}

	conn, _ := repo.FindByID(context.Background(), domain.ConnectionID(id), testPartner)
	if conn.Status() != domain.StatusFailed {
		t.Errorf("kayıt failed olmalı: %s", conn.Status())
	}
}

// --- Bağlantıyı kesme ---

func TestDisconnectKeepsStoredCredentials(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformTrendyol, sampleCreds())
	ctx := context.Background()

	// Önce doğrula.
	test := NewTestConnectionHandler(repo, mockEncryptor{},
		&mockVerifier{outcome: application.VerifyOK})
	if _, err := test.Handle(ctx, &TestConnectionRequest{BusinessPartnerID: testPartner, ID: id}); err != nil {
		t.Fatalf("doğrulama başarısız: %v", err)
	}

	disconnect := NewDisconnectConnectionHandler(repo, mockEncryptor{})
	res, err := disconnect.Handle(ctx, &DisconnectConnectionRequest{BusinessPartnerID: testPartner, ID: id})
	if err != nil {
		t.Fatalf("bağlantı kesilemedi: %v", err)
	}

	if res.Status != string(domain.StatusDisconnected) {
		t.Errorf("durum disconnected olmalı, %s geldi", res.Status)
	}
	if res.Connected {
		t.Error("kesilmiş bağlantı bağlı görünmemeli")
	}

	conn, _ := repo.FindByID(ctx, domain.ConnectionID(id), testPartner)
	if len(conn.Credentials()) == 0 {
		t.Error("bağlantı kesilince kimlik bilgisi silinmemeli")
	}
}

// Kesilmiş bağlantı saklı bilgilerle yeniden doğrulanabilmeli: kullanıcı
// anahtarları baştan girmek zorunda kalmamalı.
func TestDisconnectedConnectionCanBeReverified(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformPazarama,
		credsFor(domain.PlatformPazarama))
	ctx := context.Background()

	if _, err := NewDisconnectConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
		&DisconnectConnectionRequest{BusinessPartnerID: testPartner, ID: id}); err != nil {
		t.Fatalf("bağlantı kesilemedi: %v", err)
	}

	ver := &mockVerifier{outcome: application.VerifyOK}
	test := NewTestConnectionHandler(repo, mockEncryptor{}, ver)

	res, err := test.Handle(ctx, &TestConnectionRequest{BusinessPartnerID: testPartner, ID: id})
	if err != nil {
		t.Fatalf("yeniden doğrulama başarısız: %v", err)
	}
	if res.Status != string(application.VerifyOK) {
		t.Errorf("ok beklenir, %s geldi", res.Status)
	}
	// Saklı bilgiler kullanıldı mı?
	if ver.seenCreds["client_id"] != "istemci" {
		t.Errorf("saklı kimlik bilgisi kullanılmadı: %v", ver.seenCreds)
	}
}

func TestDisconnectMissingConnection(t *testing.T) {
	h := NewDisconnectConnectionHandler(newMockRepo(), mockEncryptor{})

	if _, err := h.Handle(context.Background(),
		&DisconnectConnectionRequest{BusinessPartnerID: testPartner, ID: "yok"}); !apperr.IsNotFound(err) {
		t.Errorf("olmayan bağlantı KindNotFound döndürmeli: %v", err)
	}
}

// --- Maskeli alan koruması ---

// Kullanıcı formda dokunmadığı alanı maskeli hâliyle geri gönderiyor; o alan
// değiştirilmemiş sayılmalı ve saklı değer korunmalı. Düz metin anahtar
// sunucudan hiç çıkmadığı için güncelleme ancak böyle çalışabiliyor.
func TestUpdateKeepsMaskedFieldUnchanged(t *testing.T) {
	repo := newMockRepo()
	creds := sampleCreds()
	id := seedConnection(t, repo, domain.PlatformTrendyol, creds)
	ctx := context.Background()

	update := NewUpdateConnectionHandler(repo, mockEncryptor{})

	// api_key maskeli geliyor (dokunulmadı), api_secret yeni değerle geliyor.
	if _, err := update.Handle(ctx, &UpdateConnectionRequest{
		BusinessPartnerID: testPartner,
		ID:                id,
		Credentials: map[string]string{
			"supplier_id": creds["supplier_id"],
			"api_key":     application.MaskValue(creds["api_key"], true),
			"api_secret":  "yenigizlianahtar",
		},
	}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	stored := storedCreds(t, repo, id)

	if stored["api_key"] != creds["api_key"] {
		t.Errorf("dokunulmayan alan bozuldu: %q (beklenen %q)",
			stored["api_key"], creds["api_key"])
	}
	if stored["api_secret"] != "yenigizlianahtar" {
		t.Errorf("yazılan alan değişmedi: %q", stored["api_secret"])
	}
	// Maskeli metin asla saklanmamalı.
	for k, v := range stored {
		if strings.HasPrefix(v, "****") {
			t.Errorf("%s alanına maskeli metin yazılmış: %q", k, v)
		}
	}
}

// Hiç gönderilmeyen alan da korunmalı.
func TestUpdateKeepsOmittedField(t *testing.T) {
	repo := newMockRepo()
	creds := sampleCreds()
	id := seedConnection(t, repo, domain.PlatformTrendyol, creds)

	update := NewUpdateConnectionHandler(repo, mockEncryptor{})

	// Yalnız api_secret gönderiliyor.
	if _, err := update.Handle(context.Background(), &UpdateConnectionRequest{
		BusinessPartnerID: testPartner,
		ID:                id,
		Credentials:       map[string]string{"api_secret": "baskasi"},
	}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	stored := storedCreds(t, repo, id)
	if stored["supplier_id"] != creds["supplier_id"] || stored["api_key"] != creds["api_key"] {
		t.Errorf("gönderilmeyen alanlar korunmadı: %v", stored)
	}
}

// Zorunlu alan boşaltılırsa güncelleme reddedilmeli.
func TestUpdateRejectsEmptiedRequiredField(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformTrendyol, sampleCreds())

	update := NewUpdateConnectionHandler(repo, mockEncryptor{})

	_, err := update.Handle(context.Background(), &UpdateConnectionRequest{
		BusinessPartnerID: testPartner,
		ID:                id,
		Credentials:       map[string]string{"api_key": ""},
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("boş zorunlu alan KindInvalid döndürmeli: %v", err)
	}
}

// --- Oluşturmada zorunlu alan ve devre dışı platform ---

func TestCreateRejectsMissingRequiredField(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	// api_secret eksik.
	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformTrendyol),
		Credentials:       map[string]string{"supplier_id": "1", "api_key": "k"},
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("eksik zorunlu alan KindInvalid döndürmeli: %v", err)
	}
}

// Entegratör adı zorunlu değil: boş bırakılabilmeli.
func TestCreateAllowsEmptyIntegratorName(t *testing.T) {
	repo := newMockRepo()
	h := NewCreateConnectionHandler(repo, mockEncryptor{})

	if _, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformTrendyol),
		Credentials:       sampleCreds(), // integrator_name yok
	}); err != nil {
		t.Errorf("entegratör adı olmadan kayıt kabul edilmeli: %v", err)
	}
}

func TestCreateRejectsDeferredPlatform(t *testing.T) {
	h := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &CreateConnectionRequest{
		BusinessPartnerID: testPartner,
		Platform:          string(domain.PlatformIdeaSoft),
		Credentials: map[string]string{
			"client_id": "a", "client_secret": "b", "redirect_uri": "c",
		},
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("ertelenmiş platform KindInvalid döndürmeli: %v", err)
	}
}

// storedCreds, depodaki kaydın kimlik bilgisini çözüp döndürür.
func storedCreds(t *testing.T, repo *mockRepo, id string) map[string]string {
	t.Helper()

	conn, err := repo.FindByID(context.Background(), domain.ConnectionID(id), testPartner)
	if err != nil {
		t.Fatalf("kayıt bulunamadı: %v", err)
	}
	plain, _, err := mockEncryptor{}.Decrypt(conn.Credentials(),
		application.CredentialsAAD(conn.ID(), conn.BusinessPartnerID()))
	if err != nil {
		t.Fatalf("çözülemedi: %v", err)
	}

	var out map[string]string
	if err := json.Unmarshal(plain, &out); err != nil {
		t.Fatalf("çözümlenemedi: %v", err)
	}
	return out
}
