// ROL:     DOMAIN
//          User aggregate. Alanlar dışa kapalı, yapıcı doğrular, durum
//          değiştiren metot hata döner (ADR-0007, ADR-0008). Dışa bağımlı değil.
// KALIP:   -

package domain

import "fullentegre/pkg/apperr"

// UserID, kullanıcının kimliği. Kimliği kod üretir (ADR-0009); domain yalnız
// tipini tanımlar, üretimi dış katmanda olur ve buraya hazır gelir. Bu yüzden
// domain üçüncü parti uuid kütüphanesini import etmez (ADR-0005).
type UserID string

// User, uygulamaya giren kişi. Satıcıya bağlı değil (tek kurulumun kendi
// çalışanları). Şifre bu aggregate'te değil; özütleme ve doğrulama
// infrastructure'da yapılır (ADR-0022).
//
// Alanlar küçük harfle başlıyor — paket dışından görünmez, dışarıdan atama
// imkânsız (ADR-0008). Değiştirmenin tek yolu aşağıdaki metotlar.
type User struct {
	id        UserID
	firstName string
	lastName  string
	role      Role
	active    bool
}

// NewUser, yeni bir kullanıcı oluşturur ve doğrular. Geçersizse nesne değil hata
// döner; bellekte hiçbir zaman geçersiz User bulunmaz (ADR-0008).
func NewUser(id UserID, firstName, lastName string, role Role) (*User, error) {
	if id == "" {
		return nil, apperr.Invalid("user.id_required", "kullanıcı kimliği boş olamaz")
	}
	if firstName == "" {
		return nil, apperr.Invalid("user.first_name_required", "ad boş olamaz")
	}
	if lastName == "" {
		return nil, apperr.Invalid("user.last_name_required", "soyad boş olamaz")
	}
	if !role.Valid() {
		return nil, apperr.Invalid("user.invalid_role", "tanımsız rol")
	}
	return &User{
		id:        id,
		firstName: firstName,
		lastName:  lastName,
		role:      role,
		active:    true, // yeni kullanıcı aktif başlar
	}, nil
}

// RehydrateUser, veritabanından okunan kaydı User'a çevirir. Doğrulama YAPMAZ,
// hata DÖNMEZ: kalıcı veri zaten bir kez doğrulanmış halde yazıldı (ADR-0008).
// Yalnız infrastructure/ içinden çağrılır; adı bunu belli ediyor ki
// application/ katmanında yanlışlıkla kullanılmasın.
func RehydrateUser(id UserID, firstName, lastName string, role Role, active bool) *User {
	return &User{
		id:        id,
		firstName: firstName,
		lastName:  lastName,
		role:      role,
		active:    active,
	}
}

// Durum değiştiren metotlar. Alanlar kapalı olduğu için değişiklik yalnız buradan.

// ChangeRole, kullanıcının rolünü değiştirir. Geçersiz rol reddedilir.
func (u *User) ChangeRole(role Role) error {
	if !role.Valid() {
		return apperr.Invalid("user.invalid_role", "tanımsız rol")
	}
	u.role = role
	return nil
}

// Deactivate, kullanıcıyı pasife alır. Pasif kullanıcı giriş yapamaz.
func (u *User) Deactivate() { u.active = false }

// Activate, kullanıcıyı yeniden aktifleştirir.
func (u *User) Activate() { u.active = true }

// Getter'lar: alanlar kapalı olduğu için okuma bu metotlarla yapılır.

func (u *User) ID() UserID        { return u.id }
func (u *User) FirstName() string { return u.firstName }
func (u *User) LastName() string  { return u.lastName }
func (u *User) Role() Role        { return u.role }
func (u *User) IsActive() bool    { return u.active }
