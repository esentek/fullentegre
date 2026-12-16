// ROL:     DRIVING ADAPTER
//          Ana Ürünler ekranı.
// KALIP:   -

#include "productlistpage.h"

#include "productlistingspanel.h"

#include "chevron.h"
#include "gorselkutusu.h"

#include "apiclient.h"
#include "dialogs.h"

#include <QComboBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QSizePolicy>
#include <QLineEdit>
#include <QListView>
#include <QAbstractButton>
#include <QMenu>
#include <QNetworkAccessManager>
#include <QBrush>
#include <QFont>
#include <QFontMetrics>
#include <QGuiApplication>
#include <QPainter>
#include <QPainterPath>
#include <QResizeEvent>
#include <QScreen>
#include <QShowEvent>
#include <QStyle>
#include <QTransform>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QPixmap>
#include <QPointer>
#include <QPushButton>
#include <QTableWidget>
#include <QTimer>
#include <QUrlQuery>
#include <QVBoxLayout>

namespace {

// Kolon sırası: görsel ve ad solda bitişik, sayılar ortada, düğmeler
// sağda.
//
// OKUN AYRI KOLONU YOK: ad hücresinin içinde, başlığın hemen solunda
// duruyor. Ayrı bir kolonda dururken adla arasında yarım ekran boşluk
// kalıyordu ve kullanıcı nereye tıklayacağını bulamıyordu.
enum Kolon {
    KolonGorsel   = 0,
    KolonUrun     = 1,
    KolonKategori = 2,
    KolonStok     = 3,
    KolonFiyat    = 4,
    KolonIlan     = 5,
    KolonIslem    = 6,
    KolonSayisi   = 7,
};

// GorselKenar, vitrin görselinin kare kenarı.
//
// SATIR BOYUNDAN BELİRGİN KÜÇÜK TUTULUYOR. Kare satırın tamamını
// doldurduğunda hücrenin kendi kenar payı taşıyor ve kap pencereyi
// ALTTAN KIRPIYOR: üst köşeler yuvarlak, alt köşeler kare çıkıyor.
// Aradaki pay o kırpmayı imkânsız kılıyor.
constexpr int GorselKenar = 44;

// SatirYuksekligi, ürün satırının boyu. İki satırlık ürün adı, altında
// stok kodu ve yanında kutular sığsın diye geniş.
constexpr int SatirYuksekligi = 72;

// Stok ve fiyat kutusunun ölçüsü. Açılan bölümdeki kutular da aynı.
//
// DAR VE DİK: üç haneli bir sayı için 88 px gereksiz genişti ve kutu
// yassı görünüyordu. Yükseklik düğmelerle aynı hizada duracak kadar.
constexpr int KutuGenislik  = 88;
constexpr int KutuYukseklik = 34;

// Satır düğmelerinin aralığı ve İŞLEMLER kolonunun taban ölçüsü.
//
// DÜĞME GENİŞLİĞİ SABİT DEĞİL, YAZIDAN GELİYOR. Sabit verildiğinde
// "Toplu Güncelle" yazısı düğmeye sığmıyor ve komşusunun altına
// taşıyordu: yazının kapladığı yer yazı tipine ve ekranın ölçekleme
// oranına göre değişiyor, önceden bilinemiyor.
//
// Kolon genişliği de ilk satır çizildikten sonra ölçülen gerçek
// genişlikten alınıyor (bkz. m_islemGenisligi).
constexpr int BtnAralik        = 8;
constexpr int IslemKolonuTaban = 300;

// yaziyaGore, satır düğmesinin yazı tipini kurar.
//
// GENİŞLİK VERİLMİYOR, düğme kendi boyunda duruyor.
//
// Sabit genişlik denendi ve satırı bozdu: ölçtüğümüz genişlik
// düzenin düğmeye ayırdığından on piksel fazla çıkıyor ve "Toplu
// Güncelle" komşusunun üstüne biniyordu. Düğme kendi istediği
// genişlikte durduğunda düzen onları asla üst üste koymuyor; kolonun
// genişliği de o düzenin en az boyundan okunuyor.
//
// Yazı tipi elle veriliyor çünkü düğme henüz sayfanın altına
// takılmadığı için biçim sayfası ona ulaşmıyor. Buradaki ölçü biçim
// sayfasındaki font-size ile aynı olmak zorunda.
void yaziyaGore(QPushButton *b)
{
    // YAZI TİPİ ELLE VERİLİYOR, biçim sayfasından beklenmiyor.
    //
    // Düğme henüz sayfanın altına takılmadığı için biçim sayfası ona
    // ulaşmıyor ve ölçüm varsayılan yazı tipiyle yapılıyordu: yazı
    // olduğundan büyük sayılıp kolon yüz elli piksel fazla çıkıyordu.
    // Buradaki ölçü, biçim sayfasındaki font-size ile aynı olmak
    // zorunda.
    QFont y = b->font();
    y.setPixelSize(12);
    y.setWeight(QFont::DemiBold);
    b->setFont(y);
}

// Daralabilen iki kolonun geniş ve dar hâlleri.
constexpr int KategoriGenis = 132;
constexpr int KategoriDar   = 92;
constexpr int AdDar         = 150;

// YesilDolgu, ilanı olan ürünün satır rengi.
//
// RENK BİR BİLGİ TAŞIYOR: satıra bakan kullanıcı "bu ürün bir yerde
// yayında mı" sorusunu açmadan cevaplıyor. Soluk tutuldu; koyu yeşil
// satırdaki yazıyı okunmaz yapardı.
const QColor YesilDolgu(240, 253, 244);

// satirKutusu, ürün satırındaki stok/fiyat yazı kutusu.
QLineEdit *satirKutusu(const QString &deger, const QString &ipucu)
{
    auto *k = new QLineEdit(deger);
    // BÜTÜN KUTULAR AYNI ÖLÇÜDE: ürün satırında da, açılan bölümdeki
    // varyant ve ilan satırlarında da. Ölçüler tek yerde duruyor ki
    // biri değişince öteki geride kalmasın.
    //
    // GENİŞLİK SABİT DEĞİL, ÜST SINIR. Sabit verildiğinde kutu
    // hücreye sığmadığı her durumda SAĞDAN KESİLİYOR: sağ kenarı ve
    // yuvarlak köşeleri yok oluyor, kutu yarım bir dikdörtgen gibi
    // duruyor. Hücre penceresi tablonun verdiği kadar oluyor ve o
    // her zaman kolon genişliği kadar değil.
    //
    // Üst sınırla kutu dar hücrede daralıyor, kesilmiyor.
    k->setObjectName("sayiKutusu");
    k->setFixedHeight(KutuYukseklik);
    k->setMinimumWidth(52);
    k->setMaximumWidth(KutuGenislik);
    k->setAlignment(Qt::AlignRight | Qt::AlignVCenter);
    k->setPlaceholderText(ipucu);
    return k;
}

// hucreKabi, satır içindeki pencereleri taşıyan saydam kap.
//
// SATIRIN RENGİ TEK YERDEN GELİYOR: hücrenin kendi zemininden.
// Kaplar saydam olduğu için renk kesintisiz bir şerit hâlinde
// görselden düğmelere kadar uzanıyor. Her kabı ayrı ayrı boyamak
// aralarında beyaz boşluklar bırakıyor ve satır parça parça
// görünüyordu.
//
// KAPLARIN ALTINDAKİ HÜCREDE YAZI OLMAMALI: saydam kabın arasından
// o yazı da görünüyor ve pencerenin yazısıyla üst üste biniyor.
// Pencere konan her hücrenin görünen metni bilerek boş bırakılıyor.
QWidget *hucreKabi(int solSag, int altUst)
{
    auto *kap = new QWidget;
    kap->setObjectName("hucreKap");
    kap->setAttribute(Qt::WA_TranslucentBackground, true);
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(solSag, altUst, solSag, altUst);
    // ÖĞELER ARASI BOŞLUK SIFIR.
    //
    // Hücreyi ortalamak için iki yana esneyen boşluk konuyor; aradaki
    // 6 px'lik aralık her iki tarafta da sayılınca kabın en küçük
    // genişliği kutudan 12 px fazla oluyordu ve kolon dar gelince
    // Qt kutuyu SAĞDAN KIRPIYORDU. İLAN rozetinin sağ kenarı bu
    // yüzden yoktu.
    lay->setSpacing(0);
    return kap;
}

// veriHucresi, yalnız veri taşıyan görünmez hücre.
//
// Pencere konan sütunlarda kullanılıyor: satırı kimliğinden bulmak
// ve satırın rengini taşımak için bir hücre gerekiyor ama o hücre
// hiçbir şey yazmamalı.
QTableWidgetItem *veriHucresi(const QString &kimlik = QString())
{
    auto *h = new QTableWidgetItem;
    h->setFlags(Qt::NoItemFlags);
    if (!kimlik.isEmpty()) h->setData(Qt::UserRole, kimlik);
    return h;
}

} // namespace

ProductListPage::ProductListPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ProductListPage::araYuzuKur()
{
    setStyleSheet(QStringLiteral(R"(
        /* SAYFA ARKA PLANI YALNIZ SAYFANIN: eskiden QWidget'e
           veriliyordu ve tablo hücrelerindeki kaplar da boyanıyordu.
           Satırın ortasında gri yamalar o yüzden çıkıyordu. */
        ProductListPage { background:#F5F7FA; }
        /* KAPLAR SAYDAM: satırın rengi hücreden geliyor ve kesintisiz
           bir şerit oluşturuyor. */
        #hucreKap { background:transparent; }
        #pageTitle    { color:#1A2332; font-size:22px; font-weight:800; }
        #pageSubtitle { color:#64748B; font-size:13px; }

        #filtreKarti {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #filtreSerit {
            background:#F1F5F9; border-bottom:1px solid #E6EAEF;
            border-top-left-radius:14px; border-top-right-radius:14px;
        }
        #filtreEtiket { color:#64748B; font-size:11px; font-weight:800;
                        letter-spacing:0.5px; }
        QComboBox#filtreKutu, QLineEdit#filtreKutu {
            background:#F8FAFC; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:8px 12px; font-size:13px;
        }
        QComboBox#filtreKutu::drop-down { border:none; width:26px; }
        QLineEdit#filtreKutu:focus { border:1px solid #2F6FED; }

        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; font-size:13px; color:#1A2332;
            gridline-color:transparent; outline:none;
        }
        /* QTableWidget::item KURALI BİLEREK YOK: biçim sayfasında
           ::item'a dokunulduğu anda Qt hücreyi oradan boyuyor ve
           satıra verdiğimiz renk (ilanı olan üründe yeşil) hiç
           görünmüyor. Hücre içi boşluk kapların kenar boşluğundan
           geliyor. */
        QHeaderView::section {
            background:#F8FAFC; color:#8494A8; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:12px 10px; font-size:10px; font-weight:800;
            letter-spacing:0.7px;
        }
        QPushButton#primaryBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 18px;
            font-size:13px; font-weight:700;
        }
        QPushButton#primaryBtn:hover { background:#0284C7; }

        /* SATIR DÜĞMELERİ AYRI BİÇİMDE: sayfanın üstündeki büyük
           düğmenin iç boşluğu satırda yazıyı kenardan taşırıyordu.
           Yükseklik de sabit, yoksa iki düğme farklı boyda duruyor. */
        QPushButton#topluBtn {
            background:#2F7CF6; color:#FFFFFF; border:none;
            border-radius:9px; padding:0 12px;
            font-size:12px; font-weight:700;
        }
        QPushButton#topluBtn:hover { background:#2563EB; }
        QPushButton#detayBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:0 12px; font-size:12px; font-weight:600;
        }
        QPushButton#detayBtn:hover {
            background:#F8FAFC; border-color:#2F7CF6; color:#2F7CF6;
        }
        QPushButton#detayBtn:disabled, QPushButton#topluBtn:disabled,
        QPushButton#silBtn:disabled {
            background:#F1F5F9; color:#A8B4C2; border-color:#E6EAEF;
        }
        /* SİLME KIRMIZI AMA DOLU DEĞİL: dolu kırmızı satırda göze
           ilk çarpan şey oluyor ve kullanıcı yanlışlıkla ona
           gidiyor. */
        QPushButton#silBtn {
            background:#FFFFFF; color:#C0392B;
            border:1px solid #F3C8C3; border-radius:9px;
            padding:0 13px; font-size:12px; font-weight:600;
        }
        QPushButton#silBtn:hover { background:#FEF2F2; border-color:#E5897E; }
        QPushButton#islemBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:8px;
            padding:5px 12px; font-size:12px; font-weight:600;
        }
        QPushButton#islemBtn:hover { background:#F3F6FA; }
        #vitrin { background:transparent; border:none; }
        #urunAdi  { color:#0F172A; font-size:13px; font-weight:700; }
        #urunKodu { color:#94A3B8; font-size:11px; }
        /* VARYANT ROZETİ: satıra bakan kullanıcı stok kutusunun niye
           pasif olduğunu burada görüyor. */
        #varyantRozet {
            background:#EEF2FF; color:#4338CA; border-radius:9px;
            padding:1px 8px; font-size:10px; font-weight:700;
        }
        #tekilRozet {
            background:#F1F5F9; color:#64748B; border-radius:9px;
            padding:1px 8px; font-size:10px; font-weight:700;
        }
        /* ROZET NÖTR: satırın kendisi zaten yeşil. İkisi birden
           yeşil olunca aynı şey iki kez söyleniyor ve göz hangisinin
           ne demek olduğunu ayıramıyor. */
        /* İLAN ROZETİ KUTULARLA AYNI BOYDA ve aynı köşe yarıçapında:
           üçü yan yana duruyor, biri farklı olunca sıra zikzak
           görünüyor. */
        #ilanRozet {
            background:#F6F8FB; color:#9AA8B8;
            border:1px solid #E4EAF1; border-radius:10px;
            font-size:13px; font-weight:700;
        }
        #ilanRozetDolu {
            background:#F0FDF4; color:#15803D;
            border:1px solid #C3E9D1; border-radius:10px;
            font-size:13px; font-weight:800;
        }
        QLineEdit#sayiKutusu {
            background:#FFFFFF; border:1px solid #D3DBE5;
            border-radius:10px; padding:0 10px; font-size:13px;
            font-weight:600; color:#0F172A;
        }
        QLineEdit#sayiKutusu:hover { border-color:#AFC0D4; }
        QLineEdit#sayiKutusu:focus {
            border-color:#2F7CF6; background:#FBFDFF;
        }
        QLineEdit#sayiKutusu:disabled {
            background:#F4F7FA; color:#9AA8B8; border-color:#E4EAF1;
        }
        /* İLAN KARTI: satırın altında açılan bölüm. Hafif gri zemin
           ve yuvarlak köşe, onu listenin bir parçası değil o ürünün
           altında açılmış bir çekmece gibi gösteriyor. */
        #card {
            background:#FBFCFE; border:1px solid #E9EEF4;
            border-radius:14px;
        }
        #listeBos { color:#94A3B8; font-size:13px; padding:26px; }
        #sayac    { color:#64748B; font-size:12px; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(28, 22, 28, 20);
    // Başlık bloğu ile kart arasındaki boşluk; başlık ve alt yazı
    // kendi aralarında DAHA DAR duruyor (aşağıda addSpacing).
    lay->setSpacing(14);

    {
        auto *baslik = new QLabel(QString::fromUtf8("Ana Ürünler"));
        baslik->setObjectName("pageTitle");
        // SABİT YÜKSEKLİK: etiketin dikey politikası varsayılan
        // olarak büyüyebiliyor ve liste gizlendiğinde artan yeri
        // paylaşıp başlığı ekranın ortasına itiyordu.
        baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        lay->addWidget(baslik);
        // Alt yazı başlığın HEMEN ALTINDA: aralarındaki 14
        // piksellik genel boşluk ikisini ayrı başlık gibi
        // gösteriyordu.
        lay->addSpacing(-8);

        auto *alt = new QLabel(QString::fromUtf8(
            "Bizim sistemimizdeki ürünler. Stok ürünün kendi alanı değil — "
            "bağlı kalemin defterinden okunuyor."));
        alt->setObjectName("pageSubtitle");
        alt->setWordWrap(true);
        alt->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        lay->addWidget(alt);
    }

    // ── Süzgeç kartı: satıcı şeritte, içinde kategori ve arama ──
    {
        auto *kart = new QWidget;
        kart->setObjectName("filtreKarti");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        kart->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(0, 0, 0, 0);
        kLay->setSpacing(0);

        auto *serit = new QWidget;
        serit->setObjectName("filtreSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *sLay = new QHBoxLayout(serit);
        sLay->setContentsMargins(16, 10, 16, 10);
        sLay->setSpacing(10);

        auto *et = new QLabel(QString::fromUtf8("SATICI"));
        et->setObjectName("filtreEtiket");
        sLay->addWidget(et);

        m_satici = new QComboBox;
        m_satici->setObjectName("filtreKutu");
        m_satici->setMinimumWidth(240);
        m_satici->setView(new QListView);
        m_satici->setCursor(Qt::PointingHandCursor);
        sLay->addWidget(m_satici);
        sLay->addStretch();
        connect(m_satici, &QComboBox::currentIndexChanged, this, [this](int i) {
            if (i < 0 || i >= m_saticilar.size()) return;
            const QString yeni = m_saticilar[i].toObject()["id"].toString();
            if (yeni == m_sellerId) return;
            m_sellerId = yeni;
            kategorileriYukle();
            urunleriYukle();
        });
        kLay->addWidget(serit);

        auto *govde = new QWidget;
        auto *gLay = new QHBoxLayout(govde);
        gLay->setContentsMargins(16, 14, 16, 14);
        gLay->setSpacing(14);

        auto alanKur = [](const QString &etiket, QWidget *kutu) {
            auto *kol = new QVBoxLayout;
            kol->setSpacing(5);
            auto *e = new QLabel(etiket);
            e->setObjectName("filtreEtiket");
            kol->addWidget(e);
            kol->addWidget(kutu);
            return kol;
        };

        m_kategori = new QComboBox;
        m_kategori->setObjectName("filtreKutu");
        m_kategori->setMinimumWidth(200);
        m_kategori->setView(new QListView);
        m_kategori->setCursor(Qt::PointingHandCursor);
        m_kategori->addItem(QString::fromUtf8("Hepsi"), QString());
        gLay->addLayout(alanKur(QString::fromUtf8("ÜRÜN KATEGORİSİ"), m_kategori));
        connect(m_kategori, &QComboBox::currentIndexChanged, this,
                [this](int) { urunleriYukle(); });

        m_arama = new QLineEdit;
        m_arama->setObjectName("filtreKutu");
        m_arama->setPlaceholderText(
            QString::fromUtf8("Satış başlığı ya da barkod ile ara"));
        m_arama->setClearButtonEnabled(true);
        gLay->addLayout(alanKur(QString::fromUtf8("ARA"), m_arama), 1);

        // Her harfte istek atılmıyor: yazma durduktan 350 ms sonra tek istek.
        m_aramaGecikme = new QTimer(this);
        m_aramaGecikme->setSingleShot(true);
        m_aramaGecikme->setInterval(350);
        connect(m_arama, &QLineEdit::textChanged, this,
                [this] { m_aramaGecikme->start(); });
        connect(m_aramaGecikme, &QTimer::timeout,
                this, &ProductListPage::urunleriYukle);

        auto *yeniBtn = new QPushButton(QString::fromUtf8("+ Yeni Ürün"));
        yeniBtn->setObjectName("primaryBtn");
        yeniBtn->setCursor(Qt::PointingHandCursor);
        connect(yeniBtn, &QPushButton::clicked, this, [this] {
            if (m_sellerId.isEmpty()) return;
            emit yeniUrunIstendi(m_sellerId);
        });
        {
            auto *kol = new QVBoxLayout;
            kol->setSpacing(5);
            auto *bos = new QLabel(" ");
            bos->setObjectName("filtreEtiket");
            kol->addWidget(bos);
            kol->addWidget(yeniBtn);
            gLay->addLayout(kol);
        }

        kLay->addWidget(govde);
        lay->addWidget(kart);
    }

    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("GÖRSEL"),
        QString::fromUtf8("ÜRÜN"),
        QString::fromUtf8("KATEGORİ"),
        QString::fromUtf8("STOK"),
        QString::fromUtf8("FİYAT"),
        QString::fromUtf8("İLAN"),
        QString::fromUtf8("İŞLEMLER"),
    });
    // SATIR SEÇİMİ YOK: satırda yazı kutusu ve düğme var; satır seçimi
    // kutuya tıklamayı yutuyor ve seçili satırın rengi kutuyu okunmaz
    // yapıyor.
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::NoSelection);
    // NOKTALI ODAK ÇERÇEVESİ KAPALI: açılan ilan bölümünün çevresinde
    // kesik çizgili bir dikdörtgen kalıyordu. Seçim zaten kapalı,
    // odağın görünmesinin bir anlamı yok.
    m_tablo->setFocusPolicy(Qt::NoFocus);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->setShowGrid(false);
    // DÖNÜŞÜMLÜ SATIR RENGİ KAPALI: satırın rengi bir bilgi taşıyor
    // (ilanı olan ürün yeşil). Dönüşümlü renk onu eziyor ve satırlar
    // tek/çift diye boyanıyordu.
    m_tablo->setAlternatingRowColors(false);
    m_tablo->verticalHeader()->setDefaultSectionSize(SatirYuksekligi);
    {
        auto *h = m_tablo->horizontalHeader();
        // SON KOLON ESNEMİYOR.
        //
        // Esnetildiğinde Qt onu görünen alana göre bir kez hesaplayıp
        // orada bırakıyor; sonradan ÜRÜN kolonunu daralttığımızda son
        // kolon eski geniş hâlinde kalıyor ve toplam görünen alanı
        // aşıyordu. Bütün genişlikleri kolonlariYerlestir() veriyor.
        h->setStretchLastSection(false);
        // ARTAN YERİ YALNIZ AD ALIYOR: kullanıcı satırı adından
        // tanıyor. Ama genişliği QHeaderView::Stretch'e BIRAKILMIYOR,
        // kolonlariYerlestir() hesaplıyor.
        //
        // NEDEN: Stretch, artan yeri sayfanın o anki görünen
        // genişliğinden türetiyor ve sayfa bir yığın pencerenin
        // içindeyken o genişlik ilk kurulduğu andaki değerde
        // kalabiliyor. Ürün kolonu olması gerekenden iki yüz piksel
        // geniş çıkıyor, toplam pencereyi aşıyor ve İŞLEMLER sütunu
        // ekranın dışında kalıyordu.
        h->setSectionResizeMode(KolonUrun, QHeaderView::Fixed);
        // KOLONLARIN TOPLAMI PENCEREYE SIĞMAK ZORUNDA.
        //
        // Sığmadığında tablo yana kayıyor ve sağdaki her şey —
        // İŞLEMLER düğmeleri, açılan bölümün satıcı şeridinin sağ
        // kenarı — pencere kenarında kesiliyor. Kesilen köşe
        // "yuvarlatılmamış" gibi görünüyordu; aslında ekranın dışında
        // kalıyordu.
        //
        // KATEGORİ DE SABİT: içeriğe göre ölçülen kolon uzun bir
        // kategori adında kendini genişletip toplamı taşırıyordu.
        h->setSectionResizeMode(KolonKategori, QHeaderView::Fixed);
        m_tablo->setColumnWidth(KolonKategori, KategoriGenis);
        // GÖRSEL KOLONU DAR: içindeki kare sağa yaslı duruyor ve
        // yanındaki ad hücresine bitişiyor.
        h->setSectionResizeMode(KolonGorsel, QHeaderView::Fixed);
        // GÖRSELİN ÇEVRESİNDE NEFES PAYI: kareyi hücrenin kenarına
        // dayadığımızda yuvarlak köşeleri kesiliyordu.
        m_tablo->setColumnWidth(KolonGorsel, GorselKenar + 32);
        h->setSectionResizeMode(KolonStok, QHeaderView::Fixed);
        m_tablo->setColumnWidth(KolonStok, KutuGenislik + 28);
        h->setSectionResizeMode(KolonFiyat, QHeaderView::Fixed);
        m_tablo->setColumnWidth(KolonFiyat, KutuGenislik + 28);
        h->setSectionResizeMode(KolonIlan, QHeaderView::Fixed);
        m_tablo->setColumnWidth(KolonIlan, 88);
        h->setSectionResizeMode(KolonIslem, QHeaderView::Fixed);
        // ÜÇ DÜĞME YAN YANA: Toplu Güncelle · Detaya Git · Sil.
        // Genişlik ölçülerek değil sabit veriliyor; düğmeler kendi
        // boyunu koruyor ve yazı kesilmiyor.
        m_tablo->setColumnWidth(KolonIslem, m_islemGenisligi);

        // ÜRÜN KOLONU DARALABİLSİN: taban genişlik düşük tutulmazsa
        // esneyen kolon kendi tabanının altına inemiyor ve toplam yine
        // taşıyor.
        h->setMinimumSectionSize(40);

        // YANA KAYMA KAPALI: kolonlar zaten sığıyor. Açık kalırsa tek
        // bir uzun hücre bütün tabloyu kaydırıp sağı görünmez yapıyor.
        m_tablo->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
        // ÜRÜN BAŞLIĞI SOLDA, başlık da solda: veri solda durup başlık
        // ortada kalınca kolon okunmuyor.
        for (int k : {KolonGorsel, KolonUrun}) {
            if (auto *hi = m_tablo->horizontalHeaderItem(k)) {
                hi->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
            }
        }
    }
    lay->addWidget(m_tablo, 1);

    m_bos = new QLabel(QString::fromUtf8(
        "Henüz ürün yok. \"+ Yeni Ürün\" ile başlayabilirsin."));
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    // BOŞ DURUM YAZISI ARTAN YERİ ALIYOR (stretch 1). Tablo
    // gizlenince artan yer üstteki etiketlere dağılıyor ve başlıkla
    // alt yazı arasında yarım ekran boşluk açılıyordu.
    lay->addWidget(m_bos, 1);

    // ── İLAN BÖLÜMÜ (change 20 · 8.1) ──
    //
    // TABLONUN ALTINDA, AYRI BİR KART: bir üründe iki satıcı × dört
    // pazaryeri × üç varyant = yirmi dört ilan olabiliyor. Bunu ürün
    // satırına kolon olarak sığdırmanın yolu yok.
    //
    // ÜRÜNE TIKLANINCA AÇILIYOR: her satır için ilan çekmek, yüz
    // satırlık listede yüz ağ çağrısı demek olurdu.
    m_ilanKart = new QWidget;
    m_ilanKart->setObjectName("card");
    {
        auto *kLay = new QVBoxLayout(m_ilanKart);
        kLay->setContentsMargins(12, 12, 12, 14);
        kLay->setSpacing(10);

        // KART BAŞLIĞI YAZILMIYOR. "PAZARYERİ İLANLARI — <ürün>"
        // satırı, bir satır yukarıda zaten adı yazan ürünün adını
        // tekrar ediyordu. Bölümün başlığı satıcı adı.
        m_ilanBaslik = new QLabel;
        m_ilanBaslik->setObjectName("kartBaslik");
        m_ilanBaslik->hide();

        m_ilanlar = new ProductListingsPanel;
        // KATLANINCA SATIR BOYU YENİDEN ÖLÇÜLÜYOR: panel tablonun tek
        // bir satırının içinde duruyor ve o satır kendiliğinden
        // küçülmüyor. Bir satıcıyı kapattığında altında kocaman bir
        // boşluk kalıyordu.
        connect(m_ilanlar, &ProductListingsPanel::yerlesimDegisti,
                this, &ProductListPage::detayYuksekliginiTazele);
        kLay->addWidget(m_ilanlar);
    }
    m_ilanKart->hide();
    // SAYFA DÜZENİNE EKLENMİYOR: açılan ürün satırının altındaki
    // kaplayan hücreye konuyor. Sayfanın altında ayrı bir kart olarak
    // durursa kullanıcı hangi ürünün ilanlarına baktığını kaybediyor.

    m_sayac = new QLabel;
    m_sayac->setObjectName("sayac");
    // SABİT: sayaç da büyüyebilen bir etiket ve artan yerden pay
    // alıyordu.
    m_sayac->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_sayac);
}

void ProductListPage::yenile()
{
    saticilariYukle();
}

void ProductListPage::saticilariYukle()
{
    m_api->listCatalogSellers([this, kendim = QPointer<ProductListPage>(this)]
                              (bool ok, QJsonArray sellers) {
        if (!kendim) return;
        if (!ok) return;
        m_saticilar = sellers;
        m_satici->blockSignals(true);
        m_satici->clear();
        for (const auto &v : sellers) {
            m_satici->addItem(v.toObject()["name"].toString());
        }
        m_satici->blockSignals(false);
        if (!sellers.isEmpty()) {
            m_sellerId = sellers[0].toObject()["id"].toString();
            m_satici->setCurrentIndex(0);
            kategorileriYukle();
            urunleriYukle();
        }
    });
}

void ProductListPage::kategorileriYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->listCatalogProductCategories(m_sellerId,
        [this, kendim = QPointer<ProductListPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim || !ok) return;
        const QString secili = m_kategori->currentData().toString();
        m_kategori->blockSignals(true);
        m_kategori->clear();
        m_kategori->addItem(QString::fromUtf8("Hepsi"), QString());

        // AĞAÇ DÜZ LİSTEYE iniyor: süzgeç kutusu tek seviye ve girintiyle
        // hiyerarşiyi gösteriyor.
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
        m_kategori->blockSignals(false);
    });
}

// kolonlariYerlestir, ÜRÜN kolonunu artan yere oturtur.
//
// SABİT KOLONLARIN TOPLAMI ÇIKARILIP KALAN AD'A VERİLİYOR. Böylece
// kolonların toplamı her zaman görünen alana eşit: ne sağda boşluk
// kalıyor ne de bir sütun dışarıda kalıyor.
void ProductListPage::kolonlariYerlestir()
{
    if (!m_tablo) return;

    const int gorunen = m_tablo->viewport()->width();
    if (gorunen <= 0) return;

    // DARALMA SIRASI: önce ürün adı, yetmezse kategori.
    //
    // İŞLEMLER DARALMIYOR: içindeki üç düğmenin genişliği sabit ve
    // daraltmak yazılarını kesmek demek. STOK, FİYAT ve İLAN da
    // daralmıyor: içlerindeki kutular sabit ölçülü.
    m_tablo->setColumnWidth(KolonGorsel, GorselKenar + 32);
    m_tablo->setColumnWidth(KolonStok, KutuGenislik + 28);
    m_tablo->setColumnWidth(KolonFiyat, KutuGenislik + 28);
    m_tablo->setColumnWidth(KolonIlan, 88);
    m_tablo->setColumnWidth(KolonIslem, m_islemGenisligi);

    const int degismeyen = (GorselKenar + 32) + 2 * (KutuGenislik + 28)
                           + 88 + m_islemGenisligi;

    int kategori = KategoriGenis;
    int ad = gorunen - degismeyen - kategori;

    if (ad < AdDar) {
        // ÜRÜN ADI TABANA DAYANDI: eksik kalanı kategoriden alıyoruz.
        const int eksik = AdDar - ad;
        kategori = qMax(KategoriDar, kategori - eksik);
        ad = gorunen - degismeyen - kategori;
    }
    // PENCERE HER İKİSİNİN TABANINA DA YETMİYORSA ad tabanda kalıyor
    // ve taşmayı kabul ediyoruz: adsız bir liste işe yaramaz.
    ad = qMax(AdDar, ad);

    if (m_tablo->columnWidth(KolonKategori) != kategori) {
        m_tablo->setColumnWidth(KolonKategori, kategori);
    }
    if (m_tablo->columnWidth(KolonUrun) != ad) {
        m_tablo->setColumnWidth(KolonUrun, ad);
    }

}

void ProductListPage::resizeEvent(QResizeEvent *olay)
{
    QWidget::resizeEvent(olay);
    kolonlariYerlestir();
    // AÇIK İLAN BÖLÜMÜ DE YENİDEN ÖLÇÜLÜYOR: kart kolonların
    // genişliğine göre duruyor.
    detayYuksekliginiTazele();
}

void ProductListPage::showEvent(QShowEvent *olay)
{
    QWidget::showEvent(olay);
    // GÖRÜNÜR OLUNCA BİR KEZ DAHA: sayfa bir yığın pencerenin içinde
    // duruyor ve gerçek genişliğini ancak gösterildiğinde alıyor.
    //
    // DÜZEN OTURDUKTAN SONRA DA ÖLÇÜLÜYOR: gösterildiği an okunan
    // genişlik hâlâ eski olabiliyor ve kolonlar yanlış yere
    // oturuyordu.
    kolonlariYerlestir();
    QPointer<ProductListPage> kendim(this);
    QTimer::singleShot(0, this, [kendim] {
        if (kendim) kendim->kolonlariYerlestir();
    });
    QTimer::singleShot(120, this, [kendim] {
        if (kendim) kendim->kolonlariYerlestir();
    });
}

void ProductListPage::urunleriYukle()
{
    if (m_sellerId.isEmpty()) return;

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    const QString arama = m_arama->text().trimmed();
    if (!arama.isEmpty()) q.addQueryItem("search", arama);
    const QString kategori = m_kategori->currentData().toString();
    if (!kategori.isEmpty()) q.addQueryItem("category_id", kategori);
    q.addQueryItem("limit", "100");

    m_api->listCatalogProducts("?" + q.toString(QUrl::FullyEncoded),
        [this, kendim = QPointer<ProductListPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            m_tablo->setRowCount(0);
            m_bos->setText(QString::fromUtf8("Ürünler alınamadı."));
            m_bos->show();
            return;
        }
        urunleriCiz(data["products"].toArray());
    });
}

void ProductListPage::urunleriCiz(const QJsonArray &urunler)
{
    // AÇIK SATIR ÖNCE KAPATILIYOR: ilan kartı tablonun bir hücresinde
    // duruyor ve setRowCount(0) hücre pencerelerini siliyor. Kart
    // önceden alınmazsa Qt onu da siler.
    detayiKapat();
    m_oklar.clear();
    m_ilanRozetleri.clear();
    m_tablo->setRowCount(0);

    for (const auto &v : urunler) {
        const auto u = v.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        const QString urunID = u["id"].toString();
        const QString urunBaslik = u["title"].toString();

        // VARYANT SAYISI SUNUCUDAN: ekran bu sayıya bakıp stok ve fiyat
        // kutusunu ürün satırına mı varyant başlığına mı koyacağına
        // karar veriyor (tasarım notu §3.2).
        const int varyantSayisi = u["variant_count"].toInt();
        const bool cokVaryant = varyantSayisi > 1;

        // ── Vitrin görseli ──
        {
            // GÖRSELİ KENDİ ÇİZEN PENCERE: QLabel pixmap'i kendi
            // dikdörtgenine sığdırmıyor, taşanı kesiyordu — resmin üst
            // köşeleri yuvarlak, alt köşeleri kare çıkıyordu.
            auto *gorsel = new GorselKutusu(GorselKenar);
            const QString adres = u["image_url"].toString();
            if (!adres.isEmpty()) gorseliYukle(adres, gorsel);

            // GÖRSEL SÜTUNUN ORTASINDA: iki yanda eşit boşluk.
            //
            // DİKEY KENAR PAYI YOK, HİZA ORTADAN: pay verildiğinde
            // kabın en küçük boyu satırı aşıyor ve pencere alttan
            // kırpılıyor.
            auto *kap = hucreKabi(8, 0);
            auto *kLay = qobject_cast<QHBoxLayout *>(kap->layout());
            kLay->addStretch(1);
            kLay->addWidget(gorsel, 0, Qt::AlignVCenter);
            kLay->addStretch(1);
            m_tablo->setCellWidget(row, KolonGorsel, kap);
        }

        // ── Ürün adı ve açma oku ──
        //
        // TEK HÜCREDE: ok, başlık ve stok kodu birlikte duruyor.
        // Başlığın solundaki ok satırı açıyor ve kullanıcı nereye
        // tıklayacağını adın yanında görüyor.
        {
            auto *ok = new ChevronDugmesi(24);
            ok->setToolTip(QString::fromUtf8(
                "Satıcı ve pazaryeri ilanlarını aç"));
            connect(ok, &QAbstractButton::clicked, this,
                    [this, urunID] { satiriAcKapat(urunID); });
            m_oklar.insert(urunID, ok);

            auto *ad = new QLabel(urunBaslik);
            ad->setObjectName("urunAdi");
            ad->setWordWrap(true);
            ad->setToolTip(urunBaslik);

            // ALT SATIR: stok kodu ve varyant rozeti. Aynı adı taşıyan
            // iki ürün ancak koddan ayırt ediliyor.
            QString altMetin = u["barcode"].toString();
            if (altMetin.trimmed().isEmpty()) {
                altMetin = u["group_code"].toString();
            }
            auto *alt = new QLabel(altMetin);
            alt->setObjectName("urunKodu");

            // SAYI YAZILMIYOR: "2 varyant" yanıltıcı. Varyantların
            // hepsi her satıcıya gitmiyor; bir satıcıda iki, ötekinde
            // bir varyant yayında olabiliyor. Satır yalnız ürünün
            // varyantlı olup olmadığını söylüyor, kaç tanesinin nerede
            // yayında olduğunu açılan bölüm söylüyor.
            auto *rozet = new QLabel(
                cokVaryant ? QString::fromUtf8("Varyantlı ürün")
                           : QString::fromUtf8("Tek varyant"));
            rozet->setObjectName(cokVaryant ? "varyantRozet" : "tekilRozet");

            auto *yazilar = new QVBoxLayout;
            yazilar->setContentsMargins(0, 0, 0, 0);
            yazilar->setSpacing(3);
            yazilar->addWidget(ad);
            {
                auto *altSatir = new QHBoxLayout;
                altSatir->setContentsMargins(0, 0, 0, 0);
                altSatir->setSpacing(7);
                if (!altMetin.trimmed().isEmpty()) altSatir->addWidget(alt);
                else alt->hide();
                altSatir->addWidget(rozet);
                altSatir->addStretch(1);
                yazilar->addLayout(altSatir);
            }

            auto *kap = hucreKabi(8, 8);
            auto *kLay = qobject_cast<QHBoxLayout *>(kap->layout());
            kLay->setSpacing(8);
            kLay->addWidget(ok, 0, Qt::AlignVCenter);
            kLay->addLayout(yazilar, 1);
            m_tablo->setCellWidget(row, KolonUrun, kap);
        }

        // ÜRÜN HÜCRESİ YALNIZ KİMLİĞİ TAŞIYOR, yazı yazmıyor: adı
        // çizen pencere ve hücrenin yazısı saydam kabın arasından
        // onun üstüne biniyordu.
        m_tablo->setItem(row, KolonUrun, veriHucresi(urunID));
        m_tablo->setItem(row, KolonGorsel, veriHucresi());

        auto ortala = [this, row](int kolon, const QString &metin) {
            auto *h = new QTableWidgetItem(
                metin.isEmpty() ? QString::fromUtf8("—") : metin);
            h->setTextAlignment(Qt::AlignCenter);
            h->setFlags(Qt::ItemIsEnabled);
            m_tablo->setItem(row, kolon, h);
            return h;
        };
        ortala(KolonKategori, u["category_name"].toString());

        const QString stokDeger  = u["stock"].toString();
        const QString fiyatDeger = u["sale_price"].toString();

        // STOĞUN NEREDEN GELDİĞİ İPUCUNDA. Kullanıcı "ürünün stoğu niye
        // bu" sorusunu satırda cevaplıyor; birden çok kaleme bağlıysa
        // hangi kalemin kısıtladığı da yazıyor.
        QString stokIpucu = QString::fromUtf8(
            "Ürünün kendi alanı değil: bağlı kalemin defterinden okunuyor.");
        const QString kisitlayan = u["limiting_item_name"].toString();
        if (!kisitlayan.isEmpty()) {
            stokIpucu += QString::fromUtf8(
                "\n\nEN KISITLI KALEM: %1 — ürünün stoğunu o belirliyor.")
                    .arg(kisitlayan);
        }

        const QString varyantIpucu = QString::fromUtf8(
            "%1 varyantlı ürün. Stok ve fiyat varyantın; satırı açıp "
            "varyant başlığından güncelleniyor.").arg(varyantSayisi);

        // STOK VE FİYAT HÜCRELERİ DE YAZISIZ: değeri kutular
        // gösteriyor. Hücre yalnız ipucunu ve satırın rengini taşıyor.
        auto *stok = veriHucresi();
        stok->setData(Qt::DisplayRole, stokDeger);
        stok->setFlags(Qt::ItemIsEnabled);
        stok->setForeground(QColor(Qt::transparent));
        stok->setToolTip(cokVaryant ? stokIpucu + "\n\n" + varyantIpucu
                                    : stokIpucu);
        m_tablo->setItem(row, KolonStok, stok);

        auto *fiyat = veriHucresi();
        fiyat->setData(Qt::DisplayRole, fiyatDeger);
        fiyat->setFlags(Qt::ItemIsEnabled);
        fiyat->setForeground(QColor(Qt::transparent));
        if (cokVaryant) fiyat->setToolTip(varyantIpucu);
        m_tablo->setItem(row, KolonFiyat, fiyat);

        // ── Stok ve fiyat kutuları ──
        //
        // İKİSİ DE HER SATIRDA ÇİZİLİYOR, çok varyantlıda PASİF.
        // Kutuyu hiç koymamak satırın ortasında boşluk bırakıyor ve
        // liste bozuk görünüyordu; pasif kutu hem hizayı koruyor hem
        // "burada yazılmaz" diyor.
        QLineEdit *stokKutu = satirKutusu(stokDeger, QString::fromUtf8("stok"));
        stokKutu->setEnabled(!cokVaryant);
        stokKutu->setToolTip(cokVaryant ? stokIpucu + "\n\n" + varyantIpucu
                                        : stokIpucu);
        auto *sKap = hucreKabi(4, 0);
        auto *sLay = qobject_cast<QHBoxLayout *>(sKap->layout());
        sLay->addStretch(1);
        sLay->addWidget(stokKutu, 0, Qt::AlignVCenter);
        sLay->addStretch(1);
        m_tablo->setCellWidget(row, KolonStok, sKap);

        QLineEdit *fiyatKutu = satirKutusu(fiyatDeger,
                                           QString::fromUtf8("fiyat"));
        fiyatKutu->setEnabled(!cokVaryant);
        if (cokVaryant) fiyatKutu->setToolTip(varyantIpucu);
        auto *fKap = hucreKabi(4, 0);
        auto *fLay = qobject_cast<QHBoxLayout *>(fKap->layout());
        fLay->addStretch(1);
        fLay->addWidget(fiyatKutu, 0, Qt::AlignVCenter);
        fLay->addStretch(1);
        m_tablo->setCellWidget(row, KolonFiyat, fKap);

        // ── İlan sayısı ──
        //
        // AYRI SORGU: ilanlar Listeleme context'inde duruyor, katalog
        // onları okuyamıyor (ADR-0055). Satır çizildikten sonra
        // dolduruluyor.
        {
            auto *rozet = new QLabel(QString::fromUtf8("—"));
            rozet->setObjectName("ilanRozet");
            rozet->setAlignment(Qt::AlignCenter);
            // STOK VE FİYAT KUTUSUYLA AYNI BOY, DAHA DAR: tek bir sayı
            // yazıyor ama sütun hizası kutularla aynı kalmalı.
            // Genişlik üst sınır: dar hücrede kesilmek yerine
            // daralıyor.
            rozet->setFixedHeight(KutuYukseklik);
            rozet->setMinimumWidth(40);
            rozet->setMaximumWidth(56);
            rozet->setToolTip(QString::fromUtf8(
                "Bu ürünün kaç pazaryeri ilanı olduğu. Satırı açınca "
                "hepsi listeleniyor."));
            auto *kap = hucreKabi(4, 0);
            auto *kLay = qobject_cast<QHBoxLayout *>(kap->layout());
            kLay->addStretch(1);
            kLay->addWidget(rozet);
            kLay->addStretch(1);
            m_tablo->setCellWidget(row, KolonIlan, kap);
            m_ilanRozetleri.insert(urunID, rozet);
        }
        m_tablo->setItem(row, KolonIlan, veriHucresi(urunID));
        m_tablo->setItem(row, KolonIslem, veriHucresi());

        // ── İşlemler ──
        //
        // ÜÇ DÜĞME HER SATIRDA AYNI: Toplu Güncelle · Detaya Git · Sil.
        // Düğmenin kimi satırda olup kimi satırda olmaması listeyi
        // bozuk gösteriyordu; yapılamayan iş pasif duruyor ve sebebi
        // ipucunda yazıyor.
        auto *kap = hucreKabi(12, 0);
        auto *kLay = qobject_cast<QHBoxLayout *>(kap->layout());
        kLay->setSpacing(BtnAralik);

        auto *topluBtn = new QPushButton(QString::fromUtf8("Toplu Güncelle"));
        topluBtn->setObjectName("topluBtn");
        topluBtn->setCursor(Qt::PointingHandCursor);
        topluBtn->setFixedHeight(KutuYukseklik);
        yaziyaGore(topluBtn);
        topluBtn->setEnabled(!cokVaryant);
        topluBtn->setToolTip(cokVaryant
            ? varyantIpucu
            : QString::fromUtf8(
                  "Yandaki stok ve fiyatı YALNIZ TİKLİ ilanlara yazar. "
                  "Tiksiz ilana dokunmaz."));
        connect(topluBtn, &QPushButton::clicked, this,
                [this, urunID, stokKutu, fiyatKutu] {
            // SATIR KAPALIYSA ÖNCE AÇILIYOR: kullanıcı neyin gideceğini
            // görmeden toplu yazma yapmamalı.
            if (m_acikUrun != urunID) {
                satiriAcKapat(urunID);
                return;
            }
            m_ilanlar->topluGuncelle(stokKutu->text().trimmed(),
                                     fiyatKutu->text().trimmed());
        });
        kLay->addWidget(topluBtn);

        auto *detayBtn = new QPushButton(QString::fromUtf8("Detaya Git"));
        detayBtn->setObjectName("detayBtn");
        detayBtn->setCursor(Qt::PointingHandCursor);
        detayBtn->setFixedHeight(KutuYukseklik);
        yaziyaGore(detayBtn);
        detayBtn->setToolTip(QString::fromUtf8(
            "Ürünün kendi sayfası: ortak bilgiler, varyantlar ve her "
            "varyantın pazaryeri ilanları."));
        connect(detayBtn, &QPushButton::clicked, this, [this, urunID] {
            emit urunDetayiIstendi(m_sellerId, urunID);
        });
        kLay->addWidget(detayBtn);

        auto *silBtn = new QPushButton(QString::fromUtf8("Sil"));
        silBtn->setObjectName("silBtn");
        silBtn->setCursor(Qt::PointingHandCursor);
        silBtn->setFixedHeight(KutuYukseklik);
        yaziyaGore(silBtn);
        connect(silBtn, &QPushButton::clicked, this,
                [this, urunID, urunBaslik] {
            urunuSil(urunID, urunBaslik);
        });
        kLay->addWidget(silBtn);
        kLay->addStretch(1);
        m_tablo->setCellWidget(row, KolonIslem, kap);

        // KOLON GENİŞLİĞİ İLK SATIRDAN ÖLÇÜLÜYOR: üç düğmenin yazıyla
        // birlikte gerçekte kapladığı yer ne kadarsa kolon o kadar.
        // Bütün satırlarda aynı düğmeler olduğu için bir kez ölçmek
        // yetiyor.
        if (row == 0) {
            // KOLON GENİŞLİĞİ DÜZENİN KENDİ EN AZ BOYUNDAN.
            //
            // Düğmelerin genişliğini biz dayatmadığımız için düzen ne
            // kadar yer istiyorsa kolon o kadar: yazı hiçbir zaman
            // kesilmiyor ve düğmeler hiçbir zaman üst üste binmiyor.
            kap->layout()->activate();
            m_islemGenisligi = qMax(IslemKolonuTaban,
                                    kap->layout()->minimumSize().width() + 8);
        }
    }

    const bool bosMu = urunler.isEmpty();
    m_bos->setVisible(bosMu);
    m_tablo->setVisible(!bosMu);
    m_sayac->setText(QString::fromUtf8("%1 ürün").arg(urunler.size()));

    kolonlariYerlestir();
    ilanSayilariniYukle();
}

// ilanSayilariniYukle, ekrandaki ürünlerin ilan sayılarını ister.
//
// AYRI SORGU, TEK ÇAĞRI: ilanlar Listeleme context'inde duruyor ve
// katalog onları okuyamıyor (ADR-0055). Satır başına çağrı açmak yüz
// ürünlük sayfada yüz çağrı ederdi; bütün kimlikler bir istekte
// gidiyor.
void ProductListPage::ilanSayilariniYukle()
{
    if (m_sellerId.isEmpty()) return;

    QStringList kimlikler;
    for (int r = 0; r < m_tablo->rowCount(); ++r) {
        QTableWidgetItem *h = m_tablo->item(r, KolonUrun);
        if (!h) continue;
        const QString id = h->data(Qt::UserRole).toString();
        if (!id.isEmpty()) kimlikler << id;
    }
    if (kimlikler.isEmpty()) return;

    m_api->listListingCounts(m_sellerId, kimlikler,
        [this, kendim = QPointer<ProductListPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim || !ok) return;
        ilanSayilariniUygula(data);
    });
}

// ilanSayilariniUygula, gelen sayıları İLAN kolonuna ve satır rengine
// yazar.
//
// AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip hem
// sayıyı hem rengi denetleyebiliyor.
void ProductListPage::ilanSayilariniUygula(const QJsonObject &yanit)
{
    QHash<QString, int> sayilar;
    for (const auto &v : yanit["counts"].toArray()) {
        const QJsonObject o = v.toObject();
        sayilar.insert(o["product_id"].toString(), o["total"].toInt());
    }

    for (int r = 0; r < m_tablo->rowCount(); ++r) {
        QTableWidgetItem *h = m_tablo->item(r, KolonUrun);
        if (!h) continue;
        const QString id = h->data(Qt::UserRole).toString();
        if (id.isEmpty() || !sayilar.contains(id)) continue;

        const int adet = sayilar.value(id);
        if (QLabel *rozet = m_ilanRozetleri.value(id)) {
            rozet->setText(adet > 0 ? QString::number(adet)
                                    : QString::fromUtf8("—"));
            rozet->setObjectName(adet > 0 ? "ilanRozetDolu" : "ilanRozet");
            // BİÇİM YENİDEN UYGULANIYOR: objectName değişince Qt
            // kendiliğinden yeniden çizmiyor.
            rozet->style()->unpolish(rozet);
            rozet->style()->polish(rozet);
        }
        satiriBoya(r, adet > 0);
    }
}

// satiriBoya, ilanı olan ürünün satırını soluk yeşile çeker.
//
// RENK BİR BİLGİ: kullanıcı satırı açmadan "bu ürün bir yerde yayında
// mı" sorusunu cevaplıyor. İlanı olmayan satır beyaz kalıyor — yokluğu
// ayrı bir renkle işaretlemek listeyi alarm tablosuna çevirirdi.
void ProductListPage::satiriBoya(int row, bool ilanliMi)
{
    // RENK BÜTÜN SATIRA, GÖRSELDEN DÜĞMELERE KADAR. Kaplar saydam
    // olduğu için hücrelerin zemini kesintisiz görünüyor; tek tek
    // boyanan pencereler aralarında beyaz boşluk bırakıyordu.
    const QBrush dolgu(ilanliMi ? YesilDolgu : QColor(Qt::white));
    for (int k = 0; k < m_tablo->columnCount(); ++k) {
        QTableWidgetItem *h = m_tablo->item(row, k);
        if (!h) {
            h = veriHucresi();
            m_tablo->setItem(row, k, h);
        }
        h->setBackground(dolgu);
    }
}

// gorseliYukle, vitrin görselini indirip etikete koyar.
//
// LİSTE ÇİZİMİNİ BEKLETMİYOR: görsel gelince etiket güncelleniyor.
// Satır o arada silinmiş olabilir, o yüzden QPointer ile bakılıyor.
void ProductListPage::gorseliYukle(const QString &adres,
                                   GorselKutusu *hedef)
{
    if (!m_gorselAgi) m_gorselAgi = new QNetworkAccessManager(this);

    QNetworkReply *cevap = m_gorselAgi->get(QNetworkRequest(QUrl(adres)));
    connect(cevap, &QNetworkReply::finished, this,
            [cevap, hedef = QPointer<GorselKutusu>(hedef)] {
        cevap->deleteLater();
        if (!hedef) return;
        if (cevap->error() != QNetworkReply::NoError) return;
        QPixmap p;
        if (!p.loadFromData(cevap->readAll())) return;
        // YUVARLATMA PENCERENİN İŞİ: burada yalnız ham görsel
        // veriliyor, köşeleri o çiziyor.
        hedef->gorseliKoy(p);
    });
}

// satiriAcKapat, ürün satırının altındaki ilan bölümünü açar/kapatır.
//
// TEK SATIR AÇIK: ikinci ürünün oku tıklanınca birincisi kapanıyor. Her
// açık satır bir ağ çağrısı ve yirmi dörde kadar satır demek; hepsini
// açık tutmak listeyi okunamaz yapardı.
void ProductListPage::satiriAcKapat(const QString &productId)
{
    if (m_acikUrun == productId) {
        detayiKapat();
        return;
    }
    detayiKapat();

    // SATIR SIRASI KİMLİKTEN BULUNUYOR: araya satır girip çıktığı için
    // saklanan sıra güvenilmez.
    int hedef = -1;
    for (int r = 0; r < m_tablo->rowCount(); ++r) {
        QTableWidgetItem *h = m_tablo->item(r, KolonUrun);
        if (h && h->data(Qt::UserRole).toString() == productId) {
            hedef = r;
            break;
        }
    }
    if (hedef < 0) return;

    const QString baslik = m_tablo->item(hedef, KolonUrun)->text();

    m_tablo->insertRow(hedef + 1);
    // KAPLAYAN HÜCRE: ilan bölümü bütün kolonları kaplıyor, yoksa dar
    // bir kolona sıkışırdı.
    m_tablo->setSpan(hedef + 1, 0, 1, KolonSayisi);

    // HÜCREYE İNCE BİR KAP KONUYOR, kartın kendisi değil.
    //
    // setCellWidget pencerenin SAHİPLİĞİNİ alıyor ve satır silinince
    // onu siliyor. Kart tek olduğu için silinirse bir daha
    // açılamazdı. Kap harcanabilir; kart kapatılırken düzeninden
    // alınıp sayfaya geri veriliyor.
    auto *kap = new QWidget;
    auto *kLay = new QVBoxLayout(kap);
    kLay->setContentsMargins(0, 0, 0, 0);
    kLay->addWidget(m_ilanKart);
    m_tablo->setCellWidget(hedef + 1, 0, kap);
    m_ilanKart->show();

    m_detaySatiri = hedef + 1;
    m_acikUrun = productId;
    // static_cast: m_oklar'a yalnız ChevronDugmesi konuyor. qobject_cast
    // Q_OBJECT isterdi; onu bir .cpp sınıfına koymak için ayrıca moc
    // dosyası eklemek gerekiyor ve bu kadarı için gereksiz.
    if (auto *ok = static_cast<ChevronDugmesi *>(m_oklar.value(productId))) {
        ok->acikMi(true);
    }

    ilanlariYukle(productId, baslik);
}

// detayiKapat, açık ilan bölümünü tablodan alır ve satırı siler.
//
// takeCellWidget KULLANILIYOR: removeRow hücredeki pencereyi siler ve
// kart tek olduğu için bir daha açılamaz hâle gelirdi.
void ProductListPage::detayiKapat()
{
    if (m_detaySatiri < 0) {
        m_acikUrun.clear();
        return;
    }

    // KART ÖNCE ALINIYOR: setParent onu kabın düzeninden çıkarıyor ve
    // sahipliği sayfaya geri veriyor. Sonra satır silinince yalnız kap
    // ölüyor.
    m_ilanKart->setParent(this);
    m_ilanKart->setMinimumWidth(0);
    m_ilanKart->setMaximumWidth(QWIDGETSIZE_MAX);
    m_ilanKart->hide();

    if (m_detaySatiri < m_tablo->rowCount()) {
        m_tablo->removeRow(m_detaySatiri);
    }

    if (auto *ok = static_cast<ChevronDugmesi *>(m_oklar.value(m_acikUrun))) {
        ok->acikMi(false);
    }
    m_detaySatiri = -1;
    m_acikUrun.clear();
}

// detayYuksekliginiTazele, kaplayan satırı kartın boyuna uyduruyor.
//
// İLANLAR GELİNCE KART BÜYÜYOR: satır yüksekliği sabit kalırsa alt
// satırlar kesiliyor.
void ProductListPage::detayYuksekliginiTazele()
{
    if (m_detaySatiri < 0 || m_detaySatiri >= m_tablo->rowCount()) return;

    // GENİŞLİK KAPLAYAN HÜCRENİN GERÇEK GENİŞLİĞİ.
    //
    // Önce görünen alanın genişliği veriliyordu; o, hücrenin
    // genişliğiyle aynı değil. Kart hücreden taşınca satıcı şeridi
    // İŞLEMLER kolonunun ötesine uzanıyor ve satırın dışına
    // sarkıyordu.
    //
    // Genişliği ayrıca yüksekliği de belirliyor: ürün adı ve ilan
    // başlığı satır kaydırıyor. Genişlik oturmadan ölçülen boy küçük
    // çıkıyor ve alttaki satıcı kesiliyordu.
    //
    // ÖLÇÜ GÖRÜNEN ALANDAN ALINIYOR, kolonların toplamından değil:
    // dikey kaydırma çubuğu çıkıp kaybolunca ikisi birbirini tutmuyor
    // ve kart çubuğun altına kayıp sağ kenarı kesiliyor. Görünen alan
    // çubuğu zaten dışarıda bırakıyor.
    //
    // ALTI PİKSEL PAY: satıcı şeridinin sağdaki yuvarlak köşesi
    // kenara dayanmasın, görünsün.
    const int gen = m_tablo->viewport()->width() - 6;
    if (gen > 0) m_ilanKart->setFixedWidth(gen);

    detayiOlc();

    // DÜZEN OTURDUKTAN SONRA İKİ KEZ DAHA ÖLÇÜLÜYOR. Kutular,
    // rozetler ve kaydırılan yazılar ilk ölçümde henüz kendi boyunu
    // bildirmiyor; tek ölçümle kalındığında ikinci satıcının satırları
    // kartın dışında kalıp görünmüyordu.
    QPointer<ProductListPage> kendim(this);
    QTimer::singleShot(0, this, [kendim] { if (kendim) kendim->detayiOlc(); });
    QTimer::singleShot(60, this, [kendim] { if (kendim) kendim->detayiOlc(); });
}

// detayiOlc, açık ilan bölümünün satır yüksekliğini kartın gerçek
// boyuna çeker.
void ProductListPage::detayiOlc()
{
    if (m_detaySatiri < 0 || m_detaySatiri >= m_tablo->rowCount()) return;

    QLayout *l = m_ilanKart->layout();
    if (!l) return;
    l->activate();

    // ÜÇ ÖLÇÜNÜN EN BÜYÜĞÜ ALINIYOR: hangisinin doğru çıkacağı
    // pencerelerin o anki durumuna bağlı ve eksik ölçmenin bedeli
    // kesilen satır.
    const int boy = qMax(qMax(l->totalSizeHint().height(),
                              l->totalMinimumSize().height()),
                         m_ilanKart->sizeHint().height());
    const int hedef = boy + 14;
    if (m_tablo->rowHeight(m_detaySatiri) != hedef) {
        m_tablo->setRowHeight(m_detaySatiri, hedef);
    }
}

void ProductListPage::ilanlariYukle(const QString &productId,
                                   const QString &baslik)
{
    if (m_sellerId.isEmpty()) return;

    m_api->getCatalogProductListings(productId, m_sellerId,
        [this, baslik, kendim = QPointer<ProductListPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            m_ilanlar->ciz(QJsonObject());
            m_ilanlar->bosYazisi()->setText(QString::fromUtf8(
                "İlanlar alınamadı. Bağlantıyı kontrol edip tekrar "
                "deneyin."));
            m_ilanlar->bosYazisi()->show();
            detayYuksekliginiTazele();
            return;
        }
        ilanlariCiz(baslik, data);
    });
}

void ProductListPage::ilanlariCiz(const QString &urunBaslik,
                                  const QJsonObject &yanit)
{
    // BAŞLIK YAZILMIYOR: bir satır yukarıda zaten adı yazan ürünün
    // adını tekrar ediyordu. Bölümün başlığı satıcı adı.
    Q_UNUSED(urunBaslik);
    m_ilanlar->ciz(yanit);
    detayYuksekliginiTazele();
}

void ProductListPage::urunuSil(const QString &productId, const QString &baslik)
{
    // ONAY NEYİN KALACAĞINI anlatıyor: ürün silinince kalem ve defteri
    // yerinde duruyor. Kullanıcı stoğunu kaybedeceğini sanmamalı.
    if (!onayKutusu(this, QString::fromUtf8("Ürünü sil"),
                    QString::fromUtf8("\"%1\" silinsin mi?").arg(baslik),
                    QString::fromUtf8(
                        "Silinen şey SATIŞ KAYDI. Bağlı kalem ve onun "
                        "hareket geçmişi silinmiyor; eldeki miktar "
                        "değişmiyor.\n\n"
                        "Kalem, Asıl Kalemler listesinde durmaya devam "
                        "ediyor."),
                    QString::fromUtf8("Evet, sil"))) {
        return;
    }

    m_api->deleteCatalogProduct(productId, m_sellerId,
        [this, kendim = QPointer<ProductListPage>(this)]
        (bool ok, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Ürün"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Ürün silinemedi.")
                            : hata);
            return;
        }
        urunleriYukle();
    });
}
