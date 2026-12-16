// ROL:     DRIVEN ADAPTER
//          Hata mesajlarından bağlantı dizesini ve şifresini temizler.
//          Hiçbir kimlik bilgisi log'a yazılmaz (ADR-0036).
// KALIP:   Decorator (GoF, yapısal) — hatayı sarıp içeriğini süzüyor.

// Bu dosya hata mesajlarından şifreleri temizliyor.
//
// Veritabanına bağlanırken bir hata olursa, Go kütüphanesi (pgx) bazen hata
// mesajının içine bağlantı adresini olduğu gibi koyuyor:
//   "bağlanamadı: postgres://kullanici:SIFRE123@sunucu:5432/veritabani"
//
// Bu mesaj log'a yazılırsa şifre log dosyasında kalıcı hale geliyor. Log
// dosyasını gören herkes şifreyi öğrenmiş oluyor. Bu büyük bir güvenlik açığı.
//
// Bu dosyadaki redact() fonksiyonu hata mesajını alıp içindeki şifreyi ve
// bağlantı adresini **** ile değiştiriyor. migrate.go bu fonksiyonu her
// veritabanı hatasında kullanıyor.

package database

import (
	"errors"
	"net/url"
	"strings"
)

// redact: hata mesajındaki şifreyi ve bağlantı adresini **** ile değiştiriyor.
// migrate.go'daki her veritabanı hatasında kullanılıyor.
func redact(err error, connURL string) error {
	if err == nil {
		return nil
	}

	// Hata metnini al, içindeki gizli değerleri bul ve **** ile değiştir.
	msg := err.Error()
	for _, secret := range secretsOf(connURL) {
		if secret == "" {
			continue
		}
		msg = strings.ReplaceAll(msg, secret, "****")
	}

	// Temizlenmiş metinle yeni bir hata oluştur ve döndür.
	return errors.New(msg)
}

// secretsOf: bağlantı adresinden maskelenmesi gereken parçaları çıkarıyor.
// İki şey maskeleniyor:
//  1. Bağlantı adresinin tamamı (postgres://kullanici:sifre@sunucu:5432/db)
//  2. Şifrenin kendisi (sifre)
//
// url.Parse bağlantı adresini parçalarına ayırıyor. User.Password() ile
// şifre kısmını alıyoruz.
func secretsOf(connURL string) []string {
	// Önce adresin tamamını ekle — hata mesajında geçerse maskelenir.
	out := []string{connURL}

	// Adresi parçalarına ayır (kullanıcı, şifre, sunucu, port, veritabanı).
	u, err := url.Parse(connURL)
	if err != nil {
		return out
	}

	// Şifre varsa onu da ayrıca ekle — bazen hata mesajında sadece şifre geçiyor.
	if u.User != nil {
		if pw, ok := u.User.Password(); ok {
			out = append(out, pw)
		}
	}
	return out
}
