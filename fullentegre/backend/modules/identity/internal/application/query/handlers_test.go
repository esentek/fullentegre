// ROL:     INBOUND PORT
//          Query handler'larının birim testleri. Sahte depolarla okuma
//          davranışını ve izin kuralını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package query

import (
	"context"
	"testing"
	"time"

	"fullentegre/modules/identity/internal/application"
	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Sahte kullanıcı deposu ---
//
// command/ paketindeki eşiyle aynı; paketler ayrı olduğu için test yardımcısı
// paylaşılamıyor (ADR-0040'ın bedeli).

type mockUsers struct {
	rows map[domain.UserID]*application.UserRow
}

func newMockUsers() *mockUsers {
	return &mockUsers{rows: make(map[domain.UserID]*application.UserRow)}
}

func (m *mockUsers) FindByName(context.Context, string, string) (*application.UserRow, error) {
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

func (m *mockUsers) Update(context.Context, *domain.User, []domain.Permission) error { return nil }

func (m *mockUsers) List(_ context.Context) ([]*domain.User, error) {
	out := make([]*domain.User, 0, len(m.rows))
	for _, r := range m.rows {
		out = append(out, r.User)
	}
	return out, nil
}

// --- Sahte etkinlik kaydı ---
//
// List çağrısındaki limit ve offset'i saklıyor; handler'ın sayfalama
// düzeltmesini ölçmek için.

type mockActivity struct {
	entries    []application.ActivityEntry
	gotLimit   int
	gotOffset  int
	callsCount int
}

func (m *mockActivity) Log(context.Context, *domain.UserID, string, string) error { return nil }

func (m *mockActivity) List(_ context.Context, limit, offset int) ([]application.ActivityEntry, error) {
	m.gotLimit, m.gotOffset = limit, offset
	m.callsCount++
	return m.entries, nil
}

func seedUser(t *testing.T, users *mockUsers, id, firstName, lastName string, role domain.Role, perms []domain.Permission) {
	t.Helper()

	u, err := domain.NewUser(domain.UserID(id), firstName, lastName, role)
	if err != nil {
		t.Fatalf("kullanıcı kurulamadı: %v", err)
	}
	if err := users.Create(context.Background(), u, application.Credential{}, perms); err != nil {
		t.Fatalf("kullanıcı yazılamadı: %v", err)
	}
}

// --- ListUsers ---

func TestListUsers(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", domain.RoleAdmin, nil)
	seedUser(t, users, "u2", "Ayse", "Yilmaz", domain.RoleWarehouse, nil)

	h := NewListUsersHandler(users)

	list, err := h.Handle(context.Background(), &ListUsersRequest{})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(*list) != 2 {
		t.Fatalf("2 kullanıcı beklendi, %d döndü", len(*list))
	}
	for _, u := range *list {
		if u.ID == "" || u.FirstName == "" || u.Role == "" {
			t.Errorf("eksik alanlı kullanıcı: %+v", u)
		}
	}
}

func TestListUsersEmpty(t *testing.T) {
	h := NewListUsersHandler(newMockUsers())

	list, err := h.Handle(context.Background(), &ListUsersRequest{})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(*list) != 0 {
		t.Errorf("boş liste beklendi, %d döndü", len(*list))
	}
	// nil değil boş dilim dönmeli ki JSON'da null değil [] görünsün.
	if *list == nil {
		t.Error("nil dilim döndü; JSON'da null olur")
	}
}

// --- ListActivity ---

func TestListActivityDefaultPaging(t *testing.T) {
	activity := &mockActivity{}
	h := NewListActivityHandler(activity)

	// İstemci limit göndermedi: varsayılan uygulanmalı.
	if _, err := h.Handle(context.Background(), &ListActivityRequest{}); err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if activity.gotLimit != defaultActivityLimit {
		t.Errorf("varsayılan limit %d olmalı, %d geldi", defaultActivityLimit, activity.gotLimit)
	}
	if activity.gotOffset != 0 {
		t.Errorf("varsayılan offset 0 olmalı, %d geldi", activity.gotOffset)
	}
}

func TestListActivityLimitIsCapped(t *testing.T) {
	activity := &mockActivity{}
	h := NewListActivityHandler(activity)

	if _, err := h.Handle(context.Background(), &ListActivityRequest{Limit: 100_000}); err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if activity.gotLimit != maxActivityLimit {
		t.Errorf("limit %d ile sınırlanmalı, %d geldi", maxActivityLimit, activity.gotLimit)
	}
}

func TestListActivityNegativeValuesFixed(t *testing.T) {
	activity := &mockActivity{}
	h := NewListActivityHandler(activity)

	if _, err := h.Handle(context.Background(), &ListActivityRequest{Limit: -5, Offset: -10}); err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if activity.gotLimit != defaultActivityLimit || activity.gotOffset != 0 {
		t.Errorf("negatif değerler düzeltilmedi: limit=%d offset=%d",
			activity.gotLimit, activity.gotOffset)
	}
}

func TestListActivityPassesValidPaging(t *testing.T) {
	activity := &mockActivity{}
	h := NewListActivityHandler(activity)

	if _, err := h.Handle(context.Background(), &ListActivityRequest{Limit: 20, Offset: 40}); err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if activity.gotLimit != 20 || activity.gotOffset != 40 {
		t.Errorf("geçerli sayfalama değiştirildi: limit=%d offset=%d",
			activity.gotLimit, activity.gotOffset)
	}
}

func TestListActivityFormatsTime(t *testing.T) {
	at := time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC)
	actor := domain.UserID("u1")

	activity := &mockActivity{entries: []application.ActivityEntry{
		{ID: 1, At: at, ActorID: &actor, Action: "login.success", Detail: "giriş"},
		{ID: 2, At: at, ActorID: nil, Action: "login.failed", Detail: "hata"},
	}}
	h := NewListActivityHandler(activity)

	list, err := h.Handle(context.Background(), &ListActivityRequest{})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(*list) != 2 {
		t.Fatalf("2 kayıt beklendi, %d döndü", len(*list))
	}

	first := (*list)[0]
	if first.At != "2026-12-02T10:30:00Z" {
		t.Errorf("zaman biçimi yanlış: %s", first.At)
	}
	if first.ActorID == nil || *first.ActorID != "u1" {
		t.Errorf("aktör kimliği taşınmadı: %v", first.ActorID)
	}
	// Aktörsüz kayıtta alan nil kalmalı (sistem olayı).
	if (*list)[1].ActorID != nil {
		t.Error("aktörsüz kayıtta ActorID nil olmalı")
	}
}

// --- CheckPermission ---

// Admin muafiyeti depodaki güncel role göre uygulanır: admin hiç izni olmasa
// da geçer.
func TestCheckPermissionAdminFromRepo(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "a1", "Admin", "Kisi", domain.RoleAdmin, nil)
	h := NewCheckPermissionHandler(users)

	if _, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "a1", Want: domain.PanelSettings,
	}); err != nil {
		t.Errorf("admin her panele erişmeli: %v", err)
	}
}

// Jetonu admin rolüyle alınmış ama sonradan silinmiş kullanıcı geçemez.
// Eskiden admin rolü veritabanına hiç bakılmadan geçiyordu.
func TestCheckPermissionAdminGoneIsDenied(t *testing.T) {
	h := NewCheckPermissionHandler(newMockUsers())

	_, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "yok-boyle-bir-kullanici", Want: domain.PanelSettings,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("silinmiş admin KindForbidden almalı: %v", err)
	}
}

// Rolü admin'den düşürülmüş kullanıcı, eski jetonu geçerli olsa da artık
// admin muafiyetinden yararlanamaz.
func TestCheckPermissionDemotedAdminLosesExemption(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", domain.RoleWarehouse,
		[]domain.Permission{domain.PanelCatalog})
	h := NewCheckPermissionHandler(users)

	_, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "u1", Want: domain.PanelAdmin,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("rolü düşürülmüş kullanıcı KindForbidden almalı: %v", err)
	}
}

// Pasife alınmış kullanıcı, izni olsa ve jetonu geçerli olsa da geçemez.
func TestCheckPermissionInactiveDenied(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", domain.RoleAdmin, nil)
	users.rows["u1"].User.Deactivate()
	h := NewCheckPermissionHandler(users)

	_, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "u1", Want: domain.PanelCatalog,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("pasif kullanıcı KindForbidden almalı: %v", err)
	}
}

func TestCheckPermissionGranted(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", domain.RoleWarehouse,
		[]domain.Permission{domain.PanelCatalog, domain.PanelOrders})

	h := NewCheckPermissionHandler(users)

	if _, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "u1", Want: domain.PanelCatalog,
	}); err != nil {
		t.Errorf("izin verilmiş panele erişilememeli: %v", err)
	}
}

func TestCheckPermissionDenied(t *testing.T) {
	users := newMockUsers()
	seedUser(t, users, "u1", "Ali", "Veli", domain.RoleWarehouse,
		[]domain.Permission{domain.PanelCatalog})

	h := NewCheckPermissionHandler(users)

	_, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "u1", Want: domain.PanelSettings,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("izinsiz panel KindForbidden döndürmeli: %v", err)
	}
}

func TestCheckPermissionUserGone(t *testing.T) {
	h := NewCheckPermissionHandler(newMockUsers())

	_, err := h.Handle(context.Background(), &CheckPermissionRequest{
		UserID: "yok", Want: domain.PanelCatalog,
	})
	if !apperr.IsForbidden(err) {
		t.Errorf("silinmiş kullanıcı KindForbidden döndürmeli: %v", err)
	}
}
