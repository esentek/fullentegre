// ROL:     DOMAIN
//          StockMovement value object. Eldeki miktarı değiştiren tek olay.
// KALIP:   Value Object (DDD)

package domain

import "strings"

// StockMovement, bir hareket.
//
// Quantity İŞARETLİ: giriş artı, çıkış ve fire eksi, sayım farkı iki yönde
// de olabiliyor. Ekran mutlak değeri ve yön işaretini gösteriyor; kullanıcı
// eksi sayı görmüyor.
//
// Her hareket EN AZ bir sahip taşıyor: bir fişin ya da bir üretim kaydının
// satırı. Sahipsiz hareket defterde izlenemez.
//
// İKİSİ BİRDEN olabiliyor: reçetesi olan kaleme mal girişi yapılınca doğan
// hareketler hem fişe hem üretim kaydına bağlı. Fişe bağlı olmaları ters
// fişin hepsini bir kerede geri almasını, üretim kaydına bağlı olmaları
// hangi reçeteyle tükendiklerini saklamayı sağlıyor.
type StockMovement struct {
	ID       string
	SellerID string

	DocumentID         string
	ProductionRecordID string

	ItemID    string
	Kind      MovementKind
	Quantity  Quantity
	UnitPrice *Money

	SupplierID string
	Reason     MovementReason
	ReasonNote string

	// ── Ambalaj çarpanı ──
	//
	// Kalemin birimi HARCARKEN ölçülen birim (ADR-0041 §4), satın alma ise
	// ambalajla yapılıyor: 1 top A4, 1 çuval granül, 1 koli su. Bu üç alan
	// o alışın hangi ambalajla yapıldığını söylüyor.
	//
	// Quantity DEĞİŞMİYOR ve tek doğru olmaya devam ediyor: stok biriminde
	// ve bakiye onun toplamı. Bu alanlar o sayının nasıl bulunduğunu
	// anlatıyor, yerine geçmiyor.
	//
	// Üçü birlikte dolu ya da üçü birden boş. Yalnız mal girişinde dolu
	// olabiliyor.
	PackName     string
	PackQuantity Quantity
	PackSize     Quantity

	// ── Hareketin DONDURDUĞU alanlar ──
	//
	// Girişte elle girilen bilgi hareketin kendi üstünde kalıyor. Kalem
	// sonradan değişse bile bu alanlar değişmiyor.
	//
	// NEDEN: marka, satın alma linki ve KDV oranı bugüne kadar yalnız
	// kalemin üstünde duruyordu. Bir kalemin on girişi varsa onunun
	// "detayı" kalemin o anki değerlerini gösteriyordu — yani on hareketin
	// onunda aynı şeyi. Hangi girişin hangi markadan, hangi fiyata, hangi
	// KDV oranıyla geldiği okunamıyordu.
	//
	// Tedarikçi (SupplierID) ve birim fiyat (UnitPrice) zaten yukarıda;
	// bu alanlar takımın geri kalanı.
	//
	// Hepsi BOŞ GEÇİLEBİLİR. Göç öncesi yazılmış hareketlerde boş: kalemin
	// bugünkü değeri eski satıra kopyalanmıyor, çünkü kopyalamak olmayan
	// bir geçmiş uydurmak olurdu.
	SupplierBrand   string
	SupplierBarcode string
	PurchaseURL     string
	Description     string
	VATRate         *Quantity // yüzde; boş olabilir

	// CreatedAt, kaydın deftere yazıldığı an (RFC 3339).
	//
	// YALNIZ OKUMADA dolu: değeri veritabanı koyuyor. Sevkiyat tarihiyle
	// karıştırılmamalı — o fişin günü, bu kaydın anı.
	CreatedAt string

	// Bu hareket hangi hareketi kapatıyor.
	ReversesMovementID string

	// CorrectsMovementID, bu hareketin hangi hareketin DÜZELTMESİ olduğu.
	//
	// Düzeltme üç satır yazıyor:
	//
	//	A  Mal Girişi  +100                           <- kapandı
	//	B  Mal Girişi  -100   ReversesMovementID=A
	//	C  Mal Girişi  + 10   CorrectsMovementID=A    <- yaşayan satır
	//
	// NEDEN ReversesMovementID yeniden kullanılmadı: o alan "bu satır şu
	// satırın tersidir" demek. C bir ters hareket değil, yeni bir gerçek
	// hareket. Alanı C'ye yazmak A'yı ikinci kez kapatılmış saymak olur ve
	// "kapanmış hareketleri gizle" süzgeci C'yi de gizlerdi — kullanıcı
	// düzeltmenin sonucunu hiç görmezdi.
	//
	// Bir satır ya ters ya düzeltme olabiliyor; ikisi birden olamıyor.
	CorrectsMovementID string
}

// Validate, hareketin yazılabilir olup olmadığını sınar.
//
// Eldeki miktarın yetip yetmediği BURADA SORULMUYOR ve bilerek sorulmuyor:
// elle girilen çıkış, fire ve üretim kaydı eldeki yetmese de kaydediliyor
// (spec: Elle girilen çıkış eldeki miktar yetmese de kaydedilir). Fiilen
// yapılmış iş kaydedilemezse kullanıcı uydurma bir giriş fişi açar ve o
// uydurma fiş defteri kalıcı olarak bozar; eksi bakiye ise girilmemiş bir
// girişin görünür işareti.
func (m *StockMovement) Validate() error {
	if strings.TrimSpace(m.SellerID) == "" {
		return ErrOwnerRequired()
	}
	if strings.TrimSpace(m.ItemID) == "" {
		return ErrItemNotFound()
	}
	if !m.Kind.Valid() {
		return ErrMovementKindInvalid(string(m.Kind))
	}
	if m.Quantity.IsZero() {
		return ErrMovementZero()
	}

	// EN AZ bir sahip: sahipsiz hareket defterde izlenemez.
	//
	// İkisi birden olabiliyor ve bu bilerek böyle: reçetesi olan kaleme mal
	// girişi yapılınca doğan hareketler hem fişe hem üretim kaydına bağlı.
	hasDocument := strings.TrimSpace(m.DocumentID) != ""
	hasProduction := strings.TrimSpace(m.ProductionRecordID) != ""
	if !hasDocument && !hasProduction {
		return ErrMovementOwnerRequired()
	}

	// Türün zorunlu kıldığı yön varsa işaret ona uymak zorunda.
	switch m.Kind.Direction() {
	case DirectionIn:
		if m.Quantity.IsNegative() {
			return ErrMovementKindInvalid(string(m.Kind))
		}
	case DirectionOut:
		if !m.Quantity.IsNegative() {
			return ErrMovementKindInvalid(string(m.Kind))
		}
	}

	// Bir satır ya TERS ya DÜZELTME olabiliyor, ikisi birden olamıyor.
	// Veritabanı kısıtı bunu da tutuyor; burada da tutuluyor ki hata
	// kullanıcıya veritabanı diliyle değil kendi diliyle dönsün.
	if m.ReversesMovementID != "" && m.CorrectsMovementID != "" {
		return ErrMovementSingleRole()
	}

	return m.validatePack()
}

// validatePack, ambalaj alanlarının tutarlılığını sınar.
//
// Üç kural var ve üçü de burada, veritabanında değil olmak zorunda:
//
//  1. Hepsi ya da hiçbiri. Veritabanı kısıtı bunu da tutuyor; burada da
//     tutuluyor ki hata mesajı kullanıcıya neyin eksik olduğunu söylesin.
//  2. Miktar çarpıma eşit. Veritabanında OLAMAZ: çarpım MulBy ile yapılıyor
//     ve yarıyı yukarı yuvarlıyor, SQL'deki numeric çarpımı başka türlü
//     yuvarlayabilir ve aynı kayıt iki kurala birden uymaz.
//  3. Yalnız GİREN hareket (mal girişi ve açılış). Çıkışta harcanan şey
//     ambalaj değil: yarım top kullanıldığında "0,5 top" değil 50 yaprak
//     çıkıyor.
func (m *StockMovement) validatePack() error {
	hasName := strings.TrimSpace(m.PackName) != ""
	if !hasName && m.PackQuantity.IsZero() && m.PackSize.IsZero() {
		return nil
	}
	if !hasName || m.PackQuantity.IsZero() || m.PackSize.IsZero() {
		return ErrPackIncomplete()
	}
	if m.Kind != KindGoodsReceipt && m.Kind != KindOpening {
		return ErrPackOnlyGoodsReceipt()
	}
	expected := m.PackQuantity.MulBy(m.PackSize)
	if expected != m.Quantity {
		return ErrPackProductMismatch(expected.String(), m.Quantity.String())
	}
	return nil
}

// Reverse, hareketi kapatan ters hareketi üretir.
//
// Kaydedilmiş hareket düzenlenmiyor ve silinmiyor. Ters hareket yeni bir
// satır; iki satırın toplamı sıfır çıkıyor ve bakiye eski hâline dönüyor —
// ayrıca bir düzeltme kodu gerekmiyor.
func (m *StockMovement) Reverse(newID string) (*StockMovement, error) {
	if m.ReversesMovementID != "" {
		return nil, ErrAlreadyReversed("hareket")
	}
	if strings.TrimSpace(newID) == "" {
		return nil, ErrOwnerRequired()
	}
	reversal := *m
	reversal.ID = newID
	reversal.Kind = KindReversal
	reversal.Quantity = m.Quantity.Negate()
	reversal.ReversesMovementID = m.ID
	// Kapatılan hareketin KENDİSİ bir düzeltme satırı olabiliyor. Düzeltme
	// bağı kopyalanırsa ters satır hem ters hem düzeltme olur; bir satır
	// yalnız bir rol taşıyabiliyor.
	reversal.CorrectsMovementID = ""
	// Ambalaj yalnız giren harekette durabiliyor (validatePack). Ters
	// hareketin türü reversal, o yüzden ambalaj bilgisi taşınmıyor; miktar
	// yine tek doğru olarak kalıyor.
	reversal.PackName = ""
	reversal.PackQuantity = Quantity(0)
	reversal.PackSize = Quantity(0)
	return &reversal, nil
}

// CorrectionRequest, bir hareketin düzeltilmiş hâlinde değişebilen alanlar.
//
// Kalem, fiş, satıcı ve tür DEĞİŞMİYOR: düzeltme "bu satırı yanlış girdim"
// demek, "başka bir kalemin hareketiydi" demek değil. Kalem yanlışsa hareket
// geri alınıp doğru kaleme yeni hareket yazılıyor.
type CorrectionRequest struct {
	Quantity  Quantity
	UnitPrice *Money

	SupplierID string
	Reason     MovementReason
	ReasonNote string

	SupplierBrand   string
	SupplierBarcode string
	PurchaseURL     string
	Description     string
	VATRate         *Quantity

	PackName     string
	PackQuantity Quantity
	PackSize     Quantity
}

// Correct, yanlış girilmiş hareketi düzeltir: tersini ve yeni doğrusunu
// BİRLİKTE üretir.
//
// Üç satır doğuyor ve üçü de defterde duruyor. Eski satır silinmiyor; eldeki
// miktar yalnız düzeltilmiş değer kadar etkileniyor.
//
// NEDEN TEK ÇAĞRI: ters hareket ve yeni hareket ayrı ayrı yazılırsa arada
// program kapanabiliyor ve defterde yalnız ters hareket kalıyor — miktar
// sıfırlanmış, doğrusu hiç yazılmamış olur. Kullanıcı neyi kaybettiğini de
// bilmiyor, çünkü ekran kapanmıştır.
func (m *StockMovement) Correct(reverseID, newID string, r CorrectionRequest) (*StockMovement, *StockMovement, error) {
	if strings.TrimSpace(newID) == "" {
		return nil, nil, ErrOwnerRequired()
	}

	reversal, err := m.Reverse(reverseID)
	if err != nil {
		return nil, nil, err
	}

	updated := *m
	updated.ID = newID
	updated.Quantity = r.Quantity
	updated.UnitPrice = r.UnitPrice
	updated.SupplierID = strings.TrimSpace(r.SupplierID)
	updated.Reason = r.Reason
	updated.ReasonNote = strings.TrimSpace(r.ReasonNote)
	updated.SupplierBrand = strings.TrimSpace(r.SupplierBrand)
	updated.SupplierBarcode = strings.TrimSpace(r.SupplierBarcode)
	updated.PurchaseURL = strings.TrimSpace(r.PurchaseURL)
	updated.Description = strings.TrimSpace(r.Description)
	updated.VATRate = r.VATRate
	updated.PackName = strings.TrimSpace(r.PackName)
	updated.PackQuantity = r.PackQuantity
	updated.PackSize = r.PackSize
	updated.ReversesMovementID = ""
	updated.CorrectsMovementID = m.ID

	if err := updated.Validate(); err != nil {
		return nil, nil, err
	}
	return reversal, &updated, nil
}

// OnHand, bir kalemin hareketlerini toplayarak eldeki miktarı verir.
//
// Bakiyenin TEK kaynağı bu. Kalemin üstünde saklanan bir sayı yok: olsaydı
// sayı ile defter ayrışır ve hangisinin doğru olduğunu söyleyen bir şey
// kalmazdı (ADR-0041).
func OnHand(movements []StockMovement) Quantity {
	var total Quantity
	for _, m := range movements {
		total = total.Add(m.Quantity)
	}
	return total
}

// IsNegativeBalance, eldeki miktarın sıfırın altında olup olmadığını söyler.
//
// Eksi bakiye bir hata değil, bir BİLGİ: "şu kadarlık bir giriş fişi
// girilmemiş". Görünür olduğu sürece işe yarıyor, o yüzden kalem listesinde
// işaretleniyor ve süzülebiliyor.
func IsNegativeBalance(onHand Quantity) bool { return onHand.IsNegative() }
