// ROL:     DRIVEN ADAPTER
//          application/credential.go'daki PasswordHasher port'unu pbkdf2 ile
//          karşılar (ADR-0022, ADR-0039). Yalnız Go standart kütüphanesi.
// KALIP:   Strategy (GoF) — özütleme stratejisinin somut hali.

// Bu dosya şifreyi güvenli biçimde özütlüyor ve doğruluyor.
//
// Şifre asla düz metin saklanmaz. Her kullanıcıya rastgele bir "tuz" (salt)
// üretiliyor; şifre + tuz, pbkdf2 ile binlerce tur döndürülüp sabit uzunlukta
// bir özüte çevriliyor. Aynı şifre farklı tuzla farklı özüt veriyor — iki
// kullanıcının şifresi aynı olsa bile özütleri farklı görünüyor.
//
// Doğrulama: girilen şifre aynı tuz ve tur sayısıyla yeniden özütlenip saklı
// özütle karşılaştırılıyor. Karşılaştırma sabit zamanlı (crypto/subtle) —
// süre farkından şifre tahmin edilmesini engellemek için.

package infrastructure

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"

	"fullentegre/modules/identity/internal/application"
)

const (
	// pbkdf2 tur sayısı. Yüksek olması kaba kuvvet denemesini yavaşlatır
	// (OWASP'ın pbkdf2-sha256 için önerdiği mertebe).
	pbkdf2Iterations = 600_000
	saltLength       = 16 // 128 bit tuz
	keyLength        = 32 // 256 bit özüt
)

// Pbkdf2Hasher, PasswordHasher port'unun pbkdf2 ile somut hali.
// Alansız bir struct; davranışı sabit, bağımlılığı yok.
type Pbkdf2Hasher struct{}

// Hash, düz metin şifreden saklanabilir bir Credential üretir.
func (Pbkdf2Hasher) Hash(plain string) (application.Credential, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return application.Credential{}, fmt.Errorf("tuz üretilemedi: %w", err)
	}

	key, err := pbkdf2.Key(sha256.New, plain, salt, pbkdf2Iterations, keyLength)
	if err != nil {
		return application.Credential{}, fmt.Errorf("şifre özütlenemedi: %w", err)
	}

	return application.Credential{
		Salt:       salt,
		Hash:       key,
		Iterations: pbkdf2Iterations,
	}, nil
}

// Verify, girilen düz metni saklı Credential ile karşılaştırır. Aynı tuz ve tur
// sayısıyla yeniden özütleyip sabit zamanlı karşılaştırma yapar.
func (Pbkdf2Hasher) Verify(plain string, c application.Credential) bool {
	key, err := pbkdf2.Key(sha256.New, plain, c.Salt, c.Iterations, len(c.Hash))
	if err != nil {
		return false
	}
	// subtle.ConstantTimeCompare: eşitse 1, değilse 0. Sabit zamanlı olması
	// önemli — normal karşılaştırma ilk farklı baytta durur ve geçen süreden
	// şifre bilgisi sızabilir.
	return subtle.ConstantTimeCompare(key, c.Hash) == 1
}
