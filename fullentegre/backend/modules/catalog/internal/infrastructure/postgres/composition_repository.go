// ROL:     DRIVEN ADAPTER
//          application/port.go'daki CompositionRepository port'unu
//          PostgreSQL ile karşılar (ADR-0006, ADR-0016).
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// CompositionRepo, reçete deposunun PostgreSQL uygulaması.
type CompositionRepo struct {
	pool *pgxpool.Pool
}

func NewCompositionRepo(pool *pgxpool.Pool) *CompositionRepo {
	return &CompositionRepo{pool: pool}
}

// SetLines, kalemin bileşen satırlarını tamamen değiştirir.
//
// Sil-yaz yapılıyor çünkü istek bütün reçeteyi gönderiyor. Tek işlemde:
// yarısı yazılmış reçete, üretim kaydının yanlış miktar tüketmesi demek.
func (r *CompositionRepo) SetLines(ctx context.Context, sellerID, itemID string,
	lines []domain.ComponentLine) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM catalog.component_lines
		 WHERE item_id = $1 AND seller_id = $2`, itemID, sellerID); err != nil {
		return err
	}

	for _, l := range lines {
		// Satır ya KALEMİ ya KATEGORİYİ gösteriyor; şema ikisinden tam
		// birinin dolu olmasını zorluyor. Boş olan NULL gidiyor.
		var componentItemID, componentGroupID any
		if l.IsGroup() {
			componentGroupID = l.ComponentGroupID
		} else {
			componentItemID = l.ComponentItemID
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog.component_lines
				(id, seller_id, item_id, component_item_id,
				 component_group_id, quantity, note,
				 basis_kind, basis_key)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5::numeric, $6,
			        $7, $8)`,
			sellerID, itemID, componentItemID, componentGroupID, quantityText(l.Quantity), l.Note,
			// Boş ölçü KALEMİN KENDİ BİRİMİ demek. Yapıcıdan geçmeden
			// kurulmuş satır (göç öncesi kayıt) boş gelebiliyor ve ham
			// hâliyle yazılırsa şema kısıtı düşüyor.
			string(l.BasisOrDefault()), l.BasisKey)
		if err != nil {
			if isUniqueViolation(err) {
				return domain.ErrComponentDuplicate(l.Target())
			}
			return err
		}
	}
	return tx.Commit(ctx)
}

// Lines, kalemin BİRİNCİ SEVİYE bileşen satırlarını döndürür.
//
// Tek seviye dönüyor çünkü ağaç kapalı geliyor; alt seviyeler satıra
// tıklanınca ayrı istekle isteniyor. Her satır "açılabilir mi" bilgisini
// taşıyor: ekran reçetesi olmayan satıra açılma işareti koymamak zorunda.
func (r *CompositionRepo) Lines(ctx context.Context, sellerID, itemID string) ([]application.ComponentLineView, error) {
	// Kategori satırları da aynı sorgudan geliyor: LEFT JOIN ile hem
	// kalem hem kategori okunuyor ve hangisi doluysa adı ondan alınıyor.
	//
	// Kategorinin stok kodu, barkodu ve birimi YOK: kategori sayılan bir
	// şey değil, altındaki kalemlerin başlığı. Ekranda o kolonlar boş
	// kalıyor.
	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(cl.component_item_id::text, ''),
		       COALESCE(cl.component_group_id::text, ''),
		       COALESCE(ci.name, g.name, ''),
		       COALESCE(ci.stock_code, ''),
		       cl.quantity::text,
		       COALESCE(u.name, ''),
		       cl.note,
		       cl.basis_kind, cl.basis_key,
		       EXISTS (SELECT 1 FROM catalog.component_lines alt
		                WHERE alt.item_id = cl.component_item_id) AS expandable
		  FROM catalog.component_lines cl
		  LEFT JOIN catalog.items ci ON ci.id = cl.component_item_id
		  LEFT JOIN catalog.units u  ON u.id  = ci.unit_id
		  LEFT JOIN catalog.item_groups g ON g.id = cl.component_group_id
		 WHERE cl.item_id = $1 AND cl.seller_id = $2
		 ORDER BY COALESCE(ci.name, g.name)`, itemID, sellerID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	out := []application.ComponentLineView{}
	for rows.Next() {
		var v application.ComponentLineView
		var quantityRaw string
		if err := rows.Scan(&v.ComponentItemID, &v.ComponentGroupID,
			&v.ComponentName, &v.StockCode, &quantityRaw, &v.UnitName,
			&v.Note, &v.Basis, &v.BasisKey, &v.Expandable); err != nil {
			return nil, err
		}
		q, err := readQuantity(quantityRaw)
		if err != nil {
			return nil, err
		}
		v.Quantity = q.String()
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Sayısal özellikler SATIR BAŞINA AYRI SORGU ile değil, tek sorguda
	// geliyor. On satırlık içerik on sorgu açmaz.
	if err := r.fillCounts(ctx, sellerID, out); err != nil {
		return nil, err
	}
	return out, nil
}

// fillCounts, satırların SAYI türündeki özelliklerini tek sorguda
// okuyup yerlerine koyar.
func (r *CompositionRepo) fillCounts(ctx context.Context, sellerID string,
	lines []application.ComponentLineView) error {

	if len(lines) == 0 {
		return nil
	}
	// KATEGORİ satırları atlanıyor: kategorinin özelliği yok ve kimliği
	// bu kolonda boş. Boş metin uuid dizisine girdiğinde sorgu düşüyordu.
	ids := make([]string, 0, len(lines))
	for _, s := range lines {
		if s.ComponentItemID == "" {
			continue
		}
		ids = append(ids, s.ComponentItemID)
	}
	if len(ids) == 0 {
		return nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT item_id, attr_key, attr_number::text
		  FROM catalog.item_attributes
		 WHERE seller_id = $1 AND item_id = ANY($2)
		   AND value_type = 'number'
		 ORDER BY attr_key`, sellerID, ids)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil
		}
		return err
	}
	defer rows.Close()

	byItem := map[string][]application.NamedAmount{}
	for rows.Next() {
		var itemID, key, numberText string
		if err := rows.Scan(&itemID, &key, &numberText); err != nil {
			return err
		}
		q, err := readQuantity(numberText)
		if err != nil {
			return err
		}
		byItem[itemID] = append(byItem[itemID],
			application.NamedAmount{Name: key, Amount: q.String()})
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i := range lines {
		lines[i].Numbers = byItem[lines[i].ComponentItemID]
	}
	return nil
}

// Totals, kalemin BİRİNCİ SEVİYE içeriğinin toplamlarını verir.
//
// Toplam burada alınıyor, ekranda değil: miktar 10⁻⁶ ölçekli tam sayı ve
// ekran tarafında toplamak kayan noktaya düşmek demek.
func (r *CompositionRepo) Totals(ctx context.Context, sellerID, itemID string) (
	application.ComponentTotals, error,
) {
	var out application.ComponentTotals

	// Miktar toplamı YALNIZ tek birimde dönüyor. count(DISTINCT unit_id)
	// birden büyükse toplam yok: "5 Adet + 120 Metre" diye bir sayı yok
	// ve uydurulmuş bir toplam, olmayan toplamdan kötü.
	var quantityRaw, unitName *string
	err := r.pool.QueryRow(ctx, `
		SELECT CASE WHEN count(DISTINCT ci.unit_id) = 1
		            THEN sum(cl.quantity)::text END,
		       CASE WHEN count(DISTINCT ci.unit_id) = 1
		            THEN min(u.name) END
		  FROM catalog.component_lines cl
		  JOIN catalog.items ci ON ci.id = cl.component_item_id
		  JOIN catalog.units u  ON u.id = ci.unit_id
		 WHERE cl.item_id = $1 AND cl.seller_id = $2`,
		itemID, sellerID).Scan(&quantityRaw, &unitName)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return out, err
	}
	if quantityRaw != nil && unitName != nil {
		q, err := readQuantity(*quantityRaw)
		if err != nil {
			return out, err
		}
		out.Quantity = q.String()
		out.UnitName = *unitName
	}

	// SAYISAL ÖZELLİKLERİN AĞIRLIKLI TOPLAMI KALDIRILDI.
	//
	// Kural "reçetedeki her bileşenin her SAYI özelliğini, satır
	// miktarıyla çarp ve topla" diyordu. Sayılabilen bir özellik için
	// anlamlı:
	//
	//	2 top × (A4 Adedi 100)   = 200 yaprak      anlamlı
	//
	// ama ölçü bildiren bir özellik için anlamsız:
	//
	//	30 kg × (Genişlik 35 cm) = 1050 "cm"       anlamsız
	//
	// Genişlik, gramaj, kalınlık miktarla ölçeklenmiyor. Hangi özelliğin
	// toplanacağına PROGRAM karar veremiyor; o kararı kullanıcı veriyor
	// ve zaten veriyor: "Ana Kalem Cinsinden Toplam" formülü tam olarak
	// bunun için var. Ana Kalemler sayfasında da aynı sebeple bu kuraldan
	// vazgeçilmişti.
	//
	// Üstelik bu sayı HİÇBİR YERDE GÖSTERİLMİYORDU: ekran yanıttaki
	// totals alanını okumuyor. Hesaplanıp ağdan geçiyor, kimse bakmıyor
	// ve tek yaptığı şey — altı haneyi aşan bir çarpımda — bütün kalemin
	// okunmasını engellemekti.
	return out, nil
}

// Graph, satıcının bütün reçete çizgesini döndürür.
//
// Çevrim kontrolü bunu kullanıyor: domain veritabanı görmediği için grafı
// hazır alıyor (ADR-0005). Çizge tek sorguda geliyor; özyinelemeli SQL
// yerine Go tarafında dolaşılıyor çünkü karar ve hata mesajı domain'in işi.
func (r *CompositionRepo) Graph(ctx context.Context, sellerID string) (domain.ComponentGraph, error) {
	// KATEGORİ satırları çizgeye GİRMİYOR ve iki sebepten doğru:
	//
	// Kategori bir kalem değil — kendi reçetesi yok, zincirin halkası
	// olamıyor ve çevrim doğuramıyor. İkincisi kimliği bu kolonda NULL
	// ve düz metne okunamıyor; süzgeç olmadan "cannot scan NULL into
	// *string" ile bütün reçete kaydı düşüyordu.
	rows, err := r.pool.Query(ctx, `
		SELECT item_id, component_item_id
		  FROM catalog.component_lines
		 WHERE seller_id = $1
		   AND component_item_id IS NOT NULL`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	graph := domain.ComponentGraph{}
	for rows.Next() {
		var parent, child string
		if err := rows.Scan(&parent, &child); err != nil {
			return nil, err
		}
		graph[parent] = append(graph[parent], child)
	}
	return graph, rows.Err()
}

// ItemNames, verilen kalemlerin adlarını döndürür.
//
// Çevrim hatası kullanıcıya kimlik değil AD göstermek zorunda; yol graf
// içinden geçtiği için istekte geçmeyen kalemleri de içerebiliyor.
func (r *CompositionRepo) ItemNames(ctx context.Context, sellerID string, itemIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(itemIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, name FROM catalog.items
		 WHERE seller_id = $1 AND id = ANY($2)`, sellerID, itemIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

// ParentNames, verilen kalemi İÇERİĞİNDE kullanan kalemlerin adlarını
// döndürür.
//
// Yon Lines'in tersi: orada `item_id`, burada `component_item_id`. Silme
// engeli bunu soruyor ve hata mesajı ADI gösteriyor, kimliği değil.
//
// Liste beşle sınırlı: engeli anlatmak için birkaç ad yetiyor, yüz adlık
// hata mesajı okunmuyor.
func (r *CompositionRepo) ParentNames(ctx context.Context, sellerID,
	componentItemID string) ([]string, error) {

	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT ui.name
		  FROM catalog.component_lines cl
		  JOIN catalog.items ui ON ui.id = cl.item_id
		 WHERE cl.seller_id = $1 AND cl.component_item_id = $2
		 ORDER BY ui.name
		 LIMIT 5`, sellerID, componentItemID)
	if err != nil {
		if isInvalidUUIDText(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// HaveComponents, verilen kalemlerin hangilerinin reçetesi olduğunu TEK
// sorguda söyler.
//
// Fiş kaydedilirken her satır için soruluyor: reçetesi olan satır üretim
// satırı, olmayan düz mal girişi. On satırlı fiş on sorgu açmasın diye
// hepsi bir arada soruluyor.
//
// Haritada yalnız reçetesi OLANLAR var; olmayan kalem haritada hiç
// görünmüyor ve Go'nun sıfır değeri false olduğu için çağıran taraf ayrı
// bir kontrol yazmıyor.
func (r *CompositionRepo) HaveComponents(ctx context.Context, sellerID string,
	itemIDs []string) (map[string]bool, error) {

	out := map[string]bool{}
	if sellerID == "" {
		return nil, domain.ErrOwnerRequired()
	}
	if len(itemIDs) == 0 {
		return out, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT item_id
		  FROM catalog.component_lines
		 WHERE seller_id = $1 AND item_id = ANY($2)`, sellerID, itemIDs)
	if err != nil {
		if isInvalidUUIDText(err) {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
