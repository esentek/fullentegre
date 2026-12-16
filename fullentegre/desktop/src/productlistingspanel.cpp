// ROL:     DRIVING ADAPTER
//          productlistingspanel.h'deki bölümün çizimi.
// KALIP:   Composite (GoF, yapısal)

#include "productlistingspanel.h"

#include "chevron.h"
#include "tikkutusu.h"

#include <QCheckBox>
#include <QFrame>
#include <QGridLayout>
#include <QPainter>
#include <QPainterPath>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QLabel>
#include <QLineEdit>
#include <QMenu>
#include <QPushButton>
#include <QTableWidget>
#include <QTableWidgetItem>
#include <QVBoxLayout>

namespace {

// Izgara kolonları. Başlık satırı ve ilan satırları AYNI genişlikleri
// kullanıyor; biri değişirse öteki de değişmeli, o yüzden tek yerde.
enum IlanKolonu {
    KolonTik         = 0,
    KolonKanal       = 1,
    KolonIlanBasligi = 2,
    KolonSku         = 3,
    KolonStok        = 4,
    KolonFiyat       = 5,
    KolonDurum       = 6,
    KolonGuncelle    = 7,
    KolonIslem       = 8,
    KolonSayisi      = 9,
};

// PANEL KOLONLARI DA KARTA SIĞMAK ZORUNDA: kart ürün tablosunun
// kapladığı satır kadar geniş, ondan taşan her şey pencere kenarında
// kesiliyor.
constexpr int TikGenislik      = 26;
constexpr int KanalGenislik    = 100;
constexpr int SkuGenislik      = 148;
// KUTU ÖLÇÜSÜ ÜRÜN SATIRINDAKİYLE AYNI: ürün satırı, varyant başlığı
// ve ilan satırı aynı sütunda alt alta duruyor; farklı boyda kutular
// sütunu zikzak yapıyordu.
constexpr int KutuGenislik     = 78;
constexpr int KutuYukseklik    = 34;
constexpr int DurumGenislik    = 130;

// GÜNCELLE VE TOPLU GÜNCELLE AYNI ÖLÇÜDE ve aynı sütunda: varyantın
// düğmesi, altındaki ilan satırlarının düğmelerinin tam üstünde
// duruyor.
constexpr int GuncelleGenislik = 108;
constexpr int IslemGenislik    = 96;
constexpr int SatirBoyu        = 40;

// kanalAdi, kanal kodunun okunur hâli.
//
// EŞLEME TABLOSU YOK, YALNIZ İLK HARF BÜYÜTÜLÜYOR: pazaryeri adına
// bakan bir koşul yazmamak için (ADR-0054 §3). Beşinci pazaryeri
// eklendiğinde bu satır değişmiyor.
QString kanalAdi(const QString &kod)
{
    if (kod.isEmpty()) return QString::fromUtf8("—");
    return kod.left(1).toUpper() + kod.mid(1);
}

// KirpilanEtiket, sığmayan yazıyı üç nokta ile kısaltan etiket.
//
// QLabel YAZIYI KISALTMIYOR: uzun bir ilan başlığı etiketin
// istediği genişliği yazının tamamı kadar yapıyor, o da ızgara
// kolonunu şişiriyor ve sağdaki GÜNCELLE ile İŞLEMLER düğmelerini
// kartın dışına itiyordu.
//
// Bu etiket ne kadar yer verilirse o kadarını kullanıyor; yazının
// tamamı ipucunda duruyor.
class KirpilanEtiket : public QLabel
{
public:
    explicit KirpilanEtiket(const QString &metin, QWidget *ebeveyn = nullptr)
        : QLabel(ebeveyn), m_metin(metin)
    {
        // YATAYDA "Ignored": etiketin kendi istediği genişlik ızgaraya
        // hiç sorulmuyor, kolonun genişliğini öteki sütunlar
        // belirliyor.
        setSizePolicy(QSizePolicy::Ignored, QSizePolicy::Preferred);
        setMinimumWidth(120);
    }

protected:
    void paintEvent(QPaintEvent *) override
    {
        QPainter p(this);
        p.setPen(palette().color(foregroundRole()));
        p.setFont(font());
        const QString kisa = fontMetrics().elidedText(
            m_metin, Qt::ElideRight, width());
        p.drawText(rect(), Qt::AlignLeft | Qt::AlignVCenter, kisa);
    }

private:
    QString m_metin;
};

// kanalRozeti, pazaryeri adını renkli bir rozete oturtur.
//
// RENK KODUN ÖZÜTÜNDEN TÜRETİLİYOR, ad listesinden değil: her kanal
// her açılışta aynı rengi alıyor ama kodda "trendyol ise turuncu"
// gibi bir koşul yok (ADR-0054 §3). Yeni bir pazaryeri eklendiğinde
// kendi rengini kendiliğinden alıyor.
QLabel *kanalRozeti(const QString &kod)
{
    const uint oz = qHash(kod.toLower());
    const int ton = int(oz % 360);

    // DOYGUNLUK VE PARLAKLIK SABİT: zemin açık, yazı koyu. Rastgele
    // seçilseydi bazı rozetlerde yazı okunmazdı.
    const QColor zemin = QColor::fromHsl(ton, 160, 240);
    const QColor yazi  = QColor::fromHsl(ton, 150, 80);
    const QColor kenar = QColor::fromHsl(ton, 150, 215);

    auto *e = new QLabel(kanalAdi(kod));
    e->setObjectName("kanalRozet");
    e->setAlignment(Qt::AlignCenter);
    e->setStyleSheet(QString::fromUtf8(
        "background:%1; color:%2; border:1px solid %3; border-radius:10px;"
        "padding:3px 10px; font-size:11px; font-weight:700;")
            .arg(zemin.name(), yazi.name(), kenar.name()));
    return e;
}

// islemEtiketi, işin kullanıcıya görünen adı.
//
// ÇEVİRİ BURADA, SUNUCUDA DEĞİL: sunucu işin kodunu veriyor
// (`stok`, `fiyat`), ekran kullanıcının okuyacağı kelimeyi yazıyor.
//
// PAZARYERİNİN HAM STATÜSÜ ÇEVRİLMİYOR — o pazaryerinin kendi kelimesi
// ve kullanıcı panelinde onu görüyor (ADR-0054 §1). Çevrilen yalnız
// BİZİM ürettiğimiz iş adları.
QString islemEtiketi(const QString &kod)
{
    if (kod == "stok")         return QString::fromUtf8("Stok");
    if (kod == "fiyat")        return QString::fromUtf8("Fiyat");
    if (kod == "icerik")       return QString::fromUtf8("İçerik");
    if (kod == "satisa_ac")    return QString::fromUtf8("Satışa Aç");
    if (kod == "satistan_cek") return QString::fromUtf8("Satıştan Çek");
    if (kod == "arsivle")      return QString::fromUtf8("Arşivle");
    if (kod == "arsivden_cik") return QString::fromUtf8("Arşivden Çıkar");
    if (kod == "revize")       return QString::fromUtf8("Revize Gönder");
    if (kod == "kilit_ac")     return QString::fromUtf8("Kilidi Aç");
    if (kod == "sil")          return QString::fromUtf8("Sil");
    // TANINMAYAN KOD OLDUĞU GİBİ YAZILIYOR: sunucu yeni bir iş
    // eklediğinde ekran onu gizlemiyor.
    return kod;
}

// durumEtiketi, BİZİM ürettiğimiz gönderim durumunun okunur hâli.
QString durumEtiketi(const QString &kod)
{
    if (kod == "bekliyor")      return QString::fromUtf8("Sırada");
    if (kod == "gonderildi")    return QString::fromUtf8("Gönderildi, sonuç bekleniyor");
    if (kod == "sonuclandi")    return QString::fromUtf8("Sonuçlandı");
    if (kod == "gonderilemedi") return QString::fromUtf8("Gönderilemedi, yeniden denenecek");
    if (kod == "reddedildi")    return QString::fromUtf8("Reddedildi");
    return kod;
}

QTableWidgetItem *metinHucresi(const QString &metin)
{
    auto *h = new QTableWidgetItem(
        metin.trimmed().isEmpty() ? QString::fromUtf8("—") : metin);
    h->setFlags(h->flags() & ~Qt::ItemIsEditable);
    return h;
}

// sayiKutusu, stok ve fiyat için dar yazı kutusu.
QLineEdit *sayiKutusu(const QString &deger, bool etkin)
{
    auto *k = new QLineEdit(deger);
    // GENİŞLİK ÜST SINIR, sabit değil: sabit verildiğinde kutu
    // hücresine sığmadığı durumda sağdan kesiliyor ve sağ kenarı
    // kayboluyor.
    k->setObjectName("sayiKutusu");
    k->setFixedHeight(KutuYukseklik);
    k->setMinimumWidth(52);
    k->setMaximumWidth(KutuGenislik);
    k->setAlignment(Qt::AlignRight | Qt::AlignVCenter);
    k->setEnabled(etkin);
    return k;
}

} // namespace

ProductListingsPanel::ProductListingsPanel(QWidget *parent)
    : QWidget(parent)
{
    // YEREL BİÇİM: panelin kendi etiketleri. Genel temaya yazılsaydı
    // yalnız bu ekranda kullanılan adlar bütün uygulamaya girerdi.
    setStyleSheet(QString::fromUtf8(R"(
        #ilanBos        { color:#94A3B8; font-size:13px; padding:24px; }

        /* SATICI ŞERİDİ: kapalıyken listede ayrı duruyor, açıkken
           altındaki tabloyla aynı aileden görünüyor. */
        #saticiSerit    { background:#EEF4FD; border:1px solid #DCE8FA;
                          border-radius:11px; }
        #saticiBaslik   { color:#17365C; font-size:13px; font-weight:800;
                          letter-spacing:0.2px; background:transparent; }
        #saticiGovde    { background:#FFFFFF; border:1px solid #EDF1F6;
                          border-radius:11px; }

        #kolonBaslik    { color:#A3B0C2; font-size:10px; font-weight:800;
                          letter-spacing:0.7px; }
        #varyantKap     { background:transparent; }
        #kolonCizgi     { background:#E8EEF5; border:none; }
        #varyantBaslik  { color:#334E6C; font-size:12px; font-weight:800;
                          letter-spacing:0.2px; }
        #kartBaslik     { color:#475569; font-size:13px; font-weight:800;
                          letter-spacing:0.6px; padding:4px 2px; }
        #kanalAdi       { color:#0F172A; font-size:12px; font-weight:700; }
        #ilanBasligi    { color:#334155; font-size:12px; }
        #sku            { color:#64748B; font-size:11px; }
        #sayac          { color:#94A3B8; font-size:11px; font-weight:700; }

        /* DURUM ROZETİ: rengi izin matrisinden geliyor, pazaryeri
           adından değil. */
        #durumAcik      { background:#ECFDF3; color:#13784B;
                          border:1px solid #D7F0E3; border-radius:11px;
                          padding:4px 10px; font-size:11px;
                          font-weight:700; }
        #durumBekler    { background:#FFF8EB; color:#92610A;
                          border:1px solid #F7E6C6; border-radius:11px;
                          padding:4px 10px; font-size:11px;
                          font-weight:700; }

        #sayiKutusu     { background:#FFFFFF; border:1px solid #D3DBE5;
                          border-radius:10px; padding:0 10px;
                          font-size:12px; font-weight:600;
                          color:#0F172A; }
        #sayiKutusu:hover    { border-color:#AFC0D4; }
        #sayiKutusu:focus    { border-color:#2F7CF6;
                               background:#FBFDFF; }
        #sayiKutusu:disabled { background:#F4F7FA; color:#9AA8B8;
                               border-color:#E4EAF1; }

        #topluBtn       { background:#2F7CF6; color:#FFFFFF; border:none;
                          border-radius:9px; padding:0 16px;
                          font-size:12px; font-weight:700; }
        #topluBtn:hover { background:#2563EB; }
        #guncelleBtn    { background:#FFFFFF; color:#2563EB;
                          border:1px solid #CFE0FB; border-radius:8px;
                          font-size:11px; font-weight:700; }
        #guncelleBtn:hover    { background:#F0F9FF; }
        #guncelleBtn:disabled { background:#F8FAFC; color:#A8B4C2;
                                border-color:#E6EAEF; }
        #tabloIslemBtn  { background:#FFFFFF; color:#475569;
                          border:1px solid #DFE5ED; border-radius:8px;
                          font-size:11px; font-weight:600; }
        #tabloIslemBtn:hover { background:#F8FAFC; }

        /* İŞLEMLER MENÜSÜ: yumuşak köşe, nefes payı, seçilen satır
           mavi zeminli. Qt'nin varsayılan menüsü kutu çerçeveli ve
           sıkışık geliyor. */
        QMenu {
            background:#FFFFFF; border:1px solid #E4EAF2;
            border-radius:12px; padding:6px;
        }
        /* KENAR PAYI: saydam pencerede köşelerin dışında kalan yer
           boş görünsün diye menünün kendisi biraz içeride duruyor. */
        QMenu::right-arrow, QMenu::left-arrow { width:0; height:0; }
        QMenu::item {
            padding:8px 16px; border-radius:8px;
            color:#334155; font-size:12px; font-weight:600;
        }
        QMenu::item:selected { background:#EEF4FD; color:#1D4ED8; }
        QMenu::item:disabled { color:#AFBACB; }
        QMenu::separator {
            height:1px; background:#EDF1F6; margin:5px 8px;
        }
    )"));

    m_govde = new QVBoxLayout(this);
    m_govde->setContentsMargins(0, 0, 0, 0);
    m_govde->setSpacing(8);

    // BOŞ DURUM YAZIYLA SÖYLENİYOR: boş bir tablo "ilan yok" demiyor,
    // "yüklenmedi" gibi görünüyor.
    m_bos = new QLabel(QString::fromUtf8(
        "Bu ürünün henüz pazaryeri ilanı yok. Ürünü pazaryerine "
        "gönderdiğinizde ilanlar burada görünecek."));
    m_bos->setObjectName("ilanBos");
    m_bos->setWordWrap(true);
    m_govde->addWidget(m_bos);

    m_gonderimBaslik = new QLabel(QString::fromUtf8("GÖNDERİM DURUMU"));
    m_gonderimBaslik->setObjectName("kartBaslik");
    m_gonderimBaslik->hide();
    m_govde->addWidget(m_gonderimBaslik);

    m_gonderim = new QTableWidget(0, 5, this);
    m_gonderim->setHorizontalHeaderLabels({
        QString::fromUtf8("PAZARYERİ"), QString::fromUtf8("SATICI"),
        QString::fromUtf8("DURUM"), QString::fromUtf8("DENEME"),
        QString::fromUtf8("PAZARYERİNİN AÇIKLAMASI"),
    });
    m_gonderim->verticalHeader()->setVisible(false);
    m_gonderim->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_gonderim->setSelectionMode(QAbstractItemView::NoSelection);
    if (auto *h = m_gonderim->horizontalHeader()) {
        h->setSectionResizeMode(4, QHeaderView::Stretch);
        for (int k : {0, 1, 2, 3}) {
            h->setSectionResizeMode(k, QHeaderView::ResizeToContents);
        }
    }
    m_gonderim->hide();
    m_govde->addWidget(m_gonderim);
}

// saticiyiAc, verilen satıcıyı açar ve ötekileri kapatır.
void ProductListingsPanel::saticiyiAc(QWidget *govde)
{
    const bool acilacak = !govde->isVisible();
    for (int i = 0; i < m_saticiGovdeleri.size(); ++i) {
        QWidget *g = m_saticiGovdeleri[i];
        if (!g) continue;
        const bool ac = (g == govde) && acilacak;
        g->setVisible(ac);
        if (i < m_saticiOklari.size()) {
            if (auto *ok = static_cast<ChevronDugmesi *>(m_saticiOklari[i])) {
                ok->acikMi(ac);
            }
        }
    }
    emit yerlesimDegisti();
}

void ProductListingsPanel::temizle()
{
    m_saticiAdlari.clear();
    m_saticiGovdeleri.clear();
    m_saticiOklari.clear();
    m_varyantlar.clear();
    m_satirlar.clear();

    // GÖNDERİM TABLOSU VE BOŞ YAZI KORUNUYOR: ikisi de kalıcı, yalnız
    // aradaki satıcı/varyant bölümleri siliniyor.
    for (int i = m_govde->count() - 1; i >= 0; --i) {
        QLayoutItem *item = m_govde->itemAt(i);
        QWidget *w = item ? item->widget() : nullptr;
        if (!w || w == m_bos || w == m_gonderim || w == m_gonderimBaslik) {
            continue;
        }
        m_govde->takeAt(i);
        w->deleteLater();
    }
    m_gonderim->setRowCount(0);
}

void ProductListingsPanel::ciz(const QJsonObject &yanit)
{
    temizle();

    const QJsonArray saticilar = yanit["sellers"].toArray();
    const QJsonArray varyantlar = yanit["variants"].toArray();
    const QJsonArray isler = yanit["dispatches"].toArray();

    // VARYANT SAYISI ÜRÜNÜN KENDİSİNDEN GELİYOR, ilan satırlarından
    // türetilmiyor: ilanı olmayan varyant da sayılıyor, yoksa ekran
    // "bu varyant hiçbir yere gitmemiş" diyemez.
    const bool cokVaryant = varyantlar.size() > 1;

    int yer = m_govde->indexOf(m_gonderimBaslik);
    if (yer < 0) yer = 0;
    int sira = 0;

    for (const auto &sv : saticilar) {
        const QJsonObject s = sv.toObject();

        QString ad = s["target_name"].toString();
        if (ad.trimmed().isEmpty()) ad = s["target_partner_id"].toString();
        if (ad.trimmed().isEmpty()) {
            ad = QString::fromUtf8("Satıcı bağı kurulmamış ilanlar");
        }
        m_saticiAdlari.append(ad);

        auto *saticiBaslik = saticiBasligiKur(ad);
        m_govde->insertWidget(yer++, saticiBaslik);

        // SATICININ BÜTÜN İLANLARI TEK IZGARADA: kolonlar ancak aynı
        // ızgaradaysa hizalanıyor. Her satır kendi yatay düzeninde
        // dursaydı SKU'lar ve durumlar birbirini tutmazdı.
        auto *saticiGovde = new QWidget;
        saticiGovde->setObjectName("saticiGovde");
        auto *izgara = new QGridLayout(saticiGovde);
        izgara->setContentsMargins(10, 2, 10, 10);
        izgara->setHorizontalSpacing(8);
        izgara->setVerticalSpacing(4);
        // ARTAN YERİ YALNIZ İLAN BAŞLIĞI ALIYOR: öteki kolonlar
        // içeriği kadar.
        izgara->setColumnStretch(KolonIlanBasligi, 1);
        // KOLONLARIN TABAN GENİŞLİĞİ: başlık satırı ile değer satırları
        // aynı sayıya bakıyor, hiza o yüzden tutuyor.
        izgara->setColumnMinimumWidth(KolonTik, TikGenislik);
        izgara->setColumnMinimumWidth(KolonKanal, KanalGenislik);
        izgara->setColumnMinimumWidth(KolonIlanBasligi, 120);
        izgara->setColumnMinimumWidth(KolonSku, SkuGenislik);
        izgara->setColumnMinimumWidth(KolonStok, KutuGenislik + 8);
        izgara->setColumnMinimumWidth(KolonFiyat, KutuGenislik + 8);
        izgara->setColumnMinimumWidth(KolonDurum, DurumGenislik);
        izgara->setColumnMinimumWidth(KolonGuncelle, GuncelleGenislik);
        izgara->setColumnMinimumWidth(KolonIslem, IslemGenislik);
        m_govde->insertWidget(yer++, saticiGovde);

        int ig = 0;

        // SATICILAR KAPALI AÇILIYOR ve AYNI ANDA YALNIZ BİRİ AÇIK.
        //
        // İki satıcı × üç varyant × dört pazaryeri = tek üründe yirmi
        // dört satır. Hepsi açıkken ekran çarşafa dönüyor ve kullanıcı
        // hangi satıcıya baktığını kaybediyor.
        saticiGovde->hide();
        m_saticiGovdeleri.append(saticiGovde);
        if (auto *ok = static_cast<ChevronDugmesi *>(
                saticiBaslik->findChild<QAbstractButton *>("katlaOk"))) {
            m_saticiOklari.append(ok);
            connect(ok, &QAbstractButton::clicked, this,
                    [this, saticiGovde] { saticiyiAc(saticiGovde); });
        }

        const QJsonArray ilanlar = s["listings"].toArray();

        if (!cokVaryant) {
            // TEK VARYANTLI ÜRÜNDE VARYANT BAŞLIĞI YAZILMIYOR.
            // "Varyant 1" varyantsız üründe yalnız gürültü; stok ve
            // fiyat kutusu ürün satırında duruyor.
            kolonBasliklariKur(izgara, ig);
            ig += 2;   // başlık satırı + altındaki ince çizgi
            for (const auto &iv : ilanlar) {
                ilanSatiriKur(iv.toObject(),
                              s["target_partner_id"].toString(),
                              izgara, ig++, sira);
            }
            continue;
        }

        for (const auto &vv : varyantlar) {
            const QJsonObject v = vv.toObject();
            const QString variantId = v["id"].toString();

            // O VARYANTIN İLANLARI süzülüyor; hiç ilanı yoksa başlık
            // yazılmıyor — o varyantın o satıcıda işi yok.
            QJsonArray varyantIlanlari;
            for (const auto &iv : ilanlar) {
                if (iv.toObject()["variant_id"].toString() == variantId) {
                    varyantIlanlari.append(iv);
                }
            }
            if (varyantIlanlari.isEmpty()) continue;

            // SIRA: satıcı → VARYANT → sütun başlıkları → ilanlar.
            //
            // Başlıklar varyantın ALTINDA, üstünde değil: her varyantın
            // kendi tablosu var ve ikinci varyanta inildiğinde başlık
            // ekranın yukarısında kalmıyor.
            VaryantBolumu bolum = varyantBasligiKur(v, izgara, ig);
            ++ig;

            kolonBasliklariKur(izgara, ig);
            ig += 2;

            for (const auto &iv : varyantIlanlari) {
                const int ilkSira = sira;
                ilanSatiriKur(iv.toObject(),
                              s["target_partner_id"].toString(),
                              izgara, ig++, sira);
                bolum.satirlar.append(ilkSira);
            }

            // VARYANT KATLANIR: başlıktaki ok o varyantın satırlarını
            // gizliyor. Izgarada satırı tek hamlede saklayacak bir kap
            // olmadığı için hücreler tek tek gizleniyor.
            if (auto *ok = static_cast<ChevronDugmesi *>(
                    bolum.baslik->findChild<QAbstractButton *>("katlaOk"))) {
                ok->acikMi(true);
                const QVector<int> kapsam = bolum.satirlar;
                connect(ok, &QAbstractButton::clicked, this,
                        [this, ok, kapsam] {
                    const bool acik = ok->acik();
                    for (int i : kapsam) {
                        if (i < 0 || i >= m_satirlar.size()) continue;
                        for (QWidget *w : m_satirlar[i].pencereler) {
                            if (w) w->setVisible(!acik);
                        }
                    }
                    ok->acikMi(!acik);
                    emit yerlesimDegisti();
                });
            }

            m_varyantlar.append(bolum);
        }
    }

    // TİK DEĞİŞİNCE SAYAÇ TAZELENİYOR: "3/3 SEÇİLİ" yazısı tikle
    // birlikte hareket etmezse kullanıcı neyin gideceğini bilemez.
    for (const IlanSatiri &satir : m_satirlar) {
        if (!satir.tik) continue;
        connect(satir.tik, &QCheckBox::toggled, this,
                [this] { sayaclariTazele(); });
    }
    sayaclariTazele();

    gonderimleriCiz(isler);

    const bool bos = m_satirlar.isEmpty() && isler.isEmpty();
    m_bos->setVisible(bos);
}

QWidget *ProductListingsPanel::saticiBasligiKur(const QString &ad)
{
    // SATICI BAŞLIĞI KENDİ ZEMİNLİ BİR ŞERİT.
    //
    // Önce adın altına çizgi çekiliyordu; etiketin boyu yazıya tam
    // oturduğu için "j" ve "ğ" gibi alta sarkan harfler kesiliyordu.
    // Şerit hem o sorunu çözüyor hem kapalı satıcıyı listede ayırıyor.
    auto *kap = new QWidget;
    kap->setObjectName("saticiSerit");
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(10, 7, 12, 7);
    lay->setSpacing(10);

    auto *ok = new ChevronDugmesi(22);
    lay->addWidget(ok, 0, Qt::AlignVCenter);

    auto *etiket = new QLabel(ad);
    etiket->setObjectName("saticiBaslik");
    // ALTA SARKAN HARFLER İÇİN PAY: etiketin kendi boyu yazıya tam
    // oturuyor ve "Teknoloji"nin j'si kırpılıyordu.
    etiket->setMinimumHeight(etiket->fontMetrics().height() + 4);
    lay->addWidget(etiket, 0, Qt::AlignVCenter);
    lay->addStretch(1);
    return kap;
}

// kolonBasliklariKur, ilan ızgarasının başlık satırı.
//
// BAŞLIKLAR DA IZGARANIN KENDİ KOLONLARINDA: kaplayan tek bir pencere
// içinde dururken genişlikleri elle tutturmak gerekiyordu ve altındaki
// değerlerle hizası kayıyordu. Aynı ızgaraya konunca hiza kendiliğinden
// tutuyor.
void ProductListingsPanel::kolonBasliklariKur(QGridLayout *izgara,
                                              int izgaraSatiri)
{
    struct Baslik { QString ad; int kolon; Qt::Alignment hiza; };
    const QVector<Baslik> basliklar{
        { QString::fromUtf8("PAZARYERİ"),        KolonKanal,
          Qt::AlignCenter },
        { QString::fromUtf8("İLAN BAŞLIĞI"),     KolonIlanBasligi,
          Qt::AlignLeft | Qt::AlignVCenter },
        { QString::fromUtf8("SKU"),              KolonSku,
          Qt::AlignCenter },
        { QString::fromUtf8("STOK"),             KolonStok,
          Qt::AlignCenter },
        { QString::fromUtf8("FİYAT"),            KolonFiyat,
          Qt::AlignCenter },
        { QString::fromUtf8("PAZARYERİ DURUMU"), KolonDurum,
          Qt::AlignCenter },
        { QString::fromUtf8("GÜNCELLE"),         KolonGuncelle,
          Qt::AlignCenter },
        { QString::fromUtf8("İŞLEMLER"),         KolonIslem,
          Qt::AlignCenter },
    };

    izgara->setRowMinimumHeight(izgaraSatiri, 28);
    for (const Baslik &b : basliklar) {
        auto *e = new QLabel(b.ad);
        e->setObjectName("kolonBaslik");
        e->setAlignment(b.hiza);
        izgara->addWidget(e, izgaraSatiri, b.kolon, b.hiza);
    }

    // BAŞLIKLARIN ALTINA İNCE ÇİZGİ: başlık satırıyla değerler
    // arasında görsel bir ayrım yoksa ilk ilan satırı başlığın devamı
    // gibi okunuyor.
    auto *cizgi = new QFrame;
    cizgi->setObjectName("kolonCizgi");
    cizgi->setFrameShape(QFrame::HLine);
    cizgi->setFixedHeight(1);
    izgara->addWidget(cizgi, izgaraSatiri + 1, 0, 1, KolonSayisi);
}

VaryantBolumu ProductListingsPanel::varyantBasligiKur(
    const QJsonObject &varyant, QGridLayout *izgara, int izgaraSatiri)
{
    VaryantBolumu bolum;
    bolum.variantId = varyant["id"].toString();

    // ETİKET KULLANICININ YAZDIĞI (ADR-0049). Boşsa sıraya düşülüyor:
    // "Varyant 1" tek başına bir şey anlatmıyor ama hiç ad olmamasından
    // iyi.
    bolum.etiket = varyant["label"].toString().trimmed();
    if (bolum.etiket.isEmpty()) {
        bolum.etiket = QString::fromUtf8("Varyant %1")
                           .arg(varyant["position"].toInt());
    }

    izgara->setRowMinimumHeight(izgaraSatiri, 42);

    // ── Sol blok: ok + varyant adı ──
    //
    // TİK, PAZARYERİ, İLAN BAŞLIĞI ve SKU kolonlarını kaplıyor; o dört
    // kolonun altında varyant başlığında yazacak bir şey yok.
    bolum.baslik = new QWidget;
    bolum.baslik->setObjectName("varyantKap");
    auto *lay = new QHBoxLayout(bolum.baslik);
    lay->setContentsMargins(2, 3, 8, 3);
    lay->setSpacing(6);

    auto *ok = new ChevronDugmesi(20);
    lay->addWidget(ok, 0, Qt::AlignVCenter);

    auto *etiket = new QLabel(bolum.etiket);
    etiket->setObjectName("varyantBaslik");
    etiket->setMinimumHeight(etiket->fontMetrics().height() + 4);
    lay->addWidget(etiket, 0, Qt::AlignVCenter);
    lay->addStretch(1);

    bolum.sayac = new QLabel;
    bolum.sayac->setObjectName("sayac");
    lay->addWidget(bolum.sayac);

    izgara->addWidget(bolum.baslik, izgaraSatiri, KolonTik,
                      1, KolonStok - KolonTik);

    // ŞERİDİN ZEMİNİ YOK. Gri bir bant denendi; varyant satırını
    // tablodan koparıyor ve bölümü iki parçaya bölüyordu. Varyantı
    // ayıran şey adın kalınlığı ve okun girintisi.
    auto seritKabi = [](QWidget *icerik, int solSag) {
        auto *kap = new QWidget;
        kap->setObjectName("varyantKap");
        auto *lay = new QHBoxLayout(kap);
        lay->setContentsMargins(solSag, 3, solSag, 3);
        lay->setSpacing(0);
        lay->addStretch(1);
        if (icerik) lay->addWidget(icerik, 0, Qt::AlignVCenter);
        lay->addStretch(1);
        return kap;
    };

    // ── Stok ve fiyat: ALTINDAKİ SATIRLARLA AYNI KOLONDA ──
    //
    // Varyantın değeri, o varyantın ilanlarının stok/fiyat kutularının
    // tam üstünde duruyor. Kullanıcı neyi nereye yazdığını hizadan
    // görüyor.
    const QJsonValue stokDeger = varyant["stock"];
    bolum.stok = sayiKutusu(
        stokDeger.isUndefined() || stokDeger.isNull()
            ? QString()
            : QString::number(stokDeger.toInt()),
        true);
    bolum.stok->setPlaceholderText(QString::fromUtf8("stok"));
    izgara->addWidget(seritKabi(bolum.stok, 6), izgaraSatiri, KolonStok);

    bolum.fiyat = sayiKutusu(varyant["sale_price"].toString(), true);
    bolum.fiyat->setPlaceholderText(QString::fromUtf8("fiyat"));
    izgara->addWidget(seritKabi(bolum.fiyat, 6), izgaraSatiri, KolonFiyat);

    // ── Toplu Güncelle: GÜNCELLE KOLONUNDA ──
    //
    // Altındaki ilan satırlarının Güncelle düğmeleriyle AYNI SÜTUN,
    // AYNI ÖLÇÜ. Kullanıcı "bu düğme şunların toplusu" ilişkisini
    // hizadan okuyor.
    bolum.topluBtn = new QPushButton(QString::fromUtf8("Toplu Güncelle"));
    bolum.topluBtn->setObjectName("topluBtn");
    bolum.topluBtn->setCursor(Qt::PointingHandCursor);
    bolum.topluBtn->setFixedSize(GuncelleGenislik, KutuYukseklik);
    bolum.topluBtn->setToolTip(QString::fromUtf8(
        "Yandaki stok ve fiyatı YALNIZ bu varyantın tikli ilanlarına "
        "yazar."));
    izgara->addWidget(seritKabi(nullptr, 2), izgaraSatiri, KolonDurum);
    izgara->addWidget(seritKabi(bolum.topluBtn, 2), izgaraSatiri,
                      KolonGuncelle);
    izgara->addWidget(seritKabi(nullptr, 2), izgaraSatiri, KolonIslem);

    // TOPLU GÜNCELLE YALNIZ BU VARYANTIN TİKLİ SATIRLARINA YAZIYOR.
    connect(bolum.topluBtn, &QPushButton::clicked, this,
            [this, variantId = bolum.variantId] {
        QStringList secili;
        QString stok, fiyat;
        for (const VaryantBolumu &b : m_varyantlar) {
            if (b.variantId != variantId) continue;
            stok = b.stok->text().trimmed();
            fiyat = b.fiyat->text().trimmed();
            for (int i : b.satirlar) {
                if (i < 0 || i >= m_satirlar.size()) continue;
                const IlanSatiri &s = m_satirlar[i];
                if (s.tik && s.tik->isChecked()) {
                    secili << s.publicationId;
                }
            }
        }
        // TİKSİZKEN SUNUCUYA GİDİLMİYOR: yazılacak bir şey yok.
        if (secili.isEmpty()) return;
        topluGuncelle(stok, fiyat);
        emit topluGuncellemeIstendi(secili, stok, fiyat);
    });

    return bolum;
}

void ProductListingsPanel::ilanSatiriKur(const QJsonObject &ilan,
                                         const QString &sellerId,
                                         QGridLayout *izgara,
                                         int izgaraSatiri, int &sira)
{
    IlanSatiri satir;
    satir.publicationId = ilan["id"].toString();
    satir.sellerId = sellerId;
    satir.variantId = ilan["variant_id"].toString();
    satir.channel = ilan["channel"].toString();
    satir.hamStatu = ilan["external_status"].toString();

    for (const auto &a : ilan["allowed_actions"].toArray()) {
        satir.acikIsler << a.toString();
    }
    for (const auto &b : ilan["blocked_actions"].toArray()) {
        const QJsonObject o = b.toObject();
        satir.kapaliSebepler.insert(o["action"].toString(),
                                    o["reason"].toString());
    }

    // STOK VE FİYAT YAZILABİLİR Mİ: izin matrisi söylüyor. Onay
    // sürecindeki ilanda pazaryeri stok kabul etmiyor; kutuyu açık
    // bırakmak kullanıcıyı reddedilecek bir işe yollamak olurdu.
    const bool stokAcik = satir.acikIsler.contains("stok");
    const bool fiyatAcik = satir.acikIsler.contains("fiyat");

    // IZGARA SATIRINA TABAN BOY: hücrelerin en yükseği satırı
    // belirliyordu ve etiketler kutulardan kısa olduğu için satırlar
    // birbirine giriyordu.
    izgara->setRowMinimumHeight(izgaraSatiri, SatirBoyu);

    // HÜCRELER KOLONUNA GÖRE ORTALANIYOR; yalnız ilan başlığı sola
    // yaslı, çünkü uzun bir yazı ve ortalanınca satır satır farklı
    // yerden başlıyor.
    auto koy = [&](QWidget *w, int kolon,
                   Qt::Alignment hiza = Qt::AlignCenter) {
        izgara->addWidget(w, izgaraSatiri, kolon, hiza);
        satir.pencereler.append(w);
    };

    // TİK KAPALI BAŞLIYOR.
    //
    // Toplu Güncelle tikli satırlara YAZIYOR. Hepsi tikli açılırsa
    // kullanıcı düğmeye bastığı anda dokunmak istemediği ilanlara da
    // yazmış oluyor. Neyin gideceğini kullanıcı seçiyor.
    satir.tik = new TikKutusu(TikGenislik);
    satir.tik->setChecked(false);
    koy(satir.tik, KolonTik);

    auto *kanal = kanalRozeti(satir.channel);
    kanal->setMinimumWidth(KanalGenislik - 16);
    koy(kanal, KolonKanal);

    // İLAN BAŞLIĞI PAZARYERİNİN KENDİSİNİN: boşsa henüz okunmamış
    // demek, o zaman çizgi görünüyor.
    const QString ilanBasligi = ilan["listing_title"].toString();
    auto *baslik = new KirpilanEtiket(
        ilanBasligi.trimmed().isEmpty() ? QString::fromUtf8("—")
                                        : ilanBasligi);
    baslik->setObjectName("ilanBasligi");
    baslik->setToolTip(ilanBasligi.trimmed().isEmpty()
        ? QString::fromUtf8("Pazaryerinin kendi başlığı henüz okunmadı.")
        : QString::fromUtf8("Pazaryerinin kendi başlığı:\n%1")
              .arg(ilanBasligi));
    koy(baslik, KolonIlanBasligi, Qt::AlignLeft | Qt::AlignVCenter);

    // SKU: pazaryerindeki kod; yoksa bizim gönderdiğimiz barkod.
    QString kod = ilan["merchant_sku"].toString();
    if (kod.trimmed().isEmpty()) kod = ilan["external_id"].toString();
    if (kod.trimmed().isEmpty()) kod = ilan["barcode"].toString();
    auto *sku = new KirpilanEtiket(kod);
    sku->setObjectName("sku");
    sku->setMinimumWidth(SkuGenislik - 20);
    sku->setMaximumWidth(SkuGenislik);
    sku->setToolTip(kod);
    koy(sku, KolonSku);

    const QJsonValue stokDeger = ilan["stock"];
    satir.stok = sayiKutusu(
        stokDeger.isUndefined() || stokDeger.isNull()
            ? QString()
            : QString::number(stokDeger.toInt()),
        stokAcik);
    koy(satir.stok, KolonStok);

    satir.fiyat = sayiKutusu(ilan["sale_price"].toString(), fiyatAcik);
    koy(satir.fiyat, KolonFiyat);

    // HAM STATÜ OLDUĞU GİBİ (ADR-0054 §1): çevrilirse kullanıcı
    // pazaryeri panelinde aynı kelimeyi bulamıyor.
    auto *durum = new QLabel(
        satir.hamStatu.trimmed().isEmpty()
            ? QString::fromUtf8("Durum henüz okunmadı")
            : satir.hamStatu);
    // ROZETİN RENGİ İZİN MATRİSİNDEN, pazaryeri adından değil: iş
    // yapılabiliyorsa yeşil, hiçbir iş açık değilse amber. Beşinci
    // pazaryeri eklendiğinde bu satır değişmiyor.
    durum->setObjectName(satir.acikIsler.isEmpty() ? "durumBekler"
                                                   : "durumAcik");
    durum->setAlignment(Qt::AlignCenter);
    durum->setMinimumWidth(DurumGenislik - 24);
    if (!ilan["last_error"].toString().trimmed().isEmpty()) {
        durum->setToolTip(ilan["last_error"].toString());
    }
    koy(durum, KolonDurum);

    satir.guncelleBtn = new QPushButton(QString::fromUtf8("Güncelle"));
    satir.guncelleBtn->setObjectName("guncelleBtn");
    satir.guncelleBtn->setCursor(Qt::PointingHandCursor);
    satir.guncelleBtn->setFixedSize(GuncelleGenislik, KutuYukseklik);
    // STOK DA FİYAT DA KAPALIYSA GÜNCELLEMENİN ANLAMI YOK.
    satir.guncelleBtn->setEnabled(stokAcik || fiyatAcik);
    if (!satir.guncelleBtn->isEnabled()) {
        QString sebep = satir.kapaliSebepler.value("stok");
        if (sebep.trimmed().isEmpty()) {
            sebep = satir.kapaliSebepler.value("fiyat");
        }
        if (sebep.trimmed().isEmpty()) {
            sebep = QString::fromUtf8(
                "Pazaryeri bu durumda stok ve fiyat güncellemesi "
                "kabul etmiyor.");
        }
        satir.guncelleBtn->setToolTip(sebep);
    }
    koy(satir.guncelleBtn, KolonGuncelle);

    satir.islemlerBtn = new QPushButton(QString::fromUtf8("İşlemler ▾"));
    satir.islemlerBtn->setObjectName("tabloIslemBtn");
    satir.islemlerBtn->setCursor(Qt::PointingHandCursor);
    satir.islemlerBtn->setFixedSize(IslemGenislik, KutuYukseklik);
    koy(satir.islemlerBtn, KolonIslem);

    const QString pubId = satir.publicationId;
    const int benimSiram = sira;

    connect(satir.guncelleBtn, &QPushButton::clicked, this,
            [this, pubId, benimSiram] {
        // SATIR GÜNCELLE YALNIZ O SATIRI YAZIYOR: ana kutuya ve öteki
        // satırlara dokunmuyor (ezme yasağı).
        if (benimSiram < 0 || benimSiram >= m_satirlar.size()) return;
        const IlanSatiri &s = m_satirlar[benimSiram];
        emit ilanGuncellenmekIstendi(pubId, s.stok->text().trimmed(),
                                     s.fiyat->text().trimmed());
    });

    // İŞLEMLER MENÜSÜ İZİN MATRİSİNDEN ÇİZİLİYOR (ADR-0054 §3):
    // ekranda pazaryeri adına bakan tek bir koşul yok.
    connect(satir.islemlerBtn, &QPushButton::clicked, this,
            [this, pubId, benimSiram] {
        if (benimSiram < 0 || benimSiram >= m_satirlar.size()) return;
        const IlanSatiri &s = m_satirlar[benimSiram];

        auto *menu = new QMenu(s.islemlerBtn);
        // MENÜ PENCERESİ SAYDAM VE ÇERÇEVESİZ: biçim sayfasındaki
        // yuvarlak köşe yalnız menünün ÇİZİMİNİ yuvarlatıyor;
        // pencerenin kendisi kare kaldığı için köşelerde gri
        // üçgenler görünüyordu.
        menu->setWindowFlag(Qt::FramelessWindowHint, true);
        menu->setWindowFlag(Qt::NoDropShadowWindowHint, true);
        menu->setAttribute(Qt::WA_TranslucentBackground, true);

        // STOK VE FİYAT MENÜDE YOK: ikisinin kendi kutusu ve kendi
        // düğmesi var, menüde tekrar etmenin anlamı yok.
        for (const QString &is : s.acikIsler) {
            if (is == "stok" || is == "fiyat") continue;
            QAction *a = menu->addAction(islemEtiketi(is));
            connect(a, &QAction::triggered, this, [this, pubId, is] {
                emit ilanIslemiIstendi(pubId, is);
            });
        }
        // KAPALI İŞ DE GÖRÜNÜYOR, pasif ve SEBEBİYLE. Gizlenirse
        // kullanıcı o işin var olduğunu hiç bilmiyor.
        for (auto it = s.kapaliSebepler.constBegin();
             it != s.kapaliSebepler.constEnd(); ++it) {
            if (it.key() == "stok" || it.key() == "fiyat") continue;
            QAction *a = menu->addAction(islemEtiketi(it.key()));
            a->setEnabled(false);
            a->setToolTip(it.value());
        }
        if (menu->isEmpty()) {
            QAction *a = menu->addAction(QString::fromUtf8(
                "Bu durumda yapılabilecek işlem yok"));
            a->setEnabled(false);
        }
        menu->popup(s.islemlerBtn->mapToGlobal(
            QPoint(0, s.islemlerBtn->height())));
    });

    m_satirlar.append(satir);
    ++sira;
}

void ProductListingsPanel::sayaclariTazele()
{
    for (const VaryantBolumu &b : m_varyantlar) {
        if (!b.sayac) continue;
        int tikli = 0;
        for (int i : b.satirlar) {
            if (i < 0 || i >= m_satirlar.size()) continue;
            if (m_satirlar[i].tik && m_satirlar[i].tik->isChecked()) {
                ++tikli;
            }
        }
        b.sayac->setText(QString::fromUtf8("%1/%2 SEÇİLİ")
                             .arg(tikli).arg(b.satirlar.size()));
    }
}

void ProductListingsPanel::topluGuncelle(const QString &stok,
                                         const QString &fiyat)
{
    for (const IlanSatiri &s : m_satirlar) {
        if (!s.tik || !s.tik->isChecked()) {
            // TİKSİZ SATIR HİÇ DEĞİŞMİYOR — ezme yasağı.
            continue;
        }
        // BOŞ DEĞER YAZILMIYOR: kullanıcı yalnız stoğu doldurduysa
        // fiyat kutusu eski değeriyle kalıyor, sıfırlanmıyor.
        if (!stok.isEmpty() && s.stok->isEnabled()) {
            s.stok->setText(stok);
        }
        if (!fiyat.isEmpty() && s.fiyat->isEnabled()) {
            s.fiyat->setText(fiyat);
        }
    }
}

void ProductListingsPanel::gonderimleriCiz(const QJsonArray &isler)
{
    m_gonderim->setRowCount(isler.size());
    for (int satir = 0; satir < isler.size(); ++satir) {
        const QJsonObject is = isler[satir].toObject();

        m_gonderim->setItem(satir, 0,
            metinHucresi(is["channel"].toString()));

        QString ad = is["target_name"].toString();
        if (ad.trimmed().isEmpty()) ad = is["target_partner_id"].toString();
        m_gonderim->setItem(satir, 1, metinHucresi(ad));

        m_gonderim->setItem(satir, 2,
            metinHucresi(durumEtiketi(is["status"].toString())));
        m_gonderim->setItem(satir, 3,
            metinHucresi(QString::number(is["attempt_count"].toInt())));

        // REDDEDİLEN HEDEFİN SEBEBİ PAZARYERİNİN KENDİ METNİYLE
        // (ADR-0054 §4). Hiçbir pazaryeri hata kodu vermiyor.
        auto *sebep = metinHucresi(is["last_error"].toString());
        sebep->setToolTip(is["last_error"].toString());
        m_gonderim->setItem(satir, 4, sebep);
    }

    const bool var = !isler.isEmpty();
    m_gonderim->setVisible(var);
    m_gonderimBaslik->setVisible(var);
    if (var) m_gonderim->resizeRowsToContents();
}
