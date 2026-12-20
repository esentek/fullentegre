// ROL:     DOMAIN
//          ListingOrigin sınıflandırma kuralının testleri: firma /
//          dropshipping ayrımı, parça araması ve büyük-küçük harf.
// KALIP:   -

package application_test

import (
	"testing"

	"fullentegre/modules/listing/internal/application"
)

// MENŞE KURALI: satıcı stok kodu ya da barkod bir dropshipping ÖNEKİYLE
// (yt_/tt_/ttt_) başlıyorsa ya da SONEKİYLE (_ty/_yt/_tt/_ttt) bitiyorsa
// dropshipping, yoksa firma. Bu testin kırılması, ekranın bir ilanı
// yanlış menşe düğmesinin altında sayması demek.
//
// ÖNEMLİ: işaret kodun İÇİNDE geçerse (ürün adından gelen tesadüfi
// harfler) dropshipping SAYILMAZ — eski "içinde geçen" kuralı F&Y'nin
// kendi ürününü ("Twist and Click" kodunda yt geçiyordu) yanlışlıkla
// dropshipping yapıyordu.
func TestListingOrigin(t *testing.T) {
	cases := []struct {
		ad       string
		sku      string
		barkod   string
		beklenen string
	}{
		{"önek yt_", "yt_12345", "", application.ListingOriginDropshipping},
		{"sonek _ty", "12345_ty", "", application.ListingOriginDropshipping},
		{"sonek _yt", "12345_yt", "", application.ListingOriginDropshipping},
		{"önek ttt_", "ttt_999", "", application.ListingOriginDropshipping},
		{"önek tt_", "tt_999", "", application.ListingOriginDropshipping},
		{"büyük harf YT_", "YT_12345", "", application.ListingOriginDropshipping},
		{"işaret barkodda, sku firma", "KKP-1", "yt_55",
			application.ListingOriginDropshipping},
		// İÇİNDE GEÇEN İŞARET DROPSHIPPING DEĞİL (önceki hatanın kilidi):
		{"ortada yt (ürün adı kodu)", "twist-yt-click", "",
			application.ListingOriginFirma},
		{"YCP_ttt_ ortada, önek değil", "YCP_ttt_7", "",
			application.ListingOriginFirma},
		{"düz sayısal barkod", "", "8690000000001",
			application.ListingOriginFirma},
		{"KKP firma kodu", "KKP-1", "", application.ListingOriginFirma},
		{"YCP öneki firma", "YCP_123", "", application.ListingOriginFirma},
		{"AyıOnluk tarzı kod", "AyiOnluk-10", "", application.ListingOriginFirma},
		{"ikisi de boş", "", "", application.ListingOriginFirma},
	}
	for _, c := range cases {
		if got := application.ListingOrigin(c.sku, c.barkod); got != c.beklenen {
			t.Errorf("%s: ListingOrigin(%q, %q) = %q, %q bekleniyordu",
				c.ad, c.sku, c.barkod, got, c.beklenen)
		}
	}
}
