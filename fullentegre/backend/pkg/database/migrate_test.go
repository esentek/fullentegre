// ROL:     DRIVEN ADAPTER
//          Migration koşucusunun testi. Veritabanı gerektiren senaryolar
//          testcontainers ile ilk tabloyla birlikte gelecek (ADR-0029);
//          buradaki testler bağlantı kurmadan çalışır.
// KALIP:   -

package database

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

// Senaryo: uygulanacak adım yok -> hata değil.
func TestMigrateSifirModulBasarili(t *testing.T) {
	res, err := Migrate("postgres://kullanilmiyor", nil)
	if err != nil {
		t.Fatalf("sıfır modül hata vermemeli, verdi: %v", err)
	}
	if res.Modules != 0 {
		t.Errorf("Modules = %d, 0 bekleniyordu", res.Modules)
	}
	if len(res.AppliedModules) != 0 {
		t.Errorf("uygulanan modül olmamalı: %v", res.AppliedModules)
	}
}

func TestMigrateBosDilimBasarili(t *testing.T) {
	res, err := Migrate("postgres://kullanilmiyor", []ModuleMigrations{})
	if err != nil {
		t.Fatalf("boş dilim hata vermemeli, verdi: %v", err)
	}
	if res.Modules != 0 {
		t.Errorf("Modules = %d, 0 bekleniyordu", res.Modules)
	}
}

func TestMigrateModulAdiBos(t *testing.T) {
	_, err := Migrate("postgres://kullanilmiyor", []ModuleMigrations{
		{Module: "", Files: fstest.MapFS{}},
	})
	if err == nil {
		t.Fatal("modül adı boşken hata beklenirdi")
	}
}

func TestMigrateDosyaSistemiNil(t *testing.T) {
	_, err := Migrate("postgres://kullanilmiyor", []ModuleMigrations{
		{Module: "order", Files: nil},
	})
	if err == nil {
		t.Fatal("dosya sistemi nil iken hata beklenirdi")
	}
	if !strings.Contains(err.Error(), "order") {
		t.Errorf("hata hangi modülde olduğunu söylemeli, aldığım: %v", err)
	}
}

// Hata mesajı bağlantı dizesindeki şifreyi içermemeli (ADR-0036).
func TestMigrateHataSifreIcermiyor(t *testing.T) {
	const sifre = "cok-gizli-sifre-98765"
	url := "postgres://kullanici:" + sifre + "@olmayan-sunucu:5432/veritabani"

	_, err := Migrate(url, []ModuleMigrations{
		{Module: "order", Files: fstest.MapFS{
			"0001_init.up.sql":   &fstest.MapFile{Data: []byte("SELECT 1;")},
			"0001_init.down.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		}},
	})
	if err == nil {
		t.Skip("bağlantı beklenmedik şekilde kuruldu; bu test bağlantısız ortam için")
	}
	if strings.Contains(err.Error(), sifre) {
		t.Errorf("hata mesajı şifreyi içeriyor: %v", err)
	}
	if strings.Contains(err.Error(), url) {
		t.Errorf("hata mesajı tam bağlantı dizesini içeriyor: %v", err)
	}
}

func TestGizle(t *testing.T) {
	const sifre = "gizli123"
	url := "postgres://user:" + sifre + "@host:5432/db"

	err := gizle(errors.New("baglanti hatasi: "+url+" erisilemedi"), url)
	if err == nil {
		t.Fatal("nil döndü, hata bekleniyordu")
	}
	if strings.Contains(err.Error(), sifre) {
		t.Errorf("şifre maskelenmedi: %v", err)
	}
	if !strings.Contains(err.Error(), "****") {
		t.Errorf("maske işareti yok: %v", err)
	}
}

func TestGizleNil(t *testing.T) {
	if err := gizle(nil, "postgres://a:b@c/d"); err != nil {
		t.Errorf("nil hata nil dönmeli, aldığım: %v", err)
	}
}
