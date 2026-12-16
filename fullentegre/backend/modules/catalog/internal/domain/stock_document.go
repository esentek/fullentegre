// ROL:     DOMAIN
//          StockDocument aggregate. Birden çok hareketin ortak başlığı.
// KALIP:   -

package domain

import "strings"

// DocumentKind, fiş türü.
//
// Tür satırların YÖNÜNÜ ve ekranda hangi alanların sorulacağını belirliyor.
// İki checkbox ("giriş yap" / "çıkış yap") yerine tür seçimi var: ikisi
// birden işaretlenebilirse aynı fişte hem giren hem çıkan mal olur ve o fiş
// hiçbir şeyi anlatmaz. Sayım tek istisna ve onu da tür çözüyor.
type DocumentKind string

const (
	// DocumentGoodsReceipt, mal girişi. Tedarikçi, irsaliye numarası ve
	// satır başına alış fiyatı sorulur; bütün satırlar giriş.
	DocumentGoodsReceipt DocumentKind = "goods_receipt"
	// DocumentIssue, çıkış. Satır başına sebep sorulur; bütün satırlar çıkış.
	DocumentIssue DocumentKind = "issue"
	// DocumentScrap, fire. Satır başına sebep sorulur; bütün satırlar çıkış.
	DocumentScrap DocumentKind = "scrap"
	// DocumentCount, sayım. Aynı fişte İKİ YÖN taşıyor: sayımdan sonra bazı
	// kalem fazla, bazısı eksik çıkıyor.
	DocumentCount DocumentKind = "count"
)

// AllDocumentKinds, ekranda gösterilme sırası.
var AllDocumentKinds = []DocumentKind{
	DocumentGoodsReceipt, DocumentIssue, DocumentScrap, DocumentCount,
}

// Valid, fiş türünün tanımlı olup olmadığını söyler.
func (k DocumentKind) Valid() bool {
	switch k {
	case DocumentGoodsReceipt, DocumentIssue, DocumentScrap, DocumentCount:
		return true
	default:
		return false
	}
}

// Turkish, fiş türünün kullanıcıya gösterilen adı. Hata mesajları da bunu
// kullanıyor.
func (k DocumentKind) Turkish() string {
	switch k {
	case DocumentGoodsReceipt:
		return "mal girişi"
	case DocumentIssue:
		return "çıkış"
	case DocumentScrap:
		return "fire"
	case DocumentCount:
		return "sayım"
	default:
		return string(k)
	}
}

// WantsSupplier, bu türde tedarikçi sorulup sorulmadığını söyler.
func (k DocumentKind) WantsSupplier() bool { return k == DocumentGoodsReceipt }

// WantsPrice, bu türde alış fiyatı sorulup sorulmadığını söyler.
func (k DocumentKind) WantsPrice() bool { return k == DocumentGoodsReceipt }

// MovementKind, bu fiş türünün doğurduğu hareket türü.
func (k DocumentKind) MovementKind() MovementKind {
	switch k {
	case DocumentGoodsReceipt:
		return KindGoodsReceipt
	case DocumentIssue:
		return KindIssue
	case DocumentScrap:
		return KindScrap
	default:
		return KindCountAdjustment
	}
}

// StockDocument, bir fiş.
//
// Neden ayrı bir kayıt ve neden başlık her satırda tekrarlanmıyor: "bu fişi
// toptan kapat" ve "irsaliye numarasıyla ara" başlığın TEK KAYIT olmasını
// gerektiriyor. Tekrarlayan başlıkta aynı fişin iki satırı farklı tedarikçi
// söyleyebilir ve hangisinin doğru olduğunu söyleyen bir şey olmaz.
//
// Tek teslimatta on kalem geliyor ve eski sistemde on kalem tek tek bulunup
// on kere giriliyordu. Fiş bunu tek kaydetmeye indiriyor.
type StockDocument struct {
	ID       string
	SellerID string

	Kind DocumentKind
	// Fişin tarihi. Mal fiziken geldiği gün ile kaydın girildiği gün aynı
	// olmak zorunda değil.
	Date string

	// Yalnız mal girişinde dolu. İş ortakları context'inin kaydına işaret
	// ediyor; Katalog kendi tedarikçi tablosunu açmıyor (ADR-0016).
	SupplierID string
	WaybillNo  string
	CountedBy  string
	// EntrySource, fişin NEREDEN girildiği: "single" tek kalemlik stok
	// girişi, "bulk" toplu sevkiyat ekranı.
	//
	// Satır sayısından çıkarılamıyor: toplu ekrandan tek kalem de
	// girilebiliyor. Kaynağı bilen tek yer isteği atan ekran.
	EntrySource string

	// Bu fiş hangi fişi kapatıyor.
	ReversesDocumentID string

	Lines []DocumentLine
}

// DocumentLine, fişin bir satırı.
//
// SupplierID satırda da var: üstteki ortak tedarikçi satırları dolduruyor
// ama satır kendi değerini taşıyabiliyor. İki tedarikçinin malı aynı gün
// geldiyse iki fiş açmak gerekmiyor. İki alan iki ayrı soruya cevap veriyor:
// "bu teslimat kimden" ve "bu satır kimden".
type DocumentLine struct {
	ItemID string
	// İŞARETSİZ miktar: kullanıcı ekrana eksi sayı yazmıyor. İşaret fiş
	// türünden geliyor. Sayım fişinde istisna: fark eksi de olabiliyor.
	Quantity   Quantity
	UnitPrice  *Money
	SupplierID string
	Reason     MovementReason
	ReasonNote string
	Note       string

	// ── Ambalaj çarpanı ──
	//
	// Satın alma ambalajla yapılıyor (1 top A4, 1 çuval granül), stok ise
	// harcama biriminde tutuluyor. Üçü doluysa Quantity bu çarpımdan
	// hesaplanmış olmak zorunda; hesabı application katmanı yapıyor,
	// domain yalnız tutarlılığı sınıyor (StockMovement.validatePack).
	//
	// Yalnız mal girişi fişinde dolu olabiliyor.
	PackName     string
	PackQuantity Quantity
	PackSize     Quantity

	// ── Hareketin DONDURDUĞU alanlar ──
	//
	// Satırdan harekete taşınıyor ve orada kalıyor. Kalem sonradan değişse
	// bile bu değerler değişmiyor (StockMovement'taki aynı adlı alanlar).
	//
	// Toplu fiş ekranı bunları sormuyor ve boş bırakıyor; tek kalemlik stok
	// girişi ekranı dolduruyor. Boş geçilebilir olmaları bu yüzden.
	SupplierBrand   string
	SupplierBarcode string
	PurchaseURL     string
	Description     string
	VATRate         *Quantity

	// ProductionCost, ÜRETİM satırının birim maliyeti.
	//
	// Yalnız üretim girişinde dolu ve kalemdeki varsayılanı eziyor: fiyat
	// ürettiren kişiye göre değişiyor. Harekete değil ÜRETİM KAYDINA
	// yazılıyor — satın alma fiyatı (UnitPrice) ile karışmasın diye.
	ProductionCost *Money

	// Produced true ise bu satır bir ÜRETİM satırı: kalemin reçetesi var ve
	// giriş mal alımından değil üretimden geliyor.
	//
	// Bu satırın hareketlerini fiş DEĞİL üretim kaydı doğuruyor — üretilen
	// kalemin girişi ve bileşenlerin çıkışı birlikte. O yüzden Movements
	// bu satırı atlıyor; atlamazsa giriş iki kere yazılır.
	//
	// Değeri application katmanı koyuyor: kalemin bileşen satırı olup
	// olmadığını depo biliyor, domain bilmiyor.
	Produced bool

	// MovementKind, satırı doğuran hareketin türü. YALNIZ OKUMADA dolu.
	//
	// Fiş kurulurken boş: yön ve tür fiş türünden geliyor. Kaydedilmiş fiş
	// okunurken doluyor, çünkü aynı fişte iki tür satır bulunabiliyor —
	// mal girişi satırı ile o satırın doğurduğu üretim tüketimi. İkisi
	// ekranda ayırt edilebilmek zorunda.
	MovementKind MovementKind
}

// NewStockDocumentRequest, fiş kurmak için verilen alanlar.
type NewStockDocumentRequest struct {
	ID         string
	SellerID   string
	Kind       string
	Date       string
	SupplierID string
	WaybillNo  string
	CountedBy  string
	// EntrySource, fişin NEREDEN girildiği: "single" tek kalemlik stok
	// girişi, "bulk" toplu sevkiyat ekranı.
	//
	// Satır sayısından çıkarılamıyor: toplu ekrandan tek kalem de
	// girilebiliyor. Kaynağı bilen tek yer isteği atan ekran.
	EntrySource string
	Lines       []DocumentLine
}

// NewStockDocument, bir fiş kurar ve türün gerektirdiği alanları sınar.
//
// Ortak tedarikçi satırlara BURADA yerleşiyor: satırın kendi tedarikçisi
// yoksa üstteki yazılıyor, varsa dokunulmuyor.
func NewStockDocument(r NewStockDocumentRequest) (*StockDocument, error) {
	if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	kind := DocumentKind(strings.TrimSpace(r.Kind))
	if !kind.Valid() {
		return nil, ErrDocumentKindInvalid(r.Kind)
	}
	// Tarih BURADA doğrulanıyor, veritabanında değil. Boş ya da bozuk
	// tarih doğrudan SQL'e gidince "invalid input syntax for type date"
	// ile 500 dönüyor ve ekranda "beklenmeyen bir hata" olarak çıkıyordu.
	// Eksik alan beklenmeyen bir hata değil.
	if err := ValidateDocumentDate(strings.TrimSpace(r.Date)); err != nil {
		return nil, err
	}
	if len(r.Lines) == 0 {
		return nil, ErrDocumentEmpty()
	}

	supplier := strings.TrimSpace(r.SupplierID)
	if !kind.WantsSupplier() && supplier != "" {
		return nil, ErrSupplierNotAllowed(kind.Turkish())
	}

	lines := make([]DocumentLine, 0, len(r.Lines))
	for _, l := range r.Lines {
		if strings.TrimSpace(l.ItemID) == "" {
			return nil, ErrItemNotFound()
		}
		if l.Quantity.IsZero() {
			return nil, ErrMovementZero()
		}
		// Sayım dışındaki türlerde kullanıcı eksi yazmıyor; işaret türden
		// geliyor. Eksi gelirse mutlak değere çekiliyor.
		if kind != DocumentCount && l.Quantity.IsNegative() {
			l.Quantity = l.Quantity.Negate()
		}
		if err := ValidateReason(kind, l.Reason, l.ReasonNote); err != nil {
			return nil, err
		}
		if !kind.WantsPrice() {
			l.UnitPrice = nil
		}

		// Ambalaj yalnız MAL GİRİŞİ fişinde. Çıkışta, firede ve sayımda
		// harcanan ya da sayılan şey ambalaj değil: yarım top kullanınca
		// "0,5 top" değil 50 yaprak çıkıyor.
		//
		// Sessizce temizlenmiyor, REDDEDİLİYOR: kullanıcı ambalaj yazdıysa
		// yanlış fiş türünü seçmiş demektir ve bunu bilmesi gerekiyor.
		if kind != DocumentGoodsReceipt &&
			(strings.TrimSpace(l.PackName) != "" ||
				!l.PackQuantity.IsZero() || !l.PackSize.IsZero()) {
			return nil, ErrPackOnlyGoodsReceipt()
		}

		// Ortak tedarikçi satırı dolduruyor; satırın kendi değeri korunuyor.
		if strings.TrimSpace(l.SupplierID) == "" {
			l.SupplierID = supplier
		}
		lines = append(lines, l)
	}

	// Tedarikçi yalnız SATIN ALINAN satır varsa zorunlu.
	//
	// Bütün satırları üretim olan fişin tedarikçisi yok: kimseden mal
	// alınmamış, dükkânda üretilmiş. Koşulsuz zorunlu tutulsa kullanıcı
	// uydurma bir tedarikçi seçmek zorunda kalır ve o kayıt yalan olur.
	if kind.WantsSupplier() && supplier == "" {
		for _, l := range lines {
			if !l.Produced {
				return nil, ErrSupplierRequired()
			}
		}
	}

	return &StockDocument{
		ID:          r.ID,
		SellerID:    r.SellerID,
		Kind:        kind,
		Date:        r.Date,
		SupplierID:  supplier,
		WaybillNo:   strings.TrimSpace(r.WaybillNo),
		CountedBy:   strings.TrimSpace(r.CountedBy),
		EntrySource: entrySourceOrDefault(r.EntrySource),
		Lines:       lines,
	}, nil
}

// Movements, fişin doğurduğu hareketleri üretir.
//
// İşaret BURADA konuyor: giriş artı, çıkış ve fire eksi, sayım farkı
// satırın kendi işaretiyle. Böylece bakiye tek bir toplamdan okunuyor.
//
// Üretim satırları atlanıyor: onların hareketlerini üretim kaydı yazıyor
// ve o hareketler de bu fişe bağlanıyor.
func (d *StockDocument) Movements() []StockMovement {
	kind := d.Kind.MovementKind()
	out := make([]StockMovement, 0, len(d.Lines))
	for _, l := range d.Lines {
		// Üretim satırının hareketlerini üretim kaydı doğuruyor.
		if l.Produced {
			continue
		}
		// TERS FİŞTE yön kuralı YENİDEN UYGULANMIYOR.
		//
		// Ters fişin satırları Reverse içinde çevrilmiş hâlde geliyor ve o
		// hâl nihai. Kural yeniden uygulansa çıkış fişinin tersi tekrar
		// çıkışa dönerdi: -15 ters çevrilip +15 oluyor, sonra "çıkış fişi
		// eksi taşır" kuralı onu yine -15 yapıyordu ve ters fiş hiçbir şeyi
		// geri almıyordu.
		qty := l.Quantity
		if d.ReversesDocumentID == "" &&
			d.Kind.MovementKind().Direction() == DirectionOut &&
			!qty.IsNegative() {
			qty = qty.Negate()
		}
		out = append(out, StockMovement{
			SellerID:   d.SellerID,
			DocumentID: d.ID,
			ItemID:     l.ItemID,
			Kind:       kind,
			Quantity:   qty,
			UnitPrice:  l.UnitPrice,
			SupplierID: l.SupplierID,
			Reason:     l.Reason,
			ReasonNote: l.ReasonNote,

			// Dondurulan alanlar satırdan harekete taşınıyor.
			SupplierBrand:   l.SupplierBrand,
			SupplierBarcode: l.SupplierBarcode,
			PurchaseURL:     l.PurchaseURL,
			Description:     l.Description,
			VATRate:         l.VATRate,

			// Ambalaj bilgisi satırdan harekete taşınıyor. Ters fişin
			// satırlarında boş: geri alınan şey ambalaj değil miktar.
			PackName:     l.PackName,
			PackQuantity: l.PackQuantity,
			PackSize:     l.PackSize,
		})
	}
	return out
}

// Reverse, fişi kapatan ters fişi üretir.
//
// Yanlış girilmiş fiş satır satır düzeltilmiyor; satırlarının tersini
// taşıyan tek bir fişle kapanıyor. Eski fiş yerinde duruyor ve iki fişin
// toplamı sıfır çıkıyor — bakiye kendiliğinden düzeliyor.
func (d *StockDocument) Reverse(newID string) (*StockDocument, error) {
	if d.ReversesDocumentID != "" {
		return nil, ErrAlreadyReversed("fiş")
	}
	if strings.TrimSpace(newID) == "" {
		return nil, ErrOwnerRequired()
	}
	reversal := *d
	reversal.ID = newID
	reversal.ReversesDocumentID = d.ID
	reversal.Lines = make([]DocumentLine, len(d.Lines))
	for i, l := range d.Lines {
		l.Quantity = l.Quantity.Negate()

		// AMBALAJ TAŞINMIYOR. Ters fişin satırı eksi miktar taşıyor ve
		// "eksi 1 top" diye bir şey yok; geri alınan şey miktar, alışın
		// ambalajı değil. Taşınsaydı çarpım kuralı da bozulurdu:
		// -100 != 1 × 100.
		//
		// Ambalaj bilgisi kapatılan fişin kendi satırında duruyor ve
		// orada kalıyor; "bu 100 adet kaç toptu" sorusu hâlâ cevaplı.
		l.PackName = ""
		l.PackQuantity = 0
		l.PackSize = 0

		reversal.Lines[i] = l
	}
	return &reversal, nil
}

// OwnedBy, fişin verilen satıcıya ait olup olmadığını söyler (ADR-0036).
func (d *StockDocument) OwnedBy(sellerID string) bool {
	return sellerID != "" && d.SellerID == sellerID
}

// entrySourceOrDefault, boş kaynağı TEK KALEMLİK girişe çevirir.
//
// Varsayılan "single": kaynağını söylemeyen çağrı toplu sevkiyat
// ekranından gelmiyor demektir ve sevkiyat listesini kirletmemeli.
func entrySourceOrDefault(k string) string {
	if strings.TrimSpace(k) == "bulk" {
		return "bulk"
	}
	return "single"
}
