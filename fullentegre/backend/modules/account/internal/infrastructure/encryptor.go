// ROL:     DRIVEN ADAPTER
//          application/port.go'daki Encryptor port'unu AES-256-GCM ile
//          karşılar (ADR-0022). Anahtar ENCRYPTION_KEY ortam değişkeninden
//          gelir; 32 bayt olmalı.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// formatV1, kayda bağlı (AAD'li) şifreli metnin ilk baytı.
//
// İki biçim var:
//
//	eski  : nonce (12) + ciphertext            — AAD'siz şifrelenmiş
//	v1    : 0x01 + nonce (12) + ciphertext     — AAD ile şifrelenmiş
//
// AAD (ek doğrulanan veri) şifreli metni sahibine bağlıyor: bir kaydın
// şifreli baytları başka bir kayda kopyalanırsa çözme başarısız olur.
// Sürüm baytı, eski kayıtları yeni biçimden ayırmak için.
const formatV1 byte = 0x01

// AESEncryptor, AES-256-GCM şifreleme/çözme uygulaması.
type AESEncryptor struct {
	key []byte // 32 bayt
}

// NewAESEncryptor, verilen anahtarla bir şifreleyici oluşturur. Anahtar 32 bayt
// (256 bit) olmalı.
func NewAESEncryptor(key []byte) (*AESEncryptor, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("şifreleme anahtarı 32 bayt olmalı, %d bayt verildi", len(key))
	}
	return &AESEncryptor{key: key}, nil
}

func (e *AESEncryptor) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("AES cipher oluşturulamadı: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("GCM oluşturulamadı: %w", err)
	}
	return gcm, nil
}

// Encrypt, düz metni AES-256-GCM ile, aad'ye bağlı olarak şifreler.
// Çıktı her zaman v1 biçiminde: 0x01 + nonce + ciphertext.
func (e *AESEncryptor) Encrypt(plaintext, aad []byte) ([]byte, error) {
	gcm, err := e.gcm()
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce üretilemedi: %w", err)
	}

	out := make([]byte, 0, 1+len(nonce)+len(plaintext)+gcm.Overhead())
	out = append(out, formatV1)
	out = append(out, nonce...)
	return gcm.Seal(out, nonce, plaintext, aad), nil
}

// Decrypt, şifreli metni çözer.
//
// Önce v1 biçimi (aad ile) denenir. Olmazsa eski, AAD'siz biçim denenir ve
// legacy=true döner: çağıran bir sonraki yazımda kaydı yeniden şifrelemeli.
// v1 biçimindeki bir metin eski yoldan açılamaz (nonce kayar, doğrulama
// düşer); dolayısıyla başka kayda kopyalanmış yeni bir metin geri dönüşle
// de çözülemez.
func (e *AESEncryptor) Decrypt(ciphertext, aad []byte) ([]byte, bool, error) {
	gcm, err := e.gcm()
	if err != nil {
		return nil, false, err
	}
	nonceSize := gcm.NonceSize()

	if len(ciphertext) > 1+nonceSize && ciphertext[0] == formatV1 {
		body := ciphertext[1:]
		nonce, ct := body[:nonceSize], body[nonceSize:]
		if plain, err := gcm.Open(nil, nonce, ct, aad); err == nil {
			return plain, false, nil
		}
	}

	// Eski biçim: AAD'siz şifrelenmiş kayıt.
	if len(ciphertext) < nonceSize {
		return nil, false, fmt.Errorf("şifreli metin çok kısa")
	}
	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, false, fmt.Errorf("şifre çözülemedi: %w", err)
	}
	return plain, true, nil
}
