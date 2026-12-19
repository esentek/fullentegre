// ROL:     DRIVEN ADAPTER
//          application/port.go'daki MovementRepository port'unu PostgreSQL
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

// MovementRepo, hareket ve fiş deposunun PostgreSQL uygulaması.
type MovementRepo struct {
	pool *pgxpool.Pool
}

func NewMovementRepo(pool *pgxpool.Pool) *MovementRepo { return &MovementRepo{pool: pool} }

// CreateDocument, fişi ve BÜTÜN satırlarını tek işlemde yazar.
//
// Tek işlem olmasının sebebi doğrudan spec'ten: on satırlı fişin bir satırı
// kaydedilemezse hiçbir satır kaydedilmiyor. Yarısı yazılmış fiş, hem
// bakiyeyi yanlış bırakıyor hem de kullanıcıya hangi satırların girdiğini
// söylemiyor.
func (r *MovementRepo) CreateDocument(ctx context.Context, doc *domain.StockDocument,
	movements []domain.StockMovement, productions []application.ProductionWrite,
	refresh []application.ItemFieldRefresh) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := writeDocument(ctx, tx, doc, movements); err != nil {
		return err
	}

	// Üretim kayıtları AYNI işlemde: reçetesi olan satırın girişi yazılıp
	// bileşen çıkışları yazılamazsa defter kalıcı olarak bozulur.
	//
	// Fişten SONRA yazılıyor: üretim kaydı fişe işaret ediyor, fiş satırı
	// henüz yokken yabancı anahtar tutmaz.
	for i := range productions {
		if err := writeProduction(ctx, tx, productions[i].Record,
			productions[i].Movements); err != nil {
			return err
		}
	}

	// Kalem alanlarının tazelenmesi de AYNI işlemde: hareket yazılıp kalem
	// güncellenmezse kullanıcı kalem ekranında eski değerleri görüyor ama
	// defterde hareket var.
	if err := refreshItemFields(ctx, tx, doc.SellerID, refresh); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CreateCorrection, bir hareketin düzeltmesini TEK işlemde yazar.
//
// İki satır ayrı ayrı yazılırsa arada bağlantı kopabiliyor ve defterde
// yalnız ters hareket kalıyor: miktar sıfırlanmış, doğrusu hiç yazılmamış
// olur. O yüzden ikisi de aynı işlemde.
func (r *MovementRepo) CreateCorrection(ctx context.Context,
	reversal, corrected *domain.StockMovement,
	refresh []application.ItemFieldRefresh) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := writeMovement(ctx, tx, reversal); err != nil {
		return err
	}
	if err := writeMovement(ctx, tx, corrected); err != nil {
		return err
	}
	if err := refreshItemFields(ctx, tx, corrected.SellerID, refresh); err != nil {
		return err
	}
	// Düzeltme de bir geri almayı içeriyor: tazeleme verilmediyse kalemin
	// alanları defterdeki son yaşayan girişe göre yeniden yazılıyor.
	if len(refresh) == 0 {
		if err := refreshItemFromLastInbound(ctx, tx, corrected.SellerID,
			corrected.ItemID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// refreshItemFields, stok girişinde verilen alanları kalemin üstüne
// yazar.
//
// NEDEN HAREKET DEPOSUNDA: aynı veritabanı işleminin içinde olmak zorunda
// (port.go'daki gerekçe). İşlem yöneticisinin arkasına port konulup
// konulmayacağı ADR-0006'da açık soru olarak duruyor; o karar verilene kadar
// işlemi açan depo yazıyor.
//
// Boş geçilen alan DOKUNULMADAN kalıyor: stok çıkışı ekranı tedarikçi ve
// maliyet sormuyor, o yüzden kalemin tedarikçisini de değiştirmiyor.
func refreshItemFields(ctx context.Context, tx pgx.Tx, sellerID string,
	refresh []application.ItemFieldRefresh) error {

	for _, t := range refresh {
		_, err := tx.Exec(ctx, `
			UPDATE catalog.items SET
			    default_supplier_id = COALESCE($3, default_supplier_id),
			    brand_id            = COALESCE($4, brand_id),
			    supplier_barcode    = CASE WHEN $5 = '' THEN supplier_barcode
			                               ELSE $5 END,
			    purchase_url        = CASE WHEN $6 = '' THEN purchase_url
			                               ELSE $6 END,
			    vat_rate            = COALESCE($7::numeric, vat_rate),
			    updated_at          = now()
			 WHERE id = $1 AND seller_id = $2`,
			t.ItemID, sellerID,
			nullIfEmpty(t.SupplierID), nullIfEmpty(t.BrandID),
			t.SupplierBarcode, t.PurchaseURL, optionalQuantityText(t.VATRate))
		if err != nil {
			return err
		}
	}
	return nil
}

// writeDocument, fişi ve hareketlerini verilen işlem içine yazar.
//
// Ayrı fonksiyon olmasının sebebi: kalem açılışı da bir fiş yazıyor ve o
// yazma kalem kaydıyla aynı işlemin içinde olmak zorunda (ItemRepo.Create).
func writeDocument(ctx context.Context, tx pgx.Tx, doc *domain.StockDocument,
	movements []domain.StockMovement) error {

	_, err := tx.Exec(ctx, `
		INSERT INTO catalog.stock_documents
			(id, seller_id, kind, document_date, supplier_id, waybill_no,
			 counted_by, reverses_document_id, entry_source)
		VALUES ($1,$2,$3,$4::date,$5,$6,$7,$8,$9)`,
		doc.ID, doc.SellerID, string(doc.Kind), doc.Date,
		nullIfEmpty(doc.SupplierID), doc.WaybillNo, doc.CountedBy,
		nullIfEmpty(doc.ReversesDocumentID), sourceText(doc.EntrySource))
	if err != nil {
		if isUniqueViolation(err) && constraintName(err) == "uq_stock_documents_reverses" {
			return domain.ErrAlreadyReversed("fiş")
		}
		return err
	}

	for i := range movements {
		if err := writeMovement(ctx, tx, &movements[i]); err != nil {
			return err
		}
	}
	return nil
}

// writeMovement, tek hareketi verilen işlem içine yazar.
func writeMovement(ctx context.Context, tx pgx.Tx, m *domain.StockMovement) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO catalog.stock_movements
			(id, seller_id, document_id, production_record_id, item_id,
			 kind, quantity, unit_price, supplier_id, reason, reason_note,
			 reverses_movement_id, corrects_movement_id,
			 pack_name, pack_quantity, pack_size,
			 supplier_brand, supplier_barcode, purchase_url, description,
			 vat_rate)
		VALUES ($1,$2,$3,$4,$5,$6,$7::numeric,$8::numeric,$9,$10,$11,$12,$13,
		        $14,$15::numeric,$16::numeric,$17,$18,$19,$20,$21::numeric)`,
		m.ID, m.SellerID, nullIfEmpty(m.DocumentID),
		nullIfEmpty(m.ProductionRecordID), m.ItemID,
		string(m.Kind), quantityText(m.Quantity), moneyText(m.UnitPrice),
		nullIfEmpty(m.SupplierID), string(m.Reason), m.ReasonNote,
		nullIfEmpty(m.ReversesMovementID), nullIfEmpty(m.CorrectsMovementID),
		nullIfEmpty(m.PackName), nullIfZero(m.PackQuantity),
		nullIfZero(m.PackSize),
		m.SupplierBrand, m.SupplierBarcode, m.PurchaseURL, m.Description,
		optionalQuantityText(m.VATRate))
	if err != nil {
		if isUniqueViolation(err) {
			switch constraintName(err) {
			case "uq_stock_movements_reverses":
				return domain.ErrAlreadyReversed("hareket")
			case "uq_stock_movements_corrects":
				return domain.ErrMovementAlreadyCorrected()
			}
		}
		return err
	}
	return nil
}

// movementFields, hareket okuyan sorguların kolon listesi. Tek yerde
// duruyor ki sorgular arasında ayrışmasın.
const movementFields = `
	m.id, m.seller_id, m.document_id, m.production_record_id, m.item_id,
	m.kind, m.quantity::text, m.unit_price::text, m.supplier_id,
	m.reason, m.reason_note, m.reverses_movement_id, m.corrects_movement_id,
	m.supplier_brand, m.supplier_barcode, m.purchase_url, m.description,
	m.vat_rate::text,
	to_char(m.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`

// readMovement, hareket satırını domain tipine çevirir.
func readMovement(row pgx.Row) (*domain.StockMovement, error) {
	var (
		m                                domain.StockMovement
		kind, reason, quantityRaw        string
		priceText, vatText               *string
		document, production, supplierID *string
		closingID, correctedID           *string
		writtenAtText                    string
	)
	if err := row.Scan(&m.ID, &m.SellerID, &document, &production, &m.ItemID, &kind,
		&quantityRaw, &priceText, &supplierID, &reason, &m.ReasonNote,
		&closingID, &correctedID, &m.SupplierBrand, &m.SupplierBarcode,
		&m.PurchaseURL, &m.Description, &vatText, &writtenAtText); err != nil {
		return nil, err
	}

	q, err := readQuantity(quantityRaw)
	if err != nil {
		return nil, err
	}
	price, err := readMoney(priceText)
	if err != nil {
		return nil, err
	}
	vat, err := readOptionalQuantity(vatText)
	if err != nil {
		return nil, err
	}

	m.Kind = domain.MovementKind(kind)
	m.Quantity = q
	m.UnitPrice = price
	m.VATRate = vat
	m.Reason = domain.MovementReason(reason)
	m.DocumentID = emptyIfNull(document)
	m.ProductionRecordID = emptyIfNull(production)
	m.SupplierID = emptyIfNull(supplierID)
	m.ReversesMovementID = emptyIfNull(closingID)
	m.CorrectsMovementID = emptyIfNull(correctedID)
	m.CreatedAt = writtenAtText
	return &m, nil
}

// FindDocument, fişi satırlarıyla birlikte satıcı kimliğiyle arar.
func (r *MovementRepo) FindDocument(ctx context.Context, sellerID, docID string) (*domain.StockDocument, error) {
	var (
		doc                    domain.StockDocument
		kind                   string
		supplierID, reversedID *string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id, seller_id, kind, document_date::text, supplier_id,
		       waybill_no, counted_by, reverses_document_id, entry_source
		  FROM catalog.stock_documents
		 WHERE id = $1 AND seller_id = $2`, docID, sellerID).
		Scan(&doc.ID, &doc.SellerID, &kind, &doc.Date, &supplierID,
			&doc.WaybillNo, &doc.CountedBy, &reversedID, &doc.EntrySource)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	doc.Kind = domain.DocumentKind(kind)
	doc.SupplierID = emptyIfNull(supplierID)
	doc.ReversesDocumentID = emptyIfNull(reversedID)

	// Satırlar hareketlerden okunuyor: fişin satırı ile hareket aynı şey,
	// ikinci bir satır tablosu yok.
	rows, err := r.pool.Query(ctx, `
		SELECT item_id, quantity::text, unit_price::text, supplier_id,
		       reason, reason_note, kind,
		       pack_name, pack_quantity::text, pack_size::text
		  FROM catalog.stock_movements
		 WHERE document_id = $1 AND seller_id = $2
		 ORDER BY created_at, id`, docID, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			l                          domain.DocumentLine
			quantityRaw                string
			priceText, supplierID      *string
			reason, movementKind       string
			packName                   *string
			packQuantity, packContents *string
		)
		if err := rows.Scan(&l.ItemID, &quantityRaw, &priceText, &supplierID,
			&reason, &l.ReasonNote, &movementKind,
			&packName, &packQuantity, &packContents); err != nil {
			return nil, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, err
		}
		price, err := readMoney(priceText)
		if err != nil {
			return nil, err
		}
		l.Quantity = q
		l.UnitPrice = price
		l.SupplierID = emptyIfNull(supplierID)
		l.Reason = domain.MovementReason(reason)
		l.MovementKind = domain.MovementKind(movementKind)

		// Ambalaj bilgisi: hepsi dolu ya da hepsi NULL (ck_stock_movements_pack).
		l.PackName = emptyIfNull(packName)
		if l.PackName != "" {
			if l.PackQuantity, err = readQuantity(*packQuantity); err != nil {
				return nil, err
			}
			if l.PackSize, err = readQuantity(*packContents); err != nil {
				return nil, err
			}
		}

		doc.Lines = append(doc.Lines, l)
	}
	return &doc, rows.Err()
}

// ListDocuments, süzülmüş fiş listesini ve toplam kayıt sayısını verir.
func (r *MovementRepo) ListDocuments(ctx context.Context, f application.DocumentFilter) ([]application.DocumentSummary, int, error) {
	if f.SellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	conditions := []string{"d.seller_id = $1"}
	args := []any{f.SellerID}

	if f.Kind != "" {
		args = append(args, string(f.Kind))
		conditions = append(conditions, "d.kind = $"+argNum(len(args)))
	}
	if f.SupplierID != "" {
		args = append(args, f.SupplierID)
		conditions = append(conditions, "d.supplier_id = $"+argNum(len(args)))
	}
	if f.WaybillNo != "" {
		args = append(args, f.WaybillNo)
		conditions = append(conditions, "d.waybill_no = $"+argNum(len(args)))
	}
	if f.DateFrom != "" {
		args = append(args, f.DateFrom)
		conditions = append(conditions, "d.document_date >= $"+argNum(len(args))+"::date")
	}
	if f.DateTo != "" {
		args = append(args, f.DateTo)
		conditions = append(conditions, "d.document_date <= $"+argNum(len(args))+"::date")
	}

	if f.EntrySource != "" {
		// GERİ ALMA FİŞLERİ DE GELİYOR: bir toplu sevkiyatın geri
		// alınması da o listenin olayı. Kaynağı ters fiş kurulurken
		// kopyalanıyor.
		args = append(args, f.EntrySource)
		conditions = append(conditions,
			"d.entry_source = $"+argNum(len(args)))
	}

	args = append(args, f.Limit, f.Offset)
	limitArg, offsetArg := argNum(len(args)-1), argNum(len(args))

	rows, err := r.pool.Query(ctx, `
		SELECT d.id, d.kind, d.document_date::text, d.supplier_id,
		       d.waybill_no, d.reverses_document_id,
		       -- KALEM SAYISI TERS KAYITLARI SAYMIYOR. Tek hareket geri
		       -- alınınca ters satır aynı fişe yazılıyor ve sevkiyat
		       -- "2 kalem" yerine "3 kalem" görünüyordu.
		       (SELECT count(*) FROM catalog.stock_movements m
		         WHERE m.document_id = d.id
		           AND m.reverses_movement_id IS NULL) AS line_count,
		       EXISTS (SELECT 1 FROM catalog.stock_documents t
		                WHERE t.reverses_document_id = d.id) AS reversed,
		       COUNT(*) OVER () AS total
		  FROM catalog.stock_documents d
		 WHERE `+strings.Join(conditions, " AND ")+`
		 ORDER BY d.document_date DESC, d.created_at DESC
		 LIMIT $`+limitArg+` OFFSET $`+offsetArg, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.DocumentSummary{}
	total := 0
	for rows.Next() {
		var (
			d                      application.DocumentSummary
			kind                   string
			supplierID, reversedID *string
		)
		if err := rows.Scan(&d.ID, &kind, &d.Date, &supplierID, &d.WaybillNo,
			&reversedID, &d.LineCount, &d.Reversed, &total); err != nil {
			return nil, 0, err
		}
		d.Kind = kind
		d.KindText = domain.DocumentKind(kind).Turkish()
		d.SupplierID = emptyIfNull(supplierID)
		d.ReversesDocumentID = emptyIfNull(reversedID)
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) == 0 {
		total = 0
	}
	return out, total, nil
}

// FindMovement, tek hareketi satıcı kimliğiyle arar.
func (r *MovementRepo) FindMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+movementFields+`
		   FROM catalog.stock_movements m
		  WHERE m.id = $1 AND m.seller_id = $2`, movementID, sellerID)

	m, err := readMovement(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, domain.ErrItemNotFound()
		}
		return nil, err
	}
	return m, nil
}

// DocumentMovements, fişin BÜTÜN hareketlerini verir.
//
// Fiş satırlarıyla aynı şey değil: üretim satırının bileşen çıkışları da
// bu fişe bağlı ve satırlar arasında görünmüyor.
//
// ZATEN KAPANMIŞ hareketler dışarıda: ters fiş onları ikinci kez
// kapatamaz ve kapatmaya kalkışsa bakiye eksiye kayardı.
func (r *MovementRepo) DocumentMovements(ctx context.Context,
	sellerID, docID string) ([]domain.StockMovement, error) {

	rows, err := r.pool.Query(ctx,
		`SELECT `+movementFields+`
		   FROM catalog.stock_movements m
		  WHERE m.document_id = $1 AND m.seller_id = $2
		    AND m.kind <> 'reversal'
		    AND NOT EXISTS (SELECT 1 FROM catalog.stock_movements t
		                     WHERE t.reverses_movement_id = m.id)
		  ORDER BY m.created_at, m.id`, docID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []domain.StockMovement{}
	for rows.Next() {
		m, err := readMovement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// FindOpenMovement, YAŞAYAN bir hareketi arar: kapanmışsa reddeder.
//
// Ters hareket ve düzeltme bunu kullanıyor. Kapanmış hareket yeniden
// kapatılamıyor (spec: ikinci ters hareket oluşmaz).
//
// Detay penceresi FindMovement kullanıyor, bunu DEĞİL: kapanmış satırın
// bilgileri de okunabilmek zorunda, yoksa "kapanmış hareketleri göster"
// işaretlendiğinde o satırların detayı açılmazdı.
func (r *MovementRepo) FindOpenMovement(ctx context.Context, sellerID, movementID string) (*domain.StockMovement, error) {
	m, err := r.FindMovement(ctx, sellerID, movementID)
	if err != nil {
		return nil, err
	}

	// Bu kontrol domain'de YAPILAMAZ: domain kaydın KENDİ
	// ReversesMovementID'sine bakıyor, buradaki soru farklı — bu hareketi
	// kapatan BAŞKA bir hareket var mı.
	var closed bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM catalog.stock_movements
		                WHERE reverses_movement_id = $1)`, m.ID).Scan(&closed); err != nil {
		return nil, err
	}
	if closed {
		return nil, domain.ErrAlreadyReversed("hareket")
	}
	return m, nil
}

// LastUnitPrice, kalemin EN SON girilen birim maliyetini verir.
//
// Kapanmış hareketler ve ters hareketler sayılmıyor: geri alınmış bir alışın
// fiyatı "son ödediğim fiyat" değil.
func (r *MovementRepo) LastUnitPrice(ctx context.Context, sellerID, itemID string) (*domain.Money, error) {
	var priceText *string
	err := r.pool.QueryRow(ctx, `
		SELECT m.unit_price::text
		  FROM catalog.stock_movements m
		  LEFT JOIN catalog.stock_documents d ON d.id = m.document_id
		 WHERE m.item_id = $1 AND m.seller_id = $2
		   AND m.unit_price IS NOT NULL
		   AND m.kind <> 'reversal'
		   AND NOT EXISTS (SELECT 1 FROM catalog.stock_movements t
		                    WHERE t.reverses_movement_id = m.id)
		 ORDER BY COALESCE(d.document_date, m.created_at::date) DESC,
		          m.created_at DESC
		 LIMIT 1`, itemID, sellerID).Scan(&priceText)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	return readMoney(priceText)
}

// CreateMovement, tek bir ters hareketi yazar.
func (r *MovementRepo) CreateMovement(ctx context.Context, m *domain.StockMovement) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := writeMovement(ctx, tx, m); err != nil {
		return err
	}
	// Geri alma kalemin alanlarını BİR ÖNCEKİ girişe döndürüyor.
	if err := refreshItemFromLastInbound(ctx, tx, m.SellerID, m.ItemID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// refreshItemFromLastInbound, kalemin "son kullanılan" alanlarını defterdeki
// EN SON YAŞAYAN girişe göre yeniden yazar.
//
// NEDEN GEREKLİ: kalemin üstündeki tedarikçi, marka, tedarikçi barkodu,
// satın alma linki ve KDV oranı son girişin değerleri. Bir giriş geri
// alındığında o değerlerin de bir önceki girişe dönmesi gerekiyor —
// dönmezse kalem artık defterde olmayan bir girişin bilgilerini gösteriyor
// ve kullanıcı bir sonraki girişte yanlış değerlerle başlıyor.
//
// Hesap defterden okunuyor, ekrandan değil: ekran neyin geri alındığını
// bilmek zorunda kalmıyor.
//
// Alanlar COALESCE ile DEĞİL, doğrudan yazılıyor. Son yaşayan girişte o
// alan boşsa kalemde de boş olmak zorunda: geri alınan giriş bir tedarikçi
// getirmişti ve geri alındıktan sonra o tedarikçinin kalemde durması, artık
// defterde olmayan bir bilgiyi göstermek olurdu.
//
// Hiç yaşayan giriş kalmadıysa CTE boş dönüyor ve UPDATE hiçbir satıra
// değmiyor; alanlar olduğu gibi kalıyor. Temizlemek, kullanıcı bir şey
// silmediği hâlde kalemin bilgilerini silmek olurdu.
//
// Marka KİMLİĞİ hareketin üstünde değil, adı var: kimlik ada bakılarak
// bulunuyor. Marka sonradan yeniden adlandırıldıysa eşleşme olmuyor ve
// markaya dokunulmuyor — geçmişteki ad yine hareketin üstünde duruyor.
func refreshItemFromLastInbound(ctx context.Context, tx pgx.Tx,
	sellerID, itemID string) error {

	_, err := tx.Exec(ctx, `
		WITH son AS (
		    SELECT m.supplier_id, m.supplier_brand, m.supplier_barcode,
		           m.purchase_url, m.vat_rate
		      FROM catalog.stock_movements m
		      LEFT JOIN catalog.stock_documents d ON d.id = m.document_id
		     WHERE m.seller_id = $1 AND m.item_id = $2
		       AND m.kind IN ('goods_receipt', 'opening')
		       AND NOT EXISTS (SELECT 1 FROM catalog.stock_movements t
		                        WHERE t.reverses_movement_id = m.id)
		     ORDER BY COALESCE(d.document_date, m.created_at::date) DESC,
		              m.created_at DESC
		     LIMIT 1
		)
		UPDATE catalog.items i SET
		    default_supplier_id = son.supplier_id,
		    supplier_barcode    = son.supplier_barcode,
		    purchase_url        = son.purchase_url,
		    vat_rate            = son.vat_rate,
		    brand_id            = (SELECT b.id FROM catalog.brands b
		                            WHERE b.seller_id = $1
		                              AND lower(btrim(b.name))
		                                  = lower(btrim(son.supplier_brand))
		                            LIMIT 1),
		    updated_at          = now()
		  FROM son
		 WHERE i.id = $2 AND i.seller_id = $1`, sellerID, itemID)
	return err
}

// ItemMovements, bir kalemin hareketlerini yeniden eskiye döndürür.
//
// Bu liste aynı zamanda kalemin tedarikçi geçmişi: tedarikçi hareketin
// alanı olduğu için geçmiş ancak buradan okunuyor.
func (r *MovementRepo) ItemMovements(ctx context.Context, sellerID, itemID string,
	includeClosed bool, limit, offset int) ([]application.MovementView, int, error) {

	// Kapanmış satırların süzgeci SORGUDA, ekranda değil: liste sayfalı,
	// elli satır isteyip yirmisini ekranda gizlemek sayfa boyutunu ve
	// toplam sayacı yanlış gösterir.
	//
	// İki şey gizleniyor: (1) kendisi bir ters hareket olan satır,
	// (2) bir ters hareketle kapatılmış satır. Kalan tek satır düzeltmenin
	// yaşayan sonucu oluyor.
	filter := ""
	if !includeClosed {
		filter = `
		   AND m.kind <> 'reversal'
		   AND NOT EXISTS (SELECT 1 FROM catalog.stock_movements t
		                    WHERE t.reverses_movement_id = m.id)`
	}

	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.kind, m.quantity::text, m.unit_price::text,
		       m.supplier_id, m.reason, m.reason_note,
		       m.document_id, m.production_record_id,
		       COALESCE(d.document_date::text,
		                p.record_date::text,
		                m.created_at::date::text) AS tarih,
		       u.name AS unit_name,
		       EXISTS (SELECT 1 FROM catalog.stock_movements t
		                WHERE t.reverses_movement_id = m.id) AS reversed,
		       m.reverses_movement_id, m.corrects_movement_id,
		       i.name, i.stock_code, i.barcode,
		       m.supplier_brand, m.supplier_barcode, m.purchase_url,
		       m.description, m.vat_rate::text,
		       to_char(m.created_at AT TIME ZONE 'UTC',
		               'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS kayit_ani,
		       COUNT(*) OVER () AS total
		  FROM catalog.stock_movements m
		  JOIN catalog.items i ON i.id = m.item_id
		  JOIN catalog.units u ON u.id = i.unit_id
		  LEFT JOIN catalog.stock_documents d ON d.id = m.document_id
		  LEFT JOIN catalog.production_records p ON p.id = m.production_record_id
		 WHERE m.item_id = $1 AND m.seller_id = $2`+filter+`
		 ORDER BY tarih DESC, m.created_at DESC
		 LIMIT $3 OFFSET $4`, itemID, sellerID, limit, offset)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.MovementView{}
	total := 0
	for rows.Next() {
		var (
			v                                application.MovementView
			kind, reason, quantityRaw        string
			priceText, vatText               *string
			supplierID, document, production *string
			closingID, correctedID           *string
		)
		if err := rows.Scan(&v.ID, &kind, &quantityRaw, &priceText, &supplierID,
			&reason, &v.ReasonNote, &document, &production, &v.Date, &v.UnitName,
			&v.Reversed, &closingID, &correctedID,
			&v.ItemName, &v.StockCode, &v.Barcode,
			&v.SupplierBrand, &v.SupplierBarcode, &v.PurchaseURL,
			&v.Description, &vatText, &v.CreatedAt, &total); err != nil {
			return nil, 0, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, 0, err
		}
		price, err := readMoney(priceText)
		if err != nil {
			return nil, 0, err
		}

		// Ekrana MUTLAK değer ve yön gidiyor: kullanıcı eksi sayı
		// görmüyor. İşaret defterde duruyor, görünümde değil.
		absolute := q
		if absolute.IsNegative() {
			absolute = absolute.Negate()
		}
		v.Kind = kind
		v.KindText = application.MovementKindText(domain.MovementKind(kind))
		v.Inbound = !q.IsNegative()
		v.Quantity = absolute.String()
		if price != nil {
			v.UnitPrice = price.String()
		}
		if vatText != nil {
			v.VATRate = *vatText
		}
		v.SupplierID = emptyIfNull(supplierID)
		v.DocumentID = emptyIfNull(document)
		v.ProductionRecordID = emptyIfNull(production)
		v.ReversesMovementID = emptyIfNull(closingID)
		v.CorrectsMovementID = emptyIfNull(correctedID)
		if reason != "" {
			v.Reason = reason
			v.ReasonText = application.ReasonText(domain.MovementReason(reason))
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) == 0 {
		total = 0
	}
	return out, total, nil
}

// OnHand, verilen kalemlerin bakiyesini TEK sorguda döndürür.
//
// Kalem başına ayrı sorgu atılmıyor: fiş kaydederken on kalemin bakiyesi
// gerekiyor ve on sorgu atmak hem yavaş hem de sorgular arasında yazılan
// hareketler yüzünden tutarsız.
func (r *MovementRepo) OnHand(ctx context.Context, sellerID string, itemIDs []string) (map[string]domain.Quantity, error) {
	out := map[string]domain.Quantity{}
	if len(itemIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT item_id, COALESCE(SUM(quantity), 0)::text
		  FROM catalog.stock_movements
		 WHERE seller_id = $1 AND item_id = ANY($2)
		 GROUP BY item_id`, sellerID, itemIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id, text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		q, err := readQuantity(text)
		if err != nil {
			return nil, err
		}
		out[id] = q
	}
	// Hiç hareketi olmayan kalem sorgudan dönmüyor; bakiyesi sıfır.
	for _, id := range itemIDs {
		if _, exists := out[id]; !exists {
			out[id] = 0
		}
	}
	return out, rows.Err()
}

// FindOpening, kalemin açılış hareketinin durumunu verir.
//
// İki bilgi TEK sorguda: açılış hareketinin kimliği ve kalemin BÜTÜN
// hareketlerinin sayısı. İkincisi olmadan "açılış tek başına mı" sorusu
// cevaplanamıyor ve o soru düzeltmeye izin verilip verilmeyeceğini
// belirliyor.
func (r *MovementRepo) FindOpening(ctx context.Context, sellerID, itemID string) (
	application.OpeningState, error,
) {
	var out application.OpeningState
	if sellerID == "" {
		return out, domain.ErrOwnerRequired()
	}

	var (
		openingID   *string
		quantityRaw *string
		priceText   *string
	)
	err := r.pool.QueryRow(ctx, `
		WITH acilis AS (
		    SELECT m.id, m.quantity, m.unit_price
		      FROM catalog.stock_movements m
		     WHERE m.seller_id = $1 AND m.item_id = $2
		       AND m.kind = $3
		     ORDER BY m.created_at
		     LIMIT 1
		)
		SELECT (SELECT id::text FROM acilis),
		       (SELECT quantity::text FROM acilis),
		       (SELECT unit_price::text FROM acilis),
		       (SELECT count(*)
		          FROM catalog.stock_movements m
		         WHERE m.seller_id = $1 AND m.item_id = $2)`,
		sellerID, itemID, string(domain.KindOpening)).
		Scan(&openingID, &quantityRaw, &priceText, &out.TotalMovements)
	if err != nil {
		if isInvalidUUIDText(err) {
			return application.OpeningState{}, nil
		}
		return out, err
	}
	if openingID != nil {
		out.MovementID = *openingID
	}
	if quantityRaw != nil {
		q, err := readQuantity(*quantityRaw)
		if err != nil {
			return out, err
		}
		out.Quantity = q
	}
	price, err := readMoney(priceText)
	if err != nil {
		return out, err
	}
	out.UnitPrice = price
	return out, nil
}

// UpdateOpening, açılış hareketinin miktarını ve birim fiyatını düzeltir.
//
// Hareket SİLİNMİYOR, değeri düzeltiliyor: açılış bir olay değil bir
// başlangıç değeri ve o değerin düzeltilmesi geçmişi silmek sayılmıyor.
// Fişin satırı da aynı işlemde güncelleniyor; yoksa fiş ile hareket
// birbirinden ayrışıyor.
func (r *MovementRepo) UpdateOpening(ctx context.Context, sellerID,
	movementID string, qty domain.Quantity, price *domain.Money) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	// Tek tablo guncelleniyor: fisin satirlari AYRI bir tabloda degil,
	// hareketlerin kendisi. Ikinci bir guncelleme gerekmiyor.
	tag, err := r.pool.Exec(ctx, `
		UPDATE catalog.stock_movements
		   SET quantity = $3::numeric, unit_price = $4::numeric
		 WHERE id = $1 AND seller_id = $2`,
		movementID, sellerID, quantityText(qty), moneyText(price))
	if err != nil {
		return err
	}
	// Satici eslesmediyse hicbir satir degismiyor (ADR-0036).
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// SupplyReport, süzülmüş tedarik raporunu ve süzgece uyan toplamı verir.
//
// ÜRETİM OLMAYAN girişler: dışarıdan alınan mal. Üretimden doğan girişler
// (production_output) burada YOK — onlar üretim raporunda.
//
// Açılış da yok: açılış satın alma değil, defterin başlangıç noktası.
func (r *MovementRepo) SupplyReport(ctx context.Context,
	f application.ReportFilter) ([]application.SupplyReportRow, int,
	application.ReportTotals, error) {

	var empty application.ReportTotals
	if f.SellerID == "" {
		return nil, 0, empty, domain.ErrOwnerRequired()
	}

	conditions := []string{
		"m.seller_id = $1",
		"m.kind = 'goods_receipt'",
	}
	args := []any{f.SellerID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions,
			strings.Replace(condition, "?", "$"+strconv.Itoa(len(args)), 1))
	}
	if f.ItemID != "" {
		add("m.item_id = ?", f.ItemID)
	}
	if f.DateFrom != "" {
		add("COALESCE(d.document_date, m.created_at::date) >= ?::date",
			f.DateFrom)
	}
	if f.DateTo != "" {
		add("COALESCE(d.document_date, m.created_at::date) <= ?::date",
			f.DateTo)
	}
	if f.Query != "" {
		args = append(args, likeContains(f.Query))
		n := "$" + strconv.Itoa(len(args))
		conditions = append(conditions, "(i.name ILIKE "+n+likeEscapeClause+
			" OR i.stock_code ILIKE "+n+likeEscapeClause+
			" OR i.barcode ILIKE "+n+likeEscapeClause+")")
	}
	// GERİ ALINAN GİRİŞ LİSTEDE YOK: defterdeki kuralın aynısı.
	// Süzgeç sorguda olduğu için toplamlar da aynı kümeden geliyor.
	if f.ShipmentKind != "" {
		args = append(args, f.ShipmentKind)
		conditions = append(conditions,
			"COALESCE(d.entry_source, 'single') = $"+strconv.Itoa(len(args)))
	}
	if !f.IncludeClosed {
		conditions = append(conditions,
			"NOT EXISTS (SELECT 1 FROM catalog.stock_movements rv2"+
				" WHERE rv2.reverses_movement_id = m.id)")
	}
	where := strings.Join(conditions, " AND ")

	limitArg := "$" + strconv.Itoa(len(args)+1)
	offsetArg := "$" + strconv.Itoa(len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.item_id, i.name, i.stock_code, u.name,
		       COALESCE(d.document_date::text, m.created_at::date::text),
		       m.quantity::text,
		       m.unit_price::text,
		       (m.quantity * COALESCE(m.unit_price, 0))::text,
		       m.supplier_id, COALESCE(d.waybill_no, ''),
		       -- SEVKİYAT NUMARASI fişin kimliğinden türetiliyor: aynı
		       -- fişten gelen satırlarda aynı, farklı fişlerde farklı.
		       COALESCE('SVK-' || upper(left(d.id::text, 8)), ''),
		       COALESCE(d.entry_source, 'single'),
		       -- Yürüyen stok: bu girişin yazıldığı ana kadarki toplam.
		       COALESCE((
		           SELECT sum(t.quantity)
		             FROM catalog.stock_movements t
		            WHERE t.seller_id = $1 AND t.item_id = m.item_id
		              AND t.created_at <= m.created_at
		       ), 0)::text,
		       m.description,
		       EXISTS (SELECT 1 FROM catalog.stock_movements rv
		                WHERE rv.reverses_movement_id = m.id),
		       COUNT(*) OVER (),
		       SUM(m.quantity) OVER ()::text,
		       SUM(m.quantity * COALESCE(m.unit_price, 0)) OVER ()::text
		  FROM catalog.stock_movements m
		  JOIN catalog.items i ON i.id = m.item_id
		  JOIN catalog.units u ON u.id = i.unit_id
		  LEFT JOIN catalog.stock_documents d ON d.id = m.document_id
		 WHERE `+where+`
		 ORDER BY COALESCE(d.document_date, m.created_at::date) DESC,
		          m.created_at DESC
		 LIMIT `+limitArg+` OFFSET `+offsetArg, args...)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []application.SupplyReportRow{}, 0, empty, nil
		}
		return nil, 0, empty, err
	}
	defer rows.Close()

	out := []application.SupplyReportRow{}
	total := 0
	totals := empty
	for rows.Next() {
		var (
			v                          application.SupplyReportRow
			quantityRaw, stockCodeText string
			priceText, amountText      *string
			supplierID                 *string
			totalQuantity, totalAmount *string
		)
		if err := rows.Scan(&v.ID, &v.ItemID, &v.ItemName, &v.StockCode,
			&v.UnitName, &v.Date, &quantityRaw, &priceText, &amountText,
			&supplierID, &v.WaybillNo, &v.ShipmentNo, &v.ShipmentKind,
			&stockCodeText, &v.Note, &v.Reversed,
			&total, &totalQuantity, &totalAmount); err != nil {
			return nil, 0, empty, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, 0, empty, err
		}
		v.Quantity = q.String()
		if priceText != nil {
			if p, err := readMoney(priceText); err == nil && p != nil {
				v.UnitPrice = p.String()
			}
		}
		if amountText != nil {
			v.TotalCost = *amountText
		}
		v.SupplierID = emptyIfNull(supplierID)
		v.RunningStock = stockCodeText
		out = append(out, v)

		if totalQuantity != nil {
			if q, err := readQuantity(*totalQuantity); err == nil {
				totals.Quantity = q
			}
		}
		if totalAmount != nil {
			if m, err := readMoney(totalAmount); err == nil && m != nil {
				totals.Cost = *m
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, empty, err
	}
	if len(out) == 0 {
		total = 0
	}
	return out, total, totals, nil
}

// AdjustLastInbound, kalemin SON GİRİŞ hareketinin miktarına fark EKLER.
//
// "Bir önceki girişi düzelt": kullanıcı yanlış yazdığı sayıyı düzeltiyor,
// yeni bir sayım yaptığını söylemiyor. Defterde yeni satır doğmuyor.
//
// SON AÇIK GİRİŞ seçiliyor. Kapanmış satır ve çıkışlar atlanıyor:
// kapanmış bir satırı düzeltmek onu diriltmek olurdu, çıkışı düzeltmek de
// "girdiğim miktarı yanlış yazdım" demekle aynı şey değil.
//
// ÜSTÜNE YAZMIYOR, EKLİYOR. Hedef miktarı doğrudan yazmak kalemin öteki
// hareketlerini ikinci kez saydırıyordu: açılış 32, mal girişi 333, elde
// 365 iken 365 açılışa yazılınca bakiye 698 oluyordu.
func (r *MovementRepo) AdjustLastInbound(ctx context.Context,
	sellerID, itemID string, delta domain.Quantity) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}
	if delta.IsZero() {
		return nil
	}

	// Sonuç SIFIR ya da EKSİ olamıyor: şema sıfır miktarlı hareketi
	// reddediyor ve eksi bir giriş zaten giriş değil. Koşul sorgunun
	// içinde — iki ayrı turda okuyup yazmak araya giren bir hareketle
	// yanlış satırı düzeltebilirdi.
	tag, err := r.pool.Exec(ctx, `
		UPDATE catalog.stock_movements
		   SET quantity = quantity + $3::numeric
		 WHERE id = (
		     SELECT m.id
		       FROM catalog.stock_movements m
		      WHERE m.seller_id = $1 AND m.item_id = $2
		        AND m.quantity > 0
		        AND m.kind <> 'reversal'
		        AND NOT EXISTS (SELECT 1 FROM catalog.stock_movements t
		                         WHERE t.reverses_movement_id = m.id)
		      ORDER BY m.created_at DESC, m.id DESC
		      LIMIT 1)
		   AND quantity + $3::numeric > 0`,
		sellerID, itemID, quantityText(delta))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNoEntryToCorrect()
	}
	return nil
}

// sourceText, boş kaynağı şemanın kabul ettiği değere çevirir.
//
// Yapıcıdan geçmeden kurulmuş fiş (ters fiş kopyası, testler) boş
// gelebiliyor ve boş değer şema kısıtını düşürüyor.
func sourceText(k string) string {
	if k == "bulk" {
		return "bulk"
	}
	return "single"
}
