// ROL:     INBOUND PORT
//          Kategori kaynağından gelen hatanın kullanıcıya nasıl
//          döneceğini belirler (ADR-0044 §9).
// KALIP:   -

package application

import (
	"fullentegre/modules/catalog/internal/domain"
	"fullentegre/pkg/apperr"
)

// CategorySourceError, teknik arızayı "kaynağa ulaşılamıyor" hatasına
// çevirir; kullanıcı hatasını olduğu gibi geçirir.
//
// NEDEN AYRIM: "üst kategori seçilemez" kullanıcının düzeltebileceği bir
// şey ve olduğu gibi gösterilmeli. Bağlantı kopması ya da veritabanı
// arızası ise kullanıcının yapabileceği bir şey değil; ham teknik metni
// göstermek onu hiçbir yere götürmüyor.
//
// Hatanın YUTULMADIĞI yer önemli: ürün kaydı sırasında kategori
// okunamazsa kayıt reddediliyor, kategorisiz ürün yazılmıyor
// (ADR-0044 §9).
func CategorySourceError(err error) error {
	if err == nil {
		return nil
	}
	if apperr.IsInvalid(err) || apperr.IsNotFound(err) {
		return err
	}
	return domain.ErrCategorySourceUnreachable(err.Error())
}
