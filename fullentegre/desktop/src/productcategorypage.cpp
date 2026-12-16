// ROL:     DRIVING ADAPTER
//          Ürün Kategorileri ekranı.
// KALIP:   -

#include "productcategorypage.h"

#include "apiclient.h"
#include "categorychangebanner.h"
#include "categorysourcedialog.h"
#include "marketplacecategorydialog.h"
#include "dialogs.h"
#include "smartcategorybrowser.h"
#include "theme.h"

#include <QComboBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QIcon>
#include <QJsonArray>
#include <QJsonObject>
#include <QLabel>
#include <QPainter>
#include <QPainterPath>
#include <QPixmap>
#include <QSizePolicy>
#include <QPointer>
#include <QPushButton>
#include <QStackedWidget>
#include <QTreeWidget>
#include <QVBoxLayout>

namespace {

// kDal, ağaç düğümünde kategori verisini taşıyan rol.
constexpr int kDal = Qt::UserRole + 1;

// ayarSimgesi, ÜÇ YATAY SÜRGÜ simgesini çizerek üretir: üç ince çizgi,
// her birinin üzerinde farklı konumda bir yuvarlak tutamak.
//
// DİŞLİ ÇARK DEĞİL. Çark gövdesi ve dişleri dolu alanlardan oluşuyor;
// 17 piksele indiğinde dişler birbirine yapışıp lekeye dönüşüyordu.
// Sürgü simgesi ince çizgilerden oluştuğu için küçük boyutta da
// okunuyor ve bugünün arayüzlerinde "ayarlar" bu şekille anlatılıyor.
//
// YAZI KARAKTERİ KULLANILMIYOR. En eski hâlinde simge "⚙" karakteriydi
// ve karakterin şekli yazı tipine bağlıydı. Çizilen simge her kurulumda
// aynı duruyor ve düğmenin yazısıyla aynı rengi alıyor.
//
// `bosluk`, resmin SOL kenarına eklenen saydam şerittir. Düğme
// RightToLeft yerleşimle çalıştığı için simge yazının sağında duruyor;
// saydam şerit de ikisinin arasına düşüyor. Qt'nin stil sayfasında
// simge-yazı aralığını veren bir özellik yok, boşluk bu yüzden resmin
// kendisine katılıyor.
QIcon ayarSimgesi(const QColor &renk, int kenar, int bosluk)
{
    QPixmap resim(kenar + bosluk, kenar);
    resim.fill(Qt::transparent);

    QPainter boya(&resim);
    boya.setRenderHint(QPainter::Antialiasing, true);
    boya.translate(bosluk, 0);

    const double kalinlik = kenar * 0.078;  // çizgi kalınlığı
    const double solUc = kenar * 0.11;      // çizginin sol ucu
    const double sagUc = kenar * 0.89;      // çizginin sağ ucu
    const double tutamak = kenar * 0.105;   // tutamağın yarıçapı
    const double nefes = kenar * 0.048;     // tutamak ile çizgi arası

    // Tutamakların çizgi üzerindeki yeri birbirinden farklı: üçü aynı
    // hizada olsaydı simge üç çizgili bir liste gibi okunurdu.
    struct Surgu { double y; double x; };
    const Surgu surguler[] = {
        {kenar * 0.25, kenar * 0.66},
        {kenar * 0.50, kenar * 0.34},
        {kenar * 0.75, kenar * 0.58},
    };

    QPainterPath cizgiler;
    for (const Surgu &s : surguler) {
        cizgiler.addRoundedRect(
            QRectF(solUc, s.y - kalinlik / 2, sagUc - solUc, kalinlik),
            kalinlik / 2, kalinlik / 2);
    }

    // Önce tutamağın oturacağı yer çizgiden OYULUYOR, sonra tutamak
    // dolduruluyor: aradaki saydam halka tutamağı çizginin üstünde
    // duran ayrı bir parça gibi gösteriyor.
    QPainterPath oyuk;
    for (const Surgu &s : surguler)
        oyuk.addEllipse(QPointF(s.x, s.y), tutamak + nefes, tutamak + nefes);

    QPainterPath tutamaklar;
    for (const Surgu &s : surguler)
        tutamaklar.addEllipse(QPointF(s.x, s.y), tutamak, tutamak);

    boya.fillPath(cizgiler.subtracted(oyuk).united(tutamaklar), renk);
    boya.end();

    return QIcon(resim);
}

} // namespace

ProductCategoryPage::ProductCategoryPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ProductCategoryPage::araYuzuKur()
{
    setStyleSheet(QStringLiteral(R"(
        QWidget { background:#F5F7FA; }
        #pageTitle    { color:#1A2332; font-size:22px; font-weight:800; }
        #pageSubtitle { color:#64748B; font-size:13px; }

        #filtreKarti {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        QTreeWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; font-size:13px; color:#1A2332;
        }
        QTreeWidget::item { padding:9px 6px; }
        QTreeWidget::item:selected { background:#E0F2FE; color:#0F172A; }
        QHeaderView::section {
            background:#F8FAFC; color:#64748B; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:10px 8px; font-size:11px; font-weight:800;
            letter-spacing:0.4px;
        }

        QPushButton#primaryBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 18px;
            font-size:13px; font-weight:700;
        }
        QPushButton#primaryBtn:hover { background:#0284C7; }
        QPushButton#secondaryBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:9px 16px; font-size:13px; font-weight:600;
        }
        QPushButton#secondaryBtn:hover { background:#F3F6FA; }
        QPushButton#tehlikeBtn {
            background:#FFFFFF; color:#DC2626;
            border:1px solid #FCA5A5; border-radius:9px;
            padding:9px 16px; font-size:13px; font-weight:600;
        }
        QPushButton#tehlikeBtn:hover { background:#FEE2E2; }
        QPushButton#secondaryBtn:disabled, QPushButton#primaryBtn:disabled,
        QPushButton#tehlikeBtn:disabled {
            background:#F1F5F9; color:#94A3B8;
            border:1px solid #E6EAEF;
        }
        #listeBos { color:#94A3B8; font-size:13px; padding:26px; }
        #sayac    { color:#64748B; font-size:12px; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(28, 22, 28, 20);
    // Başlık bloğu ile kart arasındaki boşluk; başlık ve alt yazı
    // kendi aralarında DAHA DAR duruyor (aşağıda addSpacing).
    lay->setSpacing(14);

    // ── Başlık satırı ──
    //
    // BAŞLIK VE AYAR DÜĞMESİ AYNI HİZADA. Önceki hâlde ayar düğmesi
    // başlığın altındaki ayrı bir şeritteydi ve o şeridin asıl sakini
    // "+ Kategori Ekle / Güncelle / Sil" üçlüsüydü. Akıllı kaynakta o üçü
    // PASİF olduğu için sayfanın en dikkat çeken yerinde tıklanamayan bir
    // düğme duruyordu; üçü de kaldırıldı.
    //
    // Düzenleme eylemleri artık SATIRIN KENDİSİNDE (tablodaki Düzenle /
    // Sil düğmeleri): hangi kategoriye uygulanacağı orada belli, üstteki
    // şeritte değildi.
    {
        auto *baslikSatiri = new QWidget;
        baslikSatiri->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        auto *bLay = new QHBoxLayout(baslikSatiri);
        bLay->setContentsMargins(0, 0, 0, 0);
        bLay->setSpacing(10);

        auto *metinler = new QWidget;
        auto *mLay = new QVBoxLayout(metinler);
        mLay->setContentsMargins(0, 0, 0, 0);
        mLay->setSpacing(2);

        auto *baslik = new QLabel(QString::fromUtf8("Ürün Kategorileri"));
        baslik->setObjectName("pageTitle");
        // SABİT YÜKSEKLİK: etiketin dikey politikası varsayılan olarak
        // büyüyebiliyor ve liste gizlendiğinde artan yeri paylaşıp
        // başlığı ekranın ortasına itiyordu.
        baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        mLay->addWidget(baslik);

        auto *alt = new QLabel(QString::fromUtf8(
            "Sattığın ürünlerin sınıf ağacı. Ana kalemden AYRI: ana kalem "
            "depodaki kalemleri gruplar ve stok toplamı taşır, bu ağaç "
            "sattığın ürünleri sınıflar."));
        alt->setObjectName("pageSubtitle");
        alt->setWordWrap(true);
        alt->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        mLay->addWidget(alt);

        bLay->addWidget(metinler, 1);

        // KATEGORİ SAYACI BAŞLIK SATIRINDA DEĞİL: yol şeridinin yanında,
        // "Tüm Kategoriler (16 kategori)" olarak duruyor. Sayı, hangi
        // seviyede kaç kategori olduğunu söylüyor ve o bilgi listenin
        // başında anlamlı, sayfanın tepesinde değil.
        m_sayac = new QLabel;
        m_sayac->setObjectName("basliksayac");
        m_sayac->hide();

        // PAZARYERİ BİLDİRİMİ: ağaçların dördünde de ne olduğunu
        // gösteren pencereyi açıyor (ADR-0047 §5). Ayar düğmesinin
        // SOLUNDA: bildirim günlük bakılan bir şey, ayar nadiren.
        m_bildirimBtn = new QPushButton(
            QString::fromUtf8("Pazaryeri Kategori Bildirimi"));
        m_bildirimBtn->setObjectName("secondaryBtn");
        m_bildirimBtn->setCursor(Qt::PointingHandCursor);
        connect(m_bildirimBtn, &QPushButton::clicked,
                this, &ProductCategoryPage::bildirimleriAc);
        bLay->addWidget(m_bildirimBtn, 0, Qt::AlignVCenter);

        // SİMGE DÜĞMENİN İÇİNDE, yanında ayrı bir kutu olarak değil.
        // Önceki hâlinde ikisi iki ayrı kutuydu ve aynı pencereyi
        // açıyordu: yan yana duran iki kutu, iki ayrı iş yapıyormuş gibi
        // okunuyordu.
        m_ayarlarBtn = new QPushButton(QString::fromUtf8("Kategori Ayarları"));
        m_ayarlarBtn->setObjectName("secondaryBtn");
        m_ayarlarBtn->setCursor(Qt::PointingHandCursor);
        // SİMGE İKİ KATINDA ÇİZİLİP YARIYA İNDİRİLİYOR: 34 pikselde
        // çizilen kenarlar 17 piksele inerken yumuşuyor, doğrudan 17'de
        // çizilseydi ince çizgiler tırtıklı çıkardı.
        //
        // RESİM KARE DEĞİL: solunda 12 piksellik saydam şerit var, o da
        // yarıya inince 6 piksele düşüyor ve yazı ile simge arasındaki
        // boşluğu veriyor. Simge boyutu resmin oranını koruyor
        // (46 x 34 -> 23 x 17); kare verilseydi Qt resmi sıkıştırırdı.
        m_ayarlarBtn->setIcon(ayarSimgesi(QColor("#334155"), 34, 12));
        m_ayarlarBtn->setIconSize(QSize(23, 17));
        m_ayarlarBtn->setLayoutDirection(Qt::RightToLeft);
        connect(m_ayarlarBtn, &QPushButton::clicked,
                this, &ProductCategoryPage::ayarlariAc);
        bLay->addWidget(m_ayarlarBtn, 0, Qt::AlignVCenter);

        lay->addWidget(baslikSatiri);
    }

    // ── Değişiklik şeridi ──
    //
    // İŞLEM ŞERİDİNİN ALTINDA: okunmamış değişiklik varken sayfanın
    // içeriğinden önce görülmesi gerekiyor, ama sayfa başlığını da
    // aşağıya itmemeli.
    m_serit = new CategoryChangeBanner;
    connect(m_serit, &CategoryChangeBanner::okundu,
            this, [this](qint64 sira) {
        if (m_sellerId.isEmpty()) return;
        m_api->markCatalogCategoryChangesSeen(m_sellerId, sira,
            [](bool, QString) {
            // SONUÇ KULLANICIYA GÖSTERİLMİYOR: şerit zaten kapandı.
            // Sunucu reddederse sayfa yeniden açıldığında şerit geri
            // geliyor ve kullanıcı aynı düğmeye yeniden basıyor.
        });
    });
    lay->addWidget(m_serit);

    // ── İki kaynağın iki görünümü ──
    //
    // Sistem ağacı bir AĞAÇ görünümü: küçük ve tamamı tek yanıtta
    // geliyor. Akıllı kaynak SEVİYE SEVİYE gezilen bir tablo: yirmi
    // binden fazla kategori tek yanıtta taşınmıyor.
    m_yigin = new QStackedWidget;
    lay->addWidget(m_yigin, 1);

    auto *sistemSayfasi = new QWidget;
    auto *sistemLay = new QVBoxLayout(sistemSayfasi);
    sistemLay->setContentsMargins(0, 0, 0, 0);
    sistemLay->setSpacing(10);

    // ── Sistem ağacının düzenleme şeridi ──
    //
    // YALNIZ SİSTEM MODUNDA VAR. Akıllı kaynakta ağaç pazaryerinden
    // geliyor ve düzenlenemiyor; bu üç düğme orada pasif duruyordu ve
    // sayfanın en dikkat çeken yerini tıklanamayan bir düğme kaplıyordu.
    // Şerit yığının sistem sayfasının İÇİNDE olduğu için akıllı moda
    // geçilince kendiliğinden kayboluyor — gizleme kodu yazmak
    // gerekmiyor.
    {
        auto *duzenleSeridi = new QWidget;
        duzenleSeridi->setSizePolicy(QSizePolicy::Preferred,
                                     QSizePolicy::Fixed);
        auto *dLay = new QHBoxLayout(duzenleSeridi);
        dLay->setContentsMargins(0, 0, 0, 0);
        dLay->setSpacing(10);

        m_ekleBtn = new QPushButton(QString::fromUtf8("+ Kategori Ekle"));
        m_ekleBtn->setObjectName("primaryBtn");
        m_ekleBtn->setCursor(Qt::PointingHandCursor);
        connect(m_ekleBtn, &QPushButton::clicked,
                this, &ProductCategoryPage::kategoriEkle);
        dLay->addWidget(m_ekleBtn);

        m_duzeltBtn = new QPushButton(QString::fromUtf8("Güncelle"));
        m_duzeltBtn->setObjectName("secondaryBtn");
        m_duzeltBtn->setCursor(Qt::PointingHandCursor);
        connect(m_duzeltBtn, &QPushButton::clicked,
                this, &ProductCategoryPage::kategoriDuzelt);
        dLay->addWidget(m_duzeltBtn);

        m_silBtn = new QPushButton(QString::fromUtf8("Sil"));
        m_silBtn->setObjectName("dangerBtn");
        m_silBtn->setCursor(Qt::PointingHandCursor);
        connect(m_silBtn, &QPushButton::clicked,
                this, &ProductCategoryPage::kategoriSil);
        dLay->addWidget(m_silBtn);

        dLay->addStretch();
        sistemLay->addWidget(duzenleSeridi);
    }

    m_agac = new QTreeWidget;
    m_agac->setColumnCount(2);
    m_agac->setHeaderLabels({
        QString::fromUtf8("KATEGORİ"),
        QString::fromUtf8("ÜRÜN"),
    });
    m_agac->setRootIsDecorated(true);
    m_agac->setAlternatingRowColors(false);
    m_agac->header()->setSectionResizeMode(0, QHeaderView::Stretch);
    m_agac->header()->setSectionResizeMode(1, QHeaderView::ResizeToContents);
    sistemLay->addWidget(m_agac, 1);

    m_bos = new QLabel(QString::fromUtf8(
        "Henüz kategori yok. \"+ Kategori Ekle\" ile başlayabilirsin."));
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    // BOŞ DURUM YAZISI ARTAN YERİ ALIYOR (stretch 1).
    //
    // Ağaç gizlendiğinde artan yeri kimse almazsa QVBoxLayout onu
    // üstteki etiketlere dağıtıyor: başlık ile alt yazı arasında
    // yarım ekran boşluk açılıyordu.
    sistemLay->addWidget(m_bos, 1);

    m_yigin->addWidget(sistemSayfasi);

    m_akilli = new SmartCategoryBrowser;
    connect(m_akilli, &SmartCategoryBrowser::seviyeIstendi,
            this, &ProductCategoryPage::akilliSeviyeyiYukle);
    connect(m_akilli, &SmartCategoryBrowser::aramaIstendi,
            this, &ProductCategoryPage::akilliAra);
    m_yigin->addWidget(m_akilli);

    // ── Geri düğmesi sayfanın EN ÜSTÜNDE ──
    //
    // Düğmeyi ağaç görünümü kuruyor (hangi seviyeye dönüleceğini yalnız
    // o hesaplıyor), yerini sayfa seçiyor. Önceki hâlinde arama
    // kutusunun yanındaydı: sayfanın ortasında, aramayla aynı şeritte
    // duran bir gezinme düğmesi aramanın parçası gibi okunuyordu.
    //
    // insertWidget(0): sayfa başlığının da üstünde. Gizliyken
    // QVBoxLayout onu saymıyor, yani kökte boşluk bırakmıyor.
    if (auto *geri = m_akilli->geriDugmesi()) {
        lay->insertWidget(0, geri, 0, Qt::AlignLeft);
    }
}

// kaynakAyariniUygula, aktif kaynağa göre sayfayı yeniden çizer.
void ProductCategoryPage::kaynakAyariniUygula(const QJsonObject &ayar)
{
    m_kaynakAyari = ayar;
    m_mod = ayar["mode"].toString();

    // DÜZENLENEBİLİRLİĞİ SUNUCU SÖYLÜYOR, ekran mod adından çıkarmıyor:
    // yeni bir kaynak eklenirse ekranın kodu değişmiyor.
    const bool duzenlenebilir = ayar["editable"].toBool();

    m_ekleBtn->setEnabled(duzenlenebilir);
    m_duzeltBtn->setEnabled(duzenlenebilir);
    m_silBtn->setEnabled(duzenlenebilir);

    // PASİF DÜĞME SEBEBİNİ SÖYLÜYOR: tıklanmayan bir düğmenin neden
    // tıklanmadığı ekranda yazılı olmazsa kullanıcı bunu bir arıza
    // sanıyor.
    const QString sebep = duzenlenebilir
        ? QString()
        : QString::fromUtf8(
              "Bu ağaç pazaryerinden geliyor ve burada düzenlenemiyor. "
              "Kendi ağacını kurmak için Kategori Ayarları'ndan sistem "
              "kategorisine geç.");
    m_ekleBtn->setToolTip(sebep);
    m_duzeltBtn->setToolTip(sebep);
    m_silBtn->setToolTip(sebep);

    m_yigin->setCurrentWidget(duzenlenebilir
                                  ? m_yigin->widget(0)
                                  : static_cast<QWidget *>(m_akilli));

    // GERİ DÜĞMESİ YALNIZ AĞAÇ GÖRÜNÜMÜNDE. Sistem kategorisinde gezilen
    // bir seviye yok; düğme sayfa başlığının üstünde durduğu için
    // gizlenmezse başka bir ekranın düğmesi gibi kalırdı.
    if (auto *geri = m_akilli->geriDugmesi(); geri && duzenlenebilir) {
        geri->hide();
    }
}

void ProductCategoryPage::yenile()
{
    saticilariYukle();
}

// kaynagiYukle, hangi kaynağın açık olduğunu sunucuya sorar.
//
// SAYFA İÇERİĞİ BUNDAN SONRA İSTENİYOR: hangi uca gidileceği moda bağlı
// ve ikisini birlikte istemek yanlış tabloyu çizip hemen üstüne doğrusunu
// çizmek olurdu.
void ProductCategoryPage::kaynagiYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->getCatalogCategorySource(m_sellerId,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            // KAYNAK AYARI OKUNAMADIYSA sistem moduna düşülüyor: kendi
            // ağacımız her durumda okunabilir ve boş ekran göstermekten
            // iyi.
            QJsonObject varsayilan;
            varsayilan["mode"] = "system";
            varsayilan["editable"] = true;
            kaynakAyariniUygula(varsayilan);
            kategorileriYukle();
            return;
        }
        kaynakAyariniUygula(data);

        if (m_mod == "smart") {
            m_akilliUst.clear();
            akilliSeviyeyiYukle(QString());
        } else {
            kategorileriYukle();
        }
        degisiklikleriYukle();
    });
}

// akilliSeviyeyiYukle, akıllı kaynaktan bir seviye ister.
void ProductCategoryPage::akilliSeviyeyiYukle(const QString &ustKimlik)
{
    if (m_sellerId.isEmpty()) return;
    m_akilliUst = ustKimlik;
    m_api->listCatalogCategoryTree(m_sellerId, ustKimlik, QString(),
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data, QString hata) {
        if (!kendim) return;
        if (!ok) {
            // BOŞ TABLO DEĞİL, AÇIK HATA (ADR-0044 §9). "Kategori yok"
            // ile "kategoriler alınamadı" bambaşka iki durum.
            m_akilli->hataGoster(hata.isEmpty()
                ? QString::fromUtf8("Kategori kaynağına ulaşılamıyor. "
                                    "Ağaç gösterilemiyor.")
                : hata);
            m_sayac->clear();
            return;
        }
        m_akilli->seviyeyiCiz(data);
        const int adet = data["categories"].toArray().size();
        m_sayac->setText(QString::fromUtf8("%1 kategori").arg(adet));
    });
}

// akilliAra, arama metnini kaynağa gönderir.
void ProductCategoryPage::akilliAra(const QString &metin)
{
    if (m_sellerId.isEmpty()) return;
    // KUTU BOŞALINCA BULUNULAN SEVİYEYE DÖNÜLÜYOR: aramadan çıkmanın
    // başka bir yolu olmazsa kullanıcı sayfayı yeniden açmak zorunda
    // kalıyor.
    if (metin.isEmpty()) {
        akilliSeviyeyiYukle(m_akilliUst);
        return;
    }
    // İKİ HARFTEN KISA ARAMA SUNUCUYA GİTMİYOR: sunucu da reddediyor ve
    // hata yazısı göstermek kullanıcıya yanlış yaptığını söylüyor, oysa
    // henüz yazmaya devam ediyor.
    if (metin.size() < 2) return;

    m_api->searchCatalogCategoryTree(m_sellerId, metin, QString(),
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_akilli->hataGoster(hata.isEmpty()
                ? QString::fromUtf8("Arama yapılamadı.") : hata);
            return;
        }
        m_akilli->aramaSonucuCiz(data);
    });
}

// degisiklikleriYukle, görülmemiş ağaç değişikliklerini ister.
void ProductCategoryPage::degisiklikleriYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->listCatalogCategoryChanges(m_sellerId,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        // BAŞARISIZLIK SESSİZ GEÇİYOR: şerit bir ek bilgi, sayfanın
        // kendisi değil. Alınamadığını yazmak asıl işi gölgeliyor.
        if (!ok) return;
        m_serit->degisiklikleriCiz(data);
    });
}

// bildirimleriAc, pazaryeri kategori bildirimi penceresini açar
// (ADR-0047 §5).
//
// VERİ ÖNCE ÇEKİLİYOR, SONRA PENCERE AÇILIYOR. Pencere kendi isteğini
// atsaydı boş açılıp sonradan dolardı; kullanıcı boş bir pencere görüp
// "bildirim yok" sanabilirdi.
void ProductCategoryPage::bildirimleriAc()
{
    if (m_sellerId.isEmpty()) return;

    m_api->listCatalogMarketplaceCategoryReport(m_sellerId,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this,
                        QString::fromUtf8("Pazaryeri Kategori Bildirimi"),
                        QString::fromUtf8(
                            "Bildirimler alınamadı. Arka uca ulaşılamıyor "
                            "olabilir."));
            return;
        }
        MarketplaceCategoryDialog pencere(data, this);
        pencere.exec();
    });
}

// ayarlariAc, kaynak seçim penceresini açar.
void ProductCategoryPage::ayarlariAc()
{
    if (m_kaynakAyari.isEmpty()) {
        uyariKutusu(this, QString::fromUtf8("Kategori Ayarları"),
                    QString::fromUtf8("Kaynak ayarı okunamadı. Sayfayı "
                                      "yenileyip yeniden dene."));
        return;
    }

    CategorySourceDialog pencere(m_kaynakAyari, this);
    if (pencere.exec() != QDialog::Accepted) return;
    if (!pencere.degistiMi()) return;

    const QString yeniMod = pencere.secilenMod();
    m_api->setCatalogCategorySource(m_sellerId, yeniMod,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Kategori Ayarları"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Kaynak değiştirilemedi.")
                            : hata);
            return;
        }
        kaynakAyariniUygula(data);
        if (m_mod == "smart") {
            m_akilliUst.clear();
            akilliSeviyeyiYukle(QString());
        } else {
            kategorileriYukle();
        }
        degisiklikleriYukle();
    });
}

void ProductCategoryPage::saticilariYukle()
{
    m_api->listCatalogSellers([this, kendim = QPointer<ProductCategoryPage>(this)]
                              (bool ok, QJsonArray sellers) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        if (!ok) return;
        if (sellers.isEmpty()) return;
        // KİMLİĞİ EKRAN SEÇİYOR, kullanıcı değil. Ağaç satıcıya göre
        // değişen bir liste değil; satıcı kimliği yalnız isteğin
        // sahipliğini kurmak için gidiyor.
        m_sellerId = sellers[0].toObject()["id"].toString();
        kaynagiYukle();
    });
}

void ProductCategoryPage::kategorileriYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_api->listCatalogProductCategories(m_sellerId,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            m_agac->clear();
            m_bos->setText(QString::fromUtf8("Kategoriler alınamadı."));
            m_bos->show();
            return;
        }
        agaciCiz(data["categories"].toArray());
    });
}

void ProductCategoryPage::agaciCiz(const QJsonArray &kategoriler)
{
    m_agac->clear();
    m_duzKategoriler = QJsonArray();

    for (const auto &v : kategoriler) {
        dalCiz(v.toObject(), nullptr);
    }
    m_agac->expandAll();

    const bool bosMu = kategoriler.isEmpty();
    m_bos->setVisible(bosMu);
    m_agac->setVisible(!bosMu);
    m_sayac->setText(QString::fromUtf8("%1 kategori")
                         .arg(m_duzKategoriler.size()));
}

void ProductCategoryPage::dalCiz(const QJsonObject &kategori, QTreeWidgetItem *ust)
{
    auto *dugum = ust ? new QTreeWidgetItem(ust) : new QTreeWidgetItem(m_agac);
    dugum->setText(0, kategori["name"].toString());

    const int urunSayisi = kategori["product_count"].toInt();
    // SIFIR ÜRÜN BOŞ GÖSTERİLİYOR: "0" yazmak kategoriyi hatalı gibi
    // gösteriyor, oysa yeni açılmış bir kategoride doğal durum.
    dugum->setText(1, urunSayisi > 0 ? QString::number(urunSayisi) : QString());
    dugum->setTextAlignment(1, Qt::AlignRight | Qt::AlignVCenter);
    dugum->setData(0, kDal, kategori);

    // Düz liste üst kutusunu doldururken ve alt ağaç çıkarırken gerekiyor.
    QJsonObject duz = kategori;
    duz.remove("children");
    m_duzKategoriler.append(duz);

    for (const auto &c : kategori["children"].toArray()) {
        dalCiz(c.toObject(), dugum);
    }
}

QJsonObject ProductCategoryPage::secilen() const
{
    auto *dugum = m_agac->currentItem();
    if (!dugum) return {};
    return dugum->data(0, kDal).toJsonObject();
}

void ProductCategoryPage::ustSecenekleriniDoldur(QComboBox *kutu,
                                                 const QString &haricID) const
{
    kutu->clear();
    kutu->addItem(QString::fromUtf8("(üst kategori yok — kök)"), QString());

    // HARİÇ TUTULAN ALT AĞAÇ: kategori kendi altına taşınamıyor. Seçeneği
    // hiç göstermemek, seçtirip sonra reddetmekten iyi.
    QStringList haric;
    if (!haricID.isEmpty()) {
        haric << haricID;
        // Alt ağaç düz listeden çıkarılıyor: üstü hariçteyse kendisi de
        // haricte. Liste ağaç sırasında olduğu için tek geçiş yetiyor.
        for (const auto &v : m_duzKategoriler) {
            const auto k = v.toObject();
            if (haric.contains(k["parent_id"].toString())) {
                haric << k["id"].toString();
            }
        }
    }

    for (const auto &v : m_duzKategoriler) {
        const auto k = v.toObject();
        const QString id = k["id"].toString();
        if (haric.contains(id)) continue;
        kutu->addItem(k["name"].toString(), id);
    }
}

void ProductCategoryPage::kategoriEkle()
{
    if (m_sellerId.isEmpty()) {
        uyariKutusu(this, QString::fromUtf8("Kategori"),
                    QString::fromUtf8("Önce satıcı seçin."));
        return;
    }

    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni kategori"),
        QString::fromUtf8("Sattığın ürünlerin sınıfı. Ana kalemden ayrı: "
                          "bu ağaç ileride pazaryeri kategorisine eşlenecek."),
        QString::fromUtf8("Kategori adı"),
        QString::fromUtf8("örnek: Bebek Bakım"),
        QString::fromUtf8("Kategoriyi Ekle"));
    if (ad.isEmpty()) return;

    // ÜST KATEGORİ AĞAÇTA SEÇİLİ OLANDAN geliyor: kullanıcı nereye
    // ekleyeceğini önce ağaçta gösteriyor, sonra adı yazıyor.
    const QJsonObject ust = secilen();

    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["name"] = ad;
    if (!ust.isEmpty()) body["parent_id"] = ust["id"].toString();

    m_api->createCatalogProductCategory(body,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Kategori"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Kategori eklenemedi.")
                            : hata);
            return;
        }
        kategorileriYukle();
    });
}

void ProductCategoryPage::kategoriDuzelt()
{
    const QJsonObject k = secilen();
    if (k.isEmpty()) {
        uyariKutusu(this, QString::fromUtf8("Kategori"),
                    QString::fromUtf8("Önce ağaçtan bir kategori seçin."));
        return;
    }

    const QString ad = metinKutusu(
        this, QString::fromUtf8("Kategoriyi güncelle"),
        QString::fromUtf8("Yeni adı yaz. Ağaçtaki yeri değişmiyor."),
        QString::fromUtf8("Kategori adı"), k["name"].toString(),
        QString::fromUtf8("Kaydet"));
    if (ad.isEmpty()) return;

    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["name"] = ad;
    // ÜST KATEGORİ AYNI KALIYOR: bu kutu yalnız adı soruyor. Taşıma ayrı
    // bir iş ve kazara yapılmamalı.
    body["parent_id"] = k["parent_id"].toString();

    m_api->updateCatalogProductCategory(k["id"].toString(), body,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Kategori"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Kategori güncellenemedi.")
                            : hata);
            return;
        }
        kategorileriYukle();
    });
}

void ProductCategoryPage::kategoriSil()
{
    const QJsonObject k = secilen();
    if (k.isEmpty()) {
        uyariKutusu(this, QString::fromUtf8("Kategori"),
                    QString::fromUtf8("Önce ağaçtan bir kategori seçin."));
        return;
    }

    const int urunSayisi = k["product_count"].toInt();
    // ONAY NEYİN SİLİNECEĞİNİ DEĞİL, NEYİN KALACAĞINI anlatıyor: ürünler
    // silinmiyor, kategorisiz kalıyor. İkisi bambaşka şeyler.
    QString aciklama = QString::fromUtf8(
        "Kategori siliniyor. ÜRÜNLER SİLİNMİYOR — kategorisiz kalıyorlar "
        "ve listede durmaya devam ediyorlar.\n\n"
        "Alt kategoriler de silinmiyor; ağacın köküne çıkıyorlar.");
    if (urunSayisi > 0) {
        aciklama += QString::fromUtf8("\n\n%1 ürün kategorisiz kalacak.")
                        .arg(urunSayisi);
    }

    if (!onayKutusu(this, QString::fromUtf8("Kategoriyi sil"),
                    QString::fromUtf8("\"%1\" silinsin mi?")
                        .arg(k["name"].toString()),
                    aciklama, QString::fromUtf8("Evet, sil"))) {
        return;
    }

    m_api->deleteCatalogProductCategory(k["id"].toString(), m_sellerId,
        [this, kendim = QPointer<ProductCategoryPage>(this)]
        (bool ok, int kategorisizKalan, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Kategori"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Kategori silinemedi.")
                            : hata);
            return;
        }
        if (kategorisizKalan > 0) {
            uyariKutusu(this, QString::fromUtf8("Kategori silindi"),
                        QString::fromUtf8("%1 ürün kategorisiz kaldı. "
                                          "Ürünler sayfasından yeni kategori "
                                          "verebilirsin.")
                            .arg(kategorisizKalan));
        }
        kategorileriYukle();
    });
}
