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
// KURAL (ürün sahibi onayladı, canlı veriyle doğrulandı): satıcı kodu
// (SKU) VEYA barkod, büyük-küçük harf gözetmeksizin "yt", "ty" ya da
// "tt" parçalarından HERHANGİ BİRİNİ içeriyorsa ilan DROPSHIPPING'tir;
// aksi halde FİRMA (kendi) ürünüdür.
//
// NEDEN PARÇA (substring) ARANIYOR, ÖNEK/SONEK AYRI AYRI DEĞİL:
// dropshipping kodu birkaç biçimde geliyor — önek ("yt_..."), sonek
// ("..._ty") ve "ttt_" / "tt_". Hepsi "yt"/"ty"/"tt" parçasını içinde
// taşıyor; parça araması biçime bakmadan hepsini tek koşulda yakalıyor.
// "ttt_" içinde "tt" zaten geçtiği için ayrıca ele alınmıyor.
//
// BÜYÜK-KÜÇÜK HARF GÖZETİLMİYOR: kod "YT_" de olabiliyor "yt_" de; iki
// değer de küçük harfe indirilip öyle aranıyor.
//
// SKU VE BARKOD BOŞSA FİRMA: içinde işaret taşıyan bir kod yok, kural
// gereği kendi ürünü sayılıyor.
//
// TEK YERDE VE DEĞİŞTİRMESİ KOLAY: kural ileride değişebilir (başka bir
// işaret eklenebilir, bir biçim çıkarılabilir) ve değişince yalnız bu
// fonksiyon düzeltiliyor. Hem sayım hem süzme bunu çağırıyor; iki kopya
// zamanla ayrışırdı.
func ListingOrigin(sku, barcode string) string {
	if hasDropshippingMark(sku) || hasDropshippingMark(barcode) {
		return ListingOriginDropshipping
	}
	return ListingOriginFirma
}

// hasDropshippingMark, bir kodun dropshipping işareti taşıyıp
// taşımadığını söyler (küçük harf, parça araması).
func hasDropshippingMark(code string) bool {
	lower := strings.ToLower(code)
	return strings.Contains(lower, "yt") ||
		strings.Contains(lower, "ty") ||
		strings.Contains(lower, "tt")
}
