// ROL:     DOMAIN
//          ProductionRecord aggregate. Reçetenin tek seferde işletildiği
//          olay ve o günkü reçetenin dondurulmuş kopyası (ADR-0041 §8).
// KALIP:   Memento (GoF, davranışsal) — kayıt kendi anlık görüntüsünü taşır

package domain

import (
	"math/big"
	"strings"
)

// FrozenComponent, dondurulmuş reçete kopyasının bir satırı.
//
// Kayıt reçeteye BAĞLI KALMIYOR: hangi bileşenden ne kadar tüketildiği
// kaydın kendisinde yazılı. Reçete sonradan düzeltilince geçmiş üretim
// kayıtları değişmiyor; reçete miktarları başta tahmin olarak girilip
// veriyle düzeltilebiliyor (420 kg / 18.000 adet = 0,0233) ve bu düzeltme
// geçmişi bozmuyor.
//
// UnitName kopyalanıyor, birim kimliği değil: birim kaydı sonradan yeniden
// adlandırılsa bile kaydın anlattığı şey değişmesin.
type FrozenComponent struct {
	ComponentItemID string
	// Reçetedeki birim miktar (üst kalemin bir birimi için).
	UnitQuantity Quantity
	// UnitQuantity × ProducedQuantity. Hesaplanabilir olduğu hâlde
	// saklanıyor: yuvarlama kararı kayıt anında verilmiş olmak zorunda,
	// sonradan yeniden hesaplanınca başka bir sayı çıkabilir.
	TotalQuantity Quantity
	UnitName      string

	// FromGroupID, satır bir KATEGORİYİ gösteriyorsa o kategorinin
	// kimliği. Kategori satırı FIFO ile birkaç kaleme bölünebiliyor ve o
	// zaman bu alan hepsinde aynı oluyor: kaydın hangi reçete satırından
	// doğduğu böyle okunuyor.
	//
	// Bölünen satırda UnitQuantity REÇETEDEKİ sayı (0,25) kalıyor;
	// TotalQuantity ise o kalemden FİİLEN alınan miktar. İkisi
	// birbirinden hesaplanamıyor ve bu doğru: "bir poşet için 0,25 A4"
	// kategorinin kuralı, "bu üretimde Lutex'ten 15 gitti" o günün
	// gerçeği.
	FromGroupID string

	// Basis ve BasisKey, o gün hangi ÖLÇÜYLE hesaplandığı.
	//
	// Kayda donduruluyor: reçete sonradan başka bir ölçüye çevrilse bile
	// bu kayıt o gün "0,25"in neyin çeyreği olduğunu söylemeye devam
	// ediyor. Bugünkü reçeteden okunsa kayıt yalan söylerdi.
	Basis    ComponentBasis
	BasisKey string

	// BasisQuantity, tüketimin ÖLÇÜ CİNSİNDEN miktarı: UnitQuantity ×
	// üretilen. TotalQuantity ile aynı şey DEĞİL — o, aynı tüketimin
	// kalemin kendi birimindeki karşılığı. Çevrimli ölçüde ikisi farklı
	// sayı ve ikisi de doğru.
	BasisQuantity Quantity
}

// GroupStockItem, bir kategorinin altındaki kalemin FIFO sırasındaki yeri.
//
// Sıra uygulamadan geliyor: domain veritabanı bilmiyor. Sıralama ölçütü ilk
// GİRİŞ tarihi — ilk alınan marka önce tükeniyor.
//
// İKİ AYRI MİKTAR taşıyor ve ikisi AYRI BİRİMDE:
//
//	OnHand     kalemin kendi defterindeki miktar — 15 TOP
//	PoolAmount kalemin ana kalem cinsinden karşılığı — 3750 YAPRAK
//
// Reçetede kategori seçildiğinde miktar ANA KALEM biriminde yazılıyor
// ("0,25 yaprak"), tüketim ise kalemin kendi defterinden düşüyor. İkisi
// arasındaki çevrim bu iki sayının oranı: 25 yaprak, 3750/15 orandan
// 0,1 top ediyor. Oran kalemden kaleme değişiyor — bir markanın topunda
// 250, ötekinde 150 yaprak var.
type GroupStockItem struct {
	ItemID string
	// OnHand, kalemin kendi birimindeki bakiyesi.
	OnHand Quantity
	// PoolAmount, kalemin "Ana Kalem Cinsinden Toplam" formülünün sonucu.
	// SIFIR ya da eksi ise kalem havuza katkı vermiyor ve tüketime
	// girmiyor: formülü kurulmamış ya da stoğu bitmiş.
	PoolAmount Quantity
	UnitName   string

	// Attributes, kalemin SAYISAL özellikleri (ad -> değer).
	//
	// Reçete satırı ölçü olarak bir özelliği seçmiş olabiliyor
	// ("A4 Kağıdı Adedi"); o zaman bir kalem biriminde kaç ölçü
	// olduğunu bu değer söylüyor.
	Attributes map[string]Quantity
}

// basisConversion, satırın ölçüsünü KALEMİN KENDİ birimine çeviren oranı verir.
//
// Dönen iki sayı bir kesir: ölçü cinsinden miktar × multiplier ÷ divisor =
// kalemin kendi birimindeki miktar. Ayrıca kalemin ölçü cinsinden
// havuzu = OnHand × divisor ÷ multiplier.
//
//	item_unit    çevrim yok                 1 / 1
//	group_total  bir top = 150 yaprak       OnHand / PoolAmount
//	attribute    bir top = 150 yaprak       1 / 150
func basisConversion(l ComponentLine, k GroupStockItem) (Quantity, Quantity, error) {
	switch l.BasisOrDefault() {
	case BasisGroupTotal:
		if k.OnHand <= 0 || k.PoolAmount <= 0 {
			return 0, 0, ErrRecipeGroupTotalMissing()
		}
		return k.OnHand, k.PoolAmount, nil
	case BasisAttribute:
		value := k.Attributes[l.BasisKey]
		if value <= 0 {
			return 0, 0, ErrComponentBasisMissing(l.BasisKey)
		}
		return OneUnit, value, nil
	default:
		// item_unit ve boş ölçü: miktar zaten kalemin kendi biriminde.
		return OneUnit, OneUnit, nil
	}
}

// basisPool, kalemin ÖLÇÜ CİNSİNDEN ne kadar sağlayabileceği.
func basisPool(l ComponentLine, k GroupStockItem) Quantity {
	if l.BasisOrDefault() == BasisGroupTotal {
		return k.PoolAmount
	}
	multiplier, divisor, err := basisConversion(l, k)
	if err != nil || multiplier <= 0 {
		return 0
	}
	return mulDiv(k.OnHand, divisor, multiplier)
}

// ProductionRecord, bir üretim kaydı.
//
// Üretilen kalemin girişi ve reçetedeki bileşenlerin çıkışı AYNI KAYITTAN
// doğuyor. Bileşenler tek tek çıkış fişine yazılmıyor.
//
// Kaydın kendi ekranı YOK. Reçetesi olan kaleme mal girişi yapılınca fişin
// içinden doğuyor: kullanıcı "100 poşet girdi" diyor, tükenen bileşen
// miktarlarını yazmıyor. Ayırt edici reçetenin varlığı — kalem türünü de
// aynı soru belirliyor.
//
// İptal de kendi başına olmuyor: fiş ters fişle kapatılınca bu kaydın
// hareketleri de geri alınıyor, çünkü hepsi aynı fişe bağlı. Kaydın kendisi
// yerinde duruyor; o gün ne üretildiği ve hangi reçeteyle üretildiği
// silinmiyor.
type ProductionRecord struct {
	ID       string
	SellerID string

	ItemID           string
	ProducedQuantity Quantity
	Date             string
	Note             string

	// DocumentID, kaydı doğuran mal girişi fişi.
	//
	// Üretim kaydı kendi ekranından açılmıyor: reçetesi olan kaleme mal
	// girişi yapılınca fişin içinden doğuyor. Fişe bağlı olması ters fişin
	// bu kaydın hareketlerini de geri almasını sağlıyor.
	DocumentID string

	// UnitCost, BU ÜRETİMİN birim maliyeti.
	//
	// Kalemdeki değer bugünün fiyatı; bu alan o günün fiyatı. Kalem
	// sonradan değişince geçmiş üretimlerin maliyeti değişmemek zorunda —
	// reçete kopyasının dondurulmasıyla aynı gerekçe.
	UnitCost *Money

	// OperatorID, üretimi yapan kişi. Şimdilik boş geçilebiliyor:
	// üretim personelinin nerede duracağına henüz karar verilmedi.
	OperatorID string

	// O günkü reçetenin kopyası.
	Components []FrozenComponent
}

// NewProductionRecordRequest, üretim kaydı kurmak için verilen alanlar.
type NewProductionRecordRequest struct {
	ID       string
	SellerID string
	ItemID   string
	ItemName string

	// UnitCost, bu üretimin birim maliyeti. Boş geçilebilir.
	UnitCost   *Money
	OperatorID string
	Produced   Quantity
	Date       string
	Note       string
	// Kaydı doğuran mal girişi fişi.
	DocumentID string

	// Kalemin O ANDAKİ reçetesi ve bileşenlerinin birim adları.
	Recipe    []ComponentLine
	UnitNames map[string]string

	// GroupStock, KATEGORİ satırları için o kategorinin kalemleri, FIFO
	// sırasında. Anahtar kategori kimliği.
	//
	// Kategori satırı olmayan reçetede boş kalabiliyor.
	GroupStock map[string][]GroupStockItem

	// ItemFacts, DOĞRUDAN kalem satırlarının ölçü verisi (kalem -> veri).
	// Ölçü seçilmemişse kullanılmıyor.
	ItemFacts map[string]GroupStockItem
}

// NewProductionRecord, bir üretim kaydı kurar ve reçeteyi dondurur.
//
// Reçetesi olmayan kalem için kayıt açılmıyor: bileşen satırı yoksa kalem
// al-sat kalem sayılıyor ve fiş satırı düz bir mal girişi olarak kalıyor.
// Bu bir hata değil, ayrımın kendisi — çağıran taraf reçetesi olmayan kalem
// için bu yapıcıyı hiç çağırmıyor.
//
// Eldeki bileşenin yetip yetmediği BURADA SORULMUYOR: üretim fiilen
// yapılmıştır ve kaydedilemezse kullanıcı uydurma bir giriş fişi açar.
// Yetmeyen bileşen eksi bakiyeye düşüyor ve listede işaretli duruyor.
func NewProductionRecord(r NewProductionRecordRequest) (*ProductionRecord, error) {
	if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.SellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	if strings.TrimSpace(r.ItemID) == "" {
		return nil, ErrItemNotFound()
	}
	if r.Produced.IsZero() {
		return nil, ErrProducedQuantityZero()
	}
	if len(r.Recipe) == 0 {
		return nil, ErrNoRecipe(r.ItemName)
	}

	components := make([]FrozenComponent, 0, len(r.Recipe))
	for _, l := range r.Recipe {
		required := l.Quantity.MulBy(r.Produced)

		if !l.IsGroup() {
			// Doğrudan kalem satırında da ölçü seçilebiliyor: "0,25"
			// kalemin kendi birimi olabildiği gibi onun bir sayısal
			// özelliği de olabiliyor. Çevrim kalemin kendi verisinden.
			facts := r.ItemFacts[l.ComponentItemID]
			facts.ItemID = l.ComponentItemID
			if _, _, err := basisConversion(l, facts); err != nil {
				return nil, err
			}
			components = append(components, FrozenComponent{
				ComponentItemID: l.ComponentItemID,
				UnitQuantity:    l.Quantity,
				TotalQuantity:   toItemUnit(required, l, facts),
				UnitName:        r.UnitNames[l.ComponentItemID],
				Basis:           l.BasisOrDefault(),
				BasisKey:        l.BasisKey,
				BasisQuantity:   required,
			})
			continue
		}

		shares, err := distributeFIFO(l, required, r.GroupStock[l.ComponentGroupID])
		if err != nil {
			return nil, err
		}
		components = append(components, shares...)
	}

	return &ProductionRecord{
		ID:               r.ID,
		SellerID:         r.SellerID,
		ItemID:           r.ItemID,
		ProducedQuantity: r.Produced,
		Date:             r.Date,
		DocumentID:       strings.TrimSpace(r.DocumentID),
		Note:             strings.TrimSpace(r.Note),
		UnitCost:         r.UnitCost,
		OperatorID:       strings.TrimSpace(r.OperatorID),
		Components:       components,
	}, nil
}

// Movements, kaydın doğurduğu hareketleri üretir.
//
// Üretilen kalem için bir giriş, dondurulmuş kopyadaki her bileşen için bir
// çıkış. Çıkış miktarları KOPYADAN okunuyor, bugünkü reçeteden değil.
//
// Her hareket İKİ SAHİP taşıyor: fiş ve üretim kaydı. Fişe bağlı olması
// ters fişin hepsini bir kerede geri almasını sağlıyor; üretim kaydına
// bağlı olması hangi reçeteyle tükendiklerini saklıyor.
func (p *ProductionRecord) Movements() []StockMovement {
	// BİLEŞEN ÇIKIŞI YAZILMIYOR — yalnız üretilen kalemin girişi.
	//
	// Bileşenin stoğu ÜRETİMDE DEĞİL, SİPARİŞ GELDİĞİNDE düşüyor.
	// Çünkü üretim her zaman olmuyor: çoğu zaman mal sipariş geldikçe
	// hazırlanıyor ve o anda tükeniyor. Üretimde de düşürülse aynı
	// tüketim iki kere sayılırdı.
	//
	// Bileşenin defterine yazılmaması ayrıca defteri OKUNUR tutuyor:
	// bobinin geçmişinde yalnız kendi giriş çıkışları duruyor,
	// başka kalemlerin üretimlerinden doğan satırlar araya girmiyor.
	//
	// Tüketim BİLGİSİ kaybolmuyor: üretim kaydının dondurulmuş
	// kopyasında duruyor ve üretim raporunun detayında TEMSİLÎ olarak
	// gösteriliyor.
	return []StockMovement{{
		SellerID:           p.SellerID,
		ProductionRecordID: p.ID,
		DocumentID:         p.DocumentID,
		ItemID:             p.ItemID,
		Kind:               KindProductionOutput,
		Quantity:           p.ProducedQuantity,
	}}
}

// ShortfallFor, verilen bakiyelerle hangi bileşenin ne kadar eksiye
// düşeceğini söyler.
//
// Kayıt engellenmiyor; kaydetmeden ÖNCE kullanıcıya gösteriliyor (spec:
// Kaydetmeden önce uyarılır). Dönen harita yalnız eksiye düşenleri taşıyor.
func (p *ProductionRecord) ShortfallFor(onHand map[string]Quantity) map[string]Quantity {
	shortfalls := map[string]Quantity{}
	for _, c := range p.Components {
		after := onHand[c.ComponentItemID].Add(c.TotalQuantity.Negate())
		if after.IsNegative() {
			shortfalls[c.ComponentItemID] = after
		}
	}
	return shortfalls
}

// OwnedBy, kaydın verilen satıcıya ait olup olmadığını söyler (ADR-0036).
func (p *ProductionRecord) OwnedBy(sellerID string) bool {
	return sellerID != "" && p.SellerID == sellerID
}

// distributeFIFO, kategori satırının tükettiği miktarı kalemlere böler.
//
// MİKTAR ANA KALEM BİRİMİNDE geliyor: "0,25 yaprak". Kategorinin havuzu da
// o birimde — her kalemin "Ana Kalem Cinsinden Toplam" formülünün sonucu.
// Kalemin KENDİ defteri ise kendi biriminde (top). İkisi arasındaki çevrim
// o kalemin iki sayısının oranı ve kalemden kaleme değişiyor: bir markanın
// topunda 250, ötekinde 150 yaprak var.
//
// KURAL FIFO: ilk alınan kalem önce tükeniyor, havuz payı bitince
// sıradakine geçiliyor. Sıra çağıran tarafından hazır geliyor (ilk giriş
// tarihine göre); burada yalnız bölme ve çevrim var.
//
//	gereken 25 yaprak
//	Lutex      havuz 3750 yaprak = 15 top   -> 25 yaprak = 0,1 top
//	Navigator  havuz 1000 yaprak = 10 top   -> dokunulmuyor
//
// STOK YETMEZSE kalan miktar sıradaki SON kaleme yazılıyor ve o kalem
// eksiye düşüyor. Kayıt engellenmiyor: fiilen yapılmış iş kaydedilemezse
// kullanıcı uydurma bir giriş fişi açar ve defter kalıcı olarak bozulur.
// Eksiye düşme ShortfallFor ile kaydetmeden ÖNCE kullanıcıya gösteriliyor.
func distributeFIFO(l ComponentLine, required Quantity,
	order []GroupStockItem) ([]FrozenComponent, error) {

	if len(order) == 0 {
		// Boş kategoriden tüketilemiyor: hangi kalemin defterinden
		// düşüleceği belli değil.
		return nil, ErrRecipeGroupEmpty()
	}
	// Havuza katkı veren tek bir kalem bile yoksa tüketim hesaplanamıyor:
	// kategorinin toplamı bilinmiyor demek.
	hasPool := false
	for _, k := range order {
		if basisPool(l, k) > 0 {
			hasPool = true
			break
		}
	}
	if !hasPool {
		return nil, ErrRecipeGroupTotalMissing()
	}

	out := make([]FrozenComponent, 0, 1)
	remaining := required
	var lastContributor *GroupStockItem

	for i := range order {
		k := order[i]
		if remaining <= 0 {
			break
		}
		// Havuza katkısı olmayan kalem atlanıyor: toplam formülü
		// kurulmamış ya da stoğu bitmiş.
		if basisPool(l, k) <= 0 || k.OnHand <= 0 {
			continue
		}
		lastContributor = &order[i]

		numerator := basisPool(l, k)
		if numerator > remaining {
			numerator = remaining
		}
		out = append(out, FrozenComponent{
			ComponentItemID: k.ItemID,
			UnitQuantity:    l.Quantity,
			TotalQuantity:   toItemUnit(numerator, l, k),
			UnitName:        k.UnitName,
			FromGroupID:     l.ComponentGroupID,
			Basis:           l.BasisOrDefault(),
			BasisKey:        l.BasisKey,
			BasisQuantity:   numerator,
		})
		remaining -= numerator
	}

	if remaining > 0 {
		// Yetmeyen miktar SIRADAKİ SON kaleme yazılıyor — FIFO'da en son
		// ulaşılacak olan o.
		if lastContributor == nil {
			// Hiçbirinin stoğu yok: havuza katkısı olan ilk kalem
			// eksiye düşüyor. Burada mutlaka biri var, hasPool onu
			// garantiliyor.
			for i := range order {
				if basisPool(l, order[i]) > 0 {
					lastContributor = &order[i]
					break
				}
			}
			out = append(out, FrozenComponent{
				ComponentItemID: lastContributor.ItemID,
				UnitQuantity:    l.Quantity,
				TotalQuantity:   toItemUnit(remaining, l, *lastContributor),
				UnitName:        lastContributor.UnitName,
				FromGroupID:     l.ComponentGroupID,
				Basis:           l.BasisOrDefault(),
				BasisKey:        l.BasisKey,
				BasisQuantity:   remaining,
			})
		} else {
			out[len(out)-1].TotalQuantity += toItemUnit(remaining, l, *lastContributor)
			out[len(out)-1].BasisQuantity += remaining
		}
	}
	return out, nil
}

// toItemUnit, ölçü cinsinden miktarı kalemin KENDİ birimine çevirir.
func toItemUnit(numerator Quantity, l ComponentLine, k GroupStockItem) Quantity {
	multiplier, divisor, err := basisConversion(l, k)
	if err != nil {
		return 0
	}
	return mulDiv(numerator, multiplier, divisor)
}

// mulDiv, "numerator × multiplier ÷ divisor" hesabını taşmasız ve yuvarlayarak yapar.
//
// Çarpma ÖNCE, bölme sonra: önce bölünseydi "15/3750 = 0,004" altı haneye
// yuvarlanır ve 25 yaprakta sapma verirdi.
func mulDiv(numerator, multiplier, divisor Quantity) Quantity {
	if divisor == 0 {
		return 0
	}
	product := big.NewInt(int64(numerator))
	product.Mul(product, big.NewInt(int64(multiplier)))

	denominator := big.NewInt(int64(divisor))
	// En yakına yuvarlama: bölümüne yarım ekleyip aşağı alıyoruz.
	negative := product.Sign() < 0
	if negative {
		product.Neg(product)
	}
	two := big.NewInt(2)
	product.Mul(product, two)
	product.Add(product, denominator)
	denominator.Mul(denominator, two)
	product.Div(product, denominator)
	if negative {
		product.Neg(product)
	}
	return Quantity(product.Int64())
}
