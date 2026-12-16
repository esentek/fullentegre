// ROL:     INBOUND PORT
//          "Pazaryerlerinin kategori ağaçlarında ne oldu" sorgusu ve
//          handler'ı. Pazaryeri kategori bildirimi penceresini dolduruyor
//          (ADR-0047 §3, §5, §6).
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"
	"time"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// maxReportChanges, bir pazaryeri için dönen en fazla değişiklik.
//
// SINIR VAR: ilk çekimden sonraki bir senkronda binlerce satır doğabilir
// ve pencere onları çizemez. Son yüz satır "ne oldu" sorusunu cevaplıyor.
const maxReportChanges = 100

// ListMarketplaceCategoryReportRequest, bildirim penceresi isteği.
type ListMarketplaceCategoryReportRequest struct {
	SellerID string `query:"seller_id"`
}

// ListMarketplaceCategoryReportHandler, pazaryeri başına çekim durumunu ve
// değişiklikleri döner.
type ListMarketplaceCategoryReportHandler struct {
	changes  application.CategoryChangeRepository
	runs     application.CategorySyncRunRepository
	products application.ProductRepository
}

func NewListMarketplaceCategoryReportHandler(
	changes application.CategoryChangeRepository,
	runs application.CategorySyncRunRepository,
	products application.ProductRepository,
) *ListMarketplaceCategoryReportHandler {
	return &ListMarketplaceCategoryReportHandler{
		changes: changes, runs: runs, products: products,
	}
}

// Handle, dört pazaryerinin durumunu birden döner.
//
// HER PAZARYERİ LİSTEDE, hiç çekilmemiş olan da. Listeden düşseydi
// kullanıcı o pazaryerinin ağacının hiç çekilmediğini öğrenemezdi —
// pencerenin asıl işi tam olarak bunu göstermek (ADR-0047 §3).
func (h *ListMarketplaceCategoryReportHandler) Handle(ctx context.Context,
	req *ListMarketplaceCategoryReportRequest) (
	*application.MarketplaceCategoryReportResponse, error) {

	if req.SellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	runs := map[string]domain.CategorySyncRun{}
	if h.runs != nil {
		stored, err := h.runs.All(ctx)
		if err != nil {
			return nil, err
		}
		runs = stored
	}

	response := &application.MarketplaceCategoryReportResponse{
		Marketplaces: make([]application.MarketplaceCategoryReportView, 0,
			len(domain.AllCategoryMarketplaces)),
	}

	for _, marketplace := range domain.AllCategoryMarketplaces {
		view := application.MarketplaceCategoryReportView{
			Marketplace: marketplace,
		}

		if run, found := runs[marketplace]; found {
			view.LastAttemptAt = formatMoment(run.LastAttemptAt)
			view.LastSuccessAt = formatMoment(run.LastSuccessAt)
			view.CategoryCount = run.CategoryCount
			view.Failure = run.Failure
		}

		changes, err := h.changes.ForMarketplace(ctx, marketplace,
			maxReportChanges)
		if err != nil {
			return nil, application.CategorySourceError(err)
		}

		for _, change := range changes {
			affected, err := h.products.CountBySourceCategory(ctx,
				req.SellerID, marketplace, []string{change.ExternalID})
			if err != nil {
				return nil, err
			}
			view.Changes = append(view.Changes,
				application.CategoryChangeView{
					Sequence:         change.Sequence,
					Marketplace:      change.Marketplace,
					ExternalID:       change.ExternalID,
					Kind:             string(change.Kind),
					CategoryPath:     change.CategoryPath,
					OldName:          change.OldName,
					NewName:          change.NewName,
					DetectedAt:       formatMoment(change.DetectedAt),
					AffectedProducts: affected[change.ExternalID],
				})

			// EKLENEN KATEGORİ EŞLEŞTİRME GEREKTİRİYOR: yeni gelen bir
			// kategorinin diğer pazaryerlerinde karşılığı henüz yok.
			if change.Kind == domain.CategoryAdded {
				view.AddedCount++
				response.NeedsMatching = true
			}
		}
		view.ChangeCount = len(view.Changes)
		response.TotalChanges += view.ChangeCount

		response.Marketplaces = append(response.Marketplaces, view)
	}

	return response, nil
}

// formatMoment, zamanı yanıta uygun biçime çevirir. Sıfır zaman boş
// dönüyor: "hiç olmadı" ile "1 Ocak 0001'de oldu" aynı şey değil.
func formatMoment(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.Format(time.RFC3339)
}
