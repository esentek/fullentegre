// ROL:     DRIVING ADAPTER
//          Hareket Girişi ekranının uygulaması.
// KALIP:   -

#include "stockdocumentpage.h"

#include <QPointer>
#include <QCheckBox>
#include <QComboBox>
#include <QDate>
#include <QCalendarWidget>
#include <QDateEdit>
#include <QDialog>
#include <QLocale>
#include <QGroupBox>
#include <QHBoxLayout>
#include <QFontMetrics>
#include <QHeaderView>
#include <QInputDialog>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPalette>
#include <QMap>
#include <QMessageBox>
#include <QPushButton>
#include <QScrollArea>
#include <QStandardItemModel>
#include <QTableWidget>
#include <QTabWidget>
#include <QUrlQuery>
#include <QVBoxLayout>

#include "dialogs.h"
#include "itemeditform.h"
#include "itempickerdialog.h"

namespace {

// sayfaStili, bu sayfanın BÜTÜN görünüm kuralları, tek çağrıda.
//
// NİÇİN TEK YERDE: sayfa daha önce hiç stil almıyordu ve her kutu
// işletim sisteminin kendi görünümüyle çiziliyordu — çerçeveli gri
// QGroupBox'lar, köşeli kutular, siyah zeminli açılır listeler. Ekranın
// geri kalanıyla aynı dili konuşmuyordu.
//
// AÇILIR LİSTELER ÜST SEVİYE PENCERE: sayfanın stili onlara
// kendiliğinden ulaşmıyor ve kural yazılmazsa sistem paletiyle, yani
// siyah zeminle açılıyorlar.
// kYeniTedarikci, tedarikçi listesinin sonundaki "yeni ekle" satırı.
// Seçim değil KOMUT: seçilince pencere açılıyor.
const char *kYeniTedarikci = "__yeni__";

// acilirListe, bir açılır kutunun listesini BEYAZ yapar.
//
// NİÇİN STİL YETMİYOR: açılır liste üst seviye bir PENCERE. Stil
// kuralları ona ulaşsa bile görünüm penceresinin (viewport) zemini
// uygulamanın PALETİNDEN geliyor ve bu uygulamanın paleti koyu — liste
// siyah açılıp yazı okunmuyordu. Palet doğrudan veriliyor; stil
// kuralları onun üstüne biniyor.
void acilirListe(QComboBox *kutu)
{
    auto *liste = new QListView;
    QPalette p = liste->palette();
    p.setColor(QPalette::Base, QColor("#FFFFFF"));
    p.setColor(QPalette::Window, QColor("#FFFFFF"));
    p.setColor(QPalette::Text, QColor("#1A2332"));
    p.setColor(QPalette::WindowText, QColor("#1A2332"));
    p.setColor(QPalette::Highlight, QColor("#E8F0FE"));
    p.setColor(QPalette::HighlightedText, QColor("#1A2332"));
    // Sönük satır (henüz hazır olmayan fiş türü) koyu zeminde koyu
    // yazıyla görünmez kalıyordu.
    p.setColor(QPalette::Disabled, QPalette::Text, QColor("#A3AEBE"));
    liste->setPalette(p);
    liste->viewport()->setAutoFillBackground(true);
    // YUVARLAK KÖŞE YOK: açılır liste bir pencere ve köşesi
    // yuvarlatılınca köşelerde pencerenin KOYU zemini görünüyordu.
    // Düz kenar o boşluğu bırakmıyor.
    liste->setStyleSheet(
        "background:#FFFFFF; color:#1A2332; outline:none;"
        "border:1px solid #D8DEE6; padding:2px;");
    kutu->setView(liste);
}

// takvimiBoya, tarih kutusunun açılır takvimini BEYAZ yapar.
// Açılır liste ile aynı sebep: takvim de üst seviye pencere.
void takvimiBoya(QCalendarWidget *takvim)
{
    QPalette p = takvim->palette();
    p.setColor(QPalette::Base, QColor("#FFFFFF"));
    p.setColor(QPalette::Window, QColor("#FFFFFF"));
    p.setColor(QPalette::Text, QColor("#1A2332"));
    p.setColor(QPalette::WindowText, QColor("#1A2332"));
    p.setColor(QPalette::Highlight, QColor("#2F6FED"));
    p.setColor(QPalette::HighlightedText, QColor("#FFFFFF"));
    takvim->setPalette(p);
    if (auto *gorunum = takvim->findChild<QWidget *>("qt_calendar_calendarview")) {
        gorunum->setPalette(p);
    }
}

// basHarfleriBuyuk, her kelimenin ilk harfini büyütür.
//
// Sunucu fiş türünü "mal girişi" diye düz metin gönderiyor; ekranda
// başlık gibi görünmesi gerekiyor.
QString basHarfleriBuyuk(const QString &metin)
{
    QStringList parcalar = metin.split(QChar(' '), Qt::SkipEmptyParts);
    for (QString &p : parcalar) {
        p[0] = p[0].toUpper();
    }
    return parcalar.join(QChar(' '));
}

// alanKutusu, küçük başlıklı bir form alanı kurar.
//
// Etiket alanın SOLUNDA değil ÜSTÜNDE: yan yana beş alan dizildiğinde
// soldaki etiketler her alanın genişliğini farklı yapıyor ve satır
// hizasız duruyordu.
QWidget *alanKutusu(const QString &etiket, QWidget *alan)
{
    auto *kap = new QWidget;
    auto *lay = new QVBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(5);
    auto *e = new QLabel(etiket);
    e->setObjectName("alanEtiket");
    lay->addWidget(e);
    lay->addWidget(alan);
    return kap;
}

QString sayfaStili()
{
    return QStringLiteral(R"(
        #pageTitle {
            color:#1A2332; font-size:24px; font-weight:800;
            padding-bottom:2px;
        }
        #pageSubtitle { color:#64748B; font-size:13px; }

        #ustSerit { background:#FFFFFF; border-bottom:1px solid #E6EAEF; }
        #kart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; }
        #kartBaslik {
            color:#64748B; font-size:11px; font-weight:800;
            letter-spacing:0.5px; }
        #sayfaIcerik { background:#F6F8FA; }
        #altSerit { background:#FFFFFF; border-top:1px solid #E6EAEF; }

        QTabWidget#sevkiyatSekmeleri::pane {
            border:none; background:#F6F8FA; top:0px; }
        QTabWidget#sevkiyatSekmeleri::tab-bar { left:32px; }
        QTabWidget#sevkiyatSekmeleri > QTabBar {
            background:transparent; qproperty-drawBase:0; }
        QTabWidget#sevkiyatSekmeleri > QTabBar::tab {
            background:#F1F5F9; color:#64748B;
            padding:9px 24px; margin:12px 8px 12px 0;
            font-size:13px; font-weight:700;
            border:1px solid #E6EAEF; border-radius:10px;
            min-width:130px; }
        QTabWidget#sevkiyatSekmeleri > QTabBar::tab:selected {
            background:#2F6FED; color:#FFFFFF; border:1px solid #2F6FED; }
        QTabWidget#sevkiyatSekmeleri > QTabBar::tab:hover:!selected {
            background:#E2E8F0; color:#1A2332; }

        /* Bölüm kartı: çerçeveli gri kutu yerine yumuşak beyaz kart. */
        QGroupBox {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; margin-top:14px;
            padding:18px 18px 16px 18px;
            font-size:11px; font-weight:800; color:#64748B;
        }
        QGroupBox::title {
            subcontrol-origin: margin;
            subcontrol-position: top left;
            left:6px; padding:0 4px;
            color:#64748B;
        }

        QLabel { color:#334155; font-size:13px; }
        #alanEtiket {
            color:#64748B; font-size:11px; font-weight:800;
            letter-spacing:0.4px;
        }
        #ipucuMetin { color:#64748B; font-size:12px; }

        QLineEdit, QComboBox, QDateEdit {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:9px; padding:7px 10px;
            color:#1A2332; font-size:13px;
            selection-background-color:#2F6FED; selection-color:#FFFFFF;
        }
        QLineEdit:focus, QComboBox:focus, QDateEdit:focus {
            border:1px solid #2F6FED;
        }
        QLineEdit:disabled, QComboBox:disabled, QDateEdit:disabled {
            background:#F6F8FA; color:#9AA6B5;
        }
        QComboBox::drop-down, QDateEdit::drop-down {
            border:none; width:24px;
        }
        QDateEdit::drop-down {
            subcontrol-origin: padding;
            subcontrol-position: center right;
            background:#F1F5F9; border-left:1px solid #D8DEE6;
            border-top-right-radius:8px; border-bottom-right-radius:8px;
        }

        /* Açılır listeler: üst seviye pencere oldukları için ayrıca
           boyanıyor; yoksa sistem paletiyle siyah açılıyorlar. */
        QComboBox QAbstractItemView {
            background:#FFFFFF; color:#1A2332;
            border:1px solid #D8DEE6; padding:2px; outline:none;
            selection-background-color:#E8F0FE; selection-color:#1A2332;
        }
        QComboBox QAbstractItemView::item {
            min-height:30px; padding:5px 10px;
            border-bottom:1px solid #F1F5F9; color:#1A2332;
        }
        QComboBox QAbstractItemView::item:hover { background:#F3F6FA; }
        QComboBox QAbstractItemView::item:selected {
            background:#E8F0FE; color:#1A2332;
        }
        QCalendarWidget { background:#FFFFFF; }
        QCalendarWidget QWidget#qt_calendar_navigationbar {
            background:#F6F8FA; border-bottom:1px solid #E6EAEF; }
        QCalendarWidget QToolButton {
            color:#1A2332; background:transparent; border:none;
            font-size:13px; font-weight:700; padding:6px 10px; }
        QCalendarWidget QToolButton:hover { background:#E8F0FE; }
        QCalendarWidget QAbstractItemView:disabled { color:#C2CBD8; }
        QCalendarWidget QAbstractItemView {
            background:#FFFFFF; color:#1A2332;
            selection-background-color:#2F6FED; selection-color:#FFFFFF;
            outline:none;
        }

        QPushButton {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:8px 16px; font-size:13px; font-weight:700;
        }
        QPushButton:hover { background:#F3F6FA; }
        QPushButton:disabled { color:#A3AEBE; background:#F6F8FA; }
        QPushButton#birincilBtn {
            background:#2F6FED; color:#FFFFFF; border:none;
        }
        QPushButton#birincilBtn:hover { background:#2a63d4; }
        QPushButton#birincilBtn:disabled {
            background:#C7D7F7; color:#FFFFFF;
        }
        QPushButton#tehlikeBtn {
            background:#FFFFFF; color:#B42318;
            border:1px solid #FECDCA;
        }
        QPushButton#tehlikeBtn:hover { background:#FEF3F2; }

        QTableWidget {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:12px; gridline-color:transparent;
            font-size:13px;
            /* Satırlar bir beyaz bir açık: on kolonlu tabloda gözün
               satırı kaybetmemesi için. */
            alternate-background-color:#F4F7FB;
            selection-background-color:#E8F0FE; selection-color:#1A2332;
        }
        QTableWidget::item {
            padding:4px 8px; border-bottom:1px solid #E2E8F0;
            color:#1A2332;
        }
        QHeaderView::section {
            background:#F6F8FA; color:#64748B;
            border:none; border-bottom:1px solid #E6EAEF;
            padding:11px 8px; font-size:11px; font-weight:800;
        }

        QScrollBar:vertical {
            background:transparent; width:10px; margin:0;
        }
        QScrollBar::handle:vertical {
            background:#CBD5E1; border-radius:5px; min-height:30px;
        }
        QScrollBar::handle:vertical:hover { background:#94A3B8; }
        QScrollBar::add-line:vertical, QScrollBar::sub-line:vertical {
            height:0;
        }
    )");
}


// Fiş türleri. Sıra ekranda gösterilme sırası.
struct FisTuru {
    const char *kod;
    const char *ad;
    const char *aciklama;
};

const FisTuru kTurler[] = {
    {"goods_receipt", "Mal Girişi",
     "Dükkâna mal girdi. Tedarikçi, irsaliye numarası ve satır başına alış "
     "fiyatı sorulur; bütün satırlar giriş.\n\n"
     "BİLEŞEN DÜŞMEZ. Reçetesi olan kaleme giriş yapılsa bile granül ve "
     "bobin azalmaz: bir kalemin reçetesi olması onu her girişte "
     "ÜRETTİĞİMİZ anlamına gelmiyor, aynı malı hazır da alıyoruz. "
     "Bileşen tüketimi sipariş geldiğinde oluyor."},
    {"issue", "Çıkış",
     "Mal kullanıldı, verildi ya da numune gitti. Satır başına sebep "
     "sorulur; bütün satırlar çıkış. Tedarikçi ve fiyat sorulmaz."},
    {"scrap", "Fire",
     "Mal zarar gördü, yırtıldı, bozuldu. Satır başına sebep sorulur; "
     "bütün satırlar çıkış."},
    {"count", "Sayım",
     "Depo sayıldı ve defterle arasındaki fark yazılıyor. AYNI fişte iki "
     "yön var: bazı kalem fazla, bazısı eksik çıkıyor."},
};

// Fire ve çıkış sebepleri. Kapalı liste; "diğer" seçilirse not zorunlu.
struct Sebep {
    const char *kod;
    const char *ad;
};

const Sebep kSebepler[] = {
    {"torn", "Yırtıldı"},
    {"defective", "Hatalı çıktı"},
    {"machine_fault", "Makine arızası"},
    {"expired", "Son kullanma tarihi geçti"},
    {"sample", "Numune"},
    {"internal_use", "Kendi kullanımımız"},
    {"damaged", "Hasar gördü"},
    {"other", "Diğer"},
};

const char *kEksiRenk = "#EF5350";
const char *kUretimRenk = "#00838F";

// metniSayiya, ekrandaki ondalık metni görüntü hesabı için sayıya çevirir.
//
// YALNIZ GÖRÜNTÜ için: defterdeki gerçek miktarı sunucu, ondalık kaybı
// olmayan tam sayı aritmetiğiyle hesaplıyor. Burada hesaplanan şey
// kullanıcıya "şunlar düşecek" diye gösterilen önizleme.
double metniSayiya(const QString &s)
{
    QString d = s.trimmed();
    d.replace(',', '.');
    bool tamam = false;
    const double v = d.toDouble(&tamam);
    return tamam ? v : 0.0;
}

// sayiyiMetne, önizleme sayısını gereksiz sıfır bırakmadan yazar.
QString sayiyiMetne(double v)
{
    QString s = QString::number(v, 'f', 6);
    while (s.endsWith('0')) s.chop(1);
    if (s.endsWith('.')) s.chop(1);
    return s;
}

} // namespace

StockDocumentPage::StockDocumentPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

// ───────── Arayüz ─────────

void StockDocumentPage::araYuzuKur()
{
    // Stil TEK sefer veriliyor; açılır listeler dahil her şey buradan.
    setStyleSheet(sayfaStili());

    auto *dis = new QVBoxLayout(this);
    dis->setContentsMargins(0, 0, 0, 0);
    dis->setSpacing(0);

    // ── Başlık şeridi ──
    //
    // Sayfanın adı ve sekmeleri kaydırma alanının DIŞINDA: liste aşağı
    // kaydırılsa bile hangi sayfada olunduğu ve öteki sekme görünmek
    // zorunda.
    {
        auto *serit = new QWidget;
        serit->setObjectName("ustSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *sLay = new QVBoxLayout(serit);
        sLay->setContentsMargins(32, 18, 32, 6);
        sLay->setSpacing(2);

        auto *title = new QLabel(QString::fromUtf8("Sevkiyat Girişi"));
        title->setObjectName("pageTitle");
        sLay->addWidget(title);

        auto *sub = new QLabel(QString::fromUtf8(
            "Tek teslimatta gelen bütün kalemler tek fişte."));
        sub->setObjectName("pageSubtitle");
        sLay->addWidget(sub);
        sLay->addSpacing(10);

        dis->addWidget(serit);
    }

    // ── İki sekme ──
    m_sekmeler = new QTabWidget;
    m_sekmeler->setObjectName("sevkiyatSekmeleri");
    m_sekmeler->setDocumentMode(true);

    // Sekme 1: yeni sevkiyat girişi.
    auto *scroll = new QScrollArea;
    scroll->setWidgetResizable(true);
    scroll->setFrameShape(QFrame::NoFrame);
    scroll->setStyleSheet("QScrollArea{background:transparent;border:none;}");

    auto *govde = new QWidget;
    scroll->setWidget(govde);
    scroll->viewport()->setStyleSheet("background:transparent;");

    auto *lay = new QVBoxLayout(govde);
    lay->setContentsMargins(32, 20, 32, 28);
    lay->setSpacing(16);

    lay->addWidget(baslikKutusu());
    lay->addWidget(satirlarKutusu());
    lay->addStretch();

    // KAYDET ŞERİDİ KAYDIRMA ALANININ DIŞINDA ve sayfanın dibinde.
    // İçeride kalınca uzun listede aşağı kayıyor ve kullanıcı onu
    // göremiyordu.
    auto *yeniSayfa = new QWidget;
    yeniSayfa->setObjectName("sayfaIcerik");
    yeniSayfa->setAttribute(Qt::WA_StyledBackground, true);
    auto *ySayfa = new QVBoxLayout(yeniSayfa);
    ySayfa->setContentsMargins(0, 0, 0, 0);
    ySayfa->setSpacing(0);
    ySayfa->addWidget(scroll, 1);
    {
        auto *serit = new QWidget;
        serit->setObjectName("altSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *alt = new QHBoxLayout(serit);
        alt->setContentsMargins(32, 12, 32, 12);
        alt->addStretch();
        m_kaydetBtn = new QPushButton(QString::fromUtf8("Sevkiyatı Kaydet"));
        m_kaydetBtn->setObjectName("birincilBtn");
        m_kaydetBtn->setCursor(Qt::PointingHandCursor);
        connect(m_kaydetBtn, &QPushButton::clicked,
                this, &StockDocumentPage::kaydet);
        alt->addWidget(m_kaydetBtn);
        ySayfa->addWidget(serit);
    }

    m_sekmeler->addTab(yeniSayfa, QString::fromUtf8("Yeni Sevkiyat"));

    // Sekme 2: kaydedilmiş sevkiyatlar.
    auto *liste = new QWidget;
    liste->setObjectName("sayfaIcerik");
    liste->setAttribute(Qt::WA_StyledBackground, true);
    auto *lLay = new QVBoxLayout(liste);
    lLay->setContentsMargins(32, 18, 32, 24);
    lLay->setSpacing(0);
    lLay->addWidget(fisListesiKutusu(), 1);

    m_sekmeler->addTab(liste, QString::fromUtf8("Sevkiyatlar"));

    dis->addWidget(m_sekmeler, 1);

    turDegisti();
}

QWidget *StockDocumentPage::baslikKutusu()
{
    // BAŞLIK YOK, AÇIKLAMA YOK.
    //
    // Kutunun üstünde "FİŞ BAŞLIĞI" yazıyordu ve altında iki paragraf
    // açıklama duruyordu. İkisi de ekranın yarısını kaplayıp asıl işi —
    // beş alanı doldurmayı — aşağı itiyordu. Alanların ne olduğu kendi
    // etiketlerinde yazıyor; ayrıntı ipuçlarında.
    auto *g = new QWidget;
    g->setObjectName("kart");
    g->setAttribute(Qt::WA_StyledBackground, true);
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(20, 18, 20, 18);
    lay->setSpacing(12);

    auto *bar = new QHBoxLayout;
    bar->setSpacing(16);

    // ── Satıcı ──
    m_satici = new QComboBox;
    acilirListe(m_satici);
    m_satici->setMinimumWidth(190);
    connect(m_satici, &QComboBox::currentIndexChanged, this, [this](int i) {
        if (i < 0 || i >= m_saticilar.size()) return;
        const QString yeni = m_saticilar[i].toObject()["id"].toString();
        if (yeni == m_sellerId) return;
        m_sellerId = yeni;
        // Satıcı değişince satırlar geçersiz: kalemler satıcıya ait.
        formuTemizle();
        listeleriYukle();
        fisleriYukle();
    });
    bar->addWidget(alanKutusu(QString::fromUtf8("SATICI"), m_satici), 2);

    // ── Fiş türü ──
    m_tur = new QComboBox;
    acilirListe(m_tur);
    for (const auto &t : kTurler) {
        m_tur->addItem(QString::fromUtf8(t.ad), QString::fromUtf8(t.kod));
        // ÇIKIŞ ve FİRE HENÜZ YOK: sebep listesi ve bakiye denetimi bu
        // ekranda bağlanmadı. Seçenek listede SÖNÜK duruyor —
        // kaldırılsa kullanıcı "bu nerede" diye arardı, açık bırakılsa
        // çalışmayan bir ekran açılırdı.
        const QString kod = QString::fromUtf8(t.kod);
        if (kod == "issue" || kod == "scrap") {
            const int i = m_tur->count() - 1;
            auto *model = qobject_cast<QStandardItemModel *>(m_tur->model());
            if (model && model->item(i)) model->item(i)->setEnabled(false);
            m_tur->setItemData(i, QString::fromUtf8(
                "Bu fiş türü henüz hazır değil."), Qt::ToolTipRole);
        }
    }
    connect(m_tur, &QComboBox::currentIndexChanged,
            this, &StockDocumentPage::turDegisti);
    bar->addWidget(alanKutusu(QString::fromUtf8("FİŞ TÜRÜ"), m_tur), 2);

    // ── Tarih ──
    m_tarih = new QDateEdit(QDate::currentDate());
    m_tarih->setDisplayFormat("dd.MM.yyyy");
    m_tarih->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
    m_tarih->setCalendarPopup(true);
    // TAKVİM ELLE VERİLİYOR: verilmezse sistemin varsayılanı geliyor ve
    // sayfanın stil kuralları ona ulaşmıyor — takvim siyah açılıyor.
    {
        auto *takvim = new QCalendarWidget(m_tarih);
        takvim->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
        takvim->setGridVisible(false);
        takvim->setVerticalHeaderFormat(QCalendarWidget::NoVerticalHeader);
        takvim->setFirstDayOfWeek(Qt::Monday);
        takvimiBoya(takvim);
        m_tarih->setCalendarWidget(takvim);
    }
    m_tarih->setToolTip(QString::fromUtf8(
        "Malın fiziken geldiği gün.\n\n"
        "Kaydı bugün giriyorsan ama mal dün geldiyse dünün tarihini yaz — "
        "defter malın geldiği günü anlatıyor, kaydın girildiği günü "
        "değil."));
    bar->addWidget(alanKutusu(QString::fromUtf8("TARİH"), m_tarih), 1);

    // ── Tedarikçi ──
    //
    // "+ Yeni" düğmesi kalktı: yeni tedarikçi artık LİSTENİN SONUNDA bir
    // seçenek. Ayrı düğme alanın yanında yer kaplıyor ve listeye bakan
    // kullanıcı onu görmüyordu.
    m_ortakTedarikciKap = new QWidget;
    {
        auto *k = new QVBoxLayout(m_ortakTedarikciKap);
        k->setContentsMargins(0, 0, 0, 0);
        k->setSpacing(0);
        m_ortakTedarikci = new QComboBox;
        acilirListe(m_ortakTedarikci);
        m_ortakTedarikci->setMinimumWidth(190);
        m_ortakTedarikci->setToolTip(QString::fromUtf8(
            "Bu teslimatı kim getirdi. Bütün satırlara yerleşiyor.\n\n"
            "Bir satır başka yerden geldiyse o satırın kendi tedarikçisini "
            "değiştirebilirsin; üstteki seçim onu bir daha bozmuyor."));
        connect(m_ortakTedarikci, &QComboBox::currentIndexChanged,
                this, [this](int) {
            // Listenin sonundaki "yeni ekle" satırı seçim değil, komut.
            if (m_ortakTedarikci->currentData().toString() == kYeniTedarikci) {
                yeniTedarikciEkle();
                return;
            }
            // Ortak seçim YALNIZ elle dokunulmamış satırlara yerleşiyor.
            const QString id = m_ortakTedarikci->currentData().toString();
            for (auto &s : m_satirlar) {
                if (!s.tedarikci || s.tedarikciElle) continue;
                s.tedarikci->blockSignals(true);
                const int i = s.tedarikci->findData(id);
                if (i >= 0) s.tedarikci->setCurrentIndex(i);
                s.tedarikci->blockSignals(false);
            }
        });
        k->addWidget(alanKutusu(QString::fromUtf8("TEDARİKÇİ"),
                                m_ortakTedarikci));
    }
    bar->addWidget(m_ortakTedarikciKap, 2);

    // ── İrsaliye no ──
    m_irsaliyeKap = new QWidget;
    {
        auto *k = new QVBoxLayout(m_irsaliyeKap);
        k->setContentsMargins(0, 0, 0, 0);
        k->setSpacing(0);
        m_irsaliyeNo = new QLineEdit;
        m_irsaliyeNo->setPlaceholderText("IRS-...");
        m_irsaliyeNo->setToolTip(QString::fromUtf8(
            "Tedarikçinin malla birlikte verdiği belgenin numarası.\n\n"
            "Zorunlu değil; girilirse fiş bu numarayla aranabiliyor."));
        k->addWidget(alanKutusu(QString::fromUtf8("İRSALİYE NO"),
                                m_irsaliyeNo));
    }
    bar->addWidget(m_irsaliyeKap, 2);

    // ── Sayan (yalnız sayım fişinde) ──
    m_sayanKap = new QWidget;
    {
        auto *k = new QVBoxLayout(m_sayanKap);
        k->setContentsMargins(0, 0, 0, 0);
        k->setSpacing(0);
        m_sayan = new QLineEdit;
        m_sayan->setToolTip(QString::fromUtf8(
            "Sayımı kim yaptı. Fark çıkınca kime sorulacağını söylüyor."));
        k->addWidget(alanKutusu(QString::fromUtf8("SAYAN"), m_sayan));
    }
    bar->addWidget(m_sayanKap, 2);

    lay->addLayout(bar);
    return g;
}

QWidget *StockDocumentPage::satirlarKutusu()
{
    auto *g = new QWidget;
    g->setObjectName("kart");
    g->setAttribute(Qt::WA_StyledBackground, true);
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(20, 18, 20, 18);
    lay->setSpacing(12);

    // BAŞLIK VE DÜĞMELER TABLONUN ÜSTÜNDE: kullanıcı önce kalem
    // ekliyor, sonra tabloyu dolduruyor. Düğmeler altta dururken boş
    // tabloya bakan kullanıcı nereden başlayacağını aramak zorunda
    // kalıyordu.
    {
        auto *ust = new QHBoxLayout;
        ust->setSpacing(10);
        auto *b = new QLabel(QString::fromUtf8("SEVKİYAT KALEMLERİ"));
        b->setObjectName("kartBaslik");
        ust->addWidget(b);
        ust->addStretch();
        m_ustDugmeler = ust;
        lay->addLayout(ust);
    }

    m_tablo = new QTableWidget(0, 1);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->setShowGrid(false);
    m_tablo->setMinimumHeight(220);
    // Satır yüksekliği: hücrelerde açılır kutu ve metin alanı var, öntanımlı
    // yükseklikte kırpılıyorlar.
    // Hücrelerde açılır kutu ve metin alanı var; 34 piksel onları
    // kırpıyor ve ne yazdığı okunmuyordu.
    m_tablo->verticalHeader()->setDefaultSectionSize(46);
    m_tablo->setAlternatingRowColors(true);
    m_tablo->horizontalHeader()->setDefaultAlignment(Qt::AlignCenter);
    lay->addWidget(m_tablo);

    // ── Kalem ekleme düğmeleri TABLONUN ÜSTÜNDE ──
    //
    // Kullanıcı önce kalem ekliyor, sonra tabloyu dolduruyor. Düğmeler
    // altta dururken boş tabloya bakan kullanıcı nereden başlayacağını
    // aramak zorunda kalıyordu.
    {
        auto *varOlanBtn = new QPushButton(
            QString::fromUtf8("+ Var Olan Kalem Girişi"));
        varOlanBtn->setCursor(Qt::PointingHandCursor);
        varOlanBtn->setToolTip(QString::fromUtf8(
            "Sistemde kayıtlı bir kalemi satıra ekler.\n\n"
            "Kalem adı, stok kodu ya da barkodun bir parçasıyla aranıyor."));
        connect(varOlanBtn, &QPushButton::clicked,
                this, &StockDocumentPage::varOlanKalemEkle);

        auto *yeniBtn = new QPushButton(
            QString::fromUtf8("+ Yeni Kalem Girişi"));
        yeniBtn->setCursor(Qt::PointingHandCursor);
        yeniBtn->setToolTip(QString::fromUtf8(
            "Kalem sistemde yoksa kalem ekranını açar.\n\n"
            "Kaydedilince bu satıra yerleşiyor; iptal edilirse yalnız o "
            "satır boş kalıyor, fişin geri kalanı duruyor."));
        connect(yeniBtn, &QPushButton::clicked,
                this, &StockDocumentPage::yeniKalemEkle);

        if (m_ustDugmeler) {
            m_ustDugmeler->addWidget(varOlanBtn);
            m_ustDugmeler->addWidget(yeniBtn);
        }
    }

    // Üretim satırlarının tüketeceği miktarlar: kaydetmeden ÖNCE görünüyor.
    m_dusecekler = new QLabel;
    m_dusecekler->setWordWrap(true);
    m_dusecekler->setStyleSheet(QString(
        "color:%1; font-size:12px; font-weight:600;").arg(kUretimRenk));
    m_dusecekler->hide();
    lay->addWidget(m_dusecekler);

    m_hata = new QLabel;
    m_hata->setWordWrap(true);
    m_hata->setStyleSheet(QString("color:%1; font-size:12px;").arg(kEksiRenk));
    m_hata->hide();
    lay->addWidget(m_hata);

    return g;
}

QWidget *StockDocumentPage::fisListesiKutusu()
{
    // KART YOK, TABLO DOĞRUDAN SAYFADA.
    //
    // Tablo bir kartın içindeydi: çerçeve içinde çerçeve, iki kat kenar
    // boşluğu ve tablo sayfanın yarısında asılı duruyordu. Üstte süzgeç
    // kartı, altta tablo — başka bir şey yok.
    auto *g = new QWidget;
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(14);

    // ── Süzgeçler ──
    {
        auto *kart = new QWidget;
        kart->setObjectName("kart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QHBoxLayout(kart);
        kLay->setContentsMargins(20, 16, 20, 16);
        kLay->setSpacing(14);

        m_fisAraNo = new QLineEdit;
        m_fisAraNo->setPlaceholderText("SVK-...");
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("SEVKİYAT NO"), m_fisAraNo), 2);

        m_fisAraBaslangic = new QDateEdit(QDate::currentDate().addMonths(-1));
        m_fisAraBaslangic->setDisplayFormat("dd.MM.yyyy");
        m_fisAraBaslangic->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
        m_fisAraBaslangic->setCalendarPopup(true);
        {
            auto *tk = new QCalendarWidget(m_fisAraBaslangic);
            tk->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
            tk->setGridVisible(false);
            tk->setVerticalHeaderFormat(QCalendarWidget::NoVerticalHeader);
            takvimiBoya(tk);
            m_fisAraBaslangic->setCalendarWidget(tk);
        }
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("BAŞLANGIÇ"), m_fisAraBaslangic), 1);

        m_fisAraBitis = new QDateEdit(QDate::currentDate());
        m_fisAraBitis->setDisplayFormat("dd.MM.yyyy");
        m_fisAraBitis->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
        m_fisAraBitis->setCalendarPopup(true);
        {
            auto *tk = new QCalendarWidget(m_fisAraBitis);
            tk->setLocale(QLocale(QLocale::Turkish, QLocale::Turkey));
            tk->setGridVisible(false);
            tk->setVerticalHeaderFormat(QCalendarWidget::NoVerticalHeader);
            takvimiBoya(tk);
            m_fisAraBitis->setCalendarWidget(tk);
        }
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("BİTİŞ"), m_fisAraBitis), 1);

        m_fisAraTur = new QComboBox;
        acilirListe(m_fisAraTur);
        m_fisAraTur->addItem(QString::fromUtf8("(hepsi)"), QString());
        for (const auto &t : kTurler) {
            m_fisAraTur->addItem(QString::fromUtf8(t.ad),
                                 QString::fromUtf8(t.kod));
        }
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("FİŞ TÜRÜ"), m_fisAraTur), 2);

        m_fisAraTedarikci = new QComboBox;
        acilirListe(m_fisAraTedarikci);
        m_fisAraTedarikci->addItem(QString::fromUtf8("(hepsi)"), QString());
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("TEDARİKÇİ"), m_fisAraTedarikci), 2);

        m_fisAraIrsaliye = new QLineEdit;
        m_fisAraIrsaliye->setPlaceholderText("IRS-...");
        kLay->addWidget(
            alanKutusu(QString::fromUtf8("İRSALİYE NO"), m_fisAraIrsaliye), 2);

        // SÜZGEÇ ÇİZİMDE, istekte değil: liste zaten elde ve sayfa başına
        // elli kayıt dönüyor. Her tuşta sunucuya gitmek listeyi
        // titretirdi.
        for (QLineEdit *k : {m_fisAraNo, m_fisAraIrsaliye}) {
            connect(k, &QLineEdit::textChanged, this,
                    [this](const QString &) { fisleriSuz(); });
        }
        for (QComboBox *k : {m_fisAraTur, m_fisAraTedarikci}) {
            connect(k, &QComboBox::currentIndexChanged, this,
                    [this](int) { fisleriSuz(); });
        }
        for (QDateEdit *k : {m_fisAraBaslangic, m_fisAraBitis}) {
            connect(k, &QDateEdit::dateChanged, this,
                    [this](const QDate &) { fisleriSuz(); });
        }

        lay->addWidget(kart);
    }

    m_fisTablo = new QTableWidget(0, 7);
    m_fisTablo->setHorizontalHeaderLabels({
        QString::fromUtf8("Sevkiyat no"),
        QString::fromUtf8("Tarih"),
        QString::fromUtf8("Fiş türü"),
        QString::fromUtf8("Tedarikçi"),
        QString::fromUtf8("İrsaliye"),
        QString::fromUtf8("Sevkiyat kalemi"),
        QString::fromUtf8("İşlemler"),
    });
    m_fisTablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_fisTablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_fisTablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_fisTablo->verticalHeader()->setVisible(false);
    m_fisTablo->setShowGrid(false);
    m_fisTablo->setAlternatingRowColors(true);
    m_fisTablo->verticalHeader()->setDefaultSectionSize(46);
    {
        auto *h = m_fisTablo->horizontalHeader();
        h->setDefaultAlignment(Qt::AlignCenter);
        h->setStretchLastSection(false);
        h->setMinimumSectionSize(90);
        h->setSectionResizeMode(QHeaderView::ResizeToContents);
        // TEDARİKÇİ KOLONU KALAN YERİ ALIYOR: hiçbir kolon esnemezse
        // tablo solda sıkışıp sağında kocaman boşluk bırakıyordu.
        h->setSectionResizeMode(3, QHeaderView::Stretch);
        // İşlemler kolonu düğmelere göre: içerik genişliği hücre
        // widget'ını saymıyor ve "Detaylar" kırpılıyordu.
        h->setSectionResizeMode(6, QHeaderView::Fixed);
        const QFontMetrics fm(font());
        m_fisTablo->setColumnWidth(6,
            fm.horizontalAdvance(QString::fromUtf8("Detaylar")) +
            fm.horizontalAdvance(QString::fromUtf8("Geri Al")) + 130);
    }
    lay->addWidget(m_fisTablo, 1);

    m_fisBos = new QLabel(QString::fromUtf8("Henüz sevkiyat yok."));
    m_fisBos->setAlignment(Qt::AlignCenter);
    m_fisBos->setStyleSheet("color:#94A3B8; padding:16px; font-size:13px;");
    m_fisBos->hide();
    lay->addWidget(m_fisBos);

    return g;
}

// fisleriSuz, süzgeçlere uymayan satırları gizler.
//
// SÜZGEÇ ÇİZİMDE, istekte değil: liste zaten elde. Her tuşa basışta
// sunucuya gitmek listeyi titretir ve yazarken satırlar zıplardı.
void StockDocumentPage::fisleriSuz()
{
    if (!m_fisTablo) return;

    const QString no = m_fisAraNo->text().trimmed().toUpper();
    const QString irs = m_fisAraIrsaliye->text().trimmed().toUpper();
    const QString tur = m_fisAraTur->currentData().toString();
    const QString ted = m_fisAraTedarikci->currentData().toString();
    const QDate bas = m_fisAraBaslangic->date();
    const QDate bit = m_fisAraBitis->date();

    int gorunen = 0;
    for (int r = 0; r < m_fisTablo->rowCount(); ++r) {
        auto *noHucre = m_fisTablo->item(r, 0);
        if (!noHucre) continue;

        bool uyuyor = true;
        if (!no.isEmpty() && !noHucre->text().toUpper().contains(no)) {
            uyuyor = false;
        }
        if (uyuyor && !irs.isEmpty()) {
            auto *h = m_fisTablo->item(r, 4);
            uyuyor = h && h->text().toUpper().contains(irs);
        }
        if (uyuyor && !tur.isEmpty()) {
            uyuyor = noHucre->data(Qt::UserRole + 2).toString() == tur;
        }
        if (uyuyor && !ted.isEmpty()) {
            uyuyor = noHucre->data(Qt::UserRole + 3).toString() == ted;
        }
        if (uyuyor) {
            const QDate t = QDate::fromString(
                m_fisTablo->item(r, 1)->text(), Qt::ISODate);
            if (t.isValid() && (t < bas || t > bit)) uyuyor = false;
        }

        m_fisTablo->setRowHidden(r, !uyuyor);
        if (uyuyor) ++gorunen;
    }

    m_fisBos->setText(m_fisTablo->rowCount() == 0
        ? QString::fromUtf8("Henüz toplu sevkiyat girilmemiş. Yeni "
                            "Sevkiyat sekmesinden ekleyebilirsin.")
        : QString::fromUtf8("Bu süzgece uyan sevkiyat yok."));
    m_fisBos->setVisible(gorunen == 0);
}

// ───────── Tür ve kolonlar ─────────

QString StockDocumentPage::seciliTur() const
{
    return m_tur ? m_tur->currentData().toString() : QString();
}

void StockDocumentPage::turDegisti()
{
    // Tür değişince satırların alanları da değişiyor (sebep yerine fiyat
    // gibi), o yüzden duran satırlar geçersiz kalıyor.
    if (!m_satirlar.isEmpty()) {
        if (QMessageBox::question(this, QString::fromUtf8("Fiş türü"),
                QString::fromUtf8(
                    "Fiş türü değişince satırların alanları da değişiyor "
                    "(mal girişinde fiyat, fire ve çıkışta sebep sorulur). "
                    "Girilmiş satırlar silinecek. Devam edilsin mi?"))
            != QMessageBox::Yes) {
            // Seçim geri alınıyor; sinyal tekrar gelmesin.
            m_tur->blockSignals(true);
            m_tur->setCurrentIndex(m_oncekiTurIndeks);
            m_tur->blockSignals(false);
            return;
        }
    }
    m_oncekiTurIndeks = m_tur->currentIndex();
    formuTemizle();
    baslikAlanlariniTazele();
    kolonlariTazele();
}

void StockDocumentPage::baslikAlanlariniTazele()
{
    const QString tur = seciliTur();
    const bool malGirisi = (tur == "goods_receipt");
    const bool sayim = (tur == "count");

    // Tedarikçi, irsaliye ve fiyat YALNIZ mal girişinde sorulur. Fire
    // fişinde tedarikçi sorulsa "bu fireyi kim getirdi" gibi anlamsız bir
    // soru olurdu.
    if (m_ortakTedarikciKap) m_ortakTedarikciKap->setVisible(malGirisi);
    if (m_irsaliyeKap) m_irsaliyeKap->setVisible(malGirisi);
    if (m_sayanKap) m_sayanKap->setVisible(sayim);

    // Tür açıklaması.
    for (const auto &t : kTurler) {
        if (tur == QString::fromUtf8(t.kod)) {
            auto *etiket = findChild<QLabel *>("turAciklama");
            if (etiket) etiket->setText(QString::fromUtf8(t.aciklama));
            break;
        }
    }
}

void StockDocumentPage::kolonlariTazele()
{
    const QString tur = seciliTur();
    QStringList basliklar;

    if (tur == "goods_receipt") {
        basliklar = {
            QString::fromUtf8("Kalem"),
            QString::fromUtf8("Adet"),
            QString::fromUtf8("Birim"),
            QString::fromUtf8("Alış fiyatı"),
            QString::fromUtf8("Toplam maliyet"),
            QString::fromUtf8("Tedarikçi barkodu"),
            QString::fromUtf8("KDV %"),
            QString::fromUtf8("Marka"),
            QString::fromUtf8("Tedarikçi"),
            QString::fromUtf8("Açıklama"),
            QString::fromUtf8(""),
        };
    } else if (tur == "count") {
        basliklar = {
            QString::fromUtf8("Kalem"),
            QString::fromUtf8("Defterdeki"),
            QString::fromUtf8("Sayılan"),
            QString::fromUtf8("Fark"),
            QString::fromUtf8("Birim"),
            QString::fromUtf8("Açıklama"),
            QString::fromUtf8(""),
        };
    } else {
        basliklar = {
            QString::fromUtf8("Kalem"),
            QString::fromUtf8("Miktar"),
            QString::fromUtf8("Birim"),
            QString::fromUtf8("Sebep"),
            QString::fromUtf8("Sebep notu"),
            QString::fromUtf8("Açıklama"),
            QString::fromUtf8(""),
        };
    }

    m_tablo->setColumnCount(basliklar.size());
    m_tablo->setHorizontalHeaderLabels(basliklar);

    // KOLON GENİŞLİĞİ BAŞLIĞA GÖRE. Sabit genişlikte "Tedarikçi
    // barkodu" başlığı kırpılıp "edarikçi barkod" diye okunuyordu.
    auto *hdr = m_tablo->horizontalHeader();
    hdr->setStretchLastSection(false);
    hdr->setMinimumSectionSize(96);
    const QFontMetrics fm(hdr->font());
    for (int k = 0; k < basliklar.size(); ++k) {
        hdr->setSectionResizeMode(k, QHeaderView::Interactive);
        // Başlık genişliği + hücre dolgusu + açılır kutu payı.
        m_tablo->setColumnWidth(
            k, fm.horizontalAdvance(basliklar[k]) + 48);
    }
    // Kalem adı kalan yeri dolduruyor: en uzun ve en çok okunan kolon.
    hdr->setSectionResizeMode(0, QHeaderView::Stretch);
    // Son kolon silme düğmesi. Genişliği YAZIYA GÖRE: 44 piksel "Sil"
    // yazısını kırpıyordu ve düğme boş bir kutu gibi görünüyordu.
    hdr->setSectionResizeMode(basliklar.size() - 1, QHeaderView::Fixed);
    {
        const QFontMetrics fm(font());
        m_tablo->setColumnWidth(basliklar.size() - 1,
            fm.horizontalAdvance(QString::fromUtf8("Sil")) + 56);
    }
}

// ───────── Yükleme ─────────

void StockDocumentPage::yenile()
{
    m_api->listCatalogSellers([this, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonArray sellers) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;
        m_saticilar = sellers;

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

        listeleriYukle();
        fisleriYukle();
    });
}

void StockDocumentPage::listeleriYukle()
{
    if (m_sellerId.isEmpty()) return;

    m_api->listCatalogSuppliers(m_sellerId,
        [this, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonArray suppliers) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;
        m_tedarikciler = suppliers;

        m_ortakTedarikci->blockSignals(true);
        m_ortakTedarikci->clear();
        m_ortakTedarikci->addItem(QString::fromUtf8("— seçilmedi —"), QString());
        for (const auto &v : m_tedarikciler) {
            const auto s = v.toObject();
            m_ortakTedarikci->addItem(s["name"].toString(), s["id"].toString());
        }
        // YENİ EKLEME LİSTENİN İÇİNDE: ayrı bir düğme alanın yanında
        // yer kaplıyor ve listeye bakan kullanıcı onu görmüyordu.
        m_ortakTedarikci->insertSeparator(m_ortakTedarikci->count());
        m_ortakTedarikci->addItem(
            QString::fromUtf8("+ Yeni tedarikçi ekle…"), kYeniTedarikci);
        m_ortakTedarikci->blockSignals(false);

        // DURAN satırların listesi de tazeleniyor.
        //
        // Gerekli çünkü liste ekranından "Hareket Girişi" ile gelindiğinde
        // satır, tedarikçi listesi henüz sunucudan dönmeden kuruluyor; o
        // satırın kutusu boş kalırdı.
        for (auto &s : m_satirlar) {
            if (!s.tedarikci) continue;
            const QString secili = s.tedarikci->currentData().toString();
            s.tedarikci->blockSignals(true);
            s.tedarikci->clear();
            // "— ortak —" kimseye bir şey anlatmıyordu: üstte seçilen
            // tedarikçinin bu satıra da geçeceğini söylüyor.
            s.tedarikci->addItem(
                QString::fromUtf8("Üstteki tedarikçi"), QString());
            for (const auto &v : m_tedarikciler) {
                const auto t = v.toObject();
                s.tedarikci->addItem(t["name"].toString(), t["id"].toString());
            }
            const QString hedef = secili.isEmpty() && !s.tedarikciElle
                ? m_ortakTedarikci->currentData().toString() : secili;
            const int i = s.tedarikci->findData(hedef);
            if (i >= 0) s.tedarikci->setCurrentIndex(i);
            s.tedarikci->blockSignals(false);
        }
    });
}

void StockDocumentPage::fisleriYukle()
{
    if (m_sellerId.isEmpty()) return;

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    // YALNIZ TOPLU SEVKİYATLAR. Tek kalemlik stok girişleri de defterde
    // fiş açıyor; onlar bu listede görünürse "sevkiyatlarım" tek
    // satırlık kayıtlarla doluyor ve liste işe yaramaz hâle geliyor.
    q.addQueryItem("entry_source", "bulk");
    q.addQueryItem("limit", "50");
    q.addQueryItem("offset", "0");

    m_api->listCatalogDocuments("?" + q.toString(QUrl::FullyEncoded),
        [this, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonObject data) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        m_fisTablo->setRowCount(0);
        // TABLO HER ZAMAN GÖRÜNÜYOR: boşken gizlenince ekran bomboş
        // kalıyor ve kullanıcı burada ne olacağını göremiyor. Kolon
        // başlıkları listenin ne anlatacağını söylüyor.
        if (!ok) {
            m_fisBos->setText(QString::fromUtf8("Sevkiyat listesi alınamadı."));
            m_fisBos->show();
            return;
        }
        sevkiyatlariCiz(data["documents"].toArray());
    });
}


// sevkiyatlariCiz, sunucudan gelen fiş dizisini tabloya yazar.
//
// AĞDAN AYRI: fişleri getiren fonksiyonun içinde duruyordu ve ekran
// testi tabloyu hiç çizdiremiyordu. Çizim ayrı durunca test gerçek
// yanıtı verip kolonları, düğmeleri ve genişlikleri denetliyor.
void StockDocumentPage::sevkiyatlariCiz(const QJsonArray &fisler)
{
    if (!m_fisTablo) return;
    m_fisTablo->setRowCount(0);

    // Süzgeç satırlar çizildikten SONRA uygulanıyor.

    for (const auto &v : fisler) {
        const auto f = v.toObject();
        const int row = m_fisTablo->rowCount();
        m_fisTablo->insertRow(row);

        // SEVKİYAT NUMARASI fişin kimliğinden türetiliyor; raporlarda
        // da aynı numara yazıyor ve iki ekran birbirine bağlanıyor.
        const QString fisKimlik = f["id"].toString();
        auto *no = new QTableWidgetItem(
            "SVK-" + fisKimlik.left(8).toUpper());
        no->setData(Qt::UserRole, fisKimlik);
        no->setToolTip(QString::fromUtf8(
            "Bu sevkiyatın numarası. Üretim ve tedarik raporlarında "
            "aynı numarayla görünüyor."));
        no->setTextAlignment(Qt::AlignCenter);
        // Süzgeç satırın kendi verisinden okuyor: ekrandaki metin
        // biçimlendirilmiş, ham değer burada duruyor.
        no->setData(Qt::UserRole + 2, f["kind"].toString());
        no->setData(Qt::UserRole + 3, f["supplier_id"].toString());
        m_fisTablo->setItem(row, 0, no);

        auto *tarihHucre = new QTableWidgetItem(f["date"].toString());
        tarihHucre->setTextAlignment(Qt::AlignCenter);
        m_fisTablo->setItem(row, 1, tarihHucre);
        auto ortala = [this, row](int kolon, const QString &metin) {
            auto *h = new QTableWidgetItem(
                metin.isEmpty() ? QString::fromUtf8("—") : metin);
            h->setTextAlignment(Qt::AlignCenter);
            m_fisTablo->setItem(row, kolon, h);
        };
        // FİŞ TÜRÜ BAŞ HARFLERİ BÜYÜK: sunucu "mal girişi" diye
        // düz metin gönderiyor, ekran başlık gibi yazıyor.
        ortala(2, basHarfleriBuyuk(f["kind_text"].toString()));
        ortala(3, f["supplier_name"].toString());
        ortala(4, f["waybill_no"].toString());
        auto *kalem = new QTableWidgetItem(
            QString::number(f["line_count"].toInt()) +
            QString::fromUtf8(" kalem"));
        kalem->setTextAlignment(Qt::AlignCenter);
        m_fisTablo->setItem(row, 5, kalem);

        // ── İşlemler ──
        //
        // Düğmeler SATIRIN KENDİSİNDE: altta tek bir "seçili fişi
        // geri al" düğmesi varken kullanıcı önce satırı seçmek, sonra
        // gözünü sayfanın altına indirmek zorundaydı.
        const QString fisID = f["id"].toString();
        const bool kapatilmis = f["reversed"].toBool();
        const bool tersFis =
            !f["reverses_document_id"].toString().isEmpty();

        auto *kap = new QWidget;
        auto *kLay = new QHBoxLayout(kap);
        kLay->setContentsMargins(6, 0, 6, 0);
        kLay->setSpacing(6);

        auto *detay = new QPushButton(QString::fromUtf8("Detaylar"));
        detay->setCursor(Qt::PointingHandCursor);
        connect(detay, &QPushButton::clicked, this, [this, fisID] {
            sevkiyatDetayi(fisID);
        });
        kLay->addWidget(detay);

        // GÜNCELLEME YOK ve bu bilerek: kaydedilmiş sevkiyat
        // düzeltilmiyor. Satırları değiştirmek geçmiş bir bakiyeyi
        // sessizce değiştirmek olurdu. Yanlış girilen sevkiyat geri
        // alınıp doğrusu yeniden giriliyor; iki kayıt da defterde
        // duruyor.
        auto *sil = new QPushButton(QString::fromUtf8("Geri Al"));
        sil->setObjectName("tehlikeBtn");
        sil->setCursor(Qt::PointingHandCursor);
        sil->setEnabled(!kapatilmis && !tersFis);
        sil->setToolTip(kapatilmis
            ? QString::fromUtf8("Bu sevkiyat zaten geri alınmış.")
            : tersFis
                ? QString::fromUtf8(
                      "Bu bir geri alma fişi; geri alınamaz.")
                : QString::fromUtf8(
                      "Sevkiyat silinmiyor, GERİ ALINIYOR.\n\n"
                      "Satırlarının tersini taşıyan ikinci bir fiş "
                      "yazılıyor: eski fiş yerinde duruyor, ikisinin "
                      "toplamı sıfır çıkıyor ve bakiye kendiliğinden "
                      "düzeliyor."));
        connect(sil, &QPushButton::clicked, this, [this, fisID] {
            sevkiyatiGeriAl(fisID);
        });
        kLay->addWidget(sil);
        kLay->addStretch();

        m_fisTablo->setCellWidget(row, 6, kap);

        // Geri alınmış ya da geri alma fişi olan satır SOLUK: defterde
        // duruyor ama bakiyeye etkisi yok.
        if (kapatilmis || tersFis) {
            for (int k = 0; k < 6; ++k) {
                if (auto *h = m_fisTablo->item(row, k)) {
                    h->setForeground(QColor("#94A3B8"));
                }
            }
        }
    }

    // Tedarikçi süzgeci listeden doluyor: boş bir açılır kutu
    // kullanıcıya hiçbir şey sormuyor.
    tedarikciSuzgeciniDoldur();
    fisleriSuz();
}

// ───────── Satırlar ─────────

void StockDocumentPage::varOlanKalemEkle()
{
    if (m_sellerId.isEmpty()) {
        QMessageBox::warning(this, QString::fromUtf8("Satır"),
                             QString::fromUtf8("Önce satıcı seçin."));
        return;
    }

    // Reçete ekranıyla AYNI pencere: arama kutusu üstte, liste altında,
    // sayfalı. Kalemin elindeki miktarı da görünüyor — fiş satırına hangi
    // kalemi koyacağına ona bakarak karar veriliyor.
    const QJsonObject kalem =
        ItemPickerDialog::sec(m_api, m_sellerId, QString(), this);
    if (kalem.isEmpty()) return;

    satirEkle(kalem);
}

void StockDocumentPage::yeniKalemEkle()
{
    if (m_sellerId.isEmpty()) {
        QMessageBox::warning(this, QString::fromUtf8("Satır"),
                             QString::fromUtf8("Önce satıcı seçin."));
        return;
    }

    // AYNI form, PENCERE kabuğunda: fişin yarım dolu satırları ekranda
    // kalmak zorunda, bu yüzden sayfaya geçilmiyor. Dönen kalem doğrudan
    // yeni satıra yerleşiyor.
    const QJsonObject kalem =
        ItemEditForm::yeniPencerede(m_api, m_sellerId, {}, this);

    // İptal edilince boş dönüyor ve HİÇBİR satır eklenmiyor; fişin geri
    // kalanı duruyor.
    if (kalem.isEmpty()) return;
    satirEkle(kalem);
}

void StockDocumentPage::satirEkle(const QJsonObject &item)
{
    const QString tur = seciliTur();
    const int row = m_tablo->rowCount();
    m_tablo->insertRow(row);

    SatirAlanlari s;
    s.itemId = item["id"].toString();
    s.ad = item["name"].toString();
    s.stokKodu = item["stock_code"].toString();
    s.birim = item["unit_name"].toString();
    s.markaAdi = item["brand_name"].toString();
    s.defterdeki = item["balance"].toString();

    int kolon = 0;

    // ── Kalem ──
    auto *kalemHucre = new QTableWidgetItem(
        s.stokKodu.isEmpty() ? s.ad : QString("%1  (%2)").arg(s.ad, s.stokKodu));
    kalemHucre->setData(Qt::UserRole, s.itemId);
    // Kalem adı SOLDA: uzun metin ortalanınca satırlar hizasız duruyor.
    kalemHucre->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    m_tablo->setItem(row, kolon++, kalemHucre);

    if (tur == "count") {
        // ── Defterdeki ──
        //
        // Sayım fişinde kullanıcı FARKI değil SAYDIĞI miktarı yazıyor;
        // farkı ekran hesaplıyor. Kullanıcının eline kalem alıp çıkarma
        // yapması gerekmiyor.
        auto *defter = new QTableWidgetItem(s.defterdeki);
        defter->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);
        m_tablo->setItem(row, kolon++, defter);

        s.miktar = new QLineEdit;
        s.miktar->setPlaceholderText(QString::fromUtf8("sayılan"));
        s.miktar->setAlignment(Qt::AlignRight);
        m_tablo->setCellWidget(row, kolon++, s.miktar);

        s.fark = new QLabel("—");
        s.fark->setAlignment(Qt::AlignRight | Qt::AlignVCenter);
        m_tablo->setCellWidget(row, kolon++, s.fark);

        {
            auto *birimHucre = new QTableWidgetItem(s.birim);
            birimHucre->setTextAlignment(Qt::AlignCenter);
            m_tablo->setItem(row, kolon++, birimHucre);
        }

        s.aciklama = new QLineEdit;
        m_tablo->setCellWidget(row, kolon++, s.aciklama);
    } else {
        // ── Adet ──
        //
        // Kullanıcı kaç birim girdiğini yazıyor. Eskiden burada ambalaj
        // çarpanı vardı ("1 top × 100 adet"); üç kutu, bir çarpım ve salt
        // okunur bir miktar kutusu ekranı okunmaz hâle getiriyordu.
        // Ambalaj kalemin kendi özelliği olarak zaten tutuluyor.
        s.miktar = new QLineEdit;
        s.miktar->setPlaceholderText("0");
        s.miktar->setAlignment(Qt::AlignRight);
        s.miktar->setToolTip(QString::fromUtf8(
            "Bu girişte eklenecek stok miktarı.\n\n"
            "Eksi yazmıyorsun: yön fiş türünden geliyor."));
        m_tablo->setCellWidget(row, kolon++, s.miktar);

        {
            auto *birimHucre = new QTableWidgetItem(s.birim);
            birimHucre->setTextAlignment(Qt::AlignCenter);
            m_tablo->setItem(row, kolon++, birimHucre);
        }

        if (tur == "goods_receipt") {
            // ── Alış fiyatı ──
            s.fiyat = new QLineEdit;
            s.fiyat->setPlaceholderText("0,00");
            s.fiyat->setAlignment(Qt::AlignRight);
            s.fiyat->setToolTip(QString::fromUtf8(
                "Bu teslimatta BİRİM başına ödediğin para.\n\n"
                "Kalemin sabit fiyatı yok: aynı kalemi başka gün başka "
                "fiyata alıyorsun ve defter her girişin kendi fiyatını "
                "tutuyor."));
            m_tablo->setCellWidget(row, kolon++, s.fiyat);

            // ── Toplam maliyet ──
            //
            // Adet × fiyat, canlı. Kullanıcının kâğıt kalemle çarpması
            // ya da kaydedip sonucu görmesi gerekmiyor.
            s.toplam = new QLabel("—");
            s.toplam->setAlignment(Qt::AlignRight | Qt::AlignVCenter);
            s.toplam->setToolTip(QString::fromUtf8(
                "Adet × alış fiyatı. Satırdan girilmiyor, hesaplanıyor."));
            m_tablo->setCellWidget(row, kolon++, s.toplam);

            // ── Tedarikçi barkodu ──
            s.tedBarkod = new QLineEdit;
            s.tedBarkod->setText(item["supplier_barcode"].toString());
            s.tedBarkod->setToolTip(QString::fromUtf8(
                "TEDARİKÇİNİN kendi barkodu — malın geldiği kutuda yazan "
                "kod.\n\n"
                "Kalemin barkodu değil: aynı mal her tedarikçide başka "
                "barkodla gelebiliyor. Bu girişin üstüne donuyor."));
            m_tablo->setCellWidget(row, kolon++, s.tedBarkod);

            // ── KDV oranı ──
            s.kdv = new QLineEdit;
            s.kdv->setPlaceholderText("20");
            s.kdv->setAlignment(Qt::AlignRight);
            s.kdv->setText(item["vat_rate"].toString());
            s.kdv->setToolTip(QString::fromUtf8(
                "Bu girişin KDV oranı, yüzde olarak.\n\n"
                "Kalemin bugünkü oranı hazır geliyor; fatura başka oran "
                "yazıyorsa burada değiştiriliyor."));
            m_tablo->setCellWidget(row, kolon++, s.kdv);

            // Marka kalemin kendi alanı; satırda okunuyor, değiştirilmiyor.
            auto *marka = new QTableWidgetItem(
                s.markaAdi.isEmpty() ? QString::fromUtf8("—") : s.markaAdi);
            marka->setTextAlignment(Qt::AlignCenter);
            marka->setToolTip(QString::fromUtf8(
                "Kalemin markası. Satırda değiştirilmiyor; kalem ekranından "
                "düzeltiliyor."));
            m_tablo->setItem(row, kolon++, marka);

            s.tedarikci = new QComboBox;
            acilirListe(s.tedarikci);
            s.tedarikci->addItem(QString::fromUtf8("Üstteki tedarikçi"), QString());
            for (const auto &v : m_tedarikciler) {
                const auto t = v.toObject();
                s.tedarikci->addItem(t["name"].toString(), t["id"].toString());
            }
            // Üstteki ortak tedarikçi duran satırlara da yerleşiyor.
            const QString ortak = m_ortakTedarikci
                ? m_ortakTedarikci->currentData().toString() : QString();
            if (!ortak.isEmpty()) {
                const int i = s.tedarikci->findData(ortak);
                if (i >= 0) s.tedarikci->setCurrentIndex(i);
            }
            m_tablo->setCellWidget(row, kolon++, s.tedarikci);

            s.aciklama = new QLineEdit;
            m_tablo->setCellWidget(row, kolon++, s.aciklama);
        } else {
            // ── Çıkış ve fire: sebep ──
            //
            // Sebep KAPALI LİSTE: serbest metinde aynı sebep on farklı
            // yazımla girilir ve "en çok hangi sebepten fire veriyoruz"
            // sorusu cevapsız kalır.
            s.sebep = new QComboBox;
            acilirListe(s.sebep);
            s.sebep->addItem(QString::fromUtf8("— seçilmedi —"), QString());
            for (const auto &r : kSebepler) {
                s.sebep->addItem(QString::fromUtf8(r.ad),
                                 QString::fromUtf8(r.kod));
            }
            m_tablo->setCellWidget(row, kolon++, s.sebep);

            s.sebepNotu = new QLineEdit;
            s.sebepNotu->setPlaceholderText(QString::fromUtf8("yalnız \"Diğer\"de"));
            s.sebepNotu->setEnabled(false);
            s.sebepNotu->setToolTip(QString::fromUtf8(
                "\"Diğer\" seçildiğinde ZORUNLU. Listede olmayan sebep "
                "burada yazılıyor; liste zamanla buradan büyüyor."));
            m_tablo->setCellWidget(row, kolon++, s.sebepNotu);

            auto *sebepKutu = s.sebep;
            auto *notKutu = s.sebepNotu;
            connect(sebepKutu, &QComboBox::currentIndexChanged, this,
                    [sebepKutu, notKutu](int) {
                const bool diger = sebepKutu->currentData().toString() == "other";
                notKutu->setEnabled(diger);
                if (!diger) notKutu->clear();
            });

            s.aciklama = new QLineEdit;
            m_tablo->setCellWidget(row, kolon++, s.aciklama);
        }
    }

    // ── Sil ──
    //
    // YAZISI OKUNUYOR. "×" tek başına duruyordu ve hücrede boş bir kutu
    // gibi görünüyordu; kullanıcı ne düğmesi olduğunu ancak üstüne
    // gelince öğreniyordu.
    auto *silBtn = new QPushButton(QString::fromUtf8("Sil"));
    silBtn->setObjectName("tehlikeBtn");
    silBtn->setCursor(Qt::PointingHandCursor);
    silBtn->setMinimumWidth(64);
    silBtn->setToolTip(QString::fromUtf8("Satırı fişten kaldırır."));
    m_tablo->setCellWidget(row, kolon, silBtn);
    connect(silBtn, &QPushButton::clicked, this, [this, silBtn] {
        // Satır numarası silme sırasında kayıyor: düğmeden satırı bul.
        for (int r = 0; r < m_tablo->rowCount(); ++r) {
            if (m_tablo->cellWidget(r, m_tablo->columnCount() - 1) == silBtn) {
                m_tablo->removeRow(r);
                m_satirlar.removeAt(r);
                dusecekleriTazele();
                return;
            }
        }
    });

    m_satirlar.append(s);

    // Satır numarası SABİT DEĞİL: aradan bir satır silinince kayıyor. O
    // yüzden bağlantılar indeks değil GEREÇ kimliği taşıyor ve satırı her
    // seferinde gereçten buluyor.
    auto satirBul = [this](QWidget *gerec) -> int {
        for (int i = 0; i < m_satirlar.size(); ++i) {
            if (m_satirlar[i].miktar == gerec
                || m_satirlar[i].tedarikci == gerec
                || m_satirlar[i].fiyat == gerec) {
                return i;
            }
        }
        return -1;
    };

    // Adet ya da fiyat değişince TOPLAM MALİYET canlı yazılıyor:
    // kullanıcının çarpma yapması ya da kaydedip sonucu görmesi
    // gerekmiyor.
    for (QLineEdit *kutu : {s.miktar, s.fiyat}) {
        if (!kutu) continue;
        connect(kutu, &QLineEdit::textChanged, this, [this, satirBul, kutu] {
            const int indeks = satirBul(kutu);
            if (indeks < 0) return;
            miktariTazele(indeks);
        });
    }

    miktariTazele(m_satirlar.size() - 1);


    // Miktar değişince sayım farkı ve üretim tüketimi yeniden hesaplanıyor.
    auto *miktarKutu = s.miktar;
    connect(miktarKutu, &QLineEdit::textChanged, this,
            [this, satirBul, miktarKutu] {
        const int indeks = satirBul(miktarKutu);
        if (indeks < 0) return;
        auto &sa = m_satirlar[indeks];
        if (sa.fark) {
            const double d = metniSayiya(sa.defterdeki);
            const double sayilan = metniSayiya(sa.miktar->text());
            const double fark = sayilan - d;
            sa.fark->setText(sa.miktar->text().trimmed().isEmpty()
                                 ? QString::fromUtf8("—")
                                 : (fark > 0 ? "+" : "") + sayiyiMetne(fark));
            sa.fark->setStyleSheet(fark < 0
                ? QString("color:%1; font-weight:600;").arg(kEksiRenk)
                : QString("color:#4CAF50; font-weight:600;"));
        }
        dusecekleriTazele();
    });

    if (s.tedarikci) {
        auto *kutu = s.tedarikci;
        connect(kutu, &QComboBox::currentIndexChanged, this,
                [this, satirBul, kutu](int) {
            // Kullanıcı bu satırın tedarikçisini kendi seçti: üstteki ortak
            // seçim artık bu satırı bozmuyor.
            const int indeks = satirBul(kutu);
            if (indeks >= 0) m_satirlar[indeks].tedarikciElle = true;
        });
    }

    // Reçeteyi yalnız mal girişinde soruyoruz: üretim yalnız girişten doğuyor.
    if (tur == "goods_receipt") {
        receteYukle(m_satirlar.size() - 1);
    }
    m_hata->hide();
}

void StockDocumentPage::receteYukle(int satirIndeks)
{
    if (satirIndeks < 0 || satirIndeks >= m_satirlar.size()) return;
    const QString itemId = m_satirlar[satirIndeks].itemId;

    m_api->listCatalogComponentChildren(itemId, m_sellerId,
        [this, itemId, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonArray lines, QString) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;
        // Satır bu arada silinmiş olabilir: kimlikle buluyoruz, indeksle değil.
        for (int i = 0; i < m_satirlar.size(); ++i) {
            if (m_satirlar[i].itemId != itemId) continue;
            m_satirlar[i].receteSatirlari = lines;
            if (!lines.isEmpty() && m_satirlar[i].fiyat) {
                // Üretilen kalemin alış fiyatı yok: maliyeti bileşenlerden
                // geliyor. Alan kapanıyor ki kullanıcı uydurma bir fiyat
                // girmesin.
                m_satirlar[i].fiyat->clear();
                m_satirlar[i].fiyat->setEnabled(false);
                m_satirlar[i].fiyat->setPlaceholderText(
                    QString::fromUtf8("üretiliyor"));
            }
        }
        dusecekleriTazele();
    });
}

void StockDocumentPage::dusecekleriTazele()
{
    if (seciliTur() != "goods_receipt") {
        m_dusecekler->hide();
        return;
    }

    // Aynı bileşen birden çok üretim satırında geçebiliyor: toplanıyor.
    QMap<QString, double> toplam;
    QMap<QString, QString> birimler;

    for (const auto &s : m_satirlar) {
        if (s.receteSatirlari.isEmpty()) continue;
        const double adet = metniSayiya(s.miktar->text());
        if (adet <= 0) continue;

        for (const auto &v : s.receteSatirlari) {
            const auto l = v.toObject();
            const QString ad = l["component_name"].toString();
            toplam[ad] += metniSayiya(l["quantity"].toString()) * adet;
            birimler[ad] = l["unit_name"].toString();
        }
    }

    if (toplam.isEmpty()) {
        m_dusecekler->hide();
        return;
    }

    QStringList parcalar;
    for (auto it = toplam.constBegin(); it != toplam.constEnd(); ++it) {
        parcalar << QString("%1 %2 %3")
                        .arg(it.key(), sayiyiMetne(it.value()),
                             birimler[it.key()]);
    }
    // TEMSİLÎ, DÜŞMÜYOR. Eskiden burada "düşecekler" yazıyordu ve
    // gerçekten düşüyordu; artık düşmüyor (ADR-0041 ve 14-hareket-gecmisi).
    // Yazı da onu söylemek zorunda: kullanıcı "stoğum azalacak" diye
    // okuyup azalmadığını görünce hangisine inanacağını bilemiyor.
    m_dusecekler->setText(QString::fromUtf8(
        "Reçeteye göre temsilî tüketim (stoktan DÜŞMEZ):  ") +
        parcalar.join("  ·  "));
    m_dusecekler->show();
}

// ───────── Kaydetme ─────────

QJsonObject StockDocumentPage::istekKur(QString *hata) const
{
    QJsonObject istek;
    const QString tur = seciliTur();

    if (m_sellerId.isEmpty()) {
        *hata = QString::fromUtf8("Satıcı seçilmedi.");
        return {};
    }
    if (m_satirlar.isEmpty()) {
        *hata = QString::fromUtf8("Fişin en az bir satırı olmalı.");
        return {};
    }

    istek["seller_id"] = m_sellerId;
    istek["kind"] = tur;
    // BU EKRANDAN GİRİLEN FİŞ TOPLU SEVKİYAT. Tek kalemlik stok girişi
    // ekranı bunu göndermiyor ve "single" sayılıyor; sevkiyat listesi
    // yalnız buradan gireni gösteriyor.
    istek["entry_source"] = "bulk";
    istek["date"] = m_tarih->date().toString("yyyy-MM-dd");

    if (tur == "goods_receipt") {
        istek["supplier_id"] = m_ortakTedarikci->currentData().toString();
        istek["waybill_no"] = m_irsaliyeNo->text().trimmed();
    } else if (tur == "count") {
        istek["counted_by"] = m_sayan->text().trimmed();
    }

    QJsonArray satirlar;
    for (int i = 0; i < m_satirlar.size(); ++i) {
        const auto &s = m_satirlar[i];
        QJsonObject l;
        l["item_id"] = s.itemId;

        const QString miktarMetni = s.miktar->text().trimmed();
        if (miktarMetni.isEmpty()) {
            *hata = QString::fromUtf8("%1. satırın miktarı girilmedi: %2")
                        .arg(i + 1).arg(s.ad);
            return {};
        }

        if (tur == "count") {
            // Sunucuya FARK gidiyor: sayım fişi defterle sayılan arasındaki
            // farkı yazıyor, sayılan miktarı değil. Fark eksi de olabiliyor
            // ve sayım tek fişte iki yön taşıyan tek tür.
            const double fark = metniSayiya(miktarMetni)
                                - metniSayiya(s.defterdeki);
            if (qFuzzyIsNull(fark)) {
                *hata = QString::fromUtf8(
                            "%1 satırında fark yok; sayım fişine fark "
                            "çıkmayan kalem yazılmıyor.").arg(s.ad);
                return {};
            }
            l["quantity"] = sayiyiMetne(fark);
        } else {
            l["quantity"] = miktarMetni;
        }

        // Fiyat BİRİM BAŞINA: ambalaj çarpanı kalktı, bölme yok.
        if (s.fiyat && s.fiyat->isEnabled()
            && !s.fiyat->text().trimmed().isEmpty()) {
            l["unit_price"] = s.fiyat->text().trimmed();
        }
        // Bu girişin DONDURULAN alanları: kalem sonradan değişse bile
        // hareketin üstünde o günkü değer kalıyor.
        if (s.tedBarkod && !s.tedBarkod->text().trimmed().isEmpty()) {
            l["supplier_barcode"] = s.tedBarkod->text().trimmed();
        }
        if (s.kdv && !s.kdv->text().trimmed().isEmpty()) {
            l["vat_rate"] = s.kdv->text().trimmed();
        }
        if (s.tedarikci) {
            l["supplier_id"] = s.tedarikci->currentData().toString();
        }
        if (s.sebep) {
            const QString sebep = s.sebep->currentData().toString();
            if (sebep.isEmpty()) {
                *hata = QString::fromUtf8("%1 satırının sebebi seçilmedi.")
                            .arg(s.ad);
                return {};
            }
            l["reason"] = sebep;
            if (sebep == "other") {
                const QString not_ = s.sebepNotu->text().trimmed();
                if (not_.isEmpty()) {
                    *hata = QString::fromUtf8(
                                "%1 satırında \"Diğer\" seçildi; sebep notu "
                                "zorunlu.").arg(s.ad);
                    return {};
                }
                l["reason_note"] = not_;
            }
        }
        if (s.aciklama && !s.aciklama->text().trimmed().isEmpty()) {
            l["note"] = s.aciklama->text().trimmed();
        }
        satirlar.append(l);
    }
    istek["lines"] = satirlar;

    // Tedarikçi: satın alınan satır varsa zorunlu. Bütün satırları üretim
    // olan fişte tedarikçi yok — kimseden mal alınmamış, dükkânda
    // üretilmiş. Sunucu da aynı kuralı uyguluyor.
    if (tur == "goods_receipt"
        && m_ortakTedarikci->currentData().toString().isEmpty()) {
        for (int i = 0; i < m_satirlar.size(); ++i) {
            const auto &s = m_satirlar[i];
            const bool uretim = !s.receteSatirlari.isEmpty();
            const bool satirTedarikcisi = s.tedarikci
                && !s.tedarikci->currentData().toString().isEmpty();
            if (!uretim && !satirTedarikcisi) {
                *hata = QString::fromUtf8(
                            "Satın alınan satır var; ortak tedarikçi ya da o "
                            "satırın tedarikçisi seçilmeli: %1").arg(s.ad);
                return {};
            }
        }
    }

    return istek;
}

void StockDocumentPage::kaydet()
{
    QString hata;
    QJsonObject istek = istekKur(&hata);
    if (!hata.isEmpty()) {
        m_hata->setText(hata);
        m_hata->show();
        return;
    }
    m_hata->hide();
    gonder(istek, false);
}

void StockDocumentPage::gonder(const QJsonObject &istek, bool onay)
{
    QJsonObject govde = istek;
    govde["confirm_negative"] = onay;

    m_kaydetBtn->setEnabled(false);
    m_api->createCatalogDocument(govde,
        [this, istek, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonObject sonuc, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        m_kaydetBtn->setEnabled(true);

        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Fiş kaydedilemedi.") : hata);
            m_hata->show();
            return;
        }

        // Eksiye düşme uyarısı: kayıt REDDEDİLMİYOR, yalnız onay isteniyor.
        //
        // Engellenseydi kullanıcı fiilen yapmış olduğu işi kaydedemez ve
        // uydurma bir giriş fişi açardı; o fiş defteri kalıcı olarak bozar.
        if (sonuc["needs_confirmation"].toBool()) {
            QStringList satirlar;
            for (const auto &v : sonuc["shortfalls"].toArray()) {
                const auto e = v.toObject();
                satirlar << QString("  • %1:  %2 %3")
                                .arg(e["item_name"].toString(),
                                     e["shortfall"].toString(),
                                     e["unit_name"].toString());
            }
            const auto cevap = QMessageBox::question(this,
                QString::fromUtf8("Eldeki yetmiyor"),
                QString::fromUtf8(
                    "Bu fiş kaydedilince şu kalemlerin eldeki miktarı "
                    "sıfırın altına düşecek:\n\n%1\n\n"
                    "Bu bir hata değil — büyük olasılıkla girilmemiş bir mal "
                    "girişi var. Kayıt yapılsın mı?\n\n"
                    "Kalemler listede eksi işaretiyle görünecek ve giriş fişi "
                    "kaydedilince işaret kendiliğinden kalkacak.")
                    .arg(satirlar.join("\n")));
            if (cevap == QMessageBox::Yes) {
                gonder(istek, true);
            }
            return;
        }

        // HABER BASILAN DÜĞMENİN ÜSTÜNDE: işletim sisteminin kendi
        // penceresi ekranın ortasında açılıp akışı kesiyordu ve
        // "bakiyeler güncellendi" kullanıcıya bir şey anlatmıyordu.
        dugmeBasariGoster(m_kaydetBtn,
                          QString::fromUtf8("Sevkiyat kaydedildi"), this);
        formuTemizle();
        fisleriYukle();
    });
}

void StockDocumentPage::formuTemizle()
{
    m_satirlar.clear();
    if (m_tablo) m_tablo->setRowCount(0);
    if (m_irsaliyeNo) m_irsaliyeNo->clear();
    if (m_sayan) m_sayan->clear();
    if (m_dusecekler) m_dusecekler->hide();
    if (m_hata) m_hata->hide();
}

void StockDocumentPage::yeniTedarikciEkle()
{
    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni tedarikçi"),
        QString::fromUtf8("Tedarikçiyi şimdi açıyorsun; yalnız unvanı "
                          "soruluyor. Vergi dairesi, adres ve iletişim "
                          "Müşteri ve Tedarikçi ekranından tamamlanıyor."),
        QString::fromUtf8("Tedarikçi unvanı"),
        QString::fromUtf8("örnek: Yazan Kağıt Ltd. Şti."),
        QString::fromUtf8("Tedarikçiyi Ekle"));
    if (ad.isEmpty()) return;

    // Tedarikçi İş ortakları context'ine yazılıyor; yalnız unvan soruluyor.
    // Vergi dairesi, adres ve iletişim kendi yönetim ekranından
    // tamamlanıyor — amaç ekran değiştirmeden fişe devam edebilmek.
    QJsonObject body;
    body["role"] = "supplier";
    body["title"] = ad;
    m_api->createBusinessPartner(body,
        [this, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonObject partner, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            QMessageBox::warning(this, QString::fromUtf8("Yeni tedarikçi"),
                                 hata);
            return;
        }
        const QString id = partner["id"].toString();
        const QString ad = partner["title"].toString();

        QJsonObject kayit;
        kayit["id"] = id;
        kayit["name"] = ad;
        m_tedarikciler.append(kayit);

        // Yeni kayıt "+ Yeni tedarikçi ekle" satırının ÜSTÜNE giriyor:
        // komut satırı her zaman en altta kalmalı.
        const int komutSatiri = m_ortakTedarikci->findData(kYeniTedarikci);
        const int yer = komutSatiri > 0 ? komutSatiri - 1
                                        : m_ortakTedarikci->count();
        m_ortakTedarikci->blockSignals(true);
        m_ortakTedarikci->insertItem(yer, ad, id);
        m_ortakTedarikci->setCurrentIndex(yer);
        m_ortakTedarikci->blockSignals(false);

        // Duran satırların listesi de büyüyor: kullanıcı yeni tedarikçiyi
        // o satırlarda da seçebilsin.
        for (auto &s : m_satirlar) {
            if (s.tedarikci) s.tedarikci->addItem(ad, id);
        }
    });
}

void StockDocumentPage::kalemleBasla(const QString &sellerId,
                                     const QString &itemId)
{
    // Listeden "Hareket Girişi" ile gelindi: kullanıcı kalemi ikinci kez
    // aramıyor, satır hazır geliyor.
    const bool saticiDegisti = (sellerId != m_sellerId);
    m_sellerId = sellerId;

    if (m_satici) {
        const int i = m_satici->findData(sellerId);
        if (i >= 0) {
            m_satici->blockSignals(true);
            m_satici->setCurrentIndex(i);
            m_satici->blockSignals(false);
        }
    }
    if (saticiDegisti) {
        formuTemizle();
        listeleriYukle();
        fisleriYukle();
    }

    m_api->getCatalogItem(itemId, sellerId,
        [this, kendim = QPointer<StockDocumentPage>(this)](bool ok, QJsonObject item, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Kalem alınamadı.") : hata);
            m_hata->show();
            return;
        }
        satirEkle(item);
    });
}

// miktariTazele, satırın TOPLAM MALİYETİNİ yeniden yazar.
//
// Adı mirastan kalma: eskiden burada ambalaj çarpanı vardı ve miktarı
// "1 top × 100 adet" hesabından yazıyordu. Ambalaj kalemin kendi
// özelliği olarak tutulduğu için o hesap kalktı; geriye satırda canlı
// durması gereken tek türetilmiş sayı kaldı.
void StockDocumentPage::miktariTazele(int satirIndeks)
{
    if (satirIndeks < 0 || satirIndeks >= m_satirlar.size()) return;
    auto &s = m_satirlar[satirIndeks];
    if (!s.toplam || !s.miktar || !s.fiyat) {
        dusecekleriTazele();
        return;
    }

    const QString adet = s.miktar->text().trimmed();
    const QString fiyat = s.fiyat->text().trimmed();
    if (adet.isEmpty() || fiyat.isEmpty()) {
        // Yarım bilgiden çıkan sayı kullanıcıyı yanıltır.
        s.toplam->setText(QString::fromUtf8("—"));
        dusecekleriTazele();
        return;
    }

    s.toplam->setText(sayiyiMetne(metniSayiya(adet) * metniSayiya(fiyat)));
    dusecekleriTazele();
}

// sevkiyatDetayi, kaydedilmiş sevkiyatın satırlarını pencerede açar.
//
// Liste yalnız başlığı gösteriyor; "bu sevkiyatta ne geldi" sorusunun
// cevabı satırlarda. Listeye on kolon daha eklemek yerine detay ayrı
// pencerede duruyor.
void StockDocumentPage::sevkiyatDetayi(const QString &fisID)
{
    m_api->getCatalogDocument(fisID, m_sellerId,
        [this, kendim = QPointer<StockDocumentPage>(this)]
        (bool ok, QJsonObject fis, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Sevkiyat"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Sevkiyat okunamadı.")
                            : hata);
            return;
        }

        QDialog pencere(this);
        pencere.setWindowTitle(QString::fromUtf8("Sevkiyat Detayı"));
        pencere.setStyleSheet(sayfaStili());
        pencere.setMinimumSize(900, 560);

        auto *lay = new QVBoxLayout(&pencere);
        lay->setContentsMargins(24, 20, 24, 18);
        lay->setSpacing(12);

        QStringList ust;
        ust << fis["date"].toString();
        ust << fis["kind_text"].toString();
        if (!fis["supplier_name"].toString().isEmpty()) {
            ust << fis["supplier_name"].toString();
        }
        if (!fis["waybill_no"].toString().isEmpty()) {
            ust << QString::fromUtf8("İrsaliye ") + fis["waybill_no"].toString();
        }
        auto *baslik = new QLabel(ust.join(QString::fromUtf8("   ·   ")));
        baslik->setObjectName("pageTitle");
        baslik->setWordWrap(true);
        lay->addWidget(baslik);

        // GERİ ALINMIŞ SATIR NOTU.
        //
        // Ters kayıtlar listede YOK: tek hareket geri alınınca ters satır
        // aynı fişe yazılıyor ve burada ikinci bir kalem gibi görünüyordu.
        // Ama hiç söylenmezse fiş "iki kalem geldi" diyor, oysa biri geri
        // alınmış. Not o boşluğu kapatıyor.
        if (const int geri = fis["reversed_line_count"].toInt(); geri > 0) {
            auto *not_ = new QLabel(QString::fromUtf8(
                "Bu sevkiyatın %1 satırı geri alındı. Geri alınan satırlar "
                "aşağıda listelenmiyor; defterde duruyor ve bakiyeye "
                "etkisi sıfırlandı.").arg(geri));
            not_->setWordWrap(true);
            not_->setStyleSheet(
                "color:#92400E; background:#FFFBEB;"
                "border:1px solid #FDE68A; border-radius:10px;"
                "padding:10px 13px; font-size:12px;");
            lay->addWidget(not_);
        }

        const QJsonArray satirlar = fis["lines"].toArray();
        // KOLONLAR RAPORLARLA AYNI: ikisi de aynı şeyi listeliyor —
        // bir sevkiyatta hangi kalemden ne kadar geldiğini. İki ekran
        // ayrı kolon kümesi kullanınca kullanıcı her seferinde yeniden
        // okumak zorunda kalıyor.
        auto *t = new QTableWidget(0, 6);
        t->setHorizontalHeaderLabels({
            QString::fromUtf8("Kalem adı"),
            QString::fromUtf8("Stok kodu"),
            QString::fromUtf8("Miktar"),
            QString::fromUtf8("Birim"),
            QString::fromUtf8("Birim fiyat"),
            QString::fromUtf8("Toplam maliyet"),
        });
        t->verticalHeader()->setVisible(false);
        t->setShowGrid(false);
        t->setAlternatingRowColors(true);
        t->setEditTriggers(QAbstractItemView::NoEditTriggers);
        t->horizontalHeader()->setDefaultAlignment(Qt::AlignCenter);
        t->verticalHeader()->setDefaultSectionSize(38);

        for (const auto &v : satirlar) {
            const auto l = v.toObject();
            const int row = t->rowCount();
            t->insertRow(row);
            auto koy = [t, row](int k, const QString &metin,
                                Qt::Alignment hiza) {
                auto *h = new QTableWidgetItem(metin);
                h->setTextAlignment(hiza | Qt::AlignVCenter);
                t->setItem(row, k, h);
            };
            koy(0, l["item_name"].toString(), Qt::AlignLeft);
            koy(1, l["stock_code"].toString(), Qt::AlignCenter);
            koy(2, l["quantity"].toString(), Qt::AlignCenter);
            koy(3, l["unit_name"].toString(), Qt::AlignCenter);
            koy(4, l["unit_price"].toString(), Qt::AlignCenter);
            // Toplam maliyet satırda hesaplanıyor: sunucu göndermiyor
            // ve kullanıcı çarpmak zorunda kalmamalı.
            const double adet = l["quantity"].toString().toDouble();
            const double fiyat = l["unit_price"].toString().toDouble();
            koy(5, qFuzzyIsNull(fiyat)
                       ? QString::fromUtf8("—")
                       : QString::number(adet * fiyat, 'f', 2),
                Qt::AlignCenter);
        }
        t->horizontalHeader()->setSectionResizeMode(
            QHeaderView::ResizeToContents);
        t->horizontalHeader()->setSectionResizeMode(0, QHeaderView::Stretch);
        lay->addWidget(t, 1);

        auto *alt = new QHBoxLayout;
        alt->addStretch();
        auto *kapat = new QPushButton(QString::fromUtf8("Kapat"));
        kapat->setObjectName("birincilBtn");
        kapat->setCursor(Qt::PointingHandCursor);
        QObject::connect(kapat, &QPushButton::clicked,
                         &pencere, &QDialog::accept);
        alt->addWidget(kapat);
        lay->addLayout(alt);

        pencere.exec();
    });
}

// sevkiyatiGeriAl, sevkiyatı ters fişle kapatır. SİLMİYOR.
//
// Kaydedilmiş sevkiyat düzeltilmiyor ve silinmiyor: satırlarını
// değiştirmek geçmiş bir bakiyeyi sessizce değiştirmek olurdu. Geri
// alınca satırlarının tersini taşıyan ikinci bir fiş yazılıyor; iki
// fişin toplamı sıfır çıkıyor ve iki kayıt da defterde duruyor.
void StockDocumentPage::sevkiyatiGeriAl(const QString &fisID)
{
    if (!onayKutusu(this, QString::fromUtf8("Sevkiyatı geri al"),
            QString::fromUtf8("Bu sevkiyat geri alınsın mı?"),
            QString::fromUtf8(
                "Sevkiyat SİLİNMİYOR. Satırlarının tersini taşıyan ikinci "
                "bir fiş yazılıyor ve bakiyeler sevkiyat girilmeden önceki "
                "hâline dönüyor. Eski fiş listede kalmaya devam ediyor."),
            QString::fromUtf8("Geri Al"))) {
        return;
    }

    m_api->reverseCatalogDocument(fisID, m_sellerId,
        [this, kendim = QPointer<StockDocumentPage>(this)]
        (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Sevkiyat"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Sevkiyat geri alınamadı.")
                            : hata);
            return;
        }
        fisleriYukle();
    });
}

// tedarikciSuzgeciniDoldur, sevkiyat listesindeki tedarikçi süzgecini
// elde olan tedarikçilerle doldurur.
//
// Seçili olan korunuyor: liste tazelendiğinde kullanıcının süzgeci
// sıfırlanırsa aradığı kaydı yeniden bulmak zorunda kalır.
void StockDocumentPage::tedarikciSuzgeciniDoldur()
{
    if (!m_fisAraTedarikci) return;

    const QString secili = m_fisAraTedarikci->currentData().toString();
    m_fisAraTedarikci->blockSignals(true);
    m_fisAraTedarikci->clear();
    m_fisAraTedarikci->addItem(QString::fromUtf8("(hepsi)"), QString());
    for (const auto &v : m_tedarikciler) {
        const auto t = v.toObject();
        m_fisAraTedarikci->addItem(t["name"].toString(), t["id"].toString());
    }
    const int i = m_fisAraTedarikci->findData(secili);
    m_fisAraTedarikci->setCurrentIndex(i >= 0 ? i : 0);
    m_fisAraTedarikci->blockSignals(false);
}
