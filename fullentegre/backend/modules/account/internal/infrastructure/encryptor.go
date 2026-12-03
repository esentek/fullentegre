// ROL:     DRIVEN ADAPTER
//          application/ports.go'daki Encryptor port'unu AES-256-GCM ile
//          karşılar (ADR-0022). Anahtar SIFRELEME_ANAHTARI ortam değişkeninden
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

// Encrypt, düz metni AES-256-GCM ile şifreler. Çıktı: nonce (12 bayt) + ciphertext.
func (e *AESEncryptor) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("AES cipher oluşturulamadı: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("GCM oluşturulamadı: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce üretilemedi: %w", err)
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt, AES-256-GCM şifreli metni çözer. Girdi: nonce (12 bayt) + ciphertext.
func (e *AESEncryptor) Decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("AES cipher oluşturulamadı: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("GCM oluşturulamadı: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("şifreli metin çok kısa")
	}

	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("şifre çözülemedi: %w", err)
	}
	return plaintext, nil
}
