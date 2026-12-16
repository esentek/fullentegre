// ROL:     DRIVING ADAPTER
//          Tekil Ürün Ekle / Ürünü Güncelle formu.
// KALIP:   -

#include "producteditform.h"

#include "categorymatchsummary.h"

#include "apiclient.h"
#include "amblem.h"
#include "tikkutusu.h"
#include "categorydropdown.h"
#include "categorypickerdialog.h"
#include "infopopup.h"
#include "dialogs.h"
#include "itempickerdialog.h"

#include <QSharedPointer>
#include <QCheckBox>
#include <QColor>
#include <QToolButton>
#include <QComboBox>
#include <QDragEnterEvent>
#include <QDropEvent>
#include <QFileDialog>
#include <QFileInfo>
#include <QFrame>
#include <QGridLayout>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLayout>
#include <QLineEdit>
#include <QListView>
#include <QMimeData>
#include <QMouseEvent>
#include <QPointer>
#include <QPushButton>
#include <QStackedWidget>
#include <QApplication>
#include <QIcon>
#include <QPainter>
#include <QPolygonF>
#include <QScrollArea>
#include <QStyle>
#include <QTableWidget>
#include <QTextEdit>
#include <QUrl>
#include <QVBoxLayout>

#include <functional>

namespace {

// kEnFazlaGorsel, bir ürüne eklenebilecek görsel sayısı.
//
// Pazaryerlerinin ortak alt sınırı bu; daha fazlasını kabul edip
// gönderirken elemek kullanıcıyı şaşırtırdı.
constexpr int kEnFazlaGorsel = 10;

// Kanal satırının kolon genişlikleri.
//
// AÇIKÇA VERİLİYOR, içeriğe göre değil: satırlar ayrı pencereler ve
// içeriğe göre ölçülen kolonlar satırdan satıra kayıyordu. Aynı
// genişlikler başlık satırında da kullanılıyor; kolonlar bu yüzden
// hizalı duruyor.
constexpr int kKanalAdGenislik   = 128;
constexpr int kKanalBarkodGen    = 150;
constexpr int kKanalSkuGen       = 140;
constexpr int kKanalFiyatGen     = 104;
constexpr int kKanalStokGen      = 84;
constexpr int kKanalKdvGen       = 74;
constexpr int kKanalDugmeGen     = 116;

// ⓘ YUVASI HER HÜCREDE AÇIK DURUYOR, simge görünmezken bile.
//
// Simge yerleşimden çıkınca o hücre daralıyor ve satırın ondan
// sonraki bütün kolonları sola kayıyordu: iki satır yan yana
// hizalanmıyor, başlık da hiçbir satıra oturmuyordu. Yuva sabit;
// içindeki simge yalnız görünür ya da görünmez oluyor.
// kOzellikKolonSayisi, pazaryeri özniteliklerinin kolon sayısı.
constexpr int kOzellikKolonSayisi = 4;

constexpr int kAlanBilgiGen      = 18;
constexpr int kAlanBilgiBosluk   = 4;

// Kolonlar arası, satır kenarları ve satırlar arası boşluk. BAŞLIK
// SATIRI DA AYNI DEĞERLERİ KULLANIYOR; ayrı yazıldığı sürece başlık
// kutuların üstüne hiç oturmuyordu.
constexpr int kKanalKolonBosluk  = 12;
constexpr int kKanalKenarBosluk  = 14;
constexpr int kKanalSatirBosluk  = 10;

// kanalHucreGen, bir kolonun TOPLAM genişliği: kutu + ⓘ yuvası.
constexpr int kanalHucreGen(int kutuGen)
{
    return kutuGen + kAlanBilgiBosluk + kAlanBilgiGen;
}

// kanalAlanlari, kanal satırındaki alanların sırası ve genişliği.
struct KanalAlanTanimi {
    const char *anahtar;
    const char *baslik;
    int genislik;
};

// Pazaryeri durumu kolonunun genişliği. Başlık satırı da satır da
// aynı sayıya bakıyor; biri değişince öteki kayıyor.
constexpr int kKanalDurumGen = 118;

const KanalAlanTanimi kKanalAlanlari[] = {
    {"barcode",      "BARKOD",      kKanalBarkodGen},
    {"merchant_sku", "SATICI KODU", kKanalSkuGen},
    {"list_price",   "İNDİRİMSİZ",  kKanalFiyatGen},
    {"sale_price",   "İNDİRİMLİ",   kKanalFiyatGen},
    {"stock",        "STOK",        kKanalStokGen},
    {"vat_rate",     "KDV",         kKanalKdvGen},
};

// alanAdi, bir kanal alanının kullanıcıya görünen adı.
QString alanAdi(const QString &anahtar)
{
    for (const auto &t : kKanalAlanlari) {
        if (anahtar == QLatin1String(t.anahtar)) {
            return QString::fromUtf8(t.baslik);
        }
    }
    return anahtar;
}

// kanalRengiTuret, kanal kaydı renk taşımıyorsa kanal KODUNDAN bir renk
// üretir.
//
// KODDA KANAL ADI GEÇMİYOR: renk kodun kendisinden hesaplanıyor, listede
// yazılı bir eşleme yok. Beşinci kanal bağlandığında bu kod değişmiyor.
// Doygunluk ve parlaklık sabit; böylece hangi kanal olursa olsun yazı
// beyaz zeminde okunur kalıyor.
QString kanalRengiTuret(const QString &kod)
{
    uint h = 2166136261u;
    for (QChar c : kod) {
        h ^= static_cast<uint>(c.unicode());
        h *= 16777619u;
    }
    const int ton = static_cast<int>(h % 360u);
    return QColor::fromHsv(ton, 170, 170).name();
}

// AkisYerlesimi, satıra sığmayan parçayı alt satıra indiren yerleşim.
//
// Qt'nin hazır akış yerleşimi yok. Etiket çipleri ve görsel küçükleri
// sayısı önceden bilinmeyen parçalar; QHBoxLayout'ta tek satıra dizilip
// kartı yana taşırıyorlardı.
class AkisYerlesimi : public QLayout
{
public:
    explicit AkisYerlesimi(QWidget *ebeveyn, int bosluk = 8)
        : QLayout(ebeveyn), m_bosluk(bosluk)
    {
        setContentsMargins(0, 0, 0, 0);
    }

    ~AkisYerlesimi() override
    {
        QLayoutItem *p = nullptr;
        while ((p = takeAt(0)) != nullptr) delete p;
    }

    void addItem(QLayoutItem *parca) override { m_parcalar.append(parca); }
    int count() const override { return m_parcalar.size(); }
    QLayoutItem *itemAt(int i) const override { return m_parcalar.value(i); }

    QLayoutItem *takeAt(int i) override
    {
        if (i < 0 || i >= m_parcalar.size()) return nullptr;
        return m_parcalar.takeAt(i);
    }

    Qt::Orientations expandingDirections() const override { return {}; }
    bool hasHeightForWidth() const override { return true; }

    int heightForWidth(int genislik) const override
    {
        return yerlestir(QRect(0, 0, genislik, 0), true);
    }

    void setGeometry(const QRect &alan) override
    {
        QLayout::setGeometry(alan);
        const int gereken = yerlestir(alan, false);
        // KABIN YÜKSEKLİĞİ BURADAN VERİLİYOR. Dikey yerleşim akış
        // yerleşiminin heightForWidth'ini sormuyor; kap içeriğinden
        // alçak kalıyor ve alt satır (vitrin rozeti, Sil düğmesi)
        // kırpılıyordu.
        if (QWidget *kap = parentWidget()) {
            if (kap->minimumHeight() != gereken) {
                kap->setMinimumHeight(gereken);
            }
        }
    }

    QSize sizeHint() const override { return minimumSize(); }

    QSize minimumSize() const override
    {
        QSize s;
        for (auto *p : m_parcalar) s = s.expandedTo(p->minimumSize());
        return s;
    }

private:
    // yerlestir, parçaları yerleştirir; yalnizOlc=true ise yalnız
    // gereken yüksekliği hesaplar.
    int yerlestir(const QRect &alan, bool yalnizOlc) const
    {
        int x = alan.x();
        int y = alan.y();
        int satirYuksekligi = 0;

        for (auto *p : m_parcalar) {
            const QSize b = p->sizeHint();
            if (x + b.width() > alan.right() + 1 && satirYuksekligi > 0) {
                x = alan.x();
                y += satirYuksekligi + m_bosluk;
                satirYuksekligi = 0;
            }
            if (!yalnizOlc) p->setGeometry(QRect(QPoint(x, y), b));
            x += b.width() + m_bosluk;
            satirYuksekligi = qMax(satirYuksekligi, b.height());
        }
        return y + satirYuksekligi - alan.y();
    }

    QList<QLayoutItem *> m_parcalar;
    int m_bosluk;
};

// BirakAlani, görsellerin sürüklenip bırakıldığı kesik çerçeveli kutu.
//
// SİNYAL YOK, std::function VAR: Q_OBJECT'li bir sınıfı .cpp içinde
// tanımlamak moc dosyasını elle dahil etmeyi gerektiriyor. Tek bir
// geri çağrım için bu yük gereksiz.
class BirakAlani : public QFrame
{
public:
    explicit BirakAlani(QWidget *ebeveyn = nullptr) : QFrame(ebeveyn)
    {
        setAcceptDrops(true);
        setCursor(Qt::PointingHandCursor);
    }

    std::function<void(const QStringList &)> dosyalarGeldi;
    std::function<void()> tiklandi;

protected:
    void dragEnterEvent(QDragEnterEvent *olay) override
    {
        if (olay->mimeData()->hasUrls()) olay->acceptProposedAction();
    }

    void dropEvent(QDropEvent *olay) override
    {
        QStringList yollar;
        for (const QUrl &u : olay->mimeData()->urls()) {
            if (u.isLocalFile()) yollar.append(u.toLocalFile());
        }
        if (!yollar.isEmpty() && dosyalarGeldi) dosyalarGeldi(yollar);
        olay->acceptProposedAction();
    }

    void mouseReleaseEvent(QMouseEvent *olay) override
    {
        if (olay->button() == Qt::LeftButton && tiklandi) tiklandi();
        QFrame::mouseReleaseEvent(olay);
    }
};

// alanKutusu, "etiket üstte, alan altta" ikilisini tek parça yapar.
//
// ETİKET SABİT YÜKSEKLİKTE: artan dikey yeri etiketlerin paylaşması,
// alanları birbirinden koparıp kartın ortasında asılı bırakıyordu.
QWidget *alanKutusu(const QString &etiket, QWidget *alan)
{
    auto *kap = new QWidget;
    auto *lay = new QVBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(6);

    auto *e = new QLabel(etiket);
    e->setObjectName("alanEtiket");
    e->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(e);
    lay->addWidget(alan);
    return kap;
}

// kart, bölüm kartını ve içine dikey yerleşimini kurar.
// kChevronBoyut, katlama okunun kenar uzunluğu.
constexpr int kChevronBoyut = 14;

// kBilgiSimgeBoyut, ⓘ simgesinin kenar uzunluğu.
// kOnaySuresi, yeşil onayın ekranda kaldığı süre.
//
// SAYFA HEMEN DEĞİŞMİYOR: onay görünmeden liste açılıyordu ve
// kullanıcı kaydın olup olmadığını anlayamıyordu.
constexpr int kOnaySuresi = 900;

constexpr int kBilgiSimgeBoyut = 16;

// bilgiSimgesi, ⓘ işaretini ÇİZER.
//
// "ⓘ" KARAKTERİ KULLANILMIYOR: o karakter her fontta yok; yüklü
// değilse Qt yerine boş kare koyuyor, varsa da halkanın kalınlığı
// fonttan fonta değişiyordu. Çizim her kurulumda aynı duruyor.
//
// İKİ TON: alanın değeri kanal kuralı yüzünden DEĞİŞTİYSE kehribar,
// yalnız kural anlatılıyorsa soluk mavi. Renk "buraya bakmam gerekir
// mi" sorusunu simgeye tıklamadan cevaplıyor.
QPixmap bilgiSimgesi(bool vurgulu)
{
    const qreal oran = qApp ? qApp->devicePixelRatio() : 1.0;
    QPixmap resim(QSize(kBilgiSimgeBoyut, kBilgiSimgeBoyut) * oran);
    resim.setDevicePixelRatio(oran);
    resim.fill(Qt::transparent);

    QPainter boya(&resim);
    boya.setRenderHint(QPainter::Antialiasing, true);

    // DOLGUN DAİRE, İÇİNDE BEYAZ "i".
    //
    // Önce soluk zeminli ince bir halka çiziyorduk: on altı pikselde
    // halka kayboluyor, içindeki harf gri zeminde seçilmiyordu —
    // boyanmış bir yuvarlak gibi duruyordu. Dolgun daire bu boyutta
    // hem okunuyor hem de ekranın geri kalanıyla aynı dilde konuşuyor.
    //
    // ÜST KENARDA AÇIK, ALT KENARDA KOYU TON: düz tek renk daire
    // yapışkan bir nokta gibi duruyor; ince degrade ona hacim
    // veriyor. Renk yalnız iki değer taşıyor, süs değil.
    const QColor ust(vurgulu ? "#FBBF24" : "#60A5FA");
    const QColor alt(vurgulu ? "#D97706" : "#2563EB");

    const qreal kenar = 0.0;
    const QRectF daire(kenar, kenar, kBilgiSimgeBoyut - 2 * kenar,
                       kBilgiSimgeBoyut - 2 * kenar);

    QLinearGradient gecis(daire.topLeft(), daire.bottomLeft());
    gecis.setColorAt(0.0, ust);
    gecis.setColorAt(1.0, alt);

    boya.setPen(Qt::NoPen);
    boya.setBrush(gecis);
    boya.drawEllipse(daire);

    // "i" ÇİZGİYLE: nokta ayrı, gövde ayrı. Yazı karakteri
    // kullanılsaydı her fontta başka bir kalınlıkta çıkardı.
    const qreal orta = kBilgiSimgeBoyut / 2.0;
    boya.setBrush(Qt::white);
    boya.drawEllipse(QPointF(orta, kBilgiSimgeBoyut * 0.29), 1.05, 1.05);

    QPen kalem(Qt::white, 1.9, Qt::SolidLine, Qt::RoundCap);
    boya.setPen(kalem);
    boya.drawLine(QPointF(orta, kBilgiSimgeBoyut * 0.45),
                  QPointF(orta, kBilgiSimgeBoyut * 0.76));
    boya.end();
    return resim;
}

// chevronIkonu, katlama okunu ÇİZER.
//
// Yazı karakteri kullanılmıyor: "⌄" karakterinin mürekkebi em
// kutusunun alt yarısında durduğu için ok başlığın altına kayıyor ve
// ucu yazıyla hizalanmıyordu. Çizim kutunun tam ortasına oturuyor,
// hangi font yüklü olursa olsun aynı duruyor.
QIcon chevronIkonu(bool asagi)
{
    const qreal oran = qApp ? qApp->devicePixelRatio() : 1.0;
    QPixmap resim(QSize(kChevronBoyut, kChevronBoyut) * oran);
    resim.setDevicePixelRatio(oran);
    resim.fill(Qt::transparent);

    QPainter boya(&resim);
    boya.setRenderHint(QPainter::Antialiasing, true);
    QPen kalem(QColor("#64748B"));
    kalem.setWidthF(1.6);
    kalem.setCapStyle(Qt::RoundCap);
    kalem.setJoinStyle(Qt::RoundJoin);
    boya.setPen(kalem);

    // ORTA NOKTA KUTUNUN MERKEZİ: okun ucu tam ortada duruyor, böylece
    // yanındaki başlığın ortasıyla aynı çizgiye geliyor.
    const qreal orta = kChevronBoyut / 2.0;
    const qreal yari = 3.2;   // ucun merkezden sapması
    const qreal kanat = 3.6;  // kanatların yatay açıklığı
    if (asagi) {
        boya.drawPolyline(QPolygonF({
            QPointF(orta - kanat, orta - yari / 2),
            QPointF(orta, orta + yari / 2),
            QPointF(orta + kanat, orta - yari / 2)}));
    } else {
        boya.drawPolyline(QPolygonF({
            QPointF(orta - yari / 2, orta - kanat),
            QPointF(orta + yari / 2, orta),
            QPointF(orta - yari / 2, orta + kanat)}));
    }
    boya.end();
    return QIcon(resim);
}

// kartKur, bir bölüm kartı kurar.
//
// HER BÖLÜMÜN KENDİ ZEMİNİ VAR (tur parametresi). Dört kart aynı beyaz
// zeminde dururken sayfa tek bir uzun form gibi okunuyordu; bölümün
// nerede bitip nerede başladığı ancak başlık okunarak anlaşılıyordu.
//
// BAŞLIKTAN KATLANIYOR: ok işaretine basılınca gövde kapanıyor. Dört
// bölüm birden açıkken sayfa ekranın üç boyu oluyor.
QWidget *kartKur(const QString &baslik, QVBoxLayout **icLay,
                 QWidget **ustSatirKap, const QString &tur = QString())
{
    auto *kart = new QWidget;
    kart->setObjectName(tur.isEmpty() ? QStringLiteral("kart") : tur);
    kart->setAttribute(Qt::WA_StyledBackground, true);
    auto *kLay = new QVBoxLayout(kart);
    // SIKI YERLEŞİM: kutular ve boşluklar küçük tutuluyor. Önceki
    // ölçülerde dört kart ekranı iki boy aşıyordu ve kullanıcı aynı
    // bilgiyi görmek için sürekli kaydırıyordu.
    kLay->setContentsMargins(18, 14, 18, 16);
    kLay->setSpacing(10);

    auto *ust = new QWidget;
    auto *uLay = new QHBoxLayout(ust);
    uLay->setContentsMargins(0, 0, 0, 0);
    uLay->setSpacing(10);

    // OK YAZIYLA DEĞİL, ÇİZİLEREK.
    //
    // "⌄" karakterinin mürekkebi em kutusunun ALT yarısında duruyor:
    // düğme dikeyde ortalansa bile ok başlığın altında kalıyor ve
    // ucu yazıyla hizalanmıyordu. Çizilen chevron piksel piksel
    // ortalı ve fonta da bağlı değil — fontta o karakter yoksa kutu
    // çıkmıyor.
    auto *katla = new QToolButton;
    katla->setObjectName("katlaBtn");
    katla->setCheckable(true);
    katla->setChecked(true);
    katla->setIcon(chevronIkonu(true));
    katla->setIconSize(QSize(kChevronBoyut, kChevronBoyut));
    katla->setCursor(Qt::PointingHandCursor);
    katla->setToolTip(QString::fromUtf8("Bölümü kapat/aç"));
    uLay->addWidget(katla, 0, Qt::AlignVCenter);

    auto *b = new QLabel(baslik);
    b->setObjectName("kartBaslik");
    b->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    uLay->addWidget(b, 0, Qt::AlignVCenter);
    uLay->addStretch();

    kLay->addWidget(ust);

    // Gövde ayrı bir kapta: katlama başlığı yerinde bırakıp yalnız
    // gövdeyi gizliyor.
    auto *govde = new QWidget;
    auto *gLay = new QVBoxLayout(govde);
    gLay->setContentsMargins(0, 0, 0, 0);
    gLay->setSpacing(10);
    kLay->addWidget(govde);

    QObject::connect(katla, &QToolButton::toggled, govde,
                     [katla, govde](bool acik) {
        govde->setVisible(acik);
        katla->setIcon(chevronIkonu(acik));
    });

    *icLay = gLay;
    *ustSatirKap = ust;
    return kart;
}

// kanalTonu, kanal rengini beyaza karıştırıp soluk bir zemin üretir.
//
// ZEMİN VERİDEN GELİYOR: her pazaryeri kendi renginde açılıyor, renk
// listede o pazaryeri için gelen değer. Ton sabit bir orandan
// hesaplanıyor; pazaryeri başına elle renk yazılmıyor, beşincisi
// eklendiğinde kod değişmiyor.
QString kanalTonu(const QString &renk, int yuzde)
{
    QColor c(renk);
    if (!c.isValid()) return QStringLiteral("#FFFFFF");
    const double p = qBound(0, yuzde, 100) / 100.0;
    const int r = int(255 + (c.red() - 255) * p);
    const int g = int(255 + (c.green() - 255) * p);
    const int b = int(255 + (c.blue() - 255) * p);
    return QColor(r, g, b).name();
}

// altKutuKur, pazaryeri kutusunun İÇİNDEKİ çerçeveli bölüm.
//
// ÇERÇEVE GEREKLİ: pazaryeri kutusu açıldığında içinde kategori,
// öznitelikler ve satıcılar art arda diziliyordu ve nerede birinin
// bitip ötekinin başladığı görünmüyordu.
QWidget *altKutuKur(const QString &baslik, QVBoxLayout **icLay)
{
    auto *kutu = new QWidget;
    kutu->setObjectName("altKutu");
    kutu->setAttribute(Qt::WA_StyledBackground, true);

    auto *lay = new QVBoxLayout(kutu);
    lay->setContentsMargins(14, 12, 14, 14);
    lay->setSpacing(10);

    auto *b = new QLabel(baslik);
    b->setObjectName("kartBaslik");
    b->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(b);

    *icLay = lay;
    return kutu;
}

// kucukGiris, kanal satırındaki dar kutuyu kurar.
QLineEdit *kucukGiris(int genislik, const QString &ipucu)
{
    auto *k = new QLineEdit;
    k->setObjectName("formInputKucuk");
    k->setFixedWidth(genislik);
    k->setToolTip(ipucu);
    return k;
}

} // namespace

ProductEditForm::ProductEditForm(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ProductEditForm::araYuzuKur()
{
    // HOVER RENGİ İLE YAZI RENGİ HİÇBİR YERDE AYNI DEĞİL: aynı olduğunda
    // üzerine gelinen düğmenin yazısı kayboluyor.
    setStyleSheet(QStringLiteral(R"(
        /* ZEMİN YALNIZ SAYFANIN KENDİSİNDE.
           Bütün QWidget'lara zemin verildiğinde kartın içindeki yardımcı
           kaplar da gri boyanıyor ve beyaz kartın üstünde bilgi
           taşımayan gri şeritler çıkıyordu. */
        ProductEditForm { background:#F5F7FA; }
        QScrollArea { background:#F5F7FA; }
        QScrollArea > QWidget > QWidget { background:#F5F7FA; }
        #pageTitle    { color:#0F172A; font-size:18px; font-weight:800; }
        #pageSubtitle { color:#64748B; font-size:12px; }

        #kart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        /* HER BÖLÜMÜN KENDİ ZEMİNİ. Dört kart aynı beyazda dururken
           sayfa tek bir uzun form gibi okunuyordu; bölümün nerede
           bitip nerede başladığı görünmüyordu. Renkler soluk: bilgi
           taşıyan şey SINIR, zemin değil. */
        #kartGenel {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:14px;
        }
        #kartKalem {
            background:#FBFDFF; border:1px solid #DCE8F5;
            border-radius:14px;
        }
        #kartVaryant {
            background:#FCFBFF; border:1px solid #E4DFF3;
            border-radius:14px;
        }
        #kartPazar {
            background:#FBFEFC; border:1px solid #D8EBE1;
            border-radius:14px;
        }
        QToolButton#katlaBtn {
            border:none; background:transparent; color:#64748B;
            font-size:14px; font-weight:700;
            min-width:16px; max-width:16px;
        }
        /* HOVER YAZI RENGİNİ DE SÖYLÜYOR: yalnız zemin değişince
           yazı zeminle aynı renge düşüp kaybolabiliyor. */
        QToolButton#katlaBtn:hover { background:transparent; color:#0F172A; }
        #kartBaslik { color:#475569; font-size:13px; font-weight:800;
                      letter-spacing:0.6px; }
        #alanEtiket { color:#334155; font-size:12px; font-weight:700; }
        #ipucu      { color:#94A3B8; font-size:11px; }
        #sayacKucuk { color:#64748B; font-size:11px; font-weight:600; }
        #bosDurum   { color:#64748B; font-size:13px; }
        /* Zorunlu alan başlığı: doldurulmadan gönderim olmuyor. */
        #zorunluBaslik {
            color:#B91C1C; font-size:12px; font-weight:800;
        }
        /* Öznitelik bölümünün başlığı: "Varyant 1". Ortak alanlarla
           varyant başına sorulanları birbirinden ayırıyor. */
        #ozellikGrupBasligi {
            color:#334155; font-size:12px; font-weight:800;
        }
        /* Varyant kutusunun içindeki bölüm başlığı. Zorunlu alan
           başlığından BÜYÜK ve koyu: varyantın kalemleri kutunun
           altındaki ayrı bir bölüm, bir alan etiketi değil. */
        #varyantBolumBaslik {
            color:#0F172A; font-size:14px; font-weight:800;
        }
        /* Bölümü üstündeki alanlardan ayıran ince çizgi. */
        #bolumCizgisi {
            background:#E2E8F0;
        }
        /* Pazaryeri kutusunun içindeki bölüm: beyaz zemin, ince
           çerçeve. Kategori, öznitelikler ve satıcılar birbirinden
           böyle ayrılıyor. */
        #altKutu {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:10px;
        }
        /* Açıklama üreten düğme: kendi rengi var, gri leke değil. */
        QPushButton#aiBtn {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #7C3AED, stop:1 #A855F7);
            color:#FFFFFF; border:none; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#aiBtn:hover {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #6D28D9, stop:1 #9333EA);
            color:#FFFFFF;
        }
        /* ⓘ simgesi: yalnız o alan kanal kuralıyla değiştiyse
           görünüyor, sebebi ipucunda yazıyor. */
        #alanBilgi  { color:#B45309; font-size:13px; font-weight:700; }
        /* Durum şeridi: yükleme başarısızsa sebebi burada yazıyor. */
        #uyariSerit {
            background:#FFF7ED; color:#9A3412;
            border:1px solid #FED7AA; border-radius:10px;
            padding:9px 12px; font-size:12px;
        }
        #kolonBasligi { color:#64748B; font-size:10px; font-weight:800;
                        letter-spacing:0.4px; }

        /* min-height ZORUNLU: form bir kaydırma alanının içinde ve
           kaydırma alanı içeriği en az boyutuna kadar SIKIŞTIRIYOR.
           En az boyut söylenmezse kutular on dört piksele iniyor ve
           yazı kırpılıyor. */
        /* KAPSAM ŞERİDİ: sayfanın neyi kapsadığını söyleyen uyarı.
           Alt başlıktan belirgin olmak zorunda. */
    )" R"(
        /* KAPSAM KARTI: sayfanın ne yaptığını söyleyen kart.
           Yumuşak pembe zemin, belirgin olmayan çerçeve, geniş
           yuvarlaklık — sayfanın geri kalanıyla aynı dilde. */
        #kapsamKart {
            background:#FDF2F7; border:1px solid #F6D3E1;
            border-radius:14px;
        }
        #kapsamSimge {
            background:#E8639A; color:#FFFFFF;
            border-radius:17px; font-size:17px; font-weight:800;
        }
        #kapsamBaslik {
            background:transparent; color:#8E2A4E;
            font-size:13px; font-weight:800;
        }
        #kapsamMetin {
            background:transparent; color:#A05373;
            font-size:12px; line-height:18px;
        }

        /* YÖNTEM KARTI: ikinci sekmenin bilgi kartı. Mavi, çünkü
           sınır değil yöntem anlatıyor. */
        #yontemKart {
            background:#EFF6FF; border:1px solid #CFE0FB;
            border-radius:14px;
        }
        #yontemSimge {
            background:#2F7CF6; color:#FFFFFF;
            border-radius:17px; font-size:17px; font-weight:800;
        }
        #yontemBaslik {
            background:transparent; color:#1D4ED8;
            font-size:13px; font-weight:800;
        }
        #yontemMetin {
            background:transparent; color:#4C6A94;
            font-size:12px; line-height:18px;
        }
        #alanEtiket {
            color:#64748B; font-size:10px; font-weight:800;
            letter-spacing:0.7px;
        }
        /* SEKME NOTU: sekmelerin yanında tek satır. Ayrı bir kart
           olarak dururken sayfanın üstünden yüksek bir şerit
           yiyordu. */
        #sekmeNot {
            background:#EFF6FF; color:#2F5E9E;
            border:1px solid #CFE0FB; border-radius:9px;
            padding:7px 12px; font-size:11px; font-weight:600;
        }
        /* DURUM YOLU: bizim sınıflandırmamız — kova › alt durum. */
        #durumEtiket {
            color:#475569; font-size:13px; font-weight:700;
        }
        /* SATIŞA DURDURULMA SEBEBİ: pazaryerinin kendi metni.
           Kullanıcı aksiyonu buna bakarak alıyor. */
        #durdurmaSebebi {
            background:#FEF2F2; color:#9B2C2C;
            border:1px solid #F5C6C6; border-radius:11px;
            padding:12px 14px; font-size:12px; font-weight:600;
        }
        #alanListesi {
            color:#334155; font-size:12px; font-weight:600;
        }
        #amblemKap {
            background:#FFFFFF; border:1px solid #E4EAF2;
            border-radius:11px;
        }
        /* DURUM RENGİ ÜST KOVADAN: ham statü çevrilmiyor ama
           "iyi mi kötü mü" bilgisini renk veriyor. */
        #durumAktif {
            background:#ECFDF3; color:#13784B;
            border:1px solid #CFF0DD; border-radius:11px;
            padding:7px 14px; font-size:12px; font-weight:800;
        }
        #durumOnay {
            background:#FFF8EB; color:#92610A;
            border:1px solid #F7E6C6; border-radius:11px;
            padding:7px 14px; font-size:12px; font-weight:800;
        }
        #durumPasif {
            background:#F3F5F8; color:#5B6678;
            border:1px solid #E1E7EF; border-radius:11px;
            padding:7px 14px; font-size:12px; font-weight:800;
        }

        /* VARYANT İÇİ BÖLÜM BAŞLIĞI. */
        #altBaslik {
            color:#64748B; font-size:10px; font-weight:800;
            letter-spacing:0.8px; padding:10px 2px 2px 2px;
        }
        /* PAZARYERİ DURUMU ROZETİ: satırın düzenlenebilir olup
           olmadığını renk söylüyor. */
        #kanalDurumAcik {
            background:#ECFDF3; color:#13784B;
            border:1px solid #D7F0E3; border-radius:10px;
            padding:3px 9px; font-size:10px; font-weight:700;
        }
        #kanalDurumKapali {
            background:#FFF8EB; color:#92610A;
            border:1px solid #F7E6C6; border-radius:10px;
            padding:3px 9px; font-size:10px; font-weight:700;
        }

        /* KİLİTLİ ALAN GRİ: kullanıcı tıklamadan önce
           değiştiremeyeceğini görüyor. Yalnız ipucuna bakmak
           zorunda kalmıyor. */
        QLineEdit#formInput[kilitli="true"],
        QComboBox#formInput[kilitli="true"] {
            background:#F1F5F9; color:#7A889B;
            border-color:#E1E7EF;
        }
        QLineEdit#formInput:read-only {
            background:#F1F5F9; color:#7A889B;
            border-color:#E1E7EF;
        }

        /* SEKMELER: seçili olan dolu, öteki çerçeveli. Qt'nin kendi
           sekme çubuğu kullanılmadı; sayfanın geri kalanıyla aynı
           dilde durması için düğmelerden kuruldu. */
        #sekmeSerit { background:transparent; }
        QPushButton#sekmeBtn {
            background:#FFFFFF; color:#475569;
            border:1px solid #DDE3EB; border-radius:10px;
            padding:9px 18px; font-size:13px; font-weight:700;
        }
        QPushButton#sekmeBtn:hover { border-color:#2F7CF6; color:#2F7CF6; }
        QPushButton#sekmeBtn:checked {
            background:#2F7CF6; color:#FFFFFF; border-color:#2F7CF6;
        }
        QPushButton#sekmeBtn:disabled {
            background:#F4F7FA; color:#A8B4C2; border-color:#E4EAF1;
        }
        QLineEdit#formInput, QTextEdit#formInput, QComboBox#formInput {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:6px 10px; font-size:13px; min-height:16px;
        }
        QLineEdit#formInput:focus, QTextEdit#formInput:focus { border:1px solid #2F6FED; }
        QComboBox#formInput:focus, QComboBox#formInputKucuk:focus {
            border:1px solid #2F6FED;
        }
        QComboBox#formInput:hover, QComboBox#formInputKucuk:hover {
            border:1px solid #94A3B8;
        }
        QComboBox#formInput::drop-down,
        QComboBox#formInputKucuk::drop-down {
            border:none; width:28px;
            subcontrol-origin:padding; subcontrol-position:center right;
        }
        /* AÇILAN LİSTE: Windows'un gri kutusu değil.
           Qt varsayılanı sistem penceresini çiziyor — gri zemin, mavi
           seçim bandı, sıfır yuvarlaklık. Form beyaz ve yuvarlakken
           açılan liste yirmi yıl eski duruyordu. */
        QComboBox QAbstractItemView {
            background:#FFFFFF;
            border:1px solid #CBD5E1;
            border-radius:10px;
            padding:6px;
            outline:none;
            selection-background-color:#EFF6FF;
            selection-color:#0F172A;
        }
        QComboBox QAbstractItemView::item {
            min-height:30px;
            padding:4px 10px;
            border-radius:7px;
            color:#334155;
            border:none;
        }
        QComboBox QAbstractItemView::item:selected,
        QComboBox QAbstractItemView::item:hover {
            background:#EFF6FF; color:#0F172A;
        }

        QLineEdit#formInputKucuk, QComboBox#formInputKucuk {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:7px;
            padding:6px 8px; font-size:12px; min-height:16px;
        }
        QLineEdit#formInputKucuk:read-only { background:#F8FAFC; color:#334155; }
        QComboBox#formInputKucuk::drop-down { border:none; width:22px; }

        /* ELLE YAZILAN ALAN İŞARETLİ: ortak değer değişse bile
           korunuyor ve kullanıcı hangisini kendi yazdığını görüyor. */
        QLineEdit#formInputElle {
            background:#FFFDF2; color:#0F172A;
            border:1px solid #D9A441; border-radius:7px;
            padding:6px 8px; font-size:12px; min-height:16px;
        }

        /* Etiket paneli: kendi çerçevesi var çünkü içinde liste, giriş
           ve açıklama birlikte duruyor. */
        #etiketPanel {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:10px;
        }
        QPushButton#cip {
            background:#EEF2FF; color:#4338CA;
            border:1px solid #C7D2FE; border-radius:13px;
            padding:4px 11px; font-size:12px; font-weight:600;
        }
        QPushButton#cip:hover { background:#E0E7FF; color:#3730A3; }

        #birakAlani {
            background:#FAFBFD; border:2px dashed #CBD5E1;
            border-radius:12px;
        }
        #birakArti  { color:#94A3B8; font-size:22px; font-weight:700; }
        #birakYazi  { color:#64748B; font-size:13px; }
        #gorselKutu {
            background:#F8FAFC; border:1px solid #E2E8F0;
            border-radius:10px;
        }
        #vitrinRozet {
            background:#0EA5E9; color:#FFFFFF; border-radius:6px;
            padding:1px 6px; font-size:10px; font-weight:800;
        }

        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:10px; font-size:13px; color:#1A2332;
            gridline-color:transparent;
        }
        QHeaderView::section {
            background:#F8FAFC; color:#64748B; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:9px 8px; font-size:11px; font-weight:800;
        }
        QPushButton#primaryBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:9px; padding:10px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#primaryBtn:hover { background:#0284C7; color:#FFFFFF; }
        QPushButton#primaryBtn:disabled { background:#CBD5E1; color:#64748B; }
        QPushButton#secondaryBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:10px 18px; font-size:13px; font-weight:600;
        }
        QPushButton#secondaryBtn:hover { background:#F3F6FA; color:#0F172A; }
        QPushButton#secondaryBtn:disabled { background:#F1F5F9; color:#94A3B8; }
        QPushButton#kucukBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:7px;
            padding:6px 12px; font-size:12px; font-weight:600;
        }
        QPushButton#kucukBtn:hover { background:#F1F5F9; color:#0F172A; }
        QPushButton#tehlikeBtn {
            background:#FFFFFF; color:#DC2626;
            border:1px solid #FCA5A5; border-radius:8px;
            padding:4px 10px; font-size:12px; font-weight:600;
        }
        QPushButton#tehlikeBtn:hover { background:#FEF2F2; color:#991B1B; }
        QPushButton#bilgiBtn {
            background:#FFFFFF; color:#0369A1;
            border:1px solid #BAE6FD; border-radius:11px;
            font-size:12px; font-weight:800;
        }
        QPushButton#bilgiBtn:hover { background:#E0F2FE; color:#075985; }

        /* KATLANIR BAŞLIK: opsiyonel alanlar KAPALI geliyor ve sayısı
           başlıkta yazıyor. */
        QPushButton#katlanirBaslik {
            background:#F8FAFC; color:#334155; text-align:left;
            border:1px solid #E6EAEF; border-radius:8px;
            padding:8px 12px; font-size:12px; font-weight:700;
        }
        QPushButton#katlanirBaslik:hover { background:#EEF2F7; color:#0F172A; }

        QCheckBox { color:#1A2332; font-size:13px; font-weight:600; }
        QCheckBox::indicator { width:16px; height:16px; }

        #hataSatiri  { color:#DC2626; font-size:12px; }
        /* Alt şerit: formun zemininden AYRI ve üstünde ince çizgi. */
        #altSerit {
            background:#FFFFFF; border-top:1px solid #E2E8F0;
        }
        #eksikSatiri { color:#B45309; font-size:12px; font-weight:600; }
        /* HATALI ŞERİT KIRMIZI: eksik alan uyarısıyla sunucu hatası
           aynı renkte durursa kullanıcı ikisini ayırt edemiyor. */
        #eksikSatiri[hatali="true"] {
            color:#B91C1C; font-size:12px; font-weight:800;
        }
        #notSatiri   { color:#92400E; font-size:11px; }
        #bilgiKutu {
            color:#92400E; background:#FFFBEB; border:1px solid #FDE68A;
            border-radius:10px; padding:10px 13px; font-size:12px;
        }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(0, 0, 0, 0);
    kok->setSpacing(0);

    auto *scroll = new QScrollArea;
    scroll->setWidgetResizable(true);
    scroll->setFrameShape(QFrame::NoFrame);
    auto *icerik = new QWidget;

    // FORM SAYFANIN NEREDEYSE TAMAMINI KAPLIYOR.
    //
    // Kartlar ekranın yaklaşık %93'ünde duruyor. Önceki %80'de sağda
    // boş bir şerit kalıyordu ve açıklama kutusu o yüzden dar
    // görünüyordu. Küçük bir pay bırakılıyor: kutular pencerenin
    // kenarına yapışınca form kutuya sıkışmış gibi duruyor.
    auto *disLay = new QHBoxLayout(icerik);
    disLay->setContentsMargins(22, 18, 22, 16);
    disLay->setSpacing(0);

    auto *sutun = new QWidget;
    sutun->setObjectName("formSutunu");
    auto *lay = new QVBoxLayout(sutun);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(12);
    disLay->addWidget(sutun, 14);
    disLay->addStretch(1);
    scroll->setWidget(icerik);
    kok->addWidget(scroll, 1);

    {
        m_baslikEtiket = new QLabel(QString::fromUtf8("Tekil Ürün Ekle"));
        m_baslikEtiket->setObjectName("pageTitle");
        m_baslikEtiket->setSizePolicy(QSizePolicy::Preferred,
                                      QSizePolicy::Fixed);
        lay->addWidget(m_baslikEtiket);

        m_altYazi = new QLabel(QString::fromUtf8(
            "Sattığın şeyin kaydı. Ürün şemsiye, satılan birim varyant: "
            "barkod, fiyat ve stok varyant kutusunda soruluyor."));
        QLabel *alt = m_altYazi;
        alt->setObjectName("pageSubtitle");
        alt->setWordWrap(true);
        alt->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        lay->addWidget(alt);

        // DURUM ŞERİDİ: yükleme başarısız olduğunda sebebi burada
        // yazıyor. Açılır pencere değil, çünkü sayfa her açıldığında
        // önüne pencere çıkan bir ekran kullanılamaz hâle geliyor.
        m_durumSeridi = new QLabel;
        m_durumSeridi->setObjectName("uyariSerit");
        m_durumSeridi->setWordWrap(true);
        m_durumSeridi->setVisible(false);
        m_durumSeridi->setSizePolicy(QSizePolicy::Preferred,
                                     QSizePolicy::Fixed);
        lay->addWidget(m_durumSeridi);
    }

    // ── SEKMELER (yalnız detay kipinde) ──
    //
    // İKİ SORU, İKİ SEKME:
    //   Ortak Ürün Güncelle            → her yere aynı giden bilgiler
    //   Satıcı ve Pazaryerine Göre     → o satıcıya, o pazaryerine
    //                                    özel değerler
    //
    // Ayrım keyfi değil, verinin kendi yapısı: channel_publications
    // tablosunda her alanın yanında "elle yazıldı" bayrağı duruyor.
    // Bir alana bakan kullanıcının tek sorusu "bu her yere mi gidiyor
    // yoksa yalnız buraya mı" ve sekmenin adı cevabı veriyor.
    {
        m_sekmeSerit = new QWidget;
        m_sekmeSerit->setObjectName("sekmeSerit");
        auto *sekLay = new QHBoxLayout(m_sekmeSerit);
        sekLay->setContentsMargins(28, 18, 28, 4);
        sekLay->setSpacing(8);

        m_sekmeOrtak = new QPushButton(
            QString::fromUtf8("Ortak Ürün Güncelle"));
        m_sekmeOrtak->setObjectName("sekmeBtn");
        m_sekmeOrtak->setCheckable(true);
        m_sekmeOrtak->setChecked(true);
        m_sekmeOrtak->setCursor(Qt::PointingHandCursor);
        m_sekmeOrtak->setToolTip(QString::fromUtf8(
            "Her satıcıya ve her pazaryerine aynı giden bilgiler."));
        sekLay->addWidget(m_sekmeOrtak);

        m_sekmeSatici = new QPushButton(
            QString::fromUtf8("Satıcı ve Pazaryerine Göre Güncelle"));
        m_sekmeSatici->setObjectName("sekmeBtn");
        m_sekmeSatici->setCheckable(true);
        m_sekmeSatici->setCursor(Qt::PointingHandCursor);
        // HENÜZ YAZILMADI: sekme görünüyor ama pasif. Gizlemek
        // kullanıcıya "böyle bir şey yok" derdi; pasif duruyor ve
        // ipucu ne zaman geleceğini söylüyor.
        m_sekmeSatici->setEnabled(false);
        m_sekmeSatici->setToolTip(QString::fromUtf8(
            "Satıcı ve pazaryeri başına değerler. Bu sekme henüz "
            "yazılmadı."));
        sekLay->addWidget(m_sekmeSatici);
        sekLay->addSpacing(14);

        // SEKME NOTU ŞERİDİN İÇİNDE: ikinci sekmenin bilgisi ayrı bir
        // kart olarak dururken sayfanın üstünden yüksek bir şerit
        // yiyordu. Tek satır olarak sekmelerin yanında duruyor ve
        // dikey yer işgal etmiyor.
        m_sekmeNot = new QLabel;
        m_sekmeNot->setObjectName("sekmeNot");
        m_sekmeNot->setWordWrap(true);
        m_sekmeNot->hide();
        sekLay->addWidget(m_sekmeNot, 1);

        m_sekmeSerit->hide();
        // KAYDIRMA ALANININ ÜSTÜNDE: sekme sayfanın başlığı gibi
        // duruyor ve aşağı kaydırınca kaybolmuyor.
        kok->insertWidget(0, m_sekmeSerit);
    }

    // ── GENEL BİLGİLER ──
    //
    // İKİ SATIR, DÖRT KOLON:
    //   1) Ürün Başlığı (üç kolon) · Kategori
    //   2) Ürün Sahibi · Marka
    //
    // BAŞLIK EN GENİŞ ALAN: satılan şeyin adı ve pazaryeri ilanında en
    // çok okunan satır; tek kolona sıkıştırıldığında yazarken sonu
    // görünmüyordu.
    //
    // ETİKETLER BU KUTUDA DEĞİL: etiket varyanta ait, çünkü aynı ürünün
    // iki varyantının etiketi farklı oluyor.
    {
        QVBoxLayout *kLay = nullptr;
        QWidget *ust = nullptr;
        QWidget *kart = kartKur(QString::fromUtf8("GENEL BİLGİLER"),
                                &kLay, &ust, "kartGenel");

        auto *izgara = new QGridLayout;
        izgara->setHorizontalSpacing(16);
        izgara->setVerticalSpacing(12);
        for (int k = 0; k < 4; ++k) izgara->setColumnStretch(k, 1);

        // ── Ürün başlığı ──
        m_baslik = new QLineEdit;
        m_baslik->setObjectName("formInput");
        m_baslik->setPlaceholderText(
            QString::fromUtf8("örn. Korbell 3'lü Çöp Poşeti"));
        connect(m_baslik, &QLineEdit::textChanged, this,
                [this] { eksikleriYenile(); });
        m_genelIzgara = izgara;
        m_kutuBaslik = alanKutusu(QString::fromUtf8("Ürün Başlığı *"),
                                  m_baslik);
        izgara->addWidget(m_kutuBaslik, 0, 0, 1, 3, Qt::AlignTop);

        // SİSTEM KODU BURADA DEĞİL: varyant listesinin başında duruyor,
        // çünkü anlamı "bu ürünün bütün varyantları için ortak kod".

        // ── Kategori ──
        //
        // İKİ KAYNAĞIN İKİ ALANI (ADR-0044). Sistem modunda açılır kutu:
        // kendi ağacımız küçük ve tamamı listeye sığıyor. Akıllı modda
        // kutu yerine seç düğmesi: yirmi binden fazla kategori açılır
        // kutuya sığmıyor ve kaydırılamaz hâle geliyor.
        m_kategoriYigin = new QStackedWidget;

        m_kategori = new QComboBox;
        m_kategori->setObjectName("formInput");
        m_kategori->setView(new QListView);
        m_kategori->addItem(QString::fromUtf8("— kategori seç —"), QString());
        connect(m_kategori, &QComboBox::currentIndexChanged, this,
                [this](int) { eksikleriYenile(); });
        m_kategoriYigin->addWidget(m_kategori);

        {
            auto *akilliKap = new QWidget;
            auto *aDikey = new QVBoxLayout(akilliKap);
            aDikey->setContentsMargins(0, 0, 0, 0);
            aDikey->setSpacing(4);

            auto *akilliSatir = new QWidget;
            auto *aLay = new QHBoxLayout(akilliSatir);
            aLay->setContentsMargins(0, 0, 0, 0);
            aLay->setSpacing(8);

            // ARAMA KUTUSU, SEÇ DÜĞMESİ DEĞİL.
            //
            // Kutuya tıklanıp yazılıyor, sonuçlar altında açılıyor,
            // biri seçiliyor. Önceki hâlinde satırda "— kategori
            // seçilmedi —" yazısı ve yanında "Seç" düğmesi vardı;
            // düğme ayrı bir pencere açıyordu. Kullanıcı kategoriyi
            // yazdığı yerde seçmek istiyor, pencere gezmek değil.
            //
            // ARAMA KAYNAKTA: yirmi binden fazla kategori açılır kutuya
            // sığmıyor, istemciye indirip süzmek de ağı kilitliyor.
            m_akilliKategoriArama = new QLineEdit;
            m_akilliKategoriArama->setObjectName("formInput");
            m_akilliKategoriArama->setPlaceholderText(QString::fromUtf8(
                "— kategori seç —"));
            // KUTUYA YAZILMIYOR, PANELDEN SEÇİLİYOR: ağaç yirmi binden
            // fazla kategori ve adını bilmeyen kullanıcı gezinerek
            // buluyor. Arama panelin kendi kutusunda.
            m_akilliKategoriArama->setReadOnly(true);
            m_akilliKategoriArama->setCursor(Qt::PointingHandCursor);
            m_akilliKategoriArama->installEventFilter(this);

            aDikey->addWidget(m_akilliKategoriArama);

            // KOŞULLU EŞLEŞME SATIRI (ADR-0046 §1). Gizli başlıyor:
            // eşleşmesi kesin olan kategoride boş bir satır bırakmak
            // formu seyrekleştiriyordu.
            m_akilliKategoriUyari = new QLabel;
            m_akilliKategoriUyari->setObjectName("akilliKategoriUyari");
            m_akilliKategoriUyari->setWordWrap(true);
            m_akilliKategoriUyari->hide();
            aDikey->addWidget(m_akilliKategoriUyari);

            m_kategoriYigin->addWidget(akilliKap);
        }

        m_kutuKategori = alanKutusu(QString::fromUtf8("Kategori *"),
                                    m_kategoriYigin);
        izgara->addWidget(m_kutuKategori, 0, 3, Qt::AlignTop);

        // ── Marka ──
        //
        // YAZILABİLİR KUTU: listede olmayan marka kaydetme anında
        // açılıyor. Kullanıcıyı önce "marka ekle" ekranına gönderip
        // forma geri döndürmek, yarım kalmış formu kaybettiriyordu.
        m_marka = new QComboBox;
        m_marka->setObjectName("formInput");
        m_marka->setView(new QListView);
        m_marka->setEditable(true);
        m_marka->setInsertPolicy(QComboBox::NoInsert);
        m_marka->addItem(QString(), QString());
        m_marka->lineEdit()->setPlaceholderText(
            QString::fromUtf8("Marka seç, yaz veya ekle"));
        connect(m_marka->lineEdit(), &QLineEdit::textChanged, this,
                [this] { eksikleriYenile(); });
        m_kutuMarka = alanKutusu(QString::fromUtf8("Marka *"), m_marka);
        izgara->addWidget(m_kutuMarka, 1, 2, 1, 2, Qt::AlignTop);

        // ── Ürün sahibi ──
        //
        // MALIN KİMİN OLDUĞU (ADR-0048 §4): firmanın kendisi ya da
        // ürünü listelememiz için veren başka bir firma. Sahibi başka
        // firma olan ürün dükkânda fiziksel olarak bulunmayabiliyor.
        m_sahip = new QComboBox;
        m_sahip->setObjectName("formInput");
        m_sahip->setView(new QListView);
        m_sahip->addItem(QString::fromUtf8("Bu ürünün sahibini seç"), QString());
        connect(m_sahip, &QComboBox::currentIndexChanged, this,
                [this](int) { eksikleriYenile(); });
        m_kutuSahip = alanKutusu(QString::fromUtf8("Ürün Sahibi *"),
                                 m_sahip);
        izgara->addWidget(m_kutuSahip, 1, 0, 1, 2, Qt::AlignTop);

        // ── Etiketler bu kutuda DEĞİL ──
        //
        // Etiket varyanta ait: aynı ürünün iki varyantının etiketi
        // farklı oluyor ("38 numara" bir varyantın özelliği, ürünün
        // değil). Etiket kutusu varyantın üstünde duruyor.

        kLay->addLayout(izgara);

        // ── Ürün açıklaması ──
        {
            auto *ustSatir = new QHBoxLayout;
            ustSatir->setSpacing(10);

            auto *e = new QLabel(QString::fromUtf8("Ürün Açıklaması *"));
            e->setObjectName("alanEtiket");
            e->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
            ustSatir->addWidget(e);
            ustSatir->addStretch();

            // AÇIKLAMA ÜRETEN DÜĞME: duruyor ama PASİF.
            //
            // Arkasındaki üretim servisi henüz bağlı değil. Tıklanınca
            // "henüz bağlanmadı" diyen aktif bir düğme koymak yerine
            // düğme pasif duruyor ve SEBEBİ ipucunda yazıyor — kullanıcı
            // özelliğin planda olduğunu görüyor, boşa tıklamıyor.
            m_aiBtn = new QPushButton(
                QString::fromUtf8("✨  Yapay Zekâ ile Oluştur (yakında)"));
            m_aiBtn->setObjectName("aiBtn");
            m_aiBtn->setCursor(Qt::PointingHandCursor);
            // PASİF DEĞİL, TIKLANIYOR. Pasif düğme gri bir lekeye
            // dönüşüp düğme olduğu bile anlaşılmıyordu. Tıklanınca
            // ne zaman geleceğini söylüyor.
            m_aiBtn->setToolTip(QString::fromUtf8(
                "Açıklama üreten servis henüz bağlanmadı."));
            connect(m_aiBtn, &QPushButton::clicked, this, [this] {
                uyariKutusu(this,
                    QString::fromUtf8("Yapay Zekâ ile Oluştur"),
                    QString::fromUtf8(
                        "Bu özellik yakında geliyor. Bağlandığında ürün "
                        "başlığından, kategorisinden ve bağlı "
                        "kalemlerinden pazaryeri ilanına uygun bir "
                        "açıklama üretecek."));
            });
            ustSatir->addWidget(m_aiBtn);

            kLay->addLayout(ustSatir);

            m_aciklama = new QTextEdit;
            m_aciklama->setObjectName("formInput");
            // AÇIKLAMA KUTUSU KISALDI: 150 piksel ekranın dörtte birini
    // yiyordu ve altındaki bölümler görünmüyordu. Uzun açıklama
    // kaydırılarak yazılıyor.
    m_aciklama->setMinimumHeight(120);
    // ÜST SINIR DA VAR: kutu esneyen bir yerleşimde duruyor ve en az
    // boyut verilince boşluğun tamamını yiyordu (192 piksel ölçüldü).
    m_aciklama->setMaximumHeight(150);
            m_aciklama->setPlaceholderText(QString::fromUtf8(
                "Detaylı ürün açıklaması — özellikler, içerik, kullanım, "
                "ölçüler... (pazaryeri ilanında görünen en önemli "
                "alanlardan biri)"));
            connect(m_aciklama, &QTextEdit::textChanged, this,
                    [this] { eksikleriYenile(); });
            kLay->addWidget(m_aciklama);
        }

        // ── Ürün görselleri ──
        {
            auto *ustSatir = new QHBoxLayout;
            ustSatir->setSpacing(10);

            auto *e = new QLabel(QString::fromUtf8("Ürün Görselleri *"));
            e->setObjectName("alanEtiket");
            e->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
            ustSatir->addWidget(e);
            ustSatir->addStretch();

            m_gorselSayac = new QLabel;
            m_gorselSayac->setObjectName("sayacKucuk");
            ustSatir->addWidget(m_gorselSayac);
            kLay->addLayout(ustSatir);

            m_gorselKap = new QWidget;
            new AkisYerlesimi(m_gorselKap, 10);
            {
                QSizePolicy pol(QSizePolicy::Preferred, QSizePolicy::Minimum);
                pol.setHeightForWidth(true);
                m_gorselKap->setSizePolicy(pol);
            }
            m_gorselKap->hide();
            kLay->addWidget(m_gorselKap);

            // ORANLI KUTU, BANT DEĞİL.
            //
            // Alan tam genişlikte ve alçak olduğunda ekranı boydan boya
            // kesen ince bir şerit çıkıyordu: görsel bırakılacak yer
            // olduğu anlaşılmıyor, boşluk da bilgi taşımıyordu. Genişliği
            // sınırlanıp yüksekliği artırılınca kutu oranlı duruyor ve
            // yanında kalan yer küçük görsellere kalıyor.
            auto *alan = new BirakAlani;
            alan->setObjectName("birakAlani");
            alan->setMinimumHeight(190);
            alan->setMinimumWidth(480);
            alan->setMaximumWidth(720);
            auto *aLay = new QVBoxLayout(alan);
            aLay->setContentsMargins(16, 16, 16, 16);
            aLay->setSpacing(4);
            aLay->addStretch();

            auto *arti = new QLabel("+");
            arti->setObjectName("birakArti");
            arti->setAlignment(Qt::AlignCenter);
            aLay->addWidget(arti);

            auto *yazi = new QLabel(
                QString::fromUtf8("Görsel sürükleyin veya tıklayın"));
            yazi->setObjectName("birakYazi");
            yazi->setAlignment(Qt::AlignCenter);
            aLay->addWidget(yazi);

            auto *kucuk = new QLabel(QString::fromUtf8(
                "jpg · png · webp · en fazla %1 · ilk = vitrin")
                    .arg(kEnFazlaGorsel));
            kucuk->setObjectName("ipucu");
            kucuk->setAlignment(Qt::AlignCenter);
            aLay->addWidget(kucuk);
            aLay->addStretch();

            alan->tiklandi = [this] {
                const QStringList yollar = QFileDialog::getOpenFileNames(
                    this, QString::fromUtf8("Ürün görselleri"), QString(),
                    QString::fromUtf8("Görseller (*.jpg *.jpeg *.png *.webp)"));
                gorselDosyalariEkle(yollar);
            };
            alan->dosyalarGeldi = [this](const QStringList &yollar) {
                gorselDosyalariEkle(yollar);
            };
            m_birakAlani = alan;

            // ORTADA DURUYOR: alan kolonun soluna yapıştığında sağdaki
            // boşluk bilgi taşımıyor ve kutu yarım kalmış görünüyordu.
            auto *birakSatir = new QHBoxLayout;
            birakSatir->setContentsMargins(0, 0, 0, 0);
            birakSatir->setSpacing(0);
            birakSatir->addStretch(1);
            birakSatir->addWidget(alan);
            birakSatir->addStretch(1);
            kLay->addLayout(birakSatir);

            auto *urlSatir = new QHBoxLayout;
            urlSatir->setSpacing(8);

            m_gorselUrl = new QLineEdit;
            m_gorselUrl->setObjectName("formInput");
            m_gorselUrl->setPlaceholderText(QString::fromUtf8(
                "veya https://... görsel adresi yapıştırın"));
            connect(m_gorselUrl, &QLineEdit::returnPressed,
                    this, &ProductEditForm::gorselUrlEkle);
            urlSatir->addWidget(m_gorselUrl, 1);

            auto *urlBtn = new QPushButton(QString::fromUtf8("URL Ekle"));
            urlBtn->setObjectName("secondaryBtn");
            urlBtn->setCursor(Qt::PointingHandCursor);
            connect(urlBtn, &QPushButton::clicked,
                    this, &ProductEditForm::gorselUrlEkle);
            urlSatir->addWidget(urlBtn);
            kLay->addLayout(urlSatir);

            m_gorselHata = new QLabel;
            m_gorselHata->setObjectName("hataSatiri");
            m_gorselHata->setWordWrap(true);
            m_gorselHata->hide();
            kLay->addWidget(m_gorselHata);

            auto *ipucu = new QLabel(QString::fromUtf8(
                "En az bir görsel eklemelisin — ilk görsel tüm "
                "kanallarda vitrin olur."));
            ipucu->setObjectName("ipucu");
            ipucu->setWordWrap(true);
            kLay->addWidget(ipucu);
        }

        lay->addWidget(kart);
    }

    // ── VARYANTLAR ──
    {
        QVBoxLayout *kLay = nullptr;
        QWidget *ust = nullptr;
        QWidget *kart = kartKur(QString::fromUtf8("VARYANTLAR"), &kLay,
                                &ust, "kartVaryant");
        auto *uLay = qobject_cast<QHBoxLayout *>(ust->layout());

        m_varyantEkleBtn = new QPushButton(QString::fromUtf8("+ Varyant Ekle"));
        m_varyantEkleBtn->setObjectName("kucukBtn");
        m_varyantEkleBtn->setCursor(Qt::PointingHandCursor);
        connect(m_varyantEkleBtn, &QPushButton::clicked, this,
                [this] { varyantEkle(); });
        uLay->addWidget(m_varyantEkleBtn);

        m_varyantBos = new QLabel(QString::fromUtf8(
            "Henüz varyant yok. Satılan birim varyant: tek bedenli "
            "üründe bile bir varyant açılıyor, çünkü kanallar "
            "varyantları tek ilan kartında toplayan bir kod istiyor."));
        m_varyantBos->setObjectName("bosDurum");
        m_varyantBos->setWordWrap(true);
        kLay->addWidget(m_varyantBos);

        // ── SİSTEM KODU: BÜTÜN VARYANTLAR İÇİN ORTAK (ADR-0051 §1) ──
        //
        // VARYANT LİSTESİNİN BAŞINDA: anlamı "bu ürünün bütün
        // varyantları için aynı kod". Genel Bilgiler'de dururken
        // kategorinin yanında bir alan gibi okunuyor, ortak olduğu
        // görünmüyordu.
        {
            auto *kodKap = new QWidget;
            auto *kodLay = new QVBoxLayout(kodKap);
            kodLay->setContentsMargins(0, 0, 0, 0);
            kodLay->setSpacing(4);

            auto *satir = new QHBoxLayout;
            satir->setContentsMargins(0, 0, 0, 0);
            satir->setSpacing(10);

            m_sistemKodu = new QLineEdit;
            m_sistemKodu->setObjectName("formInput");
            m_sistemKodu->setMaximumWidth(320);
            m_sistemKodu->setPlaceholderText(
                QString::fromUtf8("örn. PANDUF-KADIN"));
            m_sistemKodu->setToolTip(QString::fromUtf8(
                "Kendi sisteminizdeki kod. Ürünün bütün varyantları için "
                "aynı. Pazaryerine gönderilmiyor; firma genelinde tekil."));
            satir->addWidget(
                alanKutusu(QString::fromUtf8("Sistem Kodu"), m_sistemKodu));
            satir->addStretch(1);
            kodLay->addLayout(satir);

            auto *not_ = new QLabel(QString::fromUtf8(
                "Bu kod ürünün BÜTÜN VARYANTLARI için aynıdır. Varyant "
                "başına değişen kodlar barkod ve satıcı kodudur; onlar "
                "her varyantta farklı olmak zorunda."));
            not_->setObjectName("ipucu");
            not_->setWordWrap(true);
            kodLay->addWidget(not_);

            m_sistemKodKap = kodKap;
            kLay->addWidget(kodKap);
        }

        m_varyantKap = new QWidget;
        auto *vLay = new QVBoxLayout(m_varyantKap);
        vLay->setContentsMargins(0, 0, 0, 0);
        vLay->setSpacing(12);
        kLay->addWidget(m_varyantKap);

        lay->addWidget(kart);
    }

    // ── KANALLAR ──
    {
        QVBoxLayout *kLay = nullptr;
        QWidget *ust = nullptr;
        QWidget *kart = kartKur(QString::fromUtf8("PAZARYERLERİ"), &kLay,
                                &ust, "kartPazar");

        // KOŞULLU EŞLEŞME UYARISI (ADR-0046): gizli başlıyor.
        m_kosulluUyari = new QLabel;
        m_kosulluUyari->setObjectName("bilgiKutu");
        m_kosulluUyari->setWordWrap(true);
        m_kosulluUyari->hide();
        kLay->addWidget(m_kosulluUyari);

        m_kanalBos = new QLabel(QString::fromUtf8(
            "Bağlı pazaryeri yok. Pazaryeri listesi satıcıların API "
            "bağlantılarından geliyor; önce Platform Bağlantıları "
            "ekranından bir pazaryeri bağlanıyor."));
        m_kanalBos->setObjectName("bosDurum");
        m_kanalBos->setWordWrap(true);
        kLay->addWidget(m_kanalBos);

        m_kanalKap = new QWidget;
        auto *cLay = new QVBoxLayout(m_kanalKap);
        cLay->setContentsMargins(0, 0, 0, 0);
        cLay->setSpacing(12);
        kLay->addWidget(m_kanalKap);

        lay->addWidget(kart);
    }

    // HATA SATIRI GÖVDEDE DEĞİL: alt şeritte duruyor. İkisi birden
    // varken aynı metin ekranda iki kez yazıyordu.
    m_hata = new QLabel;
    m_hata->setObjectName("hataSatiri");
    m_hata->setWordWrap(true);
    m_hata->hide();
    lay->addStretch();

    // ── ALT ŞERİT: İKİ SATIR ──
    //
    // ÜSTTE DURUM YAZISI, ALTTA DÜĞMELER.
    //
    // Önce ikisi aynı satırdaydı: uzun bir hata metni düğmeleri sağa
    // itiyor ve dar pencerede en sağdaki düğme görüş alanının dışında
    // kalıyordu. Artık yazı kendi satırında, düğmeler kendi satırında
    // ve düğmeler her genişlikte aynı yerde duruyor.
    //
    // ZEMİN FORMDAN FARKLI: şerit formun devamı gibi okunuyordu ve
    // kaydırma bittiği yer belli olmuyordu.
    {
        auto *serit = new QWidget;
        serit->setObjectName("altSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *sLay = new QVBoxLayout(serit);
        sLay->setContentsMargins(28, 12, 28, 14);
        sLay->setSpacing(8);

        m_eksikSatir = new QLabel;
        m_eksikSatir->setObjectName("eksikSatiri");
        m_eksikSatir->setWordWrap(true);
        m_eksikSatir->setSizePolicy(QSizePolicy::Preferred,
                                    QSizePolicy::Minimum);
        sLay->addWidget(m_eksikSatir);

        auto *dugmeSatir = new QHBoxLayout;
        dugmeSatir->setContentsMargins(0, 0, 0, 0);
        dugmeSatir->setSpacing(10);
        dugmeSatir->addStretch(1);

        auto *iptal = new QPushButton(QString::fromUtf8("İptal"));
        iptal->setObjectName("secondaryBtn");
        iptal->setCursor(Qt::PointingHandCursor);
        connect(iptal, &QPushButton::clicked, this,
                [this] { emit vazgecildi(); });
        dugmeSatir->addWidget(iptal);

        // İKİ DÜĞME, İKİ KOMUT: "Sadece Sisteme Ekle" yalnız ürün
        // ucuna gidiyor — kanalda zaten var olan ürünü sisteme almak
        // geçerli bir durum.
        m_kaydetBtn = new QPushButton(QString::fromUtf8("Sadece Sisteme Ekle"));
        m_kaydetBtn->setObjectName("secondaryBtn");
        m_kaydetBtn->setCursor(Qt::PointingHandCursor);
        connect(m_kaydetBtn, &QPushButton::clicked, this,
                &ProductEditForm::kaydet);
        dugmeSatir->addWidget(m_kaydetBtn);

        m_kanallaraBtn = new QPushButton(
            QString::fromUtf8("Sisteme ve Pazaryerlerine Ekle"));
        m_kanallaraBtn->setObjectName("primaryBtn");
        m_kanallaraBtn->setCursor(Qt::PointingHandCursor);
        m_kanallaraBtn->setDefault(true);
        connect(m_kanallaraBtn, &QPushButton::clicked, this,
                &ProductEditForm::kanallaraKaydet);
        dugmeSatir->addWidget(m_kanallaraBtn);

        sLay->addLayout(dugmeSatir);
        kok->addWidget(serit);
    }

    gorselleriCiz();
    eksikleriYenile();
}

// ── Görseller ──────────────────────────────────────────────────────

void ProductEditForm::gorselUyarisi(const QString &metin)
{
    m_gorselHata->setText(metin);
    m_gorselHata->setVisible(!metin.isEmpty());
}

void ProductEditForm::gorselDosyalariEkle(const QStringList &yollar)
{
    gorselUyarisi(QString());
    for (const QString &yol : yollar) {
        if (m_gorseller.size() >= kEnFazlaGorsel) {
            gorselUyarisi(QString::fromUtf8(
                              "En fazla %1 görsel eklenebiliyor.")
                              .arg(kEnFazlaGorsel));
            break;
        }
        QPixmap p(yol);
        if (p.isNull()) {
            gorselUyarisi(QString::fromUtf8("Dosya okunamadı: %1")
                              .arg(QFileInfo(yol).fileName()));
            continue;
        }
        Gorsel g;
        g.kaynak = yol;
        g.yerel = true;
        g.onizleme = p;
        m_gorseller.append(g);
    }
    gorselleriCiz();
}

void ProductEditForm::gorselUrlEkle()
{
    gorselUyarisi(QString());
    const QString adres = m_gorselUrl->text().trimmed();
    if (adres.isEmpty()) return;
    if (!adres.startsWith("http://") && !adres.startsWith("https://")) {
        gorselUyarisi(QString::fromUtf8(
                          "Adres http:// ya da https:// ile başlamalı."));
        return;
    }
    if (m_gorseller.size() >= kEnFazlaGorsel) {
        gorselUyarisi(QString::fromUtf8(
                          "En fazla %1 görsel eklenebiliyor.")
                          .arg(kEnFazlaGorsel));
        return;
    }
    // YAPIŞTIRILAN ADRES OLDUĞU GİBİ GEÇİYOR: tedarikçiden gelen görsel
    // zaten tedarikçinin sunucusunda duruyor, yeniden yüklenmiyor.
    Gorsel g;
    g.kaynak = adres;
    g.yerel = false;
    m_gorseller.append(g);
    m_gorselUrl->clear();
    gorselleriCiz();
}

void ProductEditForm::gorselleriCiz()
{
    auto *akis = m_gorselKap->layout();
    while (QLayoutItem *p = akis->takeAt(0)) {
        if (QWidget *w = p->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete p;
    }

    for (int i = 0; i < m_gorseller.size(); ++i) {
        const Gorsel &g = m_gorseller[i];

        auto *kutu = new QWidget;
        kutu->setObjectName("gorselKutu");
        kutu->setAttribute(Qt::WA_StyledBackground, true);
        kutu->setFixedWidth(132);
        auto *kLay = new QVBoxLayout(kutu);
        kLay->setContentsMargins(8, 8, 8, 8);
        kLay->setSpacing(6);

        auto *resim = new QLabel;
        resim->setFixedHeight(94);
        resim->setAlignment(Qt::AlignCenter);
        if (!g.onizleme.isNull()) {
            resim->setPixmap(g.onizleme.scaled(
                116, 94, Qt::KeepAspectRatio, Qt::SmoothTransformation));
        } else {
            // Adresten gelen görselin önizlemesi yok; adresin sonundaki
            // dosya adı gösteriliyor.
            resim->setObjectName("ipucu");
            resim->setWordWrap(true);
            resim->setText(QString::fromUtf8("🔗 %1")
                               .arg(QFileInfo(g.kaynak).fileName()));
        }
        resim->setToolTip(g.kaynak);
        kLay->addWidget(resim);

        auto *alt = new QHBoxLayout;
        alt->setSpacing(6);
        if (i == 0) {
            auto *rozet = new QLabel(QString::fromUtf8("VİTRİN"));
            rozet->setObjectName("vitrinRozet");
            alt->addWidget(rozet);
        }
        alt->addStretch();

        auto *sil = new QPushButton(QString::fromUtf8("Sil"));
        sil->setObjectName("tehlikeBtn");
        sil->setCursor(Qt::PointingHandCursor);
        connect(sil, &QPushButton::clicked, this, [this, i] {
            if (i < m_gorseller.size()) m_gorseller.removeAt(i);
            gorselleriCiz();
        });
        alt->addWidget(sil);
        kLay->addLayout(alt);

        akis->addWidget(kutu);
    }

    m_gorselKap->setVisible(!m_gorseller.isEmpty());
    m_gorselSayac->setText(QString::fromUtf8("%1/%2 — ilk görsel vitrin")
                               .arg(m_gorseller.size())
                               .arg(kEnFazlaGorsel));
    eksikleriYenile();
}

// ── Varyantlar ─────────────────────────────────────────────────────

const ProductEditForm::Varyant *ProductEditForm::varyant(int sira) const
{
    if (sira < 1 || sira > m_varyantlar.size()) return nullptr;
    return &m_varyantlar[sira - 1];
}

ProductEditForm::Varyant *ProductEditForm::varyant(int sira)
{
    if (sira < 1 || sira > m_varyantlar.size()) return nullptr;
    return &m_varyantlar[sira - 1];
}

QWidget *ProductEditForm::varyantKutusu(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->kutu : nullptr;
}

QToolButton *ProductEditForm::varyantKatlamaDugmesi(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->katlaBtn : nullptr;
}

QString ProductEditForm::varyantKimligi(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->kimlik : QString();
}

// varyantKimliginiYaz, test kancası: ekran testi kaydı taklit ediyor.
void ProductEditForm::varyantKimliginiYaz(int sira, const QString &kimlik)
{
    if (Varyant *v = varyant(sira)) v->kimlik = kimlik;
}

QLineEdit *ProductEditForm::varyantAlani(int sira, const QString &alan) const
{
    const Varyant *v = varyant(sira);
    return v ? v->alanlar.value(alan, nullptr) : nullptr;
}

QPushButton *ProductEditForm::barkodBilgiDugmesi(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->barkodBilgi : nullptr;
}

QLabel *ProductEditForm::barkodKatalogSatiri(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->barkodKatalog : nullptr;
}

void ProductEditForm::varyantBasliklariniYenile()
{
    for (int i = 0; i < m_varyantlar.size(); ++i) {
        m_varyantlar[i].baslik->setText(
            QString::fromUtf8("VARYANT %1").arg(i + 1));
    }
    m_varyantBos->setVisible(m_varyantlar.isEmpty());
    m_varyantKap->setVisible(!m_varyantlar.isEmpty());
    ozellikSatirlariniYenile();
    eksikleriYenile();
}

int ProductEditForm::varyantEkle()
{
    Varyant v;

    v.kutu = new QWidget;
    v.kutu->setObjectName("varyantKutu");
    v.kutu->setAttribute(Qt::WA_StyledBackground, true);
    v.kutu->setStyleSheet(
        "#varyantKutu { background:#FBFCFE; border:1px solid #E2E8F0;"
        " border-radius:10px; }");
    auto *vLay = new QVBoxLayout(v.kutu);
    vLay->setContentsMargins(16, 14, 16, 16);
    vLay->setSpacing(12);

    // ── BAŞLIK: KATLAMA OKU + "VARYANT N" + SİL ──
    //
    // HER VARYANT AYRI AYRI KAPANABİLİYOR. Üç varyantlı bir üründe
    // bütün kutular açıkken sayfa metrelerce uzuyor ve kullanıcı
    // üzerinde çalıştığı varyantı kaybediyordu. Yeni varyant
    // eklendiğinde ötekiler kendiliğinden kapanıyor.
    auto *ust = new QHBoxLayout;
    ust->setSpacing(10);

    v.katlaBtn = new QToolButton;
    v.katlaBtn->setObjectName("katlaBtn");
    v.katlaBtn->setCheckable(true);
    v.katlaBtn->setChecked(true);
    v.katlaBtn->setIcon(chevronIkonu(true));
    v.katlaBtn->setIconSize(QSize(kChevronBoyut, kChevronBoyut));
    v.katlaBtn->setCursor(Qt::PointingHandCursor);
    v.katlaBtn->setToolTip(QString::fromUtf8("Varyantı kapat/aç"));
    ust->addWidget(v.katlaBtn, 0, Qt::AlignVCenter);

    v.baslik = new QLabel;
    v.baslik->setObjectName("kartBaslik");
    v.baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    ust->addWidget(v.baslik, 0, Qt::AlignVCenter);
    ust->addStretch();

    auto *silBtn = new QPushButton(QString::fromUtf8("Varyantı Sil"));
    silBtn->setObjectName("tehlikeBtn");
    silBtn->setCursor(Qt::PointingHandCursor);
    ust->addWidget(silBtn);
    vLay->addLayout(ust);

    // GÖVDE AYRI KAPTA: katlama başlığı yerinde bırakıp yalnız
    // gövdeyi gizliyor.
    v.govde = new QWidget;
    auto *icLay = new QVBoxLayout(v.govde);
    icLay->setContentsMargins(0, 0, 0, 0);
    icLay->setSpacing(12);
    vLay->addWidget(v.govde);

    connect(v.katlaBtn, &QToolButton::toggled, v.govde,
            [katla = v.katlaBtn, govde = v.govde](bool acik) {
        govde->setVisible(acik);
        katla->setIcon(chevronIkonu(acik));
    });

    // ── VARYANTIN KALEMLERİ (ADR-0049 §1) ──
    //
    // ÜRÜN DÜZEYİNDE DEĞİL BURADA: satılan birim varyant ve pazaryeri
    // stoğu barkod başına soruluyor. Bağ üründe dururken bir ürünün
    // bütün varyantları aynı kalemlere bakıyor ve hepsi aynı stok
    // sayısını üretiyordu.
    {
        // İNCE ÇİZGİ: kalem bölümü varyantın fiyat ve kod alanlarından
        // ayrılıyor. Çizgisizken iki blok tek liste gibi okunuyordu.
        auto *cizgi = new QWidget;
        cizgi->setObjectName("bolumCizgisi");
        cizgi->setAttribute(Qt::WA_StyledBackground, true);
        cizgi->setFixedHeight(1);
        icLay->addWidget(cizgi);

        auto *kalemBaslik = new QHBoxLayout;
        kalemBaslik->setSpacing(10);
        auto *kb = new QLabel(QString::fromUtf8("Varyantın Kalemleri"));
        kb->setObjectName("varyantBolumBaslik");
        kalemBaslik->addWidget(kb);
        kalemBaslik->addStretch();

        auto *ekleKalemBtn = new QPushButton(
            QString::fromUtf8("+ Kalem Ekle"));
        ekleKalemBtn->setObjectName("kucukBtn");
        ekleKalemBtn->setCursor(Qt::PointingHandCursor);
        kalemBaslik->addWidget(ekleKalemBtn);

        auto *yeniKalemBtn = new QPushButton(
            QString::fromUtf8("+ Yeni Kalem Oluştur"));
        yeniKalemBtn->setObjectName("kucukBtn");
        yeniKalemBtn->setCursor(Qt::PointingHandCursor);
        yeniKalemBtn->setToolTip(QString::fromUtf8(
            "Bağlayacak kalem yoksa önce kalemi aç, sonra buraya dön."));
        kalemBaslik->addWidget(yeniKalemBtn);
        icLay->addLayout(kalemBaslik);

        v.kalemBos = new QLabel(QString::fromUtf8(
            "Bu varyant henüz kaleme bağlanmadı. Bağsız varyantın stoğu "
            "okunamıyor ve pazaryerine gönderilecek sayı çıkmıyor."));
        v.kalemBos->setObjectName("bosDurum");
        v.kalemBos->setWordWrap(true);
        icLay->addWidget(v.kalemBos);

        v.kalemTablo = new QTableWidget(0, 6);
        v.kalemTablo->setHorizontalHeaderLabels({
            QString::fromUtf8("KALEM"),
            QString::fromUtf8("STOK KODU"),
            QString::fromUtf8("BİRİM"),
            QString::fromUtf8("DEFTERDEKİ"),
            QString::fromUtf8("MİKTAR"),
            QString(),
        });
        v.kalemTablo->verticalHeader()->setVisible(false);
        v.kalemTablo->setShowGrid(false);
        v.kalemTablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
        v.kalemTablo->verticalHeader()->setDefaultSectionSize(44);
        {
            // KOLON GENİŞLİKLERİ AÇIKÇA: ResizeToContents hücre
            // WIDGET'ını ölçmüyor; miktar kutusu ve sil düğmesi widget
            // ve o kolonlar sıfıra yakın kalıp yazıyı kırpıyordu.
            auto *h = v.kalemTablo->horizontalHeader();
            h->setSectionResizeMode(0, QHeaderView::Stretch);
            h->setSectionResizeMode(1, QHeaderView::Stretch);
            for (int k = 2; k <= 5; ++k) {
                h->setSectionResizeMode(k, QHeaderView::Fixed);
            }
            v.kalemTablo->setColumnWidth(2, 92);
            v.kalemTablo->setColumnWidth(3, 112);
            v.kalemTablo->setColumnWidth(4, 112);
            v.kalemTablo->setColumnWidth(5, 84);
        }
        v.kalemTablo->hide();
        icLay->addWidget(v.kalemTablo);

        connect(ekleKalemBtn, &QPushButton::clicked, this,
                [this, kutu = v.kutu] {
            for (int i = 0; i < m_varyantlar.size(); ++i) {
                if (m_varyantlar[i].kutu == kutu) {
                    kalemEkle(i + 1);
                    return;
                }
            }
        });
        connect(yeniKalemBtn, &QPushButton::clicked, this,
                [this, kutu = v.kutu] {
            for (int i = 0; i < m_varyantlar.size(); ++i) {
                if (m_varyantlar[i].kutu != kutu) continue;
                // HANGİ VARYANTIN İSTEDİĞİ SAKLANIYOR: kalem ekranından
                // dönünce yeni kalem bu varyanta bağlanıyor.
                m_kalemIsteyenVaryant = i + 1;
                emit yeniKalemIstendi(m_sellerId);
                return;
            }
        });
    }


    auto *izgara = new QGridLayout;
    izgara->setHorizontalSpacing(14);
    izgara->setVerticalSpacing(12);
    for (int k = 0; k < 4; ++k) izgara->setColumnStretch(k, 1);

    auto kutuKur = [&](const QString &anahtar, const QString &etiket,
                       const QString &ipucu, int satir, int kolon) {
        auto *g = new QLineEdit;
        g->setObjectName("formInput");
        g->setPlaceholderText(ipucu);
        // DETAY KİPİNDE BARKOD VE SATICI KODU KİLİTLİ: ilan
        // açıldıktan sonra barkod pazaryerindeki kaydın kimliği.
        // Değişirse o ilanla bağımız kopar ve pazaryerinde ikinci bir
        // ürün açılır.
        // YALNIZ BARKOD: pazaryeri ilanı barkodla tanıyor,
        // değişirse o ilanla bağımız kopar. Satıcı kodu bizim iç
        // kodumuz ve değiştirilebilir.
        if (m_detayKipi && anahtar == "barcode") {
            g->setReadOnly(true);
            g->setProperty("kilitli", true);
            g->setToolTip(QString::fromUtf8(
                "Ürün yayında olduğu için değiştirilemiyor. Pazaryeri "
                "ilanı bu barkodla tanıyor."));
        }
        v.alanlar.insert(anahtar, g);
        izgara->addWidget(alanKutusu(etiket, g), satir, kolon, Qt::AlignTop);
        return g;
    };

    // ── VARYANT BİLGİLERİ BAŞLIĞI ──
    //
    // Varyant kalemlerinin hemen altında duruyor: üstteki blok
    // "bu varyant neyden yapılıyor", alttaki blok "bu varyant
    // pazaryerinde nasıl görünüyor" sorusunu cevaplıyor. Başlıksız
    // ikisi tek bir uzun form gibi okunuyordu.
    {
        auto *bilgiBaslik = new QLabel(
            QString::fromUtf8("VARYANT BİLGİLERİ"));
        bilgiBaslik->setObjectName("altBaslik");
        icLay->addWidget(bilgiBaslik);
    }

    // ── ETİKET EN ÜSTTE, KENDİ SATIRINDA ──
    //
    // Etiket varyantın NE OLDUĞUNU söylüyor ("38 Numara / Mavi");
    // barkod ve fiyatla aynı sırada durduğunda kutulardan biri gibi
    // okunuyordu. Üstte, geniş ve tek başına duruyor.
    {
        auto *etiketSatir = new QHBoxLayout;
        etiketSatir->setContentsMargins(0, 0, 0, 0);
        etiketSatir->setSpacing(10);

        auto *g = new QLineEdit;
        g->setObjectName("formInput");
        g->setPlaceholderText(QString::fromUtf8("örn. 38 Numara / Mavi"));
        g->setMaximumWidth(420);
        v.alanlar.insert("label", g);
        etiketSatir->addWidget(
            alanKutusu(QString::fromUtf8("Etiket"), g));
        etiketSatir->addStretch(1);
        icLay->addLayout(etiketSatir);
    }

    // SİSTEM KODU BURADA DEĞİL (ADR-0051 §1): ürünün alanı, genel
    // bilgilerde duruyor.

    // ── Barkod ve ⓘ ──
    {
        auto *barkodKap = new QWidget;
        auto *bLay = new QHBoxLayout(barkodKap);
        bLay->setContentsMargins(0, 0, 0, 0);
        bLay->setSpacing(6);

        auto *g = new QLineEdit;
        g->setObjectName("formInput");
        g->setPlaceholderText(QString::fromUtf8("8690000000000"));
        v.alanlar.insert("barcode", g);
        bLay->addWidget(g, 1);

        // AYNI ÇİZİM: satırdaki ⓘ ile üstteki ⓘ aynı simge olmalı.
        v.barkodBilgi = new QPushButton;
        v.barkodBilgi->setIcon(QIcon(bilgiSimgesi(false)));
        v.barkodBilgi->setIconSize(
            QSize(kBilgiSimgeBoyut, kBilgiSimgeBoyut));
        v.barkodBilgi->setObjectName("bilgiBtn");
        v.barkodBilgi->setFixedSize(30, 30);
        v.barkodBilgi->setCursor(Qt::PointingHandCursor);
        v.barkodBilgi->setToolTip(QString::fromUtf8(
            "Barkodu kanalların ortak ürün kataloğunda arar."));
        bLay->addWidget(v.barkodBilgi);

        izgara->addWidget(
            alanKutusu(QString::fromUtf8("Barkod *"), barkodKap),
            0, 0, Qt::AlignTop);
    }

    // SATICI KODU FİRMA GENELİNDE TEKİL (ADR-0051 §3): pazaryerleri
    // stok ve fiyat güncellemesini bu koda göre yapıyor.
    kutuKur("merchant_sku", QString::fromUtf8("Satıcı Kodu *"),
            QString::fromUtf8("kendi stok kodun"), 0, 1);

    kutuKur("list_price", QString::fromUtf8("İndirimsiz Fiyat (₺)"),
            QString::fromUtf8("109,90"), 0, 2);
    kutuKur("sale_price", QString::fromUtf8("İndirimli Fiyat (₺)"),
            QString::fromUtf8("89,90"), 0, 3);
    // GERÇEK STOK KULLANICININ GİRDİĞİ SAYI (ADR-0050 §1).
    //
    // Pazaryerine giden sayı depodaki mal değil, O KANALDA SATIŞA
    // AÇILAN miktar: aynı mal üç kanalda birden açılıyor, kampanya
    // için bir miktar ayrılıyor, yoldaki mal satışa açılıyor. Bağlı
    // kalemlerden hesaplanan sayı kaybolmuyor; kalem tablosundaki
    // "DEFTERDEKİ" kolonunda ve kutunun altındaki satırda duruyor.
    v.stok = kutuKur("stock", QString::fromUtf8("Gerçek Stok"),
                     QString::fromUtf8("pazaryerine gidecek miktar"),
                     1, 0);
    v.stok->setToolTip(QString::fromUtf8(
        "Bu varyantın pazaryerlerinde satışa açılacak miktarı. Depodaki "
        "mal bağlı kalemlerin defterinde duruyor; ikisi bilerek farklı "
        "olabilir."));
    connect(v.stok, &QLineEdit::textChanged, this,
            [this] { eksikleriYenile(); });
    kutuKur("vat_rate", QString::fromUtf8("KDV Oranı"),
            QString::fromUtf8("20"), 1, 1);

    icLay->addLayout(izgara);

    // KALEM DEFTERİNDEN HESAPLANAN SAYI AYRI SATIRDA (ADR-0050 §2):
    // kullanıcı girdiği stoğu neye göre ayarlayacağını buradan
    // okuyor. Gizli başlıyor; kayıt okunduğunda doluyor.
    v.kalemStok = new QLabel;
    v.kalemStok->setObjectName("ipucu");
    v.kalemStok->setWordWrap(true);
    v.kalemStok->hide();
    icLay->addWidget(v.kalemStok);

    // KATALOG SATIRI: ⓘ sonucunu yazıyor, gizli başlıyor.
    v.barkodKatalog = new QLabel;
    v.barkodKatalog->setObjectName("notSatiri");
    v.barkodKatalog->setWordWrap(true);
    v.barkodKatalog->hide();
    icLay->addWidget(v.barkodKatalog);

    auto *ekleSatir = new QHBoxLayout;
    ekleSatir->setSpacing(10);
    ekleSatir->addStretch();
    v.ekleBtn = new QPushButton(QString::fromUtf8("Ekle"));
    v.ekleBtn->setObjectName("kucukBtn");
    v.ekleBtn->setCursor(Qt::PointingHandCursor);
    v.ekleBtn->setToolTip(QString::fromUtf8(
        "Bu varyantın her kanalda hangi değerlerle gideceğini açar."));
    ekleSatir->addWidget(v.ekleBtn);
    icLay->addLayout(ekleSatir);

    // DETAY KİPİNDE "EKLE" YOK: ürün zaten yayında, pazaryeri
    // satırları açık geliyor. Düğme "burada henüz bir şey yok"
    // izlenimi veriyordu.
    if (m_detayKipi) v.ekleBtn->hide();

    v.kanalKap = new QWidget;
    v.kanalKap->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    auto *kkLay = new QVBoxLayout(v.kanalKap);
    kkLay->setContentsMargins(0, 0, 0, 0);
    // SATIRLAR ARASI BOŞLUK: altı pikselde satırlar birbirine yapışıp
    // tek blok gibi okunuyordu.
    kkLay->setSpacing(kKanalSatirBosluk);
    v.kanalKap->hide();
    icLay->addWidget(v.kanalKap);

    // ── VARYANTI GÜNCELLE (yalnız detay kipinde) ──
    //
    // YALNIZ BİZDE YAZIYOR, pazaryerine gitmiyor. Gönderim tek bir
    // yerden tetikleniyor: alttaki "Sistemde ve Pazaryerlerinde
    // Güncelle". Varyantın kendi düğmesi, uzun formda aşağı inip
    // yukarı çıkmadan tek varyantı kaydetmek için var.
    if (m_detayKipi) {
        auto *btnSatir = new QHBoxLayout;
        btnSatir->setContentsMargins(0, 4, 0, 0);
        btnSatir->addStretch(1);

        v.varyantGuncelleBtn = new QPushButton(
            QString::fromUtf8("Varyantı Güncelle"));
        v.varyantGuncelleBtn->setObjectName("kucukBtn");
        v.varyantGuncelleBtn->setCursor(Qt::PointingHandCursor);
        v.varyantGuncelleBtn->setToolTip(QString::fromUtf8(
            "Yalnız bu varyantı bizde günceller. Hiçbir pazaryerine "
            "istek gitmez."));
        connect(v.varyantGuncelleBtn, &QPushButton::clicked, this,
                [this] { kaydet(); });
        btnSatir->addWidget(v.varyantGuncelleBtn);
        icLay->addLayout(btnSatir);
    }

    qobject_cast<QVBoxLayout *>(m_varyantKap->layout())->addWidget(v.kutu);
    m_varyantlar.append(v);
    const int sira = m_varyantlar.size();

    connect(v.ekleBtn, &QPushButton::clicked, this, [this, kutu = v.kutu] {
        for (int i = 0; i < m_varyantlar.size(); ++i) {
            if (m_varyantlar[i].kutu == kutu) {
                kanalSatirlariniAc(i + 1);
                return;
            }
        }
    });
    connect(v.barkodBilgi, &QPushButton::clicked, this,
            [this, kutu = v.kutu] {
        for (int i = 0; i < m_varyantlar.size(); ++i) {
            if (m_varyantlar[i].kutu == kutu) {
                barkoduKatalogdaAra(i + 1);
                return;
            }
        }
    });
    connect(silBtn, &QPushButton::clicked, this, [this, kutu = v.kutu] {
        for (int i = 0; i < m_varyantlar.size(); ++i) {
            if (m_varyantlar[i].kutu != kutu) continue;
            kutu->hide();
            kutu->deleteLater();
            m_varyantlar.removeAt(i);
            varyantBasliklariniYenile();
            return;
        }
    });
    connect(v.alanlar.value("barcode"), &QLineEdit::textChanged, this,
            [this] { eksikleriYenile(); });
    connect(v.alanlar.value("merchant_sku"), &QLineEdit::textChanged, this,
            [this] { eksikleriYenile(); });

    // YENİ VARYANT AÇILIYOR, ÖTEKİLER KAPANIYOR.
    //
    // Üç varyantlı bir üründe bütün kutular açıkken sayfa metrelerce
    // uzuyor ve kullanıcı üzerinde çalıştığı varyantı kaybediyordu.
    if (m_varyantlar.size() > 1) {
        for (int i = 0; i < m_varyantlar.size() - 1; ++i) {
            if (m_varyantlar[i].katlaBtn) {
                m_varyantlar[i].katlaBtn->setChecked(false);
            }
        }
    }

    varyantBasliklariniYenile();
    return sira;
}

// kanalSatirininKipiniUygula, satırı okuma ya da düzeltme kipine alır.
void ProductEditForm::kanalSatirininKipiniUygula(KanalSatiri &s)
{
    for (auto it = s.alanlar.begin(); it != s.alanlar.end(); ++it) {
        QLineEdit *g = it.value();
        g->setEnabled(true);
        g->setReadOnly(!s.acik);
        const bool elle = s.elleYazilan.contains(it.key());
        g->setObjectName(elle ? "formInputElle" : "formInputKucuk");
        g->setToolTip(elle
            ? QString::fromUtf8("%1 — ELLE YAZILDI. Ortak değer değişse "
                                "bile korunuyor.").arg(alanAdi(it.key()))
            : QString::fromUtf8("%1 — ortak değerden türetildi.")
                  .arg(alanAdi(it.key())));
        // Stil yeniden uygulanıyor: objectName değişince Qt kendiliğinden
        // yenilemiyor.
        g->style()->unpolish(g);
        g->style()->polish(g);
    }
    s.duzenleBtn->setText(s.acik ? QString::fromUtf8("Tamam")
                                 : QString::fromUtf8("Düzenle"));

    // DETAY KİPİNDE BARKOD HER DURUMDA KİLİTLİ: satır açılsa bile
    // barkod açılmıyor. Pazaryeri ilanı onunla tanınıyor.
    if (m_detayKipi) {
        for (const QString &anahtar : {QString("barcode"),
                                       QString("merchant_sku")}) {
            if (QLineEdit *g = s.alanlar.value(anahtar)) {
                g->setReadOnly(true);
                g->setProperty("kilitli", true);
                g->style()->unpolish(g);
                g->style()->polish(g);
            }
        }
    }

    QStringList elleAdlari;
    for (const auto &t : kKanalAlanlari) {
        if (s.elleYazilan.contains(QLatin1String(t.anahtar))) {
            elleAdlari << alanAdi(QLatin1String(t.anahtar));
        }
    }
    if (!elleAdlari.isEmpty()) {
        const QString var = s.notlar->property("sunucuNotu").toString();
        QString metin = QString::fromUtf8("Elle yazılan: %1")
                            .arg(elleAdlari.join(", "));
        if (!var.isEmpty()) metin = var + QString::fromUtf8("\n") + metin;
        s.notlar->setText(metin);
        s.notlar->show();
    } else {
        const QString var = s.notlar->property("sunucuNotu").toString();
        s.notlar->setText(var);
        s.notlar->setVisible(!var.isEmpty());
    }
}

// kanalSatirininEtkinligi, o pazaryerine ürün gönderilip
// gönderilemeyeceğini ve gönderilemiyorsa SEBEBİNİ söyler.
//
// İKİ SEBEP VAR ve ikisi de veriden geliyor: pazaryerinin ürün
// gönderimi henüz yazılmadı (platform kaydındaki bayrak), ya da o
// pazaryerinde hesabı olan firma yok (bağlantı listesi). Kodda
// pazaryeri adı geçen tek bir koşul yok; beşinci pazaryeri
// bağlandığında bu fonksiyon değişmiyor.
void ProductEditForm::kanalSatirininEtkinligi(const Kanal &k, bool *etkin,
                                              QString *sebep) const
{
    if (!k.urunYukleme) {
        *etkin = false;
        *sebep = k.urunYuklemeNotu.isEmpty()
                     ? QString::fromUtf8(
                           "%1: ürün gönderimi yakında geliyor.").arg(k.ad)
                     : k.urunYuklemeNotu;
        return;
    }
    if (!k.bagli) {
        *etkin = false;
        *sebep = QString::fromUtf8(
            "%1: bağlı hesap yok. Bu pazaryerinde hesabı olan bir firma "
            "tanımlanana kadar ürün gönderilmiyor.").arg(k.ad);
        return;
    }
    *etkin = true;
    sebep->clear();
}

// kanalSatirlariniTazele, bağlantı listesi geldikten sonra açık
// satırların sönük/etkin durumunu yeniden hesaplar.
//
// GEREKLİ ÇÜNKÜ SIRA GARANTİ DEĞİL: satırlar çizilirken bağlantılar
// henüz gelmemiş olabiliyor. Gelmeden çizilen satır "bağlı hesap yok"
// diye sönük kalırdı.
void ProductEditForm::kanalSatirlariniTazele()
{
    QStringList olmasiGereken;
    for (const Kanal &k : m_kanallar) {
        bool etkin = true;
        QString sebep;
        kanalSatirininEtkinligi(k, &etkin, &sebep);
        if (etkin) olmasiGereken << k.kod;
    }

    for (int i = 0; i < m_varyantlar.size(); ++i) {
        Varyant &v = m_varyantlar[i];
        // SATIRI AÇILMAMIŞ VARYANTA DOKUNULMUYOR: kullanıcı "Ekle"ye
        // basmadan tablo kendiliğinden açılmamalı.
        if (!v.kanalSatirlariAcildi) continue;

        QStringList simdiki;
        for (const KanalSatiri &s : v.kanalSatirlari) simdiki << s.kanal;
        if (simdiki == olmasiGereken) continue;
        kanalSatirlariniAc(i + 1);
    }
}

void ProductEditForm::kanalSatiriniCiz(Varyant &v, KanalSatiri &s)
{
    const Kanal *k = nullptr;
    for (const Kanal &a : m_kanallar) {
        if (a.kod == s.kanal) k = &a;
    }
    const QString renk = k ? k->renk : kanalRengiTuret(s.kanal);

    s.kap = new QWidget;
    s.kap->setObjectName("kanalSatir");
    s.kap->setAttribute(Qt::WA_StyledBackground, true);
    // DİKEYDE SABİT: altındaki sarmalanan not satırı kaba sığmayınca
    // satırın kendisi eziliyor ve kutular on dört piksele düşüp yazıyı
    // kırpıyordu.
    s.kap->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    // EN AZ YÜKSEKLİK AÇIKÇA: satırın altındaki not sarmalandığında
    // yerleşim satırı kutularının altına indiriyor ve alt kenarlık
    // kırpılıyordu. 30 piksel kutu + 6+6 kenar boşluğu.
    s.kap->setMinimumHeight(42);
    // RENK VERİDEN: satırın zemini, kenarı ve kanal adı o kanalın
    // rengini taşıyor. Ton çok soluk — okunurluğu bozmadan satırın
    // hangi pazaryerine ait olduğunu bir bakışta söylüyor.
    // KALIN SOL ÇİZGİ YOK: zemin ve çerçeve zaten o pazaryerinin
    // rengini taşıyor. Kalın çizgi satırın başında süslü parantez
    // gibi duruyor ve bilgi taşımıyordu.
    s.kap->setStyleSheet(QString(
        "#kanalSatir { background:%1; border:1px solid %2;"
        " border-radius:8px; }")
            .arg(kanalTonu(renk, 7), kanalTonu(renk, 32)));
    s.kap->setProperty("kanalRenk", renk);
    s.kap->setProperty("kanal", s.kanal);

    auto *lay = new QHBoxLayout(s.kap);
    lay->setContentsMargins(kKanalKenarBosluk, 8, kKanalKenarBosluk, 8);
    lay->setSpacing(kKanalKolonBosluk);

    // ── TİK (yalnız detay kipinde) ──
    //
    // "Sistemde ve Pazaryerlerinde Güncelle" YALNIZ TİKLİ satırlara
    // gidiyor. Kullanıcı bir pazaryerindeki ilana dokunmak
    // istemeyebilir; dokunmamanın yolu tiki kaldırmak.
    //
    // TİKLİ AÇILIYOR: detay sayfasına girip güncelle demek,
    // varsayılan olarak "hepsini güncelle" demektir. Ana Ürünler'deki
    // hızlı toplu güncellemede tersi geçerli — orada tik kapalı
    // başlıyor çünkü kullanıcı listeden tek tek seçiyor.
    if (m_detayKipi) {
        s.tik = new TikKutusu(20);
        s.tik->setChecked(true);
        s.tik->setFixedWidth(20);
        s.tik->setToolTip(QString::fromUtf8(
            "Tikliyse bu pazaryerine gönderilir. Tiki kaldırırsan "
            "oradaki ilana dokunulmaz."));
        lay->addWidget(s.tik);
    }

    auto *ad = new QLabel(k ? k->ad : s.kanal);
    ad->setObjectName("kanalAdi");
    ad->setFixedWidth(kKanalAdGenislik);
    ad->setStyleSheet(QString("color:%1; font-size:12px; font-weight:800;")
                          .arg(renk));
    lay->addWidget(ad);

    for (const auto &t : kKanalAlanlari) {
        const QString anahtar = QLatin1String(t.anahtar);
        // HÜCRE SABİT GENİŞLİKTE: kutu + ⓘ yuvası. Başlık satırı da
        // aynı genişliği kullanıyor; kolon bu yüzden ne satırdan
        // satıra ne de başlıktan satıra kayıyor.
        auto *hucre = new QWidget;
        hucre->setFixedWidth(kanalHucreGen(t.genislik));
        auto *hLay = new QHBoxLayout(hucre);
        hLay->setContentsMargins(0, 0, 0, 0);
        hLay->setSpacing(kAlanBilgiBosluk);

        QLineEdit *g = kucukGiris(t.genislik, alanAdi(anahtar));
        g->setReadOnly(true);
        s.alanlar.insert(anahtar, g);
        hLay->addWidget(g);

        // ALAN BAŞINA ⓘ: o alanın değeri kanal kuralı yüzünden
        // değiştiyse SEBEBİ burada yazıyor. Tek bir not satırı,
        // hangi alanın neden değiştiğini göze göstermiyordu; kullanıcı
        // yedi kutunun hangisine bakacağını bilemiyordu.
        //
        // NOT YOKSA SİMGE DE YOK: her alanın yanında sürekli duran bir
        // simge, bilgi taşıdığı yeri saklıyor.
        auto *bilgi = new QLabel;
        bilgi->setObjectName("alanBilgi");
        bilgi->setFixedWidth(kAlanBilgiGen);
        bilgi->setAlignment(Qt::AlignCenter);
        bilgi->setPixmap(bilgiSimgesi(false));
        bilgi->setCursor(Qt::PointingHandCursor);
        // TIKLANINCA BALON AÇILIYOR: kuralı okumak için farenin
        // simgenin üstünde beklemesi gerekmiyor ve balon kendiliğinden
        // kapanmıyor.
        bilgi->installEventFilter(this);
        bilgi->setProperty("alanAnahtar", anahtar);
        bilgi->hide();
        s.alanBilgileri.insert(anahtar, bilgi);
        hLay->addWidget(bilgi);
        // ARTAN YER SAĞDA KALIYOR. ⓘ gizlendiğinde yerleşim onu
        // yok sayıyor ve kalan yirmi iki pikseli kutunun İKİ YANINA
        // paylaştırıyordu: kutu on bir piksel sağa kayıp başlığın
        // altından çıkıyordu.
        hLay->addStretch(1);

        lay->addWidget(hucre);
    }
    lay->addStretch();

    // ── PAZARYERİ DURUMU (yalnız detay kipinde) ──
    //
    // HAM STATÜ, çevrilmiyor (ADR-0054 §1). Satırın açık mı kapalı mı
    // olduğunu da bu söylüyor: rengi izin matrisinden geliyor.
    if (m_detayKipi) {
        s.durumRozet = new QLabel(QString::fromUtf8("—"));
        s.durumRozet->setObjectName("kanalDurumKapali");
        s.durumRozet->setAlignment(Qt::AlignCenter);
        s.durumRozet->setFixedWidth(kKanalDurumGen);
        s.durumRozet->setToolTip(QString::fromUtf8(
            "Pazaryerindeki ilan durumu. Yalnız satıştaki ilanlar bu "
            "sayfadan ortak güncellenebiliyor."));
        lay->addWidget(s.durumRozet);
    }

    s.duzenleBtn = new QPushButton(QString::fromUtf8("Düzenle"));
    s.duzenleBtn->setObjectName("kucukBtn");
    s.duzenleBtn->setFixedWidth(kKanalDugmeGen);
    s.duzenleBtn->setCursor(Qt::PointingHandCursor);
    // DETAY KİPİNDE "DÜZENLE" YOK: satır zaten açık ya da kapalı,
    // kararı ilan durumu veriyor. Düğme kullanıcıya kapalı bir
    // satırı açabileceğini söylüyordu.
    if (m_detayKipi) s.duzenleBtn->hide();
    lay->addWidget(s.duzenleBtn);

    auto *kutuKap = new QWidget;
    s.kutuKap = kutuKap;
    // DİKEYDE SABİT: en az boyut zincirin yukarısına bu şekilde
    // taşınıyor; taşınmazsa kaydırma alanı satırı kendi sınırının
    // altına sıkıştırıyor.
    kutuKap->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    auto *kkLay = new QVBoxLayout(kutuKap);
    kkLay->setContentsMargins(0, 0, 0, 0);
    kkLay->setSpacing(2);
    kkLay->addWidget(s.kap);

    s.notlar = new QLabel;
    s.notlar->setObjectName("notSatiri");
    s.notlar->setWordWrap(true);
    {
        // SARMALANAN YAZININ YÜKSEKLİĞİ GENİŞLİĞİNE BAĞLI: bu
        // söylenmezse yerleşim tek satır sanıp kabı dar tutuyor.
        QSizePolicy pol(QSizePolicy::Preferred, QSizePolicy::Minimum);
        pol.setHeightForWidth(true);
        s.notlar->setSizePolicy(pol);
    }
    s.notlar->hide();
    kkLay->addWidget(s.notlar);

    qobject_cast<QVBoxLayout *>(v.kanalKap->layout())->addWidget(kutuKap);

    // DETAY KİPİNDE BARKOD VE SATICI KODU KİLİTLİ: satır burada
    // çizildiği için kilit de burada kuruluyor; sonradan açılan
    // satırlar yoksa kilitsiz kalıyordu.
    // PAZARYERİ SATIRINDA BARKOD DA SATICI KODU DA KİLİTLİ.
    //
    // İkisi de o pazaryerindeki ilanın kimliği: pazaryeri ürünü
    // bunlarla tanıyor ve değişirse ilanla bağımız kopar. Varyantın
    // kendi satıcı kodu açık kalıyor — o bizim iç kodumuz.
    if (m_detayKipi) {
        const QString sebep = QString::fromUtf8(
            "Ürün yayında olduğu için değiştirilemiyor. Pazaryeri "
            "ilanı bu kodla tanıyor.");
        for (const QString &anahtar : {QString("barcode"),
                                       QString("merchant_sku")}) {
            if (QLineEdit *g = s.alanlar.value(anahtar)) {
                g->setReadOnly(true);
                g->setProperty("kilitli", true);
                g->setToolTip(sebep);
            }
        }
    }
}

void ProductEditForm::kanalSatirlariniAc(int sira)
{
    Varyant *v = varyant(sira);
    if (!v) return;
    v->kanalSatirlariAcildi = true;

    // Eski satırlar temizleniyor: kanal listesi değişmiş olabiliyor.
    auto *lay = qobject_cast<QVBoxLayout *>(v->kanalKap->layout());
    while (QLayoutItem *p = lay->takeAt(0)) {
        if (QWidget *w = p->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete p;
    }
    v->kanalSatirlari.clear();

    // YALNIZ ÜRÜN GÖNDERİLEBİLEN PAZARYERİ LİSTEYE GİRİYOR.
    //
    // API bağlantısı olmayan ya da ürün gönderimi henüz yazılmamış
    // pazaryeri hiç görünmüyor. Önce sönük satır açıyorduk; satırda
    // yapılacak bir şey olmadığı için tablo boş satırlarla uzuyor ve
    // dolu satırları aşağı itiyordu.
    QList<Kanal> etkinler;
    for (const Kanal &k : m_kanallar) {
        bool etkin = true;
        QString sebep;
        kanalSatirininEtkinligi(k, &etkin, &sebep);
        if (etkin) etkinler.append(k);
    }

    // BAŞLIK SATIRI: kolonların adı bir kez yazılıyor, her satırda
    // tekrar etmiyor. Genişlikler satırlarla AYNI; kolonlar bu yüzden
    // hizalı.
    if (!etkinler.isEmpty()) {
        auto *basliklar = new QWidget;
        auto *bLay = new QHBoxLayout(basliklar);
        bLay->setContentsMargins(kKanalKenarBosluk, 0, kKanalKenarBosluk, 0);
        bLay->setSpacing(kKanalKolonBosluk);

        // TİK YUVASI: satırda tik varsa başlıkta da aynı genişlikte
        // boş bir yuva duruyor, yoksa bütün kolonlar yirmi piksel
        // kayıyor.
        if (m_detayKipi) {
            auto *tikYuva = new QWidget;
            tikYuva->setFixedWidth(20);
            bLay->addWidget(tikYuva);
        }

        auto *bos = new QLabel(QString::fromUtf8("PAZARYERİ"));
        bos->setObjectName("kolonBasligi");
        bos->setFixedWidth(kKanalAdGenislik);
        bLay->addWidget(bos);

        for (const auto &t : kKanalAlanlari) {
            // BAŞLIK KUTUNUN ÜSTÜNE ORTALANIYOR, hücrenin değil:
            // hücre kutudan ⓘ yuvası kadar geniş, hücreye ortalanan
            // başlık kutudan dokuz piksel sağa kayardı.
            auto *hucre = new QWidget;
            hucre->setFixedWidth(kanalHucreGen(t.genislik));
            auto *hLay = new QHBoxLayout(hucre);
            hLay->setContentsMargins(0, 0, 0, 0);
            hLay->setSpacing(kAlanBilgiBosluk);

            auto *e = new QLabel(QString::fromUtf8(t.baslik));
            e->setObjectName("kolonBasligi");
            e->setFixedWidth(t.genislik);
            e->setAlignment(Qt::AlignCenter);
            hLay->addWidget(e);

            auto *yuva = new QWidget;
            yuva->setFixedWidth(kAlanBilgiGen);
            hLay->addWidget(yuva);

            bLay->addWidget(hucre);
        }
        bLay->addStretch();

        // PAZARYERİ DURUMU KOLONU: satırdaki rozetin tam üstünde,
        // aynı genişlikte.
        if (m_detayKipi) {
            auto *durum = new QLabel(
                QString::fromUtf8("PAZARYERİ DURUMU"));
            durum->setObjectName("kolonBasligi");
            durum->setFixedWidth(kKanalDurumGen);
            durum->setAlignment(Qt::AlignCenter);
            bLay->addWidget(durum);
        } else {
            auto *son = new QLabel;
            son->setFixedWidth(kKanalDugmeGen);
            bLay->addWidget(son);
        }
        lay->addWidget(basliklar);
    }

    for (const Kanal &k : etkinler) {
        KanalSatiri s;
        s.kanal = k.kod;
        kanalSatiriniCiz(*v, s);
        v->kanalSatirlari.append(s);
    }

    // ORTAK DEĞER ÖNCE OLDUĞU GİBİ YAZILIYOR, sonra sunucunun
    // önizlemesi üstüne geliyor. Ağ yanıtı gelene kadar satır boş
    // durmasın diye.
    for (KanalSatiri &s : v->kanalSatirlari) {
        for (auto it = s.alanlar.begin(); it != s.alanlar.end(); ++it) {
            QLineEdit *ortak = v->alanlar.value(it.key(), nullptr);
            if (ortak) it.value()->setText(ortak->text());
        }
        kanalSatirininKipiniUygula(s);

        QWidget *kap = s.kap;
        connect(s.duzenleBtn, &QPushButton::clicked, this,
                [this, sira, kap] {
            Varyant *vv = varyant(sira);
            if (!vv) return;
            for (KanalSatiri &ss : vv->kanalSatirlari) {
                if (ss.kap != kap) continue;
                if (ss.acik) {
                    // TAMAM: değişen alan ELLE YAZILMIŞ sayılıyor.
                    //
                    // KARŞILAŞTIRMA TÜRETİLMİŞ DEĞERLE: ortak değerle
                    // karşılaştırılsaydı sunucunun eklediği kanal son
                    // eki de "kullanıcı yazdı" sayılır ve o alan bir
                    // daha hiç yenilenmezdi.
                    for (auto it = ss.alanlar.begin();
                         it != ss.alanlar.end(); ++it) {
                        QString turetilmis =
                            ss.turetilmisDegerler.value(it.key());
                        if (turetilmis.isNull()) {
                            QLineEdit *ortak =
                                vv->alanlar.value(it.key(), nullptr);
                            turetilmis = ortak ? ortak->text() : QString();
                        }
                        if (it.value()->text() != turetilmis) {
                            ss.elleYazilan.insert(it.key());
                        }
                    }
                }
                ss.acik = !ss.acik;
                kanalSatirininKipiniUygula(ss);
                return;
            }
        });
    }

    // KURAL METNİ HEMEN YAZILIYOR: satır yeni açıldı, sunucudan not
    // gelmeden de her alanın kuralı görünmeli.
    kanalBilgiSimgeleriniTazele();

    // TÜRETİLMİŞ DEĞER SUNUCUDAN İSTENİYOR: barkodun sonuna hangi ekin
    // geleceğini, hangi kanalın kaç haneye tamamladığını ekran
    // bilmiyor. Kaydetmeyi beklemeden soruyor.
    kanalOnizlemesiniIste(sira);

    v->kanalKap->setVisible(!v->kanalSatirlari.isEmpty());
    if (v->kanalSatirlari.isEmpty()) {
        v->barkodKatalog->setText(QString::fromUtf8(
            "Ürün gönderilebilecek bağlı pazaryeri yok; kanal satırı "
            "açılmadı."));
        v->barkodKatalog->show();
    }
}

QWidget *ProductEditForm::kanalSatiri(int sira, const QString &kanal) const
{
    const Varyant *v = varyant(sira);
    if (!v) return nullptr;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        if (s.kanal == kanal) return s.kap;
    }
    return nullptr;
}

QLineEdit *ProductEditForm::kanalAlani(int sira, const QString &kanal,
                                       const QString &alan) const
{
    const Varyant *v = varyant(sira);
    if (!v) return nullptr;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        if (s.kanal == kanal) return s.alanlar.value(alan, nullptr);
    }
    return nullptr;
}

// kanalAlanBilgisi, bir alanın yanındaki ⓘ simgesi.
QLabel *ProductEditForm::kanalAlanBilgisi(int sira, const QString &kanal,
                                          const QString &alan) const
{
    const Varyant *v = varyant(sira);
    if (!v) return nullptr;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        if (s.kanal == kanal) return s.alanBilgileri.value(alan, nullptr);
    }
    return nullptr;
}

QPushButton *ProductEditForm::kanalDuzenleDugmesi(int sira,
                                                  const QString &kanal) const
{
    const Varyant *v = varyant(sira);
    if (!v) return nullptr;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        if (s.kanal == kanal) return s.duzenleBtn;
    }
    return nullptr;
}

QLabel *ProductEditForm::kanalNotSatiri(int sira, const QString &kanal) const
{
    const Varyant *v = varyant(sira);
    if (!v) return nullptr;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        if (s.kanal == kanal) return s.notlar;
    }
    return nullptr;
}

void ProductEditForm::kanalDegerleriniCiz(const QJsonObject &kurulum)
{
    for (const auto &dv : kurulum["values"].toArray()) {
        const QJsonObject d = dv.toObject();
        const int sira = d["variant_position"].toInt();
        const QString kanalKodu = d["channel"].toString();
        Varyant *v = varyant(sira);
        if (!v) continue;

        for (KanalSatiri &s : v->kanalSatirlari) {
            if (s.kanal != kanalKodu) continue;

            // SUNUCUNUN ELLE YAZILMIŞ BAYRAKLARI: hangi alanın
            // kullanıcı tarafından yazıldığını kayıt söylüyor.
            const QJsonObject bayrak = d["overridden"].toObject();
            for (const auto &t : kKanalAlanlari) {
                const QString anahtar = QLatin1String(t.anahtar);
                if (bayrak[anahtar].toBool()) s.elleYazilan.insert(anahtar);
            }

            for (auto it = s.alanlar.begin(); it != s.alanlar.end(); ++it) {
                // ELLE YAZILAN KORUNUYOR: ortak değer değişse bile
                // yeniden hesaplanmıyor. Korunmasaydı kullanıcının
                // düzeltmesi sessizce geri alınırdı.
                if (s.elleYazilan.contains(it.key())) continue;
                if (d.contains(it.key())) {
                    it.value()->setText(d[it.key()].toString());
                }
            }

            // NOTICES: kanal kuralı yüzünden değişen alanlar satırın
            // altına yazılıyor. SESSİZ KIRPMA YOK.
            s.alanNotlari.clear();

            QStringList notlar;
            for (const auto &nv : d["notices"].toArray()) {
                const QJsonObject n = nv.toObject();
                const QString alan = n["field"].toString();
                const QString metin =
                    QString::fromUtf8("%1: \"%2\" yerine \"%3\" "
                                      "gidecek — %4")
                        .arg(alanAdi(alan), n["original"].toString(),
                             n["applied"].toString(), n["reason"].toString());
                notlar << metin;
                s.alanNotlari.insert(alan, metin);
            }
            s.notlar->setProperty("sunucuNotu",
                                  notlar.join(QString::fromUtf8("\n")));
            kanalSatirininKipiniUygula(s);
            kanalBilgiSimgeleriniTazele();
        }
    }
    eksikleriYenile();
}

// ── Kanallar bölümü ────────────────────────────────────────────────

const ProductEditForm::KanalKutusu *ProductEditForm::kanal(
    const QString &kod) const
{
    for (const KanalKutusu &k : m_kanalKutulari) {
        if (k.kanal == kod) return &k;
    }
    return nullptr;
}

ProductEditForm::KanalKutusu *ProductEditForm::kanal(const QString &kod)
{
    for (KanalKutusu &k : m_kanalKutulari) {
        if (k.kanal == kod) return &k;
    }
    return nullptr;
}

QWidget *ProductEditForm::kanalKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->kutu : nullptr;
}

QCheckBox *ProductEditForm::kanalSecimKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->secim : nullptr;
}

// kanalSaticiKutusu, bir pazaryerinin altındaki satıcı seçim kutusu.
QCheckBox *ProductEditForm::kanalSaticiKutusu(const QString &kod,
                                              const QString &saticiId) const
{
    const KanalKutusu *k = kanal(kod);
    if (!k) return nullptr;
    return k->saticiSecimleri.value(saticiId, nullptr);
}

QLabel *ProductEditForm::kanalDestekYazisi(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->destekYazi : nullptr;
}

QLineEdit *ProductEditForm::kanalKategoriKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->kategori : nullptr;
}

QString ProductEditForm::kanalKategoriKimligi(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->kategoriKimlik : QString();
}

QLabel *ProductEditForm::kanalKategoriYolu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->kategoriYol : nullptr;
}

QWidget *ProductEditForm::kanalZorunluKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->zorunluKap : nullptr;
}

QLabel *ProductEditForm::kanalKategoriUyarisi(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->kategoriUyari : nullptr;
}

QLabel *ProductEditForm::kanalZorunluBasligi(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->zorunluBaslik : nullptr;
}

QComboBox *ProductEditForm::kanalOzellikKutusu(const QString &kod,
                                               const QString &oznitelikKimlik,
                                               int varyantSira) const
{
    const KanalKutusu *k = kanal(kod);
    if (!k) return nullptr;
    return k->ozellikler.value(
        QString("%1#%2").arg(oznitelikKimlik).arg(varyantSira), nullptr);
}

QPushButton *ProductEditForm::kanalOpsiyonelBasligi(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->opsiyonelBaslik : nullptr;
}

QWidget *ProductEditForm::kanalOpsiyonelKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->opsiyonelKap : nullptr;
}

QWidget *ProductEditForm::kanalSaticiKutusu(const QString &kod) const
{
    const KanalKutusu *k = kanal(kod);
    return k ? k->saticiKap : nullptr;
}

QString ProductEditForm::kanalRengi(const QString &kod) const
{
    for (const Kanal &k : m_kanallar) {
        if (k.kod == kod) return k.renk;
    }
    return QString();
}

void ProductEditForm::kanallariCiz(const QJsonArray &kanallar)
{
    auto *lay = qobject_cast<QVBoxLayout *>(m_kanalKap->layout());
    while (QLayoutItem *p = lay->takeAt(0)) {
        if (QWidget *w = p->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete p;
    }
    m_kanallar.clear();
    m_kanalKutulari.clear();

    for (const auto &kv : kanallar) {
        const QJsonObject o = kv.toObject();
        Kanal k;
        k.kod = o["channel"].toString();
        if (k.kod.isEmpty()) continue;
        k.ad = o["label"].toString();
        if (k.ad.isEmpty()) k.ad = k.kod;
        // RENK VERİDEN GELİYOR; kayıt renk taşımıyorsa kanal kodundan
        // türetiliyor. Kodda kanal adı geçen koşul yok.
        k.renk = o["color"].toString();
        if (k.renk.isEmpty()) k.renk = kanalRengiTuret(k.kod);
        k.urunYukleme = o.contains("product_upload")
                            ? o["product_upload"].toBool()
                            : true;
        k.urunYuklemeNotu = o["product_upload_note"].toString();
        // BAĞLANTI BAYRAĞI: kayıt taşıyorsa oradan, taşımıyorsa
        // bağlantı listesi gelince kanalSaticilariniUygula yazıyor.
        k.bagli = o["connected"].toBool();
        m_kanallar.append(k);
    }

    for (const Kanal &k : m_kanallar) {
        KanalKutusu kk;
        kk.kanal = k.kod;

        kk.kutu = new QWidget;
        kk.kutu->setObjectName("kanalKutu");
        kk.kutu->setAttribute(Qt::WA_StyledBackground, true);
        // PAZARYERİ KENDİ RENGİNDE AÇILIYOR: seçilmemişken çok soluk
        // bir ton, seçilince hem zemin hem çerçeve koyulaşıyor. Önceki
        // hâlinde yalnız sol kenarda ince bir çizgi vardı ve hangi
        // pazaryerinin seçili olduğu uzaktan görünmüyordu.
        kk.kutu->setProperty("kanalRenk", k.renk);
        auto zeminiYaz = [kutu = kk.kutu, renk = k.renk](bool secili) {
            kutu->setStyleSheet(QString(
                "#kanalKutu { background:%1; border:1px solid %2;"
                " border-radius:10px; }")
                    .arg(kanalTonu(renk, secili ? 9 : 3),
                         kanalTonu(renk, secili ? 45 : 16)));
        };
        zeminiYaz(false);

        auto *kLay = new QVBoxLayout(kk.kutu);
        kLay->setContentsMargins(16, 12, 16, 14);
        kLay->setSpacing(10);

        auto *ust = new QHBoxLayout;
        ust->setSpacing(10);

        kk.secim = new QCheckBox(k.ad);
        kk.secim->setStyleSheet(QString("color:%1; font-weight:800;")
                                    .arg(k.renk));
        connect(kk.secim, &QCheckBox::toggled, kk.kutu,
                [zeminiYaz](bool secili) { zeminiYaz(secili); });
        ust->addWidget(kk.secim);
        ust->addStretch();
        kLay->addLayout(ust);

        // EŞLEŞME UYARISI KENDİ PAZARYERİNİN KUTUSUNDA.
        //
        // Önce bütün pazaryerlerinin uyarısı tek metinde birleşip
        // SİSTEM KATEGORİSİNİN altında yazıyordu. Orası o uyarının
        // yeri değil: kullanıcı kategoriyi seçtiği yerde başka bir
        // pazaryerinin eksiğini okuyor, hangi kutuya bakacağını
        // bilemiyordu.
        kk.kategoriUyari = new QLabel;
        kk.kategoriUyari->setObjectName("akilliKategoriUyari");
        kk.kategoriUyari->setWordWrap(true);
        kk.kategoriUyari->hide();
        kLay->addWidget(kk.kategoriUyari);

        if (!k.urunYukleme) {
            // GİZLENMİYOR, SEBEBİ YAZILIYOR: kullanıcı bağladığı kanalı
            // listede göremezse bağlantının bozuk olduğunu sanıyor.
            kk.secim->setEnabled(false);
            kk.secim->setToolTip(QString::fromUtf8(
                "Bu kanala ürün yükleme desteği henüz yok."));
            kk.destekYazi = new QLabel(
                k.urunYuklemeNotu.isEmpty()
                    ? QString::fromUtf8(
                          "Bu kanala ürün yükleme desteği henüz yok; "
                          "bağlantı çalışıyor, yalnız ürün gönderimi "
                          "yazılmadı.")
                    : k.urunYuklemeNotu);
            kk.destekYazi->setObjectName("bosDurum");
            kk.destekYazi->setWordWrap(true);
            kLay->addWidget(kk.destekYazi);
        } else {
            kk.govde = new QWidget;
            auto *govdeLay = new QVBoxLayout(kk.govde);
            govdeLay->setContentsMargins(0, 0, 0, 0);
            govdeLay->setSpacing(10);

            // ── KATEGORİ VE ÖZELLİKLER ──
            {
                QVBoxLayout *gLay = nullptr;
                QWidget *altKutu = altKutuKur(
                    QString::fromUtf8("KATEGORİ VE ÖZELLİKLER"), &gLay);

                auto *kategoriEtiket = new QLabel(
                    QString::fromUtf8("%1 kategorisi").arg(k.ad));
                kategoriEtiket->setObjectName("alanEtiket");
                gLay->addWidget(kategoriEtiket);

                kk.kategori = new QLineEdit;
                kk.kategori->setObjectName("formInput");
                kk.kategori->setReadOnly(true);
                kk.kategori->setCursor(Qt::PointingHandCursor);
                kk.kategori->setPlaceholderText(QString::fromUtf8(
                    "— önce sistem kategorisi seç —"));
                kk.kategori->setToolTip(QString::fromUtf8(
                    "Eşleşmeden gelen pazaryeri kategorisi. Kutuya "
                    "tıklayıp bu pazaryerinin ağacından başka bir "
                    "kategori seçebilirsin."));
                // KUTU TIKLANINCA O PAZARYERİNİN AĞACI AÇILIYOR.
                // Hangi kutudan açıldığını özellik söylüyor; tek panel
                // bütün pazaryerleri için kullanılıyor.
                kk.kategori->setProperty("kanalKodu", k.kod);
                kk.kategori->installEventFilter(this);
                gLay->addWidget(kk.kategori);

                kk.kategoriYol = new QLabel;
                kk.kategoriYol->setObjectName("ipucu");
                kk.kategoriYol->setWordWrap(true);
                gLay->addWidget(kk.kategoriYol);

                // ZORUNLULAR ÜSTTE ve BAŞLIKLI.
                //
                // Başlıksızken zorunlu alanlar kategori kutusunun
                // devamı gibi okunuyor ve hangisinin doldurulmadan
                // gönderim olmayacağı görünmüyordu.
                kk.zorunluBaslik = new QLabel(
                    QString::fromUtf8("Zorunlu Alanlar"));
                kk.zorunluBaslik->setObjectName("zorunluBaslik");
                kk.zorunluBaslik->hide();
                gLay->addWidget(kk.zorunluBaslik);

                // KAP DİKEY, İÇİNDE BÖLÜM BÖLÜM IZGARALAR.
                //
                // Önce hepsi tek ızgaraydı: ortak alan ile varyant
                // başına sorulan alan aynı satıra karışıyor, "Cinsiyet"
                // yukarıda "Numara" aşağıda kalıyordu. Artık ortak
                // alanlar üstte, altında her varyant kendi başlığıyla.
                kk.zorunluKap = new QWidget;
                auto *zLay = new QVBoxLayout(kk.zorunluKap);
                zLay->setContentsMargins(0, 0, 0, 0);
                zLay->setSpacing(12);
                gLay->addWidget(kk.zorunluKap);

                // OPSİYONELLER KAPALI ve sayısı başlıkta.
                kk.opsiyonelBaslik = new QPushButton;
                kk.opsiyonelBaslik->setObjectName("katlanirBaslik");
                kk.opsiyonelBaslik->setCursor(Qt::PointingHandCursor);
                kk.opsiyonelBaslik->setCheckable(true);
                kk.opsiyonelBaslik->setChecked(false);
                kk.opsiyonelBaslik->setText(
                    QString::fromUtf8("▸  Opsiyonel Alanlar (0)"));
                kk.opsiyonelBaslik->hide();
                gLay->addWidget(kk.opsiyonelBaslik);

                kk.opsiyonelKap = new QWidget;
                auto *oLay = new QVBoxLayout(kk.opsiyonelKap);
                oLay->setContentsMargins(0, 0, 0, 0);
                oLay->setSpacing(12);
                kk.opsiyonelKap->hide();
                gLay->addWidget(kk.opsiyonelKap);

                QWidget *opsKap = kk.opsiyonelKap;
                QPushButton *opsBtn = kk.opsiyonelBaslik;
                connect(opsBtn, &QPushButton::toggled, this,
                        [opsKap, opsBtn](bool acik) {
                    opsKap->setVisible(acik);
                    QString t = opsBtn->text();
                    t.replace(QString::fromUtf8("▸"),
                              QString::fromUtf8("▾"));
                    if (!acik) {
                        t.replace(QString::fromUtf8("▾"),
                                  QString::fromUtf8("▸"));
                    }
                    opsBtn->setText(t);
                });

                govdeLay->addWidget(altKutu);
            }

            // ── SATICI ──
            {
                QVBoxLayout *gLay = nullptr;
                QWidget *altKutu = altKutuKur(
                    QString::fromUtf8("SATICI VE GÖNDERİM ŞABLONU"), &gLay);

                kk.saticiKap = new QWidget;
                auto *sLay = new QVBoxLayout(kk.saticiKap);
                sLay->setContentsMargins(0, 0, 0, 0);
                sLay->setSpacing(8);
                gLay->addWidget(kk.saticiKap);

                govdeLay->addWidget(altKutu);
            }

            kk.govde->hide();
            kLay->addWidget(kk.govde);

            QWidget *govde = kk.govde;
            connect(kk.secim, &QCheckBox::toggled, this,
                    [this, govde](bool secili) {
                govde->setVisible(secili);
                eksikleriYenile();
            });
        }

        lay->addWidget(kk.kutu);
        m_kanalKutulari.append(kk);
    }

    kanalKutulariniTazele();
    kanalKategorileriniUygula();
    eksikleriYenile();
}

// kanalKutulariniTazele, ürün gönderilemeyecek pazaryerinin kutusunu
// listeden kaldırır.
//
// VARYANT SATIRLARIYLA AYNI KURAL: API bağlantısı olmayan ya da ürün
// gönderimi henüz yazılmamış pazaryeri görünmüyor. İki yerde ayrı
// davransaydı kullanıcı üstte olmayan bir pazaryerini altta seçerdi.
//
// SAKLANAN KUTUNUN SEÇİMİ DE DÜŞÜYOR: görünmeyen kutu işaretli
// kalsaydı kayıt isteğine göremediği bir pazaryeri girerdi.
void ProductEditForm::kanalKutulariniTazele()
{
    int gorunen = 0;
    for (const KanalKutusu &kk : m_kanalKutulari) {
        const Kanal *k = nullptr;
        for (const Kanal &a : m_kanallar) {
            if (a.kod == kk.kanal) k = &a;
        }
        bool etkin = false;
        QString sebep;
        if (k) kanalSatirininEtkinligi(*k, &etkin, &sebep);
        if (!etkin && kk.secim && kk.secim->isChecked()) {
            kk.secim->setChecked(false);
        }
        if (kk.kutu) kk.kutu->setVisible(etkin);
        if (etkin) ++gorunen;
    }
    m_kanalBos->setVisible(gorunen == 0);
    m_kanalKap->setVisible(gorunen > 0);
}

void ProductEditForm::kanalOzellikleriniCiz(const QString &kod,
                                            const QJsonObject &form)
{
    KanalKutusu *k = kanal(kod);
    if (!k || !k->zorunluKap) return;
    k->ozellikFormu = form;

    // İÇ İÇE YERLEŞİM TEMİZLENİYOR: kap artık dikey ve içinde bölüm
    // başına ayrı ızgara var; yalnız üst seviyeyi boşaltmak alttaki
    // kutuları ayakta bırakırdı.
    std::function<void(QLayout *)> bosalt = [&](QLayout *lay) {
        while (QLayoutItem *p = lay->takeAt(0)) {
            if (QWidget *w = p->widget()) {
                w->hide();
                w->deleteLater();
            }
            if (QLayout *ic = p->layout()) bosalt(ic);
            delete p;
        }
    };
    bosalt(k->zorunluKap->layout());
    bosalt(k->opsiyonelKap->layout());
    k->ozellikler.clear();

    if (!form["fetched"].toBool(true)) {
        // ŞEMA ÇEKİLEMEDİYSE BOŞ FORM GÖSTERİLMİYOR, SEBEBİ YAZILIYOR.
        auto *uyari = new QLabel(QString::fromUtf8(
            "Bu kanalın öznitelik listesi çekilemedi. Liste gelmeden "
            "zorunlu alanlar bilinemiyor ve gönderim hazırlanmıyor."));
        uyari->setObjectName("bosDurum");
        uyari->setWordWrap(true);
        qobject_cast<QVBoxLayout *>(k->zorunluKap->layout())
            ->addWidget(uyari);
        k->opsiyonelBaslik->hide();
        eksikleriYenile();
        return;
    }

    // ozellikHucresi, bir özniteliği ızgaranın bir gözüne çizer.
    //
    // ETİKET KUTUNUN ÜSTÜNDE, yanında değil: dört kolonda yan yana
    // duran etiket+kutu çiftleri kolon genişliğini ikiye bölüyor ve
    // ikisi de okunmuyordu.
    //
    // "VARYANT N" ARTIK ALANIN ALTINDA YAZMIYOR: hangi varyanta ait
    // olduğunu bölüm başlığı söylüyor.
    auto ozellikHucresi = [this, k](QGridLayout *izgara,
                                    const QJsonObject &o,
                                    int varyantSira, int sira) {
        auto *hucre = new QWidget;
        auto *lay = new QVBoxLayout(hucre);
        lay->setContentsMargins(0, 0, 0, 0);
        lay->setSpacing(6);

        QString etiketMetni = o["name"].toString();
        if (o["required"].toBool()) etiketMetni += QString::fromUtf8(" *");

        auto *e = new QLabel(etiketMetni);
        e->setObjectName("alanEtiket");
        e->setWordWrap(true);
        lay->addWidget(e);

        auto *kutu = new QComboBox;
        kutu->setObjectName("formInput");
        kutu->setView(new QListView);
        // SERBEST METNE KAPALI ALANDA YAZILAMIYOR: kanal listesinde
        // olmayan değer sessizce düşüyor.
        kutu->setEditable(o["allows_custom_value"].toBool());
        if (kutu->isEditable()) kutu->setInsertPolicy(QComboBox::NoInsert);
        kutu->addItem(QString::fromUtf8("— seç —"), QString());
        for (const auto &ov : o["options"].toArray()) {
            const QJsonObject op = ov.toObject();
            kutu->addItem(op["label"].toString(), op["value"].toString());
        }
        connect(kutu, &QComboBox::currentIndexChanged, this,
                [this](int) { eksikleriYenile(); });
        lay->addWidget(kutu);

        const QString anahtar = QString("%1#%2")
                                    .arg(o["id"].toString())
                                    .arg(varyantSira);
        k->ozellikler.insert(anahtar, kutu);
        izgara->addWidget(hucre, sira / kOzellikKolonSayisi,
                          sira % kOzellikKolonSayisi, Qt::AlignTop);
    };

    // bolumEkle, bir başlık ve altına dört kolonluk ızgara koyar.
    auto bolumEkle = [&](QWidget *kap, const QString &baslik,
                         const QList<QJsonObject> &liste, int varyantSira) {
        if (liste.isEmpty()) return;
        auto *dikey = qobject_cast<QVBoxLayout *>(kap->layout());

        if (!baslik.isEmpty()) {
            auto *e = new QLabel(baslik);
            e->setObjectName("ozellikGrupBasligi");
            dikey->addWidget(e);
        }

        auto *izgara = new QGridLayout;
        izgara->setContentsMargins(0, 0, 0, 0);
        izgara->setHorizontalSpacing(14);
        izgara->setVerticalSpacing(12);
        for (int c = 0; c < kOzellikKolonSayisi; ++c) {
            izgara->setColumnStretch(c, 1);
        }
        int sira = 0;
        for (const QJsonObject &o : liste) {
            ozellikHucresi(izgara, o, varyantSira, sira++);
        }
        dikey->addLayout(izgara);
    };

    // ORTAK ALANLAR ÜSTTE, VARYANT BAŞINA SORULANLAR ALTINDA.
    //
    // Hepsi tek ızgaradayken ortak alan ile varyant alanı aynı satıra
    // karışıyordu: "Cinsiyet" yukarıda, aynı varyantın "Numara"sı bir
    // alt satırda, ikinci varyantınki üç kolon ötede. Hangi kutunun
    // hangi varyanta ait olduğu ancak altındaki küçük yazıdan
    // anlaşılıyordu.
    auto bolumleriCiz = [&](QWidget *kap, const QJsonArray &liste) {
        QList<QJsonObject> ortak;
        QList<QJsonObject> varyantlik;
        for (const auto &av : liste) {
            const QJsonObject o = av.toObject();
            if (o["variant_axis"].toBool()) varyantlik << o;
            else ortak << o;
        }

        bolumEkle(kap, QString(), ortak, 0);

        const int adet = qMax(1, m_varyantlar.size());
        for (int i = 1; i <= adet; ++i) {
            bolumEkle(kap, QString::fromUtf8("Varyant %1").arg(i),
                      varyantlik, i);
        }
    };

    bolumleriCiz(k->zorunluKap, form["required"].toArray());
    const QJsonArray ops = form["optional"].toArray();
    bolumleriCiz(k->opsiyonelKap, ops);

    // SAYI BAŞLIKTA: kaç alanın kapalı durduğu görünmeden kullanıcı
    // bölümü hiç açmıyor.
    if (k->zorunluBaslik) {
        k->zorunluBaslik->setVisible(!form["required"].toArray().isEmpty());
    }
    k->opsiyonelBaslik->setVisible(!ops.isEmpty());
    k->opsiyonelBaslik->setChecked(false);
    k->opsiyonelBaslik->setText(
        QString::fromUtf8("▸  Opsiyonel Alanlar (%1)").arg(ops.size()));
    k->opsiyonelKap->hide();

    eksikleriYenile();
}

void ProductEditForm::ozellikSatirlariniYenile()
{
    for (KanalKutusu &k : m_kanalKutulari) {
        if (k.ozellikFormu.isEmpty()) continue;
        kanalOzellikleriniCiz(k.kanal, k.ozellikFormu);
    }
}

void ProductEditForm::kanalSaticilariniCiz(const QString &kod,
                                           const QJsonArray &saticilar)
{
    KanalKutusu *k = kanal(kod);
    if (!k || !k->saticiKap) return;

    auto *lay = qobject_cast<QVBoxLayout *>(k->saticiKap->layout());
    while (QLayoutItem *p = lay->takeAt(0)) {
        if (QWidget *w = p->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete p;
    }
    k->saticiSecimleri.clear();
    k->saticiSablonlari.clear();

    if (saticilar.isEmpty()) {
        auto *bos = new QLabel(QString::fromUtf8(
            "Bu pazaryerinde tanımlı satıcı yok. Satıcı, ürünü kendi "
            "pazaryeri hesabında listeleyen taraf; bağlantısı olmadan "
            "gönderim hazırlanmıyor."));
        bos->setObjectName("bosDurum");
        bos->setWordWrap(true);
        lay->addWidget(bos);
        eksikleriYenile();
        return;
    }

    for (const auto &sv : saticilar) {
        const QJsonObject s = sv.toObject();
        const QString kimlik = s["id"].toString();

        auto *satir = new QWidget;
        auto *sLay = new QHBoxLayout(satir);
        sLay->setContentsMargins(0, 0, 0, 0);
        sLay->setSpacing(10);

        auto *secim = new QCheckBox(s["name"].toString());
        secim->setMinimumWidth(200);
        sLay->addWidget(secim);
        k->saticiSecimleri.insert(kimlik, secim);

        const QJsonArray sablonlar = s["templates"].toArray();
        if (sablonlar.isEmpty()) {
            // ŞABLONSUZ SATICI UYARILIYOR ve şablonun nereden
            // ekleneceği söyleniyor.
            auto *uyari = new QLabel(QString::fromUtf8(
                "şablon tanımlı değil — Aktarım Şablonları'ndan ekle"));
            uyari->setObjectName("notSatiri");
            uyari->setWordWrap(true);
            sLay->addWidget(uyari, 1);

            auto *git = new QPushButton(
                QString::fromUtf8("Aktarım Şablonları"));
            git->setObjectName("kucukBtn");
            git->setCursor(Qt::PointingHandCursor);
            connect(git, &QPushButton::clicked, this,
                    [this] { emit aktarimSablonlariIstendi(); });
            sLay->addWidget(git);
        } else {
            auto *kutu = new QComboBox;
            kutu->setObjectName("formInput");
            kutu->setView(new QListView);
            for (const auto &tv : sablonlar) {
                const QJsonObject t = tv.toObject();
                kutu->addItem(t["name"].toString(), t["id"].toString());
            }
            sLay->addWidget(kutu, 1);
            k->saticiSablonlari.insert(kimlik, kutu);
        }

        connect(secim, &QCheckBox::toggled, this,
                [this](bool) { eksikleriYenile(); });

        lay->addWidget(satir);
    }

    eksikleriYenile();
}

// ── Form durumu ────────────────────────────────────────────────────

// doluMu, formda kullanıcının girdiği bir şey var mı.
//
// SAYFADAN ÇIKIP DÖNÜNCE FORMUN SİLİNMEMESİ İÇİN. Kullanıcı ürün
// girerken başka bir sayfaya geçebiliyor (sipariş geldi, kalem açması
// gerekti); dönüşte yarım kalan form yerinde durmalı. Yalnız
// kaydedildikten sonra temizleniyor.
bool ProductEditForm::doluMu() const
{
    if (m_baslik && !m_baslik->text().trimmed().isEmpty()) return true;
    if (m_aciklama && !m_aciklama->toPlainText().trimmed().isEmpty()) {
        return true;
    }
    for (const Varyant &v : m_varyantlar) {
        if (!v.kalemler.isEmpty()) return true;
    }
    if (!m_gorseller.isEmpty()) return true;
    if (m_akilliKategoriArama &&
        !m_akilliKategoriArama->text().trimmed().isEmpty()) {
        return true;
    }
    if (m_kategori && m_kategori->currentIndex() > 0) return true;
    if (m_sahip && m_sahip->currentIndex() > 0) return true;
    return false;
}

void ProductEditForm::formuTemizle()
{
    m_baslik->clear();
    m_aciklama->clear();
    m_kategori->setCurrentIndex(0);
    // AKILLI SEÇİM DE SIFIRLANIYOR: form yeniden açıldığında önceki
    // ürünün kategorisi görünüp kaydedilmeye hazır duruyordu.
    m_akilliKategoriPazaryeri.clear();
    m_akilliKategoriKimlik.clear();
    m_akilliKategoriSecim = QJsonObject();
    kanalKategorileriniUygula();
    if (m_akilliKategoriArama) {
        QSignalBlocker sus(m_akilliKategoriArama);
        m_akilliKategoriArama->clear();
        m_akilliKategoriArama->setToolTip(QString());
    }
    if (m_akilliKategoriUyari) {
        m_akilliKategoriUyari->clear();
        m_akilliKategoriUyari->hide();
    }
    m_sistemKodu->clear();
    m_marka->setCurrentIndex(0);
    m_marka->setCurrentText(QString());
    m_sahip->setCurrentIndex(0);
    m_gorseller.clear();
    m_gorselUrl->clear();
    gorselUyarisi(QString());
    gorselleriCiz();
    // KALEM TABLOSU VARYANTIN İÇİNDE (ADR-0049 §1): varyantlar
    // aşağıda silinirken tabloları da gidiyor.

    for (Varyant &v : m_varyantlar) {
        v.kutu->hide();
        v.kutu->deleteLater();
    }
    m_varyantlar.clear();
    varyantBasliklariniYenile();

    m_hata->hide();
    m_eksikGoster = false;
    eksikleriYenile();
}

// yeniUrun(), satıcıyı sunucudan çözüp formu açar.
//
// BOŞ FORM SESSİZ KALMIYOR: satıcı çözülemezse kutular boş kalmak yerine
// sebebi yazan bir uyarı veriliyor. Önceki hâlinde menüden gelen form
// hiçbir şey yüklemiyor ve kullanıcı sebebini göremiyordu.
void ProductEditForm::yeniUrun()
{
    // DETAY KİPİ KAPANIYOR: aynı form yeniden kullanılıyor ve kipin
    // kilitleri yeni üründe yanlış olurdu.
    m_detayKipi = false;
    if (m_sekmeSerit) m_sekmeSerit->hide();

    // DÜZELTME KİPİ HEMEN KAPANIYOR, firma cevabı beklenmiyor.
    //
    // Kip `formuAc` içinde de kapanıyor ama orası ASENKRON: firma
    // kaydı sunucudan gelince çalışıyor. İstek düşerse form düzeltme
    // kipinde kalıyor ve kullanıcı "Tekil Ürün Ekle" deyip bir önceki
    // ürünün güncelleme ekranını görüyordu. Kaydet düğmesi de
    // güncelleme ucuna gidiyordu.
    m_urunId.clear();

    firmayiCozVeAc();
}

void ProductEditForm::yeniUrun(const QString &sellerId)
{
    // BOŞ KİMLİKLE AÇILMIYOR. Menüden gelen yolda elde kimlik yok;
    // listeden gelen yolda var. Önceki hâlinde boş kimlikle açılan form
    // hiçbir yükleme yapmıyor ve bütün kutular sessizce boş kalıyordu.
    // Kimliği burada çözmek, hangi yoldan gelinirse gelinsin aynı
    // sonucu veriyor.
    if (sellerId.isEmpty()) {
        firmayiCozVeAc();
        return;
    }
    formuAc(sellerId);
}

// firmayiCozVeAc, firmanın kaydını sunucudan okuyup formu açar.
//
// Katalog FİRMAYA ait (ADR-0048): bu sayfada seçilecek bir satıcı yok,
// firmanın kendi kaydı kullanılıyor.
void ProductEditForm::firmayiCozVeAc()
{
    m_api->listCatalogSellers(
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray sellers) {
        if (!kendim) return;
        firmaYanitiniUygula(ok, sellers);
    });
}

// firmaYanitiniUygula, firma yanıtını forma uygular.
//
// AYRI DURUYOR ki testten çağrılabilsin: sunucusuz testte ağ yanıtı hiç
// gelmiyor ve menüden açılan yol başka türlü sınanamıyor.
void ProductEditForm::firmaYanitiniUygula(bool ok, const QJsonArray &sellers)
{
    if (!ok || sellers.isEmpty()) {
        // SESSİZ BOŞ FORM YOK: sebep ekranın üstünde yazıyor. Açılır
        // pencere kullanılmıyor; sayfa her açıldığında önüne pencere
        // çıkan bir ekran kullanılamaz hâle geliyor.
        formuAc(QString());
        durumSeridiniGoster(QString::fromUtf8(
            "Firma kaydı okunamadı; kategori, marka ve ürün sahibi "
            "listeleri boş kalacak. Sunucuya ulaşılamıyor olabilir."));
        return;
    }
    formuAc(sellers[0].toObject()["id"].toString());
}

// durumSeridiniGoster, sayfanın üstündeki uyarı şeridini açar.
void ProductEditForm::durumSeridiniGoster(const QString &mesaj)
{
    if (!m_durumSeridi) return;
    m_durumSeridi->setText(mesaj);
    m_durumSeridi->setVisible(true);
}

// durumSeridiniGizle, şeridi kapatır.
void ProductEditForm::durumSeridiniGizle()
{
    if (!m_durumSeridi) return;
    m_durumSeridi->clear();
    m_durumSeridi->setVisible(false);
}

void ProductEditForm::formuAc(const QString &sellerId)
{
    m_sellerId = sellerId;
    m_urunId.clear();
    formuTemizle();
    durumSeridiniGizle();
    m_baslikEtiket->setText(QString::fromUtf8("Tekil Ürün Ekle"));
    m_kaydetBtn->setText(QString::fromUtf8("Sadece Sisteme Ekle"));
    m_kanallaraBtn->setText(QString::fromUtf8("Sisteme ve Pazaryerlerine Ekle"));
    // HER ÜRÜN EN AZ BİR VARYANT TAŞIYOR: varyantsız ürün yok, tek
    // varyantlı ürün var. Form boş gelirse kullanıcı varyantın zorunlu
    // olduğunu ancak kaydederken öğreniyordu.
    varyantEkle();
    kategoriKaynaginiYukle();
    markalariYukle();
    sahipleriYukle();
    kanallariYukle();
}

void ProductEditForm::urunuDuzelt(const QString &sellerId,
                                  const QString &productId)
{
    m_sellerId = sellerId;
    m_urunId = productId;
    formuTemizle();
    m_baslikEtiket->setText(QString::fromUtf8("Ürünü Güncelle"));
    m_kaydetBtn->setText(QString::fromUtf8("Yalnız Sistemde Güncelle"));
    m_kanallaraBtn->setText(QString::fromUtf8("Sistemde ve Pazaryerlerinde Güncelle"));
    kategoriKaynaginiYukle();
    markalariYukle();
    sahipleriYukle();
    kanallariYukle();

    m_api->getCatalogProduct(productId, sellerId,
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject u) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Ürün"),
                        QString::fromUtf8("Ürün okunamadı."));
            return;
        }
        m_baslik->setText(u["title"].toString());
        m_aciklama->setPlainText(u["description"].toString());

        const int ki = m_kategori->findData(u["category_id"].toString());
        if (ki >= 0) m_kategori->setCurrentIndex(ki);

        const int si = m_sahip->findData(u["owner_partner_id"].toString());
        if (si >= 0) m_sahip->setCurrentIndex(si);

        // AKILLI KATEGORİ AYRI ALANDAN okunuyor ve mod ne olursa olsun
        // yazılıyor (ADR-0044 §8).
        if (!u["source_category_external_id"].toString().isEmpty()) {
            QJsonObject akilli;
            akilli["marketplace"] = u["source_category_marketplace"];
            akilli["external_id"] = u["source_category_external_id"];
            akilli["name"] = u["source_category_name"];
            akilli["path"] = u["source_category_path"];
            akilliKategoriyiSec(akilli);
            if (u["source_category_name"].toString().isEmpty() &&
                u["source_category_path"].toString().isEmpty()) {
                QSignalBlocker sus(m_akilliKategoriArama);
                m_akilliKategoriArama->setText(QString::fromUtf8(
                    "kategori #%1 — adı okunamadı")
                    .arg(u["source_category_external_id"].toString()));
            }
        }
        m_sistemKodu->setText(u["system_code"].toString());
        const int mi = m_marka->findData(u["brand_id"].toString());
        if (mi >= 0) m_marka->setCurrentIndex(mi);

        // VARYANTLAR KAYITTAN GELİYOR: barkod, fiyat ve KDV ürün
        // kaydında değil varyantta duruyor.
        for (const auto &vv : u["variants"].toArray()) {
            const QJsonObject vo = vv.toObject();
            const int sira = varyantEkle();
            Varyant *vr = varyant(sira);
            if (!vr) continue;
            vr->alanlar["barcode"]->setText(vo["barcode"].toString());
            vr->alanlar["merchant_sku"]->setText(vo["merchant_sku"].toString());
            vr->alanlar["list_price"]->setText(vo["list_price"].toString());
            vr->alanlar["sale_price"]->setText(vo["sale_price"].toString());
            vr->alanlar["vat_rate"]->setText(vo["vat_rate"].toString());
            vr->alanlar["label"]->setText(vo["label"].toString());
            // KİMLİK SAKLANIYOR (ADR-0052): kayıtta geri gidiyor.
            vr->kimlik = vo["id"].toString();

            // KALEM BAĞI VARYANTLA BİRLİKTE OKUNUYOR (ADR-0049 §1).
            QJsonArray kalemler;
            for (const auto &bv : vo["items"].toArray()) {
                const QJsonObject b = bv.toObject();
                QJsonObject kalem;
                kalem["id"] = b["item_id"].toString();
                kalem["name"] = b["item_name"].toString();
                kalem["stock_code"] = b["stock_code"].toString();
                kalem["unit_name"] = b["unit_name"].toString();
                kalem["balance"] = b["balance"].toString();
                kalem["quantity"] = b["quantity"].toString();
                kalemler.append(kalem);
            }
            kalemleriCiz(sira, kalemler);

            // İKİ SAYI AYRI (ADR-0050 §2): kutuya kullanıcının girdiği
            // miktar, altına kalem defterinden hesaplanan sayı.
            if (vr->stok) {
                vr->stok->setText(vo["stock"].toString());
            }
            if (vr->kalemStok) {
                const QString hesap = vo["item_stock"].toString();
                vr->kalemStok->setText(hesap.isEmpty()
                    ? QString()
                    : QString::fromUtf8(
                          "Bağlı kalemlerin defterinde %1 adetlik "
                          "karşılık var.").arg(hesap));
                vr->kalemStok->setVisible(!hesap.isEmpty());
            }
        }
        if (m_varyantlar.isEmpty()) varyantEkle();

        for (const auto &gv : u["images"].toArray()) {
            const QJsonObject go = gv.toObject();
            Gorsel g;
            g.kaynak = go["original_url"].toString();
            if (g.kaynak.isEmpty()) g.kaynak = go["public_url"].toString();
            g.yerel = false;
            if (!g.kaynak.isEmpty()) m_gorseller.append(g);
        }
        gorselleriCiz();

        // KANAL KURULUMU AYRI SORGU: ürün listesi yüz satır dönebiliyor
        // ve her satıra kanal kurulumu eklemek listeyi binlerce satıra
        // çevirirdi.
        m_api->getCatalogProductChannels(m_urunId, m_sellerId,
            [this, kendim2 = QPointer<ProductEditForm>(this)]
            (bool ok2, QJsonObject kurulum) {
            if (!kendim2 || !ok2) return;
            for (int i = 1; i <= m_varyantlar.size(); ++i) {
                kanalSatirlariniAc(i);
            }
            kanalDegerleriniCiz(kurulum);

            // İLAN DURUMLARI AYRI UÇTAN: kanal kurulumu bizim
            // yazdığımız değerler, ilan durumu pazaryerinin
            // döndürdüğü statü. İkisi ayrı context'te duruyor
            // (ADR-0055) ve ayrı sorgulanıyor.
            ilanDurumlariniYukle();
        });
    });
}

// ── Veri yüklemeleri ───────────────────────────────────────────────

// urunDetayiniAc, ürünü detay kipinde açar.
void ProductEditForm::urunDetayiniAc(const QString &sellerId,
                                     const QString &productId)
{
    // KİP ÖNCE AÇILIYOR: varyantlar ve pazaryeri satırları yükleme
    // geldiğinde çiziliyor ve kilitlerini çizilirken kuruyorlar.
    detayKipiniAc();
    urunuDuzelt(sellerId, productId);
}

void ProductEditForm::detayKipiniAc()
{
    m_detayKipi = true;
    detayKipiniUygula();
}

// detayKipiniUygula, kilitleri ve düğmeleri forma geçirir.
//
// ÜRÜN ARTIK YAYINDA. Ekleme formunda serbest olan bazı alanlar
// burada kilitli, bazı bölümler hiç yok.
void ProductEditForm::detayKipiniUygula()
{
    if (!m_detayKipi) return;

    if (m_sekmeSerit) m_sekmeSerit->show();

    // ALT YAZI SAYFANIN KAPSAMINI SÖYLÜYOR.
    //
    // Ortak güncelleme YALNIZ SATIŞTAKİ ilanları kapsıyor: arşivdeki,
    // onaydaki ve pasifteki ilanın her birinin kendi süreci var ve
    // tek düğmeyle hepsini birden güncellemek mümkün değil.
    if (m_altYazi) {
        // KAPSAM UYARISI ŞERİT OLUYOR: sayfanın neyi kapsadığı,
        // alt başlık gibi okunup geçilecek bir cümle değil. Zemini
        // ve kenarı olan bir şerit, kullanıcının gözden kaçırmasını
        // engelliyor.
        m_altYazi->hide();
    }
    kapsamKartiniKur();
    saticiSayfasiniKur();

    // SEKME İKİ ARTIK AÇIK.
    if (m_sekmeSatici) {
        m_sekmeSatici->setEnabled(true);
        m_sekmeSatici->setToolTip(QString::fromUtf8(
            "Her satıcının her pazaryerindeki ilanı ayrı ayrı."));
    }
    if (m_sekmeOrtak && !m_sekmeBagli) {
        m_sekmeBagli = true;
        connect(m_sekmeOrtak, &QPushButton::clicked, this,
                [this] { sekmeyiSec(true); });
        connect(m_sekmeSatici, &QPushButton::clicked, this,
                [this] { sekmeyiSec(false); });
    }
    sekmeyiSec(true);

    // ── GENEL BİLGİLER YENİDEN SIRALANIYOR ──
    //
    //   Ürün Başlığı        Ürün Sahibi
    //   Kategori 🔒          Sistem Kodu 🔒
    //   Marka
    //
    // DEĞİŞTİRİLEBİLENLER ÜSTTE, KİLİTLİLER ALTTA DEĞİL — tam
    // tersi: kilitli ikisi yan yana duruyor ki "bu satır okunur"
    // bir bakışta anlaşılsın.
    //
    // SİSTEM KODU VARYANT LİSTESİNDEN BURAYA TAŞINIYOR: ekleme
    // formunda orada duruyor çünkü kullanıcı onu varyant açarken
    // yazıyor. Detayda artık yazılamıyor; ürünün kimlik bilgisi
    // olarak kategorinin yanında duruyor.
    if (m_genelIzgara) {
        if (m_kutuBaslik) {
            m_genelIzgara->addWidget(m_kutuBaslik, 0, 0, 1, 2,
                                     Qt::AlignTop);
        }
        if (m_kutuSahip) {
            m_genelIzgara->addWidget(m_kutuSahip, 0, 2, 1, 2,
                                     Qt::AlignTop);
        }
        if (m_kutuKategori) {
            m_genelIzgara->addWidget(m_kutuKategori, 1, 0, 1, 2,
                                     Qt::AlignTop);
        }
        if (m_sistemKodKap) {
            m_genelIzgara->addWidget(m_sistemKodKap, 1, 2, 1, 2,
                                     Qt::AlignTop);
        }
        if (m_kutuMarka) {
            m_genelIzgara->addWidget(m_kutuMarka, 2, 0, 1, 2,
                                     Qt::AlignTop);
        }

        // KİLİDİN SEBEBİ KUTULARIN ALTINDA YAZIYOR.
        //
        // Gri zemin "değiştirilemez" diyor ama NEDEN olduğunu
        // söylemiyor. İpucu için fareyi üstünde bekletmek gerekiyor;
        // kullanıcı o soruyu sorduğu anda cevabı görmeli.
        if (!m_kilitNotu) {
            m_kilitNotu = new QLabel(QString::fromUtf8(
                "Kategori ve sistem kodu, ürün YAYINDA olduğu için "
                "değiştirilemiyor. İlan bu kategoride açıldı; sistem "
                "kodu da varyantları pazaryerinde tek ilanda toplayan "
                "koddur."));
            m_kilitNotu->setObjectName("ipucu");
            m_kilitNotu->setWordWrap(true);
            m_genelIzgara->addWidget(m_kilitNotu, 3, 0, 1, 4);
        }
        m_kilitNotu->show();
    }

    // ── KİLİTLENENLER ──
    //
    // KATEGORİ: ilk gönderimde pazaryeri kategorisi ona göre
    // eşleştirildi ve ilan o kategoride açıldı. Değiştirmek ilanı
    // taşımak demek; pazaryerleri bunu ürün güncellemesiyle kabul
    // etmiyor.
    if (m_kategori) {
        m_kategori->setEnabled(false);
        m_kategori->setProperty("kilitli", true);
        m_kategori->setToolTip(QString::fromUtf8(
            "Ürün yayında olduğu için kategori değiştirilemiyor. "
            "İlan bu kategoride açıldı."));
    }
    if (m_kategoriYigin) m_kategoriYigin->setEnabled(false);

    // SİSTEM KODU: varyantları kanalda tek ilan kartında toplayan
    // kod. Değişirse kanal onları ayrı ilanlar sayar.
    if (m_sistemKodu) {
        m_sistemKodu->setReadOnly(true);
        m_sistemKodu->setProperty("kilitli", true);
        m_sistemKodu->setToolTip(QString::fromUtf8(
            "Ürün yayında olduğu için sistem kodu değiştirilemiyor. "
            "Varyantları pazaryerinde tek ilanda toplayan kod bu."));
    }

    // ── KALKAN BÖLÜM ──
    //
    // PAZARYERLERİ KUTUSU: kategori eşleşmesi, zorunlu alanlar ve
    // gönderim şablonu ilk gönderimde kullanıldı. Yayındaki üründe
    // hiçbiri değişmiyor; durmaları kullanıcıya değiştirebileceğini
    // söylüyordu.
    if (auto *pazar = findChild<QWidget *>("kartPazar")) pazar->hide();

    // ── DÜĞMELER ──
    //
    // GÖNDERİM TEK YERDEN: "Sistemde Güncelle" hiçbir pazaryerine
    // gitmiyor. Varyantın kendi düğmesi de gitmiyor. Pazaryerine
    // yalnız sağdaki düğme gidiyor ve yalnız TİKLİ satırlara.
    if (m_kaydetBtn) {
        m_kaydetBtn->setText(QString::fromUtf8("Sistemde Güncelle"));
        m_kaydetBtn->setToolTip(QString::fromUtf8(
            "Yalnız bizdeki kaydı günceller. Hiçbir pazaryerine "
            "istek gitmez."));
    }
    if (m_kanallaraBtn) {
        m_kanallaraBtn->setText(QString::fromUtf8(
            "Sistemde ve Pazaryerlerinde Güncelle"));
        m_kanallaraBtn->setToolTip(QString::fromUtf8(
            "Bizdeki kaydı günceller ve YALNIZ TİKLİ pazaryerlerine "
            "gönderir. Tiksiz pazaryerindeki ilana dokunulmaz."));
    }

    varyantKilitleriniUygula();
}

// varyantKilitleriniUygula, varyant ve pazaryeri satırlarındaki
// kilitleri kurar.
//
// AYRI DURUYOR çünkü varyantlar sonradan da çiziliyor: ürün yüklenip
// varyantları açıldığında bu yeniden çağrılmak zorunda.
void ProductEditForm::varyantKilitleriniUygula()
{
    if (!m_detayKipi) return;

    // BARKOD VE SATICI KODU: ilan açıldıktan sonra barkod
    // pazaryerindeki kaydın kimliği. Değişirse o ilanla bağımız
    // kopar ve pazaryerinde ikinci bir ürün açılır.
    // YALNIZ BARKOD KİLİTLİ. Satıcı kodu bizim iç kodumuz; ilanla
    // bağımız ona değil barkoda dayanıyor, o yüzden açık kalıyor.
    const QString kilitSebep = QString::fromUtf8(
        "Ürün yayında olduğu için değiştirilemiyor. Pazaryeri ilanı "
        "bu barkodla tanıyor.");

    for (Varyant &v : m_varyantlar) {
        if (QLineEdit *g = v.alanlar.value("barcode")) {
            g->setReadOnly(true);
            g->setProperty("kilitli", true);
            g->setToolTip(kilitSebep);
        }
        for (KanalSatiri &s : v.kanalSatirlari) {
            if (QLineEdit *g = s.alanlar.value("barcode")) {
                g->setReadOnly(true);
                g->setProperty("kilitli", true);
                g->setToolTip(kilitSebep);
            }
        }
    }
}

// kapsamKartiniKur, sayfanın kapsamını anlatan kartı kurar.
//
// DÜZ BİR KUTU DEĞİL: solunda yuvarlak bir simge rozeti, sağında iki
// satır — biri ne yapabileceğini, öteki yapamadığında nereye
// gideceğini söylüyor. Tek paragraflık bir dikdörtgen okunmadan
// geçiliyordu.
//
// GENİŞLİĞE UYUYOR: sabit ölçü yok, sayfa daraldıkça yazı
// sarmalanıyor ve kart kendi boyunu ona göre alıyor.
void ProductEditForm::kapsamKartiniKur()
{
    if (m_kapsamKart) {
        m_kapsamKart->show();
        return;
    }
    if (!m_altYazi || !m_altYazi->parentWidget()) return;

    auto *ebeveyn = m_altYazi->parentWidget();
    auto *ustLay = qobject_cast<QVBoxLayout *>(ebeveyn->layout());
    if (!ustLay) return;

    m_kapsamKart = new QWidget;
    m_kapsamKart->setObjectName("kapsamKart");
    m_kapsamKart->setSizePolicy(QSizePolicy::Preferred,
                                QSizePolicy::Maximum);

    auto *lay = new QHBoxLayout(m_kapsamKart);
    lay->setContentsMargins(16, 14, 18, 14);
    lay->setSpacing(14);

    // SİMGE ROZETİ: çizilen bir "i". Yazı tipinden gelen bir işaret
    // her kurulumda aynı görünmüyor.
    auto *simge = new QLabel;
    simge->setObjectName("kapsamSimge");
    simge->setFixedSize(34, 34);
    simge->setAlignment(Qt::AlignCenter);
    simge->setText(QString::fromUtf8("i"));
    lay->addWidget(simge, 0, Qt::AlignTop);

    auto *yazilar = new QVBoxLayout;
    yazilar->setContentsMargins(0, 0, 0, 0);
    yazilar->setSpacing(4);

    auto *ust = new QLabel(QString::fromUtf8(
        "Bu sayfa satıştaki ilanları hep birden günceller"));
    ust->setObjectName("kapsamBaslik");
    ust->setWordWrap(true);
    yazilar->addWidget(ust);

    auto *alt = new QLabel(QString::fromUtf8(
        "Arşivdeki, onay bekleyen ve satışa kapalı ilanların satırları "
        "kapalı gelir. Onları Ana Ürünler sayfasındaki işlemler "
        "menüsünden tek tek yönetirsin."));
    alt->setObjectName("kapsamMetin");
    alt->setWordWrap(true);
    yazilar->addWidget(alt);

    lay->addLayout(yazilar, 1);

    const int yer = ustLay->indexOf(m_altYazi);
    ustLay->insertWidget(yer < 0 ? 0 : yer + 1, m_kapsamKart);
}

// saticiSayfasiniKur, ikinci sekmenin sayfasını kurar.
//
// BİRİNCİ SEKMEDEN FARKI: burada ortak değer yok. Her satıcının her
// pazaryerindeki ilanı kendi başına ele alınıyor — başlık, açıklama
// ve fiyat o ilana özel yazılabiliyor.
void ProductEditForm::saticiSayfasiniKur()
{
    if (m_saticiSayfa) return;
    if (!m_kapsamKart || !m_kapsamKart->parentWidget()) return;

    auto *ebeveyn = m_kapsamKart->parentWidget();
    auto *ustLay = qobject_cast<QVBoxLayout *>(ebeveyn->layout());
    if (!ustLay) return;

    m_saticiSayfa = new QWidget;
    auto *lay = new QVBoxLayout(m_saticiSayfa);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(14);

    // ── Satıcı ve pazaryeri seçimi ──
    //
    // İKİ AÇILIR KUTU: ürünün ilanı iki şeyle belirleniyor — hangi
    // satıcının hesabı, hangi pazaryeri. Üçüncü bir şey yok.
    {
        auto *kart = new QWidget;
        kart->setObjectName("kart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QHBoxLayout(kart);
        kLay->setContentsMargins(18, 16, 18, 16);
        kLay->setSpacing(16);

        auto kutuKur = [&](const QString &etiket, QComboBox **hedef) {
            auto *kap = new QWidget;
            auto *vLay = new QVBoxLayout(kap);
            vLay->setContentsMargins(0, 0, 0, 0);
            vLay->setSpacing(6);

            auto *e = new QLabel(etiket);
            e->setObjectName("alanEtiket");
            vLay->addWidget(e);

            auto *kutu = new QComboBox;
            kutu->setObjectName("formInput");
            kutu->setView(new QListView);
            kutu->setMinimumWidth(260);
            vLay->addWidget(kutu);

            *hedef = kutu;
            return kap;
        };

        kLay->addWidget(kutuKur(QString::fromUtf8("SATICI"),
                                &m_saticiSecim));
        kLay->addWidget(kutuKur(QString::fromUtf8("PAZARYERİ"),
                                &m_pazarSecim));

        // SEÇ DÜĞMESİ: alttaki bölüm seçim DEĞİŞİR DEĞİŞMEZ değil,
        // basınca açılıyor. Açılır kutuyu gezerken her adımda ağ
        // çağrısı açmak hem yavaş hem kafa karıştırıcı.
        {
            auto *kap = new QWidget;
            auto *vLay = new QVBoxLayout(kap);
            vLay->setContentsMargins(0, 0, 0, 0);
            vLay->setSpacing(6);
            auto *bos = new QLabel(" ");
            bos->setObjectName("alanEtiket");
            vLay->addWidget(bos);

            m_secBtn = new QPushButton(QString::fromUtf8("Seç"));
            m_secBtn->setObjectName("primaryBtn");
            m_secBtn->setCursor(Qt::PointingHandCursor);
            m_secBtn->setMinimumWidth(96);
            vLay->addWidget(m_secBtn);
            kLay->addWidget(kap);
        }

        kLay->addStretch(1);
        lay->addWidget(kart);
    }

    // ── Seçilen ilanın alanı ──
    //
    // ŞİMDİLİK BOŞ: seçimden sonra o ilanın başlığı, açıklaması,
    // görselleri ve durumu buraya gelecek. Boş kart, sekmeye basan
    // kullanıcıya "burada bir şey olacak" diyor; hiç kart olmaması
    // sayfayı bozuk gösterirdi.
    {
        m_saticiIcerik = new QWidget;
        m_saticiIcerik->setObjectName("kart");
        m_saticiIcerik->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(m_saticiIcerik);
        kLay->setContentsMargins(18, 18, 18, 18);

        auto *bos = new QLabel(QString::fromUtf8(
            "Satıcı ve pazaryeri seç. Seçtiğin ilanın başlığı, "
            "açıklaması, görselleri ve pazaryerindeki durumu burada "
            "açılacak."));
        bos->setObjectName("bosDurum");
        bos->setWordWrap(true);
        bos->setAlignment(Qt::AlignCenter);
        kLay->addWidget(bos);

        lay->addWidget(m_saticiIcerik);
    }

    lay->addStretch(1);

    // SATICI DEĞİŞİNCE PAZARYERİ LİSTESİ DARALIYOR: her satıcının
    // hesabı her pazaryerinde yok.
    connect(m_saticiSecim, &QComboBox::currentIndexChanged, this,
            [this](int) { pazarSecimleriniTazele(); });

    connect(m_secBtn, &QPushButton::clicked, this,
            [this] { secileniAc(); });

    m_saticiSayfa->hide();

    const int yer = ustLay->indexOf(m_kapsamKart);
    ustLay->insertWidget(yer < 0 ? 0 : yer + 1, m_saticiSayfa);
}

// secileniAc, seçilen satıcı-pazaryeri çiftinin ilanını açar.
//
// SEÇİM DEĞİŞİNCE DEĞİL, DÜĞMEYE BASINCA: açılır kutuyu gezerken her
// adımda ağ çağrısı açmak hem yavaş hem kafa karıştırıcı.
void ProductEditForm::secileniAc()
{
    if (!m_saticiIcerik || !m_saticiSecim || !m_pazarSecim) return;

    const QString saticiId = m_saticiSecim->currentData().toString();
    const QString kanal = m_pazarSecim->currentData().toString();
    if (saticiId.isEmpty() || kanal.isEmpty()) return;

    // O ÇİFTİN İLANI: ilan sorgusundan gelen satıcı listesinde
    // aranıyor. Bulunamazsa o pazaryerinde henüz ilan açılmamış.
    //
    // İLK İLAN ALINIYOR: çok varyantlı üründe her varyantın ayrı
    // ilanı var ama durum, değiştirilebilir alanlar ve yapılabilir
    // işlemler ürün kartı seviyesinde aynı.
    QJsonObject ilan;
    bool ilanVar = false;
    for (const auto &sv : m_ilanSaticilari) {
        const QJsonObject s = sv.toObject();
        if (s["target_partner_id"].toString() != saticiId) continue;
        for (const auto &iv : s["listings"].toArray()) {
            const QJsonObject o = iv.toObject();
            if (o["channel"].toString() != kanal) continue;
            if (!ilanVar) ilan = o;
            ilanVar = true;
        }
    }

    secileniCiz(ilan, kanal, ilanVar);
}

namespace {

// kovaAdi, üst kovanın kullanıcıya görünen adı.
//
// BİZİM ÜRETTİĞİMİZ DEĞER ÇEVRİLİYOR, pazaryerininki çevrilmiyor
// (ADR-0054 §1). Kova bizim sınıflandırmamız: dört pazaryerinin
// onlarca ham statüsünü kullanıcının tek bakışta anlayacağı üçe
// indiriyor.
QString kovaAdi(const QString &kod)
{
    if (kod == "aktif") return QString::fromUtf8("Aktif");
    if (kod == "onay")  return QString::fromUtf8("Onay sürecinde");
    if (kod == "pasif") return QString::fromUtf8("Pasif");
    return kod;
}

// altDurumAdi, kovanın içindeki ayrımın adı.
QString altDurumAdi(const QString &kod)
{
    if (kod == "onay_bekliyor")  return QString::fromUtf8("Onay bekliyor");
    if (kod == "revize_gerekli") return QString::fromUtf8("Revize gerekiyor");
    if (kod == "tukendi")        return QString::fromUtf8("Tükendi");
    if (kod == "fiyat_gerekli")  return QString::fromUtf8("Fiyat girilmeli");
    if (kod == "kilitli")        return QString::fromUtf8("Kilitli");
    if (kod == "arsivde")        return QString::fromUtf8("Arşivde");
    if (kod == "satisa_kapali")  return QString::fromUtf8("Satışa kapalı");
    // TANINMAYAN KOD OLDUĞU GİBİ: sunucu yeni bir alt durum
    // eklediğinde ekran onu gizlemiyor.
    return kod;
}

// alanBasligi, değiştirilebilir alanın adı.
QString alanBasligi(const QString &kod)
{
    if (kod == "title")       return QString::fromUtf8("Ürün başlığı");
    if (kod == "description") return QString::fromUtf8("Ürün açıklaması");
    if (kod == "images")      return QString::fromUtf8("Ürün görselleri");
    if (kod == "category")    return QString::fromUtf8("Kategori");
    if (kod == "brand")       return QString::fromUtf8("Marka");
    if (kod == "attributes")  return QString::fromUtf8("Özellikler");
    if (kod == "list_price")  return QString::fromUtf8("İndirimsiz fiyat");
    if (kod == "sale_price")  return QString::fromUtf8("İndirimli fiyat");
    if (kod == "stock")       return QString::fromUtf8("Stok");
    if (kod == "vat_rate")    return QString::fromUtf8("KDV oranı");
    return kod;
}

// islemBasligi, yapılabilir işlemin adı.
QString islemBasligi(const QString &kod)
{
    if (kod == "stok")         return QString::fromUtf8("Stok Güncelle");
    if (kod == "fiyat")        return QString::fromUtf8("Fiyat Güncelle");
    if (kod == "icerik")       return QString::fromUtf8("İçerik Güncelle");
    if (kod == "satisa_ac")    return QString::fromUtf8("Satışa Aç");
    if (kod == "satistan_cek") return QString::fromUtf8("Satıştan Çek");
    if (kod == "arsivle")      return QString::fromUtf8("Arşivle");
    if (kod == "arsivden_cik") return QString::fromUtf8("Arşivden Çıkar");
    if (kod == "revize")       return QString::fromUtf8("Revize Gönder");
    if (kod == "kilit_ac")     return QString::fromUtf8("Kilidi Aç");
    if (kod == "sil")          return QString::fromUtf8("Sil");
    return kod;
}

} // namespace

void ProductEditForm::secileniCiz(const QJsonObject &ilan,
                                  const QString &kanal, bool ilanVar)
{
    if (!m_saticiIcerik) return;

    if (QLayout *l = m_saticiIcerik->layout()) {
        while (QLayoutItem *it = l->takeAt(0)) {
            if (QWidget *w = it->widget()) w->deleteLater();
            if (QLayout *alt = it->layout()) {
                while (QLayoutItem *a = alt->takeAt(0)) {
                    if (QWidget *w = a->widget()) w->deleteLater();
                    delete a;
                }
            }
            delete it;
        }
    }
    auto *lay = qobject_cast<QVBoxLayout *>(m_saticiIcerik->layout());
    if (!lay) return;
    lay->setSpacing(14);

    // ── Başlık: pazaryeri rozeti + ham durum ──
    {
        auto *satir = new QHBoxLayout;
        satir->setContentsMargins(0, 0, 0, 0);
        satir->setSpacing(12);

        QString ad = kanal, renk;
        for (const Kanal &k : m_kanallar) {
            if (k.kod != kanal) continue;
            if (!k.ad.isEmpty()) ad = k.ad;
            renk = k.renk;
        }
        if (renk.isEmpty()) renk = kanalRengiTuret(kanal);

        // ── Pazaryeri amblemi ──
        //
        // DOSYA ADI KANAL KODUNDAN. Amblemi olmayan kanal, kendi
        // renginde bir yazı rozetine düşüyor. Yeni bir pazaryeri
        // eklendiğinde bu kod değişmiyor, yalnız kaynağa dosya
        // ekleniyor (ADR-0054 §3).
        //
        // KUTUYA SIĞDIRILIYOR: amblemlerin en-boy oranı birbirini
        // tutmuyor (n11 geniş, Hepsiburada çok uzun). Tek bir boya
        // zorlamak kimini eziyor kimini kesiyordu.
        constexpr int kAmblemGen = 132;
        constexpr int kAmblemBoy = 30;
        const QPixmap amblem = Amblem::pazaryeri(kanal, kAmblemGen,
                                                 kAmblemBoy);
        if (!amblem.isNull()) {
            auto *logo = new QLabel;
            logo->setPixmap(amblem);
            logo->setFixedSize(kAmblemGen, kAmblemBoy);
            logo->setAlignment(Qt::AlignCenter);
            logo->setToolTip(ad);
            auto *kap = new QWidget;
            kap->setObjectName("amblemKap");
            auto *kLay = new QHBoxLayout(kap);
            kLay->setContentsMargins(16, 10, 16, 10);
            kLay->addWidget(logo);
            satir->addWidget(kap);
        } else {
            auto *rozet = new QLabel(ad);
            rozet->setAlignment(Qt::AlignCenter);
            rozet->setMinimumWidth(128);
            rozet->setStyleSheet(QString(
                "background:%1; color:%2; border:1px solid %3;"
                "border-radius:11px; padding:8px 16px; font-size:14px;"
                "font-weight:800;")
                    .arg(kanalTonu(renk, 12), renk, kanalTonu(renk, 44)));
            satir->addWidget(rozet);
        }

        if (!ilanVar) {
            satir->addStretch(1);
            auto *etiket = new QLabel(
                QString::fromUtf8("%1 Durumu:").arg(ad));
            etiket->setObjectName("durumEtiket");
            satir->addWidget(etiket);

            auto *yok = new QLabel(
                QString::fromUtf8("İlan yok"));
            yok->setObjectName("kanalDurumKapali");
            yok->setAlignment(Qt::AlignCenter);
            yok->setMinimumWidth(120);
            satir->addWidget(yok);
            lay->addLayout(satir);

            auto *bos = new QLabel(QString::fromUtf8(
                "Bu satıcının bu pazaryerinde bu ürüne ait ilanı yok. "
                "Ürünü önce o pazaryerine göndermen gerekiyor."));
            bos->setObjectName("bosDurum");
            bos->setWordWrap(true);
            lay->addWidget(bos);
            return;
        }

        // ── DURUM: PAZARYERİ PANELİNDEKİ HÂLİ ──
        //
        // BU EKRAN PAZARYERİNİN PANELİNİ TAKLİT EDİYOR. Kullanıcı
        // Trendyol panelinde "Pasif → Arşivde" görüyorsa burada da
        // onu görmeli. API'nin ham değeri ("archived", "onSale")
        // panelde hiçbir yerde yazmıyor; onu başlığa koymak
        // kullanıcıya tanımadığı bir kelime okutuyordu.
        //
        // HAM DEĞER KAYBOLMUYOR, İPUCUNA GİDİYOR (ADR-0054 §1):
        // destek konuşurken ya da API'ye bakarken gereken o değer
        // duruyor, yalnız başlıkta durmuyor.
        const QString ham = ilan["external_status"].toString();
        const QString kova = ilan["status_group"].toString();
        const QString alt = ilan["status_detail"].toString();

        // AMBLEM SOLDA, DURUM EN SAĞDA. Aradaki boşluk ikisini
        // birbirine karıştırmıyor: solda "hangi pazaryeri", sağda
        // "orada ne durumda".
        satir->addStretch(1);

        auto *etiket = new QLabel(
            QString::fromUtf8("%1 Durumu:").arg(ad));
        etiket->setObjectName("durumEtiket");
        satir->addWidget(etiket);

        QStringList parcalar;
        if (!kova.isEmpty()) parcalar << kovaAdi(kova);
        if (!alt.isEmpty()) parcalar << altDurumAdi(alt);
        if (parcalar.isEmpty()) {
            parcalar << QString::fromUtf8("Durum henüz okunmadı");
        }

        auto *durum = new QLabel(parcalar.join(QString::fromUtf8("  ·  ")));
        // RENK ÜST KOVADAN: aktif yeşil, onay süreci amber, pasif gri.
        durum->setObjectName(kova == "aktif"   ? "durumAktif"
                           : kova == "onay"    ? "durumOnay"
                           : kova == "pasif"   ? "durumPasif"
                                               : "kanalDurumKapali");
        durum->setAlignment(Qt::AlignCenter);
        durum->setToolTip(
            ham.trimmed().isEmpty()
                ? QString::fromUtf8(
                      "Bu pazaryeri bu durum için metin bir statü "
                      "döndürmüyor; durum bayraklardan türetildi.")
                : QString::fromUtf8("Pazaryerinin API'de döndürdüğü "
                                    "değer: %1").arg(ham));
        satir->addWidget(durum);
        lay->addLayout(satir);
    }

    // ── Satışa durdurulma / ret sebebi ──
    //
    // PAZARYERİNİN KENDİ METNİ. Kullanıcı aksiyonu buna bakarak
    // alıyor: revize gerekiyorsa neyin düzeltileceği, satışa
    // kapandıysa neden kapandığı burada yazıyor.
    {
        const QString sebep = ilan["status_reason"].toString();
        if (!sebep.trimmed().isEmpty()) {
            auto *kutu = new QLabel(sebep);
            kutu->setObjectName("durdurmaSebebi");
            kutu->setWordWrap(true);
            lay->addWidget(kutu);
        }
    }

    // ── Değiştirilebilir alanlar ──
    {
        QStringList adlar;
        for (const auto &v : ilan["editable_fields"].toArray()) {
            adlar << alanBasligi(v.toString());
        }

        auto *baslik = new QLabel(
            QString::fromUtf8("BU DURUMDA DEĞİŞTİRİLEBİLENLER"));
        baslik->setObjectName("altBaslik");
        lay->addWidget(baslik);

        auto *icerik = new QLabel(
            adlar.isEmpty()
                ? QString::fromUtf8(
                      "Bu durumda değiştirilebilen alan yok.")
                : adlar.join(QString::fromUtf8(" · ")));
        icerik->setObjectName(adlar.isEmpty() ? "bosDurum" : "alanListesi");
        icerik->setWordWrap(true);
        lay->addWidget(icerik);
    }

    // ── Yapılabilecek işlemler ──
    //
    // DÜĞMELER İZİN MATRİSİNDEN ÇİZİLİYOR. Yapılamayan iş de
    // görünüyor, pasif ve SEBEBİYLE: gizlenirse kullanıcı o işin var
    // olduğunu hiç bilmiyor.
    {
        auto *baslik = new QLabel(
            QString::fromUtf8("BU DURUMDA YAPILABİLECEKLER"));
        baslik->setObjectName("altBaslik");
        lay->addWidget(baslik);

        auto *satir = new QHBoxLayout;
        satir->setContentsMargins(0, 0, 0, 0);
        satir->setSpacing(8);

        int sayi = 0;
        for (const auto &v : ilan["allowed_actions"].toArray()) {
            auto *b = new QPushButton(islemBasligi(v.toString()));
            b->setObjectName("primaryBtn");
            b->setCursor(Qt::PointingHandCursor);
            satir->addWidget(b);
            ++sayi;
        }
        for (const auto &v : ilan["blocked_actions"].toArray()) {
            const QJsonObject o = v.toObject();
            auto *b = new QPushButton(islemBasligi(o["action"].toString()));
            b->setObjectName("secondaryBtn");
            b->setEnabled(false);
            b->setToolTip(o["reason"].toString());
            satir->addWidget(b);
            ++sayi;
        }
        if (sayi == 0) {
            auto *yok = new QLabel(QString::fromUtf8(
                "Bu durumda yapılabilecek işlem yok."));
            yok->setObjectName("bosDurum");
            satir->addWidget(yok);
        }
        satir->addStretch(1);
        lay->addLayout(satir);
    }
}

// sekmeyiSec, iki sekme arasında geçiş yapar.
void ProductEditForm::sekmeyiSec(bool ortak)
{
    if (m_sekmeOrtak) m_sekmeOrtak->setChecked(ortak);
    if (m_sekmeSatici) m_sekmeSatici->setChecked(!ortak);

    // ORTAK SAYFANIN KARTLARI: sekme değişince gizleniyor. Ayrı bir
    // yığın pencere kullanılmadı çünkü iki sayfa aynı kaydırma
    // alanını ve aynı alt düğme şeridini paylaşıyor.
    for (const char *ad : {"kartGenel", "kartVaryant"}) {
        if (QWidget *k = findChild<QWidget *>(QString::fromLatin1(ad))) {
            k->setVisible(ortak);
        }
    }
    if (m_kapsamKart) m_kapsamKart->setVisible(ortak);
    if (m_saticiSayfa) m_saticiSayfa->setVisible(!ortak);

    if (m_sekmeNot) {
        m_sekmeNot->setVisible(!ortak);
        m_sekmeNot->setText(QString::fromUtf8(
            "Burada ortak değer yok: yazdığın her şey yalnız seçtiğin "
            "satıcının o pazaryerindeki ilanına gider."));
    }

    // ALT DÜĞMELER ORTAK SEKMEYE AİT: ikinci sekmede her ilanın
    // kendi düğmesi olacak, tek bir "hepsini gönder" düğmesi
    // olmayacak.
    if (m_kaydetBtn) m_kaydetBtn->setVisible(ortak);
    if (m_kanallaraBtn) m_kanallaraBtn->setVisible(ortak);
}

// saticiSecimleriniTazele, açılır kutuları ürünün gerçek
// ilanlarından doldurur.
// saticiSecimleriniTazele, açılır kutuları GERÇEK bağlantılardan
// doldurur.
//
// UYDURMA LİSTE YOK. Satıcı listesi, pazaryeri hesabı DOĞRULANMIŞ
// firmalardan geliyor (bağlantı durumu "ok"); pazaryeri listesi de o
// satıcının gerçekten hesabı olan pazaryerlerinden. Bağlantısı
// olmayan bir satıcı-pazaryeri çifti seçilebilseydi kullanıcı var
// olmayan bir ilanı yönetmeye çalışırdı.
void ProductEditForm::saticiSecimleriniTazele()
{
    if (!m_saticiSecim || !m_pazarSecim) return;

    const QString oncekiSatici = m_saticiSecim->currentData().toString();

    // SATICILAR: bütün pazaryerlerindeki bağlantıların birleşimi,
    // her firma bir kez.
    m_saticiSecim->blockSignals(true);
    m_saticiSecim->clear();
    QSet<QString> gorulen;
    for (auto it = m_kanalSaticilari.constBegin();
         it != m_kanalSaticilari.constEnd(); ++it) {
        for (const auto &sv : it.value()) {
            const QJsonObject o = sv.toObject();
            const QString id = o["id"].toString();
            if (id.isEmpty() || gorulen.contains(id)) continue;
            gorulen.insert(id);
            m_saticiSecim->addItem(o["name"].toString(), id);
        }
    }
    if (m_saticiSecim->count() == 0) {
        m_saticiSecim->addItem(
            QString::fromUtf8("— pazaryeri hesabı olan satıcı yok —"),
            QString());
    }
    const int geri = m_saticiSecim->findData(oncekiSatici);
    if (geri >= 0) m_saticiSecim->setCurrentIndex(geri);
    m_saticiSecim->blockSignals(false);

    pazarSecimleriniTazele();
}

// pazarSecimleriniTazele, seçili satıcının hesabı olan pazaryerlerini
// yazar.
void ProductEditForm::pazarSecimleriniTazele()
{
    if (!m_saticiSecim || !m_pazarSecim) return;

    const QString saticiId = m_saticiSecim->currentData().toString();
    m_pazarSecim->clear();

    for (const Kanal &k : m_kanallar) {
        bool var = false;
        for (const auto &sv : m_kanalSaticilari.value(k.kod)) {
            if (sv.toObject()["id"].toString() == saticiId) var = true;
        }
        if (!var) continue;
        m_pazarSecim->addItem(k.ad.isEmpty() ? k.kod : k.ad, k.kod);
    }
    if (m_pazarSecim->count() == 0) {
        m_pazarSecim->addItem(
            QString::fromUtf8("— bu satıcının pazaryeri hesabı yok —"),
            QString());
    }
}

// ilanDurumlariniYukle, ilan durumlarını sunucudan ister.
void ProductEditForm::ilanDurumlariniYukle()
{
    if (!m_detayKipi || m_urunId.isEmpty() || m_sellerId.isEmpty()) return;

    m_api->getCatalogProductListings(m_urunId, m_sellerId,
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim || !ok) return;
        ilanDurumlariniUygula(data);
    });
}

// ilanDurumlariniUygula, satırları ilan durumuna göre açar/kapatır.
void ProductEditForm::ilanDurumlariniUygula(const QJsonObject &yanit)
{
    if (!m_detayKipi) return;

    m_ilanSaticilari = yanit["sellers"].toArray();
    saticiSecimleriniTazele();

    // (varyant kimliği, kanal) -> (ham statü, güncellenebilir mi)
    struct Durum { QString ham; bool acik = false; };
    QHash<QString, Durum> durumlar;

    for (const auto &sv : yanit["sellers"].toArray()) {
        for (const auto &iv : sv.toObject()["listings"].toArray()) {
            const QJsonObject o = iv.toObject();
            Durum d;
            d.ham = o["external_status"].toString();
            // İZİN MATRİSİ KARAR VERİYOR, pazaryeri adı değil
            // (ADR-0054 §3): stok ya da fiyat güncellenebiliyorsa o
            // ilan "satışta" sayılıyor.
            for (const auto &a : o["allowed_actions"].toArray()) {
                const QString is = a.toString();
                if (is == "stok" || is == "fiyat") d.acik = true;
            }
            durumlar.insert(o["variant_id"].toString() + "|"
                                + o["channel"].toString(), d);
        }
    }

    for (int i = 0; i < m_varyantlar.size(); ++i) {
        Varyant &v = m_varyantlar[i];
        for (KanalSatiri &s : v.kanalSatirlari) {
            const Durum d = durumlar.value(v.kimlik + "|" + s.kanal);
            s.guncellenebilir = d.acik;

            if (s.durumRozet) {
                s.durumRozet->setText(
                    d.ham.trimmed().isEmpty()
                        ? QString::fromUtf8("İlan yok")
                        : d.ham);
                s.durumRozet->setObjectName(d.acik ? "kanalDurumAcik"
                                                   : "kanalDurumKapali");
                s.durumRozet->style()->unpolish(s.durumRozet);
                s.durumRozet->style()->polish(s.durumRozet);
            }

            // SATIŞTA OLMAYAN SATIR TAMAMEN KAPALI.
            //
            // Arşivdeki, onaydaki ve pasifteki ilanın her birinin
            // kendi süreci var; tek düğmeyle hepsini birden
            // güncellemek mümkün değil. Onlar Ana Ürünler'deki
            // işlemler menüsünden tek tek yönetiliyor.
            const QString kapaliSebep = QString::fromUtf8(
                "Bu ilan satışta değil (%1). Satışta olmayan ilanlar "
                "bu sayfadan ortak güncellenemiyor; Ana Ürünler'deki "
                "işlemler menüsünden yönetiliyor.")
                    .arg(d.ham.trimmed().isEmpty()
                             ? QString::fromUtf8("ilan yok") : d.ham);

            for (auto it = s.alanlar.begin(); it != s.alanlar.end(); ++it) {
                QLineEdit *g = it.value();
                if (!g) continue;
                const bool kimlik = (it.key() == "barcode"
                                     || it.key() == "merchant_sku");
                g->setReadOnly(kimlik || !d.acik);
                g->setProperty("kilitli", kimlik || !d.acik);
                if (!d.acik) g->setToolTip(kapaliSebep);
                g->style()->unpolish(g);
                g->style()->polish(g);
            }
            if (s.tik) {
                s.tik->setEnabled(d.acik);
                s.tik->setChecked(d.acik);
                if (!d.acik) s.tik->setToolTip(kapaliSebep);
            }
        }

        // SATIŞTAKİLER ÜSTTE.
        //
        // Kullanıcının bu sayfada yapabileceği iş yalnız satıştaki
        // ilanlarda; kapalı satırları aralarına serpiştirmek
        // çalışılabilir satırları aratıyor. Kendi içlerinde kanal
        // sırası korunuyor: liste her açılışta aynı dursun.
        if (auto *kkLay = qobject_cast<QVBoxLayout *>(
                v.kanalKap ? v.kanalKap->layout() : nullptr)) {
            QVector<QWidget *> acik, kapali;
            for (const KanalSatiri &s : v.kanalSatirlari) {
                if (!s.kutuKap) continue;
                (s.guncellenebilir ? acik : kapali).append(s.kutuKap);
            }
            int yer = 0;
            for (QWidget *w : acik)   kkLay->insertWidget(yer++, w);
            for (QWidget *w : kapali) kkLay->insertWidget(yer++, w);
        }
    }
}

void ProductEditForm::kategoriKaynaginiYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->getCatalogCategorySource(m_sellerId,
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            // AYAR OKUNAMADIYSA sistem moduna düşülüyor: kendi ağacımız
            // her durumda okunabiliyor ve form kategorisiz kalmıyor.
            QJsonObject varsayilan;
            varsayilan["mode"] = "system";
            kategoriKaynaginiUygula(varsayilan);
            kategorileriYukle();
            return;
        }
        kategoriKaynaginiUygula(data);
        if (m_kategoriMod != "smart") kategorileriYukle();
    });
}

void ProductEditForm::kategoriKaynaginiUygula(const QJsonObject &ayar)
{
    m_kategoriMod = ayar["mode"].toString();
    const bool akilli = m_kategoriMod == "smart";
    m_kategoriYigin->setCurrentIndex(akilli ? 1 : 0);
    eksikleriYenile();
}

void ProductEditForm::akilliKategoriyiSec(const QJsonObject &kategori)
{
    m_akilliKategoriPazaryeri = kategori["marketplace"].toString();
    m_akilliKategoriKimlik = kategori["external_id"].toString();
    m_akilliKategoriSecim = kategori;

    const QString yol = kategori["path"].toString();
    const QString ad = kategori["name"].toString();
    if (m_akilliKategoriArama) {
        // SEÇİLEN DEĞER KUTUDA KALIYOR: kullanıcı neyi seçtiğini
        // aradığı yerde görüyor.
        QSignalBlocker sus(m_akilliKategoriArama);
        m_akilliKategoriArama->setText(ad.isEmpty() ? yol : ad);
        // TAM YOL İPUÇUNDA: aynı adı taşıyan iki kategori ancak yoluyla
        // ayırt ediliyor, ama yolun tamamı satıra sığmıyor.
        m_akilliKategoriArama->setToolTip(yol);
    }

    akilliKategoriUyarisiniYaz(kategori);
    // PAZARYERİ KATEGORİLERİ BURADA DOLUYOR: sistem kategorisi
    // seçildiği anda her pazaryerinin kutusu kendi karşılığını
    // gösteriyor.
    kanalKategorileriniUygula();
    eksikleriYenile();
}

// kanalKategoriSebebi, eşleşmenin neden kesinleşmediğini yazar.
namespace {
QString kanalKategoriSebebi(const QString &durum)
{
    if (durum == QLatin1String("unavailable")) {
        return QString::fromUtf8(
            "Bu pazaryerinde seçilen kategorinin karşılığı yok; "
            "kategori elle seçilecek.");
    }
    if (durum == QLatin1String("broken")) {
        return QString::fromUtf8(
            "Eşleşmenin hedefi bu pazaryerinin ağacından silinmiş; "
            "kategori elle seçilecek.");
    }
    if (durum == QLatin1String("unmapped")) {
        return QString::fromUtf8(
            "Bu kategorinin bu pazaryerine eşleşmesi yüklenmemiş; "
            "kategori elle seçilecek.");
    }
    return QString::fromUtf8(
        "Bu pazaryerinin kategorisi belirlenemedi; elle seçilecek.");
}
} // namespace

// kanalKategorileriniUygula, üstte seçilen sistem kategorisinin her
// pazaryerindeki karşılığını o pazaryerinin kutusuna yazar.
//
// AYRI İSTEK YOK: eşleşme seçilen kategoriyle BİRLİKTE geliyor. Uç
// kategorinin matches dizisi her pazaryeri için hedefi ve çözümün ne
// kadar kesin olduğunu taşıyor (ADR-0046 §3).
//
// KUTU KİLİTLENMİYOR: eşleşme bir öneri. Kullanıcı kendi seçtiğini
// yazabilmeli, yoksa yanlış eşleşmenin önünde çaresiz kalır.
void ProductEditForm::kanalKategorileriniUygula()
{
    QHash<QString, QJsonObject> esleme;
    for (const auto &mv : m_akilliKategoriSecim["matches"].toArray()) {
        const QJsonObject m = mv.toObject();
        esleme.insert(m["marketplace"].toString(), m);
    }

    // KAYNAK PAZARYERİ KENDİ EŞLEŞMESİNİ TAŞIMIYOR.
    //
    // Sunucu eşleşmeleri kurarken kaynağın kendisini listeden
    // çıkarıyor — doğrusu da bu, bir kategorinin kendisiyle eşleşmesi
    // diye bir şey yok. Ama ekranda o pazaryerinin kutusu da var ve
    // boş kalıyordu: kaynak Trendyol'ken Hepsiburada ile N11 doluyor,
    // Trendyol boş duruyordu. Seçilen kategori ZATEN o pazaryerinin
    // kategorisi; buraya onu yazıyoruz.
    const QString kaynak = m_akilliKategoriPazaryeri;
    if (!kaynak.isEmpty() && !esleme.contains(kaynak)) {
        QJsonObject kendi;
        kendi["marketplace"] = kaynak;
        kendi["status"] = "resolved";
        kendi["external_id"] = m_akilliKategoriSecim["external_id"];
        kendi["name"] = m_akilliKategoriSecim["name"];
        kendi["path"] = m_akilliKategoriSecim["path"];
        esleme.insert(kaynak, kendi);
    }

    const bool secildi = !m_akilliKategoriKimlik.isEmpty();

    for (KanalKutusu &kk : m_kanalKutulari) {
        if (!kk.kategori) continue;

        if (!secildi) {
            kk.kategoriKimlik.clear();
            kk.kategori->clear();
            if (kk.kategoriYol) kk.kategoriYol->clear();
            kanalUyarisiniYaz(kk, QString());
            continue;
        }

        const QJsonObject m = esleme.value(kk.kanal);
        const QString kimlik = m["external_id"].toString();
        // DURUM ALANI YOKSA "manual": arka ucun eski sürümü status
        // göndermiyor ve kutu sebepsiz kalmamalı.
        const QString durum = m["status"].toString(
            QStringLiteral("manual"));

        if (kimlik.isEmpty()) {
            kk.kategoriKimlik.clear();
            kk.kategori->clear();
            kk.kategori->setPlaceholderText(
                QString::fromUtf8("— kategoriyi seçmek için tıkla —"));
            if (kk.kategoriYol) kk.kategoriYol->clear();
            kanalUyarisiniYaz(kk, kanalKategoriSebebi(durum));
            continue;
        }

        // KOŞULLU EŞLEŞME (ADR-0046 §2): hangi özniteliğin beklendiği
        // yazılmazsa kullanıcı kategorinin neden kesinleşmediğini
        // bilemiyor. Uyarı O PAZARYERİNİN kutusunda duruyor.
        if (durum == QLatin1String("default")) {
            const QString oznitelik = m["required_attribute"].toString();
            kanalUyarisiniYaz(kk, oznitelik.isEmpty()
                ? QString::fromUtf8(
                      "Bu kategori varsayılan eşleşme; bir özniteliğe "
                      "göre değişebilir.")
                : QString::fromUtf8(
                      "Bu kategori varsayılan eşleşme; \"%1\" alanı "
                      "doldurulunca kesinleşiyor.").arg(oznitelik));
        } else {
            kanalUyarisiniYaz(kk, QString());
        }

        kanalKategorisiniSec(kk.kanal, kimlik, m["name"].toString(),
                             m["path"].toString());
    }
}

// kanalUyarisiniYaz, bir pazaryerinin eşleşme uyarısını kendi
// kutusuna yazar. Boş metin uyarıyı kaldırıyor.
void ProductEditForm::kanalUyarisiniYaz(const KanalKutusu &kk,
                                        const QString &metin)
{
    if (!kk.kategoriUyari) return;
    kk.kategoriUyari->setText(metin);
    kk.kategoriUyari->setVisible(!metin.isEmpty());
}

// kanalKategorisiniSec, bir pazaryerinin kategorisini yazar ve o
// kategorinin öznitelik formunu ister.
//
// TEK KAPI: kategori ister eşleşmeden gelsin ister kullanıcı ağaçtan
// seçsin aynı yerden geçiyor. İki yol ayrı yazılsaydı biri öznitelik
// istemeyi unuturdu.
void ProductEditForm::kanalKategorisiniSec(const QString &kod,
                                           const QString &kimlik,
                                           const QString &ad,
                                           const QString &yol)
{
    KanalKutusu *k = kanal(kod);
    if (!k || !k->kategori) return;

    k->kategoriKimlik = kimlik;
    k->kategori->setText(ad.isEmpty() ? kimlik : ad);
    // TAM YOL İPUCUNDA: aynı adı taşıyan iki kategori ancak yoluyla
    // ayırt ediliyor, ama yolun tamamı kutuya sığmıyor.
    k->kategori->setToolTip(yol);
    if (k->kategoriYol) k->kategoriYol->setText(yol);

    kanalOzellikleriniIste(kod);
    eksikleriYenile();
}

// kanalOzellikleriniIste, seçili kategorinin öznitelik formunu getirir.
//
// ŞEMA SUNUCUDAN: hangi pazaryerinde hangi kategorinin hangi alanları
// zorunlu kıldığını ekran bilmiyor; pazaryerinin kendi listesi
// çekiliyor ve forma o listeden kuruluyor.
//
// AYNI KATEGORİ İKİNCİ KEZ SORULMUYOR: kategori her tazelemede aynı
// kalıyor ve her seferinde istek atmak hız sınırını yiyordu.
void ProductEditForm::kanalOzellikleriniIste(const QString &kod)
{
    KanalKutusu *k = kanal(kod);
    if (!k || m_sellerId.isEmpty()) return;
    if (k->kategoriKimlik.isEmpty()) return;
    if (k->kategoriOzellikKimlik == k->kategoriKimlik) return;
    k->kategoriOzellikKimlik = k->kategoriKimlik;

    m_api->listCatalogChannelAttributes(
        m_sellerId, kod, k->kategoriKimlik, false,
        [this, kendim = QPointer<ProductEditForm>(this), kod]
        (bool ok, QJsonObject veri) {
        if (!kendim) return;
        if (!ok) {
            // ÇEKİLEMEDİ BİLGİSİ DE FORMA GİRİYOR: boş bölüm
            // "zorunlu alan yok" diye okunuyordu.
            QJsonObject bos;
            bos["fetched"] = false;
            kanalOzellikleriniCiz(kod, bos);
            return;
        }
        kanalOzellikleriniCiz(kod, veri);
    });
}

// kanalKategoriPaneliniAc, o pazaryerinin kategori ağacını açar.
void ProductEditForm::kanalKategoriPaneliniAc(const QString &kod)
{
    KanalKutusu *k = kanal(kod);
    if (!k || !k->kategori || m_sellerId.isEmpty()) return;

    if (m_kanalKategoriPaneli && m_kanalKategoriPaneli->isVisible()) {
        m_kanalKategoriPaneli->hide();
        return;
    }
    if (!m_kanalKategoriPaneli) {
        m_kanalKategoriPaneli = new CategoryDropdown(m_api, this);
        connect(m_kanalKategoriPaneli, &CategoryDropdown::secildi, this,
                [this](const QJsonObject &kategori) {
            if (m_kanalKategoriKanali.isEmpty()) return;
            kanalKategorisiniSec(m_kanalKategoriKanali,
                                 kategori["external_id"].toString(),
                                 kategori["name"].toString(),
                                 kategori["path"].toString());
        });
    }
    m_kanalKategoriKanali = kod;
    m_kanalKategoriPaneli->ac(k->kategori, m_sellerId,
                              kanalAdiniBul(kod) + QString::fromUtf8(
                                  " Kategorileri"),
                              kod);
}

void ProductEditForm::akilliKategoriUyarisiniYaz(const QJsonObject &kategori)
{
    if (!m_akilliKategoriUyari) return;

    // SİSTEM KATEGORİSİNİN ALTINDA YALNIZ KENDİ UYARISI KALIYOR.
    //
    // Önce bütün pazaryerlerinin eşleşme durumu tek metinde birleşip
    // burada yazıyordu: kullanıcı kategoriyi seçtiği yerde başka bir
    // pazaryerinin eksiğini okuyor, hangi kutuya bakacağını
    // bilemiyordu. Pazaryerine ait her uyarı artık o pazaryerinin
    // kendi kutusunda (kanalKategorileriniUygula).
    //
    // UÇ KATEGORİNİN KENDİ NOTU BURADA KALIYOR: o not seçilen
    // kategoriye ait, bir pazaryerine değil (ADR-0046 §4).
    const CategoryMatchSummary ozet = summarizeCategoryMatches(kategori);
    const QString metin = ozet.note;

    m_akilliKategoriUyari->setText(metin);
    m_akilliKategoriUyari->setVisible(!metin.isEmpty());
    m_kosulluUyari->setText(metin);
    m_kosulluUyari->setVisible(!metin.isEmpty());
}

// kategoriPaneliniAc, kategori kutusunun altındaki paneli açar.
//
// PANEL AĞACIN BİR SEVİYESİNİ gösteriyor: arama kutusu üstte, altında
// kategoriler, alt kategorisi olanın sağında ok. İçine inilince üstte
// geri tuşu çıkıyor.
void ProductEditForm::kategoriPaneliniAc()
{
    if (m_sellerId.isEmpty() || !m_akilliKategoriArama) return;

    // AÇIKKEN TIKLAMAK KAPATIYOR: düğme gibi davranıyor.
    if (m_kategoriPaneli && m_kategoriPaneli->isVisible()) {
        m_kategoriPaneli->hide();
        return;
    }

    if (!m_kategoriPaneli) {
        m_kategoriPaneli = new CategoryDropdown(m_api, this);
        connect(m_kategoriPaneli, &CategoryDropdown::secildi, this,
                &ProductEditForm::akilliKategoriyiSec);
    }

    const QString kaynak = m_akilliKategoriPazaryeri.isEmpty()
                               ? QString::fromUtf8("Kategoriler")
                               : m_akilliKategoriPazaryeri + QString::fromUtf8(" Kategorileri");
    m_kategoriPaneli->ac(m_akilliKategoriArama, m_sellerId, kaynak);
}

// eventFilter, kategori kutusuna tıklanmasını yakalar.
//
// Kutu salt okunur: yazı yazılmıyor, tıklanınca panel açılıyor.
// kanalAdiniBul, kanal kodunun kullanıcıya görünen adı.
QString ProductEditForm::kanalAdiniBul(const QString &kod) const
{
    for (const Kanal &k : m_kanallar) {
        if (k.kod == kod) return k.ad;
    }
    return kod;
}

// bilgiBalonunuAc, ⓘ simgesinin açıklamasını balonda gösterir.
//
// BALON TEK: her simgeye ayrı pencere açılsaydı ekranda üst üste
// yığılırlardı. Aynı balon her seferinde yeniden doldurulup
// tıklanan simgenin altına taşınıyor.
void ProductEditForm::bilgiBalonunuAc(QWidget *simge)
{
    if (!simge) return;
    const QString govde = simge->property("balonGovde").toString();
    if (govde.isEmpty()) return;

    if (!m_bilgiBalonu) m_bilgiBalonu = new InfoPopup(this);
    m_bilgiBalonu->goster(simge,
                          simge->property("balonBaslik").toString(), govde);
}

bool ProductEditForm::eventFilter(QObject *nesne, QEvent *olay)
{
    // YALNIZ FARE BASIŞI: odak olayı ikinci açılışta hiç doğmuyordu,
    // çünkü panel kapandıktan sonra odak kutuda kalıyor. Basış her
    // tıklamada doğuyor.
    if (nesne == m_akilliKategoriArama &&
        olay->type() == QEvent::MouseButtonPress) {
        kategoriPaneliniAc();
    }

    // PAZARYERİ KATEGORİ KUTUSUNA TIKLAMA: o pazaryerinin ağacı.
    if (olay->type() == QEvent::MouseButtonPress) {
        auto *kutu = qobject_cast<QLineEdit *>(nesne);
        if (kutu && !kutu->property("kanalKodu").isNull()) {
            kanalKategoriPaneliniAc(
                kutu->property("kanalKodu").toString());
        }
    }

    // ⓘ SİMGESİNE TIKLAMA: açıklama balonunu açıyor.
    if (olay->type() == QEvent::MouseButtonRelease) {
        auto *etiket = qobject_cast<QLabel *>(nesne);
        if (etiket && etiket->objectName() == QLatin1String("alanBilgi")) {
            bilgiBalonunuAc(etiket);
        }
    }
    return QWidget::eventFilter(nesne, olay);
}


// kanalOnizlemesiniIste, varyantın ortak değerlerini sunucuya yollayıp
// her pazaryerinin kuralından geçmiş hâlini ister.
//
// HİÇBİR ŞEY KAYDEDİLMİYOR. Kullanıcı varyantı doldurup "Ekle" dediği
// anda satırların türetilmiş değerle dolması gerekiyor; kaydetmeyi
// beklemek, ekranda bir şey görüp kanala başkasının gitmesi demekti.
void ProductEditForm::kanalOnizlemesiniIste(int sira)
{
    const Varyant *v = varyant(sira);
    if (!v || m_sellerId.isEmpty() || v->kanalSatirlari.isEmpty()) return;

    QJsonObject govde;
    govde["seller_id"] = m_sellerId;
    govde["variant_position"] = sira;

    QJsonArray kanallar;
    for (const KanalSatiri &s : v->kanalSatirlari) {
        kanallar.append(s.kanal);
    }
    if (kanallar.isEmpty()) return;
    govde["channels"] = kanallar;

    for (const auto &t : kKanalAlanlari) {
        const QString anahtar = QLatin1String(t.anahtar);
        QLineEdit *ortak = v->alanlar.value(anahtar, nullptr);
        govde[anahtar] = ortak ? ortak->text().trimmed() : QString();
    }

    m_api->previewCatalogChannelValues(govde,
        [this, kendim = QPointer<ProductEditForm>(this), sira]
        (bool ok, QJsonArray degerler) {
        if (!kendim || !ok) return;
        kanalOnizlemesiniUygula(sira, degerler);
    });
}

// kanalOnizlemesiniUygula, önizlemeyi satırlara yazar.
void ProductEditForm::kanalOnizlemesiniUygula(int sira,
                                              const QJsonArray &degerler)
{
    Varyant *v = varyant(sira);
    if (!v) return;

    for (const auto &dv : degerler) {
        const QJsonObject d = dv.toObject();
        for (KanalSatiri &s : v->kanalSatirlari) {
            if (s.kanal != d["channel"].toString()) continue;

            for (auto it = s.alanlar.begin(); it != s.alanlar.end(); ++it) {
                if (!d.contains(it.key())) continue;
                const QString turetilmis = d[it.key()].toString();
                s.turetilmisDegerler.insert(it.key(), turetilmis);

                // ELLE YAZILAN KORUNUYOR: kullanıcının düzeltmesi
                // türetilmiş değerle ezilmiyor.
                if (s.elleYazilan.contains(it.key())) continue;
                it.value()->setText(turetilmis);
            }

            s.alanNotlari.clear();
            for (const auto &nv : d["notices"].toArray()) {
                const QJsonObject n = nv.toObject();
                const QString alan = n["field"].toString();
                s.alanNotlari.insert(alan,
                    QString::fromUtf8("%1: \"%2\" yerine \"%3\" "
                                      "gidecek — %4")
                        .arg(alanAdi(alan), n["original"].toString(),
                             n["applied"].toString(),
                             n["reason"].toString()));
            }
        }
    }
    kanalBilgiSimgeleriniTazele();
    eksikleriYenile();
}

// kanalKurallariniYukle, pazaryerlerinin alan kurallarını getirir.
//
// EKRAN KURAL BİLMİYOR: her alanın yanındaki ⓘ bu listeden doluyor.
// Kural metni kanalı uygulayan adaptörden geliyor; burada kanal adı
// geçen tek bir koşul yok.
void ProductEditForm::kanalKurallariniYukle()
{
    m_api->listCatalogChannelRules(
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray kurallar) {
        if (!kendim || !ok) return;
        kanalKurallariniUygula(kurallar);
    });
}

// kanalKurallariniUygula, kuralları satırlardaki ⓘ'lere yazar.
void ProductEditForm::kanalKurallariniUygula(const QJsonArray &kurallar)
{
    m_kanalKurallari.clear();
    for (const auto &v : kurallar) {
        const QJsonObject k = v.toObject();
        m_kanalKurallari[k["channel"].toString()][k["field"].toString()] =
            k["text"].toString();
    }
    kanalBilgiSimgeleriniTazele();
}

// kanalBilgiSimgeleriniTazele, her satırdaki ⓘ'yi yeniden yazar.
//
// NOT VARSA NOT ÖNDE: kuralın ne dediğini değil, DEĞERİN NE OLDUĞUNU
// bilmek daha acil. Kural metni notun altında duruyor.
void ProductEditForm::kanalBilgiSimgeleriniTazele()
{
    for (const Varyant &v : m_varyantlar) {
        for (const KanalSatiri &s : v.kanalSatirlari) {
            const auto kurallar = m_kanalKurallari.value(s.kanal);
            for (auto it = s.alanBilgileri.begin();
                 it != s.alanBilgileri.end(); ++it) {
                const QString kural = kurallar.value(it.key());
                const QString not_ = s.alanNotlari.value(it.key());

                QStringList parcalar;
                if (!not_.isEmpty()) parcalar << not_;
                if (!kural.isEmpty()) parcalar << kural;

                const QString govde =
                    parcalar.join(QString::fromUtf8("\n\n"));
                it.value()->setToolTip(govde);
                // BALONUN BAŞLIĞI: hangi pazaryerinin hangi alanından
                // söz edildiği. Balon tek ve her simge için yeniden
                // dolduruluyor; başlık olmazsa hangi satıra ait
                // olduğu kaybolur.
                it.value()->setProperty("balonBaslik",
                    QString::fromUtf8("%1 · %2")
                        .arg(kanalAdiniBul(s.kanal), alanAdi(it.key())));
                it.value()->setProperty("balonGovde", govde);
                // DEĞİŞEN ALAN AYRI TONDA: kural herkeste var, not
                // yalnız değişende.
                it.value()->setPixmap(bilgiSimgesi(!not_.isEmpty()));
                it.value()->setVisible(!parcalar.isEmpty());
            }
        }
    }
}

// kanalSaticilariniYukle, her pazaryerinin satıcılarını ve
// şablonlarını getirir.
//
// ÜÇ ADIM: önce firmalar, sonra her firmanın platform bağlantıları
// (hangi pazaryerinde hesabı var), en son o pazaryerindeki aktarım
// şablonları. Satıcı listesi BAĞLANTIDAN geliyor, şablondan değil:
// şablonu henüz açılmamış satıcı da listede görünmeli, yoksa kullanıcı
// satıcıyı hiç seçemeden şablon açmak zorunda kalırdı.
void ProductEditForm::kanalSaticilariniYukle()
{
    m_kanalSaticilari.clear();
    m_api->listCatalogSellers(
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray firmalar) {
        if (!kendim || !ok || firmalar.isEmpty()) return;

        auto kalan = QSharedPointer<int>::create(int(firmalar.size()));
        for (const auto &v : firmalar) {
            const QJsonObject firma = v.toObject();
            const QString firmaId = firma["id"].toString();
            const QString firmaAd = firma["name"].toString();

            m_api->listConnections(firmaId,
                [this, kendim, kalan, firmaId, firmaAd]
                (bool bagOk, QJsonArray baglantilar) {
                if (!kendim) return;
                if (bagOk) {
                    for (const auto &b : baglantilar) {
                        const QJsonObject c = b.toObject();
                        // YALNIZ DOĞRULANMIŞ BAĞLANTI: durumu "ok"
                        // olmayan hesaba ürün gönderilemiyor.
                        if (c["status"].toString() != "ok") continue;
                        QJsonObject satici;
                        satici["id"] = firmaId;
                        satici["name"] = firmaAd;
                        satici["templates"] = QJsonArray{};
                        m_kanalSaticilari[c["platform"].toString()]
                            .append(satici);
                    }
                }
                if (--(*kalan) > 0) return;
                kanalSablonlariniYukle();
            });
        }
    });
}

// kanalSablonlariniYukle, her pazaryeri için şablonları getirip
// satıcıların altına yazar.
void ProductEditForm::kanalSablonlariniYukle()
{
    if (m_sellerId.isEmpty()) {
        kanalSaticilariniDagit();
        return;
    }

    const QStringList kanallar = m_kanalSaticilari.keys();
    if (kanallar.isEmpty()) return;

    auto kalan = QSharedPointer<int>::create(int(kanallar.size()));
    for (const QString &kanal : kanallar) {
        m_api->listCatalogTransferTemplates(m_sellerId, kanal, QString(),
            [this, kendim = QPointer<ProductEditForm>(this), kalan, kanal]
            (bool ok, QJsonObject veri) {
            if (!kendim) return;
            if (ok) {
                QHash<QString, QJsonArray> sahibine;
                for (const auto &t : veri["templates"].toArray()) {
                    const QJsonObject sablon = t.toObject();
                    sahibine[sablon["target_partner_id"].toString()]
                        .append(sablon);
                }
                QJsonArray guncel;
                for (const auto &sv : m_kanalSaticilari[kanal]) {
                    QJsonObject satici = sv.toObject();
                    satici["templates"] =
                        sahibine.value(satici["id"].toString());
                    guncel.append(satici);
                }
                m_kanalSaticilari[kanal] = guncel;
            }
            if (--(*kalan) > 0) return;
            kanalSaticilariniDagit();
        });
    }
}

// kanalSaticilariniDagit, toplanan listeyi kutulara yazar.
void ProductEditForm::kanalSaticilariniDagit()
{
    QJsonObject kanalBasina;
    for (auto it = m_kanalSaticilari.constBegin();
         it != m_kanalSaticilari.constEnd(); ++it) {
        kanalBasina.insert(it.key(), it.value());
    }
    kanalSaticilariniUygula(kanalBasina);
}

// kanalSaticilariniUygula, pazaryeri kodundan satıcı listesine olan
// eşlemeyi kutulara yazar.
//
// AYRI DURUYOR ki testten çağrılabilsin: üç ağ isteğinin sonunda
// çalışan bu adım sunucusuz testte hiç çalışmıyordu ve "satıcı
// gelmiyor" hatası testlerden kaçtı.
void ProductEditForm::kanalSaticilariniUygula(const QJsonObject &kanalBasina)
{
    // BAĞLI OLMAK = O PAZARYERİNDE HESABI OLAN EN AZ BİR FİRMA.
    // Satır bu bayrağa göre sönüyor.
    for (Kanal &k : m_kanallar) {
        k.bagli = !kanalBasina.value(k.kod).toArray().isEmpty();
    }

    for (const KanalKutusu &k : m_kanalKutulari) {
        kanalSaticilariniCiz(k.kanal, kanalBasina.value(k.kanal).toArray());
    }
    kanalKutulariniTazele();
    kanalSatirlariniTazele();
}

void ProductEditForm::kategorileriYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->listCatalogProductCategories(m_sellerId,
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim || !ok) return;
        const QString secili = m_kategori->currentData().toString();
        m_kategori->clear();
        m_kategori->addItem(QString::fromUtf8("— kategori seç —"), QString());

        std::function<void(const QJsonArray &, int)> ekle =
            [&](const QJsonArray &dallar, int derinlik) {
            for (const auto &v : dallar) {
                const auto k = v.toObject();
                m_kategori->addItem(
                    QString(derinlik * 4, ' ') + k["name"].toString(),
                    k["id"].toString());
                ekle(k["children"].toArray(), derinlik + 1);
            }
        };
        ekle(data["categories"].toArray(), 0);

        const int i = m_kategori->findData(secili);
        if (i >= 0) m_kategori->setCurrentIndex(i);
    });
}

void ProductEditForm::markalariYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->listCatalogBrands(m_sellerId,
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray brands) {
        if (!kendim || !ok) return;
        const QString secili = m_marka->currentText();
        m_marka->clear();
        m_marka->addItem(QString(), QString());
        for (const auto &v : brands) {
            const auto b = v.toObject();
            m_marka->addItem(b["name"].toString(), b["id"].toString());
        }
        const int i = m_marka->findText(secili);
        if (i >= 0) m_marka->setCurrentIndex(i);
        else m_marka->setCurrentText(secili);
    });
}

// sahipleriYukle, ürün sahibi kutusunu iş ortaklarından doldurur.
//
// FİRMANIN KENDİSİ DE BİR SEÇENEK: ürünlerin çoğu firmanın kendi malı.
// sahipleriYukle, ürün sahibi kutusunu doldurur.
//
// FİRMALAR GELİYOR, TEDARİKÇİLER DEĞİL. Ürün sahibi, malın hangi
// firmanın olduğunu söylüyor (ADR-0048 madde 4): kendi firmamız ya da
// ürünü bize bırakan başka bir firma. Önceki hâlinde tedarikçi listesi
// çekiliyordu ve kutuda mal aldığımız şirketler çıkıyordu — bambaşka
// bir liste.
void ProductEditForm::sahipleriYukle()
{
    m_api->listCatalogSellers(
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray firmalar) {
        if (!kendim || !ok) return;
        urunSahipleriniCiz(firmalar);
    });
}

void ProductEditForm::urunSahipleriniCiz(const QJsonArray &sahipler)
{
    const QString secili = m_sahip->currentData().toString();
    m_sahip->clear();
    m_sahip->addItem(QString::fromUtf8("Bu ürünün sahibini seç"), QString());
    for (const auto &v : sahipler) {
        const QJsonObject o = v.toObject();
        QString ad = o["name"].toString();
        if (ad.isEmpty()) ad = o["title"].toString();
        m_sahip->addItem(ad, o["id"].toString());
    }
    const int i = m_sahip->findData(secili);
    if (i >= 0) m_sahip->setCurrentIndex(i);
    eksikleriYenile();
}

// kanallariYukle, kanal listesini SATICILARIN BAĞLANTILARINDAN kurar.
//
// LİSTE KODA YAZILMIYOR: yeni bir kanal bağlandığında ekran kodu
// değişmiyor. Kanalın adı ve ürün yükleme desteği platform kaydından,
// rengi de kanal kaydından geliyor.
void ProductEditForm::kanallariYukle()
{
    m_api->listPlatforms(
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonArray platformlar) {
        if (!kendim || !ok) return;
        QJsonArray kanallar;
        for (const auto &v : platformlar) {
            const QJsonObject p = v.toObject();
            // SATIŞ KANALI OLMAYAN PLATFORM LİSTEYE GİRMİYOR.
            //
            // Kargo entegrasyonu (Kargonomi) buraya ait değil: oraya
            // ürün açılmıyor, oradan gönderi oluşturuluyor. Ölçüt
            // "bağlanabiliyor mu" değil "ürün satılan bir yer mi".
            //
            // Bağlantısı henüz yazılmamış pazaryeri (İdeaSoft) LİSTEDE
            // DURUYOR ve sebebi satırında yazıyor: kullanıcı neyin
            // olmadığını görmeli.
            if (!p["sales_channel"].toBool()) continue;
            QJsonObject k;
            k["channel"] = p["key"];
            k["label"] = p["label"];
            if (p.contains("color")) k["color"] = p["color"];
            if (p.contains("product_upload")) {
                k["product_upload"] = p["product_upload"];
            }
            if (p.contains("product_upload_note")) {
                k["product_upload_note"] = p["product_upload_note"];
            }
            kanallar.append(k);
        }
        kanallariCiz(kanallar);
        // SATICILAR DA YÜKLENİYOR. Çizim fonksiyonu vardı ve testi de
        // vardı ama ÜRETİMDE KİMSE ÇAĞIRMIYORDU: pazaryeri kutusu
        // açılınca altında satıcı çıkmıyordu.
        kanalSaticilariniYukle();
        kanalKurallariniYukle();
    });
}

void ProductEditForm::kalemEkle(int sira)
{
    Varyant *v = varyant(sira);
    if (!v) return;

    if (m_sellerId.isEmpty()) {
        // BU SAYFADA SEÇİLECEK SATICI YOK: katalog firmaya ait
        // (ADR-0048). Mesaj "satıcı seçin" diyordu ve kullanıcı
        // olmayan bir kutuyu arıyordu.
        uyariKutusu(this, QString::fromUtf8("Ürün"),
                    QString::fromUtf8(
                        "Firma kaydı okunamadığı için kalem listesi "
                        "açılamıyor. Sayfayı yeniden açmayı deneyin."));
        return;
    }
    // REÇETE EKRANIYLA AYNI SEÇİCİ: kalemler ana kalemleri altında
    // gruplu, arama kutulu, mevcut stoğu görünen.
    const QJsonObject kalem =
        ItemPickerDialog::sec(m_api, m_sellerId, QString(), this);
    if (kalem.isEmpty()) return;

    // AYNI KALEM AYNI VARYANTA İKİ KEZ BAĞLANAMIYOR: miktar tek
    // satırda durmak zorunda, yoksa "kaç tane" sorusunun iki cevabı
    // oluyor. Başka bir varyantta duruyor olması sorun değil — iki
    // varyant aynı kalemi paylaşabiliyor.
    for (const auto &k : v->kalemler) {
        if (k.itemId == kalem["id"].toString()) {
            uyariKutusu(this, QString::fromUtf8("Kalem bağı"),
                        QString::fromUtf8(
                            "Bu kalem bu varyanta zaten bağlı. Miktarı "
                            "değiştirmek istiyorsan satırdaki kutuyu "
                            "düzelt."));
            return;
        }
    }
    kalemSatiriEkle(sira, kalem, "1");
}

// yeniAcilanKalemiBagla, kalem ekranında AÇILAN kalemi varyanta bağlar.
//
// "+ Yeni Kalem Oluştur" kullanıcıyı kalem ekranına gönderiyor. Orada
// açılan kalem geri dönüldüğünde bağlanmazsa kullanıcı aynı kalemi bir
// de elle aramak zorunda kalıyor — zaten bağlamak için açmıştı.
void ProductEditForm::yeniAcilanKalemiBagla(const QJsonObject &kalem)
{
    if (kalem.isEmpty() || kalem["id"].toString().isEmpty()) return;
    Varyant *v = varyant(m_kalemIsteyenVaryant);
    if (!v) return;
    for (const auto &k : v->kalemler) {
        if (k.itemId == kalem["id"].toString()) return;
    }
    kalemSatiriEkle(m_kalemIsteyenVaryant, kalem, "1");
}

void ProductEditForm::kalemSatiriEkle(int sira, const QJsonObject &kalem,
                                      const QString &miktar)
{
    Varyant *v = varyant(sira);
    if (!v || !v->kalemTablo) return;

    QTableWidget *tablo = v->kalemTablo;
    const int row = tablo->rowCount();
    tablo->insertRow(row);

    KalemSatiri s;
    s.itemId = kalem["id"].toString();
    s.ad = kalem["name"].toString();
    s.stokKodu = kalem["stock_code"].toString();
    s.birim = kalem["unit_name"].toString();
    s.bakiye = kalem["balance"].toString();

    tablo->setItem(row, 0, new QTableWidgetItem(s.ad));
    auto ortala = [tablo, row](int kolon, const QString &metin,
                               const QString &bosMetin) {
        // BOŞ HÜCRE ÇİZGİYLE DEĞİL SEBEBİYLE ANLATILIYOR.
        auto *h = new QTableWidgetItem(metin.isEmpty() ? bosMetin : metin);
        h->setTextAlignment(Qt::AlignCenter);
        tablo->setItem(row, kolon, h);
    };
    ortala(1, s.stokKodu, QString::fromUtf8("stok kodu yok"));
    ortala(2, s.birim, QString::fromUtf8("birim yok"));
    ortala(3, s.bakiye, QString::fromUtf8("hareket yok"));

    s.miktar = new QLineEdit(miktar);
    s.miktar->setObjectName("formInput");
    s.miktar->setAlignment(Qt::AlignCenter);
    s.miktar->setToolTip(QString::fromUtf8(
        "BİR ADET varyantta bu kalemden kaç tane var."));
    connect(s.miktar, &QLineEdit::textChanged, this,
            [this] { eksikleriYenile(); });
    tablo->setCellWidget(row, 4, s.miktar);

    auto *sil = new QPushButton(QString::fromUtf8("Sil"));
    sil->setObjectName("tehlikeBtn");
    sil->setCursor(Qt::PointingHandCursor);
    connect(sil, &QPushButton::clicked, this, [this, kutu = v->kutu, sil] {
        for (int i = 0; i < m_varyantlar.size(); ++i) {
            Varyant &vv = m_varyantlar[i];
            if (vv.kutu != kutu) continue;
            for (int r = 0; r < vv.kalemTablo->rowCount(); ++r) {
                if (vv.kalemTablo->cellWidget(r, 5) != sil) continue;
                vv.kalemTablo->removeRow(r);
                vv.kalemler.removeAt(r);
                kalemTablosununBoyunuAyarla(vv);
                eksikleriYenile();
                return;
            }
            return;
        }
    });
    tablo->setCellWidget(row, 5, sil);

    v->kalemler.append(s);
    kalemTablosununBoyunuAyarla(*v);
    eksikleriYenile();
}

// kalemTablosununBoyunuAyarla, tabloyu satır sayısı kadar yükseltir.
//
// SABİT YÜKSEKLİK BIRAKILMIYOR: tek satırlık tablonun altında yarım
// kart boş kalıyor ve blok ekranın ortasında asılı duruyordu. Üst
// sınır var; yirmi satırlık tablo kartı ekrandan taşırırdı.
void ProductEditForm::kalemTablosununBoyunuAyarla(Varyant &v)
{
    if (!v.kalemTablo) return;
    const bool dolu = v.kalemTablo->rowCount() > 0;
    v.kalemTablo->setVisible(dolu);
    if (v.kalemBos) v.kalemBos->setVisible(!dolu);
    if (!dolu) return;

    const int baslik = v.kalemTablo->horizontalHeader()->height();
    const int satir = v.kalemTablo->verticalHeader()->defaultSectionSize();
    const int gereken = baslik + v.kalemTablo->rowCount() * satir + 8;
    v.kalemTablo->setFixedHeight(qBound(96, gereken, 420));
}

void ProductEditForm::kalemleriCiz(int sira, const QJsonArray &kalemler)
{
    Varyant *v = varyant(sira);
    if (!v || !v->kalemTablo) return;

    v->kalemTablo->setRowCount(0);
    v->kalemler.clear();
    for (const auto &kv : kalemler) {
        const QJsonObject k = kv.toObject();
        kalemSatiriEkle(sira, k, k["quantity"].toString());
    }
    kalemTablosununBoyunuAyarla(*v);
    eksikleriYenile();
}

// kalemTablosu, bir varyantın kalem tablosu.
QTableWidget *ProductEditForm::kalemTablosu(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->kalemTablo : nullptr;
}

QLabel *ProductEditForm::kalemBosSatiri(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->kalemBos : nullptr;
}

QLineEdit *ProductEditForm::varyantStokKutusu(int sira) const
{
    const Varyant *v = varyant(sira);
    return v ? v->stok : nullptr;
}

// ── Eksikler ───────────────────────────────────────────────────────

// eksikler, doldurulmamış zorunlu alanları listeler.
//
// pazaraGonder true ise GÖNDERİM için gerekenler de aranıyor: görsel ve
// en az bir pazaryeri seçimi. Ürün bunlar olmadan da sisteme yazılıyor;
// görsel sonradan eklenip gönderim o zaman yapılıyor.
QStringList ProductEditForm::eksikler(bool pazaraGonder) const
{
    QStringList eksik;

    if (m_baslik->text().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("ürün başlığı");
    }
    if (m_sistemKodu->text().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("sistem kodu");
    }
    const bool akilli = m_kategoriMod == "smart";
    const bool kategoriVar = akilli
        ? !m_akilliKategoriKimlik.isEmpty()
        : !m_kategori->currentData().toString().isEmpty();
    if (!kategoriVar) eksik << QString::fromUtf8("kategori");
    if (m_marka->currentText().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("marka");
    }
    if (m_sahip->currentData().toString().isEmpty()) {
        eksik << QString::fromUtf8("ürün sahibi");
    }
    if (m_aciklama->toPlainText().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("açıklama");
    }
    if (m_varyantlar.isEmpty()) {
        eksik << QString::fromUtf8("en az bir varyant");
    }

    // VARYANT BAŞINA ZORUNLU ALANLAR.
    //
    // ETİKET ZORUNLU DEĞİL: kullanıcının kendi notu, hiçbir pazaryerine
    // gitmiyor (ADR-0049 §3).
    struct VaryantAlan {
        const char *anahtar;
        const char *ad;
    };
    static const VaryantAlan zorunluAlanlar[] = {
        {"barcode",      "barkodu"},
        {"merchant_sku", "satıcı kodu"},
        {"list_price",   "indirimsiz fiyatı"},
        {"sale_price",   "indirimli fiyatı"},
        {"stock",        "gerçek stoğu"},
        {"vat_rate",     "KDV oranı"},
    };
    for (int i = 0; i < m_varyantlar.size(); ++i) {
        const Varyant &v = m_varyantlar[i];
        // KALEM BAĞI ÖNCE: bağsız varyantın stoğu okunamıyor ve
        // pazaryerine gidecek sayı hiç çıkmıyor (ADR-0049 §1).
        if (v.kalemler.isEmpty()) {
            eksik << QString::fromUtf8("varyant %1 için kalem bağı")
                         .arg(i + 1);
        }
        for (const auto &t : zorunluAlanlar) {
            QLineEdit *g = v.alanlar.value(QLatin1String(t.anahtar), nullptr);
            if (g && g->text().trimmed().isEmpty()) {
                eksik << QString::fromUtf8("varyant %1 %2")
                             .arg(i + 1).arg(QString::fromUtf8(t.ad));
            }
        }
    }

    if (!pazaraGonder) return eksik;

    // GÖRSEL YALNIZ GÖNDERİMDE ZORUNLU: pazaryerleri görselsiz ilan
    // açmıyor.
    if (m_gorseller.isEmpty()) {
        eksik << QString::fromUtf8("en az bir görsel");
    }
    int seciliKanal = 0;
    for (const KanalKutusu &k : m_kanalKutulari) {
        if (k.secim && k.secim->isChecked()) ++seciliKanal;
    }
    if (seciliKanal == 0) {
        eksik << QString::fromUtf8("en az bir pazaryeri seçimi");
    }
    // ŞABLONSUZ SATICI GÖNDERİMİ DURDURUYOR: o satıcı için aktarım
    // hazırlanamıyor.
    for (const KanalKutusu &k : m_kanalKutulari) {
        if (!k.secim || !k.secim->isChecked()) continue;
        for (auto it = k.saticiSecimleri.begin();
             it != k.saticiSecimleri.end(); ++it) {
            if (!it.value()->isChecked()) continue;
            if (!k.saticiSablonlari.contains(it.key())) {
                eksik << QString::fromUtf8(
                    "%1 için seçilen satıcının aktarım şablonu").arg(k.kanal);
            }
        }
    }
    return eksik;
}

void ProductEditForm::eksikleriYenile()
{
    if (!m_eksikSatir || !m_kaydetBtn || !m_kanallaraBtn) return;

    // DÜĞMELER HER ZAMAN AÇIK ve ne yaptıklarını söylüyor.
    m_kaydetBtn->setEnabled(true);
    m_kanallaraBtn->setEnabled(true);
    m_kaydetBtn->setToolTip(QString::fromUtf8(
        "Ürünü yalnız sisteme yazar; hiçbir pazaryerine göndermez."));
    m_kanallaraBtn->setToolTip(QString::fromUtf8(
        "Ürünü sisteme yazar ve seçilen pazaryeri-satıcı hedeflerini "
        "kurar."));

    // KULLANICI DENEMEDEN LİSTE AÇILMIYOR.
    if (!m_eksikGoster) {
        m_eksikSatir->clear();
        m_eksikSatir->setToolTip(QString());
        return;
    }

    const QStringList sistemeEksik = eksikler(false);
    const QStringList pazaraEksik = eksikler(true);

    if (!sistemeEksik.isEmpty()) {
        const QString metin = QString::fromUtf8("Kayıt için eksik: %1")
            .arg(sistemeEksik.join(QString::fromUtf8(" · ")));
        m_eksikSatir->setText(metin);
        m_eksikSatir->setToolTip(metin);
    } else if (!pazaraEksik.isEmpty()) {
        const QString metin = QString::fromUtf8(
            "Sisteme eklenebilir. Pazaryerlerine göndermek için eksik: %1")
            .arg(pazaraEksik.join(QString::fromUtf8(" · ")));
        m_eksikSatir->setText(metin);
        m_eksikSatir->setToolTip(metin);
    } else {
        m_eksikSatir->setText(QString::fromUtf8("Kayıt için eksik yok."));
        m_eksikSatir->setToolTip(QString());
    }

}

// hataGoster, hatayı ALT ŞERİTTE, düğmelerin yanında gösterir.
//
// HATA SATIRI FORMUN İÇİNDEYDİ ve kaydırma alanının altında kalıyordu:
// kullanıcı düğmeye basıyor, hata ekranın görünmeyen bir yerinde
// yazılıyor ve "tepki vermedi" diye okunuyordu.
void ProductEditForm::hataGoster(const QString &metin)
{
    m_hata->setText(metin);
    m_hata->show();

    m_eksikSatir->setText(metin);
    m_eksikSatir->setToolTip(metin);
    m_eksikSatir->setProperty("hatali", true);
    m_eksikSatir->style()->unpolish(m_eksikSatir);
    m_eksikSatir->style()->polish(m_eksikSatir);
}

// hatayiTemizle, kırmızı şeridi normale döndürür.
void ProductEditForm::hatayiTemizle()
{
    m_hata->hide();
    m_eksikSatir->setProperty("hatali", false);
    m_eksikSatir->style()->unpolish(m_eksikSatir);
    m_eksikSatir->style()->polish(m_eksikSatir);
    eksikleriYenile();
}

// ── Kayıt ──────────────────────────────────────────────────────────

QJsonObject ProductEditForm::istekKur(QString *hata) const
{
    QJsonObject istek;
    istek["seller_id"] = m_sellerId;
    istek["owner_partner_id"] = m_sahip->currentData().toString();

    const QString baslik = m_baslik->text().trimmed();
    if (baslik.isEmpty()) {
        *hata = QString::fromUtf8("Ürün başlığı zorunlu.");
        return {};
    }
    istek["title"] = baslik;
    istek["description"] = m_aciklama->toPlainText().trimmed();
    // SİSTEM KODU ÜRÜNÜN ALANI (ADR-0051 §1).
    istek["system_code"] = m_sistemKodu->text().trimmed();
    istek["category_id"] = m_kategori->currentData().toString();

    // İKİ KATEGORİ DE GİDİYOR (ADR-0044 §8): sunucu açık olmayan modun
    // alanını isteğe bakmadan kayıttaki değerinden koruyor.
    istek["source_category_marketplace"] = m_akilliKategoriPazaryeri;
    istek["source_category_external_id"] = m_akilliKategoriKimlik;

    // MARKA YAZILABİLİR KUTUDAN OKUNUYOR: elle yazılan ad listede
    // yoksa kimliği de yok. Kaydetme anında marka açılıyor.
    const QString markaAdi = m_marka->currentText().trimmed();
    const int mi = m_marka->findText(markaAdi);
    istek["brand_id"] = mi >= 0 ? m_marka->itemData(mi).toString() : QString();

    if (m_varyantlar.isEmpty()) {
        *hata = QString::fromUtf8(
            "Ürün en az bir varyant taşımalı. Satılan birim varyant.");
        return {};
    }

    QJsonArray varyantlar;
    QStringList barkodlar;
    for (int i = 0; i < m_varyantlar.size(); ++i) {
        const Varyant &v = m_varyantlar[i];
        const QString barkod = v.alanlar.value("barcode")->text().trimmed();
        if (barkod.isEmpty()) {
            *hata = QString::fromUtf8("Varyant %1 barkodsuz.").arg(i + 1);
            return {};
        }
        // AYNI ÜRÜNDE BARKOD TEKİL: aynı barkod iki varyantta kanalda
        // hangi malın çıkacağını belirsiz bırakıyor.
        const int onceki = barkodlar.indexOf(barkod);
        if (onceki >= 0) {
            *hata = QString::fromUtf8(
                "Varyant %1 ile varyant %2 aynı barkodu taşıyor: %3")
                    .arg(onceki + 1).arg(i + 1).arg(barkod);
            return {};
        }
        barkodlar << barkod;

        // KALEM BAĞI VARYANTIN İÇİNDE GİDİYOR (ADR-0049 §1).
        if (v.kalemler.isEmpty()) {
            *hata = QString::fromUtf8(
                "Varyant %1 hiçbir kaleme bağlı değil. Bağsız varyantın "
                "stoğu okunamıyor.").arg(i + 1);
            return {};
        }
        QJsonArray baglar;
        for (const KalemSatiri &k : v.kalemler) {
            const QString miktar = k.miktar->text().trimmed();
            if (miktar.isEmpty()) {
                *hata = QString::fromUtf8(
                    "Varyant %1, \"%2\" kaleminin miktarı girilmedi.")
                        .arg(i + 1).arg(k.ad);
                return {};
            }
            QJsonObject b;
            b["item_id"] = k.itemId;
            b["quantity"] = miktar;
            baglar.append(b);
        }

        QJsonObject o;
        // KİMLİK GERİ GİDİYOR (ADR-0052): gönderilmezse sunucu bunu
        // yeni varyant sayıyor, eski satır siliniyor ve o varyantın
        // pazaryeri bilgileri onunla birlikte düşüyor.
        if (!v.kimlik.isEmpty()) o["id"] = v.kimlik;
        o["barcode"] = barkod;
        o["merchant_sku"] = v.alanlar.value("merchant_sku")->text().trimmed();
        o["list_price"] = v.alanlar.value("list_price")->text().trimmed();
        o["sale_price"] = v.alanlar.value("sale_price")->text().trimmed();
        o["vat_rate"] = v.alanlar.value("vat_rate")->text().trimmed();
        // ETİKET HİÇBİR PAZARYERİNE GİTMİYOR (ADR-0049 §3), yalnız
        // kayda giriyor: kullanıcı varyantı kendi gözüyle ayırıyor.
        o["label"] = v.alanlar.value("label")->text().trimmed();
        // STOK KULLANICININ GİRDİĞİ SAYI (ADR-0050 §1): pazaryerine
        // giden de bu. Boş gidebiliyor; boşken sayı gönderilmiyor.
        o["stock"] = v.alanlar.value("stock")->text().trimmed();
        o["items"] = baglar;
        varyantlar.append(o);
    }
    istek["variants"] = varyantlar;

    QJsonArray gorseller;
    for (const Gorsel &g : m_gorseller) {
        QJsonObject o;
        o["source"] = g.yerel ? "file" : "url";
        if (g.yerel) {
            // YÜKLEME ÖNCE OLDU: yerel yol değil, yükleme ucunun
            // döndürdüğü KİMLİK gidiyor. Önce yerel yolu
            // gönderiyorduk; sunucu onu hiç okumuyordu ve diskten
            // eklenen her görsel sessizce kayboluyordu.
            if (g.kimlik.isEmpty()) {
                *hata = QString::fromUtf8(
                    "Görsel sunucuya yüklenemedi: %1").arg(g.kaynak);
                return {};
            }
            o["image_id"] = g.kimlik;
        } else {
            o["original_url"] = g.kaynak;
        }
        gorseller.append(o);
    }
    istek["images"] = gorseller;

    return istek;
}

QJsonObject ProductEditForm::kanalIstegiKur() const
{
    QJsonObject istek;
    istek["seller_id"] = m_sellerId;

    // GÖNDERİM İSTENİYOR (change 20 · 6.1): bu istek "Sisteme ve
    // Pazaryerine Ekle" düğmesinden geliyor ve kurulumla birlikte
    // gönderim işi açılmasını istiyor.
    //
    // AYRI BAYRAK, çünkü aynı uç kurulumu düzeltmek için de
    // çağrılabiliyor. Bayrak olmasaydı her düzeltme ürünü yeniden
    // pazaryerine gönderirdi.
    istek["dispatch"] = true;

    QJsonArray hedefler;
    QJsonArray ozellikler;
    for (const KanalKutusu &k : m_kanalKutulari) {
        if (!k.secim || !k.secim->isChecked()) continue;

        for (auto it = k.saticiSecimleri.begin();
             it != k.saticiSecimleri.end(); ++it) {
            if (!it.value()->isChecked()) continue;
            QComboBox *sablon = k.saticiSablonlari.value(it.key(), nullptr);
            if (!sablon) continue;
            QJsonObject h;
            h["channel"] = k.kanal;
            h["target_partner_id"] = it.key();
            h["template_id"] = sablon->currentData().toString();
            h["channel_category_external_id"] = k.kategoriKimlik;
            hedefler.append(h);
        }

        for (auto it = k.ozellikler.begin(); it != k.ozellikler.end(); ++it) {
            const QStringList parcalar = it.key().split('#');
            if (parcalar.size() != 2) continue;
            QComboBox *kutu = it.value();
            const QString deger = kutu->currentData().toString();
            const QString metin = kutu->currentText();
            if (deger.isEmpty() && metin.startsWith(QString::fromUtf8("—"))) {
                continue;
            }
            QJsonObject o;
            o["channel"] = k.kanal;
            o["attribute_external_id"] = parcalar[0];
            o["variant_position"] = parcalar[1].toInt();
            if (!deger.isEmpty()) o["value_external_id"] = deger;
            else o["value_text"] = metin;
            ozellikler.append(o);
        }
    }
    istek["targets"] = hedefler;
    istek["attributes"] = ozellikler;

    // YALNIZ ELLE YAZILAN DEĞERLER GÖNDERİLİYOR: türetilmiş alanları
    // sunucu kanal kuralından hesaplıyor. İki hesap olsaydı biri
    // ötekinden sapardı.
    QJsonArray degerler;
    for (int i = 0; i < m_varyantlar.size(); ++i) {
        for (const KanalSatiri &s : m_varyantlar[i].kanalSatirlari) {
            if (s.elleYazilan.isEmpty()) continue;
            QJsonObject o;
            o["variant_position"] = i + 1;
            o["channel"] = s.kanal;
            for (const QString &alan : s.elleYazilan) {
                QLineEdit *g = s.alanlar.value(alan, nullptr);
                if (g) o[alan] = g->text();
            }
            degerler.append(o);
        }
    }
    istek["values"] = degerler;

    return istek;
}

void ProductEditForm::kaydet() { kaydetmeyiBaslat(false); }

void ProductEditForm::kanallaraKaydet() { kaydetmeyiBaslat(true); }

// kaydetmeyiBaslat, iki düğmenin ortak yolu: önce doğrula, sonra
// görselleri yükle, sonra gönder.
//
// DOĞRULAMA TIKLAMADA: düğmeler pasif değil, çünkü pasif düğme
// kullanıcıya hiçbir şey söylemiyor. Eksik varsa kırmızı şeritte
// sayılıyor.
void ProductEditForm::kaydetmeyiBaslat(bool kanallarDa)
{
    // İLK DENEMEDEN SONRA LİSTE AÇIK KALIYOR: kullanıcı alanları
    // doldurdukça kısalan listeyi takip edebiliyor.
    m_eksikGoster = true;

    const QStringList eksik = eksikler(kanallarDa);
    if (!eksik.isEmpty()) {
        hataGoster(QString::fromUtf8("%1 Eksik: %2")
            .arg(kanallarDa
                     ? QString::fromUtf8("Pazaryerlerine gönderilemedi.")
                     : QString::fromUtf8("Kaydedilemedi."))
            .arg(eksik.join(QString::fromUtf8(" · "))));
        return;
    }
    hatayiTemizle();

    gorselleriYukle([this, kanallarDa](bool ok) {
        if (!ok) return;
        QString hata;
        const QJsonObject istek = istekKur(&hata);
        if (istek.isEmpty()) {
            hataGoster(hata);
            return;
        }
        sunucuyaGonder(istek, kanallarDa);
    });
}

// gorselleriYukle, diskten eklenen görselleri sunucuya yükler ve
// kimliklerini alır; bitince devamı çağırıyor.
//
// AYRI ADIM, KAYDIN İÇİNDE DEĞİL: ürün kaydı tek istek ve görselin
// gövdesi o isteğe sığmıyor. Yükleme ucu dosyayı alıp kimlik
// döndürüyor; ürün kaydına yalnız kimlik giriyor (ADR-0036 §16).
//
// ZATEN YÜKLENMİŞ GÖRSEL TEKRAR GİTMİYOR: kullanıcı kaydı iki kez
// denediğinde aynı dosya iki kez yüklenirdi.
void ProductEditForm::gorselleriYukle(std::function<void(bool)> bitti)
{
    QList<int> bekleyenler;
    for (int i = 0; i < m_gorseller.size(); ++i) {
        if (m_gorseller[i].yerel && m_gorseller[i].kimlik.isEmpty()) {
            bekleyenler.append(i);
        }
    }
    if (bekleyenler.isEmpty()) {
        bitti(true);
        return;
    }

    m_hata->hide();
    auto kalan = QSharedPointer<int>::create(int(bekleyenler.size()));
    auto hatali = QSharedPointer<bool>::create(false);

    for (int i : bekleyenler) {
        QFile dosya(m_gorseller[i].kaynak);
        if (!dosya.open(QIODevice::ReadOnly)) {
            hataGoster(QString::fromUtf8("Görsel okunamadı: %1")
                                .arg(m_gorseller[i].kaynak));
            bitti(false);
            return;
        }
        QJsonObject govde;
        govde["seller_id"] = m_sellerId;
        govde["file_name"] = QFileInfo(m_gorseller[i].kaynak).fileName();
        govde["content"] = QString::fromLatin1(
            dosya.readAll().toBase64());
        dosya.close();

        m_api->uploadCatalogProductImage(govde,
            [this, kendim = QPointer<ProductEditForm>(this), i, kalan,
             hatali, bitti]
            (bool ok, QJsonObject veri, QString sunucuHatasi) {
            if (!kendim) return;
            if (!ok) {
                *hatali = true;
                hataGoster(sunucuHatasi.isEmpty()
                    ? QString::fromUtf8("Görsel yüklenemedi.")
                    : sunucuHatasi);
            } else if (i < m_gorseller.size()) {
                m_gorseller[i].kimlik = veri["image_id"].toString();
            }
            if (--(*kalan) > 0) return;
            bitti(!*hatali);
        });
    }
}

void ProductEditForm::sunucuyaGonder(QJsonObject istek, bool kanallarDa)
{
    // YENİ MARKA ÖNCE AÇILIYOR: kutuya elle yazılan ad listede yoksa
    // marka kaydı yapılıp kimliği isteğe konuyor.
    const QString markaAdi = m_marka->currentText().trimmed();
    if (!markaAdi.isEmpty() && m_marka->findText(markaAdi) < 0) {
        m_api->createCatalogBrand(m_sellerId, markaAdi,
            [this, istek, kanallarDa, kendim = QPointer<ProductEditForm>(this)]
            (bool ok, QJsonObject marka, QString sunucuHatasi) mutable {
            if (!kendim) return;
            if (!ok) {
                hataGoster(sunucuHatasi.isEmpty()
                                    ? QString::fromUtf8("Marka açılamadı.")
                                    : sunucuHatasi);
                return;
            }
            m_marka->addItem(marka["name"].toString(), marka["id"].toString());
            QJsonObject tam = istek;
            tam["brand_id"] = marka["id"].toString();
            sunucuyaGonder(tam, kanallarDa);
        });
        return;
    }

    auto bitti = [this, kanallarDa, kendim = QPointer<ProductEditForm>(this)]
                 (bool ok, QJsonObject urun, QString sunucuHatasi) {
        if (!kendim) return;
        if (!ok) {
            hataGoster(sunucuHatasi.isEmpty()
                                ? QString::fromUtf8("Ürün kaydedilemedi.")
                                : sunucuHatasi);
            return;
        }
        QString kimlik = urun["id"].toString();
        if (kimlik.isEmpty()) kimlik = m_urunId;
        if (kanallarDa) {
            kanalKurulumunuGonder(kimlik);
            return;
        }
        // YEŞİL ONAY GÖRÜNSÜN, SONRA SAYFA DEĞİŞSİN.
        //
        // Önce ikisi aynı anda oluyordu: sayfa hemen ürün listesine
        // atlıyor ve kullanıcı kaydın olup olmadığını göremiyordu.
        dugmeBasariGoster(m_kaydetBtn, this);
        QTimer::singleShot(kOnaySuresi, this,
                           [this] { emit kaydedildi(); });
    };

    if (m_urunId.isEmpty()) {
        m_api->createCatalogProduct(istek, bitti);
    } else {
        m_api->updateCatalogProduct(m_urunId, istek, bitti);
    }
}

void ProductEditForm::kanalKurulumunuGonder(const QString &urunId)
{
    if (urunId.isEmpty()) {
        hataGoster(QString::fromUtf8(
            "Ürün kaydedildi ama kimliği okunamadı; kanal kurulumu "
            "yazılamadı."));
        return;
    }
    m_api->saveCatalogProductChannels(urunId, kanalIstegiKur(),
        [this, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject kurulum, QString sunucuHatasi) {
        if (!kendim) return;
        if (!ok) {
            hataGoster(sunucuHatasi.isEmpty()
                                ? QString::fromUtf8(
                                      "Kanal kurulumu yazılamadı.")
                                : sunucuHatasi);
            return;
        }
        // DEĞİŞEN DEĞERLER EKRANA YAZILIYOR: sessiz kırpma yok.
        kanalDegerleriniCiz(kurulum);

        // GÖNDERİM İŞİ AÇILMAYAN HEDEFLER KAYIT ANINDA SÖYLENİYOR
        // (change 20 · 6.2, 8.4). Sessizce atlansaydı kullanıcı ürünün
        // neden pazaryerinde görünmediğini günler sonra arardı.
        if (gonderimEngelleriniGoster(kurulum)) {
            // SAYFA DEĞİŞMİYOR: kullanıcı sebebi okumadan ekrandan
            // çıkarsa eksikliği hiç görmez.
            return;
        }

        dugmeBasariGoster(m_kanallaraBtn, this);
        QTimer::singleShot(kOnaySuresi, this,
                           [this] { emit kaydedildi(); });
    });
}

// gonderimEngelleriniGoster, gönderim işi açılmayan hedefleri yazar.
//
// HEDEF BAŞINA SATIR (change 20 · 8.4): hangi pazaryerinde neyin eksik
// olduğu tek tek yazılıyor. Tek cümlede toplansaydı kullanıcı hangi
// kutuya döneceğini bilemezdi.
//
// TRUE DÖNERSE engel var ve sayfa değişmiyor.
bool ProductEditForm::gonderimEngelleriniGoster(const QJsonObject &kurulum)
{
    const QJsonArray engel = kurulum["dispatch_blocked"].toArray();
    if (engel.isEmpty()) return false;

    QStringList satirlar;
    for (const auto &e : engel) {
        const QJsonObject o = e.toObject();
        QString kanalAdi = o["channel"].toString();
        // KANAL ADI EKRANDAKİ ADIYLA: kutu başlığında ne yazıyorsa o.
        for (const Kanal &k : m_kanallar) {
            if (k.kod == kanalAdi && !k.ad.isEmpty()) {
                kanalAdi = k.ad;
                break;
            }
        }
        satirlar << QString::fromUtf8("%1 — %2")
                        .arg(kanalAdi, o["reason"].toString());
    }

    hataGoster(QString::fromUtf8(
        "Ürün kaydedildi, ama şu hedeflere gönderim işi AÇILMADI:\n%1")
            .arg(satirlar.join(QString::fromUtf8("\n"))));
    return true;
}

// ── Barkod kataloğu ────────────────────────────────────────────────

void ProductEditForm::barkoduKatalogdaAra(int sira)
{
    Varyant *v = varyant(sira);
    if (!v) return;
    const QString barkod = v->alanlar.value("barcode")->text().trimmed();
    if (barkod.isEmpty()) {
        v->barkodKatalog->setText(QString::fromUtf8(
            "Önce barkodu yaz; katalog araması barkodla yapılıyor."));
        v->barkodKatalog->show();
        return;
    }
    m_api->checkCatalogBarcodeCatalogs(m_sellerId, {barkod}, {},
        [this, sira, kendim = QPointer<ProductEditForm>(this)]
        (bool ok, QJsonObject sonuc) {
        if (!kendim || !ok) return;
        barkodKatalogSonucunuCiz(sira, sonuc);
    });
}

void ProductEditForm::barkodKatalogSonucunuCiz(int sira,
                                               const QJsonObject &sonuc)
{
    Varyant *v = varyant(sira);
    if (!v) return;

    QStringList satirlar;
    for (const auto &mv : sonuc["matches"].toArray()) {
        const QJsonObject m = mv.toObject();
        if (!m["found"].toBool()) continue;
        QString kanalAdi = m["channel"].toString();
        for (const Kanal &k : m_kanallar) {
            if (k.kod == kanalAdi) kanalAdi = k.ad;
        }
        // SON EK UYARISI: ortak katalogda eşleşme barkodla kuruluyor.
        satirlar << QString::fromUtf8(
            "Bu barkod %1 kataloğunda var. Son ek eklerseniz var olan "
            "ürün sayfasıyla eşleşmez ve buybox'a giremezsiniz.")
            .arg(kanalAdi);
        if (!m["note"].toString().isEmpty()) satirlar << m["note"].toString();
    }

    if (satirlar.isEmpty()) {
        // KATALOGDA YOKSA UYARI ÇIKMIYOR: eşleşecek sayfa zaten yok,
        // son ek zararsız.
        satirlar << QString::fromUtf8(
            "Bu barkod hiçbir kanalın kataloğunda bulunamadı; son ek "
            "eklemek eşleşmeyi bozmaz.");
    }

    const QString metin = satirlar.join(QString::fromUtf8("\n"));
    v->barkodKatalog->setText(metin);
    v->barkodKatalog->show();
    v->barkodBilgi->setToolTip(metin);
}
