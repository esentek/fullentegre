// ROL:     INBOUND PORT
//          Query handler'larının birim testleri. Sahte depo (mock) ile okuma
//          davranışını doğrular (ADR-0029, 1. seviye).
// KALIP:   -

package query

import (
	"context"
	"testing"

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

func (m *mockRepo) add(id, role, title string) {
	m.addWithSellerName(id, role, title, "")
}

func (m *mockRepo) addWithSellerName(id, role, title, sellerName string) {
	p, _ := domain.NewBusinessPartner(domain.BusinessPartnerID(id), domain.BusinessPartnerRole(role),
		title, "", "", "", "", "", "", sellerName)
	m.partners[p.ID()] = p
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

func TestGetOwner(t *testing.T) {
	repo := newMockRepo()
	repo.add("p1", "owner", "Firma A.Ş.")

	resp, err := NewGetOwnerHandler(repo).Handle(context.Background(), &GetOwnerRequest{})
	if err != nil {
		t.Fatalf("firma getirilemedi: %v", err)
	}
	if resp.Title != "Firma A.Ş." || resp.Role != "owner" {
		t.Errorf("yanlış kayıt döndü: %+v", resp)
	}
}

func TestGetOwnerNotFound(t *testing.T) {
	_, err := NewGetOwnerHandler(newMockRepo()).Handle(context.Background(), &GetOwnerRequest{})
	if !apperr.IsNotFound(err) {
		t.Errorf("firma yokken KindNotFound beklenir: %v", err)
	}
}

func TestGetBusinessPartner(t *testing.T) {
	repo := newMockRepo()
	repo.add("c1", "customer", "Müşteri Ltd.")

	resp, err := NewGetBusinessPartnerHandler(repo).Handle(context.Background(), &GetBusinessPartnerRequest{ID: "c1"})
	if err != nil {
		t.Fatalf("iş ortağı getirilemedi: %v", err)
	}
	if resp.Title != "Müşteri Ltd." {
		t.Errorf("yanlış kayıt: %+v", resp)
	}
}

func TestGetBusinessPartnerNotFound(t *testing.T) {
	_, err := NewGetBusinessPartnerHandler(newMockRepo()).Handle(context.Background(), &GetBusinessPartnerRequest{ID: "yok"})
	if !apperr.IsNotFound(err) {
		t.Errorf("KindNotFound beklenir: %v", err)
	}
}

func TestListCustomersOnlyReturnsCustomers(t *testing.T) {
	repo := newMockRepo()
	repo.add("p1", "owner", "Firma")
	repo.add("c1", "customer", "Müşteri A")
	repo.add("c2", "customer", "Müşteri B")

	list, err := NewListCustomersHandler(repo).Handle(context.Background(), &ListCustomersRequest{})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}
	if len(*list) != 2 {
		t.Errorf("2 müşteri beklenirken %d döndü (owner sızmış olabilir)", len(*list))
	}
}

// --- Kanal satıcı adı ---
//
// Üç okuma ucu da aynı dönüşümü (application.ToResponse) kullanıyor ama ayrı
// ayrı sınanıyor: masaüstündeki üç form bu üç uçtan besleniyor ve biri alanı
// döndürmezse o formdaki kutu boş görünür.

func TestGetOwnerChannelSellerName(t *testing.T) {
	repo := newMockRepo()
	repo.addWithSellerName("p1", "owner", "Firma A.Ş.", "Firma Mağaza")

	resp, err := NewGetOwnerHandler(repo).Handle(context.Background(), &GetOwnerRequest{})
	if err != nil {
		t.Fatalf("firma getirilemedi: %v", err)
	}
	if resp.ChannelSellerName != "Firma Mağaza" {
		t.Errorf("sahip yanıtında ad dönmedi: %q", resp.ChannelSellerName)
	}
}

func TestGetBusinessPartnerChannelSellerName(t *testing.T) {
	repo := newMockRepo()
	repo.addWithSellerName("c1", "customer", "Müşteri Ltd.", "Acme Mağaza")

	resp, err := NewGetBusinessPartnerHandler(repo).Handle(
		context.Background(), &GetBusinessPartnerRequest{ID: "c1"})
	if err != nil {
		t.Fatalf("iş ortağı getirilemedi: %v", err)
	}
	if resp.ChannelSellerName != "Acme Mağaza" {
		t.Errorf("detay yanıtında ad dönmedi: %q", resp.ChannelSellerName)
	}
}

func TestListCustomersChannelSellerName(t *testing.T) {
	repo := newMockRepo()
	repo.addWithSellerName("c1", "customer", "Müşteri A", "Acme Mağaza")
	// Adı boş olan müşteri de listede dönmeli.
	repo.add("c2", "customer", "Müşteri B")

	list, err := NewListCustomersHandler(repo).Handle(
		context.Background(), &ListCustomersRequest{})
	if err != nil {
		t.Fatalf("listelenemedi: %v", err)
	}

	names := make(map[string]string, len(*list))
	for _, c := range *list {
		names[c.Title] = c.ChannelSellerName
	}
	if names["Müşteri A"] != "Acme Mağaza" {
		t.Errorf("listede ad dönmedi: %q", names["Müşteri A"])
	}
	if names["Müşteri B"] != "" {
		t.Errorf("boş ad boş dönmeliydi: %q", names["Müşteri B"])
	}
}
