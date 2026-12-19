// ROL:     INBOUND PORT
//          Query handler'larının birim testleri. Sahte depo ve sahte
//          şifreleyici ile okuma davranışını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package query

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Sahte depo (application.ConnectionRepository'yi karşılar) ---
//
// command/ paketindeki eşiyle aynı; paketler ayrı olduğu için test yardımcısı
// paylaşılamıyor (ADR-0040'ın bedeli).

type mockRepo struct {
	conns map[domain.ConnectionID]*domain.PlatformConnection
}

func newMockRepo() *mockRepo {
	return &mockRepo{conns: make(map[domain.ConnectionID]*domain.PlatformConnection)}
}

func (m *mockRepo) Create(_ context.Context, c *domain.PlatformConnection) error {
	m.conns[c.ID()] = c
	return nil
}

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

func (m *mockRepo) Delete(_ context.Context, id domain.ConnectionID, _ string) error {
	delete(m.conns, id)
	return nil
}

// testPartner, testlerdeki iş ortağı. Kimlik artık UUID olmak zorunda.
const testPartner = "0190f3a0-0000-7000-8000-000000000001"

// --- Sahte şifreleyici ---

type mockEncryptor struct{}

// AAD yok sayılıyor; seed eski biçimde yazdığı için legacy=true dönüyor.
func (mockEncryptor) Encrypt(plaintext, _ []byte) ([]byte, error) { return xorAll(plaintext), nil }
func (mockEncryptor) Decrypt(ciphertext, _ []byte) ([]byte, bool, error) {
	return xorAll(ciphertext), true, nil
}

func xorAll(in []byte) []byte {
	out := make([]byte, len(in))
	for i, b := range in {
		out[i] = b ^ 0xAA
	}
	return out
}

type brokenEncryptor struct{ mockEncryptor }

func (brokenEncryptor) Decrypt([]byte, []byte) ([]byte, bool, error) {
	return nil, false, apperr.Invalid("test.decrypt_failed", "çözülemedi")
}

// seed, depoya şifreli kimlik bilgisiyle bir bağlantı koyar.
func seed(t *testing.T, repo *mockRepo, id, businessPartnerID string, p domain.Platform, creds map[string]string) {
	t.Helper()

	raw, err := json.Marshal(creds)
	if err != nil {
		t.Fatalf("kimlik bilgisi JSON'a çevrilemedi: %v", err)
	}
	conn, err := domain.NewConnection(domain.ConnectionID(id), businessPartnerID, p, xorAll(raw))
	if err != nil {
		t.Fatalf("bağlantı kurulamadı: %v", err)
	}
	if err := repo.Create(context.Background(), conn); err != nil {
		t.Fatalf("bağlantı yazılamadı: %v", err)
	}
}

// --- ListConnections ---

func TestListConnectionsFiltersByBusinessPartner(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformTrendyol, map[string]string{"api_key": "a"})
	seed(t, repo, "c2", testPartner, domain.PlatformN11, map[string]string{"api_key": "b"})
	seed(t, repo, "c3", "p2", domain.PlatformPazarama, map[string]string{"client_id": "c"})

	h := NewListConnectionsHandler(repo)

	list, err := h.Handle(context.Background(), &ListConnectionsRequest{BusinessPartnerID: testPartner})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(*list) != 2 {
		t.Fatalf("2 bağlantı beklenirken %d döndü", len(*list))
	}
	for _, c := range *list {
		if c.BusinessPartnerID != testPartner {
			t.Errorf("başka iş ortağının kaydı listeye girdi: %s", c.BusinessPartnerID)
		}
	}
}

func TestListConnectionsRequiresBusinessPartnerID(t *testing.T) {
	h := NewListConnectionsHandler(newMockRepo())

	_, err := h.Handle(context.Background(), &ListConnectionsRequest{})
	if !apperr.IsInvalid(err) {
		t.Errorf("iş ortağı kimliği olmadan KindInvalid beklenir: %v", err)
	}
}

// --- GetConnection ---

func TestGetConnectionMasksCredentials(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformTrendyol, map[string]string{
		"supplier_id": "123456",
		"api_key":     "uzunbiranahtar",
		"api_secret":  "abc",
	})

	h := NewGetConnectionHandler(repo, mockEncryptor{})

	out, err := h.Handle(context.Background(), &GetConnectionRequest{BusinessPartnerID: testPartner, ID: "c1"})
	if err != nil {
		t.Fatalf("bağlantı getirilemedi: %v", err)
	}

	if out.Credentials["supplier_id"] != "****3456" {
		t.Errorf("supplier_id maskesi yanlış: %s", out.Credentials["supplier_id"])
	}
	// Gizli alan uzunluğundan bağımsız TAMAMEN maskelenir; son dört
	// karakteri bile dışarı çıkmaz.
	if out.Credentials["api_key"] != "****" {
		t.Errorf("gizli alan tamamen maskelenmeli: %s", out.Credentials["api_key"])
	}
	if out.Credentials["api_secret"] != "****" {
		t.Errorf("gizli alan tamamen maskelenmeli: %s", out.Credentials["api_secret"])
	}
	for _, v := range out.Credentials {
		if strings.Contains(v, "uzunbiranahtar") {
			t.Error("düz metin kimlik bilgisi dışa çıktı")
		}
	}
}

func TestGetConnectionSurvivesDecryptFailure(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformN11, map[string]string{"api_key": "a"})

	h := NewGetConnectionHandler(repo, brokenEncryptor{})

	out, err := h.Handle(context.Background(), &GetConnectionRequest{BusinessPartnerID: testPartner, ID: "c1"})
	if err != nil {
		t.Fatalf("çözme başarısızken bağlantı yine dönmeliydi: %v", err)
	}
	if out.ID != "c1" {
		t.Errorf("kimlik yanlış: %s", out.ID)
	}
	if len(out.Credentials) != 0 {
		t.Error("çözme başarısızken kimlik bilgisi alanı boş kalmalı")
	}
}

func TestGetMissingConnection(t *testing.T) {
	h := NewGetConnectionHandler(newMockRepo(), mockEncryptor{})

	_, err := h.Handle(context.Background(), &GetConnectionRequest{BusinessPartnerID: testPartner, ID: "yok"})
	if !apperr.IsNotFound(err) {
		t.Errorf("olmayan bağlantı KindNotFound döndürmeli: %v", err)
	}
}

// --- ListPlatforms ---

func TestListPlatforms(t *testing.T) {
	h := NewListPlatformsHandler()

	list, err := h.Handle(context.Background(), &ListPlatformsRequest{})
	if err != nil {
		t.Fatalf("platformlar listelenemedi: %v", err)
	}

	want := len(domain.AllPlatforms())
	if len(*list) != want {
		t.Fatalf("%d platform beklenirken %d döndü", want, len(*list))
	}

	for _, p := range *list {
		if p.Key == "" {
			t.Error("platform anahtarı boş")
		}
		if p.Label == "" {
			t.Errorf("%s için etiket boş", p.Key)
		}
	}
}

// KARGO ENTEGRASYONU SATIŞ KANALI DEĞİL.
//
// Bu testin kırılması, ürün ekleme ekranında "Kargonomi'ye ürün
// gönder" seçeneğinin çıkması demek — oraya ürün açılmıyor, oradan
// gönderi oluşturuluyor. Ekran bu bayrağa bakıyor.
func TestListPlatformsMarksSalesChannels(t *testing.T) {
	h := NewListPlatformsHandler()

	list, err := h.Handle(context.Background(), &ListPlatformsRequest{})
	if err != nil {
		t.Fatalf("platformlar listelenemedi: %v", err)
	}

	bayrak := map[string]bool{}
	for _, p := range *list {
		bayrak[p.Key] = p.SalesChannel
	}

	for _, kanal := range []string{"trendyol", "hepsiburada", "n11",
		"pazarama", "ideasoft"} {
		if !bayrak[kanal] {
			t.Errorf("%s satış kanalı sayılmamış", kanal)
		}
	}
	if bayrak["kargonomi"] {
		t.Error("kargo entegrasyonu satış kanalı sayılmış")
	}
}

func TestListPlatformsLabelsAreHumanReadable(t *testing.T) {
	h := NewListPlatformsHandler()

	list, _ := h.Handle(context.Background(), &ListPlatformsRequest{})

	labels := make(map[string]string, len(*list))
	for _, p := range *list {
		labels[p.Key] = p.Label
	}

	// Anahtar ile etiketin ayrıştığı durumlar: büyük harf ve Türkçe karakter.
	if labels[string(domain.PlatformIdefix)] != "İdefix" {
		t.Errorf("idefix etiketi yanlış: %s", labels[string(domain.PlatformIdefix)])
	}
	if labels[string(domain.PlatformPttAVM)] != "PttAVM" {
		t.Errorf("pttavm etiketi yanlış: %s", labels[string(domain.PlatformPttAVM)])
	}
}

// --- Platform listesi: alan meta verisi ve yönlendirme ---

// Alan listesi sunucudan geliyor; masaüstü formu buna göre kuruyor. Gizli ve
// zorunlu bayrakları da gelmeli, yoksa form hangi alanı maskeleyeceğini ve
// hangisini şart koşacağını bilemez.
func TestListPlatformsReturnsFieldMetadata(t *testing.T) {
	h := NewListPlatformsHandler()

	list, err := h.Handle(context.Background(), &ListPlatformsRequest{})
	if err != nil {
		t.Fatalf("platformlar listelenemedi: %v", err)
	}

	byKey := map[string]application.PlatformInfo{}
	for _, p := range *list {
		byKey[p.Key] = p
	}

	trendyol, ok := byKey[string(domain.PlatformTrendyol)]
	if !ok {
		t.Fatal("trendyol listede yok")
	}

	var secretCount, requiredCount int
	for _, f := range trendyol.Fields {
		if f.Secret {
			secretCount++
		}
		if f.Required {
			requiredCount++
		}
	}
	if secretCount != 2 {
		t.Errorf("Trendyol'da 2 gizli alan beklenir, %d geldi", secretCount)
	}
	if requiredCount != 3 {
		t.Errorf("Trendyol'da 3 zorunlu alan beklenir, %d geldi", requiredCount)
	}
}

// Bağlantı kurulabilen her platformun yönlendirmesi olmalı: kullanıcı anahtarı
// nereden alacağını aramak zorunda kalmamalı.
func TestListPlatformsReturnsCredentialGuide(t *testing.T) {
	h := NewListPlatformsHandler()

	list, _ := h.Handle(context.Background(), &ListPlatformsRequest{})
	for _, p := range *list {
		if p.CanConnect && p.Guide == "" {
			t.Errorf("%s bağlanabilir ama yönlendirmesi yok", p.Key)
		}
	}
}

// Üç kullanılabilirlik hâli ayrı ayrı dönmeli: tek bir "yakında" bayrağı
// IdeaSoft ile Amazon'u aynı kefeye koyardı, oysa sebepleri farklı.
func TestListPlatformsReturnsThreeAvailabilityStates(t *testing.T) {
	h := NewListPlatformsHandler()

	list, _ := h.Handle(context.Background(), &ListPlatformsRequest{})
	byKey := map[string]application.PlatformInfo{}
	for _, p := range *list {
		byKey[p.Key] = p
	}

	cases := map[string]struct {
		availability string
		canConnect   bool
	}{
		string(domain.PlatformTrendyol): {"ready", true},
		string(domain.PlatformAmazon):   {"coming_soon", false},
		string(domain.PlatformIdeaSoft): {"deferred", false},
	}

	for key, want := range cases {
		p, ok := byKey[key]
		if !ok {
			t.Errorf("%s listede yok", key)
			continue
		}
		if p.Availability != want.availability {
			t.Errorf("%s: availability %q beklenir, %q geldi",
				key, want.availability, p.Availability)
		}
		if p.CanConnect != want.canConnect {
			t.Errorf("%s: can_connect %v beklenir", key, want.canConnect)
		}
	}
}

// --- Bağlantı listesi: kart durumu ---

// Kart "bağlı mı" bilgisini sunucudan almalı; durum dizisini her istemcinin
// kendi yorumlaması kuralın iki yerde tutulması olurdu.
func TestListConnectionsReturnsConnectedFlag(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformTrendyol, map[string]string{"api_key": "a"})
	seed(t, repo, "c2", testPartner, domain.PlatformN11, map[string]string{"app_key": "b"})

	// c1 doğrulanmış, c2 denenmemiş.
	repo.conns["c1"].MarkOK()

	h := NewListConnectionsHandler(repo)
	list, err := h.Handle(context.Background(), &ListConnectionsRequest{BusinessPartnerID: testPartner})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}

	byID := map[string]application.ConnectionResponse{}
	for _, c := range *list {
		byID[c.ID] = c
	}

	if !byID["c1"].Connected {
		t.Error("doğrulanmış bağlantı bağlı görünmeli")
	}
	if byID["c2"].Connected {
		t.Error("denenmemiş bağlantı bağlı görünmemeli")
	}
}

// Kesilmiş bağlantı bağlı görünmemeli ama kaydı durmalı.
func TestListConnectionsKeepsDisconnectedConnection(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformKargonomi, map[string]string{"token": "t"})
	repo.conns["c1"].MarkOK()
	repo.conns["c1"].Disconnect()

	h := NewListConnectionsHandler(repo)
	list, _ := h.Handle(context.Background(), &ListConnectionsRequest{BusinessPartnerID: testPartner})

	if len(*list) != 1 {
		t.Fatalf("kesilmiş bağlantı listede kalmalı, %d kayıt döndü", len(*list))
	}
	c := (*list)[0]
	if c.Connected {
		t.Error("kesilmiş bağlantı bağlı görünmemeli")
	}
	if c.Status != string(domain.StatusDisconnected) {
		t.Errorf("durum disconnected olmalı, %s geldi", c.Status)
	}
}

// --- Kayıt sahipliği ve maske ---

// Başka iş ortağının kimliğiyle kayıt görünmez: NotFound döner.
func TestGetConnectionRequiresOwner(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformN11, map[string]string{"app_key": "a"})

	h := NewGetConnectionHandler(repo, mockEncryptor{})
	_, err := h.Handle(context.Background(), &GetConnectionRequest{
		BusinessPartnerID: "0190f3a0-0000-7000-8000-000000000002", ID: "c1"})
	if !apperr.IsNotFound(err) {
		t.Errorf("başka iş ortağı için NotFound beklenir: %v", err)
	}
}

// İş ortağı kimliği boş ya da UUID değilse 400; 500'e düşmemeli.
func TestBusinessPartnerIDMustBeUUID(t *testing.T) {
	repo := newMockRepo()
	for _, bad := range []string{"", "p1"} {
		_, err := NewGetConnectionHandler(repo, mockEncryptor{}).Handle(context.Background(),
			&GetConnectionRequest{BusinessPartnerID: bad, ID: "c1"})
		if !apperr.IsInvalid(err) {
			t.Errorf("get %q: KindInvalid beklenir: %v", bad, err)
		}
		_, err = NewListConnectionsHandler(repo).Handle(context.Background(),
			&ListConnectionsRequest{BusinessPartnerID: bad})
		if !apperr.IsInvalid(err) {
			t.Errorf("list %q: KindInvalid beklenir: %v", bad, err)
		}
	}
}

// Her platformun gizli alanları tamamen, açık alanları son dört karakterle
// maskelenir. Platformun tanımadığı (eski kayıtta kalmış) alan gizli sayılır.
func TestGetConnectionMasksSecretFieldsFully(t *testing.T) {
	repo := newMockRepo()
	seed(t, repo, "c1", testPartner, domain.PlatformHepsiburada, map[string]string{
		"store_id":  "1a2b3c4d-0000-4000-8000-00000000abcd",
		"username":  "kullaniciadi",
		"password":  "servisanahtariuzun",
		"eski_alan": "eskideger",
	})

	out, err := NewGetConnectionHandler(repo, mockEncryptor{}).Handle(context.Background(),
		&GetConnectionRequest{BusinessPartnerID: testPartner, ID: "c1"})
	if err != nil {
		t.Fatalf("bağlantı getirilemedi: %v", err)
	}
	want := map[string]string{
		"store_id":  "****abcd",
		"username":  "****iadi",
		"password":  "****",
		"eski_alan": "****",
	}
	for k, v := range want {
		if out.Credentials[k] != v {
			t.Errorf("%s maskesi %q olmalı, %q geldi", k, v, out.Credentials[k])
		}
	}
}
