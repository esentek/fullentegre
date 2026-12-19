// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ProductRepository port'unu PostgreSQL
//          ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ProductRepo, ürün deposu.
type ProductRepo struct {
	pool *pgxpool.Pool
}

func NewProductRepo(pool *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{pool: pool}
}

// Create, ürünü ve kalem bağlarını TEK İŞLEMDE yazar.
//
// Bir bağ yazılamazsa hiçbiri yazılmıyor: yarım yazılmış ürün hangi
// maldan satıldığını eksik söyler ve stoğu yanlış hesaplanır.
func (r *ProductRepo) Create(ctx context.Context, p *domain.Product) error {
	if p.SellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO catalog.products
		    (id, seller_id, owner_partner_id, title, description,
		     brand_id, category_id, group_code, system_code,
		     source_category_marketplace, source_category_external_id)
		VALUES ($1, $2, $3::uuid, $4, $5,
		        NULLIF($6, '')::uuid, NULLIF($7, '')::uuid, $8, $9,
		        NULLIF($10, ''), NULLIF($11, ''))`,
		p.ID, p.SellerID, p.OwnerPartnerID, p.Title, p.Description,
		p.BrandID, p.CategoryID, p.GroupCode, p.SystemCode,
		p.SourceCategoryMarketplace, p.SourceCategoryExternalID); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		if isUniqueViolation(err) {
			// HANGİ KURALIN KESTİĞİ AYIRT EDİLİYOR: aynı tabloda iki
			// tekil indeks var ve kullanıcıya yanlış sebebi yazmak
			// aramayı yanlış yere yolluyor.
			if constraintName(err) == "ux_products_system_code" {
				return domain.ErrProductSystemCodeTaken(p.SystemCode)
			}
			return domain.ErrProductGroupCodeTaken(p.GroupCode)
		}
		return err
	}
	if err := writeVariants(ctx, tx, p); err != nil {
		return err
	}
	if err := writeImages(ctx, tx, p); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Update, ürünü yazar ve bağlarını BAŞTAN kurar.
func (r *ProductRepo) Update(ctx context.Context, p *domain.Product) error {
	if p.SellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE catalog.products
		   SET title = $3, description = $4,
		       owner_partner_id = $5::uuid,
		       brand_id = NULLIF($6, '')::uuid,
		       category_id = NULLIF($7, '')::uuid,
		       system_code = $10,
		       -- GRUP KODUNA DOKUNULMUYOR: kanal kartının kimliği.
		       -- Değişirse kart bölünür ve eski karttaki yorumlar kopar.
		       -- İKİ KATEGORİ ALANI DA YAZILIYOR ama handler yalnız aktif
		       -- modunkini dolduruyor; diğeri okunduğu gibi geri geliyor.
		       -- Böylece mod değiştirip geri dönünce eski kategori yerinde
		       -- duruyor (ADR-0044 §8).
		       source_category_marketplace = NULLIF($8, ''),
		       source_category_external_id = NULLIF($9, ''),
		       updated_at = now()
		 WHERE id = $1 AND seller_id = $2`,
		p.ID, p.SellerID, p.Title, p.Description,
		p.OwnerPartnerID, p.BrandID, p.CategoryID,
		p.SourceCategoryMarketplace, p.SourceCategoryExternalID,
		p.SystemCode)
	if err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}

	// VARYANT SATIRI KORUNUYOR, SİLİNİP YENİDEN YAZILMIYOR (ADR-0052).
	//
	// Varyant kimliğine ÜÇ ŞEY BAĞLI ve hepsi ON DELETE CASCADE ile
	// düşüyor: kanal yayını (pazaryerine özel barkod ve satıcı kodu),
	// kanal öznitelik değerleri (Cinsiyet, Renk, Beden) ve kalem
	// bağları. Varyantlar her kaydetmede silinip yeniden yazıldığında
	// bunların hepsi uçuyordu; kullanıcı yalnız ürün başlığını
	// düzeltse bile pazaryeri bilgileri siliniyordu.
	if err := syncVariants(ctx, tx, p); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.product_images
		 WHERE product_id = $1 AND seller_id = $2`,
		p.ID, p.SellerID); err != nil {
		return err
	}
	if err := writeImages(ctx, tx, p); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// writeItemLinks, BİR VARYANTIN kalem bağlarını işlemin içinde yazar
// (ADR-0049 §1).
//
// VARYANTTAN SONRA ÇAĞRILIYOR: yabancı anahtar varyant satırına bakıyor,
// varyant yazılmadan bağ yazılamaz.
func writeItemLinks(ctx context.Context, tx pgx.Tx, sellerID string,
	v domain.ProductVariant) error {

	for _, b := range v.Items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.product_items
			    (id, seller_id, variant_id, item_id, quantity)
			VALUES ($1, $2, $3, $4, $5)`,
			b.ID, sellerID, v.ID, b.ItemID, b.Quantity.String()); err != nil {
			if isUniqueViolation(err) {
				return domain.ErrProductItemDuplicate(b.ItemID)
			}
			if isInvalidUUIDText(err) {
				return domain.ErrItemNotFound()
			}
			return err
		}
	}
	return nil
}

// syncVariants, varyant listesini KİMLİK KORUYARAK eşitler.
//
// ÜÇ ADIM: listede olmayan varyant siliniyor, kalanların sırası geçici
// olarak öteleniyor, sonra hepsi kimliğiyle yazılıyor.
//
// SIRA NEDEN ÖTELENİYOR: (product_id, position) tekil. Kullanıcı iki
// varyantın yerini değiştirdiğinde ara adımda iki satır aynı sırayı
// taşıyor ve kısıt kesiyor. Öteleme çakışmayı kaldırıyor.
func syncVariants(ctx context.Context, tx pgx.Tx, p *domain.Product) error {
	kalan := make([]string, 0, len(p.Variants))
	for _, v := range p.Variants {
		kalan = append(kalan, v.ID)
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.product_variants
		 WHERE product_id = $1 AND seller_id = $2
		   AND NOT (id = ANY($3::uuid[]))`,
		p.ID, p.SellerID, kalan); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE catalog.product_variants
		   SET position = position + $3
		 WHERE product_id = $1 AND seller_id = $2`,
		p.ID, p.SellerID, positionOffset); err != nil {
		return err
	}

	return writeVariants(ctx, tx, p)
}

// positionOffset, sıra çakışmasını kaldıran geçici öteleme.
//
// EKSİ DEĞİL ARTI: şemadaki ck_product_variants_position kısıtı sıranın
// birden küçük olmasını yasaklıyor.
const positionOffset = 100000

// writeVariants, varyantları işlemin içinde yazar.
func writeVariants(ctx context.Context, tx pgx.Tx, p *domain.Product) error {
	for _, v := range p.Variants {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.product_variants
			    (id, seller_id, product_id, position,
			     barcode, merchant_sku, list_price, sale_price, vat_rate,
			     dimensional_weight, label, stock)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (id) DO UPDATE SET
			    position = EXCLUDED.position,
			    barcode = EXCLUDED.barcode,
			    merchant_sku = EXCLUDED.merchant_sku,
			    list_price = EXCLUDED.list_price,
			    sale_price = EXCLUDED.sale_price,
			    vat_rate = EXCLUDED.vat_rate,
			    dimensional_weight = EXCLUDED.dimensional_weight,
			    label = EXCLUDED.label,
			    stock = EXCLUDED.stock,
			    updated_at = now()`,
			v.ID, p.SellerID, p.ID, v.Position,
			v.Barcode, v.MerchantSKU,
			moneyArg(v.ListPrice), moneyArg(v.SalePrice), moneyArg(v.VATRate),
			quantityArg(v.DimensionalWeight), v.Label,
			quantityArg(v.Stock)); err != nil {
			if isUniqueViolation(err) {
				if constraintName(err) ==
					"ux_product_variants_merchant_sku" {
					return domain.ErrVariantMerchantSKUTaken(v.MerchantSKU)
				}
				return domain.ErrVariantBarcodeDuplicate(v.Barcode)
			}
			return err
		}
		// KALEM BAĞLARI BAŞTAN YAZILIYOR: varyant kimliği korunduğu
		// için eski bağlar kendiliğinden düşmüyor.
		if _, err := tx.Exec(ctx, `
			DELETE FROM catalog.product_items
			 WHERE variant_id = $1 AND seller_id = $2`,
			v.ID, p.SellerID); err != nil {
			return err
		}
		if err := writeItemLinks(ctx, tx, p.SellerID, v); err != nil {
			return err
		}
	}
	return nil
}

// writeImages, ürün görsellerini işlemin içinde yazar.
func writeImages(ctx context.Context, tx pgx.Tx, p *domain.Product) error {
	for _, img := range p.Images {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.product_images
			    (id, seller_id, product_id, position, source,
			     original_url, local_path, public_url, content_type,
			     byte_size, public_delete_token)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,
			        NULLIF($10, 0)::bigint, $11)`,
			img.ID, p.SellerID, p.ID, img.Position, string(img.Source),
			img.OriginalURL, img.LocalPath, img.PublicURL,
			img.ContentType, img.ByteSize, img.PublicDeleteToken); err != nil {
			return err
		}
	}
	return nil
}

// quantityArg, boş olabilen miktarı sorgu argümanına çevirir.
func quantityArg(q *domain.Quantity) any {
	if q == nil {
		return nil
	}
	return q.String()
}

// readVariants, ürünlerin varyantlarını TEK SORGUDA okur.
//
// Ürün başına sorgu açılsa yüz ürünlük sayfa yüz sorgu ederdi.
func (r *ProductRepo) readVariants(ctx context.Context,
	sellerID string, productIDs []string) (map[string][]domain.ProductVariant, error) {

	out := map[string][]domain.ProductVariant{}
	if len(productIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, product_id::text, position,
		       barcode, merchant_sku,
		       list_price::text, sale_price::text, vat_rate::text,
		       dimensional_weight::text, label, stock::text
		  FROM catalog.product_variants
		 WHERE seller_id = $1 AND product_id = ANY($2::uuid[])
		 ORDER BY product_id, position`, sellerID, productIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			v                            domain.ProductVariant
			list, sale, vat, desi, stock *string
		)
		if err := rows.Scan(&v.ID, &v.ProductID, &v.Position,
			&v.Barcode, &v.MerchantSKU, &list, &sale, &vat, &desi,
			&v.Label, &stock); err != nil {
			return nil, err
		}
		if v.Stock, err = readQuantityOrNil(stock); err != nil {
			return nil, err
		}
		v.SellerID = sellerID
		if v.ListPrice, err = readMoneyOrNil(list); err != nil {
			return nil, err
		}
		if v.SalePrice, err = readMoneyOrNil(sale); err != nil {
			return nil, err
		}
		if v.VATRate, err = readMoneyOrNil(vat); err != nil {
			return nil, err
		}
		if v.DimensionalWeight, err = readQuantityOrNil(desi); err != nil {
			return nil, err
		}
		out[v.ProductID] = append(out[v.ProductID], v)
	}
	return out, rows.Err()
}

// readImages, ürünlerin görsellerini TEK SORGUDA okur.
func (r *ProductRepo) readImages(ctx context.Context,
	sellerID string, productIDs []string) (map[string][]domain.ProductImage, error) {

	out := map[string][]domain.ProductImage{}
	if len(productIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, product_id::text, position, source,
		       original_url, local_path, public_url, content_type,
		       COALESCE(byte_size, 0), public_delete_token
		  FROM catalog.product_images
		 WHERE seller_id = $1 AND product_id = ANY($2::uuid[])
		 ORDER BY product_id, position`, sellerID, productIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			img    domain.ProductImage
			source string
		)
		if err := rows.Scan(&img.ID, &img.ProductID, &img.Position, &source,
			&img.OriginalURL, &img.LocalPath, &img.PublicURL,
			&img.ContentType, &img.ByteSize, &img.PublicDeleteToken); err != nil {
			return nil, err
		}
		img.SellerID = sellerID
		img.Source = domain.ImageSource(source)
		out[img.ProductID] = append(out[img.ProductID], img)
	}
	return out, rows.Err()
}

// FindByID, ürünü bağlarıyla birlikte satıcı kimliğiyle arar.
func (r *ProductRepo) FindByID(ctx context.Context,
	sellerID, productID string) (*domain.Product, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	var (
		p               domain.Product
		brand, category *string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, seller_id::text, owner_partner_id::text,
		       title, description,
		       brand_id::text, category_id::text, group_code, system_code,
		       COALESCE(source_category_marketplace, ''),
		       COALESCE(source_category_external_id, '')
		  FROM catalog.products
		 WHERE id = $1 AND seller_id = $2`, productID, sellerID).
		Scan(&p.ID, &p.SellerID, &p.OwnerPartnerID, &p.Title, &p.Description,
			&brand, &category, &p.GroupCode, &p.SystemCode,
			&p.SourceCategoryMarketplace, &p.SourceCategoryExternalID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	p.BrandID = emptyIfNull(brand)
	p.CategoryID = emptyIfNull(category)

	_, byVariant, err := r.readItemLinks(ctx, sellerID, []string{p.ID})
	if err != nil {
		return nil, err
	}

	variants, err := r.readVariants(ctx, sellerID, []string{p.ID})
	if err != nil {
		return nil, err
	}
	p.Variants = variants[p.ID]
	for i := range p.Variants {
		p.Variants[i].Items = byVariant[p.Variants[i].ID]
	}

	images, err := r.readImages(ctx, sellerID, []string{p.ID})
	if err != nil {
		return nil, err
	}
	p.Images = images[p.ID]
	return &p, nil
}

// List, süzülmüş ürün listesini ve toplam sayıyı verir.
func (r *ProductRepo) List(ctx context.Context,
	f application.ProductFilter) ([]application.ProductRow, int, error) {

	if f.SellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	conditions := []string{"p.seller_id = $1"}
	args := []any{f.SellerID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions,
			strings.Replace(condition, "?", "$"+strconv.Itoa(len(args)), 1))
	}
	if f.Search != "" {
		// AYNI DESEN İKİ KOLONDA: tek argüman, iki yer tutucu. ekle()
		// yalnız ilk soru işaretini numaralandırdığı için koşul elle
		// kuruluyor.
		args = append(args, likeContains(f.Search))
		n := "$" + strconv.Itoa(len(args))
		// BARKOD ARTIK VARYANTTA: arama ürünün herhangi bir varyantının
		// barkoduna ya da satıcı koduna bakıyor. EXISTS kullanılıyor
		// çünkü birleştirme (join) aynı ürünü varyant sayısı kadar
		// tekrarlardı ve sayfalama bozulurdu.
		conditions = append(conditions,
			"(p.title ILIKE "+n+likeEscapeClause+" OR EXISTS ("+
				"SELECT 1 FROM catalog.product_variants pv "+
				" WHERE pv.product_id = p.id "+
				"   AND (pv.barcode ILIKE "+n+likeEscapeClause+
				" OR pv.merchant_sku ILIKE "+n+likeEscapeClause+")))")
	}
	if f.CategoryID != "" {
		add("p.category_id = ?::uuid", f.CategoryID)
	}
	// AKILLI MOD SÜZGECİ AYRI KOLONDA: iki kategori alanı ayrı duruyor
	// (ADR-0044 §8) ve ekran hangisi aktifse onunla süzüyor.
	if f.SourceCategoryExternalID != "" {
		add("p.source_category_external_id = ?", f.SourceCategoryExternalID)
		if f.SourceCategoryMarketplace != "" {
			add("p.source_category_marketplace = ?", f.SourceCategoryMarketplace)
		}
	}

	args = append(args, f.Limit, f.Offset)
	limitArg := strconv.Itoa(len(args) - 1)
	offsetArg := strconv.Itoa(len(args))

	rows, err := r.pool.Query(ctx, `
		SELECT p.id::text, p.title, p.description,
		       v.sale_price::text, v.vat_rate::text,
		       p.brand_id::text, COALESCE(b.name, ''),
		       p.category_id::text, COALESCE(c.name, ''),
		       COALESCE(v.barcode, ''),
		       COALESCE(source_category_marketplace, ''),
		       COALESCE(source_category_external_id, ''),
		       COALESCE(vc.n, 0) AS variant_count,
		       COALESCE(img.url, '') AS image_url,
		       COUNT(*) OVER () AS total
		  FROM catalog.products p
		  LEFT JOIN catalog.brands b             ON b.id = p.brand_id
		  LEFT JOIN catalog.product_categories c ON c.id = p.category_id
		  -- LİSTEDE İLK VARYANTIN FİYATI VE BARKODU GÖSTERİLİYOR.
		  --
		  -- Fiyat ve barkod artık varyantın alanı; listede her varyantı
		  -- ayrı satır yapmak ürün listesini varyant listesine çevirirdi.
		  -- İlk varyant gösteriliyor, kaç varyant olduğu ayrı kolonda.
		  LEFT JOIN LATERAL (
		        SELECT barcode, sale_price, vat_rate
		          FROM catalog.product_variants
		         WHERE product_id = p.id
		         ORDER BY position
		         LIMIT 1
		  ) v ON TRUE
		  LEFT JOIN LATERAL (
		        SELECT count(*) AS n
		          FROM catalog.product_variants
		         WHERE product_id = p.id
		  ) vc ON TRUE
		  -- VİTRİN GÖRSELİ: position'ı en küçük olan görselin adresi.
		  --
		  -- AYNI SORGUDA, satır başına ayrı sorgu açmadan: yüz ürünlük
		  -- sayfa yüz sorgu ederdi. Listeye yalnız tek adres giriyor;
		  -- görsellerin tamamı tek ürün sorgusunda dönüyor.
		  --
		  -- SATICI KOŞULU ALT SORGUDA DA VAR (ADR-0036): görsel satırı
		  -- kendi satıcı kimliğini taşıyor ve sorgu onsuz çalışmıyor.
		  LEFT JOIN LATERAL (
		        SELECT COALESCE(NULLIF(original_url, ''), public_url) AS url
		          FROM catalog.product_images
		         WHERE seller_id = p.seller_id AND product_id = p.id
		         ORDER BY position
		         LIMIT 1
		  ) img ON TRUE
		 WHERE `+strings.Join(conditions, " AND ")+`
		 ORDER BY p.title
		 LIMIT $`+limitArg+` OFFSET $`+offsetArg, args...)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []application.ProductRow{}, 0, nil
		}
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.ProductRow{}
	productIDs := []string{}
	total := 0
	for rows.Next() {
		var (
			s               application.ProductRow
			price, vat      *string
			brand, category *string
		)
		if err := rows.Scan(&s.ID, &s.Title, &s.Description,
			&price, &vat, &brand, &s.BrandName, &category, &s.CategoryName,
			&s.Barcode, &s.SourceCategoryMarketplace,
			&s.SourceCategoryExternalID, &s.VariantCount, &s.ImageURL,
			&total); err != nil {
			return nil, 0, err
		}
		if s.SalePrice, err = readMoneyOrNil(price); err != nil {
			return nil, 0, err
		}
		if s.VATRate, err = readMoneyOrNil(vat); err != nil {
			return nil, 0, err
		}
		s.BrandID = emptyIfNull(brand)
		s.CategoryID = emptyIfNull(category)
		out = append(out, s)
		productIDs = append(productIDs, s.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) == 0 {
		return out, 0, nil
	}

	// BAĞLAR TEK SORGUDA: ürün başına sorgu açılsa yüz ürünlük sayfa yüz
	// sorgu ederdi.
	byProduct, _, err := r.readItemLinks(ctx, f.SellerID, productIDs)
	if err != nil {
		return nil, 0, err
	}
	for i := range out {
		out[i].Items = byProduct[out[i].ID]
	}
	return out, total, nil
}

// readItemLinks, verilen ürünlerin kalem bağlarını tek sorguda verir.
//
// İKİ İNDEKS DÖNÜYOR: biri varyant kimliğine göre (ADR-0049 §1: bağ
// varyantın), biri ürün kimliğine göre (ürün listesi satırı "bu ürün
// hangi kalemlere dokunuyor" diye soruyor). Tek sorgu, iki okuma.
//
// BAĞ VARYANTA BAĞLI, SORGU ÜRÜNDEN GİRİYOR: tablo artık product_id
// taşımıyor, varyant satırı üzerinden birleştiriliyor.
func (r *ProductRepo) readItemLinks(ctx context.Context, sellerID string,
	productIDs []string) (
	byProduct map[string][]domain.ProductItemLink,
	byVariant map[string][]domain.ProductItemLink, err error) {

	byProduct = map[string][]domain.ProductItemLink{}
	byVariant = map[string][]domain.ProductItemLink{}
	if len(productIDs) == 0 {
		return byProduct, byVariant, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT v.product_id::text, b.variant_id::text, b.id::text,
		       b.item_id::text, b.quantity::text
		  FROM catalog.product_items b
		  JOIN catalog.product_variants v ON v.id = b.variant_id
		 WHERE b.seller_id = $1 AND v.product_id = ANY($2::uuid[])
		 ORDER BY b.created_at, b.id`, sellerID, productIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return byProduct, byVariant, nil
		}
		return nil, nil, err
	}
	defer rows.Close()

	seen := map[string]bool{}
	for rows.Next() {
		var productID, variantID, linkID, itemID, quantityRaw string
		if err := rows.Scan(&productID, &variantID, &linkID, &itemID,
			&quantityRaw); err != nil {
			return nil, nil, err
		}
		mustQuantity, err := domain.ParseQuantity(quantityRaw)
		if err != nil {
			return nil, nil, err
		}
		link := domain.ProductItemLink{
			ID: linkID, ItemID: itemID, Quantity: mustQuantity,
		}
		byVariant[variantID] = append(byVariant[variantID], link)
		// AYNI KALEM İKİ VARYANTTA DURUYORSA ÜRÜN LİSTESİNDE BİR KEZ:
		// satır "kaç kaleme dokunuyor" diyor, "kaç bağ var" demiyor.
		if key := productID + "|" + itemID; !seen[key] {
			seen[key] = true
			byProduct[productID] = append(byProduct[productID], link)
		}
	}
	return byProduct, byVariant, rows.Err()
}

// Delete, ürünü siler. Bağları cascade ile gidiyor; KALEM ve defteri
// etkilenmiyor.
func (r *ProductRepo) Delete(ctx context.Context, sellerID, productID string) error {
	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM catalog.products
		 WHERE id = $1 AND seller_id = $2`, productID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// BoundProductNames, bir KALEME bağlı ürünlerin adlarını verir.
//
// Kalem silme engelinin dördüncüsü için: ürüne bağlı kalem silinemiyor ve
// hangi ürüne bağlı olduğu kullanıcıya yazılıyor.
func (r *ProductRepo) BoundProductNames(ctx context.Context,
	sellerID, itemID string) ([]string, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT p.title
		  FROM catalog.product_items pi
		  JOIN catalog.product_variants v ON v.id = pi.variant_id
		  JOIN catalog.products p ON p.id = v.product_id
		 WHERE pi.seller_id = $1 AND pi.item_id = $2
		 ORDER BY p.title`, sellerID, itemID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// moneyArg, boş parayı veritabanı NULL'una çeviriyor.
func moneyArg(m *domain.Money) any {
	if m == nil {
		return nil
	}
	return m.String()
}

// readMoneyOrNil, NULL parayı "değer yok" sayar.
func readMoneyOrNil(s *string) (*domain.Money, error) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, nil
	}
	m, err := domain.ParseMoney(*s)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// readQuantityOrNil, NULL miktarı "değer yok" sayar.
func readQuantityOrNil(s *string) (*domain.Quantity, error) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, nil
	}
	q, err := domain.ParseQuantity(*s)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

// CountBySourceCategory, verilen uç kategorilere bağlı ürün sayılarını
// döndürür.
//
// DEĞİŞİKLİK ŞERİDİ BUNU KULLANIYOR. "Bebek Diş Macunu silindi" tek başına
// bilgi; "senin 3 ürünün oradaydı" eyleme çağrı. Sayı serviste değil
// burada hesaplanıyor: servis kimin hangi ürünü olduğunu bilmiyor ve
// bilmemeli (ADR-0044).
//
// TEK SORGU: kategori başına sorgu açılsa yüz satırlık şerit yüz sorgu
// ederdi.
func (r *ProductRepo) CountBySourceCategory(ctx context.Context,
	sellerID, marketplace string, externalIDs []string) (
	map[string]int, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if len(externalIDs) == 0 {
		return map[string]int{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT source_category_external_id, count(*)
		  FROM catalog.products
		 WHERE seller_id = $1
		   AND source_category_marketplace = $2
		   AND source_category_external_id = ANY($3::text[])
		 GROUP BY source_category_external_id`,
		sellerID, marketplace, externalIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	numbers := make(map[string]int, len(externalIDs))
	for rows.Next() {
		var externalID string
		var quantity int
		if err := rows.Scan(&externalID, &quantity); err != nil {
			return nil, err
		}
		numbers[externalID] = quantity
	}
	return numbers, rows.Err()
}

// VariantsByCodes, verilen barkod ya da satıcı kodlarının hangi
// varyanta karşılık geldiğini verir (change 20 · 11.3).
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor. Yalnız kodla sorulsaydı başka bir firmanın varyantı döner
// ve pazaryerinden çekilen ilan o varyanta aday gösterilirdi.
//
// BOŞ KOD SÜZÜLÜYOR: kolonlar boş dizeyle dolu olabiliyor (barkod
// hiçbir kanalda zorunlu değil) ve boş kod aranırsa bütün barkodsuz
// varyantlar eşleşirdi.
//
// BİR KOD BİRDEN ÇOK VARYANTA DÜŞEBİLİYOR: barkod yalnız ÜRÜN İÇİNDE
// tekil (`ux_product_variants_barcode`), kurulum genelinde değil. Aynı
// malı iki ayrı adla satan iki ürün aynı barkodu taşıyabiliyor. Bu
// yüzden satırların hepsi dönüyor; hangisinin aday olacağına çağıran
// karar veriyor — ve birden fazlaysa aday göstermiyor, çünkü yanlış
// bağlanan ilan yanlış ürünün stoğunu pazaryerine yazar.
func (r *ProductRepo) VariantsByCodes(ctx context.Context,
	sellerID string, codes []string) (
	[]application.VariantCodeMatch, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	temiz := make([]string, 0, len(codes))
	for _, c := range codes {
		if t := strings.TrimSpace(c); t != "" {
			temiz = append(temiz, t)
		}
	}
	if len(temiz) == 0 {
		return []application.VariantCodeMatch{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT pv.product_id::text, pv.id::text,
		       pv.barcode, pv.merchant_sku
		  FROM catalog.product_variants pv
		 WHERE pv.seller_id = $1
		   AND (pv.barcode = ANY($2::text[])
		     OR pv.merchant_sku = ANY($2::text[]))
		 ORDER BY pv.product_id, pv.position`, sellerID, temiz)
	if err != nil {
		// Geçersiz UUID metniyle kayıt zaten var olamaz: eşleşme yok
		// sayılıyor, sorgu 500 dönmüyor.
		if isInvalidUUIDText(err) {
			return []application.VariantCodeMatch{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []application.VariantCodeMatch{}
	for rows.Next() {
		var m application.VariantCodeMatch
		if err := rows.Scan(&m.ProductID, &m.VariantID, &m.Barcode,
			&m.MerchantSKU); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SummariesByIDs, verilen ürünlerin başlığını, ilk görselinin yerel
// yolunu ve varyant sayısını TEK SORGUDA verir (change 20).
//
// KAYIT SAHİPLİĞİ (ADR-0036): sorgu satıcı kimliğiyle birlikte
// çalışıyor; başka firmanın ürünü dönmüyor.
//
// GÖRSEL VE VARYANT SAYISI ALT SORGUDAN: ürün tablosuna `LEFT JOIN`
// atılsaydı çok varyantlı ve çok görselli üründe satır çoğalır, başlık
// tekrar tekrar gelirdi. Alt sorgu her ürün için tek değer üretiyor.
//
// BULUNAMAYAN ÜRÜN SONUÇTA YOK, hata değil: çağıran onu boş başlık
// sayıyor ve ekran kimliği gösteriyor.
func (r *ProductRepo) SummariesByIDs(ctx context.Context,
	sellerID string, productIDs []string) (
	[]application.ProductSummary, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	temiz := make([]string, 0, len(productIDs))
	for _, id := range productIDs {
		if t := strings.TrimSpace(id); t != "" {
			temiz = append(temiz, t)
		}
	}
	if len(temiz) == 0 {
		return []application.ProductSummary{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.id::text, p.title,
		       coalesce((SELECT coalesce(nullif(pi.public_url, ''),
		                                 pi.original_url)
		                   FROM catalog.product_images pi
		                  WHERE pi.product_id = p.id
		                  ORDER BY pi.position
		                  LIMIT 1), ''),
		       (SELECT count(*) FROM catalog.product_variants pv
		         WHERE pv.product_id = p.id)
		  FROM catalog.products p
		 WHERE p.seller_id = $1 AND p.id = ANY($2::uuid[])`,
		sellerID, temiz)
	if err != nil {
		// Geçersiz UUID metniyle kayıt zaten var olamaz: sonuç boş
		// dönüyor, sorgu 500 dönmüyor.
		if isInvalidUUIDText(err) {
			return []application.ProductSummary{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []application.ProductSummary{}
	for rows.Next() {
		var s application.ProductSummary
		if err := rows.Scan(&s.ID, &s.Title, &s.ImageURL,
			&s.VariantCount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RecordUploadedImage, yükleme ucunun ürettiği görseli satıcısıyla yazar.
//
// KİMLİK TEKİL VE SAHİBİ DEĞİŞMİYOR: aynı kimlik ikinci kez yazılmaya
// kalkılırsa (olmaması gerekir, ad rastgele) var olan satıcı korunuyor ve
// yalnız aynı satıcının kaydı güncelleniyor.
func (r *ProductRepo) RecordUploadedImage(ctx context.Context,
	img application.UploadedImage) error {

	if img.SellerID == "" {
		return domain.ErrOwnerRequired()
	}
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.uploaded_images
		    (image_id, seller_id, public_url, public_delete_token,
		     content_type, byte_size)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, 0)::bigint)
		ON CONFLICT (image_id) DO UPDATE
		   SET public_url = EXCLUDED.public_url,
		       public_delete_token = EXCLUDED.public_delete_token
		 WHERE catalog.uploaded_images.seller_id = EXCLUDED.seller_id`,
		img.ImageID, img.SellerID, img.PublicURL, img.PublicDeleteToken,
		img.ContentType, img.ByteSize)
	if err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrOwnerRequired()
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductImageUnknown()
	}
	return nil
}

// FindUploadedImage, satıcının yüklediği görseli kimliğiyle arar.
//
// SATICI KİMLİĞİYLE BİRLİKTE (ADR-0036): başka satıcının görseli "yok"
// dönüyor, "senin değil" demiyor.
func (r *ProductRepo) FindUploadedImage(ctx context.Context,
	sellerID, imageID string) (*application.UploadedImage, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	img := application.UploadedImage{ImageID: imageID, SellerID: sellerID}
	err := r.pool.QueryRow(ctx, `
		SELECT public_url, public_delete_token, content_type,
		       COALESCE(byte_size, 0)
		  FROM catalog.uploaded_images
		 WHERE image_id = $1 AND seller_id = $2`, imageID, sellerID).
		Scan(&img.PublicURL, &img.PublicDeleteToken, &img.ContentType,
			&img.ByteSize)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrProductImageUnknown()
		}
		return nil, err
	}
	return &img, nil
}

// SetImagePublicURL, ürün görselinin herkese açık adresini yeniler.
func (r *ProductRepo) SetImagePublicURL(ctx context.Context,
	sellerID, productImageID, url, deleteToken string) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE catalog.product_images
		   SET public_url = $3, public_delete_token = $4,
		       public_verified_at = now(), updated_at = now()
		 WHERE id = $1 AND seller_id = $2`,
		productImageID, sellerID, url, deleteToken)
	if err != nil && isInvalidUUIDText(err) {
		return domain.ErrItemNotFound()
	}
	return err
}

// PublicURLInUse, adresin satıcının bir ürün görselinde hâlâ kullanılıp
// kullanılmadığını söyler.
func (r *ProductRepo) PublicURLInUse(ctx context.Context,
	sellerID, url string) (bool, error) {

	if sellerID == "" || url == "" {
		return false, nil
	}
	var inUse bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM catalog.product_images
		                WHERE seller_id = $1 AND public_url = $2)`,
		sellerID, url).Scan(&inUse)
	if err != nil && isInvalidUUIDText(err) {
		return false, nil
	}
	return inUse, err
}
