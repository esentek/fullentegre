// ROL:     DRIVEN ADAPTER
//          PostgreSQL bağlantı havuzunu açar ve kapatır (ADR-0016).
// KALIP:   -

// Bu dosya veritabanına bağlantıyı yöneten kodu içeriyor.
// main.go'daki database.Open(rootCtx, cfg.DatabaseURL(), cfg.Database.MaxConnections)
// çağrısı bu dosyadaki Open fonksiyonunu çalıştırıyor.
//
// "Bağlantı havuzu" ne demek: her istek geldiğinde veritabanına yeni bağlantı
// açmak yavaş. Bunun yerine program açılırken bir miktar bağlantı açılıyor ve
// havuzda tutuluyor. İstek gelince havuzdan biri alınıyor, iş bitince geri
// konuyor. Böylece binlerce istek birkaç bağlantıyı paylaşıyor.

package database

import (
	"context"
	"fmt"
	"time"

	// pgxpool: PostgreSQL için Go'nun en yaygın bağlantı havuzu kütüphanesi.
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool, pgxpool'un üzerine ince bir sarmalayıcı. Programın geri kalanı
// pgxpool'un bütün fonksiyonlarını değil sadece ihtiyacı olanları görüyor.
type Pool struct {
	*pgxpool.Pool
}

// Open, veritabanına bağlantı havuzunu açıyor.
// url: bağlantı adresi (postgres://user:pass@host:port/db) — şifre içerdiği
// için hata mesajlarına yazılmıyor, redact() fonksiyonu şifreyi sansürlüyor.
func Open(ctx context.Context, url string, maxConns int) (*Pool, error) {
	// Bağlantı dizesini ayrıştır (parse et). Geçersizse hata döndür.
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("veritabanı bağlantı dizesi geçersiz: %w", redact(err, url))
	}

	// Havuz ayarları:
	// MaxConns: aynı anda en fazla kaç bağlantı açık olabilir.
	// MaxConnLifetime: bir bağlantı en fazla 1 saat yaşar, sonra yenisi açılır.
	// MaxConnIdleTime: 30 dakika kullanılmayan bağlantı kapatılır.
	// ConnectTimeout: veritabanına 10 saniyede bağlanamazsa hata döndür,
	// süresiz bekleme (ADR-0027).
	if maxConns > 0 {
		cfg.MaxConns = int32(maxConns)
	}
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second

	// Havuzu oluştur. ctx (rootCtx) sayesinde kapanma sinyali gelirse
	// bağlantı açma işi yarıda kalabiliyor.
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("veritabanı havuzu açılamadı: %w", redact(err, url))
	}

	// Ping: veritabanına "orada mısın?" diye sor. Cevap gelmezse havuzu
	// kapat ve hata döndür — program veritabanı olmadan açılmasın.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("veritabanına ulaşılamadı: %w", redact(err, url))
	}

	return &Pool{Pool: pool}, nil
}

// Close, bütün bağlantıları kapatıyor. main.go'daki defer pool.Close()
// program kapanırken bunu çağırıyor.
func (p *Pool) Close() {
	if p == nil || p.Pool == nil {
		return
	}
	p.Pool.Close()
}

// Health, veritabanının hâlâ cevap verip vermediğini kontrol ediyor.
// Docker'daki HEALTHCHECK bu fonksiyonu kullanıyor — cevap gelmezse
// konteynır "sağlıksız" işaretleniyor.
func (p *Pool) Health(ctx context.Context) error {
	if p == nil || p.Pool == nil {
		return fmt.Errorf("veritabanı havuzu açık değil")
	}
	if err := p.Ping(ctx); err != nil {
		return fmt.Errorf("veritabanı cevap vermiyor: %w", err)
	}
	return nil
}
