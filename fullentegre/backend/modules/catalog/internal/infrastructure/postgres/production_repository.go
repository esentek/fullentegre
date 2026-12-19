// ROL:     DRIVEN ADAPTER
//          application/port.go'daki ProductionRepository port'unu
//          PostgreSQL ile karşılar (ADR-0006, ADR-0016).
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

// ProductionRepo, üretim kaydı deposunun PostgreSQL uygulaması.
//
// YAZMA YOK: üretim kaydı kendi ekranından açılmıyor, mal girişi fişinin
// içinden doğuyor. Yazma işi MovementRepo.CreateDocument içinde, fişle aynı
// işlemde yapılıyor ve oradaki writeProduction fonksiyonunu kullanıyor.
type ProductionRepo struct {
	pool *pgxpool.Pool
}

func NewProductionRepo(pool *pgxpool.Pool) *ProductionRepo {
	return &ProductionRepo{pool: pool}
}

// writeProduction, kaydı, DONDURULMUŞ reçete kopyasını ve doğurduğu hareketleri
// verilen işlem içine yazar.
//
// Üçü aynı işlemde olmak zorunda: kopya yazılmazsa kaydın ne tükettiği
// kaybolur ve geçmiş üretimin ne harcadığını söyleyen bir şey kalmaz.
//
// Fonksiyon olarak duruyor çünkü çağıran MovementRepo: üretim kaydı fişle
// birlikte, tek işlemde yazılıyor.
func writeProduction(ctx context.Context, tx pgx.Tx, rec *domain.ProductionRecord,
	movements []domain.StockMovement) error {

	_, err := tx.Exec(ctx, `
		INSERT INTO catalog.production_records
			(id, seller_id, item_id, produced_quantity, record_date, note,
			 document_id, unit_cost, operator_id)
		VALUES ($1,$2,$3,$4::numeric,$5::date,$6,$7,$8::numeric,$9)`,
		rec.ID, rec.SellerID, rec.ItemID, quantityText(rec.ProducedQuantity),
		rec.Date, rec.Note, nullIfEmpty(rec.DocumentID),
		moneyText(rec.UnitCost), nullIfEmpty(rec.OperatorID))
	if err != nil {
		return err
	}

	for _, c := range rec.Components {
		// Kategori satırından doğmayan bileşende NULL.
		var groupID any
		if c.FromGroupID != "" {
			groupID = c.FromGroupID
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog.production_components
				(id, seller_id, record_id, component_item_id,
				 unit_quantity, total_quantity, unit_name, from_group_id,
				 basis_kind, basis_key)
			VALUES (gen_random_uuid(), $1, $2, $3, $4::numeric, $5::numeric,
			        $6, $7, $8, $9)`,
			rec.SellerID, rec.ID, c.ComponentItemID,
			quantityText(c.UnitQuantity), quantityText(c.TotalQuantity),
			c.UnitName, groupID, string(c.Basis), c.BasisKey); err != nil {
			return err
		}
	}

	for _, m := range movements {
		if err := writeMovement(ctx, tx, &m); err != nil {
			return err
		}
	}
	return nil
}

// FindByID, kaydı dondurulmuş kopyasıyla birlikte arar.
func (r *ProductionRepo) FindByID(ctx context.Context, sellerID, recordID string) (*domain.ProductionRecord, bool, error) {
	var (
		rec         domain.ProductionRecord
		quantityRaw string
		documentID  *string
	)
	err := r.pool.QueryRow(ctx, `
		SELECT id, seller_id, item_id, produced_quantity::text,
		       record_date::text, note, document_id
		  FROM catalog.production_records
		 WHERE id = $1 AND seller_id = $2`, recordID, sellerID).
		Scan(&rec.ID, &rec.SellerID, &rec.ItemID, &quantityRaw,
			&rec.Date, &rec.Note, &documentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || isInvalidUUIDText(err) {
			return nil, false, domain.ErrItemNotFound()
		}
		return nil, false, err
	}
	q, err := readQuantity(quantityRaw)
	if err != nil {
		return nil, false, err
	}
	rec.ProducedQuantity = q
	rec.DocumentID = emptyIfNull(documentID)

	// İptal durumu FİŞE bakıyor: kaydı doğuran fiş ters fişle kapatılmışsa
	// bu kaydın hareketleri de geri alınmış demektir.
	closed := false
	if rec.DocumentID != "" {
		if err := r.pool.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM catalog.stock_documents
			                WHERE reverses_document_id = $1)`,
			rec.DocumentID).Scan(&closed); err != nil {
			return nil, false, err
		}
	}

	rows, err := r.pool.Query(ctx, `
		SELECT component_item_id, unit_quantity::text, total_quantity::text,
		       unit_name, COALESCE(from_group_id::text, ''),
		       basis_kind, basis_key
		  FROM catalog.production_components
		 WHERE record_id = $1 AND seller_id = $2
		 ORDER BY id`, recordID, sellerID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			c                                   domain.FrozenComponent
			unitQuantityText, totalQuantityText string
		)
		var basisKind string
		if err := rows.Scan(&c.ComponentItemID, &unitQuantityText, &totalQuantityText,
			&c.UnitName, &c.FromGroupID, &basisKind, &c.BasisKey); err != nil {
			return nil, false, err
		}
		c.Basis = domain.ComponentBasis(basisKind)
		unitQty, err := readQuantity(unitQuantityText)
		if err != nil {
			return nil, false, err
		}
		totalQty, err := readQuantity(totalQuantityText)
		if err != nil {
			return nil, false, err
		}
		c.UnitQuantity = unitQty
		c.TotalQuantity = totalQty
		// Ölçü cinsinden miktar kayıtta ayrıca tutulmuyor: birim miktar
		// ile üretilen adedin çarpımı ve ikisi de donmuş durumda.
		c.BasisQuantity = unitQty.MulBy(rec.ProducedQuantity)
		rec.Components = append(rec.Components, c)
	}
	return &rec, closed, rows.Err()
}

// List, süzülmüş üretim kaydı listesini ve toplam kayıt sayısını verir.
//
// "İptal edilmiş mi" sorusu kaydın kendisine değil FİŞİNE bakıyor: kayıt
// ters kayıtla kapatılmıyor, doğduğu fiş ters fişle kapatılınca hareketleri
// birlikte geri alınıyor.
func (r *ProductionRepo) List(ctx context.Context, sellerID, itemID string,
	limit, offset int) ([]application.ProductionSummary, int, error) {

	if sellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	// itemID boşsa bütün kalemlerin kayıtları; NULL karşılaştırmasıyla tek
	// sorguda çözülüyor, iki ayrı sorgu yazılmıyor.
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.item_id, i.name, i.stock_code,
		       p.produced_quantity::text, u.name AS unit_name,
		       p.record_date::text, p.note,
		       (SELECT count(*) FROM catalog.production_components pc
		         WHERE pc.record_id = p.id) AS component_count,
		       COALESCE(p.document_id::text, '') AS document_id,
		       EXISTS (SELECT 1 FROM catalog.stock_documents t
		                WHERE t.reverses_document_id = p.document_id) AS reversed,
		       COUNT(*) OVER () AS total
		  FROM catalog.production_records p
		  JOIN catalog.items i ON i.id = p.item_id
		  JOIN catalog.units u ON u.id = i.unit_id
		 WHERE p.seller_id = $1
		   AND ($2 = '' OR p.item_id::text = $2)
		 ORDER BY p.record_date DESC, p.created_at DESC
		 LIMIT $3 OFFSET $4`, sellerID, itemID, limit, offset)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.ProductionSummary{}
	total := 0
	for rows.Next() {
		var (
			s           application.ProductionSummary
			quantityRaw string
		)
		if err := rows.Scan(&s.ID, &s.ItemID, &s.ItemName, &s.StockCode,
			&quantityRaw, &s.UnitName, &s.Date, &s.Note,
			&s.ComponentCount, &s.DocumentID, &s.Reversed, &total); err != nil {
			return nil, 0, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, 0, err
		}
		s.ProducedQuantity = q.String()
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) == 0 {
		total = 0
	}
	return out, total, nil
}

// ProductionReport, süzülmüş üretim raporunu ve süzgece uyan toplamı verir.
//
// YÜRÜYEN STOK burada hesaplanıyor, ekranda değil: "bu üretimden sonra
// elimde kaç tane kaldı" sorusu defterin tamamını o ana kadar toplamayı
// gerektiriyor ve ekranın elinde yalnız gösterdiği sayfa var.
//
// Toplam da burada: sayfanın değil SÜZGECİN toplamı isteniyor.
func (r *ProductionRepo) ProductionReport(ctx context.Context,
	f application.ReportFilter) ([]application.ProductionReportRow, int,
	application.ReportTotals, error) {

	var empty application.ReportTotals
	if f.SellerID == "" {
		return nil, 0, empty, domain.ErrOwnerRequired()
	}

	conditions := []string{"p.seller_id = $1"}
	args := []any{f.SellerID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions,
			strings.Replace(condition, "?", "$"+strconv.Itoa(len(args)), 1))
	}
	if f.ItemID != "" {
		add("p.item_id = ?", f.ItemID)
	}
	if f.OperatorID != "" {
		add("p.operator_id = ?", f.OperatorID)
	}
	if f.DateFrom != "" {
		add("p.record_date >= ?::date", f.DateFrom)
	}
	if f.DateTo != "" {
		add("p.record_date <= ?::date", f.DateTo)
	}
	if f.ShipmentKind != "" {
		args = append(args, f.ShipmentKind)
		conditions = append(conditions,
			"COALESCE((SELECT d2.entry_source FROM catalog.stock_documents d2"+
				" WHERE d2.id = p.document_id), 'single') = $"+
				strconv.Itoa(len(args)))
	}
	if f.Query != "" {
		args = append(args, likeContains(f.Query))
		n := "$" + strconv.Itoa(len(args))
		conditions = append(conditions, "(i.name ILIKE "+n+likeEscapeClause+
			" OR i.stock_code ILIKE "+n+likeEscapeClause+
			" OR i.barcode ILIKE "+n+likeEscapeClause+")")
	}
	// GERİ ALINAN ÜRETİM LİSTEDE YOK.
	//
	// Fiş ters fişle kapatıldıysa o üretim olmamış sayılıyor; defterdeki
	// kuralın aynısı. Süzgeç SORGUDA, ekranda değil: toplamlar aynı
	// kümeden hesaplanıyor ve satırı gizleyip toplamda saymak
	// kullanıcının toplayamadığı bir liste yapardı.
	if !f.IncludeClosed {
		conditions = append(conditions,
			"NOT EXISTS (SELECT 1 FROM catalog.stock_documents rd"+
				" WHERE rd.reverses_document_id = p.document_id)")
	}
	where := strings.Join(conditions, " AND ")

	// Toplam AYRI SORGU DEĞİL: pencere fonksiyonuyla aynı sorguda. İki
	// sorgu arasında yazılan kayıt sayacı tutarsız bırakırdı.
	limitArg := "$" + strconv.Itoa(len(args)+1)
	offsetArg := "$" + strconv.Itoa(len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, `
		WITH suzulen AS (
		    SELECT p.id, p.item_id, p.record_date, p.produced_quantity,
		           p.unit_cost, p.note, p.operator_id, p.document_id,
		           p.created_at,
		           i.name AS item_name, i.stock_code, i.barcode,
		           u.name AS unit_name,
		           -- SEVKİYAT NUMARASI fişin kimliğinden türetiliyor:
		           -- aynı fişten gelen satırlarda aynı, farklı fişlerde
		           -- farklı.
		           COALESCE('SVK-' || upper(left(d.id::text, 8)), '')
		               AS sevkiyat_no,
		           COALESCE(d.entry_source, 'single') AS sevkiyat_turu
		      FROM catalog.production_records p
		      JOIN catalog.items i ON i.id = p.item_id
		      JOIN catalog.units u ON u.id = i.unit_id
		      LEFT JOIN catalog.stock_documents d ON d.id = p.document_id
		     WHERE `+where+`
		)
		SELECT s.id, s.item_id, s.item_name, s.stock_code, s.unit_name,
		       s.record_date::text,
		       s.produced_quantity::text,
		       s.unit_cost::text,
		       (s.produced_quantity * COALESCE(s.unit_cost, 0))::text,
		       -- YÜRÜYEN STOK: o üretimin yazıldığı ANA kadar defterde
		       -- biriken miktar — satırın kendi miktarı değil.
		       --
		       -- created_at ile sınırlanıyor, tarihle değil: aynı gün üç
		       -- üretim varsa üçü de aynı tarihi taşıyor ve tarihle
		       -- sınırlamak üçünde de aynı sayıyı gösterirdi. Üretimin
		       -- kendi hareketleri aynı işlemde yazıldığı için eşitlik
		       -- onları da içeriyor.
		       COALESCE((
		           SELECT sum(m.quantity)
		             FROM catalog.stock_movements m
		            WHERE m.seller_id = $1 AND m.item_id = s.item_id
		              AND m.created_at <= s.created_at
		       ), 0)::text,
		       s.note,
		       s.operator_id,
		       s.sevkiyat_no,
		       s.sevkiyat_turu,
		       EXISTS (SELECT 1 FROM catalog.stock_documents rd
		                WHERE rd.reverses_document_id = s.document_id),
		       COUNT(*) OVER () AS toplam,
		       SUM(s.produced_quantity) OVER ()::text AS toplam_miktar,
		       SUM(s.produced_quantity * COALESCE(s.unit_cost, 0))
		           OVER ()::text AS toplam_maliyet
		  FROM suzulen s
		 ORDER BY s.record_date DESC, s.created_at DESC
		 LIMIT `+limitArg+` OFFSET `+offsetArg, args...)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []application.ProductionReportRow{}, 0, empty, nil
		}
		return nil, 0, empty, err
	}
	defer rows.Close()

	out := []application.ProductionReportRow{}
	total := 0
	totals := empty
	for rows.Next() {
		var (
			v                          application.ProductionReportRow
			quantityRaw, stockCodeText string
			priceText, totalText       *string
			staff                      *string
			totalQuantity, totalCost   *string
		)
		if err := rows.Scan(&v.ID, &v.ItemID, &v.ItemName, &v.StockCode,
			&v.UnitName, &v.Date, &quantityRaw, &priceText, &totalText,
			&stockCodeText, &v.Note, &staff, &v.ShipmentNo, &v.ShipmentKind,
			&v.Reversed, &total,
			&totalQuantity, &totalCost); err != nil {
			return nil, 0, empty, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, 0, empty, err
		}
		v.Quantity = q.String()
		if priceText != nil {
			f, err := readMoney(priceText)
			if err != nil {
				return nil, 0, empty, err
			}
			if f != nil {
				v.UnitCost = f.String()
			}
		}
		if totalText != nil {
			v.TotalCost = *totalText
		}
		v.RunningStock = stockCodeText
		v.OperatorID = emptyIfNull(staff)
		out = append(out, v)

		if totalQuantity != nil {
			if q, err := readQuantity(*totalQuantity); err == nil {
				totals.Quantity = q
			}
		}
		if totalCost != nil {
			if m, err := readMoney(totalCost); err == nil && m != nil {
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

// UpdateProductionCost, üretim kaydının birim maliyetini ve notunu düzeltir.
//
// MİKTAR BURADAN DEĞİŞMİYOR ve bilerek değişmiyor: miktar defterdeki
// hareketin konusu. Burada değiştirilse kayıt ile hareketler ayrışır ve
// bakiye sessizce yanlış kalır — açılış satırının üstüne bakiye yazılınca
// olan şeyin aynısı. Miktar düzeltmesi hareket defterindeki Düzelt ile
// yapılıyor: ters kayıt ve yenisi.
//
// Maliyet ise yalnız para: hiçbir bakiyeye dokunmuyor, serbestçe
// düzeltilebiliyor. Ürettiren kişiye göre fiyat değiştiği için de gerekiyor.
func (r *ProductionRepo) UpdateProductionCost(ctx context.Context,
	sellerID, recordID string, unitCost *domain.Money, note string) error {

	if sellerID == "" {
		return domain.ErrOwnerRequired()
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE catalog.production_records
		   SET unit_cost = $3::numeric, note = $4
		 WHERE id = $1 AND seller_id = $2`,
		recordID, sellerID, moneyText(unitCost), note)
	if err != nil {
		if isInvalidUUIDText(err) {
			return domain.ErrItemNotFound()
		}
		return err
	}
	// Satıcı eşleşmediyse hiçbir satır değişmiyor (ADR-0036).
	if tag.RowsAffected() == 0 {
		return domain.ErrItemNotFound()
	}
	return nil
}

// RepresentativeUse, bir kalemin BAŞKA kalemlerin üretiminde temsilen ne
// kadar tüketildiğini verir.
//
// KAYNAK DONDURULMUŞ KOPYALAR, defter değil: bu tüketimler kalemin
// stoğundan düşmedi. Stok sipariş geldikçe düşüyor — üretim her zaman
// olmuyor ve ikisinde birden düşürülse aynı tüketim iki kez sayılırdı.
//
// GERİ ALINAN ÜRETİM TOPLAMA GİRMİYOR ama satır olarak listede duruyor:
// kullanıcı neyin neden sayılmadığını görebilmek zorunda.
func (r *ProductionRepo) RepresentativeUse(ctx context.Context,
	sellerID, itemID string) ([]application.RepresentativeUseRow, domain.Quantity, error) {

	if sellerID == "" {
		return nil, 0, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.id, i.name, i.stock_code,
		       p.record_date::text,
		       p.produced_quantity::text,
		       c.total_quantity::text,
		       c.unit_name,
		       EXISTS (SELECT 1 FROM catalog.stock_documents rd
		                WHERE rd.reverses_document_id = p.document_id)
		  FROM catalog.production_components c
		  JOIN catalog.production_records p ON p.id = c.record_id
		  JOIN catalog.items i ON i.id = p.item_id
		 WHERE c.seller_id = $1 AND c.component_item_id = $2
		 ORDER BY p.record_date DESC, p.created_at DESC`,
		sellerID, itemID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return []application.RepresentativeUseRow{}, 0, nil
		}
		return nil, 0, err
	}
	defer rows.Close()

	out := []application.RepresentativeUseRow{}
	var total domain.Quantity
	for rows.Next() {
		var (
			v                         application.RepresentativeUseRow
			producedText, quantityRaw string
		)
		if err := rows.Scan(&v.ProductionID, &v.ParentItemName,
			&v.ParentStockCode, &v.Date, &producedText, &quantityRaw,
			&v.UnitName, &v.Reversed); err != nil {
			return nil, 0, err
		}
		produced, err := readQuantity(producedText)
		if err != nil {
			return nil, 0, err
		}
		mustQuantity, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, 0, err
		}
		// Kopyada tüketim EKSİ işaretli durabiliyor; ekranda mutlak değer.
		if mustQuantity.IsNegative() {
			mustQuantity = mustQuantity.Negate()
		}
		v.ProducedQuantity = produced.String()
		v.Quantity = mustQuantity.String()
		if !v.Reversed {
			total = total.Add(mustQuantity)
		}
		out = append(out, v)
	}
	return out, total, rows.Err()
}

// FrozenInOthers, kalemin BAŞKA kalemlerin geçmiş üretim kayıtlarında
// bileşen olarak donmuş olup olmadığını söyler.
//
// Kendi kayıtları HARİÇ: onlar kalem silinirken kalemle birlikte gidiyor,
// engel değil.
func (r *ProductionRepo) FrozenInOthers(ctx context.Context,
	sellerID, itemID string) ([]string, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT i.name
		  FROM catalog.production_components c
		  JOIN catalog.production_records p ON p.id = c.record_id
		  JOIN catalog.items i             ON i.id = p.item_id
		 WHERE c.seller_id = $1
		   AND c.component_item_id = $2
		   AND p.item_id <> $2
		 ORDER BY i.name`, sellerID, itemID)
	if err != nil {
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
