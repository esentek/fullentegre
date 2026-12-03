// ROL:     DOMAIN
//          Etkin izin hesabı ve admin muafiyeti kuralı (ADR-0038). Saf kural;
//          dışa bağımlı değil.
// KALIP:   -

package domain

// HasPermission, bir kullanıcının belirli bir panele erişip erişemediğini söyler.
//
// İki kural (ADR-0038):
//  1. Admin muaftır — role admin ise izne hiç bakılmaz, hepsine erişir.
//  2. Diğer roller için: istenen izin kullanıcının etkin izinleri arasında mı.
//
// userPerms, kullanıcının etkin panel izinleri — rol varsayılanından türetilip
// admin değişiklikleriyle güncellenmiş, kullanıcı başına saklanan küme. Bu
// fonksiyon o kümeyi hesaplamaz, yalnız sorgular; hesaplama kullanıcı
// oluşturulurken yapılır.
func HasPermission(role Role, userPerms []Permission, want Permission) bool {
	if role.IsAdmin() {
		return true
	}
	for _, p := range userPerms {
		if p == want {
			return true
		}
	}
	return false
}
