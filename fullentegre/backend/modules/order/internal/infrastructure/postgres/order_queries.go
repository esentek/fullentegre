// ROL:     DRIVEN ADAPTER
//          OrderRepository'nin okuma tarafı: liste, sayaçlar ve senkron
//          turunun imleci. Yazma tarafı order_repository.go'da.
// KALIP:   Repository (DDD) + Adapter (GoF, yapısal)

package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fullentegre/modules/order/internal/application"
	"fullentegre/modules/order/internal/domain"
	"fullentegre/pkg/apperr"
)

// sipariş + paket sütunları; üç sorgu da aynı şekli okuyor.
const packageColumns = `
	o.id, o.seller_id, o.channel, o.marketplace, o.marketplace_order_no,
	o.customer_full_name, o.customer_city, o.customer_district,
	o.customer_address, o.ordered_at, o.fulfillment_model, o.country_code,
	p.id, p.marketplace_package_id, p.cargo_code, p.cargo_carrier,
	p.tracking_no, p.local_status, p.channel_status, p.dispatch_deadline,
	p.claim_deadline`

// buildWhere, süzgeci SQL koşuluna çevirir.
//
// skipStatus / skipMarketplace: sayaç sorguları ilgili alanı yok sayıyor —
// "yeni sekmesindeyken diğer sekmelerin sayısı" ancak böyle hesaplanıyor.
func buildWhere(f application.PackageFilter, skipStatus, skipMarketplace bool) (string, []any) {
	var conds []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}

	add("o.seller_id = $%d", f.SellerID)

	if f.Channel != "" {
		add("o.channel = $%d", string(f.Channel))
	}
	if f.Marketplace != "" && !skipMarketplace {
		add("o.marketplace = $%d", string(f.Marketplace))
	}
	if f.Status != "" && !skipStatus {
		add("p.local_status = $%d", string(f.Status))
	}
	if f.MarketplaceOrderNo != "" {
		add(`o.marketplace_order_no ILIKE '%%' || $%d || '%%' ESCAPE '\'`, escapeLike(f.MarketplaceOrderNo))
	}
	if f.CustomerName != "" {
		add(`o.customer_full_name ILIKE '%%' || $%d || '%%' ESCAPE '\'`, escapeLike(f.CustomerName))
	}
	if !f.OrderedFrom.IsZero() {
		add("o.ordered_at >= $%d", f.OrderedFrom.UTC())
	}
	if !f.OrderedTo.IsZero() {
		add("o.ordered_at <= $%d", f.OrderedTo.UTC())
	}

	// Kalem alanları alt sorguyla süzülüyor: bir paketin kalemlerinden biri
	// eşleşiyorsa paket listeye giriyor.
	if f.ProductName != "" || f.Barcode != "" || f.SKU != "" {
		var lineConds []string
		if f.ProductName != "" {
			args = append(args, escapeLike(f.ProductName))
			lineConds = append(lineConds,
				fmt.Sprintf(`l.product_name ILIKE '%%' || $%d || '%%' ESCAPE '\'`, len(args)))
		}
		if f.Barcode != "" {
			args = append(args, f.Barcode)
			lineConds = append(lineConds, fmt.Sprintf("l.barcode = $%d", len(args)))
		}
		if f.SKU != "" {
			args = append(args, f.SKU)
			lineConds = append(lineConds, fmt.Sprintf("l.sku = $%d", len(args)))
		}
		conds = append(conds, "EXISTS (SELECT 1 FROM orders.order_lines l"+
			" WHERE l.package_id = p.id AND "+strings.Join(lineConds, " AND ")+")")
	}

	return "WHERE " + strings.Join(conds, " AND "), args
}

// escapeLike, kullanıcının yazdığı arama metnindeki LIKE joker
// karakterlerini (%, _) ve kaçış karakterinin kendisini (\) etkisizleştirir.
//
// Niçin: "%" yazan kullanıcı bütün kayıtları, "_" yazan her tek karakteri
// eşleştiriyordu. Metin harfi harfine aranmalı. Sorgu tarafında
// ESCAPE '\' ile birlikte kullanılır.
func escapeLike(s string) string {
	return likeEscaper.Replace(s)
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListPackages, süzgece uyan paketleri siparişleriyle getirir.
func (r *OrderRepo) ListPackages(ctx context.Context, f application.PackageFilter) ([]*domain.Order, error) {
	if err := requireSeller(f.SellerID); err != nil {
		return nil, err
	}

	where, args := buildWhere(f, false, false)
	q := `SELECT ` + packageColumns + `
		    FROM orders.packages p
		    JOIN orders.orders o ON o.id = p.order_id ` + where + `
		   ORDER BY o.ordered_at DESC, p.id`

	if f.Limit > 0 {
		args = append(args, f.Limit)
		q += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if f.Offset > 0 {
		args = append(args, f.Offset)
		q += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		if isInvalidUUID(err) {
			return nil, apperr.NotFound("order.not_found", "sipariş bulunamadı")
		}
		return nil, fmt.Errorf("paketler listelenemedi: %w", err)
	}
	defer rows.Close()

	return r.collect(ctx, rows)
}

// FindOrderByPackage, paketi içeren siparişi BÜTÜN paketleriyle getirir.
// Ayrıntı ekranı tek paketi gösteriyor ama hazırlık işlemleri siparişin
// tamamını bilmek zorunda.
func (r *OrderRepo) FindOrderByPackage(ctx context.Context, sellerID string, id domain.PackageID) (*domain.Order, error) {
	if err := requireSeller(sellerID); err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+packageColumns+`
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		 WHERE o.seller_id = $1
		   AND o.id = (SELECT order_id FROM orders.packages WHERE id = $2)
		 ORDER BY p.id`,
		sellerID, string(id))
	if err != nil {
		if isInvalidUUID(err) {
			return nil, apperr.NotFound("package.not_found", "paket bulunamadı")
		}
		return nil, fmt.Errorf("paket aranamadı: %w", err)
	}
	defer rows.Close()

	out, err := r.collect(ctx, rows)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, apperr.NotFound("package.not_found", "paket bulunamadı")
	}
	return out[0], nil
}

// collect, satırları sipariş ve paket nesnelerine çevirir ve kalemlerini
// yükler.
func (r *OrderRepo) collect(ctx context.Context, rows pgx.Rows) ([]*domain.Order, error) {
	type pkgRow struct {
		orderID domain.OrderID
		pkg     *domain.Package
	}

	orders := map[domain.OrderID]*orderShell{}
	var order []domain.OrderID
	var pkgs []pkgRow

	for rows.Next() {
		var (
			oID, sellerID, channel string
			mp, orderNo            *string
			name, city, dist, addr string
			orderedAt              time.Time
			model, countryCode     string

			pID            string
			mpPkgID, cargo *string
			carrier, track string
			localStatus    string
			channelStatus  string
			deadline       *time.Time
			claimDeadline  *time.Time
		)
		if err := rows.Scan(&oID, &sellerID, &channel, &mp, &orderNo,
			&name, &city, &dist, &addr, &orderedAt, &model, &countryCode,
			&pID, &mpPkgID, &cargo, &carrier, &track,
			&localStatus, &channelStatus, &deadline, &claimDeadline); err != nil {
			return nil, fmt.Errorf("satır okunamadı: %w", err)
		}

		id := domain.OrderID(oID)
		if _, ok := orders[id]; !ok {
			orders[id] = &orderShell{
				id: id, sellerID: sellerID, channel: domain.Channel(channel),
				marketplace: domain.Marketplace(emptyIfNull(mp)),
				orderNo:     emptyIfNull(orderNo),
				customer: domain.Customer{
					FullName: name, City: city, District: dist, Address: addr,
				},
				orderedAt:   orderedAt,
				model:       domain.FulfillmentModel(model),
				countryCode: countryCode,
			}
			order = append(order, id)
		}

		p := domain.RehydratePackage(
			domain.PackageID(pID), id,
			emptyIfNull(mpPkgID), emptyIfNull(cargo), carrier, track,
			domain.LocalStatus(localStatus), channelStatus,
			zeroIfNull(deadline), nil)
		// İade süresi RehydratePackage'a parametre olarak eklenmedi: imza
		// uzadıkça çağrı yerinde hangi tarihin hangisi olduğu okunamıyor.
		p.SetClaimDeadline(zeroIfNull(claimDeadline))
		pkgs = append(pkgs, pkgRow{orderID: id, pkg: p})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("okuma tamamlanamadı: %w", err)
	}
	rows.Close()

	if len(pkgs) == 0 {
		return nil, nil
	}

	ids := make([]string, 0, len(pkgs))
	for _, p := range pkgs {
		ids = append(ids, string(p.pkg.ID()))
	}
	lines, err := r.loadLines(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]*domain.Order, 0, len(order))
	byOrder := map[domain.OrderID][]*domain.Package{}
	for _, p := range pkgs {
		withLines := domain.RehydratePackage(
			p.pkg.ID(), p.orderID,
			p.pkg.MarketplacePackageID(), p.pkg.CargoCode(),
			p.pkg.CargoCarrier(), p.pkg.TrackingNo(),
			p.pkg.LocalStatus(), p.pkg.ChannelStatus(),
			p.pkg.DispatchDeadline(), lines[string(p.pkg.ID())])
		withLines.SetClaimDeadline(p.pkg.ClaimDeadline())
		byOrder[p.orderID] = append(byOrder[p.orderID], withLines)
	}
	for _, id := range order {
		s := orders[id]
		o := domain.RehydrateOrder(
			s.id, s.sellerID, s.channel, s.marketplace, s.orderNo,
			s.customer, s.orderedAt, byOrder[id])
		// İş modeli RehydrateOrder'a parametre olarak eklenmedi: imza
		// uzadıkça çağrı yerinde hangi string'in neye karşılık geldiği
		// okunamıyor. Setter boş ve geçersiz değeri yok sayıyor.
		o.SetFulfillment(s.model, s.countryCode)
		out = append(out, o)
	}
	return out, nil
}

type orderShell struct {
	id          domain.OrderID
	sellerID    string
	channel     domain.Channel
	marketplace domain.Marketplace
	orderNo     string
	customer    domain.Customer
	orderedAt   time.Time
	model       domain.FulfillmentModel
	countryCode string
}

func (r *OrderRepo) loadLines(ctx context.Context, packageIDs []string) (map[string][]domain.OrderLine, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT package_id, marketplace_line_id, product_name, barcode, sku,
		       quantity, unit_price, currency, image_url
		  FROM orders.order_lines
		 WHERE package_id = ANY($1)`, packageIDs)
	if err != nil {
		return nil, fmt.Errorf("kalemler okunamadı: %w", err)
	}
	defer rows.Close()

	out := map[string][]domain.OrderLine{}
	for rows.Next() {
		var (
			pkgID, lineID, name, barcode, sku, currency, img string
			qty                                              int
			price                                            int64
		)
		if err := rows.Scan(&pkgID, &lineID, &name, &barcode, &sku,
			&qty, &price, &currency, &img); err != nil {
			return nil, fmt.Errorf("kalem okunamadı: %w", err)
		}
		out[pkgID] = append(out[pkgID],
			domain.RehydrateOrderLine(lineID, name, barcode, sku, qty, price, currency, img))
	}
	return out, rows.Err()
}

// CountByStatus, süzgecin DURUM alanını yok sayarak her durumdaki paket
// sayısını verir.
func (r *OrderRepo) CountByStatus(ctx context.Context, f application.PackageFilter) ([]application.StatusCount, error) {
	if err := requireSeller(f.SellerID); err != nil {
		return nil, err
	}
	where, args := buildWhere(f, true, false)

	rows, err := r.pool.Query(ctx, `
		SELECT p.local_status, count(*)
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id `+where+`
		 GROUP BY p.local_status`, args...)
	if err != nil {
		return nil, fmt.Errorf("durum sayaçları alınamadı: %w", err)
	}
	defer rows.Close()

	seen := map[domain.LocalStatus]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		seen[domain.LocalStatus(s)] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Boş sekme de sıfırla görünmeli; sıra domain'de tanımlı.
	out := make([]application.StatusCount, 0, len(domain.AllStatuses))
	for _, s := range domain.AllStatuses {
		out = append(out, application.StatusCount{Status: s, Count: seen[s]})
	}
	return out, nil
}

// CountByMarketplace, süzgecin PAZARYERİ alanını yok sayarak her
// pazaryerindeki paket sayısını verir.
// CountByMarketplace, pazaryeri sütununun sayıları.
//
// SEÇİLİ SEKMEYİ DEĞİL, KALAN İŞİ SAYIYOR. Yalnız gönderilmeyi bekleyen
// paketler (yeni + gönderime hazır) sayılıyor; kullanıcı Teslim sekmesine
// geçtiğinde sol sütundaki sayılar değişmiyor. Soru "bu pazaryerinde kaç
// işim kaldı", "bu sekmede kaç satır var" değil.
//
// Pazaryeri süzgeci de yok sayılıyor: Trendyol seçiliyken Hepsiburada'nın
// sayısı da görünmek zorunda.
func (r *OrderRepo) CountByMarketplace(ctx context.Context, f application.PackageFilter) ([]application.MarketplaceCount, error) {
	if err := requireSeller(f.SellerID); err != nil {
		return nil, err
	}
	where, args := buildWhere(f, true, true)
	args = append(args, statusStrings(domain.PendingShipmentStatuses()))

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT o.marketplace, count(*)
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		 %s AND p.local_status = ANY($%d)
		 GROUP BY o.marketplace`, where, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("pazaryeri sayaçları alınamadı: %w", err)
	}
	defer rows.Close()

	var out []application.MarketplaceCount
	for rows.Next() {
		var mp *string
		var n int
		if err := rows.Scan(&mp, &n); err != nil {
			return nil, err
		}
		out = append(out, application.MarketplaceCount{
			Marketplace: domain.Marketplace(emptyIfNull(mp)), Count: n,
		})
	}
	return out, rows.Err()
}

// CountPackages, süzgece uyan paketlerin TOPLAM sayısı. Sayfa gezinme
// şeridi bunu kullanıyor.
//
// Limit ve Offset yok sayılıyor — zaten buildWhere'e girmiyorlar; durum ve
// pazaryeri UYGULANIYOR, çünkü bu sayı seçili listenin uzunluğu.
//
// Satıcı kimliği zorunlu (ADR-0036): sayfa sayısı da bir bilgi, sahipsiz
// sorulamaz.
func (r *OrderRepo) CountPackages(ctx context.Context, f application.PackageFilter) (int, error) {
	if err := requireSeller(f.SellerID); err != nil {
		return 0, err
	}
	where, args := buildWhere(f, false, false)

	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*)
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		`+where, args...).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("paket sayısı alınamadı: %w", err)
	}
	return n, nil
}

// CountPendingShipment, BÜTÜN satıcıların gönderilmeyi bekleyen paket
// sayısı. Panelin sağ üst sayacı; satıcı ve pazaryeri seçiminden bağımsız.
func (r *OrderRepo) CountPendingShipment(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM orders.packages
		 WHERE local_status = ANY($1)`,
		statusStrings(domain.PendingShipmentStatuses())).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("bekleyen paket sayısı alınamadı: %w", err)
	}
	return n, nil
}

// statusStrings, durum listesini sorgu parametresine çevirir. Hangi
// durumların "bekliyor" sayıldığına domain karar veriyor; burada yalnız
// biçim değişiyor.
func statusStrings(ss []domain.LocalStatus) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		out = append(out, string(s))
	}
	return out
}

// --- Senkron turu (ADR-0023) ---

// OldestOpenOrderedAt, kapalı sipariş penceresinin dayandığı tarih. Açık
// siparişimiz yoksa sıfır döner ve çağıran istek atmaz.
func (r *OrderRepo) OldestOpenOrderedAt(ctx context.Context, sellerID string, mp domain.Marketplace) (time.Time, error) {
	if err := requireSeller(sellerID); err != nil {
		return time.Time{}, err
	}
	var t *time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT min(o.ordered_at)
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		 WHERE o.seller_id = $1 AND o.marketplace = $2
		   AND p.local_status IN ('new', 'ready_to_ship', 'in_transit')`,
		sellerID, string(mp)).Scan(&t)
	if err != nil {
		return time.Time{}, fmt.Errorf("en eski açık sipariş alınamadı: %w", err)
	}
	return zeroIfNull(t), nil
}

func (r *OrderRepo) LoadCursor(ctx context.Context, sellerID string, mp domain.Marketplace, job string) (application.SyncCursor, error) {
	if err := requireSeller(sellerID); err != nil {
		return application.SyncCursor{}, err
	}
	var last *time.Time
	var state string
	err := r.pool.QueryRow(ctx, `
		SELECT last_synced, cursor_state FROM orders.sync_cursors
		 WHERE seller_id = $1 AND marketplace = $2 AND job = $3`,
		sellerID, string(mp), job).Scan(&last, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.SyncCursor{}, nil // hiç çalışmamış
	}
	if err != nil {
		return application.SyncCursor{}, fmt.Errorf("imleç okunamadı: %w", err)
	}
	return application.SyncCursor{LastSynced: zeroIfNull(last), State: state}, nil
}

// MarkMissing, turda görülmeyen açık paketleri kayıp adayı yapar ve
// bekleme süresi dolanları iptale geçirir.
//
// NİÇİN GEREKLİ: Hepsiburada iptal edilen paketi hiçbir uçta döndürmüyor
// (belgesi: "/packages/.../cancelled uç noktası yoktur, 404 döner").
// Paket yalnız listelerden kayboluyor ve bizde son görüldüğü durumda
// sonsuza kadar kalıyordu.
//
// ÜÇ KORUMA:
//
//  1. İKİNCİ İSTEK ATILMIYOR. Bu metot o turun ZATEN çekilmiş listesini
//     alıyor. Ayrı bir doğrulama çağrısı pazaryerinin geçici
//     tutarsızlığını yakalayıp gerçek siparişi iptal ettiriyor.
//  2. BEKLEME SÜRESİ. Kararı domain veriyor; paket geçici kaybolabiliyor.
//  3. YALNIZ AÇIK PAKETLER. Kapalı paketin listelerde olmaması normal.
//
// Tur hatayla bittiyse çağrılmaması ÇAĞIRANIN sorumluluğu — eksik liste
// bütün siparişleri kayıp gösterir.
func (r *OrderRepo) MarkMissing(
	ctx context.Context, sellerID string, mp domain.Marketplace,
	seen []string, coveredSince, now time.Time,
) (int, error) {
	if err := requireSeller(sellerID); err != nil {
		return 0, err
	}

	// Kapsanan aralık bildirilmemişse hiçbir şey yapılmıyor. Sıfır tarih
	// "sınır yok" demek olur ve o sınır tam da yanlış iptali engelleyen
	// şey. Çağıranın atlamaması gereken koşul burada ikinci kez
	// kontrol ediliyor çünkü bedeli canlı bir siparişin ölmesi.
	if coveredSince.IsZero() {
		return 0, fmt.Errorf(
			"kayıp tespiti kapsanan aralık olmadan çalıştırılamaz")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("işlem başlatılamadı: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	open := statusStrings(openStatuses())

	// 1 · Turda GÖRÜLEN paketlerin adaylığı siliniyor.
	if len(seen) > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE orders.packages p
			   SET missing_since = NULL, updated_at = now()
			  FROM orders.orders o
			 WHERE o.id = p.order_id
			   AND o.seller_id   = $1
			   AND o.marketplace = $2
			   AND p.missing_since IS NOT NULL
			   AND p.marketplace_package_id = ANY($3)`,
			sellerID, string(mp), seen); err != nil {
			return 0, fmt.Errorf("kayıp adaylığı silinemedi: %w", err)
		}
	}

	// 2 · Turda GÖRÜLMEYEN açık paketler aday işaretleniyor.
	//
	// Paket numarası olmayan satır aday OLMUYOR: eşleştirilecek kimliği
	// yok, her turda "görülmedi" sayılır ve haksız yere iptal olurdu.
	//
	// ordered_at >= coveredSince: turun sormadığı tarihteki paket aday
	// olamaz. Bir kez olmadı ve canlı sipariş iptal edildi — Hepsiburada
	// açık listesi sessizce 24 saatle sınırlıyken 25 saatlik paket
	// "görülmedi" sayıldı.
	//
	// created_at DEĞİL ordered_at: pencere pazaryerinin takviminde
	// ölçülüyor, bizim kaydımızın tarihinde değil.
	//
	// coalesce($5, '{}'): seen NIL geçilirse pgx onu NULL yazıyor,
	// "x = ANY(NULL)" NULL dönüyor, "NOT NULL" da NULL — hiçbir satır
	// eşleşmiyor ve tespit SESSİZCE kapanıyor. Bugünkü çağıran hep boş
	// dilim veriyor (seenPackages make ile kuruyor), yani üretimde
	// oluşmuyor; ama sessizce kapanan bir güvenlik mekanizması kabul
	// edilemez. Boş dilim ile nil artık aynı şeyi yapıyor.
	if _, err := tx.Exec(ctx, `
		UPDATE orders.packages p
		   SET missing_since = $4, updated_at = now()
		  FROM orders.orders o
		 WHERE o.id = p.order_id
		   AND o.seller_id   = $1
		   AND o.marketplace = $2
		   AND p.local_status = ANY($3)
		   AND p.missing_since IS NULL
		   AND p.marketplace_package_id IS NOT NULL
		   AND p.marketplace_package_id <> ''
		   AND o.ordered_at >= $6
		   AND NOT (p.marketplace_package_id = ANY(coalesce($5::text[], '{}'::text[])))`,
		sellerID, string(mp), open, now.UTC(), seen,
		coveredSince.UTC()); err != nil {
		return 0, fmt.Errorf("kayıp adayı işaretlenemedi: %w", err)
	}

	// 3 · Bekleme süresi dolanlar iptale geçiyor.
	//
	// Sınır domain'den geliyor; depo yalnız taşıyor.
	//
	// ordered_at koşulu BURADA DA var: pencere daralmışsa önceki turda
	// konmuş bir adaylık, o tarihi artık sormayan bir turla iptale
	// çevrilmemeli. İki adımdan yalnız birini sınırlamak kapıyı açık
	// bırakırdı.
	cutoff := now.UTC().Add(-domain.MissingGracePeriod)
	tag, err := tx.Exec(ctx, `
		UPDATE orders.packages p
		   SET local_status  = $4,
		       missing_since = NULL,
		       updated_at    = now()
		  FROM orders.orders o
		 WHERE o.id = p.order_id
		   AND o.seller_id   = $1
		   AND o.marketplace = $2
		   AND p.local_status = ANY($3)
		   AND p.missing_since IS NOT NULL
		   AND p.missing_since <= $5
		   AND o.ordered_at >= $6`,
		sellerID, string(mp), open, string(domain.StatusCancelled), cutoff,
		coveredSince.UTC())
	if err != nil {
		return 0, fmt.Errorf("kayıp paket kapatılamadı: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("kayıp tespiti kaydedilemedi: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// openStatuses, açık sayılan lokal durumlar. Hangi durumun açık olduğuna
// domain karar veriyor; burada yalnız liste kuruluyor.
func openStatuses() []domain.LocalStatus {
	out := make([]domain.LocalStatus, 0, len(domain.AllStatuses))
	for _, s := range domain.AllStatuses {
		if s.CanBeMissing() {
			out = append(out, s)
		}
	}
	return out
}

// LineLessOrderNos, kalemi olmayan paketlerin sipariş numaralarını verir.
//
// Durum uçlarından doğan paketler kalemsiz oluyor; pazaryeri o uçta ürün
// göndermiyor. Bu sorgu "hangi siparişin ürünü hâlâ eksik" diye soruyor.
//
// EN YENİSİNDEN BAŞLIYOR: kullanıcı en çok son siparişlere bakıyor, eski
// teslim edilmişler bekleyebilir.
//
// Tamamlanan sipariş bir daha dönmüyor (kalemi olunca süzgeçten çıkıyor),
// yani iş kendiliğinden bitiyor. Satıcı kimliği zorunlu (ADR-0036).
func (r *OrderRepo) LineLessOrderNos(
	ctx context.Context, sellerID string, mp domain.Marketplace, limit int,
) ([]string, error) {
	if err := requireSeller(sellerID); err != nil {
		return nil, err
	}
	if limit <= 0 {
		return nil, nil
	}

	// İKİ EKSİK TÜRÜ: ürün kalemi ve sipariş tarihi. İkisi de durum
	// uçlarından doğan siparişte boş kalıyor ve ikisi de ayrıntı ucundan
	// geliyor; ayrı sorgu yazmanın anlamı yok.
	rows, err := r.pool.Query(ctx, `
		SELECT o.marketplace_order_no, max(o.ordered_at) AS son
		  FROM orders.packages p
		  JOIN orders.orders o ON o.id = p.order_id
		 WHERE o.seller_id   = $1
		   AND o.marketplace = $2
		   AND o.marketplace_order_no <> ''
		   AND (
		        NOT o.ordered_at_known
		     OR NOT EXISTS (
		          SELECT 1 FROM orders.order_lines l WHERE l.package_id = p.id)
		   )
		 GROUP BY o.marketplace_order_no
		 ORDER BY son DESC
		 LIMIT $3`, sellerID, string(mp), limit)
	if err != nil {
		return nil, fmt.Errorf("kalemsiz siparişler okunamadı: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var orderNo string
		var lastOrderedAt time.Time
		if err := rows.Scan(&orderNo, &lastOrderedAt); err != nil {
			return nil, err
		}
		out = append(out, orderNo)
	}
	return out, rows.Err()
}

// FillPackageLines, ayrıntı ucundan gelen kalemleri KALEMSİZ paketlere
// yazar.
//
// NİÇİN UPSERT DEĞİL: Upsert paketi pazaryeri paket numarasıyla eşliyor.
// Ayrıntı ucu paket numarası taşımıyor, bu yüzden Upsert eşleşme bulamayıp
// var olanın yanına ikinci bir paket ekliyordu. Burada eşleme SİPARİŞ
// NUMARASI üzerinden yapılıyor ve yalnız kalemsiz paketlere dokunuluyor.
//
// Siparişin birden çok kalemsiz paketi varsa kalemler İLKİNE yazılıyor:
// ayrıntı ucu hangi kalemin hangi pakete girdiğini söylemiyor ve
// uydurulmuyor. Pratikte bu durumda tek paket oluyor.
func (r *OrderRepo) FillPackageLines(
	ctx context.Context, sellerID string, mp domain.Marketplace,
	fills []application.LineFill,
) (int, error) {
	if err := requireSeller(sellerID); err != nil {
		return 0, err
	}
	if len(fills) == 0 {
		return 0, nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("işlem başlatılamadı: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	filled := 0
	for _, f := range fills {
		if f.MarketplaceOrderNo == "" {
			continue
		}

		// Siparişin kimliği ve varsa KALEMSİZ paketi aranıyor.
		//
		// Kalemi olan pakete dokunulmuyor: oradaki içerik ayrıntı ucuyla
		// ezilmemeli. Ama sipariş tarihi kalemlerden bağımsız olarak
		// düzeltilebiliyor; bu yüzden paket bulunamasa da sipariş
		// kimliği alınıyor ve tarih yazılıyor.
		var orderID string
		var pkgID *string
		err := tx.QueryRow(ctx, `
			SELECT o.id,
			       (SELECT p.id
			          FROM orders.packages p
			         WHERE p.order_id = o.id
			           AND NOT EXISTS (
			               SELECT 1 FROM orders.order_lines l
			                WHERE l.package_id = p.id)
			         ORDER BY p.id
			         LIMIT 1)
			  FROM orders.orders o
			 WHERE o.seller_id            = $1
			   AND o.marketplace          = $2
			   AND o.marketplace_order_no = $3
			 LIMIT 1`,
			sellerID, string(mp), f.MarketplaceOrderNo).Scan(&orderID, &pkgID)
		if err != nil {
			continue // sipariş bizim defterimizde yok
		}

		// SİPARİŞ TARİHİ: yalnız güvenilir olmayan tarih düzeltiliyor.
		// Çekme turundan gelen doğru tarih ezilmiyor.
		if !f.OrderedAt.IsZero() {
			if _, err := tx.Exec(ctx, `
				UPDATE orders.orders
				   SET ordered_at       = $2,
				       ordered_at_known = true,
				       updated_at       = now()
				 WHERE id = $1 AND NOT ordered_at_known`,
				orderID, f.OrderedAt.UTC()); err != nil {
				return 0, fmt.Errorf("sipariş tarihi yazılamadı: %w", err)
			}
		}

		if pkgID == nil || len(f.Lines) == 0 {
			filled++
			continue // kalemsiz paketi kalmamış; tarih yine de düzeldi
		}

		for _, l := range f.Lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO orders.order_lines
					(id, package_id, marketplace_line_id, product_name,
					 barcode, sku, quantity, unit_price, currency, image_url)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
				ON CONFLICT DO NOTHING`,
				uuid.NewString(), *pkgID, l.MarketplaceLineID(), l.ProductName(),
				l.Barcode(), l.SKU(), l.Quantity(), l.UnitPrice(),
				l.Currency(), l.ImageURL()); err != nil {
				return 0, fmt.Errorf("kalem yazılamadı: %w", err)
			}
		}

		// Müşteri bilgisi YALNIZ boşsa yazılıyor: durum ucundan doğan
		// sipariş müşterisiz kurulmuştu, ama çekme turundan gelen dolu
		// bilgi ezilmemeli.
		if f.Customer.FullName != "" {
			if _, err := tx.Exec(ctx, `
				UPDATE orders.orders
				   SET customer_full_name = COALESCE(NULLIF(customer_full_name, ''), $2),
				       customer_city      = COALESCE(NULLIF(customer_city, ''), $3),
				       customer_district  = COALESCE(NULLIF(customer_district, ''), $4),
				       customer_address   = COALESCE(NULLIF(customer_address, ''), $5),
				       updated_at         = now()
				 WHERE id = $1`,
				orderID, f.Customer.FullName, f.Customer.City,
				f.Customer.District, f.Customer.Address); err != nil {
				return 0, fmt.Errorf("müşteri bilgisi yazılamadı: %w", err)
			}
		}
		filled++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("kalemler kaydedilemedi: %w", err)
	}
	return filled, nil
}

// ApplyStatusReports, kalemsiz durum bildirimlerini var olan paketlere
// işler.
//
// NİÇİN AYRI YOL: Hepsiburada'nın /shipped, /delivered ve /undelivered
// uçları paketin tamamını değil yalnız "şu paket teslim edildi" bilgisini
// döndürüyor (canlıda ölçüldü: kalem, müşteri, adres yok). Bunları Upsert
// yolundan geçirmek kalem uydurmak demekti.
//
// GEÇİŞ KARARI DOMAIN'DE: mevcut durum okunuyor, domain.NextLocalStatus
// karar veriyor, sonuç yazılıyor. Depo "pazaryeri ne dedi" taşıyor, "ne
// olacak" demiyor. Kargodaki paket bu yüzden teslim olabiliyor ama teslim
// edilmiş paket kargoya geri dönemiyor.
//
// Eşleşmeyen bildirim HATA DEĞİL: o paket bizim defterimizde yok. Sessizce
// atlanıyor ve sayıya girmiyor.
//
// Tek işlem: ya hepsi yazılıyor ya hiçbiri. Yarım yazılan tur imlecin
// yanlış yerde kalmasına yol açardı.
func (r *OrderRepo) ApplyStatusReports(
	ctx context.Context, sellerID string, mp domain.Marketplace,
	reports []application.PackageStatusReport,
) (int, error) {
	if err := requireSeller(sellerID); err != nil {
		return 0, err
	}
	if len(reports) == 0 {
		return 0, nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("işlem başlatılamadı: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	changed := 0
	for _, rep := range reports {
		if rep.MarketplacePackageID == "" {
			continue
		}

		// SATIR ARAMA ORTAK KURALA BAĞLI. Çekilen paketle durum bildirimi
		// aynı soruyu soruyor: "bu bizde hangi satır". İki yerde iki ayrı
		// kural kümesi tutulduğunda biri düzeltilip öteki unutuldu ve
		// canlıda paket çoğaldı; kural artık tek yerde.
		//
		// Bildirim KALEM TAŞIMIYOR (durum uçları ürün göndermiyor), bu
		// yüzden kanıt olarak yalnız sipariş ve paket numarası veriliyor.
		cur, found, err := resolvePackage(ctx, tx, packageClaim{
			sellerID:    sellerID,
			marketplace: mp,
			orderNo:     rep.MarketplaceOrderNo,
			packageNo:   rep.MarketplacePackageID,
		})
		if err != nil {
			return 0, err
		}
		if !found {
			// Paket bizim defterimizde yok.
			if !rep.CreateIfMissing {
				continue
			}
			created, createErr := r.createFromReport(ctx, tx, sellerID, mp, rep)
			if createErr != nil {
				return 0, createErr
			}
			if created {
				changed++
			}
			continue
		}

		next := domain.NextLocalStatus(domain.LocalStatus(cur.localStatus),
			domain.MarketplaceView{
				Reported: rep.ChannelStatus,
				Target:   rep.Target,
				Coupled:  rep.Coupled,
				Known:    true,
			})

		// Hiçbir şey değişmiyorsa yazma: her 10 saniyede 107 satırı
		// boşuna güncellemenin anlamı yok.
		// Yer tutucu satır eşleştiyse paket numarası da yazılıyor; bundan
		// sonraki bildirimler birinci kuralda eşleşiyor.
		writePackageNo := cur.packageNo == ""

		// Hiçbir şey değişmiyorsa yazma: her 10 saniyede 107 satırı
		// boşuna güncellemenin anlamı yok.
		if !writePackageNo && next == domain.LocalStatus(cur.localStatus) &&
			cur.channelStatus == rep.ChannelStatus {
			continue
		}

		if _, err := tx.Exec(ctx, `
			UPDATE orders.packages
			   SET local_status   = $2,
			       channel_status = $3,
			       -- Kargo kodu YALNIZ dolu gelirse yazılıyor; bildirim
			       -- taşımıyorsa var olan silinmesin.
			       cargo_code     = COALESCE(NULLIF($4, ''), cargo_code),
			       -- İade cevap süresi de yalnız dolu gelirse yazılıyor.
			       -- Durum bildirimlerinin çoğu süre taşımıyor; taşımayan
			       -- bildirim var olan süreyi silmemeli.
			       claim_deadline = COALESCE($5, claim_deadline),
			       -- Paket numarası YALNIZ boşsa yazılıyor: dolu bir
			       -- numaranın üstüne yazmak başka bir paketi ezmek olur.
			       marketplace_package_id =
			           COALESCE(marketplace_package_id, NULLIF($6, '')),
			       updated_at     = now()
			 WHERE id = $1`,
			cur.id, string(next), rep.ChannelStatus, rep.CargoCode,
			nullIfZeroTime(rep.ClaimDeadline), rep.MarketplacePackageID); err != nil {
			return 0, fmt.Errorf("durum bildirimi yazılamadı: %w", err)
		}
		changed++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("durum bildirimleri kaydedilemedi: %w", err)
	}
	return changed, nil
}

// createFromReport, bildirimden KALEMSİZ paket kurar.
//
// Sipariş yoksa o da kuruluyor. Müşteri ve adres boş kalıyor: bildirim
// taşımıyor ve uydurulmuyor. Panelde satır paket numarasıyla görünüyor —
// kullanıcının istediği kural tam bu ("her sipariş paket numarası ya da
// kargo koduyla gösterilmeli").
//
// Dönen değer: yeni kayıt kuruldu mu. Sipariş numarası ya da paket
// numarası eksikse kurulmuyor; kimliksiz satır panelde ayırt edilemez.
func (r *OrderRepo) createFromReport(
	ctx context.Context, tx pgx.Tx, sellerID string,
	mp domain.Marketplace, rep application.PackageStatusReport,
) (bool, error) {
	if rep.MarketplaceOrderNo == "" || rep.MarketplacePackageID == "" {
		return false, nil
	}
	if !rep.Target.Valid() {
		return false, nil
	}

	// Sipariş varsa kimliği alınıyor, yoksa kuruluyor. ON CONFLICT aynı
	// tekillik kısıtını kullanıyor: eş zamanlı iki tur çift kayıt
	// doğurmuyor.
	var orderID string
	err := tx.QueryRow(ctx, `
		INSERT INTO orders.orders
			(id, seller_id, channel, marketplace, marketplace_order_no,
			 customer_full_name, customer_city, customer_district,
			 customer_address, ordered_at,
			 fulfillment_model, country_code, ordered_at_known)
		-- ordered_at YER TUTUCU: durum ucu sipariş tarihi taşımıyor.
		-- ordered_at_known false, yani "bu tarihe güvenme"; ayrıntı ucundan
		-- gerçek tarih gelince düzeltiliyor.
		VALUES ($1,$2,$3,$4,$5,'','','','',now(),'domestic','',false)
		ON CONFLICT (seller_id, marketplace, marketplace_order_no)
		    WHERE marketplace IS NOT NULL
		DO UPDATE SET updated_at = now()
		RETURNING id`,
		uuid.NewString(), sellerID, string(domain.ChannelMarketplace),
		string(mp), rep.MarketplaceOrderNo).Scan(&orderID)
	if err != nil {
		return false, fmt.Errorf("bildirimden sipariş kurulamadı: %w", err)
	}

	// Domain yapıcısı doğrulamayı yapıyor; depo kuralı kendi yazmıyor.
	pkg, err := domain.NewStatusOnlyPackage(
		domain.PackageID(uuid.NewString()), domain.OrderID(orderID),
		rep.Target, rep.MarketplacePackageID)
	if err != nil {
		return false, nil // geçersiz bildirim: turu düşürmüyor
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO orders.packages
			(id, order_id, marketplace_package_id, cargo_code, cargo_carrier,
			 tracking_no, local_status, channel_status)
		VALUES ($1,$2,$3,$4,'','',$5,$6)
		ON CONFLICT DO NOTHING`,
		string(pkg.ID()), orderID, rep.MarketplacePackageID, rep.CargoCode,
		string(rep.Target), rep.ChannelStatus); err != nil {
		return false, fmt.Errorf("bildirimden paket kurulamadı: %w", err)
	}
	return true, nil
}

func (r *OrderRepo) SaveCursor(ctx context.Context, sellerID string, mp domain.Marketplace, job string, c application.SyncCursor) error {
	if err := requireSeller(sellerID); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO orders.sync_cursors (seller_id, marketplace, job, last_synced, cursor_state)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (seller_id, marketplace, job) DO UPDATE SET
			last_synced  = EXCLUDED.last_synced,
			cursor_state = EXCLUDED.cursor_state,
			updated_at   = now()`,
		sellerID, string(mp), job, nullIfZero(c.LastSynced), c.State)
	if err != nil {
		return fmt.Errorf("imleç yazılamadı: %w", err)
	}
	return nil
}
