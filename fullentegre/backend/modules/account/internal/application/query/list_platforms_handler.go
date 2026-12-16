// ROL:     INBOUND PORT
//          "Desteklenen platformları listele" sorgusu ve handler'ı. Veritabanına
//          hiç gitmez; listeyi domain katmanından okur. Masaüstü arayüzü bağlantı
//          kartlarını bu uçtan kuruyor.
// KALIP:   Query Handler (CQRS)

package query

import (
	"context"

	"fullentegre/modules/account/internal/application"
	"fullentegre/modules/account/internal/domain"
)

// ListPlatformsRequest, girdi gerektirmez.
type ListPlatformsRequest struct{}

// ListPlatformsHandler, bağımlılığı yok: platform listesi domain'de sabit.
type ListPlatformsHandler struct{}

func NewListPlatformsHandler() *ListPlatformsHandler {
	return &ListPlatformsHandler{}
}

func (h *ListPlatformsHandler) Handle(_ context.Context, _ *ListPlatformsRequest) (*application.PlatformList, error) {
	all := domain.AllPlatforms()
	out := make(application.PlatformList, len(all))

	for i, p := range all {
		fields := p.Fields()
		outFields := make([]application.PlatformField, len(fields))
		for j, f := range fields {
			outFields[j] = application.PlatformField{
				Key:      f.Key,
				Label:    f.Label,
				Secret:   f.Secret,
				Required: f.Required,
			}
		}
		out[i] = application.PlatformInfo{
			Key:          string(p),
			Label:        platformLabel(p),
			Availability: string(p.Availability()),
			CanConnect:   p.CanConnect(),
			SalesChannel: p.IsSalesChannel(),

			ProductUpload:     p.SupportsProductUpload(),
			ProductUploadNote: p.ProductUploadNote(),
			Guide:             p.CredentialGuide(),
			Fields:            outFields,
		}
	}
	return &out, nil
}

// platformLabel, platform anahtarının arayüzde gösterilecek adı. Domain'de
// durmuyor çünkü bu bir sunum bilgisi, iş kuralı değil.
func platformLabel(p domain.Platform) string {
	labels := map[domain.Platform]string{
		domain.PlatformTrendyol:    "Trendyol",
		domain.PlatformHepsiburada: "Hepsiburada",
		domain.PlatformN11:         "N11",
		domain.PlatformPazarama:    "Pazarama",
		domain.PlatformAmazon:      "Amazon",
		domain.PlatformIdefix:      "İdefix",
		domain.PlatformPttAVM:      "PttAVM",
		domain.PlatformIdeaSoft:    "İdeaSoft",
		domain.PlatformKargonomi:   "Kargonomi",
	}
	if l, ok := labels[p]; ok {
		return l
	}
	return string(p)
}
