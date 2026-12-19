// ROL:     DOMAIN
//          Katalog context'inin hata kodları. Hata üretimi apperr ile
//          yapılıyor (ADR-0024); mesajlar kullanıcıya dönüyor, o yüzden
//          Türkçe (ADR-0037).
// KALIP:   -

package domain

import (
	"strconv"
	"strings"

	"fullentegre/pkg/apperr"
)

// ── Kayıt sahipliği ────────────────────────────────────────────────────────

// ErrOwnerRequired, satıcı kimliği olmadan kayıt kurulmaya ya da okunmaya
// çalışıldığında döner (ADR-0036: hiçbir sorgu yalnız id ile çalışmaz).
func ErrOwnerRequired() error {
	return apperr.Invalid("catalog.owner_required",
		"kayıt satıcı kimliği olmadan işlenemez")
}

// ErrItemNotFound, istek başka bir satıcının kalemine işaret
// ettiğinde döner. Kaydın var olup olmadığı bilgisi sızdırılmıyor.
func ErrItemNotFound() error {
	return apperr.NotFound("catalog.item_not_found", "kalem bulunamadı")
}

// ── Kalem ─────────────────────────────────────────────────────────────────

// ErrItemNameRequired, kalem adı verilmediğinde döner.
func ErrItemNameRequired() error {
	return apperr.Invalid("catalog.item_name_required", "kalem adı zorunlu")
}

// ErrStockCodeRequired, stok kodu verilmediğinde döner.
func ErrStockCodeRequired() error {
	return apperr.Invalid("catalog.stock_code_required", "stok kodu zorunlu")
}

// ErrStockCodeInUse, aynı satıcıda aynı stok kodu ikinci kez
// kullanıldığında döner. Kodun hangi kalemde durduğu mesaja giriyor:
// kullanıcı ekranda arama yapmadan görsün.
func ErrStockCodeInUse(code, itemName string) error {
	return apperr.Conflict("catalog.stock_code_in_use",
		"\""+code+"\" stok kodu zaten \""+itemName+"\" kaleminde kullanılıyor")
}

// ErrUnitRequired, birim verilmediğinde döner.
func ErrUnitRequired() error {
	return apperr.Invalid("catalog.unit_required", "birim zorunlu")
}

// ErrUnitNameRequired, birim adı verilmediğinde döner.
func ErrUnitNameRequired() error {
	return apperr.Invalid("catalog.unit_name_required", "birim adı zorunlu")
}

// ErrItemTypeInvalid, tanımsız bir kalem türü verildiğinde döner.
func ErrItemTypeInvalid(given string) error {
	return apperr.Invalid("catalog.item_type_invalid",
		"kalem türü \""+given+"\" tanımlı değil; "+
			"üretim bileşeni, sarf bileşeni ya da işletme bileşeni olmalı")
}

// ErrUnitLocked, hareketi olan bir kalemin birimi değiştirilmek
// istendiğinde döner. Eldeki miktar o birimde ölçülmüş; birim değişirse
// geçmiş anlamını yitiriyor.
func ErrUnitLocked() error {
	return apperr.Conflict("catalog.unit_locked",
		"bu kalemin hareketi var, birimi değiştirilemez; "+
			"eldeki miktar bu birimde ölçülmüş")
}

// ErrOnHandReadOnly, eldeki miktar doğrudan değiştirilmek istendiğinde
// döner. Miktar hiçbir yerde yazılı durmuyor, hareketlerin toplamı.
func ErrOnHandReadOnly() error {
	return apperr.Invalid("catalog.on_hand_read_only",
		"eldeki miktar doğrudan değiştirilemez; hareket girişinden değişir")
}

// ── Fiş tarihi ────────────────────────────────────────────────────────────

// ErrDocumentDateRequired, fiş tarihi verilmediğinde döner.
func ErrDocumentDateRequired() error {
	return apperr.Invalid("catalog.document_date_required", "fiş tarihi zorunlu")
}

// ErrDocumentDateInvalid, fiş tarihi okunamadığında döner.
//
// Beklenen biçim mesaja giriyor: kullanıcı neyin yanlış olduğunu değil ne
// yazması gerektiğini bilmek zorunda.
func ErrDocumentDateInvalid(given string) error {
	return apperr.Invalid("catalog.document_date_invalid",
		"\""+given+"\" bir tarih değil; YYYY-AA-GG biçiminde olmalı "+
			"(örnek: 2026-12-08)")
}

// ErrItemHasMovements, hareketi olan bir kalem silinmek istendiğinde döner.
//
// ENGEL DEĞİL, SORU: kullanıcı geçmişin gideceğini bilerek silmek
// isteyebilir. Ekran bu yanıtı alıp onay soruyor ve onay gelirse aynı
// isteği `force` ile tekrarlıyor.
func ErrItemHasMovements(itemName string) error {
	return apperr.Conflict("catalog.item_has_movements",
		"\""+itemName+"\" kaleminin stok hareketi var. Silerseniz eldeki "+
			"miktarın geçmişi kaybolur. Onaylıyor musunuz?")
}

// ErrItemInUseAsComponent, başka bir kalemin içeriğinde geçen
// kalem silinmek istendiğinde döner.
//
// Mesaj üst kalemin ADINI taşıyor, kimliğini değil: kullanıcı ekranda UUID
// arayamaz.
func ErrItemInUseAsComponent(itemName string, parentNames []string) error {
	where := strings.Join(parentNames, "\", \"")
	return apperr.Conflict("catalog.item_in_use_as_component",
		"\""+itemName+"\" silinemiyor: \""+where+"\" kaleminin içeriğinde "+
			"kullanılıyor")
}

// ErrItemFrozenInProduction, GEÇMİŞ bir üretim kaydının dondurulmuş
// reçetesinde bileşen olarak duran kalem silinmek istendiğinde döner.
//
// Canlı reçete engelinden AYRI: orada satır düzeltilebiliyor, burada
// düzeltilemiyor. Dondurulmuş kopya geçmişte olmuş bir işin kaydı; kalem
// silinirse o kayıt "bilinmeyen bir şeyden şu kadar gitti" demeye
// başlıyor ve BAŞKA bir kalemin geçmişi bozuluyor.
func ErrItemFrozenInProduction(itemName string, producedNames []string) error {
	where := strings.Join(producedNames, "\", \"")
	return apperr.Conflict("catalog.item_frozen_in_production",
		"\""+itemName+"\" silinemiyor: \""+where+"\" kaleminin geçmiş "+
			"üretim kaydında bileşen olarak duruyor")
}

// ── Özellik ───────────────────────────────────────────────────────────────

// ErrAttributeKeyRequired, özellik anahtarı verilmediğinde döner.
func ErrAttributeKeyRequired() error {
	return apperr.Invalid("catalog.attribute_key_required",
		"özellik anahtarı zorunlu")
}

// ErrAttributeKeyDuplicate, aynı kalemde aynı anahtar ikinci kez
// eklendiğinde döner.
func ErrAttributeKeyDuplicate(key string) error {
	return apperr.Conflict("catalog.attribute_key_duplicate",
		"\""+key+"\" özelliği bu kalemde zaten var; değerini güncelleyebilirsin")
}

// ErrAttributeValueTypeInvalid, değer türü "text" ya da "number" dışında
// bir şey olduğunda döner.
func ErrAttributeValueTypeInvalid(kind string) error {
	return apperr.Invalid("catalog.attribute_value_type_invalid",
		"\""+kind+"\" geçerli bir değer türü değil; metin ya da sayı olabilir")
}

// ErrAttributeNumberInvalid, sayı türündeki özelliğin değeri sayı
// olarak çözülemediğinde döner.
//
// Sessizce metne düşürülmüyor: kullanıcı o özelliği SAYI diye işaretledi
// ve toplam satırında görmeyi bekliyor. Türü arkasından değiştirmek,
// toplamda eksik çıkan bir sayıyı sebepsiz bırakırdı.
func ErrAttributeNumberInvalid(key, value string) error {
	return apperr.Invalid("catalog.attribute_number_invalid",
		"\""+key+"\" özelliği sayı türünde ama değeri sayı değil: \""+
			value+"\"")
}

// ── Miktar ────────────────────────────────────────────────────────────────

// ErrQuantityUnreadable, miktar metni sayıya çevrilemediğinde döner.
func ErrQuantityUnreadable(given string) error {
	return apperr.Invalid("catalog.quantity_unreadable",
		"\""+given+"\" bir miktar olarak okunamadı")
}

// ErrQuantityScaleExceeded, verilen ondalık hane sayısı tutulabilenden fazla
// olduğunda döner. Fazla hane sessizce atılmıyor: atılırsa kullanıcı
// yazdığından farklı bir miktar kaydedilmiş olur ve bunu görmez.
func ErrQuantityScaleExceeded(given string, scale int) error {
	return apperr.Invalid("catalog.quantity_scale_exceeded",
		"\""+given+"\" en çok "+strconv.Itoa(scale)+" ondalık hane taşıyabilir")
}

// ── Bileşen satırı ────────────────────────────────────────────────────────

// ErrComponentQuantityInvalid, bileşen miktarı sıfır ya da eksi
// verildiğinde döner. Tüketmeyen bir satır satır değildir.
func ErrComponentQuantityInvalid() error {
	return apperr.Invalid("catalog.component_quantity_invalid",
		"bileşen miktarı sıfırdan büyük olmalı")
}

// ErrComponentBasisInvalid, satırın düşülecek ölçüsü tanınmadığında ya da
// özellik ölçüsünde ad verilmediğinde döner.
//
// Ölçü, "0,25" sayısının yaprak mı top mu olduğunu söyleyen tek yer.
// Tanınmayan bir ölçüyle satır yazılırsa üretim yanlış miktar düşer.
func ErrComponentBasisInvalid() error {
	return apperr.Invalid("catalog.component_basis_invalid",
		"bileşenin düşüleceği ölçü seçilmedi ya da tanınmıyor")
}

// ErrNoEntryToCorrect, "bir önceki girişi düzelt" seçildiğinde
// düzeltilebilecek bir giriş bulunamadığında döner.
//
// Ya kalemin hiç açık girişi yok ya da düzeltme o girişi sıfıra/eksiye
// düşürüyor. İkisinde de doğru yol yeni bir sayım girmek.
func ErrNoEntryToCorrect() error {
	return apperr.Invalid("catalog.no_entry_to_correct",
		"düzeltilecek bir giriş yok: bu miktar için yeni sayım girin")
}

// ErrComponentBasisMissing, satırın seçtiği özellik ölçüsünün değeri
// okunamadığında döner.
//
// Özellik silinmiş, adı değişmiş ya da sayı değil. Sessizce 1 saymak
// yanlış miktar düşürürdü; kullanıcıya hangi ölçünün bulunamadığı
// söyleniyor.
func ErrComponentBasisMissing(name string) error {
	return apperr.Invalid("catalog.component_basis_missing",
		"bileşenin düşüleceği ölçü okunamadı: "+name)
}

// ErrComponentUnitFixed, satıra elle birim verilmek istendiğinde döner.
// Satırın birimi bileşenin kendi biriminden geliyor; iki birim arasında
// sabit bir çevrim olmadığı için başka birimde miktar yazılamıyor.
func ErrComponentUnitFixed() error {
	return apperr.Invalid("catalog.component_unit_fixed",
		"bileşen satırının birimi seçilemez; bileşenin kendi biriminden gelir")
}

// ErrComponentDuplicate, aynı bileşen bir reçetede ikinci satır olarak
// eklendiğinde döner.
func ErrComponentDuplicate(componentName string) error {
	return apperr.Conflict("catalog.component_duplicate",
		"\""+componentName+"\" bu reçetede zaten var; miktarı tek satırda toplanır")
}

// ErrComponentCycle, bir kalem doğrudan ya da dolaylı olarak kendini
// bileşen olarak taşımak istendiğinde döner.
//
// Çevrimin geçtiği kalemler mesaja giriyor: kullanıcı neyin neyi içerdiğini
// görmeden hatayı çözemiyor. Veritabanı tetikleyicisi bu mesajı
// üretemediği için kontrol burada (design.md §8).
func ErrComponentCycle(path []string) error {
	if len(path) == 0 {
		return apperr.Invalid("catalog.component_cycle",
			"bir kalem kendini bileşen olarak içeremez")
	}
	return apperr.Invalid("catalog.component_cycle",
		"bir kalem kendini bileşen olarak içeremez; çevrim: "+
			strings.Join(path, " -> "))
}

// ── Hareket ve fiş ────────────────────────────────────────────────────────

// ErrMovementZero, sıfır miktarlı hareket yazılmak istendiğinde döner.
func ErrMovementZero() error {
	return apperr.Invalid("catalog.movement_zero",
		"sıfır miktarlı hareket yazılamaz")
}

// ErrPackIncomplete, ambalaj alanlarının bir kısmı doldurulduğunda döner.
//
// Yarım ambalaj bilgisi hiçbir soruya cevap vermiyor: adı olup sayısı olmayan
// kayıt "kaç toptu" sorusunu cevaplayamıyor.
func ErrPackIncomplete() error {
	return apperr.Invalid("catalog.pack_incomplete",
		"ambalaj bilgisi eksik: ambalaj adı, adedi ve içindeki miktar "+
			"birlikte girilir ya da üçü birden boş bırakılır")
}

// ErrPackProductMismatch, miktar ambalaj çarpımına eşit değilse döner.
func ErrPackProductMismatch(expected, given string) error {
	return apperr.Invalid("catalog.pack_product_mismatch",
		"ambalaj çarpımı "+expected+" ediyor, miktar "+given+" yazılmış")
}

// ErrPackOnlyGoodsReceipt, mal girişi dışındaki bir satırda ambalaj
// bilgisi verildiğinde döner.
//
// Çıkışta harcanan şey ambalaj değil: yarım top kullanıldığında "0,5 top"
// değil 50 yaprak çıkıyor. Ambalaj malın geldiği biçim, gittiği biçim değil.
func ErrPackOnlyGoodsReceipt() error {
	return apperr.Invalid("catalog.pack_only_goods_receipt",
		"ambalaj bilgisi yalnız mal girişi satırında verilebilir")
}

// ErrMovementKindInvalid, tanımsız bir hareket türü verildiğinde döner.
func ErrMovementKindInvalid(given string) error {
	return apperr.Invalid("catalog.movement_kind_invalid",
		"hareket türü \""+given+"\" tanımlı değil")
}

// ErrDocumentKindInvalid, tanımsız bir fiş türü verildiğinde döner.
func ErrDocumentKindInvalid(given string) error {
	return apperr.Invalid("catalog.document_kind_invalid",
		"fiş türü \""+given+"\" tanımlı değil; "+
			"mal girişi, çıkış, fire ya da sayım olmalı")
}

// ErrDocumentEmpty, satırı olmayan fiş kaydedilmek istendiğinde döner.
func ErrDocumentEmpty() error {
	return apperr.Invalid("catalog.document_empty",
		"fiş en az bir satır olmadan kaydedilemez")
}

// ErrSupplierRequired, mal girişi fişi tedarikçisiz kaydedilmek istendiğinde
// döner.
func ErrSupplierRequired() error {
	return apperr.Invalid("catalog.supplier_required",
		"mal girişi fişinde tedarikçi zorunlu")
}

// ErrSupplierNotAllowed, mal girişi dışındaki bir fişe tedarikçi
// verildiğinde döner.
func ErrSupplierNotAllowed(documentKind string) error {
	return apperr.Invalid("catalog.supplier_not_allowed",
		documentKind+" fişinde tedarikçi sorulmaz")
}

// ErrReasonInvalid, fiş türünün sebep listesinde olmayan bir sebep
// verildiğinde döner.
func ErrReasonInvalid(given, documentKind string) error {
	return apperr.Invalid("catalog.reason_invalid",
		"\""+given+"\" "+documentKind+" fişinin sebep listesinde yok")
}

// ErrReasonNoteRequired, sebep "diğer" seçilip not yazılmadığında döner.
// Listede olmayan sebep kaydı engellemesin diye "diğer" var; ama notsuz
// "diğer" hiçbir şey anlatmıyor ve fire analizinde gruplanamıyor.
func ErrReasonNoteRequired() error {
	return apperr.Invalid("catalog.reason_note_required",
		"sebep \"diğer\" seçildiğinde açıklama zorunlu")
}

// ErrMovementOwnerRequired, ne fişe ne üretim kaydına bağlı bir hareket yazılmak
// istendiğinde döner. Sahipsiz hareket defterde izlenemiyor.
func ErrMovementOwnerRequired() error {
	return apperr.Invalid("catalog.movement_owner_required",
		"hareket bir fişe ya da bir üretim kaydına bağlı olmalı")
}

// ── Ters kayıt ────────────────────────────────────────────────────────────

// ErrRecordImmutable, kaydedilmiş bir hareketin, fişin ya da üretim kaydının
// üstüne yazılmak istendiğinde döner.
func ErrRecordImmutable(what string) error {
	return apperr.Conflict("catalog.record_immutable",
		"kaydedilmiş "+what+" değiştirilemez ya da silinemez; "+
			"ters kayıtla kapatılır")
}

// ErrAlreadyReversed, zaten ters kaydı olan bir kayıt yeniden kapatılmak
// istendiğinde döner.
func ErrAlreadyReversed(what string) error {
	return apperr.Conflict("catalog.already_reversed",
		"bu "+what+" zaten ters kayıtla kapatılmış")
}

// ErrMovementSingleRole, bir hareket hem ters hem düzeltme olarak işaretlenmek
// istendiğinde döner.
func ErrMovementSingleRole() error {
	return apperr.Invalid("catalog.movement_single_role",
		"bir hareket aynı anda hem ters kayıt hem düzeltme olamaz")
}

// ErrMovementAlreadyCorrected, zaten kapanmış bir hareket düzeltilmek
// istendiğinde döner.
//
// Kapanmış hareketin düzeltmesi ZATEN yazılmıştır; ikinci düzeltme o yeni
// satır üzerinden yapılır.
func ErrMovementAlreadyCorrected() error {
	return apperr.Conflict("catalog.movement_already_corrected",
		"bu hareket zaten kapatılmış; düzeltme onun yerine yazılan "+
			"satır üzerinden yapılır")
}

// ── Üretim kaydı ──────────────────────────────────────────────────────────

// ErrNoRecipe, bileşen satırı olmayan bir kalem için üretim kaydı açılmak
// istendiğinde döner.
func ErrNoRecipe(itemName string) error {
	return apperr.Invalid("catalog.no_recipe",
		"\""+itemName+"\" kaleminin bileşen satırı yok; al-sat kalem sayılıyor "+
			"ve girişi mal girişi fişiyle yapılır")
}

// ErrItemGroupNameTaken, aynı adda başka bir ana kalem olduğunda döner.
//
// İki "A4 Kağıt" kullanıcının hangisine baktığını bilemediği bir liste
// yapardı; toplamlar da ikiye bölünürdü.
func ErrItemGroupNameTaken(name string) error {
	return apperr.Conflict("catalog.group_name_taken",
		"\""+name+"\" adında bir ana kalem zaten var")
}

// ErrRecipeGroupEmpty, reçetedeki kategori satırının altında hiç kalem
// olmadığında döner.
//
// Boş kategoriden tüketilemiyor: hangi kalemin defterinden düşüleceği belli
// değil. Stok hareketi kalem bazında tutuluyor, kategori bazında değil.
func ErrRecipeGroupEmpty() error {
	return apperr.Invalid("catalog.recipe_group_empty",
		"reçetedeki ana kalemin altında hiç kalem yok; tüketim hangi "+
			"kalemden düşeceği belli olmadan kaydedilemiyor")
}

// ErrRecipeGroupTotalMissing, reçetedeki kategorinin toplamı hesaplanamadığında
// döner.
//
// Kategoriden tüketim ANA KALEM biriminde ölçülüyor ve o ölçü kalemlerin
// "Ana Kalem Cinsinden Toplam" formüllerinden çıkıyor. Hiçbirinde o formül
// kurulmamışsa kategorinin kaç ettiği bilinmiyor; bilinmeyen bir havuzdan
// düşülemiyor.
func ErrRecipeGroupTotalMissing() error {
	return apperr.Invalid("catalog.recipe_group_total_missing",
		"reçetedeki ana kalemin toplamı hesaplanamıyor: altındaki "+
			"kalemlerde \"Ana Kalem Cinsinden Toplam Miktar\" formülü "+
			"kurulmamış")
}

// ErrProducedQuantityZero, üretilen miktar sıfır verildiğinde döner.
func ErrProducedQuantityZero() error {
	return apperr.Invalid("catalog.produced_quantity_zero",
		"üretilen miktar sıfır olamaz")
}

// ErrOpeningNotReversible, açılış hareketi defterden geri alınmak ya da
// düzeltilmek istendiğinde döner.
//
// Açılış bir OLAY değil, defterin BAŞLANGIÇ NOKTASI: "bu kalemi sisteme
// koyduğumda elimde şu kadar vardı". Geri alınırsa kalemin nereden
// başladığı kaybolıyor ve bütün bakiye o noktadan sayıldığı için defter
// dayanaksız kalıyor.
//
// Miktarı yanlışsa kalem ekranındaki eldeki miktar kutusundan düzeltiliyor:
// orada ya açılışın kendisi düzeliyor (kalemin tek hareketi açılışsa) ya da
// fark sayım farkı olarak yazılıyor. İki yol da açılışı yerinde bırakıyor.
func ErrOpeningNotReversible() error {
	return apperr.Conflict("catalog.opening_not_reversible",
		"açılış hareketi geri alınamaz ve düzeltilemez: defterin "+
			"başlangıç noktası. Miktarı yanlışsa kalem ekranındaki "+
			"eldeki miktar kutusundan düzeltilir")
}

// ── Ana kalem (kategori) ──────────────────────────────────────────────────

// ErrItemGroupNameRequired, ana kalem adı verilmediğinde döner.
func ErrItemGroupNameRequired() error {
	return apperr.Invalid("catalog.item_group_name_required",
		"ana kalem adı zorunlu")
}

// ── Formül ────────────────────────────────────────────────────────────────

// ErrFormulaMalformed, belirteç dizisi çözülemediğinde döner.
//
// Ekran formülü düğmeyle kuruyor, kullanıcı metin yazmıyor; bu yüzden bozuk
// formül kullanıcı hatası değil, ekranın kusuru.
func ErrFormulaMalformed() error {
	return apperr.Invalid("catalog.formula_malformed", "formül okunamadı")
}

// ErrFormulaUnbalanced, açılan parantez kapanmadığında döner.
func ErrFormulaUnbalanced() error {
	return apperr.Invalid("catalog.formula_unbalanced",
		"formülde kapanmamış parantez var")
}

// ErrFormulaOperatorInvalid, tanımsız bir işlem geldiğinde döner.
func ErrFormulaOperatorInvalid(op string) error {
	return apperr.Invalid("catalog.formula_operator_invalid",
		"\""+op+"\" bir işlem değil; toplama, çıkarma, çarpma, bölme ve "+
			"yüzde kullanılabilir")
}

// ErrFormulaNumberInvalid, sabit sayı okunamadığında döner.
func ErrFormulaNumberInvalid(given string) error {
	return apperr.Invalid("catalog.formula_number_invalid",
		"\""+given+"\" bir sayı değil")
}

// ErrFormulaFieldUnknown, formül tanımsız bir alan çağırdığında döner.
func ErrFormulaFieldUnknown(field string) error {
	return apperr.Invalid("catalog.formula_field_unknown",
		"\""+field+"\" diye bir alan yok")
}

// ErrFormulaDivideByZero, sıfıra bölündüğünde döner.
func ErrFormulaDivideByZero() error {
	return apperr.Invalid("catalog.formula_divide_by_zero",
		"formülde sıfıra bölme var")
}

// ErrFormulaCycle, bir özellik formülü dolaylı olarak kendini çağırdığında
// döner. Reçetedeki çevrim yasağının aynısı: hesap sonsuza giderdi.
func ErrFormulaCycle(path []string) error {
	return apperr.Conflict("catalog.formula_cycle",
		"formül kendini çağırıyor: "+strings.Join(path, " -> "))
}

// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

// ErrProductTitleRequired, satış başlığı verilmediğinde döner.
func ErrProductTitleRequired() error {
	return apperr.Invalid("catalog.product_title_required",
		"ürün satış başlığı zorunlu")
}

// ErrProductItemRequired, ürün hiçbir kaleme bağlanmadığında döner.
//
// Bağsız ürün satılamıyor: hangi maldan düşeceği bilinmiyor ve stoğu
// okunamıyor.
func ErrProductItemRequired() error {
	return apperr.Invalid("catalog.product_item_required",
		"ürün en az bir kaleme bağlanmalı")
}

// ErrProductItemQuantityInvalid, bağ miktarı sıfır ya da eksi olduğunda döner.
func ErrProductItemQuantityInvalid(itemID string) error {
	return apperr.Invalid("catalog.product_item_quantity_invalid",
		"ürüne bağlanan kalemin miktarı sıfırdan büyük olmalı")
}

// ErrProductItemDuplicate, aynı kalem bir ürüne iki kez bağlandığında döner.
func ErrProductItemDuplicate(itemID string) error {
	return apperr.Invalid("catalog.product_item_duplicate",
		"aynı kalem ürüne iki kez bağlanamaz; miktar tek satırda yazılır")
}

// ErrProductCategoryNameRequired, kategori adı verilmediğinde döner.
func ErrProductCategoryNameRequired() error {
	return apperr.Invalid("catalog.product_category_name_required",
		"ürün kategorisi adı zorunlu")
}

// ErrProductCategoryCycle, kategori kendi alt ağacına taşınmak istendiğinde
// döner.
//
// Döngü kurulursa ağaç okunamaz hâle geliyor: kök arayan sorgu sonsuza
// kadar dönüyor.
func ErrProductCategoryCycle(name string) error {
	return apperr.Conflict("catalog.product_category_cycle",
		"\""+name+"\" kendi altındaki bir kategorinin altına taşınamaz")
}

// ErrProductCategoryNameTaken, aynı üst altında aynı ad ikinci kez
// açıldığında döner.
func ErrProductCategoryNameTaken(name string) error {
	return apperr.Conflict("catalog.product_category_name_taken",
		"\""+name+"\" aynı üst kategori altında zaten var")
}

// ErrItemBoundToProduct, ürüne bağlı kalem silinmek istendiğinde döner.
//
// Kalemin silme engellerinin DÖRDÜNCÜSÜ. Ötekiler hareket, reçete ve
// dondurulmuş üretim kaydı; bu da satış yüzü. Kalem silinirse ürün
// "bilinmeyen bir maldan satılıyor" demeye başlıyor.
func ErrItemBoundToProduct(itemName string, productNames []string) error {
	where := strings.Join(productNames, "\", \"")
	return apperr.Conflict("catalog.item_bound_to_product",
		"\""+itemName+"\" silinemiyor: \""+where+"\" ürününe bağlı")
}

// ── Kategori kaynağı (ADR-0044) ───────────────────────────────────────────

// ErrInvalidCategorySource, tanımsız bir kaynak değeri verildiğinde döner.
func ErrInvalidCategorySource(value string) error {
	return apperr.Invalid("catalog.invalid_category_source",
		"geçersiz kategori kaynağı: "+value)
}

// ErrCategoryTreeReadOnly, akıllı kaynak açıkken ağaç değiştirilmeye
// çalışıldığında döner.
func ErrCategoryTreeReadOnly() error {
	return apperr.Invalid("catalog.category_tree_readonly",
		"akıllı kategori servisi açıkken ağaç düzenlenemiyor; "+
			"kategori ayarlarından sistem kategorisine geçin")
}

// ErrCategorySourceUnreachable, kaynak cevap vermediğinde döner.
//
// Boş liste döndürülmüyor: kullanıcı "kategori yok" diye okurdu
// (ADR-0044 §9).
func ErrCategorySourceUnreachable(reason string) error {
	return apperr.External("catalog.category_source_unreachable",
		"kategori kaynağına ulaşılamıyor: "+reason)
}

// ErrCategoryNotLeaf, ürüne üst kategori verilmeye çalışıldığında
// döner (ADR-0044 §6).
func ErrCategoryNotLeaf(name string) error {
	return apperr.Invalid("catalog.category_not_leaf",
		"\""+name+"\" bir üst kategori; ürün yalnız uç kategoriye bağlanır, "+
			"alt kategorilerine inin")
}

// ErrCategoryNotInSource, seçilen kategori kaynakta bulunamadığında döner.
func ErrCategoryNotInSource(externalID string) error {
	return apperr.Invalid("catalog.category_not_in_source",
		"seçilen kategori kaynakta bulunamadı: "+externalID)
}

// ── Pazaryeri kategori ağacı (ADR-0044, ADR-0045) ─────────────────────────

// ErrMarketplaceRequired, pazaryeri adı verilmediğinde döner.
func ErrMarketplaceRequired() error {
	return apperr.Invalid("catalog.marketplace_required",
		"pazaryeri zorunlu")
}

// ErrSourceCategoryIDRequired, pazaryeri kategori kimliği verilmediğinde döner.
func ErrSourceCategoryIDRequired() error {
	return apperr.Invalid("catalog.source_category_id_required",
		"kategori kimliği zorunlu")
}

// ErrSourceCategoryNameRequired, pazaryeri kategorisinin adı boş geldiğinde
// döner.
//
// Ürün kategorisinin aynı hatasından (ErrProductCategoryNameRequired) AYRI: biri
// kullanıcının yazmadığı ad, öteki pazaryerinin göndermediği ad. İkisi
// farklı sebeplerle oluşuyor ve ayrı kodla ayırt edilmeleri gerekiyor.
func ErrSourceCategoryNameRequired() error {
	return apperr.Invalid("catalog.source_category_name_required",
		"kategori adı zorunlu")
}

// ErrSourceCategoryPathRequired, kategori yolu verilmediğinde döner.
func ErrSourceCategoryPathRequired() error {
	return apperr.Invalid("catalog.source_category_path_required",
		"kategori yolu zorunlu")
}

// ErrSourceCategorySelfParent, kategori kendi üstü olarak verildiğinde döner.
func ErrSourceCategorySelfParent(name string) error {
	return apperr.Invalid("catalog.source_category_self_parent",
		"kategori kendi üstü olamaz: "+name)
}

// ErrCategorySelfMapping, kaynak ve hedef aynı pazaryeri olduğunda
// döner.
func ErrCategorySelfMapping(marketplace string) error {
	return apperr.Invalid("catalog.category_self_mapping",
		"kategori kendi pazaryerine eşlenemez: "+marketplace)
}

// ── Koşullu kategori eşleşmesi (ADR-0046) ─────────────────────────────────

// ErrCategoryMappingStatusInvalid, tanımadığımız bir çözüm durumu
// verildiğinde döner.
func ErrCategoryMappingStatusInvalid(status string) error {
	return apperr.Invalid("catalog.category_mapping_status_invalid",
		"geçersiz eşleşme durumu: "+status)
}

// ErrCategoryMappingTargetRequired, kesin sayılan bir eşleşmenin hedefi boş
// bırakıldığında döner.
//
// HEDEFSİZ KESİN EŞLEŞME OLMAZ: "kesin" demek hedefin bilindiği demek.
// Hedefi olmayan satır ancak karşılığı olmadığı bilinen ya da elle
// seçilecek satır olabilir.
func ErrCategoryMappingTargetRequired() error {
	return apperr.Invalid("catalog.category_mapping_target_required",
		"kesin eşleşmenin hedef kategorisi zorunlu")
}

// ErrCategoryAttributePairInvalid, öznitelik kimliği ile değer kimliğinden
// yalnız biri verildiğinde döner.
//
// İKİSİ BİRLİKTE DOLU YA DA BİRLİKTE BOŞ: yarısı dolu bir satır hangi
// değere ait olduğunu söyleyemez.
func ErrCategoryAttributePairInvalid() error {
	return apperr.Invalid("catalog.category_attribute_pair_invalid",
		"öznitelik kimliği ile değer kimliği birlikte verilmeli")
}

// ErrCategoryAttributeNameRequired, koşullu eşleşmede özniteliğin adı
// verilmediğinde döner. Ekran o adı yazıyor.
func ErrCategoryAttributeNameRequired() error {
	return apperr.Invalid("catalog.category_attribute_name_required",
		"koşullu eşleşmede öznitelik adı zorunlu")
}

// ErrCategoryAttributeValueNotOffered, kaynağın o kategoride sunmadığı bir
// öznitelik değeri verildiğinde döner.
func ErrCategoryAttributeValueNotOffered(attribute string, value int64) error {
	return apperr.Invalid("catalog.category_attribute_value_not_offered",
		"bu kategoride \""+attribute+"\" özniteliği için geçersiz değer: "+
			strconv.FormatInt(value, 10))
}

// ErrCategoryMappingNoteRequired, boş uyarı metni yazılmaya çalışıldığında
// döner.
func ErrCategoryMappingNoteRequired() error {
	return apperr.Invalid("catalog.category_mapping_note_required",
		"uyarı metni boş olamaz")
}

// ErrNoMarketplaceConnection, kategori ağacı çekilecek pazaryerine hiç
// doğrulanmış bağlantı olmadığında döner (ADR-0047 §3).
//
// ÇEKİM HATASINDAN AYRI: kullanıcıya söylenecek şey farklı. "Bağlantı yok"
// kullanıcının düzeltebileceği bir durum, "çekilemedi" değil.
func ErrNoMarketplaceConnection(marketplace string) error {
	return apperr.Invalid("catalog.no_marketplace_connection",
		"bu pazaryeri için doğrulanmış bağlantı yok: "+marketplace)
}

// ErrInvalidCategoryChangeKind, tanımsız bir değişim türü verildiğinde döner.
func ErrInvalidCategoryChangeKind(kind string) error {
	return apperr.Invalid("catalog.invalid_category_change_kind",
		"geçersiz değişim türü: "+kind)
}

// ErrCategoryRenameNamesRequired, ad değişikliği kaydı iki adı birden taşımadığında
// döner.
func ErrCategoryRenameNamesRequired() error {
	return apperr.Invalid("catalog.category_rename_names_required",
		"ad değişikliği eski ve yeni adı birlikte taşımalı")
}

// ErrCategoryNamesNotAllowed, ekleme ya da silme kaydına ad yazıldığında döner.
func ErrCategoryNamesNotAllowed(kind string) error {
	return apperr.Invalid("catalog.category_names_not_allowed",
		"\""+kind+"\" kaydı ad taşımaz")
}

// ErrInvalidMarketplace, tanımadığımız bir pazaryeri adı verildiğinde döner.
func ErrInvalidMarketplace(name string) error {
	return apperr.Invalid("catalog.invalid_marketplace",
		"tanınmayan pazaryeri: "+name)
}

// ErrCategorySearchTooShort, arama metni çok kısa olduğunda döner.
//
// Tek harflik arama ağacın yarısını döndürür; kullanıcıya liste değil
// gürültü gösterilir.
func ErrCategorySearchTooShort(minimum int) error {
	return apperr.Invalid("catalog.category_search_too_short",
		"arama en az "+strconv.Itoa(minimum)+" harf olmalı")
}

// ErrCategoryMappingDataEmpty, yüklenecek eşleşme verisi gelmediğinde döner.
func ErrCategoryMappingDataEmpty() error {
	return apperr.Invalid("catalog.category_mapping_data_empty",
		"yüklenecek eşleşme verisi yok")
}

// ErrNoCategoryClient, o pazaryeri için kategori çekici
// kurulmadığında döner.
func ErrNoCategoryClient(name string) error {
	return apperr.Invalid("catalog.no_category_client",
		"bu pazaryeri için kategori çekici kurulmamış: "+name)
}

// ── Varyant (change 19) ───────────────────────────────────────────────────

// ErrVariantRequired, ürün hiç varyant taşımadığında döner.
//
// VARYANTSIZ ÜRÜN YOK: satılan şey varyant. Bir kanal varyantsız üründe
// bile grup kodu istiyor; iki ayrı yol tutmak yerine her ürün en az bir
// varyant taşıyor.
func ErrVariantRequired() error {
	return apperr.Invalid("catalog.variant_required",
		"ürün en az bir varyant taşımak zorunda")
}

// ErrVariantPositionInvalid, varyant sırası birden küçük olduğunda döner.
func ErrVariantPositionInvalid(position int) error {
	return apperr.Invalid("catalog.variant_position_invalid",
		"varyant sırası birden küçük olamaz")
}

// ErrVariantPositionDuplicate, iki varyant aynı sırayı taşıdığında döner.
func ErrVariantPositionDuplicate(position int) error {
	return apperr.Invalid("catalog.variant_position_duplicate",
		"iki varyant aynı sırada olamaz")
}

// ErrVariantBarcodeDuplicate, aynı üründe iki varyant aynı barkodu
// taşıdığında döner.
//
// SİPARİŞ ÇÖZÜMÜ BUNA BAĞLI: kanal bize barkodu gönderiyor ve biz
// varyantı ondan buluyoruz. İki varyant aynı barkodu taşırsa hangi malın
// çıkacağı bilinemiyor.
func ErrVariantBarcodeDuplicate(barcode string) error {
	return apperr.Invalid("catalog.variant_barcode_duplicate",
		"bu barkod başka bir varyantta kullanılıyor: "+barcode)
}

// ErrVariantPriceInvalid, fiyat eksi olduğunda döner.
func ErrVariantPriceInvalid() error {
	return apperr.Invalid("catalog.variant_price_invalid",
		"varyant fiyatı eksi olamaz")
}

// ErrVariantListPriceBelowSale, indirimsiz fiyat indirimliden küçük
// olduğunda döner.
//
// KANALLARIN KURALI: üçü bunu reddediyor, dördüncüsü de pratikte kabul
// etmiyor. Burada reddetmek, gönderimde reddedilmekten iyi.
func ErrVariantListPriceBelowSale() error {
	return apperr.Invalid("catalog.variant_list_price_below_sale",
		"indirimsiz fiyat indirimli fiyattan küçük olamaz")
}

// ErrVariantWeightInvalid, desi eksi olduğunda döner.
func ErrVariantWeightInvalid() error {
	return apperr.Invalid("catalog.variant_weight_invalid",
		"desi eksi olamaz")
}

// ErrProductSystemCodeTaken, sistem kodu başka bir üründe
// kullanıldığında döner (ADR-0051 §1).
func ErrProductSystemCodeTaken(code string) error {
	return apperr.Conflict("catalog.product_system_code_taken",
		"bu sistem kodu başka bir üründe kullanılıyor: "+code)
}

// ErrVariantMerchantSKUTaken, satıcı kodu başka bir varyantta
// kullanıldığında döner (ADR-0051 §3).
//
// PAZARYERLERİ STOK VE FİYAT GÜNCELLEMESİNİ BU KODA GÖRE YAPIYOR
// (n11 ve Trendyol belgelerinde açıkça "uniq"). İki varyant aynı kodu
// taşırsa güncelleme yanlış kayda gider.
func ErrVariantMerchantSKUTaken(code string) error {
	return apperr.Conflict("catalog.variant_merchant_sku_taken",
		"bu satıcı kodu başka bir varyantta kullanılıyor: "+code)
}

// ErrVariantPositionUnknown, kanal değeri bilinmeyen bir varyant
// sırasına yazılmak istendiğinde döner (ADR-0052 §3).
func ErrVariantPositionUnknown(position int) error {
	return apperr.Invalid("catalog.variant_position_unknown",
		"bu üründe böyle bir varyant yok: "+strconv.Itoa(position))
}

// ErrVariantStockInvalid, varyantın stoğu eksi verildiğinde döner.
func ErrVariantStockInvalid() error {
	return apperr.Invalid("catalog.variant_stock_invalid",
		"stok eksi olamaz")
}

// ErrProductOwnerRequired, ürünün sahibi verilmediğinde döner.
//
// SAHİP, kurulumun firmasından AYRI bir soru: malın kimin olduğu. Firma
// kendisi ya da ürünü listelememiz için veren başka bir iş ortağı
// (ADR-0048 §4).
func ErrProductOwnerRequired() error {
	return apperr.Invalid("catalog.product_owner_required",
		"ürünün sahibi seçilmeden kaydedilemez")
}

// ErrProductBrandRequired, marka verilmediğinde döner.
//
// KANALLARIN HEPSİ İSTİYOR. Marka olmadan ürün hiçbir kanala
// gönderilemiyor; eksikliğin kayıt anında söylenmesi, gönderim anında
// söylenmesinden iyi.
func ErrProductBrandRequired() error {
	return apperr.Invalid("catalog.product_brand_required",
		"ürün markası zorunlu")
}

// ErrProductDescriptionRequired, açıklama verilmediğinde döner.
func ErrProductDescriptionRequired() error {
	return apperr.Invalid("catalog.product_description_required",
		"ürün açıklaması zorunlu")
}

// ErrProductCategoryRequired, kategori seçilmediğinde döner.
func ErrProductCategoryRequired() error {
	return apperr.Invalid("catalog.product_category_required",
		"ürün kategorisi zorunlu")
}

// ErrProductImageRequired, hiç görsel verilmediğinde döner.
func ErrProductImageRequired() error {
	return apperr.Invalid("catalog.product_image_required",
		"ürün en az bir görsel taşımak zorunda")
}

// ErrProductImageSourceInvalid, görselin kaynağı ile dolu alanı
// uyuşmadığında döner.
//
// YAPIŞTIRILAN ADRESİN YEREL DOSYASI, yüklenen dosyanın da özgün adresi
// olmaz. İkisi karışırsa hangi adresin kanala gideceği belirsiz kalır.
func ErrProductImageSourceInvalid() error {
	return apperr.Invalid("catalog.product_image_source_invalid",
		"görsel ya adres ya dosya olmak zorunda")
}

// ErrProductImageUnknown, ürüne bağlanmak istenen yüklü görsel bu satıcının
// yüklediği bir görsel olarak bulunamadığında döner.
//
// "YOK" İLE "SENİN DEĞİL" AYRILMIYOR (ADR-0036): başka satıcının görsel
// kimliğini bilen biri o görselin var olduğunu öğrenemiyor.
func ErrProductImageUnknown() error {
	return apperr.Invalid("catalog.product_image_unknown",
		"görsel bulunamadı; görseli yeniden yükleyin")
}

// ErrProductGroupCodeTaken, grup kodu başka bir üründe kullanıldığında
// döner.
//
// Kod ürün kimliğinden türetiliyor ve kimlik tekil, dolayısıyla normalde
// çakışmıyor. Bu hata ancak kod elle yazılırsa ya da türetim değişirse
// çıkıyor — o zaman da sessizce birleşen iki kart yerine açık bir hata
// dönmesi gerekiyor.
func ErrProductGroupCodeTaken(code string) error {
	return apperr.Invalid("catalog.product_group_code_taken",
		"bu varyant grup kodu başka bir üründe kullanılıyor: "+code)
}

// ErrChannelRequired, kanal adı verilmediğinde döner.
// ── Gönderim işi (change 20) ──────────────────────────────────────────────

// ErrProductRequired, gönderim işi ürünsüz açılmak istendiğinde döner.
func ErrProductRequired() error {
	return apperr.Invalid("catalog.product_required",
		"gönderim işi bir ürüne bağlı olmak zorunda")
}

// ErrDispatchTargetRequired, hedef satıcı verilmediğinde döner.
//
// İŞ BİRİMİ ÜRÜN × KANAL × HEDEF SATICI (ADR-0053 §2): kimlik bilgisi
// satıcıya ait, hedefsiz iş hangi hesapla gideceğini bilemez.
func ErrDispatchTargetRequired() error {
	return apperr.Invalid("catalog.dispatch_target_required",
		"gönderim işi bir hedef satıcıya bağlı olmak zorunda")
}

// ErrDispatchTransitionInvalid, geçersiz durum geçişinde döner.
//
// GEÇİŞ TABLOSU DOMAIN'DE: "gönderildi" durumundan doğrudan "bekliyor"a
// dönmek takip anahtarını atmak demek ve o anahtar bir daha alınamıyor.
func ErrDispatchTransitionInvalid(simdiki, hedef string) error {
	return apperr.Invalid("catalog.dispatch_transition_invalid",
		"gönderim durumu \""+simdiki+"\" hâlinden \""+hedef+
			"\" hâline geçemiyor")
}

func ErrChannelRequired() error {
	return apperr.Invalid("catalog.channel_required",
		"kanal seçilmeden işlem yapılamaz")
}

// ErrTransferTemplateNameRequired, şablon adı verilmediğinde döner.
func ErrTransferTemplateNameRequired() error {
	return apperr.Invalid("catalog.transfer_template_name_required",
		"aktarım şablonunun adı zorunlu")
}

// ErrTransferTemplatePartnerRequired, şablona satıcı seçilmediğinde döner.
//
// ŞABLON SATICI × KANAL BAŞINA: her satıcının kendi kanal panelindeki depo
// adresi ve kargo anlaşması farklı. Satıcısız şablon hangi depodan
// çıkacağını söyleyemez.
func ErrTransferTemplatePartnerRequired() error {
	return apperr.Invalid("catalog.transfer_template_partner_required",
		"aktarım şablonu bir satıcıya ait olmak zorunda")
}

// ErrTransferTemplateMissing, seçilen satıcının o kanalda şablonu
// olmadığında döner.
func ErrTransferTemplateMissing(channel string) error {
	return apperr.Invalid("catalog.transfer_template_missing",
		"bu satıcının "+channel+" kanalında aktarım şablonu yok")
}

// ErrChannelAttributeRequired, kanalın zorunlu tuttuğu bir öznitelik
// doldurulmadığında döner.
func ErrChannelAttributeRequired(channel, attribute string) error {
	return apperr.Invalid("catalog.channel_attribute_required",
		channel+" için zorunlu alan boş: "+attribute)
}

// ErrChannelAttributeCustomNotAllowed, serbest metne kapalı bir
// özniteliğe metin yazıldığında döner.
//
// Bir kanalda serbest metin kaçışı HİÇ YOK: değer listede yoksa ürün o
// kanala gönderilemiyor.
func ErrChannelAttributeCustomNotAllowed(channel, attribute string) error {
	return apperr.Invalid("catalog.channel_attribute_custom_not_allowed",
		channel+" bu alanda serbest metin kabul etmiyor, listeden seçilmeli: "+
			attribute)
}

// ErrTransferTemplateNameTaken, aynı satıcının aynı kanalda aynı adda
// ikinci bir şablonu olduğunda döner.
func ErrTransferTemplateNameTaken(name string) error {
	return apperr.Invalid("catalog.transfer_template_name_taken",
		"bu satıcının bu kanalda aynı adda şablonu zaten var: "+name)
}

// ErrImageStoreUnavailable, görsel deposu kurulu değilken yükleme
// denendiğinde döner.
//
// Depo kurulu değilse görsel kanala gidecek bir adrese çevrilemiyor;
// sessizce kabul etmek, gönderim anında görselsiz ürün göndermek olurdu.
func ErrImageStoreUnavailable() error {
	return apperr.Invalid("catalog.image_store_unavailable",
		"görsel deposu yapılandırılmamış")
}
