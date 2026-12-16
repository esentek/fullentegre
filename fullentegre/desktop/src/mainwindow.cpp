// Ana pencere. Sol: koyu gradient sidebar (marka + hamburger toggle + iç içe menü).
// Üst: beyaz header (arama, bildirim, kullanıcı avatar). Sağ: içerik alanı.
// Sidebar hamburger butonuyla kapanır/açılır; kapanınca sadece üst düzey ikonlar kalır.
// Bölüm başlıkları (OPERASYON, YÖNETİM) tıklanınca alt öğeleri gizler/gösterir.
// Alt menüler (Müşteri ve Tedarikçi, Kullanıcı Yönetimi, Şirket Bilgileri)
// container QWidget ile aç/kapat yapısında çalışır.

#include "mainwindow.h"
#include "usermanager.h"
#include "loginwindow.h"
#include "tokenvault.h"
#include "platformgrid.h"
#include "orderpanel.h"
#include "itemgroupdetailpage.h"
#include "itemmovementpage.h"
#include "reportpage.h"
#include "itemgrouppage.h"
#include "pendingpage.h"
#include "producteditform.h"
#include "transfertemplatepage.h"
#include "unlinkedlistingspage.h"
#include "productcategorypage.h"
#include "productlistpage.h"
#include "itemlistpage.h"
#include "stockdocumentpage.h"
#include "itemeditform.h"

#include <QHBoxLayout>
#include <QVBoxLayout>
#include <QMessageBox>
#include <QJsonArray>
#include <QJsonObject>
#include <QStyle>
#include <QListWidget>
#include <QTimer>
#include <QGridLayout>
#include <QMap>
#include <QTableWidget>
#include <QHeaderView>
#include <QFormLayout>
#include <QJsonDocument>
#include <QScrollArea>
#include <QFont>
#include <QRegularExpression>
#include <QGroupBox>
#include <QFrame>
#include <QPixmap>
#include <QCoreApplication>
#include <QComboBox>
#include <QInputDialog>
#include <QGridLayout>
#include <QScrollBar>

namespace {

// Rapor sayfalarının yığındaki yerleri.
//
// SABİT SAYI, çünkü menü sayfalardan ÖNCE kuruluyor ve menünün elinde o an
// sayfa nesnesi yok. Sayfalar eklenirken dönen numaranın bu sabitlerle
// aynı olduğu kurulumda sınanıyor; kaydığında ekranda sessizce yanlış
// sayfa açılmasın.
const int kUretimRaporu = 23;
const int kTedarikRaporu = 24;

// Ürün Yönetimi sayfaları (ADR-0043). Aynı sabit kalıbı: menü
// sayfalardan önce kuruluyor ve elinde sayfa nesnesi yok.
const int kUrunKategorileri = 25;
const int kTekilUrunEkle    = 26;
const int kCokluUrunEkle    = 27;
const int kAnaUrunler       = 28;
const int kPazaryeriUrunleri = 29;

// kAktarimSablonlari, Aktarım Şablonları sayfası (change 19).
const int kAktarimSablonlari = 30;


// Kanal satıcı adı kutusunun etiketi ve açıklaması. Aynı kutu üç formda
// (Müşteri Ekle, Müşteri Detayı, Firma Bilgileri) görünüyor; metin tek yerde
// durduğu için biri güncellenirken diğerleri geride kalmıyor.
const char *kSellerNameLabel =
    "Pazaryeri / Web Sitesi Sat\304\261c\304\261 \304\260smi";

const char *kSellerNamePlaceholder = "\303\226rn: Acme Ma\304\237aza";

const char *kSellerNameHelp =
    "Pazaryeri ve web sitesi ma\304\237azalar\304\261n\304\261z\304\261n "
    "ad\304\261 her kanalda farkl\304\261 olabilir: istenen ad "
    "al\304\261nm\304\261\305\237sa ba\305\237ka bir ad verilmek zorunda "
    "kal\304\261n\304\261yor.\n\n"
    "Bu kutuya yaz\304\261lan ad, o ma\304\237azalar\304\261n sistemde "
    "topland\304\261\304\237\304\261 ortak add\304\261r. Sipari\305\237 "
    "paneli sipari\305\237leri firma unvan\304\261na de\304\237il bu ada "
    "g\303\266re gruplar.\n\n"
    "Bo\305\237 b\304\261rak\304\261labilir. Yaz\304\261l\304\261rsa "
    "sistemde benzersiz olmak zorunda: ayn\304\261 ad iki "
    "kayd\304\261n sipari\305\237lerini birle\305\237tirirdi.";

} // namespace

MainWindow::MainWindow(ApiClient *api, const QString &firstName,
                       const QString &lastName, QWidget *parent)
    : QMainWindow(parent)
    , m_api(api)
    , m_firstName(firstName)
    , m_lastName(lastName)
{
    setWindowTitle("FullEntegre");
    resize(1200, 800);
    setupUi();

    connect(m_api, &ApiClient::sessionExpired,
            this, &MainWindow::onSessionExpired);

    navigateTo(0);
}

// ───────── Ana yerleşim ─────────

void MainWindow::setupUi()
{
    auto *central = new QWidget;
    setCentralWidget(central);

    auto *root = new QHBoxLayout(central);
    root->setContentsMargins(0, 0, 0, 0);
    root->setSpacing(0);

    m_sidebar = new QWidget;
    m_sidebar->setObjectName("sidebar");
    m_sidebar->setAttribute(Qt::WA_StyledBackground, true);
    m_sidebar->setFixedWidth(240);
    buildSidebar();
    root->addWidget(m_sidebar);

    auto *right = new QWidget;
    auto *rightLay = new QVBoxLayout(right);
    rightLay->setContentsMargins(0, 0, 0, 0);
    rightLay->setSpacing(0);

    m_header = new QWidget;
    m_header->setObjectName("header");
    m_header->setAttribute(Qt::WA_StyledBackground, true);
    buildHeader();
    rightLay->addWidget(m_header);

    m_pages = new QStackedWidget;
    m_pages->setObjectName("contentArea");
    buildPages();
    rightLay->addWidget(m_pages, 1);

    // Bir sayfaya geçildiğinde verisini tazele (kayıtlı bir yükleyici varsa).
    connect(m_pages, &QStackedWidget::currentChanged, this, [this](int i) {
        // GEZİNTİ GEÇMİŞİ burada birikiyor: sayfa değiştiren her yol tek
        // bir yerden geçiyor ve her çağrı yerine düğme koymak gerekmiyor.
        //
        // Geri giderken yığına EKLENMİYOR: eklenseydi geri düğmesi iki
        // sayfa arasında gidip gelir, hiçbir zaman bitmezdi.
        if (m_geriGidiyor) {
            m_geriGidiyor = false;
        } else if (m_oncekiSayfa >= 0 && m_oncekiSayfa != i) {
            m_gezintiGecmisi.append(m_oncekiSayfa);
            // Geçmiş sınırsız büyümüyor: elli adım kimsenin geri
            // gitmeyeceği kadar derin.
            if (m_gezintiGecmisi.size() > 50) m_gezintiGecmisi.removeFirst();
        }
        m_oncekiSayfa = i;
        if (m_geriBtn) m_geriBtn->setVisible(!m_gezintiGecmisi.isEmpty());

        auto it = m_pageReloaders.find(i);
        if (it != m_pageReloaders.end() && it.value())
            it.value()();
    });

    root->addWidget(right, 1);
}

// ───────── Sidebar ─────────

void MainWindow::buildSidebar()
{
    auto *lay = new QVBoxLayout(m_sidebar);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(0);

    // ── Marka satırı: sol=FullEntegre/YazanSoft, sağ=hamburger ──
    lay->addSpacing(12);

    m_brandRow = new QHBoxLayout;
    m_brandRow->setContentsMargins(12, 0, 12, 0);
    m_brandRow->setSpacing(0);

    m_brandText = new QWidget;
    m_brandText->setSizePolicy(QSizePolicy::Expanding,
                               QSizePolicy::Preferred);
    auto *brandCol = new QVBoxLayout(m_brandText);
    brandCol->setContentsMargins(4, 0, 0, 0);
    brandCol->setSpacing(2);
    m_brandLabel = new QLabel("FullEntegre");
    m_brandLabel->setObjectName("brandLabel");
    brandCol->addWidget(m_brandLabel);
    m_brandSub = new QLabel("YazanSoft");
    m_brandSub->setObjectName("brandSub");
    brandCol->addWidget(m_brandSub);
    m_brandRow->addWidget(m_brandText);

    m_toggleBtn = new QPushButton(QChar(0x2630));
    m_toggleBtn->setObjectName("toggleBtn");
    m_brandRow->addWidget(m_toggleBtn);
    connect(m_toggleBtn, &QPushButton::clicked,
            this, &MainWindow::toggleSidebar);

    lay->addLayout(m_brandRow);
    lay->addSpacing(8);

    auto *sep1 = new QLabel;
    sep1->setFixedHeight(1);
    sep1->setStyleSheet("background:rgba(255,255,255,0.08);");
    lay->addWidget(sep1);

    // ── Scroll alan: menü öğeleri burada ──
    auto *scrollArea = new QScrollArea;
    scrollArea->setWidgetResizable(true);
    scrollArea->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
    scrollArea->setVerticalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
    scrollArea->setFrameShape(QFrame::NoFrame);
    scrollArea->setStyleSheet("QScrollArea { background: transparent; }");

    auto *scrollContent = new QWidget;
    scrollContent->setStyleSheet("background: transparent;");
    auto *scrollLay = new QVBoxLayout(scrollContent);
    scrollLay->setContentsMargins(0, 0, 0, 0);
    scrollLay->setSpacing(0);

    scrollArea->setWidget(scrollContent);
    lay->addWidget(scrollArea, 1);

    // ── Yardımcı: yaprak buton oluştur ──
    // Alt menü başlıklarıyla birebir aynı iç yapı (QLabel + aynı layout)
    // kullanılır; böylece sol hizalar tam tutar. Sağda ok yok, yerine
    // ok genişliğinde boşluk bırakılır ki başlıklarla metin sütunu da hizalı.
    auto addLeaf = [this](QVBoxLayout *parentLay, const QString &icon,
                          const QString &text, int page, bool topLevel,
                          int fontPx)
    {
        QString leftText = icon.isEmpty() ? text : (icon + "  " + text);

        auto *btn = new QPushButton;
        btn->setObjectName("menuBtn");

        auto *btnLay = new QHBoxLayout(btn);
        btnLay->setContentsMargins(14, 0, 12, 0);
        btnLay->setSpacing(0);

        auto *textLabel = new QLabel(leftText);
        textLabel->setObjectName("leafText");
        textLabel->setStyleSheet(QString(
            "color: #CFD8DC; background: transparent;"
            "font-size: %1px; font-weight: 500;").arg(fontPx));
        textLabel->setAttribute(Qt::WA_TransparentForMouseEvents);

        auto *spacer = new QLabel;
        spacer->setFixedWidth(16);
        spacer->setAttribute(Qt::WA_TransparentForMouseEvents);

        btnLay->addWidget(textLabel);
        btnLay->addStretch();
        btnLay->addWidget(spacer);

        parentLay->addWidget(btn);

        m_items.append({btn, icon, text, page, topLevel});

        // Eksi sayfa numarası "sayfa değil PENCERE aç" demek. Pencere
        // olmasının sebebi sayfa yığınının her sayfasının menü indeksine
        // bağlı TEK bir örnek olması; bu ekranlar birden fazla örnek
        // gerektiriyor ya da üstüne açılmak zorunda.
        if (page == -1) {
            connect(btn, &QPushButton::clicked, this, [this]() {
                if (m_userMgr) m_userMgr->showAddDialog();
            });
        } else if (page == -2) {
            // Yeni Kalem Ekle: sayfa 19'a geçiyor ama HER ZAMAN temiz bir
            // formla. Düz navigateTo(19) yetmezdi — o yalnız duran sayfayı
            // gösterirdi ve bir önceki kalemin yarım formu açılırdı.
            connect(btn, &QPushButton::clicked, this, [this]() {
                m_kalemFormuDonus = 2;
                kalemFormunuAc(QString(), QString());
            });
        } else if (page == -3) {
            // Tekil Ürün Ekle: sayfa kTekilUrunEkle'ye geçiyor ama
            // DÜZELTME KİPİNDEN ÇIKARAK. Düz navigateTo yetmezdi —
            // form yığında duruyor ve bir önceki ürünün güncelleme
            // ekranı açılıyordu.
            connect(btn, &QPushButton::clicked, this,
                    [this]() { tekilUrunFormunuAc(); });
        } else if (page >= 0) {
            connect(btn, &QPushButton::clicked, this,
                    [this, page]() { navigateTo(page); });
        }
    };

    // ── Yardımcı: alt menü toggle + container oluştur ──
    auto addSubmenu = [this](QVBoxLayout *parentLay, const QString &icon,
                            const QString &text, bool topLevel,
                            bool startOpen, int indent,
                            int fontPx) -> QVBoxLayout*
    {
        QString arrow = startOpen ? QString(QChar(0x25BE))
                                  : QString(QChar(0x25B8));
        QString leftText = icon.isEmpty()
            ? text : (icon + "  " + text);

        auto *btn = new QPushButton;
        btn->setObjectName("submenuToggle");

        // Buton içi: sol=başlık (padding'li), sağ=ok.
        auto *btnLay = new QHBoxLayout(btn);
        btnLay->setContentsMargins(14, 0, 12, 0);
        btnLay->setSpacing(0);

        auto *textLabel = new QLabel(leftText);
        textLabel->setObjectName("smText");
        textLabel->setStyleSheet(QString(
            "color: #CFD8DC; background: transparent;"
            "font-size: %1px; font-weight: 600;").arg(fontPx));
        textLabel->setAttribute(Qt::WA_TransparentForMouseEvents);

        auto *arrowLabel = new QLabel(arrow);
        arrowLabel->setObjectName("smArrow");
        arrowLabel->setFixedWidth(16);
        arrowLabel->setAlignment(Qt::AlignCenter);
        arrowLabel->setStyleSheet(
            "color: rgba(255,255,255,0.45); background: transparent;"
            "font-size: 11px;");
        arrowLabel->setAttribute(Qt::WA_TransparentForMouseEvents);

        btnLay->addWidget(textLabel);
        btnLay->addStretch();
        btnLay->addWidget(arrowLabel);

        parentLay->addWidget(btn);

        auto *container = new QWidget;
        auto *containerLay = new QVBoxLayout(container);
        containerLay->setContentsMargins(indent, 0, 0, 0);
        containerLay->setSpacing(0);
        container->setVisible(startOpen);
        parentLay->addWidget(container);

        int smIdx = m_submenus.size();
        m_submenus.append({btn, container, startOpen, icon, text, topLevel});

        connect(btn, &QPushButton::clicked, this,
                [this, smIdx]() { toggleSubmenu(smIdx); });

        return containerLay;
    };

    // ── Yardımcı: section buton oluştur (başlık solda, ok sağda) ──
    auto makeSecBtn = [](const QString &title, bool open) -> QPushButton*
    {
        auto *btn = new QPushButton;
        btn->setObjectName("menuSection");

        auto *btnLay = new QHBoxLayout(btn);
        btnLay->setContentsMargins(16, 16, 14, 8);
        btnLay->setSpacing(0);

        auto *titleLabel = new QLabel(title);
        titleLabel->setObjectName("secText");
        {
            QFont f = titleLabel->font();
            f.setPixelSize(15);
            f.setBold(true);
            f.setLetterSpacing(QFont::AbsoluteSpacing, 1.5);
            titleLabel->setFont(f);
        }
        titleLabel->setStyleSheet(
            "color: rgba(255,255,255,0.6); background: transparent;");
        titleLabel->setAttribute(Qt::WA_TransparentForMouseEvents);

        QString arrow = open ? QString(QChar(0x25BE))
                             : QString(QChar(0x25B8));
        auto *arrowLabel = new QLabel(arrow);
        arrowLabel->setObjectName("secArrow");
        arrowLabel->setFixedWidth(16);
        arrowLabel->setAlignment(Qt::AlignCenter);
        arrowLabel->setStyleSheet(
            "color: rgba(255,255,255,0.4); background: transparent;"
            "font-size: 10px;");
        arrowLabel->setAttribute(Qt::WA_TransparentForMouseEvents);

        btnLay->addWidget(titleLabel);
        btnLay->addStretch();
        btnLay->addWidget(arrowLabel);

        return btn;
    };

    // ══════════════════════════════════════════
    // ── OPERASYON bölümü ──
    // ══════════════════════════════════════════
    {
        auto *secBtn = makeSecBtn("OPERASYON", true);
        scrollLay->addWidget(secBtn);

        auto *secContainer = new QWidget;
        auto *secLay = new QVBoxLayout(secContainer);
        secLay->setContentsMargins(0, 0, 0, 0);
        secLay->setSpacing(0);
        scrollLay->addWidget(secContainer);

        int secIdx = m_sections.size();
        m_sections.append({secBtn, secContainer, true, "OPERASYON"});
        connect(secBtn, &QPushButton::clicked, this,
                [this, secIdx]() { toggleSection(secIdx); });

        // Anlık Sipariş Ekranı (sayfa 0)
        addLeaf(secLay,
                QString(QChar(0x26A1)),
                QString::fromUtf8("Anl\304\261k Sipari\305\237 Ekran\304\261"),
                0, true, 15);

        // ▾ Siparişler (alt menü) — kanala göre dört sayfa.
        //
        // Sipariş context'i TEK; bölünen yalnız görünüm. Aynı Order/Package
        // yapısı dört kanalda da kullanılıyor, kanal aralarındaki tek ayrım.
        auto *spLay = addSubmenu(secLay,
            QString::fromUtf8("\xF0\x9F\x93\x8B"),
            QString::fromUtf8("Sipari\305\237ler"),
            true, false, 14, 15);

        // Sipariş Paneli (sayfa 14) — pazaryeri siparişleri
        addLeaf(spLay,
                QString::fromUtf8("\xF0\x9F\x9B\x92"),
                QString::fromUtf8("Sipari\305\237 Paneli"),
                14, false, 14);

        // Web Sitesi Siparişleri (sayfa 15)
        addLeaf(spLay,
                QString::fromUtf8("\xF0\x9F\x8C\x90"),
                QString::fromUtf8("Web Sitesi Sipari\305\237leri"),
                15, false, 14);

        // Cari Müşteri Siparişleri (sayfa 16)
        addLeaf(spLay,
                QString::fromUtf8("\xF0\x9F\x91\xA4"),
                QString::fromUtf8("Cari M\303\274\305\237teri Sipari\305\237leri"),
                16, false, 14);

        // Dükkan Satışları (sayfa 17)
        addLeaf(spLay,
                QString::fromUtf8("\xF0\x9F\x8F\xAC"),
                QString::fromUtf8("D\303\274kkan Sat\304\261\305\237lar\304\261"),
                17, false, 14);

        // ▾ Kalem ve Ürün Yönetimi (alt menü)
        //
        // Eski sistemde "Bileşen ve ürün yönetimi" idi. Bizde kalem: aynı
        // kayıt tipi hem ham madde hem yarı mamul hem bileşen olabiliyor ve
        // hangisi olduğu bileşen grafındaki yerinden çıkıyor — ayrı bir alan
        // yok.
        //
        // Ürün Yönetimi bu change'in kapsamı dışında: ürün Listeleme
        // context'ine ait ve pazaryeri alanlarını taşıyor.
        auto *kuLay = addSubmenu(secLay,
            QString::fromUtf8("\xF0\x9F\x93\xA6"),
            QString::fromUtf8("Kalem ve \303\234r\303\274n Y\303\266netimi"),
            true, false, 14, 15);

        {
            // ▾ Kalemler Yönetimi (alt menü seviye 2)
            auto *klLay = addSubmenu(kuLay,
                QString(),
                QString::fromUtf8("Kalemler Y\303\266netimi"),
                false, false, 14, 14);

            // Yeni Kalem Ekle (PENCERE, sayfa -2)
            //
            // Sayfa yığınına girmiyor: kalem ekranı kendi içinden yeniden
            // açılıyor (poşet > bobin > granül) ve aynı anda birden fazla
            // örneği olmak zorunda. Aynı kalıp "Kullanıcı Ekle"de de var.
            //
            // Alt menüye GİRMİYOR: kalem açmak ne listeleme ne defter
            // işi; iki başlığın da üstünde duruyor.
            addLeaf(klLay,
                    QString(QChar(0x2795)),
                    QString::fromUtf8("Yeni Kalem Ekle"),
                    -2, false, 13);

            {
                // ▾ Kalemler — LİSTELER (alt menü seviye 3)
                //
                // Kalemler İKİYE bölündü: ana kalem bir KALEM DEĞİL,
                // kategori — stok kodu, birimi, bakiyesi yok. İkisi aynı
                // listede durunca "A4 Kağıdı" ile "Navigator 1 Top 100 A4"
                // yan yana çıkıyordu ve hangisinin sayılan şey olduğu belli
                // olmuyordu.
                auto *lsLay = addSubmenu(klLay,
                    QString(),
                    QString::fromUtf8("Kalemler"),
                    false, false, 18, 13);

                // Ana Kalemler (sayfa 20) — kategoriler ve toplamlar
                addLeaf(lsLay,
                        QString::fromUtf8("\xF0\x9F\x97\x82"),
                        QString::fromUtf8("Ana Kalemler"),
                        20, false, 13);

                // Asıl Kalemler (sayfa 2) — sayılan kalemler
                addLeaf(lsLay,
                        QString::fromUtf8("\xF0\x9F\x93\x8B"),
                        QString::fromUtf8("Asıl Kalemler"),
                        2, false, 13);
            }

            {
                // ▾ Stok Giriş Çıkışı — DEFTER (alt menü seviye 3)
                //
                // Üçü de aynı defterin etrafında: biri yazıyor, ikisi
                // okuyor. Listelerden ayrı durmaları bu yüzden.
                auto *sgLay = addSubmenu(klLay,
                    QString(),
                    QString::fromUtf8("Stok Giri\305\237 \303\207\304\261k\304\261\305\237\304\261"),
                    false, false, 18, 13);

                // Toplu Sevkiyat Girişi (sayfa 18) — tek teslimatta gelen
                // bütün kalemler tek fişte.
                addLeaf(sgLay,
                        QString::fromUtf8("\xF0\x9F\x94\x81"),
                        QString::fromUtf8("Toplu Sevkiyat Giri\305\237i"),
                        18, false, 13);

                // RAPORLAR: "ne ürettik" ile "ne aldık" ayrı sorular, o
                // yüzden ayrı sayfalar.
                addLeaf(sgLay,
                        QString::fromUtf8("\xF0\x9F\x8F\xAD"),
                        QString::fromUtf8("\303\234retim Raporu"),
                        kUretimRaporu, false, 13);

                addLeaf(sgLay,
                        QString::fromUtf8("\xF0\x9F\x93\xA5"),
                        QString::fromUtf8("Tedarik Raporu"),
                        kTedarikRaporu, false, 13);
            }
        }

        {
            // ▾ Ürün Yönetimi — KALEMLER YÖNETİMİNİN KARDEŞİ (ADR-0043)
            //
            // Altına DEĞİL kardeşi: ürün kalemin bir parçası değil,
            // onun satış yüzü. Altına konsa kullanıcı ürünü kalemin
            // bir ayarı sanardı.
            // METİNLER DÜZ YAZILIYOR, kaçış dizisiyle değil.
            //
            // Dosya UTF-8 ve derleyiciye /utf-8 veriliyor; Türkçe harf
            // doğrudan yazılabiliyor. Onaltılık kaçış burada TUZAK: C++
            // hex kaçışı sonraki hex basamakları da yutuyor, "Satıcı"
            // dizisindeki \xB1 ile ardındaki c tek kaçış sayılıp metni
            // bozuyor. Eski satırlardaki sekizlik kaçış (\303\234) üç
            // basamakla sınırlı olduğu için o tuzağa düşmüyor.
            auto *uyLay = addSubmenu(kuLay,
                QString(),
                QString::fromUtf8("Ürün Yönetimi"),
                false, false, 14, 14);

            // Kategoriler — SATTIĞIMIZ ürünlerin sınıf ağacı. Ana
            // kalemden ayrı ve ileride pazaryeri kategorisine
            // eşlenecek olan bu.
            //
            // SİMGESİZ: bu satır "Ürün Yönetimi"nin doğrudan yaprağı,
            // alt menüsü yok. Başına simge konduğunda metin sağa kayıp
            // bir alt başlığın içindeymiş gibi görünüyordu.
            addLeaf(uyLay,
                    QString(),
                    QString::fromUtf8("Kategoriler"),
                    kUrunKategorileri, false, 13);

            {
                // ▾ Ürün Ekle
                auto *ueLay = addSubmenu(uyLay,
                    QString(),
                    QString::fromUtf8("Ürün Ekle"),
                    false, false, 18, 13);

                // -3: "sayfaya geç" değil, "YENİ ÜRÜN formuyla aç".
                // Düz sayfa numarası verilseydi düzeltme kipinde kalmış
                // form olduğu gibi açılırdı — kullanıcı "ekle" deyip
                // bir önceki ürünün güncelleme ekranını görürdü.
                addLeaf(ueLay,
                        QString(QChar(0x2795)),
                        QString::fromUtf8("Tekil Ürün Ekle"),
                        -3, false, 13);

                addLeaf(ueLay,
                        QString::fromUcs4(U"\U0001F4D1", 1),
                        QString::fromUtf8("Çoklu Ürün Ekle"),
                        kCokluUrunEkle, false, 13);
            }

            {
                // ▾ Ürünler
                auto *ulLay = addSubmenu(uyLay,
                    QString(),
                    QString::fromUtf8("Ürünler"),
                    false, false, 18, 13);

                addLeaf(ulLay,
                        QString::fromUcs4(U"\U0001F4E6", 1),
                        QString::fromUtf8("Ana Ürünler"),
                        kAnaUrunler, false, 13);

                addLeaf(ulLay,
                        QString::fromUcs4(U"\U0001F3EC", 1),
                        QString::fromUtf8("Satıcı / Pazaryeri Ürünleri"),
                        kPazaryeriUrunleri, false, 13);
            }

            {
                // ▾ Aktarım Şablonları
                //
                // ALT SATIRLAR VERİDEN: bağlı kanallar sunucudan
                // gelince yazılıyor. Menü sayfalardan önce kuruluyor ve
                // o sırada elinde kanal listesi olmuyor; kanal adlarını
                // buraya yazmak beşinci kanal bağlandığında bu kodu
                // değiştirmeyi gerektirirdi.
                m_sablonMenuLay = addSubmenu(uyLay,
                    QString(),
                    QString::fromUtf8("Aktarım Şablonları"),
                    false, false, 18, 13);

                auto *bekle = new QLabel(
                    QString::fromUtf8("   pazaryeri listesi yükleniyor…"));
                bekle->setObjectName("sablonMenuBekle");
                bekle->setStyleSheet(
                    "color: rgba(255,255,255,0.45); background: transparent;"
                    "font-size: 12px; padding: 6px 0px;");
                m_sablonMenuLay->addWidget(bekle);
            }
        }

        // ▾ Müşteri ve Tedarikçi (alt menü, 3 seviye)
        auto *mtLay = addSubmenu(secLay,
            QString::fromUtf8("\xF0\x9F\x91\xA5"),
            QString::fromUtf8("M\303\274\305\237teri ve Tedarik\303\247i"),
            true, false, 14, 15);

        {
            // ▾ Müşteri Yönetimi (alt menü seviye 2)
            auto *myLay = addSubmenu(mtLay,
                QString(),
                QString::fromUtf8("M\303\274\305\237teri Y\303\266netimi"),
                false, false, 14, 14);

            {
                // ▾ Cari Hesaplı Müşteriler (alt menü seviye 3)
                auto *chLay = addSubmenu(myLay,
                    QString(),
                    QString::fromUtf8(
                        "Cari Hesapl\304\261 M\303\274\305\237teriler"),
                    false, false, 14, 13);

                // Müşteri Ekle (sayfa 7)
                addLeaf(chLay,
                        QString(QChar(0x2795)),
                        QString::fromUtf8("M\303\274\305\237teri Ekle"),
                        7, false, 13);

                // Müşteriler (sayfa 8)
                addLeaf(chLay,
                        QString::fromUtf8("\xF0\x9F\x91\xA4"),
                        QString::fromUtf8("M\303\274\305\237teriler"),
                        8, false, 13);
            }

            // Pazaryeri Müşterileri (sayfa 11)
            addLeaf(myLay,
                    QString::fromUtf8("\xF0\x9F\x9B\x92"),
                    QString::fromUtf8(
                        "Pazaryeri M\303\274\305\237terileri"),
                    11, false, 13);

            // Web Sitesi Müşterileri (sayfa 12)
            addLeaf(myLay,
                    QString::fromUtf8("\xF0\x9F\x8C\x90"),
                    QString::fromUtf8(
                        "Web Sitesi M\303\274\305\237terileri"),
                    12, false, 13);
        }

        // Tedarikçi Yönetimi (sayfa 13, placeholder) — Müşteri Yönetimi ile
        // aynı hizada görünmesi için ikonsuz.
        addLeaf(mtLay,
                QString(),
                QString::fromUtf8("Tedarik\303\247i Y\303\266netimi"),
                13, false, 14);

        // Marka Yönetimi (sayfa 4)
        addLeaf(secLay,
                QString::fromUtf8("\xF0\x9F\x8F\xB7"),
                QString::fromUtf8("Marka Y\303\266netimi"),
                4, true, 15);
    }

    // ══════════════════════════════════════════
    // ── YÖNETİM bölümü ──
    // ══════════════════════════════════════════
    {
        QString yonetimTitle = QString::fromUtf8("Y\303\226NET\304\260M");
        auto *secBtn = makeSecBtn(yonetimTitle, true);
        scrollLay->addWidget(secBtn);

        auto *secContainer = new QWidget;
        auto *secLay = new QVBoxLayout(secContainer);
        secLay->setContentsMargins(0, 0, 0, 0);
        secLay->setSpacing(0);
        scrollLay->addWidget(secContainer);

        int secIdx = m_sections.size();
        m_sections.append({secBtn, secContainer, true, yonetimTitle});
        connect(secBtn, &QPushButton::clicked, this,
                [this, secIdx]() { toggleSection(secIdx); });

        // ▾ Kullanıcı Yönetimi (alt menü, başlangıçta kapalı)
        auto *kyLay = addSubmenu(secLay,
            QString::fromUtf8("\xF0\x9F\x91\xA4"),
            QString::fromUtf8("Kullan\304\261c\304\261 Y\303\266netimi"),
            true, false, 14, 15);

        // Kullanıcı Ekle (dialog, sayfa -1)
        addLeaf(kyLay,
                QString(QChar(0x2795)),
                QString::fromUtf8("Kullan\304\261c\304\261 Ekle"),
                -1, false, 14);

        // Kullanıcılar (sayfa 5)
        addLeaf(kyLay,
                QString::fromUtf8("\xF0\x9F\x91\xA5"),
                QString::fromUtf8("Kullan\304\261c\304\261lar"),
                5, false, 14);

        // ▾ Şirket Bilgileri (alt menü, başlangıçta kapalı)
        auto *sbLay = addSubmenu(secLay,
            QString::fromUtf8("\xF0\x9F\x8F\xA2"),
            QString::fromUtf8("\305\236irket Bilgileri"),
            true, false, 14, 15);

        // Firma Bilgileri (sayfa 9)
        addLeaf(sbLay,
                QString::fromUtf8("\xF0\x9F\x93\x8B"),
                "Firma Bilgileri",
                9, false, 14);

        // API Bağlantıları (sayfa 10)
        addLeaf(sbLay,
                QString::fromUtf8("\xF0\x9F\x94\x97"),
                QString::fromUtf8("API Ba\304\237lant\304\261lar\304\261"),
                10, false, 14);

        // Admin Ayarları (sayfa 6)
        addLeaf(secLay,
                QString(QChar(0x2699)),
                QString::fromUtf8("Admin Ayarlar\304\261"),
                6, true, 15);
    }

    scrollLay->addStretch();

    // ── Alt ayraç + çıkış ──
    auto *sep2 = new QLabel;
    sep2->setFixedHeight(1);
    sep2->setStyleSheet("background:rgba(255,255,255,0.08);");
    scrollLay->addWidget(sep2);
    scrollLay->addSpacing(4);

    m_logoutBtn = new QPushButton(
        QString::fromUtf8("\xF0\x9F\x9A\xAA") +
        QString::fromUtf8("  \303\207\304\261k\304\261\305\237 Yap"));
    m_logoutBtn->setObjectName("logoutBtn");
    scrollLay->addWidget(m_logoutBtn);
    connect(m_logoutBtn, &QPushButton::clicked,
            this, &MainWindow::onLogout);

    scrollLay->addSpacing(8);
}

// ───────── Header ─────────

void MainWindow::buildHeader()
{
    auto *lay = new QHBoxLayout(m_header);
    lay->setContentsMargins(16, 0, 16, 0);

    // GERİ DÜĞMESİ en solda, başlığın üstünde.
    //
    // Tek yerde duruyor, her sayfaya ayrı ayrı konmuyor: sayfalar aynı
    // yığının içinde ve geçmişi tutan da yığın. Her sayfaya kendi
    // düğmesini koymak aynı kodu on kez yazmak olurdu.
    //
    // Geçmiş boşken GİZLİ: basılacak bir yer yokken duran düğme
    // kullanıcıya cevabı olmayan bir soru soruyor.
    // Ok işareti "<" ile yazılıyor, "←" ile değil: tek yönlü ok bazı
    // Windows yazı tiplerinde yok ve yerine kutu ya da tire çiziliyordu.
    m_geriBtn = new QPushButton(QString::fromUtf8("‹  Geri"));
    m_geriBtn->setObjectName("geriBtn");
    m_geriBtn->setCursor(Qt::PointingHandCursor);
    m_geriBtn->hide();
    connect(m_geriBtn, &QPushButton::clicked, this, &MainWindow::geriGit);
    lay->addWidget(m_geriBtn);

    lay->addStretch();

    m_searchBox = new QLineEdit;
    m_searchBox->setObjectName("searchBox");
    m_searchBox->setPlaceholderText("Ara...");
    lay->addWidget(m_searchBox);

    lay->addStretch();

    auto *msgBtn = new QPushButton(
        QString::fromUtf8("\xF0\x9F\x92\xAC"));
    msgBtn->setObjectName("headerBtn");
    lay->addWidget(msgBtn);

    auto *bellBtn = new QPushButton(
        QString::fromUtf8("\xF0\x9F\x94\x94"));
    bellBtn->setObjectName("headerBtn");
    lay->addWidget(bellBtn);

    lay->addSpacing(8);

    QString display = m_firstName;
    if (!m_lastName.isEmpty())
        display += " " + m_lastName.left(1) + ".";
    m_userLabel = new QLabel(display);
    m_userLabel->setObjectName("userLabel");
    lay->addWidget(m_userLabel);

    QString initials;
    if (!m_firstName.isEmpty()) initials += m_firstName[0].toUpper();
    if (!m_lastName.isEmpty())  initials += m_lastName[0].toUpper();
    m_avatarLabel = new QLabel(initials);
    m_avatarLabel->setObjectName("userAvatar");
    m_avatarLabel->setAlignment(Qt::AlignCenter);
    lay->addWidget(m_avatarLabel);
}

// ───────── Sayfalar ─────────

void MainWindow::buildPages()
{
    // Sayfa 0 — Dashboard
    {
        auto *page = new QWidget;
        auto *lay = new QVBoxLayout(page);
        lay->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel(
            QString::fromUtf8("Ho\305\237 Geldiniz, ") + m_firstName);
        t->setObjectName("pageTitle");
        lay->addWidget(t);

        auto *s = new QLabel(
            QString::fromUtf8("Anl\304\261k sipari\305\237 durumu ve "
                              "\303\266zet bilgiler"));
        s->setObjectName("pageSubtitle");
        lay->addWidget(s);
        lay->addSpacing(16);

        auto *cards = new QHBoxLayout;
        cards->setSpacing(16);

        auto stat = [](const QString &val, const QString &lbl,
                       const QString &clr) -> QWidget * {
            auto *c = new QWidget;
            c->setObjectName("card");
            c->setAttribute(Qt::WA_StyledBackground, true);
            auto *vl = new QVBoxLayout(c);
            vl->setContentsMargins(20, 20, 20, 20);
            auto *v = new QLabel(val);
            v->setObjectName("statValue");
            v->setStyleSheet(QString("color:%1;").arg(clr));
            v->setAlignment(Qt::AlignCenter);
            vl->addWidget(v);
            auto *l = new QLabel(lbl);
            l->setObjectName("statLabel");
            l->setAlignment(Qt::AlignCenter);
            vl->addWidget(l);
            return c;
        };

        cards->addWidget(stat("0",
            QString::fromUtf8("Bug\303\274nk\303\274 Sipari\305\237ler"),
            "#00BCD4"));
        cards->addWidget(stat("0", "Bekleyen Kargo", "#FFA726"));
        cards->addWidget(stat("0",
            QString::fromUtf8("\304\260ade Talepleri"), "#EF5350"));
        cards->addWidget(stat("0",
            QString::fromUtf8("Aktif \303\234r\303\274nler"), "#4CAF50"));

        lay->addLayout(cards);
        lay->addStretch();
        m_pages->addWidget(page);
    }

    // Sayfa 1 — Siparişler (placeholder)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Sipari\305\237ler"),
        QString::fromUtf8("Sipari\305\237 listesi ve detaylar\304\261")));

    // Sayfa 2 — Kalemler listesi
    //
    // Yer numarası değişmedi: eski "Bileşen Veri Yönetimi" placeholder'ının
    // yerine gerçek liste geldi. Sayfa indeksleri kaydırılmadı, çünkü
    // sidebar'daki bütün maddeler indeks taşıyor.
    m_itemList = new ItemListPage(m_api);
    m_pages->addWidget(m_itemList);
    m_pageReloaders[2] = [this]() { m_itemList->yenile(); };
    // Ana Kalemler sayfası da her girişte tazeleniyor: toplamlar
    // kalemlerden geliyor ve kalem eklenince değişiyor.
    m_pageReloaders[20] = [this]() { if (m_itemGroups) m_itemGroups->yenile(); };

    // Sayfa 3 — (eski Müşteri ve Tedarikçi, artık kullanılmıyor)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("M\303\274\305\237teri ve Tedarik\303\247i"),
        QString::fromUtf8("M\303\274\305\237teri ve tedarik\303\247i bilgileri")));

    // Sayfa 4 — Marka Yönetimi (placeholder)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Marka Y\303\266netimi"),
        QString::fromUtf8("Marka bilgileri ve e\305\237le\305\237tirmeler")));

    // Sayfa 5 — Kullanıcılar
    m_userMgr = new UserManager(m_api);
    m_pages->addWidget(m_userMgr);

    // Sayfa 6 — Admin Ayarları (etkinlik kaydı)
    {
        auto *page = new QWidget;
        auto *lay = new QVBoxLayout(page);
        lay->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel(
            QString::fromUtf8("Admin Ayarlar\304\261"));
        t->setObjectName("pageTitle");
        lay->addWidget(t);

        auto *s = new QLabel(
            QString::fromUtf8("Sistem etkinlik kayd\304\261 ve "
                              "y\303\266netim ara\303\247lar\304\261"));
        s->setObjectName("pageSubtitle");
        lay->addWidget(s);
        lay->addSpacing(16);

        auto *card = new QWidget;
        card->setObjectName("card");
        card->setAttribute(Qt::WA_StyledBackground, true);
        auto *cl = new QVBoxLayout(card);
        cl->setContentsMargins(20, 16, 20, 16);

        auto *hdr = new QHBoxLayout;
        auto *actTitle = new QLabel(
            QString::fromUtf8("Etkinlik Kayd\304\261"));
        actTitle->setStyleSheet(
            "font-size:15px;font-weight:600;color:#1A2332;");
        hdr->addWidget(actTitle);
        hdr->addStretch();

        auto *refreshBtn = new QPushButton("Yenile");
        refreshBtn->setObjectName("secondaryBtn");
        hdr->addWidget(refreshBtn);
        cl->addLayout(hdr);

        auto *actList = new QListWidget;
        cl->addWidget(actList, 1);

        connect(refreshBtn, &QPushButton::clicked, this,
                [this, actList]() {
            m_api->listActivity(50, 0,
                [actList](bool ok, QJsonArray entries) {
                actList->clear();
                if (!ok) {
                    actList->addItem(
                        QString::fromUtf8("Etkinlik y\303\274klenemedi."));
                    return;
                }
                for (const auto &v : entries) {
                    auto o = v.toObject();
                    QString line = o["at"].toString()
                        + QString::fromUtf8(" \342\200\224 ")
                        + o["action"].toString();
                    QString d = o["detail"].toString();
                    if (!d.isEmpty()) line += " (" + d + ")";
                    actList->addItem(line);
                }
            });
        });

        lay->addWidget(card, 1);
        m_pages->addWidget(page);
    }

    // ── Yeni sayfalar (Grup 6+) ──


    // Sayfa 7 — Müşteri Ekle (gruplu, iki kolon — Firma Bilgileri ile aynı)
    {
        auto *page = new QWidget;
        auto *outer = new QVBoxLayout(page);
        outer->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel(
            QString::fromUtf8("M\303\274\305\237teri Ekle"));
        t->setObjectName("pageTitle");
        outer->addWidget(t);

        auto *s = new QLabel(QString::fromUtf8(
            "Yeni cari hesapl\304\261 m\303\274\305\237teri kayd\304\261"));
        s->setObjectName("pageSubtitle");
        outer->addWidget(s);
        outer->addSpacing(20);

        auto *colRow = new QHBoxLayout;
        auto *col = new QWidget;
        col->setMaximumWidth(900);
        auto *colLay = new QVBoxLayout(col);
        colLay->setContentsMargins(0, 0, 0, 0);
        colLay->setSpacing(10);
        colRow->addWidget(col, 1);
        outer->addLayout(colRow);
        outer->addStretch();

        auto makeCell = [](const QString &labelText, bool required,
                           const QString &placeholder,
                           QLineEdit **out,
                           const QString &helpText = {}) -> QWidget*
        {
            auto *w = new QWidget;
            auto *v = new QVBoxLayout(w);
            v->setContentsMargins(0, 0, 0, 0);
            v->setSpacing(6);

            auto *lblRow = new QWidget;
            auto *h = new QHBoxLayout(lblRow);
            h->setContentsMargins(0, 0, 0, 0);
            h->setSpacing(3);
            auto *l = new QLabel(labelText);
            l->setObjectName("fieldLabel");
            h->addWidget(l);
            if (required) {
                auto *star = new QLabel("*");
                star->setStyleSheet("color:#EF5350;font-weight:700;");
                h->addWidget(star);
            }
            // Açıklama simgesi: etiketin yanında küçük bir "?" düğmesi.
            // Yalnız helpText verilen kutularda görünüyor.
            if (!helpText.isEmpty()) {
                auto *help = new QPushButton("?");
                help->setObjectName("fieldHelp");
                help->setCursor(Qt::PointingHandCursor);
                help->setFixedSize(18, 18);
                help->setToolTip(helpText);
                help->setStyleSheet(
                    "QPushButton#fieldHelp{border:1px solid #B0BEC5;"
                    "border-radius:9px;background:#ECEFF1;color:#546E7A;"
                    "font-weight:700;font-size:11px;padding:0;}"
                    "QPushButton#fieldHelp:hover{background:#CFD8DC;}");
                QObject::connect(help, &QPushButton::clicked, help,
                                 [labelText, helpText, help]() {
                    QMessageBox::information(help->window(), labelText,
                                             helpText);
                });
                h->addWidget(help);
            }
            h->addStretch();
            v->addWidget(lblRow);

            auto *inp = new QLineEdit;
            inp->setObjectName("formInput");
            inp->setPlaceholderText(placeholder);
            inp->setMinimumHeight(50);
            v->addWidget(inp);

            *out = inp;
            return w;
        };

        auto addSectionHeader = [colLay](const QString &title)
        {
            colLay->addSpacing(8);
            auto *h = new QLabel(title.toUpper());
            h->setStyleSheet(
                "color:#78909C; font-size:14px; font-weight:700;"
                "letter-spacing:1px;");
            colLay->addWidget(h);
            auto *line = new QLabel;
            line->setFixedHeight(1);
            line->setStyleSheet("background:#E0E6ED;");
            colLay->addWidget(line);
            colLay->addSpacing(8);
        };

        QLineEdit *cInpContact = nullptr, *cInpTitle = nullptr,
                  *cInpTaxNo = nullptr, *cInpTaxOffice = nullptr,
                  *cInpPhone = nullptr, *cInpEmail = nullptr,
                  *cInpAddr = nullptr, *cInpSellerName = nullptr;

        // ── Bölüm 1: Kişisel / Firma Bilgileri ──
        addSectionHeader(
            QString::fromUtf8("Ki\305\237isel / Firma Bilgileri"));
        auto *grid1 = new QGridLayout;
        grid1->setHorizontalSpacing(20);
        grid1->setVerticalSpacing(14);
        grid1->setColumnStretch(0, 1);
        grid1->setColumnStretch(1, 1);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Yetkili Ad Soyad"), true,
            QString::fromUtf8("Ad Soyad"), &cInpContact), 0, 0);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Firma Ad\304\261"), false,
            QString::fromUtf8("Firma / Ticaret \303\234nvan\304\261"),
            &cInpTitle), 0, 1);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Vergi No"), false,
            QString::fromUtf8("10 veya 11 hane"), &cInpTaxNo), 1, 0);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Vergi Dairesi"), false,
            QString::fromUtf8("Vergi dairesi"), &cInpTaxOffice), 1, 1);
        // Kanal satıcı adı: pazaryeri ve web sitesi mağaza adlarının ortak
        // karşılığı. Tek kolona yayılıyor çünkü unvandan uzun olabiliyor.
        grid1->addWidget(makeCell(
            QString::fromUtf8(kSellerNameLabel), false,
            QString::fromUtf8(kSellerNamePlaceholder), &cInpSellerName,
            QString::fromUtf8(kSellerNameHelp)), 2, 0, 1, 2);
        colLay->addLayout(grid1);

        // ── Bölüm 2: İletişim ──
        addSectionHeader(QString::fromUtf8("\304\260leti\305\237im"));
        auto *grid2 = new QGridLayout;
        grid2->setHorizontalSpacing(20);
        grid2->setVerticalSpacing(14);
        grid2->setColumnStretch(0, 1);
        grid2->setColumnStretch(1, 1);
        grid2->addWidget(makeCell(
            "Telefon", true,
            QString::fromUtf8("0500 000 00 00"), &cInpPhone), 0, 0);
        grid2->addWidget(makeCell(
            "E-posta", false,
            QString::fromUtf8("ornek@firma.com"), &cInpEmail), 0, 1);
        colLay->addLayout(grid2);

        // ── Bölüm 3: Adres ──
        addSectionHeader("Adres");
        colLay->addWidget(makeCell(
            QString::fromUtf8("A\303\247\304\261k Adres"), false,
            QString::fromUtf8("Sokak, mahalle, bina no..."), &cInpAddr));
        cInpAddr->setMinimumHeight(64);

        // ── Bölüm 4: Pazaryeri / Web Sitesi Bağlantısı ──
        //
        // Izgara kimliksiz açılıyor: kullanıcı API bilgilerini burada
        // girebiliyor ama bilgiler sunucuya gitmeden bekliyor. Kaydet'e
        // basılınca müşteri oluşuyor, ardından ızgara bekleyen bilgileri
        // bağlantıya çevirip doğruluyor — müşteri ile bağlantısı birlikte
        // oluşuyor.
        addSectionHeader(QString::fromUtf8(
            "Pazaryeri / Web Sitesi Ba\304\237lant\304\261s\304\261"));
        auto *custGrid = new PlatformGrid(m_api);
        custGrid->setBusinessPartnerId({});
        colLay->addWidget(custGrid);

        // ── Kaydet + durum (sabit alt barda kurulur; scroll içinde değil) ──
        auto *btnRow = new QHBoxLayout;
        auto *custStatusLbl = new QLabel;
        // Sunucudan gelen hata metni uzun olabiliyor (çakışma mesajı gibi);
        // tek satıra sıkışıp kesilmesin diye sarıyor ve seçilebiliyor.
        custStatusLbl->setWordWrap(true);
        custStatusLbl->setTextInteractionFlags(Qt::TextSelectableByMouse);
        custStatusLbl->setStyleSheet("color:#4CAF50;font-size:13px;");
        btnRow->addWidget(custStatusLbl, 1);
        auto *custSaveBtn = new QPushButton("Kaydet");
        custSaveBtn->setObjectName("primaryBtn");
        btnRow->addWidget(custSaveBtn);

        connect(custSaveBtn, &QPushButton::clicked, this,
                [this, cInpTitle, cInpTaxOffice, cInpTaxNo,
                 cInpContact, cInpPhone, cInpEmail, cInpAddr,
                 cInpSellerName, custStatusLbl, custGrid]()
        {
            auto showErr = [custStatusLbl](const QString &msg) {
                custStatusLbl->setStyleSheet("color:#EF5350;font-size:12px;");
                custStatusLbl->setText(msg);
            };

            if (cInpContact->text().trimmed().isEmpty()) {
                showErr(QString::fromUtf8("Yetkili ad soyad zorunlu."));
                return;
            }
            if (cInpPhone->text().trimmed().isEmpty()) {
                showErr(QString::fromUtf8("Telefon zorunlu."));
                return;
            }

            // Backend unvan (title) ister; Firma Adı boşsa ad soyad kullanılır.
            QString title = cInpTitle->text().trimmed();
            if (title.isEmpty())
                title = cInpContact->text().trimmed();

            QJsonObject body;
            body["role"] = "customer";
            body["title"] = title;
            body["tax_office"] = cInpTaxOffice->text().trimmed();
            body["tax_number"] = cInpTaxNo->text().trimmed();
            body["contact_name"] = cInpContact->text().trimmed();
            body["contact_phone"] = cInpPhone->text().trimmed();
            body["contact_email"] = cInpEmail->text().trimmed();
            body["address"] = cInpAddr->text().trimmed();
            body["channel_seller_name"] = cInpSellerName->text().trimmed();

            m_api->createBusinessPartner(body, [custStatusLbl, custGrid]
                (bool ok, QJsonObject partner, QString err)
            {
                if (ok) {
                    custStatusLbl->setStyleSheet("color:#4CAF50;font-size:12px;");
                    custStatusLbl->setText(custGrid->hasPending()
                        ? QString::fromUtf8(
                            "M\303\274\305\237teri eklendi \342\234\223 "
                            "API ba\304\237lant\304\261lar\304\261 olu\305\237turuluyor...")
                        : QString::fromUtf8("M\303\274\305\237teri eklendi \342\234\223"));

                    // Kayıt oluştu: bekleyen API bilgileri varsa ızgara onları
                    // bağlantıya çevirip doğruluyor. Alanlar temizlenmiyor ki
                    // kullanıcı hangi müşteriyi kaydettiğini görsün.
                    custGrid->setBusinessPartnerId(partner["id"].toString());
                } else {
                    custStatusLbl->setStyleSheet("color:#EF5350;font-size:12px;");
                    custStatusLbl->setText(err.isEmpty()
                        ? QString::fromUtf8("Hata olu\305\237tu")
                        : err);
                }
            });
        });

        auto *scroll = new QScrollArea;
        scroll->setWidgetResizable(true);
        scroll->setFrameShape(QFrame::NoFrame);
        scroll->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
        scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");
        scroll->viewport()->setStyleSheet("background:transparent;");
        scroll->setWidget(page);

        // Sabit alt bar: Kaydet her zaman görünür, scroll ile kaybolmaz.
        auto *rootPage = new QWidget;
        auto *rootLay = new QVBoxLayout(rootPage);
        rootLay->setContentsMargins(0, 0, 0, 0);
        rootLay->setSpacing(0);
        rootLay->addWidget(scroll, 1);

        auto *bottomBar = new QWidget;
        bottomBar->setObjectName("bottomBar");
        bottomBar->setAttribute(Qt::WA_StyledBackground, true);
        bottomBar->setMinimumHeight(60);
        // ID selector: stil sadece bottomBar'a uygulanır, çocuk butona sızmaz
        // (sızarsa Kaydet butonu beyaz olup kayboluyordu).
        bottomBar->setStyleSheet(
            "#bottomBar{background:#FFFFFF;border-top:1px solid #E8ECF0;}");
        auto *barLay = new QHBoxLayout(bottomBar);
        barLay->setContentsMargins(32, 12, 32, 12);
        barLay->addLayout(btnRow);
        rootLay->addWidget(bottomBar);

        m_pages->addWidget(rootPage);
    }

    // Sayfa 8 — Müşteriler (modern liste + zengin detay)
    {
        auto *page = new QWidget;
        auto *pageLay = new QVBoxLayout(page);
        pageLay->setContentsMargins(0, 0, 0, 0);

        auto *stack = new QStackedWidget;

        // ═══════════ Liste görünümü (index 0) ═══════════
        auto *listView = new QWidget;
        auto *listLay = new QVBoxLayout(listView);
        listLay->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel(QString::fromUtf8("M\303\274\305\237teriler"));
        t->setObjectName("pageTitle");
        listLay->addWidget(t);
        auto *s = new QLabel(QString::fromUtf8(
            "Cari hesapl\304\261 m\303\274\305\237teri listesi"));
        s->setObjectName("pageSubtitle");
        listLay->addWidget(s);
        listLay->addSpacing(18);

        // Araç çubuğu: arama + filtre
        auto *toolbar = new QHBoxLayout;
        toolbar->setSpacing(12);
        auto *searchInput = new QLineEdit;
        searchInput->setObjectName("formInput");
        searchInput->setPlaceholderText(QString::fromUtf8(
            "Firma, yetkili veya telefon ara..."));
        searchInput->setMinimumHeight(44);
        searchInput->setMaximumWidth(360);
        toolbar->addWidget(searchInput);

        auto *filterCombo = new QComboBox;
        filterCombo->setObjectName("formCombo");
        filterCombo->setMinimumHeight(44);
        filterCombo->setMinimumWidth(170);
        filterCombo->addItem(QString::fromUtf8("T\303\274m M\303\274\305\237teriler"));
        filterCombo->addItem(QString::fromUtf8("Aktif M\303\274\305\237teriler"));
        filterCombo->addItem(QString::fromUtf8("Pasif M\303\274\305\237teriler"));
        toolbar->addWidget(filterCombo);
        toolbar->addStretch();
        listLay->addLayout(toolbar);
        listLay->addSpacing(12);

        // Tablo (geniş, modern)
        auto *table = new QTableWidget;
        table->setColumnCount(5);
        table->setHorizontalHeaderLabels({
            QString::fromUtf8("Firma \304\260smi"),
            QString::fromUtf8("Yetkili Ki\305\237i"),
            "Telefon", "Durum",
            QString::fromUtf8("\304\260\305\237lemler")
        });
        auto *hh = table->horizontalHeader();
        hh->setSectionResizeMode(0, QHeaderView::Stretch);
        hh->setSectionResizeMode(1, QHeaderView::Stretch);
        hh->setSectionResizeMode(2, QHeaderView::ResizeToContents);
        hh->setSectionResizeMode(3, QHeaderView::ResizeToContents);
        hh->setSectionResizeMode(4, QHeaderView::Fixed);
        table->setColumnWidth(4, 230);
        table->setSelectionBehavior(QAbstractItemView::SelectRows);
        table->setEditTriggers(QAbstractItemView::NoEditTriggers);
        table->verticalHeader()->setVisible(false);
        table->verticalHeader()->setDefaultSectionSize(54);
        table->setShowGrid(false);
        table->setStyleSheet(
            "QTableWidget{font-size:14px;gridline-color:transparent;}"
            "QTableWidget::item{padding:8px 12px;}"
            "QHeaderView::section{font-size:13px;font-weight:600;"
            "padding:12px;}");
        listLay->addWidget(table, 1);

        stack->addWidget(listView);

        // ═══════════ Detay görünümü (index 1) ═══════════
        auto *detailRoot = new QWidget;
        auto *detailRootLay = new QVBoxLayout(detailRoot);
        detailRootLay->setContentsMargins(0, 0, 0, 0);
        detailRootLay->setSpacing(0);

        auto *detailContent = new QWidget;
        auto *dcLay = new QVBoxLayout(detailContent);
        dcLay->setContentsMargins(32, 24, 32, 24);

        auto *backBtn = new QPushButton(
            QString::fromUtf8("\342\206\220 Listeye D\303\266n"));
        backBtn->setObjectName("secondaryBtn");
        backBtn->setMaximumWidth(150);
        dcLay->addWidget(backBtn);
        dcLay->addSpacing(10);

        auto *detailTitle = new QLabel;
        detailTitle->setObjectName("pageTitle");
        dcLay->addWidget(detailTitle);
        dcLay->addSpacing(16);

        auto *col = new QWidget;
        col->setMaximumWidth(900);
        auto *colLay = new QVBoxLayout(col);
        colLay->setContentsMargins(0, 0, 0, 0);
        colLay->setSpacing(10);
        auto *colRow = new QHBoxLayout;
        colRow->addWidget(col, 1);
        dcLay->addLayout(colRow);

        // Yerel yardımcılar (Firma Bilgileri formuyla aynı stil)
        auto makeCell = [](const QString &labelText, bool required,
                           const QString &placeholder,
                           QLineEdit **out,
                           const QString &helpText = {}) -> QWidget*
        {
            auto *w = new QWidget;
            auto *v = new QVBoxLayout(w);
            v->setContentsMargins(0, 0, 0, 0);
            v->setSpacing(6);
            auto *lblRow = new QWidget;
            auto *h = new QHBoxLayout(lblRow);
            h->setContentsMargins(0, 0, 0, 0);
            h->setSpacing(3);
            auto *l = new QLabel(labelText);
            l->setObjectName("fieldLabel");
            h->addWidget(l);
            if (required) {
                auto *star = new QLabel("*");
                star->setStyleSheet("color:#EF5350;font-weight:700;");
                h->addWidget(star);
            }
            // Açıklama simgesi: etiketin yanında küçük bir "?" düğmesi.
            // Yalnız helpText verilen kutularda görünüyor.
            if (!helpText.isEmpty()) {
                auto *help = new QPushButton("?");
                help->setObjectName("fieldHelp");
                help->setCursor(Qt::PointingHandCursor);
                help->setFixedSize(18, 18);
                help->setToolTip(helpText);
                help->setStyleSheet(
                    "QPushButton#fieldHelp{border:1px solid #B0BEC5;"
                    "border-radius:9px;background:#ECEFF1;color:#546E7A;"
                    "font-weight:700;font-size:11px;padding:0;}"
                    "QPushButton#fieldHelp:hover{background:#CFD8DC;}");
                QObject::connect(help, &QPushButton::clicked, help,
                                 [labelText, helpText, help]() {
                    QMessageBox::information(help->window(), labelText,
                                             helpText);
                });
                h->addWidget(help);
            }
            h->addStretch();
            v->addWidget(lblRow);
            auto *inp = new QLineEdit;
            inp->setObjectName("formInput");
            inp->setPlaceholderText(placeholder);
            inp->setMinimumHeight(50);
            v->addWidget(inp);
            *out = inp;
            return w;
        };
        auto addSectionHeader = [colLay](const QString &title)
        {
            colLay->addSpacing(8);
            auto *h = new QLabel(title.toUpper());
            h->setStyleSheet(
                "color:#78909C; font-size:14px; font-weight:700;"
                "letter-spacing:1px;");
            colLay->addWidget(h);
            auto *line = new QLabel;
            line->setFixedHeight(1);
            line->setStyleSheet("background:#E0E6ED;");
            colLay->addWidget(line);
            colLay->addSpacing(8);
        };

        QLineEdit *dContact = nullptr, *dTitle = nullptr, *dTaxNo = nullptr,
                  *dTaxOffice = nullptr, *dPhone = nullptr, *dEmail = nullptr,
                  *dAddr = nullptr, *dSellerName = nullptr;

        addSectionHeader(QString::fromUtf8("Ki\305\237isel / Firma Bilgileri"));
        auto *dg1 = new QGridLayout;
        dg1->setHorizontalSpacing(20);
        dg1->setVerticalSpacing(14);
        dg1->setColumnStretch(0, 1);
        dg1->setColumnStretch(1, 1);
        dg1->addWidget(makeCell(QString::fromUtf8("Yetkili Ad Soyad"), true,
            QString::fromUtf8("Ad Soyad"), &dContact), 0, 0);
        dg1->addWidget(makeCell(QString::fromUtf8("Firma Ad\304\261"), false,
            QString::fromUtf8("Firma / Ticaret \303\234nvan\304\261"),
            &dTitle), 0, 1);
        dg1->addWidget(makeCell(QString::fromUtf8("Vergi No"), false,
            QString::fromUtf8("10 veya 11 hane"), &dTaxNo), 1, 0);
        dg1->addWidget(makeCell(QString::fromUtf8("Vergi Dairesi"), false,
            QString::fromUtf8("Vergi dairesi"), &dTaxOffice), 1, 1);
        dg1->addWidget(makeCell(QString::fromUtf8(kSellerNameLabel), false,
            QString::fromUtf8(kSellerNamePlaceholder), &dSellerName,
            QString::fromUtf8(kSellerNameHelp)), 2, 0, 1, 2);
        colLay->addLayout(dg1);

        addSectionHeader(QString::fromUtf8("\304\260leti\305\237im"));
        auto *dg2 = new QGridLayout;
        dg2->setHorizontalSpacing(20);
        dg2->setVerticalSpacing(14);
        dg2->setColumnStretch(0, 1);
        dg2->setColumnStretch(1, 1);
        dg2->addWidget(makeCell("Telefon", true,
            QString::fromUtf8("0500 000 00 00"), &dPhone), 0, 0);
        dg2->addWidget(makeCell("E-posta", false,
            QString::fromUtf8("ornek@firma.com"), &dEmail), 0, 1);
        colLay->addLayout(dg2);

        addSectionHeader("Adres");
        colLay->addWidget(makeCell(QString::fromUtf8("A\303\247\304\261k Adres"),
            false, QString::fromUtf8("Sokak, mahalle, bina no..."), &dAddr));
        dAddr->setMinimumHeight(64);

        // ── Açılır/kapanır: Pazaryeri / Web Sitesi Bağlantısı ──
        auto *connToggle = new QPushButton(QString::fromUtf8(
            "\342\226\270  Pazaryeri / Web Sitesi Ba\304\237lant\304\261s\304\261"));
        connToggle->setStyleSheet(
            "QPushButton{color:#78909C;font-size:14px;font-weight:700;"
            "letter-spacing:1px;text-align:left;border:none;background:transparent;"
            "padding:14px 0 6px 0;}");
        colLay->addWidget(connToggle);
        auto *connLine = new QLabel;
        connLine->setFixedHeight(1);
        connLine->setStyleSheet("background:#E0E6ED;");
        colLay->addWidget(connLine);
        auto *connContainer = new QWidget;
        auto *connCLay = new QVBoxLayout(connContainer);
        connCLay->setContentsMargins(0, 10, 0, 0);
        auto *detailGrid = new PlatformGrid(m_api);
        connCLay->addWidget(detailGrid);
        connContainer->setVisible(false);
        colLay->addWidget(connContainer);
        connect(connToggle, &QPushButton::clicked, this, [=]() {
            bool now = !connContainer->isVisible();
            connContainer->setVisible(now);
            connToggle->setText((now ? QString::fromUtf8("\342\226\276")
                                     : QString::fromUtf8("\342\226\270"))
                + QString::fromUtf8(
                    "  Pazaryeri / Web Sitesi Ba\304\237lant\304\261s\304\261"));
        });

        // ── Satış Bilgileri (şimdilik örnek/dummy) ──
        addSectionHeader(QString::fromUtf8("Sat\304\261\305\237 Bilgileri"));
        auto *salesNote = new QLabel(QString::fromUtf8(
            "Bu \303\266zet \305\237imdilik \303\266rnek verilerle g\303\266steriliyor; "
            "ger\303\247ek sat\304\261\305\237lar Sipari\305\237ler b\303\266l\303\274m\303\274nden gelecek."));
        salesNote->setStyleSheet("color:#90A4AE;font-size:12px;");
        salesNote->setWordWrap(true);
        colLay->addWidget(salesNote);
        colLay->addSpacing(8);

        auto makeStat = [](const QString &label, const QString &value,
                           const QString &color) -> QWidget*
        {
            auto *card = new QWidget;
            card->setObjectName("card");
            card->setAttribute(Qt::WA_StyledBackground, true);
            card->setFixedHeight(90);
            auto *cl = new QVBoxLayout(card);
            cl->setContentsMargins(16, 14, 16, 14);
            cl->setSpacing(4);
            auto *val = new QLabel(value);
            val->setStyleSheet(QString(
                "font-size:22px;font-weight:700;color:%1;").arg(color));
            cl->addWidget(val);
            auto *lbl = new QLabel(label);
            lbl->setStyleSheet("font-size:12px;color:#6B7B8D;");
            cl->addWidget(lbl);
            return card;
        };
        auto *statGrid = new QGridLayout;
        statGrid->setHorizontalSpacing(16);
        statGrid->setVerticalSpacing(16);
        for (int c = 0; c < 4; ++c) statGrid->setColumnStretch(c, 1);
        statGrid->addWidget(makeStat(
            QString::fromUtf8("Toplam Al\304\261\305\237veri\305\237"),
            QString::fromUtf8("\342\202\272 0,00"), "#00838F"), 0, 0);
        statGrid->addWidget(makeStat(
            QString::fromUtf8("Sipari\305\237 Say\304\261s\304\261"),
            "0", "#1A2332"), 0, 1);
        statGrid->addWidget(makeStat(
            QString::fromUtf8("Ortalama Sepet"),
            QString::fromUtf8("\342\202\272 0,00"), "#1A2332"), 0, 2);
        statGrid->addWidget(makeStat(
            QString::fromUtf8("Son Sipari\305\237"),
            "\342\200\224", "#1A2332"), 0, 3);
        colLay->addLayout(statGrid);

        // Detay scroll + sabit alt bar (Sil / Pasife Al / Kaydet)
        auto *detailScroll = new QScrollArea;
        detailScroll->setWidgetResizable(true);
        detailScroll->setFrameShape(QFrame::NoFrame);
        detailScroll->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
        detailScroll->setStyleSheet(
            "QScrollArea{background:transparent;border:none;}");
        detailScroll->viewport()->setStyleSheet("background:transparent;");
        detailScroll->setWidget(detailContent);
        detailRootLay->addWidget(detailScroll, 1);

        auto *detailBar = new QWidget;
        detailBar->setObjectName("bottomBar");
        detailBar->setAttribute(Qt::WA_StyledBackground, true);
        detailBar->setMinimumHeight(60);
        detailBar->setStyleSheet(
            "#bottomBar{background:#FFFFFF;border-top:1px solid #E8ECF0;}");
        auto *dbLay = new QHBoxLayout(detailBar);
        dbLay->setContentsMargins(32, 12, 32, 12);
        auto *deleteBtn = new QPushButton("Sil");
        deleteBtn->setObjectName("dangerBtn");
        dbLay->addWidget(deleteBtn);
        auto *deactivateBtn = new QPushButton("Pasife Al");
        deactivateBtn->setObjectName("secondaryBtn");
        dbLay->addWidget(deactivateBtn);
        dbLay->addStretch();
        auto *detailSaveBtn = new QPushButton("Kaydet");
        detailSaveBtn->setObjectName("primaryBtn");
        dbLay->addWidget(detailSaveBtn);
        detailRootLay->addWidget(detailBar);

        stack->addWidget(detailRoot);
        pageLay->addWidget(stack);

        QString *selectedId = new QString;

        // Filtreyi uygula (arama metni + durum)
        auto applyFilter = [=]() {
            QString text = searchInput->text();
            int mode = filterCombo->currentIndex();  // 0 tümü,1 aktif,2 pasif
            for (int i = 0; i < table->rowCount(); ++i) {
                bool match = text.isEmpty();
                if (!match) {
                    for (int c = 0; c < 4; ++c) {
                        auto *it = table->item(i, c);
                        if (it && it->text().contains(text, Qt::CaseInsensitive)) {
                            match = true; break;
                        }
                    }
                }
                if (match && mode != 0) {
                    auto *st = table->item(i, 3);
                    bool aktif = st && st->text() == "Aktif";
                    if (mode == 1 && !aktif) match = false;
                    if (mode == 2 && aktif) match = false;
                }
                table->setRowHidden(i, !match);
            }
        };

        // Detay formunu doldur
        auto fillDetail = [=](const QJsonObject &o) {
            *selectedId = o["id"].toString();
            detailTitle->setText(o["title"].toString());
            dContact->setText(o["contact_name"].toString());
            dTitle->setText(o["title"].toString());
            dTaxNo->setText(o["tax_number"].toString());
            dTaxOffice->setText(o["tax_office"].toString());
            dPhone->setText(o["contact_phone"].toString());
            dEmail->setText(o["contact_email"].toString());
            dAddr->setText(o["address"].toString());
            dSellerName->setText(o["channel_seller_name"].toString());
            bool active = o["active"].toBool();
            deactivateBtn->setText(active ? "Pasife Al" : "Aktife Al");

            // Bağlantı kartları bu müşterinin bağlantılarını göstersin.
            detailGrid->setBusinessPartnerId(o["id"].toString());
        };

        auto openDetail = [=](const QJsonObject &o) {
            fillDetail(o);
            connContainer->setVisible(false);
            connToggle->setText(QString::fromUtf8(
                "\342\226\270  Pazaryeri / Web Sitesi Ba\304\237lant\304\261s\304\261"));
            detailScroll->verticalScrollBar()->setValue(0);
            stack->setCurrentIndex(1);
        };

        // Listeyi yükle (aksiyon butonlu satırlar). Silme sonrası kendini
        // çağırabilmesi için shared_ptr<std::function> deseni kullanılır.
        auto reload = std::make_shared<std::function<void()>>();
        *reload = [=]()
        {
            m_api->listCustomers([=](bool ok, QJsonArray customers) {
                table->setRowCount(0);
                if (!ok) return;
                for (const auto &v : customers) {
                    auto o = v.toObject();
                    int row = table->rowCount();
                    table->insertRow(row);

                    auto *titleItem = new QTableWidgetItem(o["title"].toString());
                    titleItem->setData(Qt::UserRole, o["id"].toString());
                    table->setItem(row, 0, titleItem);
                    table->setItem(row, 1,
                        new QTableWidgetItem(o["contact_name"].toString()));
                    table->setItem(row, 2,
                        new QTableWidgetItem(o["contact_phone"].toString()));
                    QString status = o["active"].toBool() ? "Aktif" : "Pasif";
                    auto *statusItem = new QTableWidgetItem(status);
                    statusItem->setForeground(o["active"].toBool()
                        ? QColor("#4CAF50") : QColor("#EF5350"));
                    table->setItem(row, 3, statusItem);

                    // İşlemler: Detaya Git + Sil
                    auto *actW = new QWidget;
                    auto *aLay = new QHBoxLayout(actW);
                    aLay->setContentsMargins(6, 4, 6, 4);
                    aLay->setSpacing(6);
                    auto *detBtn = new QPushButton(
                        QString::fromUtf8("Detaya Git"));
                    detBtn->setStyleSheet(
                        "QPushButton{background:#E0F7FA;color:#00838F;"
                        "border:none;border-radius:6px;padding:6px 10px;"
                        "font-size:12px;font-weight:600;}"
                        "QPushButton:hover{background:#B2EBF2;}");
                    auto *delBtn = new QPushButton("Sil");
                    delBtn->setStyleSheet(
                        "QPushButton{background:rgba(239,83,80,0.12);"
                        "color:#EF5350;border:none;border-radius:6px;"
                        "padding:6px 12px;font-size:12px;font-weight:600;}"
                        "QPushButton:hover{background:rgba(239,83,80,0.22);}");
                    aLay->addWidget(detBtn);
                    aLay->addWidget(delBtn);
                    table->setCellWidget(row, 4, actW);

                    QJsonObject cust = o;
                    connect(detBtn, &QPushButton::clicked, this,
                            [=]() { openDetail(cust); });
                    connect(delBtn, &QPushButton::clicked, this, [=]() {
                        auto ans = QMessageBox::question(this, "Onay",
                            QString::fromUtf8("\"%1\" m\303\274\305\237terisini "
                                "kal\304\261c\304\261 olarak silmek istiyor "
                                "musunuz? Bu i\305\237lem geri al\304\261namaz.")
                                .arg(cust["title"].toString()));
                        if (ans != QMessageBox::Yes) return;
                        m_api->deleteBusinessPartner(cust["id"].toString(),
                            [=](bool dok, QString derr) {
                            if (dok) (*reload)();
                            else QMessageBox::critical(this, "Hata",
                                derr.isEmpty()
                                    ? QString::fromUtf8("Silinemedi")
                                    : derr);
                        });
                    });
                }
                applyFilter();
            });
        };
        std::function<void()> loadCustomers = [reload]() { (*reload)(); };

        // Satıra çift tıkla → detay
        connect(table, &QTableWidget::cellDoubleClicked, this,
                [=](int row, int) {
            auto *item = table->item(row, 0);
            if (!item) return;
            m_api->listCustomers([=](bool ok, QJsonArray arr) {
                if (!ok) return;
                QString id = item->data(Qt::UserRole).toString();
                for (const auto &v : arr) {
                    if (v.toObject()["id"].toString() == id) {
                        openDetail(v.toObject());
                        return;
                    }
                }
            });
        });

        connect(backBtn, &QPushButton::clicked, this, [=]() {
            stack->setCurrentIndex(0);
            loadCustomers();
        });

        // Kaydet (güncelle)
        connect(detailSaveBtn, &QPushButton::clicked, this, [=]() {
            if (dContact->text().trimmed().isEmpty()) {
                QMessageBox::warning(this, "Uyar\304\261",
                    QString::fromUtf8("Yetkili ad soyad zorunlu."));
                return;
            }
            if (dPhone->text().trimmed().isEmpty()) {
                QMessageBox::warning(this, "Uyar\304\261",
                    QString::fromUtf8("Telefon zorunlu."));
                return;
            }
            QString title = dTitle->text().trimmed();
            if (title.isEmpty()) title = dContact->text().trimmed();

            QJsonObject body;
            body["title"] = title;
            body["tax_office"] = dTaxOffice->text().trimmed();
            body["tax_number"] = dTaxNo->text().trimmed();
            body["contact_name"] = dContact->text().trimmed();
            body["contact_phone"] = dPhone->text().trimmed();
            body["contact_email"] = dEmail->text().trimmed();
            body["address"] = dAddr->text().trimmed();
            body["channel_seller_name"] = dSellerName->text().trimmed();

            m_api->updateBusinessPartner(*selectedId, body, [=](bool ok, QString err) {
                if (ok) {
                    QMessageBox::information(this,
                        QString::fromUtf8("Ba\305\237ar\304\261l\304\261"),
                        QString::fromUtf8("M\303\274\305\237teri g\303\274ncellendi."));
                    detailTitle->setText(title);
                } else {
                    QMessageBox::critical(this, "Hata",
                        err.isEmpty() ? QString::fromUtf8("Hata") : err);
                }
            });
        });

        // Sil (detaydan)
        connect(deleteBtn, &QPushButton::clicked, this, [=]() {
            if (selectedId->isEmpty()) return;
            auto ans = QMessageBox::question(this, "Onay", QString::fromUtf8(
                "Bu m\303\274\305\237teriyi kal\304\261c\304\261 olarak silmek "
                "istiyor musunuz? Bu i\305\237lem geri al\304\261namaz."));
            if (ans != QMessageBox::Yes) return;
            m_api->deleteBusinessPartner(*selectedId, [=](bool ok, QString err) {
                if (ok) {
                    stack->setCurrentIndex(0);
                    loadCustomers();
                } else {
                    QMessageBox::critical(this, "Hata",
                        err.isEmpty() ? QString::fromUtf8("Silinemedi") : err);
                }
            });
        });

        // Pasife / Aktife al
        connect(deactivateBtn, &QPushButton::clicked, this, [=]() {
            if (selectedId->isEmpty()) return;
            bool willDeactivate = deactivateBtn->text() == "Pasife Al";
            QJsonObject body;
            body["active"] = !willDeactivate;
            m_api->updateBusinessPartner(*selectedId, body, [=](bool ok, QString err) {
                if (ok) {
                    deactivateBtn->setText(
                        willDeactivate ? "Aktife Al" : "Pasife Al");
                } else {
                    QMessageBox::critical(this, "Hata",
                        err.isEmpty() ? QString::fromUtf8("Hata") : err);
                }
            });
        });

        connect(searchInput, &QLineEdit::textChanged, this,
                [=](const QString &) { applyFilter(); });
        connect(filterCombo,
                QOverload<int>::of(&QComboBox::currentIndexChanged), this,
                [=](int) { applyFilter(); });

        m_pageReloaders[8] = loadCustomers;  // sayfaya her girişte tazele
        QTimer::singleShot(0, this, loadCustomers);

        m_pages->addWidget(page);
    }

    // Sayfa 9 — Firma Bilgileri (gruplu form)
    {
        auto *page = new QWidget;
        auto *outer = new QVBoxLayout(page);
        outer->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel("Firma Bilgileri");
        t->setObjectName("pageTitle");
        outer->addWidget(t);

        auto *s = new QLabel(QString::fromUtf8(
            "Firman\304\261za ait yetkili, vergi, ileti\305\237im ve "
            "adres bilgileri"));
        s->setObjectName("pageSubtitle");
        outer->addWidget(s);
        outer->addSpacing(20);

        // Sol hizalı, geniş kolon — iki sütunlu form sığsın.
        auto *colRow = new QHBoxLayout;
        auto *col = new QWidget;
        col->setMaximumWidth(900);
        auto *colLay = new QVBoxLayout(col);
        colLay->setContentsMargins(0, 0, 0, 0);
        colLay->setSpacing(10);
        colRow->addWidget(col, 1);
        outer->addLayout(colRow);
        outer->addStretch();

        // Alan hücresi: üstte etiket (+ zorunlu *), altında geniş input.
        auto makeCell = [](const QString &labelText, bool required,
                           const QString &placeholder,
                           QLineEdit **out,
                           const QString &helpText = {}) -> QWidget*
        {
            auto *w = new QWidget;
            auto *v = new QVBoxLayout(w);
            v->setContentsMargins(0, 0, 0, 0);
            v->setSpacing(6);

            auto *lblRow = new QWidget;
            auto *h = new QHBoxLayout(lblRow);
            h->setContentsMargins(0, 0, 0, 0);
            h->setSpacing(3);
            auto *l = new QLabel(labelText);
            l->setObjectName("fieldLabel");
            h->addWidget(l);
            if (required) {
                auto *star = new QLabel("*");
                star->setStyleSheet("color:#EF5350;font-weight:700;");
                h->addWidget(star);
            }
            // Açıklama simgesi: etiketin yanında küçük bir "?" düğmesi.
            // Yalnız helpText verilen kutularda görünüyor.
            if (!helpText.isEmpty()) {
                auto *help = new QPushButton("?");
                help->setObjectName("fieldHelp");
                help->setCursor(Qt::PointingHandCursor);
                help->setFixedSize(18, 18);
                help->setToolTip(helpText);
                help->setStyleSheet(
                    "QPushButton#fieldHelp{border:1px solid #B0BEC5;"
                    "border-radius:9px;background:#ECEFF1;color:#546E7A;"
                    "font-weight:700;font-size:11px;padding:0;}"
                    "QPushButton#fieldHelp:hover{background:#CFD8DC;}");
                QObject::connect(help, &QPushButton::clicked, help,
                                 [labelText, helpText, help]() {
                    QMessageBox::information(help->window(), labelText,
                                             helpText);
                });
                h->addWidget(help);
            }
            h->addStretch();
            v->addWidget(lblRow);

            auto *inp = new QLineEdit;
            inp->setObjectName("formInput");
            inp->setPlaceholderText(placeholder);
            inp->setMinimumHeight(50);
            v->addWidget(inp);

            *out = inp;
            return w;
        };

        // Bölüm başlığı: büyük harf gri etiket + altında ince çizgi.
        auto addSectionHeader = [colLay](const QString &title)
        {
            colLay->addSpacing(8);
            auto *h = new QLabel(title.toUpper());
            h->setStyleSheet(
                "color:#78909C; font-size:14px; font-weight:700;"
                "letter-spacing:1px;");
            colLay->addWidget(h);
            auto *line = new QLabel;
            line->setFixedHeight(1);
            line->setStyleSheet("background:#E0E6ED;");
            colLay->addWidget(line);
            colLay->addSpacing(8);
        };

        QLineEdit *inpContact = nullptr, *inpTitle = nullptr,
                  *inpTaxNo = nullptr, *inpTaxOffice = nullptr,
                  *inpPhone = nullptr, *inpEmail = nullptr,
                  *inpAddr = nullptr, *inpSellerName = nullptr;

        // ── Bölüm 1: Kişisel / Firma Bilgileri ──
        addSectionHeader(
            QString::fromUtf8("Ki\305\237isel / Firma Bilgileri"));
        auto *grid1 = new QGridLayout;
        grid1->setHorizontalSpacing(20);
        grid1->setVerticalSpacing(14);
        grid1->setColumnStretch(0, 1);
        grid1->setColumnStretch(1, 1);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Yetkili Ad Soyad"), true,
            QString::fromUtf8("Ad Soyad"), &inpContact), 0, 0);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Firma Ad\304\261"), false,
            QString::fromUtf8("Firma / Ticaret \303\234nvan\304\261"),
            &inpTitle), 0, 1);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Vergi No"), false,
            QString::fromUtf8("10 veya 11 hane"), &inpTaxNo), 1, 0);
        grid1->addWidget(makeCell(
            QString::fromUtf8("Vergi Dairesi"), false,
            QString::fromUtf8("Vergi dairesi"), &inpTaxOffice), 1, 1);
        grid1->addWidget(makeCell(
            QString::fromUtf8(kSellerNameLabel), false,
            QString::fromUtf8(kSellerNamePlaceholder), &inpSellerName,
            QString::fromUtf8(kSellerNameHelp)), 2, 0, 1, 2);
        colLay->addLayout(grid1);

        // ── Bölüm 2: İletişim ──
        addSectionHeader(QString::fromUtf8("\304\260leti\305\237im"));
        auto *grid2 = new QGridLayout;
        grid2->setHorizontalSpacing(20);
        grid2->setVerticalSpacing(14);
        grid2->setColumnStretch(0, 1);
        grid2->setColumnStretch(1, 1);
        grid2->addWidget(makeCell(
            "Telefon", true,
            QString::fromUtf8("0500 000 00 00"), &inpPhone), 0, 0);
        grid2->addWidget(makeCell(
            "E-posta", false,
            QString::fromUtf8("ornek@firma.com"), &inpEmail), 0, 1);
        colLay->addLayout(grid2);

        // ── Bölüm 3: Adres ──
        addSectionHeader("Adres");
        colLay->addWidget(makeCell(
            QString::fromUtf8("A\303\247\304\261k Adres"), false,
            QString::fromUtf8("Sokak, mahalle, bina no..."), &inpAddr));

        // ── Kaydet + durum (sabit alt barda kurulur; scroll içinde değil) ──
        auto *btnRow = new QHBoxLayout;
        auto *statusLbl = new QLabel;
        statusLbl->setWordWrap(true);
        statusLbl->setTextInteractionFlags(Qt::TextSelectableByMouse);
        statusLbl->setStyleSheet("color:#4CAF50;font-size:13px;");
        btnRow->addWidget(statusLbl, 1);
        auto *saveBtn = new QPushButton("Kaydet");
        saveBtn->setObjectName("primaryBtn");
        btnRow->addWidget(saveBtn);

        auto *ownerIdHolder = new QLabel;
        ownerIdHolder->hide();
        colLay->addWidget(ownerIdHolder);

        auto loadOwner = [this, inpTitle, inpTaxOffice, inpTaxNo,
                          inpContact, inpPhone, inpEmail, inpAddr,
                          inpSellerName, ownerIdHolder, statusLbl]()
        {
            m_api->getOwner([=](bool ok, QJsonObject data) {
                if (!ok) {
                    statusLbl->setStyleSheet("color:#EF5350;font-size:12px;");
                    statusLbl->setText(
                        QString::fromUtf8("Firma bilgisi y\303\274klenemedi."));
                    return;
                }
                ownerIdHolder->setText(data["id"].toString());
                inpTitle->setText(data["title"].toString());
                inpTaxOffice->setText(data["tax_office"].toString());
                inpTaxNo->setText(data["tax_number"].toString());
                inpContact->setText(data["contact_name"].toString());
                inpPhone->setText(data["contact_phone"].toString());
                inpEmail->setText(data["contact_email"].toString());
                inpAddr->setText(data["address"].toString());
                inpSellerName->setText(
                    data["channel_seller_name"].toString());
            });
        };

        connect(saveBtn, &QPushButton::clicked, this,
                [this, inpTitle, inpTaxOffice, inpTaxNo,
                 inpContact, inpPhone, inpEmail, inpAddr,
                 inpSellerName, ownerIdHolder, statusLbl]()
        {
            QString id = ownerIdHolder->text();
            if (id.isEmpty()) return;

            auto showErr = [statusLbl](const QString &msg) {
                statusLbl->setStyleSheet("color:#EF5350;font-size:12px;");
                statusLbl->setText(msg);
            };

            if (inpContact->text().trimmed().isEmpty()) {
                showErr(QString::fromUtf8(
                    "Yetkili ad soyad zorunlu."));
                return;
            }
            if (inpPhone->text().trimmed().isEmpty()) {
                showErr(QString::fromUtf8("Telefon zorunlu."));
                return;
            }

            QJsonObject body;
            body["title"] = inpTitle->text().trimmed();
            body["tax_office"] = inpTaxOffice->text().trimmed();
            body["tax_number"] = inpTaxNo->text().trimmed();
            body["contact_name"] = inpContact->text().trimmed();
            body["contact_phone"] = inpPhone->text().trimmed();
            body["contact_email"] = inpEmail->text().trimmed();
            body["address"] = inpAddr->text().trimmed();
            body["channel_seller_name"] = inpSellerName->text().trimmed();

            m_api->updateBusinessPartner(id, body, [statusLbl](bool ok, QString err) {
                if (ok) {
                    statusLbl->setStyleSheet("color:#4CAF50;font-size:12px;");
                    statusLbl->setText(
                        QString::fromUtf8("Kaydedildi \342\234\223"));
                } else {
                    statusLbl->setStyleSheet("color:#EF5350;font-size:12px;");
                    statusLbl->setText(err.isEmpty()
                        ? QString::fromUtf8("Hata olu\305\237tu")
                        : err);
                }
            });
        });

        m_pageReloaders[9] = loadOwner;  // sayfaya her girişte tazele
        QTimer::singleShot(0, this, loadOwner);

        auto *scroll = new QScrollArea;
        scroll->setWidgetResizable(true);
        scroll->setFrameShape(QFrame::NoFrame);
        scroll->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
        scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");
        scroll->viewport()->setStyleSheet("background:transparent;");
        scroll->setWidget(page);

        // Sabit alt bar: Kaydet her zaman görünür.
        auto *rootPage = new QWidget;
        auto *rootLay = new QVBoxLayout(rootPage);
        rootLay->setContentsMargins(0, 0, 0, 0);
        rootLay->setSpacing(0);
        rootLay->addWidget(scroll, 1);

        auto *bottomBar = new QWidget;
        bottomBar->setObjectName("bottomBar");
        bottomBar->setAttribute(Qt::WA_StyledBackground, true);
        bottomBar->setMinimumHeight(60);
        bottomBar->setStyleSheet(
            "#bottomBar{background:#FFFFFF;border-top:1px solid #E8ECF0;}");
        auto *barLay = new QHBoxLayout(bottomBar);
        barLay->setContentsMargins(32, 12, 32, 12);
        barLay->addLayout(btnRow);
        rootLay->addWidget(bottomBar);

        m_pages->addWidget(rootPage);
    }

    // Sayfa 10 — API Bağlantıları (gerçek kart grid)
    {
        auto *page = new QWidget;
        auto *lay = new QVBoxLayout(page);
        lay->setContentsMargins(32, 24, 32, 32);

        auto *t = new QLabel(
            QString::fromUtf8("API Ba\304\237lant\304\261lar\304\261"));
        t->setObjectName("pageTitle");
        lay->addWidget(t);

        auto *sub = new QLabel(
            QString::fromUtf8(
                "Pazaryeri ve kargo API ba\304\237lant\304\261lar\304\261"));
        sub->setObjectName("pageSubtitle");
        lay->addWidget(sub);
        lay->addSpacing(16);

        // Firma kendi kayıtlarının sahibi (Owner rolü); bağlantılar ona ait.
        // Kart durumlarını ızgara kendisi yönetiyor, burada elle güncelleme
        // yok.
        auto *ownerGrid = new PlatformGrid(m_api);
        lay->addWidget(ownerGrid);
        lay->addStretch();

        auto loadOwnerConnections = [this, ownerGrid]()
        {
            m_api->getOwner([ownerGrid](bool ok, QJsonObject owner) {
                if (!ok) return;
                ownerGrid->setBusinessPartnerId(owner["id"].toString());
            });
        };

        m_pageReloaders[10] = loadOwnerConnections; // sayfaya her girişte tazele
        QTimer::singleShot(0, this, loadOwnerConnections);

        auto *scroll = new QScrollArea;
        scroll->setWidgetResizable(true);
        scroll->setFrameShape(QFrame::NoFrame);
        scroll->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
        scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");
        scroll->viewport()->setStyleSheet("background:transparent;");
        scroll->setWidget(page);
        m_pages->addWidget(scroll);
    }

    // Sayfa 11 — Pazaryeri Müşterileri (placeholder)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Pazaryeri M\303\274\305\237terileri"),
        QString::fromUtf8(
            "Pazaryeri \303\274zerinden gelen m\303\274\305\237teriler")));

    // Sayfa 12 — Web Sitesi Müşterileri (placeholder)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Web Sitesi M\303\274\305\237terileri"),
        QString::fromUtf8(
            "Web sitesi \303\274zerinden gelen m\303\274\305\237teriler")));

    // Sayfa 13 — Tedarikçi Yönetimi (placeholder)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Tedarik\303\247i Y\303\266netimi"),
        QString::fromUtf8(
            "Tedarik\303\247i bilgileri ve takibi")));

    // ── Sipariş sayfaları (14–17) ──
    //
    // Siparişler menüsü dört kanala bölündü. Sipariş context'i TEK; bölünen
    // yalnız görünüm. Bu change pazaryeri kanalını dolduruyor.

    // Sayfa 14 — Sipariş Paneli (pazaryeri siparişleri)
    m_orderPanel = new OrderPanel(m_api);
    m_pages->addWidget(m_orderPanel);
    m_pageReloaders[14] = [this]() { m_orderPanel->reload(); };

    // Sayfa 15 — Web sitesi siparişleri (IdeaSoft buraya gelecek)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Web Sitesi Sipari\305\237leri"),
        QString::fromUtf8(
            "Kendi web sitemizden gelen sipari\305\237ler. Haz\304\261rlan\304\261yor.")));

    // Sayfa 16 — Cari müşteri siparişleri (toptan)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("Cari M\303\274\305\237teri Sipari\305\237leri"),
        QString::fromUtf8(
            "Toptan sipari\305\237ler. Haz\304\261rlan\304\261yor.")));

    // Sayfa 17 — Dükkan satışları (perakende)
    m_pages->addWidget(makePlaceholder(
        QString::fromUtf8("D\303\274kkan Sat\304\261\305\237lar\304\261"),
        QString::fromUtf8(
            "Perakende sat\304\261\305\237lar. Haz\304\261rlan\304\261yor.")));

    // Sayfa 18 — Hareket Girişi (fiş ekranı)
    m_stockDoc = new StockDocumentPage(m_api);
    m_pages->addWidget(m_stockDoc);
    m_pageReloaders[18] = [this]() { m_stockDoc->yenile(); };

    // SATIRDAN TOPLU FİŞ EKRANINA GEÇİŞ KALDIRILDI.
    //
    // Satırın İşlemler menüsü artık tek kalemlik stok hareketi sayfasını
    // açıyor (aşağıda). Toplu Hareket Girişi ekranı sidebar'dan açılıyor ve
    // tek teslimatta gelen on kalemi tek fişe yazmak için duruyor.

    // Sayfa 19 — Kalem formu (Yeni Kalem Ekle / Kalemi Düzelt)
    //
    // Yığına BOŞ KAP giriyor; formun kendisi her açılışta kabın içine
    // kuruluyor (kalemFormunuAc). Yığındaki sayfa tek bir örnek olmak
    // zorunda, form ise her seferinde temiz başlamak zorunda — kap bu ikisini
    // uzlaştırıyor.
    m_kalemFormuKabi = new QWidget;
    m_kalemFormuLayout = new QVBoxLayout(m_kalemFormuKabi);
    m_kalemFormuLayout->setContentsMargins(0, 0, 0, 0);
    m_pages->addWidget(m_kalemFormuKabi);

    // Sayfa 20 — Ana Kalemler (kategoriler ve toplamlar)
    m_itemGroups = new ItemGroupPage(m_api);
    m_pages->addWidget(m_itemGroups);

    // "+ Yeni Ana Kalem": kategori TEK BAŞINA kaydedilmiyor — sayılan bir
    // şey değil. Kalem formu açılıyor, kategori ilk asıl kalemle birlikte
    // doğuyor.
    connect(m_itemGroups, &ItemGroupPage::yeniAnaKalemIstendi, this,
            [this](const QString &sellerId) {
        m_kalemFormuDonus = 20;
        kalemFormunuAc(sellerId, QString());
    });

    // Sayfa 21 — Ana Kalem düzeltme (kategorinin adı, türü, kalemleri)
    m_itemGroupDetail = new ItemGroupDetailPage(m_api);
    const int anaKalemDetaySayfasi = m_pages->addWidget(m_itemGroupDetail);

    // Satırdaki "Güncelle" ya da çift tıklama bu sayfayı açıyor.
    connect(m_itemGroups, &ItemGroupPage::anaKalemAcilsin, this,
            [this, anaKalemDetaySayfasi](const QString &groupId,
                                         const QString &sellerId) {
        m_itemGroupDetail->ac(groupId, sellerId);
        m_pages->setCurrentIndex(anaKalemDetaySayfasi);
    });

    // Detay sayfasındaki kalem "Güncelle"si kalem formunu açıyor; geri
    // dönüş o sayfaya oluyor, listeye değil.
    connect(m_itemGroupDetail, &ItemGroupDetailPage::kalemAcilsin, this,
            [this, anaKalemDetaySayfasi](const QString &itemId,
                                         const QString &sellerId) {
        m_kalemFormuDonus = anaKalemDetaySayfasi;
        kalemFormunuAc(sellerId, itemId);
    });

    // Ana kalem ya da altındaki bir kalem değişti: listeler bayatlamasın.
    connect(m_itemGroupDetail, &ItemGroupDetailPage::degisti, this, [this] {
        if (m_itemGroups) m_itemGroups->yenile();
        if (m_itemList) m_itemList->yenile();
    });

    // Sayfa 22 — Tek kalemlik stok giriş / çıkış
    //
    // Kalem listesindeki satırın İşlemler menüsünden açılıyor. Sidebar'da
    // başlığı YOK ve bilerek yok: tek kalemlik hareket her zaman bir
    // kalemden başlıyor, menüden başlasa önce kalem aramak gerekirdi.
    m_itemMovement = new ItemMovementPage(m_api);
    const int stokHareketiSayfasi = m_pages->addWidget(m_itemMovement);

    connect(m_itemList, &ItemListPage::stokHareketiIstendi, this,
            [this, stokHareketiSayfasi](const QString &sellerId,
                                        const QString &itemId, bool giris) {
        m_itemMovement->ac(itemId, sellerId, giris);
        m_pages->setCurrentIndex(stokHareketiSayfasi);
    });

    // Sayfa 23, 24 — Üretim ve Tedarik raporları
    //
    // İKİ AYRI SAYFA, tek sınıf: iskeletleri aynı, ayrıldıkları yer yalnız
    // kolonlar ve çağrılan uç. Tek sayfaya süzgeç koymak iki raporun
    // kolonlarını birbirine taşımak olurdu.
    m_uretimRaporu = new ReportPage(m_api, ReportPage::Tur::Uretim);
    const int uretimRaporuSayfasi = m_pages->addWidget(m_uretimRaporu);
    m_pageReloaders.insert(uretimRaporuSayfasi,
                           [this] { m_uretimRaporu->yenile(); });

    m_tedarikRaporu = new ReportPage(m_api, ReportPage::Tur::Tedarik);
    const int tedarikRaporuSayfasi = m_pages->addWidget(m_tedarikRaporu);
    m_pageReloaders.insert(tedarikRaporuSayfasi,
                           [this] { m_tedarikRaporu->yenile(); });

    // ── Ürün Yönetimi sayfaları (ADR-0043) ──
    //
    // ÜRÜN KALEMDEN AYRI BİR KAYIT: kalem deponun dilini taşıyor, ürün
    // satışın dilini. Sayfalar da ayrı duruyor ve ayrı menü başlığı
    // altında.
    m_urunKategorileri = new ProductCategoryPage(m_api);
    const int urunKategoriSayfasi = m_pages->addWidget(m_urunKategorileri);
    m_pageReloaders.insert(urunKategoriSayfasi,
                           [this] { m_urunKategorileri->yenile(); });

    m_urunFormu = new ProductEditForm(m_api);
    const int urunFormuSayfasi = m_pages->addWidget(m_urunFormu);
    // Form HER AÇILIŞTA temiz geliyor: sayfa yığınında kaldığı için
    // önceki ürünün alanları içinde duruyordu.
    m_pageReloaders.insert(urunFormuSayfasi, [this] {
        // YARIM KALAN FORM SİLİNMİYOR.
        //
        // Kullanıcı ürün girerken başka bir sayfaya geçip dönebiliyor —
        // sipariş geldi, kalem açması gerekti. Her dönüşte form
        // sıfırlanınca girilen her şey gidiyordu. Form yalnız
        // KAYDEDİLDİĞİNDE temizleniyor.
        if (m_urunFormu->doluMu()) return;

        // DÜZELTME YÜKLENİRKEN ARAYA GİRİLMİYOR.
        //
        // "Ürünü Güncelle" önce formu düzeltme kipine alıyor, sonra
        // sayfayı değiştiriyor. Sayfa değişimi bu kancayı çalıştırıyor
        // ve kayıt sunucudan henüz gelmediği için form BOŞ görünüyordu:
        // kanca onu yeni ürün sanıp sıfırlıyor, bir varyant ekliyor ve
        // ürün kimliğini siliyordu. Sonuç: ekranda bir fazla varyant ve
        // güncelleme yerine yeni kayıt.
        if (m_urunFormu->duzeltmeKipinde()) return;

        // MENÜDEN GELİNİYORSA elde satıcı kimliği yok; form onu kendi
        // çözüyor. Önceki hâlinde bu yolda hiçbir şey yüklenmiyor ve
        // bütün kutular sessizce boş kalıyordu.
        if (m_sellerIdForNewItem.isEmpty()) {
            m_urunFormu->yeniUrun();
            return;
        }
        m_urunFormu->yeniUrun(m_sellerIdForNewItem);
    });

    auto *cokluUrun = new PendingPage(
        QString::fromUtf8("Çoklu Ürün Ekle"),
        QString::fromUtf8("Bu sayfa henüz hazır değil."),
        QString::fromUtf8(
            "Birden çok ürünü tek seferde tanımlamak için tasarlanacak. "
            "Şimdilik ürünler Tekil Ürün Ekle sayfasından açılıyor."));
    const int cokluUrunSayfasi = m_pages->addWidget(cokluUrun);

    m_urunler = new ProductListPage(m_api);
    const int anaUrunlerSayfasi = m_pages->addWidget(m_urunler);
    m_pageReloaders.insert(anaUrunlerSayfasi,
                           [this] { m_urunler->yenile(); });

    // PAZARYERİ ÜRÜNLERİ SAYFASI ARTIK GERÇEK (change 20 · 8.6).
    //
    // Önce açıklamalı bir bekleme sayfasıydı: ilanlar çekilemiyordu.
    // Artık bağlanmamış ilanlar listeleniyor ve ana ürüne bağlanıyor.
    //
    // BAĞLAMA İŞİ ÖNEMLİ: pazaryerindeki ilanların çoğu bizden önce
    // açılmış durumda ve onları silip yeniden açmak söz konusu değil.
    // Sipariş geldiğinde stoğun düşebilmesi de bu bağa bakıyor:
    // sipariş satırı ilana, ilan ürüne, ürün kaleme bağlı.
    m_pazaryeriUrunleri = new UnlinkedListingsPage(m_api);
    const int pazaryeriUrunSayfasi = m_pages->addWidget(m_pazaryeriUrunleri);
    m_pageReloaders.insert(pazaryeriUrunSayfasi,
                           [this] { m_pazaryeriUrunleri->yenile(); });

    // ── Aktarım Şablonları (change 19) ──
    //
    // TEK SAYFA: form alanları kanaldan geliyor ve sayfa hangi kanalı
    // göstereceğini menüden öğreniyor.
    m_aktarimSablonlari = new TransferTemplatePage(m_api);
    const int sablonSayfasi = m_pages->addWidget(m_aktarimSablonlari);
    m_pageReloaders.insert(sablonSayfasi,
                           [this] { m_aktarimSablonlari->yenile(); });
    Q_ASSERT(sablonSayfasi == kAktarimSablonlari);
    if (sablonSayfasi != kAktarimSablonlari) {
        qWarning("aktarim sablonlari sayfasinin yeri kaydi: %d",
                 sablonSayfasi);
    }

    Q_ASSERT(urunKategoriSayfasi == kUrunKategorileri);
    Q_ASSERT(urunFormuSayfasi == kTekilUrunEkle);
    Q_ASSERT(cokluUrunSayfasi == kCokluUrunEkle);
    Q_ASSERT(anaUrunlerSayfasi == kAnaUrunler);
    Q_ASSERT(pazaryeriUrunSayfasi == kPazaryeriUrunleri);
    if (urunKategoriSayfasi != kUrunKategorileri ||
        urunFormuSayfasi != kTekilUrunEkle ||
        cokluUrunSayfasi != kCokluUrunEkle ||
        anaUrunlerSayfasi != kAnaUrunler ||
        pazaryeriUrunSayfasi != kPazaryeriUrunleri) {
        qWarning("urun sayfalarinin yeri kaydi: kategori=%d tekil=%d "
                 "coklu=%d ana=%d pazaryeri=%d",
                 urunKategoriSayfasi, urunFormuSayfasi, cokluUrunSayfasi,
                 anaUrunlerSayfasi, pazaryeriUrunSayfasi);
    }

    // Ürün listesinden forma geçişler.
    connect(m_urunler, &ProductListPage::yeniUrunIstendi, this,
            [this](const QString &sellerId) {
        m_sellerIdForNewItem = sellerId;
        m_urunFormu->yeniUrun(sellerId);
        m_pages->setCurrentIndex(kTekilUrunEkle);
    });
    connect(m_urunler, &ProductListPage::urunDuzeltmeIstendi, this,
            [this](const QString &sellerId, const QString &productId) {
        m_sellerIdForNewItem = sellerId;
        m_urunFormu->urunuDuzelt(sellerId, productId);
        m_pages->setCurrentIndex(kTekilUrunEkle);
    });
    // "DETAYA GİT" ÜRÜNÜ DETAY KİPİNDE AÇIYOR.
    //
    // Aynı form ama ürün artık yayında: kategori, sistem kodu, barkod
    // ve satıcı kodu kilitli, pazaryeri kurulum kutusu yok, üstte iki
    // sekme var.
    connect(m_urunler, &ProductListPage::urunDetayiIstendi, this,
            [this](const QString &sellerId, const QString &productId) {
        m_sellerIdForNewItem = sellerId;
        m_urunFormu->urunDetayiniAc(sellerId, productId);
        m_pages->setCurrentIndex(kTekilUrunEkle);
    });
    // Kaydettikten sonra listeye dönülüyor: kullanıcı eklediği ürünü
    // listede görmek zorunda.
    connect(m_urunFormu, &ProductEditForm::kaydedildi, this, [this] {
        m_urunler->yenile();
        m_pages->setCurrentIndex(kAnaUrunler);
    });
    connect(m_urunFormu, &ProductEditForm::vazgecildi, this, [this] {
        m_pages->setCurrentIndex(kAnaUrunler);
    });
    // ŞABLONSUZ SATICI KISA YOLU: kullanıcı formu terk edip menüde
    // şablon ekranını aramak zorunda kalıyordu.
    connect(m_urunFormu, &ProductEditForm::aktarimSablonlariIstendi, this,
            [this] { navigateTo(kAktarimSablonlari); });
    connect(m_urunFormu, &ProductEditForm::yeniKalemIstendi, this,
            [this](const QString &sellerId) {
        m_kalemFormuDonus = kTekilUrunEkle;
        kalemFormunuAc(sellerId, QString());
    });

    aktarimSablonMenusunuYukle();

    // Menüdeki sabit sayıyla gerçek yer AYNI OLMAK ZORUNDA. Kaydığında
    // menü sessizce başka bir sayfayı açar; burada yüksek sesle söylüyor.
    Q_ASSERT(uretimRaporuSayfasi == kUretimRaporu);
    Q_ASSERT(tedarikRaporuSayfasi == kTedarikRaporu);
    if (uretimRaporuSayfasi != kUretimRaporu ||
        tedarikRaporuSayfasi != kTedarikRaporu) {
        qWarning("rapor sayfalarinin yeri kaydi: uretim=%d (beklenen %d), "
                 "tedarik=%d (beklenen %d)",
                 uretimRaporuSayfasi, kUretimRaporu,
                 tedarikRaporuSayfasi, kTedarikRaporu);
    }

    // Hareket yazıldı: kullanıcı o kalemin düzeltme sayfasına gidiyor.
    //
    // Girdiği tedarikçi, marka, maliyet ve KDV oranı kalemin üstünde son
    // kullanılan değer olarak duruyor; kullanıcı bunu kendi gözüyle
    // görüyor. Hareket geçmişi de o sayfada, yeni satır listede.
    connect(m_itemMovement, &ItemMovementPage::kaydedildi, this,
            [this](const QString &itemId, const QString &sellerId) {
        m_kalemFormuDonus = 2;
        kalemFormunuAc(sellerId, itemId);
        if (m_itemList) m_itemList->yenile();
        if (m_itemGroups) m_itemGroups->yenile();
    });

    // Kalem listesindeki "Düzelt" düğmesinden forma geçiş.
    connect(m_itemList, &ItemListPage::kalemDuzenlemeIstendi, this,
            [this](const QString &sellerId, const QString &itemId) {
        m_kalemFormuDonus = 2;
        kalemFormunuAc(sellerId, itemId);
    });

    // Kalem listesindeki "+ Yeni Kalem" düğmesinden forma geçiş. Satıcı
    // listede seçili olduğu için forma veriliyor ve satıcı satırı çıkmıyor.
    connect(m_itemList, &ItemListPage::yeniKalemIstendi, this,
            [this](const QString &sellerId) {
        m_kalemFormuDonus = 2;
        kalemFormunuAc(sellerId, QString());
    });
}

// aktarimSablonMenusunuYukle, Aktarım Şablonları alt menüsünü BAĞLI
// KANALLARDAN kurar.
//
// KANAL ADI KODA YAZILMIYOR: satırlar sunucunun döndüğü platform
// listesinden üretiliyor. Beşinci kanal bağlandığında bu kod
// değişmiyor.
void MainWindow::aktarimSablonMenusunuYukle()
{
    if (!m_sablonMenuLay) return;

    m_api->listPlatforms([this](bool ok, QJsonArray platformlar) {
        if (!m_sablonMenuLay) return;

        // Bekleme satırı ve önceki satırlar siliniyor.
        while (QLayoutItem *p = m_sablonMenuLay->takeAt(0)) {
            if (QWidget *w = p->widget()) {
                w->hide();
                w->deleteLater();
            }
            delete p;
        }

        int eklenen = 0;
        if (ok) {
            for (const auto &v : platformlar) {
                const QJsonObject pl = v.toObject();
                if (!pl["can_connect"].toBool()) continue;
                const QString kod = pl["key"].toString();
                const QString ad = pl["label"].toString().isEmpty()
                                       ? kod : pl["label"].toString();

                auto *btn = new QPushButton;
                btn->setObjectName("menuBtn");
                auto *bLay = new QHBoxLayout(btn);
                bLay->setContentsMargins(14, 0, 12, 0);
                bLay->setSpacing(0);

                auto *yazi = new QLabel(ad);
                yazi->setObjectName("leafText");
                yazi->setStyleSheet(
                    "color: #CFD8DC; background: transparent;"
                    "font-size: 13px; font-weight: 500;");
                yazi->setAttribute(Qt::WA_TransparentForMouseEvents);
                bLay->addWidget(yazi);
                bLay->addStretch();

                connect(btn, &QPushButton::clicked, this,
                        [this, kod, ad] {
                    m_aktarimSablonlari->kanaliAc(
                        kod, ad, m_sellerIdForNewItem);
                    navigateTo(kAktarimSablonlari);
                });

                m_sablonMenuLay->addWidget(btn);
                ++eklenen;
            }
        }

        if (eklenen == 0) {
            // BOŞ LİSTE YAZIYLA SÖYLENİYOR: boş bir alt menü "menü
            // bozuk" diye okunuyor.
            auto *bos = new QLabel(QString::fromUtf8(
                "   bağlı kanal yok"));
            bos->setStyleSheet(
                "color: rgba(255,255,255,0.45); background: transparent;"
                "font-size: 12px; padding: 6px 0px;");
            m_sablonMenuLay->addWidget(bos);
        }
    });
}

// kalemFormunuAc, kalem formu sayfasını kurup o sayfaya geçer.
//
// Form her açılışta YENİDEN kuruluyor: eski form siliniyor, kabın içine
// temizi konuyor. Böylece yarım kalmış bir kayıt bir sonraki açılışa
// sızmıyor ve "formu sıfırla" diye hataya açık bir iş yazılmıyor.
// tekilUrunFormunuAc, menüden "Tekil Ürün Ekle" seçildiğinde çalışıyor.
//
// DÜZELTME KİPİNDEN ÇIKARIYOR. Form sayfa yığınında TEK bir örnek
// olarak duruyor: "Ürünü Güncelle" onu düzeltme kipine alıyor ve
// kullanıcı başka bir sayfaya gidip menüden "Tekil Ürün Ekle" dediğinde
// o kip olduğu gibi duruyordu — ekranda bir önceki ürünün bilgileri ve
// "Sistemde Güncelle" düğmeleri açılıyordu.
//
// YARIM KALAN YENİ ÜRÜN SİLİNMİYOR. Kullanıcı ürün girerken sipariş
// gelip başka sayfaya geçebiliyor; dönüşte girdiği her şeyin gitmesi
// kabul edilemez. Bu yüzden yalnız DÜZELTME kipi sıfırlanıyor, yarım
// kalan yeni ürün formu olduğu gibi kalıyor.
void MainWindow::tekilUrunFormunuAc()
{
    if (m_urunFormu && m_urunFormu->duzeltmeKipinde()) {
        // SATICI KİMLİĞİ DE TEMİZLENİYOR: düzeltilen ürünün satıcısı
        // elde kalırsa yeni ürün o satıcıya kilitli açılıyor.
        m_sellerIdForNewItem.clear();
        m_urunFormu->yeniUrun();
    }
    navigateTo(kTekilUrunEkle);
}

void MainWindow::kalemFormunuAc(const QString &sellerId, const QString &itemId)
{
    if (!m_kalemFormuKabi) return;

    if (m_kalemFormu) {
        m_kalemFormuLayout->removeWidget(m_kalemFormu);
        m_kalemFormu->deleteLater();
        m_kalemFormu = nullptr;
    }

    m_kalemFormu = itemId.isEmpty()
        ? new ItemEditForm(m_api, sellerId)
        : ItemEditForm::duzelt(m_api, sellerId, itemId);
    m_kalemFormuLayout->addWidget(m_kalemFormu);

    // Kaydedilince listeye dönülüyor ve liste tazeleniyor: kullanıcı
    // kaydettiği kalemi görmek istiyor.
    // KAYDETTİKTEN SONRA SAYFADAN ÇIKILMIYOR.
    //
    // Önceden listeye dönülüyordu: kullanıcı bir alanı düzeltip
    // kaydettiğinde form kapanıyor, bir şey daha düzeltmek için aynı
    // kalemi baştan açması gerekiyordu. Başarı haberi de düğmenin
    // üstünde veriliyor; sayfanın kapanmasına gerek yok.
    //
    // Listeler yine de tazeleniyor: arkadaki sayfa bayat kalmıyor.
    connect(m_kalemFormu, &ItemEditForm::kaydedildi, this,
            [this](const QJsonObject &kalem) {
        if (m_itemList) m_itemList->yenile();
        if (m_itemGroups) m_itemGroups->yenile();
        if (m_itemGroupDetail) m_itemGroupDetail->yenile();

        // ÜRÜN FORMUNDAN GELİNDİYSE açılan kalem ürüne BAĞLANIYOR.
        // Kullanıcı kalemi zaten bağlamak için açmıştı; dönüşte onu
        // bir de elle aratmak boşuna iş.
        if (m_kalemFormuDonus == kTekilUrunEkle && m_urunFormu) {
            m_urunFormu->yeniAcilanKalemiBagla(kalem);
        }
    });

    // İçerik kutusunda satır değişti: arkadaki listeler bayatlamasın.
    connect(m_kalemFormu, &ItemEditForm::icerikDegisti, this, [this] {
        if (m_itemList) m_itemList->yenile();
        if (m_itemGroups) m_itemGroups->yenile();
        if (m_itemGroupDetail) m_itemGroupDetail->yenile();
    });

    // Vazgeçilince hiçbir şey tazelenmiyor, yalnız geri dönülüyor.
    connect(m_kalemFormu, &ItemEditForm::vazgecildi, this,
            [this] { navigateTo(m_kalemFormuDonus); });

    navigateTo(19);
}

QWidget *MainWindow::makePlaceholder(const QString &title,
                                      const QString &desc)
{
    auto *page = new QWidget;
    auto *lay = new QVBoxLayout(page);
    lay->setContentsMargins(32, 24, 32, 32);

    auto *t = new QLabel(title);
    t->setObjectName("pageTitle");
    lay->addWidget(t);

    auto *s = new QLabel(desc);
    s->setObjectName("pageSubtitle");
    lay->addWidget(s);
    lay->addSpacing(16);

    auto *card = new QWidget;
    card->setObjectName("card");
    card->setAttribute(Qt::WA_StyledBackground, true);
    auto *cl = new QVBoxLayout(card);
    cl->setContentsMargins(32, 40, 32, 40);

    auto *msg = new QLabel(
        QString::fromUtf8("Bu mod\303\274l yak\304\261nda aktif olacak."));
    msg->setStyleSheet("color:#90A4AE;font-size:15px;");
    msg->setAlignment(Qt::AlignCenter);
    cl->addWidget(msg);

    lay->addWidget(card);
    lay->addStretch();
    return page;
}

// ───────── Bölüm aç/kapat ─────────

void MainWindow::toggleSection(int idx)
{
    if (idx < 0 || idx >= m_sections.size()) return;
    auto &sec = m_sections[idx];
    sec.open = !sec.open;
    sec.container->setVisible(sec.open);

    QString arrow = sec.open ? QString(QChar(0x25BE))
                             : QString(QChar(0x25B8));
    auto *arrowLabel = sec.btn->findChild<QLabel *>("secArrow");
    if (arrowLabel)
        arrowLabel->setText(arrow);
}

// ───────── Alt menü aç/kapat ─────────

void MainWindow::toggleSubmenu(int idx)
{
    if (idx < 0 || idx >= m_submenus.size()) return;

    if (!m_expanded && m_submenus[idx].topLevel) {
        m_submenus[idx].open = true;
        toggleSidebar();
        return;
    }

    auto &sm = m_submenus[idx];
    sm.open = !sm.open;
    sm.container->setVisible(sm.open);

    QString arrow = sm.open ? QString(QChar(0x25BE))
                            : QString(QChar(0x25B8));
    auto *arrowLabel = sm.btn->findChild<QLabel *>("smArrow");
    if (arrowLabel)
        arrowLabel->setText(arrow);
}

// ───────── Sidebar toggle ─────────

void MainWindow::toggleSidebar()
{
    m_expanded = !m_expanded;

    auto restyle = [](QWidget *w) {
        w->style()->unpolish(w);
        w->style()->polish(w);
    };

    if (m_expanded) {
        m_sidebar->setFixedWidth(240);
        m_brandText->show();
        m_brandRow->setContentsMargins(12, 0, 12, 0);

        for (auto &sec : m_sections) {
            sec.btn->show();
            sec.container->setVisible(sec.open);
        }

        for (auto &sm : m_submenus) {
            sm.container->setVisible(sm.open);
            QString arrow = sm.open ? QString(QChar(0x25BE))
                                    : QString(QChar(0x25B8));
            auto *arrowL = sm.btn->findChild<QLabel *>("smArrow");
            if (arrowL) {
                arrowL->setText(arrow);
                arrowL->show();
            }
            auto labels = sm.btn->findChildren<QLabel *>();
            for (auto *lbl : labels) {
                if (lbl->objectName() != "smArrow")
                    lbl->show();
            }
            sm.btn->setText("");
            sm.btn->setProperty("collapsed", false);
            restyle(sm.btn);
            sm.btn->setToolTip("");
        }

        for (auto &item : m_items) {
            auto labels = item.btn->findChildren<QLabel *>();
            for (auto *lbl : labels)
                lbl->show();
            item.btn->setText("");
            item.btn->setProperty("collapsed", false);
            restyle(item.btn);
            item.btn->setToolTip("");
        }

        m_logoutBtn->setText(
            QString::fromUtf8("\xF0\x9F\x9A\xAA") +
            QString::fromUtf8("  \303\207\304\261k\304\261\305\237 Yap"));
        m_logoutBtn->setProperty("collapsed", false);
        restyle(m_logoutBtn);
        m_logoutBtn->setToolTip("");
    } else {
        m_sidebar->setFixedWidth(60);
        m_brandText->hide();
        m_brandRow->setContentsMargins(12, 0, 12, 0);

        for (auto &sec : m_sections) {
            sec.btn->hide();
            sec.container->show();
        }

        for (auto &sm : m_submenus) {
            sm.container->hide();
            if (sm.topLevel) {
                sm.btn->show();
                auto labels = sm.btn->findChildren<QLabel *>();
                for (auto *lbl : labels)
                    lbl->hide();
                sm.btn->setText(sm.icon);
                sm.btn->setProperty("collapsed", true);
                restyle(sm.btn);
                sm.btn->setToolTip(sm.text);
            }
        }

        for (auto &item : m_items) {
            if (item.topLevel) {
                item.btn->show();
                auto labels = item.btn->findChildren<QLabel *>();
                for (auto *lbl : labels)
                    lbl->hide();
                item.btn->setText(item.icon);
                item.btn->setProperty("collapsed", true);
                restyle(item.btn);
                item.btn->setToolTip(item.text);
            }
        }

        m_logoutBtn->setText(
            QString::fromUtf8("\xF0\x9F\x9A\xAA"));
        m_logoutBtn->setProperty("collapsed", true);
        restyle(m_logoutBtn);
        m_logoutBtn->setToolTip(
            QString::fromUtf8("\303\207\304\261k\304\261\305\237 Yap"));
    }
}

// ───────── Navigasyon ─────────

void MainWindow::navigateTo(int pageIndex)
{
    if (pageIndex < 0 || pageIndex >= m_pages->count()) return;
    m_pages->setCurrentIndex(pageIndex);

    for (int i = 0; i < m_items.size(); ++i) {
        if (m_items[i].page == pageIndex) {
            setActiveButton(i);
            return;
        }
    }
}

void MainWindow::setActiveButton(int index)
{
    auto restyle = [](QWidget *w) {
        w->style()->unpolish(w);
        w->style()->polish(w);
    };

    auto setLeafColor = [](QPushButton *btn, const QString &color) {
        if (auto *lbl = btn->findChild<QLabel *>("leafText")) {
            QString ss = lbl->styleSheet();
            ss.replace(QRegularExpression("color:\\s*#[0-9A-Fa-f]{6};"),
                       "color: " + color + ";");
            lbl->setStyleSheet(ss);
        }
    };

    if (m_activeIdx >= 0 && m_activeIdx < m_items.size()) {
        auto *old = m_items[m_activeIdx].btn;
        old->setProperty("active", false);
        restyle(old);
        setLeafColor(old, "#CFD8DC");
    }
    m_activeIdx = index;
    if (index >= 0 && index < m_items.size()) {
        auto *cur = m_items[index].btn;
        cur->setProperty("active", true);
        restyle(cur);
        setLeafColor(cur, "#4DD0E1");
    }
}

// ───────── Oturum ─────────

void MainWindow::onLogout()
{
    m_api->logout([this](bool) {
        auto *login = new LoginWindow;
        login->show();
        this->close();
        this->deleteLater();
    });
}

void MainWindow::onSessionExpired()
{
    QMessageBox::warning(this,
        QString::fromUtf8("Oturum S\303\274resi Doldu"),
        QString::fromUtf8("Oturumunuz sona erdi. "
            "L\303\274tfen tekrar giri\305\237 yap\304\261n."));

    TokenVault::clearAll();
    auto *login = new LoginWindow;
    login->show();
    this->close();
    this->deleteLater();
}

void MainWindow::geriGit()
{
    if (m_gezintiGecmisi.isEmpty()) return;
    const int hedef = m_gezintiGecmisi.takeLast();
    m_geriGidiyor = true;
    m_pages->setCurrentIndex(hedef);
    if (m_geriBtn) m_geriBtn->setVisible(!m_gezintiGecmisi.isEmpty());
}
