// ROL:     DRIVEN ADAPTER
//          pbkdf2 şifre özütleme testleri (ADR-0029, 1. seviye).
// KALIP:   -

package infrastructure

import (
	"bytes"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h := Pbkdf2Hasher{}

	cred, err := h.Hash("gizli-sifre")
	if err != nil {
		t.Fatalf("özütleme başarısız: %v", err)
	}
	if len(cred.Salt) == 0 || len(cred.Hash) == 0 || cred.Iterations == 0 {
		t.Fatal("credential alanları boş")
	}

	if !h.Verify("gizli-sifre", cred) {
		t.Error("doğru şifre doğrulanamadı")
	}
	if h.Verify("yanlis-sifre", cred) {
		t.Error("yanlış şifre doğrulandı")
	}
}

// Aynı şifre iki kez özütlendiğinde tuz farklı olduğu için özüt de farklı olmalı.
func TestSamePasswordProducesDifferentHash(t *testing.T) {
	h := Pbkdf2Hasher{}

	a, _ := h.Hash("ayni-sifre")
	b, _ := h.Hash("ayni-sifre")

	if bytes.Equal(a.Salt, b.Salt) {
		t.Error("iki özütlemede tuz aynı çıktı; rastgele değil")
	}
	if bytes.Equal(a.Hash, b.Hash) {
		t.Error("ayni şifre aynı özütü verdi; tuz işe yaramıyor")
	}

	// İkisi de kendi tuzuyla doğrulanmalı.
	if !h.Verify("ayni-sifre", a) || !h.Verify("ayni-sifre", b) {
		t.Error("farklı tuzlu özütlerden biri doğrulanamadı")
	}
}

// Düz metin şifre Credential'da hiçbir biçimde tutulmamalı.
func TestStoresNoPlaintextPassword(t *testing.T) {
	h := Pbkdf2Hasher{}
	cred, _ := h.Hash("acik-sifre-123")

	if bytes.Contains(cred.Hash, []byte("acik-sifre-123")) {
		t.Error("özüt içinde düz metin şifre bulundu")
	}
	if bytes.Contains(cred.Salt, []byte("acik-sifre-123")) {
		t.Error("tuz içinde düz metin şifre bulundu")
	}
}
