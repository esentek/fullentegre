// ROL:     OUTBOUND PORT
//          Şifre özütleme sözleşmesi. application bu arayüzü tanımlar,
//          infrastructure pbkdf2 ile karşılar (ADR-0006, ADR-0022). application
//          crypto kütüphanesini görmez; yalnız bu sözleşmeyi bilir.
// KALIP:   Strategy (GoF, davranışsal) — özütleme algoritması arkada değişebilir.

package application

// Credential, bir şifrenin saklanabilir özüt hali: tuz, özüt ve tur sayısı
// (ADR-0022). Düz metin şifre burada yok; yalnız özüt saklanır.
type Credential struct {
	Salt       []byte
	Hash       []byte
	Iterations int
}

// PasswordHasher, şifre özütleme ve doğrulama sözleşmesi.
//
//	Hash: düz metin şifreden saklanabilir bir Credential üretir.
//	Verify: girilen düz metni saklı Credential ile sabit zamanlı karşılaştırır.
//
// Uygulaması infrastructure'da; application yalnız bu arayüzü çağırır.
type PasswordHasher interface {
	Hash(plain string) (Credential, error)
	Verify(plain string, c Credential) bool
}
