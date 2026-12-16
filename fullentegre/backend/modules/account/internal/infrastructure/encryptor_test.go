// ROL:     DRIVEN ADAPTER
//          Encryptor birim testleri: şifrele-çöz döngüsü, yanlış anahtar reddi.
// KALIP:   -

package infrastructure_test

import (
	"bytes"
	"crypto/rand"
	"testing"

	"fullentegre/modules/account/internal/infrastructure"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("test anahtarı üretilemedi: %v", err)
	}
	return key
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := testKey(t)
	enc, err := infrastructure.NewAESEncryptor(key)
	if err != nil {
		t.Fatalf("encryptor oluşturulamadı: %v", err)
	}

	plain := []byte(`{"api_key":"test123","api_secret":"secret456"}`)
	ct, err := enc.Encrypt(plain)
	if err != nil {
		t.Fatalf("şifreleme başarısız: %v", err)
	}

	if bytes.Equal(ct, plain) {
		t.Error("şifreli metin düz metinle aynı olmamalı")
	}

	decrypted, err := enc.Decrypt(ct)
	if err != nil {
		t.Fatalf("çözme başarısız: %v", err)
	}

	if !bytes.Equal(decrypted, plain) {
		t.Error("çözülen metin orijinalle eşleşmiyor")
	}
}

func TestDecryptRejectsWrongKey(t *testing.T) {
	key1 := testKey(t)
	key2 := testKey(t)

	enc1, _ := infrastructure.NewAESEncryptor(key1)
	enc2, _ := infrastructure.NewAESEncryptor(key2)

	ct, _ := enc1.Encrypt([]byte("gizli veri"))
	_, err := enc2.Decrypt(ct)
	if err == nil {
		t.Error("yanlış anahtarla çözme başarılı olmamalı")
	}
}

func TestRejectsInvalidKeyLength(t *testing.T) {
	_, err := infrastructure.NewAESEncryptor([]byte("kisa"))
	if err == nil {
		t.Error("kısa anahtar kabul edilmemeli")
	}
}

func TestEncryptsEmptyPlaintext(t *testing.T) {
	key := testKey(t)
	enc, _ := infrastructure.NewAESEncryptor(key)

	ct, err := enc.Encrypt([]byte(""))
	if err != nil {
		t.Fatalf("boş metin şifrelenemedi: %v", err)
	}

	decrypted, err := enc.Decrypt(ct)
	if err != nil {
		t.Fatalf("boş metin çözülemedi: %v", err)
	}
	if len(decrypted) != 0 {
		t.Error("çözülen boş metin 0 uzunlukta olmalı")
	}
}
