// ROL:     INBOUND PORT
//          İsteği yapan kullanıcının (actor) ve istemci IP'sinin handler'a
//          nasıl ulaştığının sözleşmesi. api/ katmanı bu değerleri isteğin
//          context'ine koyar, handler'lar buradan okur (ADR-0036, ADR-0038).
// KALIP:   -

package application

import (
	"context"

	"fullentegre/modules/identity/internal/domain"
	"fullentegre/pkg/apperr"
)

// Neden context: httpserver.Serve istek tipini gövde, sorgu ve yol
// parametresinden doldurur; jetondaki kullanıcı kimliğini dolduramaz. Kimlik
// istek gövdesinden de alınamaz — istemci başkasının kimliğini yazabilirdi.
// Bu yüzden api/ katmanı doğrulanmış jetondan okuduğu kimliği context'e koyar.
//
// Fiber'da c.Locals(anahtar, değer) ile konan değer, handler'a giden
// c.Context()'in Value(anahtar) çağrısından okunur; anahtarlar bu yüzden
// dışa açık tipler. Anahtar tipleri paket dışında başka hiçbir değerle
// çakışmaz (boş struct, tip kimliğiyle karşılaştırılır).

// ActorKey, isteği yapan kullanıcının context anahtarı. Değeri Actor.
type ActorKey struct{}

// ClientIPKey, istemci IP adresinin context anahtarı. Değeri string.
type ClientIPKey struct{}

// Actor, isteği yapan taraf. System true ise istek bir kullanıcıdan değil
// uygulamanın kendisinden geliyor (ilk kurulumda admin seed'i); bu durumda
// ID boştur ve yetki kuralları uygulanmaz.
type Actor struct {
	ID     domain.UserID
	System bool
}

// WithActor, context'e kullanıcı actor'ı koyar. Testler ve Fiber dışı
// çağıranlar için.
func WithActor(ctx context.Context, id domain.UserID) context.Context {
	return context.WithValue(ctx, ActorKey{}, Actor{ID: id})
}

// WithSystemActor, context'e sistem actor'ı koyar. Yalnız composition root
// (module.go) kullanır; HTTP yolundan bu değer hiçbir zaman gelmez.
func WithSystemActor(ctx context.Context) context.Context {
	return context.WithValue(ctx, ActorKey{}, Actor{System: true})
}

// ActorFrom, context'teki actor'ı okur.
func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(ActorKey{}).(Actor)
	if !ok || (!a.System && a.ID == "") {
		return Actor{}, false
	}
	return a, true
}

// WithClientIP, context'e istemci IP'sini koyar.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ClientIPKey{}, ip)
}

// ClientIPFrom, context'teki istemci IP'sini okur; yoksa boş dize.
func ClientIPFrom(ctx context.Context) string {
	ip, _ := ctx.Value(ClientIPKey{}).(string)
	return ip
}

// ResolveActor, context'teki actor'ı veritabanındaki GÜNCEL hâliyle yükler.
// Jetondaki rol eski olabilir (rol düşürülmüş, hesap pasife alınmış); yetki
// kararı her zaman depodaki kayda göre verilir.
//
// Sistem actor'ı için (nil, nil) döner: çağıran yetki kuralını atlar.
// Actor yoksa, bulunamazsa ya da pasifse Forbidden döner — kapalı başarısızlık.
func ResolveActor(ctx context.Context, users UserRepository) (*UserRow, error) {
	a, ok := ActorFrom(ctx)
	if !ok {
		return nil, apperr.Forbidden("user.no_actor", "işlemi yapan kullanıcı belirlenemedi")
	}
	if a.System {
		return nil, nil
	}
	row, err := users.FindByID(ctx, a.ID)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, apperr.Forbidden("user.actor_gone", "işlemi yapan kullanıcı bulunamadı")
		}
		return nil, err
	}
	if !row.User.IsActive() {
		return nil, apperr.Forbidden("user.actor_inactive", "hesabınız pasif")
	}
	return row, nil
}
