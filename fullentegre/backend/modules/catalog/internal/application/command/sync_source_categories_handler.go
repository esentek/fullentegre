// ROL:     INBOUND PORT
//          "Pazaryeri kategori ağacını senkronla" komutu ve handler'ı.
//          Zamanlanmış iş aynı handler'ı çağırıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// SyncSourceCategoriesRequest, senkron isteği.
type SyncSourceCategoriesRequest struct {
	// Marketplace boşsa kaynak ağaç senkronlanıyor.
	Marketplace string `json:"marketplace"`
}

// SyncSourceCategoriesHandler, pazaryeri ağacını tazeler ve farkı deftere
// yazar.
type SyncSourceCategoriesHandler struct {
	tree        application.SourceCategoryRepository
	changes     application.CategoryChangeRepository
	clients     map[string]application.MarketplaceCategoryClient
	credentials application.MarketplaceCredentials
}

func NewSyncSourceCategoriesHandler(
	tree application.SourceCategoryRepository,
	changes application.CategoryChangeRepository,
	clients []application.MarketplaceCategoryClient,
	credentials application.MarketplaceCredentials,
) *SyncSourceCategoriesHandler {

	table := make(map[string]application.MarketplaceCategoryClient,
		len(clients))
	for _, i := range clients {
		table[i.Marketplace()] = i
	}
	return &SyncSourceCategoriesHandler{
		tree: tree, changes: changes, clients: table,
		credentials: credentials,
	}
}

// Marketplaces, istemcisi kurulu pazaryerlerini SABİT SIRADA verir.
//
// Sıra sabit: zamanlayıcı dört pazaryerini dolaşırken günlüğün her turda
// aynı sırada okunması, hangi pazaryerinin düştüğünü aramayı kolaylaştırıyor.
func (h *SyncSourceCategoriesHandler) Marketplaces() []string {
	var out []string
	for _, m := range domain.AllCategoryMarketplaces {
		if _, found := h.clients[m]; found {
			out = append(out, m)
		}
	}
	return out
}

// Handle, ağacı çeker, farkı hesaplar ve ikisini birlikte yazar.
//
// SIRA ÖNEMLİ: önce eski ağaç okunuyor, sonra yenisi çekiliyor, fark
// hesaplanıyor, en son ağaç değiştirilip defter yazılıyor. Ağaç önce
// değiştirilseydi karşılaştıracak eski ağaç kalmazdı.
//
// İLK ÇEKİMDE DEFTER YAZILMIYOR (ADR-0044). Eski ağaç boşsa her kategori
// "eklendi" sayılırdı ve kullanıcı ilk açılışta on binlerce satırlık bir
// değişiklik listesiyle karşılaşırdı.
func (h *SyncSourceCategoriesHandler) Handle(ctx context.Context,
	req *SyncSourceCategoriesRequest) (
	*application.CategorySyncResultResponse, error) {

	marketplace, err := validateCategoryMarketplace(req.Marketplace)
	if err != nil {
		return nil, err
	}

	client, configured := h.clients[marketplace]
	if !configured {
		return nil, domain.ErrNoCategoryClient(marketplace)
	}

	old, err := h.tree.All(ctx, marketplace)
	if err != nil {
		return nil, err
	}

	// KİMLİK YALNIZ GEREKİYORSA ÇÖZÜLÜYOR. Trendyol ucu herkese açık;
	// kimlik aranırsa hiç bağlantısı olmayan bir kurulumda Trendyol ağacı
	// da çekilemezdi (ADR-0047 §2).
	var creds map[string]string
	if client.NeedsCredentials() {
		if h.credentials == nil {
			return nil, domain.ErrNoMarketplaceConnection(marketplace)
		}
		creds, err = h.credentials.For(ctx, marketplace)
		if err != nil {
			// BAĞLANTI YOKLUĞU ÇEKİM HATASINDAN AYRI TUTULUYOR: ekran
			// ikisini ayrı yazıyor (ADR-0047 §3).
			return nil, err
		}
	}

	updated, err := client.FetchTree(ctx, creds)
	if err != nil {
		// ÇEKİM BAŞARISIZSA AĞAÇ DEĞİŞMİYOR: eldeki ağaç, hiç ağaç
		// olmamasından iyi (ADR-0044 §9).
		return nil, application.CategorySourceError(err)
	}

	firstFetch := len(old) == 0

	changes, err := domain.DiffCategoryTree(old, updated)
	if err != nil {
		return nil, err
	}

	if err := h.tree.Replace(ctx, marketplace, updated); err != nil {
		return nil, err
	}

	written := 0
	if len(changes) > 0 {
		written, err = h.changes.Append(ctx, changes)
		if err != nil {
			return nil, err
		}
	}

	return &application.CategorySyncResultResponse{
		Marketplace:   marketplace,
		CategoryCount: len(updated),
		ChangeCount:   written,
		FirstRun:      firstFetch,
	}, nil
}
