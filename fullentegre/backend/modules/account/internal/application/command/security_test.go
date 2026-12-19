// ROL:     INBOUND PORT
//          Güvenlik kurallarının birim testleri: kayıt sahipliği (ADR-0036
//          kural 10), kimlik bilgisi sözleşmesi, gizli alan maskesi ve
//          şifreli metnin kayda bağlanması (AAD).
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

const otherPartner = "0190f3a0-0000-7000-8000-000000000002"

// --- Kayıt sahipliği ---

// Başka bir iş ortağının kimliğiyle gelen istek kaydı göremez, değiştiremez,
// silemez: hepsi NotFound döner ve kayıt yerinde kalır.
func TestOtherPartnerCannotTouchConnection(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformTrendyol, sampleCreds())
	ctx := context.Background()
	ver := &mockVerifier{outcome: application.VerifyOK}

	calls := map[string]func() error{
		"update": func() error {
			_, err := NewUpdateConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
				&UpdateConnectionRequest{BusinessPartnerID: otherPartner, ID: id,
					Credentials: map[string]string{"api_secret": "ele-gecirildi"}})
			return err
		},
		"delete": func() error {
			_, err := NewDeleteConnectionHandler(repo).Handle(ctx,
				&DeleteConnectionRequest{BusinessPartnerID: otherPartner, ID: id})
			return err
		},
		"test": func() error {
			_, err := NewTestConnectionHandler(repo, mockEncryptor{}, ver).Handle(ctx,
				&TestConnectionRequest{BusinessPartnerID: otherPartner, ID: id})
			return err
		},
		"disconnect": func() error {
			_, err := NewDisconnectConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
				&DisconnectConnectionRequest{BusinessPartnerID: otherPartner, ID: id})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !apperr.IsNotFound(err) {
				t.Errorf("başka iş ortağı için NotFound beklenir: %v", err)
			}
		})
	}

	if ver.calls != 0 {
		t.Error("başka iş ortağının kaydı için pazaryerine gidilmemeli")
	}
	conn, err := repo.FindByID(ctx, domain.ConnectionID(id), testPartner)
	if err != nil {
		t.Fatalf("kayıt yerinde kalmalı: %v", err)
	}
	if conn.Status() != domain.StatusUntested {
		t.Errorf("kaydın durumu değişmemeli: %s", conn.Status())
	}
	if storedCreds(t, repo, id)["api_secret"] != sampleCreds()["api_secret"] {
		t.Error("kimlik bilgisi başka iş ortağı tarafından değiştirildi")
	}
}

// İş ortağı kimliği boş ya da UUID değilse 400 (KindInvalid); veritabanına
// gidip 500'e düşmemeli.
func TestBusinessPartnerIDMustBeUUID(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformN11, credsFor(domain.PlatformN11))
	ctx := context.Background()

	for _, bad := range []string{"", "p1", "'; DROP TABLE x; --"} {
		_, err := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{}).Handle(ctx,
			&CreateConnectionRequest{BusinessPartnerID: bad,
				Platform: string(domain.PlatformN11), Credentials: credsFor(domain.PlatformN11)})
		if !apperr.IsInvalid(err) {
			t.Errorf("create %q: KindInvalid beklenir: %v", bad, err)
		}
		_, err = NewDeleteConnectionHandler(repo).Handle(ctx,
			&DeleteConnectionRequest{BusinessPartnerID: bad, ID: id})
		if !apperr.IsInvalid(err) {
			t.Errorf("delete %q: KindInvalid beklenir: %v", bad, err)
		}
		_, err = NewUpdateConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
			&UpdateConnectionRequest{BusinessPartnerID: bad, ID: id})
		if !apperr.IsInvalid(err) {
			t.Errorf("update %q: KindInvalid beklenir: %v", bad, err)
		}
	}
}

// Büyük harfli UUID kanonik biçime çevrilir: şifreli metin bu kimliğe
// bağlandığı için veritabanının döndürdüğü biçimle aynı olmalı.
func TestCreateNormalizesBusinessPartnerID(t *testing.T) {
	resp, err := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{}).Handle(
		context.Background(), &CreateConnectionRequest{
			BusinessPartnerID: strings.ToUpper(testPartner),
			Platform:          string(domain.PlatformN11),
			Credentials:       credsFor(domain.PlatformN11),
		})
	if err != nil {
		t.Fatalf("oluşturulamadı: %v", err)
	}
	if resp.BusinessPartnerID != testPartner {
		t.Errorf("kanonik kimlik beklenir: %s", resp.BusinessPartnerID)
	}
}

// --- Kimlik bilgisi sözleşmesi ---

func TestCreateRejectsCredentialContractViolations(t *testing.T) {
	cases := map[string]struct {
		platform domain.Platform
		mutate   func(map[string]string)
	}{
		"tanımsız alan": {domain.PlatformTrendyol, func(c map[string]string) {
			c["callback_url"] = "http://saldirgan"
		}},
		"aşırı uzun değer": {domain.PlatformTrendyol, func(c map[string]string) {
			c["api_secret"] = strings.Repeat("a", domain.MaxCredentialValueLength+1)
		}},
		"rakam olmayan Trendyol satıcı ID": {domain.PlatformTrendyol, func(c map[string]string) {
			c["supplier_id"] = "123/../../admin"
		}},
		"GUID olmayan Hepsiburada mağaza ID": {domain.PlatformHepsiburada, func(c map[string]string) {
			c["store_id"] = "x/../../packages"
		}},
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			creds := credsFor(d.platform)
			d.mutate(creds)
			_, err := NewCreateConnectionHandler(newMockRepo(), mockEncryptor{}).Handle(
				context.Background(), &CreateConnectionRequest{
					BusinessPartnerID: testPartner,
					Platform:          string(d.platform),
					Credentials:       creds,
				})
			if !apperr.IsInvalid(err) {
				t.Errorf("KindInvalid beklenir: %v", err)
			}
		})
	}
}

func TestUpdateRejectsCredentialContractViolations(t *testing.T) {
	cases := map[string]map[string]string{
		"tanımsız alan":           {"callback_url": "http://saldirgan"},
		"aşırı uzun değer":        {"api_secret": strings.Repeat("a", domain.MaxCredentialValueLength+1)},
		"rakam olmayan satıcı ID": {"supplier_id": "12a"},
	}
	for name, incoming := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newMockRepo()
			id := seedConnection(t, repo, domain.PlatformTrendyol, sampleCreds())
			_, err := NewUpdateConnectionHandler(repo, mockEncryptor{}).Handle(
				context.Background(), &UpdateConnectionRequest{
					BusinessPartnerID: testPartner, ID: id, Credentials: incoming,
				})
			if !apperr.IsInvalid(err) {
				t.Errorf("KindInvalid beklenir: %v", err)
			}
		})
	}
}

// Gizli alanın maskesi tamamen "****". Formdan aynen "****" gelen gizli alan
// dokunulmamış sayılmalı; açık alan son-dört maskesiyle gelirse o da.
func TestUpdateKeepsFullyMaskedSecretFields(t *testing.T) {
	repo := newMockRepo()
	creds := sampleCreds()
	id := seedConnection(t, repo, domain.PlatformTrendyol, creds)

	if _, err := NewUpdateConnectionHandler(repo, mockEncryptor{}).Handle(
		context.Background(), &UpdateConnectionRequest{
			BusinessPartnerID: testPartner, ID: id,
			Credentials: map[string]string{
				"supplier_id": application.MaskValue(creds["supplier_id"], false),
				"api_key":     "****",
				"api_secret":  "****",
			},
		}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	stored := storedCreds(t, repo, id)
	for k, want := range creds {
		if stored[k] != want {
			t.Errorf("%s korunmadı: %q (beklenen %q)", k, stored[k], want)
		}
	}
}

// --- Şifreli metnin kayda bağlanması ---

func TestCreateBindsCiphertextToRecord(t *testing.T) {
	repo := newMockRepo()
	id := seedConnection(t, repo, domain.PlatformN11, credsFor(domain.PlatformN11))

	conn, _ := repo.FindByID(context.Background(), domain.ConnectionID(id), testPartner)
	want := mockV1 + string(application.CredentialsAAD(conn.ID(), testPartner)) + "|"
	if !strings.HasPrefix(string(conn.Credentials()), want) {
		t.Errorf("şifreli metin kayda bağlı yazılmamış: %q", conn.Credentials())
	}
}

// legacyConnection, eski (AAD'siz) biçimde şifrelenmiş bir kaydı depoya koyar.
func legacyConnection(t *testing.T, repo *mockRepo, id string, creds map[string]string) {
	t.Helper()
	plain, err := json.Marshal(creds)
	if err != nil {
		t.Fatal(err)
	}
	repo.conns[domain.ConnectionID(id)] = domain.RehydrateConnection(
		domain.ConnectionID(id), testPartner, domain.PlatformN11,
		xorAll(plain), domain.StatusUntested)
}

// Eski biçimdeki kayıt okunabilmeli ve ilk yazımda kayda bağlı biçime geçmeli.
func TestLegacyCiphertextIsRewrappedOnWrite(t *testing.T) {
	ctx := context.Background()
	creds := credsFor(domain.PlatformN11)
	const id = "0190f3a0-0000-7000-8000-0000000000c1"

	writers := map[string]func(repo *mockRepo) error{
		"test": func(repo *mockRepo) error {
			ver := &mockVerifier{outcome: application.VerifyOK}
			_, err := NewTestConnectionHandler(repo, mockEncryptor{}, ver).Handle(ctx,
				&TestConnectionRequest{BusinessPartnerID: testPartner, ID: id})
			if err == nil && ver.seenCreds["app_key"] != creds["app_key"] {
				t.Errorf("eski kayıt çözülüp doğrulayıcıya gitmeli: %v", ver.seenCreds)
			}
			return err
		},
		"disconnect": func(repo *mockRepo) error {
			_, err := NewDisconnectConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
				&DisconnectConnectionRequest{BusinessPartnerID: testPartner, ID: id})
			return err
		},
		"update": func(repo *mockRepo) error {
			_, err := NewUpdateConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
				&UpdateConnectionRequest{BusinessPartnerID: testPartner, ID: id})
			return err
		},
	}
	for name, write := range writers {
		t.Run(name, func(t *testing.T) {
			repo := newMockRepo()
			legacyConnection(t, repo, id, creds)

			if err := write(repo); err != nil {
				t.Fatalf("yazım başarısız: %v", err)
			}
			conn, _ := repo.FindByID(ctx, domain.ConnectionID(id), testPartner)
			if !strings.HasPrefix(string(conn.Credentials()), mockV1) {
				t.Error("eski kayıt yeni biçime geçirilmedi")
			}
			if got := storedCreds(t, repo, id); got["app_secret"] != creds["app_secret"] {
				t.Errorf("içerik bozuldu: %v", got)
			}
		})
	}
}

// Bir kaydın şifreli baytları başka bir kayda kopyalanırsa çözülememeli:
// pazaryerine gidilmez, kullanıcıya bilgileri yeniden girmesi söylenir.
func TestCiphertextCopiedToAnotherRecordIsRejected(t *testing.T) {
	ctx := context.Background()
	repo := newMockRepo()
	victim := seedConnection(t, repo, domain.PlatformN11, credsFor(domain.PlatformN11))

	resp, err := NewCreateConnectionHandler(repo, mockEncryptor{}).Handle(ctx,
		&CreateConnectionRequest{BusinessPartnerID: otherPartner,
			Platform: string(domain.PlatformN11), Credentials: credsFor(domain.PlatformN11)})
	if err != nil {
		t.Fatalf("ikinci bağlantı oluşturulamadı: %v", err)
	}

	src, _ := repo.FindByID(ctx, domain.ConnectionID(victim), testPartner)
	dst, _ := repo.FindByID(ctx, domain.ConnectionID(resp.ID), otherPartner)
	if err := dst.RewrapCredentials(src.Credentials()); err != nil {
		t.Fatal(err)
	}

	ver := &mockVerifier{outcome: application.VerifyOK}
	res, err := NewTestConnectionHandler(repo, mockEncryptor{}, ver).Handle(ctx,
		&TestConnectionRequest{BusinessPartnerID: otherPartner, ID: resp.ID})
	if err != nil {
		t.Fatalf("sonuç dönmeli: %v", err)
	}
	if res.Status != string(application.VerifyBadCredentials) {
		t.Errorf("bad_credentials beklenir: %s", res.Status)
	}
	if ver.calls != 0 {
		t.Error("kopyalanmış şifreli metinle pazaryerine gidilmemeli")
	}
}
