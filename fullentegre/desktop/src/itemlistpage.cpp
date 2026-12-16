// ROL:     DRIVING ADAPTER
//          Kalemler listesi ekranının uygulaması.
// KALIP:   -

#include "itemlistpage.h"
#include "dialogs.h"

#include <QPointer>
#include <QCheckBox>
#include <QComboBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonObject>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QMenu>
#include <QMessageBox>
#include <QPushButton>
#include <QTableWidget>
#include <QTimer>
#include <QUrlQuery>
#include <QVBoxLayout>


namespace {

// Eksi bakiyeli satırın rengi. Eksi bakiye bir HATA değil; girilmemiş bir
// giriş hareketinin işareti. O yüzden satır kırmızıya boyanıyor ama
// listeden çıkarılmıyor ve kayıt engellenmiyor.
const char *kEksiRenk = "#EF5350";

// Satır yüksekliği. Varsayılan yükseklikte yedi kolon yan yana sıkışıyor ve
// göz hangi değerin hangi kolona ait olduğunu ayıramıyor.
const int kSatirYuksekligi = 52;

// Tablo kolonları.
// Sutunlar. "Neyden olusur" KALKTI: o sutun "recetesi var mi" sorusunu
// cevapliyordu ve ana kalem / asil kalem ayrimi yerlestikten sonra
// karsiligi kalmadi. Yerine ANA KALEM geldi: "bu satir kimin icinde".
enum Kolon {
    KolonAnaKalem = 0,
    KolonAd,
    KolonStokKodu,
    KolonBarkod,
    KolonBakiye,
    KolonBirim,
    KolonTur,
    KolonIslem,
    KolonSayisi
};

// sayfaStili, bu sayfanın BÜTÜN kurallarını tek tabloda veriyor.
//
// Tek çağrı olmasının sebebi ölçüldü: her setStyleSheet çağrısı o widget'ın
// ve altındaki bütün ağacın stilini baştan hesaplatıyor. Satır başına çağrı
// yapılsaydı 100 satırlık liste 200 hesap demek olurdu ve sayfa görünür
// şekilde kasardı. Satır widget'ları yalnız objectName taşıyor.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #kalemlerSayfasi { background: transparent; }

        #araSerit  { color:#64748B; font-size:13px; font-weight:600; }
        #sayacYazi { color:#94A3B8; font-size:12px; }
        #listeBos  { color:#94A3B8; font-size:13px; padding:40px; }

        QTableWidget#kalemTablosu {
            background:#FFFFFF;
            border:1px solid #E6EAEF;
            border-radius:12px;
            gridline-color:transparent;
            font-size:13px;
            outline:none;
            selection-background-color:#E0F2FE;
            selection-color:#0F172A;
        }
        QTableWidget#kalemTablosu::item {
            padding:0px 14px;
            border:none;
            border-bottom:1px solid #F1F5F9;
            color:#0F172A;
        }
        QTableWidget#kalemTablosu::item:selected {
            background:#E0F2FE;
            color:#0F172A;
        }
        QHeaderView::section {
            background:#F8FAFC;
            border:none;
            border-bottom:1px solid #E2E8F0;
            padding:12px 14px;
            font-size:11px;
            font-weight:800;
            letter-spacing:0.5px;
            color:#64748B;
        }

        /* Satır içi işlem düğmeleri: küçük, yazısız değil, ikisi de
           okunur. Sil ayrı renkte çünkü geri alınamıyor. */
        QPushButton#satirGuncelle {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:7px;
            padding:5px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirGuncelle:hover { background:#E2E8F0; }

        QPushButton#satirSil {
            background:#FEF2F2; color:#DC2626;
            border:1px solid #FECACA; border-radius:7px;
            padding:5px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirSil:hover { background:#FEE2E2; }

        /* İşlemler düğmesi ve menüsü.

           Menünün kendisi ÜST SEVİYE bir pencere: sayfanın stil sayfası
           ona kendiliğinden ulaşmıyor, kuralı ayrı yazılıyor. Aynı tuzak
           QComboBox açılır listesinde de var. */
        QPushButton#satirIslemler {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:7px;
            padding:5px 12px; font-size:12px; font-weight:700;
            text-align:center;
        }
        QPushButton#satirIslemler:hover { background:#E2E8F0; }
        QPushButton#satirIslemler::menu-indicator { image:none; width:0px; }

        QMenu#satirIslemlerMenu {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:10px; padding:5px;
        }
        QMenu#satirIslemlerMenu::item {
            color:#1A2332; font-size:13px;
            padding:7px 18px; border-radius:7px;
        }
        QMenu#satirIslemlerMenu::item:selected { background:#E8F0FE; }
        QMenu#satirIslemlerMenu::separator {
            height:1px; background:#E6EAEF; margin:5px 8px;
        }

        /* ── Filtre şeridi ──
           Süzgeçler tek bir kart içinde duruyor: kenarlıksız kutular yan
           yana durduğunda hangisinin neye ait olduğu okunmuyordu. */
        #filtreKarti {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        /* SATICI ŞERİDİ kartın ÜST KENARINDA duruyor: süzgeçlerin
           içinde değil, çünkü satıcı bir süzgeç değil — hangi
           defterin açık olduğunu söylüyor. Kart içinde durduğunda
           "ana kalem gibi bir süzgeç" sanılıyordu. */
        #filtreSerit {
            background:#F1F5F9; border-bottom:1px solid #E6EAEF;
            border-top-left-radius:14px; border-top-right-radius:14px;
        }
        #filtreEtiket { color:#64748B; font-size:11px; font-weight:800;
                        letter-spacing:0.5px; }

        QComboBox#filtreKutu, QLineEdit#filtreKutu {
            background:#F8FAFC; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:10px;
            padding:9px 12px; font-size:13px; min-height:20px;
        }
        QComboBox#filtreKutu:hover, QLineEdit#filtreKutu:hover {
            border:1px solid #CBD5E1; background:#FFFFFF; }
        QLineEdit#filtreKutu:focus, QComboBox#filtreKutu:focus {
            border:1px solid #0EA5E9; background:#FFFFFF; }
        QComboBox#filtreKutu::drop-down { border:none; width:26px; }
        QComboBox#filtreKutu QAbstractItemView {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:10px; padding:4px; outline:none;
            selection-background-color:transparent;
        }
        QComboBox#filtreKutu QAbstractItemView::item {
            min-height:32px; padding:4px 10px; border-radius:7px;
            color:#0F172A; font-size:13px; font-weight:600;
        }
        QComboBox#filtreKutu QAbstractItemView::item:hover    { background:#F1F5F9; }
        QComboBox#filtreKutu QAbstractItemView::item:selected { background:#E0F2FE;
                                                                color:#0369A1; }

        QScrollBar:vertical { background:transparent; width:10px; margin:0px; }
        QScrollBar::handle:vertical { background:#CBD5E1; border-radius:5px;
                                      min-height:48px; }
        QScrollBar::handle:vertical:hover { background:#94A3B8; }
        QScrollBar::add-line:vertical, QScrollBar::sub-line:vertical {
            height:0px; }
        QScrollBar::add-page:vertical, QScrollBar::sub-page:vertical {
            background:transparent; }
    )");
}

} // namespace

ItemListPage::ItemListPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ItemListPage::araYuzuKur()
{
    setObjectName("kalemlerSayfasi");

    // Stil TEK sefer veriliyor: ortak tema zaten üst ağaçta duruyor, bu
    // tablo yalnız bu sayfanın kurallarını ekliyor.
    setStyleSheet(sayfaStili());

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 28);
    lay->setSpacing(0);

    // Başlık ve alt başlık KENDİ boylarında kalıyor, esnemiyor. Qt'de
    // QLabel varsayılan olarak büyüyebiliyor; esneyen başka öğe kalmadığında
    // artan boşluğu paylaşıp aralarını açıyorlar.
    auto *title = new QLabel(QString::fromUtf8("Kalemler"));
    title->setObjectName("pageTitle");
    title->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(title);

    auto *sub = new QLabel(QString::fromUtf8(
        "Dükkâna giren her şey ve eldeki miktarı. Miktar hareketlerden "
        "toplanıyor; satırda elle değiştirilmiyor."));
    sub->setObjectName("pageSubtitle");
    sub->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(sub);
    lay->addSpacing(20);

    // ── Filtre şeridi ──
    //
    // Satıcı, ana kalem, arama, tür ve eksi süzgeci TEK KART içinde.
    // Önceden iki ayrı satırda, kenarlıksız kutular hâlinde duruyorlardı
    // ve hangisinin neye ait olduğu okunmuyordu.
    {
        auto *kart = new QWidget;
        kart->setObjectName("filtreKarti");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(0, 0, 0, 0);
        kLay->setSpacing(0);

        // alanKur, etiketli bir süzgeç kolonu kuruyor.
        auto alanKur = [](const QString &etiket, QWidget *kutu) {
            auto *kol = new QVBoxLayout;
            kol->setSpacing(5);
            auto *et = new QLabel(etiket);
            et->setObjectName("filtreEtiket");
            kol->addWidget(et);
            kol->addWidget(kutu);
            return kol;
        };

        // ── Satıcı şeridi: kartın üst kenarı ──
        auto *serit = new QWidget;
        serit->setObjectName("filtreSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *serLay = new QHBoxLayout(serit);
        serLay->setContentsMargins(16, 10, 16, 10);
        serLay->setSpacing(10);
        kLay->addWidget(serit);

        // ── Süzgeçler: ana kalem · bileşen türü · ara ──
        auto *govde = new QWidget;
        auto *govLay = new QVBoxLayout(govde);
        govLay->setContentsMargins(16, 14, 16, 14);
        govLay->setSpacing(12);
        kLay->addWidget(govde);

        auto *ust = new QHBoxLayout;
        ust->setSpacing(14);

        m_satici = new QComboBox;
        m_satici->setObjectName("filtreKutu");
        m_satici->setMinimumWidth(230);
        // Windows'ta QComboBox açılır listesi QSS'i ancak kendi görünümü
        // verildiğinde uyguluyor. Görünüm ÜST OLMADAN kuruluyor; kutuya
        // bağlanırsa kapalı hâlde içeride şerit kalıyor.
        m_satici->setView(new QListView);
        m_satici->setCursor(Qt::PointingHandCursor);
        {
            auto *et = new QLabel(QString::fromUtf8("SATICI"));
            et->setObjectName("filtreEtiket");
            serLay->addWidget(et);
            serLay->addWidget(m_satici);
            serLay->addStretch();
        }
        connect(m_satici, &QComboBox::currentIndexChanged, this, [this](int i) {
            if (i < 0 || i >= m_saticilar.size()) return;
            const QString yeni = m_saticilar[i].toObject()["id"].toString();
            if (yeni == m_sellerId) return;
            m_sellerId = yeni;
            m_offset = 0;
            anaKalemleriYukle();
            kalemleriYukle();
        });

        // ANA KALEM SÜZGECİ: kullanıcı "A4 Kağıt'ın altındakiler" demek
        // istediğinde adı yazmak zorunda kalmıyor.
        m_anaKalem = new QComboBox;
        m_anaKalem->setObjectName("filtreKutu");
        m_anaKalem->setMinimumWidth(220);
        m_anaKalem->setView(new QListView);
        m_anaKalem->setCursor(Qt::PointingHandCursor);
        m_anaKalem->addItem(QString::fromUtf8("Hepsi"), QString());
        ust->addLayout(alanKur(QString::fromUtf8("ANA KALEM"), m_anaKalem));
        connect(m_anaKalem, &QComboBox::currentIndexChanged, this, [this](int) {
            m_offset = 0;
            kalemleriYukle();
        });

        m_arama = new QLineEdit;
        m_arama->setObjectName("filtreKutu");
        m_arama->setPlaceholderText(QString::fromUtf8(
            "Ad, stok kodu ya da barkod ile ara"));
        m_arama->setClearButtonEnabled(true);
        m_arama->setMinimumWidth(280);
        ust->addLayout(alanKur(QString::fromUtf8("ARA"), m_arama), 1);

        // Her harfte istek atılmıyor: yazma durduktan 350 ms sonra tek
        // istek gidiyor.
        m_aramaGecikme = new QTimer(this);
        m_aramaGecikme->setSingleShot(true);
        m_aramaGecikme->setInterval(350);
        connect(m_arama, &QLineEdit::textChanged, this,
                [this] { m_aramaGecikme->start(); });
        connect(m_aramaGecikme, &QTimer::timeout, this, [this] {
            m_offset = 0;
            kalemleriYukle();
        });

        m_tur = new QComboBox;
        m_tur->setObjectName("filtreKutu");
        m_tur->setMinimumWidth(170);
        m_tur->setView(new QListView);
        m_tur->setCursor(Qt::PointingHandCursor);
        m_tur->addItem(QString::fromUtf8("Hepsi"), QString());
        m_tur->addItem(QString::fromUtf8("Üretim bileşeni"),
                       QStringLiteral("production_component"));
        m_tur->addItem(QString::fromUtf8("Al-sat bileşeni"),
                       QStringLiteral("resale_good"));
        m_tur->addItem(QString::fromUtf8("Sarf bileşeni"),
                       QStringLiteral("fulfillment_consumable"));
        m_tur->addItem(QString::fromUtf8("İşletme bileşeni"),
                       QStringLiteral("operating_supply"));
        // BİLEŞEN TÜRÜ ARAMADAN ÖNCE. Eskiden en sağda, aramadan sonra
        // duruyordu ve kullanıcı arayıp sonra türe inince kutuyu
        // kaybediyordu. Oluşturma sırası değişmiyor; yerleşim indeksle.
        ust->insertLayout(1,
            alanKur(QString::fromUtf8("BİLEŞEN TÜRÜ"), m_tur));
        m_tur->setToolTip(QString::fromUtf8(
            "Tür, kalemin NE OLDUĞUNU değil, tüketildiğinde MALİYETİN "
            "NEREYE BİNDİĞİNİ söyler."));
        connect(m_tur, &QComboBox::currentIndexChanged, this, [this](int) {
            m_offset = 0;
            kalemleriYukle();
        });

        govLay->addLayout(ust);

        auto *altSatir = new QHBoxLayout;
        altSatir->setSpacing(14);

        m_eksideki = new QCheckBox(QString::fromUtf8("Yalnız eksideki kalemler"));
        m_eksideki->setCursor(Qt::PointingHandCursor);
        m_eksideki->setToolTip(QString::fromUtf8(
            "Eldeki miktarı sıfırın altında olan kalemler.\n\n"
            "Eksi bakiye bir hata değil: girilmemiş bir mal girişinin\n"
            "işareti. Görünür olduğu sürece işe yarıyor."));
        altSatir->addWidget(m_eksideki);
        connect(m_eksideki, &QCheckBox::toggled, this, [this](bool) {
            m_offset = 0;
            kalemleriYukle();
        });

        altSatir->addStretch();

        auto *yeniBtn = new QPushButton(QString::fromUtf8("+ Yeni Kalem"));
        yeniBtn->setObjectName("primaryBtn");
        yeniBtn->setCursor(Qt::PointingHandCursor);
        connect(yeniBtn, &QPushButton::clicked, this, &ItemListPage::yeniKalem);
        altSatir->addWidget(yeniBtn);

        // TOPLU HAREKET GİRİŞİ DÜĞMESİ KALDIRILDI.
        //
        // Sidebar'da kendi başlığı var ve oradan açılıyor. Burada da
        // durması tek kalemlik iş için yanlış kapıyı gösteriyordu:
        // kullanıcı bir top A4 girmek için satıcıyı, fiş türünü ve
        // tarihi yeniden seçmek zorunda kalıyordu. O iş artık satırın
        // İşlemler menüsünde.

        govLay->addLayout(altSatir);

        lay->addWidget(kart);
        lay->addSpacing(16);
    }

    // ── Tablo ──
    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setObjectName("kalemTablosu");
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("ANA KALEM"),
        QString::fromUtf8("ASIL KALEM ADI"),
        QString::fromUtf8("STOK KODU"),
        QString::fromUtf8("BARKOD"),
        QString::fromUtf8("ŞUANKİ MİKTAR"),
        QString::fromUtf8("BİRİM"),
        QString::fromUtf8("KALEM TÜRÜ"),
        QString::fromUtf8("İŞLEM"),
    });

    // Kolon genişlikleri: artan yeri YALNIZ ad alıyor, geri kalanı
    // içeriğine göre genişliyor. Eskiden son kolon esniyordu ve stok kodu
    // ile barkod "A4100Lü1…" diye kırpılıyordu.
    auto *baslik = m_tablo->horizontalHeader();
    baslik->setStretchLastSection(false);
    // ASIL KALEM ADI listenin en önemli kolonu: kullanıcı satırı ondan
    // tanıyor. Artan yeri o alıyor ve kendi EN AZ genişliği var —
    // "1 Adet Korbell Çöp Poşeti - 9 metre…" diye kırpılmasın diye.
    baslik->setSectionResizeMode(KolonAd, QHeaderView::Stretch);
    baslik->setMinimumSectionSize(90);
    m_tablo->setColumnWidth(KolonAd, 380);
    for (int k : {KolonAnaKalem, KolonStokKodu, KolonBarkod, KolonBirim, KolonTur}) {
        baslik->setSectionResizeMode(k, QHeaderView::ResizeToContents);
    }
    // Baslik "SUANKI MIKTAR" sabit 110 pikselde kirpiliyordu; icerigine
    // gore genisliyor ve en az baslik kadar yer aliyor.
    baslik->setSectionResizeMode(KolonBakiye, QHeaderView::ResizeToContents);
    baslik->setSectionResizeMode(KolonIslem, QHeaderView::Fixed);
    m_tablo->setColumnWidth(KolonIslem, 180);
    baslik->setHighlightSections(false);
    baslik->setFixedHeight(42);

    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    // Odak çerçevesi kapalı: seçili hücrenin etrafındaki noktalı kutu
    // ekranda hücre düzenleniyormuş gibi duruyordu.
    m_tablo->setFocusPolicy(Qt::NoFocus);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->verticalHeader()->setDefaultSectionSize(kSatirYuksekligi);
    m_tablo->setShowGrid(false);
    // Dönüşümlü satır rengi kapalı: satır yüksekliği ve alt çizgi satırları
    // zaten ayırıyor, iki ayırma birbirini bulandırıyordu.
    m_tablo->setAlternatingRowColors(false);
    m_tablo->setWordWrap(false);
    lay->addWidget(m_tablo, 1);

    connect(m_tablo, &QTableWidget::cellDoubleClicked, this,
            [this](int, int) {
        const QString id = secimdekiKalem();
        if (!id.isEmpty()) emit kalemDuzenlemeIstendi(m_sellerId, id);
    });

    // Boş liste yazısı ESNEME PAYINI tabloyla aynı şekilde alıyor.
    //
    // Olmadan: liste boşken tablo gizleniyor, esneyen tek öğe ortadan
    // kalkıyor ve artan boşluk üstteki başlık, alt başlık ve çubuklar
    // arasında eşit dağılıyordu — sayfa baştan aşağı kopuk görünüyordu.
    // İkisi aynı anda görünmediği için ikisine de 1 vermek güvenli.
    m_bos = new QLabel;
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    lay->addWidget(m_bos, 1);

    // ── Sayfalama ──
    //
    // Bütün satırlar TEK istekte çekilmiyor. Günde 500 kalem giren bir
    // dükkânda liste aylar içinde on binlere çıkıyor ve tek istek ekranı
    // kilitliyor.
    {
        auto *bar = new QHBoxLayout;
        bar->setContentsMargins(0, 14, 0, 0);
        bar->setSpacing(10);

        m_sayac = new QLabel;
        m_sayac->setObjectName("sayacYazi");
        bar->addWidget(m_sayac);

        bar->addStretch();

        auto *boyEt = new QLabel(QString::fromUtf8("Sayfa başına:"));
        boyEt->setObjectName("araSerit");
        bar->addWidget(boyEt);

        m_sayfaBoyu = new QComboBox;
        m_sayfaBoyu->setView(new QListView);
        m_sayfaBoyu->addItem("20", 20);
        m_sayfaBoyu->addItem("50", 50);
        m_sayfaBoyu->addItem("100", 100);
        bar->addWidget(m_sayfaBoyu);
        connect(m_sayfaBoyu, &QComboBox::currentIndexChanged, this, [this](int) {
            m_offset = 0;
            kalemleriYukle();
        });

        bar->addSpacing(8);

        m_oncekiBtn = new QPushButton(QString::fromUtf8("‹ Önceki"));
        m_oncekiBtn->setObjectName("secondaryBtn");
        m_oncekiBtn->setEnabled(false);
        connect(m_oncekiBtn, &QPushButton::clicked, this, [this] {
            const int boy = m_sayfaBoyu->currentData().toInt();
            m_offset = qMax(0, m_offset - boy);
            kalemleriYukle();
        });
        bar->addWidget(m_oncekiBtn);

        m_sonrakiBtn = new QPushButton(QString::fromUtf8("Sonraki ›"));
        m_sonrakiBtn->setObjectName("secondaryBtn");
        m_sonrakiBtn->setEnabled(false);
        connect(m_sonrakiBtn, &QPushButton::clicked, this, [this] {
            const int boy = m_sayfaBoyu->currentData().toInt();
            if (m_offset + boy >= m_toplam) return;
            m_offset += boy;
            kalemleriYukle();
        });
        bar->addWidget(m_sonrakiBtn);

        lay->addLayout(bar);
    }
}

void ItemListPage::yenile()
{
    m_api->listCatalogSellers([this, kendim = QPointer<ItemListPage>(this)](bool ok, QJsonArray sellers) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_bos->setText(QString::fromUtf8(
                "Satıcı listesi alınamadı. Sunucu bağlantısını kontrol edin."));
            m_bos->show();
            m_tablo->hide();
            return;
        }
        m_saticilar = sellers;

        // Seçili satıcı listeden düştüyse ilk sıraya, yani firmanın
        // kendisine dönülüyor.
        int secili = 0;
        for (int i = 0; i < m_saticilar.size(); ++i) {
            if (m_saticilar[i].toObject()["id"].toString() == m_sellerId) {
                secili = i;
                break;
            }
        }

        m_satici->blockSignals(true);
        m_satici->clear();
        for (const auto &v : m_saticilar) {
            const auto s = v.toObject();
            m_satici->addItem(s["name"].toString(), s["id"].toString());
        }
        if (m_satici->count() > 0) {
            m_satici->setCurrentIndex(secili);
            m_sellerId = m_satici->currentData().toString();
        }
        m_satici->blockSignals(false);

        anaKalemleriYukle();
        kalemleriYukle();
    });
}

QString ItemListPage::sorguKur() const
{
    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);

    const QString arama = m_arama->text().trimmed();
    if (!arama.isEmpty()) {
        q.addQueryItem("search", arama);
    }
    const QString tur = m_tur->currentData().toString();
    if (!tur.isEmpty()) {
        q.addQueryItem("item_type", tur);
    }
    const QString grup = m_anaKalem ? m_anaKalem->currentData().toString()
                                    : QString();
    if (!grup.isEmpty()) {
        q.addQueryItem("group_id", grup);
    }
    if (m_eksideki->isChecked()) {
        q.addQueryItem("negative_only", "true");
    }
    q.addQueryItem("limit", QString::number(m_sayfaBoyu->currentData().toInt()));
    q.addQueryItem("offset", QString::number(m_offset));

    return "?" + q.toString(QUrl::FullyEncoded);
}

void ItemListPage::kalemleriYukle()
{
    if (m_sellerId.isEmpty()) {
        m_tablo->setRowCount(0);
        m_toplam = 0;
        m_gorunen = 0;
        m_bos->setText(QString::fromUtf8("Satıcı seçilmedi."));
        m_bos->show();
        sayaclariGuncelle();
        return;
    }

    m_api->listCatalogItems(sorguKur(), [this, kendim = QPointer<ItemListPage>(this)](bool ok, QJsonObject data) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_tablo->setRowCount(0);
            m_tablo->hide();
            m_toplam = 0;
            m_gorunen = 0;
            m_bos->setText(QString::fromUtf8("Kalemler alınamadı."));
            m_bos->show();
            sayaclariGuncelle();
            return;
        }
        m_toplam = data["page"].toObject()["total"].toInt();

        // Sayfanın son kalemi silindiyse boş sayfada kalınmıyor: bir
        // önceki sayfaya düşülüyor. m_offset sıfırsa zaten ilk sayfa ve
        // liste gerçekten boş.
        if (data["items"].toArray().isEmpty() && m_offset > 0
            && m_toplam > 0) {
            const int boy = m_sayfaBoyu->currentData().toInt();
            m_offset = qMax(0, m_offset - boy);
            kalemleriYukle();
            return;
        }

        tabloyuDoldur(data["items"].toArray());
        sayaclariGuncelle();
    });
}

// islemHucresi, satırın işlemlerini TEK menüde toplar.
//
// NEDEN MENÜ: satırda dört ayrı düğme olacaktı (güncelle · sil · stok
// girişi · stok çıkışı) ve işlem kolonu listenin kendisinden geniş hâle
// geliyordu. Menü satırı dar tutuyor ve yeni işlem eklendiğinde kolon
// büyümüyor.
QWidget *ItemListPage::islemHucresi(const QString &itemId, const QString &ad)
{
    auto *kap = new QWidget;
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(10, 0, 10, 0);
    lay->setSpacing(6);

    auto *islemler = new QPushButton(
        QChar(0x2630) + QString::fromUtf8("  İşlemler"));
    islemler->setObjectName("satirIslemler");
    islemler->setCursor(Qt::PointingHandCursor);
    islemler->setToolTip(QString::fromUtf8(
        "Bu kalemin işlemleri: güncelle, sil, stok girişi, stok çıkışı."));

    auto *menu = new QMenu(islemler);
    menu->setObjectName("satirIslemlerMenu");

    auto *guncelle = menu->addAction(QString::fromUtf8("Kalemi Güncelle"));
    connect(guncelle, &QAction::triggered, this, [this, itemId] {
        emit kalemDuzenlemeIstendi(m_sellerId, itemId);
    });

    auto *sil = menu->addAction(QString::fromUtf8("Sil"));
    connect(sil, &QAction::triggered, this, [this, itemId, ad] {
        kalemiSil(itemId, ad);
    });

    menu->addSeparator();

    // Stok girişi ve çıkışı AYNI ekranı açıyor, yalnız kipi değişiyor.
    auto *girisYap = menu->addAction(QString::fromUtf8("Stok Girişi Yap"));
    connect(girisYap, &QAction::triggered, this, [this, itemId] {
        emit stokHareketiIstendi(m_sellerId, itemId, true);
    });

    auto *cikisYap = menu->addAction(QString::fromUtf8("Stok Çıkışı Yap"));
    connect(cikisYap, &QAction::triggered, this, [this, itemId] {
        emit stokHareketiIstendi(m_sellerId, itemId, false);
    });

    islemler->setMenu(menu);
    lay->addWidget(islemler);

    lay->addStretch();
    return kap;
}

void ItemListPage::kalemiSil(const QString &itemId, const QString &ad)
{
    if (!onayKutusu(this, QString::fromUtf8("Kalemi sil"),
            QString::fromUtf8("\"%1\" silinsin mi?").arg(ad),
            QString::fromUtf8(
                "Silme geri alınamıyor. Kalemin özellikleri ve içerik "
                "satırları da gidiyor."),
            QString::fromUtf8("Sil"))) {
        return;
    }
    silmeyiGonder(itemId, ad, false);
}

// silmeyiGonder, silme isteğini atar ve ONAYLANABİLİR engelde tekrar sorar.
//
// İki adım, çünkü iki ayrı soru var:
//   1. "Bunu silmek istiyor musun?"        -> her kalemde
//   2. "Geçmişi de gidecek, emin misin?"   -> yalnız hareketi olanda
//
// İkinci soruyu SUNUCU doğuruyor: hareketin olup olmadığını o biliyor.
// Ekran önce denemeden soramaz; liste çekildikten sonra kaleme hareket
// girilmiş olabilir.
void ItemListPage::silmeyiGonder(const QString &itemId, const QString &ad,
                                 bool onaylandi)
{
    m_api->deleteCatalogItem(itemId, m_sellerId, onaylandi,
        [this, itemId, ad, onaylandi, kendim = QPointer<ItemListPage>(this)]
        (bool ok, QString hata, QString kod) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;

        if (ok) {
            kalemleriYukle();
            return;
        }

        // Hareket geçmişi ENGEL DEĞİL, SORU: onaylanırsa aynı istek
        // geçmişin de silineceği bilgisiyle tekrarlanıyor.
        if (!onaylandi && kod == QLatin1String("catalog.item_has_movements")) {
            if (onayKutusu(this, QString::fromUtf8("Geçmiş de silinecek"),
                    hata, QString::fromUtf8(
                        "Bu kalemin bütün giriş ve çıkış kayıtları da "
                        "silinecek. Bu işlem geri alınamaz."),
                    QString::fromUtf8("Evet, sil"))) {
                silmeyiGonder(itemId, ad, true);
            }
            return;
        }

        // Onaylanamayan engel (bileşen olarak kullanılıyor): sunucunun
        // sebebi olduğu gibi gösteriliyor.
        uyariKutusu(this, QString::fromUtf8("Kalem silinemedi"),
                    hata.isEmpty()
                        ? QString::fromUtf8("\"%1\" silinemedi.").arg(ad)
                        : hata);
    });
}

void ItemListPage::tabloyuDoldur(const QJsonArray &items)
{
    m_gorunen = items.size();
    // setRowCount(0) hücre widget'larını da yok ediyor: işlem düğmeleri her
    // tazelemede yeni kimliklerle yeniden doğuyor, eskisi kalmıyor.
    m_tablo->setRowCount(0);

    if (items.isEmpty()) {
        m_tablo->hide();
        m_bos->setText(m_arama->text().trimmed().isEmpty()
                           && !m_eksideki->isChecked()
                           && m_tur->currentData().toString().isEmpty()
                       ? QString::fromUtf8(
                             "Henüz kalem yok. \"+ Yeni Kalem\" ile başlayın.")
                       : QString::fromUtf8("Süzgece uyan kalem yok."));
        m_bos->show();
        return;
    }
    m_bos->hide();
    m_tablo->show();

    for (const auto &v : items) {
        const auto it = v.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        auto hucre = [&](int kolon, const QString &metin) {
            auto *h = new QTableWidgetItem(metin);
            // Kolon dar kalırsa değer kırpılıyor; tam hâli ipucunda duruyor
            // ve hiçbir bilgi ekrandan kaybolmuyor.
            if (!metin.isEmpty()) h->setToolTip(metin);
            m_tablo->setItem(row, kolon, h);
            return h;
        };

        const QString ad = it["name"].toString();
        const QString id = it["id"].toString();

        // ANA KALEM: bu satırı içeriğinde kullanan kalem. Boşsa satırın
        // kendisi ana kalem demek — boşluk bilgi taşıyor.
        const QString anaKalem = it["root_name"].toString();
        auto *anaHucre = hucre(KolonAnaKalem, anaKalem);
        if (anaKalem.isEmpty()) {
            anaHucre->setText(QString::fromUtf8("—"));
            anaHucre->setToolTip(QString::fromUtf8(
                "Bu kalem hiçbir kalemin içeriğinde geçmiyor;\n"
                "kendisi bir ana kalem."));
            anaHucre->setForeground(QColor("#94A3B8"));
        }

        auto *adHucre = hucre(KolonAd, ad);
        // Kalem kimliği ilk hücrede taşınıyor: hareket girişi seçili
        // satırdan okuyor.
        adHucre->setData(Qt::UserRole, id);
        QFont adYazi = adHucre->font();
        adYazi.setWeight(QFont::DemiBold);
        adHucre->setFont(adYazi);

        hucre(KolonStokKodu, it["stock_code"].toString());
        hucre(KolonBarkod, it["barcode"].toString());

        auto *bakiye = hucre(KolonBakiye, it["balance"].toString());
        bakiye->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);

        hucre(KolonBirim, it["unit_name"].toString());

        // Tür KISALTILMADAN yazılıyor. Kırpılan tür okunmuyordu; sütun
        // içeriğine göre genişliyor.
        hucre(KolonTur, it["item_type_text"].toString());

        m_tablo->setCellWidget(row, KolonIslem, islemHucresi(id, ad));

        // Eksi bakiyeli satır ayırt edilebiliyor: bakiye kırmızı ve kalın,
        // yanında da sebebi anlatan ipucu.
        if (it["is_negative"].toBool()) {
            bakiye->setForeground(QColor(kEksiRenk));
            QFont f = bakiye->font();
            f.setBold(true);
            bakiye->setFont(f);
            bakiye->setToolTip(QString::fromUtf8(
                "Eldeki miktar sıfırın altında.\n\n"
                "Bu bir hata değil: girilmemiş bir mal girişinin işareti.\n"
                "Giriş fişi kaydedilince işaret kendiliğinden kalkıyor."));
            adHucre->setForeground(QColor(kEksiRenk));
        } else if (it["is_below_threshold"].toBool()) {
            // Kritik stok uyarısı eksi bakiyeden ayrı: eldeki hâlâ artı ama
            // kullanıcının belirlediği eşiğin altında.
            bakiye->setForeground(QColor("#F59E0B"));
            QFont f = bakiye->font();
            f.setBold(true);
            bakiye->setFont(f);
            bakiye->setToolTip(QString::fromUtf8(
                "Kritik stok eşiğinin altında: ")
                + it["low_stock_threshold"].toString());
        }
    }
}

void ItemListPage::sayaclariGuncelle()
{
    const int boy = m_sayfaBoyu->currentData().toInt();

    if (m_toplam == 0) {
        m_sayac->setText(QString::fromUtf8("0 kayıt"));
    } else {
        const int ilk = m_offset + 1;
        const int son = m_offset + m_gorunen;
        const int sayfa = m_offset / boy + 1;
        const int sayfaSayisi = (m_toplam + boy - 1) / boy;
        // Sayaç SÜZÜLMÜŞ sonucun toplamını gösteriyor, bütün kalemlerin
        // sayısını değil: sunucu süzgece uyan toplamı döndürüyor.
        m_sayac->setText(QString::fromUtf8("%1 kayıttan %2–%3 · sayfa %4 / %5")
                             .arg(m_toplam).arg(ilk).arg(son)
                             .arg(sayfa).arg(sayfaSayisi));
    }

    m_oncekiBtn->setEnabled(m_offset > 0);
    m_sonrakiBtn->setEnabled(m_offset + boy < m_toplam);
}

QString ItemListPage::secimdekiKalem() const
{
    const int row = m_tablo->currentRow();
    if (row < 0) return {};
    auto *h = m_tablo->item(row, KolonAd);
    return h ? h->data(Qt::UserRole).toString() : QString();
}

void ItemListPage::yeniKalem()
{
    if (m_sellerId.isEmpty()) {
        QMessageBox::warning(this, QString::fromUtf8("Kalem"),
                             QString::fromUtf8("Önce satıcı seçin."));
        return;
    }
    // Formu bu sayfa açmıyor, yalnız istiyor: form sayfa yığınında duruyor
    // ve yığını bilen tek yer ana pencere.
    emit yeniKalemIstendi(m_sellerId);
}

void ItemListPage::anaKalemleriYukle()
{
    if (!m_anaKalem || m_sellerId.isEmpty()) return;

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    q.addQueryItem("limit", "200");

    m_api->listCatalogItemGroups("?" + q.toString(QUrl::FullyEncoded),
        [this, kendim = QPointer<ItemListPage>(this)](bool ok, QJsonObject data) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;

        // Seçili kategori KORUNUYOR: liste tazelenince kullanıcının
        // süzgeci sıfırlanmıyor.
        const QString onceki = m_anaKalem->currentData().toString();
        m_anaKalem->blockSignals(true);
        m_anaKalem->clear();
        m_anaKalem->addItem(QString::fromUtf8("Hepsi"), QString());
        for (const auto &v : data["groups"].toArray()) {
            const auto g = v.toObject();
            m_anaKalem->addItem(g["name"].toString(), g["id"].toString());
        }
        if (!onceki.isEmpty()) {
            const int i = m_anaKalem->findData(onceki);
            if (i >= 0) m_anaKalem->setCurrentIndex(i);
        }
        m_anaKalem->blockSignals(false);
    });
}
