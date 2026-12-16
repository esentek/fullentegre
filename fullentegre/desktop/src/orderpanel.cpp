#include "orderpanel.h"

#include "apiclient.h"

#include <QPointer>
#include <QDateEdit>
#include <QDialog>
#include <QColor>
#include <QFrame>
#include <QGraphicsDropShadowEffect>
#include <QGridLayout>
#include <QHBoxLayout>
#include <QLabel>
#include <QLineEdit>
#include <QMenu>
#include <QPushButton>
#include <QScrollArea>
#include <QScrollBar>
#include <QSignalBlocker>
#include <QTimer>
#include <QUrlQuery>
#include <QVBoxLayout>

namespace {

// ── Biçimler ──
// Uygulamanın geri kalanıyla aynı dili konuşuyor: aynı mavi, aynı köşe
// yuvarlaması, aynı gri tonları.

const char *kPrimaryBtn =
    "QPushButton{background:qlineargradient(x1:0,y1:0,x2:1,y2:0,"
    "stop:0 #00BCD4,stop:1 #26C6DA);color:white;border:none;"
    "border-radius:8px;padding:8px 14px;font-size:12px;font-weight:600;}"
    "QPushButton:hover{background:#00ACC1;}"
    "QPushButton:disabled{background:#CFD8DC;color:#90A4AE;}";

const char *kGhostBtn =
    "QPushButton{background:#FFFFFF;color:#546E7A;border:1px solid #DDE3EA;"
    "border-radius:8px;padding:8px 14px;font-size:12px;font-weight:600;}"
    "QPushButton:hover{background:#F5F7FA;}";

const char *kDangerBtn =
    "QPushButton{background:#FFFFFF;color:#EF5350;border:1px solid #FFCDD2;"
    "border-radius:8px;padding:8px 14px;font-size:12px;font-weight:600;}"
    "QPushButton:hover{background:#FFEBEE;}";

const char *kDangerSolidBtn =
    "QPushButton{background:#E53935;color:white;border:none;border-radius:8px;"
    "padding:9px 18px;font-size:13px;font-weight:600;}"
    "QPushButton:hover{background:#D32F2F;}";

const char *kInput =
    "QLineEdit,QDateEdit{background:#FFFFFF;border:1px solid #DDE3EA;"
    "border-radius:6px;padding:5px 8px;font-size:12px;color:#1A2332;}"
    "QLineEdit:focus,QDateEdit:focus{border:1px solid #00BCD4;}"
    "QLineEdit:disabled{background:#F7F9FB;color:#B0BEC5;}";

// İnce kaydırma çubuğu. Genişliği SABİT olmak zorunda: tablo başlığı
// kaydırma alanının dışında duruyor ve sütunların hizası bu genişliğe göre
// hesaplanıyor.
const int kScrollBarW = 10;

const char *kScrollBar =
    "QScrollArea{background:#F5F7FA;border:none;}"
    "QScrollBar:vertical{background:#F5F7FA;width:10px;margin:0;}"
    "QScrollBar::handle:vertical{background:#CFD8DC;border-radius:5px;"
    "min-height:40px;}"
    "QScrollBar::handle:vertical:hover{background:#B0BEC5;}"
    "QScrollBar::add-line:vertical,QScrollBar::sub-line:vertical{height:0;}"
    "QScrollBar::add-page:vertical,QScrollBar::sub-page:vertical{"
    "background:transparent;}";

// ── Açılır menü biçimi ──
//
// Qt'nin varsayılan menüsü seçili satırı koyu maviye boyayıp yazıyı beyaza
// çeviriyor; bu panelin açık zemininde yazı görünmez oluyordu. Burada
// seçili satır açık turkuaza dönüyor ve yazı koyulaşıyor.
const char *kMenu =
    "QMenu{background:#FFFFFF;border:1px solid #DDE3EA;border-radius:10px;"
    "padding:6px;}"
    "QMenu::item{background:transparent;color:#37474F;font-size:13px;"
    "font-weight:600;padding:10px 18px;border-radius:7px;margin:1px 2px;}"
    "QMenu::item:selected{background:#E0F7FA;color:#00838F;}"
    "QMenu::item:disabled{color:#B0BEC5;}"
    "QMenu::item:disabled:selected{background:#F5F7FA;color:#B0BEC5;}"
    "QMenu::separator{height:1px;background:#EDF1F5;margin:6px 10px;}";

// ── Biçim alt widget'lara SIZAR ──
//
// Adsız bir biçim ("background:...;border-bottom:...") Qt'de yalnız o
// widget'a değil, kendi biçimi olmayan bütün ALT widget'larına da
// uygulanıyor. Statü şeridine verilen alt çizgi, şeridin içindeki statü
// kabının da altına ikinci bir kısa çizgi çiziyordu.
//
// Bu yüzden kap niteliğindeki her widget'a bir ad veriliyor ve biçim
// "QWidget#ad{...}" olarak yazılıyor. Kural bu dosyada istisnasız.

// ── Sütun genişlikleri ──
//
// TEK KAYNAK. Tablo başlığı ile satırlar aynı sabitleri okuyor; biri
// değişirse diğeri de değişiyor, hiza kaymıyor. Ürün sütunu esnek: kalan
// genişliği o alıyor.
//
// Fiyat sütunu YOK: tutar ürün adının altında duruyor, çünkü fiyat kaleme
// ait bir bilgi ve kalem sayısı satırdan satıra değişiyor.
const int kWSelect   = 36;
const int kWCustomer = 165;
const int kWCargo    = 125;
const int kWInfo     = 200;
const int kWMarket   = 150;  // pazaryeri adı ve o pazaryerindeki durumu
const int kWActions  = 185;

// Hücre içi boşluk ve tablonun dış boşluğu. Başlık ile satır aynı değeri
// kullanıyor.
const int kCellPad  = 12;
const int kTablePad = 20;

// ── Şerit yükseklikleri ──
//
// Sabit olmak zorundalar: sol sütundaki "PAZARYERLERİ" başlığı, sağdaki
// "Toplu İşlemler" düğmesiyle aynı hizaya bu sayılarla getiriliyor. İki
// sütun ayrı yerleşimlerde yaşadığı için hizayı Qt kendiliğinden kuramıyor.
const int kHeaderH  = 58;  // satıcı sekmeleri şeridi
const int kToolbarH = 60;  // filtre + statü şeridi
const int kBulkH    = 54;  // toplu işlemler şeridi


// dikeyCizgi, iki sütunu ayıran ince çizgi. Kutu değil çizgi: değerlerin
// etrafında çerçeve olmuyor, tablo olduğu yalnız ayraçlardan anlaşılıyor.
//
// Başlık şeridi zaten gri olduğu için orada çizgi bir ton koyu; yoksa
// zemine karışıp görünmüyor.
const char *kBaslikCizgi = "#D3DCE4";

QWidget *dikeyCizgi(const char *renk = "#E2E8EE")
{
    auto *l = new QFrame;
    l->setFrameShape(QFrame::NoFrame);
    l->setFixedWidth(1);
    l->setAttribute(Qt::WA_StyledBackground, true);
    l->setStyleSheet(QString("background:%1;border:none;").arg(renk));
    l->setSizePolicy(QSizePolicy::Fixed, QSizePolicy::Expanding);
    return l;
}
// Lokal statülerin gösterim adı ve rengi. SIRA SUNUCUDAN GELİYOR; burada
// yalnız ad ve renk var.
struct StatusStyle {
    const char *label;
    const char *active;   // seçiliyken
    const char *idle;     // seçili değilken
};

StatusStyle statusStyle(const QString &key)
{
    if (key == "new") {
        return {"Yeni", "background:#FF9800;color:white;",
                "background:#FFF3E0;color:#E65100;"};
    }
    if (key == "ready_to_ship") {
        return {"Gönderime Hazır", "background:#7E57C2;color:white;",
                "background:#EDE7F6;color:#4527A0;"};
    }
    if (key == "in_transit") {
        return {"Kargoda", "background:#00ACC1;color:white;",
                "background:#E0F7FA;color:#00838F;"};
    }
    if (key == "delivered") {
        return {"Teslim", "background:#43A047;color:white;",
                "background:#E8F5E9;color:#2E7D32;"};
    }
    if (key == "cancelled") {
        return {"İptal", "background:#E53935;color:white;",
                "background:#FFEBEE;color:#C62828;"};
    }
    if (key == "returned") {
        return {"İade", "background:#8E24AA;color:white;",
                "background:#F3E5F5;color:#6A1B9A;"};
    }
    return {"?", "background:#78909C;color:white;",
            "background:#ECEFF1;color:#546E7A;"};
}

// kurus, kuruş cinsinden tam sayıyı okunur tutara çevirir. Sunucu para
// birimini tam sayı taşıyor; burada yalnız gösterim için bölünüyor.
QString kurus(qint64 v, const QString &currency)
{
    const QString sym = currency == "TRY" || currency.isEmpty()
        ? QString::fromUtf8("₺") : currency;
    return QString::number(v / 100.0, 'f', 2) + " " + sym;
}

// yerelZaman, sunucudan gelen UTC zamanını Türkiye saatine çevirip gösterir.
//
// Sunucu her şeyi UTC saklıyor; çevirim YALNIZ burada, gösterim anında
// yapılıyor. Pazaryerlerinin farklı saat dilimleri adapter sınırında
// çözülmüştü.
QString yerelZaman(const QString &iso)
{
    if (iso.isEmpty()) {
        return QString::fromUtf8("—");
    }
    QDateTime t = QDateTime::fromString(iso, Qt::ISODate);
    if (!t.isValid()) {
        return iso;
    }
    t.setTimeSpec(Qt::UTC);
    return t.toLocalTime().toString("dd.MM.yyyy HH:mm");
}

// kalanSure, termine kalan süreyi okunur biçimde verir.
QString kalanSure(const QString &iso, bool overdue)
{
    if (iso.isEmpty()) {
        return QString();
    }
    if (overdue) {
        return QString::fromUtf8("Süre doldu");
    }
    QDateTime t = QDateTime::fromString(iso, Qt::ISODate);
    if (!t.isValid()) {
        return QString();
    }
    t.setTimeSpec(Qt::UTC);

    const qint64 sn = QDateTime::currentDateTimeUtc().secsTo(t);
    if (sn <= 0) {
        return QString::fromUtf8("Süre doldu");
    }
    const qint64 gun = sn / 86400;
    const qint64 saat = (sn % 86400) / 3600;
    const qint64 dk = (sn % 3600) / 60;

    if (gun > 0) {
        return QString("%1g %2s").arg(gun).arg(saat);
    }
    if (saat > 0) {
        return QString("%1s %2dk").arg(saat).arg(dk);
    }
    return QString("%1dk").arg(dk);
}

// marketplaceLabel, pazaryeri anahtarını gösterim adına çevirir. Tanımadığı
// anahtarı olduğu gibi gösteriyor: yeni bir pazaryeri eklendiğinde bu dosya
// değişmek zorunda kalmasın.
QString marketplaceLabel(const QString &key)
{
    static const QMap<QString, QString> adlar = {
        {"trendyol", "Trendyol"},
        {"hepsiburada", "Hepsiburada"},
        {"n11", "N11"},
        {"pazarama", "Pazarama"},
    };
    const QString ad = adlar.value(key);
    if (!ad.isEmpty()) {
        return ad;
    }
    if (key.isEmpty()) {
        return key;
    }
    return key.left(1).toUpper() + key.mid(1);
}

// kanalDurumu, pazaryerinin kendi durumunun Türkçe karşılığı. Sözlük
// sunucudan geliyor (pazaryeri adapter'ının beyanı); karşılığı olmayan ham
// değer olduğu gibi gösteriliyor, bilgi kaybolmuyor.
QString kanalDurumu(const QJsonObject &pkg)
{
    const QString etiket = pkg["channel_status_label"].toString();
    return etiket.isEmpty() ? pkg["channel_status"].toString() : etiket;
}

// ── Onay kutusu (tik) ──
//
// QCheckBox DEĞİL, görünümü biz çiziyoruz. Qt'nin kendi işaret kutusu,
// biçimle çizildiğinde içine tik koymak için bir simge DOSYASI istiyor;
// dosya olmayınca ortaya yalnız soluk bir kare çıkıyor ve açık gri zeminde
// seçili mi değil mi anlaşılmıyordu.
//
// Checkable bir düğme kullanılıyor: kutu da tik de bizim. İşaretlenince
// zemin doluyor ve içine ✓ yazılıyor.
QPushButton *tikKutusu(bool secili)
{
    auto *b = new QPushButton(secili ? QString::fromUtf8("✓") : QString());
    b->setCheckable(true);
    b->setChecked(secili);
    b->setFixedSize(19, 19);
    b->setCursor(Qt::PointingHandCursor);
    b->setFocusPolicy(Qt::NoFocus);
    b->setStyleSheet(
        "QPushButton{background:#FFFFFF;border:2px solid #90A4AE;"
        "border-radius:5px;color:#FFFFFF;font-size:12px;font-weight:700;"
        "padding:0;text-align:center;}"
        "QPushButton:hover{border:2px solid #00BCD4;}"
        "QPushButton:checked{background:#00BCD4;border:2px solid #00BCD4;}");
    QObject::connect(b, &QPushButton::toggled, b, [b](bool on) {
        b->setText(on ? QString::fromUtf8("✓") : QString());
    });
    return b;
}

// sutunBasligi, tablo başlığındaki küçük yazı.
//
// BÜYÜK HARFE ÇEVRİLMİYOR. Qt'nin toUpper()'ı Türkçeyi bilmiyor: "Müşteri
// İsmi" ekrana "MÜŞTERI ISMI" diye düşüyordu. Başlıklar olduğu gibi yazılıyor.
QLabel *sutunBasligi(const QString &text, Qt::Alignment align = Qt::AlignLeft)
{
    auto *l = new QLabel(text);
    l->setAlignment(align | Qt::AlignVCenter);
    l->setStyleSheet("color:#607D8B;font-size:12px;font-weight:700;"
                     "background:transparent;border:none;");
    return l;
}

// ── Uygulamanın kendi uyarı penceresi ──
//
// Windows'un klasik uyarı kutusu panelin diline hiç benzemiyordu. Burada
// aynı yuvarlama, aynı renkler, aynı düğme biçimi kullanılıyor.
//
// Pencere çerçevesiz: başlık çubuğunu işletim sistemi değil biz çiziyoruz.
// Saydam zemin olmasa yuvarlatılmış köşelerin dışında gri bir dikdörtgen
// kalırdı.
//
// onayYazisi BOŞSA tek "Tamam" düğmesi çıkar — bilgi ve hata kutusu bu.
// Doluysa iki düğme çıkar ve kullanıcı onayladıysa true döner.
bool uyari(QWidget *parent, const QString &baslik, const QString &metin,
           const QString &onayYazisi = QString(), bool tehlikeli = false)
{
    QDialog dlg(parent);
    dlg.setModal(true);
    dlg.setWindowFlags(Qt::Dialog | Qt::FramelessWindowHint);
    dlg.setAttribute(Qt::WA_TranslucentBackground);

    auto *dis = new QVBoxLayout(&dlg);
    dis->setContentsMargins(20, 20, 20, 20);   // gölgeye pay

    auto *kart = new QWidget;
    kart->setObjectName("uyariKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    kart->setFixedWidth(460);
    kart->setStyleSheet("QWidget#uyariKart{background:#FFFFFF;"
                        "border:1px solid #E0E6ED;border-radius:14px;}");

    auto *golge = new QGraphicsDropShadowEffect(kart);
    golge->setBlurRadius(36);
    golge->setOffset(0, 10);
    golge->setColor(QColor(26, 35, 50, 70));
    kart->setGraphicsEffect(golge);
    dis->addWidget(kart);

    auto *v = new QVBoxLayout(kart);
    v->setContentsMargins(26, 24, 26, 20);
    v->setSpacing(14);

    {
        auto *h = new QHBoxLayout;
        h->setSpacing(12);

        auto *simge = new QLabel(tehlikeli
            ? QString::fromUtf8("!") : QString::fromUtf8("?"));
        simge->setFixedSize(38, 38);
        simge->setAlignment(Qt::AlignCenter);
        simge->setStyleSheet(tehlikeli
            ? "background:#FFEBEE;color:#E53935;border:none;border-radius:19px;"
              "font-size:20px;font-weight:700;"
            : "background:#E0F7FA;color:#00838F;border:none;border-radius:19px;"
              "font-size:20px;font-weight:700;");
        h->addWidget(simge, 0, Qt::AlignTop);

        auto *b = new QLabel(baslik);
        b->setWordWrap(true);
        b->setStyleSheet("font-size:16px;font-weight:700;color:#1A2332;"
                         "background:transparent;border:none;");
        h->addWidget(b, 1);
        v->addLayout(h);
    }

    auto *m = new QLabel(metin);
    m->setWordWrap(true);
    m->setStyleSheet("font-size:13px;color:#546E7A;"
                     "background:transparent;border:none;");
    v->addWidget(m);

    auto *alt = new QHBoxLayout;
    alt->setSpacing(8);
    alt->addStretch();

    if (onayYazisi.isEmpty()) {
        auto *tamam = new QPushButton(QString::fromUtf8("Tamam"));
        tamam->setStyleSheet(kPrimaryBtn);
        tamam->setMinimumHeight(38);
        tamam->setMinimumWidth(110);
        tamam->setCursor(Qt::PointingHandCursor);
        QObject::connect(tamam, &QPushButton::clicked, &dlg, &QDialog::accept);
        alt->addWidget(tamam);
    } else {
        auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
        vazgec->setStyleSheet(kGhostBtn);
        vazgec->setMinimumHeight(38);
        vazgec->setMinimumWidth(100);
        vazgec->setCursor(Qt::PointingHandCursor);
        QObject::connect(vazgec, &QPushButton::clicked, &dlg, &QDialog::reject);
        alt->addWidget(vazgec);

        auto *onay = new QPushButton(onayYazisi);
        onay->setStyleSheet(tehlikeli ? kDangerSolidBtn : kPrimaryBtn);
        onay->setMinimumHeight(38);
        onay->setMinimumWidth(130);
        onay->setCursor(Qt::PointingHandCursor);
        onay->setDefault(true);
        QObject::connect(onay, &QPushButton::clicked, &dlg, &QDialog::accept);
        alt->addWidget(onay);
    }
    v->addLayout(alt);

    return dlg.exec() == QDialog::Accepted;
}

} // namespace

OrderPanel::OrderPanel(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    // Kök YATAY: solda tam boy pazaryeri sütunu, sağda her şey. Satıcı
    // sekmeleri ve statü satırı bu yüzden tablonun başladığı yerden
    // başlıyor, ekranın sol kenarından değil.
    auto *root = new QHBoxLayout(this);
    root->setContentsMargins(0, 0, 0, 0);
    root->setSpacing(0);

    buildSidebar(root);

    auto *right = new QWidget;
    auto *col = new QVBoxLayout(right);
    col->setContentsMargins(0, 0, 0, 0);
    col->setSpacing(0);

    buildHeader(col);
    buildToolbar(col);
    buildFilterPanel(col);
    buildTable(col);
    buildPager(col);

    root->addWidget(right, 1);

    // Panel açıkken liste kendiliğinden tazeleniyor. Sunucu 10 saniyede bir
    // pazaryerlerini yokluyor; arayüz de aynı ritimde okuyor ki kargocu
    // paketi okuttuğunda satır kendiliğinden Kargoda sekmesine geçsin.
    m_refreshTimer = new QTimer(this);
    m_refreshTimer->setInterval(10000);
    connect(m_refreshTimer, &QTimer::timeout, this, [this]() {
        if (!isVisible()) {
            return;
        }
        loadPackages();
        loadPendingCount();
    });
    m_refreshTimer->start();
}

void OrderPanel::reload()
{
    loadSellers();
    loadPendingCount();
    loadCapabilities();
}

// ── Sol sütun: pazaryerleri ──
//
// Tam boy ve en solda. Her pazaryeri kendi kutusunda, sayısıyla birlikte;
// seçili olanın arka planı değişiyor.
//
// BAŞLIK, SAĞDAKİ "TOPLU İŞLEMLER" DÜĞMESİYLE AYNI HİZADA. İki sütun ayrı
// yerleşimlerde yaşadığı için hizayı Qt kendiliğinden kuramıyor: üstteki iki
// şeridin yüksekliği kadar boşluk bırakılıyor.

void OrderPanel::buildSidebar(QHBoxLayout *root)
{
    auto *side = new QWidget;
    side->setFixedWidth(218);
    side->setAttribute(Qt::WA_StyledBackground, true);
    side->setObjectName("pazaryeriSutunu");
    side->setStyleSheet("QWidget#pazaryeriSutunu{background:#FAFBFC;"
                        "border-right:1px solid #E8ECF0;}");

    auto *v = new QVBoxLayout(side);
    v->setContentsMargins(14, 0, 14, 16);
    v->setSpacing(8);

    // Satıcı şeridi + araç çubuğu kadar boşluk. Şeritlerin çerçevesi kendi
    // yüksekliklerinin içinde çiziliyor, ayrıca eklenmiyor.
    v->addSpacing(kHeaderH + kToolbarH);

    auto *caption = new QLabel(QString::fromUtf8("PAZARYERLERİ"));
    caption->setFixedHeight(kBulkH);
    caption->setAlignment(Qt::AlignCenter);
    caption->setStyleSheet("color:#78909C;font-size:12px;font-weight:800;"
                           "letter-spacing:1.2px;background:transparent;"
                           "border:none;");
    v->addWidget(caption);

    m_marketplaceBar = new QWidget;
    auto *mp = new QVBoxLayout(m_marketplaceBar);
    mp->setContentsMargins(0, 0, 0, 0);
    mp->setSpacing(6);
    v->addWidget(m_marketplaceBar);

    v->addStretch();

    // Panel Bilgi Tablosu: pazaryerlerinin davranış farkları.
    auto *tableBtn = new QPushButton(QString::fromUtf8("Panel Bilgi Tablosu"));
    tableBtn->setStyleSheet(kGhostBtn);
    tableBtn->setCursor(Qt::PointingHandCursor);
    tableBtn->setMinimumHeight(38);
    connect(tableBtn, &QPushButton::clicked, this, &OrderPanel::showCapabilityTable);
    v->addWidget(tableBtn);

    root->addWidget(side);
}

// ── Başlık: satıcı sekmeleri + bekleyen sayacı ──

void OrderPanel::buildHeader(QVBoxLayout *lay)
{
    auto *bar = new QWidget;
    bar->setAttribute(Qt::WA_StyledBackground, true);
    bar->setFixedHeight(kHeaderH);
    bar->setObjectName("saticiSeridi");
    bar->setStyleSheet("QWidget#saticiSeridi{background:#FFFFFF;"
                       "border-bottom:1px solid #E8ECF0;}");

    auto *h = new QHBoxLayout(bar);
    h->setContentsMargins(kTablePad, 0, kTablePad, 0);
    h->setSpacing(0);

    auto *caption = new QLabel(QString::fromUtf8("SATICILAR"));
    caption->setStyleSheet("color:#546E7A;font-size:12px;font-weight:800;"
                           "letter-spacing:1px;padding-right:18px;"
                           "background:transparent;border:none;");
    h->addWidget(caption);

    m_sellerTabs = new QWidget;
    auto *tabs = new QHBoxLayout(m_sellerTabs);
    tabs->setContentsMargins(0, 0, 0, 0);
    tabs->setSpacing(6);
    h->addWidget(m_sellerTabs);

    h->addStretch();

    // Sağ üst sayaç: BÜTÜN satıcıların gönderilmeyi bekleyen paketleri.
    // Satıcı ve pazaryeri seçiminden bağımsız — kullanıcı o gün ne kadar iş
    // kaldığını tek bakışta görüyor.
    m_pendingLabel = new QLabel;
    m_pendingLabel->setStyleSheet("color:#546E7A;font-size:13px;"
                                  "font-weight:600;background:transparent;"
                                  "border:none;");
    h->addWidget(m_pendingLabel);

    lay->addWidget(bar);
}

// ── Araç çubuğu: filtre + statü satırı ──
//
// Statüler satırın ORTASINDA ve aralıklı duruyor; filtre solda, yenile
// sağda. Seçili statü dolu renkte, diğerleri soluk tonunda.
//
// ALTINDA ÇİZGİ YOK: statü satırı ile liste arasına çizgi girince şerit
// tablodan kopuk bir kutu gibi görünüyordu.

void OrderPanel::buildToolbar(QVBoxLayout *lay)
{
    auto *bar = new QWidget;
    bar->setAttribute(Qt::WA_StyledBackground, true);
    bar->setFixedHeight(kToolbarH);
    // Statü satırının altındaki ince ayraç: şeridi listeden ayırıyor.
    bar->setObjectName("statuSeridi");
    bar->setStyleSheet("QWidget#statuSeridi{background:#FFFFFF;"
                       "border-bottom:1px solid #E4EAF0;}");

    auto *h = new QHBoxLayout(bar);
    h->setContentsMargins(kTablePad, 11, kTablePad, 11);
    h->setSpacing(12);

    m_filterBtn = new QPushButton(QString::fromUtf8("⚐  Filtrele"));
    m_filterBtn->setStyleSheet(kGhostBtn);
    m_filterBtn->setCursor(Qt::PointingHandCursor);
    m_filterBtn->setMinimumHeight(36);
    connect(m_filterBtn, &QPushButton::clicked, this, &OrderPanel::toggleFilter);
    h->addWidget(m_filterBtn);

    h->addStretch();

    m_statusTabs = new QWidget;
    auto *tabs = new QHBoxLayout(m_statusTabs);
    tabs->setContentsMargins(0, 0, 0, 0);
    tabs->setSpacing(14);   // statüler birbirine yapışmıyor
    h->addWidget(m_statusTabs);

    h->addStretch();

    auto *refreshBtn = new QPushButton(QString::fromUtf8("↻  Yenile"));
    refreshBtn->setStyleSheet(kGhostBtn);
    refreshBtn->setCursor(Qt::PointingHandCursor);
    refreshBtn->setMinimumHeight(36);
    connect(refreshBtn, &QPushButton::clicked, this, [this]() {
        loadPackages();
        loadPendingCount();
    });
    h->addWidget(refreshBtn);

    lay->addWidget(bar);
}

// ── Süzgeç ──
//
// Tablonun ÜSTÜNDE açılıp kapanan ince bir şerit. Listeyi gizlemiyor;
// "Filtrele" düğmesine ikinci kez basınca kapanıyor.
//
// Etiket kutusu duruyor ama PASİF: ana ürün sistemine bağlı ve Katalog
// context'i henüz kurulmadı. Sebebi ipucunda yazıyor.

void OrderPanel::buildFilterPanel(QVBoxLayout *lay)
{
    m_filterPanel = new QWidget;
    m_filterPanel->setAttribute(Qt::WA_StyledBackground, true);
    m_filterPanel->setObjectName("suzgecSeridi");
    m_filterPanel->setStyleSheet(
        "QWidget#suzgecSeridi{background:#F7F9FB;"
        "border-bottom:1px solid #E8ECF0;}");
    m_filterPanel->setVisible(false);

    auto *v = new QVBoxLayout(m_filterPanel);
    v->setContentsMargins(kTablePad, 12, kTablePad, 12);
    v->setSpacing(10);

    auto *grid = new QGridLayout;
    grid->setHorizontalSpacing(12);
    grid->setVerticalSpacing(10);

    auto field = [&](const QString &label, const QString &key, int row, int col,
                     const QString &placeholder = QString(),
                     const QString &disabledWhy = QString()) {
        auto *w = new QWidget;
        w->setStyleSheet("background:transparent;");
        auto *fv = new QVBoxLayout(w);
        fv->setContentsMargins(0, 0, 0, 0);
        fv->setSpacing(4);

        auto *l = new QLabel(label);
        l->setStyleSheet("font-size:11px;font-weight:600;color:#78909C;"
                         "background:transparent;border:none;");
        fv->addWidget(l);

        auto *e = new QLineEdit;
        e->setStyleSheet(kInput);
        e->setPlaceholderText(placeholder);
        e->setFixedHeight(32);
        if (!disabledWhy.isEmpty()) {
            e->setEnabled(false);
            e->setToolTip(disabledWhy);
            e->setPlaceholderText(disabledWhy);
        } else {
            e->setText(m_filter.value(key));
            connect(e, &QLineEdit::textChanged, this, [this, key](const QString &t) {
                m_filter[key] = t;
            });
            connect(e, &QLineEdit::returnPressed, this, [this]() { resetPage(); loadPackages(); });
        }
        fv->addWidget(e);
        grid->addWidget(w, row, col);
    };

    auto dateField = [&](const QString &label, const QString &key, int row, int col) {
        auto *w = new QWidget;
        w->setStyleSheet("background:transparent;");
        auto *fv = new QVBoxLayout(w);
        fv->setContentsMargins(0, 0, 0, 0);
        fv->setSpacing(4);

        auto *l = new QLabel(label);
        l->setStyleSheet("font-size:11px;font-weight:600;color:#78909C;"
                         "background:transparent;border:none;");
        fv->addWidget(l);

        auto *d = new QDateEdit;
        d->setCalendarPopup(true);
        d->setDisplayFormat("dd.MM.yyyy");
        d->setSpecialValueText(QString::fromUtf8("Seçilmedi"));
        d->setMinimumDate(QDate(2000, 1, 1));
        d->setDate(d->minimumDate()); // "seçilmedi"
        d->setStyleSheet(kInput);
        d->setFixedHeight(32);
        connect(d, &QDateEdit::dateChanged, this, [this, key, d](const QDate &date) {
            m_filter[key] = (date == d->minimumDate())
                ? QString() : date.toString("yyyy-MM-dd");
        });
        fv->addWidget(d);
        grid->addWidget(w, row, col);
    };

    field(QString::fromUtf8("Müşteri İsmi"), "customer_name", 0, 0,
          QString::fromUtf8("Ad soyad"));
    field(QString::fromUtf8("Ürün Adı"), "product_name", 0, 1,
          QString::fromUtf8("Ürün adının bir parçası"));
    field(QString::fromUtf8("Barkod"), "barcode", 0, 2,
          QString::fromUtf8("Barkod"));
    field(QString::fromUtf8("SKU / Stok Kodu"), "sku", 0, 3, "SKU");

    field(QString::fromUtf8("Sipariş No"), "order_no", 1, 0,
          QString::fromUtf8("Sipariş numarası"));
    field(QString::fromUtf8("Etiket ⭐"), "label", 1, 1, QString(),
          QString::fromUtf8("Ürün yönetimi kurulunca kullanılabilir"));
    dateField(QString::fromUtf8("Başlangıç Tarihi"), "date_from", 1, 2);
    dateField(QString::fromUtf8("Bitiş Tarihi"), "date_to", 1, 3);

    for (int c = 0; c < 4; ++c) {
        grid->setColumnStretch(c, 1);
    }
    v->addLayout(grid);

    auto *btnRow = new QHBoxLayout;
    btnRow->setSpacing(8);

    auto *searchBtn = new QPushButton("Ara");
    searchBtn->setStyleSheet(kPrimaryBtn);
    searchBtn->setFixedHeight(34);
    searchBtn->setMinimumWidth(90);
    searchBtn->setCursor(Qt::PointingHandCursor);
    // Süzgeç değişince İLK SAYFAYA dönülüyor: daraltılmış sonuç 5 sayfa
    // olmayabilir ve kullanıcı sebebi anlaşılmayan boş liste görür.
    connect(searchBtn, &QPushButton::clicked, this, [this]() { resetPage(); loadPackages(); });
    btnRow->addWidget(searchBtn);

    auto *clearBtn = new QPushButton(QString::fromUtf8("Temizle"));
    clearBtn->setStyleSheet(kGhostBtn);
    clearBtn->setFixedHeight(34);
    clearBtn->setCursor(Qt::PointingHandCursor);
    connect(clearBtn, &QPushButton::clicked, this, [this, lay]() {
        // Süzgeç temizlenirken sekme ve seçim daraltmaları KORUNUYOR;
        // kullanıcı aradığı sekmeden düşmesin. Kutular yeniden kuruluyor ki
        // ekranda da boşalsınlar; yenisi eskisinin yerine konuyor.
        m_filter.clear();
        const int yer = lay->indexOf(m_filterPanel);
        QWidget *eski = m_filterPanel;
        buildFilterPanel(lay);                 // m_filterPanel yenilendi
        lay->insertWidget(yer, m_filterPanel);
        m_filterPanel->setVisible(true);
        lay->removeWidget(eski);
        eski->deleteLater();
        resetPage();
        loadPackages();
    });
    btnRow->addWidget(clearBtn);

    auto *closeBtn = new QPushButton(QString::fromUtf8("Kapat"));
    closeBtn->setStyleSheet(kGhostBtn);
    closeBtn->setFixedHeight(34);
    closeBtn->setCursor(Qt::PointingHandCursor);
    connect(closeBtn, &QPushButton::clicked, this, [this]() {
        m_filterPanel->setVisible(false);
    });
    btnRow->addWidget(closeBtn);

    btnRow->addStretch();
    v->addLayout(btnRow);

    lay->addWidget(m_filterPanel);
}

void OrderPanel::toggleFilter()
{
    m_filterPanel->setVisible(!m_filterPanel->isVisible());
}

// ── Tablo: toplu işlem çubuğu + sütun başlıkları + satırlar ──

void OrderPanel::buildTable(QVBoxLayout *lay)
{
    // 1 · Toplu işlem çubuğu
    {
        auto *bar = new QWidget;
        bar->setAttribute(Qt::WA_StyledBackground, true);
        bar->setFixedHeight(kBulkH);
        bar->setObjectName("topluSerit");
        bar->setStyleSheet("QWidget#topluSerit{background:#FFFFFF;}");

        auto *h = new QHBoxLayout(bar);
        h->setContentsMargins(kTablePad, 10, kTablePad, 10);
        h->setSpacing(12);

        m_bulkBtn = new QPushButton;
        m_bulkBtn->setStyleSheet(QString(kPrimaryBtn) +
            "QPushButton::menu-indicator{image:none;width:0;}");
        m_bulkBtn->setCursor(Qt::PointingHandCursor);
        m_bulkBtn->setMinimumHeight(34);
        m_bulkBtn->setEnabled(false);
        rebuildBulkMenu();
        h->addWidget(m_bulkBtn);
        m_countLabel = new QLabel;
        m_countLabel->setStyleSheet("color:#78909C;font-size:13px;"
                                    "background:transparent;border:none;");
        h->addWidget(m_countLabel);

        h->addStretch();

        auto *live = new QLabel(QString::fromUtf8("●  Canlı"));
        live->setStyleSheet("color:#4CAF50;font-size:12px;font-weight:600;"
                            "background:transparent;border:none;");
        live->setToolTip(QString::fromUtf8(
            "Liste 10 saniyede bir kendiliğinden tazeleniyor."));
        h->addWidget(live);

        lay->addWidget(bar);
    }

    // 2 · Sütun başlıkları
    //
    // Satırlarla AYNI genişlik sabitlerini, aynı hücre boşluğunu ve aynı
    // ayraçları kullanıyor. Sağ kenarda kaydırma çubuğu kadar yer
    // bırakılıyor; çubuk her zaman görünür olduğu için hiza sabit kalıyor.
    //
    // Soldaki fazladan 1 piksel satır kartının çerçevesi: kart 1 piksel
    // içeriden başlıyor, başlık da aynı yerden başlasın diye.
    {
        auto *head = new QWidget;
        head->setAttribute(Qt::WA_StyledBackground, true);
        head->setFixedHeight(40);
        head->setObjectName("tabloBasligi");
        head->setStyleSheet("QWidget#tabloBasligi{background:#EEF2F6;"
                            "border-top:1px solid #E0E6ED;"
                            "border-bottom:1px solid #E0E6ED;}");
        auto *h = new QHBoxLayout(head);
        h->setContentsMargins(kTablePad + 1, 0, kTablePad + kScrollBarW + 1, 0);
        h->setSpacing(0);

        auto hucre = [&](QWidget *inner, int width, int stretch) {
            auto *cell = new QWidget;
            cell->setStyleSheet("background:transparent;");
            if (width > 0) {
                cell->setFixedWidth(width);
            }
            auto *cv = new QHBoxLayout(cell);
            cv->setContentsMargins(kCellPad, 0, kCellPad, 0);
            cv->setSpacing(0);
            cv->addWidget(inner);
            h->addWidget(cell, stretch);
        };

        // Tümünü seç: YALNIZ BU SAYFADAKİ satırları işaretliyor.
        //
        // m_packages zaten tek sayfa taşıyor (sunucu limit/offset ile
        // kırpıyor), yani "tümü" kendiliğinden sayfayla sınırlı. Bütün
        // sonucu seçmek kasıtlı olarak yok: kullanıcı göremediği 243 satıra
        // toplu işlem uygulayamamalı.
        m_selectAll = tikKutusu(false);
        m_selectAll->setToolTip(QString::fromUtf8("Bu sayfadaki satırların tümünü seç"));
        connect(m_selectAll, &QPushButton::clicked, this, [this](bool on) {
            m_selected.clear();
            if (on) {
                for (const auto &v : m_packages) {
                    m_selected.append(v.toObject()["id"].toString());
                }
            }
            rebuildList();
        });
        hucre(m_selectAll, kWSelect, 0);
        h->addWidget(dikeyCizgi(kBaslikCizgi));

        hucre(sutunBasligi(QString::fromUtf8("Müşteri İsmi")), kWCustomer, 0);
        h->addWidget(dikeyCizgi(kBaslikCizgi));
        hucre(sutunBasligi(QString::fromUtf8("Ürün Adı")), 0, 1);
        h->addWidget(dikeyCizgi(kBaslikCizgi));
        hucre(sutunBasligi(QString::fromUtf8("Kargo Firması")), kWCargo, 0);
        h->addWidget(dikeyCizgi(kBaslikCizgi));
        hucre(sutunBasligi(QString::fromUtf8("Sipariş Bilgileri")), kWInfo, 0);
        h->addWidget(dikeyCizgi(kBaslikCizgi));
        hucre(sutunBasligi(QString::fromUtf8("Pazaryeri Durumu"),
                           Qt::AlignHCenter), kWMarket, 0);
        h->addWidget(dikeyCizgi(kBaslikCizgi));
        hucre(sutunBasligi(QString::fromUtf8("İşlemler"), Qt::AlignHCenter),
              kWActions, 0);

        lay->addWidget(head);
    }
    // 3 · Satırlar
    {
        m_scroll = new QScrollArea;
        m_scroll->setWidgetResizable(true);
        m_scroll->setFrameShape(QFrame::NoFrame);
        m_scroll->setStyleSheet(kScrollBar);
        m_scroll->viewport()->setStyleSheet("background:#F5F7FA;");
        // Çubuk HER ZAMAN görünür: başlıkla satırların hizası kaymasın.
        m_scroll->setVerticalScrollBarPolicy(Qt::ScrollBarAlwaysOn);

        m_listHost = new QWidget;
        auto *listLay = new QVBoxLayout(m_listHost);
        listLay->setContentsMargins(kTablePad, 10, kTablePad, 20);
        // Satır arası dar tutuluyor: kartın kendi iç boşluğu da var ve ikisi
        // üst üste binince satırlar birbirinden kopuk görünüyordu.
        listLay->setSpacing(5);

        m_emptyLabel = new QLabel(QString::fromUtf8("Bu sekmede sipariş yok."));
        m_emptyLabel->setAlignment(Qt::AlignCenter);
        m_emptyLabel->setStyleSheet("color:#90A4AE;font-size:14px;padding:60px;"
                                    "background:transparent;border:none;");
        listLay->addWidget(m_emptyLabel);
        listLay->addStretch();

        m_scroll->setWidget(m_listHost);
        lay->addWidget(m_scroll, 1);
    }
}

// ── Veri yükleme ──

void OrderPanel::loadSellers()
{
    m_api->listOrderSellers([this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray sellers) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_emptyLabel->setText(QString::fromUtf8(
                "Satıcı listesi alınamadı. Sunucu bağlantısını kontrol edin."));
            m_emptyLabel->show();
            return;
        }
        m_sellers = sellers;

        // Seçili satıcı listeden düştüyse (bağlantısı kesilmiş olabilir)
        // ilk sıraya, yani firmanın kendisine dönülüyor.
        bool bulundu = false;
        for (const auto &v : m_sellers) {
            if (v.toObject()["id"].toString() == m_sellerID) {
                bulundu = true;
                break;
            }
        }
        if (!bulundu) {
            m_sellerID = m_sellers.isEmpty()
                ? QString() : m_sellers.first().toObject()["id"].toString();
        }

        rebuildSellerTabs();
        loadPackages();
    });
}

void OrderPanel::loadPackages()
{
    if (m_sellerID.isEmpty()) {
        m_packages = {};
        m_statusCounts = {};
        m_marketplaceCounts = {};
        rebuildStatusTabs();
        rebuildMarketplaceBar();
        rebuildList();
        return;
    }

    m_api->listOrderPackages(buildQuery(), [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonObject data) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_emptyLabel->setText(QString::fromUtf8("Siparişler alınamadı."));
            m_emptyLabel->show();
            return;
        }
        m_packages          = data["packages"].toArray();
        m_statusCounts      = data["status_counts"].toArray();
        m_marketplaceCounts = data["marketplace_counts"].toArray();

        // SUNUCUNUN UYGULADIĞI değerler okunuyor, istediğimiz değil.
        // Sunucu sayfa boyunu tavana çekmiş olabilir; şerit yanlış sayfa
        // sayısı göstermesin.
        m_total = data["total"].toInt();
        if (const int boy = data["limit"].toInt(); boy > 0) {
            m_pageSize = boy;
        }
        m_offset = data["offset"].toInt();

        rebuildStatusTabs();
        rebuildMarketplaceBar();
        rebuildList();
        rebuildPager();
    });
}

// ── Sayfa gezinme şeridi ──
//
// NİÇİN SAYFALAMA: günde 500 sipariş gelen bir kurulumda bütün satırları
// tek yanıtta çekmek hem sorguyu hem arayüzü kilitliyor. Sayfalama
// VERİTABANI tarafında yapılıyor (limit/offset); masaüstü yalnız hangi
// sayfayı istediğini söylüyor.

void OrderPanel::buildPager(QVBoxLayout *lay)
{
    m_pager = new QWidget;
    m_pager->setObjectName("sayfaSeridi");
    m_pager->setStyleSheet(
        "QWidget#sayfaSeridi{background:#FFFFFF;border-top:1px solid #E3E8EF;}");

    auto *h = new QHBoxLayout(m_pager);
    h->setContentsMargins(16, 8, 16, 8);
    h->setSpacing(10);

    // Sayfa başına seçimi
    auto *boyLbl = new QLabel(QString::fromUtf8("Sayfa başına"));
    boyLbl->setStyleSheet("color:#607D8B;font-size:13px;font-weight:600;");
    h->addWidget(boyLbl);

    m_pageSizeBox = new QComboBox;
    m_pageSizeBox->addItems({"20", "50", "100"});
    m_pageSizeBox->setCurrentText(QString::number(m_pageSize));
    m_pageSizeBox->setCursor(Qt::PointingHandCursor);
    m_pageSizeBox->setStyleSheet(
        "QComboBox{background:#F7F9FC;border:1px solid #CFD8DC;border-radius:6px;"
        "color:#1A2332;font-size:13px;font-weight:700;padding:4px 10px;min-width:64px;}"
        "QComboBox:hover{border-color:#80DEEA;}"
        "QComboBox::drop-down{border:none;width:18px;}"
        "QComboBox QAbstractItemView{background:#FFFFFF;border:1px solid #CFD8DC;"
        "selection-background-color:#E0F7FA;selection-color:#00838F;"
        "color:#1A2332;outline:none;}");
    connect(m_pageSizeBox, &QComboBox::currentTextChanged, this,
        [this](const QString &t) {
            const int boy = t.toInt();
            if (boy <= 0 || boy == m_pageSize) {
                return;
            }
            m_pageSize = boy;
            // Sayfa boyu değişince ilk sayfaya dönülüyor: 3. sayfanın
            // 20'likte başladığı satır 100'lükte başka bir satır.
            resetPage();
            loadPackages();
        });
    h->addWidget(m_pageSizeBox);

    h->addStretch(1);

    m_pageInfo = new QLabel;
    m_pageInfo->setStyleSheet("color:#455A64;font-size:13px;font-weight:700;");
    h->addWidget(m_pageInfo);

    h->addSpacing(8);

    auto gezinmeDugmesi = [](const QString &metin) {
        auto *b = new QPushButton(metin);
        b->setCursor(Qt::PointingHandCursor);
        b->setMinimumHeight(30);
        b->setStyleSheet(
            "QPushButton{background:#F7F9FC;border:1px solid #CFD8DC;"
            "border-radius:6px;color:#1A2332;font-size:13px;font-weight:700;"
            "padding:4px 14px;}"
            "QPushButton:hover:enabled{background:#E0F7FA;border-color:#80DEEA;"
            "color:#00838F;}"
            // Devre dışı hâli AÇIKÇA yazılıyor: yazılmazsa Qt metni
            // okunamayacak kadar soluklaştırıyor.
            "QPushButton:disabled{background:#FAFBFC;border-color:#ECEFF1;"
            "color:#B0BEC5;}");
        return b;
    };

    m_prevBtn = gezinmeDugmesi(QString::fromUtf8("‹ Önceki"));
    m_nextBtn = gezinmeDugmesi(QString::fromUtf8("Sonraki ›"));
    connect(m_prevBtn, &QPushButton::clicked, this, [this]() {
        gotoPage(m_offset / qMax(1, m_pageSize) - 1);
    });
    connect(m_nextBtn, &QPushButton::clicked, this, [this]() {
        gotoPage(m_offset / qMax(1, m_pageSize) + 1);
    });
    h->addWidget(m_prevBtn);
    h->addWidget(m_nextBtn);

    lay->addWidget(m_pager);
}

void OrderPanel::rebuildPager()
{
    if (!m_pager) {
        return;
    }

    const int boy    = qMax(1, m_pageSize);
    const int sayfa  = m_offset / boy;                  // sıfırdan başlıyor
    const int toplam = qMax(1, (m_total + boy - 1) / boy);

    if (m_total <= 0) {
        m_pageInfo->setText(QString::fromUtf8("Kayıt yok"));
    } else {
        const int ilk = m_offset + 1;
        int son = m_offset + m_packages.size();
        if (son > m_total) {
            son = m_total;
        }
        m_pageInfo->setText(QString::fromUtf8("%1–%2 / %3  ·  Sayfa %4/%5")
            .arg(ilk).arg(son).arg(m_total).arg(sayfa + 1).arg(toplam));
    }

    m_prevBtn->setEnabled(sayfa > 0);
    m_nextBtn->setEnabled(sayfa + 1 < toplam);

    // Şerit tek sayfalık listede de duruyor: sayfa başına seçimi orada.
    // Gizlenirse kullanıcı 100'e çıkarıp daha fazla göremez.
    if (m_pageSizeBox->currentText() != QString::number(m_pageSize)) {
        QSignalBlocker blok(m_pageSizeBox);
        m_pageSizeBox->setCurrentText(QString::number(m_pageSize));
    }
}

void OrderPanel::gotoPage(int sayfa)
{
    const int boy    = qMax(1, m_pageSize);
    const int toplam = qMax(1, (m_total + boy - 1) / boy);
    if (sayfa < 0 || sayfa >= toplam) {
        return; // sınır dışı: düğme zaten kapalı, çifte koruma
    }

    m_offset = sayfa * boy;
    // SEÇİM TEMİZLENİYOR: seçili satırlar artık ekranda değil. Temizlenmezse
    // "Toplu Paketi Hazırla" görünmeyen satırlara uygulanır ve kullanıcı ne
    // yaptığını göremez.
    m_selected.clear();
    selectionChanged();
    loadPackages();
}

void OrderPanel::resetPage()
{
    m_offset = 0;
    m_selected.clear();
    selectionChanged();
}

void OrderPanel::loadPendingCount()
{
    m_api->pendingShipmentCount([this, kendim = QPointer<OrderPanel>(this)](bool ok, int count) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            return;
        }
        m_pendingLabel->setText(QString::fromUtf8("Gönderilmeyi Bekleyen : ") +
            QString("<b style='color:#E65100;'>%1</b>").arg(count));
    });
}

// loadCapabilities, pazaryeri beyanlarını panele girer girmez okur.
//
// Beyan yalnız Panel Bilgi Tablosu açıldığında okunsaydı, kullanıcı tabloyu
// hiç açmadan "Paketi Hazırla" dediğinde pazaryerine bildirim yapılacağı
// hâlde onay kutusu çıkmazdı.
void OrderPanel::loadCapabilities()
{
    m_api->listMarketplaceCapabilities([this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray caps) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (ok) {
            m_capabilities = caps;
        }
    });
}

// buildQuery, seçimleri ve süzgeci sorgu dizesine çevirir.
QString OrderPanel::buildQuery() const
{
    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerID);
    if (!m_marketplace.isEmpty()) {
        q.addQueryItem("marketplace", m_marketplace);
    }
    if (!m_status.isEmpty()) {
        q.addQueryItem("status", m_status);
    }
    for (auto it = m_filter.constBegin(); it != m_filter.constEnd(); ++it) {
        if (it.key() == "label") {
            continue; // etiket henüz çalışmıyor
        }
        if (!it.value().isEmpty()) {
            q.addQueryItem(it.key(), it.value());
        }
    }

    // Sayfalama VERİTABANI tarafında yapılıyor; istemci yalnız hangi
    // sayfayı istediğini söylüyor.
    q.addQueryItem("limit", QString::number(m_pageSize));
    q.addQueryItem("offset", QString::number(m_offset));

    return "?" + q.toString(QUrl::FullyEncoded);
}

// ── Satıcı sekmeleri ──
//
// Dinamik: bağlantısı olan iş ortakları. İlk sıra firmanın kendisi.

void OrderPanel::rebuildSellerTabs()
{
    auto *lay = qobject_cast<QHBoxLayout *>(m_sellerTabs->layout());
    while (QLayoutItem *item = lay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->deleteLater();
        }
        delete item;
    }

    for (const auto &v : m_sellers) {
        const auto s = v.toObject();
        const QString id = s["id"].toString();
        const bool secili = (id == m_sellerID);

        auto *btn = new QPushButton(s["name"].toString());
        btn->setCursor(Qt::PointingHandCursor);
        btn->setMinimumHeight(34);
        btn->setStyleSheet(secili
            ? "QPushButton{background:#E0F7FA;border:1px solid #80DEEA;"
              "border-radius:8px;color:#00838F;font-size:14px;"
              "font-weight:800;padding:6px 18px;}"
            : "QPushButton{background:transparent;border:1px solid transparent;"
              "border-radius:8px;color:#455A64;font-size:14px;"
              "font-weight:700;padding:6px 18px;}"
              "QPushButton:hover{background:#F0F3F6;color:#1A2332;}");
        if (s["is_owner"].toBool()) {
            btn->setToolTip(QString::fromUtf8("Firmanızın kendi hesabı"));
        }

        connect(btn, &QPushButton::clicked, this, [this, id]() {
            if (m_sellerID == id) {
                return;
            }
            m_sellerID = id;
            resetPage();
            rebuildSellerTabs();
            loadPackages();
        });
        lay->addWidget(btn);
    }
}

// ── Pazaryeri sütunu ──
//
// Dinamik: bağlantısı kurulmuş pazaryerleri. Sayılar pazaryeri süzgeci yok
// sayılarak hesaplanıyor; Trendyol seçiliyken Hepsiburada'nın sayısı da
// görünüyor.

void OrderPanel::rebuildMarketplaceBar()
{
    auto *lay = qobject_cast<QVBoxLayout *>(m_marketplaceBar->layout());
    while (QLayoutItem *item = lay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->deleteLater();
        }
        delete item;
    }

    auto ekle = [&](const QString &key, const QString &label, int count) {
        const bool secili = (key == m_marketplace);

        auto *btn = new QPushButton;
        btn->setCursor(Qt::PointingHandCursor);
        btn->setFixedHeight(44);
        btn->setStyleSheet(secili
            ? "QPushButton{background:#E0F7FA;border:1px solid #4DD0E1;"
              "border-radius:10px;}"
            : "QPushButton{background:#FFFFFF;border:1px solid #E4EAF0;"
              "border-radius:10px;}"
              "QPushButton:hover{background:#F2F6F9;border:1px solid #CFD8DC;}");

        auto *h = new QHBoxLayout(btn);
        h->setContentsMargins(12, 0, 10, 0);
        h->setSpacing(8);

        auto *name = new QLabel(label);
        name->setAttribute(Qt::WA_TransparentForMouseEvents);
        name->setStyleSheet(secili
            ? "background:transparent;border:none;color:#00838F;"
              "font-size:13px;font-weight:700;"
            : "background:transparent;border:none;color:#546E7A;"
              "font-size:13px;font-weight:600;");
        h->addWidget(name);
        h->addStretch();

        // Sayı rozeti küçük bir daire: büyük kutu pazaryeri adının önüne
        // geçiyordu. Üç haneli sayıda daire hafifçe uzuyor, yuvarlaklığını
        // koruyor.
        auto *badge = new QLabel(QString::number(count));
        badge->setAttribute(Qt::WA_TransparentForMouseEvents);
        badge->setAlignment(Qt::AlignCenter);
        badge->setFixedHeight(20);
        badge->setMinimumWidth(20);
        badge->setStyleSheet(count > 0
            ? "background:#00BCD4;color:white;border:none;border-radius:10px;"
              "padding:0 5px;font-size:11px;font-weight:700;"
            : "background:#ECEFF1;color:#B0BEC5;border:none;border-radius:10px;"
              "padding:0 5px;font-size:11px;font-weight:600;");
        h->addWidget(badge);
        connect(btn, &QPushButton::clicked, this, [this, key]() {
            if (m_marketplace == key) {
                return;
            }
            m_marketplace = key;
            resetPage();
            loadPackages();
        });
        lay->addWidget(btn);
    };

    int toplam = 0;
    for (const auto &v : m_marketplaceCounts) {
        toplam += v.toObject()["count"].toInt();
    }
    ekle(QString(), QString::fromUtf8("Tümü"), toplam);

    // Seçili satıcının bağlantısı olan pazaryerleri. Listede olmayan bir
    // pazaryeri sütunda da görünmüyor.
    QJsonArray mps;
    for (const auto &v : m_sellers) {
        const auto s = v.toObject();
        if (s["id"].toString() == m_sellerID) {
            mps = s["marketplaces"].toArray();
            break;
        }
    }

    QMap<QString, int> sayilar;
    for (const auto &v : m_marketplaceCounts) {
        const auto c = v.toObject();
        sayilar[c["marketplace"].toString()] = c["count"].toInt();
    }

    for (const auto &v : mps) {
        const QString key = v.toString();
        ekle(key, marketplaceLabel(key), sayilar.value(key));
    }
}

// ── Statü satırı ──

void OrderPanel::rebuildStatusTabs()
{
    auto *lay = qobject_cast<QHBoxLayout *>(m_statusTabs->layout());
    while (QLayoutItem *item = lay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->deleteLater();
        }
        delete item;
    }

    // Sekme SIRASI SUNUCUDAN geliyor; arayüz kendi listesini tutmuyor.
    for (const auto &v : m_statusCounts) {
        const auto c = v.toObject();
        const QString key = c["status"].toString();
        const int count = c["count"].toInt();
        const auto style = statusStyle(key);
        const bool secili = (key == m_status);

        auto *btn = new QPushButton(QString("%1   %2")
            .arg(QString::fromUtf8(style.label)).arg(count));
        btn->setCursor(Qt::PointingHandCursor);
        btn->setMinimumHeight(38);
        btn->setStyleSheet(QString(
            "QPushButton{%1border:none;border-radius:19px;"
            "padding:0 20px;font-size:13px;font-weight:700;}")
            .arg(QString::fromUtf8(secili ? style.active : style.idle)));

        connect(btn, &QPushButton::clicked, this, [this, key]() {
            if (m_status == key) {
                return;
            }
            m_status = key;
            resetPage(); // sekme değişince ilk sayfa ve seçim temizliği
            loadPackages();
        });
        lay->addWidget(btn);
    }
}

// ── Liste ──

void OrderPanel::rebuildList()
{
    auto *lay = qobject_cast<QVBoxLayout *>(m_listHost->layout());
    while (QLayoutItem *item = lay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->deleteLater();
        }
        delete item;
    }

    if (m_packages.isEmpty()) {
        m_emptyLabel = new QLabel(QString::fromUtf8("Bu sekmede sipariş yok."));
        m_emptyLabel->setAlignment(Qt::AlignCenter);
        m_emptyLabel->setStyleSheet("color:#90A4AE;font-size:14px;padding:60px;"
                                    "background:transparent;border:none;");
        lay->addWidget(m_emptyLabel);
        lay->addStretch();
        selectionChanged();
        return;
    }

    for (const auto &v : m_packages) {
        lay->addWidget(buildRow(v.toObject()));
    }
    lay->addStretch();
    selectionChanged();
}

// buildRow, bir PAKETİ satır olarak çizer.
//
// Bölünmüş siparişin her paketi kendi satırını ve kendi durumunu taşıyor;
// "satır = paket" kuralı burada görünür hâle geliyor.
//
// ÇERÇEVE YALNIZ KARTIN KENDİSİNDE. Biçim "QWidget#siparisSatiri" ile
// adlandırılmış kartı hedefliyor; adsız bir "QWidget{border:...}" yazılsaydı
// Qt bunu bütün alt widget'lara da uygular ve her değerin etrafında kutu
// çıkardı. Sütunlar kutuyla değil, aralarındaki ince çizgiyle ayrılıyor.
QWidget *OrderPanel::buildRow(const QJsonObject &pkg)
{
    const QString id = pkg["id"].toString();

    auto *card = new QWidget;
    card->setObjectName("siparisSatiri");
    card->setAttribute(Qt::WA_StyledBackground, true);

    // YÜKSEKLİK İÇERİĞE SABİT.
    //
    // Varsayılan bırakılırsa kart boş alanı yutuyordu: sütun ayraçları
    // "dikey olarak genişle" diye işaretli ve Qt, düzeni genişleyen bir
    // çocuk taşıyan widget'ı da genişleyen sayıyor. Listede tek satır
    // kalınca o satır bütün ekranı kaplıyor, çok satırda ise yer olmadığı
    // için fark edilmiyordu — kullanıcının "1 tane sipariş olunca mı
    // oluyor" sorusunun cevabı bu.
    card->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);

    card->setStyleSheet(
        "QWidget#siparisSatiri{background:#FFFFFF;border:1px solid #E4EAF0;"
        "border-radius:10px;}");

    auto *h = new QHBoxLayout(card);
    h->setContentsMargins(0, 0, 0, 0);
    h->setSpacing(0);

    // hucre, bir sütunun kabı. Genişlik sıfırsa esnek (ürün sütunu).
    auto hucre = [&](int width, int stretch) -> QVBoxLayout * {
        auto *cell = new QWidget;
        cell->setStyleSheet("background:transparent;");
        if (width > 0) {
            cell->setFixedWidth(width);
        }
        auto *v = new QVBoxLayout(cell);
        v->setContentsMargins(kCellPad, 7, kCellPad, 7);
        v->setSpacing(4);
        h->addWidget(cell, stretch);
        return v;
    };

    const char *kMetin = "background:transparent;border:none;";

    // 1 · Seçim
    {
        auto *v = hucre(kWSelect, 0);
        auto *check = tikKutusu(m_selected.contains(id));
        connect(check, &QPushButton::toggled, this, [this, id](bool on) {
            if (on) {
                if (!m_selected.contains(id)) {
                    m_selected.append(id);
                }
            } else {
                m_selected.removeAll(id);
            }
            selectionChanged();
        });
        v->addWidget(check);
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());

    // 2 · Müşteri ismi
    {
        auto *v = hucre(kWCustomer, 0);

        auto *name = new QLabel(pkg["customer_name"].toString());
        name->setWordWrap(true);
        name->setStyleSheet(QString("font-size:13px;font-weight:700;"
                                    "color:#1A2332;%1").arg(kMetin));
        v->addWidget(name);

        const QString sehir = pkg["customer_city"].toString();
        if (!sehir.isEmpty()) {
            auto *city = new QLabel(sehir);
            city->setWordWrap(true);
            city->setStyleSheet(QString("font-size:12px;color:#90A4AE;%1").arg(kMetin));
            v->addWidget(city);
        }
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());

    // 3 · Ürün adı — paketin BÜTÜN kalemleri, adetleri ve TUTARLARIYLA
    //
    // Fiyatın ayrı sütunu yok: tutar kaleme ait bir bilgi ve bir pakette kaç
    // kalem olduğu satırdan satıra değişiyor. Ayrı sütunda tutarlar ürün
    // adlarıyla hizalanmıyordu. Birden çok kalem varsa en altta paketin
    // toplamı duruyor.
    {
        auto *v = hucre(0, 1);
        const QJsonArray lines = pkg["lines"].toArray();

        for (const auto &lv : lines) {
            const auto l = lv.toObject();

            auto *row = new QWidget;
            row->setStyleSheet("background:transparent;");
            auto *rh = new QHBoxLayout(row);
            rh->setContentsMargins(0, 0, 0, 0);
            rh->setSpacing(8);

            auto *qty = new QLabel(QString::number(l["quantity"].toInt()));
            qty->setFixedSize(22, 22);
            qty->setAlignment(Qt::AlignCenter);
            qty->setStyleSheet(
                "background:#00BCD4;color:white;border:none;border-radius:11px;"
                "font-size:11px;font-weight:700;");
            rh->addWidget(qty, 0, Qt::AlignTop);

            auto *kalem = new QWidget;
            kalem->setStyleSheet("background:transparent;");
            auto *kv = new QVBoxLayout(kalem);
            kv->setContentsMargins(0, 0, 0, 0);
            kv->setSpacing(2);

            auto *nm = new QLabel(l["product_name"].toString());
            nm->setWordWrap(true);
            nm->setStyleSheet(QString("font-size:13px;color:#1A2332;%1").arg(kMetin));
            kv->addWidget(nm);

            auto *pr = new QLabel(kurus(
                static_cast<qint64>(l["total"].toDouble()),
                l["currency"].toString()));
            pr->setStyleSheet(QString("font-size:12px;font-weight:700;"
                                      "color:#2E7D32;%1").arg(kMetin));
            kv->addWidget(pr);

            rh->addWidget(kalem, 1);
            v->addWidget(row);
        }

        if (lines.size() > 1) {
            auto *sep = new QLabel;
            sep->setFixedHeight(1);
            sep->setStyleSheet("background:#EDF1F5;border:none;");
            v->addWidget(sep);

            auto *total = new QLabel(QString::fromUtf8("Toplam Tutar: ") +
                kurus(static_cast<qint64>(pkg["total"].toDouble()), "TRY"));
            total->setStyleSheet(QString("font-size:13px;font-weight:700;"
                                         "color:#1A2332;%1").arg(kMetin));
            v->addWidget(total);
        }
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());

    // 4 · Kargo firması
    {
        auto *v = hucre(kWCargo, 0);

        const QString carrier = pkg["cargo_carrier"].toString();
        auto *c = new QLabel(carrier.isEmpty() ? QString::fromUtf8("—") : carrier);
        c->setWordWrap(true);
        c->setStyleSheet(QString("font-size:13px;color:#1A2332;%1").arg(kMetin));
        v->addWidget(c);

        const QString track = pkg["tracking_no"].toString();
        if (!track.isEmpty()) {
            auto *t = new QLabel(track);
            t->setWordWrap(true);
            t->setStyleSheet(QString("font-size:11px;color:#90A4AE;%1").arg(kMetin));
            v->addWidget(t);
        }
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());

    // 5 · Sipariş bilgileri — sipariş no, tarih, paket no, SKU, kalan süre
    {
        auto *v = hucre(kWInfo, 0);
        v->setSpacing(3);

        auto satir = [&](const QString &etiket, const QString &deger,
                         const QString &renk = "#546E7A") {
            auto *l = new QLabel(QString("<span style='color:#B0BEC5;'>%1</span> "
                                         "<span style='color:%2;'>%3</span>")
                .arg(etiket).arg(renk).arg(deger.isEmpty()
                    ? QString::fromUtf8("—") : deger));
            l->setWordWrap(true);
            l->setStyleSheet(QString("font-size:11px;%1").arg(kMetin));
            v->addWidget(l);
        };

        satir(QString::fromUtf8("Sipariş No:"), pkg["marketplace_order_no"].toString());
        satir(QString::fromUtf8("Tarih:"), yerelZaman(pkg["ordered_at"].toString()));
        satir(QString::fromUtf8("Paket No:"), pkg["marketplace_package_id"].toString());

        const QJsonArray lines = pkg["lines"].toArray();
        if (!lines.isEmpty()) {
            satir("SKU:", lines.first().toObject()["sku"].toString());
        }

        const bool overdue = pkg["overdue"].toBool();
        const QString kalan = kalanSure(pkg["dispatch_deadline"].toString(), overdue);
        if (!kalan.isEmpty()) {
            satir(QString::fromUtf8("Kalan Süre:"), kalan,
                  overdue ? "#C62828" : "#2E7D32");
        }

        // İADE CEVAP SÜRESİ. Süresi dolan talebi pazaryeri kendiliğinden
        // kabul ediyor (Trendyol: 48 saat); bu bir bildirim değil, işleyen
        // bir saat.
        //
        // Süre bildirmeyen pazaryerinde alan boş geliyor ve satır hiç
        // çizilmiyor — boş alanı "süresi geçmiş" diye göstermek yanlış
        // bilgi olurdu.
        const bool iadeGecti = pkg["claim_overdue"].toBool();
        const QString iadeKalan =
            kalanSure(pkg["claim_deadline"].toString(), iadeGecti);
        if (!iadeKalan.isEmpty()) {
            satir(QString::fromUtf8("İade Cevap Süresi:"), iadeKalan,
                  iadeGecti ? "#C62828" : "#E65100");
        }
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());

    // 6 · Pazaryeri durumu — TEK sütun: pazaryerinin adı, altında o
    //     pazaryerindeki durumu.
    //
    // İkisi ayrı sütun olamaz çünkü durum tek başına anlamsız: "Paketlenecek"
    // yalnız Hepsiburada'nın sözlüğünde var. Sözlük sunucudan geliyor.
    // Bizim lokal durumumuz zaten üstteki statü satırında; iki durum yan yana
    // yaşıyor, biri diğerine çevrilmiyor.
    {
        auto *v = hucre(kWMarket, 0);
        v->setSpacing(6);

        auto *mp = new QLabel(marketplaceLabel(pkg["marketplace"].toString()));
        mp->setAlignment(Qt::AlignCenter);
        mp->setWordWrap(true);
        mp->setStyleSheet(
            "background:#FFF3E0;color:#E65100;border:none;border-radius:6px;"
            "padding:5px 8px;font-size:12px;font-weight:700;");
        v->addWidget(mp);

        const QString durum = kanalDurumu(pkg);
        auto *st = new QLabel(durum.isEmpty() ? QString::fromUtf8("—") : durum);
        st->setAlignment(Qt::AlignCenter);
        st->setWordWrap(true);
        st->setToolTip(QString::fromUtf8(
            "Pazaryerinin kendi durumu. Bizim durumumuzdan ayrıdır ve onunla "
            "yan yana yaşar."));
        st->setStyleSheet(
            "background:#E8F1FD;color:#1565C0;border:none;border-radius:6px;"
            "padding:5px 8px;font-size:11px;font-weight:600;");
        v->addWidget(st);
        v->addStretch();
    }
    h->addWidget(dikeyCizgi());
    // 7 · İşlemler
    //
    // HANGİ DÜĞMENİN GÖRÜNECEĞİNE SUNUCU KARAR VERİYOR. can_prepare,
    // can_unpack ve can_label pazaryerinin yetenek beyanından geliyor;
    // burada pazaryeri adı geçen hiçbir koşul yok.
    {
        auto *v = hucre(kWActions, 0);
        v->setSpacing(6);

        if (pkg["can_prepare"].toBool()) {
            auto *b = new QPushButton(QString::fromUtf8("Paketi Hazırla"));
            b->setStyleSheet(kPrimaryBtn);
            b->setCursor(Qt::PointingHandCursor);
            connect(b, &QPushButton::clicked, this, [this, id]() {
                preparePackage(id);
            });
            v->addWidget(b);
        }

        if (pkg["can_unpack"].toBool()) {
            auto *b = new QPushButton(QString::fromUtf8("Paketi Boz"));
            b->setStyleSheet(kDangerBtn);
            b->setCursor(Qt::PointingHandCursor);
            connect(b, &QPushButton::clicked, this, [this, id]() {
                unpackPackage(id);
            });
            v->addWidget(b);
        }

        auto *detail = new QPushButton(QString::fromUtf8("Sipariş Detayları"));
        detail->setStyleSheet(kGhostBtn);
        detail->setCursor(Qt::PointingHandCursor);
        connect(detail, &QPushButton::clicked, this, [this, pkg]() {
            showDetail(pkg);
        });
        v->addWidget(detail);

        // KARARI SUNUCU VERİYOR. can_change_carrier, pazaryerinin
        // beyanı ile paketin yerel durumuna birlikte bakıyor; burada
        // pazaryeri adı geçen koşul yazılmıyor.
        if (pkg["can_change_carrier"].toBool()) {
            auto *cargo = new QPushButton(
                QString::fromUtf8("Kargo Firmasını Değiştir"));
            cargo->setStyleSheet(kGhostBtn);
            cargo->setCursor(Qt::PointingHandCursor);
            connect(cargo, &QPushButton::clicked, this,
                    [this, id]() { changeCarrier(id); });
            v->addWidget(cargo);
        }
        v->addStretch();
    }

    return card;
}

// rebuildBulkMenu, toplu işlem menüsünü SEÇİME GÖRE kurar.
//
// Menüde ne çıkacağına sunucunun satır başına verdiği izinler karar veriyor
// (can_prepare / can_unpack). Yeni sekmesindeki seçimde "Toplu Paket
// Hazırla", gönderime hazır sekmesindeki seçimde "Toplu Paketi Boz" çıkıyor;
// burada lokal durum adı ya da pazaryeri adı geçen bir koşul yok.
void OrderPanel::rebuildBulkMenu()
{
    int hazirlanabilir = 0;
    int bozulabilir = 0;
    for (const QString &id : m_selected) {
        const QJsonObject p = paketBul(id);
        if (p["can_prepare"].toBool()) {
            hazirlanabilir++;
        }
        if (p["can_unpack"].toBool()) {
            bozulabilir++;
        }
    }

    auto *menu = new QMenu(m_bulkBtn);
    menu->setStyleSheet(kMenu);

    // Yuvarlatılmış köşelerin arkasında beyaz bir kare kalmasın.
    menu->setWindowFlags(menu->windowFlags() |
                         Qt::FramelessWindowHint | Qt::NoDropShadowWindowHint);
    menu->setAttribute(Qt::WA_TranslucentBackground);

    if (hazirlanabilir > 0) {
        auto *a = menu->addAction(QString::fromUtf8("📦  Toplu Paket Hazırla  (%1)")
            .arg(hazirlanabilir));
        connect(a, &QAction::triggered, this, &OrderPanel::prepareSelected);
    }
    if (bozulabilir > 0) {
        auto *a = menu->addAction(QString::fromUtf8("↩  Toplu Paketi Boz  (%1)")
            .arg(bozulabilir));
        connect(a, &QAction::triggered, this, &OrderPanel::unpackSelected);
    }
    if (hazirlanabilir == 0 && bozulabilir == 0) {
        auto *a = menu->addAction(QString::fromUtf8(
            "Seçili paketlere uygulanacak işlem yok"));
        a->setEnabled(false);
    }

    menu->addSeparator();

    // Toplu kargo firması değiştirme.
    //
    // Seçimde birden çok pazaryeri varsa her biri için AYRI seçim
    // sunuluyor: kodlar pazaryerine göre değişiyor.
    auto *cargoAct = menu->addAction(
        QString::fromUtf8("🚚  Kargo Firmasını Değiştir"));
    cargoAct->setEnabled(!m_selected.isEmpty());
    if (m_selected.isEmpty()) {
        cargoAct->setToolTip(QString::fromUtf8("Önce paket seçin."));
    }
    connect(cargoAct, &QAction::triggered, this,
            [this]() { changeCarrierBulk(); });

    auto *labelAct = menu->addAction(
        QString::fromUtf8("🖨  Toplu Kargo Etiketi Yazdır"));
    labelAct->setEnabled(false);
    labelAct->setToolTip(QString::fromUtf8(
        "Kargo etiketi yazdırma henüz hazırlanmadı."));

    QMenu *eski = m_bulkBtn->menu();
    m_bulkBtn->setMenu(menu);
    if (eski) {
        eski->deleteLater();
    }
}

void OrderPanel::selectionChanged()
{
    const int n = m_selected.size();
    m_bulkBtn->setEnabled(n > 0);
    m_bulkBtn->setText(n > 0
        ? QString::fromUtf8("Toplu İşlemler  (%1)  ▾").arg(n)
        : QString::fromUtf8("Toplu İşlemler  ▾"));
    rebuildBulkMenu();
    if (m_selectAll) {
        const bool hepsi = !m_packages.isEmpty() && n == m_packages.size();
        QSignalBlocker blok(m_selectAll);
        m_selectAll->setText(hepsi ? QString::fromUtf8("✓") : QString());
        m_selectAll->setChecked(hepsi);
    }

    if (n > 0) {
        m_countLabel->setText(QString::fromUtf8("%1 sipariş seçili").arg(n));
    } else if (!m_packages.isEmpty()) {
        m_countLabel->setText(QString::fromUtf8("%1 sipariş").arg(m_packages.size()));
    } else {
        m_countLabel->clear();
    }
}

// ── İşlemler ──

// prepareWarning, o pazaryerinin yetenek beyanındaki ek uyarıyı verir.
//
// Pazarama'da hazırlanıp kargoya verilmeyen sipariş otomatik iadeye gidiyor
// ve satıcı puanı düşüyor; uyarı metni sunucudan geliyor.
static QString prepareWarning(const QJsonArray &caps, const QString &mp)
{
    for (const auto &v : caps) {
        const auto c = v.toObject();
        if (c["marketplace"].toString() == mp) {
            return c["prepare_warning"].toString();
        }
    }
    return QString();
}

static bool unpackLosesCode(const QJsonArray &caps, const QString &mp)
{
    for (const auto &v : caps) {
        const auto c = v.toObject();
        if (c["marketplace"].toString() == mp) {
            return c["unpack_loses_cargo_code"].toBool();
        }
    }
    return false;
}

// paketBul, listedeki paketi kimliğinden bulur. Onay kutusunun çıkıp
// çıkmayacağına paketin kendi alanları karar veriyor.
QJsonObject OrderPanel::paketBul(const QString &packageID) const
{
    for (const auto &v : m_packages) {
        const auto p = v.toObject();
        if (p["id"].toString() == packageID) {
            return p;
        }
    }
    return QJsonObject();
}

// marketplaceOf, paketin pazaryerini listeden bulur.
QString OrderPanel::marketplaceOf(const QString &packageID) const
{
    return paketBul(packageID)["marketplace"].toString();
}

void OrderPanel::preparePackage(const QString &id)
{
    const QJsonObject pkg = paketBul(id);
    const QString mp = pkg["marketplace"].toString();

    // ONAY YALNIZ PAZARYERİNDE BİR ŞEY DEĞİŞECEKSE.
    //
    // Karar sunucunun: prepare_notifies, o paket için hazırlık bildiriminin
    // gerçekten gidip gitmeyeceğini söylüyor. Pazaryeri paketi zaten
    // hazırlamışsa bildirim gitmiyor ve kullanıcıya olmayacak bir
    // değişiklik için onay sorulmuyor — işlem Trendyol'daki gibi doğrudan
    // yapılıyor. Burada pazaryeri adı geçen bir koşul yok.
    if (pkg["prepare_notifies"].toBool()) {
        QString metin = QString::fromUtf8(
            "Bu işlem %1 tarafındaki sipariş durumunu da "
            "\"gönderime hazır\"a çekecek.").arg(marketplaceLabel(mp));

        const QString ek = prepareWarning(m_capabilities, mp);
        if (!ek.isEmpty()) {
            metin += "\n\n" + ek;
        }

        if (!uyari(this, QString::fromUtf8("Paketi Hazırla"), metin,
                   QString::fromUtf8("Onayla ve Hazırla"), false)) {
            return;
        }
    }

    m_api->preparePackage(id, m_sellerID,
        [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonObject, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Paket hazırlanamadı"),
                  err.isEmpty()
                      ? QString::fromUtf8("Paket hazırlanamadı.") : err,
                  QString(), true);
            return;
        }
        m_selected.clear();
        loadPackages();
        loadPendingCount();
    });
}

void OrderPanel::unpackPackage(const QString &id)
{
    const QJsonObject pkg = paketBul(id);
    const QString mp = pkg["marketplace"].toString();

    QString metin = QString::fromUtf8(
        "Gönderime hazır olan bu paketi bozmak istiyor musunuz?");

    // Bozma pazaryerine de gidiyorsa kullanıcı bunu bilmeli; yalnız bizim
    // defterimizde kalacaksa fazladan uyarıya gerek yok.
    if (pkg["unpack_notifies"].toBool()) {
        metin += QString::fromUtf8(
            "\n\nPaket %1 tarafında da bozulacak.").arg(marketplaceLabel(mp));
        if (unpackLosesCode(m_capabilities, mp)) {
            metin += QString::fromUtf8(
                " Kargo kodu kaybolacak ve basılmış etiket geçersiz kalacak; "
                "paketi yeniden hazırlamanız gerekir.");
        }
    }

    if (!uyari(this, QString::fromUtf8("Paketi Boz"), metin,
               QString::fromUtf8("Evet, Paketi Boz"), true)) {
        return;
    }

    m_api->unpackPackage(id, m_sellerID,
        [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonObject, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Paket bozulamadı"),
                  err.isEmpty()
                      ? QString::fromUtf8("Paket bozulamadı.") : err,
                  QString(), true);
            return;
        }
        m_selected.clear();
        loadPackages();
        loadPendingCount();
    });
}
// prepareSelected, seçili paketleri toplu hazırlar.
//
// Seçimde bildirim gerektiren pazaryeri varsa TEK bir onay isteminde
// bildiriliyor; her paket için ayrı ayrı sorulmuyor.
void OrderPanel::prepareSelected()
{
    if (m_selected.isEmpty()) {
        return;
    }

    QStringList bildirimliler;
    QStringList uyarilar;
    for (const QString &id : m_selected) {
        const QJsonObject pkg = paketBul(id);
        if (!pkg["prepare_notifies"].toBool()) {
            continue; // pazaryerinde değişecek bir şey yok
        }
        const QString mp = pkg["marketplace"].toString();
        const QString ad = marketplaceLabel(mp);
        if (!bildirimliler.contains(ad)) {
            bildirimliler.append(ad);
            const QString ek = prepareWarning(m_capabilities, mp);
            if (!ek.isEmpty()) {
                uyarilar.append(ek);
            }
        }
    }
    if (!bildirimliler.isEmpty()) {
        QString metin = QString::fromUtf8(
            "Seçili paketlerden bazıları şu pazaryerlerinde de "
            "\"gönderime hazır\"a çekilecek:\n\n  %1")
            .arg(bildirimliler.join(", "));
        for (const QString &u : uyarilar) {
            metin += "\n\n" + u;
        }
        metin += QString::fromUtf8("\n\nOnaylıyor musunuz?");

        if (!uyari(this, QString::fromUtf8("Toplu Paket Hazırla"), metin,
                   QString::fromUtf8("Onayla ve Hazırla"), false)) {
            return;
        }
    }

    m_api->preparePackages(m_sellerID, m_selected,
        [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray results, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Toplu işlem yapılamadı"),
                  err.isEmpty()
                      ? QString::fromUtf8("Toplu işlem yapılamadı.") : err,
                  QString(), true);
            return;
        }

        // Biri başarısız olduysa kullanıcı hangilerinin olmadığını görmeli.
        QStringList hatalar;
        int basarili = 0;
        for (const auto &v : results) {
            const auto r = v.toObject();
            if (r["ok"].toBool()) {
                basarili++;
            } else {
                hatalar.append(r["message"].toString());
            }
        }

        m_selected.clear();
        loadPackages();
        loadPendingCount();

        if (!hatalar.isEmpty()) {
            uyari(this, QString::fromUtf8("Bazı paketler hazırlanamadı"),
                  QString::fromUtf8("%1 paket hazırlandı, %2 paket "
                      "hazırlanamadı.\n\n%3").arg(basarili).arg(hatalar.size())
                      .arg(hatalar.join("\n")),
                  QString(), true);
        }
    });
}

// unpackSelected, seçili paketleri toplu bozar.
//
// Hazırlamanın aynadaki eşi. Onay HER ZAMAN soruluyor: bozma geri alma
// işlemidir ve bazı pazaryerlerinde kargo kodunu geçersizleştiriyor.
void OrderPanel::unpackSelected()
{
    QStringList bozulacaklar;
    QStringList bildirimliler;
    bool kodKaybi = false;

    for (const QString &id : m_selected) {
        const QJsonObject pkg = paketBul(id);
        if (!pkg["can_unpack"].toBool()) {
            continue;
        }
        bozulacaklar.append(id);

        if (pkg["unpack_notifies"].toBool()) {
            const QString mp = pkg["marketplace"].toString();
            const QString ad = marketplaceLabel(mp);
            if (!bildirimliler.contains(ad)) {
                bildirimliler.append(ad);
            }
            if (unpackLosesCode(m_capabilities, mp)) {
                kodKaybi = true;
            }
        }
    }
    if (bozulacaklar.isEmpty()) {
        return;
    }

    QString metin = QString::fromUtf8("%1 paket bozulacak ve Yeni durumuna "
        "geri dönecek.").arg(bozulacaklar.size());
    if (!bildirimliler.isEmpty()) {
        metin += QString::fromUtf8("\n\nBu paketler şu pazaryerlerinde de "
            "bozulacak:\n\n  %1").arg(bildirimliler.join(", "));
    }
    if (kodKaybi) {
        metin += QString::fromUtf8("\n\nKargo kodları kaybolacak ve basılmış "
            "etiketler geçersiz kalacak; paketleri yeniden hazırlamanız "
            "gerekir.");
    }

    if (!uyari(this, QString::fromUtf8("Toplu Paketi Boz"), metin,
               QString::fromUtf8("Evet, Paketleri Boz"), true)) {
        return;
    }

    m_api->unpackPackages(m_sellerID, bozulacaklar,
        [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray results, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Toplu işlem yapılamadı"),
                  err.isEmpty()
                      ? QString::fromUtf8("Toplu işlem yapılamadı.") : err,
                  QString(), true);
            return;
        }

        QStringList hatalar;
        int basarili = 0;
        for (const auto &v : results) {
            const auto r = v.toObject();
            if (r["ok"].toBool()) {
                basarili++;
            } else {
                hatalar.append(r["message"].toString());
            }
        }

        m_selected.clear();
        loadPackages();
        loadPendingCount();

        if (!hatalar.isEmpty()) {
            uyari(this, QString::fromUtf8("Bazı paketler bozulamadı"),
                  QString::fromUtf8("%1 paket bozuldu, %2 paket bozulamadı."
                      "\n\n%3").arg(basarili).arg(hatalar.size())
                      .arg(hatalar.join("\n")),
                  QString(), true);
        }
    });
}

// ── Sipariş ayrıntısı ──
//
// Sayfayı kaplamıyor: orta boy bir pencere olarak açılıyor, kapanınca liste
// olduğu gibi duruyor. Bölünmüş siparişte YALNIZ O PAKET gösteriliyor; aynı
// siparişin diğer paketleri karışmıyor.

void OrderPanel::showDetail(const QJsonObject &pkg)
{
    QDialog dlg(this);
    dlg.setWindowTitle(QString::fromUtf8("Sipariş %1")
        .arg(pkg["marketplace_order_no"].toString()));
    dlg.setModal(true);
    dlg.resize(820, 640);
    dlg.setStyleSheet("QDialog{background:#F5F7FA;}");

    auto *v = new QVBoxLayout(&dlg);
    v->setContentsMargins(24, 20, 24, 20);
    v->setSpacing(14);

    auto *title = new QLabel(QString::fromUtf8("Sipariş %1")
        .arg(pkg["marketplace_order_no"].toString()));
    title->setStyleSheet("font-size:18px;font-weight:700;color:#1A2332;"
                         "background:transparent;border:none;");
    v->addWidget(title);

    auto *scroll = new QScrollArea;
    scroll->setWidgetResizable(true);
    scroll->setFrameShape(QFrame::NoFrame);
    scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");
    scroll->viewport()->setStyleSheet("background:transparent;");

    auto *inner = new QWidget;
    inner->setStyleSheet("background:transparent;");
    auto *iv = new QVBoxLayout(inner);
    iv->setContentsMargins(0, 0, 0, 0);
    iv->setSpacing(14);

    // Bölüm kurucusu. Çerçeve yalnız kutunun kendisinde: adlandırılmış biçim
    // kullanılıyor ki alt alanların etrafında çizgi çıkmasın.
    auto bolum = [&](const QString &ad) -> QGridLayout * {
        auto *box = new QWidget;
        box->setObjectName("detayKutusu");
        box->setAttribute(Qt::WA_StyledBackground, true);
        box->setStyleSheet("QWidget#detayKutusu{background:#FFFFFF;"
                           "border:1px solid #E4EAF0;border-radius:10px;}");
        auto *bv = new QVBoxLayout(box);
        bv->setContentsMargins(18, 16, 18, 16);
        bv->setSpacing(12);

        auto *h = new QLabel(ad.toUpper());
        h->setStyleSheet("color:#90A4AE;font-size:11px;font-weight:700;"
                         "letter-spacing:0.5px;background:transparent;border:none;");
        bv->addWidget(h);

        auto *g = new QGridLayout;
        g->setHorizontalSpacing(24);
        g->setVerticalSpacing(10);
        bv->addLayout(g);

        iv->addWidget(box);
        return g;
    };

    auto alan = [](QGridLayout *g, int row, int col,
                   const QString &etiket, const QString &deger) {
        auto *w = new QWidget;
        w->setStyleSheet("background:transparent;");
        auto *wv = new QVBoxLayout(w);
        wv->setContentsMargins(0, 0, 0, 0);
        wv->setSpacing(3);

        auto *l = new QLabel(etiket);
        l->setStyleSheet("color:#90A4AE;font-size:11px;font-weight:600;"
                         "border:none;background:transparent;");
        wv->addWidget(l);

        auto *d = new QLabel(deger.isEmpty() ? QString::fromUtf8("—") : deger);
        d->setWordWrap(true);
        d->setTextInteractionFlags(Qt::TextSelectableByMouse);
        d->setStyleSheet("color:#1A2332;font-size:13px;font-weight:600;"
                         "border:none;background:transparent;");
        wv->addWidget(d);

        g->addWidget(w, row, col);
    };

    // Müşteri bilgileri
    {
        auto *g = bolum(QString::fromUtf8("Müşteri Bilgileri"));
        alan(g, 0, 0, QString::fromUtf8("Ad Soyad"), pkg["customer_name"].toString());
        alan(g, 0, 1, QString::fromUtf8("Şehir"), pkg["customer_city"].toString());
        alan(g, 0, 2, QString::fromUtf8("İlçe"), pkg["customer_district"].toString());
        alan(g, 1, 0, QString::fromUtf8("Açık Adres"),
             pkg["customer_address"].toString());
    }

    // Sipariş bilgileri
    {
        auto *g = bolum(QString::fromUtf8("Sipariş Bilgileri"));
        alan(g, 0, 0, QString::fromUtf8("Sipariş No"),
             pkg["marketplace_order_no"].toString());
        alan(g, 0, 1, QString::fromUtf8("Sipariş Tarihi"),
             yerelZaman(pkg["ordered_at"].toString()));
        alan(g, 0, 2, QString::fromUtf8("Pazaryeri"),
             marketplaceLabel(pkg["marketplace"].toString()));
        alan(g, 1, 0, QString::fromUtf8("Paket No"),
             pkg["marketplace_package_id"].toString());
        alan(g, 1, 1, QString::fromUtf8("Kargo Firması"),
             pkg["cargo_carrier"].toString());
        alan(g, 1, 2, QString::fromUtf8("Kargo Takip No"),
             pkg["tracking_no"].toString());
    }

    // Durum — iki durum yan yana
    {
        auto *g = bolum("Durum");
        const auto style = statusStyle(pkg["local_status"].toString());
        alan(g, 0, 0, QString::fromUtf8("Bizim Durumumuz"),
             QString::fromUtf8(style.label));
        alan(g, 0, 1, QString::fromUtf8("Pazaryeri Durumu"), kanalDurumu(pkg));

        const bool overdue = pkg["overdue"].toBool();
        alan(g, 0, 2, QString::fromUtf8("Kalan Süre"),
             kalanSure(pkg["dispatch_deadline"].toString(), overdue));
    }

    // Ürünler
    {
        auto *box = new QWidget;
        box->setObjectName("detayKutusu");
        box->setAttribute(Qt::WA_StyledBackground, true);
        box->setStyleSheet("QWidget#detayKutusu{background:#FFFFFF;"
                           "border:1px solid #E4EAF0;border-radius:10px;}");
        auto *bv = new QVBoxLayout(box);
        bv->setContentsMargins(18, 16, 18, 16);
        bv->setSpacing(10);

        auto *h = new QLabel(QString::fromUtf8("ÜRÜNLER"));
        h->setStyleSheet("color:#90A4AE;font-size:11px;font-weight:700;"
                         "letter-spacing:0.5px;border:none;background:transparent;");
        bv->addWidget(h);

        for (const auto &lv : pkg["lines"].toArray()) {
            const auto l = lv.toObject();

            auto *row = new QWidget;
            row->setStyleSheet("background:transparent;");
            auto *rh = new QHBoxLayout(row);
            rh->setContentsMargins(0, 0, 0, 0);
            rh->setSpacing(12);

            auto *nm = new QLabel(QString("%1 <span style='color:#90A4AE;'>"
                                          "(%2 / %3)</span>")
                .arg(l["product_name"].toString())
                .arg(l["barcode"].toString())
                .arg(l["sku"].toString()));
            nm->setWordWrap(true);
            nm->setStyleSheet("font-size:13px;color:#1A2332;"
                              "border:none;background:transparent;");
            rh->addWidget(nm, 1);

            auto *qty = new QLabel(QString::fromUtf8("%1 adet")
                .arg(l["quantity"].toInt()));
            qty->setStyleSheet("font-size:13px;color:#546E7A;"
                               "border:none;background:transparent;");
            rh->addWidget(qty);

            auto *pr = new QLabel(kurus(
                static_cast<qint64>(l["total"].toDouble()),
                l["currency"].toString()));
            pr->setFixedWidth(110);
            pr->setAlignment(Qt::AlignRight);
            pr->setStyleSheet("font-size:13px;font-weight:700;color:#2E7D32;"
                              "border:none;background:transparent;");
            rh->addWidget(pr);

            bv->addWidget(row);
        }

        auto *sep = new QLabel;
        sep->setFixedHeight(1);
        sep->setStyleSheet("background:#EDF1F5;border:none;");
        bv->addWidget(sep);

        auto *total = new QLabel(QString::fromUtf8("Toplam: ") +
            kurus(static_cast<qint64>(pkg["total"].toDouble()), "TRY"));
        total->setStyleSheet("font-size:15px;font-weight:700;color:#1A2332;"
                             "border:none;background:transparent;");
        bv->addWidget(total, 0, Qt::AlignRight);

        iv->addWidget(box);
    }

    iv->addStretch();
    scroll->setWidget(inner);
    v->addWidget(scroll, 1);

    auto *footer = new QHBoxLayout;
    footer->addStretch();
    auto *closeBtn = new QPushButton(QString::fromUtf8("Kapat"));
    closeBtn->setStyleSheet(kGhostBtn);
    closeBtn->setMinimumHeight(36);
    closeBtn->setCursor(Qt::PointingHandCursor);
    QObject::connect(closeBtn, &QPushButton::clicked, &dlg, &QDialog::accept);
    footer->addWidget(closeBtn);
    v->addLayout(footer);

    dlg.exec();
}

// ── Panel Bilgi Tablosu ──
//
// Pazaryerlerinin sipariş panelindeki davranış farkları. Tablo elle
// yazılmıyor: sunucudan, adapter'ların yetenek beyanından geliyor. Aynı beyan
// arayüzdeki düğmeleri de sürdüğü için tablo ile davranış ayrışamıyor.

void OrderPanel::showCapabilityTable()
{
    m_api->listMarketplaceCapabilities([this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray caps) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Pazaryeri bilgileri alınamadı"),
                  QString::fromUtf8("Pazaryeri bilgileri alınamadı."),
                  QString(), true);
            return;
        }
        m_capabilities = caps;

        QDialog dlg(this);
        dlg.setWindowTitle(QString::fromUtf8("Panel Bilgi Tablosu"));
        dlg.setModal(true);
        dlg.resize(900, 560);
        dlg.setStyleSheet("QDialog{background:#F5F7FA;}");

        auto *v = new QVBoxLayout(&dlg);
        v->setContentsMargins(24, 20, 24, 20);
        v->setSpacing(12);

        auto *title = new QLabel(QString::fromUtf8("Panel Bilgi Tablosu"));
        title->setStyleSheet("font-size:18px;font-weight:700;color:#1A2332;"
                             "background:transparent;border:none;");
        v->addWidget(title);

        auto *sub = new QLabel(QString::fromUtf8(
            "Pazaryerlerinin sipariş panelindeki farklı davranışları. "
            "Tik = var, çizgi = yok ya da yalnız yerel."));
        sub->setWordWrap(true);
        sub->setStyleSheet("font-size:12px;color:#78909C;"
                           "background:transparent;border:none;");
        v->addWidget(sub);

        auto *scroll = new QScrollArea;
        scroll->setWidgetResizable(true);
        scroll->setFrameShape(QFrame::NoFrame);
        scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");
        scroll->viewport()->setStyleSheet("background:transparent;");

        auto *box = new QWidget;
        box->setObjectName("tabloKutusu");
        box->setAttribute(Qt::WA_StyledBackground, true);
        box->setStyleSheet("QWidget#tabloKutusu{background:#FFFFFF;"
                           "border:1px solid #E4EAF0;border-radius:10px;}");
        auto *g = new QGridLayout(box);
        g->setContentsMargins(18, 16, 18, 16);
        g->setHorizontalSpacing(18);
        g->setVerticalSpacing(14);

        auto *ozellik = new QLabel(QString::fromUtf8("ÖZELLİK"));
        ozellik->setStyleSheet("color:#90A4AE;font-size:11px;font-weight:700;"
                               "border:none;background:transparent;");
        g->addWidget(ozellik, 0, 0);

        for (int i = 0; i < caps.size(); ++i) {
            auto *l = new QLabel(marketplaceLabel(
                caps[i].toObject()["marketplace"].toString()).toUpper());
            l->setAlignment(Qt::AlignCenter);
            l->setStyleSheet("color:#546E7A;font-size:11px;font-weight:700;"
                             "border:none;background:transparent;");
            g->addWidget(l, 0, i + 1);
        }

        struct Satir {
            const char *baslik;
            const char *aciklama;
            const char *alan;
        };
        const Satir satirlar[] = {
            {"Sistemdeki Hazırla Butonu Pazaryerindeki Statüyü "
             "Gönderime Hazır'a çeker",
             "Çizgi olanlarda hazırlık yalnız bizim defterimizde kalır.",
             "prepare_pushes"},
            {"Sistemdeki Paketi Boz Butonu Pazaryerindeki Statüyü Yeni'ye çeker",
             "Desteklemeyen pazaryerlerinde bozma düğmesi hiç gösterilmez.",
             "unpack_pushes"},
            {"Pazaryerinde Yeni / Alındı aşamasında barkod veya gönderi kodu gelir",
             "Bilgi amaçlı: etiket basma izni buna değil bizim durumumuza bağlı.",
             "cargo_code_at_new"},
            {"Paket bölme (aynı sipariş, ayrı satırlar)",
             "Bu aşamada işlem yazılmadı; model destekliyor.",
             "split_supported"},
        };

        int row = 1;
        for (const auto &s : satirlar) {
            auto *cell = new QWidget;
            cell->setStyleSheet("background:transparent;");
            auto *cv = new QVBoxLayout(cell);
            cv->setContentsMargins(0, 0, 0, 0);
            cv->setSpacing(3);

            auto *b = new QLabel(QString::fromUtf8(s.baslik));
            b->setWordWrap(true);
            b->setStyleSheet("font-size:13px;font-weight:600;color:#1A2332;"
                             "border:none;background:transparent;");
            cv->addWidget(b);

            auto *a = new QLabel(QString::fromUtf8(s.aciklama));
            a->setWordWrap(true);
            a->setStyleSheet("font-size:11px;color:#90A4AE;"
                             "border:none;background:transparent;");
            cv->addWidget(a);

            g->addWidget(cell, row, 0);

            for (int i = 0; i < caps.size(); ++i) {
                const auto c = caps[i].toObject();
                const bool var = c[QString(s.alan)].toBool();

                auto *mark = new QLabel(var
                    ? QString::fromUtf8("✓") : QString::fromUtf8("—"));
                mark->setAlignment(Qt::AlignCenter);
                mark->setFixedSize(28, 28);
                mark->setStyleSheet(var
                    ? "background:#E8F5E9;color:#2E7D32;border:1px solid #A5D6A7;"
                      "border-radius:14px;font-size:14px;font-weight:700;"
                    : "background:#F5F7FA;color:#B0BEC5;border:1px solid #E0E6ED;"
                      "border-radius:14px;font-size:14px;font-weight:700;");
                g->addWidget(mark, row, i + 1, Qt::AlignCenter);
            }
            row++;
        }

        // Uyarı metni olan pazaryerleri ayrıca gösteriliyor.
        for (const auto &cv : caps) {
            const auto c = cv.toObject();
            const QString uyari = c["prepare_warning"].toString();
            if (uyari.isEmpty()) {
                continue;
            }
            auto *w = new QLabel(QString::fromUtf8("⚠  <b>%1:</b> %2")
                .arg(marketplaceLabel(c["marketplace"].toString())).arg(uyari));
            w->setWordWrap(true);
            w->setStyleSheet(
                "background:#FFF3E0;border:1px solid #FFCC80;border-radius:8px;"
                "padding:10px 12px;font-size:12px;color:#E65100;");
            g->addWidget(w, row++, 0, 1, caps.size() + 1);
        }

        scroll->setWidget(box);
        v->addWidget(scroll, 1);

        auto *footer = new QHBoxLayout;
        footer->addStretch();
        auto *closeBtn = new QPushButton(QString::fromUtf8("Kapat"));
        closeBtn->setStyleSheet(kGhostBtn);
        closeBtn->setMinimumHeight(36);
        closeBtn->setCursor(Qt::PointingHandCursor);
        QObject::connect(closeBtn, &QPushButton::clicked, &dlg, &QDialog::accept);
        footer->addWidget(closeBtn);
        v->addLayout(footer);

        dlg.exec();
    });
}

// ── Kargo firması değiştirme ──
//
// Akış: paket için izin verilen firmalar pazaryerinden sorulur, kullanıcı
// seçer, sunucuya gönderilir. Pazaryeri kabul etmezse yerel kayıt
// DEĞİŞMEZ — kullanıcıya yalan söylenmez.

// carrierKutusu, firma seçimini yaptırır. Seçilen kodu döndürür; kullanıcı
// vazgeçerse boş.
//
// mevcut: paketin şu anki firması. Listede eşleşen seçenek olmasa bile
// üstte gösteriliyor ki kullanıcı neyden neye geçtiğini görsün.
static QString carrierKutusu(QWidget *parent, const QString &baslik,
                             const QString &mevcut, const QJsonArray &firmalar,
                             QString *secilenAd)
{
    QDialog dlg(parent);
    dlg.setModal(true);
    dlg.setWindowFlags(Qt::Dialog | Qt::FramelessWindowHint);
    dlg.setAttribute(Qt::WA_TranslucentBackground);

    auto *dis = new QVBoxLayout(&dlg);
    dis->setContentsMargins(20, 20, 20, 20);

    auto *kart = new QWidget;
    kart->setObjectName("kargoKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    kart->setFixedWidth(460);
    kart->setStyleSheet("QWidget#kargoKart{background:#FFFFFF;"
                        "border:1px solid #E0E6ED;border-radius:14px;}");

    auto *golge = new QGraphicsDropShadowEffect(kart);
    golge->setBlurRadius(36);
    golge->setOffset(0, 10);
    golge->setColor(QColor(26, 35, 50, 70));
    kart->setGraphicsEffect(golge);
    dis->addWidget(kart);

    auto *v = new QVBoxLayout(kart);
    v->setContentsMargins(26, 24, 26, 20);
    v->setSpacing(14);

    auto *b = new QLabel(baslik);
    b->setWordWrap(true);
    b->setStyleSheet("font-size:16px;font-weight:700;color:#1A2332;"
                     "background:transparent;border:none;");
    v->addWidget(b);

    // 1 · Şu anki firma — üstte, ayrı bir kutuda.
    {
        auto *l = new QLabel(QString::fromUtf8("Şu anki kargo firması"));
        l->setStyleSheet("font-size:11px;font-weight:600;color:#78909C;"
                         "background:transparent;border:none;");
        v->addWidget(l);

        auto *kutu = new QLabel(mevcut.isEmpty()
            ? QString::fromUtf8("— (henüz atanmamış)") : mevcut);
        kutu->setStyleSheet(
            "background:#F7F9FC;border:1px solid #CFD8DC;border-radius:8px;"
            "color:#1A2332;font-size:14px;font-weight:700;padding:10px 12px;");
        v->addWidget(kutu);
    }

    // 2 · Seçilebilir firmalar.
    auto *l2 = new QLabel(QString::fromUtf8("Yeni kargo firması seçin"));
    l2->setStyleSheet("font-size:11px;font-weight:600;color:#78909C;"
                      "background:transparent;border:none;");
    v->addWidget(l2);

    auto *liste = new QWidget;
    liste->setStyleSheet("background:transparent;");
    auto *lv = new QVBoxLayout(liste);
    lv->setContentsMargins(0, 0, 0, 0);
    lv->setSpacing(4);

    QString secilenKod;
    QString adTutucu;
    auto *grup = new QButtonGroup(&dlg);

    for (const auto &fv : firmalar) {
        const auto f = fv.toObject();
        const QString kod = f["code"].toString();
        const QString ad  = f["name"].toString();
        if (kod.isEmpty()) {
            continue;
        }

        auto *r = new QRadioButton(ad.isEmpty() ? kod : ad);
        r->setCursor(Qt::PointingHandCursor);
        r->setStyleSheet(
            "QRadioButton{font-size:14px;color:#1A2332;padding:6px 2px;"
            "background:transparent;}"
            "QRadioButton:disabled{color:#B0BEC5;}");

        // MEVCUT FİRMA SEÇİLEMEZ: aynı firmayı yeniden seçmek
        // pazaryerinin bekleme süresini boşa harcıyor.
        if (f["current"].toBool()) {
            r->setEnabled(false);
            r->setText(r->text() + QString::fromUtf8("   (mevcut)"));
        }

        QObject::connect(r, &QRadioButton::toggled, &dlg,
            [&secilenKod, &adTutucu, kod, ad](bool on) {
                if (on) {
                    secilenKod = kod;
                    adTutucu   = ad;
                }
            });
        grup->addButton(r);
        lv->addWidget(r);
    }
    v->addWidget(liste);

    // Pazaryeri hiç firma döndürmediyse istek atılmasın.
    if (grup->buttons().isEmpty()) {
        auto *bos = new QLabel(QString::fromUtf8(
            "Pazaryeri bu paket için değiştirilebilir kargo firması "
            "döndürmedi."));
        bos->setWordWrap(true);
        bos->setStyleSheet("font-size:13px;color:#C62828;"
                           "background:transparent;border:none;");
        v->addWidget(bos);
    }

    auto *alt = new QHBoxLayout;
    alt->setSpacing(8);
    alt->addStretch();

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setStyleSheet(kGhostBtn);
    vazgec->setMinimumHeight(38);
    vazgec->setMinimumWidth(100);
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, &dlg, &QDialog::reject);
    alt->addWidget(vazgec);

    auto *onay = new QPushButton(QString::fromUtf8("Değiştir"));
    onay->setStyleSheet(kPrimaryBtn);
    onay->setMinimumHeight(38);
    onay->setMinimumWidth(130);
    onay->setCursor(Qt::PointingHandCursor);
    onay->setDefault(true);
    onay->setEnabled(false); // firma seçilmeden basılamaz
    QObject::connect(grup, &QButtonGroup::buttonClicked, &dlg,
                     [onay]() { onay->setEnabled(true); });
    QObject::connect(onay, &QPushButton::clicked, &dlg, &QDialog::accept);
    alt->addWidget(onay);

    v->addLayout(alt);

    if (dlg.exec() != QDialog::Accepted) {
        return QString();
    }
    if (secilenAd) {
        *secilenAd = adTutucu;
    }
    return secilenKod;
}

void OrderPanel::carrierSonucu(bool ok, const QString &errorCode,
                               const QString &message, const QString &yeniFirma)
{
    if (ok) {
        uyari(this, QString::fromUtf8("Kargo firması değiştirildi"),
              QString::fromUtf8("Paketin yeni kargo firması: <b>%1</b>")
                  .arg(yeniFirma));
        loadPackages();
        return;
    }

    // ÜÇ DURUM AYRI. Kullanıcı her birinde farklı şey yapmalı:
    //
    //   reddedildi  -> baska firma sec
    //   cok sik     -> ayni secimle bekle
    //   ulasilamadi -> sonra dene
    //
    // Tek mesaj verilirse kullanıcı yanlış şeyi yapar.
    QString baslik;
    if (errorCode == "cargo.change_too_soon") {
        baslik = QString::fromUtf8("Biraz beklemeniz gerekiyor");
    } else if (errorCode == "cargo.carrier_rejected") {
        baslik = QString::fromUtf8("Bu kargo firması kabul edilmedi");
    } else {
        baslik = QString::fromUtf8("Kargo firması değiştirilemedi");
    }

    uyari(this, baslik, message.isEmpty()
        ? QString::fromUtf8("Pazaryeri isteği kabul etmedi.") : message,
        QString(), true);
}

void OrderPanel::changeCarrier(const QString &packageID)
{
    m_api->listCarriers(packageID, m_sellerID,
        [this, packageID, kendim = QPointer<OrderPanel>(this)](bool ok, QString mevcut, QJsonArray firmalar,
                          QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("Kargo firmaları alınamadı"),
                  err.isEmpty()
                      ? QString::fromUtf8("Pazaryerine ulaşılamadı.") : err,
                  QString(), true);
            return;
        }

        QString ad;
        const QString kod = carrierKutusu(this,
            QString::fromUtf8("Kargo Firmasını Değiştir"), mevcut, firmalar, &ad);
        if (kod.isEmpty()) {
            return; // vazgeçildi ya da seçilebilir firma yok
        }

        m_api->changeCarrier(packageID, m_sellerID, kod, ad,
            [this, ad, kendim = QPointer<OrderPanel>(this)](bool ok2, QJsonObject pkg, QString kodHata, QString msg) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
            const QString yeni = ok2 ? pkg["cargo_carrier"].toString() : ad;
            carrierSonucu(ok2, kodHata, msg, yeni);
        });
    });
}

void OrderPanel::changeCarrierBulk()
{
    if (m_selected.isEmpty()) {
        return;
    }

    // SEÇİMİ PAZARYERİNE GÖRE AYIR.
    //
    // Her pazaryerinin kargo firması kodları başka. Tek kod bütün seçime
    // uygulanırsa bir pazaryerinin firması diğerinin paketine gönderilir
    // ve reddedilir.
    QMap<QString, QStringList> pazaryerine;
    for (const auto &id : m_selected) {
        const QString mp = marketplaceOf(id);
        if (!mp.isEmpty()) {
            pazaryerine[mp].append(id);
        }
    }
    if (pazaryerine.isEmpty()) {
        return;
    }

    // Her pazaryeri için ayrı seçim; liste o pazaryerinin ilk paketinden
    // alınıyor (aynı pazaryerinde seçenekler aynı).
    carrierBulkSonraki(pazaryerine, pazaryerine.keys(), 0, QJsonArray());
}

// carrierBulkSonraki, pazaryerlerini sırayla gezer ve her biri için firma
// seçtirir. Hepsi toplandıktan sonra tek istekte gönderiyor.
//
// Özyineli çünkü ağ çağrıları geri çağrımlı: döngü içinde bekleyemiyoruz.
void OrderPanel::carrierBulkSonraki(const QMap<QString, QStringList> &gruplar,
                                    const QStringList &sira, int i,
                                    QJsonArray toplanan)
{
    if (i >= sira.size()) {
        if (toplanan.isEmpty()) {
            return;
        }
        m_api->changeCarriers(m_sellerID, toplanan,
            [this, kendim = QPointer<OrderPanel>(this)](bool ok, QJsonArray results, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
            if (!ok) {
                uyari(this, QString::fromUtf8("Toplu değiştirme başarısız"),
                      err, QString(), true);
                return;
            }
            carrierTopluSonuc(results);
        });
        return;
    }

    const QString mp  = sira[i];
    const QStringList ids = gruplar[mp];
    const QString ilk = ids.first();

    m_api->listCarriers(ilk, m_sellerID,
        [this, gruplar, sira, i, toplanan, mp, ids, kendim = QPointer<OrderPanel>(this)](
            bool ok, QString mevcut, QJsonArray firmalar, QString err) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyari(this, QString::fromUtf8("%1 kargo firmaları alınamadı").arg(mp),
                  err, QString(), true);
            return;
        }

        QString ad;
        const QString kod = carrierKutusu(this,
            QString::fromUtf8("%1 · %2 paket").arg(mp).arg(ids.size()),
            mevcut, firmalar, &ad);

        QJsonArray yeni = toplanan;
        if (!kod.isEmpty()) {
            for (const auto &id : ids) {
                QJsonObject s;
                s["package_id"]   = id;
                s["carrier_code"] = kod;
                s["carrier_name"] = ad;
                yeni.append(s);
            }
        }
        carrierBulkSonraki(gruplar, sira, i + 1, yeni);
    });
}

// carrierTopluSonuc, paket başına sonucu gösterir.
void OrderPanel::carrierTopluSonuc(const QJsonArray &results)
{
    int basarili = 0;
    QStringList hatalar;
    for (const auto &rv : results) {
        const auto r = rv.toObject();
        if (r["ok"].toBool()) {
            basarili++;
        } else {
            hatalar << QString::fromUtf8("• %1: %2")
                .arg(r["package_id"].toString().left(8))
                .arg(r["message"].toString());
        }
    }

    QString metin = QString::fromUtf8("%1 paketin kargo firması değiştirildi.")
        .arg(basarili);
    if (!hatalar.isEmpty()) {
        metin += QString::fromUtf8("<br><br><b>%1 paket değiştirilemedi:</b><br>")
            .arg(hatalar.size()) + hatalar.join("<br>");
    }

    uyari(this, QString::fromUtf8("Toplu kargo firması değiştirme"), metin,
          QString(), !hatalar.isEmpty());
    loadPackages();
}
