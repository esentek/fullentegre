// ROL:     DRIVING ADAPTER
//          Üretim ve Tedarik raporu sayfası. Başlık reportpage.h içinde.
// KALIP:   -

#include "reportpage.h"

#include "apiclient.h"
#include "dialogs.h"
#include "movementdetaildialog.h"
#include "productiondetaildialog.h"

#include <QCalendarWidget>
#include <QCheckBox>
#include <QComboBox>
#include <QDate>
#include <QDateEdit>
#include <QFontMetrics>
#include <QLocale>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPointer>
#include <QPushButton>
#include <QTableWidget>
#include <QUrlQuery>
#include <QVBoxLayout>

namespace {

// Kolonlar. Numara yerine AD: on kolonu elle sayarken biri kayınca hepsi
// kayıyor ve hata ancak ekranda görülüyor.
enum RaporKolon {
    // SEVKİYAT NUMARASI EN BAŞTA: aynı numarayı taşıyan satırlar tek
    // sevkiyattan çıkmış demek ve kullanıcı önce onu arıyor.
    KolonSevkiyat = 0,
    // TARİH HEMEN SONRA: "ne zaman oldu" en çok sorulan ikinci soru.
    KolonTarih    = 1,
    KolonKalem    = 2,
    KolonKod      = 3,
    KolonMiktar   = 4,
    KolonBirim    = 5,
    KolonMaliyet  = 6,
    KolonToplam   = 7,
    KolonYeniStok = 8,
    KolonNot      = 9,
    KolonTur      = 10,
    KolonIslem    = 11,
    KolonSayisi   = 12,
};

const int kSatirYuksekligi = 44;

// kisaSayi, sunucunun altı ondalıklı sayısını okunur hâle getiriyor.
//
// Sunucu "44.000000" yazıyor; ekranda okunan sayı "44" olmalı. Altı sıfır
// bilgi taşımıyor, yalnız kolonu şişiriyor ve gözü yoruyor.
//
// Sayı olmayan metin OLDUĞU GİBİ dönüyor: sunucu bir gün başka bir şey
// yazarsa onu sıfıra çevirmek bilgiyi uydurmak olurdu.
QString kisaSayi(const QString &ham, int azamiBasamak = 2)
{
    const QString s = ham.trimmed();
    if (s.isEmpty()) return QString();
    bool oldu = false;
    const double d = s.toDouble(&oldu);
    if (!oldu) return s;
    QString out = QString::number(d, 'f', azamiBasamak);
    if (out.contains('.')) {
        while (out.endsWith('0')) out.chop(1);
        if (out.endsWith('.')) out.chop(1);
    }
    return out;
}

// sayfaStili, bu sayfanın bütün görünüm kuralları, tek çağrıda.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #rapor { background: transparent; }

        #pageTitle {
            color:#1A2332; font-size:24px; font-weight:800;
            padding-bottom:2px;
        }
        #pageSubtitle { color:#64748B; font-size:13px; }

        #suzgecKart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #suzgecEtiket {
            color:#64748B; font-size:11px; font-weight:800;
            letter-spacing:0.4px;
        }

        QLineEdit#suzgecKutu, QComboBox#suzgecKutu, QDateEdit#suzgecKutu {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:7px 10px;
            color:#1A2332; font-size:13px;
        }
        QLineEdit#suzgecKutu:focus, QComboBox#suzgecKutu:focus,
        QDateEdit#suzgecKutu:focus { border:1px solid #2F6FED; }
        QComboBox#suzgecKutu::drop-down { border:none; width:22px; }

        /* Tarih kutusunun oku DÜĞMEYE benziyor: kendiliğinden gelen ok
           çizginin içinde kayboluyor ve kullanıcı tıklanacak bir yer
           olduğunu görmüyor — takvim de bu yüzden hiç açılmıyor. */
        QDateEdit#suzgecKutu { padding-right:2px; }
        QDateEdit#suzgecKutu::drop-down {
            subcontrol-origin: padding;
            subcontrol-position: center right;
            width:26px; background:#F1F5F9;
            border-left:1px solid #D8DEE6;
            border-top-right-radius:7px; border-bottom-right-radius:7px;
        }
        QDateEdit#suzgecKutu::drop-down:hover { background:#E2E8F0; }

        /* Açılır listeler ÜST SEVİYE pencere: sayfanın stili onlara
           kendiliğinden ulaşmıyor. */
        QComboBox QAbstractItemView {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:4px;
            selection-background-color:#E8F0FE;
            selection-color:#1A2332; outline:none;
            alternate-background-color:#FAFBFD;
        }
        /* Satırlar birbirinden AYRI duruyor: adın nerede bitip stok
           kodunun nerede başladığı sıkışık listede okunmuyor. */
        QComboBox QAbstractItemView::item {
            min-height:30px; padding:5px 10px;
            border-bottom:1px solid #F1F5F9;
            color:#1A2332;
        }
        QComboBox QAbstractItemView::item:selected {
            background:#E8F0FE; color:#1A2332;
        }
        QComboBox QAbstractItemView::item:hover {
            background:#F3F6FA;
        }

        QCalendarWidget { background:#FFFFFF; }
        QCalendarWidget QWidget#qt_calendar_navigationbar {
            background:#F6F8FA; border-bottom:1px solid #E6EAEF;
        }
        QCalendarWidget QToolButton {
            color:#1A2332; background:transparent; border:none;
            font-size:13px; font-weight:700; padding:6px 10px;
        }
        QCalendarWidget QToolButton:hover { background:#E8F0FE; }
        QCalendarWidget QAbstractItemView {
            background:#FFFFFF; color:#1A2332;
            selection-background-color:#2F6FED;
            selection-color:#FFFFFF; outline:none;
            font-size:13px;
        }
        QCalendarWidget QAbstractItemView:disabled { color:#C2CBD8; }

        QPushButton#araBtn {
            background:#2F6FED; color:#FFFFFF; border:none;
            border-radius:9px; padding:8px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#araBtn:hover { background:#2a63d4; }
        QPushButton#temizleBtn {
            background:#FFFFFF; color:#475569;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:8px 18px; font-size:13px; font-weight:700;
        }
        QPushButton#temizleBtn:hover { background:#F3F6FA; }

        QTableWidget#raporTablo {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; gridline-color:transparent;
            font-size:13px;
            selection-background-color:#F1F6FF;
            selection-color:#1A2332;
            alternate-background-color:#FAFBFD;
        }
        QTableWidget#raporTablo::item {
            padding:4px 10px;
            border-bottom:1px solid #EEF2F7;
            color:#1A2332;
        }

        QPushButton#detayBtn {
            background:#FFFFFF; color:#2F6FED;
            border:1px solid #CBD9F5; border-radius:8px;
            padding:5px 12px; font-size:12px; font-weight:700;
        }
        QPushButton#detayBtn:hover { background:#EFF5FF; }
        QTableWidget#raporTablo QHeaderView::section {
            background:#F6F8FA; color:#64748B;
            border:none; border-bottom:1px solid #E6EAEF;
            padding:12px 12px;
            font-size:11px; font-weight:800; letter-spacing:0.4px;
        }

        #raporBos { color:#94A3B8; padding:24px; font-size:13px; }

        #raporSuzgec { color:#475569; font-size:12px; }

        #toplamSerit {
            background:#F6F8FA; border:1px solid #E6EAEF;
            border-radius:12px; padding:12px 16px;
            color:#1A2332; font-size:14px; font-weight:800;
        }

        #raporHata {
            color:#B42318; background:#FEF3F2;
            border:1px solid #FECDCA; border-radius:8px;
            padding:8px 10px; font-size:12px;
        }
    )");
}

// takvimKutusu, takvimi açılan bir tarih kutusu kurar.
//
// Qt'nin kendi açılır takvimi kutuya BAĞLI DEĞİL: setCalendarWidget ile
// elle verilmediğinde sistemin varsayılanı geliyor ve sayfanın stil
// kuralları ona ulaşmıyor — takvim ya hiç görünmüyor ya okunmuyor.
// Yazı da Türkçe burada: ay adları İngilizce gelmesin.
QDateEdit *takvimKutusu(const QDate &baslangic)
{
    auto *kutu = new QDateEdit(baslangic);
    kutu->setObjectName("suzgecKutu");
    kutu->setDisplayFormat("dd.MM.yyyy");
    kutu->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
    kutu->setCalendarPopup(true);

    auto *takvim = new QCalendarWidget(kutu);
    takvim->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
    takvim->setGridVisible(false);
    takvim->setVerticalHeaderFormat(QCalendarWidget::NoVerticalHeader);
    takvim->setFirstDayOfWeek(Qt::Monday);
    kutu->setCalendarWidget(takvim);

    kutu->setToolTip(QString::fromUtf8(
        "Tarihi yazabilirsin ya da sağdaki oka basıp takvimden "
        "seçebilirsin."));
    return kutu;
}

// alanKutusu, etiketli bir süzgeç alanı kurar.
QWidget *alanKutusu(const QString &etiket, QWidget *alan)
{
    auto *kap = new QWidget;
    auto *lay = new QVBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(5);
    auto *et = new QLabel(etiket);
    et->setObjectName("suzgecEtiket");
    lay->addWidget(et);
    lay->addWidget(alan);
    return kap;
}

} // namespace

ReportPage::ReportPage(ApiClient *api, Tur tur, QWidget *parent)
    : QWidget(parent), m_api(api), m_tur(tur)
{
    araYuzuKur();
}

void ReportPage::araYuzuKur()
{
    setObjectName("rapor");
    setStyleSheet(sayfaStili());

    const bool uretim = m_tur == Tur::Uretim;

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 28);
    lay->setSpacing(0);

    auto *baslik = new QLabel(uretim ? QString::fromUtf8("Üretim Raporu")
                                     : QString::fromUtf8("Tedarik Raporu"));
    baslik->setObjectName("pageTitle");
    baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(baslik);

    auto *alt = new QLabel(uretim
        ? QString::fromUtf8(
            "Kendi ürettiğin kalemler: ne zaman, ne kadar ve kaça mal oldu. "
            "Dışarıdan aldığın mal burada görünmez — o Tedarik Raporu'nda.")
        : QString::fromUtf8(
            "Dışarıdan aldığın mal: kimden, ne zaman, kaça. Kendi "
            "ürettiklerin burada görünmez — onlar Üretim Raporu'nda."));
    alt->setObjectName("pageSubtitle");
    alt->setWordWrap(true);
    alt->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(alt);
    lay->addSpacing(18);

    lay->addWidget(suzgecKutusu());
    lay->addSpacing(14);

    // ── Tablo ──
    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setObjectName("raporTablo");
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("Sevkiyat no"),
        QString::fromUtf8("Tarih"),
        QString::fromUtf8("Kalem adı"),
        QString::fromUtf8("Stok kodu"),
        QString::fromUtf8("Miktar"),
        QString::fromUtf8("Birim"),
        uretim ? QString::fromUtf8("Üretim maliyeti")
               : QString::fromUtf8("Birim fiyat"),
        QString::fromUtf8("Toplam maliyet"),
        QString::fromUtf8("Yeni güncel stok"),
        QString::fromUtf8("Not"),
        QString::fromUtf8("Sevkiyat türü"),
        QString::fromUtf8("İşlemler"),
    });

    // KOLON GENİŞLİKLERİ içeriğe göre: elle verilen sabit genişlikte
    // "Üretim maliyeti" başlığı "İretim maliyet" diye kırpılıyordu.
    // ResizeToContents başlığın kendi genişliğini de hesaba katıyor.
    auto *basliklar = m_tablo->horizontalHeader();
    basliklar->setStretchLastSection(false);
    // ASGARİ GENİŞLİK başlığın okunabildiği genişlik. Pencere daraldığında
    // kolonlar başlığı kırpana kadar küçülmüyor; yatay kaydırma çubuğu
    // çıkıyor. Kırpılmış başlık okunmaz, kaydırma çubuğu okunur.
    basliklar->setMinimumSectionSize(112);
    basliklar->setSectionResizeMode(QHeaderView::ResizeToContents);
    // Kalem adı kalan yeri dolduruyor: en uzun ve en çok okunan kolon.
    basliklar->setSectionResizeMode(KolonKalem, QHeaderView::Stretch);
    basliklar->setSectionResizeMode(KolonNot, QHeaderView::Interactive);
    basliklar->resizeSection(KolonNot, 150);
    // İşlemler kolonunun genişliği DÜĞMENİN KENDİ ölçüsünden geliyor.
    //
    // Elle verilen sayı yazı tipi ya da düğme yazısı değişince düğmeyi
    // kırpıyor — hareket geçmişinde boş çizilen düğmelerin sebebi buydu.
    basliklar->setSectionResizeMode(KolonIslem, QHeaderView::Fixed);
    //
    // Ölçü YAZININ KENDİSİNDEN: çizilmemiş bir düğmenin sizeHint'i stil
    // uygulanmadan hesaplanıyor ve gerçeğinden dar çıkıyor — düğme
    // "Detayı Gö" diye kırpılıyordu. Yazının genişliğine düğmenin
    // dolgusu, kenarlığı ve hücrenin kendi boşluğu ekleniyor.
    {
        const QFontMetrics fm(font());
        const int yazi = fm.horizontalAdvance(QString::fromUtf8("Detayı Gör"));
        basliklar->resizeSection(KolonIslem, yazi + 72);
    }

    // Başlık ORTALANIYOR: veriyi ortalayıp başlığı solda bırakmak
    // "sütunla satır uyuşmuyor" görüntüsünün kendisi.
    basliklar->setDefaultAlignment(Qt::AlignCenter);
    for (int k : {KolonKalem, KolonNot}) {
        if (auto *h = m_tablo->horizontalHeaderItem(k)) {
            h->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
        }
    }

    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->setShowGrid(false);
    // Satırlar bir açık bir beyaz: on kolonlu tabloda gözün satırı
    // kaybetmemesi için.
    m_tablo->setAlternatingRowColors(true);
    m_tablo->verticalHeader()->setDefaultSectionSize(kSatirYuksekligi);

    // ÜRETİM RAPORUNDA maliyet ve not DÜZENLENEBİLİR, miktar değil.
    //
    // Miktar defterdeki hareketin konusu: burada değiştirilse kayıt ile
    // hareketler ayrışır ve bakiye sessizce yanlış kalır. Miktar
    // düzeltmesi hareket geçmişindeki Düzelt ile yapılıyor — eski satır
    // geri çekilip yenisi yazılarak.
    m_tablo->setEditTriggers(uretim
        ? (QAbstractItemView::DoubleClicked | QAbstractItemView::EditKeyPressed)
        : QAbstractItemView::NoEditTriggers);
    if (uretim) {
        connect(m_tablo, &QTableWidget::cellChanged, this, [this](int r, int c) {
            if (m_cizimSuruyor) return;
            if (c == KolonMaliyet || c == KolonNot) maliyetiKaydet(r);
        });
    }
    lay->addWidget(m_tablo, 1);

    // BOŞ YAZISI TABLONUN YERİNİ ALIYOR ve onun esnekliğini de
    // devralıyor. Esnekliği olmazsa tablo gizlendiğinde boşluğu kimse
    // doldurmuyor; artan yer en alttaki toplam şeridine kalıyor ve
    // şerit bir karış yükseliyordu.
    m_bos = new QLabel(QString::fromUtf8("Bu süzgece uyan kayıt yok."));
    m_bos->setObjectName("raporBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Expanding);
    m_bos->hide();
    lay->addWidget(m_bos, 1);

    m_hata = new QLabel;
    m_hata->setObjectName("raporHata");
    m_hata->setWordWrap(true);
    m_hata->hide();
    lay->addWidget(m_hata);

    lay->addSpacing(12);
    m_toplam = new QLabel;
    m_toplam->setObjectName("toplamSerit");
    m_toplam->setAttribute(Qt::WA_StyledBackground, true);
    // Şerit KENDİ boyunda kalıyor: artan yeri o yutmamalı.
    m_toplam->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_toplam);
}

QWidget *ReportPage::suzgecKutusu()
{
    auto *kart = new QWidget;
    kart->setObjectName("suzgecKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    auto *dis = new QVBoxLayout(kart);
    dis->setContentsMargins(18, 14, 18, 16);
    dis->setSpacing(12);

    {
        auto *ust = new QHBoxLayout;
        ust->setSpacing(14);

        m_satici = new QComboBox;
        m_satici->setObjectName("suzgecKutu");
        m_satici->setView(new QListView);
        m_satici->setMinimumWidth(200);
        connect(m_satici, &QComboBox::currentIndexChanged, this, [this] {
            m_sellerId = m_satici->currentData().toString();
            kalemleriYukle();
            raporuYukle();
        });
        ust->addWidget(alanKutusu(QString::fromUtf8("SATICI"), m_satici), 2);

        m_kalem = new QComboBox;
        m_kalem->setObjectName("suzgecKutu");
        m_kalem->setView(new QListView);
        m_kalem->setMinimumWidth(240);
        // Açılan liste KUTUDAN GENİŞ: kalem adı + stok kodu kutunun
        // genişliğine sığmıyor ve her satır "Siyah Poşet  ·  SP-0..."
        // diye kırpılıyordu.
        m_kalem->view()->setMinimumWidth(420);
        m_kalem->view()->setTextElideMode(Qt::ElideRight);
        m_kalem->setMaxVisibleItems(14);
        m_kalem->addItem(QString::fromUtf8("(bütün kalemler)"), QString());
        ust->addWidget(alanKutusu(QString::fromUtf8("KALEM"), m_kalem), 3);

        if (m_tur == Tur::Uretim) {
            m_personel = new QComboBox;
            m_personel->setObjectName("suzgecKutu");
            m_personel->setView(new QListView);
            m_personel->setMinimumWidth(180);
            // ŞİMDİLİK YER TUTUCU: üretim personelinin nerede duracağına
            // henüz karar verilmedi (iş ortağı mı, sistem kullanıcısı mı).
            // Kutu şimdiden duruyor ki rapor ekranının yerleşimi sonradan
            // değişmesin.
            m_personel->addItem(QString::fromUtf8("(bütün personel)"),
                                QString());
            m_personel->setToolTip(QString::fromUtf8(
                "Üretimi yapan kişi.\n\n"
                "Henüz kişi listesi bağlanmadı: personelin nerede duracağı "
                "(iş ortağı mı, sistem kullanıcısı mı) kararlaşmadı. Kutu "
                "şimdiden burada ki yerleşim sonradan değişmesin."));
            m_personelSatiri =
                alanKutusu(QString::fromUtf8("ÜRETİM PERSONELİ"), m_personel);
            ust->addWidget(m_personelSatiri, 2);
        }
        dis->addLayout(ust);
    }

    {
        auto *altSatir = new QHBoxLayout;
        altSatir->setSpacing(14);

        m_baslangic = takvimKutusu(QDate::currentDate().addMonths(-1));
        altSatir->addWidget(
            alanKutusu(QString::fromUtf8("BAŞLANGIÇ"), m_baslangic), 1);

        m_bitis = takvimKutusu(QDate::currentDate());
        altSatir->addWidget(alanKutusu(QString::fromUtf8("BİTİŞ"), m_bitis), 1);

        // SEVKİYAT TÜRÜ SÜZGECİ: "toplu girdiklerim" ile "tek tek
        // girdiklerim" ayrı sorular.
        m_sevkiyatTuru = new QComboBox;
        m_sevkiyatTuru->setObjectName("suzgecKutu");
        m_sevkiyatTuru->setView(new QListView);
        m_sevkiyatTuru->addItem(QString::fromUtf8("(hepsi)"), QString());
        m_sevkiyatTuru->addItem(QString::fromUtf8("Tekli stok girişi"),
                                "single");
        m_sevkiyatTuru->addItem(QString::fromUtf8("Çoklu sevkiyat"),
                                "bulk");
        connect(m_sevkiyatTuru, &QComboBox::currentIndexChanged,
                this, [this](int) { raporuYukle(); });
        altSatir->addWidget(
            alanKutusu(QString::fromUtf8("SEVKİYAT TÜRÜ"), m_sevkiyatTuru), 2);

        m_arama = new QLineEdit;
        m_arama->setObjectName("suzgecKutu");
        m_arama->setPlaceholderText(
            QString::fromUtf8("Kalem adı, stok kodu ya da barkod"));
        connect(m_arama, &QLineEdit::returnPressed,
                this, &ReportPage::raporuYukle);
        altSatir->addWidget(alanKutusu(QString::fromUtf8("ARA"), m_arama), 3);

        auto *dugmeler = new QVBoxLayout;
        dugmeler->setSpacing(5);
        dugmeler->addWidget(new QLabel(" "));
        auto *bar = new QHBoxLayout;
        bar->setSpacing(8);

        auto *ara = new QPushButton(QString::fromUtf8("Ara"));
        ara->setObjectName("araBtn");
        ara->setCursor(Qt::PointingHandCursor);
        connect(ara, &QPushButton::clicked, this, &ReportPage::raporuYukle);
        bar->addWidget(ara);

        m_kapanmislariGoster = new QCheckBox(QString::fromUtf8(
            "Geri alınanları göster"));
        m_kapanmislariGoster->setObjectName("raporSuzgec");
        m_kapanmislariGoster->setCursor(Qt::PointingHandCursor);
        m_kapanmislariGoster->setToolTip(QString::fromUtf8(
            "Fişi ters fişle kapatılmış kayıtlar.\n\n"
            "Gizliyken toplamlara da girmiyorlar: geri alınan üretim "
            "olmamış sayılıyor. Kayıt silinmiyor, yalnız gizleniyor."));
        connect(m_kapanmislariGoster, &QCheckBox::toggled,
                this, [this](bool) { raporuYukle(); });
        bar->addWidget(m_kapanmislariGoster);

        auto *temizle = new QPushButton(QString::fromUtf8("Temizle"));
        temizle->setObjectName("temizleBtn");
        temizle->setCursor(Qt::PointingHandCursor);
        connect(temizle, &QPushButton::clicked, this, [this] {
            m_arama->clear();
            m_kalem->setCurrentIndex(0);
            if (m_personel) m_personel->setCurrentIndex(0);
            m_sevkiyatTuru->setCurrentIndex(0);
            m_kapanmislariGoster->setChecked(false);
            m_baslangic->setDate(QDate::currentDate().addMonths(-1));
            m_bitis->setDate(QDate::currentDate());
            raporuYukle();
        });
        bar->addWidget(temizle);
        dugmeler->addLayout(bar);
        altSatir->addLayout(dugmeler);

        dis->addLayout(altSatir);
    }
    return kart;
}

void ReportPage::yenile()
{
    saticilariYukle();
}

void ReportPage::saticilariYukle()
{
    m_api->listCatalogSellers(
        [this, kendim = QPointer<ReportPage>(this)](bool ok, QJsonArray liste) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim || !ok) return;
        m_saticilar = liste;
        const QString secili = m_satici->currentData().toString();
        m_satici->clear();
        for (const auto &v : liste) {
            const auto o = v.toObject();
            m_satici->addItem(o["name"].toString(), o["id"].toString());
        }
        const int idx = m_satici->findData(secili);
        m_satici->setCurrentIndex(idx >= 0 ? idx : 0);
        m_sellerId = m_satici->currentData().toString();
        kalemleriYukle();
        raporuYukle();
    });
}

void ReportPage::kalemleriYukle()
{
    if (m_sellerId.isEmpty()) return;

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    q.addQueryItem("limit", "500");
    m_api->listCatalogItems("?" + q.toString(QUrl::FullyEncoded),
        [this, kendim = QPointer<ReportPage>(this)](bool ok, QJsonObject data) {
        if (!kendim || !ok) return;
        const QString secili = m_kalem->currentData().toString();
        m_kalem->clear();
        m_kalem->addItem(QString::fromUtf8("(bütün kalemler)"), QString());
        for (const auto &v : data["items"].toArray()) {
            const auto o = v.toObject();
            m_kalem->addItem(o["name"].toString() + "  ·  " +
                             o["stock_code"].toString(), o["id"].toString());
        }
        const int idx = m_kalem->findData(secili);
        if (idx >= 0) m_kalem->setCurrentIndex(idx);
    });
}

void ReportPage::raporuYukle()
{
    if (m_sellerId.isEmpty()) return;
    m_hata->hide();

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    if (!m_kalem->currentData().toString().isEmpty()) {
        q.addQueryItem("item_id", m_kalem->currentData().toString());
    }
    if (m_personel && !m_personel->currentData().toString().isEmpty()) {
        q.addQueryItem("operator_id", m_personel->currentData().toString());
    }
    if (!m_arama->text().trimmed().isEmpty()) {
        q.addQueryItem("q", m_arama->text().trimmed());
    }
    q.addQueryItem("date_from", m_baslangic->date().toString("yyyy-MM-dd"));
    q.addQueryItem("date_to", m_bitis->date().toString("yyyy-MM-dd"));
    if (!m_sevkiyatTuru->currentData().toString().isEmpty()) {
        q.addQueryItem("shipment_kind",
                       m_sevkiyatTuru->currentData().toString());
    }
    if (m_kapanmislariGoster->isChecked()) {
        q.addQueryItem("include_closed", "true");
    }
    q.addQueryItem("limit", "200");

    const QString yol = "?" + q.toString(QUrl::FullyEncoded);
    auto geriCagrim = [this, kendim = QPointer<ReportPage>(this)]
        (bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(QString::fromUtf8("Rapor okunamadı."));
            m_hata->show();
            return;
        }
        satirlariCiz(data["rows"].toArray());

        const bool uretim = m_tur == Tur::Uretim;
        m_toplam->setText(QString::fromUtf8(
            "%1 toplam miktar: %2        Toplam maliyet: %3")
            .arg(uretim ? QString::fromUtf8("ÜRETİM") :
                          QString::fromUtf8("TEDARİK"),
                 data["total_quantity"].toString(),
                 data["total_cost"].toString()));
    };

    if (m_tur == Tur::Uretim) {
        m_api->listCatalogProductionReport(yol, geriCagrim);
    } else {
        m_api->listCatalogSupplyReport(yol, geriCagrim);
    }
}

void ReportPage::satirlariCiz(const QJsonArray &satirlar)
{
    // Çizim sırasında hücre değişimi sinyali kaydetmeyi tetiklemesin.
    m_cizimSuruyor = true;
    m_satirlar = satirlar;
    m_tablo->setRowCount(0);

    const bool uretim = m_tur == Tur::Uretim;

    for (const auto &v : satirlar) {
        const auto s = v.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        // Veri ORTALANIYOR: başlık ortada, sayı sağda durunca kullanıcı
        // hangi sayının hangi kolona ait olduğunu göz kararıyla
        // bulamıyordu. Kalem adı ve not uzun metin: onlar solda.
        auto duz = [this, row](int kolon, const QString &metin,
                               bool duzenlenebilir = false) {
            auto *h = new QTableWidgetItem(metin);
            if (!duzenlenebilir) h->setFlags(h->flags() & ~Qt::ItemIsEditable);
            const bool solda = kolon == KolonKalem || kolon == KolonNot;
            h->setTextAlignment((solda ? Qt::AlignLeft : Qt::AlignHCenter) |
                                Qt::AlignVCenter);
            m_tablo->setItem(row, kolon, h);
            return h;
        };

        auto *sevkiyat = duz(KolonSevkiyat, s["shipment_no"].toString());
        sevkiyat->setToolTip(QString::fromUtf8(
            "Bu satırı doğuran sevkiyatın numarası.\n\n"
            "Aynı numarayı taşıyan satırlar TEK sevkiyattan çıkmıştır."));

        duz(KolonKalem, s["item_name"].toString());
        duz(KolonKod, s["stock_code"].toString());

        const QDate tarih =
            QDate::fromString(s["date"].toString(), Qt::ISODate);
        duz(KolonTarih, tarih.isValid() ? tarih.toString("dd.MM.yyyy")
                                        : s["date"].toString());

        auto *miktar = duz(KolonMiktar, kisaSayi(s["quantity"].toString()));
        miktar->setToolTip(QString::fromUtf8(
            "Miktar buradan değiştirilmiyor.\n\n"
            "Miktar defterdeki hareketin konusu: burada değiştirilse kayıt "
            "ile hareketler ayrışır ve bakiye sessizce yanlış kalır.\n\n"
            "Düzeltmek için kalemin hareket geçmişindeki Düzelt düğmesini "
            "kullan: eski satır geri çekilip yenisi yazılıyor."));

        duz(KolonBirim, s["unit_name"].toString());

        // ÜRETİM raporunda maliyet düzenlenebilir: fiyat ürettiren kişiye
        // göre değişiyor ve sonradan öğrenilebiliyor.
        duz(KolonMaliyet, kisaSayi(uretim ? s["unit_cost"].toString()
                                          : s["unit_price"].toString()),
            uretim);

        duz(KolonToplam, kisaSayi(s["total_cost"].toString()));

        auto *stok = duz(KolonYeniStok, kisaSayi(s["running_stock"].toString()));
        stok->setToolTip(QString::fromUtf8(
            "Bu satırdan SONRAKİ eldeki miktar — satırın kendi miktarı "
            "değil, o ana kadarki toplam."));

        duz(KolonNot, s["note"].toString(), uretim);

        const QString tur = s["shipment_kind"].toString();
        duz(KolonTur, tur == "bulk"
                          ? QString::fromUtf8("Çoklu sevkiyat")
                          : QString::fromUtf8("Tekli stok girişi"));

        // ── İşlemler ──
        //
        // Düğme hücre WIDGET'I: hücre metni olarak yazılsa tıklanamazdı.
        // Kap widget'ın kenar boşluğu sıfır, çünkü tablonun kendi ::item
        // dolgusu hücreden yer yiyor ve düğme kırpılıyor.
        {
            auto *kap = new QWidget;
            auto *kapLay = new QHBoxLayout(kap);
            kapLay->setContentsMargins(6, 0, 6, 0);
            kapLay->setSpacing(0);
            auto *detay = new QPushButton(QString::fromUtf8("Detayı Gör"));
            detay->setObjectName("detayBtn");
            detay->setCursor(Qt::PointingHandCursor);
            connect(detay, &QPushButton::clicked, this, [this, row] {
                detayiGoster(row);
            });
            kapLay->addWidget(detay);
            m_tablo->setCellWidget(row, KolonIslem, kap);
        }

        // Geri alınmış satır soluk: defterde duruyor ama etkisi yok.
        if (s["reversed"].toBool()) {
            for (int k = 0; k < KolonSayisi; ++k) {
                if (auto *h = m_tablo->item(row, k)) {
                    h->setForeground(QColor("#94A3B8"));
                }
            }
        }
    }

    m_tablo->setVisible(!satirlar.isEmpty());
    m_bos->setVisible(satirlar.isEmpty());
    m_cizimSuruyor = false;
}

void ReportPage::detayiGoster(int satir)
{
    if (satir < 0 || satir >= m_satirlar.size()) return;
    const QString id = m_satirlar.at(satir).toObject()["id"].toString();
    if (id.isEmpty()) return;

    // İKİ RAPOR, İKİ DETAY. Üretim satırının kimliği bir ÜRETİM KAYDI,
    // tedarik satırının kimliği bir HAREKET. Tek pencereye sığmazlar:
    // üretimin bileşenleri var, tedarikin dondurulmuş tedarikçi bilgisi.
    if (m_tur == Tur::Uretim) {
        m_api->getCatalogProduction(id, m_sellerId,
            [this, kendim = QPointer<ReportPage>(this)]
            (bool ok, QJsonObject detay, QString hata) {
            if (!kendim) return;
            if (!ok) {
                m_hata->setText(hata.isEmpty()
                    ? QString::fromUtf8("Detay okunamadı.") : hata);
                m_hata->show();
                return;
            }
            uretimDetayiniGoster(this, detay);
        });
        return;
    }

    m_api->getCatalogMovement(id, m_sellerId,
        [this, kendim = QPointer<ReportPage>(this)]
        (bool ok, QJsonObject detay, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Detay okunamadı.") : hata);
            m_hata->show();
            return;
        }
        hareketDetayiniGoster(this, detay);
    });
}

void ReportPage::maliyetiKaydet(int satir)
{
    if (satir < 0 || satir >= m_satirlar.size()) return;
    const QString id = m_satirlar.at(satir).toObject()["id"].toString();
    if (id.isEmpty()) return;

    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["unit_cost"] =
        m_tablo->item(satir, KolonMaliyet)->text().trimmed();
    body["note"] = m_tablo->item(satir, KolonNot)->text().trimmed();

    m_api->updateCatalogProductionRecord(id, body,
        [this, kendim = QPointer<ReportPage>(this)]
        (bool ok, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Maliyet kaydedilemedi.") : hata);
            m_hata->show();
            return;
        }
        // Toplamlar ve satır değişti: rapor yeniden okunuyor.
        raporuYukle();
    });
}
