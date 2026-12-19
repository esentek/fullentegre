// ROL:     INBOUND PORT
//          Command handler'larının birim testleri. Sahte depo, sahte özütleyici
//          ve sahte jeton üreticisi ile iş kurallarını doğrular (ADR-0029,
//          1. seviye). Veritabanı ve gerçek JWT yok.
// KALIP:   -

package command

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
	"fullentegre/pkg/token"
)

// --- Sahte kullanıcı deposu ---

type mockUsers struct {
	rows        map[domain.UserID]*application.UserRow
	updateErr   error
	updateCalls int
}

func newMockUsers() *mockUsers {
	return &mockUsers{rows: make(map[domain.UserID]*application.UserRow)}
}

func (m *mockUsers) FindByName(_ context.Context, firstName, lastName string) (*application.UserRow, error) {
	for _, r := range m.rows {
		if r.User.FirstName() == firstName && r.User.LastName() == lastName {
			return r, nil
		}
	}
	return nil, apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
}

func (m *mockUsers) FindByID(_ context.Context, id domain.UserID) (*application.UserRow, error) {
	r, ok := m.rows[id]
	if !ok {
		return nil, apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
	}
	return r, nil
}

func (m *mockUsers) Create(_ context.Context, u *domain.User, cred application.Credential, perms []domain.Permission) error {
	m.rows[u.ID()] = &application.UserRow{User: u, Credential: cred, Permissions: perms}
	return nil
}

// Update, gerçek depodaki gibi rol/aktiflik ve izinleri tek çağrıda yazar;
// hata verirse hiçbirini yazmaz.
func (m *mockUsers) Update(_ context.Context, u *domain.User, perms []domain.Permission) error {
	m.updateCalls++
	if m.updateErr != nil {
		return m.updateErr
	}
	if r, ok := m.rows[u.ID()]; ok {
		r.User = u
		if perms != nil {
			r.Permissions = perms
		}
	}
	return nil
}

func (m *mockUsers) List(_ context.Context) ([]*domain.User, error) {
	out := make([]*domain.User, 0, len(m.rows))
	for _, r := range m.rows {
		out = append(out, r.User)
	}
	return out, nil
}

// --- Sahte iptal listesi ---

type mockRevoked struct {
	jtis map[string]time.Time
}

func newMockRevoked() *mockRevoked {
	return &mockRevoked{jtis: make(map[string]time.Time)}
}

func (m *mockRevoked) Revoke(_ context.Context, jti string, expiresAt time.Time) error {
	m.jtis[jti] = expiresAt
	return nil
}

func (m *mockRevoked) IsRevoked(_ context.Context, jti string) (bool, error) {
	_, ok := m.jtis[jti]
	return ok, nil
}

func (m *mockRevoked) Consume(_ context.Context, jti string, expiresAt time.Time) (bool, error) {
	if _, ok := m.jtis[jti]; ok {
		return false, nil
	}
	m.jtis[jti] = expiresAt
	return true, nil
}

func (m *mockRevoked) DeleteExpired(context.Context) (int64, error) { return 0, nil }

// --- Sahte giriş denemesi deposu ---

type mockAttempts struct {
	failures  int // RecentFailures'ın döndüreceği sayı
	recorded  []bool
	recordIPs []string
	askedIPs  []string
}

func (m *mockAttempts) Record(_ context.Context, _, _, clientIP string, succeeded bool) error {
	m.recorded = append(m.recorded, succeeded)
	m.recordIPs = append(m.recordIPs, clientIP)
	return nil
}

func (m *mockAttempts) RecentFailures(_ context.Context, _, _, clientIP string, _ time.Time) (int, error) {
	m.askedIPs = append(m.askedIPs, clientIP)
	return m.failures, nil
}

// --- Sahte etkinlik kaydı ---

type mockActivity struct {
	actions []string
}

func (m *mockActivity) Log(_ context.Context, _ *domain.UserID, action, _ string) error {
	m.actions = append(m.actions, action)
	return nil
}

func (m *mockActivity) List(context.Context, int, int) ([]application.ActivityEntry, error) {
	return nil, nil
}

// --- Sahte özütleyici ---
//
// Gerçek pbkdf2 yerine düz karşılaştırma: test şifre kuralını değil giriş
// akışını ölçüyor.

type mockHasher struct{}

func (mockHasher) Hash(plain string) (application.Credential, error) {
	return application.Credential{Hash: []byte(plain), Iterations: 1}, nil
}

func (mockHasher) Verify(plain string, c application.Credential) bool {
	return plain == string(c.Hash)
}

// countingHasher, Verify'ın kaç kez çağrıldığını sayar. Zamanlama sızıntısı
// testinde her yolun bir kez özütleme yaptığını ölçmek için.
type countingHasher struct {
	mockHasher
	verifies int
}

func (h *countingHasher) Verify(plain string, c application.Credential) bool {
	h.verifies++
	return h.mockHasher.Verify(plain, c)
}

// --- Sahte jeton üreticisi ---

type mockTokens struct {
	verifyErr error
	issued    int
	// subjects, jeton dizisi başına Verify'ın döndüreceği kullanıcı kimliği;
	// verilmemişse "u1".
	subjects map[string]string
	// errs, jeton dizisi başına Verify'ın döndüreceği hata.
	errs map[string]error
	// refreshN, üretilen refresh jetonlarını birbirinden ayırmak için sayaç.
	refreshN int
}

func (m *mockTokens) IssueAccess(userID, _ string) (token.Issued, error) {
	m.issued++
	return token.Issued{Token: "access-" + userID, JTI: "jti-access-" + userID,
		ExpiresAt: time.Now().Add(15 * time.Minute)}, nil
}

func (m *mockTokens) IssueRefresh(userID string) (token.Issued, error) {
	m.issued++
	m.refreshN++
	tok := fmt.Sprintf("refresh-%s-%d", userID, m.refreshN)
	return token.Issued{Token: tok, JTI: "jti-" + tok,
		ExpiresAt: time.Now().Add(168 * time.Hour)}, nil
}

func (m *mockTokens) Verify(tokenStr string, _ token.Type) (*token.Claims, error) {
	if m.verifyErr != nil {
		return nil, m.verifyErr
	}
	if err := m.errs[tokenStr]; err != nil {
		return nil, err
	}
	sub := "u1"
	if s, ok := m.subjects[tokenStr]; ok {
		sub = s
	}
	return &token.Claims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   sub,
			ID:        "jti-" + tokenStr,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}, nil
}

// seedUser, depoya bilinen şifreli bir kullanıcı koyar.
func seedUser(t *testing.T, users *mockUsers, id, firstName, lastName, password string, role domain.Role, active bool) {
	t.Helper()

	u, err := domain.NewUser(domain.UserID(id), firstName, lastName, role)
	if err != nil {
		t.Fatalf("kullanıcı kurulamadı: %v", err)
	}
	if !active {
		u.Deactivate()
	}
	cred, _ := mockHasher{}.Hash(password)
	if err := users.Create(context.Background(), u, cred, domain.DefaultPermissions(role)); err != nil {
		t.Fatalf("kullanıcı yazılamadı: %v", err)
	}
}

// --- Login ---

func TestLoginSuccess(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	attempts := &mockAttempts{}
	activity := &mockActivity{}
	h := NewLoginHandler(users, attempts, activity, mockHasher{}, &mockTokens{})

	res, err := h.Handle(context.Background(), &LoginRequest{
		FirstName: "Ali", LastName: "Veli", Password: "sifre123",
	})
	if err != nil {
		t.Fatalf("giriş başarısız: %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Error("jeton çifti dönmedi")
	}
	if res.Role != string(domain.RoleAdmin) {
		t.Errorf("rol admin beklendi, %q geldi", res.Role)
	}
	if len(attempts.recorded) != 1 || !attempts.recorded[0] {
		t.Errorf("başarılı deneme kaydedilmedi: %v", attempts.recorded)
	}
}

func TestLoginFieldsRequired(t *testing.T) {
	h := NewLoginHandler(newMockUsers(), &mockAttempts{}, &mockActivity{}, mockHasher{}, &mockTokens{})

	for _, req := range []*LoginRequest{
		{LastName: "Veli", Password: "x"},
		{FirstName: "Ali", Password: "x"},
		{FirstName: "Ali", LastName: "Veli"},
	} {
		if _, err := h.Handle(context.Background(), req); !apperr.IsInvalid(err) {
			t.Errorf("eksik alan KindInvalid döndürmeli (%+v): %v", req, err)
		}
	}
}

// Kullanıcı yok, şifre yanlış ve hesap pasif — üçü de aynı kodu dönmeli ki
// kullanıcının var olup olmadığı dışarı sızmasın (ADR-0036 kural 2).
func TestLoginDoesNotLeakUserExistence(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)
	seedUser(t, users, "u2", "Pasif", "Kisi", "sifre123", domain.RoleWarehouse, false)

	h := NewLoginHandler(users, &mockAttempts{}, &mockActivity{}, mockHasher{}, &mockTokens{})

	cases := map[string]*LoginRequest{
		"olmayan kullanıcı": {FirstName: "Yok", LastName: "Kisi", Password: "sifre123"},
		"yanlış şifre":      {FirstName: "Ali", LastName: "Veli", Password: "yanlis"},
		"pasif hesap":       {FirstName: "Pasif", LastName: "Kisi", Password: "sifre123"},
	}

	for name, req := range cases {
		_, err := h.Handle(context.Background(), req)
		if !apperr.IsUnauthorized(err) {
			t.Errorf("%s: KindUnauthorized beklendi: %v", name, err)
			continue
		}
		var ae *apperr.Error
		if !errors.As(err, &ae) || ae.Code != "login.invalid" {
			t.Errorf("%s: kod login.invalid olmalı: %v", name, err)
		}
	}
}

func TestLoginFailureIsRecorded(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	attempts := &mockAttempts{}
	activity := &mockActivity{}
	h := NewLoginHandler(users, attempts, activity, mockHasher{}, &mockTokens{})

	_, _ = h.Handle(context.Background(), &LoginRequest{
		FirstName: "Ali", LastName: "Veli", Password: "yanlis",
	})

	if len(attempts.recorded) != 1 || attempts.recorded[0] {
		t.Errorf("başarısız deneme kaydedilmedi: %v", attempts.recorded)
	}
	if len(activity.actions) != 1 || activity.actions[0] != "login.failed" {
		t.Errorf("etkinlik kaydı beklenen değil: %v", activity.actions)
	}
}

func TestLoginLockout(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	// Pencere içinde sınır kadar başarısız deneme var: doğru şifreyle bile
	// giriş reddedilmeli.
	attempts := &mockAttempts{failures: lockoutMaxFails}
	activity := &mockActivity{}
	h := NewLoginHandler(users, attempts, activity, mockHasher{}, &mockTokens{})

	_, err := h.Handle(context.Background(), &LoginRequest{
		FirstName: "Ali", LastName: "Veli", Password: "sifre123",
	})
	if !apperr.IsUnauthorized(err) {
		t.Fatalf("kilitli hesap KindUnauthorized döndürmeli: %v", err)
	}

	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != "login.locked" {
		t.Errorf("kod login.locked olmalı: %v", err)
	}
	if len(activity.actions) != 1 || activity.actions[0] != "login.locked" {
		t.Errorf("kilit etkinliği kaydedilmedi: %v", activity.actions)
	}
}

func TestLoginJustUnderLockoutSucceeds(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	// Sınırın bir altı: giriş yapılabilmeli.
	attempts := &mockAttempts{failures: lockoutMaxFails - 1}
	h := NewLoginHandler(users, attempts, &mockActivity{}, mockHasher{}, &mockTokens{})

	if _, err := h.Handle(context.Background(), &LoginRequest{
		FirstName: "Ali", LastName: "Veli", Password: "sifre123",
	}); err != nil {
		t.Fatalf("sınırın altında giriş yapılabilmeliydi: %v", err)
	}
}

// --- RefreshToken ---

func TestRefreshSuccess(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	h := NewRefreshTokenHandler(users, newMockRevoked(), &mockTokens{})

	res, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"})
	if err != nil {
		t.Fatalf("yenileme başarısız: %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Error("jeton çifti dönmedi")
	}
}

func TestRefreshTokenRequired(t *testing.T) {
	h := NewRefreshTokenHandler(newMockUsers(), newMockRevoked(), &mockTokens{})

	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{}); !apperr.IsInvalid(err) {
		t.Errorf("boş jeton KindInvalid döndürmeli: %v", err)
	}
}

func TestRefreshRejectedWhenRevoked(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	revoked := newMockRevoked()
	// mockTokens.Verify jti'yi "jti-"+tokenStr olarak üretiyor.
	_ = revoked.Revoke(context.Background(), "jti-r", time.Now().Add(time.Hour))

	h := NewRefreshTokenHandler(users, revoked, &mockTokens{})

	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"}); !apperr.IsUnauthorized(err) {
		t.Errorf("iptal edilmiş jeton KindUnauthorized döndürmeli: %v", err)
	}
}

func TestRefreshRejectedWhenUserInactive(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, false)

	h := NewRefreshTokenHandler(users, newMockRevoked(), &mockTokens{})

	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"}); !apperr.IsUnauthorized(err) {
		t.Errorf("pasif kullanıcı KindUnauthorized döndürmeli: %v", err)
	}
}

func TestRefreshRejectedWhenUserGone(t *testing.T) {
	h := NewRefreshTokenHandler(newMockUsers(), newMockRevoked(), &mockTokens{})

	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"}); !apperr.IsUnauthorized(err) {
		t.Errorf("silinmiş kullanıcı KindUnauthorized döndürmeli: %v", err)
	}
}

// --- Logout ---

func TestLogoutRevokesToken(t *testing.T) {
	revoked := newMockRevoked()
	activity := &mockActivity{}
	h := NewLogoutHandler(revoked, activity, &mockTokens{})

	if _, err := h.Handle(context.Background(), &LogoutRequest{AccessToken: "a"}); err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}

	isRevoked, _ := revoked.IsRevoked(context.Background(), "jti-a")
	if !isRevoked {
		t.Error("jeton iptal listesine yazılmadı")
	}
	if len(activity.actions) != 1 || activity.actions[0] != "logout" {
		t.Errorf("çıkış etkinliği kaydedilmedi: %v", activity.actions)
	}
}

func TestLogoutTokenRequired(t *testing.T) {
	h := NewLogoutHandler(newMockRevoked(), &mockActivity{}, &mockTokens{})

	if _, err := h.Handle(context.Background(), &LogoutRequest{}); !apperr.IsInvalid(err) {
		t.Errorf("boş jeton KindInvalid döndürmeli: %v", err)
	}
}

// --- CreateUser ---

const strongPassword = "uzun-bir-sifre-123"

// asActor, isteği yapan kullanıcıyı context'e koyar (AuthMiddleware'in işi).
func asActor(id string) context.Context {
	return application.WithActor(context.Background(), domain.UserID(id))
}

// usersWithActors, admin (adm) ve yönetici (mgr) actor'ları hazır bir depo.
func usersWithActors(t *testing.T) *mockUsers {
	t.Helper()
	users := newMockUsers()
	seedUser(t, users, "adm", "Admin", "Kisi", strongPassword, domain.RoleAdmin, true)
	seedUser(t, users, "mgr", "Yonetici", "Kisi", strongPassword, domain.RoleManager, true)
	return users
}

func TestCreateUser(t *testing.T) {
	users := usersWithActors(t)
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
	})
	if err != nil {
		t.Fatalf("kullanıcı oluşturulamadı: %v", err)
	}
	if res.ID == "" {
		t.Error("kimlik üretilmedi")
	}
	if !res.Active {
		t.Error("yeni kullanıcı aktif olmalı")
	}
	// İzin verilmediyse rolün varsayılanı uygulanmalı (ADR-0038).
	if len(res.Permissions) != len(domain.DefaultPermissions(domain.RoleWarehouse)) {
		t.Errorf("varsayılan izinler uygulanmadı: %v", res.Permissions)
	}
}

func TestCreateUserExplicitPermissionsWin(t *testing.T) {
	users := usersWithActors(t)
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
		Permissions: []domain.Permission{domain.PanelOrders},
	})
	if err != nil {
		t.Fatalf("kullanıcı oluşturulamadı: %v", err)
	}
	if len(res.Permissions) != 1 || res.Permissions[0] != domain.PanelOrders {
		t.Errorf("verilen izinler korunmadı: %v", res.Permissions)
	}
}

func TestCreateUserFieldsRequired(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	_, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", Role: domain.RoleWarehouse,
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("eksik alan KindInvalid döndürmeli: %v", err)
	}
}

func TestCreateUserInvalidRole(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	_, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: "sahte_rol",
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız rol KindInvalid döndürmeli: %v", err)
	}
}

func TestCreateUserStoresNoPlaintextPassword(t *testing.T) {
	users := usersWithActors(t)
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
	})
	if err != nil {
		t.Fatalf("kullanıcı oluşturulamadı: %v", err)
	}

	// Yanıtta şifre alanı hiç yok; UserResponse böyle bir alan taşımıyor.
	// Burada doğrulanan şey depoya Credential olarak yazıldığı (ADR-0022).
	row := users.rows[domain.UserID(res.ID)]
	if row.Credential.Iterations == 0 {
		t.Error("şifre özütü yazılmadı")
	}
}

// Şifre politikası: en az 12 karakter. Karakter sayılır, bayt değil —
// Türkçe harfli 12 karakterlik şifre geçmeli.
func TestCreateUserPasswordPolicy(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	_, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Kisa", LastName: "Sifre", Password: "kisa-sifre1", Role: domain.RoleWarehouse,
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("11 karakterlik şifre KindInvalid döndürmeli: %v", err)
	}

	if _, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Tam", LastName: "Sinir", Password: "çğıöşüçğıöşü", Role: domain.RoleWarehouse,
	}); err != nil {
		t.Errorf("12 karakterlik şifre kabul edilmeli: %v", err)
	}
}

func TestCreateUserRejectsUnknownPermission(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	_, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
		Permissions: []domain.Permission{"panel.sahte"},
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız izin KindInvalid döndürmeli: %v", err)
	}
}

// Yetki yükseltme: yönetici (panel.ayarlar) admin açamaz, panel.admin veremez.
func TestCreateUserManagerCannotCreateAdmin(t *testing.T) {
	users := usersWithActors(t)
	h := NewCreateUserHandler(users, mockHasher{})

	for name, req := range map[string]*CreateUserRequest{
		"admin rolü": {FirstName: "Sahte", LastName: "Admin", Password: strongPassword,
			Role: domain.RoleAdmin},
		"panel.admin izni": {FirstName: "Sahte", LastName: "Admin", Password: strongPassword,
			Role: domain.RoleWarehouse, Permissions: []domain.Permission{domain.PanelAdmin}},
	} {
		if _, err := h.Handle(asActor("mgr"), req); !apperr.IsForbidden(err) {
			t.Errorf("%s: KindForbidden beklendi: %v", name, err)
		}
	}
	if len(users.rows) != 2 {
		t.Errorf("reddedilen istek kullanıcı yazmamalı; %d kayıt var", len(users.rows))
	}
}

func TestCreateUserManagerCanCreateStaff(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	if _, err := h.Handle(asActor("mgr"), &CreateUserRequest{
		FirstName: "Depo", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
	}); err != nil {
		t.Errorf("yönetici depo kullanıcısı açabilmeli: %v", err)
	}
}

func TestCreateUserWithoutActorDenied(t *testing.T) {
	h := NewCreateUserHandler(usersWithActors(t), mockHasher{})

	_, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("actor'suz istek KindForbidden döndürmeli: %v", err)
	}
}

func TestCreateUserInactiveActorDenied(t *testing.T) {
	users := usersWithActors(t)
	users.rows["adm"].User.Deactivate()
	h := NewCreateUserHandler(users, mockHasher{})

	_, err := h.Handle(asActor("adm"), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: strongPassword, Role: domain.RoleWarehouse,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("pasif actor KindForbidden döndürmeli: %v", err)
	}
}

// Sistem actor'ı (ilk kurulum seed'i) admin açabilir.
func TestCreateUserSystemActorCanSeedAdmin(t *testing.T) {
	h := NewCreateUserHandler(newMockUsers(), mockHasher{})

	if _, err := h.Handle(application.WithSystemActor(context.Background()), &CreateUserRequest{
		FirstName: "Ilk", LastName: "Admin", Password: strongPassword, Role: domain.RoleAdmin,
	}); err != nil {
		t.Errorf("sistem actor'ı admin açabilmeli: %v", err)
	}
}

// --- UpdateUser ---

func TestUpdateUserRole(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{
		ID: "u1", Role: domain.RoleManager,
	}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if users.rows["u1"].User.Role() != domain.RoleManager {
		t.Errorf("rol değişmedi: %s", users.rows["u1"].User.Role())
	}
}

func TestUpdateUserDeactivate(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)
	inactive := false

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{ID: "u1", Active: &inactive}); err != nil {
		t.Fatalf("pasife alınamadı: %v", err)
	}
	if users.rows["u1"].User.IsActive() {
		t.Error("kullanıcı hâlâ aktif")
	}
}

// Active nil ise aktiflik değişmemeli: "gönderilmedi" ile "false gönderildi"
// ayrı şeyler.
func TestUpdateUserNilActiveLeavesStateAlone(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{ID: "u1", Role: domain.RoleWarehouse}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if !users.rows["u1"].User.IsActive() {
		t.Error("Active gönderilmediği hâlde kullanıcı pasife alındı")
	}
}

func TestUpdateUserPermissions(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{
		ID: "u1", Permissions: []domain.Permission{domain.PanelBrands},
	}); err != nil {
		t.Fatalf("izinler güncellenemedi: %v", err)
	}
	perms := users.rows["u1"].Permissions
	if len(perms) != 1 || perms[0] != domain.PanelBrands {
		t.Errorf("izinler beklenen değil: %v", perms)
	}
}

// Rol ve izinler tek depo çağrısında (tek işlemde) yazılmalı; iki ayrı
// çağrı, ikincisi düşerse kullanıcıyı yarım güncellenmiş bırakırdı.
func TestUpdateUserWritesRoleAndPermissionsInOneCall(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{
		ID: "u1", Role: domain.RoleMarketplace, Permissions: []domain.Permission{domain.PanelBrands},
	}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if users.updateCalls != 1 {
		t.Errorf("tek depo çağrısı beklendi, %d yapıldı", users.updateCalls)
	}
	row := users.rows["u1"]
	if row.User.Role() != domain.RoleMarketplace || len(row.Permissions) != 1 {
		t.Errorf("rol ve izinler birlikte yazılmadı: %s %v", row.User.Role(), row.Permissions)
	}
}

// Boş dizi ile nil farkı: boş dizi "bütün izinleri kaldır" demek.
func TestUpdateUserEmptyPermissionsClearsThem(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{
		ID: "u1", Permissions: []domain.Permission{},
	}); err != nil {
		t.Fatalf("izinler temizlenemedi: %v", err)
	}
	if len(users.rows["u1"].Permissions) != 0 {
		t.Errorf("izinler temizlenmedi: %v", users.rows["u1"].Permissions)
	}
}

func TestUpdateUserRejectsUnknownPermission(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	_, err := h.Handle(asActor("adm"), &UpdateUserRequest{
		ID: "u1", Permissions: []domain.Permission{"panel.sahte"},
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız izin KindInvalid döndürmeli: %v", err)
	}
	if users.updateCalls != 0 {
		t.Error("reddedilen istek depoya yazmamalı")
	}
}

func TestUpdateMissingUser(t *testing.T) {
	h := NewUpdateUserHandler(usersWithActors(t))

	if _, err := h.Handle(asActor("adm"), &UpdateUserRequest{ID: "yok"}); !apperr.IsNotFound(err) {
		t.Errorf("olmayan kullanıcı KindNotFound döndürmeli: %v", err)
	}
}

// Yetki yükseltme senaryoları: yönetici (panel.ayarlar iznine sahip) kendini
// ya da başkasını admin yapamaz, panel.admin veremez, admini pasife alamaz;
// kimse kendi rolüne/aktifliğine/izinlerine dokunamaz.
func TestUpdateUserPrivilegeEscalationBlocked(t *testing.T) {
	inactive := false

	cases := []struct {
		name  string
		actor string
		req   *UpdateUserRequest
	}{
		{"yönetici kendini admin yapar", "mgr", &UpdateUserRequest{ID: "mgr", Role: domain.RoleAdmin}},
		{"yönetici kendine panel.admin verir", "mgr", &UpdateUserRequest{ID: "mgr",
			Permissions: []domain.Permission{domain.PanelAdmin}}},
		{"yönetici başkasını admin yapar", "mgr", &UpdateUserRequest{ID: "u1", Role: domain.RoleAdmin}},
		{"yönetici başkasına panel.admin verir", "mgr", &UpdateUserRequest{ID: "u1",
			Permissions: []domain.Permission{domain.PanelAdmin}}},
		{"yönetici admini pasife alır", "mgr", &UpdateUserRequest{ID: "adm", Active: &inactive}},
		{"yönetici adminin rolünü düşürür", "mgr", &UpdateUserRequest{ID: "adm", Role: domain.RoleWarehouse}},
		{"admin kendini pasife alır", "adm", &UpdateUserRequest{ID: "adm", Active: &inactive}},
		{"admin kendi rolünü düşürür", "adm", &UpdateUserRequest{ID: "adm", Role: domain.RoleManager}},
	}

	for _, c := range cases {
		users := usersWithActors(t)
		seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)
		h := NewUpdateUserHandler(users)

		_, err := h.Handle(asActor(c.actor), c.req)
		if !apperr.IsForbidden(err) {
			t.Errorf("%s: KindForbidden beklendi: %v", c.name, err)
		}
		if users.updateCalls != 0 {
			t.Errorf("%s: reddedilen istek depoya yazdı", c.name)
		}
	}
}

func TestUpdateUserManagerCanManageStaff(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)
	h := NewUpdateUserHandler(users)
	inactive := false

	if _, err := h.Handle(asActor("mgr"), &UpdateUserRequest{
		ID: "u1", Active: &inactive, Permissions: []domain.Permission{domain.PanelOrders},
	}); err != nil {
		t.Errorf("yönetici depo personelini yönetebilmeli: %v", err)
	}
}

func TestUpdateUserWithoutActorDenied(t *testing.T) {
	users := usersWithActors(t)
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)
	h := NewUpdateUserHandler(users)

	_, err := h.Handle(context.Background(), &UpdateUserRequest{ID: "u1", Role: domain.RoleManager})
	if !apperr.IsForbidden(err) {
		t.Errorf("actor'suz istek KindForbidden döndürmeli: %v", err)
	}
}

// --- Login: kilit, zamanlama ---

func TestLoginLockIsKeyedByClientIP(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	attempts := &mockAttempts{}
	h := NewLoginHandler(users, attempts, &mockActivity{}, mockHasher{}, &mockTokens{})

	ctx := application.WithClientIP(context.Background(), "10.0.0.7")
	if _, err := h.Handle(ctx, &LoginRequest{FirstName: "Ali", LastName: "Veli", Password: "sifre123"}); err != nil {
		t.Fatalf("giriş başarısız: %v", err)
	}
	if len(attempts.askedIPs) != 1 || attempts.askedIPs[0] != "10.0.0.7" {
		t.Errorf("kilit sorgusu IP ile yapılmalı: %v", attempts.askedIPs)
	}
	if len(attempts.recordIPs) != 1 || attempts.recordIPs[0] != "10.0.0.7" {
		t.Errorf("deneme IP ile kaydedilmeli: %v", attempts.recordIPs)
	}
}

// Kullanıcı yok, pasif ya da şifre yanlış: her yolda tam bir şifre
// doğrulaması yapılmalı ki yanıt süresinden kullanıcının varlığı anlaşılmasın.
func TestLoginAlwaysVerifiesPassword(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)
	seedUser(t, users, "u2", "Pasif", "Kisi", "sifre123", domain.RoleWarehouse, false)

	for name, req := range map[string]*LoginRequest{
		"olmayan kullanıcı": {FirstName: "Yok", LastName: "Kisi", Password: "sifre123"},
		"pasif hesap":       {FirstName: "Pasif", LastName: "Kisi", Password: "sifre123"},
		"yanlış şifre":      {FirstName: "Ali", LastName: "Veli", Password: "yanlis"},
	} {
		hasher := &countingHasher{}
		h := NewLoginHandler(users, &mockAttempts{}, &mockActivity{}, hasher, &mockTokens{})

		_, _ = h.Handle(context.Background(), req)
		if hasher.verifies != 1 {
			t.Errorf("%s: 1 şifre doğrulaması beklendi, %d yapıldı", name, hasher.verifies)
		}
	}
}

// --- Refresh: döndürme ve tekrar kullanım ---

func TestRefreshRotatesRefreshToken(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	revoked := newMockRevoked()
	h := NewRefreshTokenHandler(users, revoked, &mockTokens{})

	res, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"})
	if err != nil {
		t.Fatalf("yenileme başarısız: %v", err)
	}
	if res.RefreshToken == "" || res.RefreshToken == "r" {
		t.Errorf("yeni refresh jetonu dönmeli: %q", res.RefreshToken)
	}
	if ok, _ := revoked.IsRevoked(context.Background(), "jti-r"); !ok {
		t.Error("kullanılan refresh jetonu iptal edilmedi")
	}
}

// Aynı refresh jetonu ikinci kez sunulursa (çalınmış jetonun tekrar
// kullanımı) reddedilmeli.
func TestRefreshReuseRejected(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleAdmin, true)

	h := NewRefreshTokenHandler(users, newMockRevoked(), &mockTokens{})

	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"}); err != nil {
		t.Fatalf("ilk yenileme başarısız: %v", err)
	}
	if _, err := h.Handle(context.Background(), &RefreshTokenRequest{RefreshToken: "r"}); !apperr.IsUnauthorized(err) {
		t.Errorf("tekrar kullanılan refresh jetonu KindUnauthorized döndürmeli: %v", err)
	}
}

// --- Logout: refresh jetonu iptali ---

func TestLogoutRevokesRefreshToken(t *testing.T) {
	revoked := newMockRevoked()
	h := NewLogoutHandler(revoked, &mockActivity{}, &mockTokens{})

	if _, err := h.Handle(context.Background(), &LogoutRequest{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}
	for _, jti := range []string{"jti-a", "jti-r"} {
		if ok, _ := revoked.IsRevoked(context.Background(), jti); !ok {
			t.Errorf("%s iptal edilmedi", jti)
		}
	}
}

func TestLogoutRejectsForeignRefreshToken(t *testing.T) {
	revoked := newMockRevoked()
	tokens := &mockTokens{subjects: map[string]string{"r": "baska-kullanici"}}
	h := NewLogoutHandler(revoked, &mockActivity{}, tokens)

	_, err := h.Handle(context.Background(), &LogoutRequest{AccessToken: "a", RefreshToken: "r"})
	if !apperr.IsForbidden(err) {
		t.Errorf("başkasının refresh jetonu KindForbidden döndürmeli: %v", err)
	}
	if len(revoked.jtis) != 0 {
		t.Errorf("reddedilen çıkış hiçbir şey iptal etmemeli: %v", revoked.jtis)
	}
}

// Süresi dolmuş refresh jetonu zaten işe yaramaz; çıkış yine başarılı olmalı.
func TestLogoutIgnoresExpiredRefreshToken(t *testing.T) {
	revoked := newMockRevoked()
	tokens := &mockTokens{errs: map[string]error{
		"r": apperr.Unauthorized("token.expired", "oturum süresi doldu"),
	}}
	h := NewLogoutHandler(revoked, &mockActivity{}, tokens)

	if _, err := h.Handle(context.Background(), &LogoutRequest{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatalf("süresi dolmuş refresh jetonuyla çıkış başarısız: %v", err)
	}
	if ok, _ := revoked.IsRevoked(context.Background(), "jti-a"); !ok {
		t.Error("access jetonu iptal edilmedi")
	}
}
