// ROL:     DRIVEN ADAPTER
//          Tarayıcının testi. Geçici klasöre sahte dosyalar yazıp
//          taramanın onları bulduğunu doğrular.
// KALIP:   -

package archcheck

import (
	"os"
	"path/filepath"
	"testing"
)

// write, geçici ağaca bir dosya yazar ve klasörlerini açar.
func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("klasör açılamadı: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("dosya yazılamadı: %v", err)
	}
}

func TestImportsOf(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.go", `package a

import (
	"fmt"
	"github.com/jackc/pgx/v5"

	pool "github.com/jackc/pgx/v5/pgxpool"
	_ "net/http/pprof"
)

func F() { fmt.Println(pool.Pool{}) }
`)

	got, err := ImportsOf(filepath.Join(root, "a.go"))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	want := []string{
		"fmt",
		"github.com/jackc/pgx/v5",
		"github.com/jackc/pgx/v5/pgxpool",
		"net/http/pprof",
	}
	if len(got) != len(want) {
		t.Fatalf("%d import bulundu, %d bekleniyordu: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("import[%d] = %q, beklenen %q", i, got[i], want[i])
		}
	}
}

func TestImportsOfBozukDosya(t *testing.T) {
	root := t.TempDir()
	write(t, root, "bozuk.go", "bu Go değil {{{")

	if _, err := ImportsOf(filepath.Join(root, "bozuk.go")); err == nil {
		t.Fatal("bozuk dosyada hata beklenirdi, nil döndü")
	}
}

func TestScanDirIhlalBuluyor(t *testing.T) {
	root := t.TempDir()

	// İhlal: domain/ içinde üçüncü parti import
	write(t, root, "order/internal/domain/order.go", `package domain

import "github.com/google/uuid"

type Order struct{ ID uuid.UUID }
`)

	// İhlal: application/ içinde pgx
	write(t, root, "order/internal/application/fetch.go", `package application

import "github.com/jackc/pgx/v5"

type H struct{ C *pgx.Conn }
`)

	// Temiz: infrastructure/ pgx import edebilir
	write(t, root, "order/internal/infrastructure/repo.go", `package infrastructure

import "github.com/jackc/pgx/v5"

type R struct{ C *pgx.Conn }
`)

	// Temiz: katmansız dosya denetlenmez
	write(t, root, "order/module.go", `package order

import "go.uber.org/zap"

type Module struct{ L *zap.Logger }
`)

	res, err := ScanDir(root)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if res.ScannedFiles != 4 {
		t.Errorf("%d dosya tarandı, 4 bekleniyordu", res.ScannedFiles)
	}
	if len(res.Violations) != 2 {
		t.Fatalf("%d ihlal bulundu, 2 bekleniyordu: %v", len(res.Violations), res.Violations)
	}
	for _, v := range res.Violations {
		if v.File == "" || v.Import == "" || v.Reason == "" {
			t.Errorf("ihlal eksik alan taşıyor: %+v", v)
		}
	}
}

func TestScanDirTemizAgac(t *testing.T) {
	root := t.TempDir()
	write(t, root, "order/internal/domain/order.go", `package domain

import "errors"

var ErrBos = errors.New("boş")
`)

	res, err := ScanDir(root)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if res.ScannedFiles != 1 {
		t.Errorf("%d dosya tarandı, 1 bekleniyordu", res.ScannedFiles)
	}
	if len(res.Violations) != 0 {
		t.Errorf("temiz ağaçta ihlal bulundu: %v", res.Violations)
	}
}

func TestScanDirTestDosyasiniAtliyor(t *testing.T) {
	root := t.TempDir()
	// Bir domain testinin yardımcı kütüphane kullanması ihlal değil.
	write(t, root, "order/internal/domain/order_test.go", `package domain

import "github.com/google/uuid"

var _ = uuid.New
`)

	res, err := ScanDir(root)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if res.ScannedFiles != 0 {
		t.Errorf("%d dosya tarandı, 0 bekleniyordu (test dosyası atlanmalı)", res.ScannedFiles)
	}
	if len(res.Violations) != 0 {
		t.Errorf("test dosyası ihlal olarak sayıldı: %v", res.Violations)
	}
}

func TestScanDirTestdataAtliyor(t *testing.T) {
	root := t.TempDir()
	write(t, root, "order/internal/domain/testdata/ornek.go", `package domain

import "github.com/google/uuid"

var _ = uuid.New
`)

	res, err := ScanDir(root)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if res.ScannedFiles != 0 {
		t.Errorf("%d dosya tarandı, 0 bekleniyordu (testdata atlanmalı)", res.ScannedFiles)
	}
}

func TestScanDirBosKlasor(t *testing.T) {
	res, err := ScanDir(t.TempDir())
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if res.ScannedFiles != 0 || len(res.Violations) != 0 {
		t.Errorf("boş klasörde sonuç bekleniyordu: %+v", res)
	}
}

func TestScanDirOlmayanKlasor(t *testing.T) {
	res, err := ScanDir(filepath.Join(t.TempDir(), "hic-yok"))
	if err != nil {
		t.Fatalf("olmayan klasör hata vermemeli, verdi: %v", err)
	}
	if res.ScannedFiles != 0 || len(res.Violations) != 0 {
		t.Errorf("olmayan klasörde boş sonuç bekleniyordu: %+v", res)
	}
}
