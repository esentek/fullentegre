// ROL:     DOMAIN
//          Bir ilanın MENŞEİNİ (firma / dropshipping) satıcı koduna ve
//          barkoduna bakarak belirleyen saf sınıflandırma kuralı. Port
//          ya da adapter değil; iş kuralı. Ekranın menşe süzgeci ve
//          menşe sayıları bunun üzerinden hesaplanıyor.
// KALIP:   -

package application

import "strings"

// Menşe değerleri — İSTEK PARAMETRESİNİN ve YANIT ANAHTARLARININ değeri.
//
// "" (boş) = tümü; ekran üç düğmeyle (Tümü · Firma · Dropshipping) bu
// değerleri geri gönderiyor.
const (
	// ListingOriginFirma, firmanın KENDİ (kendi stoklu) ürünü.
	ListingOriginFirma = "firma"

	// ListingOriginDropshipping, dropshipping ürünü.
	ListingOriginDropshipping = "dropshipping"
)

// ListingOrigin, bir ilanın FİRMA ürünü mü yoksa DROPSHIPPING ürünü mü
// olduğunu söyler.
//
// KURAL (ürün sahibi onayladı, canlı veriyle doğrulandı): satıcı stok
// kodu VEYA barkod, büyük-küçük harf gözetmeksizin bir dropshipping
// ÖNEKİYLE BAŞLIYORSA ya da bir dropshipping SONEKİYLE BİTİYORSA ilan
// DROPSHIPPING'tir; aksi halde FİRMA (kendi) ürünüdür.
//
//	önek:  yt_   tt_   ttt_
//	sonek: _ty   _yt   _tt   _ttt
//
// NEDEN "İÇİNDE GEÇEN" DEĞİL, ÖNEK/SONEK: önceki kural "yt/ty/tt
// parçasını içeren" idi ve YANLIŞTI — "Twist and Click" gibi ürün
// ADLARINDAN gelen kodlarda "yt" geçtiği için firmanın kendi ürünü
// (ör. F&Y'nin çöp kovası) dropshipping sanılıyordu. Dropshipping
// işareti her zaman alt tireyle sınırlı bir ETİKET: kodun başında
// (yt_...) ya da sonunda (..._ty). Sınır konunca ürün adındaki tesadüfi
// harfler yakalanmıyor.
//
// SONEKTE "_ty" DE VAR: aynı etiket sonda ters yazılıyor (yt_ önekinin
// sonda _ty hâli); canlı veride sonek biçimi "_ty". İki yazım da
// (_ty, _yt) kabul ediliyor.
//
// BÜYÜK-KÜÇÜK HARF GÖZETİLMİYOR: kod "YT_" de olabiliyor "yt_" de.
//
// SKU VE BARKOD BOŞSA FİRMA: işaret taşıyan bir kod yok.
//
// TEK YERDE VE DEĞİŞTİRMESİ KOLAY: kural ileride değişebilir ve değişince
// yalnız bu fonksiyon düzeltiliyor. Hem sayım hem süzme bunu çağırıyor.
func ListingOrigin(sku, barcode string) string {
	if hasDropshippingMark(sku) || hasDropshippingMark(barcode) {
		return ListingOriginDropshipping
	}
	return ListingOriginFirma
}

// dropshippingOnekleri ve dropshippingSonekleri, bir kodu dropshipping
// yapan alt tireli etiketler.
var (
	dropshippingOnekleri  = []string{"yt_", "tt_", "ttt_"}
	dropshippingSonekleri = []string{"_ty", "_yt", "_tt", "_ttt"}
)

// hasDropshippingMark, kodun başında bir önek ya da sonunda bir sonek
// taşıyıp taşımadığını söyler (küçük harfe indirilerek).
func hasDropshippingMark(code string) bool {
	lower := strings.ToLower(strings.TrimSpace(code))
	if lower == "" {
		return false
	}
	for _, on := range dropshippingOnekleri {
		if strings.HasPrefix(lower, on) {
			return true
		}
	}
	for _, son := range dropshippingSonekleri {
		if strings.HasSuffix(lower, son) {
			return true
		}
	}
	return false
}
