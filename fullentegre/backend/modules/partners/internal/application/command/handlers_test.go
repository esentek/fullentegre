// ROL:     INBOUND PORT
//          Command handler'larının birim testleri. Sahte depo (mock) ile iş
//          kurallarını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package command

import (
	"context"
	"testing"

	"fullentegre/modules/partners/internal/application"
	"fullentegre/modules/partners/internal/domain"
	"fullentegre/pkg/apperr"
)

// --- Sahte depo (application.BusinessPartnerRepository'yi karşılar) ---

type mockRepo struct {
	partners map[domain.BusinessPartnerID]*domain.BusinessPartner
}

func newMockRepo() *mockRepo {
	return &mockRepo{partners: make(map[domain.BusinessPartnerID]*domain.BusinessPartner)}
}

func (m *mockRepo) Create(_ context.Context, p *domain.BusinessPartner) error {
	m.partners[p.ID()] = p
	return nil
}

func (m *mockRepo) FindByID(_ context.Context, id domain.BusinessPartnerID) (*domain.BusinessPartner, error) {
	p, ok := m.partners[id]
	if !ok {
		return nil, apperr.NotFound("business_partner.not_found", "iş ortağı bulunamadı")
	}
	return p, nil
}

func (m *mockRepo) FindOwner(_ context.Context) (*domain.BusinessPartner, error) {
	for _, p := range m.partners {
		if p.Role().IsOwner() {
			return p, nil
		}
	}
	return nil, apperr.NotFound("business_partner.owner_not_found", "firma kaydı bulunamadı")
}

func (m *mockRepo) List(_ context.Context, role domain.BusinessPartnerRole) ([]*domain.BusinessPartner, error) {
	var result []*domain.BusinessPartner
	for _, p := range m.partners {
		if p.Role() == role {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockRepo) Update(_ context.Context, p *domain.BusinessPartner) error {
	m.partners[p.ID()] = p
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id domain.BusinessPartnerID) error {
	delete(m.partners, id)
	return nil
}

func (m *mockRepo) ExistsByTaxNumber(_ context.Context, taxNumber string) (bool, error) {
	for _, p := range m.partners {
		if p.TaxNumber() == taxNumber {
			return true, nil
		}
	}
	return false, nil
}

// ExistsByChannelSellerName, kanal satıcı adının başka bir kayıtta kullanılıp
// kullanılmadığını söyler. excludeID verilen kayıt saymaz: güncellemede
// kaydın kendi adı çakışma değildir.
func (m *mockRepo) ExistsByChannelSellerName(
	_ context.Context, name string, excludeID domain.BusinessPartnerID,
) (bool, error) {
	if name == "" {
		return false, nil
	}
	for _, p := range m.partners {
		if p.ID() != excludeID && p.ChannelSellerName() == name {
			return true, nil
		}
	}
	return false, nil
}

// --- Testler ---

func TestCreateOwner(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())

	resp, err := h.Handle(context.Background(), &CreateBusinessPartnerRequest{
		Role: "owner", Title: "Firma A.Ş.", TaxOffice: "Ankara VD", TaxNumber: "111",
	})
	if err != nil {
		t.Fatalf("sahip oluşturulamadı: %v", err)
	}
	if resp.Role != "owner" {
		t.Error("oluşturulan iş ortağı owner rolünde olmalı")
	}
}

func TestSecondOwnerRejected(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())
	ctx := context.Background()

	_, _ = h.Handle(ctx, &CreateBusinessPartnerRequest{Role: "owner", Title: "Firma"})
	_, err := h.Handle(ctx, &CreateBusinessPartnerRequest{Role: "owner", Title: "İkinci Firma"})
	if err == nil {
		t.Fatal("ikinci sahip oluşturulabilmemeli")
	}
	if !apperr.IsConflict(err) {
		t.Errorf("KindConflict beklenirken: %v", err)
	}
}

func TestDuplicateTaxNumber(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())
	ctx := context.Background()

	_, _ = h.Handle(ctx, &CreateBusinessPartnerRequest{Role: "customer", Title: "A", TaxNumber: "222"})
	_, err := h.Handle(ctx, &CreateBusinessPartnerRequest{Role: "customer", Title: "B", TaxNumber: "222"})
	if !apperr.IsConflict(err) {
		t.Errorf("aynı vergi no KindConflict döndürmeli: %v", err)
	}
}

func TestTitleRequired(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())

	_, err := h.Handle(context.Background(), &CreateBusinessPartnerRequest{Role: "customer"})
	if !apperr.IsInvalid(err) {
		t.Errorf("boş unvan KindInvalid döndürmeli: %v", err)
	}
}

func TestUpdateBusinessPartner(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	update := NewUpdateBusinessPartnerHandler(repo)
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{Role: "customer", Title: "Eski"})
	updated, err := update.Handle(ctx, &UpdateBusinessPartnerRequest{ID: created.ID, Title: "Yeni"})
	if err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if updated.Title != "Yeni" {
		t.Errorf("unvan güncellenmedi: %s", updated.Title)
	}
}

func TestDeactivate(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	deactivate := NewDeactivateBusinessPartnerHandler(repo)
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{Role: "customer", Title: "Müşteri"})
	if _, err := deactivate.Handle(ctx, &DeactivateBusinessPartnerRequest{ID: created.ID}); err != nil {
		t.Fatalf("pasife alınamadı: %v", err)
	}
	p, _ := repo.FindByID(ctx, domain.BusinessPartnerID(created.ID))
	if p.IsActive() {
		t.Error("pasife alındıktan sonra hâlâ aktif")
	}
}

func TestOwnerCannotBeDeactivated(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	deactivate := NewDeactivateBusinessPartnerHandler(repo)
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{Role: "owner", Title: "Firma"})
	_, err := deactivate.Handle(ctx, &DeactivateBusinessPartnerRequest{ID: created.ID})
	if !apperr.IsInvalid(err) {
		t.Errorf("firma pasife alınamamalı: %v", err)
	}
}

func TestOwnerCannotBeDeleted(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	del := NewDeleteBusinessPartnerHandler(repo, &fakeConnections{})
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{Role: "owner", Title: "Firma"})
	_, err := del.Handle(ctx, &DeleteBusinessPartnerRequest{ID: created.ID})
	if !apperr.IsInvalid(err) {
		t.Errorf("firma kaydı silinememeli: %v", err)
	}
}

func TestDeleteCustomer(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	del := NewDeleteBusinessPartnerHandler(repo, &fakeConnections{})
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{Role: "customer", Title: "Müşteri"})
	if _, err := del.Handle(ctx, &DeleteBusinessPartnerRequest{ID: created.ID}); err != nil {
		t.Fatalf("müşteri silinemedi: %v", err)
	}
	if _, err := repo.FindByID(ctx, domain.BusinessPartnerID(created.ID)); !apperr.IsNotFound(err) {
		t.Error("silinen müşteri hâlâ depoda")
	}
}

// --- Kanal satıcı adı ---

func TestCreateChannelSellerName(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())

	resp, err := h.Handle(context.Background(), &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Acme Ltd.", ChannelSellerName: "Acme Mağaza",
	})
	if err != nil {
		t.Fatalf("ad ile oluşturulamadı: %v", err)
	}
	if resp.ChannelSellerName != "Acme Mağaza" {
		t.Errorf("ad yanıtta dönmedi: %q", resp.ChannelSellerName)
	}
}

// Senaryo: kanalda mağazası olmayan müşteri. İki kayıt da adı boş bırakabiliyor.
func TestCreateChannelSellerNameCanBeEmpty(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())
	ctx := context.Background()

	if _, err := h.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri A",
	}); err != nil {
		t.Fatalf("boş ad reddedildi: %v", err)
	}
	if _, err := h.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri B",
	}); err != nil {
		t.Fatalf("ikinci boş ad reddedildi: %v", err)
	}
}

func TestCreateDuplicateChannelSellerName(t *testing.T) {
	h := NewCreateBusinessPartnerHandler(newMockRepo())
	ctx := context.Background()

	_, _ = h.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri A", ChannelSellerName: "Acme Mağaza",
	})
	_, err := h.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri B", ChannelSellerName: "Acme Mağaza",
	})
	if !apperr.IsConflict(err) {
		t.Errorf("aynı ad KindConflict döndürmeli: %v", err)
	}
}

func TestUpdateChannelSellerName(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	update := NewUpdateBusinessPartnerHandler(repo)
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Acme",
	})
	updated, err := update.Handle(ctx, &UpdateBusinessPartnerRequest{
		ID: created.ID, Title: "Acme", ChannelSellerName: "Acme Mağaza",
	})
	if err != nil {
		t.Fatalf("ad eklenemedi: %v", err)
	}
	if updated.ChannelSellerName != "Acme Mağaza" {
		t.Errorf("ad güncellenmedi: %q", updated.ChannelSellerName)
	}

	// Boşaltma geçerli bir güncelleme.
	cleared, err := update.Handle(ctx, &UpdateBusinessPartnerRequest{
		ID: created.ID, Title: "Acme",
	})
	if err != nil {
		t.Fatalf("ad boşaltılamadı: %v", err)
	}
	if cleared.ChannelSellerName != "" {
		t.Errorf("ad boşaltılmadı: %q", cleared.ChannelSellerName)
	}
}

// Senaryo: kullanıcı adresi düzeltiyor, adı aynı bırakıyor. Kaydın kendi adı
// çakışma sayılmamalı — yoksa adres bile değiştirilemez.
func TestUpdateOwnChannelSellerNameIsNotConflict(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	update := NewUpdateBusinessPartnerHandler(repo)
	ctx := context.Background()

	created, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Acme", ChannelSellerName: "Acme Mağaza",
	})
	updated, err := update.Handle(ctx, &UpdateBusinessPartnerRequest{
		ID: created.ID, Title: "Acme", Address: "Yeni Adres",
		ChannelSellerName: "Acme Mağaza",
	})
	if err != nil {
		t.Fatalf("kaydın kendi adı çakışma sayıldı: %v", err)
	}
	if updated.Address != "Yeni Adres" {
		t.Error("adres güncellenmedi")
	}
}

func TestUpdateRejectsChannelSellerNameTakenByAnother(t *testing.T) {
	repo := newMockRepo()
	create := NewCreateBusinessPartnerHandler(repo)
	update := NewUpdateBusinessPartnerHandler(repo)
	ctx := context.Background()

	_, _ = create.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri A", ChannelSellerName: "Acme Mağaza",
	})
	other, _ := create.Handle(ctx, &CreateBusinessPartnerRequest{
		Role: "customer", Title: "Müşteri B",
	})

	_, err := update.Handle(ctx, &UpdateBusinessPartnerRequest{
		ID: other.ID, Title: "Müşteri B", ChannelSellerName: "Acme Mağaza",
	})
	if !apperr.IsConflict(err) {
		t.Errorf("başkasının adı KindConflict döndürmeli: %v", err)
	}
}

// --- Bağlantısı duran iş ortağının silinmesi ---

// fakeConnections, application.ConnectionChecker'ı karşılar.
type fakeConnections struct {
	with map[string]bool
	err  error
}

func (f *fakeConnections) HasConnections(_ context.Context, id string) (bool, error) {
	return f.with[id], f.err
}

// Pazaryeri bağlantısı duran iş ortağı silinemez: bağlantının şifreli kimlik
// bilgisi sahipsiz kalırdı. Conflict döner ve kayıt yerinde kalır.
func TestDeleteRefusedWhenPartnerHasConnections(t *testing.T) {
	repo := newMockRepo()
	ctx := context.Background()
	created, _ := NewCreateBusinessPartnerHandler(repo).Handle(ctx,
		&CreateBusinessPartnerRequest{Role: "customer", Title: "Müşteri"})

	conns := &fakeConnections{with: map[string]bool{created.ID: true}}
	_, err := NewDeleteBusinessPartnerHandler(repo, conns).Handle(ctx,
		&DeleteBusinessPartnerRequest{ID: created.ID})
	if !apperr.IsConflict(err) {
		t.Errorf("bağlantısı olan iş ortağı için Conflict beklenir: %v", err)
	}
	if _, err := repo.FindByID(ctx, domain.BusinessPartnerID(created.ID)); err != nil {
		t.Error("silme reddedildiyse kayıt yerinde kalmalı")
	}
}

// Bağlantı sorusu cevaplanamazsa ya da denetleyici kurulmamışsa silme
// yapılmaz (güvenli taraf).
func TestDeleteFailsClosedWithoutConnectionAnswer(t *testing.T) {
	ctx := context.Background()
	for name, checker := range map[string]application.ConnectionChecker{
		"hata":       &fakeConnections{err: apperr.Invalid("test.down", "okunamadı")},
		"kurulmamış": nil,
	} {
		t.Run(name, func(t *testing.T) {
			repo := newMockRepo()
			created, _ := NewCreateBusinessPartnerHandler(repo).Handle(ctx,
				&CreateBusinessPartnerRequest{Role: "customer", Title: "Müşteri"})

			if _, err := NewDeleteBusinessPartnerHandler(repo, checker).Handle(ctx,
				&DeleteBusinessPartnerRequest{ID: created.ID}); err == nil {
				t.Error("bağlantı bilinmeden silme yapılmamalı")
			}
			if _, err := repo.FindByID(ctx, domain.BusinessPartnerID(created.ID)); err != nil {
				t.Error("kayıt yerinde kalmalı")
			}
		})
	}
}
