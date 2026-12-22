// ROL:     DRIVING ADAPTER
//          Ekran testleri. Pencereleri gerçekten kurup ÇİZİLEN sonuca
//          bakıyor.
//
//          NEDEN VAR: uca bakan testler ekranın kendi hatalarını
//          yakalamıyor. Sunucu doğru cevap verirken tabloda boş düğme,
//          dokuz satırlık patlama ya da kayık kolon olabiliyor — bunlar
//          ancak çizilmiş pencereye bakarak görülüyor.
//
//          Ağ YOK: tabloyu dolduran kod isteğin geri çağrımından ayrıldı
//          (ItemEditForm::gecmisiCiz) ve testte elde yazılmış JSON
//          veriliyor. Böylece test sunucuya, jetona ve veriye bağlı
//          olmadan koşuyor.
// KALIP:   -

#include "theme.h"
#include "itemeditform.h"
#include "itemmovementpage.h"
#include "itemrowform.h"
#include "reportpage.h"
#include "stockdocumentpage.h"
#include "itemlistpage.h"
#include "itemgrouppage.h"
#include "itemcontentbox.h"
#include "categorychangebanner.h"
#include "categorydropdown.h"
#include "categorypickerdialog.h"
#include "categorysourcedialog.h"
#include "marketplacecategorydialog.h"
#include "productcategorypage.h"
#include "smartcategorybrowser.h"
#include "productlistingspanel.h"
#include "amblem.h"
#include "gorselkutusu.h"
#include "productlistpage.h"
#include "producteditform.h"
#include "transfertemplatepage.h"
#include "unlinkedlistingspage.h"
#include "itemrowform.h"
#include "platformgrid.h"
#include "platformcredentialpage.h"
#include "apiclient.h"

#include <QApplication>
#include <QEventLoop>
#include <QTcpServer>
#include <QTcpSocket>
#include <QTimer>
#include <QToolButton>
#include <QCheckBox>
#include <QClipboard>
#include <QComboBox>
#include <QDateEdit>
#include <QDialog>
#include <QSignalSpy>
#include <QStackedWidget>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QListWidget>
#include <QMenu>
#include <QRadioButton>
#include <algorithm>
#include <QTabBar>
#include <QTreeWidget>
#include <QTabWidget>
#include <QLayout>
#include <QTableWidget>

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QPushButton>
#include <QTableWidget>
#include <QFile>
#include <QScrollArea>
#include <QTextEdit>
#include <QTextStream>
#include <QtTest/QtTest>

namespace {

// hareket, test için tek bir hareket satırı kurar.
QJsonObject hareket(const QString &id, const QString &tur,
                    const QString &turYazi, const QString &miktar,
                    bool giris)
{
    QJsonObject h;
    h["id"]         = id;
    h["kind"]       = tur;
    h["kind_text"]  = turYazi;
    h["quantity"]   = miktar;
    h["inbound"]    = giris;
    h["unit_name"]  = "Kilogram";
    h["item_name"]  = "1 Adet 27cm Poşet Bobini";
    h["stock_code"] = "BOBIN27";
    h["barcode"]    = "BOBIN27000";
    h["date"]       = "2026-12-10";
    h["created_at"] = "2026-12-10T15:07:00Z";
    h["reversed"]   = false;
    return h;
}

// raporSatiri, test için tek bir üretim raporu satırı kurar.
QJsonObject raporSatiri(const QString &id, const QString &miktar,
                        const QString &yuruyenStok)
{
    QJsonObject r;
    r["id"]            = id;
    r["item_id"]       = "k1";
    r["item_name"]     = "1 Adet 27cm Poşet Bobini";
    r["stock_code"]    = "BOBIN27";
    r["unit_name"]     = "Kilogram";
    r["date"]          = "2026-12-10";
    r["quantity"]      = miktar;
    r["unit_cost"]     = "12.345600";
    r["total_cost"]    = "1234.500000";
    r["running_stock"] = yuruyenStok;
    r["note"]          = "ilk parti";
    r["reversed"]      = false;
    return r;
}

// sevkiyat, test için tek bir kaydedilmiş sevkiyat kurar.
//
// Alan adları sunucunun /catalog/documents yanıtıyla BİREBİR: ekran
// yanlış anahtar okuyorsa test burada patlıyor.
QJsonObject sevkiyat(const QString &id, const QString &tedarikci,
                     const QString &irsaliye, int kalemSayisi,
                     bool geriAlinmis, bool tersFis)
{
    QJsonObject f;
    f["id"]            = id;
    f["kind"]          = "goods_receipt";
    f["kind_text"]     = QString::fromUtf8("mal girişi");
    f["date"]          = "2026-12-12";
    f["supplier_id"]   = "ted-1";
    f["supplier_name"] = tedarikci;
    f["waybill_no"]    = irsaliye;
    f["line_count"]    = kalemSayisi;
    f["reversed"]      = geriAlinmis;
    if (tersFis) f["reverses_document_id"] = "baska-fis";
    return f;
}

// ── Kategori kaynağı yardımcıları (ADR-0044) ──

// kaynakAyari, /catalog/category-source yanıtını kurar.
//
// SEÇENEK METİNLERİ SUNUCUDAN geliyor; test de onları sunucu gibi
// veriyor, ekrandan okumuyor.
QJsonObject kaynakAyari(const QString &mod)
{
    QJsonObject akilli;
    akilli["mode"] = "smart";
    akilli["title"] = QString::fromUtf8("FullEntegre Akıllı Kategori Servisi");
    akilli["description"] = QString::fromUtf8(
        "Ağaç pazaryerinden geliyor ve diğer pazaryerlerinin kategorileri "
        "otomatik eşleniyor. Ağaç düzenlenemiyor.");
    akilli["editable"] = false;

    QJsonObject sistem;
    sistem["mode"] = "system";
    sistem["title"] = QString::fromUtf8("FullEntegre Sistem Kategorisi");
    sistem["description"] = QString::fromUtf8(
        "Kendi kategori ağacını sen kuruyorsun. Pazaryeri eşleşmesi yok.");
    sistem["editable"] = true;

    QJsonArray secenekler;
    secenekler.append(akilli);
    secenekler.append(sistem);

    QJsonObject ayar;
    ayar["mode"] = mod;
    ayar["editable"] = mod == "system";
    ayar["options"] = secenekler;
    return ayar;
}

// kategoriDugumu, seviye yanıtında tek bir kategori satırı.
QJsonObject kategoriDugumu(const QString &kimlik, const QString &ad,
                           int altSayi, int urunSayisi, bool uc)
{
    QJsonObject k;
    k["external_id"] = kimlik;
    k["marketplace"] = "trendyol";
    k["name"] = ad;
    k["path"] = QString::fromUtf8("Temizlik > %1").arg(ad);
    k["leaf"] = uc;
    k["child_count"] = altSayi;
    k["product_count"] = urunSayisi;
    return k;
}

// eslesmeler, uç kategorinin pazaryeri karşılıklarını kurar.
QJsonArray eslesmeler(const QList<QPair<QString, bool>> &liste)
{
    QJsonArray out;
    for (const auto &e : liste) {
        QJsonObject m;
        m["marketplace"] = e.first;
        m["matched"] = e.second;
        if (e.second) {
            m["external_id"] = "x-" + e.first;
            m["name"] = QString::fromUtf8("Karşılık");
            m["path"] = QString::fromUtf8("Kök > Karşılık");
        }
        out.append(m);
    }
    return out;
}

// durumluEslesme, ADR-0046'nın dört çözüm durumundan birini taşıyan tek bir
// eşleşme kurar. hedefAdi boş bırakılırsa hedef kategori yok demektir.
QJsonObject durumluEslesme(const QString &pazaryeri, const QString &durum,
                           const QString &hedefAdi = QString(),
                           const QString &oznitelik = QString(),
                           const QString &uyari = QString())
{
    QJsonObject m;
    m["marketplace"] = pazaryeri;
    m["status"] = durum;
    m["matched"] = !hedefAdi.isEmpty();
    if (!hedefAdi.isEmpty()) {
        m["external_id"] = "x-" + pazaryeri;
        m["name"] = hedefAdi;
        m["path"] = QString::fromUtf8("Kök > ") + hedefAdi;
    }
    if (!oznitelik.isEmpty()) m["required_attribute"] = oznitelik;
    if (!uyari.isEmpty()) m["note"] = uyari;
    return m;
}

// yolAdimi, yol şeridinde bir basamak.
QJsonObject yolAdimi(const QString &kimlik, const QString &ad)
{
    QJsonObject a;
    a["external_id"] = kimlik;
    a["name"] = ad;
    return a;
}

// akilliSeviye, /catalog/category-tree yanıtını kurar.
QJsonObject akilliSeviye(const QJsonArray &kategoriler, const QJsonArray &yol)
{
    QJsonObject s;
    s["mode"] = "smart";
    s["editable"] = false;
    s["marketplace"] = "trendyol";
    s["categories"] = kategoriler;
    s["breadcrumb"] = yol;
    return s;
}

// agacDegisikligi, değişiklik şeridinde tek bir kayıt.
QJsonObject agacDegisikligi(qint64 sira, const QString &tur,
                            const QString &yol, const QString &eskiAd,
                            const QString &yeniAd, int etkilenen)
{
    QJsonObject d;
    d["sequence"] = double(sira);
    d["marketplace"] = "trendyol";
    d["external_id"] = "e" + QString::number(sira);
    d["kind"] = tur;
    d["category_path"] = yol;
    if (!eskiAd.isEmpty()) d["old_name"] = eskiAd;
    if (!yeniAd.isEmpty()) d["new_name"] = yeniAd;
    d["detected_at"] = "2026-12-12T09:00:00Z";
    d["affected_products"] = etkilenen;
    return d;
}

// degisiklikListesi, /catalog/category-tree/changes yanıtını kurar.
QJsonObject degisiklikListesi(const QJsonArray &degisiklikler, qint64 sonSira)
{
    QJsonObject o;
    o["changes"] = degisiklikler;
    o["latest_sequence"] = double(sonSira);
    return o;
}

// ── Kanal kurulumu yardımcıları (change 19) ──
//
// KANAL LİSTESİ VERİDEN: test de sunucu gibi davranıyor ve kanalı
// JSON olarak veriyor. Ekranda kanal adı geçen koşul olsaydı testin
// uydurduğu kanal çizilmezdi.

// kanalKaydi, /connections/platforms satırının kanal karşılığı.
QJsonObject kanalKaydi(const QString &kod, const QString &ad,
                       const QString &renk, bool urunYukleme,
                       bool bagli = true)
{
    QJsonObject k;
    k["channel"] = kod;
    k["label"] = ad;
    if (!renk.isEmpty()) k["color"] = renk;
    k["product_upload"] = urunYukleme;
    // BAĞLI: o pazaryerinde hesabı olan firma var. Bağlı olmayan kanal
    // satırı SÖNÜK açılıyor.
    k["connected"] = bagli;
    return k;
}

// kanalDegeri, ChannelSetupResponse içindeki bir (varyant × kanal)
// satırı.
QJsonObject kanalDegeri(int varyantSira, const QString &kanal,
                        const QString &barkod, const QString &sku,
                        const QString &indirimli)
{
    QJsonObject d;
    d["variant_position"] = varyantSira;
    d["channel"] = kanal;
    d["barcode"] = barkod;
    d["merchant_sku"] = sku;
    d["sale_price"] = indirimli;
    return d;
}

// kanalNotu, bir alanın kanal kuralı yüzünden değiştiğini söyleyen not.
QJsonObject kanalNotu(const QString &alan, const QString &once,
                      const QString &sonra, const QString &sebep)
{
    QJsonObject n;
    n["field"] = alan;
    n["original"] = once;
    n["applied"] = sonra;
    n["reason"] = sebep;
    return n;
}

// kanalOznitelik, kanalın bir öznitelik tanımı.
QJsonObject kanalOznitelik(const QString &kimlik, const QString &ad,
                           bool zorunlu, bool varyantYapan,
                           bool serbestMetin)
{
    QJsonObject o;
    o["id"] = kimlik;
    o["name"] = ad;
    o["required"] = zorunlu;
    o["variant_axis"] = varyantYapan;
    o["allows_custom_value"] = serbestMetin;
    QJsonArray secenekler;
    QJsonObject s1;
    s1["value"] = kimlik + "-1";
    s1["label"] = ad + " A";
    secenekler.append(s1);
    QJsonObject s2;
    s2["value"] = kimlik + "-2";
    s2["label"] = ad + " B";
    secenekler.append(s2);
    o["options"] = secenekler;
    return o;
}

// oznitelikFormu, /catalog/channel-attributes yanıtı.
QJsonObject oznitelikFormu(const QString &kanal, const QJsonArray &zorunlu,
                           const QJsonArray &opsiyonel)
{
    QJsonObject f;
    f["channel"] = kanal;
    f["category_external_id"] = "411";
    f["required"] = zorunlu;
    f["optional"] = opsiyonel;
    f["fetched"] = true;
    return f;
}

// kanalSaticisi, kanal kutusundaki bir satıcı ve şablonları.
QJsonObject kanalSaticisi(const QString &kimlik, const QString &ad,
                          const QStringList &sablonAdlari)
{
    QJsonObject s;
    s["id"] = kimlik;
    s["name"] = ad;
    QJsonArray sablonlar;
    for (int i = 0; i < sablonAdlari.size(); ++i) {
        QJsonObject t;
        t["id"] = kimlik + "-t" + QString::number(i + 1);
        t["name"] = sablonAdlari[i];
        sablonlar.append(t);
    }
    s["templates"] = sablonlar;
    return s;
}

// sablonAlani, aktarım şablonu form şemasında bir alan.
QJsonObject sablonAlani(const QString &anahtar, const QString &etiket,
                        bool zorunlu, const QStringList &secenekler)
{
    QJsonObject f;
    f["key"] = anahtar;
    f["label"] = etiket;
    f["kind"] = secenekler.isEmpty() ? "text" : "select";
    f["required"] = zorunlu;
    f["hint"] = etiket + QString::fromUtf8(" — kanalın istediği alan");
    QJsonArray ops;
    for (const QString &s : secenekler) {
        QJsonObject o;
        o["value"] = s;
        o["label"] = s;
        ops.append(o);
    }
    f["options"] = ops;
    return f;
}

// sablonYaniti, /catalog/transfer-templates yanıtı.
QJsonObject sablonYaniti(const QString &kanal, const QJsonArray &sablonlar,
                         const QJsonArray &sema)
{
    QJsonObject o;
    o["channel"] = kanal;
    o["templates"] = sablonlar;
    o["schema"] = sema;
    return o;
}

// sablonKaydi, listede bir şablon satırı.
QJsonObject sablonKaydi(const QString &kimlik, const QString &ad,
                        const QString &saticiAd,
                        const QJsonObject &alanlar)
{
    QJsonObject t;
    t["id"] = kimlik;
    t["channel"] = "kanal-a";
    t["target_partner_id"] = "sat-1";
    t["target_name"] = saticiAd;
    t["name"] = ad;
    t["fields"] = alanlar;
    return t;
}


// ── Ekran kalitesi ölçerleri ──

// dugmeYazisiSigiyor, düğmenin yazısının kırpılmadığını söyler.
//
// ÖLÇÜ sizeHint: Qt yazının gerektirdiği genişliği oradan söylüyor.
// Gerçek genişlik ondan küçükse yazının sonu kesiliyor.
bool dugmeYazisiSigiyor(QPushButton *d, QString *sebep)
{
    if (!d->isVisibleTo(d->window())) return true;
    if (d->text().trimmed().isEmpty()) return true;
    if (d->sizeHint().width() <= d->width()) return true;
    *sebep = QString("\"%1\": gereken %2 px, verilen %3 px")
                 .arg(d->text()).arg(d->sizeHint().width()).arg(d->width());
    return false;
}

// hoverBloklariAyrisiyor, stil sayfasındaki her :hover bloğunda arka
// plan ile yazı renginin FARKLI olduğunu doğrular.
//
// Aynı olduğunda üzerine gelinen düğmenin yazısı kayboluyor; ekranda
// görülen tam buydu.
bool hoverBloklariAyrisiyor(const QString &qss, QString *sebep)
{
    int i = 0;
    while (true) {
        const int hover = qss.indexOf(":hover", i);
        if (hover < 0) return true;
        const int ac = qss.indexOf('{', hover);
        const int kapa = qss.indexOf('}', ac + 1);
        if (ac < 0 || kapa < 0) return true;
        const QString blok = qss.mid(ac + 1, kapa - ac - 1);
        i = kapa + 1;

        auto deger = [&blok](const QString &ad) -> QString {
            const int p = blok.indexOf(ad + ":");
            if (p < 0) return QString();
            const int son = blok.indexOf(';', p);
            return blok.mid(p + ad.size() + 1,
                            (son < 0 ? blok.size() : son) - p - ad.size() - 1)
                       .trimmed();
        };

        const QString zemin = deger("background");
        if (zemin.isEmpty()) continue;
        const QString yazi = deger("color");
        if (yazi.isEmpty()) {
            *sebep = QString("hover bloğu zemini değiştiriyor ama yazı "
                             "rengini söylemiyor: %1").arg(blok.simplified());
            return false;
        }
        if (zemin.compare(yazi, Qt::CaseInsensitive) == 0) {
            *sebep = QString("hover zemini ve yazı rengi aynı: %1")
                         .arg(zemin);
            return false;
        }
    }
}

// kolonlarSayfayiYemiyor, hiçbir kolonun tablonun verilen oranından
// geniş olmadığını söyler.
bool kolonlarSayfayiYemiyor(QTableWidget *t, double oran, QString *sebep)
{
    const int genislik = t->viewport()->width();
    if (genislik <= 0) return true;
    for (int k = 0; k < t->columnCount(); ++k) {
        const int w = t->columnWidth(k);
        if (w <= genislik * oran) continue;
        *sebep = QString("%1. kolon %2 px — tablonun %3 px'inin %4%'ini "
                         "geçiyor")
                     .arg(k).arg(w).arg(genislik).arg(int(oran * 100));
        return false;
    }
    return true;
}

} // namespace

// EkranTestleri, kalem ekranının hareket defterini sınar.
class EkranTestleri : public QObject
{
    Q_OBJECT

private slots:
    // initTestCase, uygulamanın fontunu yükler.
    //
    // EKRAN GÖRÜNTÜSÜ KULLANICININ GÖRDÜĞÜNÜ ANLATMALI: font
    // yüklenmeden alınan görüntüde bütün yazılar kutu olarak çıkıyordu
    // ve ölçüler başka bir fontun ölçüleriydi.
    // initTestCase, uygulamanın fontunu VE GENEL STİL SAYFASINI yükler.
    //
    // STİL SAYFASI DA YÜKLENİYOR: testler stilsiz çalışırken üretimde
    // genel stilin ezdiği bir kural ekranı bozuyor ve hiçbir test
    // görmüyordu. main.cpp ne yüklüyorsa burada da o yükleniyor.
    void initTestCase()
    {
        Theme::fontlariYukle();
        qApp->setStyleSheet(Theme::globalStyle() + Theme::headerStyle() +
                            Theme::sidebarStyle() + Theme::contentStyle() +
                            Theme::loginStyle());
    }

    void init();
    void cleanup();

    void acilisSatirindaGeriAlDugmesiYok();
    void normalSatirdaUcDugmeDeVarVeYazilariDolu();
    void tersKayitSatirindaDugmeYok();
    void satirSayisiVerilenKadar();
    void tarihHucresiSevkiyatVeSaatTasiyor();
    void girisVeCikisAyriSekmelerde();
    void varOlanKalemdeGecmisSekmesiGorunuyor();
    void gomuluAsilKalemFormundaKendiDugmesiYok();
    void gecmisSekmesiSayfayiDolduruyor();

    void girisTuruVarsayilaniTedarik();
    void receteUyarisiYalnizUretimdeGorunuyor();

    void uretimRaporuPersonelSuzgeciTasiyor();
    void tedarikRaporuPersonelSuzgeciTasimiyor();
    void uretimRaporundaMiktarDuzenlenemiyor();
    void raporKolonBasliklariKirpilmiyor();
    void raporHucreleriKolonAltindaOrtali();
    void raporGuncelStokIkiBasamaga_kisaliyor();
    void raporIslemlerSutunundaDolu_detayDugmesiVar();
    void raporTarihKutularindaTakvimVar();
    void raporBosDurumdaYerlesimBozulmuyor();

    void sevkiyatSekmesindeTekSuzgecKartiVar();
    void sevkiyatTablosuSayfayiDolduruyor();
    void sevkiyatSatiriKolonlariDoldurVeOrtali();
    void sevkiyatIslemDugmeleriKirpilmiyor();
    void geriAlinmisSevkiyattaGeriAlPasif();
    void sevkiyatSuzgeciSatirlariGizliyor();

    void kalemFormuDortTuruSirasiylaGosteriyor();
    void alSatSecilinceReceteKutusuDuruyor();
    void kalemListesiSuzgecKartiSiraliDuruyor();
    void anaKalemListesiTurSuzgeciTasiyor();
    void satirFormuAcikkenTekDugmeSeridiVar();

    void urunListesiKolonlariVeStokIpucu();
    void urunListesiKisitlayanKalemiYaziyor();
    void urunFormuZorunluAlanlariIsaretliyor();
    void urunFormuTekSeritVeSistemeEkleDiyor();
    void urunKategoriAgaciCiziliyor();
    void urunListesiBosDurumdaYerlesimBozulmuyor();
    void kategoriAgaciBosDurumdaYerlesimBozulmuyor();
    void urunListesiDoluykenTabloYeriAliyor();
    void urunFormuGenelBilgilerIkiKolonDuruyor();
    void urunFormuEtiketVeGorselleriTasiyor();

    void kategoriAyarlariDugmesiSeridinSagindaDuruyor();
    void geriDugmesiSayfaBasliginingUstunde();
    void akilliModdaDuzenlemeSeridiGizli();
    void bildirimPenceresiDortPazaryeriGosteriyor();
    void bildirimPenceresiCekilemeyeniAyriYaziyor();
    void bildirimPenceresiEslestirmeUyarisiniGosteriyor();
    void kaynakSecimPenceresiIkiSecenekGosteriyor();
    void kaynakDegisinceSayfaYenidenCiziliyor();
    void sistemModundaDuzenlemeAcikAkilliModdaKapali();
    void akilliKategoriBosDurumdaYerlesimBozulmuyor();
    void akilliAramaSonucsuzkenYaziGosteriyor();
    void akilliUstSeviyeKolonlariVePasifIslem();
    void akilliUcSeviyedeEslesmeKolonuGeliyor();
    void eslesmeKolonuDortDurumuAyriCiziyor();
    void eslesmeKolonuVarsayilandaBeklenenOznitelikYaziyor();
    void eslesmeKolonuUyariyiHemHucredeHemIpucundaGosteriyor();
    void eslesmeKolonuDurumsuzYanitiKirilmadanCiziyor();
    void akilliSeviyeGezinmeIniyorVeCikiyor();
    void akilliKaynakKapandigindaHataGoruluyor();
    void degisiklikSeridiUcTuruAyriGosteriyor();
    void degisiklikSeridiEtkilenenUrunSayisiniYaziyor();
    void seritOkunduktanSonraGelmiyor();
    void okunmamisDegisiklikYokkenSeritCizilmiyor();
    void urunFormuAkilliModdaSecDugmesiGosteriyor();
    void urunFormuKosulluKategoridePeklenenOznitelikYaziyor();
    void urunFormuKesinKategorideUyariSatiriGizli();
    void kategoriSecmePenceresiUstKategoriyiReddediyor();

    // ── Tekil Ürün Ekle: varyant, kanal ve kalite (change 19) ──
    void urunFormuDortBolumuSirasiylaGosteriyor();
    void urunFormuKalemBaginiVaryantaYaziyor();
    void urunFormuVaryantKimliginiGeriGonderiyor();
    void urunFormuYeniVaryantEklenincaOncekiniKapatiyor();
    void urunFormuVaryantEtiketiniGonderiyor();
    void urunFormuBarkodVeFiyatiVaryantaTasidi();
    void urunFormuKanalSatirlariniUretiyor();
    void urunFormuKanalKolonlariniHizaliyor();
    void urunFormuPazaryeriKategorisiniEslesmedenSeciyor();
    void urunFormuPazaryeriKategoriAgaciniAciyor();
    void urunFormuPazaryeriOzellikleriniGetiriyor();
    void urunFormuOznitelikleriVaryantaGoreGrupluyor();
    void urunFormuKanalRenginiVeridenAliyor();
    void urunFormuElleYazilaniKoruyor();
    void urunFormuMenudenAcilincaFirmayiKendiCozuyor();
    void urunFormuPazaryeriSaticilariniKutularaYaziyor();
    void urunFormuAcilisZinciriSaticilariGetiriyor();
    void urunFormuSahipKutusunaFirmalariKoyuyor();
    void urunFormuYarimKalanFormuSilmiyor();
    void urunFormuKargoPlatformunuListelemiyor();
    void urunFormuDegisenAlaninYaninaBilgiSimgesiKoyuyor();
    void urunFormuTuretilmisDegeriSunucudanAliyor();
    void urunFormuFirmaOkunamayincaSebebiYaziyor();
    void urunFormuKanalNotlariniGosteriyor();
    void urunFormuOpsiyonelBolumuKapaliGeliyor();
    void urunFormuVaryantBasinaOznitelikSoruyor();
    void urunFormuSablonsuzSaticiyiUyariyor();
    void urunFormuDesteksizKanaliGizliyor();
    void urunFormuBarkodKatalogUyarisiniYaziyor();
    void urunFormuEksikleriTekSatirdaTopluyor();
    void urunFormuDugmeYazilariKirpilmiyor();
    void urunFormuKalemKolonlariSayfayiYemiyor();
    void urunFormuHoverYazisiOkunurKaliyor();
    void kategoriPaneliSatirlaraKategoriAdiYaziyor();
    void kategoriPaneliAcilincaKokSeviyeyiYaziyor();
    void urunFormuKatlamaOkuBaslikHizasinda();
    void urunFormuKanalKurallariniSunucudanAliyor();

    // ── Pazaryeri ilanları (change 20) ──
    void urunSatiriTekVaryantliKutulariDoldurdu();
    void urunSatiriCokVaryantliKutuKoymuyor();
    void urunSatiriOkIlanBolumunuAciyor();
    void urunSatiriIlanliUrunuBastanSonaBoyuyor();
    void urunGorseliDortKosesiYuvarlak();
    void urunSatirindakiGorselHucreyeSigiyor();
    void urunDetayiKipiAlanlariKilitliyor();
    void urunDetayiKipiVaryantiKilitliyor();
    void urunDetayiSatistaOlmayaniKapatiyor();
    void pazaryeriAmblemleriAciliyor();
    void ilanBolumuGorunenAlanaSigiyor();
    void urunSatiriKutulariSutunaSigiyor();
    void urunListesiYenidenCizilincecAcikSatirKapaniyor();
    void ilanPaneliTekVaryantliUrunuBasliksizCiziyor();
    void ilanPaneliCokVaryantliUrunuVaryantaBoluyor();
    void ilanPaneliEtiketsizVaryantaSiraYaziyor();
    void ilanPaneliTopluGuncellemeTiksiziAtliyor();
    void ilanPaneliBosAlanOtekiniSifirlamiyor();
    void ilanPaneliOnaySurecindeKutulariKapatiyor();
    void ilanPaneliTekSaticiyiAcikTutuyor();
    void ilanPaneliUzunBasligiSutunaSigdiriyor();
    void ilanPaneliHamStatuyuOlduguGibiYaziyor();
    void ilanPaneliBosListedeYaziGosteriyor();
    void ilanPaneliGonderimDurumunuHedefBasinaYaziyor();
    void baglanmamisIlanlarKolonlariVeBosDurumu();
    void pazaryeriUrunleriKodHucresiTiklayincaKopyaKutusuAcar();
    void pazaryeriUrunleriKenariDogrulanmisKanallariGosteriyor();
    void pazaryeriUrunleriIstegiFirmaVeMagazayiAyiriyor();
    void pazaryeriUrunleriFirmasizIstekAtmiyor();
    void pazaryeriUrunleriGecKalmisYanitiYutuyor();
    void pazaryeriUrunleriMenseSegmentleri();
    void pazaryeriUrunleriCanliTazeleTetikleniyor();
    void pazaryeriUrunleriSecimIkinciTiklamadaKalkmiyor();
    void pazaryeriUrunleriSebepSuzgeciSebepliKovadaCikiyor();
    void pazaryeriUrunleriSebepSuzgeciDuzListedeYerinde();
    void pazaryeriUrunleriKovalariSunucudanCiziyor();
    void pazaryeriUrunleriEtiketliGrupKutuVeBilgiDugmesiyleCiziliyor();
    void pazaryeriUrunleriAltKovalariUstSecilinceAciyor();
    void pazaryeriUrunleriSuzgeciGrupAnahtariylaGonderiyor();
    void pazaryeriUrunleriSebepKutusuYalnizSebepGelinceGorunuyor();
    void pazaryeriUrunleriIkiSebepBirlikteIstegeGiriyor();
    void pazaryeriUrunleriBagliVeBagsizSatiriAyriCiziyor();
    void pazaryeriUrunleriKapaliIslemPasifVeSebebiIpucunda();
    void pazaryeriUrunleriUydurmaKanaliDaCiziyor();
    void pazaryeriUrunleriHatayiOzetliyorVeKovalariBirakiyor();
    void pazaryeriUrunleriSatirKutulariHucreyeSigiyor();
    void pazaryeriUrunleriDugmeleriCakismiyor();
    void pazaryeriUrunleriKovalariYenilemedeKaymiyor();

    // ── Aktarım Şablonları (change 19) ──
    void sablonFormuAlanlariKanaldanAliyor();
    void sablonFormuSaticisizKaydiReddediyor();
    void sablonFormuIlkSaticiyiSeciyor();
    void sablonFormuSemadaOlmayanAnahtarGondermiyor();
    void sablonKaydettiktenSonraFormBosaliyor();
    void sablonSayfasiKimligiKendiCozuyor();
    void sablonListesiKolonlariVeDugmeleriDuruyor();
    void sablonListesiBosDurumdaYaziGosteriyor();

    // Pazaryeri API bağlantısı: Müşteri Ekle ve Müşteri Detayı
    void apiBilgileriFormaGeriGeliyor();
    void kayitliApiBilgileriMaskeliGeliyor();
    void kaydetVeBaglanDugmesiHerKipteAyniYaziyor();
    void baglantiHatasiMusteriKaydiniEngellemiyor();
    void baglantiBasarisiSunucununMetniyleYaziliyor();
    void dokunulmamisAlanTekrarGonderilmiyor();

    // Sunucu adresi ve jeton güvenliği.
    void sunucuAdresiDenetimi_data();
    void sunucuAdresiDenetimi();
    void reddedilenAdresKurulmuyor();
    void yenilemeYeniRefreshJetonunuAliyor();
    void cikisGovdesiRefreshJetonunuTasiyor();
    void topluSiparisIstegiParcalaniyor();

    void zzGorselYakala();

private:
    ApiClient *m_api = nullptr;
    ItemEditForm *m_form = nullptr;
};

void EkranTestleri::init()
{
    m_api = new ApiClient;
    // Form DÜZELTME kipinde açılıyor: hareket defteri yalnız orada var.
    // Ağ isteği düşüyor ve düşmesi önemli değil — tabloyu testin kendisi
    // dolduruyor.
    m_form = ItemEditForm::duzelt(m_api, "satici-1", "kalem-1");
}

void EkranTestleri::cleanup()
{
    delete m_form;
    m_form = nullptr;
    delete m_api;
    m_api = nullptr;
}

// Açılış defterin başlangıç noktası: geri alınamıyor, düzeltilemiyor.
void EkranTestleri::acilisSatirindaGeriAlDugmesiYok()
{
    QJsonArray liste;
    liste.append(hareket("h1", "opening", "Açılış", "32", true));
    m_form->gecmisiCiz(liste);

    QTableWidget *tablo = m_form->gecmisTablosu();
    QVERIFY(tablo != nullptr);
    QCOMPARE(tablo->rowCount(), 1);

    // İşlemler hücresinde düğme OLMAMALI.
    QWidget *islem = tablo->cellWidget(0, tablo->columnCount() - 1);
    QVERIFY(islem != nullptr);
    QCOMPARE(islem->findChildren<QPushButton *>().size(), 0);

    // Detay düğmesi yine duruyor: açılış da okunabiliyor.
    QWidget *detay = tablo->cellWidget(0, tablo->columnCount() - 2);
    QVERIFY(detay != nullptr);
}

// Düzelt ve Geri Al YAZILARIYLA birlikte duruyor.
//
// Boş düğme kutuları tam burada kaçmıştı: renk geliyordu, yazı gelmiyordu.
void EkranTestleri::normalSatirdaUcDugmeDeVarVeYazilariDolu()
{
    QJsonArray liste;
    liste.append(hareket("h1", "goods_receipt", "Mal Girişi", "100", true));
    m_form->gecmisiCiz(liste);

    QTableWidget *tablo = m_form->gecmisTablosu();
    QWidget *islem = tablo->cellWidget(0, tablo->columnCount() - 1);
    QVERIFY(islem != nullptr);

    const auto dugmeler = islem->findChildren<QPushButton *>();
    QCOMPARE(dugmeler.size(), 2);
    for (QPushButton *d : dugmeler) {
        QVERIFY2(!d->text().trimmed().isEmpty(),
                 "satır düğmesinin yazısı boş");
        QVERIFY2(d->sizeHint().width() > 40,
                 "satır düğmesi yazısını sığdıramayacak kadar dar");
    }

    QWidget *detay = tablo->cellWidget(0, tablo->columnCount() - 2);
    auto *detayBtn = qobject_cast<QPushButton *>(detay);
    QVERIFY(detayBtn != nullptr);
    QVERIFY(!detayBtn->text().trimmed().isEmpty());
}

// Ters kayıt satırı kapatılamıyor: ikinci kez geri alınacak bir şey yok.
void EkranTestleri::tersKayitSatirindaDugmeYok()
{
    QJsonObject ters = hareket("h2", "reversal", "Ters Kayıt", "100", false);
    ters["reverses_movement_id"] = "h1";

    QJsonArray liste;
    liste.append(ters);
    // Ters kayıt bir ÇIKIŞ: giriş sekmesinde görünmüyor.
    m_form->findChild<QTabBar *>("gecmisYon")->setCurrentIndex(1);
    m_form->gecmisiCiz(liste);

    QTableWidget *tablo = m_form->gecmisTablosu();
    QWidget *islem = tablo->cellWidget(0, tablo->columnCount() - 1);
    QCOMPARE(islem->findChildren<QPushButton *>().size(), 0);
}

// Tabloda VERİLEN kadar satır oluyor, fazlası değil.
//
// "Geri al dedim, dokuz satır çıktı" hatası bu sınırın olmamasından
// değil ekranın süzgeci kendiliğinden açmasından geliyordu; test yine de
// satır sayısını sabitliyor.
void EkranTestleri::satirSayisiVerilenKadar()
{
    QJsonArray liste;
    liste.append(hareket("h1", "opening", "Açılış", "32", true));
    liste.append(hareket("h2", "goods_receipt", "Mal Girişi", "333", true));
    m_form->gecmisiCiz(liste);
    QCOMPARE(m_form->gecmisTablosu()->rowCount(), 2);

    // Yeniden çizince eskiler birikmiyor.
    m_form->gecmisiCiz(liste);
    QCOMPARE(m_form->gecmisTablosu()->rowCount(), 2);
}

// Tarih hücresi İKİ ayrı zamanı taşıyor: sevkiyat günü ve kayıt saati.
void EkranTestleri::tarihHucresiSevkiyatVeSaatTasiyor()
{
    QJsonArray liste;
    liste.append(hareket("h1", "goods_receipt", "Mal Girişi", "100", true));
    m_form->gecmisiCiz(liste);

    QTableWidget *tablo = m_form->gecmisTablosu();
    QTableWidgetItem *hucre = tablo->item(0, tablo->columnCount() - 3);
    QVERIFY(hucre != nullptr);
    QVERIFY2(hucre->text().contains("10.12.2026"),
             "sevkiyat tarihi hücrede yok");
    QVERIFY2(hucre->text().contains(":"),
             "kayıt saati hücrede yok");
    QVERIFY2(!hucre->toolTip().isEmpty(),
             "tarih hücresinin ipucu boş");
}

// Giriş türünün VARSAYILANI tedarik.
//
// Reçetenin varlığından üretim çıkarmak yanlıştı: bir kalemin reçetesi
// olması onu her girişte ÜRETTİĞİMİZ anlamına gelmiyor. Sorulmadan
// kimsenin bileşeni eksilmiyor.
void EkranTestleri::girisTuruVarsayilaniTedarik()
{
    ApiClient api;
    ItemMovementPage sayfa(&api);
    sayfa.ac("kalem-1", "satici-1", true);

    QComboBox *tur = sayfa.findChild<QComboBox *>();
    QVERIFY(tur != nullptr);

    // Giriş türü kutusunu adıyla değil, değerleriyle buluyoruz: sayfadaki
    // ilk açılır kutu bu.
    bool bulundu = false;
    for (QComboBox *k : sayfa.findChildren<QComboBox *>()) {
        if (k->findData("production") >= 0) {
            QCOMPARE(k->currentData().toString(), QString("supply"));
            bulundu = true;
            break;
        }
    }
    QVERIFY2(bulundu, "giriş türü kutusu bulunamadı");
}

// Bileşen uyarısı YALNIZ üretim seçiliyken görünüyor.
void EkranTestleri::receteUyarisiYalnizUretimdeGorunuyor()
{
    ApiClient api;
    ItemMovementPage sayfa(&api);
    sayfa.ac("kalem-1", "satici-1", true);
    sayfa.show();

    QWidget *uyari = sayfa.findChild<QWidget *>("uyariKart");
    QVERIFY(uyari != nullptr);
    // Reçete bilgisi gelmeden uyarı GÖRÜNMÜYOR.
    QVERIFY2(uyari->isHidden(), "uyarı tedarikte de görünüyor");
}

// Üretim raporunda ÜRETİM PERSONELİ süzgeci var.
void EkranTestleri::uretimRaporuPersonelSuzgeciTasiyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);

    bool bulundu = false;
    for (QComboBox *k : sayfa.findChildren<QComboBox *>()) {
        for (int i = 0; i < k->count(); ++i) {
            if (k->itemText(i).contains(QString::fromUtf8("personel"))) {
                bulundu = true;
            }
        }
    }
    QVERIFY2(bulundu, "üretim raporunda personel süzgeci yok");
}

// Tedarik raporunda personel süzgeci YOK: tedarikte üreten kimse yok.
void EkranTestleri::tedarikRaporuPersonelSuzgeciTasimiyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Tedarik);

    for (QComboBox *k : sayfa.findChildren<QComboBox *>()) {
        for (int i = 0; i < k->count(); ++i) {
            QVERIFY2(!k->itemText(i).contains(QString::fromUtf8("personel")),
                     "tedarik raporunda personel süzgeci var");
        }
    }
}

// Üretim raporunda MİKTAR düzenlenemiyor, maliyet düzenlenebiliyor.
//
// Miktar defterdeki hareketin konusu: rapordan değiştirilse kayıt ile
// hareketler ayrışır ve bakiye sessizce yanlış kalır.
void EkranTestleri::uretimRaporundaMiktarDuzenlenemiyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);

    QTableWidget *tablo = sayfa.findChild<QTableWidget *>("raporTablo");
    QVERIFY(tablo != nullptr);
    QCOMPARE(tablo->columnCount(), 12);

    // Tablo satırı testten doldurulamıyor (sunucudan geliyor); burada
    // sınanan şey tablonun DÜZENLEME KİPİ: çift tıklamayla düzeltmeye
    // açık, ama hangi hücrenin açık olduğunu satır çizilirken hücrenin
    // kendi bayrağı söylüyor.
    QVERIFY(tablo->editTriggers() & QAbstractItemView::DoubleClicked);

    // Tedarik raporunda hiçbir hücre düzenlenemiyor.
    ReportPage tedarik(&api, ReportPage::Tur::Tedarik);
    QTableWidget *tt = tedarik.findChild<QTableWidget *>("raporTablo");
    QVERIFY(tt != nullptr);
    QCOMPARE(tt->editTriggers(), QAbstractItemView::NoEditTriggers);
}

// Kolon BAŞLIKLARI kırpılmıyor.
//
// Elle verilen sabit genişlikte "Üretim maliyeti" ekranda "İretim
// maliyet" diye görünüyordu: başlığın ilk ve son harfi kayboluyor ve
// kullanıcı kolonun ne olduğunu okuyamıyordu.
void EkranTestleri::raporKolonBasliklariKirpilmiyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);
    sayfa.resize(1500, 800);
    sayfa.show();
    // Offscreen eklenti yerleşimi kendiliğinden hesaplamıyor: kolon
    // genişlikleri ancak düzen çalıştıktan sonra gerçek değerini alıyor.
    sayfa.layout()->activate();
    QCoreApplication::processEvents();

    QJsonArray liste;
    liste.append(raporSatiri("u1", "18000.000000", "44.000000"));
    sayfa.satirlariCiz(liste);

    QTableWidget *tablo = sayfa.tablo();
    QVERIFY(tablo != nullptr);
    QHeaderView *basliklar = tablo->horizontalHeader();
    const QFontMetrics fm(basliklar->font());

    for (int k = 0; k < tablo->columnCount(); ++k) {
        const QString yazi = tablo->horizontalHeaderItem(k)->text();
        const int gerekli = fm.horizontalAdvance(yazi);
        QVERIFY2(basliklar->sectionSize(k) >= gerekli,
                 qPrintable(QString("kolon %1 (%2) kırpılıyor: %3 px yer, "
                                    "%4 px yazı")
                                .arg(k).arg(yazi)
                                .arg(basliklar->sectionSize(k))
                                .arg(gerekli)));
    }
}

// Hücre verisi kolonun ALTINDA ortalı duruyor.
//
// Başlık ortada, sayı sağda durunca kullanıcı hangi sayının hangi
// kolona ait olduğunu göz kararıyla bulamıyordu. Uzun metin kolonları
// (kalem adı, not) solda kalıyor: ortalanmış paragraf okunmuyor.
void EkranTestleri::raporHucreleriKolonAltindaOrtali()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);

    QJsonArray liste;
    liste.append(raporSatiri("u1", "18000.000000", "44.000000"));
    sayfa.satirlariCiz(liste);

    QTableWidget *tablo = sayfa.tablo();
    // Sevkiyat no en başta; kalem adı ve not SOLDA, ötekiler ortada.
    const int kalem = 2, not_ = 9;
    for (int k = 0; k < tablo->columnCount(); ++k) {
        QTableWidgetItem *h = tablo->item(0, k);
        if (!h) continue; // İşlemler kolonunda hücre widget'ı var.
        const int yatay = h->textAlignment() & Qt::AlignHorizontal_Mask;
        if (k == kalem || k == not_) {
            QCOMPARE(yatay, int(Qt::AlignLeft));
        } else {
            QCOMPARE(yatay, int(Qt::AlignHCenter));
        }
    }

    // Başlık da aynı yerde: veriyi ortalayıp başlığı solda bırakmak
    // "sütunla satır uyuşmuyor" görüntüsünün kendisi.
    QCOMPARE(int(tablo->horizontalHeader()->defaultAlignment() &
                 Qt::AlignHorizontal_Mask), int(Qt::AlignHCenter));
}

// Sayılar iki ondalığa kısalıyor.
//
// Sunucu "44.000000" yazıyor; kolonu şişiren altı sıfır bilgi
// taşımıyor. Dördüncü basamakta yuvarlanıyor, kırpılmıyor.
void EkranTestleri::raporGuncelStokIkiBasamaga_kisaliyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);

    QJsonArray liste;
    liste.append(raporSatiri("u1", "18000.000000", "44.000000"));
    liste.append(raporSatiri("u2", "12.500000", "1250.456700"));
    sayfa.satirlariCiz(liste);

    QTableWidget *tablo = sayfa.tablo();
    const int miktar = 4, maliyet = 6, toplam = 7, stok = 8;

    QCOMPARE(tablo->item(0, stok)->text(), QString("44"));
    QCOMPARE(tablo->item(0, miktar)->text(), QString("18000"));
    QCOMPARE(tablo->item(1, stok)->text(), QString("1250.46"));
    QCOMPARE(tablo->item(1, miktar)->text(), QString("12.5"));
    QCOMPARE(tablo->item(0, maliyet)->text(), QString("12.35"));
    QCOMPARE(tablo->item(0, toplam)->text(), QString("1234.5"));
}

// İŞLEMLER kolonunda DOLU bir "Detayı Gör" düğmesi var.
//
// Hareket geçmişinde bu düğmeler bir kez BOŞ çizilmişti: tablonun
// hücre dolgusu düğmeden yer yiyordu. Test düğmenin yazısına ve
// genişliğine bakıyor.
void EkranTestleri::raporIslemlerSutunundaDolu_detayDugmesiVar()
{
    for (ReportPage::Tur tur : {ReportPage::Tur::Uretim,
                                ReportPage::Tur::Tedarik}) {
        ApiClient api;
        ReportPage sayfa(&api, tur);
        sayfa.resize(1500, 800);
        sayfa.show();
        sayfa.layout()->activate();
        QCoreApplication::processEvents();

        QJsonArray liste;
        liste.append(raporSatiri("u1", "18000.000000", "44.000000"));
        sayfa.satirlariCiz(liste);

        QWidget *kap = sayfa.tablo()->cellWidget(0, 11);
        QVERIFY2(kap != nullptr, "İşlemler kolonunda düğme yok");
        QPushButton *detay = kap->findChild<QPushButton *>();
        QVERIFY2(detay != nullptr, "Detayı Gör düğmesi yok");
        QVERIFY2(!detay->text().trimmed().isEmpty(),
                 "Detayı Gör düğmesinin yazısı boş");
        QVERIFY2(detay->sizeHint().width() > 0, "düğme sıfır genişlikte");
        QVERIFY2(sayfa.tablo()->columnWidth(11) >= detay->sizeHint().width(),
                 "İşlemler kolonu düğmeyi kırpıyor");
    }
}

// Tarih kutularının TAKVİMİ var.
//
// Kutuya elle yazmak da sürüyor: takvim eklendi diye klavye kapanmıyor.
void EkranTestleri::raporTarihKutularindaTakvimVar()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);

    const QList<QDateEdit *> kutular = sayfa.findChildren<QDateEdit *>();
    QCOMPARE(kutular.size(), 2);
    for (QDateEdit *k : kutular) {
        QVERIFY2(k->calendarPopup(), "tarih kutusunda takvim kapalı");
        QVERIFY2(k->calendarWidget() != nullptr, "takvim kurulmamış");
        QVERIFY2(!k->isReadOnly(), "tarih kutusuna elle yazılamıyor");
    }
}

// BOŞ RAPORDA YERLEŞİM BOZULMUYOR.
//
// Tablo gizlendiğinde artan yeri kimse almazsa en alttaki toplam şeridi
// yutuyor ve bir karış yükseliyor; sayfa bambaşka bir şeye benziyor.
// "Kayıt yok" yazısı tablonun yerini ve esnekliğini devralmak zorunda.
void EkranTestleri::raporBosDurumdaYerlesimBozulmuyor()
{
    ApiClient api;
    ReportPage sayfa(&api, ReportPage::Tur::Uretim);
    sayfa.resize(1500, 900);
    sayfa.show();
    sayfa.layout()->activate();
    QCoreApplication::processEvents();

    // Önce dolu, sonra boş: geçiş de sınanıyor.
    QJsonArray dolu;
    dolu.append(raporSatiri("u1", "18000.000000", "44.000000"));
    sayfa.satirlariCiz(dolu);
    sayfa.layout()->activate();
    QCoreApplication::processEvents();
    const int doluSerit = sayfa.findChild<QLabel *>("toplamSerit")->height();

    sayfa.satirlariCiz(QJsonArray());
    sayfa.layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!sayfa.tablo()->isVisible(), "boş raporda tablo gizlenmeli");
    QLabel *bos = sayfa.findChild<QLabel *>("raporBos");
    QVERIFY2(bos != nullptr && bos->isVisible(), "kayıt yok yazısı yok");

    QLabel *serit = sayfa.findChild<QLabel *>("toplamSerit");
    QVERIFY2(serit->height() <= doluSerit,
             qPrintable(QString("boş raporda toplam şeridi büyüdü: "
                                "%1 px -> %2 px")
                            .arg(doluSerit).arg(serit->height())));

    // Boşluğu "kayıt yok" yazısı dolduruyor: sayfanın büyük kısmı onun.
    QVERIFY2(bos->height() > serit->height(),
             "kayıt yok yazısı tablonun yerini almamış");
}

// GİRİŞ VE ÇIKIŞ AYRI SEKMELERDE.
//
// Tek listede art arda dizildiklerinde "bu kalemden ne çıkmış" sorusu
// göz taramasıyla cevaplanamıyor; defter büyüdükçe daha da zorlaşıyor.
void EkranTestleri::girisVeCikisAyriSekmelerde()
{
    QJsonArray liste;
    liste.append(hareket("h1", "opening", "Açılış", "32", true));
    liste.append(hareket("h2", "goods_receipt", "Mal Girişi", "100", true));
    liste.append(hareket("h3", "issue", "Stok Çıkışı", "5", false));

    QTabBar *yon = m_form->findChild<QTabBar *>("gecmisYon");
    QVERIFY2(yon != nullptr, "yön sekmeleri yok");
    QCOMPARE(yon->count(), 2);

    // Varsayılan sekme GİRİŞ: iki giriş satırı, çıkış yok.
    QCOMPARE(yon->currentIndex(), 0);
    m_form->gecmisiCiz(liste);
    QCOMPARE(m_form->gecmisTablosu()->rowCount(), 2);

    // ÇIKIŞ sekmesi: yalnız çıkış satırı. Sekme değişimi listeyi
    // kendiliğinden yeniden çiziyor; ikinci istek atılmıyor.
    yon->setCurrentIndex(1);
    QCOMPARE(m_form->gecmisTablosu()->rowCount(), 1);
    QCOMPARE(m_form->gecmisTablosu()->item(0, 0)->text(),
             QString::fromUtf8("Stok Çıkışı"));
}

// VAR OLAN KALEMDE HAREKET GEÇMİŞİ SEKMESİ GÖRÜNÜYOR.
//
// Sekmeler kurucu içinde kuruluyor ve o an kalem kimliği henüz boş;
// görünürlük yalnız orada ayarlanırsa sekme var olan kalemde de gizli
// kalıyor. Canlıda olan buydu: sayfa açılıyor, sekme hiç çıkmıyordu.
void EkranTestleri::varOlanKalemdeGecmisSekmesiGorunuyor()
{
    ApiClient api;

    // YENİ kalem: geçmiş sekmesi yok, çünkü hareketi olamaz.
    auto *yeni = new ItemEditForm(&api, "s1", {});
    QTabWidget *yeniSekme = yeni->findChild<QTabWidget *>("kalemSekmeleri");
    QVERIFY2(yeniSekme != nullptr, "sekmeler kurulmamış");
    QCOMPARE(yeniSekme->count(), 2);
    QVERIFY2(!yeniSekme->isTabVisible(1),
             "yeni kalemde geçmiş sekmesi görünmemeli");
    delete yeni;

    // VAR OLAN kalem: sekme görünür.
    auto *duzelt = ItemEditForm::duzelt(&api, "s1", "k1");
    QTabWidget *sekme = duzelt->findChild<QTabWidget *>("kalemSekmeleri");
    QVERIFY2(sekme != nullptr, "sekmeler kurulmamış");
    QVERIFY2(sekme->isTabVisible(1),
             "var olan kalemde hareket geçmişi sekmesi görünmüyor");
    QCOMPARE(sekme->tabText(1), QString::fromUtf8("Hareket Geçmişi"));
    delete duzelt;
}

// GÖMÜLÜ ASIL KALEM FORMUNUN KENDİ DÜĞMESİ YOK.
//
// Sayfanın en altındaki İptal/Güncelle bu formdaki her şeyi de
// kaydediyor. İki düğme şeridi aynı ekranda durunca kullanıcı hangisinin
// neyi kaydettiğini bilemiyordu.
void EkranTestleri::gomuluAsilKalemFormundaKendiDugmesiYok()
{
    ApiClient api;
    auto *sayfa = ItemEditForm::duzelt(&api, "s1", "k1");

    ItemRowForm *gomulu = sayfa->findChild<ItemRowForm *>();
    QVERIFY2(gomulu != nullptr, "asıl kalem formu yok");
    for (QPushButton *b : gomulu->findChildren<QPushButton *>()) {
        const QString yazi = b->text();
        QVERIFY2(yazi != QString::fromUtf8("Kalemi Güncelle") &&
                     yazi != QString::fromUtf8("Kalemi Ekle") ||
                     !b->isVisibleTo(gomulu),
                 qPrintable(QString("gömülü formda kendi kaydet düğmesi "
                                    "duruyor: %1").arg(yazi)));
    }
    delete sayfa;
}

// HAREKET GEÇMİŞİ SEKMESİ SAYFAYI DOLDURUYOR.
//
// Tablo esnek olmadığında sayfanın ortasında asılı kalıyor ve üstünde
// altında kocaman boşluklar oluyor. Boş sekmede de aynısı: "hareket
// yok" yazısı tablonun yerini ve esnekliğini devralmak zorunda.
void EkranTestleri::gecmisSekmesiSayfayiDolduruyor()
{
    ApiClient api;
    auto *sayfa = ItemEditForm::duzelt(&api, "s1", "k1");
    sayfa->resize(1400, 900);
    sayfa->show();

    QTabWidget *sekme = sayfa->findChild<QTabWidget *>("kalemSekmeleri");
    QVERIFY(sekme != nullptr);
    sekme->setCurrentIndex(1);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QJsonArray liste;
    liste.append(hareket("h1", "opening", "Açılış", "500", true));
    sayfa->gecmisiCiz(liste);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *tablo = sayfa->gecmisTablosu();
    QVERIFY2(tablo->height() > 400,
             qPrintable(QString("tablo sayfayı doldurmuyor: %1 px")
                            .arg(tablo->height())));

    // ÇIKIŞ sekmesi boş: yazı tablonun yerini alıyor, sayfa ortasında
    // asılı kalmıyor.
    QTabBar *yon = sayfa->findChild<QTabBar *>("gecmisYon");
    yon->setCurrentIndex(1);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *bos = sayfa->findChild<QLabel *>("gecmisBos");
    QVERIFY2(bos != nullptr && bos->isVisible(), "boş yazısı görünmüyor");
    QVERIFY2(bos->height() > 400,
             qPrintable(QString("boş yazı tablonun yerini almamış: %1 px")
                            .arg(bos->height())));
    delete sayfa;
}


// ───────── Sevkiyatlar sekmesi ─────────

// SEVKİYATLAR SEKMESİ: ÇERÇEVE İÇİNDE ÇERÇEVE YOK.
//
// Tablo bir kartın içindeydi, kart da sayfanın içindeydi: iki kat kenarlık,
// iki kat boşluk ve tablo sayfanın yarısında asılı duruyordu. Sekmede
// yalnız bir süzgeç kartı ve onun altında tablo olacak.
void EkranTestleri::sevkiyatSekmesindeTekSuzgecKartiVar()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();

    QTabWidget *sekme = sayfa->sekmeler();
    QVERIFY(sekme != nullptr);
    QCOMPARE(sekme->count(), 2);
    QCOMPARE(sekme->tabText(1), QString::fromUtf8("Sevkiyatlar"));
    sekme->setCurrentIndex(1);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *tablo = sayfa->sevkiyatTablosu();
    QVERIFY(tablo != nullptr);

    // Tablonun atalarında "kart" YOK: tablo doğrudan sayfada duruyor.
    for (QWidget *a = tablo->parentWidget(); a && a != sayfa;
         a = a->parentWidget()) {
        QVERIFY2(a->objectName() != "kart",
                 qPrintable(QString("tablo kartın içinde: %1")
                                .arg(a->metaObject()->className())));
    }

    // Sekmede tam BİR kart var ve o süzgeç kartı.
    const auto kartlar = sekme->widget(1)->findChildren<QWidget *>("kart");
    QCOMPARE(kartlar.size(), 1);
    QVERIFY2(kartlar.first()->findChildren<QComboBox *>().size() >= 2,
             "süzgeç kartında açılır kutular yok");

    delete sayfa;
    delete api;
}

// SEVKİYAT TABLOSU SAYFAYI DOLDURUYOR.
//
// Tablonun esneme payı yoksa sizeHint kadar kalıyor ve altında kocaman
// boşluk oluyor.
void EkranTestleri::sevkiyatTablosuSayfayiDolduruyor()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->sekmeler()->setCurrentIndex(1);

    QJsonArray fisler;
    fisler.append(sevkiyat("8d142e9f-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-77", 2, false, false));
    sayfa->sevkiyatlariCiz(fisler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *tablo = sayfa->sevkiyatTablosu();
    QVERIFY2(tablo->height() > 400,
             qPrintable(QString("tablo sayfayı doldurmuyor: %1 px")
                            .arg(tablo->height())));
    delete sayfa;
    delete api;
}

// KOLONLAR VE HÜCRELER: sıra, tedarikçi adı ve ortalama.
void EkranTestleri::sevkiyatSatiriKolonlariDoldurVeOrtali()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->sekmeler()->setCurrentIndex(1);

    QJsonArray fisler;
    fisler.append(sevkiyat("8d142e9f-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-77", 2, false, false));
    sayfa->sevkiyatlariCiz(fisler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->sevkiyatTablosu();
    QCOMPARE(t->columnCount(), 7);
    QCOMPARE(t->rowCount(), 1);

    // TARİH SEVKİYAT NUMARASINDAN SONRA: kullanıcı numarayı arıyor,
    // tarihi sonra okuyor.
    QCOMPARE(t->horizontalHeaderItem(0)->text(),
             QString::fromUtf8("Sevkiyat no"));
    QCOMPARE(t->horizontalHeaderItem(1)->text(), QString::fromUtf8("Tarih"));
    QCOMPARE(t->horizontalHeaderItem(3)->text(),
             QString::fromUtf8("Tedarikçi"));

    QCOMPARE(t->item(0, 0)->text(), QString("SVK-8D142E9F"));
    // FİŞ TÜRÜ BAŞ HARFLERİ BÜYÜK.
    QCOMPARE(t->item(0, 2)->text(), QString::fromUtf8("Mal Girişi"));
    // TEDARİKÇİ ADI DOLU: sunucu liste ucunda supplier_name gönderiyor;
    // göndermezse bu kolon boş kalıyordu.
    QCOMPARE(t->item(0, 3)->text(), QString::fromUtf8("Plastik A.Ş."));
    QCOMPARE(t->item(0, 4)->text(), QString("IRS-77"));
    QCOMPARE(t->item(0, 5)->text(), QString::fromUtf8("2 kalem"));

    for (int k = 0; k < 6; ++k) {
        QVERIFY2(t->item(0, k)->textAlignment() & Qt::AlignHCenter,
                 qPrintable(QString("kolon %1 ortalı değil").arg(k)));
    }
    delete sayfa;
    delete api;
}

// DETAYLAR DÜĞMESİ KIRPILMIYOR.
//
// İşlemler kolonu içeriğe göre ölçülünce hücre widget'ı sayılmıyor ve
// düğmenin yazısı "Detayl..." diye kesiliyordu.
void EkranTestleri::sevkiyatIslemDugmeleriKirpilmiyor()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->sekmeler()->setCurrentIndex(1);

    QJsonArray fisler;
    fisler.append(sevkiyat("8d142e9f-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-77", 2, false, false));
    sayfa->sevkiyatlariCiz(fisler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->sevkiyatTablosu();
    QWidget *kap = t->cellWidget(0, 6);
    QVERIFY2(kap != nullptr, "İşlemler hücresi boş");

    const auto dugmeler = kap->findChildren<QPushButton *>();
    QCOMPARE(dugmeler.size(), 2);
    int gerekli = 0;
    for (QPushButton *d : dugmeler) {
        QVERIFY2(!d->text().isEmpty(), "düğme yazısı boş");
        gerekli += d->sizeHint().width();
    }
    QVERIFY2(t->columnWidth(6) >= gerekli,
             qPrintable(QString("İşlemler kolonu dar: %1 px, düğmeler %2 px")
                            .arg(t->columnWidth(6)).arg(gerekli)));
    delete sayfa;
    delete api;
}

// GERİ ALINMIŞ SEVKİYAT: düğme pasif, satır soluk.
void EkranTestleri::geriAlinmisSevkiyattaGeriAlPasif()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->sekmeler()->setCurrentIndex(1);

    QJsonArray fisler;
    fisler.append(sevkiyat("aaaaaaaa-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-1", 1, true, false));
    fisler.append(sevkiyat("bbbbbbbb-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-2", 1, false, true));
    sayfa->sevkiyatlariCiz(fisler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->sevkiyatTablosu();
    QCOMPARE(t->rowCount(), 2);
    for (int r = 0; r < 2; ++r) {
        const auto dugmeler =
            t->cellWidget(r, 6)->findChildren<QPushButton *>();
        QCOMPARE(dugmeler.size(), 2);
        // Detaylar HER ZAMAN açık: geri alınmış sevkiyat da okunuyor.
        QVERIFY2(dugmeler.at(0)->isEnabled(), "Detaylar pasif");
        QVERIFY2(!dugmeler.at(1)->isEnabled(),
                 qPrintable(QString("satır %1 Geri Al aktif").arg(r)));
    }
    delete sayfa;
    delete api;
}

// SÜZGEÇ: sevkiyat numarası ve tedarikçi satırları gizliyor.
void EkranTestleri::sevkiyatSuzgeciSatirlariGizliyor()
{
    // Ağa HİÇ çıkılmıyor: sayfa kurulurken istek atsa da yanıt gelmiyor;
    // tabloyu test kendi verisiyle çizdiriyor.
    auto *api = new ApiClient;
    auto *sayfa = new StockDocumentPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->sekmeler()->setCurrentIndex(1);

    QJsonArray fisler;
    fisler.append(sevkiyat("aaaaaaaa-1111-2222-3333-444455556666",
                           "Plastik A.Ş.", "IRS-1", 1, false, false));
    fisler.append(sevkiyat("bbbbbbbb-1111-2222-3333-444455556666",
                           "Karton Ltd.", "IRS-2", 1, false, false));
    sayfa->sevkiyatlariCiz(fisler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->sevkiyatTablosu();
    QCOMPARE(t->rowCount(), 2);
    QVERIFY(!t->isRowHidden(0) && !t->isRowHidden(1));

    // Sevkiyat numarasıyla.
    QLineEdit *no = nullptr;
    const auto kutular = sayfa->findChildren<QLineEdit *>();
    for (QLineEdit *k : kutular) {
        if (k->placeholderText() == QString::fromUtf8("SVK-...")) no = k;
    }
    QVERIFY2(no != nullptr, "sevkiyat no süzgeci yok");
    no->setText("BBBBBBBB");
    QCoreApplication::processEvents();
    QVERIFY2(t->isRowHidden(0), "süzgeç uymayan satırı gizlemedi");
    QVERIFY2(!t->isRowHidden(1), "süzgeç uyan satırı gizledi");

    no->clear();
    QCoreApplication::processEvents();
    QVERIFY(!t->isRowHidden(0) && !t->isRowHidden(1));
    delete sayfa;
    delete api;
}


// ───────── Kalem türü ─────────

// DÖRT TÜR VE SIRASI.
//
// Sıra sunucudaki domain.AllItemTypes ile aynı olmak zorunda: iki yerde
// ayrışırsa ekran dört seçenek gösterip sunucu üçünü kabul eder hâle
// geliyor (ADR-0042).
void EkranTestleri::kalemFormuDortTuruSirasiylaGosteriyor()
{
    auto *api = new ApiClient;
    auto *form = new ItemEditForm(api, "s1", {});
    form->resize(1100, 900);
    form->show();
    form->layout()->activate();
    QCoreApplication::processEvents();

    const auto radyolar = form->findChildren<QRadioButton *>("turSecim");
    QCOMPARE(radyolar.size(), 4);

    // Sıra EKRANDAKİ yerleşimden okunuyor, oluşturma sırasından değil:
    // yerleşim değişirse test de değişmek zorunda.
    QList<QRadioButton *> sirali = radyolar;
    std::sort(sirali.begin(), sirali.end(),
              [](QRadioButton *a, QRadioButton *b) {
                  return a->mapTo(a->window(), QPoint(0, 0)).y() <
                         b->mapTo(b->window(), QPoint(0, 0)).y();
              });

    const QStringList bekleniyor = {
        QString::fromUtf8("Üretim bileşeni"),
        QString::fromUtf8("Al-sat bileşeni"),
        QString::fromUtf8("Sarf bileşeni"),
        QString::fromUtf8("İşletme bileşeni"),
    };
    for (int i = 0; i < 4; ++i) {
        QCOMPARE(sirali.at(i)->text(), bekleniyor.at(i));
    }

    // Her türün altında açıklaması var: ayırt edici soru ekranda yazılı
    // olmak zorunda, yoksa kullanıcı tahmin ediyor.
    const auto aciklamalar = form->findChildren<QLabel *>("turAciklama");
    QCOMPARE(aciklamalar.size(), 4);
    for (QLabel *a : aciklamalar) {
        QVERIFY2(!a->text().trimmed().isEmpty(), "tür açıklaması boş");
    }

    delete form;
    delete api;
}

// AL-SAT BİLEŞENİ SEÇİLİNCE REÇETE KUTUSU GİZLENMİYOR.
//
// Tür kalemin başka hiçbir alanını kısıtlamıyor (ADR-0042): gelen mala
// etiket yapıştırmak bir reçete satırı.
void EkranTestleri::alSatSecilinceReceteKutusuDuruyor()
{
    auto *api = new ApiClient;
    auto *form = new ItemEditForm(api, "s1", {});
    form->resize(1100, 900);
    form->show();

    QRadioButton *alSat = nullptr;
    for (QRadioButton *r : form->findChildren<QRadioButton *>("turSecim")) {
        if (r->text() == QString::fromUtf8("Al-sat bileşeni")) alSat = r;
    }
    QVERIFY2(alSat != nullptr, "al-sat bileşeni düğmesi yok");

    alSat->setChecked(true);
    form->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(form->secilenTur(), QString("resale_good"));

    // İçerik kutusu yerinde: türe göre hiçbir bölüm kaldırılmıyor.
    QVERIFY2(form->findChild<ItemContentBox *>() != nullptr,
             "al-sat seçilince içerik kutusu kayboldu");

    delete form;
    delete api;
}

// ASIL KALEMLER SÜZGEÇ KARTI: satıcı şeritte, içinde üç alan sabit sırada.
void EkranTestleri::kalemListesiSuzgecKartiSiraliDuruyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ItemListPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    // etiketY, verilen etiketin pencere içindeki konumunu veriyor.
    auto etiket = [sayfa](const QString &metin) -> QLabel * {
        for (QLabel *l : sayfa->findChildren<QLabel *>("filtreEtiket")) {
            if (l->text() == metin) return l;
        }
        return nullptr;
    };
    auto konum = [](QWidget *w) {
        return w->mapTo(w->window(), QPoint(0, 0));
    };

    QLabel *satici = etiket(QString::fromUtf8("SATICI"));
    QLabel *anaKalem = etiket(QString::fromUtf8("ANA KALEM"));
    QLabel *tur = etiket(QString::fromUtf8("BİLEŞEN TÜRÜ"));
    QLabel *ara = etiket(QString::fromUtf8("ARA"));

    QVERIFY2(satici && anaKalem && tur && ara, "süzgeç etiketlerinden biri yok");

    // Satıcı ŞERİTTE: süzgeçlerin ÜSTÜNDE duruyor.
    QVERIFY2(sayfa->findChild<QWidget *>("filtreSerit") != nullptr,
             "satıcı şeridi yok");
    QVERIFY2(konum(satici).y() < konum(anaKalem).y(),
             "satıcı süzgeçlerin üstünde değil");

    // İçinde sıra: ana kalem -> bileşen türü -> ara.
    QVERIFY2(konum(anaKalem).x() < konum(tur).x(),
             qPrintable(QString("ana kalem %1, tür %2")
                            .arg(konum(anaKalem).x()).arg(konum(tur).x())));
    QVERIFY2(konum(tur).x() < konum(ara).x(),
             qPrintable(QString("tür %1, ara %2")
                            .arg(konum(tur).x()).arg(konum(ara).x())));

    delete sayfa;
    delete api;
}

// ANA KALEMLER SÜZGEÇ KARTI: satıcı şeritte, içinde tür sonra ara.
void EkranTestleri::anaKalemListesiTurSuzgeciTasiyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ItemGroupPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    auto etiket = [sayfa](const QString &metin) -> QLabel * {
        for (QLabel *l : sayfa->findChildren<QLabel *>("filtreEtiket")) {
            if (l->text() == metin) return l;
        }
        return nullptr;
    };
    auto konum = [](QWidget *w) {
        return w->mapTo(w->window(), QPoint(0, 0));
    };

    QLabel *satici = etiket(QString::fromUtf8("SATICI"));
    QLabel *tur = etiket(QString::fromUtf8("BİLEŞEN TÜRÜ"));
    QLabel *ara = etiket(QString::fromUtf8("ARA"));
    QVERIFY2(satici && tur && ara, "süzgeç etiketlerinden biri yok");

    QVERIFY2(sayfa->findChild<QWidget *>("filtreSerit") != nullptr,
             "satıcı şeridi yok");
    QVERIFY2(konum(satici).y() < konum(tur).y(),
             "satıcı süzgeçlerin üstünde değil");
    QVERIFY2(konum(tur).x() < konum(ara).x(),
             "tür aramadan sonra duruyor");

    // Tür kutusu DÖRT tür + "Hepsi" taşıyor ve ipucunda süzgecin anlamı
    // yazıyor: "altında bu türden en az bir kalem olan".
    QComboBox *kutu = nullptr;
    for (QComboBox *c : sayfa->findChildren<QComboBox *>()) {
        if (c->findData(QStringLiteral("resale_good")) >= 0) kutu = c;
    }
    QVERIFY2(kutu != nullptr, "tür süzgeci kutusu yok");
    QCOMPARE(kutu->count(), 5);
    QVERIFY2(kutu->toolTip().contains(QString::fromUtf8("EN AZ BİR")),
             "süzgecin anlamı ipucunda yazmıyor");

    delete sayfa;
    delete api;
}


// TEK DÜĞME ŞERİDİ.
//
// İçerik kutusundaki satır formunun KENDİ İptal/Kalemi Ekle şeridi vardı ve
// sayfanın kendi İptal/Kaydet şeridiyle üst üste duruyordu. Kullanıcı hangi
// düğmenin ne yaptığını bilemiyordu. Form açıkken tek şerit kalıyor ve o da
// sayfanın altındaki.
void EkranTestleri::satirFormuAcikkenTekDugmeSeridiVar()
{
    auto *api = new ApiClient;
    auto *form = new ItemEditForm(api, "s1", {});
    form->resize(1200, 900);
    form->show();
    form->layout()->activate();
    QCoreApplication::processEvents();

    auto *kutu = form->findChild<ItemContentBox *>();
    QVERIFY2(kutu != nullptr, "içerik kutusu yok");

    // Sayfanın kendi düğmesi form açılmadan önce "Kaydet".
    QPushButton *kaydet = nullptr;
    for (QPushButton *b : form->findChildren<QPushButton *>("primaryBtn")) {
        if (b->text() == QString::fromUtf8("Kaydet")) kaydet = b;
    }
    QVERIFY2(kaydet != nullptr, "sayfanın Kaydet düğmesi yok");
    QVERIFY2(!kutu->formAcikMi(), "form baştan açık geldi");

    // "+ Yeni Kalem" satır formunu açıyor.
    QPushButton *yeni = nullptr;
    for (QPushButton *b : kutu->findChildren<QPushButton *>()) {
        if (b->text() == QString::fromUtf8("+ Yeni Kalem")) yeni = b;
    }
    QVERIFY2(yeni != nullptr, "+ Yeni Kalem düğmesi yok");
    yeni->click();
    form->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(kutu->formAcikMi(), "satır formu açılmadı");

    auto *satirFormu = kutu->findChild<ItemRowForm *>();
    QVERIFY2(satirFormu != nullptr, "satır formu kurulmadı");

    // Satır formunun KENDİ İptal / Kalemi Ekle düğmeleri GÖRÜNMÜYOR.
    for (QPushButton *b : satirFormu->findChildren<QPushButton *>()) {
        const QString y = b->text();
        if (y == QString::fromUtf8("Kalemi Ekle") ||
            y == QString::fromUtf8("Kalemi Güncelle") ||
            y == QString::fromUtf8("İptal")) {
            QVERIFY2(!b->isVisible(),
                     qPrintable(QString("satır formunda \"%1\" hâlâ görünüyor")
                                    .arg(y)));
        }
    }

    // Sayfanın düğmesi artık yapılacak işi söylüyor.
    QCOMPARE(kaydet->text(), QString::fromUtf8("Kalemi Ekle"));

    delete form;
    delete api;
}


// ───────── Ürün Yönetimi (ADR-0043) ─────────

// urunSatiri, test için tek bir ürün satırı kurar.
//
// Alan adları sunucunun /catalog/products yanıtıyla BİREBİR: ekran yanlış
// anahtar okuyorsa test burada patlıyor.
static QJsonObject urunSatiri(const QString &baslik, const QString &stok,
                              const QString &kategori,
                              const QJsonArray &baglar,
                              const QString &kisitlayan = {})
{
    QJsonObject u;
    u["id"]            = "urun-1";
    u["title"]         = baslik;
    u["stock"]         = stok;
    u["category_name"] = kategori;
    u["sale_price"]    = "89.9000";
    u["items"]         = baglar;
    if (!kisitlayan.isEmpty()) u["limiting_item_name"] = kisitlayan;
    return u;
}

static QJsonObject urunBagi(const QString &ad, const QString &miktar,
                            const QString &bakiye)
{
    QJsonObject b;
    b["item_id"]   = "kalem-1";
    b["item_name"] = ad;
    b["quantity"]  = miktar;
    b["balance"]   = bakiye;
    b["unit_name"] = "Adet";
    return b;
}

// ÜRÜN LİSTESİ KOLONLARI VE STOK SÜTUNU.
//
// Stok ürünün kendi alanı DEĞİL: bağlı kalemin defterinden geliyor. Sütunun
// ipucu bunu söylemek zorunda, yoksa kullanıcı ürüne stok girmeye çalışıyor.
void EkranTestleri::urunListesiKolonlariVeStokIpucu()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();

    QJsonArray baglar;
    baglar.append(urunBagi(QString::fromUtf8("Bebek bezi 2 numara"), "1", "60"));
    QJsonArray urunler;
    urunler.append(urunSatiri(
        QString::fromUtf8("Sleepy Islak Mendil 30'lu"), "60",
        QString::fromUtf8("Islak Mendil"), baglar));

    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    QCOMPARE(t->columnCount(), 7);
    QCOMPARE(t->rowCount(), 1);

    QCOMPARE(t->horizontalHeaderItem(0)->text(), QString::fromUtf8("GÖRSEL"));
    QCOMPARE(t->horizontalHeaderItem(1)->text(), QString::fromUtf8("ÜRÜN"));
    QCOMPARE(t->horizontalHeaderItem(2)->text(),
             QString::fromUtf8("KATEGORİ"));
    QCOMPARE(t->horizontalHeaderItem(3)->text(), QString::fromUtf8("STOK"));
    QCOMPARE(t->horizontalHeaderItem(4)->text(), QString::fromUtf8("FİYAT"));
    QCOMPARE(t->horizontalHeaderItem(5)->text(), QString::fromUtf8("İLAN"));
    QCOMPARE(t->horizontalHeaderItem(6)->text(),
             QString::fromUtf8("İŞLEMLER"));

    // ÜRÜN ADI PENCEREDE: hücre yalnız kimliği taşıyor.
    QVERIFY2(t->cellWidget(0, 1), "ürün adı penceresi yok");
    QLabel *adEtiketi = t->cellWidget(0, 1)->findChild<QLabel *>("urunAdi");
    QVERIFY2(adEtiketi, "ürün adı etiketi yok");
    QCOMPARE(adEtiketi->text(), QString::fromUtf8("Sleepy Islak Mendil 30'lu"));
    QCOMPARE(t->item(0, 3)->text(), QString("60"));

    // STOK İPUCU stoğun nereden geldiğini söylüyor.
    QVERIFY2(t->item(0, 3)->toolTip().contains(QString::fromUtf8("defterinden")),
             qPrintable("stok ipucu: " + t->item(0, 3)->toolTip()));

    delete sayfa;
    delete api;
}

// İKİ KALEME BAĞLI ÜRÜNDE KISITLAYAN KALEM İPUCUNDA YAZIYOR.
//
// Kullanıcı "stoğum neden az görünüyor" sorusunun cevabını satırda okuyor.
void EkranTestleri::urunListesiKisitlayanKalemiYaziyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();

    QJsonArray baglar;
    baglar.append(urunBagi(QString::fromUtf8("Islak mendil"), "1", "10"));
    baglar.append(urunBagi(QString::fromUtf8("Sunum kutusu"), "2", "9"));
    QJsonArray urunler;
    urunler.append(urunSatiri(QString::fromUtf8("Hediye Seti"), "4",
                              QString::fromUtf8("Hediyelik"), baglar,
                              QString::fromUtf8("Sunum kutusu")));

    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    // BAĞLI KALEM KOLONU YOK: satırda kullanıcının her gün baktığı
    // alanlar duruyor. Kısıtlayan kalem stok ipucunda yazıyor —
    // "stoğum neden az görünüyor" sorusunun cevabı orada.
    QVERIFY2(t->item(0, 3)->toolTip().contains(QString::fromUtf8("EN KISITLI")),
             qPrintable("kısıtlayan kalem ipucunda yok: " +
                        t->item(0, 3)->toolTip()));
    QVERIFY2(t->item(0, 3)->toolTip().contains(QString::fromUtf8("Sunum kutusu")),
             qPrintable("kısıtlayan kalemin adı yok: " +
                        t->item(0, 3)->toolTip()));

    delete sayfa;
    delete api;
}

// ÜRÜN FORMU BAŞLIKSIZ VE BAĞSIZ KAYDI ENGELLİYOR.
void EkranTestleri::urunFormuZorunluAlanlariIsaretliyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1200, 900);
    form->show();
    form->yeniUrun("s1");
    form->layout()->activate();
    QCoreApplication::processEvents();

    // HİÇBİR ALAN DOLU DEĞİL: eksikler alt satırda sayılıyor.
    //
    // DÜĞME PASİF DEĞİL. Pasif düğme iki şeyi birden bozuyordu:
    // kullanıcı tıklayıp hiçbir tepki alamıyor ve neden olmadığını
    // ancak farenin üstünde bekleyip ipucunu okursa öğreniyordu.
    QVERIFY2(form->kaydetDugmesi()->isEnabled(),
             "kayıt düğmesi pasif");

    // TIKLAMA CEVAP VERİYOR: eksikler kırmızı şeritte sayılıyor.
    form->kaydetDugmesi()->click();
    QCoreApplication::processEvents();
    QVERIFY2(form->eksikSatiri()->text().contains(
                 QString::fromUtf8("Kaydedilemedi")),
             qPrintable("tıklama cevapsız kaldı: " +
                        form->eksikSatiri()->text()));
    QVERIFY2(form->eksikSatiri()->text().contains(
                 QString::fromUtf8("başlığı")),
             qPrintable("eksik alan sayılmamış: " +
                        form->eksikSatiri()->text()));

    QLabel *eksik = form->eksikSatiri();
    QVERIFY2(eksik != nullptr && eksik->isVisible(), "eksik satırı yok");
    QVERIFY2(eksik->text().contains(QString::fromUtf8("başlığı")),
             qPrintable("eksik satırı: " + eksik->text()));

    // KALEM TABLOSU BOŞ ve bu da engel: bağsız ürünün stoğu okunamıyor.
    QCOMPARE(form->kalemTablosu(1)->rowCount(), 0);

    delete form;
    delete api;
}

// ÜRÜN FORMUNDA TEK DÜĞME ŞERİDİ VE "SADECE SİSTEME EKLE".
//
// Pazaryerine gönderim bu change'de YOK; düğmenin adı ne yaptığını tam
// söylüyor.
void EkranTestleri::urunFormuTekSeritVeSistemeEkleDiyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1200, 900);
    form->show();
    form->yeniUrun("s1");
    form->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(form->kaydetDugmesi()->text(),
             QString::fromUtf8("Sadece Sisteme Ekle"));

    // TEK BİRİNCİL DÜĞME: iki kat şerit yok.
    const auto birincil = form->findChildren<QPushButton *>("primaryBtn");
    QCOMPARE(birincil.size(), 1);

    delete form;
    delete api;
}

// KATEGORİ AĞACI ÇİZİLİYOR: çocuklar üstlerinin altında duruyor.
void EkranTestleri::urunKategoriAgaciCiziliyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1200, 900);
    sayfa->show();

    QJsonObject alt;
    alt["id"] = "k2";
    alt["name"] = QString::fromUtf8("Islak Mendil");
    alt["product_count"] = 2;
    alt["children"] = QJsonArray();

    QJsonArray cocuklar;
    cocuklar.append(alt);

    QJsonObject kok;
    kok["id"] = "k1";
    kok["name"] = QString::fromUtf8("Bebek Bakım");
    kok["product_count"] = 1;
    kok["children"] = cocuklar;

    QJsonArray agac;
    agac.append(kok);

    sayfa->agaciCiz(agac);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTreeWidget *t = sayfa->agac();
    QCOMPARE(t->topLevelItemCount(), 1);
    QCOMPARE(t->topLevelItem(0)->text(0), QString::fromUtf8("Bebek Bakım"));
    QCOMPARE(t->topLevelItem(0)->childCount(), 1);
    QCOMPARE(t->topLevelItem(0)->child(0)->text(0),
             QString::fromUtf8("Islak Mendil"));

    // ÜRÜN SAYISI: sıfır boş gösteriliyor, dolu olan yazılıyor.
    QCOMPARE(t->topLevelItem(0)->text(1), QString("1"));
    QCOMPARE(t->topLevelItem(0)->child(0)->text(1), QString("2"));

    delete sayfa;
    delete api;
}


// BOŞ DURUMDA YERLEŞİM BOZULMUYOR — ÜRÜN LİSTESİ.
//
// Tablo gizlendiğinde artan yeri kimse almazsa QVBoxLayout onu üstteki
// etiketlere dağıtıyor: başlık ekranın ortasına kayıyor, başlıkla alt yazı
// arasında yarım ekran boşluk açılıyordu. Ekranda görülen tam buydu.
void EkranTestleri::urunListesiBosDurumdaYerlesimBozulmuyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();

    // Boş liste: tablo gizleniyor, yerini boş durum yazısı alıyor.
    sayfa->urunleriCiz(QJsonArray());
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *baslik = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("pageTitle")) baslik = l;
    QLabel *alt = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("pageSubtitle")) alt = l;
    QLabel *bos = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("listeBos")) bos = l;

    QVERIFY2(baslik && alt && bos, "etiketlerden biri yok");

    // BAŞLIK ŞİŞMİYOR: tek satırlık bir yazı, 60 pikseli geçmemeli.
    QVERIFY2(baslik->height() < 60,
             qPrintable(QString("başlık şişmiş: %1 px").arg(baslik->height())));
    QVERIFY2(alt->height() < 80,
             qPrintable(QString("alt yazı şişmiş: %1 px").arg(alt->height())));

    // ALT YAZI BAŞLIĞIN HEMEN ALTINDA: aralarında yarım ekran yok.
    const int bosluk = alt->mapTo(sayfa, QPoint(0, 0)).y() -
                       (baslik->mapTo(sayfa, QPoint(0, 0)).y() + baslik->height());
    QVERIFY2(bosluk < 30,
             qPrintable(QString("başlık ile alt yazı arası %1 px").arg(bosluk)));

    // ARTAN YERİ BOŞ DURUM YAZISI ALIYOR.
    QVERIFY2(bos->isVisible(), "boş durum yazısı görünmüyor");
    QVERIFY2(bos->height() > 300,
             qPrintable(QString("boş yazı artan yeri almamış: %1 px")
                            .arg(bos->height())));

    delete sayfa;
    delete api;
}

// BOŞ DURUMDA YERLEŞİM BOZULMUYOR — KATEGORİ AĞACI.
void EkranTestleri::kategoriAgaciBosDurumdaYerlesimBozulmuyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();

    sayfa->agaciCiz(QJsonArray());
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *baslik = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("pageTitle")) baslik = l;
    QLabel *alt = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("pageSubtitle")) alt = l;
    QLabel *bos = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("listeBos")) bos = l;

    QVERIFY2(baslik && alt && bos, "etiketlerden biri yok");

    QVERIFY2(baslik->height() < 60,
             qPrintable(QString("başlık şişmiş: %1 px").arg(baslik->height())));

    const int bosluk = alt->mapTo(sayfa, QPoint(0, 0)).y() -
                       (baslik->mapTo(sayfa, QPoint(0, 0)).y() + baslik->height());
    QVERIFY2(bosluk < 30,
             qPrintable(QString("başlık ile alt yazı arası %1 px").arg(bosluk)));

    QVERIFY2(bos->isVisible() && bos->height() > 300,
             qPrintable(QString("boş yazı artan yeri almamış: %1 px")
                            .arg(bos->height())));

    delete sayfa;
    delete api;
}

// DOLU LİSTEDE YERİ LİSTE ALIYOR: boş durum yazısı gizli ve tablo sayfayı
// dolduruyor.
void EkranTestleri::urunListesiDoluykenTabloYeriAliyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1500, 900);
    sayfa->show();

    QJsonArray baglar;
    baglar.append(urunBagi(QString::fromUtf8("Bebek bezi"), "1", "60"));
    QJsonArray urunler;
    urunler.append(urunSatiri(QString::fromUtf8("Ürün"), "60",
                              QString::fromUtf8("Kategori"), baglar));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(sayfa->tablo()->height() > 300,
             qPrintable(QString("tablo sayfayı doldurmuyor: %1 px")
                            .arg(sayfa->tablo()->height())));

    QLabel *bos = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("listeBos")) bos = l;
    QVERIFY2(bos && !bos->isVisible(), "dolu listede boş yazı görünüyor");

    delete sayfa;
    delete api;
}


// GENEL BİLGİLER İKİ KOLON: başlık solda, kategori sağda.
//
// Tek kolonda üst üste dizilince form ekrana sığmıyor ve kullanıcı
// açıklamaya ulaşmak için üç ekran kaydırıyordu.
void EkranTestleri::urunFormuGenelBilgilerIkiKolonDuruyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1280, 950);
    form->show();
    form->yeniUrun("s1");
    form->layout()->activate();
    QCoreApplication::processEvents();

    QLineEdit *baslik = form->baslikKutusu();
    QComboBox *kategori = form->kategoriKutusu();
    QVERIFY(baslik != nullptr && kategori != nullptr);

    const QPoint bSol = baslik->mapTo(form, QPoint(0, 0));
    const QPoint kSol = kategori->mapTo(form, QPoint(0, 0));

    // AYNI SATIR: dikey farkları bir satır yüksekliğinden küçük.
    QVERIFY2(qAbs(bSol.y() - kSol.y()) < 12,
             qPrintable(QString("baslik y=%1 kategori y=%2 — ayni satirda "
                                "degil").arg(bSol.y()).arg(kSol.y())));
    // YAN YANA: kategori başlığın sağında.
    QVERIFY2(kSol.x() > bSol.x() + baslik->width() - 4,
             qPrintable(QString("kategori x=%1 baslik x=%2 gen=%3")
                            .arg(kSol.x()).arg(bSol.x())
                            .arg(baslik->width())));

    // AÇIKLAMA ÜRETEN DÜĞME DURUYOR, TIKLANIYOR VE NE ZAMAN GELECEĞİNİ
    // SÖYLÜYOR.
    //
    // Pasif bırakıldığında gri bir lekeye dönüşüp düğme olduğu bile
    // anlaşılmıyordu. Yazısında "(yakında)" duruyor; tıklanınca da
    // özelliğin ne yapacağı yazılıyor.
    auto *ai = form->findChild<QPushButton *>("aiBtn");
    QVERIFY2(ai != nullptr, "aciklama ureten dugme yok");
    QVERIFY2(ai->isEnabled(), "dugme pasif: gri leke olup dugme oldugu "
                              "anlasilmiyor");
    QVERIFY2(ai->text().contains(QString::fromUtf8("yakında")),
             qPrintable("dugme yazisi: " + ai->text()));
    QVERIFY2(!ai->toolTip().isEmpty(), "dugme sebebini yazmiyor");
    QCOMPARE(form->findChildren<QPushButton *>("primaryBtn").size(), 1);

    delete form;
    delete api;
}

// GÖRSEL BÖLÜMÜ ÇALIŞIYOR.
//
// Görsel sayacı eklenen adresi sayıyor, hatalı adres uyarı yazıyor.
//
// ETİKET BU KUTUDA ARANMIYOR: etiket varyanta ait, çünkü aynı ürünün
// iki varyantının etiketi farklı oluyor.
void EkranTestleri::urunFormuEtiketVeGorselleriTasiyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1280, 950);
    form->show();
    form->yeniUrun("s1");
    form->layout()->activate();
    QCoreApplication::processEvents();

    // BAŞLANGIÇ BOŞ.
    QCOMPARE(form->gorselSayisi(), 0);
    QCOMPARE(form->gorselSayaci()->text(),
             QString::fromUtf8("0/10 — ilk görsel vitrin"));

    // GÖRSEL ADRESİ: http ile başlamayan adres kabul edilmiyor.
    //
    // UYARI AÇILIR PENCERE DEĞİL: formun kendi satırına yazılıyor.
    form->gorselUrlKutusu()->setText("gorsel.jpg");
    emit form->gorselUrlKutusu()->returnPressed();
    QCoreApplication::processEvents();
    QCOMPARE(form->gorselSayisi(), 0);
    QVERIFY2(form->gorselHataSatiri()->isVisible(),
             "hatali adreste uyari yazilmadi");

    form->gorselUrlKutusu()->setText("https://ornek.test/kapak.jpg");
    emit form->gorselUrlKutusu()->returnPressed();
    QCoreApplication::processEvents();
    QCOMPARE(form->gorselSayisi(), 1);
    QCOMPARE(form->gorselSayaci()->text(),
             QString::fromUtf8("1/10 — ilk görsel vitrin"));
    // GEÇERLİ ADRES UYARIYI SİLİYOR.
    QVERIFY2(!form->gorselHataSatiri()->isVisible(),
             "gecerli adreste uyari silinmedi");

    // VİTRİN ROZETİ İLK GÖRSELDE.
    QVERIFY2(form->findChild<QLabel *>("vitrinRozet") != nullptr,
             "vitrin rozeti yok");

    // FORM TEMİZLENDİĞİNDE SIFIRLANIYOR.
    form->yeniUrun("s1");
    QCoreApplication::processEvents();
    QCOMPARE(form->gorselSayisi(), 0);

    delete form;
    delete api;
}


// ─────────────────────────────────────────────────────────────────────────
// KATEGORİ KAYNAĞI (ADR-0044)
// ─────────────────────────────────────────────────────────────────────────

// KATEGORİ AYARLARI DÜĞMESİ ŞERİDİN SAĞINDA.
//
// Solda ekle/güncelle/sil duruyor: onlar günlük işler. Bu bir kurulum
// ayarı ve araya girmesi, yanlışlıkla basılan düğme demek.
void EkranTestleri::kategoriAyarlariDugmesiSeridinSagindaDuruyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->agaciCiz(QJsonArray());
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QPushButton *ayarlar = sayfa->ayarlarDugmesi();
    QVERIFY2(ayarlar, "ayarlar düğmesi yok");

    QCOMPARE(ayarlar->text(), QString::fromUtf8("Kategori Ayarları"));
    QVERIFY2(ayarlar->isVisible(), "ayarlar düğmesi görünmüyor");

    // AYAR DÜĞMESİ SAYFA BAŞLIĞIYLA AYNI HİZADA.
    //
    // Önceki hâlde başlığın altındaki ayrı bir şeritteydi ve o şeridin
    // asıl sakini ekle/güncelle/sil üçlüsüydü; akıllı kaynakta o üçü
    // pasif olduğu için sayfanın en dikkat çeken yerini tıklanamayan bir
    // düğme kaplıyordu. Üçü sistem sayfasının içine indi, ayar yukarı
    // çıktı.
    QLabel *baslik = sayfa->findChild<QLabel *>("pageTitle");
    QVERIFY2(baslik, "sayfa başlığı yok");
    const int baslikY = baslik->mapTo(sayfa, QPoint(0, 0)).y();
    const int ayarY = ayarlar->mapTo(sayfa, QPoint(0, 0)).y();
    QVERIFY2(qAbs(baslikY - ayarY) < 40,
             qPrintable(QString("ayar düğmesi başlık hizasında değil: %1 / %2")
                            .arg(baslikY).arg(ayarY)));

    // SİMGE DÜĞMENİN İÇİNDE, yanında ayrı bir kutu olarak DEĞİL.
    //
    // Önceki hâlinde iki ayrı kutu vardı ve ikisi de aynı pencereyi
    // açıyordu; yan yana duran iki kutu iki ayrı iş yapıyormuş gibi
    // okunuyordu.
    QVERIFY2(!ayarlar->icon().isNull(), "ayar düğmesinde simge yok");

    const auto kutular = sayfa->findChildren<QPushButton *>();
    for (QPushButton *d : kutular) {
        if (d == ayarlar) continue;
        QVERIFY2(d->text() != QString::fromUtf8("⚙"),
                 "ayrı bir simge düğmesi hâlâ duruyor");
    }

    delete sayfa;
    delete api;
}

// GERİ DÜĞMESİ SAYFA BAŞLIĞININ ÜSTÜNDE ve kökte hiç çizilmiyor.
//
// Bu testin kırılması iki ayrı kötülükten biri demek: düğme ya arama
// kutusunun yanına geri düşmüş (gezinme düğmesi aramanın parçası gibi
// okunuyordu), ya da kökte pasif hâlde sayfanın tepesinde duruyor —
// tıklanmayan bir düğme orada "bozuk mu" sorusunu doğuruyor.
void EkranTestleri::geriDugmesiSayfaBasliginingUstunde()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));

    QPushButton *geri = sayfa->akilliGorunum()->geriDugmesi();
    QVERIFY2(geri, "geri düğmesi yok");

    // KÖK SEVİYE: dönülecek yer yok, düğme çizilmiyor.
    sayfa->akilliGorunum()->seviyeyiCiz(
        akilliSeviye(QJsonArray(), QJsonArray()));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(!geri->isVisibleTo(sayfa), "kökte geri düğmesi çiziliyor");

    // ALT SEVİYE: düğme görünüyor VE sayfa başlığının üstünde.
    QJsonArray yol;
    QJsonObject basamak;
    basamak["external_id"] = "40";
    basamak["name"] = QString::fromUtf8("Temizlik");
    yol.append(basamak);
    sayfa->akilliGorunum()->seviyeyiCiz(akilliSeviye(QJsonArray(), yol));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(geri->isVisibleTo(sayfa), "alt seviyede geri düğmesi yok");

    QLabel *baslik = sayfa->findChild<QLabel *>("pageTitle");
    QVERIFY2(baslik, "sayfa başlığı yok");
    const int geriY = geri->mapTo(sayfa, QPoint(0, 0)).y();
    const int baslikY = baslik->mapTo(sayfa, QPoint(0, 0)).y();
    QVERIFY2(geriY < baslikY,
             qPrintable(QString("geri düğmesi başlığın altında: %1 >= %2")
                            .arg(geriY).arg(baslikY)));

    delete sayfa;
    delete api;
}

// AKILLI MODDA EKLE / GÜNCELLE / SİL ŞERİDİ HİÇ ÇİZİLMİYOR.
//
// Pasif düğme göstermek, sayfanın en dikkat çeken yerine tıklanamayan
// bir şey koymak demekti. Şerit sistem sayfasının içinde olduğu için
// akıllı moda geçilince kendiliğinden kayboluyor.
void EkranTestleri::akilliModdaDuzenlemeSeridiGizli()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();

    sayfa->kaynakAyariniUygula(kaynakAyari("system"));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(sayfa->ekleDugmesi()->isVisibleTo(sayfa),
             "sistem modunda ekle düğmesi gizli");

    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(!sayfa->ekleDugmesi()->isVisibleTo(sayfa),
             "akıllı modda ekle düğmesi hâlâ çiziliyor");
    QVERIFY2(!sayfa->silDugmesi()->isVisibleTo(sayfa),
             "akıllı modda sil düğmesi hâlâ çiziliyor");

    // AYAR DÜĞMESİ İKİ MODDA DA DURUYOR: kaynağı değiştirmenin tek yolu
    // o ve akıllı modda gizlenirse kullanıcı sistem moduna dönemiyor.
    QVERIFY2(sayfa->ayarlarDugmesi()->isVisibleTo(sayfa),
             "akıllı modda ayar düğmesi kayboldu");

    delete sayfa;
    delete api;
}

// pazaryeriDurumu, bildirim penceresi için tek pazaryeri kaydı kurar.
QJsonObject pazaryeriDurumu(const QString &kod, const QString &sonBasari,
                            int kategori, const QString &hata,
                            const QJsonArray &degisiklikler)
{
    QJsonObject p;
    p["marketplace"] = kod;
    if (!sonBasari.isEmpty()) {
        p["last_attempt_at"] = sonBasari;
        p["last_success_at"] = sonBasari;
    }
    p["category_count"] = kategori;
    p["change_count"] = degisiklikler.size();
    p["added_count"] = 0;
    if (!hata.isEmpty()) p["failure"] = hata;
    if (!degisiklikler.isEmpty()) p["changes"] = degisiklikler;
    return p;
}

// pazaryeriDegisikligi, bildirim penceresindeki tek değişiklik satırı.
QJsonObject pazaryeriDegisikligi(const QString &kind, const QString &yol,
                                 int etkilenen)
{
    QJsonObject d;
    d["sequence"] = 1;
    d["kind"] = kind;
    d["category_path"] = yol;
    d["affected_products"] = etkilenen;
    d["detected_at"] = "2026-12-13T10:00:00Z";
    return d;
}

// BİLDİRİM PENCERESİ DÖRT PAZARYERİNİ DE GÖSTERİYOR (ADR-0047 §3).
//
// Hiç çekilmemiş pazaryeri listeden düşseydi kullanıcı onun ağacının hiç
// çekilmediğini öğrenemezdi — pencerenin asıl işi tam olarak bu.
void EkranTestleri::bildirimPenceresiDortPazaryeriGosteriyor()
{
    QJsonArray pazaryerleri;
    pazaryerleri.append(pazaryeriDurumu("trendyol", "2026-12-13T09:00:00Z",
                                        3866, QString(),
                                        QJsonArray{pazaryeriDegisikligi(
                                            "removed",
                                            QString::fromUtf8("Bebek > Diş Macunu"),
                                            3)}));
    pazaryerleri.append(pazaryeriDurumu("hepsiburada", "2026-12-13T09:05:00Z",
                                        4785, QString(), QJsonArray()));
    pazaryerleri.append(pazaryeriDurumu("n11", QString(), 0, QString(),
                                        QJsonArray()));
    pazaryerleri.append(pazaryeriDurumu("pazarama", "2026-12-13T09:06:00Z",
                                        4272, QString(), QJsonArray()));

    QJsonObject rapor;
    rapor["marketplaces"] = pazaryerleri;
    rapor["total_changes"] = 1;
    rapor["needs_matching"] = false;

    auto *pencere = new MarketplaceCategoryDialog(rapor);
    pencere->resize(1040, 640);
    pencere->show();
    pencere->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(pencere->pazaryeriMenusu()->count(), 4);
    QCOMPARE(pencere->sekmeler()->count(), 4);

    // DEĞİŞİKLİK SAYISI MENÜDE: kullanıcı hangi sekmeye bakacağını
    // açmadan görüyor.
    QVERIFY2(pencere->pazaryeriMenusu()->item(0)->text().contains(QString("1")),
             qPrintable("menüde sayı yok: " +
                        pencere->pazaryeriMenusu()->item(0)->text()));

    // Trendyol sekmesinde tablo var ve etkilenen ürün sayısı yazılı.
    QTableWidget *t = pencere->sekmeTablosu(0);
    QVERIFY2(t, "değişiklik tablosu çizilmemiş");
    QCOMPARE(t->rowCount(), 1);
    QVERIFY2(t->item(0, 2)->text() == QString("3"),
             qPrintable("etkilenen ürün sayısı: " + t->item(0, 2)->text()));

    // DEĞİŞİKLİĞİ OLMAYAN SEKMEDE BOŞ TABLO YOK, cümle var.
    QVERIFY2(!pencere->sekmeTablosu(1), "boş sekmede tablo çizilmiş");

    delete pencere;
}

// ÇEKİLEMEYEN PAZARYERİ AYRI YAZIYOR (ADR-0047 §3).
//
// "Bağlantı yok" ile "çekilemedi" kullanıcıya söylenecek ayrı şeyler;
// tek cümleye indirilirse ekran hangisi olduğunu söyleyemiyor.
void EkranTestleri::bildirimPenceresiCekilemeyeniAyriYaziyor()
{
    QJsonArray pazaryerleri;
    pazaryerleri.append(pazaryeriDurumu("trendyol", "2026-12-13T09:00:00Z",
                                        3866, QString(), QJsonArray()));
    // Hiç çekilmemiş.
    pazaryerleri.append(pazaryeriDurumu("hepsiburada", QString(), 0,
                                        QString(), QJsonArray()));
    // Denendi ve düştü.
    pazaryerleri.append(pazaryeriDurumu("n11", QString(), 0,
                                        QString::fromUtf8(
                                            "bu pazaryeri için doğrulanmış "
                                            "bağlantı yok: n11"),
                                        QJsonArray()));
    pazaryerleri.append(pazaryeriDurumu("pazarama", "2026-12-13T09:06:00Z",
                                        4272, QString(), QJsonArray()));

    QJsonObject rapor;
    rapor["marketplaces"] = pazaryerleri;
    rapor["needs_matching"] = false;

    auto *pencere = new MarketplaceCategoryDialog(rapor);
    pencere->resize(1040, 640);
    pencere->show();
    QCoreApplication::processEvents();

    QLabel *saglam = pencere->sekmeOzeti(0);
    QLabel *cekilmemis = pencere->sekmeOzeti(1);
    QLabel *dusmus = pencere->sekmeOzeti(2);
    QVERIFY2(saglam && cekilmemis && dusmus, "özet yazıları kurulmamış");

    QVERIFY2(saglam->text().contains(QString::fromUtf8("3866")),
             qPrintable("başarılı çekim sayıyı yazmıyor: " + saglam->text()));
    QVERIFY2(cekilmemis->text().contains(QString::fromUtf8("henüz çekilmedi")),
             qPrintable("hiç çekilmemiş pazaryeri: " + cekilmemis->text()));
    QVERIFY2(dusmus->text().contains(QString::fromUtf8("bağlantı yok")),
             qPrintable("hata sebebi yazılmamış: " + dusmus->text()));

    // SORUNLU SEKME AYRI RENKTE: açmadan fark edilmeli.
    QVERIFY2(dusmus->property("sorunlu").toBool(),
             "düşen pazaryeri sorunlu işaretlenmemiş");
    QVERIFY2(!saglam->property("sorunlu").toBool(),
             "sağlam pazaryeri sorunlu işaretlenmiş");

    delete pencere;
}

// YENİ KATEGORİ GELMİŞSE EŞLEŞTİRME UYARISI ÇIKIYOR.
void EkranTestleri::bildirimPenceresiEslestirmeUyarisiniGosteriyor()
{
    QJsonArray pazaryerleri;
    pazaryerleri.append(pazaryeriDurumu("trendyol", "2026-12-13T09:00:00Z",
                                        3867, QString(),
                                        QJsonArray{pazaryeriDegisikligi(
                                            "added",
                                            QString::fromUtf8("Giyim > Yeni"),
                                            0)}));

    QJsonObject rapor;
    rapor["marketplaces"] = pazaryerleri;
    rapor["needs_matching"] = true;

    auto *pencere = new MarketplaceCategoryDialog(rapor);
    pencere->resize(1040, 640);
    pencere->show();
    QCoreApplication::processEvents();

    QVERIFY2(pencere->eslestirmeUyarisi()->isVisibleTo(pencere),
             "yeni kategori varken eşleştirme uyarısı gizli");
    QVERIFY2(pencere->eslestirmeUyarisi()->text().contains(
                 QString::fromUtf8("eşleştir")),
             qPrintable("uyarı metni: " +
                        pencere->eslestirmeUyarisi()->text()));

    delete pencere;

    // YENİ KATEGORİ YOKSA UYARI HİÇ ÇİZİLMİYOR: her zaman duran bir
    // uyarı okunmaz hâle geliyor.
    QJsonObject sakin = rapor;
    sakin["needs_matching"] = false;
    auto *ikinci = new MarketplaceCategoryDialog(sakin);
    ikinci->show();
    QCoreApplication::processEvents();
    QVERIFY2(!ikinci->eslestirmeUyarisi()->isVisibleTo(ikinci),
             "yeni kategori yokken uyarı çizilmiş");
    delete ikinci;
}

// KAYNAK SEÇİM PENCERESİ İKİ SEÇENEĞİ VE SEÇİLİ OLANI GÖSTERİYOR.
//
// Pencere exec() ile açılmıyor: ekransız testte modal pencere olay
// döngüsünü kilitliyor. Kurulan pencerenin içine bakılıyor.
void EkranTestleri::kaynakSecimPenceresiIkiSecenekGosteriyor()
{
    const QJsonObject ayar = kaynakAyari("system");
    CategorySourceDialog pencere(ayar);

    auto *sistem = pencere.findChild<QRadioButton *>("kaynakSecenek_system");
    auto *akilli = pencere.findChild<QRadioButton *>("kaynakSecenek_smart");
    QVERIFY2(sistem && akilli, "iki seçenekten biri çizilmemiş");

    QVERIFY2(!sistem->text().isEmpty() && !akilli->text().isEmpty(),
             "seçenek başlığı boş");

    // HER SEÇENEĞİN NE YAPTIĞI YAZILI: iki başlık da "FullEntegre ..."
    // diye başlıyor ve tek başına ayırt etmiyor.
    const auto aciklamalar =
        pencere.findChildren<QLabel *>("secenekAciklama");
    QCOMPARE(aciklamalar.size(), 2);
    for (QLabel *a : aciklamalar) {
        QVERIFY2(a->text().size() > 20,
                 qPrintable(QString("açıklama kısa: %1").arg(a->text())));
    }

    // AÇILIŞTA AKTİF KAYNAK İŞARETLİ.
    QVERIFY2(sistem->isChecked(), "açık kaynak işaretli gelmedi");
    QVERIFY2(!akilli->isChecked(), "iki seçenek birlikte işaretli");
    QCOMPARE(pencere.secilenMod(), QString("system"));
    QVERIFY2(!pencere.degistiMi(), "dokunulmadan değişti sayıldı");

    // TEKLİK: birini işaretlemek ötekini bırakıyor.
    akilli->setChecked(true);
    QVERIFY2(!sistem->isChecked(), "iki seçenek birlikte işaretlendi");
    QCOMPARE(pencere.secilenMod(), QString("smart"));
    QVERIFY2(pencere.degistiMi(), "değişiklik fark edilmedi");
}

// MOD DEĞİŞİNCE SAYFA YENİDEN ÇİZİLİYOR: ağaç görünümü gidiyor, seviye
// tablosu geliyor.
void EkranTestleri::kaynakDegisinceSayfaYenidenCiziliyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();

    sayfa->kaynakAyariniUygula(kaynakAyari("system"));

    // DOLU AĞAÇ: boş ağaçta ağaç gizlenip yerine boş durum yazısı
    // geliyor ve görünürlük ölçümü o yüzden anlamını yitiriyor.
    QJsonObject kokDal;
    kokDal["id"] = "k1";
    kokDal["name"] = QString::fromUtf8("Bebek Bakım");
    kokDal["product_count"] = 1;
    kokDal["children"] = QJsonArray();
    QJsonArray sistemAgaci;
    sistemAgaci.append(kokDal);
    sayfa->agaciCiz(sistemAgaci);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->yigin()->currentIndex(), 0);
    QVERIFY2(sayfa->agac()->isVisibleTo(sayfa), "sistem ağacı görünmüyor");
    QVERIFY2(!sayfa->akilliGorunum()->isVisible(),
             "sistem modunda akıllı tablo da duruyor");
    QCOMPARE(sayfa->aktifMod(), QString("system"));

    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));
    QJsonArray ust;
    ust.append(kategoriDugumu("1", QString::fromUtf8("Temizlik"), 3, 0, false));
    sayfa->akilliGorunum()->seviyeyiCiz(akilliSeviye(ust, QJsonArray()));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->yigin()->currentIndex(), 1);
    QCOMPARE(sayfa->aktifMod(), QString("smart"));
    QVERIFY2(sayfa->akilliGorunum()->isVisible(), "akıllı tablo gelmedi");
    QVERIFY2(!sayfa->agac()->isVisible(), "sistem ağacı hâlâ duruyor");
    QCOMPARE(sayfa->akilliGorunum()->tablo()->rowCount(), 1);

    delete sayfa;
    delete api;
}

// SİSTEM MODUNDA EKLE/GÜNCELLE/SİL AÇIK, AKILLI MODDA KAPALI.
//
// Pasif düğmenin SEBEBİ de yazılı: tıklanmayan düğmenin neden
// tıklanmadığı ekranda durmazsa kullanıcı bunu arıza sanıyor.
void EkranTestleri::sistemModundaDuzenlemeAcikAkilliModdaKapali()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();

    sayfa->kaynakAyariniUygula(kaynakAyari("system"));
    QVERIFY2(sayfa->ekleDugmesi()->isEnabled(), "sistem modunda ekle kapalı");
    QVERIFY2(sayfa->duzeltDugmesi()->isEnabled(),
             "sistem modunda güncelle kapalı");
    QVERIFY2(sayfa->silDugmesi()->isEnabled(), "sistem modunda sil kapalı");
    QVERIFY2(sayfa->ekleDugmesi()->toolTip().isEmpty(),
             "açık düğmede engel açıklaması duruyor");

    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));
    QVERIFY2(!sayfa->ekleDugmesi()->isEnabled(), "akıllı modda ekle açık");
    QVERIFY2(!sayfa->duzeltDugmesi()->isEnabled(),
             "akıllı modda güncelle açık");
    QVERIFY2(!sayfa->silDugmesi()->isEnabled(), "akıllı modda sil açık");
    QVERIFY2(sayfa->ekleDugmesi()->toolTip().contains(
                 QString::fromUtf8("düzenlenemiyor")),
             qPrintable("pasif düğme sebebini söylemiyor: " +
                        sayfa->ekleDugmesi()->toolTip()));

    // AYARLAR DÜĞMESİ İKİ MODDA DA AÇIK: kapalı olsa akıllı moddan
    // çıkmanın yolu kalmıyordu.
    QVERIFY2(sayfa->ayarlarDugmesi()->isEnabled(),
             "akıllı modda ayarlar düğmesi de kapanmış");

    delete sayfa;
    delete api;
}

// BOŞ SEVİYEDE YERLEŞİM BOZULMUYOR — AKILLI MOD.
//
// Tablo gizlendiğinde artan yeri kimse almazsa QVBoxLayout onu üstteki
// etiketlere dağıtıyor ve alt yazı ekranın ortasına kayıyor.
void EkranTestleri::akilliKategoriBosDurumdaYerlesimBozulmuyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));
    sayfa->akilliGorunum()->seviyeyiCiz(
        akilliSeviye(QJsonArray(), QJsonArray()));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *baslik = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("pageTitle")) baslik = l;
    QLabel *altYazi = nullptr;
    for (QLabel *l : sayfa->findChildren<QLabel *>("akilliAltYazi")) altYazi = l;
    QLabel *durum = sayfa->akilliGorunum()->durumYazisi();
    QVERIFY2(baslik && altYazi && durum, "etiketlerden biri yok");

    QVERIFY2(baslik->height() < 60,
             qPrintable(QString("başlık şişmiş: %1 px").arg(baslik->height())));
    QVERIFY2(altYazi->height() < 70,
             qPrintable(QString("alt yazı şişmiş: %1 px").arg(altYazi->height())));

    QVERIFY2(durum->isVisible(), "boş seviyede yazı gösterilmiyor");
    QVERIFY2(durum->height() > 300,
             qPrintable(QString("boş yazı artan yeri almamış: %1 px")
                            .arg(durum->height())));
    QVERIFY2(!sayfa->akilliGorunum()->tablo()->isVisible(),
             "boş seviyede boş tablo duruyor");

    delete sayfa;
    delete api;
}

// SONUÇSUZ ARAMADA BOŞ TABLO DEĞİL YAZI.
//
// Boş tablo "kategori kalmadı" gibi okunuyor; oysa olan şey aramanın
// tutmaması.
void EkranTestleri::akilliAramaSonucsuzkenYaziGosteriyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1000, 700);
    gorunum->show();

    gorunum->aramaKutusu()->setText(QString::fromUtf8("zxqw"));
    gorunum->aramaSonucuCiz(akilliSeviye(QJsonArray(), QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!gorunum->tablo()->isVisible(), "sonuçsuz aramada tablo duruyor");
    QVERIFY2(gorunum->durumYazisi()->isVisible(), "yazı gösterilmiyor");
    QVERIFY2(gorunum->durumYazisi()->text().contains(
                 QString::fromUtf8("bulunamadı")),
             qPrintable("yazı sonucu söylemiyor: " +
                        gorunum->durumYazisi()->text()));
    // ARANAN METİN YAZIDA: kullanıcı neyi aradığını görüyor.
    QVERIFY2(gorunum->durumYazisi()->text().contains(QString("zxqw")),
             "aranan metin yazıda yok");

    // Sonuç gelince yazı kalkıyor, tablo dönüyor.
    QJsonArray sonuc;
    sonuc.append(kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                                0, 2, true));
    gorunum->aramaSonucuCiz(akilliSeviye(sonuc, QJsonArray()));
    QCoreApplication::processEvents();
    QVERIFY2(gorunum->tablo()->isVisible(), "sonuç gelince tablo dönmedi");
    QVERIFY2(!gorunum->durumYazisi()->isVisible(), "yazı hâlâ duruyor");

    // ARAMA SONUCU YOLUYLA LİSTELENİYOR: "Çöp Poşeti" tek başına hangi
    // ağaçta durduğunu söylemiyor.
    QVERIFY2(gorunum->tablo()->item(0, 0)->text().contains(
                 QString::fromUtf8(" > ")),
             qPrintable("sonuç yolsuz: " +
                        gorunum->tablo()->item(0, 0)->text()));

    delete gorunum;
}

// ÜST SEVİYE KOLONLARI VE PASİF İŞLEM DÜĞMESİ.
void EkranTestleri::akilliUstSeviyeKolonlariVePasifIslem()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1100, 700);
    gorunum->show();

    QJsonArray ust;
    ust.append(kategoriDugumu("40", QString::fromUtf8("Temizlik"), 3, 0, false));
    ust.append(kategoriDugumu("50", QString::fromUtf8("Bebek"), 1, 5, false));
    gorunum->seviyeyiCiz(akilliSeviye(ust, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = gorunum->tablo();
    QCOMPARE(t->columnCount(), 5);
    QCOMPARE(t->horizontalHeaderItem(0)->text(),
             QString::fromUtf8("KATEGORİ ADI"));
    QCOMPARE(t->horizontalHeaderItem(1)->text(),
             QString::fromUtf8("ALT KATEGORİLER"));
    QCOMPARE(t->horizontalHeaderItem(2)->text(),
             QString::fromUtf8("ÜRÜNLER"));
    QCOMPARE(t->horizontalHeaderItem(3)->text(), QString::fromUtf8("DURUM"));
    QCOMPARE(t->horizontalHeaderItem(4)->text(),
             QString::fromUtf8("İŞLEMLER"));

    // ALT KATEGORİLER HÜCRESİ BİR DÜĞME: satırın asıl eylemi aşağı inmek
    // ve bunun ekranda yazması gerekiyor. Sayı düğmenin İÇİNDE.
    auto *inBtn = qobject_cast<QPushButton *>(
        t->cellWidget(0, 1)->findChild<QPushButton *>());
    QVERIFY2(inBtn, "alt kategori düğmesi çizilmemiş");
    QVERIFY2(inBtn->text().contains(QString("3")),
             qPrintable("alt kategori sayısı düğmede yok: " + inBtn->text()));
    QVERIFY2(inBtn->isEnabled(), "alt kategori düğmesi pasif");

    // SIFIR ÜRÜN "ürün yok" YAZIYOR: çizgi, verinin eksik mi yoksa
    // gerçekten yok mu olduğunu söylemiyordu.
    QCOMPARE(t->item(0, 2)->text(), QString::fromUtf8("ürün yok"));
    QCOMPARE(t->item(1, 2)->text(), QString("5"));

    // DURUM DÜZ YAZI: rozet hücreyi kaplayan bir kutu gibi duruyordu.
    QVERIFY2(t->item(0, 3)->text().contains(QString::fromUtf8("Üst")),
             qPrintable("üst kategori yazısı: " + t->item(0, 3)->text()));
    QCOMPARE(t->item(0, 3)->textAlignment(), int(Qt::AlignCenter));

    // İŞLEMLER PASİF ama DÜĞMELER DURUYOR: hiç gösterilmezse kolonun
    // sistem modunda neden dolu olduğu anlaşılmıyor. Pasif olmaları
    // OKUNMAZ olmaları demek değil.
    const QList<QPushButton *> islemler =
        t->cellWidget(0, 4)->findChildren<QPushButton *>();
    QCOMPARE(islemler.size(), 2);
    for (QPushButton *d : islemler) {
        QVERIFY2(!d->text().isEmpty(), "işlem düğmesinin yazısı boş");
        QVERIFY2(!d->isEnabled(), "akıllı modda işlem düğmesi açık");
        QVERIFY2(!d->toolTip().isEmpty(), "pasif düğme sebebini söylemiyor");
    }

    delete gorunum;
}

// cipler, eşleşme hücresindeki pazaryeri çiplerini verir.
//
// Hücre artık metin değil, yan yana dizilmiş rozetler; testler tek tek
// çiplere bakıyor.
QList<QLabel *> cipler(QTableWidget *t, int satir, int kolon)
{
    QWidget *hucre = t->cellWidget(satir, kolon);
    if (!hucre) return {};
    return hucre->findChildren<QLabel *>();
}

// cipDurumu, bir çipin taşıdığı çözüm durumunu verir.
QString cipDurumu(QLabel *cip)
{
    return cip->property("durum").toString();
}

// UÇ SEVİYEDE PAZARYERİ EŞLEŞMESİ KOLONU ÜRÜNLERDEN SONRA GELİYOR.
//
// Üst seviyede HİÇ GELMİYOR: eşleşme yalnız uç kategoride var ve üstte
// boş bir kolon "eşleşme bulunamadı" izlenimi veriyor.
void EkranTestleri::akilliUcSeviyedeEslesmeKolonuGeliyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1400, 700);
    gorunum->show();

    // Önce üst seviye: kolon YOK.
    QJsonArray ust;
    ust.append(kategoriDugumu("40", QString::fromUtf8("Temizlik"), 3, 0, false));
    gorunum->seviyeyiCiz(akilliSeviye(ust, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = gorunum->tablo();
    QCOMPARE(t->columnCount(), 5);
    for (int i = 0; i < t->columnCount(); ++i) {
        QVERIFY2(t->horizontalHeaderItem(i)->text() !=
                     QString::fromUtf8("PAZARYERİ EŞLEŞMESİ"),
                 "üst seviyede eşleşme kolonu çizilmiş");
    }

    // Sonra uç seviye: kolon VAR, ÜRÜNLER ile DURUM arasında.
    QJsonObject tam = kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                                     0, 2, true);
    tam["matches"] = eslesmeler({{"hepsiburada", true}, {"n11", true}});
    QJsonObject eksik = kategoriDugumu("412", QString::fromUtf8("Sünger"),
                                       0, 0, true);
    eksik["matches"] = eslesmeler({{"hepsiburada", true}, {"n11", false}});

    QJsonArray uc;
    uc.append(tam);
    uc.append(eksik);
    gorunum->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(t->columnCount(), 6);
    QCOMPARE(t->horizontalHeaderItem(2)->text(), QString::fromUtf8("ÜRÜNLER"));
    QCOMPARE(t->horizontalHeaderItem(3)->text(), QString::fromUtf8("DURUM"));
    QCOMPARE(t->horizontalHeaderItem(4)->text(),
             QString::fromUtf8("PAZARYERİ EŞLEŞMESİ"));
    QCOMPARE(t->horizontalHeaderItem(5)->text(),
             QString::fromUtf8("İŞLEMLER"));

    // BAŞLIKLAR ORTALI, kategori adı hariç.
    QCOMPARE(t->horizontalHeaderItem(0)->textAlignment(),
             int(Qt::AlignLeft | Qt::AlignVCenter));
    for (int i = 1; i < t->columnCount(); ++i) {
        QCOMPARE(t->horizontalHeaderItem(i)->textAlignment(),
                 int(Qt::AlignCenter));
    }

    // HER PAZARYERİ ÇİP OLARAK LİSTEDE, eşleşmesi olmayan da.
    const QList<QLabel *> tamCip = cipler(t, 0, 4);
    QCOMPARE(tamCip.size(), 2);
    for (QLabel *c : tamCip) {
        QCOMPARE(cipDurumu(c), QString("resolved"));
    }

    // EŞLEŞMEYEN PAZARYERİ SÖNÜK DURUYOR ama listeden düşmüyor: düşseydi
    // kullanıcı o pazaryerini aklından çıkarır, ilan açarken şaşırırdı.
    const QList<QLabel *> eksikCip = cipler(t, 1, 4);
    QCOMPARE(eksikCip.size(), 2);
    bool sonukVar = false;
    for (QLabel *c : eksikCip) {
        if (cipDurumu(c) != QString("resolved")) sonukVar = true;
    }
    QVERIFY2(sonukVar, "eşleşmeyen pazaryeri kesin eşleşmiş gibi duruyor");

    delete gorunum;
}

// DÖRT ÇÖZÜM DURUMU ÇİPTE AYRI GÖRÜNÜYOR (ADR-0046 §3).
void EkranTestleri::eslesmeKolonuDortDurumuAyriCiziyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1400, 700);
    gorunum->show();

    QJsonObject k = kategoriDugumu("1", QString::fromUtf8("Karışık"),
                                   0, 0, true);
    k["matches"] = QJsonArray{
        durumluEslesme("hepsiburada", "resolved", QString::fromUtf8("Şapka")),
        durumluEslesme("n11", "default", QString::fromUtf8("Kadın Şapka"),
                       QString::fromUtf8("Cinsiyet")),
        durumluEslesme("pazarama", "unavailable"),
        durumluEslesme("trendyol", "manual")};

    QJsonArray uc;
    uc.append(k);
    gorunum->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    const QList<QLabel *> c = cipler(gorunum->tablo(), 0, 4);
    QCOMPARE(c.size(), 4);

    QSet<QString> durumlar;
    for (QLabel *x : c) durumlar.insert(cipDurumu(x));
    QVERIFY2(durumlar.contains(QString("resolved")), "kesin durum yok");
    QVERIFY2(durumlar.contains(QString("default")), "varsayılan durum yok");
    QVERIFY2(durumlar.contains(QString("unavailable")), "karşılıksız durum yok");
    QVERIFY2(durumlar.contains(QString("manual")), "elle seçim durumu yok");

    delete gorunum;
}

// VARSAYILAN ÇİP HANGİ ÖZNİTELİĞİN BEKLENDİĞİNİ İPUCUNDA SÖYLÜYOR.
void EkranTestleri::eslesmeKolonuVarsayilandaBeklenenOznitelikYaziyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1400, 700);
    gorunum->show();

    QJsonObject k = kategoriDugumu("1", QString::fromUtf8("Bavul"), 0, 0, true);
    k["matches"] = QJsonArray{
        durumluEslesme("hepsiburada", "default",
                       QString::fromUtf8("Bavul & Valiz"),
                       QString::fromUtf8("Boyut"))};

    QJsonArray uc;
    uc.append(k);
    gorunum->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    const QList<QLabel *> c = cipler(gorunum->tablo(), 0, 4);
    QCOMPARE(c.size(), 1);
    QCOMPARE(cipDurumu(c[0]), QString("default"));
    QVERIFY2(c[0]->toolTip().contains(QString::fromUtf8("Boyut")),
             qPrintable("beklenen öznitelik ipucunda yok: " + c[0]->toolTip()));
    QVERIFY2(c[0]->toolTip().contains(QString::fromUtf8("Bavul & Valiz")),
             qPrintable("varsayılan hedef ipucunda yok: " + c[0]->toolTip()));

    delete gorunum;
}

// UYARI AYRI BİR ÇİP OLARAK GÖRÜNÜYOR ve metni ipucunda.
//
// Yalnız ipucunda olsaydı kullanıcı fareyi üstüne getirmeden uyarının
// varlığını hiç öğrenemez, kategoriyi seçip geçerdi (ADR-0046 §4).
void EkranTestleri::eslesmeKolonuUyariyiHemHucredeHemIpucundaGosteriyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1400, 700);
    gorunum->show();

    const QString uyari = QString::fromUtf8(
        "N11 puzzle'ı parça sayısına göre bölüyor; kategoriyi kontrol edin.");

    QJsonObject k = kategoriDugumu("828", QString::fromUtf8("Puzzle"),
                                   0, 0, true);
    k["matches"] = QJsonArray{
        durumluEslesme("hepsiburada", "resolved", QString::fromUtf8("Puzzle"),
                       QString(), uyari),
        durumluEslesme("n11", "resolved", QString::fromUtf8("1000 Parça"),
                       QString(), uyari)};

    QJsonArray uc;
    uc.append(k);
    gorunum->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    const QList<QLabel *> c = cipler(gorunum->tablo(), 0, 4);
    // İki pazaryeri çipi + bir uyarı çipi.
    QCOMPARE(c.size(), 3);

    QLabel *uyariCipi = nullptr;
    for (QLabel *x : c) {
        if (x->text() == QString::fromUtf8("uyarı")) uyariCipi = x;
    }
    QVERIFY2(uyariCipi, "uyarı çipi çizilmemiş");
    QVERIFY2(uyariCipi->toolTip().contains(QString::fromUtf8("parça sayısına")),
             qPrintable("uyarı metni ipucunda yok: " + uyariCipi->toolTip()));

    // EŞLEŞME KESİN OLMASINA RAĞMEN uyarı duruyor; durum değişmiyor.
    int kesin = 0;
    for (QLabel *x : c) {
        if (cipDurumu(x) == QString("resolved")) ++kesin;
    }
    QCOMPARE(kesin, 2);

    delete gorunum;
}

// STATUS ALANI OLMAYAN YANIT EKRANI KIRMIYOR.
//
// Arka ucun eski sürümü yalnız matched gönderiyor.
void EkranTestleri::eslesmeKolonuDurumsuzYanitiKirilmadanCiziyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1400, 700);
    gorunum->show();

    QJsonObject k = kategoriDugumu("1", QString::fromUtf8("Eski"), 0, 0, true);
    k["matches"] = eslesmeler({{"hepsiburada", true}, {"n11", true}});

    QJsonArray uc;
    uc.append(k);
    gorunum->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    const QList<QLabel *> c = cipler(gorunum->tablo(), 0, 4);
    QCOMPARE(c.size(), 2);
    for (QLabel *x : c) {
        QCOMPARE(cipDurumu(x), QString("resolved"));
    }

    delete gorunum;
}

// SEVİYE GEZİNME: alta iniliyor, yoldan geri dönülüyor.// SEVİYE GEZİNME: alta iniliyor, yoldan geri dönülüyor.
void EkranTestleri::akilliSeviyeGezinmeIniyorVeCikiyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1100, 700);
    gorunum->show();
    QSignalSpy istekler(gorunum, &SmartCategoryBrowser::seviyeIstendi);

    QJsonArray kok;
    kok.append(kategoriDugumu("40", QString::fromUtf8("Temizlik"), 2, 0, false));
    gorunum->seviyeyiCiz(akilliSeviye(kok, QJsonArray()));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = gorunum->tablo();

    // ALTA İNME: satıra çift tıklama.
    //
    // ÖNCE TEK TIK: ekransız pencerede ilk etkileşim çift tıklama olursa
    // Qt onu çift tıklama saymıyor (basılan satır henüz işaretli değil).
    // Kullanıcı da satırı önce seçip sonra çift tıklıyor.
    const QPoint nokta = t->visualItemRect(t->item(0, 0)).center();
    QTest::mouseClick(t->viewport(), Qt::LeftButton, Qt::NoModifier, nokta);
    QTest::mouseDClick(t->viewport(), Qt::LeftButton, Qt::NoModifier, nokta);
    QCOMPARE(istekler.count(), 1);
    QCOMPARE(istekler.takeFirst().at(0).toString(), QString("40"));

    // İnilen seviye çizildi: yol şeridi iki basamak taşıyor.
    QJsonArray alt;
    alt.append(kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                              0, 1, true));
    QJsonArray yol;
    yol.append(yolAdimi("40", QString::fromUtf8("Temizlik")));
    yol.append(yolAdimi("411", QString::fromUtf8("Çöp Poşeti")));
    gorunum->seviyeyiCiz(akilliSeviye(alt, yol));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    // UÇ SATIRA ÇİFT TIKLAMA SEVİYE İSTEMİYOR: altı yok.
    const QPoint ucNokta = t->visualItemRect(t->item(0, 0)).center();
    QTest::mouseClick(t->viewport(), Qt::LeftButton, Qt::NoModifier, ucNokta);
    QTest::mouseDClick(t->viewport(), Qt::LeftButton, Qt::NoModifier, ucNokta);
    QCOMPARE(istekler.count(), 0);

    // YOLDAN GERİ DÖNME: son basamak tıklanmıyor, öncekiler tıklanıyor.
    const auto adimlar = gorunum->yolSeridi()->findChildren<QPushButton *>();
    QPushButton *kokDugme = nullptr;
    QPushButton *ortaAdim = nullptr;
    QPushButton *sonAdim = nullptr;
    for (QPushButton *d : adimlar) {
        if (d->objectName() == "yolKok") kokDugme = d;
        if (d->objectName() == "yolAdim") ortaAdim = d;
        if (d->objectName() == "yolSon") sonAdim = d;
    }
    QVERIFY2(kokDugme && ortaAdim && sonAdim, "yol şeridi kurulmamış");
    QVERIFY2(!sonAdim->isEnabled(), "bulunulan basamak tıklanabilir");
    QVERIFY2(sonAdim->text().startsWith(QString::fromUtf8("Çöp Poşeti")),
             qPrintable("bulunulan basamağın adı: " + sonAdim->text()));

    // KATEGORİ SAYISI YOL ŞERİDİNDE, sayfanın tepesinde değil: sayı
    // "bu seviyede kaç kategori var" sorusunun cevabı ve o soru listenin
    // başında anlamlı.
    QVERIFY2(sonAdim->text().contains(QString::fromUtf8("1 kategori")),
             qPrintable("kategori sayısı yol şeridinde yok: " + sonAdim->text()));

    ortaAdim->click();
    QCOMPARE(istekler.count(), 1);
    QCOMPARE(istekler.takeFirst().at(0).toString(), QString("40"));

    kokDugme->click();
    QCOMPARE(istekler.count(), 1);
    // KÖK BOŞ KİMLİKLE İSTENİYOR.
    QVERIFY2(istekler.takeFirst().at(0).toString().isEmpty(),
             "kök isteği boş kimlikle gitmedi");

    delete gorunum;
}

// KAYNAK CEVAP VERMEDİĞİNDE BOŞ TABLO DEĞİL AÇIK HATA.
void EkranTestleri::akilliKaynakKapandigindaHataGoruluyor()
{
    auto *gorunum = new SmartCategoryBrowser;
    gorunum->resize(1100, 700);
    gorunum->show();

    // Önce dolu bir seviye: hata gelince satırların gitmesi gerekiyor.
    QJsonArray kok;
    kok.append(kategoriDugumu("40", QString::fromUtf8("Temizlik"), 2, 0, false));
    gorunum->seviyeyiCiz(akilliSeviye(kok, QJsonArray()));
    QCoreApplication::processEvents();
    QCOMPARE(gorunum->tablo()->rowCount(), 1);

    gorunum->hataGoster(QString::fromUtf8(
        "Kategori kaynağına ulaşılamıyor. Ağaç gösterilemiyor."));
    gorunum->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!gorunum->tablo()->isVisible(), "hata varken tablo duruyor");
    QCOMPARE(gorunum->tablo()->rowCount(), 0);
    QVERIFY2(gorunum->durumYazisi()->isVisible(), "hata yazısı görünmüyor");
    QVERIFY2(gorunum->durumYazisi()->text().contains(
                 QString::fromUtf8("ulaşılamıyor")),
             qPrintable("hata metni sebebi söylemiyor: " +
                        gorunum->durumYazisi()->text()));
    // HATA BOŞ DURUMDAN AYRI GÖRÜNÜYOR: ikisi aynı görünürse kullanıcı
    // veri kaybettiğini sanıyor.
    QCOMPARE(gorunum->durumYazisi()->objectName(), QString("akilliDurumHata"));

    delete gorunum;
}

// DEĞİŞİKLİK ŞERİDİ ÜÇ TÜRÜ AYRI GÖSTERİYOR.
void EkranTestleri::degisiklikSeridiUcTuruAyriGosteriyor()
{
    auto *serit = new CategoryChangeBanner;
    serit->resize(1100, 300);
    serit->show();

    QJsonArray liste;
    liste.append(agacDegisikligi(7, "added", QString::fromUtf8("Bebek > Biberon"),
                                 QString(), QString(), 0));
    liste.append(agacDegisikligi(8, "removed",
                                 QString::fromUtf8("Bebek > Diş Macunu"),
                                 QString(), QString(), 0));
    liste.append(agacDegisikligi(9, "renamed",
                                 QString::fromUtf8("Bebek > Islak Mendil"),
                                 QString::fromUtf8("Islak Mendil"),
                                 QString::fromUtf8("Islak Havlu"), 0));
    serit->degisiklikleriCiz(degisiklikListesi(liste, 9));
    serit->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(serit->isVisible(), "şerit çizilmedi");
    const auto satirlar = serit->findChildren<QLabel *>("seritSatir");
    QCOMPARE(satirlar.size(), 3);

    QStringList metinler;
    for (QLabel *l : satirlar) metinler << l->text();
    const QString hepsi = metinler.join(" | ");

    // ÜÇ TÜR AYRI OKUNUYOR.
    QVERIFY2(hepsi.contains(QString::fromUtf8("yeni kategori")),
             qPrintable("eklenen satır yok: " + hepsi));
    QVERIFY2(hepsi.contains(QString::fromUtf8("kategori silindi")),
             qPrintable("silinen satır yok: " + hepsi));

    // AD DEĞİŞİKLİĞİNDE ESKİ VE YENİ AD BİRLİKTE: yalnız yenisi
    // yazılırsa hangi kategoriden bahsedildiği anlaşılmıyor.
    QVERIFY2(hepsi.contains(QString::fromUtf8("Islak Mendil")) &&
                 hepsi.contains(QString::fromUtf8("Islak Havlu")),
             qPrintable("eski/yeni ad eksik: " + hepsi));

    // PAZARYERİ VE YOL HER SATIRDA.
    for (const QString &m : metinler) {
        QVERIFY2(m.contains(QString("trendyol")),
                 qPrintable("pazaryeri yazılmamış: " + m));
        QVERIFY2(m.contains(QString::fromUtf8("Bebek")),
                 qPrintable("kategori yolu yazılmamış: " + m));
    }

    delete serit;
}

// ŞERİTTE ETKİLENEN ÜRÜN SAYISI YAZILI.
//
// "Diş Macunu silindi" tek başına haber; "senin 3 ürünün oradaydı"
// eyleme çağrı.
void EkranTestleri::degisiklikSeridiEtkilenenUrunSayisiniYaziyor()
{
    auto *serit = new CategoryChangeBanner;
    serit->resize(1100, 300);
    serit->show();

    QJsonArray liste;
    liste.append(agacDegisikligi(8, "removed",
                                 QString::fromUtf8("Bebek > Diş Macunu"),
                                 QString(), QString(), 3));
    liste.append(agacDegisikligi(9, "added",
                                 QString::fromUtf8("Bebek > Biberon"),
                                 QString(), QString(), 0));
    serit->degisiklikleriCiz(degisiklikListesi(liste, 9));
    serit->layout()->activate();
    QCoreApplication::processEvents();

    const auto etkiler = serit->findChildren<QLabel *>("seritEtki");
    // YALNIZ ÜRÜNÜ ETKİLEYEN SATIRDA: sıfır yazmak gürültü.
    QCOMPARE(etkiler.size(), 1);
    QVERIFY2(etkiler.first()->text().contains(QString("3")),
             qPrintable("etkilenen sayı yazılmamış: " +
                        etkiler.first()->text()));

    delete serit;
}

// "OKUDUM, KAPAT" ŞERİDİ KAPATIYOR VE SIRAYI BİLDİRİYOR.
void EkranTestleri::seritOkunduktanSonraGelmiyor()
{
    auto *serit = new CategoryChangeBanner;
    serit->resize(1100, 300);
    serit->show();

    QJsonArray liste;
    liste.append(agacDegisikligi(12, "removed",
                                 QString::fromUtf8("Bebek > Diş Macunu"),
                                 QString(), QString(), 1));
    serit->degisiklikleriCiz(degisiklikListesi(liste, 12));
    QCoreApplication::processEvents();
    QVERIFY2(serit->isVisible(), "şerit çizilmedi");

    QSignalSpy okunanlar(serit, &CategoryChangeBanner::okundu);
    serit->okudumDugmesi()->click();
    QCoreApplication::processEvents();

    QVERIFY2(!serit->isVisible(), "düğmeye basıldı, şerit kapanmadı");
    QCOMPARE(okunanlar.count(), 1);
    // GÖRÜLEN SIRA SUNUCUYA GİDİYOR: kullanıcı EKRANDA GÖRDÜĞÜ kadarını
    // okumuş sayılıyor.
    QCOMPARE(okunanlar.takeFirst().at(0).toLongLong(), 12LL);

    // SAYFA YENİDEN AÇILINCA ŞERİT GELMİYOR: sunucu artık okunmamış
    // kayıt vermiyor.
    serit->degisiklikleriCiz(degisiklikListesi(QJsonArray(), 12));
    QCoreApplication::processEvents();
    QVERIFY2(!serit->isVisible(), "okunan şerit geri geldi");

    delete serit;
}

// OKUNMAMIŞ DEĞİŞİKLİK YOKKEN ŞERİT HİÇ ÇİZİLMİYOR.
void EkranTestleri::okunmamisDegisiklikYokkenSeritCizilmiyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductCategoryPage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kaynakAyariniUygula(kaynakAyari("smart"));

    sayfa->serit()->degisiklikleriCiz(degisiklikListesi(QJsonArray(), 0));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!sayfa->serit()->isVisible(), "boş şerit çizilmiş");
    QCOMPARE(sayfa->serit()->findChildren<QLabel *>("seritSatir").size(), 0);

    // ŞERİT YER KAPLAMIYOR: içerik, sayfa başlığının hemen altında
    // başlıyor. Gizli ama yer tutan bir kutu sayfayı aşağı itiyordu.
    //
    // ÖLÇÜM NOKTASI BAŞLIK, eski işlem kartı değil: o kart kaldırıldı
    // (ekle/güncelle/sil sistem sayfasına indi, ayar düğmesi başlık
    // satırına çıktı).
    QLabel *baslik = sayfa->findChild<QLabel *>("pageTitle");
    QVERIFY2(baslik, "sayfa başlığı bulunamadı");
    QWidget *baslikSatiri = baslik->parentWidget();
    const int kartAlt = baslikSatiri->mapTo(sayfa, QPoint(0, 0)).y() +
                        baslikSatiri->height();
    const int bosBosluk =
        sayfa->yigin()->mapTo(sayfa, QPoint(0, 0)).y() - kartAlt;
    QVERIFY2(bosBosluk < 30,
             qPrintable(QString("gizli şerit %1 px yer tutuyor")
                            .arg(bosBosluk)));

    // Değişiklik gelince şerit araya giriyor ve içeriği aşağı itiyor.
    QJsonArray liste;
    liste.append(agacDegisikligi(5, "removed",
                                 QString::fromUtf8("Bebek > Diş Macunu"),
                                 QString(), QString(), 2));
    sayfa->serit()->degisiklikleriCiz(degisiklikListesi(liste, 5));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(sayfa->serit()->isVisible(), "şerit çizilmedi");
    const int doluBosluk =
        sayfa->yigin()->mapTo(sayfa, QPoint(0, 0)).y() - kartAlt;
    QVERIFY2(doluBosluk > bosBosluk + 20,
             qPrintable(QString("şerit yer açmadı: %1 -> %2")
                            .arg(bosBosluk).arg(doluBosluk)));

    delete sayfa;
    delete api;
}

// ÜRÜN FORMU AKILLI MODDA SEÇ DÜĞMESİ GÖSTERİYOR, AÇILIR KUTU DEĞİL.
//
// Yirmi binden fazla kategori açılır kutuya sığmıyor ve kutu
// kaydırılamaz hâle geliyor.
void EkranTestleri::urunFormuAkilliModdaSecDugmesiGosteriyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1200, 900);
    form->show();

    form->kategoriKaynaginiUygula(kaynakAyari("system"));
    form->layout()->activate();
    QCoreApplication::processEvents();
    QCOMPARE(form->kategoriYigini()->currentIndex(), 0);
    QVERIFY2(form->kategoriKutusu()->isVisible(),
             "sistem modunda açılır kutu yok");
    QVERIFY2(!form->akilliKategoriKutusu()->isVisible(),
             "sistem modunda arama kutusu da duruyor");

    form->kategoriKaynaginiUygula(kaynakAyari("smart"));
    form->layout()->activate();
    QCoreApplication::processEvents();
    QCOMPARE(form->kategoriYigini()->currentIndex(), 1);
    QVERIFY2(form->akilliKategoriKutusu()->isVisible(),
             "akıllı modda arama kutusu gelmedi");
    QVERIFY2(!form->kategoriKutusu()->isVisible(),
             "akıllı modda açılır kutu hâlâ duruyor");

    // KUTU BOŞ BAŞLIYOR ama ne yapılacağını SÖYLÜYOR: boş bir satır
    // seçim yapıldığı izlenimi veriyordu.
    QVERIFY2(form->akilliKategoriKutusu()->text().isEmpty(),
             "arama kutusu dolu başlıyor");
    QVERIFY2(form->akilliKategoriKutusu()->placeholderText().contains(
                 QString::fromUtf8("seç")),
             qPrintable("ipucu yazısı: " +
                        form->akilliKategoriKutusu()->placeholderText()));

    // KUTUYA YAZILMIYOR: seçim panelden yapılıyor.
    QVERIFY2(form->akilliKategoriKutusu()->isReadOnly(),
             "kategori kutusuna elle yazılabiliyor");

    QJsonObject aday = kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                                      0, 0, true);
    form->akilliKategoriyiSec(aday);
    QCOMPARE(form->akilliKategoriKutusu()->text(),
             QString::fromUtf8("Çöp Poşeti"));
    QVERIFY2(form->akilliKategoriKutusu()->toolTip().contains(
                 QString::fromUtf8(" > ")),
             qPrintable("yol ipucunda yok: " +
                        form->akilliKategoriKutusu()->toolTip()));

    delete form;
    delete api;
}

// ÜRÜN FORMU KOŞULLU KATEGORİDE NE EKSİK OLDUĞUNU YAZIYOR (ADR-0046 §1).
//
// Seçilen uç kategorinin hedef karşılığı bir özniteliğe bağlıysa kullanıcı
// o alanı doldurmadan kategori kesinleşmiyor. Formda yazılmazsa kullanıcı
// ürünü kaydeder ve hatayı ancak ilan açarken görürdü.
void EkranTestleri::urunFormuKosulluKategoridePeklenenOznitelikYaziyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1200, 900);
    form->show();
    form->kategoriKaynaginiUygula(kaynakAyari("smart"));
    form->kanallariCiz(QJsonArray{
        kanalKaydi("hepsiburada", QString::fromUtf8("Hepsiburada"),
                   "#FF6000", true),
        kanalKaydi("n11", QString::fromUtf8("N11"), "#8B5CF6", true),
    });
    form->layout()->activate();
    QCoreApplication::processEvents();

    QJsonObject secim = kategoriDugumu("394", QString::fromUtf8("Şapka"),
                                       0, 0, true);
    secim["matches"] = QJsonArray{
        durumluEslesme("hepsiburada", "default", QString::fromUtf8("Şapka"),
                       QString::fromUtf8("Cinsiyet")),
        durumluEslesme("n11", "unavailable")};

    form->akilliKategoriyiSec(secim);
    form->layout()->activate();
    QCoreApplication::processEvents();

    // UYARI KENDİ PAZARYERİNİN KUTUSUNDA.
    //
    // Önce bütün pazaryerlerinin durumu tek metinde birleşip SİSTEM
    // kategorisinin altında yazıyordu: kullanıcı kategoriyi seçtiği
    // yerde başka bir pazaryerinin eksiğini okuyordu.
    QLabel *hb = form->kanalKategoriUyarisi("hepsiburada");
    QVERIFY2(hb != nullptr, "pazaryeri uyarı satırı hiç kurulmamış");
    QVERIFY2(hb->isVisibleTo(form->kanalKutusu("hepsiburada")),
             "koşullu eşleşmede pazaryeri uyarısı gizli");
    QVERIFY2(hb->text().contains(QString::fromUtf8("Cinsiyet")),
             qPrintable("beklenen öznitelik yazılmamış: " + hb->text()));

    QLabel *n11 = form->kanalKategoriUyarisi("n11");
    QVERIFY2(n11->isVisibleTo(form->kanalKutusu("n11")),
             "karşılığı olmayan pazaryerinin uyarısı gizli");
    QVERIFY2(n11->text().contains(QString::fromUtf8("karşılığı yok")),
             qPrintable("sebep yazılmamış: " + n11->text()));

    // SİSTEM KATEGORİSİNİN ALTINDA PAZARYERİ ADI GEÇMİYOR.
    QLabel *uyari = form->akilliKategoriUyarisi();
    QVERIFY2(uyari != nullptr, "uyarı satırı hiç kurulmamış");
    QVERIFY2(!uyari->text().contains(QString::fromUtf8("n11")),
             qPrintable("pazaryeri uyarısı kategori altında kalmış: "
                        + uyari->text()));

    delete form;
    delete api;
}

// KESİN EŞLEŞMEDE UYARI SATIRI HİÇ ÇİZİLMİYOR.
//
// Her kategoride bir satır göstermek formu seyrekleştiriyor ve uyarının
// anlamını yitirmesine yol açıyor: her yerde duran uyarı okunmuyor.
void EkranTestleri::urunFormuKesinKategorideUyariSatiriGizli()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1200, 900);
    form->show();
    form->kategoriKaynaginiUygula(kaynakAyari("smart"));
    form->layout()->activate();
    QCoreApplication::processEvents();

    QJsonObject secim = kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                                       0, 0, true);
    secim["matches"] = QJsonArray{
        durumluEslesme("hepsiburada", "resolved", QString::fromUtf8("Çöp Poşeti")),
        durumluEslesme("n11", "resolved", QString::fromUtf8("Çöp Torbası"))};

    form->akilliKategoriyiSec(secim);
    form->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!form->akilliKategoriUyarisi()->isVisibleTo(form),
             qPrintable("kesin eşleşmede uyarı satırı çizilmiş: " +
                        form->akilliKategoriUyarisi()->text()));

    delete form;
    delete api;
}

// SEÇME PENCERESİ ÜST KATEGORİYİ REDDEDİYOR VE SEBEBİNİ YAZIYOR.
//
// Ürün yalnız uç kategoriye bağlanıyor (ADR-0044 §6). Sunucu da
// reddediyor; ama kullanıcıyı formu doldurduktan sonra hata mesajına
// düşürmek yerine pencere baştan söylüyor.
void EkranTestleri::kategoriSecmePenceresiUstKategoriyiReddediyor()
{
    auto *api = new ApiClient;
    auto *pencere = new CategoryPickerDialog(api, "satici-1");
    pencere->resize(800, 600);
    pencere->show();

    // OLAYLAR ÖNCE BOŞALTILIYOR: pencere açılırken kaynağa istek atıyor,
    // o istek testte başarısız oluyor ve geri çağrımı tabloyu temizliyor.
    // Tablo bu yüzden olaylar işlendikten SONRA dolduruluyor ve
    // doldurduktan sonra bir daha olay işlenmiyor.
    pencere->layout()->activate();
    QCoreApplication::processEvents();

    QJsonArray ust;
    ust.append(kategoriDugumu("40", QString::fromUtf8("Temizlik"), 2, 0, false));
    pencere->gorunum()->seviyeyiCiz(akilliSeviye(ust, QJsonArray()));

    pencere->gorunum()->tablo()->setCurrentCell(0, 0);
    QVERIFY2(!pencere->secimiDene(), "üst kategori seçilebildi");
    QVERIFY2(pencere->uyari()->isVisible(), "uyarı gösterilmedi");
    QVERIFY2(pencere->uyari()->text().contains(
                 QString::fromUtf8("üst kategori")),
             qPrintable("uyarı sebebi söylemiyor: " +
                        pencere->uyari()->text()));
    QVERIFY2(pencere->secilen().isEmpty(), "reddedilen seçim kaydedilmiş");

    // UÇ KATEGORİ SEÇİLİYOR ve uyarı kalkıyor.
    QJsonArray uc;
    QJsonObject poset = kategoriDugumu("411", QString::fromUtf8("Çöp Poşeti"),
                                       0, 2, true);
    poset["matches"] = eslesmeler({{"hepsiburada", true}});
    uc.append(poset);
    pencere->gorunum()->seviyeyiCiz(akilliSeviye(uc, QJsonArray()));

    pencere->gorunum()->tablo()->setCurrentCell(0, 0);
    QVERIFY2(pencere->secimiDene(), "uç kategori seçilemedi");
    QVERIFY2(!pencere->uyari()->isVisible(), "uyarı hâlâ duruyor");
    QCOMPARE(pencere->secilen()["external_id"].toString(), QString("411"));

    delete pencere;
    delete api;
}

// ─────────────────────────────────────────────────────────────────────
// Tekil Ürün Ekle: varyant, kanal ve ekran kalitesi (change 19)
// ─────────────────────────────────────────────────────────────────────

namespace {

// SahteApi, sunucu yerine hazır yanıt veren istemci.
//
// NEDEN GEREKLİ: ürün formu açılırken dört ayrı uca gidiyor ve
// satıcı listesi bu zincirin en sonunda çiziliyor. Zincir
// çalıştırılmadan yalnız çizim fonksiyonu test edilebiliyordu;
// üretimde o fonksiyonu kimsenin çağırmadığı hata böyle kaçtı.
//
// Yanıtlar SENKRON dönüyor: testin olay döngüsünü beklemesi
// gerekmiyor ve sıra her koşuda aynı.
class SahteApi : public ApiClient
{
public:
    QJsonArray platformlar;
    QJsonArray firmalar;
    QHash<QString, QJsonArray> baglantilar;   // firma kimliği -> bağlantılar

    // firma, kurulumun sahibi iş ortağı. Boşsa listedeki ilk kayıt.
    QString firma;
    QHash<QString, QJsonArray> sablonlar;     // kanal -> şablonlar

    void listPlatforms(
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, platformlar);
    }

    void listCatalogSellers(
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, firmalar);
    }

    void listConnections(const QString &firmaId,
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, baglantilar.value(firmaId));
    }

    // listChannelStores, sunucunun "ilan çekilebilen pazaryerleri ve
    // mağazaları" ucunu karşılar.
    //
    // YANIT firmalar VE baglantilar ALANLARINDAN TÜRETİLİYOR: test
    // verisi tek yerde duruyor. Sunucu da aynı iki veriden bu listeyi
    // üretiyor; doğrulanmamış bağlantı listeye girmiyor.
    void listChannelStores(
        std::function<void(bool, QJsonObject)> cb) override
    {
        // SIRA PLATFORM LİSTESİNDEN: QHash sırasız ve kenar her
        // koşuda başka sırada dizilirdi.
        QStringList sira;
        for (const auto &v : platformlar) {
            const QString kod = v.toObject()["key"].toString();
            if (!kod.isEmpty() && !sira.contains(kod)) sira.append(kod);
        }
        QStringList artanlar;
        for (const QJsonArray &liste : baglantilar) {
            for (const auto &b : liste) {
                const QString kod = b.toObject()["platform"].toString();
                if (kod.isEmpty() || sira.contains(kod)) continue;
                if (!artanlar.contains(kod)) artanlar.append(kod);
            }
        }
        artanlar.sort();
        sira += artanlar;

        QJsonArray kanallar;
        for (const QString &kod : sira) {
            QJsonArray magazalar;
            for (const auto &f : firmalar) {
                const QJsonObject firma = f.toObject();
                const QString id = firma["id"].toString();
                bool dogrulanmis = false;
                for (const auto &b : baglantilar.value(id)) {
                    const QJsonObject c = b.toObject();
                    if (c["platform"].toString() != kod) continue;
                    if (c["status"].toString() != "ok") continue;
                    dogrulanmis = true;
                    break;
                }
                if (!dogrulanmis) continue;
                QJsonObject kayit;
                kayit["id"] = id;
                kayit["name"] = firma["name"].toString();
                magazalar.append(kayit);
            }
            // HESABI OLMAYAN PAZARYERİ LİSTEDE HİÇ YOK.
            if (magazalar.isEmpty()) continue;
            QJsonObject kanal;
            kanal["channel"] = kod;
            kanal["stores"] = magazalar;
            kanallar.append(kanal);
        }

        QJsonObject yanit;
        yanit["channels"] = kanallar;
        // FİRMA KİMLİĞİ: sunucu `owner_partner_id` olarak veriyor ve
        // ekran onu `seller_id` yapıyor. Testte firma, listedeki ilk
        // iş ortağı.
        if (!firma.isEmpty())            yanit["owner_partner_id"] = firma;
        else if (!firmalar.isEmpty())
            yanit["owner_partner_id"] = firmalar.first().toObject()["id"];
        cb(true, yanit);
    }

    // Kanal alan kuralları ve türetilmiş değer önizlemesi.
    QJsonArray kanalKurallari;
    QJsonArray kanalOnizlemesi;

    void listCatalogChannelRules(
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, kanalKurallari);
    }

    void previewCatalogChannelValues(const QJsonObject &,
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, kanalOnizlemesi);
    }

    // Kategori ağacı: seviye başına kayıt. Anahtar üst kategorinin
    // kimliği; kök seviye boş anahtarda duruyor.
    QHash<QString, QJsonArray> agac;

    // istenenPazaryeri, son istenen ağacın pazaryeri. Test her
    // pazaryerinin KENDİ ağacının istendiğini buradan doğruluyor.
    QString istenenPazaryeri;

    // kanalOznitelikleri, kanal koduna göre öznitelik formu.
    QHash<QString, QJsonObject> kanalOznitelikleri;

    void listCatalogChannelAttributes(const QString &, const QString &kanal,
        const QString &, bool,
        std::function<void(bool, QJsonObject)> cb) override
    {
        if (!kanalOznitelikleri.contains(kanal)) { cb(false, {}); return; }
        cb(true, kanalOznitelikleri.value(kanal));
    }

    void listCatalogCategoryTree(const QString &, const QString &ust,
        const QString &pazaryeri,
        std::function<void(bool, QJsonObject, QString)> cb) override
    {
        istenenPazaryeri = pazaryeri;
        QJsonObject veri;
        veri["categories"] = agac.value(ust);
        veri["mode"] = "smart";
        cb(true, veri, QString());
    }

    // sablonSemasi, kanal koduna göre şablon form şeması.
    QHash<QString, QJsonArray> sablonSemasi;

    // sablonIstekleri, listCatalogTransferTemplates çağrılarında
    // gönderilen firma kimlikleri. Test sayfanın kimliği KENDİ
    // çözdüğünü buradan doğruluyor.
    QStringList sablonIstekleri;

    // kaydedilenSablon, son kaydetme isteğinin gövdesi.
    QJsonObject kaydedilenSablon;
    int         kayitSayisi = 0;

    void listCatalogTransferTemplates(const QString &firmaId,
        const QString &kanal,
        const QString &, std::function<void(bool, QJsonObject)> cb) override
    {
        sablonIstekleri << firmaId;
        QJsonObject veri;
        veri["channel"] = kanal;
        veri["templates"] = sablonlar.value(kanal);
        veri["schema"] = sablonSemasi.value(kanal);
        cb(true, veri);
    }

    void createCatalogTransferTemplate(const QJsonObject &govde,
        std::function<void(bool, QJsonObject, QString)> cb) override
    {
        kaydedilenSablon = govde;
        ++kayitSayisi;
        cb(true, QJsonObject(), QString());
    }

    // ── Satici / Pazaryeri Urunleri ekrani ──
    //
    // ilanYaniti sunucunun donecegi govde; istek* alanlari ekranin NE
    // gonderdigini sakliyor. Kova adlari ekranda yazili olmadigi icin
    // testin tek kaniti isteğe giden anahtar/deger ciftleri.
    QJsonObject ilanYaniti;
    QList<QPair<QString, QString>> istekSuzgecleri;
    QStringList istekSebepleri;
    QString     istekKanali;
    QString     istekMense;      // `origin` — firma/dropshipping
    QString     istekSatici;        // `seller_id` — FİRMA
    QString     istekHedefMagaza;   // `target_partner_id` — MAĞAZA
    int         istekSayisi = 0;

    void listSellerListings(const QString &sellerId,
        const QString &targetPartnerId,
        const QString &channel,
        const QList<QPair<QString, QString>> &filters,
        const QStringList &reasons, const QString &,
        const QString &origin,
        int, int, std::function<void(bool, QJsonObject)> cb) override
    {
        istekSatici = sellerId;
        istekHedefMagaza = targetPartnerId;
        istekKanali = channel;
        istekSuzgecleri = filters;
        istekSebepleri = reasons;
        istekMense = origin;
        ++istekSayisi;

        // GECİKMELİ KİP: yanıt hemen dönmüyor, kuyruğa giriyor. Test
        // yanıtları İSTEDİĞİ SIRADA saldığı için gerçek hayattaki
        // yarış — büyük yanıt küçüğünden sonra gelmesi — taklit
        // edilebiliyor.
        if (gecikmeli) {
            const QJsonObject govde = ilanYaniti;
            bekleyenYanitlar.append([cb, govde] { cb(true, govde); });
            return;
        }
        cb(true, ilanYaniti);
    }

    // CANLI TAZELEME SAHTE: gerçek ağ çağrısı yapmıyor. "skipped"
    // dönüyor ki ekran göstergeyi hemen kapatsın, poll başlamasın.
    int refreshSayisi = 0;
    QString refreshYanit = QStringLiteral("skipped");  // started/running/skipped
    void refreshSellerListings(const QString &, const QString &,
        const QString &,
        std::function<void(bool, QString, QString)> cb) override
    {
        ++refreshSayisi;
        cb(true, refreshYanit, QString());
    }
    void sellerListingsRefreshStatus(const QString &, const QString &,
        const QString &,
        std::function<void(bool, bool, QString)> cb) override
    {
        cb(true, false, QString());
    }

    // gecikmeli / bekleyenYanitlar, yanıtların elle salınması için.
    bool gecikmeli = false;
    QList<std::function<void()>> bekleyenYanitlar;

    // yanitiSal, kuyruktaki bir yanıtı döndürür.
    void yanitiSal(int sira)
    {
        if (sira < 0 || sira >= bekleyenYanitlar.size()) return;
        bekleyenYanitlar[sira]();
    }
};

// platformKaydi, listPlatforms yanıtındaki bir satır.
QJsonObject platformKaydi(const QString &anahtar, const QString &etiket,
                          const QString &renk)
{
    QJsonObject p;
    p["key"] = anahtar;
    p["label"] = etiket;
    p["color"] = renk;
    p["can_connect"] = true;
    // SATIŞ KANALI BAYRAĞI: ürün ekleme ekranı buna bakıyor. Kargo
    // entegrasyonunda bu bayrak kapalı ve kutu hiç çizilmiyor.
    p["sales_channel"] = true;
    p["product_upload"] = true;
    return p;
}

// firmaKaydi, katalog firma listesindeki bir satır.
QJsonObject firmaKaydi(const QString &kimlik, const QString &ad)
{
    QJsonObject f;
    f["id"] = kimlik;
    f["name"] = ad;
    return f;
}

// baglantiKaydi, bir firmanın bir pazaryerindeki hesabı.
QJsonObject baglantiKaydi(const QString &platform, const QString &durum)
{
    QJsonObject c;
    c["platform"] = platform;
    c["status"] = durum;
    return c;
}

// urunFormuKur, dolu bir ürün formu kurar.
//
// Kanal listesi, satıcılar ve öznitelikler VERİDEN veriliyor: ekranda
// kanal adı geçen koşul olsaydı uydurulmuş kanal çizilmezdi.
ProductEditForm *urunFormuKur(ApiClient *api, int varyantSayisi = 1)
{
    auto *form = new ProductEditForm(api);
    form->resize(1320, 980);
    form->show();
    form->yeniUrun("s1");
    while (form->varyantSayisi() < varyantSayisi) form->varyantEkle();
    form->layout()->activate();
    QCoreApplication::processEvents();
    return form;
}

// ikiKanal, biri ürün yükleyen iki kanal ve desteksiz bir üçüncü.
QJsonArray ucKanal()
{
    return QJsonArray{
        kanalKaydi("kanal-a", QString::fromUtf8("Kanal A"), "#1D4ED8", true),
        kanalKaydi("kanal-b", QString::fromUtf8("Kanal B"), "#B91C1C", true),
        kanalKaydi("kanal-c", QString::fromUtf8("Kanal C"), "#047857", false),
    };
}

} // namespace

// MENÜDEN AÇILAN FORM FİRMAYI KENDİ ÇÖZÜYOR.
//
// Bu testin kırılması, ürün ekleme sayfasının MENÜDEN girildiğinde
// bomboş açılması demek: firma kimliği olmayınca kategori, marka, ürün
// sahibi ve pazaryeri yüklemelerinin dördü de ilk satırda duruyor ve
// kullanıcı sebebini hiçbir yerde göremiyor. Tam olarak bu oldu —
// testler formun İÇİNİ sınıyordu, forma GİRİLEN YOLU değil.
void EkranTestleri::urunFormuMenudenAcilincaFirmayiKendiCozuyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1320, 980);
    form->show();

    // Menüden geliş: elde firma kimliği yok. Testte sunucu olmadığı
    // için istek başarısız dönüyor ve şerit açılıyor.
    form->yeniUrun();
    QCoreApplication::processEvents();

    QJsonObject firma;
    firma["id"] = "s1";
    firma["name"] = QString::fromUtf8("Yazan Teknoloji");
    form->firmaYanitiniUygula(true, QJsonArray{firma});
    QCoreApplication::processEvents();

    // FİRMA GELİNCE ŞERİT KAPANIYOR: yükleme düzeldiğinde eski uyarının
    // ekranda kalması kullanıcıyı olmayan bir hataya baktırırdı.
    auto *serit = form->findChild<QLabel *>("uyariSerit");
    QVERIFY2(serit == nullptr || !serit->isVisible(),
             "firma cozulmusken uyari seridi aciik");

    // Firma çözüldüğüne göre forma veri yazılabiliyor: ürün sahibi
    // listesi geldiğinde kutu doluyor.
    form->urunSahipleriniCiz(QJsonArray{firma});
    QCOMPARE(form->sahipKutusu()->count(), 2);

    delete form;
    delete api;
}

// PAZARYERİ KUTUSUNUN ALTINA SATICILAR YAZILIYOR.
//
// Bu testin kırılması, pazaryerini işaretleyen kullanıcının altında
// hiçbir satıcı görmemesi demek — ürün hiçbir hesaba gönderilemez.
// Tam olarak bu oldu: çizim fonksiyonu vardı ve testi de vardı, ama
// ÜRETİMDE KİMSE ÇAĞIRMIYORDU. Artık dağıtım adımı ayrı bir fonksiyon
// ve testi o adımı çağırıyor.
void EkranTestleri::urunFormuPazaryeriSaticilariniKutularaYaziyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->kanallariCiz(ucKanal());

    QJsonObject kanalBasina;
    kanalBasina["kanal-a"] = QJsonArray{
        kanalSaticisi("sat-1", QString::fromUtf8("Yazan Teknoloji"),
                      {QString::fromUtf8("Standart")}),
        kanalSaticisi("sat-2", QString::fromUtf8("Hamile Meyveleri"), {})};
    kanalBasina["kanal-b"] = QJsonArray{
        kanalSaticisi("sat-1", QString::fromUtf8("Yazan Teknoloji"), {})};

    form->kanalSaticilariniUygula(kanalBasina);
    QCoreApplication::processEvents();

    QVERIFY2(form->kanalSaticiKutusu("kanal-a", "sat-1") != nullptr,
             "birinci pazaryerinde birinci satici yok");
    QVERIFY2(form->kanalSaticiKutusu("kanal-a", "sat-2") != nullptr,
             "birinci pazaryerinde ikinci satici yok");
    QCOMPARE(form->kanalSaticiKutusu("kanal-a", "sat-2")->text(),
             QString::fromUtf8("Hamile Meyveleri"));

    // BAŞKA PAZARYERİNE SIZMIYOR: her pazaryerinin kendi hesapları var.
    QVERIFY2(form->kanalSaticiKutusu("kanal-b", "sat-2") == nullptr,
             "ikinci pazaryerinde olmayan satici cizilmis");

    delete form;
    delete api;
}

// FORM AÇILIŞ ZİNCİRİNİN TAMAMI: pazaryerleri ve ALTLARINDAKİ
// SATICILAR geliyor.
//
// Bu test formun yalnız çizim fonksiyonunu değil, AÇILDIĞINDA NE
// YAPTIĞINI sınıyor. Üretimdeki çağrı silinirse bu test kırılır —
// bir önceki test kırılmazdı, çünkü o çizimi kendisi çağırıyor.
//
// Doğrulanmamış bağlantı listeye girmiyor: durumu "ok" olmayan hesaba
// ürün gönderilemiyor.
void EkranTestleri::urunFormuAcilisZinciriSaticilariGetiriyor()
{
    auto *api = new SahteApi;
    api->platformlar = QJsonArray{
        platformKaydi("trendyol", QString::fromUtf8("Trendyol"), "#F27A1A"),
        platformKaydi("hepsiburada", QString::fromUtf8("Hepsiburada"),
                      "#FF6000")};

    QJsonObject firmaBir;
    firmaBir["id"] = "f1";
    firmaBir["name"] = QString::fromUtf8("Yazan Teknoloji");
    QJsonObject firmaIki;
    firmaIki["id"] = "f2";
    firmaIki["name"] = QString::fromUtf8("Hamile Meyveleri");
    api->firmalar = QJsonArray{firmaBir, firmaIki};

    api->baglantilar["f1"] = QJsonArray{
        baglantiKaydi("trendyol", "ok"),
        baglantiKaydi("hepsiburada", "ok")};
    // İkinci firmanın Hepsiburada hesabı DOĞRULANMAMIŞ.
    api->baglantilar["f2"] = QJsonArray{
        baglantiKaydi("trendyol", "ok"),
        baglantiKaydi("hepsiburada", "failed")};

    auto *form = new ProductEditForm(api);
    form->resize(1320, 980);
    form->show();
    form->yeniUrun();
    QCoreApplication::processEvents();

    QVERIFY2(form->kanalSecimKutusu("trendyol") != nullptr,
             "pazaryeri kutusu cizilmedi");

    QVERIFY2(form->kanalSaticiKutusu("trendyol", "f1") != nullptr,
             "Trendyol altinda birinci firma yok");
    QVERIFY2(form->kanalSaticiKutusu("trendyol", "f2") != nullptr,
             "Trendyol altinda ikinci firma yok");

    QVERIFY2(form->kanalSaticiKutusu("hepsiburada", "f1") != nullptr,
             "Hepsiburada altinda birinci firma yok");
    QVERIFY2(form->kanalSaticiKutusu("hepsiburada", "f2") == nullptr,
             "dogrulanmamis baglanti listeye girmis");

    delete form;
    delete api;
}

// ÜRÜN SAHİBİ KUTUSUNDA FİRMALAR DURUYOR, TEDARİKÇİLER DEĞİL.
//
// Ürün sahibi malın hangi FİRMANIN olduğunu söylüyor (ADR-0048 madde
// 4). Önceki hâlinde tedarikçi listesi çekiliyordu ve kutuda mal
// aldığımız şirketler çıkıyordu.
void EkranTestleri::urunFormuSahipKutusunaFirmalariKoyuyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QJsonObject bir;
    bir["id"] = "f1";
    bir["name"] = QString::fromUtf8("Yazan Teknoloji");
    QJsonObject iki;
    iki["id"] = "f2";
    iki["name"] = QString::fromUtf8("Hamile Meyveleri");
    form->urunSahipleriniCiz(QJsonArray{bir, iki});

    // İlk satır "seç" satırı; firmalar onun altında.
    QCOMPARE(form->sahipKutusu()->count(), 3);
    QCOMPARE(form->sahipKutusu()->itemText(1),
             QString::fromUtf8("Yazan Teknoloji"));
    QCOMPARE(form->sahipKutusu()->itemText(2),
             QString::fromUtf8("Hamile Meyveleri"));

    delete form;
    delete api;
}

// YARIM KALAN FORM SİLİNMİYOR.
//
// Kullanıcı ürün girerken başka sayfaya geçip dönebiliyor; her
// dönüşte form sıfırlanınca girilen her şey gidiyordu. Sayfa yöneticisi
// bu ölçüte bakıyor: dolu formu yeniden açmıyor.
void EkranTestleri::urunFormuYarimKalanFormuSilmiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QVERIFY2(!form->doluMu(), "bos form dolu sayildi");

    form->baslikKutusu()->setText(QString::fromUtf8("Korbell 3'lü"));
    QVERIFY2(form->doluMu(), "baslik yazildi ama form bos sayildi");

    form->baslikKutusu()->clear();
    QVERIFY2(!form->doluMu(), "baslik silindi ama form dolu sayildi");

    // Görsel de yarım kalmış form sayılıyor: adres yapıştırmak da emek.
    form->gorselUrlKutusu()->setText("https://ornek.test/kapak.jpg");
    emit form->gorselUrlKutusu()->returnPressed();
    QCoreApplication::processEvents();
    QVERIFY2(form->doluMu(), "gorsel eklendi ama form bos sayildi");

    delete form;
    delete api;
}

// KARGO ENTEGRASYONU PAZARYERİ LİSTESİNDE YOK.
//
// Kargonomi'ye ürün açılmıyor; oradan gönderi oluşturuluyor. Listeye
// girerse kullanıcıya olmayan bir seçenek sunulmuş oluyor.
void EkranTestleri::urunFormuKargoPlatformunuListelemiyor()
{
    auto *api = new SahteApi;
    QJsonObject kargo = platformKaydi("kargonomi",
        QString::fromUtf8("Kargonomi"), "#0EA5E9");
    kargo["sales_channel"] = false;
    api->platformlar = QJsonArray{
        platformKaydi("trendyol", QString::fromUtf8("Trendyol"), "#F27A1A"),
        kargo};

    QJsonObject firma;
    firma["id"] = "f1";
    firma["name"] = QString::fromUtf8("Yazan Teknoloji");
    api->firmalar = QJsonArray{firma};
    api->baglantilar["f1"] = QJsonArray{
        baglantiKaydi("trendyol", "ok"),
        baglantiKaydi("kargonomi", "ok")};

    auto *form = new ProductEditForm(api);
    form->resize(1320, 980);
    form->show();
    form->yeniUrun();
    QCoreApplication::processEvents();

    QVERIFY2(form->kanalSecimKutusu("trendyol") != nullptr,
             "pazaryeri kutusu cizilmedi");
    QVERIFY2(form->kanalSecimKutusu("kargonomi") == nullptr,
             "kargo entegrasyonu pazaryeri olarak cizilmis");

    delete form;
    delete api;
}

// DEĞİŞEN ALANIN YANINDA ⓘ DURUYOR VE SEBEBİ YAZIYOR.
//
// Kanal kuralı bir alanı değiştirdiğinde kullanıcı hangi kutunun neden
// değiştiğini görmeli. Tek bir not satırı yedi kutunun hangisine ait
// olduğunu söylemiyordu.
//
// NOTU OLMAYAN ALANDA SİMGE YOK: her kutunun yanında sürekli duran
// simge, bilgi taşıdığı yeri saklıyor.
void EkranTestleri::urunFormuDegisenAlaninYaninaBilgiSimgesiKoyuyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->kanallariCiz(ucKanal());
    form->kanalSatirlariniAc(1);

    QJsonObject deger = kanalDegeri(1, "kanal-a", "0008690000001",
                                    "KORBELL-3", "89,90");
    deger["notices"] = QJsonArray{
        kanalNotu("barcode", "8690000000001", "0008690000001",
                  QString::fromUtf8("bu kanal on üç hane istiyor"))};
    QJsonObject kurulum;
    kurulum["values"] = QJsonArray{deger};
    form->kanalDegerleriniCiz(kurulum);
    QCoreApplication::processEvents();

    QLabel *barkodBilgi = form->kanalAlanBilgisi(1, "kanal-a", "barcode");
    QVERIFY2(barkodBilgi != nullptr, "barkod icin bilgi simgesi yok");
    QVERIFY2(barkodBilgi->isVisible(),
             "degisen alanin yaninda simge gorunmuyor");
    QVERIFY2(barkodBilgi->toolTip().contains(QString::fromUtf8("on üç hane")),
             qPrintable("sebep ipucunda yok: " + barkodBilgi->toolTip()));

    QLabel *fiyatBilgi = form->kanalAlanBilgisi(1, "kanal-a", "sale_price");
    QVERIFY2(fiyatBilgi != nullptr, "fiyat icin bilgi simgesi yok");
    QVERIFY2(!fiyatBilgi->isVisible(),
             "kurali da notu da olmayan alanda simge gorunuyor");

    // KURAL GELİNCE SİMGE HER ALANDA DURUYOR: değer değişmese de
    // kullanıcı o pazaryerinin ne beklediğini görebilmeli.
    //
    // KURAL METNİ KANALDAN GELİYOR: ekranda kanal adı geçen koşul yok,
    // beşinci kanal eklendiğinde burada tek satır değişmiyor.
    QJsonObject kural;
    kural["channel"] = "kanal-a";
    kural["field"] = "sale_price";
    kural["text"] = QString::fromUtf8("Kanal A: fiyat iki haneye yuvarlanıyor.");
    form->kanalKurallariniUygula(QJsonArray{kural});
    QCoreApplication::processEvents();

    QVERIFY2(fiyatBilgi->isVisible(), "kural geldi ama simge gorunmuyor");
    QVERIFY2(fiyatBilgi->toolTip().contains(QString::fromUtf8("yuvarlanıyor")),
             qPrintable("kural ipucunda yok: " + fiyatBilgi->toolTip()));

    // NOT VARSA NOT ÖNDE: değerin ne olduğu, kuralın ne dediğinden acil.
    QJsonObject barkodKurali;
    barkodKurali["channel"] = "kanal-a";
    barkodKurali["field"] = "barcode";
    barkodKurali["text"] = QString::fromUtf8("Kanal A: barkod on üç hane.");
    form->kanalKurallariniUygula(QJsonArray{kural, barkodKurali});
    QCoreApplication::processEvents();
    const QString ipucu = barkodBilgi->toolTip();
    QVERIFY2(ipucu.indexOf(QString::fromUtf8("yerine")) <
                 ipucu.indexOf(QString::fromUtf8("on üç hane")),
             qPrintable("not kuraldan sonra yazilmis: " + ipucu));

    delete form;
    delete api;
}

// TÜRETİLMİŞ DEĞER SUNUCUDAN GELİYOR, EKRANDA HESAPLANMIYOR.
//
// Bu testin kırılması, barkodun sonuna hangi ekin geleceğini masaüstünün
// kendisinin bilmesi demek: aynı kural iki yerde yaşar ve biri
// ötekinden saparsa kullanıcı ekranda bir şey görüp kanala başkası
// gider.
//
// ELLE YAZILAN KORUNUYOR: kullanıcının düzeltmesi türetilmişle
// ezilmiyor.
void EkranTestleri::urunFormuTuretilmisDegeriSunucudanAliyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->kanallariCiz(ucKanal());
    form->kanalSatirlariniAc(1);

    // DÜZENLE -> yaz -> TAMAM: alan elle yazılmış işaretleniyor.
    form->kanalDuzenleDugmesi(1, "kanal-b")->click();
    form->kanalAlani(1, "kanal-b", "merchant_sku")->setText("ELLE-YAZDIM");
    form->kanalDuzenleDugmesi(1, "kanal-b")->click();

    QJsonObject a = kanalDegeri(1, "kanal-a", "ASADA_ty", "ADADA_ty", "22");
    a["notices"] = QJsonArray{
        kanalNotu("barcode", "ASADA", "ASADA_ty",
                  QString::fromUtf8("kanal son eki eklendi"))};
    QJsonObject b = kanalDegeri(1, "kanal-b", "00000000ASADA",
                                "ADADA_HB", "22");

    form->kanalOnizlemesiniUygula(1, QJsonArray{a, b});
    QCoreApplication::processEvents();

    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->text(),
             QString("ASADA_ty"));
    QCOMPARE(form->kanalAlani(1, "kanal-a", "merchant_sku")->text(),
             QString("ADADA_ty"));
    QCOMPARE(form->kanalAlani(1, "kanal-b", "barcode")->text(),
             QString("00000000ASADA"));

    // ELLE YAZILAN EZİLMEDİ.
    QCOMPARE(form->kanalAlani(1, "kanal-b", "merchant_sku")->text(),
             QString("ELLE-YAZDIM"));

    // NOT ⓘ'YE GEÇTİ.
    QLabel *bilgi = form->kanalAlanBilgisi(1, "kanal-a", "barcode");
    QVERIFY2(bilgi != nullptr && bilgi->isVisible(),
             "turetilen alanin yaninda simge yok");
    QVERIFY2(bilgi->toolTip().contains(QString::fromUtf8("son eki")),
             qPrintable("sebep ipucunda yok: " + bilgi->toolTip()));

    delete form;
    delete api;
}

// FİRMA OKUNAMAZSA SEBEBİ EKRANDA YAZIYOR.
//
// Sessiz boş form en kötü hâl: kullanıcı kutuların neden dolmadığını
// göremiyor. Açılır pencere de kullanılmıyor — sayfa her açıldığında
// önüne pencere çıkan ekran kullanılamaz hâle geliyor.
void EkranTestleri::urunFormuFirmaOkunamayincaSebebiYaziyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1320, 980);
    form->show();

    form->yeniUrun();
    form->firmaYanitiniUygula(false, QJsonArray{});
    QCoreApplication::processEvents();

    auto *serit = form->findChild<QLabel *>("uyariSerit");
    QVERIFY2(serit != nullptr, "durum seridi yok");
    QVERIFY2(serit->isVisible(), "firma okunamadi ama sebep yazilmamis");
    QVERIFY2(serit->text().contains(QString::fromUtf8("Firma")),
             qPrintable(QString("sebep anlasilmiyor: %1").arg(serit->text())));

    delete form;
    delete api;
}

// ÜÇ BÖLÜM SIRAYLA: Genel Bilgiler · Varyantlar · Pazaryerleri.
//
// "ÜRÜN KALEMLERİ" ayrı bir bölüm değil artık: kalem bağı varyanta
// indi (ADR-0049 §1) ve her varyantın kendi kalem tablosu var. Ayrı
// bölüm dururken bir ürünün bütün varyantları aynı kalemlere bakıyor
// ve hepsi aynı stok sayısını üretiyordu.
void EkranTestleri::urunFormuDortBolumuSirasiylaGosteriyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QStringList basliklar;
    for (QLabel *l : form->findChildren<QLabel *>("kartBaslik")) {
        basliklar << l->text();
    }

    const int genel = basliklar.indexOf(QString::fromUtf8("GENEL BİLGİLER"));
    const int varyant = basliklar.indexOf(QString::fromUtf8("VARYANTLAR"));
    const int kanal = basliklar.indexOf(QString::fromUtf8("PAZARYERLERİ"));

    QVERIFY2(genel >= 0 && varyant >= 0 && kanal >= 0,
             qPrintable("bölüm başlıkları: " + basliklar.join(" | ")));
    QVERIFY2(genel < varyant && varyant < kanal,
             qPrintable("bölüm sırası bozuk: " + basliklar.join(" | ")));
    QVERIFY2(!basliklar.contains(QString::fromUtf8("ÜRÜN KALEMLERİ")),
             "ürün düzeyinde kalem bölümü hâlâ duruyor");

    // KALEM TABLOSU VARYANTIN İÇİNDE.
    QVERIFY2(form->kalemTablosu(1) != nullptr,
             "varyantın kalem tablosu yok");
    QVERIFY2(form->kalemBosSatiri(1)->isVisibleTo(form),
             "bağsız varyantta boş durum yazısı görünmüyor");

    // İKİ DÜĞME, İKİ KOMUT.
    QCOMPARE(form->kaydetDugmesi()->text(),
             QString::fromUtf8("Sadece Sisteme Ekle"));
    QCOMPARE(form->kanallaraEkleDugmesi()->text(),
             QString::fromUtf8("Sisteme ve Pazaryerlerine Ekle"));

    delete form;
    delete api;
}

// KALEM BAĞI VARYANTA YAZILIYOR (ADR-0049 §1).
//
// İki varyant iki ayrı kaleme bağlanıyor ve istekte her varyant KENDİ
// kalemini taşıyor. Bağ ürün düzeyinde dururken bütün varyantlar aynı
// kalemlere bakıyor ve hepsi aynı stok sayısını üretiyordu: "38 Numara
// Mavi" tükendiğinde "40 Numara Kırmızı" da tükenmiş görünüyordu.
void EkranTestleri::urunFormuKalemBaginiVaryantaYaziyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api, 2);

    auto kalem = [](const QString &kimlik, const QString &ad) {
        QJsonObject k;
        k["id"] = kimlik;
        k["name"] = ad;
        k["stock_code"] = ad;
        k["unit_name"] = QString::fromUtf8("Adet");
        k["balance"] = "10";
        k["quantity"] = "1";
        return k;
    };
    form->kalemleriCiz(1, QJsonArray{
        kalem("kalem-38", QString::fromUtf8("Panduf 38 Mavi"))});
    form->kalemleriCiz(2, QJsonArray{
        kalem("kalem-40", QString::fromUtf8("Panduf 40 Kırmızı"))});

    QCOMPARE(form->kalemTablosu(1)->rowCount(), 1);
    QCOMPARE(form->kalemTablosu(2)->rowCount(), 1);

    form->varyantAlani(1, "barcode")->setText("8690000000038");
    form->varyantAlani(2, "barcode")->setText("8690000000040");
    form->baslikKutusu()->setText(QString::fromUtf8("Panduf"));

    QString hata;
    const QJsonObject istek = form->istekKur(&hata);
    QVERIFY2(!istek.isEmpty(), qPrintable("istek kurulamadı: " + hata));

    // ÜRÜN DÜZEYİNDE KALEM DİZİSİ YOK.
    QVERIFY2(!istek.contains("items"),
             "ürün düzeyinde kalem dizisi hâlâ gidiyor");

    const QJsonArray varyantlar = istek["variants"].toArray();
    QCOMPARE(varyantlar.size(), 2);
    QCOMPARE(varyantlar[0].toObject()["items"].toArray()[0]
                 .toObject()["item_id"].toString(), QString("kalem-38"));
    QCOMPARE(varyantlar[1].toObject()["items"].toArray()[0]
                 .toObject()["item_id"].toString(), QString("kalem-40"));

    delete form;
    delete api;
}

// YENİ VARYANT AÇILIYOR, ÖNCEKİ KAPANIYOR.
//
// Üç varyantlı bir üründe bütün kutular açıkken sayfa metrelerce
// uzuyor ve kullanıcı üzerinde çalıştığı varyantı kaybediyordu.
void EkranTestleri::urunFormuYeniVaryantEklenincaOncekiniKapatiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QVERIFY2(form->varyantKatlamaDugmesi(1) != nullptr,
             "varyantın katlama oku yok");
    QVERIFY2(form->varyantKatlamaDugmesi(1)->isChecked(),
             "tek varyant kapalı açıldı");

    const int ikinci = form->varyantEkle();
    form->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!form->varyantKatlamaDugmesi(1)->isChecked(),
             "ikinci varyant eklenince birincisi kapanmadı");
    QVERIFY2(form->varyantKatlamaDugmesi(ikinci)->isChecked(),
             "yeni varyant kapalı geldi");

    // KAPANAN KUTUNUN GÖVDESİ GİZLİ, BAŞLIĞI YERİNDE.
    QVERIFY2(!form->varyantAlani(1, "barcode")->isVisibleTo(form),
             "kapalı varyantın alanları hâlâ görünüyor");

    delete form;
    delete api;
}

// VARYANT KİMLİĞİ KAYITTA GERİ GİDİYOR (ADR-0052).
//
// Gönderilmezse sunucu varyantı YENİ sayıyor: eski satır siliniyor ve
// kimliğe bağlı olan her şey — pazaryerine özel barkod ve satıcı kodu,
// Cinsiyet/Renk/Beden değerleri, kalem bağları — onunla birlikte
// düşüyordu. Kullanıcı yalnız ürün başlığını düzeltse bile pazaryeri
// bilgileri siliniyordu.
void EkranTestleri::urunFormuVaryantKimliginiGeriGonderiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QJsonObject kalem;
    kalem["id"] = "kalem-1";
    kalem["name"] = QString::fromUtf8("Panduf");
    kalem["quantity"] = "1";
    form->kalemleriCiz(1, QJsonArray{kalem});

    form->baslikKutusu()->setText(QString::fromUtf8("Panduf"));
    form->varyantAlani(1, "barcode")->setText("8690000000038");

    // KAYITTAN OKUNMUŞ VARYANT.
    form->varyantKimliginiYaz(1, "varyant-kimlik-1");

    QString hata;
    const QJsonObject istek = form->istekKur(&hata);
    QVERIFY2(!istek.isEmpty(), qPrintable("istek kurulamadı: " + hata));
    QCOMPARE(istek["variants"].toArray()[0].toObject()["id"].toString(),
             QString("varyant-kimlik-1"));

    // YENİ VARYANTTA KİMLİK GİTMİYOR: sunucu kendisi üretiyor.
    const int ikinci = form->varyantEkle();
    form->kalemleriCiz(ikinci, QJsonArray{kalem});
    form->varyantAlani(ikinci, "barcode")->setText("8690000000040");

    const QJsonObject ikinciIstek = form->istekKur(&hata);
    QVERIFY2(!ikinciIstek.isEmpty(), qPrintable("istek kurulamadı: " + hata));
    QVERIFY2(!ikinciIstek["variants"].toArray()[1].toObject()
                 .contains("id"),
             "yeni varyanta uydurma kimlik gönderilmiş");

    delete form;
    delete api;
}

// ETİKET İSTEĞE GİRİYOR ve GERÇEK STOK KUTUSU SALT OKUNUR
// (ADR-0049 §2, §3).
//
// Etiket eskiden hiçbir yere gitmiyordu: veritabanında kolonu, istekte
// alanı yoktu ve kullanıcının yazdığı değer sessizce kayboluyordu.
void EkranTestleri::urunFormuVaryantEtiketiniGonderiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QJsonObject kalem;
    kalem["id"] = "kalem-1";
    kalem["name"] = QString::fromUtf8("Panduf");
    kalem["quantity"] = "1";
    form->kalemleriCiz(1, QJsonArray{kalem});

    form->baslikKutusu()->setText(QString::fromUtf8("Panduf"));
    form->varyantAlani(1, "barcode")->setText("8690000000038");
    form->varyantAlani(1, "label")->setText(
        QString::fromUtf8("  38 Numara / Mavi  "));

    // STOK KULLANICININ GİRDİĞİ SAYI (ADR-0050 §1).
    //
    // Pazaryerine giden sayı depodaki mal değil, O KANALDA satışa
    // açılan miktar: aynı mal üç kanalda açılıyor, kampanya için bir
    // kısmı ayrılıyor, yoldaki mal satışa açılıyor.
    QVERIFY2(form->varyantStokKutusu(1) != nullptr, "stok kutusu yok");
    QVERIFY2(!form->varyantStokKutusu(1)->isReadOnly(),
             "gerçek stok kutusu kilitli");
    form->varyantStokKutusu(1)->setText("42");

    QString hata;
    const QJsonObject istek = form->istekKur(&hata);
    QVERIFY2(!istek.isEmpty(), qPrintable("istek kurulamadı: " + hata));

    const QJsonObject v = istek["variants"].toArray()[0].toObject();
    QCOMPARE(v["label"].toString(), QString::fromUtf8("38 Numara / Mavi"));
    QCOMPARE(v["stock"].toString(), QString("42"));

    delete form;
    delete api;
}

// BARKOD, FİYAT VE KDV VARYANTA TAŞINDI (change 19).
//
// Satılan birim varyant; ürün kaydında barkod alanı kalsaydı aynı soru
// iki yerde sorulurdu ve hangisinin kanala gittiği belirsiz olurdu.
void EkranTestleri::urunFormuBarkodVeFiyatiVaryantaTasidi()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    // HER ÜRÜN EN AZ BİR VARYANT: form bir varyantla açılıyor.
    QCOMPARE(form->varyantSayisi(), 1);

    for (const char *alan : {"barcode", "merchant_sku", "list_price",
                             "sale_price", "stock", "vat_rate", "label"}) {
        QVERIFY2(form->varyantAlani(1, alan) != nullptr,
                 qPrintable(QString("varyant alanı yok: %1").arg(alan)));
    }

    // SİSTEM KODU ÜRÜNÜN ALANI (ADR-0051 §1): bir ürünün bütün
    // varyantları aynı iç kodu paylaşıyor. Varyant başına dururken
    // kullanıcı ürününü tek koddan arayamıyordu.
    QVERIFY2(form->varyantAlani(1, "system_code") == nullptr,
             "sistem kodu hâlâ varyantta");
    QVERIFY2(form->sistemKoduKutusu() != nullptr,
             "ürün düzeyinde sistem kodu kutusu yok");

    // ÜRÜN DÜZEYİNDE BARKOD KUTUSU YOK: tek barkod kutusu varyantın.
    int barkodKutusu = 0;
    for (QLineEdit *g : form->findChildren<QLineEdit *>()) {
        if (g->placeholderText() == QString::fromUtf8("8690000000000")) {
            ++barkodKutusu;
        }
    }
    QCOMPARE(barkodKutusu, 1);
    QCOMPARE(form->varyantAlani(1, "barcode")->placeholderText(),
             QString::fromUtf8("8690000000000"));

    // "+ ÖZELLİK EKLE" YOK: öznitelikler kanal kutusundan soruluyor.
    for (QPushButton *d : form->findChildren<QPushButton *>()) {
        QVERIFY2(!d->text().contains(QString::fromUtf8("Özellik Ekle")),
                 qPrintable("varyant kutusunda özellik ekle düğmesi var: " +
                            d->text()));
    }

    delete form;
    delete api;
}

// EKLE DÜĞMESİ KANAL SATIRLARINI ÜRETİYOR, HER SATIR KENDİ RENGİNDE.
//
// Ürün yükleme desteği olmayan kanala satır açılmıyor: o kanala ürün
// gitmiyor ve boş satır kullanıcıyı yanıltıyordu.
void EkranTestleri::urunFormuKanalSatirlariniUretiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->varyantAlani(1, "barcode")->setText("8690000000001");
    form->varyantAlani(1, "sale_price")->setText("89,90");
    form->kanalSatirlariniAc(1);
    form->layout()->activate();
    QCoreApplication::processEvents();

    QWidget *a = form->kanalSatiri(1, "kanal-a");
    QWidget *b = form->kanalSatiri(1, "kanal-b");
    QVERIFY2(a != nullptr && b != nullptr, "kanal satırları üretilmedi");

    // ÜRÜN GÖNDERİLEMEYEN KANAL HİÇ SATIR AÇMIYOR.
    //
    // Bir ara sönük satır açıyorduk. Satırda yapılacak bir şey yok;
    // tablo boş satırlarla uzuyor ve dolu satırları aşağı itiyordu.
    QVERIFY2(form->kanalSatiri(1, "kanal-c") == nullptr,
             "ürün gönderilemeyen kanala satır açılmış");

    // DÜZENLEME AÇIK: satırı olan kanala ürün gidiyor.
    QVERIFY2(form->kanalDuzenleDugmesi(1, "kanal-a")->isEnabled(),
             "düzenle düğmesi kapalı");

    // HER SATIR KENDİ KANALININ RENGİNİ TAŞIYOR ve renkler ayrışıyor.
    const QString ra = a->property("kanalRenk").toString();
    const QString rb = b->property("kanalRenk").toString();
    QCOMPARE(ra, QString("#1D4ED8"));
    QCOMPARE(rb, QString("#B91C1C"));
    QVERIFY2(ra != rb, "iki kanal satırı aynı rengi taşıyor");

    // ORTAK DEĞER SATIRA TÜRETİLMİŞ OLARAK GEÇİYOR.
    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->text(),
             QString("8690000000001"));
    QCOMPARE(form->kanalAlani(1, "kanal-b", "sale_price")->text(),
             QString::fromUtf8("89,90"));

    // SATIR OKUMA KİPİNDE AÇILIYOR: düzeltme ayrı bir eylem.
    QVERIFY2(form->kanalAlani(1, "kanal-a", "barcode")->isReadOnly(),
             "kanal satırı düzeltilebilir açıldı");
    QCOMPARE(form->kanalDuzenleDugmesi(1, "kanal-a")->text(),
             QString::fromUtf8("Düzenle"));

    delete form;
    delete api;
}

// KOLON BAŞLIĞI KUTULARIN ÜSTÜNE OTURUYOR.
//
// Başlık satırı ile kutu satırı ayrı pencereler ve kenar boşluklarını
// AYRI yazıyorduk; üstüne her kutunun yanındaki ⓘ yuvası satırı
// sağa kaydırıyordu. Başlık hiçbir kutunun üstünde değildi.
//
// TEST PİKSEL ÖLÇÜYOR: başlığın orta noktası ile kutunun orta noktası
// form koordinatında karşılaştırılıyor. Genişlikleri kodda okumak
// yerleşimin ne yaptığını söylemiyor.
void EkranTestleri::urunFormuKanalKolonlariniHizaliyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->resize(1400, 1200);

    form->kanallariCiz(ucKanal());
    form->kanalSatirlariniAc(1);
    form->show();
    form->layout()->activate();
    QCoreApplication::processEvents();

    // Başlık etiketleri yaratılış sırasında: önce PAZARYERİ, sonra
    // alanlar.
    const QList<QLabel *> basliklar =
        form->findChildren<QLabel *>(QStringLiteral("kolonBasligi"));
    const QStringList alanlar{"barcode", "merchant_sku", "list_price",
                              "sale_price", "stock", "vat_rate"};
    QCOMPARE(basliklar.size(), alanlar.size() + 1);

    for (int i = 0; i < alanlar.size(); ++i) {
        QLabel *b = basliklar.at(i + 1);
        QLineEdit *g = form->kanalAlani(1, "kanal-a", alanlar.at(i));
        QVERIFY2(g != nullptr, qPrintable("kutu yok: " + alanlar.at(i)));

        const int bOrta = b->mapTo(form, QPoint(b->width() / 2, 0)).x();
        const int gOrta = g->mapTo(form, QPoint(g->width() / 2, 0)).x();
        QVERIFY2(qAbs(bOrta - gOrta) <= 1,
                 qPrintable(QString("%1 kolonu kaymış: baslik=%2 kutu=%3")
                                .arg(alanlar.at(i))
                                .arg(bOrta).arg(gOrta)));
    }

    // İKİ SATIR AYNI KOLONDA: ⓘ bir satırda görünüp ötekinde
    // görünmediğinde bile kutular aynı yere düşüyor.
    for (const QString &alan : alanlar) {
        QLineEdit *a = form->kanalAlani(1, "kanal-a", alan);
        QLineEdit *b = form->kanalAlani(1, "kanal-b", alan);
        QCOMPARE(a->mapTo(form, QPoint(0, 0)).x(),
                 b->mapTo(form, QPoint(0, 0)).x());
    }

    delete form;
    delete api;
}

// SİSTEM KATEGORİSİ SEÇİLİNCE PAZARYERİ KATEGORİSİ KENDİLİĞİNDEN
// DOLUYOR.
//
// Eşleşme seçilen kategoriyle birlikte geliyor (ADR-0046); ayrı bir
// istek yok. Kutu eskiden hiç doldurulmuyordu ve kayıt isteğine boş
// kategori gidiyordu.
void EkranTestleri::urunFormuPazaryeriKategorisiniEslesmedenSeciyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->kanallariCiz(QJsonArray{
        kanalKaydi("kanal-a", QString::fromUtf8("Kanal A"), "#1D4ED8", true),
        kanalKaydi("kanal-b", QString::fromUtf8("Kanal B"), "#B91C1C", true),
        kanalKaydi("kanal-d", QString::fromUtf8("Kanal D"), "#047857", true),
    });

    // SEÇİMDEN ÖNCE: kutu ne yapılması gerektiğini söylüyor.
    QLineEdit *kutuA = form->kanalKategoriKutusu("kanal-a");
    QVERIFY2(kutuA != nullptr, "pazaryeri kategori kutusu yok");
    QVERIFY2(kutuA->text().isEmpty(),
             "kategori seçilmeden pazaryeri kategorisi dolmuş");

    QJsonObject esleme1;
    esleme1["marketplace"] = "kanal-b";
    esleme1["status"] = "resolved";
    esleme1["external_id"] = "B-77";
    esleme1["name"] = QString::fromUtf8("Kadın Elbise");
    esleme1["path"] = QString::fromUtf8("Giyim > Kadın > Elbise");

    QJsonObject esleme2;
    esleme2["marketplace"] = "kanal-d";
    esleme2["status"] = "unavailable";

    // KAYNAK PAZARYERİ kanal-a: eşleşme listesinde YOK, çünkü bir
    // kategorinin kendisiyle eşleşmesi diye bir şey yok.
    QJsonObject kategori;
    kategori["marketplace"] = "kanal-a";
    kategori["external_id"] = "A-11";
    kategori["name"] = QString::fromUtf8("Elbise");
    kategori["path"] = QString::fromUtf8("Giyim > Elbise");
    kategori["matches"] = QJsonArray{esleme1, esleme2};

    form->akilliKategoriyiSec(kategori);

    // KAYNAK PAZARYERİNİN KUTUSU DA DOLUYOR.
    //
    // Seçilen kategori zaten o pazaryerinin kategorisi. Eşleşme
    // listesinde olmadığı için kutusu boş kalıyordu: kaynak Trendyol
    // iken Hepsiburada ile N11 doluyor, Trendyol boş duruyordu.
    QCOMPARE(form->kanalKategoriKimligi("kanal-a"), QString("A-11"));
    QCOMPARE(kutuA->text(), QString::fromUtf8("Elbise"));

    // ÇÖZÜLEN EŞLEŞME SEÇİLİ GELİYOR.
    QCOMPARE(form->kanalKategoriKimligi("kanal-b"), QString("B-77"));
    QCOMPARE(form->kanalKategoriKutusu("kanal-b")->text(),
             QString::fromUtf8("Kadın Elbise"));
    QCOMPARE(form->kanalKategoriYolu("kanal-b")->text(),
             QString::fromUtf8("Giyim > Kadın > Elbise"));

    // KARŞILIĞI OLMAYAN PAZARYERİ SEBEBİNİ YAZIYOR, boş kalmıyor.
    QVERIFY2(form->kanalKategoriKimligi("kanal-d").isEmpty(),
             "karşılığı olmayan pazaryerine kategori yazılmış");
    QVERIFY2(form->kanalKategoriUyarisi("kanal-d")->text()
                 .contains(QString::fromUtf8("elle seçilecek")),
             qPrintable("sebep yazılmamış: "
                        + form->kanalKategoriUyarisi("kanal-d")->text()));

    delete form;
    delete api;
}

// KATEGORİ SEÇİLİNCE O PAZARYERİNİN ÖZNİTELİK FORMU GELİYOR.
//
// Form eskiden öznitelik şemasını HİÇ istemiyordu: kategori dolsa bile
// "Zorunlu Alanlar" bölümü boş kalıyordu. Zorunlular ilk bakışta
// görünüyor, opsiyoneller sayısıyla birlikte kapalı duruyor.
void EkranTestleri::urunFormuPazaryeriOzellikleriniGetiriyor()
{
    auto *api = new SahteApi;

    QJsonObject renk;
    renk["id"] = "attr-renk";
    renk["name"] = QString::fromUtf8("Renk");
    renk["required"] = true;
    renk["options"] = QJsonArray{
        QJsonObject{{"value", "mavi"}, {"label", QString::fromUtf8("Mavi")}},
    };

    QJsonObject sezon;
    sezon["id"] = "attr-sezon";
    sezon["name"] = QString::fromUtf8("Sezon");
    sezon["required"] = false;

    QJsonObject form;
    form["fetched"] = true;
    form["required"] = QJsonArray{renk};
    form["optional"] = QJsonArray{sezon};
    api->kanalOznitelikleri.insert("kanal-a", form);

    auto *formW = urunFormuKur(api);
    formW->kanallariCiz(ucKanal());

    QJsonObject kategori;
    kategori["marketplace"] = "kanal-a";
    kategori["external_id"] = "A-11";
    kategori["name"] = QString::fromUtf8("Elbise");
    kategori["path"] = QString::fromUtf8("Giyim > Elbise");
    formW->akilliKategoriyiSec(kategori);
    QCoreApplication::processEvents();

    // PAZARYERİ SEÇİLİYOR: kutunun gövdesi seçilene kadar kapalı
    // duruyor, alanlar ancak seçildikten sonra görünür oluyor.
    formW->kanalSecimKutusu("kanal-a")->setChecked(true);
    formW->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(formW->kanalZorunluBasligi("kanal-a")->isVisibleTo(
                 formW->kanalKutusu("kanal-a")),
             "zorunlu alanlar başlığı gelmedi");
    QVERIFY2(formW->kanalOzellikKutusu("kanal-a", "attr-renk") != nullptr,
             "zorunlu öznitelik kutusu çizilmedi");

    // OPSİYONELLER KAPALI, SAYISI BAŞLIKTA.
    QVERIFY2(formW->kanalOpsiyonelBasligi("kanal-a")->text()
                 .contains(QString::fromUtf8("(1)")),
             qPrintable("opsiyonel sayısı yazılmamış: "
                        + formW->kanalOpsiyonelBasligi("kanal-a")->text()));
    QVERIFY2(!formW->kanalOpsiyonelKutusu("kanal-a")->isVisibleTo(
                 formW->kanalKutusu("kanal-a")),
             "opsiyoneller açık geldi");

    delete formW;
    delete api;
}

// ZORUNLU ALANLAR ORTAK / VARYANT DİYE GRUPLANIYOR.
//
// Hepsi tek ızgaradayken ortak alan ile varyant başına sorulan alan
// aynı satıra karışıyordu: "Cinsiyet" yukarıda, aynı varyantın
// "Numara"sı bir alt satırda, ikinci varyantınki üç kolon ötede.
// Hangi kutunun hangi varyanta ait olduğu ancak altındaki küçük
// yazıdan anlaşılıyordu.
void EkranTestleri::urunFormuOznitelikleriVaryantaGoreGrupluyor()
{
    auto *api = new SahteApi;

    QJsonObject cinsiyet;
    cinsiyet["id"] = "attr-cinsiyet";
    cinsiyet["name"] = QString::fromUtf8("Cinsiyet");
    cinsiyet["required"] = true;

    QJsonObject numara;
    numara["id"] = "attr-numara";
    numara["name"] = QString::fromUtf8("Ayakkabı Numarası");
    numara["required"] = true;
    numara["variant_axis"] = true;

    QJsonObject form;
    form["fetched"] = true;
    form["required"] = QJsonArray{cinsiyet, numara};
    form["optional"] = QJsonArray();
    api->kanalOznitelikleri.insert("kanal-a", form);

    // İKİ VARYANTLI ÜRÜN.
    auto *formW = urunFormuKur(api, 2);
    formW->kanallariCiz(ucKanal());

    QJsonObject kategori;
    kategori["marketplace"] = "kanal-a";
    kategori["external_id"] = "A-11";
    kategori["name"] = QString::fromUtf8("Panduf");
    formW->akilliKategoriyiSec(kategori);
    QCoreApplication::processEvents();

    // ORTAK ALAN BİR KEZ SORULUYOR.
    QVERIFY2(formW->kanalOzellikKutusu("kanal-a", "attr-cinsiyet", 0)
                 != nullptr,
             "ortak öznitelik kutusu yok");
    QVERIFY2(formW->kanalOzellikKutusu("kanal-a", "attr-cinsiyet", 1)
                 == nullptr,
             "ortak öznitelik varyant başına sorulmuş");

    // VARYANT EKSENİ HER VARYANT İÇİN AYRI.
    QVERIFY2(formW->kanalOzellikKutusu("kanal-a", "attr-numara", 1)
                 != nullptr,
             "birinci varyantın özniteliği yok");
    QVERIFY2(formW->kanalOzellikKutusu("kanal-a", "attr-numara", 2)
                 != nullptr,
             "ikinci varyantın özniteliği yok");

    // HER VARYANTIN KENDİ BAŞLIĞI VAR.
    QStringList gruplar;
    for (QLabel *l : formW->kanalKutusu("kanal-a")
             ->findChildren<QLabel *>(QStringLiteral("ozellikGrupBasligi"))) {
        gruplar << l->text();
    }
    QVERIFY2(gruplar.contains(QString::fromUtf8("Varyant 1")) &&
                 gruplar.contains(QString::fromUtf8("Varyant 2")),
             qPrintable("bölüm başlıkları: " + gruplar.join(" | ")));

    delete formW;
    delete api;
}

// PAZARYERİ KATEGORİ KUTUSU O PAZARYERİNİN AĞACINI AÇIYOR.
//
// Kutu açılır liste değil: pazaryeri ağaçları binlerce kategori
// taşıyor. Tıklanınca arama kutusu ve seviye seviye gezilen panel
// açılıyor — ve panel KAYNAK ağacı değil, o pazaryerinin ağacını
// istiyor.
void EkranTestleri::urunFormuPazaryeriKategoriAgaciniAciyor()
{
    auto *api = new SahteApi;
    api->agac.insert(QString(), QJsonArray{
        kategoriDugumu("HB-1", QString::fromUtf8("Giyim"), 2, 0, false),
    });

    auto *form = urunFormuKur(api);
    form->kanallariCiz(ucKanal());

    QLineEdit *kutu = form->kanalKategoriKutusu("kanal-b");
    QVERIFY2(kutu != nullptr, "pazaryeri kategori kutusu yok");

    form->kanalKategoriPaneliniAc("kanal-b");
    QCoreApplication::processEvents();

    QCOMPARE(api->istenenPazaryeri, QString("kanal-b"));

    delete form;
    delete api;
}

// KANAL RENGİ VERİDEN GELİYOR: kodda kanal adı geçen eşleme yok.
//
// Test uydurma bir kanal kodu veriyor. Renk koda yazılı olsaydı bu
// kanal renksiz çizilirdi.
void EkranTestleri::urunFormuKanalRenginiVeridenAliyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QJsonArray kanallar{
        kanalKaydi("uydurma-kanal", QString::fromUtf8("Uydurma"),
                   "#7C3AED", true),
        // RENKSİZ KAYIT: renk kanal KODUNDAN türetiliyor.
        kanalKaydi("renksiz-kanal", QString::fromUtf8("Renksiz"),
                   QString(), true),
    };
    form->kanallariCiz(kanallar);
    form->kanalSatirlariniAc(1);
    QCoreApplication::processEvents();

    QCOMPARE(form->kanalRengi("uydurma-kanal"), QString("#7C3AED"));
    QCOMPARE(form->kanalSatiri(1, "uydurma-kanal")
                 ->property("kanalRenk").toString(),
             QString("#7C3AED"));

    const QString turetilen = form->kanalRengi("renksiz-kanal");
    QVERIFY2(turetilen.startsWith('#') && turetilen.size() == 7,
             qPrintable("türetilen renk geçersiz: " + turetilen));
    QVERIFY2(turetilen != QString("#7C3AED"),
             "iki kanal aynı rengi aldı");

    delete form;
    delete api;
}

// ELLE YAZILAN ALAN KORUNUYOR, TÜRETİLMİŞ YENİLENİYOR.
//
// Korunmasaydı kullanıcının düzeltmesi ortak değer değişince sessizce
// geri alınırdı; hepsi korunsaydı ortak değeri değiştirmek hiçbir işe
// yaramazdı.
void EkranTestleri::urunFormuElleYazilaniKoruyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->varyantAlani(1, "barcode")->setText("111");
    form->kanalSatirlariniAc(1);
    QCoreApplication::processEvents();

    // DÜZENLE → yaz → TAMAM.
    QPushButton *duzenle = form->kanalDuzenleDugmesi(1, "kanal-a");
    duzenle->click();
    QCoreApplication::processEvents();
    QCOMPARE(duzenle->text(), QString::fromUtf8("Tamam"));
    QVERIFY2(!form->kanalAlani(1, "kanal-a", "barcode")->isReadOnly(),
             "düzenle kipinde alan hâlâ kilitli");

    form->kanalAlani(1, "kanal-a", "barcode")->setText("111_TY");
    duzenle->click();
    QCoreApplication::processEvents();
    QCOMPARE(duzenle->text(), QString::fromUtf8("Düzenle"));

    // ELLE YAZILDIĞI EKRANDA GÖRÜNÜYOR.
    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->objectName(),
             QString("formInputElle"));
    QVERIFY2(form->kanalNotSatiri(1, "kanal-a")->text().contains(
                 QString::fromUtf8("Elle yazılan")),
             qPrintable("elle yazılan işareti yok: " +
                        form->kanalNotSatiri(1, "kanal-a")->text()));

    // SUNUCU BAŞKA DEĞER DÖNÜYOR: elle yazılan korunuyor, türetilmiş
    // yenileniyor.
    QJsonObject bkanal = kanalDegeri(1, "kanal-b", "888", "SKU-B-ELLE",
                                     "89,90");
    QJsonObject bayraklar;
    bayraklar["merchant_sku"] = true;
    bkanal["overridden"] = bayraklar;

    QJsonObject kurulum;
    kurulum["values"] = QJsonArray{
        kanalDegeri(1, "kanal-a", "999", "SKU-A", "89,90"),
        bkanal};
    form->kanalDegerleriniCiz(kurulum);
    QCoreApplication::processEvents();

    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->text(),
             QString("111_TY"));
    QCOMPARE(form->kanalAlani(1, "kanal-a", "merchant_sku")->text(),
             QString("SKU-A"));
    QCOMPARE(form->kanalAlani(1, "kanal-b", "barcode")->text(),
             QString("888"));

    // SUNUCUNUN ELLE YAZILMIŞ BAYRAĞI DA İŞARETLENİYOR.
    QCOMPARE(form->kanalAlani(1, "kanal-b", "merchant_sku")->objectName(),
             QString("formInputElle"));

    delete form;
    delete api;
}

// KANAL KURALIYLA DEĞİŞEN DEĞER EKRANDA YAZIYOR: SESSİZ KIRPMA YOK.
void EkranTestleri::urunFormuKanalNotlariniGosteriyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->kanalSatirlariniAc(1);

    QJsonObject deger = kanalDegeri(1, "kanal-a", "0008690000001",
                                    "KORBELL-3", "89,90");
    deger["notices"] = QJsonArray{
        kanalNotu("barcode", "8690000001", "0008690000001",
                  QString::fromUtf8("bu kanal on üç hane istiyor")),
        kanalNotu("merchant_sku", "korbell-3", "KORBELL-3",
                  QString::fromUtf8("bu kanal büyük harf istiyor"))};

    QJsonObject kurulum;
    kurulum["values"] = QJsonArray{deger};
    form->kanalDegerleriniCiz(kurulum);
    form->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *not_ = form->kanalNotSatiri(1, "kanal-a");
    QVERIFY2(not_->isVisibleTo(form), "kanal notu gizli");
    const QString metin = not_->text();
    QVERIFY2(metin.contains("0008690000001"),
             qPrintable("giden değer yazılmamış: " + metin));
    QVERIFY2(metin.contains(QString::fromUtf8("on üç hane")),
             qPrintable("sebep yazılmamış: " + metin));
    // GİDEN DEĞER SATIRIN KENDİSİNDE DE GÖRÜNÜYOR.
    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->text(),
             QString("0008690000001"));

    delete form;
    delete api;
}

// ZORUNLULAR ÜSTTE AÇIK, OPSİYONELLER KAPALI VE SAYISI BAŞLIKTA.
//
// Bir kanalın opsiyonel listesi otuzdan fazla alan olabiliyor; hepsi
// açıkken zorunlu olanlar kayboluyor.
void EkranTestleri::urunFormuOpsiyonelBolumuKapaliGeliyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->kanalSecimKutusu("kanal-a")->setChecked(true);

    QJsonArray zorunlu{
        kanalOznitelik("renk", QString::fromUtf8("Renk"), true, false, false)};
    QJsonArray opsiyonel;
    for (int i = 1; i <= 34; ++i) {
        opsiyonel.append(kanalOznitelik(
            QString("ops%1").arg(i),
            QString::fromUtf8("Opsiyonel %1").arg(i), false, false, true));
    }
    form->kanalOzellikleriniCiz("kanal-a",
                                oznitelikFormu("kanal-a", zorunlu, opsiyonel));
    form->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(form->kanalZorunluKutusu("kanal-a")->isVisibleTo(form),
             "zorunlu alanlar gizli");
    QVERIFY2(!form->kanalOpsiyonelKutusu("kanal-a")->isVisibleTo(form),
             "opsiyonel bölüm açık geldi");

    QPushButton *baslik = form->kanalOpsiyonelBasligi("kanal-a");
    QVERIFY2(baslik->isVisibleTo(form), "opsiyonel başlığı yok");
    QVERIFY2(baslik->text().contains("(34)"),
             qPrintable("opsiyonel sayısı başlıkta yok: " + baslik->text()));

    // AÇILINCA GÖRÜNÜYOR.
    baslik->click();
    form->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(form->kanalOpsiyonelKutusu("kanal-a")->isVisibleTo(form),
             "opsiyonel bölüm açılmadı");

    delete form;
    delete api;
}

// VARYANT YAPAN ÖZNİTELİK VARYANT BAŞINA SORULUYOR.
//
// Varyant yapmayan öznitelik bir kez soruluyor: kanallar bunların
// varyantlar arasında aynı olmasını zorunlu kılıyor.
void EkranTestleri::urunFormuVaryantBasinaOznitelikSoruyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api, 3);

    form->kanallariCiz(ucKanal());
    form->kanalSecimKutusu("kanal-a")->setChecked(true);

    QJsonArray zorunlu{
        kanalOznitelik("beden", QString::fromUtf8("Beden"), true, true, false),
        kanalOznitelik("cinsiyet", QString::fromUtf8("Cinsiyet"), true,
                       false, false)};
    form->kanalOzellikleriniCiz("kanal-a",
                                oznitelikFormu("kanal-a", zorunlu, {}));
    form->layout()->activate();
    QCoreApplication::processEvents();

    auto sayi = [form](const QString &ad) {
        // ERTELENMİŞ SİLMELER ÖNCE BOŞALTILIYOR: eski satırlar
        // deleteLater ile siliniyor ve o ana kadar hâlâ kabın çocuğu
        // görünüyorlar.
        QCoreApplication::sendPostedEvents(nullptr, QEvent::DeferredDelete);
        int n = 0;
        for (QLabel *l : form->kanalZorunluKutusu("kanal-a")
                             ->findChildren<QLabel *>()) {
            if (l->text().contains(ad)) ++n;
        }
        return n;
    };

    QCOMPARE(form->varyantSayisi(), 3);
    QCOMPARE(sayi(QString::fromUtf8("Beden")), 3);
    QCOMPARE(sayi(QString::fromUtf8("Cinsiyet")), 1);

    // VARYANT EKLENİNCE SATIR SAYISI DA ARTIYOR: öznitelik şeması
    // saklanıyor ve kanaldan yeniden istenmiyor.
    form->varyantEkle();
    form->layout()->activate();
    QCoreApplication::processEvents();
    QCOMPARE(sayi(QString::fromUtf8("Beden")), 4);
    QCOMPARE(sayi(QString::fromUtf8("Cinsiyet")), 1);

    delete form;
    delete api;
}

// ŞABLONSUZ SATICI UYARILIYOR VE ŞABLONUN NEREDEN EKLENECEĞİ YAZIYOR.
void EkranTestleri::urunFormuSablonsuzSaticiyiUyariyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->kanalSecimKutusu("kanal-a")->setChecked(true);
    form->kanalSaticilariniCiz("kanal-a", QJsonArray{
        kanalSaticisi("sat-1", QString::fromUtf8("Acme Mağaza"),
                      {QString::fromUtf8("Ana Depo")}),
        kanalSaticisi("sat-2", QString::fromUtf8("Beta Mağaza"), {})});
    form->layout()->activate();
    QCoreApplication::processEvents();

    QWidget *kap = form->kanalSaticiKutusu("kanal-a");
    QVERIFY(kap != nullptr);
    QCOMPARE(kap->findChildren<QCheckBox *>().size(), 2);

    // ŞABLONU OLAN SATICININ SEÇİM KUTUSU VAR.
    QCOMPARE(kap->findChildren<QComboBox *>().size(), 1);

    // ŞABLONSUZ SATICI SEBEBİYLE VE KISA YOLUYLA GÖRÜNÜYOR.
    bool uyariVar = false;
    for (QLabel *l : kap->findChildren<QLabel *>()) {
        if (l->text().contains(QString::fromUtf8("şablon tanımlı değil"))) {
            uyariVar = true;
        }
    }
    QVERIFY2(uyariVar, "şablonsuz satıcı uyarılmamış");

    bool kisaYol = false;
    for (QPushButton *d : kap->findChildren<QPushButton *>()) {
        if (d->text().contains(QString::fromUtf8("Aktarım Şablonları"))) {
            kisaYol = true;
        }
    }
    QVERIFY2(kisaYol, "şablonun nereden ekleneceği söylenmemiş");

    // ŞABLONSUZ SATICI SEÇİLİNCE KANAL DÜĞMESİ PASİF VE SEBEBİ YAZILI.
    kap->findChildren<QCheckBox *>().at(1)->setChecked(true);
    QCoreApplication::processEvents();
    // DÜĞME PASİF DEĞİL; tıklanınca sebebi şeritte yazıyor.
    form->kanallaraEkleDugmesi()->click();
    QCoreApplication::processEvents();
    QVERIFY2(form->eksikSatiri()->text().contains(
                 QString::fromUtf8("şablon")),
             qPrintable("şablonsuz satıcı sebebi yazılmamış: " +
                        form->eksikSatiri()->text()));
    QVERIFY2(!form->kanallaraEkleDugmesi()->toolTip().isEmpty(),
             "düğme ne yaptığını söylemiyor");

    delete form;
    delete api;
}

// ÜRÜN YÜKLEME DESTEĞİ OLMAYAN KANAL GİZLENMİYOR, SEBEBİ YAZIYOR.
//
// Kullanıcı bağladığı kanalı listede göremezse bağlantının bozuk
// olduğunu sanıyor.
void EkranTestleri::urunFormuDesteksizKanaliGizliyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    form->kanallariCiz(ucKanal());
    form->layout()->activate();
    QCoreApplication::processEvents();

    // ÜRÜN GÖNDERİLEMEYEN PAZARYERİ LİSTEDE HİÇ GÖRÜNMÜYOR.
    //
    // Kutusu duruyor ama gizli: kanal listesi yeniden geldiğinde
    // kutuyu baştan kurmak gerekmesin diye.
    QWidget *kutu = form->kanalKutusu("kanal-c");
    QVERIFY2(kutu != nullptr, "kanal kaydı hiç kurulmamış");
    QVERIFY2(!kutu->isVisibleTo(form),
             "ürün gönderilemeyen pazaryeri listede görünüyor");

    // BAĞLI PAZARYERİ GÖRÜNÜYOR.
    QVERIFY2(form->kanalKutusu("kanal-a")->isVisibleTo(form),
             "bağlı pazaryeri listede görünmüyor");

    // SEÇİM DE DÜŞÜYOR: görünmeyen kutu işaretli kalsaydı kayıt
    // isteğine kullanıcının göremediği bir pazaryeri girerdi.
    QVERIFY2(!form->kanalSecimKutusu("kanal-c")->isChecked(),
             "gizli pazaryeri seçili kalmış");

    // BOŞ LİSTE DE YAZIYLA SÖYLENİYOR.
    form->kanallariCiz(QJsonArray());
    form->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(form->kanalBosSatiri()->isVisibleTo(form),
             "boş kanal listesinde durum yazısı görünmüyor");

    delete form;
    delete api;
}

// BARKOD ⓘ İŞARETİ KATALOG SONUCUNU VE SON EK UYARISINI YAZIYOR.
void EkranTestleri::urunFormuBarkodKatalogUyarisiniYaziyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);
    form->kanallariCiz(ucKanal());

    QVERIFY2(form->barkodBilgiDugmesi(1) != nullptr, "ⓘ işareti yok");

    QJsonObject eslesme;
    eslesme["channel"] = "kanal-a";
    eslesme["barcode"] = "8690000000001";
    eslesme["found"] = true;
    eslesme["seller_count"] = 7;

    QJsonObject sonuc;
    sonuc["matches"] = QJsonArray{eslesme};
    form->barkodKatalogSonucunuCiz(1, sonuc);
    form->layout()->activate();
    QCoreApplication::processEvents();

    QLabel *satir = form->barkodKatalogSatiri(1);
    QVERIFY2(satir->isVisibleTo(form), "katalog satırı gizli");
    QVERIFY2(satir->text().contains(QString::fromUtf8("Kanal A")),
             qPrintable("kanal adı yazılmamış: " + satir->text()));
    QVERIFY2(satir->text().contains("buybox"),
             qPrintable("son ek uyarısı yok: " + satir->text()));

    // KATALOGDA YOKSA UYARI DEĞİL BİLGİ YAZIYOR: eşleşecek sayfa zaten
    // yok, son ek zararsız.
    QJsonObject bulunmadi;
    bulunmadi["matches"] = QJsonArray();
    form->barkodKatalogSonucunuCiz(1, bulunmadi);
    QVERIFY2(!form->barkodKatalogSatiri(1)->text().contains("buybox"),
             "katalogda olmayan barkod için son ek uyarısı çıkmış");
    QVERIFY2(form->barkodKatalogSatiri(1)->text().contains(
                 QString::fromUtf8("bulunamadı")),
             qPrintable("sonuç yazılmamış: " +
                        form->barkodKatalogSatiri(1)->text()));

    delete form;
    delete api;
}

// EKSİKLER TEK SATIRDA TOPLANIYOR, DÜĞMELER PASİF VE SEBEBİNİ SÖYLÜYOR.
void EkranTestleri::urunFormuEksikleriTekSatirdaTopluyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QLabel *eksik = form->eksikSatiri();
    QVERIFY2(eksik != nullptr && eksik->isVisibleTo(form),
             "eksik satırı yok");

    // BOŞ FORMDA LİSTE AÇIK DEĞİL: on dört maddelik kırmızı bir liste
    // kullanıcıyı daha ilk saniyede karşılıyordu.
    QVERIFY2(eksik->text().isEmpty(),
             qPrintable("dokunulmamış formda eksik listesi açık: "
                        + eksik->text()));

    // KAYIT DENENİNCE AÇILIYOR.
    form->kaydetDugmesi()->click();
    QCoreApplication::processEvents();

    const QString metin = eksik->text();
    // GÖRSEL BU LİSTEDE YOK: yalnız GÖNDERİM için zorunlu, sisteme
    // yazmak için değil. Ürün görselsiz de açılıyor; görsel sonradan
    // eklenip gönderim o zaman yapılıyor.
    QVERIFY2(!metin.contains(QString::fromUtf8("görsel")),
             qPrintable("görsel sisteme kayıt için zorunlu sayılmış: "
                        + metin));
    for (const char *beklenen : {"ürün başlığı", "sistem kodu", "kategori",
                                 "marka", "ürün sahibi", "açıklama",
                                 "kalem", "indirimsiz", "gerçek stoğu",
                                 "KDV"}) {
        QVERIFY2(metin.contains(QString::fromUtf8(beklenen)),
                 qPrintable(QString("eksik satırında yok: %1 — satır: %2")
                                .arg(QString::fromUtf8(beklenen), metin)));
    }

    // DURUM YAZISI KENDİ SATIRINDA, DÜĞMELER KENDİ SATIRINDA.
    //
    // İkisi aynı satırdayken uzun bir hata metni düğmeleri sağa itiyor
    // ve dar pencerede en sağdaki düğme görüş alanının dışında
    // kalıyordu. Yazı artık sarmalanıyor; düğmeler her genişlikte
    // aynı yerde.
    QVERIFY2(eksik->wordWrap(), "durum yazısı sarmalanmıyor");
    QVERIFY2(eksik->mapTo(form, QPoint(0, 0)).y() <
                 form->kaydetDugmesi()->mapTo(form, QPoint(0, 0)).y(),
             "durum yazısı düğmelerin üstünde değil");

    // DÜĞMELER AÇIK, TIKLAMA CEVAP VERİYOR.
    //
    // Pasif düğme kullanıcıya hiçbir şey söylemiyordu: tıklıyor, bir
    // şey olmuyor ve sebebi ancak farenin üstünde bekleyip ipucunu
    // okursa öğreniliyordu.
    QVERIFY2(form->kaydetDugmesi()->isEnabled(), "kayıt düğmesi pasif");
    QVERIFY2(form->kanallaraEkleDugmesi()->isEnabled(),
             "kanal düğmesi pasif");

    form->kaydetDugmesi()->click();
    QCoreApplication::processEvents();
    const QString cevap = form->eksikSatiri()->text();
    QVERIFY2(cevap.contains(QString::fromUtf8("Kaydedilemedi")),
             qPrintable("tıklama cevapsız kaldı: " + cevap));
    QVERIFY2(cevap.contains(QString::fromUtf8("başlığı")),
             qPrintable("cevap eksikleri saymıyor: " + cevap));

    delete form;
    delete api;
}

// DÜĞME YAZILARI KIRPILMIYOR.
//
// Boş görünen düğme kutuları ve yarım kesilmiş yazılar tam burada
// kaçıyordu: renk geliyordu, yazı sığmıyordu.
void EkranTestleri::urunFormuDugmeYazilariKirpilmiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api, 2);

    form->kanallariCiz(ucKanal());
    form->kanalSecimKutusu("kanal-a")->setChecked(true);
    form->kanalOzellikleriniCiz("kanal-a", oznitelikFormu("kanal-a",
        QJsonArray{kanalOznitelik("beden", QString::fromUtf8("Beden"),
                                  true, true, false)},
        QJsonArray{kanalOznitelik("desen", QString::fromUtf8("Desen"),
                                  false, false, true)}));
    form->kanalSaticilariniCiz("kanal-a", QJsonArray{
        kanalSaticisi("sat-1", QString::fromUtf8("Acme Mağaza"),
                      {QString::fromUtf8("Ana Depo")}),
        kanalSaticisi("sat-2", QString::fromUtf8("Beta Mağaza"), {})});
    form->kanalSatirlariniAc(1);
    form->kanalSatirlariniAc(2);
    form->layout()->activate();
    QCoreApplication::processEvents();

    for (QPushButton *d : form->findChildren<QPushButton *>()) {
        QString sebep;
        QVERIFY2(dugmeYazisiSigiyor(d, &sebep), qPrintable(sebep));
    }

    // KUTULAR EZİLMİYOR — DAR PENCEREDE DE.
    //
    // Form bir kaydırma alanının içinde ve kaydırma alanı içeriği EN AZ
    // BOYUTUNA kadar sıkıştırıyor. En az boyut söylenmediğinde giriş
    // kutuları bir piksele, kanal satırının kutuları on dört piksele
    // düşüp yazıyı kırpıyordu. Gerçek pencere boyu burada veriliyor.
    form->resize(1320, 820);
    form->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(form->baslikKutusu()->height() >= 26,
             qPrintable(QString("başlık kutusu ezilmiş: %1 px")
                            .arg(form->baslikKutusu()->height())));

    QJsonObject deger = kanalDegeri(1, "kanal-a", "0008690000001",
                                    "KORBELL-3", "89,90");
    deger["notices"] = QJsonArray{
        kanalNotu("barcode", "8690000001", "0008690000001",
                  QString::fromUtf8("bu kanal on üç hane istiyor; "
                                    "satırın altındaki not iki satıra "
                                    "yayılacak kadar uzun olsun"))};
    QJsonObject kurulum;
    kurulum["values"] = QJsonArray{deger};
    form->kanalDegerleriniCiz(kurulum);
    form->layout()->activate();
    QCoreApplication::processEvents();

    for (const char *alan : {"barcode", "merchant_sku", "sale_price",
                             "list_price", "stock", "vat_rate"}) {
        QLineEdit *g = form->kanalAlani(1, "kanal-a", alan);
        QVERIFY2(g->height() >= 24,
                 qPrintable(QString("kanal satırı kutusu ezilmiş: %1 → "
                                    "%2 px").arg(alan).arg(g->height())));
        // SATIR KUTUSUNDAN ALÇAK OLAMAZ: alçak olduğunda satırın alt
        // kenarlığı kutunun üstüne biniyor.
        QWidget *satir = form->kanalSatiri(1, "kanal-a");
        QVERIFY2(satir->height() >= g->height(),
                 qPrintable(QString("kanal satırı kutusundan alçak: "
                                    "satır %1 px, kutu %2 px")
                                .arg(satir->height()).arg(g->height())));
    }

    delete form;
    delete api;
}

// KALEM TABLOSUNDA HİÇBİR KOLON SAYFAYI YEMİYOR.
//
// Kolon genişlikleri AÇIKÇA veriliyor: içeriğe göre ölçüm hücre
// WIDGET'ını görmüyor ve miktar kutusu ile sil düğmesinin kolonları
// sıfıra yakın kalıyordu.
void EkranTestleri::urunFormuKalemKolonlariSayfayiYemiyor()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    QJsonObject kalem;
    kalem["id"] = "k1";
    kalem["name"] = QString::fromUtf8("1 Adet 27cm Poşet Bobini");
    kalem["stock_code"] = "BOBIN27";
    kalem["unit_name"] = QString::fromUtf8("Kilogram");
    kalem["balance"] = "60";
    kalem["quantity"] = "1";
    form->kalemleriCiz(1, QJsonArray{kalem});
    form->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = form->kalemTablosu(1);
    QCOMPARE(t->rowCount(), 1);
    QVERIFY2(t->isVisibleTo(form), "dolu kalem tablosu gizli");

    QString sebep;
    QVERIFY2(kolonlarSayfayiYemiyor(t, 0.40, &sebep), qPrintable(sebep));

    // İÇERİĞE GÖRE ÖLÇÜM KULLANILMIYOR: düğmeli ve kutulu kolonlarda
    // yazıyı kırpıyor.
    for (int k = 0; k < t->columnCount(); ++k) {
        QVERIFY2(t->horizontalHeader()->sectionResizeMode(k) !=
                     QHeaderView::ResizeToContents,
                 qPrintable(QString("%1. kolon içeriğe göre ölçülüyor")
                                .arg(k)));
    }

    // MİKTAR VE SİL KOLONLARI YAZIYI SIĞDIRIYOR.
    QVERIFY2(t->columnWidth(4) > 80,
             qPrintable(QString("miktar kolonu dar: %1 px")
                            .arg(t->columnWidth(4))));
    auto *sil = qobject_cast<QPushButton *>(t->cellWidget(0, 5));
    QVERIFY(sil != nullptr);
    QString silSebep;
    QVERIFY2(dugmeYazisiSigiyor(sil, &silSebep), qPrintable(silSebep));

    // BOŞ TABLO DURUMU YAZIYLA SÖYLENİYOR.
    form->kalemleriCiz(1, QJsonArray());
    form->layout()->activate();
    QCoreApplication::processEvents();
    QVERIFY2(form->kalemBosSatiri(1)->isVisibleTo(form),
             "boş kalem listesinde durum yazısı görünmüyor");
    QVERIFY2(form->kalemBosSatiri(1)->text().length() > 20,
             "boş durum çizgiyle anlatılmış, sebebiyle değil");

    delete form;
    delete api;
}

// ÜZERİNE GELİNCE YAZI OKUNUR KALIYOR.
//
// Hover zemini ile yazı rengi aynı olduğunda düğmenin yazısı
// kayboluyordu.
void EkranTestleri::urunFormuHoverYazisiOkunurKaliyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    auto *sayfa = new TransferTemplatePage(api);

    QString sebep;
    QVERIFY2(hoverBloklariAyrisiyor(form->styleSheet(), &sebep),
             qPrintable("ürün formu: " + sebep));
    QVERIFY2(hoverBloklariAyrisiyor(sayfa->styleSheet(), &sebep),
             qPrintable("şablon sayfası: " + sebep));

    delete sayfa;
    delete form;
    delete api;
}

// ─────────────────────────────────────────────────────────────────────
// Aktarım Şablonları (change 19)
// ─────────────────────────────────────────────────────────────────────

// ŞABLON FORMUNUN ALANLARI KANALDAN GELİYOR.
//
// Masaüstünde kanal başına ayrı form kodu YOK: iki farklı şema iki
// farklı form çiziyor.
void EkranTestleri::sablonFormuAlanlariKanaldanAliyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");

    sayfa->sablonlariCiz(sablonYaniti("kanal-a", QJsonArray(), QJsonArray{
        sablonAlani("cargo_code", QString::fromUtf8("Kargo Kodu"), true,
                    {"ARAS", "YURTICI"}),
        sablonAlani("return_address", QString::fromUtf8("İade Adresi"),
                    true, {})}));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->alanSayisi(), 2);
    QVERIFY2(sayfa->alan("cargo_code") != nullptr, "kargo kodu alanı yok");
    QVERIFY2(sayfa->alan("return_address") != nullptr, "iade adresi yok");
    // SEÇENEKLİ ALAN AÇILIR KUTU, SERBEST ALAN METİN KUTUSU.
    QVERIFY(qobject_cast<QComboBox *>(sayfa->alan("cargo_code")) != nullptr);
    QVERIFY(qobject_cast<QLineEdit *>(sayfa->alan("return_address")) != nullptr);

    // BAŞKA KANAL, BAŞKA ALANLAR — aynı form kodu.
    sayfa->kanaliAc("kanal-b", QString::fromUtf8("Kanal B"), "s1");
    sayfa->sablonlariCiz(sablonYaniti("kanal-b", QJsonArray(), QJsonArray{
        sablonAlani("desi", QString::fromUtf8("Desi"), true, {})}));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->alanSayisi(), 1);
    QVERIFY2(sayfa->alan("desi") != nullptr, "desi alanı yok");
    QVERIFY2(sayfa->alan("cargo_code") == nullptr,
             "önceki kanalın alanı formda kalmış");

    delete sayfa;
    delete api;
}

// SATICI LİSTESİ OKUNAMAZSA KAYIT REDDEDİLİYOR VE SEBEBİ YAZIYOR.
//
// Satıcı listesi geldiğinde İLKİ SEÇİLİ oluyor; elle seçim gerekmiyor.
// Geriye tek bir satıcısız hâl kalıyor: listenin hiç gelmemesi.
void EkranTestleri::sablonFormuSaticisizKaydiReddediyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    sayfa->sablonlariCiz(sablonYaniti("kanal-a", QJsonArray(), QJsonArray{
        sablonAlani("desi", QString::fromUtf8("Desi"), false, {})}));
    sayfa->saticilariCiz(QJsonArray());
    QCoreApplication::processEvents();

    QVERIFY2(!sayfa->saticiKutusu()->isEnabled(),
             "satıcı listesi boşken kutu açık kaldı");

    sayfa->adKutusu()->setText(QString::fromUtf8("Standart"));
    sayfa->kaydet();
    QCoreApplication::processEvents();

    QVERIFY2(sayfa->hataSatiri()->isVisibleTo(sayfa),
             "satıcısız kayıtta uyarı çıkmadı");
    QVERIFY2(sayfa->hataSatiri()->text().contains(
                 QString::fromUtf8("Satıcı")),
             qPrintable("sebep yazılmamış: " +
                        sayfa->hataSatiri()->text()));

    delete sayfa;
    delete api;
}

// SATICI KUTUSU DOLUNCA İLK SATICI SEÇİLİ GELİYOR.
//
// Kullanıcıya her açılışta aynı satıcıyı seçtirmenin anlamı yok ve boş
// kutu Kaydet düğmesini sebepsiz kilitliyordu.
void EkranTestleri::sablonFormuIlkSaticiyiSeciyor()
{
    // SAHTE SUNUCU KULLANILIYOR: gerçek ApiClient ile satıcı isteği
    // düşüyor ve düşen yanıt kutuyu "liste okunamadı"ya çeviriyor.
    auto *api = new SahteApi;
    api->firmalar = QJsonArray{
        firmaKaydi("sat-1", QString::fromUtf8("Acme Mağaza")),
        firmaKaydi("sat-2", QString::fromUtf8("Beta Mağaza"))};

    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->saticiKutusu()->count(), 2);
    QCOMPARE(sayfa->saticiKutusu()->currentData().toString(),
             QString("sat-1"));
    QVERIFY2(sayfa->saticiKutusu()->isEnabled(), "satıcı kutusu kapalı");

    delete sayfa;
    delete api;
}

// SAYFANIN KENDİ "DEPO ADRESİ" KUTUSU YOK, ADRES DE ŞEMADAN GELİYOR.
//
// Önceki hâlinde sayfa şablona kendi uydurduğu depo adresi anahtarını
// ekliyordu; hiçbir kanal onu tanımadığı için sunucu şablonu reddediyor
// ve kayıt hiç tutmuyordu. Gönderilen gövdede şemada olmayan anahtar
// BULUNMAMALI.
void EkranTestleri::sablonFormuSemadaOlmayanAnahtarGondermiyor()
{
    auto *api = new SahteApi;
    api->firmalar = QJsonArray{
        firmaKaydi("sat-1", QString::fromUtf8("Acme Mağaza"))};
    api->sablonSemasi["kanal-a"] = QJsonArray{
        sablonAlani("shipment_address_id",
                    QString::fromUtf8("Sevkiyat Depo Adresi"), false, {}),
        sablonAlani("desi", QString::fromUtf8("Desi"), false, {})};

    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    QCoreApplication::processEvents();

    // ADRES ŞEMADAN GELEN SERBEST METİN ALANI: kimlik elle yazılıyor ve
    // nereden alınacağı alanın açıklamasında yazıyor.
    auto *adres = qobject_cast<QLineEdit *>(
        sayfa->alan("shipment_address_id"));
    QVERIFY2(adres != nullptr, "sevkiyat adresi alanı metin kutusu değil");
    adres->setText("111");

    sayfa->adKutusu()->setText(QString::fromUtf8("Standart"));
    sayfa->kaydet();
    QCoreApplication::processEvents();

    QCOMPARE(api->kayitSayisi, 1);
    const QJsonObject alanlar = api->kaydedilenSablon["fields"].toObject();
    QVERIFY2(!alanlar.contains("warehouse_address_id"),
             "kanalın tanımadığı anahtar gönderildi");
    QCOMPARE(alanlar["shipment_address_id"].toString(), QString("111"));

    delete sayfa;
    delete api;
}

// KAYDETTİKTEN SONRA FORM BOŞALIYOR VE LİSTE TAZELENİYOR.
//
// Yeni pencere ya da ikinci bir sayfa açılmıyor: kullanıcı arka arkaya
// şablon ekleyebiliyor.
void EkranTestleri::sablonKaydettiktenSonraFormBosaliyor()
{
    auto *api = new SahteApi;
    api->firmalar = QJsonArray{
        firmaKaydi("sat-1", QString::fromUtf8("Acme Mağaza"))};
    api->sablonSemasi["kanal-a"] = QJsonArray{
        sablonAlani("desi", QString::fromUtf8("Desi"), false, {})};

    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    QCoreApplication::processEvents();

    const int oncekiIstek = api->sablonIstekleri.size();

    sayfa->adKutusu()->setText(QString::fromUtf8("Standart"));
    qobject_cast<QLineEdit *>(sayfa->alan("desi"))->setText("2");
    sayfa->kaydet();
    QCoreApplication::processEvents();

    QCOMPARE(api->kayitSayisi, 1);
    QVERIFY2(sayfa->adKutusu()->text().isEmpty(),
             "kaydettikten sonra şablon adı formda kaldı");
    QVERIFY2(qobject_cast<QLineEdit *>(sayfa->alan("desi"))->text().isEmpty(),
             "kaydettikten sonra kanal alanı formda kaldı");
    QVERIFY2(api->sablonIstekleri.size() > oncekiIstek, "liste tazelenmedi");
    QVERIFY2(sayfa->basariSatiri()->isVisibleTo(sayfa),
             "kaydedildi yazısı görünmüyor");

    // SATICI SEÇİMİ DURUYOR: her kayıttan sonra yeniden seçtirmenin
    // anlamı yok.
    QCOMPARE(sayfa->saticiKutusu()->currentData().toString(),
             QString("sat-1"));

    delete sayfa;
    delete api;
}

// MENÜDEN BOŞ KİMLİKLE GİRİLİNCE SAYFA BOŞ AÇILMIYOR.
//
// kanaliAc satıcı kimliğini çağırandan alıyor ve menüden gelen yolda o
// kimlik boş. Önceki hâlinde satıcı kutusu ve kanal alanları hiç
// çizilmiyor, Kaydet "satıcı seçilmedi" diyordu. Sayfa kimliği artık
// KENDİ çözüyor.
void EkranTestleri::sablonSayfasiKimligiKendiCozuyor()
{
    auto *api = new SahteApi;
    api->firmalar = QJsonArray{
        firmaKaydi("firma-1", QString::fromUtf8("Acme Mağaza"))};
    api->sablonSemasi["kanal-a"] = QJsonArray{
        sablonAlani("cargo_provider", QString::fromUtf8("Kargo Firması"),
                    true, {}),
        sablonAlani("desi", QString::fromUtf8("Desi"), false, {})};

    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();

    // ÇAĞIRAN KİMLİK VERMİYOR.
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), QString());
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->sellerId(), QString("firma-1"));
    QCOMPARE(sayfa->saticiKutusu()->count(), 1);
    QCOMPARE(sayfa->saticiKutusu()->currentData().toString(),
             QString("firma-1"));

    // KANAL ALANLARI ÇİZİLDİ: liste isteği çözülmüş kimlikle atıldı.
    QCOMPARE(api->sablonIstekleri, QStringList{"firma-1"});
    QCOMPARE(sayfa->alanSayisi(), 2);
    QVERIFY2(sayfa->alan("cargo_provider") != nullptr, "kanal alanı çizilmedi");

    // KAYDET YANILTICI MESAJ VERMİYOR.
    sayfa->adKutusu()->setText(QString::fromUtf8("Standart"));
    qobject_cast<QLineEdit *>(sayfa->alan("cargo_provider"))
        ->setText("ARASMP");
    sayfa->kaydet();
    QCoreApplication::processEvents();

    QVERIFY2(!sayfa->hataSatiri()->isVisibleTo(sayfa),
             qPrintable("kayıt hata verdi: " + sayfa->hataSatiri()->text()));
    QCOMPARE(api->kaydedilenSablon["seller_id"].toString(),
             QString("firma-1"));
    QCOMPARE(api->kaydedilenSablon["target_partner_id"].toString(),
             QString("firma-1"));

    delete sayfa;
    delete api;
}

// ŞABLON LİSTESİ: KOLONLAR SAYFAYI YEMİYOR, DÜĞME YAZILARI KIRPILMIYOR.
void EkranTestleri::sablonListesiKolonlariVeDugmeleriDuruyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1500, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");

    QJsonObject alanlar;
    alanlar["cargo_code"] = "ARAS";
    alanlar["return_address"] = QString::fromUtf8("Ana Depo");

    sayfa->sablonlariCiz(sablonYaniti("kanal-a",
        QJsonArray{
            sablonKaydi("t1", QString::fromUtf8("Standart"),
                        QString::fromUtf8("Acme Mağaza"), alanlar),
            sablonKaydi("t2", QString::fromUtf8("Hızlı"),
                        QString::fromUtf8("Beta Mağaza"), QJsonObject())},
        QJsonArray{
            sablonAlani("cargo_code", QString::fromUtf8("Kargo Kodu"),
                        true, {"ARAS"}),
            sablonAlani("return_address", QString::fromUtf8("İade Adresi"),
                        true, {})}));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    // SATICI · ŞABLON · kanala özel iki kolon · eylemler.
    QCOMPARE(t->columnCount(), 5);
    QCOMPARE(t->rowCount(), 2);
    QVERIFY2(t->isVisibleTo(sayfa), "dolu liste gizli");

    // SATICI EN BAŞTA, formdaki sırayla aynı.
    QCOMPARE(t->horizontalHeaderItem(0)->text(),
             QString::fromUtf8("SATICI"));
    QCOMPARE(t->horizontalHeaderItem(1)->text(),
             QString::fromUtf8("ŞABLON"));
    QCOMPARE(t->item(0, 0)->text(), QString::fromUtf8("Acme Mağaza"));
    QCOMPARE(t->item(0, 1)->text(), QString::fromUtf8("Standart"));

    QString sebep;
    QVERIFY2(kolonlarSayfayiYemiyor(t, 0.40, &sebep), qPrintable(sebep));

    // KANALA ÖZEL KOLONLARIN BAŞLIĞI ŞEMADAN GELİYOR.
    QVERIFY2(t->horizontalHeaderItem(2)->text().contains(
                 QString::fromUtf8("KARGO")),
             qPrintable("kanala özel kolon başlığı: " +
                        t->horizontalHeaderItem(2)->text()));

    // BOŞ HÜCRE ÇİZGİYLE DEĞİL SEBEBİYLE ANLATILIYOR.
    QCOMPARE(t->item(1, 2)->text(), QString::fromUtf8("girilmedi"));

    // GÜNCELLE VE SİL YAZILARIYLA DURUYOR.
    QWidget *eylem = t->cellWidget(0, 4);
    QVERIFY(eylem != nullptr);
    const auto dugmeler = eylem->findChildren<QPushButton *>();
    QCOMPARE(dugmeler.size(), 2);
    for (QPushButton *d : dugmeler) {
        QVERIFY2(!d->text().trimmed().isEmpty(), "satır düğmesi yazısız");
        QString ds;
        QVERIFY2(dugmeYazisiSigiyor(d, &ds), qPrintable(ds));
    }

    delete sayfa;
    delete api;
}

// BOŞ ŞABLON LİSTESİ YAZIYLA SÖYLENİYOR.
void EkranTestleri::sablonListesiBosDurumdaYaziGosteriyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new TransferTemplatePage(api);
    sayfa->resize(1300, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    sayfa->sablonlariCiz(sablonYaniti("kanal-a", QJsonArray(), QJsonArray{
        sablonAlani("desi", QString::fromUtf8("Desi"), false, {})}));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(!sayfa->tablo()->isVisibleTo(sayfa), "boş tablo gösteriliyor");
    QVERIFY2(sayfa->bosSatiri()->isVisibleTo(sayfa),
             "boş durum yazısı görünmüyor");
    QVERIFY2(sayfa->bosSatiri()->text().contains(
                 QString::fromUtf8("şablon yok")),
             qPrintable("boş durum sebebini söylemiyor: " +
                        sayfa->bosSatiri()->text()));

    // ARTAN YERİ BOŞ DURUM YAZISI ALIYOR: blok ekranın ortasında asılı
    // kalmıyor.
    QVERIFY2(sayfa->bosSatiri()->height() > 150,
             qPrintable(QString("boş yazı artan yeri almamış: %1 px")
                            .arg(sayfa->bosSatiri()->height())));

    delete sayfa;
    delete api;
}

// GEÇİCİ: gözle doğrulama için ekran görüntüsü alır.
void EkranTestleri::zzGorselYakala()
{
    const QString kok = qEnvironmentVariable("EKRAN_GORUNTU_KLASORU");
    if (kok.isEmpty()) QSKIP("EKRAN_GORUNTU_KLASORU verilmedi");

    auto *api = new ApiClient;
    auto *form = urunFormuKur(api, 2);
    form->baslikKutusu()->setText(
        QString::fromUtf8("Korbell 3'lü Çöp Poşeti Yedek Paket"));
    form->urunSahipleriniCiz(QJsonArray{
        []{ QJsonObject o; o["id"]="p1";
            o["name"]=QString::fromUtf8("Yazan Teknoloji"); return o; }()});
    form->sahipKutusu()->setCurrentIndex(1);
    form->gorselUrlKutusu()->setText("https://ornek.test/kapak.jpg");
    emit form->gorselUrlKutusu()->returnPressed();

    QJsonObject kalem;
    kalem["id"] = "k1";
    kalem["name"] = QString::fromUtf8("1 Adet 27cm Poşet Bobini");
    kalem["stock_code"] = "BOBIN27";
    kalem["unit_name"] = QString::fromUtf8("Kilogram");
    kalem["balance"] = "60";
    kalem["quantity"] = "1";
    form->kalemleriCiz(1, QJsonArray{kalem});

    form->varyantAlani(1, "label")->setText(QString::fromUtf8("Mavi"));
    form->varyantAlani(1, "barcode")->setText("8690000000001");
    form->varyantAlani(1, "merchant_sku")->setText("KORBELL-3-MAVI");
    form->varyantAlani(1, "list_price")->setText("109,90");
    form->varyantAlani(1, "sale_price")->setText("89,90");
    form->varyantAlani(1, "stock")->setText("40");
    form->varyantAlani(1, "vat_rate")->setText("20");
    form->varyantAlani(2, "label")->setText(QString::fromUtf8("Yeşil"));
    form->varyantAlani(2, "barcode")->setText("8690000000002");
    form->varyantAlani(2, "merchant_sku")->setText("KORBELL-3-YESIL");

    form->kanallariCiz(ucKanal());
    form->kanalSatirlariniAc(1);
    form->kanalSatirlariniAc(2);
    form->kanalSecimKutusu("kanal-a")->setChecked(true);

    QJsonArray opsiyonel;
    for (int i = 1; i <= 34; ++i) {
        opsiyonel.append(kanalOznitelik(QString("ops%1").arg(i),
            QString::fromUtf8("Opsiyonel %1").arg(i), false, false, true));
    }
    form->kanalOzellikleriniCiz("kanal-a", oznitelikFormu("kanal-a",
        QJsonArray{
            kanalOznitelik("beden", QString::fromUtf8("Beden"), true, true,
                           false),
            kanalOznitelik("cinsiyet", QString::fromUtf8("Cinsiyet"), true,
                           false, false)},
        opsiyonel));
    form->kanalSaticilariniCiz("kanal-a", QJsonArray{
        kanalSaticisi("sat-1", QString::fromUtf8("Acme Mağaza"),
                      {QString::fromUtf8("Ana Depo")}),
        kanalSaticisi("sat-2", QString::fromUtf8("Beta Mağaza"), {})});

    QJsonObject deger = kanalDegeri(1, "kanal-a", "0008690000001",
                                    "KORBELL-3-MAVI", "89,90");
    deger["notices"] = QJsonArray{
        kanalNotu("barcode", "8690000000001", "0008690000001",
                  QString::fromUtf8("bu kanal on üç hane istiyor"))};
    QJsonObject kurulum;
    kurulum["values"] = QJsonArray{deger};
    form->kanalDegerleriniCiz(kurulum);

    // GERÇEK PENCERE BOYU: form bir kaydırma alanının içinde yaşıyor.
    // Görüntü için İÇERİK parçası kendi doğal boyuna açılıp yakalanıyor;
    // pencereyi uzatmak içeriği en az boyutuna doğru SIKIŞTIRIYOR ve
    // yakalanan görüntü ekranda olmayan bir ezilmeyi gösteriyordu.
    form->resize(1440, 900);
    form->layout()->activate();
    QCoreApplication::processEvents();
    QScrollArea *kaydirma = form->findChild<QScrollArea *>();
    QWidget *icerik = kaydirma->widget();
    icerik->resize(icerik->width(), icerik->sizeHint().height());
    icerik->layout()->activate();
    QCoreApplication::processEvents();
    {
        QFile raf(kok + "/olcum.txt");
        raf.open(QIODevice::WriteOnly | QIODevice::Text);
        QTextStream akis(&raf);
        for (const char *k : {"kanal-a", "kanal-b"}) {
            for (const char *a : {"barcode", "merchant_sku", "sale_price"}) {
                QLineEdit *g = form->kanalAlani(1, k, a);
                akis << "ALAN " << k << "/" << a << " = '" << g->text()
                     << "' gen=" << g->width() << " yuk=" << g->height()
                     << " gorunur=" << int(g->isVisibleTo(form)) << "\n";
            }
        }
        QWidget *satirKap = form->kanalSatiri(1, "kanal-a");
        akis << "SATIR yuk=" << satirKap->height()
             << " min=" << satirKap->minimumSizeHint().height()
             << " kap=" << satirKap->parentWidget()->height()
             << " kanalKap=" << satirKap->parentWidget()
                                  ->parentWidget()->height()
             << " varyantKutu=" << form->varyantKutusu(1)->height()
             << "\n";
        akis << "ICERIK yuk=" << icerik->height()
             << " sizeHint=" << icerik->sizeHint().height()
             << " min=" << icerik->minimumSizeHint().height() << "\n";
        akis << "ACIKLAMA yuk="
             << form->findChild<QTextEdit *>("formInput")->height() << "\n";
    }
    icerik->grab().save(kok + "/urun_formu.png");

    // ŞABLON SAYFASI SAHTE SUNUCUYLA ÇİZİLİYOR: gerçek ApiClient ile
    // satıcı isteği düşüyor ve görüntüde sayfanın kendi hatası değil,
    // sunucusuzluğun uyarısı kalıyordu.
    auto *sablonApi = new SahteApi;
    sablonApi->firmalar = QJsonArray{
        firmaKaydi("sat-1", QString::fromUtf8("Acme Mağaza"))};

    auto *sayfa = new TransferTemplatePage(sablonApi);
    sayfa->resize(1440, 900);
    sayfa->show();
    sayfa->kanaliAc("kanal-a", QString::fromUtf8("Kanal A"), "s1");
    QJsonObject alanlar;
    alanlar["cargo_code"] = "ARAS";
    alanlar["return_address"] = QString::fromUtf8("Ana Depo");
    sayfa->sablonlariCiz(sablonYaniti("kanal-a",
        QJsonArray{
            sablonKaydi("t1", QString::fromUtf8("Standart"),
                        QString::fromUtf8("Acme Mağaza"), alanlar),
            sablonKaydi("t2", QString::fromUtf8("Hızlı Teslimat"),
                        QString::fromUtf8("Beta Mağaza"), QJsonObject())},
        QJsonArray{
            sablonAlani("cargo_code", QString::fromUtf8("Kargo Kodu"), true,
                        {"ARAS", "YURTICI"}),
            sablonAlani("return_address", QString::fromUtf8("İade Adresi"),
                        true, {})}));
    sayfa->layout()->activate();
    QCoreApplication::processEvents();
    sayfa->grab().save(kok + "/sablon_sayfasi.png");

    delete sayfa;
    delete sablonApi;
    delete form;
    delete api;
}

// KATEGORİ PANELİ SATIRLARINDA YAZI VAR.
//
// Bu testin kırılması, kullanıcının kategori kutusuna tıklayınca
// bomboş satırlardan oluşan bir liste görmesi demek: panel açılıyor,
// kaydırma çubuğu çıkıyor, satırlar duruyor ama hiçbirinde yazı yok.
// Tam olarak bu oldu ve hiçbir test yakalamadı, çünkü panelin
// ÇİZİMİNİ sınayan test yoktu.
void EkranTestleri::kategoriPaneliSatirlaraKategoriAdiYaziyor()
{
    auto *api = new SahteApi;
    auto *panel = new CategoryDropdown(api);
    panel->resize(420, 500);
    panel->show();

    QJsonArray seviye;
    seviye.append(kategoriDugumu("1", QString::fromUtf8("Temizlik"), 3, 0,
                                 false));
    seviye.append(kategoriDugumu("2", QString::fromUtf8("Çöp Poşeti"), 0, 5,
                                 true));
    panel->seviyeyiCiz(seviye);
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QListWidget *liste = panel->liste();
    QCOMPARE(liste->count(), 2);

    QStringList yazilar;
    for (int i = 0; i < liste->count(); ++i) {
        QWidget *w = liste->itemWidget(liste->item(i));
        QVERIFY2(w != nullptr,
                 qPrintable(QString("satir %1 icin widget yok").arg(i)));
        QString metin;
        for (QLabel *e : w->findChildren<QLabel *>()) {
            if (e->objectName() == QLatin1String("katOk")) continue;
            if (!e->text().trimmed().isEmpty()) metin = e->text();
        }
        QVERIFY2(!metin.isEmpty(),
                 qPrintable(QString("satir %1 BOS cizilmis").arg(i)));
        yazilar << metin;

        // SATIRIN YÜKSEKLİĞİ YAZIYI KIRPMIYOR.
        QVERIFY2(liste->item(i)->sizeHint().height() >= 24,
                 qPrintable(QString("satir %1 yuksekligi %2")
                                .arg(i)
                                .arg(liste->item(i)->sizeHint().height())));
    }
    QCOMPARE(yazilar.at(0), QString::fromUtf8("Temizlik"));
    QCOMPARE(yazilar.at(1), QString::fromUtf8("Çöp Poşeti"));

    // ALT KATEGORİSİ OLAN SATIRDA OK VAR, uç kategoride yok.
    auto okVarMi = [liste](int i) {
        QWidget *w = liste->itemWidget(liste->item(i));
        for (QLabel *e : w->findChildren<QLabel *>()) {
            if (e->objectName() == QLatin1String("katOk")) return true;
        }
        return false;
    };
    QVERIFY2(okVarMi(0), "alt kategorisi olan satirda ok yok");
    QVERIFY2(!okVarMi(1), "uc kategoride ok cizilmis");

    // SATIR GERÇEKTEN ÇİZİLİYOR MU: QLabel::text() dolu olduğu hâlde
    // satır widget'ı hiç boyanmıyorsa kullanıcı bomboş bir liste
    // görüyor. Yazının metnini sormak yetmiyor, BOYAYI ölçmek gerek.
    panel->layout()->activate();
    QCoreApplication::processEvents();
    const QImage goruntu = panel->grab().toImage();
    for (int i = 0; i < liste->count(); ++i) {
        const QRect r = liste->visualItemRect(liste->item(i));
        const QPoint sol = liste->viewport()->mapTo(panel, r.topLeft());
        const QRect bant(sol, r.size());
        int koyu = 0;
        for (int y = bant.top(); y < bant.bottom(); ++y) {
            for (int x = bant.left(); x < bant.right(); ++x) {
                if (!goruntu.rect().contains(x, y)) continue;
                if (qGray(goruntu.pixel(x, y)) < 160) ++koyu;
            }
        }
        QVERIFY2(koyu > 20,
                 qPrintable(QString("satir %1 BOS BOYANDI: koyu piksel %2, "
                                    "bant %3x%4")
                                .arg(i).arg(koyu)
                                .arg(bant.width()).arg(bant.height())));
    }

    delete panel;
    delete api;
}

// PANEL AÇILINCA KÖK SEVİYE GELİYOR.
//
// Önceki test çizimi sınıyordu: veri elle veriliyordu. Bu test
// ÜRETİM YOLUNU sınıyor — kutuya tıklanıyor, panel sunucuya soruyor,
// gelen yanıt satırlara yazılıyor. Kullanıcının gördüğü boş liste tam
// bu yolda doğuyordu.
void EkranTestleri::kategoriPaneliAcilincaKokSeviyeyiYaziyor()
{
    auto *api = new SahteApi;
    api->agac[QString()] = QJsonArray{
        kategoriDugumu("368", QString::fromUtf8("Aksesuar"), 4, 0, false),
        kategoriDugumu("522", QString::fromUtf8("Giyim"), 7, 0, false),
    };
    api->agac["368"] = QJsonArray{
        kategoriDugumu("369", QString::fromUtf8("Atkı"), 0, 2, true),
    };

    // ÇAPANIN KENDİSİ BİR EBEVEYN: üretimde panel forma bağlı
    // kuruluyor (CategoryDropdown(m_api, this)). Ebeveynsiz kurulan
    // panel üretimdeki yolu sınamıyor.
    auto *ana = new QWidget;
    ana->resize(900, 600);
    auto *capa = new QWidget(ana);
    capa->resize(420, 36);
    ana->show();

    auto *panel = new CategoryDropdown(api, ana);
    panel->ac(capa, "s1", QString::fromUtf8("Trendyol"));
    QCoreApplication::processEvents();

    QListWidget *liste = panel->liste();
    QCOMPARE(liste->count(), 2);

    auto satirYazisi = [liste](int i) {
        QWidget *w = liste->itemWidget(liste->item(i));
        if (!w) return QString();
        QString metin;
        for (QLabel *e : w->findChildren<QLabel *>()) {
            if (e->objectName() == QLatin1String("katOk")) continue;
            if (!e->text().trimmed().isEmpty()) metin = e->text();
        }
        return metin;
    };
    QCOMPARE(satirYazisi(0), QString::fromUtf8("Aksesuar"));
    QCOMPARE(satirYazisi(1), QString::fromUtf8("Giyim"));

    // İÇİNE İNİLİYOR: alt kategorisi olan satır tıklanınca seviye
    // değişiyor ve geri tuşu çıkıyor.
    QTest::mouseClick(liste->viewport(), Qt::LeftButton, Qt::NoModifier,
                      liste->visualItemRect(liste->item(0)).center());
    QCoreApplication::processEvents();
    QCOMPARE(liste->count(), 1);
    QCOMPARE(satirYazisi(0), QString::fromUtf8("Atkı"));
    QVERIFY2(panel->geriDugmesi()->isVisible(),
             "alt seviyede geri tusu gizli");

    delete panel;
    delete ana;
    delete api;
}

// KATLAMA OKU BAŞLIKLA AYNI HİZADA.
//
// "⌄" karakterinin mürekkebi em kutusunun alt yarısında durduğu için
// ok başlığın altına kayıyordu: kullanıcı "okun ucu ile başlık hizalı
// olacak" dedi ve haklıydı. Ok artık çiziliyor; bu test iki
// widget'ın dikey merkezini karşılaştırıyor.
void EkranTestleri::urunFormuKatlamaOkuBaslikHizasinda()
{
    auto *api = new ApiClient;
    auto *form = urunFormuKur(api);

    const auto oklar = form->findChildren<QToolButton *>("katlaBtn");
    QVERIFY2(!oklar.isEmpty(), "katlama oku yok");

    int olculen = 0;
    for (QToolButton *ok : oklar) {
        // OKUN BAŞLIĞI AYNI KAPTA, hemen yanında. Bütün "kartBaslik"
        // etiketlerini toplamak yanlış eşleştiriyor: varyant başlığı
        // da aynı adı taşıyor ama okun yanında durmuyor.
        QWidget *kap = ok->parentWidget();
        QVERIFY2(kap != nullptr, "okun kabi yok");
        QLabel *baslik = nullptr;
        for (QLabel *e : kap->findChildren<QLabel *>(
                 "kartBaslik", Qt::FindDirectChildrenOnly)) {
            baslik = e;
        }
        QVERIFY2(baslik != nullptr, "okun yanindaki baslik bulunamadi");
        if (!ok->isVisible() || !baslik->isVisible()) continue;
        ++olculen;

        const int okOrta =
            ok->mapTo(form, QPoint(0, ok->height() / 2)).y();
        const int baslikOrta =
            baslik->mapTo(form, QPoint(0, baslik->height() / 2)).y();
        QVERIFY2(qAbs(okOrta - baslikOrta) <= 1,
                 qPrintable(QString("'%1' basliginda ok ortasi %2, baslik "
                                    "ortasi %3")
                                .arg(baslik->text())
                                .arg(okOrta).arg(baslikOrta)));

        // OK GERÇEKTEN ÇİZİLİYOR: ikon boşsa düğme görünmez bir
        // tıklama alanına dönüşüyor.
        QVERIFY2(!ok->icon().isNull(),
                 qPrintable(QString("'%1' basliginda ok ikonu bos")
                                .arg(baslik->text())));

        // OKUN MÜREKKEBİ KUTUSUNUN ORTASINDA.
        //
        // Asıl şikâyet buydu: "⌄" karakterinin mürekkebi em kutusunun
        // ALT yarısında durduğu için ok, düğme dikeyde ortalansa bile
        // başlığın altına kayıyordu. Düğmenin konumunu ölçmek bunu
        // görmüyor; BOYANAN PİKSELLERİN merkezi ölçülüyor.
        const QImage ikon = ok->icon().pixmap(ok->iconSize()).toImage();
        int ustSinir = -1;
        int altSinir = -1;
        for (int y = 0; y < ikon.height(); ++y) {
            bool doluSatir = false;
            for (int x = 0; x < ikon.width(); ++x) {
                if (qAlpha(ikon.pixel(x, y)) > 40) { doluSatir = true; break; }
            }
            if (!doluSatir) continue;
            if (ustSinir < 0) ustSinir = y;
            altSinir = y;
        }
        QVERIFY2(ustSinir >= 0, "ok ikonunda hic boyali piksel yok");
        const double murekkepOrta = (ustSinir + altSinir) / 2.0;
        const double kutuOrta = (ikon.height() - 1) / 2.0;
        QVERIFY2(qAbs(murekkepOrta - kutuOrta) <= 1.0,
                 qPrintable(QString("ok murekkebi ortada degil: murekkep %1, "
                                    "kutu %2 (ust %3 alt %4, yukseklik %5)")
                                .arg(murekkepOrta).arg(kutuOrta)
                                .arg(ustSinir).arg(altSinir)
                                .arg(ikon.height())));
    }
    // ÜÇ KATLANIR KART: Genel Bilgiler, Varyantlar, Pazaryerleri.
    // Kalem bölümü varyantın içine indi (ADR-0049 §1).
    QVERIFY2(olculen >= 3,
             qPrintable(QString("yalniz %1 baslik olculdu").arg(olculen)));

    delete form;
    delete api;
}

// KURAL VE ÖNİZLEME SUNUCUDAN GELİYOR — ÜRETİM YOLUYLA.
//
// Daha önce bu iki şey yalnız doğrudan çağrılarak sınanıyordu;
// üretimde kanal listesi yüklenince kuralların da istendiği hiç
// sınanmadı. Satıcı kutularında tam bu oldu: çizim fonksiyonunun
// testi vardı ama üretimde kimse çağırmıyordu.
void EkranTestleri::urunFormuKanalKurallariniSunucudanAliyor()
{
    auto *api = new SahteApi;
    api->platformlar = QJsonArray{
        platformKaydi("kanal-a", QString::fromUtf8("Kanal A"), "#1D4ED8"),
    };
    api->firmalar = QJsonArray{firmaKaydi("f1", QString::fromUtf8("Birinci"))};
    api->baglantilar["f1"] = QJsonArray{baglantiKaydi("kanal-a", "ok")};

    QJsonObject kural;
    kural["channel"] = "kanal-a";
    kural["field"] = "barcode";
    kural["text"] = QString::fromUtf8("Kanal A: barkod sonuna _ka ekleniyor.");
    QJsonObject kural2;
    kural2["channel"] = "kanal-a";
    kural2["field"] = "merchant_sku";
    kural2["text"] = QString::fromUtf8("Kanal A: satıcı kodu sonuna _ka.");
    api->kanalKurallari = QJsonArray{kural, kural2};

    QJsonObject onizleme;
    onizleme["channel"] = "kanal-a";
    onizleme["barcode"] = "8690000000001_ka";
    onizleme["merchant_sku"] = "SKU-1_ka";
    api->kanalOnizlemesi = QJsonArray{onizleme};

    // urunFormuKur -> yeniUrun -> formuAc zinciri kanalları,
    // satıcıları ve kuralları KENDİ yüklüyor. Testin ayrıca çağırması
    // üretimdeki yolu atlamak olurdu.
    auto *form = urunFormuKur(api);
    QCoreApplication::processEvents();

    form->varyantAlani(1, "barcode")->setText("8690000000001");
    form->varyantAlani(1, "merchant_sku")->setText("SKU-1");
    form->kanalSatirlariniAc(1);
    QCoreApplication::processEvents();

    // ⓘ BARKODUN VE SATICI KODUNUN YANINDA DURUYOR ve kuralı yazıyor.
    for (const char *alan : {"barcode", "merchant_sku"}) {
        QLabel *bilgi = form->kanalAlanBilgisi(1, "kanal-a", alan);
        QVERIFY2(bilgi != nullptr,
                 qPrintable(QString("%1 icin bilgi simgesi yok").arg(alan)));
        QVERIFY2(bilgi->isVisible(),
                 qPrintable(QString("%1 yaninda ⓘ gizli").arg(alan)));
        QVERIFY2(bilgi->toolTip().contains(QString::fromUtf8("Kanal A")),
                 qPrintable(QString("%1 kural metni bos: %2")
                                .arg(alan, bilgi->toolTip())));
    }

    // SON EK SUNUCUDAN GELİYOR: ekran ortak değeri olduğu gibi
    // yazmıyor, türetilmiş değeri yazıyor.
    QCOMPARE(form->kanalAlani(1, "kanal-a", "barcode")->text(),
             QString("8690000000001_ka"));
    QCOMPARE(form->kanalAlani(1, "kanal-a", "merchant_sku")->text(),
             QString("SKU-1_ka"));

    delete form;
    delete api;
}

// ── Ana Ürünler satırı (change 20 · 13.7–13.10) ───────────────────────

namespace {

// urunSatiriVaryantli, verilen varyant sayısıyla bir ürün satırı.
QJsonObject urunSatiriVaryantli(int varyantSayisi)
{
    QJsonArray baglar;
    baglar.append(urunBagi(QString::fromUtf8("Mama tabağı"), "1", "15"));
    QJsonObject u = urunSatiri(QString::fromUtf8("360 Derece Mama Tabağı"),
                               "15", QString::fromUtf8("Mama Sandalyesi"),
                               baglar);
    u["variant_count"] = varyantSayisi;
    return u;
}

} // namespace

// TEK VARYANTLI ÜRÜN SATIRINDA STOK VE FİYAT KUTUSU DOLU GELİYOR.
//
// Dükkandaki gerçek stok orada yazıyor; tikleyip Toplu Güncelle denince
// o sayı pazaryerlerine gidiyor.
void EkranTestleri::urunSatiriTekVaryantliKutulariDoldurdu()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();

    // ÜRÜN ADI YALNIZ PENCEREDE ÇİZİLİYOR, hücrede değil.
    //
    // Yaşanmış hata: hücrenin yazısı da çiziliyordu ve ad, biri
    // hücreden biri pencereden olmak üzere iki kez üst üste
    // görünüyordu. Hücre yalnız veri taşıyor; bayrakları kapalı.
    QVERIFY2(t->cellWidget(0, 1), "ürün adı penceresi yok");
    QVERIFY2(t->item(0, 1)->text().isEmpty(),
             "ürün hücresi hâlâ kendi yazısını çiziyor");

    // KUTU SATIRA SIĞIYOR: taşan kutunun alt yarısı kesiliyordu.
    QVERIFY2(t->cellWidget(0, 3)->findChild<QLineEdit *>()->height()
                 < t->rowHeight(0),
             "stok kutusu satır boyundan büyük");

    QWidget *sKap = t->cellWidget(0, 3);
    QVERIFY2(sKap, "tek varyantlı üründe stok kutusu yok");
    auto *stok = sKap->findChild<QLineEdit *>();
    QVERIFY2(stok, "stok kutusu bulunamadı");
    QCOMPARE(stok->text(), QString("15"));
    QVERIFY2(stok->isEnabled(), "tek varyantlı üründe stok kutusu pasif");

    QWidget *fKap = t->cellWidget(0, 4);
    QVERIFY2(fKap, "tek varyantlı üründe fiyat kutusu yok");
    auto *fiyat = fKap->findChild<QLineEdit *>();
    QVERIFY2(fiyat, "fiyat kutusu bulunamadı");
    QCOMPARE(fiyat->text(), QString("89.9000"));
    QVERIFY2(fiyat->isEnabled(), "tek varyantlı üründe fiyat kutusu pasif");

    // ÜÇ DÜĞME: Toplu Güncelle · Detaya Git · Sil.
    QWidget *iKap = t->cellWidget(0, 6);
    QVERIFY2(iKap, "işlemler hücresi yok");
    QPushButton *toplu = nullptr;
    QStringList adlar;
    for (auto *b : iKap->findChildren<QPushButton *>()) {
        adlar << b->text();
        if (b->text().contains(QString::fromUtf8("Toplu Güncelle"))) {
            toplu = b;
        }
    }
    QVERIFY2(toplu, qPrintable("Toplu Güncelle yok: " + adlar.join(" · ")));
    QVERIFY2(toplu->isEnabled(), "tek varyantlı üründe Toplu Güncelle pasif");
    QVERIFY2(adlar.contains(QString::fromUtf8("Detaya Git")),
             qPrintable("Detaya Git yok: " + adlar.join(" · ")));
    QVERIFY2(adlar.contains(QString::fromUtf8("Sil")),
             qPrintable("Sil yok: " + adlar.join(" · ")));

    // "DİĞER İŞLEMLER" MENÜSÜ YOK: satırda yalnız üç düğme var.
    QCOMPARE(adlar.size(), 3);

    delete sayfa;
    delete api;
}

// ÇOK VARYANTLI ÜRÜN SATIRINDA KUTULAR VE TOPLU GÜNCELLE PASİF.
//
// Stok varyantın, ürünün değil: ürün satırında tek bir sayıyı
// yazılabilir yapmak, yanlış sayıyı pazaryerine göndermek olurdu.
// KUTU YİNE ÇİZİLİYOR ama pasif — hiç konmadığında satırın ortasında
// boşluk kalıyor ve liste bozuk görünüyordu.
void EkranTestleri::urunSatiriCokVaryantliKutuKoymuyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(3));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();

    auto *stok = t->cellWidget(0, 3)->findChild<QLineEdit *>();
    QVERIFY2(stok, "çok varyantlı üründe stok kutusu hiç çizilmemiş");
    QVERIFY2(!stok->isEnabled(), "çok varyantlı üründe stok kutusu açık");
    QVERIFY2(stok->toolTip().contains(QString::fromUtf8("varyant")),
             qPrintable("kutu neden pasif söylenmiyor: " + stok->toolTip()));

    auto *fiyat = t->cellWidget(0, 4)->findChild<QLineEdit *>();
    QVERIFY2(fiyat, "çok varyantlı üründe fiyat kutusu hiç çizilmemiş");
    QVERIFY2(!fiyat->isEnabled(), "çok varyantlı üründe fiyat kutusu açık");

    // SAYI YİNE YAZIYOR ve ipucu nedenini söylüyor.
    QCOMPARE(t->item(0, 3)->text(), QString("15"));
    QVERIFY2(t->item(0, 3)->toolTip().contains(QString::fromUtf8("varyantlı")),
             qPrintable("ipucu varyantı söylemiyor: " +
                        t->item(0, 3)->toolTip()));

    // TOPLU GÜNCELLE DURUYOR AMA PASİF: satır hizası bozulmuyor.
    QWidget *iKap = t->cellWidget(0, 6);
    QVERIFY2(iKap, "işlemler hücresi yok");
    QPushButton *toplu = nullptr;
    for (auto *b : iKap->findChildren<QPushButton *>()) {
        if (b->text().contains(QString::fromUtf8("Toplu Güncelle"))) {
            toplu = b;
        }
    }
    QVERIFY2(toplu, "çok varyantlı üründe Toplu Güncelle hiç çizilmemiş");
    QVERIFY2(!toplu->isEnabled(), "çok varyantlı üründe Toplu Güncelle açık");

    delete sayfa;
    delete api;
}

// OK SATIRI AÇIYOR: ALTINA KAPLAYAN BİR SATIR GİRİYOR.
//
// İlan bölümü ürünün ALTINDA açılıyor, sayfanın dibinde ayrı bir kart
// olarak değil: kullanıcı hangi ürüne baktığını kaybetmemeli.
void EkranTestleri::urunSatiriOkIlanBolumunuAciyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    QCOMPARE(t->rowCount(), 1);
    QCOMPARE(sayfa->detaySatiri(), -1);

    sayfa->satiriAcKapat("urun-1");
    QCoreApplication::processEvents();

    // ÜRÜNÜN ALTINA BİR SATIR GİRDİ.
    QCOMPARE(t->rowCount(), 2);
    QCOMPARE(sayfa->detaySatiri(), 1);
    QCOMPARE(sayfa->acikSatir(), QString("urun-1"));

    // KAPLAYAN HÜCRE: bütün kolonları kaplıyor.
    QCOMPARE(t->columnSpan(1, 0), 7);
    QVERIFY2(t->cellWidget(1, 0), "ilan kartı satıra konmamış");

    // AYNI OK TEKRAR: kapanıyor.
    sayfa->satiriAcKapat("urun-1");
    QCoreApplication::processEvents();

    QCOMPARE(t->rowCount(), 1);
    QCOMPARE(sayfa->detaySatiri(), -1);
    QVERIFY2(sayfa->acikSatir().isEmpty(), "kapandıktan sonra açık ürün var");

    // KAPANDIKTAN SONRA PANEL HÂLÂ YAŞIYOR: takeCellWidget yerine
    // removeRow kullanılsaydı Qt kartı siler, ikinci açılış çökerdi.
    QVERIFY2(sayfa->ilanPaneli(), "ilan paneli silinmiş");
    sayfa->satiriAcKapat("urun-1");
    QCoreApplication::processEvents();
    QCOMPARE(t->rowCount(), 2);

    delete sayfa;
    delete api;
}

// ÜRÜN GÖRSELİNİN DÖRT KÖŞESİ DE YUVARLAK.
//
// Yaşanmış hata iki tane: (1) köşeler kırpmayla yapılıyordu ve Qt'de
// kırpma kenar yumuşatması uygulamadığı için köşelerde basamaklı koyu
// kırıntılar kalıyordu; (2) resim QLabel'a konuyordu ve QLabel taşanı
// KESİYORDU — üst köşeler yuvarlak, alt köşeler kare çıkıyordu.
//
// Test pencereyi gerçekten çizdirip köşe piksellerine bakıyor.
void EkranTestleri::urunGorseliDortKosesiYuvarlak()
{
    constexpr int kenar = 52;
    auto *kutu = new GorselKutusu(kenar);

    // TAMAMEN DOLU, KOYU BİR GÖRSEL: köşede bir şey kalırsa görünür.
    QPixmap kaynak(200, 200);
    kaynak.fill(QColor(0, 0, 0));
    kutu->gorseliKoy(kaynak);

    QImage cikti(kenar, kenar, QImage::Format_ARGB32);
    cikti.fill(Qt::transparent);
    kutu->render(&cikti, QPoint(), QRegion(),
                 QWidget::DrawWindowBackground | QWidget::DrawChildren);

    // DÖRT KÖŞE DE SAYDAM: yuvarlatma her köşede uygulanmış.
    const QVector<QPoint> koseler{
        QPoint(1, 1),
        QPoint(kenar - 2, 1),
        QPoint(1, kenar - 2),
        QPoint(kenar - 2, kenar - 2),
    };
    const QStringList adlar{"sol üst", "sağ üst", "sol alt", "sağ alt"};
    for (int i = 0; i < koseler.size(); ++i) {
        const int saydamlik = qAlpha(cikti.pixel(koseler[i]));
        QVERIFY2(saydamlik < 60,
                 qPrintable(QString("%1 köşe yuvarlatılmamış (alpha %2)")
                                .arg(adlar[i]).arg(saydamlik)));
    }

    // ORTA DOLU: yuvarlatma resmi yok etmemiş.
    QVERIFY2(qAlpha(cikti.pixel(kenar / 2, kenar / 2)) > 200,
             "görselin ortası boş");

    delete kutu;
}

// ÜRÜN SATIRINDAKİ GÖRSEL HÜCREYE TAM SIĞIYOR.
//
// Yaşanmış hata: görsel penceresi doğru çiziyordu ama hücredeki kap
// ondan kısa kalıyor ve pencereyi ALTTAN KIRPIYORDU. Ekranda üst
// köşeler yuvarlak, alt köşeler kare görünüyordu — tek başına
// denenen pencere kusursuz olduğu için bu, pencere testinden
// geçiyordu.
void EkranTestleri::urunSatirindakiGorselHucreyeSigiyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    QWidget *kap = t->cellWidget(0, 0);
    QVERIFY2(kap, "görsel hücresinde pencere yok");

    auto *gorsel = static_cast<GorselKutusu *>(
        kap->findChild<QWidget *>("vitrin"));
    QVERIFY2(gorsel, "görsel penceresi yok");

    // KAP GÖRSELDEN KISA OLAMAZ.
    QVERIFY2(kap->height() >= gorsel->height(),
             qPrintable(QString("kap %1 px, görsel %2 px — görsel kırpılıyor")
                            .arg(kap->height()).arg(gorsel->height())));

    // GÖRSEL KABIN İÇİNDE KALIYOR: alt kenarı taşmıyor.
    QVERIFY2(gorsel->geometry().bottom() <= kap->rect().bottom(),
             qPrintable(QString("görselin altı %1, kabın altı %2")
                            .arg(gorsel->geometry().bottom())
                            .arg(kap->rect().bottom())));
    QVERIFY2(gorsel->geometry().top() >= 0, "görselin üstü taşıyor");

    // SATIR BOYU DA YETİYOR.
    QVERIFY2(t->rowHeight(0) >= gorsel->height(),
             qPrintable(QString("satır %1 px, görsel %2 px")
                            .arg(t->rowHeight(0)).arg(gorsel->height())));

    delete sayfa;
    delete api;
}

// İLANI OLAN ÜRÜNÜN SATIRI BAŞTAN SONA YEŞİL.
//
// Yaşanmış hata: renk hücre hücre veriliyordu ve kimi sütun yeşil
// kimi beyaz kalıyordu. Renk satırın TAMAMINDA, görselden düğmelere
// kadar aynı olmak zorunda.
void EkranTestleri::urunSatiriIlanliUrunuBastanSonaBoyuyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    QCoreApplication::processEvents();

    QJsonObject sayim;
    QJsonObject bir;
    bir["product_id"] = "urun-1";
    bir["total"] = 4;
    sayim["counts"] = QJsonArray{bir};
    sayfa->ilanSayilariniUygula(sayim);
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();
    const QColor ilk = t->item(0, 0)->background().color();
    QVERIFY2(ilk != QColor(Qt::white) && ilk.isValid(),
             "ilanı olan ürünün görsel hücresi boyanmamış");

    // BÜTÜN SÜTUNLAR AYNI RENK.
    for (int k = 1; k < t->columnCount(); ++k) {
        QVERIFY2(t->item(0, k), qPrintable(QString("hücre yok: %1").arg(k)));
        QCOMPARE(t->item(0, k)->background().color(), ilk);
    }

    // İLANI OLMAYAN ÜRÜN BEYAZ KALIYOR: yokluğu ayrı bir renkle
    // işaretlemek listeyi alarm tablosuna çevirirdi.
    QJsonObject bos;
    QJsonObject sifir;
    sifir["product_id"] = "urun-1";
    sifir["total"] = 0;
    bos["counts"] = QJsonArray{sifir};
    sayfa->ilanSayilariniUygula(bos);
    QCoreApplication::processEvents();
    QCOMPARE(t->item(0, 0)->background().color(), QColor(Qt::white));

    delete sayfa;
    delete api;
}

// LİSTE YENİDEN ÇİZİLİNCE AÇIK SATIR KAPANIYOR.
//
// setRowCount(0) hücredeki pencereleri siliyor; ilan kartı önceden
// alınmazsa ikinci çizimde ölü işaretçiye dokunuluyordu.
void EkranTestleri::urunListesiYenidenCizilincecAcikSatirKapaniyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1600, 900);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    sayfa->satiriAcKapat("urun-1");
    QCoreApplication::processEvents();
    QCOMPARE(sayfa->detaySatiri(), 1);

    sayfa->urunleriCiz(urunler);
    QCoreApplication::processEvents();

    QCOMPARE(sayfa->detaySatiri(), -1);
    QCOMPARE(sayfa->tablo()->rowCount(), 1);
    QVERIFY2(sayfa->ilanPaneli(), "yeniden çizimde ilan paneli silinmiş");

    // YENİDEN AÇILABİLİYOR.
    sayfa->satiriAcKapat("urun-1");
    QCoreApplication::processEvents();
    QCOMPARE(sayfa->tablo()->rowCount(), 2);

    delete sayfa;
    delete api;
}

// ── Pazaryeri ilanları paneli (change 20 · 13) ────────────────────────

namespace {

// ilanSatiri, bir ilan satırının sunucudan gelen hâli.
QJsonObject ilanSatiri(const QString &id, const QString &kanal,
                       const QString &variantId, const QString &statu,
                       const QStringList &acikIsler,
                       const QJsonArray &kapaliIsler)
{
    QJsonObject o;
    o["id"] = id;
    o["channel"] = kanal;
    o["variant_id"] = variantId;
    o["listing_title"] = QString::fromUtf8("360 Derece Mama Tabağı");
    o["barcode"] = "8690000000001";
    o["merchant_sku"] = "360MamaKabi_" + kanal;
    o["external_id"] = "DIS-" + id;
    o["external_status"] = statu;
    o["stock"] = 15;
    o["sale_price"] = QString("150");
    QJsonArray acik;
    for (const QString &i : acikIsler) acik.append(i);
    o["allowed_actions"] = acik;
    o["blocked_actions"] = kapaliIsler;
    return o;
}

QJsonObject kapaliIs(const QString &is, const QString &sebep)
{
    QJsonObject o;
    o["action"] = is;
    o["reason"] = sebep;
    return o;
}

// varyantOzeti, ürünün bizdeki varyant kaydı.
QJsonObject varyantOzeti(const QString &id, int sira,
                         const QString &etiket, int stok)
{
    QJsonObject o;
    o["id"] = id;
    o["position"] = sira;
    o["label"] = etiket;
    o["stock"] = stok;
    o["sale_price"] = QString("150");
    return o;
}

// tekVaryantliYanit, tek varyantlı ürünün dört ilanı.
QJsonObject tekVaryantliYanit()
{
    QJsonArray ilanlar{
        ilanSatiri("p1", "trendyol", "v1", "Aktif Ürünler",
                   {"stok", "fiyat", "arsivle"},
                   QJsonArray{kapaliIs("sil", QString::fromUtf8(
                       "Silmek için önce arşive alınması gerekiyor."))}),
        ilanSatiri("p2", "n11", "v1", "Satışta",
                   {"stok", "fiyat", "satistan_cek", "sil"}, QJsonArray{}),
        ilanSatiri("p3", "pazarama", "v1",
                   QString::fromUtf8("Onay Bekliyor"), {},
                   QJsonArray{kapaliIs("stok", QString::fromUtf8(
                       "Ürün onayda olduğu için stok güncellenemiyor."))}),
        ilanSatiri("p4", "hepsiburada", "v1", "Satışta",
                   {"stok", "fiyat", "satistan_cek"}, QJsonArray{}),
    };

    QJsonObject satici;
    satici["target_partner_id"] = "ortak-a";
    satici["target_name"] = QString::fromUtf8("Yazan Teknoloji");
    satici["listings"] = ilanlar;

    QJsonObject yanit;
    yanit["product_id"] = "urun-1";
    yanit["sellers"] = QJsonArray{satici};
    yanit["variants"] = QJsonArray{
        varyantOzeti("v1", 1, QString(), 15)};
    return yanit;
}

// cokVaryantliYanit, iki varyantlı ürün.
QJsonObject cokVaryantliYanit()
{
    QJsonArray ilanlar{
        ilanSatiri("p1", "trendyol", "v1", "Aktif Ürünler",
                   {"stok", "fiyat"}, QJsonArray{}),
        ilanSatiri("p2", "n11", "v1", "Satışta",
                   {"stok", "fiyat"}, QJsonArray{}),
        ilanSatiri("p3", "trendyol", "v2",
                   QString::fromUtf8("Onay Sürecinde"), {},
                   QJsonArray{kapaliIs("stok", QString::fromUtf8(
                       "Ürün onay sürecinde."))}),
    };

    QJsonObject satici;
    satici["target_partner_id"] = "ortak-a";
    satici["target_name"] = QString::fromUtf8("Yazan Teknoloji");
    satici["listings"] = ilanlar;

    QJsonObject yanit;
    yanit["product_id"] = "urun-2";
    yanit["sellers"] = QJsonArray{satici};
    yanit["variants"] = QJsonArray{
        varyantOzeti("v1", 1, QString::fromUtf8("Siyah / M"), 15),
        varyantOzeti("v2", 2, QString::fromUtf8("Beyaz / L"), 8)};
    return yanit;
}

} // namespace

// SATIRDAKİ KUTULAR KENDİ SÜTUNLARINA SIĞIYOR.
//
// Yaşanmış hata: hücre kabının öğeler arası boşluğu, ortalamak için
// konan iki esnek boşlukla birlikte sayılınca kabın en küçük
// genişliği kutudan 12 px fazla oluyordu. Kolon dar gelince Qt
// kutuyu SAĞDAN KIRPIYORDU — İLAN rozetinin sağ kenarı yoktu.
void EkranTestleri::urunSatiriKutulariSutunaSigiyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    sayfa->resize(1240, 860);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);

    QJsonObject sayim;
    QJsonObject bir;
    bir["product_id"] = "urun-1";
    bir["total"] = 4;
    sayim["counts"] = QJsonArray{bir};
    sayfa->ilanSayilariniUygula(sayim);

    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();

    // STOK · FİYAT · İLAN: kabın en küçük genişliği kolonu aşamaz.
    const QVector<QPair<int, QString>> kolonlar{
        {3, QString::fromUtf8("STOK")},
        {4, QString::fromUtf8("FİYAT")},
        {5, QString::fromUtf8("İLAN")},
    };
    for (const auto &k : kolonlar) {
        QWidget *kap = t->cellWidget(0, k.first);
        QVERIFY2(kap, qPrintable(k.second + " hücresinde pencere yok"));
        const int gerek = kap->layout()->minimumSize().width();
        const int yer = t->columnWidth(k.first);
        QVERIFY2(gerek <= yer,
                 qPrintable(QString("%1 kutusu %2 px istiyor, kolon %3 px")
                                .arg(k.second).arg(gerek).arg(yer)));
    }

    // KUTULAR HÜCRE PENCERESİNDEN TAŞMIYOR.
    //
    // Yaşanmış hata: kutuya sabit genişlik veriliyordu ve hücre
    // penceresi ondan dar kalınca kutu SAĞDAN KESİLİYORDU — sağ
    // kenarı ve yuvarlak köşeleri yok oluyor, kutu yarım bir
    // dikdörtgen gibi duruyordu. Kolon genişliği yeterliyken bile
    // oluyordu: hücre penceresi her zaman kolon kadar olmuyor.
    for (const auto &k : kolonlar) {
        QWidget *kap = t->cellWidget(0, k.first);
        QWidget *ic = kap->findChild<QWidget *>();
        QVERIFY2(ic, qPrintable(k.second + " hücresi boş"));
        QVERIFY2(ic->geometry().right() <= kap->rect().right(),
                 qPrintable(QString("%1 kutusu %2'de bitiyor, hücre "
                                    "penceresi %3 px")
                                .arg(k.second)
                                .arg(ic->geometry().right())
                                .arg(kap->width())));
        QVERIFY2(ic->geometry().left() >= 0,
                 qPrintable(k.second + " kutusu soldan taşıyor"));
    }

    // GÖRSEL de aynı kuralda.
    QWidget *gKap = t->cellWidget(0, 0);
    QVERIFY2(gKap->layout()->minimumSize().width() <= t->columnWidth(0),
             qPrintable(QString("görsel %1 px istiyor, kolon %2 px")
                            .arg(gKap->layout()->minimumSize().width())
                            .arg(t->columnWidth(0))));

    // İŞLEMLER hücresindeki üç düğme de sığıyor.
    QWidget *iKap = t->cellWidget(0, 6);
    QVERIFY2(iKap->layout()->minimumSize().width() <= t->columnWidth(6),
             qPrintable(QString("işlemler %1 px istiyor, kolon %2 px")
                            .arg(iKap->layout()->minimumSize().width())
                            .arg(t->columnWidth(6))));

    delete sayfa;
    delete api;
}

// DETAY KİPİ: SEKMELER AÇILIYOR, YAYINDAKİ ALANLAR KİLİTLENİYOR.
//
// "Detaya Git" ekleme formunu açıyor ama ürün artık yayında.
// Kategori ve sistem kodu değiştirilemiyor: ilan o kategoride
// açıldı ve sistem kodu varyantları kanalda tek ilanda toplayan
// kod. Pazaryeri kurulum kutusu da kalkıyor — ilk gönderimde
// kullanıldı, bir daha değişmiyor.
void EkranTestleri::urunDetayiKipiAlanlariKilitliyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1240, 900);
    form->show();

    // EKLEME KİPİ: sekme yok, alanlar açık.
    form->yeniUrun("satici-1");
    QCoreApplication::processEvents();
    QVERIFY2(!form->detayKipinde(), "yeni üründe detay kipi açık");
    QVERIFY2(!form->sekmeSeridi()->isVisible(),
             "ekleme kipinde sekme şeridi görünüyor");
    QVERIFY2(form->sistemKoduKutusu()->isReadOnly() == false,
             "ekleme kipinde sistem kodu kilitli");

    delete form;
    delete api;
}

// DETAY KİPİNDE VARYANT ALANLARI VE PAZARYERİ SATIRLARI.
//
// Barkod ve satıcı kodu kilitli; pazaryeri satırının başında tik
// var; varyantın kendi "Varyantı Güncelle" düğmesi duruyor.
void EkranTestleri::urunDetayiKipiVaryantiKilitliyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1240, 900);
    form->show();

    // KİP YÜKLEMEDEN AÇILIYOR: sunucusuz testte ürün yüklemesi
    // gelmiyor ve beklerse test kilitleniyor. Kipin yaptığı iş
    // (kilitler, kalkan bölüm, düğme adları) veriden bağımsız.
    form->detayKipiniAc();
    QCoreApplication::processEvents();

    QVERIFY2(form->detayKipinde(), "detay kipi açılmadı");
    QVERIFY2(form->sekmeSeridi()->isVisible(), "sekme şeridi görünmüyor");

    // KİLİTLİLER.
    QVERIFY2(form->sistemKoduKutusu()->isReadOnly(),
             "detay kipinde sistem kodu açık");
    QVERIFY2(!form->kategoriKutusu()->isEnabled(),
             "detay kipinde kategori açık");

    // PAZARYERİ KURULUM KUTUSU KALKTI.
    if (QWidget *pazar = form->findChild<QWidget *>("kartPazar")) {
        QVERIFY2(!pazar->isVisible(),
                 "detay kipinde pazaryeri kurulum kutusu duruyor");
    }

    // DÜĞME ADLARI GÖNDERİM YAPIP YAPMADIĞINI SÖYLÜYOR.
    QCOMPARE(form->kaydetDugmesi()->text(),
             QString::fromUtf8("Sistemde Güncelle"));
    QCOMPARE(form->kanallaraEkleDugmesi()->text(),
             QString::fromUtf8("Sistemde ve Pazaryerlerinde Güncelle"));

    delete form;
    delete api;
}

// ORTAK GÜNCELLEME YALNIZ SATIŞTAKİ İLANLARI KAPSIYOR.
//
// Arşivdeki, onay sürecindeki ve satışa kapalı ilanın her birinin
// kendi süreci var; tek düğmeyle hepsini birden güncellemek mümkün
// değil. O satırlar kapalı görünüyor ve tikleri alınamıyor.
//
// KARAR İZİN MATRİSİNDEN (ADR-0054 §3): ekranda pazaryeri adına
// bakan koşul yok. "Satışta" demek, matrisin stok ya da fiyat
// güncellemesine izin vermesi demek.
void EkranTestleri::urunDetayiSatistaOlmayaniKapatiyor()
{
    auto *api = new ApiClient;
    auto *form = new ProductEditForm(api);
    form->resize(1240, 900);
    form->show();

    form->detayKipiniAc();
    // KANALLAR ÖNCE: pazaryeri satırları kanal listesinden
    // türetiliyor, sunucusuz testte liste elle veriliyor.
    form->kanallariCiz(QJsonArray{
        kanalKaydi("trendyol", QString::fromUtf8("Trendyol"),
                   "#F27A1A", true),
        kanalKaydi("n11", QString::fromUtf8("n11"), "#D5243E", true),
    });
    form->varyantEkle();
    QCoreApplication::processEvents();
    form->kanalSatirlariniAc(1);
    QCoreApplication::processEvents();

    QVERIFY2(!form->varyantlar().isEmpty(), "varyant açılmadı");
    const QString varyantId = "v1";
    form->varyantKimliginiYazTest(1, varyantId);

    auto ilan = [&](const QString &kanal, const QString &statu,
                    const QStringList &acik) {
        QJsonObject o;
        o["channel"] = kanal;
        o["variant_id"] = varyantId;
        o["external_status"] = statu;
        QJsonArray a;
        for (const QString &i : acik) a.append(i);
        o["allowed_actions"] = a;
        return o;
    };

    QJsonObject satici;
    satici["listings"] = QJsonArray{
        ilan("trendyol", QString::fromUtf8("Aktif Ürünler"),
             {"stok", "fiyat"}),
        ilan("n11", QString::fromUtf8("Arşivde"), {}),
    };
    QJsonObject yanit;
    yanit["sellers"] = QJsonArray{satici};

    form->ilanDurumlariniUygulaTest(yanit);
    QCoreApplication::processEvents();

    bool trendyolBulundu = false, n11Bulundu = false;
    for (const auto &s : form->varyantlar()[0].kanalSatirlari) {
        if (s.kanal == "trendyol") {
            trendyolBulundu = true;
            QVERIFY2(s.guncellenebilir, "satıştaki ilan kapalı");
            QVERIFY2(s.tik && s.tik->isEnabled(),
                     "satıştaki ilanın tiki pasif");
            QVERIFY2(s.durumRozet->text() ==
                         QString::fromUtf8("Aktif Ürünler"),
                     qPrintable("ham statü değişmiş: "
                                + s.durumRozet->text()));
            // STOK AÇIK, BARKOD KİLİTLİ.
            if (QLineEdit *g = s.alanlar.value("stock")) {
                QVERIFY2(!g->isReadOnly(), "satıştaki ilanda stok kapalı");
            }
            if (QLineEdit *g = s.alanlar.value("barcode")) {
                QVERIFY2(g->isReadOnly(), "barkod açık kalmış");
            }
        }
        if (s.kanal == "n11") {
            n11Bulundu = true;
            QVERIFY2(!s.guncellenebilir, "arşivdeki ilan açık");
            QVERIFY2(s.tik && !s.tik->isEnabled(),
                     "arşivdeki ilanın tiki açık");
            QVERIFY2(s.tik && !s.tik->isChecked(),
                     "arşivdeki ilan tikli gelmiş");
            if (QLineEdit *g = s.alanlar.value("stock")) {
                QVERIFY2(g->isReadOnly(), "arşivdeki ilanda stok açık");
            }
        }
    }
    QVERIFY2(trendyolBulundu && n11Bulundu, "kanal satırları bulunamadı");

    delete form;
    delete api;
}

// PAZARYERİ AMBLEMLERİ KAYNAKTAN AÇILIYOR.
//
// Yaşanmış hata: dosyalar kaynağa gömülüydü, yol da doğruydu, ama
// uygulama Qt'nin SVG modülünü bağlamıyordu. QPixmap bir SVG'yi
// ancak o eklenti varken açabiliyor; yoksa HATA VERMEDEN boş
// dönüyor ve ekran harf yer tutucusuna düşüyor. Sessiz bir hata
// olduğu için ekrana bakarak sebebi anlaşılmıyordu.
void EkranTestleri::pazaryeriAmblemleriAciliyor()
{
    const QStringList kanallar{"trendyol", "hepsiburada", "n11"};
    for (const QString &kod : kanallar) {
        const QString yol = QString(":/pazaryeri/%1.svg").arg(kod);
        QVERIFY2(QFile::exists(yol),
                 qPrintable("kaynakta yok: " + yol));

        const QPixmap pm(yol);
        QVERIFY2(!pm.isNull(),
                 qPrintable(QString("%1 açılamadı — Qt6::Svg bağlı mı?")
                                .arg(yol)));
        QVERIFY2(pm.width() > 0 && pm.height() > 0,
                 qPrintable(QString("%1 boş çıktı").arg(yol)));

        // KUTUYA TAM SIĞIYOR, kesilmiyor.
        //
        // Amblemlerin en-boy oranı birbirini tutmuyor (n11 552×182,
        // Hepsiburada 281×48). Tek bir boya zorlandığında kimi
        // eziliyor kimi kutunun yanından taşıp kesiliyordu.
        constexpr int gen = 132, boy = 30;
        const QPixmap kutulu = Amblem::pazaryeri(kod, gen, boy);
        QVERIFY2(!kutulu.isNull(),
                 qPrintable(kod + " çizilemedi"));

        const qreal oran = kutulu.devicePixelRatio();
        const qreal mantiksalGen = kutulu.width() / oran;
        const qreal mantiksalBoy = kutulu.height() / oran;
        QVERIFY2(mantiksalGen <= gen + 1,
                 qPrintable(QString("%1 kutudan geniş: %2 > %3")
                                .arg(kod).arg(mantiksalGen).arg(gen)));
        QVERIFY2(mantiksalBoy <= boy + 1,
                 qPrintable(QString("%1 kutudan uzun: %2 > %3")
                                .arg(kod).arg(mantiksalBoy).arg(boy)));

        // BİR KENARA TAM OTURUYOR: iki kenardan da küçükse amblem
        // gereksiz küçülmüş demek.
        QVERIFY2(mantiksalGen >= gen - 1 || mantiksalBoy >= boy - 1,
                 qPrintable(QString("%1 kutuyu doldurmuyor: %2x%3")
                                .arg(kod).arg(mantiksalGen)
                                .arg(mantiksalBoy)));
    }
}

// AÇILAN İLAN BÖLÜMÜ TABLONUN GÖRÜNEN ALANINA SIĞIYOR.
//
// Yaşanmış hata: kolonların toplamı pencereden genişti, tablo yana
// kayıyordu ve sağdaki her şey — GÜNCELLE ile İŞLEMLER düğmeleri,
// satıcı şeridinin yuvarlak sağ köşesi — pencere kenarında
// kesiliyordu. Kesilen köşe "yuvarlatılmamış" gibi görünüyordu.
//
// Test gerçek bir pencere boyunda ölçüyor: hiçbir şey görünen alanın
// dışına taşamaz.
void EkranTestleri::ilanBolumuGorunenAlanaSigiyor()
{
    auto *api = new ApiClient;
    auto *sayfa = new ProductListPage(api);
    // GERÇEKÇİ PENCERE BOYU: kenar çubuğu çıkınca sayfaya kalan yer.
    sayfa->resize(1240, 860);
    sayfa->show();

    QJsonArray urunler;
    urunler.append(urunSatiriVaryantli(1));
    sayfa->urunleriCiz(urunler);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *t = sayfa->tablo();

    // ÜRÜN TABLOSU: kolonların toplamı görünen alanı aşmıyor.
    //
    // DAR PENCEREDE DE GEÇERLİ: sayfa bir yığın pencerenin içinde
    // duruyor ve gerçek genişliği kurulduğu andakinden küçük
    // olabiliyor. Ürün kolonunun genişliği o yüzden kendimiz
    // hesaplıyoruz.
    // ÖLÇÜLER SAYFANIN genişliği: pencere boyu değil. Sayfa, kenar
    // çubuğundan artan yeri alıyor; 1500 px'lik bir pencerede sayfaya
    // 1240, 1240 px'lik pencerede 990 civarı kalıyor.
    //
    // TASARIMIN TABANI yaklaşık 1180 px.
    //
    // Altında İŞLEMLER sütunundaki üç düğme (Toplu Güncelle · Detaya
    // Git · Sil, birlikte 420 px civarı) ile sabit ölçülü stok, fiyat
    // ve ilan kutuları artık sığmıyor. Uygulamanın kendi penceresinde
    // sayfaya 1290 px civarı kalıyor, yani rahat sığıyor.
    for (int genislik : {1500, 1320, 1180}) {
        sayfa->resize(genislik, 860);
        sayfa->layout()->activate();
        QCoreApplication::processEvents();
        sayfa->kolonlariYerlestir();

        int toplam = 0;
        QStringList dokum;
        for (int k = 0; k < t->columnCount(); ++k) {
            toplam += t->columnWidth(k);
            dokum << QString("%1=%2").arg(k).arg(t->columnWidth(k));
        }
        QVERIFY2(toplam <= t->viewport()->width(),
                 qPrintable(QString("%1 px pencerede kolon toplamı %2 px, "
                                    "görünen alan %3 px [%4]")
                                .arg(genislik).arg(toplam)
                                .arg(t->viewport()->width())
                                .arg(dokum.join(" "))));

        // DÜĞMELER BİRBİRİNİN ÜSTÜNE BİNMİYOR.
        //
        // Yaşanmış hata: düğmelere ölçülen genişlik sabit olarak
        // veriliyordu ve o ölçü düzenin ayırdığından on piksel fazla
        // çıkıyordu; "Toplu Güncelle" komşusunun üstüne biniyordu.
        // Düğme kendi boyunda durduğunda düzen onları asla üst üste
        // koymuyor.
        if (QWidget *ik = t->cellWidget(0, 6)) {
            auto dugmeler = ik->findChildren<QPushButton *>();
            std::sort(dugmeler.begin(), dugmeler.end(),
                      [](QPushButton *a, QPushButton *b) {
                return a->geometry().left() < b->geometry().left();
            });
            for (int i = 1; i < dugmeler.size(); ++i) {
                const int oncekiSag = dugmeler[i - 1]->geometry().right();
                const int buSol = dugmeler[i]->geometry().left();
                QVERIFY2(buSol > oncekiSag,
                         qPrintable(QString("\"%1\" %2'de bitiyor, "
                                            "\"%3\" %4'te başlıyor")
                                        .arg(dugmeler[i - 1]->text())
                                        .arg(oncekiSag)
                                        .arg(dugmeler[i]->text())
                                        .arg(buSol)));
            }

            // YAZI DA KESİLMİYOR.
            for (auto *b : dugmeler) {
                const int gerek = b->fontMetrics()
                                      .horizontalAdvance(b->text());
                QVERIFY2(b->width() >= gerek,
                         qPrintable(QString("\"%1\" düğmesi %2 px, "
                                            "yazı %3 px")
                                        .arg(b->text()).arg(b->width())
                                        .arg(gerek)));
            }
        }
    }
    sayfa->resize(1240, 860);
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    // AÇILAN BÖLÜM.
    sayfa->satiriAcKapat("urun-1");
    sayfa->ilanlariCiz(QString::fromUtf8("Ürün"), tekVaryantliYanit());
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    ProductListingsPanel *panel = sayfa->ilanPaneli();
    QVERIFY2(!panel->saticiOklari().isEmpty(), "satıcı oku yok");
    panel->saticiOklari()[0]->click();
    sayfa->layout()->activate();
    QCoreApplication::processEvents();

    const int sinir = t->viewport()->mapToGlobal(
        QPoint(t->viewport()->width(), 0)).x();

    // SATICI ŞERİDİ SINIRIN İÇİNDE BİTİYOR.
    QWidget *govde = panel->saticiGovdeleri()[0];
    const int govdeSag = govde->mapToGlobal(
        QPoint(govde->width(), 0)).x();
    QVERIFY2(govdeSag <= sinir,
             qPrintable(QString("satıcı gövdesi %1'de bitiyor, sınır %2")
                            .arg(govdeSag).arg(sinir)));

    // İŞLEMLER DÜĞMESİ DE SINIRIN İÇİNDE.
    QVERIFY2(!panel->satirlar().isEmpty(), "ilan satırı yok");
    QPushButton *islem = panel->satirlar().last().islemlerBtn;
    QVERIFY2(islem, "işlemler düğmesi yok");
    const int islemSag = islem->mapToGlobal(QPoint(islem->width(), 0)).x();
    QVERIFY2(islemSag <= sinir,
             qPrintable(QString("işlemler düğmesi %1'de bitiyor, sınır %2")
                            .arg(islemSag).arg(sinir)));

    delete sayfa;
    delete api;
}

// TEK VARYANTLI ÜRÜNDE VARYANT BAŞLIĞI YAZILMIYOR.
//
// "Varyant 1" varyantsız üründe yalnız gürültü; stok ve fiyat kutusu o
// zaman ürün satırında duruyor.
void EkranTestleri::ilanPaneliTekVaryantliUrunuBasliksizCiziyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(tekVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(panel->varyantlar().isEmpty(),
             "tek varyantlı üründe varyant başlığı çizilmiş");
    QVERIFY2(!panel->varyantliMi(),
             "tek varyantlı ürün çok varyantlı sayılmış");
    QCOMPARE(panel->satirlar().size(), 4);
    QCOMPARE(panel->saticiBasliklari().size(), 1);

    delete panel;
}

// ÇOK VARYANTLI ÜRÜNDE STOK VE FİYAT VARYANT SEVİYESİNE İNİYOR.
//
// Ürünün tek bir stoğu yok; üstte tek sayı göstermeye kalkmak yanlış
// sayı göstermek olurdu.
void EkranTestleri::ilanPaneliCokVaryantliUrunuVaryantaBoluyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(cokVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(panel->varyantliMi(), "çok varyantlı ürün tanınmadı");
    QCOMPARE(panel->varyantlar().size(), 2);

    // ETİKET KULLANICININ YAZDIĞI (ADR-0049).
    QCOMPARE(panel->varyantlar()[0].etiket, QString::fromUtf8("Siyah / M"));
    QCOMPARE(panel->varyantlar()[1].etiket, QString::fromUtf8("Beyaz / L"));

    // HER VARYANTIN KENDİ STOĞU.
    QCOMPARE(panel->varyantlar()[0].stok->text(), QString("15"));
    QCOMPARE(panel->varyantlar()[1].stok->text(), QString("8"));

    // SAYAÇ VARYANT BAŞINA. TİKLER KAPALI BAŞLIYOR: Toplu Güncelle
    // tikli satırlara YAZIYOR; hepsi tikli açılsaydı kullanıcı
    // düğmeye bastığı anda dokunmak istemediği ilanlara da yazmış
    // olurdu.
    QCOMPARE(panel->varyantlar()[0].sayac->text(),
             QString::fromUtf8("0/2 SEÇİLİ"));
    QCOMPARE(panel->varyantlar()[1].sayac->text(),
             QString::fromUtf8("0/1 SEÇİLİ"));

    for (const IlanSatiri &s : panel->satirlar()) {
        QVERIFY2(s.tik && !s.tik->isChecked(), "ilan tikli açılmış");
    }

    delete panel;
}

// ETİKET BOŞSA SIRAYA DÜŞÜYOR.
void EkranTestleri::ilanPaneliEtiketsizVaryantaSiraYaziyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    QJsonObject yanit = cokVaryantliYanit();
    QJsonArray varyantlar = yanit["variants"].toArray();
    QJsonObject ilk = varyantlar[0].toObject();
    ilk["label"] = QString();
    varyantlar[0] = ilk;
    yanit["variants"] = varyantlar;

    panel->ciz(yanit);
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(panel->varyantlar()[0].etiket, QString::fromUtf8("Varyant 1"));

    delete panel;
}

// TİKSİZ SATIR TOPLU GÜNCELLEMEDEN ETKİLENMİYOR — EZME YASAĞI.
void EkranTestleri::ilanPaneliTopluGuncellemeTiksiziAtliyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(tekVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    // BİRİNCİ SATIR TİKLENİYOR, İKİNCİSİ TİKSİZ BIRAKILIYOR.
    // (Tikler kapalı başlıyor.)
    panel->satirlar()[0].tik->setChecked(true);
    QCoreApplication::processEvents();

    panel->topluGuncelle("42", "199");
    QCoreApplication::processEvents();

    QCOMPARE(panel->satirlar()[0].stok->text(), QString("42"));
    QCOMPARE(panel->satirlar()[0].fiyat->text(), QString("199"));

    // TİKSİZ SATIR HİÇ DEĞİŞMEDİ.
    QCOMPARE(panel->satirlar()[1].stok->text(), QString("15"));
    QCOMPARE(panel->satirlar()[1].fiyat->text(), QString("150"));

    delete panel;
}

// BOŞ BIRAKILAN ALAN ÖTEKİNİ SIFIRLAMIYOR — EZME YASAĞI.
//
// Yaşanmış hata: stok güncellendi, fiyat kutusu 0 oldu.
void EkranTestleri::ilanPaneliBosAlanOtekiniSifirlamiyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(tekVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    panel->satirlar()[0].tik->setChecked(true);
    QCoreApplication::processEvents();

    // YALNIZ STOK YAZILIYOR, FİYAT BOŞ.
    panel->topluGuncelle("42", QString());
    QCoreApplication::processEvents();

    QCOMPARE(panel->satirlar()[0].stok->text(), QString("42"));
    QCOMPARE(panel->satirlar()[0].fiyat->text(), QString("150"));

    delete panel;
}

// İZİN VERİLMEYEN İLANDA KUTULAR VE GÜNCELLE PASİF.
//
// EKRANDA PAZARYERİ ADINA BAKAN KOŞUL YOK: hangi işin açık olduğunu
// sunucudan gelen izin matrisi söylüyor.
void EkranTestleri::ilanPaneliOnaySurecindeKutulariKapatiyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(tekVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    // ÜÇÜNCÜ SATIR onay bekliyor: hiçbir iş açık değil.
    const IlanSatiri &onayda = panel->satirlar()[2];
    QVERIFY2(!onayda.stok->isEnabled(), "onaydaki ilanda stok kutusu açık");
    QVERIFY2(!onayda.fiyat->isEnabled(), "onaydaki ilanda fiyat kutusu açık");
    QVERIFY2(!onayda.guncelleBtn->isEnabled(),
             "onaydaki ilanda Güncelle düğmesi açık");
    QVERIFY2(!onayda.guncelleBtn->toolTip().isEmpty(),
             "pasif düğmenin sebebi yazılmamış");

    // BİRİNCİ SATIR satışta: kutular açık.
    const IlanSatiri &satista = panel->satirlar()[0];
    QVERIFY2(satista.stok->isEnabled(), "satıştaki ilanda stok kutusu kapalı");
    QVERIFY2(satista.guncelleBtn->isEnabled(),
             "satıştaki ilanda Güncelle kapalı");

    delete panel;
}

// SATICILAR KAPALI AÇILIYOR VE AYNI ANDA YALNIZ BİRİ AÇIK.
//
// İki satıcı × üç varyant × dört pazaryeri = tek ürünün altında yirmi
// dört satır. Hepsi açıkken ekran çarşafa dönüyor; ikinci satıcıya
// tıklanınca birincisi kapanıyor.
void EkranTestleri::ilanPaneliTekSaticiyiAcikTutuyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    QJsonObject yanit = tekVaryantliYanit();
    QJsonArray saticilar = yanit["sellers"].toArray();
    QJsonObject ikinci;
    ikinci["target_partner_id"] = "ortak-b";
    ikinci["target_name"] = QString::fromUtf8("F&Y Teknoloji");
    ikinci["listings"] = QJsonArray{
        ilanSatiri("p9", "trendyol", "v1", "Aktif Ürünler",
                   {"stok", "fiyat"}, QJsonArray{})};
    saticilar.append(ikinci);
    yanit["sellers"] = saticilar;

    panel->ciz(yanit);
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(panel->saticiGovdeleri().size(), 2);
    QCOMPARE(panel->saticiOklari().size(), 2);

    // İKİSİ DE KAPALI AÇILIYOR.
    QVERIFY2(!panel->saticiGovdeleri()[0]->isVisible(),
             "birinci satıcı açık açılmış");
    QVERIFY2(!panel->saticiGovdeleri()[1]->isVisible(),
             "ikinci satıcı açık açılmış");

    panel->saticiOklari()[0]->click();
    QCoreApplication::processEvents();
    QVERIFY2(panel->saticiGovdeleri()[0]->isVisible(),
             "tıklanan satıcı açılmadı");

    // İKİNCİSİNE TIKLANINCA BİRİNCİSİ KAPANIYOR.
    panel->saticiOklari()[1]->click();
    QCoreApplication::processEvents();
    QVERIFY2(panel->saticiGovdeleri()[1]->isVisible(),
             "ikinci satıcı açılmadı");
    QVERIFY2(!panel->saticiGovdeleri()[0]->isVisible(),
             "ikinciye tıklanınca birinci satıcı kapanmadı");

    // AYNISINA TEKRAR TIKLAMAK KAPATIYOR.
    panel->saticiOklari()[1]->click();
    QCoreApplication::processEvents();
    QVERIFY2(!panel->saticiGovdeleri()[1]->isVisible(),
             "aynı satıcıya tekrar tıklanınca kapanmadı");

    delete panel;
}

// UZUN İLAN BAŞLIĞI SÜTUNU ŞİŞİRMİYOR.
//
// Yaşanmış hata: QLabel yazıyı kısaltmadığı için uzun bir ilan
// başlığı kolonun istediği genişliği yazının tamamı kadar yapıyordu
// ve sağdaki GÜNCELLE ile İŞLEMLER düğmeleri kartın dışına taşıp
// görünmez oluyordu.
void EkranTestleri::ilanPaneliUzunBasligiSutunaSigdiriyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1200, 600);
    panel->show();

    const QString upuzun = QString::fromUtf8(
        "Bebek Bezi Kovası Uyumlu Yedek Çöp Poşeti 9 Metre 27 cm "
        "Korbell Tommee Tippee Sangenic Uyumlu Üçlü Avantaj Paketi");

    QJsonObject yanit = tekVaryantliYanit();
    QJsonArray saticilar = yanit["sellers"].toArray();
    QJsonObject satici = saticilar[0].toObject();
    QJsonArray ilanlar = satici["listings"].toArray();
    for (int i = 0; i < ilanlar.size(); ++i) {
        QJsonObject o = ilanlar[i].toObject();
        o["listing_title"] = upuzun;
        ilanlar[i] = o;
    }
    satici["listings"] = ilanlar;
    saticilar[0] = satici;
    yanit["sellers"] = saticilar;

    panel->ciz(yanit);
    panel->saticiOklari()[0]->click();
    panel->layout()->activate();
    QCoreApplication::processEvents();

    // BAŞLIK ETİKETİ KOLONA GENİŞLİK DAYATMIYOR.
    QWidget *govde = panel->saticiGovdeleri()[0];
    auto *baslik = govde->findChild<QLabel *>("ilanBasligi");
    QVERIFY2(baslik, "ilan başlığı etiketi yok");
    QVERIFY2(baslik->minimumSizeHint().width() < 260,
             qPrintable(QString("başlık kolona %1 px dayatıyor")
                            .arg(baslik->minimumSizeHint().width())));

    // İŞLEMLER DÜĞMESİ GÖVDENİN İÇİNDE KALIYOR.
    const IlanSatiri &satir = panel->satirlar()[0];
    QVERIFY2(satir.islemlerBtn, "işlemler düğmesi yok");
    const int sag = satir.islemlerBtn->mapTo(govde, QPoint(
        satir.islemlerBtn->width(), 0)).x();
    QVERIFY2(sag <= govde->width(),
             qPrintable(QString("işlemler düğmesi %1 px'te bitiyor, "
                                "gövde %2 px").arg(sag).arg(govde->width())));

    delete panel;
}

// HAM STATÜ OLDUĞU GİBİ YAZILIYOR.
//
// Pazaryerinin kendi kelimesi çevrilmiyor: çevrilirse kullanıcı
// pazaryeri panelinde aynı kelimeyi bulamıyor (ADR-0054 §1).
void EkranTestleri::ilanPaneliHamStatuyuOlduguGibiYaziyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(tekVaryantliYanit());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QCOMPARE(panel->satirlar()[0].hamStatu, QString::fromUtf8("Aktif Ürünler"));
    QCOMPARE(panel->satirlar()[2].hamStatu, QString::fromUtf8("Onay Bekliyor"));

    delete panel;
}

// HİÇ İLAN YOKKEN YAZI GÖSTERİLİYOR.
void EkranTestleri::ilanPaneliBosListedeYaziGosteriyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    panel->ciz(QJsonObject());
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QVERIFY2(panel->bosYazisi()->isVisible(), "boş durum yazısı görünmüyor");
    QVERIFY2(panel->satirlar().isEmpty(), "boş yanıtta satır çizilmiş");
    QVERIFY2(!panel->gonderimTablosu()->isVisible(),
             "boş yanıtta gönderim tablosu görünüyor");

    delete panel;
}

// GÖNDERİM DURUMU HEDEF BAŞINA BİR SATIR.
void EkranTestleri::ilanPaneliGonderimDurumunuHedefBasinaYaziyor()
{
    auto *panel = new ProductListingsPanel;
    panel->resize(1500, 700);
    panel->show();

    QJsonObject is1;
    is1["channel"] = "trendyol";
    is1["target_partner_id"] = "ortak-a";
    is1["target_name"] = QString::fromUtf8("Yazan Teknoloji");
    is1["status"] = "sonuclandi";
    is1["attempt_count"] = 1;
    is1["last_error"] = QString::fromUtf8("8690000000001: Marka bulunamadı");

    QJsonObject yanit;
    yanit["product_id"] = "urun-1";
    yanit["dispatches"] = QJsonArray{is1};

    panel->ciz(yanit);
    panel->layout()->activate();
    QCoreApplication::processEvents();

    QTableWidget *g = panel->gonderimTablosu();
    QVERIFY2(g->isVisible(), "gönderim tablosu görünmüyor");
    QCOMPARE(g->rowCount(), 1);
    QCOMPARE(g->item(0, 0)->text(), QString("trendyol"));

    // DURUM BİZİM ÜRETTİĞİMİZ, okunur Türkçeye çevriliyor.
    QVERIFY2(g->item(0, 2)->text().contains(QString::fromUtf8("Sonuçlandı")),
             qPrintable("durum: " + g->item(0, 2)->text()));
    // PAZARYERİNİN METNİ OLDUĞU GİBİ.
    QVERIFY2(g->item(0, 4)->text().contains(
                 QString::fromUtf8("Marka bulunamadı")),
             qPrintable("sebep: " + g->item(0, 4)->text()));

    delete panel;
}

// BAĞLANMAMIŞ İLANLAR LİSTESİ: kolonlar ve boş durum.
//
// BOŞ LİSTE YAZIYLA SÖYLENİYOR: boş bir tablo "hiç ilanım yok" diye
// okunuyor; oysa bağ kurulmadığı için bekleyen ilanlar pazaryerinde
// duruyor olabilir.
// ─────────────────────────────────────────────────────────────────────
// Satıcı / Pazaryeri Ürünleri ekranı
//
// NEDEN BU TESTLER VAR: ekran pazaryerinin KENDİ panelini taklit
// ediyor ve pazaryerlerinin panelleri birbirine benzemiyor
// (Hepsiburada dört kova + ayrı "API STATÜSÜ" kutusu, Trendyol üç kova
// + alt kırılım, n11 sekiz kova). Kovalar ekranda yazılı olsaydı
// beşinci pazaryeri eklendiğinde ekran onu yanlış gösterirdi. Testlerin
// asıl sorusu şu: ekran gelen veriyi mi çiziyor, yoksa bildiği bir
// şablonu mu dayatıyor (ADR-0054 §3).
// ─────────────────────────────────────────────────────────────────────

namespace {

// kovaOgesi, `filters[].items[]` içindeki bir rozet.
QJsonObject kovaOgesi(const QString &kod, const QString &ad, int sayi,
                      const QString &ton,
                      const QJsonArray &cocuklar = QJsonArray())
{
    QJsonObject o;
    o["code"] = kod;
    o["label"] = ad;
    o["count"] = sayi;
    o["tone"] = ton;
    if (!cocuklar.isEmpty()) o["children"] = cocuklar;
    return o;
}

// kovaGrubu, `filters[]` içindeki bir süzgeç grubu.
QJsonObject kovaGrubu(const QString &anahtar, const QString &etiket,
                      const QString &ipucu, const QJsonArray &ogeler)
{
    QJsonObject g;
    g["key"] = anahtar;
    g["label"] = etiket;
    g["hint"] = ipucu;
    g["items"] = ogeler;
    return g;
}

// ilanKaydi, `listings[]` içindeki bir satır.
QJsonObject ilanKaydi(const QString &kimlik, const QString &baslik,
                      bool bagli)
{
    QJsonObject i;
    i["id"] = QString("ilan-") + kimlik;
    i["listing_title"] = baslik;
    i["merchant_sku"] = QString("SKU-") + kimlik;
    i["barcode"] = QString("869000000") + kimlik;
    i["stock_code"] = QString("STK-") + kimlik;
    i["stock"] = 7;
    i["sale_price"] = "129.90";
    i["external_status"] = QString::fromUtf8("Satışta");
    i["status_group"] = "durum";
    i["status_detail"] = "satista";
    if (bagli) {
        i["product_id"] = QString("urun-") + kimlik;
        i["product_title"] = QString::fromUtf8("Ana ürün ") + kimlik;
    }
    return i;
}

// ilanSayfaBilgisi, yanıttaki `page` nesnesi.
QJsonObject ilanSayfaBilgisi(int toplam)
{
    QJsonObject s;
    s["total"] = toplam;
    s["limit"] = 50;
    s["offset"] = 0;
    return s;
}

// sebepKaydi, `reasons[]` içindeki bir satır.
QJsonObject sebepKaydi(const QString &kod, const QString &metin, int sayi)
{
    QJsonObject s;
    s["code"] = kod;
    s["label"] = metin;
    s["count"] = sayi;
    return s;
}

// pazaryeriApisi, iki firma ve iki pazaryeriyle dolu sahte istemci.
//
// İKİNCİ FİRMANIN HEPSİBURADA HESABI DOĞRULANMAMIŞ: ekran onu o
// pazaryerinin sekmelerine koymamalı.
SahteApi *pazaryeriApisi()
{
    auto *api = new SahteApi;
    api->platformlar = QJsonArray{
        platformKaydi("trendyol", QString::fromUtf8("Trendyol"), "#F27A1A"),
        platformKaydi("hepsiburada", QString::fromUtf8("Hepsiburada"),
                      "#FF6000")};
    api->firmalar = QJsonArray{
        firmaKaydi("f1", QString::fromUtf8("Yazan Teknoloji")),
        firmaKaydi("f2", QString::fromUtf8("Hamile Meyveleri"))};
    api->baglantilar["f1"] = QJsonArray{baglantiKaydi("trendyol", "ok"),
                                        baglantiKaydi("hepsiburada", "ok")};
    api->baglantilar["f2"] = QJsonArray{
        baglantiKaydi("trendyol", "ok"),
        baglantiKaydi("hepsiburada", "failed")};
    return api;
}

// pazaryeriSayfasi, ekranı kurup kaynakları yükler.
UnlinkedListingsPage *pazaryeriSayfasi(SahteApi *api, int en = 1700,
                                       int boy = 900)
{
    auto *sayfa = new UnlinkedListingsPage(api);
    sayfa->resize(en, boy);
    sayfa->show();
    sayfa->yenile();
    sayfa->layout()->activate();
    QCoreApplication::processEvents();
    return sayfa;
}

// sayfayiCiz, yanıtı verip yerleşimi oturtur.
//
// YERLEŞİM İKİ TUR OTURTULUYOR. İki sebebi var:
//   1. akış düzeninde rozetler alt satıra indiğinde kabın boyu
//      değişiyor ve üstteki yerleşimin bunu görmesi için ikinci bir
//      tur gerekiyor;
//   2. tablo kolon genişliği değişince hücre PENCERELERİNİN boyunu
//      kuyruğa alınmış bir işte güncelliyor; tek turda ölçülen
//      pencere hâlâ eski genişliğinde oluyor.
void sayfayiCiz(UnlinkedListingsPage *sayfa, const QJsonObject &yanit)
{
    sayfa->ilanlariCiz(yanit);
    for (int tur = 0; tur < 2; ++tur) {
        sayfa->layout()->activate();
        QCoreApplication::processEvents();
        // GERÇEKTEN ÇİZDİRİLİYOR: tablo hücre PENCERELERİNİ ancak
        // çizim sırasında yerine oturtuyor. Çizdirilmeden ölçülen
        // pencere kurulduğu andaki genişliğinde kalıyor ve test
        // kullanıcının gördüğünü değil, ara bir hâli ölçüyor.
        sayfa->grab();
    }
}

// kilitliKova, Hepsiburada'nın "Kilitli" kovası — SEBEP SÜZGECİ
// İŞARETLİ, sunucudaki tabloyla aynı (`has_reasons`).
QJsonObject kilitliKova()
{
    QJsonObject k = kovaOgesi("kilitli", QString::fromUtf8("Kilitli"), 1,
                              "engel");
    k["has_reasons"] = true;
    return k;
}

// dortKova, Hepsiburada'nın üst sırasındaki dört kova.
QJsonArray dortKova()
{
    return QJsonArray{
        kovaOgesi("satista", QString::fromUtf8("Satışta"), 56, "aktif"),
        kovaOgesi("tukendi", QString::fromUtf8("Tükendi"), 34, "uyari"),
        kovaOgesi("satisa_kapali", QString::fromUtf8("Satışa Kapalı"), 16,
                  "notr"),
        kilitliKova()};
}

} // namespace

// İLAN LİSTESİ: kolonlar, para birimi, ham statü ve boş durum.
//
// BOŞ LİSTE YAZIYLA SÖYLENİYOR: boş bir tablo "hiç ilanım yok" diye
// okunuyor; oysa ilanlar pazaryerinde duruyor olabilir.
void EkranTestleri::baglanmamisIlanlarKolonlariVeBosDurumu()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Bebek bezi 2 numara"), false)};
    yanit["page"] = ilanSayfaBilgisi(1);
    yanit["linked"] = 10;
    yanit["unlinked"] = 1;
    sayfayiCiz(sayfa, yanit);

    QTableWidget *t = sayfa->tablo();
    // ON KOLON: SKU ve PAZARYERİ DURUMU sütunları kaldırıldı.
    QCOMPARE(t->columnCount(), 10);
    QCOMPARE(t->rowCount(), 1);
    QCOMPARE(t->horizontalHeaderItem(1)->text(),
             QString::fromUtf8("ÜRÜN İSMİ (İLAN BAŞLIĞI)"));
    QCOMPARE(t->horizontalHeaderItem(2)->text(),
             QString::fromUtf8("BARKOD"));
    QCOMPARE(t->horizontalHeaderItem(9)->text(),
             QString::fromUtf8("PAZARYERİ İŞLEMLERİ"));
    // BARKOD KISALTILMIŞ GÖSTERİLİYOR (ilk dört karakter + "…"), tam hâli
    // Qt::UserRole'da — hücreye tıklanınca kopyalanabilir kutuda açılıyor.
    QCOMPARE(t->item(0, 2)->text(), QString::fromUtf8("8690…"));
    QCOMPARE(t->item(0, 2)->data(Qt::UserRole).toString(),
             QString("8690000001"));

    // FİYAT PARA BİRİMİYLE: sayı tek başına stok sütunundan ayırt
    // edilemiyordu.
    QVERIFY2(t->item(0, 5)->text().contains(QString::fromUtf8("₺")),
             qPrintable("fiyat: " + t->item(0, 5)->text()));

    QVERIFY2(sayfa->bagYazisi()->text().contains(
                 QString::fromUtf8("10 bağlı")),
             qPrintable("bağ sayısı: " + sayfa->bagYazisi()->text()));

    // BOŞ LİSTEDE TABLO GİZLENİYOR, YAZI GÖRÜNÜYOR.
    QJsonObject bos;
    bos["listings"] = QJsonArray();
    bos["page"] = ilanSayfaBilgisi(0);
    sayfayiCiz(sayfa, bos);

    QVERIFY2(sayfa->bosYazisi()->isVisible(),
             "boş durum yazısı görünmüyor");
    QVERIFY2(!t->isVisible(), "boş listede tablo görünüyor");

    delete sayfa;
    delete api;
}

// BARKOD / STOK KODU HÜCRESİ TIKLANINCA TAM HÂLİ KOPYALANABİLİR KUTUDA
// AÇILIYOR: tabloda kırpık (ilk dört karakter) gösteriliyor; kullanıcı
// tam kodu bu kutudan kopyalıyor.
void EkranTestleri::pazaryeriUrunleriKodHucresiTiklayincaKopyaKutusuAcar()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Bebek bezi 2 numara"), false)};
    yanit["page"] = ilanSayfaBilgisi(1);
    sayfayiCiz(sayfa, yanit);

    QTableWidget *t = sayfa->tablo();

    // Barkod hücresine tıkla (kolon 2).
    const QPoint nokta = t->visualItemRect(t->item(0, 2)).center();
    QTest::mouseClick(t->viewport(), Qt::LeftButton, Qt::NoModifier, nokta);
    QCoreApplication::processEvents();

    // AÇILAN KUTU: tam barkodu taşıyan salt okunur QLineEdit'i olan,
    // görünür bir QDialog.
    QDialog *kutu = nullptr;
    for (QWidget *w : QApplication::topLevelWidgets()) {
        auto *d = qobject_cast<QDialog *>(w);
        if (!d || !d->isVisible()) continue;
        for (QLineEdit *le : d->findChildren<QLineEdit *>()) {
            if (le->text() == QString("8690000001")) { kutu = d; break; }
        }
        if (kutu) break;
    }
    QVERIFY2(kutu, "barkod tıklanınca kopyalama kutusu açılmadı");

    // KOPYALA DÜĞMESİ PANOYA TAM DEĞERİ ALIYOR.
    QClipboard *pano = QApplication::clipboard();
    pano->clear();
    QPushButton *kopyala = nullptr;
    for (QPushButton *b : kutu->findChildren<QPushButton *>()) {
        if (b->text().contains(QString::fromUtf8("Kopyala"))) kopyala = b;
    }
    QVERIFY2(kopyala, "kopyala düğmesi yok");
    kopyala->click();
    QCOMPARE(pano->text(), QString("8690000001"));

    kutu->close();
    delete sayfa;
    delete api;
}

// SOL KENARDA SATICILAR, ÜSTTE O SATICININ DOĞRULANMIŞ PAZARYERLERİ.
//
// KENAR SATICI, SEKME PAZARYERİ — tersi değil. Sabit olan şey
// satıcılar; değişen şey o satıcının hangi pazaryerlerinde hesabı
// olduğu. Pazaryeri kenarda sabit dururken, o pazaryerinde hesabı
// olmayan satıcı sekmede boş bir sekme olarak görünüyordu.
//
// Doğrulanmamış hesabın ilanı zaten çekilemiyor; sekmede görünseydi
// kullanıcı boş bir listeye bakıp "ilanlarım kayboldu" derdi.
void EkranTestleri::pazaryeriUrunleriKenariDogrulanmisKanallariGosteriyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    // KENAR: iki satıcı, ada göre sıralı.
    QCOMPARE(sayfa->saticiDugmeleri().size(), 2);
    QCOMPARE(sayfa->saticiDugmeleri()[0]->text(),
             QString::fromUtf8("Hamile Meyveleri"));
    QCOMPARE(sayfa->saticiDugmeleri()[1]->text(),
             QString::fromUtf8("Yazan Teknoloji"));
    QCOMPARE(sayfa->secimSatici(), QString("f2"));

    // SEKME: Hamile Meyveleri'nin yalnız Trendyol hesabı doğrulanmış;
    // Hepsiburada hesabı doğrulanmamış ve sekmesi hiç yok.
    QCOMPARE(sayfa->pazaryeriSekmeleri().size(), 1);
    QCOMPARE(sayfa->pazaryeriSekmeleri()[0]->text(), QString("Trendyol"));
    QCOMPARE(sayfa->secimPazaryeri(), QString("trendyol"));

    // BAŞLIK: <Satıcı> · <Pazaryeri>
    QVERIFY2(sayfa->baslikYazisi()->text().contains(
                 QString::fromUtf8("Hamile Meyveleri")) &&
             sayfa->baslikYazisi()->text().contains("Trendyol"),
             qPrintable("başlık: " + sayfa->baslikYazisi()->text()));

    // Öteki satıcının iki pazaryerinde de hesabı doğrulanmış.
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();
    QCOMPARE(sayfa->pazaryeriSekmeleri().size(), 2);
    QVERIFY2(sayfa->baslikYazisi()->text().contains(
                 QString::fromUtf8("Yazan Teknoloji")),
             qPrintable("başlık: " + sayfa->baslikYazisi()->text()));

    // SEÇİLİ PAZARYERİ KORUNUYOR: iki satıcının da Trendyol hesabı var.
    QCOMPARE(sayfa->secimPazaryeri(), QString("trendyol"));

    sayfa->pazaryeriSec("hepsiburada");
    QCoreApplication::processEvents();
    QCOMPARE(api->istekKanali, QString("hepsiburada"));

    delete sayfa;
    delete api;
}

// İSTEK: `seller_id` FİRMA, `target_partner_id` SEÇİLEN SATICI.
//
// Yaşanmış hata: ekran kenardan seçilen satıcıyı `seller_id` olarak
// gönderiyor, `target_partner_id`'yi boş bırakıyordu. Gelen kutusu
// satırlarının sahibi her zaman firma (ADR-0048 §4), mağaza kimliği
// ayrı bir alan. İkisi karıştırılınca firmanın kendi sekmesi bütün
// mağazaların ilanlarını bir arada gösteriyor, öteki satıcıların
// sekmesi bomboş görünüyordu — hiçbir satır onların defterinde değil.
void EkranTestleri::pazaryeriUrunleriIstegiFirmaVeMagazayiAyiriyor()
{
    auto *api = pazaryeriApisi();
    api->firma = "f1";                  // kurulumun sahibi
    auto *sayfa = pazaryeriSayfasi(api);

    QCOMPARE(sayfa->secimFirma(), QString("f1"));

    // Kenarda "Hamile Meyveleri" seçili (ada göre ilk sıra).
    QCOMPARE(sayfa->secimSatici(), QString("f2"));
    QCOMPARE(api->istekSatici, QString("f1"));        // seller_id
    QCOMPARE(api->istekHedefMagaza, QString("f2"));   // target_partner_id

    // Öteki satıcıya geçince SAHİP DEĞİŞMİYOR, hedef mağaza değişiyor.
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();
    QCOMPARE(api->istekSatici, QString("f1"));
    QCOMPARE(api->istekHedefMagaza, QString("f1"));

    delete sayfa;
    delete api;
}

// FİRMA KİMLİĞİ GELMEDİYSE İSTEK ATILMIYOR.
//
// `seller_id` boş giden sorgu sunucuda sahiplik hatası alıyor
// (ADR-0036) ve kullanıcı ekranda sebebini anlamadığı bir hata
// görüyor. Ekran onun yerine ne olduğunu yazıyor.
void EkranTestleri::pazaryeriUrunleriFirmasizIstekAtmiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = new UnlinkedListingsPage(api);
    sayfa->resize(1700, 900);
    sayfa->show();

    // FİRMA KİMLİĞİ BOŞ: sunucu `owner_partner_id` döndürmemiş.
    QHash<QString, QJsonArray> magazalar;
    magazalar["trendyol"] = QJsonArray{
        firmaKaydi("f1", QString::fromUtf8("Yazan Teknoloji"))};
    sayfa->kurulumuCiz(api->platformlar, magazalar, QString());
    QCoreApplication::processEvents();

    QCOMPARE(api->istekSayisi, 0);
    QVERIFY2(sayfa->bosYazisi()->isVisible(), "boş durum yazısı yok");
    QVERIFY2(sayfa->bosYazisi()->text().contains(
                 QString::fromUtf8("Firma kaydı")),
             qPrintable("yazı: " + sayfa->bosYazisi()->text()));

    delete sayfa;
    delete api;
}

// GEÇ KALMIŞ YANIT TABLOYU EZMİYOR.
//
// Yaşanmış hata: on bin ilanlı bir satıcıdan ilanı olmayan bir
// satıcıya geçildiğinde, ikinci istek önce dönüyor, birincinin kocaman
// yanıtı arkadan gelip tabloyu yeniden dolduruyordu. Kullanıcı başka
// bir satıcıya tıklamış oluyor ama ekranda önceki satıcının ürünlerini
// görüyordu — hem de üstteki başlık yeni satıcıyı yazarken.
//
// Yarış gerçek sunucuda büyük yanıtın yavaş gelmesinden doğuyor;
// testte yanıtlar elle, ters sırada salınıyor.
void EkranTestleri::pazaryeriUrunleriGecKalmisYanitiYutuyor()
{
    auto *api = pazaryeriApisi();
    api->firma = "f1";
    auto *sayfa = pazaryeriSayfasi(api);

    auto yanit = [](const QString &baslik) {
        QJsonObject y;
        y["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
        y["listings"] = QJsonArray{ilanKaydi("1", baslik, false)};
        y["page"] = ilanSayfaBilgisi(1);
        return y;
    };

    api->gecikmeli = true;

    // 1 · Büyük satıcı seçiliyor; yanıtı YOLDA kalıyor.
    api->ilanYaniti = yanit(QString::fromUtf8("Yazan Teknoloji ürünü"));
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();

    // 2 · Kullanıcı öteki satıcıya geçiyor.
    api->ilanYaniti = yanit(QString::fromUtf8("Hamile Meyveleri ürünü"));
    sayfa->saticiSec("f2");
    QCoreApplication::processEvents();

    QCOMPARE(api->bekleyenYanitlar.size(), 2);

    // 3 · Küçük yanıt önce, büyük yanıt SONRA geliyor.
    api->yanitiSal(1);
    QCoreApplication::processEvents();
    api->yanitiSal(0);
    QCoreApplication::processEvents();

    // EKRANDA SON TIKLANAN SATICININ ÜRÜNÜ DURUYOR.
    QTableWidget *t = sayfa->tablo();
    QCOMPARE(t->rowCount(), 1);
    QWidget *kap = t->cellWidget(0, 1);
    QVERIFY2(kap, "başlık hücresinde pencere yok");
    const QList<QLabel *> yazilar = kap->findChildren<QLabel *>();
    bool bulundu = false;
    for (QLabel *l : yazilar) {
        if (l->toolTip().contains(QString::fromUtf8("Hamile Meyveleri"))
            || l->text().contains(QString::fromUtf8("Hamile Meyveleri"))) {
            bulundu = true;
        }
    }
    QVERIFY2(bulundu, "geç kalmış yanıt tabloyu ezmiş");
    QVERIFY2(sayfa->baslikYazisi()->text().contains(
                 QString::fromUtf8("Hamile Meyveleri")),
             qPrintable("başlık: " + sayfa->baslikYazisi()->text()));

    delete sayfa;
    delete api;
}

// SEÇİLİ SATICIYA İKİNCİ KEZ TIKLAMAK SEÇİMİ KALDIRMIYOR.
//
// Yaşanmış hata: kenar düğmeleri yalnız `setCheckable(true)` idi.
// Zaten seçili olana tıklayınca Qt işareti kaldırıyor, `saticiSec` de
// "zaten seçili" diye erken dönüyordu — ekranda hiçbir satıcı seçili
// görünmüyor ama liste eski satıcıyı göstermeye devam ediyordu. Aynısı
// pazaryeri sekmelerinde de oluyordu.
void EkranTestleri::pazaryeriUrunleriSecimIkinciTiklamadaKalkmiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    // Kenarda bir satıcı seçili.
    QAbstractButton *secili = nullptr;
    for (QAbstractButton *b : sayfa->saticiDugmeleri()) {
        if (b->isChecked()) secili = b;
    }
    QVERIFY2(secili, "hiçbir satıcı seçili değil");

    // AYNI SATICIYA İKİNCİ KEZ TIKLAMA.
    secili->click();
    QCoreApplication::processEvents();
    QVERIFY2(secili->isChecked(),
             "seçili satıcıya tıklayınca işaret kalktı");

    // AYNI PAZARYERİ SEKMESİNE İKİNCİ KEZ TIKLAMA.
    QAbstractButton *sekme = nullptr;
    for (QAbstractButton *b : sayfa->pazaryeriSekmeleri()) {
        if (b->isChecked()) sekme = b;
    }
    QVERIFY2(sekme, "hiçbir pazaryeri seçili değil");
    sekme->click();
    QCoreApplication::processEvents();
    QVERIFY2(sekme->isChecked(),
             "seçili pazaryerine tıklayınca işaret kalktı");

    // SATICI SEÇİMİ PAZARYERİ DEĞİŞİNCE DE DURUYOR.
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();
    sayfa->pazaryeriSec("hepsiburada");
    QCoreApplication::processEvents();

    bool f1Secili = false;
    for (QAbstractButton *b : sayfa->saticiDugmeleri()) {
        if (b->isChecked() &&
            b->text() == QString::fromUtf8("Yazan Teknoloji")) {
            f1Secili = true;
        }
    }
    QVERIFY2(f1Secili, "pazaryeri seçilince satıcı seçimi kayboldu");

    delete sayfa;
    delete api;
}

// SEBEP SÜZGECİ ALT ROZETLERİN YANINDA VE YALNIZ SEBEPLİ KOVADA.
//
// Kullanıcı "Kilitliler"e tıklıyor ve nedeni onun hemen yanında
// buluyor. Ayrı bir satırda dururken hangi kovayı süzdüğü belli
// değildi; üstelik sebebi olmayan kovalarda da görünüyordu.
//
// EKRANDA KOVA ADI YAZILI DEĞİL (ADR-0054 §3): hangi kovanın sebebi
// olduğunu sunucu `has_reasons` ile söylüyor.
void EkranTestleri::pazaryeriUrunleriSebepSuzgeciSebepliKovadaCikiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    // Trendyol'un gerçek kırılımı: Pasif'in altında beş kova, yalnız
    // ikisi sebepli.
    QJsonObject kilitli = kovaOgesi(
        "kilitli", QString::fromUtf8("Kilitliler"), 8, "engel");
    kilitli["has_reasons"] = true;
    QJsonObject kapanan = kovaOgesi(
        "satisa_kapali", QString::fromUtf8("Satışa Kapananlar"), 635,
        "notr");
    kapanan["has_reasons"] = true;

    QJsonObject pasif = kovaOgesi(
        "pasif", QString::fromUtf8("Pasif Ürünler"), 7238, "notr",
        QJsonArray{
            kovaOgesi("tukendi", QString::fromUtf8("Tükenenler"), 361,
                      "uyari"),
            kovaOgesi("arsivde", QString::fromUtf8("Arşivdekiler"), 6812,
                      "notr"),
            kilitli, kapanan});

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "",
        QJsonArray{kovaOgesi("aktif", QString::fromUtf8("Aktif Ürünler"),
                             463, "aktif"),
                   pasif})};
    yanit["reasons"] = QJsonArray{
        sebepKaydi("", QString::fromUtf8("Marka ihlali"), 573),
        sebepKaydi("", QString::fromUtf8("Fiyat eşiği dışında"), 8)};
    yanit["listings"] = QJsonArray{};
    yanit["page"] = ilanSayfaBilgisi(0);
    sayfayiCiz(sayfa, yanit);

    QPushButton *sebep = sayfa->sebepKutusu();
    QVERIFY2(sebep, "sebep düğmesi yok");

    // HİÇBİR KOVA SEÇİLİ DEĞİLKEN GÖRÜNMÜYOR.
    QVERIFY2(!sebep->isVisible(),
             "kova seçilmeden sebep süzgeci görünüyor");

    // SEBEPSİZ ALT KOVA SEÇİLİ: yine görünmüyor.
    sayfa->filtreSec("durum", "pasif");
    QCoreApplication::processEvents();
    sayfa->filtreSec("durum", "arsivde");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, yanit);
    QVERIFY2(!sebep->isVisible(),
             "arşiv kovasında sebep süzgeci görünüyor");

    // SEBEPLİ KOVA SEÇİLİ: görünüyor.
    sayfa->filtreSec("durum", "kilitli");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, yanit);
    QVERIFY2(sebep->isVisible(),
             "kilitli kovasında sebep süzgeci görünmüyor");

    // YERİ: ALT ROZETLERLE AYNI ŞERİTTE, ayrı bir satırda değil.
    const QVector<QAbstractButton *> altlar = sayfa->altRozetler("durum");
    QVERIFY2(!altlar.isEmpty(), "alt rozet yok");
    QVERIFY2(sebep->parentWidget() == altlar.first()->parentWidget(),
             "sebep süzgeci alt rozetlerin şeridinde değil");

    delete sayfa;
    delete api;
}

// ALT KOVASI OLMAYAN PAZARYERİNDE SEBEP SÜZGECİ ÜST SIRADA.
//
// Yaşanmış hata: düğme yalnız alt rozet şeridine takılıyordu.
// Hepsiburada'nın kovaları düz liste, alt şerit hiç kurulmuyor; düğme
// hiçbir düzene girmedi, sayfanın (0, 0) noktasında kaldı ve
// pencerenin sol üst köşesinde, sekmelerin üstünde göründü.
void EkranTestleri::pazaryeriUrunleriSebepSuzgeciDuzListedeYerinde()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject kilitli = kovaOgesi(
        "kilitli", QString::fromUtf8("Kilitli"), 1, "engel");
    kilitli["has_reasons"] = true;

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{
        kovaGrubu("durum", "", "", QJsonArray{
            kovaOgesi("aktif", QString::fromUtf8("Satışta"), 9, "aktif"),
            kovaOgesi("tukendi", QString::fromUtf8("Tükendi"), 0, "uyari"),
            kilitli}),
        kovaGrubu("api_statu", QString::fromUtf8("API STATÜSÜ"),
                  QString::fromUtf8("Yalnız API'de görünen eksen."),
                  QJsonArray{kovaOgesi("WAITING",
                                       QString::fromUtf8("İncelenecek"),
                                       0, "notr")})};
    yanit["reasons"] = QJsonArray{
        sebepKaydi("", QString::fromUtf8("Fiyat eşiği dışında"), 1)};
    yanit["listings"] = QJsonArray{};
    yanit["page"] = ilanSayfaBilgisi(0);
    sayfayiCiz(sayfa, yanit);

    QPushButton *sebep = sayfa->sebepKutusu();
    QVERIFY2(sebep, "sebep düğmesi yok");

    // KOVA SEÇİLMEDEN GÖRÜNMÜYOR — ekran görüntüsündeki hata buydu.
    QVERIFY2(!sebep->isVisible(),
             "kova seçilmeden sebep süzgeci görünüyor");

    // SEBEPLİ KOVA SEÇİLİ: görünüyor ve ÜST ROZETLERLE AYNI ŞERİTTE.
    sayfa->filtreSec("durum", "kilitli");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, yanit);
    QVERIFY2(sebep->isVisible(),
             "kilitli kovasında sebep süzgeci görünmüyor");

    const QVector<QAbstractButton *> ustler = sayfa->rozetler("durum");
    QVERIFY2(!ustler.isEmpty(), "üst rozet yok");
    QVERIFY2(sebep->parentWidget() == ustler.first()->parentWidget(),
             "sebep süzgeci üst rozetlerin şeridinde değil");

    // SAYFANIN SOL ÜST KÖŞESİNDE DEĞİL.
    const QPoint konum = sebep->mapTo(sayfa, QPoint(0, 0));
    QVERIFY2(konum.y() > 40,
             qPrintable(QString("sebep düğmesi sayfanın tepesinde: %1, %2")
                            .arg(konum.x()).arg(konum.y())));

    delete sayfa;
    delete api;
}

// CANLI TAZELEME: MAĞAZA AÇILINCA ARKA PLANDA ÇEKME TETİKLENİYOR.
//
// Hibrit akış: sayfa DB'deki son veriyle anında açılıyor, aynı anda
// o mağazanın ilanları pazaryerinden canlı çekilmeye başlıyor ve
// "güncelleniyor…" göstergesi beliriyor. Son çekim tazeyse (skipped)
// gösterge hiç çıkmıyor.
void EkranTestleri::pazaryeriUrunleriCanliTazeleTetikleniyor()
{
    auto *api = pazaryeriApisi();
    api->refreshYanit = QStringLiteral("started");
    auto *sayfa = pazaryeriSayfasi(api);

    // Sayfa kurulurken (ilk mağaza açılınca) canlı çekme tetiklendi.
    QVERIFY2(api->refreshSayisi > 0, "canlı tazeleme hiç çağrılmadı");

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{};
    yanit["page"] = ilanSayfaBilgisi(0);
    sayfayiCiz(sayfa, yanit);

    // BAŞKA PAZARYERİ YOK (Hamile'de yalnız Trendyol); satıcı
    // değiştirince canlı çekme yeniden tetikleniyor.
    const int onceki = api->refreshSayisi;
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();
    QVERIFY2(api->refreshSayisi > onceki,
             "satıcı değişince canlı tazeleme tetiklenmedi");

    delete sayfa;
    delete api;
}

// MENŞE SEGMENTLERİ: SAYILAR SUNUCUDAN, SEÇİM origin GÖNDERİYOR.
//
// Toplam İlanlar / Firma Ürünleri / Dropshipping. Üç sayı sunucunun
// `origin_counts` alanından geliyor; bir segment seçilince istek o
// menşeyle (origin=firma/dropshipping) gidiyor ve liste daralıyor.
void EkranTestleri::pazaryeriUrunleriMenseSegmentleri()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), false)};
    yanit["page"] = ilanSayfaBilgisi(7709);
    QJsonObject oc; oc["all"]=7709; oc["firma"]=196; oc["dropshipping"]=7513;
    yanit["origin_counts"] = oc;
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);

    // menseSegmentleri() MANTIKSAL SIRA: [Toplam, Firma, Dropshipping].
    // Şeritteki GÖRSEL sıra Firma · Dropshipping · Toplam; bu vektör sayı
    // doğrulaması için mantıksal sırada duruyor.
    const QVector<QAbstractButton *> seg = sayfa->menseSegmentleri();
    QCOMPARE(seg.size(), 3);
    QVERIFY2(seg[0]->text().contains("7709"),
             qPrintable("toplam: " + seg[0]->text()));
    QVERIFY2(seg[1]->text().contains("196"),
             qPrintable("firma: " + seg[1]->text()));
    QVERIFY2(seg[2]->text().contains("7513"),
             qPrintable("dropshipping: " + seg[2]->text()));

    // VARSAYILAN FİRMA: sayfa açılışında istek origin=firma gidiyor ve
    // Firma segmenti seçili başlıyor.
    QCOMPARE(api->istekMense, QString("firma"));
    QVERIFY2(seg[1]->isChecked(), "açılışta Firma seçili değil");

    // TOPLAM SEÇİLİNCE origin boş GİDİYOR.
    seg[0]->click();
    QCoreApplication::processEvents();
    QCOMPARE(api->istekMense, QString());

    // DROPSHIPPING SEÇİLİNCE origin=dropshipping GİDİYOR.
    seg[2]->click();
    QCoreApplication::processEvents();
    QCOMPARE(api->istekMense, QString("dropshipping"));

    // SATICI DEĞİŞİNCE MENŞE FİRMAYA DÖNÜYOR.
    sayfa->saticiSec("f1");
    QCoreApplication::processEvents();
    QCOMPARE(api->istekMense, QString("firma"));
    QVERIFY2(seg[1]->isChecked(), "satıcı değişince Firma seçili değil");

    delete sayfa;
    delete api;
}

// KOVALAR SUNUCUDAN GELİYOR: ad, sayı ve renk veriden.
//
// EKRANDA "Satışta" GİBİ BİR KOVA ADI YAZILI OLSAYDI bu test yine
// geçerdi ama beşinci pazaryerinde kovalar yanlış çizilirdi. Renk de
// `tone` alanından: ekran "satışta ise yeşil" demiyor.
void EkranTestleri::pazaryeriUrunleriKovalariSunucudanCiziyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    yanit["page"] = ilanSayfaBilgisi(107);
    yanit["variant_count"] = 2;
    sayfayiCiz(sayfa, yanit);

    QVector<QAbstractButton *> rozetler = sayfa->rozetler("durum");
    QCOMPARE(rozetler.size(), 4);

    // AD VE SAYI ROZETİN ÜSTÜNDE.
    QVERIFY2(rozetler[0]->text().contains(QString::fromUtf8("Satışta")) &&
             rozetler[0]->text().contains("56"),
             qPrintable("rozet: " + rozetler[0]->text()));
    QVERIFY2(rozetler[3]->text().contains(QString::fromUtf8("Kilitli")) &&
             rozetler[3]->text().contains("1"),
             qPrintable("rozet: " + rozetler[3]->text()));

    // RENK SUNUCUNUN `tone` ALANINDAN.
    QCOMPARE(rozetler[0]->objectName(), QString("rozetAktif"));
    QCOMPARE(rozetler[1]->objectName(), QString("rozetUyari"));
    QCOMPARE(rozetler[2]->objectName(), QString("rozetNotr"));
    QCOMPARE(rozetler[3]->objectName(), QString("rozetEngel"));

    // ETİKETSİZ GRUPTA ÇERÇEVE DE ⓘ DE YOK.
    QWidget *kutu = sayfa->grupKutusu("durum");
    QVERIFY2(kutu, "grup kabı kurulmadı");
    QVERIFY2(kutu->objectName() != QLatin1String("grupKutu"),
             "etiketsiz grup çerçeveye alınmış");
    QVERIFY2(sayfa->grupBilgiDugmesi("durum") == nullptr,
             "etiketsiz grupta bilgi düğmesi var");

    // SAYAÇLAR ÜST SIRADA.
    QVERIFY2(sayfa->toplamYazisi()->text().contains("107"),
             qPrintable("toplam: " + sayfa->toplamYazisi()->text()));
    QVERIFY2(sayfa->varyantYazisi()->isVisible() &&
             sayfa->varyantYazisi()->text().contains("2"),
             "varyant sayacı yazılmadı");

    // VARYANT SAYISI GELMEZSE SAYAÇ HİÇ YAZILMIYOR.
    yanit.remove("variant_count");
    sayfayiCiz(sayfa, yanit);
    QVERIFY2(!sayfa->varyantYazisi()->isVisible(),
             "varyant sayısı yokken sayaç görünüyor");

    delete sayfa;
    delete api;
}

// ETİKETLİ GRUP KENDİ ÇERÇEVESİNDE, BAŞLIĞININ YANINDA ⓘ.
//
// Hepsiburada'nın "API STATÜSÜ" kutusu böyle: onay süreci o
// pazaryerinin panelinde yok, yalnız API'den dönüyor ve kullanıcının
// bunu bilmesi gerekiyor.
void EkranTestleri::pazaryeriUrunleriEtiketliGrupKutuVeBilgiDugmesiyleCiziliyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    const QString aciklama = QString::fromUtf8(
        "Hepsiburada'ya gönderilen ürünlerin onay süreci Hepsiburada "
        "panelinde yer almıyor; yalnız API'den dönüyor.");

    QJsonArray apiKovalari{
        kovaOgesi("CREATED", QString::fromUtf8("Yaratıldı"), 3, "notr"),
        kovaOgesi("SALEABLE", QString::fromUtf8("Satışa Hazır"), 51,
                  "aktif")};

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{
        kovaGrubu("durum", "", "", dortKova()),
        kovaGrubu("api_statu", QString::fromUtf8("API STATÜSÜ"), aciklama,
                  apiKovalari)};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    yanit["page"] = ilanSayfaBilgisi(54);
    sayfayiCiz(sayfa, yanit);

    QWidget *kutu = sayfa->grupKutusu("api_statu");
    QVERIFY2(kutu, "etiketli grup kabı kurulmadı");
    QCOMPARE(kutu->objectName(), QString("grupKutu"));

    QPushButton *bilgi = sayfa->grupBilgiDugmesi("api_statu");
    QVERIFY2(bilgi, "etiketli grupta bilgi düğmesi yok");
    QVERIFY2(bilgi->toolTip().contains(QString::fromUtf8("onay süreci")),
             qPrintable("ipucu: " + bilgi->toolTip()));

    // ⓘ ÇİZİLİYOR, YAZI TİPİNDEN GELMİYOR.
    QVERIFY2(!bilgi->icon().isNull(), "bilgi simgesi çizilmemiş");
    QVERIFY2(bilgi->text().isEmpty(), "bilgi düğmesine yazı konmuş");

    // Başlık kutunun içinde.
    QLabel *bas = kutu->findChild<QLabel *>("grupBaslik");
    QVERIFY2(bas, "grup başlığı yok");
    QCOMPARE(bas->text(), QString::fromUtf8("API STATÜSÜ"));

    // İKİ GRUBUN ROZETLERİ AYRI SAYILIYOR.
    QCOMPARE(sayfa->rozetler("durum").size(), 4);
    QCOMPARE(sayfa->rozetler("api_statu").size(), 2);

    delete sayfa;
    delete api;
}

// ALT KOVALAR ÜST KOVA SEÇİLMEDEN GÖRÜNMÜYOR.
//
// Trendyol'un "Onay Sürecindeki Ürünler" kovası altında iki kırılım
// var. Sekiz kovanın bütün kırılımları birden açılsaydı şerit ekranı
// yerdi.
void EkranTestleri::pazaryeriUrunleriAltKovalariUstSecilinceAciyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonArray cocuklar{
        kovaOgesi("onay_bekliyor", QString::fromUtf8("Onay Bekleyenler"), 5,
                  "uyari"),
        kovaOgesi("revize_gerekli",
                  QString::fromUtf8("Revize Yapılması Gerekenler"), 2,
                  "engel")};

    QJsonArray ogeler{
        kovaOgesi("aktif", QString::fromUtf8("Aktif Ürünler"), 10, "aktif"),
        kovaOgesi("onay", QString::fromUtf8("Onay Sürecindeki Ürünler"), 7,
                  "uyari", cocuklar)};

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", ogeler)};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    yanit["page"] = ilanSayfaBilgisi(17);
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);

    QCOMPARE(sayfa->rozetler("durum").size(), 2);
    QVERIFY2(sayfa->altRozetler("durum").isEmpty(),
             "alt kovalar üst kova seçilmeden görünüyor");

    // ÜST KOVA SEÇİLİNCE İKİ ALT KOVA AÇILIYOR.
    sayfa->filtreSec("durum", "onay");
    QCoreApplication::processEvents();
    sayfa->layout()->activate();
    QCOMPARE(sayfa->altRozetler("durum").size(), 2);
    QVERIFY2(sayfa->altRozetler("durum")[0]->text().contains(
                 QString::fromUtf8("Onay Bekleyenler")),
             qPrintable("alt kova: " +
                        sayfa->altRozetler("durum")[0]->text()));

    // ALT KOVA SEÇİLİNCE İSTEĞE O GİDİYOR, ÜST KOVA AÇIK KALIYOR.
    sayfa->filtreSec("durum", "revize_gerekli");
    QCoreApplication::processEvents();
    QCOMPARE(sayfa->secim("durum"), QString("revize_gerekli"));
    QCOMPARE(sayfa->altRozetler("durum").size(), 2);
    QCOMPARE(api->istekSuzgecleri.size(), 1);
    QCOMPARE(api->istekSuzgecleri[0].second, QString("revize_gerekli"));

    // ÇOCUĞU OLMAYAN KOVA SEÇİLİNCE ALT ŞERİT KAPANIYOR.
    sayfa->filtreSec("durum", "aktif");
    QCoreApplication::processEvents();
    sayfa->layout()->activate();
    QVERIFY2(sayfa->altRozetler("durum").isEmpty(),
             "başka kova seçiliyken alt kovalar açık kaldı");

    delete sayfa;
    delete api;
}

// SÜZGEÇ İSTEĞE GRUBUN KENDİ ANAHTARIYLA GİDİYOR; GRUPLAR ARASI VE.
//
// İstek dizesinde "status_group" gibi bir alan adı yok: anahtar da
// sunucunun verdiği `filters[].key` (ADR-0054 §3).
void EkranTestleri::pazaryeriUrunleriSuzgeciGrupAnahtariylaGonderiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{
        kovaGrubu("durum", "", "", dortKova()),
        kovaGrubu("api_statu", QString::fromUtf8("API STATÜSÜ"), "",
                  QJsonArray{kovaOgesi("SALEABLE",
                                       QString::fromUtf8("Satışa Hazır"),
                                       51, "aktif")})};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    yanit["page"] = ilanSayfaBilgisi(54);
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);

    sayfa->filtreSec("durum", "tukendi");
    sayfa->filtreSec("api_statu", "SALEABLE");
    QCoreApplication::processEvents();

    QCOMPARE(api->istekSuzgecleri.size(), 2);
    QCOMPARE(api->istekSuzgecleri[0].first, QString("durum"));
    QCOMPARE(api->istekSuzgecleri[0].second, QString("tukendi"));
    QCOMPARE(api->istekSuzgecleri[1].first, QString("api_statu"));
    QCOMPARE(api->istekSuzgecleri[1].second, QString("SALEABLE"));

    // AYNI ROZETE İKİNCİ KEZ BASMAK O GRUBUN SÜZGECİNİ KALDIRIYOR.
    sayfa->filtreSec("durum", "tukendi");
    QCoreApplication::processEvents();
    QCOMPARE(api->istekSuzgecleri.size(), 1);
    QCOMPARE(api->istekSuzgecleri[0].first, QString("api_statu"));

    delete sayfa;
    delete api;
}

// SEBEP KUTUSU YALNIZ SEBEPLİ KOVA SEÇİLİ VE SUNUCU SEBEP
// BİLDİRDİĞİNDE GÖRÜNÜYOR.
//
// Kilitli ve satışa kapalı kovalarında pazaryeri bir neden döndürüyor,
// ötekilerde döndürmüyor. Ekranda "kilitli kovası seçiliyse" diye bir
// koşul yok — kova kodları pazaryerine göre değişiyor (ADR-0054 §3) —
// hangi kovanın sebebi olduğunu sunucu `has_reasons` ile söylüyor.
void EkranTestleri::pazaryeriUrunleriSebepKutusuYalnizSebepGelinceGorunuyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject temel;
    temel["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    temel["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    temel["page"] = ilanSayfaBilgisi(56);

    // SATIŞTA KOVASI: sebep yok, kutu gizli ve ekran çökmüyor.
    sayfayiCiz(sayfa, temel);
    QVERIFY2(!sayfa->sebepKutusu()->isVisible(),
             "sebep gelmeden süzgeç kutusu görünüyor");
    QVERIFY2(sayfa->sebepSecenekleri().isEmpty(),
             "sebep gelmeden onay kutusu kurulmuş");

    // BOŞ DİZİ DE ÇÖKERTMİYOR.
    QJsonObject bosSebep = temel;
    bosSebep["reasons"] = QJsonArray();
    sayfayiCiz(sayfa, bosSebep);
    QVERIFY2(!sayfa->sebepKutusu()->isVisible(),
             "boş sebep listesinde kutu görünüyor");
    QCOMPARE(sayfa->tablo()->rowCount(), 1);

    QJsonObject sebepli = temel;
    sebepli["reasons"] = QJsonArray{
        sebepKaydi("PriceIsLessThanThreshold",
                   QString::fromUtf8("Fiyat alt eşiğin altında"), 12),
        sebepKaydi("", QString::fromUtf8(
                           "Marka ihlali nedeniyle ürün satışa kapatıldı"),
                   3)};

    // SEBEP GELDİ AMA KOVA SEÇİLMEDİ: kutu yine gizli. Kullanıcı
    // nedeni yalnız onun anlamlı olduğu kovada görüyor.
    sayfayiCiz(sayfa, sebepli);
    QVERIFY2(!sayfa->sebepKutusu()->isVisible(),
             "kova seçilmeden süzgeç kutusu görünüyor");

    // KİLİTLİ KOVASI SEÇİLDİ: sunucu sebep bildiriyor, kutu açılıyor.
    sayfa->filtreSec("durum", "kilitli");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, sebepli);
    QVERIFY2(sayfa->sebepKutusu()->isVisible(),
             "sebep geldiği hâlde süzgeç kutusu gizli");
    QCOMPARE(sayfa->sebepSecenekleri().size(), 2);
    QCOMPARE(sayfa->sebepKutusu()->text(),
             QString::fromUtf8("Satışa Durdurulma Nedeni"));

    // SEBEP ÇEKİLİNCE KUTU YİNE KAPANIYOR.
    sayfayiCiz(sayfa, temel);
    QVERIFY2(!sayfa->sebepKutusu()->isVisible(),
             "sebep kalktığı hâlde kutu açık kaldı");

    delete sayfa;
    delete api;
}

// İKİ SEBEP İŞARETLENİNCE İKİSİ DE İSTEĞE GİRİYOR.
//
// Kodu olan sebep KODUYLA gidiyor: kod kararlı, metin pazaryerinin
// elinde ve haber verilmeden değişiyor (ADR-0054 §4). Kodu olmayan
// sebep metniyle gidiyor.
void EkranTestleri::pazaryeriUrunleriIkiSebepBirlikteIstegeGiriyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    const QString kodsuz = QString::fromUtf8(
        "Marka ihlali nedeniyle ürün satışa kapatıldı");

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    yanit["page"] = ilanSayfaBilgisi(15);
    yanit["reasons"] = QJsonArray{
        sebepKaydi("PriceIsLessThanThreshold",
                   QString::fromUtf8("Fiyat alt eşiğin altında"), 12),
        sebepKaydi("", kodsuz, 3)};
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);
    // SEBEP SÜZGECİ YALNIZ SEBEPLİ KOVADA: kilitli seçiliyor.
    sayfa->filtreSec("durum", "kilitli");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, yanit);

    QVector<QCheckBox *> kutular = sayfa->sebepSecenekleri();
    QCOMPARE(kutular.size(), 2);

    // KENDİ ÇİZDİĞİ ONAY KUTUSU: Qt'nin düz varsayılan kutusu değil.
    //
    // ADINDAN TANINIYOR: TikKutusu'nda Q_OBJECT yok (başlık içi bir sınıf
    // ve moc dosyası gerektirirdi), o yüzden qobject_cast yerine
    // yapıcısının koyduğu ada bakılıyor.
    QCOMPARE(kutular[0]->objectName(), QString("tikKutusu"));

    // KODLU SEBEBİN KODU İPUCUNDA, METNİ LİSTEDE.
    QVERIFY2(kutular[0]->toolTip().contains("PriceIsLessThanThreshold"),
             qPrintable("ipucu: " + kutular[0]->toolTip()));
    QVERIFY2(kutular[0]->toolTip().contains(
                 QString::fromUtf8("Fiyat alt eşiğin altında")),
             qPrintable("ipucu: " + kutular[0]->toolTip()));
    QVERIFY2(!kutular[1]->toolTip().contains(
                 QString::fromUtf8("Pazaryerinin kodu")),
             "kodsuz sebepte kod satırı yazılmış");

    // SEBEP SAYISI LİSTEDE.
    QVERIFY2(sayfa->sebepKutusu()->menu()->findChild<QLabel *>("sebepSayisi"),
             "sebep sayısı yazılmamış");

    // İKİSİ BİRDEN İŞARETLENİYOR.
    kutular[0]->setChecked(true);
    kutular[1]->setChecked(true);
    QCoreApplication::processEvents();

    QCOMPARE(api->istekSebepleri.size(), 2);
    QVERIFY2(api->istekSebepleri.contains("PriceIsLessThanThreshold"),
             qPrintable("istek: " + api->istekSebepleri.join(" | ")));
    QVERIFY2(api->istekSebepleri.contains(kodsuz),
             qPrintable("istek: " + api->istekSebepleri.join(" | ")));

    // DÜĞMEDE KAÇ SEBEP SEÇİLİ OLDUĞU YAZIYOR.
    QVERIFY2(sayfa->sebepKutusu()->text().contains("2"),
             qPrintable("düğme: " + sayfa->sebepKutusu()->text()));

    // HEPSİNİ TEMİZLE SEÇİMİ KALDIRIYOR.
    QAction *temizle = nullptr;
    const QList<QAction *> eylemler = sayfa->sebepKutusu()->menu()->actions();
    for (QAction *a : eylemler) {
        if (a->text().contains(QString::fromUtf8("Hepsini temizle"))) {
            temizle = a;
        }
    }
    QVERIFY2(temizle, "hepsini temizle eylemi yok");
    temizle->trigger();
    QCoreApplication::processEvents();
    QVERIFY2(sayfa->secilenSebepler().isEmpty(), "seçim temizlenmedi");

    delete sayfa;
    delete api;
}

// BAĞLI VE BAĞSIZ SATIR AYRI ÇİZİLİYOR.
//
// Bağsız satırda ANA ÜRÜN boş, bağlanmamışlık DURUM sütununda sarı
// rozet ve İŞLEMLER'de tek düğme [Bağla]. Bağlı satırda ürünün adı,
// yeşil rozet ve [Bağlantıyı Kaldır].
void EkranTestleri::pazaryeriUrunleriBagliVeBagsizSatiriAyriCiziyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Bağsız ilan"), false),
        ilanKaydi("2", QString::fromUtf8("Bağlı ilan"), true)};
    yanit["page"] = ilanSayfaBilgisi(2);
    sayfayiCiz(sayfa, yanit);

    QTableWidget *t = sayfa->tablo();
    QCOMPARE(t->rowCount(), 2);

    // ── Bağsız satır ──
    QWidget *anaKap = t->cellWidget(0, 6);
    QVERIFY2(anaKap, "ana ürün hücresi çizilmedi");
    QLabel *soluk = anaKap->findChild<QLabel *>("solukYazi");
    QVERIFY2(soluk, "bağsız satırda ana ürün sütunu boş çizgi değil");
    QCOMPARE(soluk->text(), QString::fromUtf8("—"));

    QWidget *durKap = t->cellWidget(0, 7);
    QLabel *bagsiz = durKap->findChild<QLabel *>("bagsizRozet");
    QVERIFY2(bagsiz, "bağlanmamış rozeti yok");
    QCOMPARE(bagsiz->text(), QString::fromUtf8("Ana Ürüne Bağlanmadı"));

    QWidget *islemKap = t->cellWidget(0, 8);
    const QList<QPushButton *> dugmeler =
        islemKap->findChildren<QPushButton *>();
    QCOMPARE(dugmeler.size(), 1);
    QCOMPARE(dugmeler[0]->text(), QString::fromUtf8("Bağla"));

    // ── Bağlı satır ──
    QLabel *ad = t->cellWidget(1, 6)->findChild<QLabel *>("anaUrunAdi");
    QVERIFY2(ad, "bağlı satırda ürün adı yok");
    QVERIFY2(ad->toolTip().contains(QString::fromUtf8("Ana ürün 2")),
             qPrintable("ipucu: " + ad->toolTip()));

    QLabel *bagli = t->cellWidget(1, 7)->findChild<QLabel *>("bagliRozet");
    QVERIFY2(bagli, "bağlandı rozeti yok");
    QCOMPARE(bagli->text(), QString::fromUtf8("Ana Ürüne Bağlandı"));

    const QList<QPushButton *> bagliDugmeler =
        t->cellWidget(1, 8)->findChildren<QPushButton *>();
    QCOMPARE(bagliDugmeler.size(), 1);
    QCOMPARE(bagliDugmeler[0]->text(),
             QString::fromUtf8("Bağlantıyı Kaldır"));

    delete sayfa;
    delete api;
}

// KAPALI PAZARYERİ İŞLEMİ PASİF VE SEBEBİ İPUCUNDA.
//
// Gizlenirse kullanıcı o işin var olduğunu hiç bilmiyor ve neden
// yapamadığını soramıyor. Hangi işin açık olduğunu sunucu söylüyor;
// ekranda pazaryeri adına bakan koşul yok (ADR-0054 §3).
void EkranTestleri::pazaryeriUrunleriKapaliIslemPasifVeSebebiIpucunda()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    const QString sebep = QString::fromUtf8(
        "Onaylı üründe başlık ve marka değiştirilemiyor.");

    QJsonObject engel;
    engel["action"] = "icerik";
    engel["reason"] = sebep;

    QJsonObject ilan = ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true);
    ilan["allowed_actions"] = QJsonArray{"stok", "fiyat"};
    ilan["blocked_actions"] = QJsonArray{engel};

    QJsonObject yanit;
    yanit["listings"] = QJsonArray{ilan};
    yanit["page"] = ilanSayfaBilgisi(1);
    sayfayiCiz(sayfa, yanit);

    QWidget *pzKap = sayfa->tablo()->cellWidget(0, 9);
    QVERIFY2(pzKap, "pazaryeri işlemleri hücresi çizilmedi");
    QPushButton *btn = pzKap->findChildren<QPushButton *>().value(0);
    QVERIFY2(btn, "işlemler düğmesi yok");
    QVERIFY2(btn->menu(), "işlemler menüsü kurulmamış");

    const QList<QAction *> eylemler = btn->menu()->actions();

    // Menüde pazaryeri işleri (Stok, Fiyat, İçerik) + ayraç + iki menşe
    // seçeneği var. Eylemleri metinlerine göre bulup sınıyoruz; sayıya
    // sabitlenmek menşe seçenekleri eklenince kırılgan olurdu.
    auto eylemBul = [&](const QString &metin) -> QAction * {
        for (QAction *a : eylemler) {
            if (a->text() == metin) return a;
        }
        return nullptr;
    };

    QAction *kapali = eylemBul(QString::fromUtf8("İçerik"));
    QVERIFY2(kapali, "kapalı iş menüde yok");
    QVERIFY2(!kapali->isEnabled(), "kapalı iş pasif değil");
    QVERIFY2(kapali->toolTip() == sebep,
             qPrintable("ipucu: " + kapali->toolTip()));

    // AÇIK İŞ ETKİN.
    QAction *stok = eylemBul(QString::fromUtf8("Stok"));
    QVERIFY2(stok && stok->isEnabled(), "açık iş (Stok) pasif çizilmiş");

    // MENŞE SEÇENEKLERİ HER ZAMAN VAR.
    QVERIFY2(eylemBul(QString::fromUtf8("Firma Ürünü Olarak Tanımla")),
             "Firma menşe seçeneği yok");
    QVERIFY2(eylemBul(QString::fromUtf8("Dropshipping Ürünü Olarak Tanımla")),
             "Dropshipping menşe seçeneği yok");

    // HİÇ PAZARYERİ İŞİ YOKSA BİLE DÜĞME ETKİN: menşe seçenekleri hep
    // duruyor ve satır yine çiziliyor.
    QJsonObject issiz;
    issiz["listings"] = QJsonArray{
        ilanKaydi("2", QString::fromUtf8("İşsiz ilan"), true)};
    issiz["page"] = ilanSayfaBilgisi(1);
    sayfayiCiz(sayfa, issiz);
    QCOMPARE(sayfa->tablo()->rowCount(), 1);
    QPushButton *bos = sayfa->tablo()->cellWidget(0, 9)
                           ->findChildren<QPushButton *>().value(0);
    QVERIFY2(bos && bos->isEnabled(),
             "menşe seçenekleri varken düğme pasif");
    QCOMPARE(bos->menu()->actions().size(), 2);

    delete sayfa;
    delete api;
}

// UYDURMA PAZARYERİ VE UYDURMA KOVALAR DA ÇİZİLİYOR.
//
// EKRANDA PAZARYERİ ADINA BAKAN KOŞUL OLMADIĞININ KANITI (ADR-0054 §3):
// ne platform listesinde olan ne de kodda geçen bir kanal veriliyor;
// ekran yine kenara koyuyor, isteği o kanalla atıyor ve uydurma
// kovalarını çiziyor.
void EkranTestleri::pazaryeriUrunleriUydurmaKanaliDaCiziyor()
{
    auto *api = new SahteApi;
    // PLATFORM LİSTESİ BOŞ: kanalın etiketi bile gelmiyor.
    api->platformlar = QJsonArray{};
    api->firmalar = QJsonArray{
        firmaKaydi("f1", QString::fromUtf8("Yazan Teknoloji"))};
    api->baglantilar["f1"] = QJsonArray{baglantiKaydi("marketx", "ok")};

    auto *sayfa = pazaryeriSayfasi(api);

    QCOMPARE(sayfa->saticiDugmeleri().size(), 1);
    QCOMPARE(sayfa->pazaryeriSekmeleri().size(), 1);
    QCOMPARE(sayfa->secimPazaryeri(), QString("marketx"));
    QCOMPARE(api->istekKanali, QString("marketx"));
    // ETİKETİ OLMAYAN KANAL KENDİ KODUYLA YAZILIYOR.
    QCOMPARE(sayfa->pazaryeriSekmeleri()[0]->text(), QString("marketx"));

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{
        kovaGrubu("ozel_durum", "", "",
                  QJsonArray{kovaOgesi("xyz",
                                       QString::fromUtf8("Uydurma Kova"), 3,
                                       "mor")})};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Uydurma ürün"), false)};
    yanit["page"] = ilanSayfaBilgisi(3);
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);

    // SATIR YİNE ÇİZİLİYOR.
    QCOMPARE(sayfa->tablo()->rowCount(), 1);

    // KOVA YİNE ÇALIŞIYOR.
    QCOMPARE(sayfa->rozetler("ozel_durum").size(), 1);
    // TANINMAYAN TON NÖTRE DÜŞÜYOR: bilinmeyen değer hata değil.
    QCOMPARE(sayfa->rozetler("ozel_durum")[0]->objectName(),
             QString("rozetNotr"));

    sayfa->filtreSec("ozel_durum", "xyz");
    QCoreApplication::processEvents();
    QCOMPARE(api->istekSuzgecleri.size(), 1);
    QCOMPARE(api->istekSuzgecleri[0].first, QString("ozel_durum"));
    QCOMPARE(api->istekSuzgecleri[0].second, QString("xyz"));

    delete sayfa;
    delete api;
}

// HATA ÖZETLENİYOR; KOVALAR VE SEÇİM YERİNDE KALIYOR.
//
// Pazaryeri hatayı gövdesiyle döndürüyor ve metnin içinde ham JSON
// geliyor. Kullanıcıya cümle gösteriliyor, tamamı ipucunda duruyor ve
// metin ÇEVRİLMİYOR (ADR-0054 §4). Hata liste alanında: süzgeç ve
// satıcı seçimi çalışmaya devam ediyor.
void EkranTestleri::pazaryeriUrunleriHatayiOzetliyorVeKovalariBirakiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    const QString ham = QString::fromUtf8(
        "pazarama ilanları çekilemedi: pazarama api 400: "
        "{\"data\":null,\"success\":false,"
        "\"messageCode\":\"invalid_token\","
        "\"message\":\"Token bulunamadı veya geçersiz\","
        "\"userMessage\":\"Oturum bilgileriniz alınamadı. Lütfen tekrar "
        "giriş yapın.\",\"fromCache\":false}");

    QJsonObject yanit;
    yanit["error"] = ham;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["page"] = ilanSayfaBilgisi(0);
    sayfayiCiz(sayfa, yanit);

    QVERIFY2(sayfa->hataYazisi()->isVisible(), "hata yazısı görünmüyor");
    QVERIFY2(sayfa->hataYazisi()->text().contains(
                 QString::fromUtf8("Oturum bilgileriniz alınamadı")),
             qPrintable("hata: " + sayfa->hataYazisi()->text()));

    // HAM JSON EKRANA ÇIKMIYOR.
    QVERIFY2(!sayfa->hataYazisi()->text().contains("messageCode"),
             qPrintable("ham JSON ekranda: " + sayfa->hataYazisi()->text()));
    // TAMAMI İPUCUNDA.
    QVERIFY2(sayfa->hataYazisi()->toolTip().contains("messageCode"),
             "hatanın tamamı ipucunda değil");

    // KOVALAR VE KENAR YERİNDE.
    QCOMPARE(sayfa->rozetler("durum").size(), 4);
    QCOMPARE(sayfa->saticiDugmeleri().size(), 2);
    QVERIFY2(!sayfa->tablo()->isVisible(), "hata varken tablo görünüyor");
    QVERIFY2(!sayfa->bosYazisi()->isVisible(),
             "hata ile boş durum birlikte görünüyor");

    // HATA GEÇİNCE LİSTE GERİ GELİYOR.
    QJsonObject iyi;
    iyi["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    iyi["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Mama tabağı"), true)};
    iyi["page"] = ilanSayfaBilgisi(1);
    sayfayiCiz(sayfa, iyi);
    QVERIFY2(!sayfa->hataYazisi()->isVisible(), "hata yazısı kalmadı");
    QVERIFY2(sayfa->tablo()->isVisible(), "liste geri gelmedi");

    delete sayfa;
    delete api;
}

// SATIR HÜCRELERİ KENDİ PENCERESİNİN İÇİNDE BİTİYOR.
//
// Yaşanmış hata: kutuya sabit genişlik veriliyordu ve hücre penceresi
// ondan dar kalınca Qt kutuyu SAĞDAN KESİYORDU — sağ kenarı ve yuvarlak
// köşeleri yok oluyor, kutu yarım bir dikdörtgen gibi duruyordu. Gözle
// fark edilmeyen sessiz bir hata.
void EkranTestleri::pazaryeriUrunleriSatirKutulariHucreyeSigiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    QJsonObject engel;
    engel["action"] = "icerik";
    engel["reason"] = QString::fromUtf8("Onaylı üründe içerik değişmiyor.");

    QJsonObject ilan = ilanKaydi(
        "1", QString::fromUtf8("Çok uzun bir ilan başlığı — pazaryerinde "
                               "satıcılar başlığa her şeyi yazıyor ve bu "
                               "metin hücreye sığmıyor"), false);
    ilan["status_reason"] = QString::fromUtf8(
        "Fiyatınız pazaryerinin alt eşiğinin altında kaldığı için ürün "
        "satışa kapatıldı.");
    ilan["allowed_actions"] = QJsonArray{"stok", "fiyat"};
    ilan["blocked_actions"] = QJsonArray{engel};

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", dortKova())};
    yanit["listings"] = QJsonArray{ilan};
    yanit["page"] = ilanSayfaBilgisi(1);
    sayfayiCiz(sayfa, yanit);

    QTableWidget *t = sayfa->tablo();
    const QVector<QPair<int, QString>> kolonlar{
        {0, QString::fromUtf8("GÖRSEL")},
        {1, QString::fromUtf8("İLAN BAŞLIĞI")},
        {6, QString::fromUtf8("ANA ÜRÜN")},
        {7, QString::fromUtf8("DURUM")},
        {8, QString::fromUtf8("İŞLEMLER")},
        {9, QString::fromUtf8("PAZARYERİ İŞLEMLERİ")},
    };

    for (const auto &k : kolonlar) {
        QWidget *kap = t->cellWidget(0, k.first);
        QVERIFY2(kap, qPrintable(k.second + " hücresinde pencere yok"));

        // KABIN İSTEDİĞİ ÖLÇÜ KOLONU AŞAMAZ.
        //
        // EN KÜÇÜK ÖLÇÜ YETMİYOR: QLabel ve QPushButton en küçük ölçü
        // olarak yazının KIRPILMIŞ hâline yetecek genişliği veriyor ve
        // o ölçüye göre ayarlanmış bir kolon rozeti yarım gösteriyor.
        const int gerek = qMax(kap->layout()->sizeHint().width(),
                               kap->layout()->minimumSize().width());
        const int yer = t->columnWidth(k.first);
        QVERIFY2(gerek <= yer,
                 qPrintable(QString("%1 %2 px istiyor, kolon %3 px")
                                .arg(k.second).arg(gerek).arg(yer)));

        // İÇİNDEKİ HER PENCERE KABIN İÇİNDE BİTİYOR.
        const QList<QWidget *> cocuklar = kap->findChildren<QWidget *>(
            QString(), Qt::FindDirectChildrenOnly);
        for (QWidget *ic : cocuklar) {
            if (ic->isHidden()) continue;
            QVERIFY2(ic->geometry().right() <= kap->rect().right(),
                     qPrintable(QString("%1 içeriği %2'de bitiyor, hücre "
                                        "penceresi %3 px")
                                    .arg(k.second)
                                    .arg(ic->geometry().right())
                                    .arg(kap->width())));
            QVERIFY2(ic->geometry().left() >= 0,
                     qPrintable(k.second + " içeriği soldan taşıyor"));
            QVERIFY2(ic->geometry().bottom() <= kap->rect().bottom(),
                     qPrintable(QString("%1 içeriği alttan taşıyor: %2 / %3")
                                    .arg(k.second)
                                    .arg(ic->geometry().bottom())
                                    .arg(kap->height())));
        }
    }

    // GÖRSEL SATIR BOYUNA SIĞIYOR.
    QWidget *vitrin = t->cellWidget(0, 0)->findChild<QWidget *>("vitrin");
    QVERIFY2(vitrin, "görsel penceresi yok");
    QVERIFY2(t->rowHeight(0) >= vitrin->height(),
             qPrintable(QString("satır %1 px, görsel %2 px")
                            .arg(t->rowHeight(0)).arg(vitrin->height())));

    // KOLONLARIN TOPLAMI GÖRÜNEN ALANI AŞMIYOR.
    int toplam = 0;
    for (int k = 0; k < t->columnCount(); ++k) toplam += t->columnWidth(k);
    QVERIFY2(toplam <= t->viewport()->width() + 2,
             qPrintable(QString("kolonlar %1 px, görünen alan %2 px")
                            .arg(toplam).arg(t->viewport()->width())));

    delete sayfa;
    delete api;
}

// KOVALAR İKİNCİ YÜKLEMEDE KAYMIYOR.
//
// Yaşanmış hata: yapı aynı kaldığında rozetler yeniden kurulmuyor,
// yalnız sayıları tazeleniyor. Tazeleme rozetleri SIRAYLA buluyordu ama
// kurulumun sırası başkaydı — kurulum önce bütün üst rozetleri, sonra
// bütün alt rozetleri ekliyor; tazeleme her üst rozetin ardından onun
// çocuklarını dolaşıyordu. Trendyol'un üç üst kovasında üçüncü sıradaki
// PASİF ÜRÜNLER düğmesinin üstüne "Onay Bekleyenler" yazılıyordu: pasif
// kovası ekrandan siliniyor, yerine çocuğu geçiyordu.
//
// İLK ÇİZİM DOĞRU GÖRÜNÜYORDU, bozulma ikinci yüklemede çıkıyordu —
// satıcı sekmesi değiştirildiğinde ya da liste yenilendiğinde. Bu
// yüzden test İKİ KEZ çiziyor.
void EkranTestleri::pazaryeriUrunleriKovalariYenilemedeKaymiyor()
{
    auto *api = pazaryeriApisi();
    auto *sayfa = pazaryeriSayfasi(api);

    // Trendyol'un gerçek kırılımı: üç üst kova, ikisinin çocuğu var.
    auto trendyolKovalari = [](int aktif, int onay, int pasif) {
        return QJsonArray{
            kovaOgesi("aktif", QString::fromUtf8("Aktif Ürünler"), aktif,
                      "aktif"),
            kovaOgesi("onay", QString::fromUtf8("Onay Sürecindeki Ürünler"),
                      onay, "notr",
                      QJsonArray{
                          kovaOgesi("onay_bekliyor",
                                    QString::fromUtf8("Onay Bekleyenler"),
                                    2, "notr"),
                          kovaOgesi("revize_gerekli",
                                    QString::fromUtf8("Revize Yapılması "
                                                      "Gerekenler"),
                                    32, "engel")}),
            kovaOgesi("pasif", QString::fromUtf8("Pasif Ürünler"), pasif,
                      "notr",
                      QJsonArray{
                          kovaOgesi("tukendi",
                                    QString::fromUtf8("Tükenenler"), 7000,
                                    "uyari"),
                          kovaOgesi("kilitli",
                                    QString::fromUtf8("Kilitliler"), 256,
                                    "engel")})};
    };

    auto ciz = [&](int aktif, int onay, int pasif) {
        QJsonObject yanit;
        yanit["filters"] = QJsonArray{
            kovaGrubu("status", "", "", trendyolKovalari(aktif, onay, pasif))};
        yanit["listings"] = QJsonArray{};
        yanit["page"] = ilanSayfaBilgisi(0);
        sayfayiCiz(sayfa, yanit);
    };

    ciz(486, 34, 7256);
    ciz(500, 40, 7000);   // AYNI YAPI, BAŞKA SAYILAR: tazeleme yolu.

    const QVector<QAbstractButton *> ust = sayfa->rozetler("status");
    QCOMPARE(ust.size(), 3);

    const QStringList beklenen{
        QString::fromUtf8("Aktif Ürünler  500"),
        QString::fromUtf8("Onay Sürecindeki Ürünler  40"),
        QString::fromUtf8("Pasif Ürünler  7000")};

    for (int i = 0; i < ust.size(); ++i) {
        QVERIFY2(ust[i] != nullptr, "rozet yok");
        QCOMPARE(ust[i]->text(), beklenen[i]);
    }

    delete sayfa;
    delete api;
}

// DÜĞMELER VE ROZETLER ÇAKIŞMIYOR, HER BİRİ KENDİ YAZISINDAN GENİŞ.
//
// Yaşanmış hata: düğmeye sabit genişlik veriliyordu, yazı sığmıyor ve
// düğme komşusunun üstüne biniyordu. Rozet şeridi de tek satıra
// sığmadığında taşmak yerine ALT SATIRA inmek zorunda — n11'de sekiz,
// Pazarama'da altı kova var.
void EkranTestleri::pazaryeriUrunleriDugmeleriCakismiyor()
{
    auto *api = pazaryeriApisi();
    // DAR PENCERE: rozetlerin alt satıra inmesi gereken hâl.
    auto *sayfa = pazaryeriSayfasi(api, 1180, 820);

    QJsonArray sekizKova{
        kovaOgesi("a", QString::fromUtf8("Satışta"), 56, "aktif"),
        kovaOgesi("b", QString::fromUtf8("Onay Bekleyenler"), 12, "uyari"),
        kovaOgesi("c", QString::fromUtf8("Revize Yapılması Gerekenler"), 4,
                  "engel"),
        kovaOgesi("d", QString::fromUtf8("Tükenenler"), 34, "uyari"),
        kovaOgesi("e", QString::fromUtf8("Fiyatı Girilmesi Gerekenler"), 7,
                  "uyari"),
        kovaOgesi("f", QString::fromUtf8("Kilitliler"), 1, "engel"),
        kovaOgesi("g", QString::fromUtf8("Arşivdekiler"), 9, "notr"),
        kovaOgesi("h", QString::fromUtf8("Satışa Kapananlar"), 16, "notr")};
    // SEBEP SÜZGECİ "Kilitliler"de: sunucunun tablosuyla aynı.
    {
        QJsonObject f = sekizKova[5].toObject();
        f["has_reasons"] = true;
        sekizKova[5] = f;
    }

    QJsonObject yanit;
    yanit["filters"] = QJsonArray{kovaGrubu("durum", "", "", sekizKova)};
    yanit["listings"] = QJsonArray{
        ilanKaydi("1", QString::fromUtf8("Bağsız ilan"), false)};
    yanit["page"] = ilanSayfaBilgisi(139);
    yanit["reasons"] = QJsonArray{
        sebepKaydi("PriceIsLessThanThreshold",
                   QString::fromUtf8("Fiyat alt eşiğin altında"), 12)};
    api->ilanYaniti = yanit;
    sayfayiCiz(sayfa, yanit);
    // SEBEP DÜĞMESİ YALNIZ SEBEPLİ KOVADA GÖRÜNÜYOR: ölçülebilsin diye
    // o kova seçiliyor.
    sayfa->filtreSec("durum", "f");
    QCoreApplication::processEvents();
    sayfayiCiz(sayfa, yanit);

    QVector<QAbstractButton *> rozetler = sayfa->rozetler("durum");
    QCOMPARE(rozetler.size(), 8);

    // HER ROZET KENDİ YAZISINDAN GENİŞ.
    for (QAbstractButton *r : rozetler) {
        const int gerek = r->fontMetrics().horizontalAdvance(r->text());
        QVERIFY2(r->width() >= gerek,
                 qPrintable(QString("rozet \"%1\" %2 px, yazı %3 px")
                                .arg(r->text()).arg(r->width()).arg(gerek)));
    }

    // AYNI SATIRDAKİ ROZETLER ÇAKIŞMIYOR; sığmayan ALT SATIRA iniyor.
    bool altSatirVar = false;
    for (int i = 1; i < rozetler.size(); ++i) {
        const QRect onceki = rozetler[i - 1]->geometry();
        const QRect simdi = rozetler[i]->geometry();
        if (simdi.top() == onceki.top()) {
            QVERIFY2(simdi.left() >= onceki.right(),
                     qPrintable(QString("rozet %1 ile %2 çakışıyor: %3 > %4")
                                    .arg(i - 1).arg(i)
                                    .arg(onceki.right()).arg(simdi.left())));
        } else {
            altSatirVar = true;
            QVERIFY2(simdi.top() >= onceki.bottom(),
                     "alt satır üsttekinin üstüne binmiş");
        }
    }
    QVERIFY2(altSatirVar,
             "sekiz rozet dar pencerede tek satıra sıkıştırılmış");

    // SEBEP DÜĞMESİ YAZISINDAN GENİŞ (menü oku için fazladan yer).
    QPushButton *sebep = sayfa->sebepKutusu();
    QVERIFY2(sebep->isVisible(), "sebep düğmesi görünmüyor");
    const int sebepGerek =
        sebep->fontMetrics().horizontalAdvance(sebep->text());
    QVERIFY2(sebep->width() >= sebepGerek + 20,
             qPrintable(QString("sebep düğmesi %1 px, yazı %2 px")
                            .arg(sebep->width()).arg(sebepGerek)));

    // SATIR DÜĞMELERİ DE YAZILARINDAN GENİŞ.
    QTableWidget *t = sayfa->tablo();
    for (int k : {8, 9}) {
        QWidget *kap = t->cellWidget(0, k);
        QVERIFY2(kap, "hücre penceresi yok");
        const QList<QPushButton *> dugmeler =
            kap->findChildren<QPushButton *>();
        for (QPushButton *b : dugmeler) {
            const int gerek = b->fontMetrics().horizontalAdvance(b->text());
            QVERIFY2(b->width() >= gerek,
                     qPrintable(QString("düğme \"%1\" %2 px, yazı %3 px")
                                    .arg(b->text()).arg(b->width())
                                    .arg(gerek)));
        }
    }

    delete sayfa;
    delete api;
}


// ─────────────────────────────────────────────────────────────────────
// Pazaryeri API bağlantısı: Müşteri Ekle ve Müşteri Detayı
//
// NEDEN BU TESTLER VAR: kullanıcı Müşteri Ekle formunda Trendyol
// bilgilerini girdi, ekran "bilgiler girildi" dedi, forma geri döndüğünde
// kutuları BOMBOŞ buldu ve kaydın silindiğini sandı. Bilgi iki yerde
// okunmuyordu: bekleyen (henüz gönderilmemiş) değer forma geri
// verilmiyordu, kayıtlı bağlantının maskeli değeri de hiç istenmiyordu.
// Çizilen kutuya bakmayan bir test bunu göremiyor.
// ─────────────────────────────────────────────────────────────────────

namespace {

// SahteBaglantiApi, /connections uçlarını sunucusuz karşılar.
//
// Yanıtlar SENKRON dönüyor: testin olay döngüsünü beklemesi gerekmiyor.
class SahteBaglantiApi : public ApiClient
{
public:
    QJsonArray platformlar;
    QJsonArray baglantilar;                        // listConnections yanıtı
    QHash<QString, QJsonObject> maskeliBilgiler;   // bağlantı kimliği -> detay

    QJsonArray olusturulanlar;                     // createConnection gövdeleri
    bool olusturmaBasarili = true;
    QString olusturmaHatasi;

    QString dogrulamaSonucu = "ok";
    QString dogrulamaMetni;
    int dogrulamaSayisi = 0;

    QJsonObject sonGuncelleme;                     // updateConnection gövdesi
    int guncellemeSayisi = 0;

    void listPlatforms(std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, platformlar);
    }

    void listConnections(const QString &,
        std::function<void(bool, QJsonArray)> cb) override
    {
        cb(true, baglantilar);
    }

    // sahipler, tek kayıtlık çağrılara giden iş ortağı kimlikleri.
    // Sunucu artık bağlantıyı "kimlik + iş ortağı" ikilisiyle buluyor;
    // kimlik gitmezse canlıda 400 dönüyor.
    QStringList sahipler;

    void getConnection(const QString &id, const QString &sahip,
        std::function<void(bool, QJsonObject)> cb) override
    {
        sahipler.append(sahip);
        if (!maskeliBilgiler.contains(id)) { cb(false, {}); return; }
        cb(true, maskeliBilgiler.value(id));
    }

    void createConnection(const QJsonObject &body,
        std::function<void(bool, QJsonObject, QString)> cb) override
    {
        olusturulanlar.append(body);
        if (!olusturmaBasarili) { cb(false, {}, olusturmaHatasi); return; }
        QJsonObject conn;
        conn["id"] = "baglanti-" + body.value("platform").toString();
        cb(true, conn, {});
    }

    void updateConnection(const QString &, const QString &sahip,
        const QJsonObject &body,
        std::function<void(bool, QJsonObject, QString)> cb) override
    {
        sahipler.append(sahip);
        ++guncellemeSayisi;
        sonGuncelleme = body;
        cb(true, QJsonObject(), QString());
    }

    void testConnection(const QString &, const QString &sahip,
        std::function<void(bool, QString, QString)> cb) override
    {
        sahipler.append(sahip);
        ++dogrulamaSayisi;
        cb(true, dogrulamaSonucu, dogrulamaMetni);
    }
};

// baglantiPlatformu, /connections/platforms yanıtındaki bir satır.
// Alan listesi SUNUCUDAN geliyor; form onu okuyup kutuları kuruyor.
QJsonObject baglantiPlatformu()
{
    auto alan = [](const QString &anahtar, const QString &etiket,
                   bool gizli) {
        QJsonObject f;
        f["key"] = anahtar;
        f["label"] = etiket;
        f["secret"] = gizli;
        f["required"] = true;
        return f;
    };

    QJsonObject p;
    p["key"] = "trendyol";
    p["label"] = "Trendyol";
    p["availability"] = "ready";
    p["can_connect"] = true;
    p["fields"] = QJsonArray{
        alan("seller_id", QString::fromUtf8("Satıcı ID"), false),
        alan("api_key", "API Key", true),
        alan("api_secret", "API Secret", true)};
    return p;
}

// SAHTE DEĞERLER. Gerçek anahtar hiçbir teste, log'a ya da belgeye
// yazılmıyor (ADR-0036).
const char *kSahteSaticiId = "SAHTE-SATICI-ID";
const char *kSahteAnahtar  = "sahte-anahtar";
const char *kSahteSir      = "sahte-sir";

// kimlikFormunuDoldur, üç kutuyu sahte değerlerle doldurur.
void kimlikFormunuDoldur(PlatformCredentialPage *form)
{
    form->fieldEdit("seller_id")->setText(kSahteSaticiId);
    form->fieldEdit("api_key")->setText(kSahteAnahtar);
    form->fieldEdit("api_secret")->setText(kSahteSir);
}

} // namespace

// GİRİLEN API BİLGİSİ FORMA GERİ GELİYOR.
//
// Müşteri Ekle formunda müşterinin kimliği henüz yok: bilgiler sunucuya
// gitmiyor, ızgarada bekliyor. Kart "Bilgiler girildi" yazarken formun
// boş açılması kullanıcıya "silinmiş" diye okunuyordu.
void EkranTestleri::apiBilgileriFormaGeriGeliyor()
{
    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};

    auto *izgara = new PlatformGrid(&api);
    izgara->resize(1200, 700);
    izgara->show();
    izgara->setBusinessPartnerId({});   // toplama kipi: müşteri kaydedilmedi

    izgara->openPlatformEditor(baglantiPlatformu());
    PlatformCredentialPage *form = izgara->editorPage();
    QVERIFY2(form != nullptr, "kimlik bilgisi formu açılmadı");

    kimlikFormunuDoldur(form);
    form->saveButton()->click();
    QCoreApplication::processEvents();

    QVERIFY2(izgara->hasPending(), "girilen bilgi ızgarada beklemiyor");
    QVERIFY2(api.olusturulanlar.isEmpty(),
             "müşteri yokken sunucuya bağlantı gönderilmiş");

    // SAYFADAN ÇIKIP GERİ GELME: kart yeniden açılıyor.
    izgara->openPlatformEditor(baglantiPlatformu());
    PlatformCredentialPage *tekrar = izgara->editorPage();
    QVERIFY2(tekrar != nullptr, "form ikinci kez açılmadı");

    QCOMPARE(tekrar->fieldEdit("seller_id")->text(),
             QString(kSahteSaticiId));
    QCOMPARE(tekrar->fieldEdit("api_key")->text(),
             QString(kSahteAnahtar));
    QCOMPARE(tekrar->fieldEdit("api_secret")->text(),
             QString(kSahteSir));

    delete izgara;
}

// KAYITLI BAĞLANTININ BİLGİLERİ MASKELİ DOLU GELİYOR.
//
// Sunucu düz metin döndürmüyor; yalnız son dört karakter geliyor. Form
// bunu hiç istemiyordu ve kayıtlı bir bağlantı açıldığında bütün kutular
// boştu — zorunlu alan denetimi de kullanıcıyı her şeyi yeniden yazmaya
// zorluyordu.
void EkranTestleri::kayitliApiBilgileriMaskeliGeliyor()
{
    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};

    QJsonObject baglanti;
    baglanti["id"] = "baglanti-trendyol";
    baglanti["platform"] = "trendyol";
    baglanti["status"] = "ok";
    baglanti["connected"] = true;
    api.baglantilar = QJsonArray{baglanti};

    QJsonObject maskeli;
    maskeli["seller_id"] = "****7788";
    maskeli["api_key"] = "****abcd";
    maskeli["api_secret"] = "****wxyz";
    QJsonObject detay;
    detay["id"] = "baglanti-trendyol";
    detay["platform"] = "trendyol";
    detay["status"] = "ok";
    detay["credentials"] = maskeli;
    api.maskeliBilgiler.insert("baglanti-trendyol", detay);

    auto *izgara = new PlatformGrid(&api);
    izgara->resize(1200, 700);
    izgara->show();
    izgara->setBusinessPartnerId("ortak-1");

    izgara->openPlatformEditor(baglantiPlatformu());
    PlatformCredentialPage *form = izgara->editorPage();
    QVERIFY2(form != nullptr, "kimlik bilgisi formu açılmadı");

    QCOMPARE(form->fieldEdit("seller_id")->text(), QString("****7788"));
    QCOMPARE(form->fieldEdit("api_key")->text(), QString("****abcd"));
    QCOMPARE(form->fieldEdit("api_secret")->text(), QString("****wxyz"));

    // KAYIT İŞ ORTAĞIYLA BİRLİKTE İSTENİYOR (ADR-0036 kural 10).
    //
    // Sunucu bağlantıyı yalnız kimlikle aramıyor; iş ortağı gitmezse
    // canlıda 400, başka iş ortağının kaydıysa 404 dönüyor.
    QVERIFY2(!api.sahipler.isEmpty(), "bağlantı detayı hiç istenmedi");
    for (const QString &sahip : api.sahipler) {
        QCOMPARE(sahip, QString("ortak-1"));
    }

    delete izgara;
}

// DÜĞME YAZISI HER İKİ YOLDA DA AYNI.
//
// Eskiden Müşteri Ekle formunda "API bilgilerini kaydet" yazıyor ve
// bağlanma adımı hiç olmuyordu; müşteriye sonradan dönüldüğünde ise
// "kaydet ve bağlan" çıkıyordu. Kullanıcı aynı işin iki ekranda iki
// farklı davrandığını görüyordu.
void EkranTestleri::kaydetVeBaglanDugmesiHerKipteAyniYaziyor()
{
    const QString beklenen =
        QString::fromUtf8("API bilgilerini kaydet ve bağlan");

    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};

    // 1) Müşteri Ekle: kimlik yok.
    auto *yeni = new PlatformGrid(&api);
    yeni->resize(1200, 700);
    yeni->show();
    yeni->setBusinessPartnerId({});
    yeni->openPlatformEditor(baglantiPlatformu());
    QVERIFY2(yeni->editorPage() != nullptr, "form açılmadı");
    QCOMPARE(yeni->editorPage()->saveButton()->text(), beklenen);
    delete yeni;

    // 2) Müşteri Detayı: kayıtlı bağlantı var.
    QJsonObject baglanti;
    baglanti["id"] = "baglanti-trendyol";
    baglanti["platform"] = "trendyol";
    baglanti["status"] = "ok";
    baglanti["connected"] = true;
    api.baglantilar = QJsonArray{baglanti};

    auto *mevcut = new PlatformGrid(&api);
    mevcut->resize(1200, 700);
    mevcut->show();
    mevcut->setBusinessPartnerId("ortak-1");
    mevcut->openPlatformEditor(baglantiPlatformu());
    QVERIFY2(mevcut->editorPage() != nullptr, "form açılmadı");
    QCOMPARE(mevcut->editorPage()->saveButton()->text(), beklenen);
    delete mevcut;
}

// BAĞLANTI HATASI MÜŞTERİ KAYDINI ENGELLEMİYOR.
//
// Sıra değişmez: önce müşteri açılır, SONRA bağlantı denenir. Bağlantı
// denemesi ancak ızgaraya bir iş ortağı kimliği geldiğinde başlıyor; o
// kimlik de müşteri kaydedilmeden doğmuyor. Doğrulama başarısız olsa bile
// kayıt silinmiyor, ızgara çalışır kalıyor ve kullanıcı API bilgilerini
// sonradan düzeltebiliyor.
//
// HATA METNİ PAZARYERİNDEN / SUNUCUDAN geliyor; üstüne kendi cümlemiz
// yazılmıyor.
void EkranTestleri::baglantiHatasiMusteriKaydiniEngellemiyor()
{
    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};
    api.dogrulamaSonucu = "bad_credentials";
    api.dogrulamaMetni = QString::fromUtf8(
        "Trendyol bilgileri kabul etmedi: satıcı kimliği bulunamadı.");

    auto *izgara = new PlatformGrid(&api);
    izgara->resize(1200, 700);
    izgara->show();
    izgara->setBusinessPartnerId({});

    izgara->openPlatformEditor(baglantiPlatformu());
    kimlikFormunuDoldur(izgara->editorPage());
    izgara->editorPage()->saveButton()->click();
    QCoreApplication::processEvents();

    // Müşteri kaydedilmeden hiçbir şey gönderilmiyor.
    QVERIFY2(api.olusturulanlar.isEmpty(),
             "müşteri yokken bağlantı gönderilmiş");
    QVERIFY2(izgara->hasPending(), "bilgi beklemiyor");

    // Müşteri kaydedildi: kimlik geldi, bağlantı şimdi deneniyor.
    izgara->setBusinessPartnerId("ortak-1");
    QCoreApplication::processEvents();

    QCOMPARE(api.olusturulanlar.size(), 1);
    QCOMPARE(api.dogrulamaSayisi, 1);
    QVERIFY2(!izgara->hasPending(), "bekleyen bilgi temizlenmedi");

    // PAZARYERİNİN KENDİ METNİ EKRANDA.
    QVERIFY2(izgara->hintLabel()->text().contains(
                 QString::fromUtf8("satıcı kimliği bulunamadı")),
             qPrintable("ipucu: " + izgara->hintLabel()->text()));

    // Izgara çalışır durumda: kullanıcı bilgileri düzeltmek için formu
    // yeniden açabiliyor.
    izgara->openPlatformEditor(baglantiPlatformu());
    QVERIFY2(izgara->editorPage() != nullptr,
             "hatadan sonra form açılamıyor");

    delete izgara;
}

// BAĞLANTI BAŞARILIYSA BAŞARILI YAZIYOR.
//
// Eskiden sonuç hiç gösterilmiyordu: istek atılıyor, cevabı atılıyordu.
// Kullanıcı bağlanıp bağlanmadığını yalnız kart rozetinden tahmin
// ediyordu.
void EkranTestleri::baglantiBasarisiSunucununMetniyleYaziliyor()
{
    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};
    api.dogrulamaSonucu = "ok";
    api.dogrulamaMetni = QString::fromUtf8("Bağlantı doğrulandı.");

    auto *izgara = new PlatformGrid(&api);
    izgara->resize(1200, 700);
    izgara->show();
    izgara->setBusinessPartnerId({});

    izgara->openPlatformEditor(baglantiPlatformu());
    kimlikFormunuDoldur(izgara->editorPage());
    izgara->editorPage()->saveButton()->click();
    QCoreApplication::processEvents();

    izgara->setBusinessPartnerId("ortak-1");
    QCoreApplication::processEvents();

    const QString ipucu = izgara->hintLabel()->text();
    QVERIFY2(ipucu.contains("Trendyol"), qPrintable("ipucu: " + ipucu));
    QVERIFY2(ipucu.contains(QString::fromUtf8("başarılı")),
             qPrintable("ipucu: " + ipucu));
    QVERIFY2(ipucu.contains(QString::fromUtf8("Bağlantı doğrulandı")),
             qPrintable("ipucu: " + ipucu));

    delete izgara;
}

// DOKUNULMAMIŞ ALAN SUNUCUYA TEKRAR GÖNDERİLMİYOR.
//
// Kutuda açılışta gelen maske duruyorsa o alan değiştirilmemiştir. Maskeyi
// geri göndermek sunucunun maskeleme biçimine bağlı kalmak demek: biçim
// değişirse maske düz metin sanılıp kayıtlı anahtarın üstüne yazılırdı.
// Alan hiç gönderilmiyor, sunucu saklı değeri koruyor.
void EkranTestleri::dokunulmamisAlanTekrarGonderilmiyor()
{
    SahteBaglantiApi api;
    api.platformlar = QJsonArray{baglantiPlatformu()};

    QJsonObject baglanti;
    baglanti["id"] = "baglanti-trendyol";
    baglanti["platform"] = "trendyol";
    baglanti["status"] = "ok";
    baglanti["connected"] = true;
    api.baglantilar = QJsonArray{baglanti};

    QJsonObject maskeli;
    maskeli["seller_id"] = "****7788";
    maskeli["api_key"] = "****abcd";
    maskeli["api_secret"] = "****wxyz";
    QJsonObject detay;
    detay["id"] = "baglanti-trendyol";
    detay["credentials"] = maskeli;
    api.maskeliBilgiler.insert("baglanti-trendyol", detay);

    auto *izgara = new PlatformGrid(&api);
    izgara->resize(1200, 700);
    izgara->show();
    izgara->setBusinessPartnerId("ortak-1");

    izgara->openPlatformEditor(baglantiPlatformu());
    PlatformCredentialPage *form = izgara->editorPage();
    QVERIFY2(form != nullptr, "form açılmadı");

    // Yalnız API Key değiştiriliyor; diğer iki kutuya dokunulmuyor.
    form->fieldEdit("api_key")->setText("yeni-sahte-anahtar");
    form->saveButton()->click();
    QCoreApplication::processEvents();

    QCOMPARE(api.guncellemeSayisi, 1);
    const QJsonObject gonderilen =
        api.sonGuncelleme.value("credentials").toObject();
    QCOMPARE(gonderilen.keys(), QStringList{"api_key"});
    QCOMPARE(gonderilen.value("api_key").toString(),
             QString("yeni-sahte-anahtar"));

    // Kaydetmenin ardından doğrulama da yapılıyor.
    QCOMPARE(api.dogrulamaSayisi, 1);

    delete izgara;
}

// ───────── Sunucu adresi ve jeton güvenliği ─────────

// http yalnız bu makineye; başka her sunucu https olmalı.
void EkranTestleri::sunucuAdresiDenetimi_data()
{
    QTest::addColumn<QString>("adres");
    QTest::addColumn<bool>("kabul");

    QTest::newRow("yerel http")        << "http://localhost:18080" << true;
    QTest::newRow("yerel ip http")     << "http://127.0.0.1:8080"  << true;
    QTest::newRow("yerel ipv6 http")   << "http://[::1]:8080"      << true;
    QTest::newRow("uzak https")        << "https://sunucu.ornek.com" << true;
    QTest::newRow("ag ip https")       << "https://192.168.1.20:8443" << true;
    QTest::newRow("uzak http")         << "http://sunucu.ornek.com" << false;
    QTest::newRow("ag ip http")        << "http://192.168.1.20:8080" << false;
    QTest::newRow("localhost taklidi") << "http://localhost.ornek.com" << false;
    QTest::newRow("kullanici bilgisi") << "https://a:b@sunucu.ornek.com" << false;
    QTest::newRow("baska sema")        << "ftp://sunucu.ornek.com" << false;
    QTest::newRow("bos")               << "" << false;
    QTest::newRow("semasiz")           << "sunucu.ornek.com" << false;
}

void EkranTestleri::sunucuAdresiDenetimi()
{
    QFETCH(QString, adres);
    QFETCH(bool, kabul);

    QString neden;
    QCOMPARE(ApiClient::isAllowedServerUrl(adres, &neden), kabul);
    // Reddin sebebi kullanıcıya gösteriliyor; boş kalmamalı.
    QCOMPARE(neden.isEmpty(), kabul);
}

// Reddedilen adres kurulmuyor ve önceki adres de bırakılmıyor.
void EkranTestleri::reddedilenAdresKurulmuyor()
{
    ApiClient api;
    QVERIFY(api.setBaseUrl("http://localhost:18080/"));
    QCOMPARE(api.baseUrl(), QString("http://localhost:18080"));

    QVERIFY(!api.setBaseUrl("http://sunucu.ornek.com"));
    QVERIFY(api.baseUrl().isEmpty());
}

// Yenileme yanıtında yeni refresh jetonu varsa o alınıyor; yoksa eldeki
// kalıyor.
void EkranTestleri::yenilemeYeniRefreshJetonunuAliyor()
{
    QJsonObject yeniVar{{"access_token", "a2"}, {"refresh_token", "r2"}};
    QCOMPARE(ApiClient::rotatedRefreshToken(yeniVar, "r1"), QString("r2"));

    QJsonObject yeniYok{{"access_token", "a2"}};
    QCOMPARE(ApiClient::rotatedRefreshToken(yeniYok, "r1"), QString("r1"));

    QJsonObject bos{{"access_token", "a2"}, {"refresh_token", ""}};
    QCOMPARE(ApiClient::rotatedRefreshToken(bos, "r1"), QString("r1"));
}

namespace {

// YerelHttp, testin içinde çalışan küçük bir HTTP sunucusu.
//
// Toplu sipariş isteğinin GERÇEKTEN parçalara bölünüp sırayla gittiğini
// ancak ağ katmanı çalışırken görebiliyoruz; sahte ApiClient `send`'in
// altındaki zinciri hiç çalıştırmıyor. Her istekte gövdedeki
// `package_ids` sayısı kaydediliyor, her paket için bir sonuç dönüyor.
class YerelHttp : public QObject
{
public:
    QTcpServer sunucu;
    QList<int> parcalar;   // her istekte gelen paket sayısı

    YerelHttp()
    {
        sunucu.listen(QHostAddress::LocalHost, 0);
        connect(&sunucu, &QTcpServer::newConnection, this, [this] {
            while (QTcpSocket *s = sunucu.nextPendingConnection()) {
                auto tampon = std::make_shared<QByteArray>();
                connect(s, &QTcpSocket::readyRead, this, [this, s, tampon] {
                    tampon->append(s->readAll());
                    oku(s, *tampon);
                });
            }
        });
    }

    // oku, tamponda tam bir istek varsa yanıtlar. Bağlantı yeniden
    // kullanılabildiği için bir tamponda birden çok istek olabilir.
    void oku(QTcpSocket *s, QByteArray &tampon)
    {
        for (;;) {
            const int son = tampon.indexOf("\r\n\r\n");
            if (son < 0) return;
            int uzunluk = 0;
            for (const QByteArray &satir : tampon.left(son).split('\n')) {
                if (satir.toLower().startsWith("content-length:")) {
                    uzunluk = satir.mid(15).trimmed().toInt();
                }
            }
            if (tampon.size() < son + 4 + uzunluk) return;
            const QByteArray govde = tampon.mid(son + 4, uzunluk);
            tampon.remove(0, son + 4 + uzunluk);

            const QJsonArray ids =
                QJsonDocument::fromJson(govde).object()["package_ids"].toArray();
            parcalar.append(ids.size());
            QJsonArray sonuc;
            for (const auto &id : ids) {
                QJsonObject r;
                r["package_id"] = id;
                r["ok"] = true;
                sonuc.append(r);
            }
            QJsonObject cevap;
            cevap["results"] = sonuc;
            const QByteArray j = QJsonDocument(cevap).toJson(QJsonDocument::Compact);
            s->write("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n"
                     "Content-Length: " + QByteArray::number(j.size()) +
                     "\r\nConnection: keep-alive\r\n\r\n" + j);
        }
    }
};

} // namespace

// TOPLU SİPARİŞ İSTEĞİ 200'LÜK PARÇALARA BÖLÜNÜYOR.
//
// Sunucu tek istekte en çok 200 paket kabul ediyor (package.batch_too_large).
// Ekran 450 paket seçtiğinde istemci bunu 200 + 200 + 50 olarak SIRAYLA
// göndermeli ve paket başına sonuçları tek listede birleştirmeli. Zincir
// yanlış kurulursa (yaşandı: fonksiyon kendine zayıf referans tutuyordu)
// yalnız ilk parça gidiyor ve kalan 250 paket sessizce işlenmiyor.
void EkranTestleri::topluSiparisIstegiParcalaniyor()
{
    YerelHttp http;
    QVERIFY(http.sunucu.isListening());

    ApiClient api;
    QVERIFY(api.setBaseUrl(QString("http://127.0.0.1:%1")
                               .arg(http.sunucu.serverPort())));

    QStringList ids;
    for (int i = 0; i < 450; ++i) ids.append(QString("paket-%1").arg(i));

    bool bitti = false, basarili = false;
    QJsonArray sonuclar;
    QEventLoop dongu;
    QTimer::singleShot(20000, &dongu, &QEventLoop::quit);
    api.preparePackages("satici-1", ids,
        [&](bool ok, QJsonArray r, QString) {
            bitti = true; basarili = ok; sonuclar = r;
            dongu.quit();
        });
    if (!bitti) dongu.exec();

    QVERIFY2(bitti, "istek zinciri bitmedi");
    QVERIFY(basarili);
    QCOMPARE(http.parcalar, (QList<int>{200, 200, 50}));
    QCOMPARE(sonuclar.size(), 450);
    QCOMPARE(sonuclar.last().toObject()["package_id"].toString(),
             QString("paket-449"));
}


// Çıkış gövdesi refresh jetonunu taşıyor; jeton yoksa gövde boş.
void EkranTestleri::cikisGovdesiRefreshJetonunuTasiyor()
{
    const QJsonObject govde =
        QJsonDocument::fromJson(ApiClient::logoutBody("r1")).object();
    QCOMPARE(govde.value("refresh_token").toString(), QString("r1"));

    QVERIFY(ApiClient::logoutBody(QString()).isEmpty());
}

QTEST_MAIN(EkranTestleri)
#include "ekran_testleri.moc"
