// ROL:     INBOUND PORT
//          Command handler'larının birim testleri. Sahte depo, sahte özütleyici
//          ve sahte jeton üreticisi ile iş kurallarını doğrular (ADR-0029,
//          1. seviye). Veritabanı ve gerçek JWT yok.
// KALIP:   -

package command

import (
	"context"
	"errors"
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
	rows      map[domain.UserID]*application.UserRow
	updateErr error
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

func (m *mockUsers) Update(_ context.Context, u *domain.User) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if r, ok := m.rows[u.ID()]; ok {
		r.User = u
	}
	return nil
}

func (m *mockUsers) UpdatePermissions(_ context.Context, id domain.UserID, perms []domain.Permission) error {
	if r, ok := m.rows[id]; ok {
		r.Permissions = perms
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

func (m *mockRevoked) DeleteExpired(context.Context) (int64, error) { return 0, nil }

// --- Sahte giriş denemesi deposu ---

type mockAttempts struct {
	failures int // RecentFailures'ın döndüreceği sayı
	recorded []bool
}

func (m *mockAttempts) Record(_ context.Context, _, _ string, succeeded bool) error {
	m.recorded = append(m.recorded, succeeded)
	return nil
}

func (m *mockAttempts) RecentFailures(context.Context, string, string, time.Time) (int, error) {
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

// --- Sahte jeton üreticisi ---

type mockTokens struct {
	verifyErr error
	issued    int
}

func (m *mockTokens) IssueAccess(userID, _ string) (token.Issued, error) {
	m.issued++
	return token.Issued{Token: "access-" + userID, JTI: "jti-access-" + userID,
		ExpiresAt: time.Now().Add(15 * time.Minute)}, nil
}

func (m *mockTokens) IssueRefresh(userID string) (token.Issued, error) {
	m.issued++
	return token.Issued{Token: "refresh-" + userID, JTI: "jti-refresh-" + userID,
		ExpiresAt: time.Now().Add(168 * time.Hour)}, nil
}

func (m *mockTokens) Verify(tokenStr string, _ token.Type) (*token.Claims, error) {
	if m.verifyErr != nil {
		return nil, m.verifyErr
	}
	return &token.Claims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "u1",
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
	if res.AccessToken == "" {
		t.Error("access jetonu dönmedi")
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

func TestCreateUser(t *testing.T) {
	users := newMockUsers()
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: "sifre123", Role: domain.RoleWarehouse,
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
	users := newMockUsers()
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: "sifre123", Role: domain.RoleWarehouse,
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
	h := NewCreateUserHandler(newMockUsers(), mockHasher{})

	_, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", Role: domain.RoleWarehouse,
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("eksik alan KindInvalid döndürmeli: %v", err)
	}
}

func TestCreateUserInvalidRole(t *testing.T) {
	h := NewCreateUserHandler(newMockUsers(), mockHasher{})

	_, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: "sifre123", Role: "sahte_rol",
	})
	if !apperr.IsInvalid(err) {
		t.Errorf("tanımsız rol KindInvalid döndürmeli: %v", err)
	}
}

func TestCreateUserStoresNoPlaintextPassword(t *testing.T) {
	users := newMockUsers()
	h := NewCreateUserHandler(users, mockHasher{})

	res, err := h.Handle(context.Background(), &CreateUserRequest{
		FirstName: "Yeni", LastName: "Kisi", Password: "sifre123", Role: domain.RoleWarehouse,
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

// --- UpdateUser ---

func TestUpdateUserRole(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{
		ID: "u1", Role: domain.RoleManager,
	}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if users.rows["u1"].User.Role() != domain.RoleManager {
		t.Errorf("rol değişmedi: %s", users.rows["u1"].User.Role())
	}
}

func TestUpdateUserDeactivate(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)
	inactive := false

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{ID: "u1", Active: &inactive}); err != nil {
		t.Fatalf("pasife alınamadı: %v", err)
	}
	if users.rows["u1"].User.IsActive() {
		t.Error("kullanıcı hâlâ aktif")
	}
}

// Active nil ise aktiflik değişmemeli: "gönderilmedi" ile "false gönderildi"
// ayrı şeyler.
func TestUpdateUserNilActiveLeavesStateAlone(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{ID: "u1", Role: domain.RoleWarehouse}); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if !users.rows["u1"].User.IsActive() {
		t.Error("Active gönderilmediği hâlde kullanıcı pasife alındı")
	}
}

func TestUpdateUserPermissions(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{
		ID: "u1", Permissions: []domain.Permission{domain.PanelBrands},
	}); err != nil {
		t.Fatalf("izinler güncellenemedi: %v", err)
	}
	perms := users.rows["u1"].Permissions
	if len(perms) != 1 || perms[0] != domain.PanelBrands {
		t.Errorf("izinler beklenen değil: %v", perms)
	}
}

// Boş dizi ile nil farkı: boş dizi "bütün izinleri kaldır" demek.
func TestUpdateUserEmptyPermissionsClearsThem(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", "sifre123", domain.RoleWarehouse, true)

	h := NewUpdateUserHandler(users)

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{
		ID: "u1", Permissions: []domain.Permission{},
	}); err != nil {
		t.Fatalf("izinler temizlenemedi: %v", err)
	}
	if len(users.rows["u1"].Permissions) != 0 {
		t.Errorf("izinler temizlenmedi: %v", users.rows["u1"].Permissions)
	}
}

func TestUpdateMissingUser(t *testing.T) {
	h := NewUpdateUserHandler(newMockUsers())

	if _, err := h.Handle(context.Background(), &UpdateUserRequest{ID: "yok"}); !apperr.IsNotFound(err) {
		t.Errorf("olmayan kullanıcı KindNotFound döndürmeli: %v", err)
	}
}
