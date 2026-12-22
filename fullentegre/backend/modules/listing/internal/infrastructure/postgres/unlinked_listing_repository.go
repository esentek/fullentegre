// ROL:     DRIVEN ADAPTER
//          application/port.go'daki UnlinkedListingRepository outbound
//          port'unu PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/domain"
)

// UnlinkedListingRepo, pazaryerinden çekilmiş ama bizde karşılığı
// olmayan ilanların deposu.
//
// NEDEN AYRI TABLO: gerekçenin tamamı migrations/004'ün başında.
// Özeti — iki kaydın tekillik anahtarı ayrı, `sale_price` gibi kolonlar
// iki ayrı anlama gelirdi ve var olan bütün yayın sorguları
// `variant_id IS NOT NULL` süzgeciyle zayıflardı.
type UnlinkedListingRepo struct {
	pool *pgxpool.Pool
}

func NewUnlinkedListingRepo(pool *pgxpool.Pool) *UnlinkedListingRepo {
	return &UnlinkedListingRepo{pool: pool}
}

// unlinkedColumns, okuma sorgularının paylaştığı kolon listesi.
//
// TEK YERDE DURUYOR: üç sorgu aynı satırı okuyor ve kolon sırası
// Scan çağrılarıyla birebir tutmak zorunda. Üç kez yazılsaydı birine
// kolon eklenip ötekine eklenmemesi sessiz bir hata olurdu.
const unlinkedColumns = `
	id::text, seller_id::text, channel, target_partner_id::text,
	external_key, external_id, barcode, merchant_sku,
	listing_title, external_status, extra_statuses, status_reason,
	stock, list_price::text, sale_price::text, image_url, raw_state,
	coalesce(candidate_product_id::text, ''),
	coalesce(candidate_variant_id::text, ''),
	candidate_source, seen_at, created_at`

// nonNilStrings, nil diziyi boş diziye çevirir.
//
// KOLON NOT NULL: nil gönderilseydi yazma hata verirdi. Tek statü
// alanı döndüren pazaryerlerinde bu alan hiç dolmuyor.
func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// scanUnlinked, bir satırı domain nesnesine çevirir.
func scanUnlinked(row pgx.Row) (*domain.UnlinkedListing, error) {
	var (
		u          domain.UnlinkedListing
		list, sale *string
	)
	if err := row.Scan(&u.ID, &u.SellerID, &u.Channel, &u.TargetPartnerID,
		&u.ExternalKey, &u.ExternalID, &u.Barcode, &u.MerchantSKU,
		&u.ListingTitle, &u.ExternalStatus, &u.ExtraStatuses,
		&u.StatusReason,
		&u.Stock, &list, &sale, &u.ImageURL, &u.RawState,
		&u.CandidateProductID, &u.CandidateVariantID,
		&u.CandidateSource, &u.SeenAt, &u.CreatedAt); err != nil {
		return nil, err
	}

	var err error
	if u.ListPrice, err = readMoneyOrNil(list); err != nil {
		return nil, err
	}
	if u.SalePrice, err = readMoneyOrNil(sale); err != nil {
		return nil, err
	}
	return &u, nil
}

// UpsertBatch, çekilen ilanları yazar; var olanı tazeler.
//
// TEK İŞLEM: bir mağazanın sayfası yarım yazılırsa ekranda ilanların
// bir kısmı görünür, kalanı görünmez ve kullanıcı eksik listeyi tam
// sanır. Ya hepsi ya hiçbiri.
//
// `ON CONFLICT` ANAHTARI (satıcı, kanal, hedef satıcı, dış anahtar) —
// `ux_unlinked_listings_key`. Satırın KENDİ kimliği (id) anahtar DEĞİL:
// çekme işi her turda yeni kimlik üretiyor ve kimliğe göre eşleşseydi
// hiçbir satır eşleşmez, her tur tablo bir kat daha şişerdi.
//
// ÇAKIŞMADA `created_at` VE `id` KORUNUYOR: ilanı ilk ne zaman
// gördüğümüz bilgisi tazelemeyle kaybolmamalı.
func (r *UnlinkedListingRepo) UpsertBatch(ctx context.Context,
	rows []domain.UnlinkedListing) error {

	if len(rows) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, u := range rows {
		if err := u.Validate(); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.unlinked_listings
			    (id, seller_id, channel, target_partner_id,
			     external_key, external_id, barcode, merchant_sku,
			     listing_title, external_status, extra_statuses,
			     status_reason,
			     stock, list_price, sale_price, image_url, raw_state,
			     candidate_product_id, candidate_variant_id,
			     candidate_source, seen_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			        $12, $13, $14, $15, $16, $17,
			        nullif($18, '')::uuid, nullif($19, '')::uuid,
			        $20, now())
			ON CONFLICT (seller_id, channel, target_partner_id,
			             external_key)
			DO UPDATE SET
			    external_id = EXCLUDED.external_id,
			    barcode = EXCLUDED.barcode,
			    merchant_sku = EXCLUDED.merchant_sku,
			    listing_title = EXCLUDED.listing_title,
			    external_status = EXCLUDED.external_status,
			    extra_statuses = EXCLUDED.extra_statuses,
			    status_reason = EXCLUDED.status_reason,
			    stock = EXCLUDED.stock,
			    list_price = EXCLUDED.list_price,
			    sale_price = EXCLUDED.sale_price,
			    image_url = EXCLUDED.image_url,
			    raw_state = EXCLUDED.raw_state,
			    -- ADAY YENİDEN HESAPLANIYOR: kullanıcı arada o
			    -- barkodla bir ürün açmış olabilir, ya da açtığı
			    -- ürünü silmiş olabilir. Eski aday bırakılsaydı
			    -- ekran olmayan bir ürünü önerirdi.
			    candidate_product_id = EXCLUDED.candidate_product_id,
			    candidate_variant_id = EXCLUDED.candidate_variant_id,
			    candidate_source = EXCLUDED.candidate_source,
			    seen_at = now(),
			    updated_at = now()`,
			u.ID, u.SellerID, u.Channel, u.TargetPartnerID,
			u.ExternalKey, u.ExternalID, u.Barcode, u.MerchantSKU,
			u.ListingTitle, u.ExternalStatus,
			// BOŞ DİZİ, nil DEĞİL: kolon NOT NULL.
			nonNilStrings(u.ExtraStatuses), u.StatusReason,
			u.Stock, moneyArg(u.ListPrice), moneyArg(u.SalePrice),
			u.ImageURL, u.RawState,
			u.CandidateProductID, u.CandidateVariantID,
			u.CandidateSource); err != nil {

			if isInvalidUUIDText(err) {
				return domain.ErrItemNotFound()
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

// List, satıcının bağlanmamış ilanlarını SAYFALI verir.
//
// KANAL SÜZGECİ BOŞ GEÇİLEBİLİR: `$2 = ”` koşuluyla, ayrı bir sorgu
// yazılmadan. İki ayrı sorgu olsaydı biri değişip öteki değişmeyebilirdi.
//
// SIRALAMA DEĞİŞMEZ OLMAK ZORUNDA: sayfalama `OFFSET` ile çalışıyor ve
// sıra turdan tura değişseydi aynı ilan iki sayfada birden görünür,
// başka biri hiç görünmezdi. `seen_at` tazelemede değiştiği için
// sıralama ona göre YAPILMIYOR.
func (r *UnlinkedListingRepo) List(ctx context.Context,
	sellerID, channel string, limit, offset int) (
	[]domain.UnlinkedListing, int, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}
	channel = strings.TrimSpace(channel)

	var total int
	if err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid
		   AND ($2 = '' OR channel = $2)`,
		sellerID, channel).Scan(&total); err != nil {

		// GEÇERSİZ UUID METNİYLE KAYIT ZATEN VAR OLAMAZ: liste boş
		// dönüyor, sorgu 500 dönmüyor.
		if isInvalidUUIDText(err) {
			return []domain.UnlinkedListing{}, 0, nil
		}
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+unlinkedColumns+`
		  FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid
		   AND ($2 = '' OR channel = $2)
		 ORDER BY channel, target_partner_id, external_key
		 LIMIT $3 OFFSET $4`,
		sellerID, channel, limit, offset)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.UnlinkedListing{}, 0, nil
		}
		return nil, 0, err
	}
	defer rows.Close()

	out := []domain.UnlinkedListing{}
	for rows.Next() {
		u, err := scanUnlinked(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *u)
	}
	return out, total, rows.Err()
}

// FindByID, tek bir bağlanmamış ilanı verir.
//
// KAYIT SAHİPLİĞİ (ADR-0036): satıcı kimliği süzgeçte. Yalnız kimlikle
// sorulsaydı başka bir satıcının ilanı dönerdi.
func (r *UnlinkedListingRepo) FindByID(ctx context.Context,
	sellerID, id string) (*domain.UnlinkedListing, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	u, err := scanUnlinked(r.pool.QueryRow(ctx, `
		SELECT `+unlinkedColumns+`
		  FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid AND id = $2::uuid`, sellerID, id))
	if err != nil {
		// YOKSA nil, HATA DEĞİL: çağıran kendi diliyle söylüyor ve
		// "yok" ile "senin değil" ayrımı orada yapılıyor.
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// CountBySeller, satıcının bağlanmamış ilan sayısını verir.
func (r *UnlinkedListingRepo) CountBySeller(ctx context.Context,
	sellerID string) (int, error) {

	if strings.TrimSpace(sellerID) == "" {
		return 0, domain.ErrOwnerRequired()
	}

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid`, sellerID).Scan(&total)
	if isInvalidUUIDText(err) {
		return 0, nil
	}
	return total, err
}

// ForTarget, BİR MAĞAZANIN bütün bağlanmamış ilanlarını verir
// (change 20 · "Satıcı / Pazaryeri Ürünleri" ekranı).
//
// SAYFALAMA YOK VE BU BİLEREK BÖYLE. Ekran kova sayılarını gösteriyor
// ve kovalar `Classify` ile Go tarafında türüyor — ham statüden değil,
// stok ve fiyat sayılarından (ADR-0054 §1). SQL o kovaları
// hesaplayamıyor, yani `GROUP BY` ile sayılamıyorlar. Sayfalanmış bir
// okuma yalnız o sayfanın kovasını bilirdi ve ekranın istediği şey
// MAĞAZANIN TAMAMININ sayıları.
//
// SINIR MAĞAZA: sorgu (satıcı, kanal, hedef satıcı) ile daraltılmış,
// bütün tablo değil. Bir mağazanın ilan sayısı ekranda zaten tek tek
// gösterilebilecek büyüklükte.
//
// ARAMA SQL'DE: başlık, satıcı kodu ve barkodda geçiyor. Go tarafında
// süzülseydi arama sonucu az olan bir mağazada bile bütün satırlar
// ağdan geçerdi.
func (r *UnlinkedListingRepo) ForTarget(ctx context.Context,
	sellerID, channel, targetPartnerID, search string) (
	[]domain.UnlinkedListing, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+unlinkedColumns+`
		  FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid
		   AND ($2 = '' OR channel = $2)
		   AND ($3 = '' OR target_partner_id = $3::uuid)
		   AND ($4 = '' OR listing_title ILIKE '%' || $4 || '%'
		                OR merchant_sku ILIKE '%' || $4 || '%'
		                OR barcode ILIKE '%' || $4 || '%')
		 ORDER BY channel, target_partner_id, external_key`,
		sellerID, strings.TrimSpace(channel),
		strings.TrimSpace(targetPartnerID), strings.TrimSpace(search))
	if err != nil {
		// GEÇERSİZ UUID METNİYLE KAYIT ZATEN VAR OLAMAZ: liste boş
		// dönüyor, sorgu 500 dönmüyor.
		if isInvalidUUIDText(err) {
			return []domain.UnlinkedListing{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.UnlinkedListing{}
	for rows.Next() {
		u, err := scanUnlinked(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

// ── Çekme turları ─────────────────────────────────────────────────────

// ChannelPullRunRepo, ilan çekme turlarının sonucunu saklar.
type ChannelPullRunRepo struct {
	pool *pgxpool.Pool
}

func NewChannelPullRunRepo(pool *pgxpool.Pool) *ChannelPullRunRepo {
	return &ChannelPullRunRepo{pool: pool}
}

// Save, bir turun sonucunu yazar.
//
// `ON CONFLICT` ANAHTARI DOĞRUDAN MAĞAZA: satırın kimliği mağazanın
// kendisi ve geçmiş tutulmuyor — ekranın sorduğu tek şey "son tur ne
// oldu".
//
// BAŞARISIZ TURDA `last_success_at` KORUNUYOR: "en son ne zaman
// denedik" ile "en son ne zaman gerçekten okuduk" ayrı sorular ve
// ikincisi ekranda listenin ne kadar bayat olduğunu söylüyor.
// Ezilseydi bağlantı bozulduktan sonra liste hep taze görünürdü.
//
// BAŞARISIZ TURDA `listing_count` DA KORUNUYOR: sıfıra çekilseydi
// ekran "mağazada hiç ilan yok" diyebilirdi — oysa ilanlar yerinde
// duruyor, yalnız bu tur okunamadı.
func (r *ChannelPullRunRepo) Save(ctx context.Context,
	run domain.ChannelPullRun) error {

	if strings.TrimSpace(run.SellerID) == "" {
		return domain.ErrOwnerRequired()
	}

	// KOVA SAYILARI JSONB: boş harita '{}' olarak gidiyor (kolon NOT
	// NULL). Yalnız BAŞARILI turda güncelleniyor — başarısız turda eski
	// sayılar kalıyor, tıpkı listing_count gibi; yoksa 401 alan bir tur
	// bütün kovaları sıfırlardı.
	statusCounts := []byte("{}")
	if len(run.StatusCounts) > 0 {
		if b, err := json.Marshal(run.StatusCounts); err == nil {
			statusCounts = b
		}
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO listing.channel_pull_runs
		    (seller_id, channel, target_partner_id, last_error,
		     last_run_at, last_success_at, listing_count, status_counts)
		VALUES ($1::uuid, $2, $3::uuid, $4::varchar, now(),
		        -- TİP AÇIKÇA YAZILI: aynı parametre hem kolona
		        -- yazılıyor hem karşılaştırmada geçiyor ve PostgreSQL
		        -- ikisinden farklı tip çıkarıp isteği reddediyor
		        -- (42P08).
		        CASE WHEN $4::varchar = '' THEN now() ELSE NULL END,
		        $5, $6::jsonb)
		ON CONFLICT (seller_id, channel, target_partner_id)
		DO UPDATE SET
		    last_error = EXCLUDED.last_error,
		    last_run_at = now(),
		    last_success_at = CASE
		        WHEN EXCLUDED.last_error = '' THEN now()
		        ELSE listing.channel_pull_runs.last_success_at
		    END,
		    listing_count = CASE
		        WHEN EXCLUDED.last_error = '' THEN EXCLUDED.listing_count
		        ELSE listing.channel_pull_runs.listing_count
		    END,
		    status_counts = CASE
		        WHEN EXCLUDED.last_error = '' THEN EXCLUDED.status_counts
		        ELSE listing.channel_pull_runs.status_counts
		    END,
		    updated_at = now()`,
		run.SellerID, run.Channel, run.TargetPartnerID,
		run.LastError, run.ListingCount, statusCounts)
	if isInvalidUUIDText(err) {
		return domain.ErrItemNotFound()
	}
	return err
}

// ForTarget, bir mağazanın son tur sonucunu verir.
//
// HİÇ TUR KOŞMAMIŞSA nil, hata değil: kurulum yeni olabilir. Çağıran
// bunu "henüz çekilmedi" diye okuyor ve ekran boş listeyi o cümleyle
// açıklıyor.
func (r *ChannelPullRunRepo) ForTarget(ctx context.Context,
	sellerID, channel, targetPartnerID string) (
	*domain.ChannelPullRun, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	var (
		run          domain.ChannelPullRun
		statusCounts []byte
	)
	err := r.pool.QueryRow(ctx, `
		SELECT seller_id::text, channel, target_partner_id::text,
		       last_error, last_run_at, last_success_at, listing_count,
		       status_counts
		  FROM listing.channel_pull_runs
		 WHERE seller_id = $1::uuid AND channel = $2
		   AND target_partner_id = $3::uuid`,
		sellerID, strings.TrimSpace(channel),
		strings.TrimSpace(targetPartnerID)).
		Scan(&run.SellerID, &run.Channel, &run.TargetPartnerID,
			&run.LastError, &run.LastRunAt, &run.LastSuccessAt,
			&run.ListingCount, &statusCounts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	// KOVA SAYILARI: boş ya da bozuk JSON sessizce yok sayılıyor; ekran
	// o zaman yerel sayıma düşüyor.
	if len(statusCounts) > 0 {
		_ = json.Unmarshal(statusCounts, &run.StatusCounts)
	}
	return &run, nil
}
