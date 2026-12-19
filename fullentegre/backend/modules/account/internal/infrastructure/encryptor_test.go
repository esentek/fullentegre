// ROL:     DRIVEN ADAPTER
//          Encryptor birim testleri: şifrele-çöz döngüsü, yanlış anahtar ve
//          yanlış kayıt (AAD) reddi, eski AAD'siz biçimden okuma.
// KALIP:   -

package infrastructure_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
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

var aadA = []byte("account.platform_connection:c1:p1")

func TestEncryptDecryptRoundTrip(t *testing.T) {
	enc, err := infrastructure.NewAESEncryptor(testKey(t))
	if err != nil {
		t.Fatalf("encryptor oluşturulamadı: %v", err)
	}

	plain := []byte(`{"api_key":"test123","api_secret":"secret456"}`)
	ct, err := enc.Encrypt(plain, aadA)
	if err != nil {
		t.Fatalf("şifreleme başarısız: %v", err)
	}
	if bytes.Contains(ct, plain) {
		t.Error("şifreli metin düz metni içermemeli")
	}
	if ct[0] != 0x01 {
		t.Errorf("yeni biçim sürüm baytıyla başlamalı: %x", ct[0])
	}

	decrypted, legacy, err := enc.Decrypt(ct, aadA)
	if err != nil {
		t.Fatalf("çözme başarısız: %v", err)
	}
	if legacy {
		t.Error("yeni biçim eski sayılmamalı")
	}
	if !bytes.Equal(decrypted, plain) {
		t.Error("çözülen metin orijinalle eşleşmiyor")
	}
}

// Şifreli metin başka bir kayda (farklı AAD) taşınırsa çözülmemeli; eski
// biçime geri dönüş yolu da bunu açmamalı.
func TestDecryptRejectsOtherRecordsAAD(t *testing.T) {
	enc, _ := infrastructure.NewAESEncryptor(testKey(t))

	ct, _ := enc.Encrypt([]byte("gizli veri"), aadA)
	if _, _, err := enc.Decrypt(ct, []byte("account.platform_connection:c2:p2")); err == nil {
		t.Error("başka kaydın AAD'siyle çözme başarılı olmamalı")
	}
	if _, _, err := enc.Decrypt(ct, nil); err == nil {
		t.Error("AAD'siz çözme başarılı olmamalı")
	}
}

// Eski kayıtlar AAD'siz ve sürüm baytsız yazılmıştı: nonce + ciphertext.
// Okunabilmeli ve legacy=true dönmeli ki çağıran yeniden şifrelesin.
func TestDecryptReadsLegacyFormat(t *testing.T) {
	key := testKey(t)
	enc, _ := infrastructure.NewAESEncryptor(key)

	plain := []byte(`{"token":"eski"}`)
	legacyCT := legacySeal(t, key, plain)

	got, legacy, err := enc.Decrypt(legacyCT, aadA)
	if err != nil {
		t.Fatalf("eski biçim okunamadı: %v", err)
	}
	if !legacy {
		t.Error("eski biçim legacy=true döndürmeli")
	}
	if !bytes.Equal(got, plain) {
		t.Error("eski biçim yanlış çözüldü")
	}
}

// Eski biçimin nonce'u tesadüfen sürüm baytıyla başlasa da okunabilmeli.
func TestDecryptReadsLegacyFormatStartingWithVersionByte(t *testing.T) {
	key := testKey(t)
	enc, _ := infrastructure.NewAESEncryptor(key)
	plain := []byte(`{"token":"eski"}`)

	var legacyCT []byte
	for i := 0; i < 10000; i++ {
		ct := legacySeal(t, key, plain)
		if ct[0] == 0x01 {
			legacyCT = ct
			break
		}
	}
	if legacyCT == nil {
		t.Skip("0x01 ile başlayan nonce üretilemedi")
	}

	got, legacy, err := enc.Decrypt(legacyCT, aadA)
	if err != nil || !legacy || !bytes.Equal(got, plain) {
		t.Errorf("eski biçim okunamadı: legacy=%v err=%v", legacy, err)
	}
}

func legacySeal(t *testing.T, key, plain []byte) []byte {
	t.Helper()
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		t.Fatal(err)
	}
	return gcm.Seal(nonce, nonce, plain, nil)
}

func TestDecryptRejectsWrongKey(t *testing.T) {
	enc1, _ := infrastructure.NewAESEncryptor(testKey(t))
	enc2, _ := infrastructure.NewAESEncryptor(testKey(t))

	ct, _ := enc1.Encrypt([]byte("gizli veri"), aadA)
	if _, _, err := enc2.Decrypt(ct, aadA); err == nil {
		t.Error("yanlış anahtarla çözme başarılı olmamalı")
	}
}

func TestRejectsInvalidKeyLength(t *testing.T) {
	if _, err := infrastructure.NewAESEncryptor([]byte("kisa")); err == nil {
		t.Error("kısa anahtar kabul edilmemeli")
	}
}

func TestEncryptsEmptyPlaintext(t *testing.T) {
	enc, _ := infrastructure.NewAESEncryptor(testKey(t))

	ct, err := enc.Encrypt([]byte(""), aadA)
	if err != nil {
		t.Fatalf("boş metin şifrelenemedi: %v", err)
	}
	decrypted, _, err := enc.Decrypt(ct, aadA)
	if err != nil {
		t.Fatalf("boş metin çözülemedi: %v", err)
	}
	if len(decrypted) != 0 {
		t.Error("çözülen boş metin 0 uzunlukta olmalı")
	}
}
