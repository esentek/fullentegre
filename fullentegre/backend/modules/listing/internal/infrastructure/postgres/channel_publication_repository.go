// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ChannelPublicationRepository,
//          ChannelTargetRepository ve ChannelAttributeValueRepository
//          outbound port'larını PostgreSQL ile karşılar (ADR-0006,
//          ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ChannelPublicationRepo, kanal yayını deposu.
type ChannelPublicationRepo struct {
	pool *pgxpool.Pool
}

func NewChannelPublicationRepo(pool *pgxpool.Pool) *ChannelPublicationRepo {
	return &ChannelPublicationRepo{pool: pool}
}

// ForProduct, bir ürünün bütün varyantlarının bütün kanal satırlarını
// TEK SORGUDA verir.
//
// SATIRIN KENDİ ÜRÜN ATFINDAN SÜZÜLÜYOR. Daha önce
// `catalog.product_variants` ile birleştirilip `pv.product_id`
// süzülüyordu; iki context birbirinin tablosunu okumuyor (ADR-0055 §2) ve
// satır artık atfını kendi taşıyor.
//
// SIRALAMA VARYANT SIRASINA GÖRE DEĞİL: varyant sırası Katalog'un verisi.
// Ekran satırları zaten ürün tarifindeki varyant sırasına göre dizdiği
// için buradaki sıra yalnız DEĞİŞMEZ OLMAK zorunda (ADR-0055 §2).
func (r *ChannelPublicationRepo) ForProduct(ctx context.Context,
	sellerID, productID string) ([]domain.ChannelPublication, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT cp.id::text, cp.product_id::text, cp.variant_id::text,
		       cp.channel,
		       cp.barcode, cp.merchant_sku,
		       cp.list_price::text, cp.sale_price::text, cp.vat_rate::text,
		       cp.stock,
		       cp.barcode_overridden, cp.merchant_sku_overridden,
		       cp.list_price_overridden, cp.sale_price_overridden,
		       cp.vat_rate_overridden, cp.stock_overridden,
		       coalesce(cp.target_partner_id::text, ''),
		       cp.external_id, cp.listing_title,
		       cp.external_status, cp.external_status_at,
		       cp.last_error, cp.raw_state, cp.created_at,
		       cp.extra_statuses
		  FROM listing.channel_publications cp
		 WHERE cp.seller_id = $1 AND cp.product_id = $2
		 ORDER BY cp.variant_id, cp.channel, cp.target_partner_id`,
		sellerID, productID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.ChannelPublication{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelPublication{}
	for rows.Next() {
		var (
			p                     domain.ChannelPublication
			list, sale, vat       *string
			stock                 *int64
			barcodeOver, skuOver  bool
			listOver, saleOver    bool
			vatOver, stockOverSet bool
		)
		if err := rows.Scan(&p.ID, &p.ProductID, &p.VariantID, &p.Channel,
			&p.Values.Barcode, &p.Values.MerchantSKU,
			&list, &sale, &vat, &stock,
			&barcodeOver, &skuOver, &listOver, &saleOver,
			&vatOver, &stockOverSet,
			&p.TargetPartnerID, &p.ExternalID, &p.ListingTitle,
			&p.ExternalStatus,
			&p.ExternalStatusAt, &p.LastError, &p.RawState,
			&p.CreatedAt, &p.ExtraStatuses); err != nil {
			return nil, err
		}
		p.SellerID = sellerID
		if p.Values.ListPrice, err = readMoneyOrNil(list); err != nil {
			return nil, err
		}
		if p.Values.SalePrice, err = readMoneyOrNil(sale); err != nil {
			return nil, err
		}
		if p.Values.VATRate, err = readMoneyOrNil(vat); err != nil {
			return nil, err
		}
		p.Values.Stock = stockFromInt(stock)
		p.Overridden = domain.ChannelFieldFlags{
			Barcode: barcodeOver, MerchantSKU: skuOver,
			ListPrice: listOver, SalePrice: saleOver,
			VATRate: vatOver, Stock: stockOverSet,
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountsByProduct, verilen ürünlerin ilan sayılarını TEK SORGUDA verir.
//
// SAYIM VERİTABANINDA: satırlar çekilip Go tarafında sayılsaydı yüz
// ürünlük bir sayfa binlerce ilan satırını ağdan geçirirdi; ekranın
// istediği tek şey sayı.
//
// ÜRÜN BAŞINA SORGU AÇILMIYOR: kimlikler dizi olarak gidiyor ve gruplama
// tek geçişte yapılıyor.
func (r *ChannelPublicationRepo) CountsByProduct(ctx context.Context,
	sellerID string, productIDs []string) (
	map[string]application.ChannelPublicationCounts, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	out := map[string]application.ChannelPublicationCounts{}
	if len(productIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT product_id::text, external_status, count(*)
		  FROM listing.channel_publications
		 WHERE seller_id = $1 AND product_id = ANY($2::uuid[])
		 GROUP BY 1, 2`, sellerID, productIDs)
	if err != nil {
		// Geçersiz UUID metniyle kayıt zaten var olamaz; sayı sıfır
		// sayılıyor, sorgu 500 dönmüyor.
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			productID string
			status    string
			n         int
		)
		if err := rows.Scan(&productID, &status, &n); err != nil {
			return nil, err
		}
		c := out[productID]
		c.Total += n
		if c.ByStatus == nil {
			c.ByStatus = map[string]int{}
		}
		// HAM STATÜ ANAHTAR OLUYOR (ADR-0054 §1): çevrilmiyor. Statüsü
		// hiç okunmamış satır boş anahtarda toplanıyor.
		c.ByStatus[status] += n
		out[productID] = c
	}
	return out, rows.Err()
}

// Replace, bir ürünün kanal satırlarını yazar.
//
// SİLİP YAZMIYOR, EŞİTLİYOR (change 20). Daha önce bütün satırlar
// silinip yeniden yazılıyordu; o sırada satırda yalnız kullanıcının
// girdiği değerler vardı ve kaybolacak bir şey yoktu.
//
// ARTIK SATIRDA PAZARYERİNİN VERDİĞİ KİMLİK DURUYOR. Silinip yeniden
// yazılsaydı her kayıtta ilanın pazaryerindeki kimliği, ham statüsü ve
// son hata metni sıfırlanırdı — aynı hata varyantlarda da yaşanmıştı
// (ADR-0052). Kimlik kaybolunca ilan bir daha güncellenemiyor ve
// pazaryerinde ikinci bir ilan açılıyor.
func (r *ChannelPublicationRepo) Replace(ctx context.Context,
	sellerID, productID string,
	publications []domain.ChannelPublication) error {

	return r.ReplaceWithDispatches(ctx, sellerID, productID,
		publications, nil)
}

// ReplaceWithDispatches, kanal satırlarını ve gönderim işlerini AYNI
// VERİTABANI İŞLEMİNDE yazar (change 20 · 6.1).
//
// NEDEN TEK İŞLEM: ilan satırı yazılıp gönderim işi yazılamazsa ürün
// ekranda "gönderilecek" görünür ama hiç gönderilmez; tersi olursa
// olmayan bir ilan için gönderim açılır. İkisi de sessiz kalıyor.
func (r *ChannelPublicationRepo) ReplaceWithDispatches(ctx context.Context,
	sellerID, productID string, publications []domain.ChannelPublication,
	jobs []domain.ProductDispatch) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// ARTIK GELMEYEN SATIR SİLİNİYOR, GELENLER KORUNUYOR.
	//
	// Eşleştirme anahtarı (varyant, kanal, hedef satıcı): aynı anahtar
	// iki kayıt arasında aynı ilana işaret ediyor, kimliği (id) değişse
	// bile. Kimliğe göre eşleştirilseydi ekran her kayıtta yeni kimlik
	// ürettiği için hiçbir satır eşleşmezdi.
	keep := make([]string, 0, len(publications))
	for _, p := range publications {
		keep = append(keep, publicationMatchKey(p))
	}

	// ÜRÜN SÜZGECİ SATIRIN KENDİ ATFINDAN GELİYOR. Daha önce
	// `catalog.product_variants` ile birleştirilip ürün oradan
	// bulunuyordu (ADR-0055 §2). Silme MANTIĞI değişmedi: anahtarı
	// gelmeyen satır siliniyor, gelen korunuyor.
	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.channel_publications cp
		 WHERE cp.seller_id = $1 AND cp.product_id = $2
		   AND NOT (
		       cp.variant_id::text || '|' || cp.channel || '|' ||
		       coalesce(cp.target_partner_id::text, '')
		       = ANY($3::text[]))`,
		sellerID, productID, keep); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	for _, p := range publications {
		// ÇAKIŞMADA DURUM ALANLARINA DOKUNULMUYOR: `external_id`,
		// `external_status`, `listing_title` ve `raw_state`
		// güncelleme listesinde yok. Onları yalnız mutabakat döngüsü
		// yazıyor.
		//
		// `listing_title` YİNE DE INSERT LİSTESİNDE: yeni satır
		// açılırken çağıranın elinde okunmuş bir başlık olabiliyor
		// (ekran kurulumu kaydederken var olan satırları `ForProduct`
		// ile okuyup geri veriyor). Çakışmada güncellenmiyor çünkü
		// başlık EKRANIN verisi değil, pazaryerinin verisi; kurulum
		// kaydı onu ezemez.
		//
		// `product_id` DE GÜNCELLENMİYOR: varyant ürün değiştirmiyor,
		// satırın atfı açıldığı gün ne ise o kalıyor. Boş gelirse NULL
		// yazılıyor ve NOT NULL kısıtı kesiyor — çağıran alanı
		// doldurmayı unutmuşsa bu yazma anında anlaşılıyor.
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.channel_publications
			    (id, seller_id, product_id, variant_id, channel,
			     target_partner_id,
			     barcode, merchant_sku, list_price, sale_price,
			     stock, vat_rate,
			     barcode_overridden, merchant_sku_overridden,
			     list_price_overridden, sale_price_overridden,
			     stock_overridden, vat_rate_overridden,
			     listing_title)
			VALUES ($1, $2, nullif($3, '')::uuid, $4, $5,
			        nullif($6, '')::uuid,
			        $7, $8, $9, $10, $11, $12,
			        $13, $14, $15, $16, $17, $18, $19)
			ON CONFLICT (variant_id, channel, target_partner_id)
			  WHERE target_partner_id IS NOT NULL
			DO UPDATE SET
			    barcode = EXCLUDED.barcode,
			    merchant_sku = EXCLUDED.merchant_sku,
			    list_price = EXCLUDED.list_price,
			    sale_price = EXCLUDED.sale_price,
			    stock = EXCLUDED.stock,
			    vat_rate = EXCLUDED.vat_rate,
			    barcode_overridden = EXCLUDED.barcode_overridden,
			    merchant_sku_overridden = EXCLUDED.merchant_sku_overridden,
			    list_price_overridden = EXCLUDED.list_price_overridden,
			    sale_price_overridden = EXCLUDED.sale_price_overridden,
			    stock_overridden = EXCLUDED.stock_overridden,
			    vat_rate_overridden = EXCLUDED.vat_rate_overridden,
			    updated_at = now()`,
			p.ID, sellerID, p.ProductID, p.VariantID, p.Channel,
			p.TargetPartnerID,
			p.Values.Barcode, p.Values.MerchantSKU,
			moneyArg(p.Values.ListPrice), moneyArg(p.Values.SalePrice),
			stockArg(p.Values.Stock), moneyArg(p.Values.VATRate),
			p.Overridden.Barcode, p.Overridden.MerchantSKU,
			p.Overridden.ListPrice, p.Overridden.SalePrice,
			p.Overridden.Stock, p.Overridden.VATRate,
			p.ListingTitle); err != nil {
			return err
		}
	}

	for _, j := range jobs {
		if err := writeDispatch(ctx, tx, j); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// publicationMatchKey, satırı eşleştiren anahtarın metin hâli.
//
// SQL TARAFINDAKİ İFADEYLE BİREBİR AYNI olmalı; ayrışırsa silme adımı
// korunacak satırı siler.
func publicationMatchKey(p domain.ChannelPublication) string {
	return p.VariantID + "|" + p.Channel + "|" + p.TargetPartnerID
}

// ByTarget, bir satıcının bir kanaldaki ilanını verir.
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor; yalnız varyant ve kanalla sorulsaydı başka bir satıcının
// ilanı dönerdi.
func (r *ChannelPublicationRepo) ByTarget(ctx context.Context,
	sellerID string, key domain.PublicationKey) (
	*domain.ChannelPublication, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	var (
		p               domain.ChannelPublication
		list, sale, vat *string
		stock           *int64
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, product_id::text, variant_id::text, channel,
		       coalesce(target_partner_id::text, ''),
		       barcode, merchant_sku,
		       list_price::text, sale_price::text, vat_rate::text, stock,
		       external_id, listing_title,
		       external_status, external_status_at,
		       last_error, raw_state, extra_statuses
		  FROM listing.channel_publications
		 WHERE seller_id = $1 AND variant_id = $2::uuid AND channel = $3
		   AND coalesce(target_partner_id::text, '') = $4`,
		sellerID, key.VariantID, key.Channel, key.TargetPartnerID).
		Scan(&p.ID, &p.ProductID, &p.VariantID, &p.Channel,
			&p.TargetPartnerID,
			&p.Values.Barcode, &p.Values.MerchantSKU,
			&list, &sale, &vat, &stock,
			&p.ExternalID, &p.ListingTitle,
			&p.ExternalStatus, &p.ExternalStatusAt,
			&p.LastError, &p.RawState, &p.ExtraStatuses)
	if err != nil {
		// İLAN YOKSA HATA DEĞİL: ürün o hedefte henüz açılmamış
		// olabilir.
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	p.SellerID = sellerID
	if p.Values.ListPrice, err = readMoneyOrNil(list); err != nil {
		return nil, err
	}
	if p.Values.SalePrice, err = readMoneyOrNil(sale); err != nil {
		return nil, err
	}
	if p.Values.VATRate, err = readMoneyOrNil(vat); err != nil {
		return nil, err
	}
	p.Values.Stock = stockFromInt(stock)
	return &p, nil
}

// SaveState, ilanın pazaryerinden okunan durumunu yazar.
//
// YALNIZ DURUM ALANLARI: fiyat ve stok burada değişmiyor. İkisini aynı
// yazmaya koymak, mutabakat döngüsünün kullanıcının elle yazdığı değeri
// ezmesi demek olurdu.
func (r *ChannelPublicationRepo) SaveState(ctx context.Context,
	sellerID string, pub domain.ChannelPublication) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	// BAŞLIK BOŞ GELİRSE SÜTUNDAKİ DEĞER KALIYOR.
	//
	// Kural `domain.MarkExternalState` içinde de var; burada İKİNCİ
	// KEZ duruyor çünkü bu yazma yolu çağıranın elindeki nesneye
	// güveniyor. Satırı `listing_title` kolonunu okumayan bir sorguyla
	// yükleyen bir çağıran boş başlık getirir ve pazaryerinden okunmuş
	// başlığı sessizce silerdi. Kolon ekranda kullanıcının
	// karşılaştırma yaptığı tek metin; sessizce boşalması en kötü
	// sonuç.
	_, err := r.pool.Exec(ctx, `
		UPDATE listing.channel_publications cp
		   SET external_id = $3,
		       external_status = $4,
		       external_status_at = $5,
		       last_error = $6,
		       raw_state = $7,
		       listing_title = coalesce(nullif(btrim($8::text), ''),
		                                cp.listing_title),
		       -- NIL GELİRSE BOŞ DİZİ: kolon NOT NULL ve UPDATE'te
		       -- varsayılan uygulanmıyor; nil parametre NULL giderdi.
		       extra_statuses = coalesce($9::text[], '{}'),
		       updated_at = now()
		 WHERE cp.seller_id = $1 AND cp.id = $2::uuid`,
		sellerID, pub.ID, pub.ExternalID, pub.ExternalStatus,
		pub.ExternalStatusAt, pub.LastError, pub.RawState,
		pub.ListingTitle, pub.ExtraStatuses)
	if isInvalidUUIDText(err) {
		return domain.ErrItemNotFound()
	}
	return err
}

// PublishedCodes, bir hedefte ZATEN BAĞLI ilanların kodlarını verir
// (change 20 · 11.2).
//
// ÇEKME İŞİ BUNU SORUYOR: mağazadan okunan ilanın bizde karşılığı
// zaten varsa gelen kutusuna yazılmıyor. Yazılsaydı aynı ilan iki
// listede birden görünür, kullanıcı bağlı olanı bir daha bağlamaya
// çalışırdı.
//
// BARKOD VE SATICI KODU AYNI KÜMEDE: ilan hangisiyle eşleşirse eşleşsin
// zaten bizim. İki ayrı küme tutmak, çağıranın her kodu iki kez
// sorması demek olurdu.
//
// BOŞ KOD KÜMEYE GİRMİYOR: boş anahtar bütün kodsuz ilanları "zaten
// var" sayardı.
func (r *ChannelPublicationRepo) PublishedCodes(ctx context.Context,
	sellerID, channel, targetPartnerID string) (
	map[string]struct{}, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	out := map[string]struct{}{}
	rows, err := r.pool.Query(ctx, `
		SELECT barcode, merchant_sku
		  FROM listing.channel_publications
		 WHERE seller_id = $1::uuid AND channel = $2
		   AND target_partner_id = $3::uuid`,
		sellerID, channel, targetPartnerID)
	if err != nil {
		// GEÇERSİZ UUID METNİYLE KAYIT ZATEN VAR OLAMAZ: küme boş
		// dönüyor ve çekme işi bütün ilanları yeni sayıyor.
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var barcode, sku string
		if err := rows.Scan(&barcode, &sku); err != nil {
			return nil, err
		}
		if c := strings.TrimSpace(barcode); c != "" {
			out[c] = struct{}{}
		}
		if c := strings.TrimSpace(sku); c != "" {
			out[c] = struct{}{}
		}
	}
	return out, rows.Err()
}

// stockArg, stok miktarını TAM SAYIYA çevirir.
//
// Kanalların hepsi stoğu adet olarak istiyor; ondalık stok diye bir şey
// yok. Miktar tipi ondalık taşıyor çünkü kalem defteri kilo ve metre de
// sayıyor, ama kanala giden sayı adet.
func stockArg(q *domain.Quantity) any {
	if q == nil {
		return nil
	}
	return int64(*q / domain.OneUnit)
}

// stockFromInt, kanaldan okunan adedi miktara çevirir.
func stockFromInt(v *int64) *domain.Quantity {
	if v == nil {
		return nil
	}
	q := domain.Quantity(*v) * domain.OneUnit
	return &q
}

// ── Kanal hedefleri ───────────────────────────────────────────────────────

// ChannelTargetRepo, ürünün kanal ve satıcı seçimlerini saklar.
type ChannelTargetRepo struct {
	pool *pgxpool.Pool
}

func NewChannelTargetRepo(pool *pgxpool.Pool) *ChannelTargetRepo {
	return &ChannelTargetRepo{pool: pool}
}

// ForProduct, ürünün kanal hedeflerini verir.
func (r *ChannelTargetRepo) ForProduct(ctx context.Context,
	sellerID, productID string) ([]domain.ChannelTarget, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, channel, target_partner_id::text,
		       COALESCE(template_id::text, ''),
		       channel_category_external_id
		  FROM listing.product_channel_targets
		 WHERE seller_id = $1 AND product_id = $2
		 ORDER BY channel, target_partner_id`, sellerID, productID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.ChannelTarget{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelTarget{}
	for rows.Next() {
		var t domain.ChannelTarget
		if err := rows.Scan(&t.ID, &t.Channel, &t.TargetPartnerID,
			&t.TemplateID, &t.ChannelCategoryExternalID); err != nil {
			return nil, err
		}
		t.SellerID = sellerID
		t.ProductID = productID
		out = append(out, t)
	}
	return out, rows.Err()
}

// Replace, ürünün kanal hedeflerini baştan yazar.
func (r *ChannelTargetRepo) Replace(ctx context.Context,
	sellerID, productID string, targets []domain.ChannelTarget) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.product_channel_targets
		 WHERE seller_id = $1 AND product_id = $2`,
		sellerID, productID); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	for _, t := range targets {
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.product_channel_targets
			    (id, seller_id, product_id, channel, target_partner_id,
			     template_id, channel_category_external_id)
			VALUES ($1, $2, $3, $4, $5::uuid,
			        NULLIF($6, '')::uuid, $7)`,
			t.ID, sellerID, productID, t.Channel, t.TargetPartnerID,
			t.TemplateID, t.ChannelCategoryExternalID); err != nil {
			if isInvalidUUIDText(err) {
				return domain.ErrItemNotFound()
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

// ── Kanal öznitelik değerleri ─────────────────────────────────────────────

// ChannelAttributeValueRepo, kullanıcının doldurduğu öznitelik
// değerlerini saklar.
type ChannelAttributeValueRepo struct {
	pool *pgxpool.Pool
}

func NewChannelAttributeValueRepo(pool *pgxpool.Pool) *ChannelAttributeValueRepo {
	return &ChannelAttributeValueRepo{pool: pool}
}

// ForProduct, ürünün bütün kanal öznitelik değerlerini verir.
func (r *ChannelAttributeValueRepo) ForProduct(ctx context.Context,
	sellerID, productID string) ([]domain.ChannelAttributeValue, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, COALESCE(variant_id::text, ''), channel,
		       attribute_external_id, value_external_id, value_text
		  FROM listing.channel_attribute_values
		 WHERE seller_id = $1 AND product_id = $2
		 ORDER BY channel, attribute_external_id`, sellerID, productID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.ChannelAttributeValue{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelAttributeValue{}
	for rows.Next() {
		var v domain.ChannelAttributeValue
		if err := rows.Scan(&v.ID, &v.VariantID, &v.Channel,
			&v.AttributeExternalID, &v.ValueExternalID,
			&v.ValueText); err != nil {
			return nil, err
		}
		v.SellerID = sellerID
		v.ProductID = productID
		out = append(out, v)
	}
	return out, rows.Err()
}

// Replace, ürünün öznitelik değerlerini baştan yazar.
//
// BOŞ DEĞER YAZILMIYOR: iki alanı da boş bir satır "değer girildi" demek
// değil ve şema da reddediyor.
func (r *ChannelAttributeValueRepo) Replace(ctx context.Context,
	sellerID, productID string, values []domain.ChannelAttributeValue) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM listing.channel_attribute_values
		 WHERE seller_id = $1 AND product_id = $2`,
		sellerID, productID); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	for _, v := range values {
		if !v.Filled() {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing.channel_attribute_values
			    (id, seller_id, product_id, variant_id, channel,
			     attribute_external_id, value_external_id, value_text)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7, $8)`,
			v.ID, sellerID, productID, v.VariantID, v.Channel,
			v.AttributeExternalID, v.ValueExternalID,
			v.ValueText); err != nil {
			if isInvalidUUIDText(err) {
				return domain.ErrItemNotFound()
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

// DueForReconcile, durumu en eskiden okunmuş ilanları verir
// (change 20 · 6.6).
//
// HEDEF SATICISI OLMAYAN SATIR ALINMIYOR: bağlanmamış ilanın hangi
// satıcıya sorulacağı belli değil.
//
// BARKODU DA SATICI KODU DA BOŞ OLAN SATIR ALINMIYOR: mutabakat ürünü
// BİZİM kodumuzla soruyor; kod yoksa sorulacak bir şey yok.
func (r *ChannelPublicationRepo) DueForReconcile(ctx context.Context,
	limit int) ([]domain.ChannelPublication, error) {

	if limit <= 0 {
		return []domain.ChannelPublication{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, seller_id::text, product_id::text,
		       variant_id::text, channel,
		       coalesce(target_partner_id::text, ''),
		       barcode, merchant_sku,
		       external_id, listing_title,
		       external_status, external_status_at,
		       last_error, created_at, extra_statuses
		  FROM listing.channel_publications
		 WHERE target_partner_id IS NOT NULL
		   AND (btrim(barcode) <> '' OR btrim(merchant_sku) <> '')
		 ORDER BY external_status_at NULLS FIRST, created_at
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelPublication{}
	for rows.Next() {
		var p domain.ChannelPublication
		if err := rows.Scan(&p.ID, &p.SellerID, &p.ProductID,
			&p.VariantID, &p.Channel, &p.TargetPartnerID,
			&p.Values.Barcode, &p.Values.MerchantSKU,
			&p.ExternalID, &p.ListingTitle,
			&p.ExternalStatus, &p.ExternalStatusAt,
			&p.LastError, &p.CreatedAt, &p.ExtraStatuses); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// LinkFromUnlinked, GELEN KUTUSUNDAKİ bir ilanı varyanta bağlar:
// yayın satırını açar ve gelen kutusu kaydını siler
// (change 20 · 6.10, 11.1).
//
// TEK VERİTABANI İŞLEMİNDE. Yayın yazılıp gelen kutusu kaydı
// silinemezse aynı ilan hem bağlı hem bağlanmamış görünür ve kullanıcı
// onu ikinci kez bağlamaya çalışır. Tersi olursa ilan listeden
// kaybolur ama hiçbir ürüne bağlanmamıştır — kullanıcı bağladığını
// sanıp bir daha bakmaz.
//
// HEDEF SATICI, KANAL VE PAZARYERİ VERİSİ GELEN KUTUSU SATIRINDAN
// OKUNUYOR, çağırandan değil: ilan hangi hesabın anahtarıyla okunduysa
// o mağazada duruyor ve statüsünü, başlığını, kimliğini pazaryeri
// söyledi. Çağıranın verdiği değerle yazılsaydı ekran kullanıcının
// yazdığını gösterir, pazaryerindekini değil (ADR-0054 §1).
//
// FİYAT VE STOK KOPYALANMIYOR. Gelen kutusundaki değerler
// PAZARYERİNDE ŞU AN DURAN değerler; yayın satırındaki aynı kolonlar
// ise BİZİM YAZMAK İSTEDİĞİMİZ değerler. Kopyalansaydı bağlama
// işlemi, kullanıcının hiç girmediği bir hedef fiyatı girilmiş gibi
// gösterirdi. Kanal kurulumu o alanları ilk kaydedilişinde dolduruyor.
//
// KAYIT SAHİPLİĞİ (ADR-0036): iki tablo da satıcı kimliğiyle
// süzülüyor. ÜRÜNÜN VE VARYANTIN O SATICIYA AİT OLDUĞUNU HANDLER
// DOĞRULUYOR — kontrol Katalog'un dışa açık yüzünden yapılıyor, bu
// depo `catalog.product_variants`'a bakmıyor (ADR-0055 §2).
func (r *ChannelPublicationRepo) LinkFromUnlinked(ctx context.Context,
	sellerID, unlinkedID, publicationID, productID, variantID string) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1 · GELEN KUTUSU SATIRI SİLİNİRKEN VERİSİ GERİ ALINIYOR.
	//
	// `DELETE ... RETURNING`, iki ayrı sorgu yerine tek sorgu: okuyup
	// sonra silmek arada başka bir turun aynı satırı tazelemesine yer
	// bırakırdı.
	//
	// SATIR YOKSA RowsAffected sıfır ve "bulunamadı" dönüyor; kaydın
	// var olup olmadığı sızdırılmıyor (ADR-0036).
	var (
		channel, targetPartnerID, externalID string
		barcode, merchantSKU                 string
		listingTitle, externalStatus, reason string
		raw                                  []byte
		extraStatuses                        []string
	)
	err = tx.QueryRow(ctx, `
		DELETE FROM listing.unlinked_listings
		 WHERE seller_id = $1::uuid AND id = $2::uuid
		RETURNING channel, target_partner_id::text, external_id,
		          barcode, merchant_sku,
		          listing_title, external_status, status_reason,
		          raw_state, extra_statuses`,
		sellerID, unlinkedID).
		Scan(&channel, &targetPartnerID, &externalID,
			&barcode, &merchantSKU,
			&listingTitle, &externalStatus, &reason, &raw,
			&extraStatuses)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	// 2 · YAYIN SATIRI AÇILIYOR.
	//
	// ÇAKIŞMADA ÜZERİNE YAZILIYOR: anahtar (varyant, kanal, hedef
	// satıcı) ile tekil ve o varyantın o hedefte zaten bir satırı
	// olabilir — kanal kurulumu kaydedilmiş ama ilan pazaryerinde başka
	// bir koddan açılmış olabiliyor. İkinci satır açmaya çalışmak
	// tekillik kısıtına takılıp bağlamayı hiç yaptırmazdı.
	//
	// Kanal DEĞERLERİ (barkod, satıcı kodu) pazaryerinden okunan kodlar:
	// ilan orada bu kodlarla duruyor ve mutabakat döngüsü onu bu
	// kodlarla soracak. Boş bırakılsaydı döngü o satırı hiç almazdı
	// (`DueForReconcile` kodsuz satırı atlıyor).
	if _, err := tx.Exec(ctx, `
		INSERT INTO listing.channel_publications
		    (id, seller_id, product_id, variant_id, channel,
		     target_partner_id, barcode, merchant_sku,
		     external_id, listing_title, external_status,
		     external_status_at, last_error, raw_state, extra_statuses)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6::uuid,
		        $7, $8, $9, $10, $11, now(), $12, $13,
		        coalesce($14::text[], '{}'))
		ON CONFLICT (variant_id, channel, target_partner_id)
		  WHERE target_partner_id IS NOT NULL
		DO UPDATE SET
		    product_id = EXCLUDED.product_id,
		    barcode = EXCLUDED.barcode,
		    merchant_sku = EXCLUDED.merchant_sku,
		    external_id = EXCLUDED.external_id,
		    listing_title = EXCLUDED.listing_title,
		    external_status = EXCLUDED.external_status,
		    external_status_at = now(),
		    last_error = EXCLUDED.last_error,
		    raw_state = EXCLUDED.raw_state,
		    -- EK STATÜLER DE TAŞINIYOR: bağlanan ilan kesişen kovalarda
		    -- (arşiv + kara liste) hemen doğru sayılsın; mutabakatı
		    -- beklemek bir tur eksik gösterirdi.
		    extra_statuses = EXCLUDED.extra_statuses,
		    updated_at = now()`,
		publicationID, sellerID, productID, variantID, channel,
		targetPartnerID, barcode, merchantSKU,
		externalID, listingTitle, externalStatus, reason, raw,
		extraStatuses); err != nil {

		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	return tx.Commit(ctx)
}

// ForTarget, BİR MAĞAZANIN bütün ilan satırlarını verir
// (change 20 · "Satıcı / Pazaryeri Ürünleri" ekranı).
//
// SAYFALAMA YOK VE BU BİLEREK BÖYLE. Ekran kova sayılarını gösteriyor
// ve kovalar `Classify` ile Go tarafında türüyor — ham statüden değil,
// stok ve fiyat sayılarından (ADR-0054 §1). SQL o kovaları
// hesaplayamıyor, yani `GROUP BY` ile sayılamıyorlar. Sayfalanmış bir
// okuma yalnız o sayfanın kovasını bilirdi; ekranın istediği şey
// MAĞAZANIN TAMAMININ sayıları.
//
// SINIR MAĞAZA: sorgu (satıcı, kanal, hedef satıcı) ile daraltılmış.
// Kanal ve hedef satıcı boş geçilebilir — o zaman satıcının bütün
// mağazaları geliyor.
//
// ARAMA SQL'DE: pazaryerinin başlığında, satıcı kodunda ve barkodda
// geçiyor. Go tarafında süzülseydi arama sonucu az olan bir mağazada
// bile bütün satırlar ağdan geçerdi.
func (r *ChannelPublicationRepo) ForTarget(ctx context.Context,
	sellerID, channel, targetPartnerID, search string) (
	[]domain.ChannelPublication, error) {

	if strings.TrimSpace(sellerID) == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT cp.id::text, cp.product_id::text, cp.variant_id::text,
		       cp.channel, coalesce(cp.target_partner_id::text, ''),
		       cp.barcode, cp.merchant_sku,
		       cp.list_price::text, cp.sale_price::text,
		       cp.vat_rate::text, cp.stock,
		       cp.external_id, cp.listing_title,
		       cp.external_status, cp.external_status_at,
		       cp.last_error, cp.created_at, cp.extra_statuses
		  FROM listing.channel_publications cp
		 WHERE cp.seller_id = $1::uuid
		   AND ($2 = '' OR cp.channel = $2)
		   AND ($3 = '' OR cp.target_partner_id = $3::uuid)
		   AND ($4 = '' OR cp.listing_title ILIKE '%' || $4 || '%'
		                OR cp.merchant_sku ILIKE '%' || $4 || '%'
		                OR cp.barcode ILIKE '%' || $4 || '%')
		 ORDER BY cp.channel, cp.target_partner_id, cp.variant_id`,
		sellerID, strings.TrimSpace(channel),
		strings.TrimSpace(targetPartnerID), strings.TrimSpace(search))
	if err != nil {
		if isInvalidUUIDText(err) {
			return []domain.ChannelPublication{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.ChannelPublication{}
	for rows.Next() {
		var (
			p               domain.ChannelPublication
			list, sale, vat *string
			stock           *int64
		)
		if err := rows.Scan(&p.ID, &p.ProductID, &p.VariantID,
			&p.Channel, &p.TargetPartnerID,
			&p.Values.Barcode, &p.Values.MerchantSKU,
			&list, &sale, &vat, &stock,
			&p.ExternalID, &p.ListingTitle,
			&p.ExternalStatus, &p.ExternalStatusAt,
			&p.LastError, &p.CreatedAt, &p.ExtraStatuses); err != nil {
			return nil, err
		}
		p.SellerID = sellerID
		if p.Values.ListPrice, err = readMoneyOrNil(list); err != nil {
			return nil, err
		}
		if p.Values.SalePrice, err = readMoneyOrNil(sale); err != nil {
			return nil, err
		}
		if p.Values.VATRate, err = readMoneyOrNil(vat); err != nil {
			return nil, err
		}
		p.Values.Stock = stockFromInt(stock)
		out = append(out, p)
	}
	return out, rows.Err()
}
