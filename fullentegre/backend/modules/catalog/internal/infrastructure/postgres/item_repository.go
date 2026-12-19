// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ItemRepository port'unu PostgreSQL ile
//          karşılar (ADR-0006, ADR-0016). Her modül kendi şemasında yaşar.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ItemRepo, kalem deposunun PostgreSQL uygulaması.
type ItemRepo struct {
	pool *pgxpool.Pool
}

func NewItemRepo(pool *pgxpool.Pool) *ItemRepo { return &ItemRepo{pool: pool} }

// itemFields, kalem okuyan her sorgunun kolon listesi. Tek yerde duruyor
// ki sorgular arasında ayrışmasın.
const itemFields = `
	i.id, i.seller_id, i.name, i.stock_code, i.unit_id, i.item_type,
	i.barcode, i.supplier_barcode, i.vat_rate::text, i.low_stock_threshold::text,
	i.brand_id, i.shelf_location, i.purchase_url, i.description,
	i.default_supplier_id, i.group_id`

// Create, kalemi, özelliklerini ve varsa açılış fişiyle hareketini TEK
// işlemde yazar.
//
// Tek işlem olmasının sebebi: yarısı yazılmış kalem olmaz. Kalem yazılıp
// açılış hareketi yazılamazsa kullanıcı eldeki miktarı sıfır görür ve
// sebebini hiçbir yerde bulamaz.
func (r *ItemRepo) Create(ctx context.Context, item *domain.Item,
	attrs []domain.Attribute, opening *domain.StockMovement,
	openingDoc *domain.StockDocument) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO catalog.items
			(id, seller_id, name, stock_code, unit_id, item_type,
			 barcode, supplier_barcode, vat_rate, low_stock_threshold,
			 brand_id, shelf_location, purchase_url, description,
			 default_supplier_id, group_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::numeric,$10::numeric,$11,$12,$13,$14,$15,$16)`,
		item.ID, item.SellerID, item.Name, item.StockCode, item.UnitID,
		string(item.Type), item.Barcode, item.SupplierBarcode,
		optionalQuantityText(item.VATRate), optionalQuantityText(item.LowStockThreshold),
		nullIfEmpty(item.BrandID), item.ShelfLocation, item.PurchaseURL,
		item.Description, nullIfEmpty(item.DefaultSupplierID),
		nullIfEmpty(item.GroupID))
	if err != nil {
		return r.writeError(err, item.StockCode)
	}

	for _, a := range attrs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.item_attributes
				(id, seller_id, item_id, attr_key, attr_value,
				 value_type, attr_number, attr_formula)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7)`,
			item.SellerID, item.ID, a.Key, a.Value,
			attributeValueType(a), numberAttributeJSON(a), formulaAttributeJSON(a)); err != nil {
			if isUniqueViolation(err) {
				return domain.ErrAttributeKeyDuplicate(a.Key)
			}
			return err
		}
	}

	if openingDoc != nil && opening != nil {
		if err := writeDocument(ctx, tx, openingDoc, []domain.StockMovement{*opening}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Update, kalemin tarifini günceller. Eldeki miktara dokunmuyor — bakiye
// zaten bu tabloda tutulmuyor.
func (r *ItemRepo) Update(ctx context.Context, item *domain.Item) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE catalog.items
		   SET name = $3, stock_code = $4, unit_id = $5, item_type = $6,
		       barcode = $7, supplier_barcode = $8,
		       vat_rate = $9::numeric,
		       low_stock_threshold = $10::numeric,
		       brand_id = $11, shelf_location = $12, purchase_url = $13,
		       description = $14, default_supplier_id = $15,
		       group_id = $16,
		       updated_at = now()
		 WHERE id = $1 AND seller_id = $2`,
		item.ID, item.SellerID, item.Name, item.StockCode, item.UnitID,
		string(item.Type), item.Barcode, item.SupplierBarcode,
		optionalQuantityText(item.VATRate), optionalQuantityText(item.LowStockThreshold),
		nullIfEmpty(item.BrandID), item.ShelfLocation, item.PurchaseURL,
		item.Description, nullIfEmpty(item.DefaultSupplierID),
		nullIfEmpty(item.GroupID))
	if err != nil {
		return r.writeError(err, item.StockCode)
	}
	// Satıcı eşleşmediyse hiçbir satır güncellenmiyor: başka satıcının
	// kalemi sessizce değiştirilemiyor (ADR-0036).
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// RootNames, ANA KALEM adlarını döndürür.
//
// Kaynak `catalog.item_groups`: ana kalem bir KALEM DEĞİL, kategori.
// Önce kalemlerin içinden çıkarım yapılıyordu ve içeriği girilmemiş asıl
// kalemler de ana kalem sayılıyordu; artık kategori kendi tablosunda ve
// tahmin yok.
//
// Ad zaten tekil (uq_item_groups_name), tekilleştirmeye gerek yok.
//
// Sıralama üç kademeli ve sırası bilinçli:
//
//  1. Aranan metinle BAŞLAYANLAR önce — "A4" yazınca "A4 Kağıt" en üstte,
//     "Renkli A4" altında.
//  2. Sonra KISA olan — kısa ad genellikle aranan şeyin kendisi, uzun ad
//     onun bir türevi.
//  3. Sonra alfabetik — eşitlikte sıranın her çağrıda aynı olması için.
func (r *ItemRepo) RootNames(ctx context.Context, sellerID, search string, limit int) (
	[]string, int, error,
) {
	if sellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	// Süzgeç ILIKE ile: kullanıcı büyük küçük harf ayırmadan arıyor.
	// Desen parametre olarak gidiyor, dizeye gömülmüyor.
	pattern := likeContains(search)
	prefix := escapeLike(search) + "%"

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM (
			SELECT i.name
			  FROM catalog.item_groups i
			 WHERE i.seller_id = $1
			   AND ($2 = '' OR i.name ILIKE $3 ESCAPE '\')
		) t`, sellerID, search, pattern).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT i.name
		  FROM catalog.item_groups i
		 WHERE i.seller_id = $1
		   AND ($2 = '' OR i.name ILIKE $3 ESCAPE '\')
		 ORDER BY (CASE WHEN i.name ILIKE $4 ESCAPE '\' THEN 0 ELSE 1 END),
		          length(i.name), i.name
		 LIMIT $5`, sellerID, search, pattern, prefix, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, 0, err
		}
		out = append(out, name)
	}
	return out, total, rows.Err()
}

// Delete, kalemi kendi özellikleri ve kendi içerik satırlarıyla birlikte
// TEK işlemde siler.
//
// Üç silme ayrı ayrı yazılıyor, veritabanına `ON DELETE CASCADE`
// bırakılmıyor: hangi tablonun kalemle birlikte öldüğü şemada değil burada
// görünsün. Sıra da bundan: önce yaprak satırlar, en son kalem.
//
// Silinen YALNIZ kalemin KENDİ içerik satırları (item_id = kalem). Kalemi
// BİLEŞEN olarak kullanan satırlara (component_item_id = kalem) hiç
// dokunulmuyor; onlar zaten silmeyi engelliyor ve engel handler'da
// sorulmuş oluyor.
func (r *ItemRepo) Delete(ctx context.Context, sellerID, itemID string) error {
	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.component_lines
		 WHERE seller_id = $1 AND item_id = $2`, sellerID, itemID); err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.item_attributes
		 WHERE seller_id = $1 AND item_id = $2`, sellerID, itemID); err != nil {
		return err
	}

	// Hareketler de gidiyor. Buraya gelindiyse ya kalemin hiç hareketi
	// yok ya da kullanıcı geçmişin kaybolmasını AÇIKÇA onayladı; iki
	// durumda da sahipsiz hareket bırakmak defteri bozardı.
	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.stock_movements
		 WHERE seller_id = $1 AND item_id = $2`, sellerID, itemID); err != nil {
		return err
	}

	// KENDİ ÜRETİM KAYITLARI da gidiyor. Dondurulmuş reçete kopyası
	// (production_components) kayda ON DELETE CASCADE bağlı, kendiliğinden
	// düşüyor. Bu silinmezse items üstündeki yabancı anahtar patlıyor ve
	// kullanıcıya 500 dönüyordu.
	//
	// BAŞKA kalemin üretim kaydında bileşen olarak donmuş kalem buraya
	// hiç gelmiyor: komut katmanı önce engelliyor.
	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.production_records
		 WHERE seller_id = $1 AND item_id = $2`, sellerID, itemID); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
		DELETE FROM catalog.items
		 WHERE seller_id = $1 AND id = $2`, sellerID, itemID)
	if err != nil {
		return err
	}
	// Satıcı eşleşmediyse hiçbir satır silinmiyor: başka satıcının kalemi
	// sessizce silinemiyor (ADR-0036).
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return tx.Commit(ctx)
}

// FindByID, kalemi satıcı kimliğiyle birlikte arar.
//
// Sorgu YALNIZ id ile çalışmıyor: satıcı koşulu WHERE'in parçası, kod
// tarafında yapılan bir kontrol değil (ADR-0036).
func (r *ItemRepo) FindByID(ctx context.Context, sellerID, itemID string) (*domain.Item, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+itemFields+`
		   FROM catalog.items i
		  WHERE i.id = $1 AND i.seller_id = $2`, itemID, sellerID)

	it, err := readItem(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	return it, nil
}

// FindByStockCode, stok kodunun kullanımda olup olmadığını söyler.
// Yokluk hata değil: nil, nil dönüyor.
func (r *ItemRepo) FindByStockCode(ctx context.Context, sellerID, stockCode string) (*domain.Item, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+itemFields+`
		   FROM catalog.items i
		  WHERE i.seller_id = $1 AND lower(btrim(i.stock_code)) = lower(btrim($2))`,
		sellerID, stockCode)

	it, err := readItem(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return it, nil
}

// List, süzülmüş ve sayfalanmış kalem listesini ve TOPLAM kayıt sayısını
// döndürür.
//
// Bakiye kalem başına ayrı sorgu ile DEĞİL, tek bir gruplanmış toplamla
// geliyor: 5000 kalemlik listede 5000 sorgu atılmıyor. Toplam kayıt sayısı
// aynı sorguda pencere fonksiyonuyla hesaplanıyor; ikinci bir COUNT sorgusu
// atılırsa iki sorgu arasında yazılan kayıt sayacı tutarsız bırakıyor.
func (r *ItemRepo) List(ctx context.Context, f application.ItemFilter) ([]application.ItemWithBalance, int, error) {
	if f.SellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	conditions := []string{"i.seller_id = $1"}
	args := []any{f.SellerID}

	if f.Search != "" {
		args = append(args, likeContains(strings.ToLower(strings.TrimSpace(f.Search))))
		n := len(args)
		conditions = append(conditions, `(
			lower(i.name) LIKE $`+argNum(n)+` ESCAPE '\' OR
			lower(i.stock_code) LIKE $`+argNum(n)+` ESCAPE '\' OR
			lower(i.barcode) LIKE $`+argNum(n)+` ESCAPE '\')`)
	}
	if f.Type != "" {
		args = append(args, string(f.Type))
		conditions = append(conditions, "i.item_type = $"+argNum(len(args)))
	}
	// ANA KALEM süzgeci: kullanıcı "A4 Kağıt'ın altındakiler" demek
	// istediğinde adı yazmak zorunda kalmıyor.
	if f.GroupID != "" {
		args = append(args, f.GroupID)
		conditions = append(conditions, "i.group_id = $"+argNum(len(args)))
	}
	// "Eksideki kalemler" süzgeci bakiyeye bakıyor, o yüzden HAVING'de.
	having := ""
	if f.NegativeOnly {
		having = "HAVING COALESCE(SUM(m.quantity), 0) < 0"
	}

	args = append(args, f.Limit, f.Offset)
	limitArg, offsetArg := argNum(len(args)-1), argNum(len(args))

	query := `
		SELECT i.id, i.name, i.stock_code, i.barcode, i.item_type,
		       i.unit_id, u.name AS unit_name,
		       COALESCE(SUM(m.quantity), 0)::text AS balance,
		       i.low_stock_threshold::text,
		       COALESCE(b.name, '') AS brand_name,
		       EXISTS (SELECT 1 FROM catalog.component_lines cl
		                WHERE cl.item_id = i.id) AS has_recipe,
		       sp.pack_name, sp.pack_size::text,
		       COALESCE(ust.name, '') AS root_name,
		       COUNT(*) OVER () AS total
		  FROM catalog.items i
		  JOIN catalog.units u ON u.id = i.unit_id
		  LEFT JOIN catalog.brands b ON b.id = i.brand_id
		  LEFT JOIN catalog.stock_movements m ON m.item_id = i.id
		  -- Son kullanılan ambalaj: fiş satırına kalem eklenince ambalaj
		  -- kutularını dolduran ÖNERİ. Ters fişle kapatılmış hareket
		  -- önermiyor: kullanıcının geri aldığı girişin ambalajını ona
		  -- tekrar önermek, düzelttiği hatayı geri getirmek olurdu.
		  LEFT JOIN LATERAL (
		      SELECT sm.pack_name, sm.pack_size
		        FROM catalog.stock_movements sm
		       WHERE sm.seller_id = i.seller_id
		         AND sm.item_id   = i.id
		         AND sm.pack_name IS NOT NULL
		         AND sm.reverses_movement_id IS NULL
		         AND NOT EXISTS (
		               SELECT 1 FROM catalog.stock_movements t
		                WHERE t.reverses_movement_id = sm.id)
		       ORDER BY sm.created_at DESC, sm.id DESC
		       LIMIT 1
		  ) sp ON TRUE
		  -- ANA KALEM: kalemin ust kategorisi. Ana kalem bir kalem degil,
		  -- bu yuzden items icinde aranmiyor; kendi tablosundan geliyor.
		  LEFT JOIN catalog.item_groups ust ON ust.id = i.group_id
		 WHERE ` + strings.Join(conditions, " AND ") + `
		 GROUP BY i.id, i.name, i.stock_code, i.barcode, i.item_type,
		          i.unit_id, u.name, i.low_stock_threshold, b.name,
		          sp.pack_name, sp.pack_size, ust.name
		 ` + having + `
		 ORDER BY i.name
		 LIMIT $` + limitArg + ` OFFSET $` + offsetArg

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.ItemWithBalance{}
	total := 0
	for rows.Next() {
		var (
			it                 application.ItemWithBalance
			kind               string
			balance            string
			thresholdText      *string
			packName, packSize *string
		)
		if err := rows.Scan(&it.ID, &it.Name, &it.StockCode, &it.Barcode, &kind,
			&it.UnitID, &it.UnitName, &balance, &thresholdText, &it.BrandName,
			&it.HasRecipe, &packName, &packSize, &it.RootName,
			&total); err != nil {
			return nil, 0, err
		}

		// Son ambalaj önerisi. Hiç ambalajlı giriş yoksa boş kalıyor.
		it.LastPackName = emptyIfNull(packName)
		if it.LastPackName != "" {
			size, err := readQuantity(*packSize)
			if err != nil {
				return nil, 0, err
			}
			it.LastPackSize = size.String()
		}

		q, err := readQuantity(balance)
		if err != nil {
			return nil, 0, err
		}
		it.ItemType = kind
		it.ItemTypeText = application.ItemTypeText(domain.ItemType(kind))
		it.Balance = q.String()
		it.IsNegative = domain.IsNegativeBalance(q)

		threshold, err := readOptionalQuantity(thresholdText)
		if err != nil {
			return nil, 0, err
		}
		if threshold != nil {
			it.LowStockThreshold = threshold.String()
			it.IsBelowThreshold = q < *threshold
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	// Hiç satır yoksa pencere fonksiyonu da çalışmıyor; toplam sıfır.
	if len(out) == 0 {
		total = 0
	}
	return out, total, nil
}

// HasMovements, kalemin hiç hareketi olup olmadığını söyler. Birim kilidi
// bunu soruyor.
func (r *ItemRepo) HasMovements(ctx context.Context, sellerID, itemID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
		    SELECT 1 FROM catalog.stock_movements
		     WHERE item_id = $1 AND seller_id = $2
		)`, itemID, sellerID).Scan(&exists)
	if err != nil && isInvalidUUIDText(err) {
		return false, nil
	}
	return exists, err
}

// SetAttributes, kalemin özellik kümesini tamamen değiştirir.
//
// Sil-yaz yapılıyor çünkü istek bütün listeyi gönderiyor: parça parça
// güncelleme ekranın gösterdiği liste ile kayıt arasında ara durum doğurur.
func (r *ItemRepo) SetAttributes(ctx context.Context, sellerID, itemID string,
	attrs []domain.Attribute) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.item_attributes
		 WHERE item_id = $1 AND seller_id = $2`, itemID, sellerID); err != nil {
		return err
	}
	for _, a := range attrs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.item_attributes
				(id, seller_id, item_id, attr_key, attr_value,
				 value_type, attr_number, attr_formula)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7)`,
			sellerID, itemID, a.Key, a.Value,
			attributeValueType(a), numberAttributeJSON(a), formulaAttributeJSON(a)); err != nil {
			if isUniqueViolation(err) {
				return domain.ErrAttributeKeyDuplicate(a.Key)
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

// attributeValueType, boş türü metne çeviriyor.
//
// Şemadaki CHECK boş türü kabul etmiyor ve etmemeli: tür kolonunun
// varsayılanı yalnız ESKİ satırlar için, yeni yazılan satır türünü
// söylemek zorunda.
func attributeValueType(a domain.Attribute) string {
	switch a.ValueType {
	case domain.AttributeNumber, domain.AttributeFormula:
		return string(a.ValueType)
	}
	return string(domain.AttributeText)
}

// formulaAttributeJSON, FORMUL turundeki ozelligin belirteclerini JSON olarak
// verir. Diger turlerde nil: CHECK kisiti onu sart kosuyor.
func formulaAttributeJSON(a domain.Attribute) []byte {
	if a.ValueType != domain.AttributeFormula {
		return nil
	}
	b, err := json.Marshal(a.Formula)
	if err != nil {
		return nil
	}
	return b
}

// numberAttributeJSON, SAYI türündeki özelliğin numeric kolonuna yazılacak
// değeri verir. Metin türünde nil: CHECK kısıtı metinde sayının boş
// olmasını şart koşuyor.
func numberAttributeJSON(a domain.Attribute) *string {
	if a.ValueType != domain.AttributeNumber {
		return nil
	}
	s := a.Number.String()
	return &s
}

// Attributes, kalemin özelliklerini döndürür.
func (r *ItemRepo) Attributes(ctx context.Context, sellerID, itemID string) ([]domain.Attribute, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT attr_key, attr_value, value_type, attr_number, attr_formula
		  FROM catalog.item_attributes
		 WHERE item_id = $1 AND seller_id = $2
		 ORDER BY attr_key`, itemID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.Attribute{}
	for rows.Next() {
		var a domain.Attribute
		var kind string
		var number *string
		var formula []byte
		if err := rows.Scan(&a.Key, &a.Value, &kind, &number, &formula); err != nil {
			return nil, err
		}
		a.ValueType = domain.AttributeValueType(kind)
		if a.ValueType == domain.AttributeNumber && number != nil {
			q, err := domain.ParseQuantity(*number)
			if err != nil {
				return nil, err
			}
			a.Number = q
		}
		if a.ValueType == domain.AttributeFormula && len(formula) > 0 {
			if err := json.Unmarshal(formula, &a.Formula); err != nil {
				return nil, err
			}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// NextAutoStockCodeSeq, satıcının otomatik stok kodu sayacının bir
// sonraki değerini verir.
//
// Sayaç AYRI TABLODA DURMUYOR: var olan kodların en büyüğünden okunuyor.
// Yalnız üretilmiş biçimdeki kodlar sayılıyor (AK- öneki + altı hane);
// elle yazılmış "AK-DENEME" gibi bir kod sayacı bozamıyor.
//
// Metin karşılaştırması güvenli çünkü hane sayısı sabit: dolgusuz
// yazılsaydı "AK-9" > "AK-10" çıkardı.
func (r *ItemRepo) NextAutoStockCodeSeq(ctx context.Context, sellerID string) (int64, error) {
	var largest *string
	err := r.pool.QueryRow(ctx, `
		SELECT max(stock_code)
		  FROM catalog.items
		 WHERE seller_id = $1
		   AND stock_code ~ ('^' || $2 || '-[0-9]{6}$')`,
		sellerID, domain.AutoStockCodePrefix).Scan(&largest)
	if err != nil {
		if isInvalidUUIDText(err) {
			return 1, nil
		}
		return 0, err
	}
	if largest == nil {
		return 1, nil
	}
	sequence, ok := domain.ParseAutoStockCode(*largest)
	if !ok {
		return 1, nil
	}
	return sequence + 1, nil
}

// writeError, tekil indeks ihlalini kullanıcıya dönecek hataya çevirir.
//
// Hangi indeksin kestiğine bakılıyor: items tablosunda stok kodu tekilliği
// var ve mesajın onu söylemesi gerekiyor.
func (r *ItemRepo) writeError(err error, stockCode string) error {
	if isUniqueViolation(err) && constraintName(err) == "uq_items_stock_code" {
		// Çakışan kalemin adı burada bilinmiyor; handler zaten önceden
		// sorup daha iyi bir mesaj üretiyor. Bu yol yarış durumunda
		// (iki istek aynı anda) devreye giriyor.
		return domain.ErrStockCodeInUse(stockCode, "başka bir kalem")
	}
	return err
}

// readItem, bir satırı Item'a çevirir.
func readItem(row pgx.Row) (*domain.Item, error) {
	var (
		it                     domain.Item
		kind                   string
		vatText, thresholdText *string
		brand, supplierID      *string
		group                  *string
	)
	if err := row.Scan(&it.ID, &it.SellerID, &it.Name, &it.StockCode,
		&it.UnitID, &kind, &it.Barcode, &it.SupplierBarcode, &vatText, &thresholdText,
		&brand, &it.ShelfLocation, &it.PurchaseURL, &it.Description,
		&supplierID, &group); err != nil {
		return nil, err
	}

	vat, err := readOptionalQuantity(vatText)
	if err != nil {
		return nil, err
	}
	threshold, err := readOptionalQuantity(thresholdText)
	if err != nil {
		return nil, err
	}

	it.Type = domain.ItemType(kind)
	it.VATRate = vat
	it.LowStockThreshold = threshold
	it.BrandID = emptyIfNull(brand)
	it.DefaultSupplierID = emptyIfNull(supplierID)
	it.GroupID = emptyIfNull(group)
	return &it, nil
}

// argNum, argüman numarasını metne çevirir. strconv.Itoa'nın yerel adı:
// sorgu kurulumunda okunurluğu artırıyor.
func argNum(n int) string {
	const digits = "0123456789"
	if n < 10 {
		return digits[n : n+1]
	}
	return argNum(n/10) + digits[n%10:n%10+1]
}

// FindOrCreateGroup, ana kalemi adıyla bulur, yoksa açar ve kimliğini döner.
//
// Bul-ya-da-aç tek sorguda: `ON CONFLICT DO NOTHING` ile yazılıyor, sonra
// hangi yoldan gelindiğine bakılmadan ad ile okunuyor. İki istek aynı anda
// aynı adı yazarsa biri çakışıyor ve ikisi de aynı kimliği okuyor —
// benzersiz indeks tekilliği koruyor.
func (r *ItemRepo) FindOrCreateGroup(ctx context.Context, sellerID, name,
	newID string) (string, error) {

	if sellerID == "" {
		return "", domain.ErrOwnerRequired()
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", nil // kategorisiz kalem açılabiliyor
	}

	if _, err := r.pool.Exec(ctx, `
		INSERT INTO catalog.item_groups (id, seller_id, name)
		VALUES ($1, $2, $3)
		ON CONFLICT (seller_id, lower(name)) DO NOTHING`,
		newID, sellerID, trimmed); err != nil {
		return "", err
	}

	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT id::text FROM catalog.item_groups
		 WHERE seller_id = $1 AND lower(name) = lower($2)`,
		sellerID, trimmed).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

// RenameGroup, ana kalemin adını değiştirir.
func (r *ItemRepo) RenameGroup(ctx context.Context, sellerID, groupID,
	name string) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return domain.ErrItemGroupNameRequired()
	}

	affected, err := r.pool.Exec(ctx, `
		UPDATE catalog.item_groups
		   SET name = $3
		 WHERE id = $1 AND seller_id = $2`, groupID, sellerID, trimmed)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrItemGroupNameTaken(trimmed)
		}
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	// Satır güncellenmediyse kategori yok ya da başka satıcının
	// (ADR-0036). İkisi de aynı cevabı alıyor: kimlik sızdırmıyor.
	if affected.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// SetGroupItemType, kategorinin altındaki bütün kalemlerin türünü değiştirir.
func (r *ItemRepo) SetGroupItemType(ctx context.Context, sellerID, groupID,
	itemType string) (int, error) {

	if sellerID == "" {
		return 0, domain.ErrOwnerRequired()
	}
	kind := domain.ItemType(strings.TrimSpace(itemType))
	if !kind.Valid() {
		return 0, domain.ErrItemTypeInvalid(itemType)
	}

	affected, err := r.pool.Exec(ctx, `
		UPDATE catalog.items
		   SET item_type = $3, updated_at = now()
		 WHERE group_id = $1 AND seller_id = $2`, groupID, sellerID, string(kind))
	if err != nil {
		if isInvalidUUIDText(err) {
			return 0, domain.ErrItemNotFound()
		}
		return 0, err
	}
	return int(affected.RowsAffected()), nil
}

// DeleteGroup, ana kalemi siler; altındaki kalemler kategorisiz kalıyor.
//
// TEK İŞLEM: önce kalemlerin bağı kopuyor, sonra kategori siliniyor.
// Ayrı ayrı yapılsaydı araya giren bir hata kategorisi silinmiş ama
// kalemleri hâlâ ona bakan bir veri bırakırdı.
func (r *ItemRepo) DeleteGroup(ctx context.Context, sellerID, groupID string) (
	int, error,
) {
	if sellerID == "" {
		return 0, domain.ErrOwnerRequired()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	broken, err := tx.Exec(ctx, `
		UPDATE catalog.items
		   SET group_id = NULL, updated_at = now()
		 WHERE group_id = $1 AND seller_id = $2`, groupID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return 0, domain.ErrItemNotFound()
		}
		return 0, err
	}

	// Kategoriyi reçetesinde kullanan satırlar da düşüyor: gösterdiği
	// kayıt yok olunca o satır "bilinmeyen bir şeyden şu kadar gidiyor"
	// demek olurdu.
	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.component_lines
		 WHERE component_group_id = $1 AND seller_id = $2`,
		groupID, sellerID); err != nil {
		return 0, err
	}

	deleted, err := tx.Exec(ctx, `
		DELETE FROM catalog.item_groups
		 WHERE id = $1 AND seller_id = $2`, groupID, sellerID)
	if err != nil {
		return 0, err
	}
	if deleted.RowsAffected() == 0 {
		return 0, domain.ErrItemNotFound()
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return int(broken.RowsAffected()), nil
}

// GroupDetail, bir ana kalemi ve altındaki kalemleri verir.
func (r *ItemRepo) GroupDetail(ctx context.Context, sellerID, groupID string) (
	*application.GroupWithItems, error,
) {
	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	var g application.GroupWithItems
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name FROM catalog.item_groups
		 WHERE id = $1 AND seller_id = $2`, groupID, sellerID).Scan(&g.ID, &g.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}

	// Kalemler GroupFIFO ile aynı veriyi istiyor: bakiye, birim, stok
	// kodu, barkod ve özellikler. Aynı sorgu yeniden yazılmıyor.
	items, err := r.GroupFIFO(ctx, sellerID, []string{groupID})
	if err != nil {
		return nil, err
	}
	g.Items = items[groupID]
	return &g, nil
}

// GroupName, ana kalemin adını kimliğinden verir.
func (r *ItemRepo) GroupName(ctx context.Context, sellerID, groupID string) (
	string, error,
) {
	if sellerID == "" {
		return "", domain.ErrOwnerRequired()
	}
	if groupID == "" {
		return "", nil // kategorisiz kalem
	}
	var name string
	err := r.pool.QueryRow(ctx, `
		SELECT name FROM catalog.item_groups
		 WHERE id = $1 AND seller_id = $2`, groupID, sellerID).Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return "", nil
		}
		return "", err
	}
	return name, nil
}

// GroupsWithItems, ana kalemleri ve altlarındaki kalemlerin bakiye +
// özelliklerini verir.
//
// İKİ SORGU, kalem başına sorgu değil: önce sayfalanmış kategori listesi,
// sonra o kategorilerdeki bütün kalemler ve özellikleri tek seferde. Yüz
// kategorili sayfada yüz sorgu açılmıyor.
//
// Toplam burada ALINMIYOR: formül türündeki özelliğin değeri önce
// hesaplanmak zorunda ve veritabanı formül bilmiyor. Depo ham veriyi
// veriyor, hesabı uygulama yapıyor.
func (r *ItemRepo) GroupsWithItems(ctx context.Context, sellerID, search string,
	itemType domain.ItemType, limit, offset int) (
	[]application.GroupWithItems, int, error) {

	if sellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}
	pattern := likeContains(search)

	// TÜR SÜZGECİ BU SORGUDA, uygulamada değil: sayfalama ve
	// COUNT(*) OVER () burada. Kategoriler çekildikten sonra süzülürse
	// sayfa 20 satır isteyip 7 satır gösterir, sayaç yanlış sayı yazar
	// ve "sonraki sayfa" boş gelir.
	//
	// EXISTS, JOIN DEĞİL: süzgeç "altında o türden EN AZ BİR kalem olan"
	// anlamında (ADR-0042). JOIN kullanılsa aynı kategori birden çok satır
	// döner ve COUNT(*) OVER () toplamı şişer.
	rows, err := r.pool.Query(ctx, `
		SELECT g.id::text, g.name, COUNT(*) OVER () AS total
		  FROM catalog.item_groups g
		 WHERE g.seller_id = $1
		   AND ($2 = '' OR g.name ILIKE $3 ESCAPE '\')
		   AND ($4 = '' OR EXISTS (
		         SELECT 1 FROM catalog.items i
		          WHERE i.group_id = g.id
		            AND i.seller_id = g.seller_id
		            AND i.item_type = $4))
		 ORDER BY g.name
		 LIMIT $5 OFFSET $6`,
		sellerID, search, pattern, string(itemType), limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	groups := []application.GroupWithItems{}
	sequence := map[string]int{}
	total := 0
	for rows.Next() {
		var g application.GroupWithItems
		if err := rows.Scan(&g.ID, &g.Name, &total); err != nil {
			return nil, 0, err
		}
		sequence[g.ID] = len(groups)
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(groups) == 0 {
		return groups, total, nil
	}

	ids := make([]string, 0, len(groups))
	for _, g := range groups {
		ids = append(ids, g.ID)
	}

	// Kalemler, bakiyeleri ve özellikleri TEK sorguda. Bakiye hareketlerin
	// toplamı (ADR-0041), özellikler JSON dizisi olarak toplanıyor.
	// KDV oranı ve kritik stok da okunuyor: formül bu alanları
	// çağırabiliyor ve get_item onları okuyor. Burada okunmasaydı aynı
	// formül Güncelle ekranında bir sonuç, Ana Kalemler'de başka bir
	// sonuç verirdi.
	items, err := r.pool.Query(ctx, `
		SELECT i.id::text,
		       i.name,
		       i.group_id::text,
		       COALESCE(i.stock_code, ''),
		       COALESCE(i.barcode, ''),
		       COALESCE(u.name, ''),
		       i.item_type,
		       COALESCE(SUM(m.quantity), 0)::text AS balance,
		       i.vat_rate::text,
		       i.low_stock_threshold::text,
		       COALESCE(
		           (SELECT json_agg(json_build_object(
		                       'k', ia.attr_key,
		                       't', ia.value_type,
		                       'n', ia.attr_number::text,
		                       'f', ia.attr_formula))
		              FROM catalog.item_attributes ia
		             WHERE ia.item_id = i.id
		               AND ia.seller_id = i.seller_id
		               AND ia.value_type <> 'text'),
		           '[]'::json)::text AS attrs
		  FROM catalog.items i
		  LEFT JOIN catalog.units u ON u.id = i.unit_id
		  LEFT JOIN catalog.stock_movements m ON m.item_id = i.id
		 WHERE i.seller_id = $1 AND i.group_id = ANY($2)
		 GROUP BY i.id, i.name, i.group_id, i.seller_id, u.name, i.item_type
		 ORDER BY i.name`, sellerID, ids)
	if err != nil {
		return nil, 0, err
	}
	defer items.Close()

	for items.Next() {
		var k application.FormulaItem
		var balanceText, attributeJSON string
		var vatText, thresholdText *string
		if err := items.Scan(&k.ID, &k.Name, &k.GroupID, &k.StockCode, &k.Barcode, &k.UnitName, &k.ItemType, &balanceText,
			&vatText, &thresholdText, &attributeJSON); err != nil {
			return nil, 0, err
		}
		idx, exists := sequence[k.GroupID]
		if !exists {
			continue
		}
		balance, err := readQuantity(balanceText)
		if err != nil {
			return nil, 0, err
		}
		k.Balance = balance
		if k.VATRate, err = readOptionalNumeric(vatText); err != nil {
			return nil, 0, err
		}
		if k.LowStockThreshold, err = readOptionalNumeric(thresholdText); err != nil {
			return nil, 0, err
		}
		if k.Attrs, err = parseAttributes(attributeJSON); err != nil {
			return nil, 0, err
		}
		groups[idx].Items = append(groups[idx].Items, k)
	}
	return groups, total, items.Err()
}

// FormulaSources, formülün çağırdığı kalemleri yükler.
//
// Tek sorgu: istenen kalemler VE istenen kategorilerin altındaki bütün
// kalemler bir arada geliyor. Kalem başına gidiş olsaydı on başvurulu bir
// formül on sorgu açardı.
//
// Kayıt sahipliği: her iki süzgeç de satıcı kimliğiyle birlikte çalışıyor
// (ADR-0036). Başka satıcının kalemine kimlikle başvurulsa bile hiçbir
// şey dönmüyor ve formül onu bilinmeyen sayıyor.
func (r *ItemRepo) FormulaSources(ctx context.Context, sellerID string,
	itemIDs, groupIDs []string) ([]application.FormulaItem, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if len(itemIDs) == 0 && len(groupIDs) == 0 {
		return []application.FormulaItem{}, nil
	}
	// pgx boş dizide de ANY() kurabiliyor; nil yerine boş dilim veriliyor
	// ki sorgu iki ayrı metne bölünmesin.
	if itemIDs == nil {
		itemIDs = []string{}
	}
	if groupIDs == nil {
		groupIDs = []string{}
	}

	rows, err := r.pool.Query(ctx, `
		SELECT i.id::text,
		       i.name,
		       COALESCE(i.group_id::text, ''),
		       COALESCE(SUM(m.quantity), 0)::text AS balance,
		       i.vat_rate::text,
		       i.low_stock_threshold::text,
		       COALESCE(
		           (SELECT json_agg(json_build_object(
		                       'k', ia.attr_key,
		                       't', ia.value_type,
		                       'n', ia.attr_number::text,
		                       'f', ia.attr_formula))
		              FROM catalog.item_attributes ia
		             WHERE ia.item_id = i.id
		               AND ia.seller_id = i.seller_id
		               AND ia.value_type <> 'text'),
		           '[]'::json)::text AS attrs
		  FROM catalog.items i
		  LEFT JOIN catalog.stock_movements m ON m.item_id = i.id
		 WHERE i.seller_id = $1
		   AND (i.id = ANY($2) OR i.group_id = ANY($3))
		 GROUP BY i.id, i.name, i.group_id, i.seller_id`,
		sellerID, itemIDs, groupIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []application.FormulaItem{}
	for rows.Next() {
		var k application.FormulaItem
		var balanceText, attributeJSON string
		var vatText, thresholdText *string
		if err := rows.Scan(&k.ID, &k.Name, &k.GroupID, &balanceText,
			&vatText, &thresholdText, &attributeJSON); err != nil {
			return nil, err
		}
		balance, err := readQuantity(balanceText)
		if err != nil {
			return nil, err
		}
		k.Balance = balance
		if k.VATRate, err = readOptionalNumeric(vatText); err != nil {
			return nil, err
		}
		if k.LowStockThreshold, err = readOptionalNumeric(thresholdText); err != nil {
			return nil, err
		}
		if k.Attrs, err = parseAttributes(attributeJSON); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// GroupFIFO, kategorilerin kalemlerini FIFO sırasında ve bakiyeleriyle
// verir.
//
// Sıra ölçütü ilk GİRİŞ tarihi (fişin belge tarihi). Hiç girişi olmayan
// kalem NULLS LAST ile en sona düşüyor. Eşitlikte ada göre: sıra her
// çağrıda aynı çıkmak zorunda, yoksa aynı üretim iki kez farklı kalemden
// düşerdi.
func (r *ItemRepo) GroupFIFO(ctx context.Context, sellerID string,
	groupIDs []string) (map[string][]application.FormulaItem, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	out := map[string][]application.FormulaItem{}
	if len(groupIDs) == 0 {
		return out, nil
	}

	// Özellikler de geliyor: havuz payı bir FORMÜL ve değeri okuma anında
	// hesaplanıyor. Hesabı uygulama yapıyor, depo ham veriyi veriyor.
	rows, err := r.pool.Query(ctx, `
		SELECT i.group_id::text,
		       i.id::text,
		       i.name,
		       COALESCE(i.stock_code, ''),
		       COALESCE(i.barcode, ''),
		       COALESCE(u.name, ''),
		       i.item_type,
		       COALESCE(SUM(m.quantity), 0)::text AS balance,
		       i.vat_rate::text,
		       i.low_stock_threshold::text,
		       COALESCE(
		           (SELECT json_agg(json_build_object(
		                       'k', ia.attr_key,
		                       't', ia.value_type,
		                       'n', ia.attr_number::text,
		                       'f', ia.attr_formula))
		              FROM catalog.item_attributes ia
		             WHERE ia.item_id = i.id
		               AND ia.seller_id = i.seller_id
		               AND ia.value_type <> 'text'),
		           '[]'::json)::text AS attrs,
		       MIN(d.document_date) FILTER (WHERE m.quantity > 0) AS ilk_giris
		  FROM catalog.items i
		  LEFT JOIN catalog.units u ON u.id = i.unit_id
		  LEFT JOIN catalog.stock_movements m ON m.item_id = i.id
		  LEFT JOIN catalog.stock_documents d ON d.id = m.document_id
		 WHERE i.seller_id = $1 AND i.group_id = ANY($2)
		 GROUP BY i.id, i.group_id, i.name, u.name, i.item_type
		 ORDER BY ilk_giris ASC NULLS LAST, i.name`, sellerID, groupIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var k application.FormulaItem
		var balanceText, attributeJSON string
		var vatText, thresholdText *string
		var firstInbound *time.Time
		if err := rows.Scan(&k.GroupID, &k.ID, &k.Name, &k.StockCode,
			&k.Barcode, &k.UnitName, &k.ItemType, &balanceText, &vatText, &thresholdText,
			&attributeJSON, &firstInbound); err != nil {
			return nil, err
		}
		balance, err := readQuantity(balanceText)
		if err != nil {
			return nil, err
		}
		k.Balance = balance
		if k.VATRate, err = readOptionalNumeric(vatText); err != nil {
			return nil, err
		}
		if k.LowStockThreshold, err = readOptionalNumeric(thresholdText); err != nil {
			return nil, err
		}
		if k.Attrs, err = parseAttributes(attributeJSON); err != nil {
			return nil, err
		}
		out[k.GroupID] = append(out[k.GroupID], k)
	}
	return out, rows.Err()
}

// readOptionalNumeric, NULL olabilen bir numeric kolonu okur.
//
// NULL BOŞ kalıyor, sıfır olmuyor: girilmemiş bir oranla yapılan hesabın
// sonucu yok.
func readOptionalNumeric(raw *string) (*domain.Quantity, error) {
	if raw == nil {
		return nil, nil
	}
	v, err := readQuantity(*raw)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// parseAttributes, json_agg çıktısını domain özelliklerine çevirir.
func parseAttributes(raw string) ([]domain.Attribute, error) {
	var rows []struct {
		K string          `json:"k"`
		T string          `json:"t"`
		N *string         `json:"n"`
		F json.RawMessage `json:"f"`
	}
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return nil, err
	}

	out := make([]domain.Attribute, 0, len(rows))
	for _, s := range rows {
		a := domain.Attribute{Key: s.K,
			ValueType: domain.AttributeValueType(s.T)}
		if a.ValueType == domain.AttributeNumber && s.N != nil {
			q, err := domain.ParseQuantity(*s.N)
			if err != nil {
				return nil, err
			}
			a.Number = q
			// Value da yazılıyor: sayı özelliğinin METNİ de okunuyor.
			// Yalnız Number doldurulduğu sürece formül değer seçicisi
			// sayı özelliklerini "değeri yok" diye gösteriyordu —
			// Number'ı okumuyor, Value'ya bakıyor.
			a.Value = q.String()
		}
		if a.ValueType == domain.AttributeFormula && len(s.F) > 0 {
			if err := json.Unmarshal(s.F, &a.Formula); err != nil {
				return nil, err
			}
		}
		out = append(out, a)
	}
	return out, nil
}
