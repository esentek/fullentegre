// ROL:     DRIVING ADAPTER
//          Ana kalem formunun uygulaması.
// KALIP:   -

#include "itemeditform.h"
#include "apiclient.h"
#include "itemcontentbox.h"
#include "itemrowform.h"
#include "theme.h"
#include "dialogs.h"
#include "movementdetaildialog.h"

#include <QCheckBox>
#include <QTabBar>
#include <QTabWidget>
#include <QComboBox>
#include <QListView>
#include <QFormLayout>
#include <QFrame>
#include <QColor>
#include <QPalette>
#include <QHeaderView>
#include <QTableWidget>
#include <QHBoxLayout>
#include <QInputDialog>
#include <QLabel>
#include <QLineEdit>
#include <QMessageBox>
#include <QPushButton>
#include <QRadioButton>
#include <QDialog>
#include <QScrollArea>
#include <QSet>
#include <QDate>
#include <QDateTime>
#include <QCompleter>
#include <QPointer>
#include <QEvent>
#include <QStringListModel>
#include <QTimer>
#include <QVBoxLayout>

namespace {

// kAdOnerisiSiniri, Ana Kalem Adı açılır listesinde ilk anda gösterilen ad
// sayısı. Kutunun altına sığan satır sayısı bu; fazlası listeyi ekranın
// yarısına çıkarıp seçimi kolaylaştırmak yerine zorlaştırıyor.
const int kAdOnerisiSiniri = 10;

// kTumAdSiniri, "Tüm Ana Kalemleri Gör" ile istenen listenin tavanı.
// Sunucudaki tavanla aynı (query.AzamiAdSiniri).
const int kTumAdSiniri = 500;

// sayfaStili, BU SAYFANIN bütün görünüm kuralları. Tek yerde duruyor ve
// sayfaya bir kez veriliyor.
//
// NEDEN TEK YER: Qt'de her setStyleSheet çağrısı o pencerenin ve altındaki
// bütün pencerelerin stilini baştan hesaplatıyor. Kurallar pencere pencere
// dağıtıldığında sayfa açılırken bu hesap onlarca kez yapılıyordu ve ekran
// gözle görülür biçimde geç tepki veriyordu. Burada kural ADLA eşleşiyor;
// pencere yalnız adını söylüyor, kural aramıyor.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #kalemFormu, #sayfaIcerik { background: #FFFFFF; }
        #ustBar { background: #FFFFFF; border: none;
                  border-bottom: 1px solid #EEF1F4; }

        #sayfaBaslik    { color:#0F172A; font-size:22px; font-weight:800; }
        #sayfaAltBaslik { color:#64748B; font-size:12px; }
        #yolEtiket      { color:#64748B; font-size:12px; font-weight:500; }

        #bolumBaslikMavi  { color:#1D4ED8; font-size:15px; font-weight:800;
                            letter-spacing:0.6px; }
        #bolumBaslikYesil { color:#047857; font-size:15px; font-weight:800;
                            letter-spacing:0.6px; }
        #bolumBaslikGri   { color:#475569; font-size:15px; font-weight:800;
                            letter-spacing:0.6px; }
        #bolumCizgi       { background:#E6EAEF; border:none; }

        #bolumKart { background:#FFFFFF; border:1px solid #E6EAEF;
                     border-radius:12px; }
        #bolumDuz  { background:transparent; border:none; }

        #ipucuSimge  { color:#94A3B8; font-size:14px; font-weight:700;
                       padding:0 2px; }
        #turSecim    { font-size:13px; font-weight:700; color:#0F172A; }
        #turAciklama { color:#64748B; font-size:11px; margin-left:22px; }
        #bolumNotu   { color:#64748B; font-size:12px; }

        /* Alan etiketi: kutunun ORTASINA hizalı ve KALIN. Temadaki
           #fieldLabel'dan ayrı bir ad kullanılıyor çünkü bu sayfada
           etiket daha kalın ve daha koyu duruyor. */
        #formEtiket  { color:#334155; font-size:14px; font-weight:800;
                       padding-right:6px; }
        #gecmisBos   { color:#94A3B8; padding:12px; }

        /* ── Hareket defteri ──

           TEMANIN item PADDINGI BURADA EZİLİYOR. Genel kural
           QTableWidget::item için 10px dikey boşluk ayırıyor; o boşluk
           hücre GEREÇLERİNDEN de kesiliyor ve satır düğmeleri yazıları
           görünmeyecek kadar eziliyordu. Burada boşluk küçültülüyor,
           satır yüksekliği ayrıca veriliyor. */
        QTableWidget#gecmisTablo {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; gridline-color:transparent;
            font-size:13px;
            selection-background-color:#F1F6FF;
            selection-color:#1A2332;
        }
        QTableWidget#gecmisTablo::item {
            padding:4px 12px;
            border-bottom:1px solid #EEF2F7;
            color:#1A2332;
        }
        QTableWidget#gecmisTablo::item:selected { color:#1A2332; }

        /* Başlık şeridi: tablodan ayrı dursun diye açık zemin ve kalın,
           harf aralıklı küçük yazı. */
        QTableWidget#gecmisTablo QHeaderView::section {
            background:#F6F8FA; color:#64748B;
            border:none; border-bottom:1px solid #E6EAEF;
            padding:12px 12px;
            font-size:11px; font-weight:800; letter-spacing:0.4px;
        }

        #gecmisSuzgec { color:#475569; font-size:12px; }

        /* ÜST SEKMELER: hap biçimli, yuvarlak köşeli. Alt çizgili düz
           sekme sayfanın geri kalanıyla aynı dilde konuşmuyordu. */
        QTabWidget#kalemSekmeleri::pane {
            border:none; background:#FFFFFF; top:0px; }
        QTabWidget#kalemSekmeleri > QTabBar {
            background:transparent; qproperty-drawBase:0; }
        /* Şerit kenara ve üst çizgiye yapışmıyor: nefes alacak boşluk
           olmadan sekmeler sayfanın parçası değil de kazası gibi
           duruyordu. */
        QTabWidget#kalemSekmeleri::tab-bar { left:24px; }
        QTabWidget#kalemSekmeleri > QTabBar::tab {
            background:#F1F5F9; color:#64748B;
            padding:9px 24px; margin:14px 8px 0 0;
            font-size:13px; font-weight:700;
            border:1px solid #E6EAEF; border-radius:10px;
            min-width:120px; }
        QTabWidget#kalemSekmeleri > QTabBar::tab:selected {
            background:#2F6FED; color:#FFFFFF;
            border:1px solid #2F6FED; }
        QTabWidget#kalemSekmeleri > QTabBar::tab:hover:!selected {
            background:#E2E8F0; color:#1A2332; }

        /* YÖN SEKMELERİ daha küçük ve daha sakin: üst sekmelerle aynı
           ağırlıkta olsalar hangisinin hangisini kapsadığı okunmuyor. */
        QTabBar#gecmisYon { background:transparent; qproperty-drawBase:0; }
        QTabBar#gecmisYon::tab {
            background:#FFFFFF; color:#64748B;
            padding:7px 18px; margin:0 6px 0 0;
            font-size:12px; font-weight:700;
            border:1px solid #E6EAEF; border-radius:8px; }
        QTabBar#gecmisYon::tab:selected {
            background:#EFF5FF; color:#1E40AF;
            border:1px solid #BFD3F5; }
        QTabBar#gecmisYon::tab:hover:!selected { background:#F6F8FA; }

        /* Satır düğmeleri: üçü ayrı renkte çünkü üç ayrı şey yapıyorlar —
           detay bakar, düzelt iki satır yazar, geri al bir satır yazar. */
        QPushButton#satirDetay {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:700;
            min-height:16px;
        }
        QPushButton#satirDetay:hover { background:#E2E8F0; }
        QPushButton#satirDuzelt {
            background:#EFF6FF; color:#1E40AF;
            border:1px solid #BFDBFE; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:700;
            min-height:16px;
        }
        QPushButton#satirDuzelt:hover { background:#DBEAFE; }
        QPushButton#satirGeriAl {
            background:#FFFBEB; color:#92400E;
            border:1px solid #FDE68A; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:700;
            min-height:16px;
        }
        QPushButton#satirGeriAl:hover { background:#FEF3C7; }

        /* Açılış satırının notu: düğme değil, bilgi. Soluk ve küçük —
           satırın işini anlatıyor, dikkat çekmeye çalışmıyor. */
        #satirAcilisNotu { color:#94A3B8; font-size:11px; font-style:italic; }

        #saticiKart   { background:#F8FAFC; border:1px solid #E2E8F0;
                        border-radius:12px; }
        #saticiEtiket { color:#94A3B8; font-size:10px; font-weight:800;
                        letter-spacing:1px; }

        /* Satıcı seçimi SIRADAN bir seçim kutusu: beyaz zemin, ince
           çerçeve, yuvarlak köşe. Çerçevesiz ve saydam denendi; kapalı
           hâlde ekranda kalın siyah bir çizgi çıkıyordu çünkü kutu
           zeminsiz kalınca Qt kendi çizgisini basıyor. */
        QComboBox#saticiSecim { background:#FFFFFF; color:#0F172A;
                                border:1px solid #E2E8F0;
                                border-radius:8px; padding:5px 10px;
                                min-height:20px;
                                font-size:13px; font-weight:700; }
        QComboBox#saticiSecim:hover { border:1px solid #CBD5E1; }
        QComboBox#saticiSecim::drop-down { border:none; width:22px; }

        /* Açılan liste: beyaz kart, satırlar ferah, seçili satır mavi. */
        QComboBox#saticiSecim QAbstractItemView {
            background:#FFFFFF; border:1px solid #E2E8F0;
            padding:4px; outline:none;
            selection-background-color:transparent; }
        QComboBox#saticiSecim QAbstractItemView::item {
            min-height:32px; padding:4px 10px; border:none;
            border-radius:6px;
            color:#0F172A; font-size:13px; font-weight:600; }
        QComboBox#saticiSecim QAbstractItemView::item:hover {
            background:#F1F5F9; }
        QComboBox#saticiSecim QAbstractItemView::item:selected {
            background:#E0F2FE; color:#0369A1; }
        #saticiUyari { color:#92400E; background:#FFFBEB;
                       border:1px solid #FDE68A; border-radius:8px;
                       padding:6px 10px; font-size:12px; font-weight:600; }
        #hataSatiri  { color:#B91C1C; background:#FEF2F2;
                       border:1px solid #FECACA; border-radius:8px;
                       padding:10px 12px; font-size:12px; font-weight:600; }

        QScrollArea { background:transparent; border:none; }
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

// bolum, sayfanın bir alt bölümünü kurar: üstte düz alt başlık, altında
// gövde.
//
// QGroupBox KULLANILMIYOR: GroupBox her bölüme çerçeve ve iç dolgu
// getiriyor, sayfa da kutular yığınına dönüyordu.
//
// govde, alanların konacağı iç pencereyi dışarı verir. Dönen değer
// sayfaya eklenen kaptır.
//
// cizgi, başlığın altına ince bir ayraç koyar. Çerçeveli bölümde gereksiz:
// orada kartın kendi çerçevesi başlığın bittiği yeri zaten gösteriyor.
QWidget *bolum(const QString &baslik, const QString &baslikAdi,
               bool cerceveli, QWidget **govde, bool cizgi = false)
{
    auto *kap = new QWidget;
    auto *lay = new QVBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(10);

    auto *b = new QLabel(baslik);
    b->setObjectName(baslikAdi);
    lay->addWidget(b);

    if (cizgi) {
        auto *ayrac = new QFrame;
        ayrac->setObjectName("bolumCizgi");
        ayrac->setFrameShape(QFrame::NoFrame);
        ayrac->setFixedHeight(1);
        lay->addWidget(ayrac);
    }

    auto *ic = new QWidget;
    ic->setObjectName(cerceveli ? "bolumKart" : "bolumDuz");
    ic->setAttribute(Qt::WA_StyledBackground, true);
    lay->addWidget(ic);

    *govde = ic;
    return kap;
}

} // namespace

// ───────── Kurulum ─────────

ItemEditForm::ItemEditForm(ApiClient *api, const QString &sellerId,
                               const QStringList &yol, QWidget *parent)
    : QWidget(parent), m_api(api), m_sellerId(sellerId), m_yol(yol)
{
    // Satıcı verilmediyse form onu kendisi soruyor — ama ayrı bir açılır
    // pencerede değil, üst şeridinde. Eskiden pencere çıkıyordu ve
    // kullanıcı daha hiçbir şey görmeden cevap vermek zorunda kalıyordu.
    m_saticiSecilebilir = m_sellerId.isEmpty();

    araYuzuKur();

    if (m_saticiSecilebilir) {
        saticilariYukle();
    } else {
        listeleriYukle();
    }
}

ItemEditForm *ItemEditForm::duzelt(ApiClient *api, const QString &sellerId,
                                   const QString &itemId, QWidget *parent)
{
    auto *d = new ItemEditForm(api, sellerId, {}, parent);
    d->m_itemId = itemId;
    // Başlık ve düğme BURADA düzeltiliyor: araYuzuKur kurucu içinde
    // çalıştı ve o an m_itemId henüz boştu, yani ikisi de "ekleme"
    // yazıyordu. Var olan bir kalem açılıyorsa ikisi de GÜNCELLEME der.
    if (d->m_baslik) {
        d->m_baslik->setText(QString::fromUtf8("Kalemi Güncelle"));
    }
    if (d->m_kaydetBtn) {
        d->m_kaydetBtn->setText(QString::fromUtf8("Güncelle"));
    }
    // HAREKET GEÇMİŞİ SEKMESİ BURADA AÇILIYOR. araYuzuKur kurucu içinde
    // çalıştı ve o an m_itemId henüz boştu; sekme "yeni kalem" sanılıp
    // gizli kalıyordu ve var olan kalemde de hiç görünmüyordu.
    if (d->m_sekmeler) {
        d->m_sekmeler->setTabVisible(1, true);
    }
    d->m_icerikKutusu->kalemiAyarla(itemId);
    d->kalemiYukle();
    return d;
}

// ───────── Pencere kabuğu ─────────

namespace {

// pencerede, verilen formu bir pencereye koyup kapanmasını bekler.
//
// Pencere burada kuruluyor, formun içinde değil: form hangi kabukta
// durduğunu bilmiyor ve bilmemesi gerekiyor.
QJsonObject pencerede(ItemEditForm *form, const QString &baslik,
                      QWidget *parent)
{
    QDialog kapak(parent);
    kapak.setWindowTitle(baslik);
    kapak.setMinimumSize(1100, 780);
    kapak.setStyleSheet("QDialog { background:#FFFFFF; }");

    auto *lay = new QVBoxLayout(&kapak);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->addWidget(form);

    QObject::connect(form, &ItemEditForm::kaydedildi,
                     &kapak, [&kapak](const QJsonObject &) { kapak.accept(); });
    QObject::connect(form, &ItemEditForm::vazgecildi,
                     &kapak, &QDialog::reject);

    const int sonuc = kapak.exec();
    return sonuc == QDialog::Accepted ? form->kaydedilenKalem() : QJsonObject{};
}

} // namespace

QJsonObject ItemEditForm::yeniPencerede(ApiClient *api, const QString &sellerId,
                                        const QStringList &yol,
                                        QWidget *parent)
{
    auto *form = new ItemEditForm(api, sellerId, yol, nullptr);
    return pencerede(form, QString::fromUtf8("Yeni Kalem"), parent);
}

QJsonObject ItemEditForm::duzeltPencerede(ApiClient *api,
                                          const QString &sellerId,
                                          const QString &itemId,
                                          QWidget *parent)
{
    auto *form = ItemEditForm::duzelt(api, sellerId, itemId, nullptr);
    return pencerede(form, QString::fromUtf8("Kalemi Düzelt"), parent);
}

void ItemEditForm::araYuzuKur()
{
    // Sayfanın zemini beyaz. İKİ YOLDAN birden kuruluyor çünkü tek başına
    // stil kuralı yetmiyordu: sayfa bir yığının (QStackedWidget) içinde
    // duruyor, yığının zemini gri ve kural tutmadığında o gri sayfanın
    // altından görünüyordu. Palet her hâlükârda boyuyor.
    setObjectName("kalemFormu");
    setAttribute(Qt::WA_StyledBackground, true);
    QPalette zemin = palette();
    zemin.setColor(QPalette::Window, QColor("#FFFFFF"));
    setPalette(zemin);
    setAutoFillBackground(true);

    // Stil TEK sefer veriliyor: ortak tema + bu sayfanın kuralları.
    setStyleSheet(Theme::contentStyle() + sayfaStili());

    // Kök düzenin kenar boşluğu YOK. Boşluk olsaydı kaydırma çubuğu
    // sayfanın 32 piksel içinden başlar ve ekranda "kutu içinde kaydırma"
    // gibi görünürdü. Boşluğu her şerit kendi içinde veriyor; çubuk
    // sayfanın gerçek kenarında duruyor.
    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(0, 0, 0, 0);
    kok->setSpacing(0);

    // ── Üst bar: başlık solda, satıcı sağda ──
    //
    // Satıcı artık ayrı bir kutu değil, şeridin sağ ucunda bir seçim.
    // Şerit kaydırma alanının DIŞINDA: form aşağı kaydırılsa bile hangi
    // satıcıya kalem açıldığı görünmek zorunda.
    m_saticiKap = new QWidget;
    m_saticiKap->setObjectName("ustBar");
    m_saticiKap->setAttribute(Qt::WA_StyledBackground, true);

    auto *barDis = new QVBoxLayout(m_saticiKap);
    barDis->setContentsMargins(32, 20, 32, 12);
    barDis->setSpacing(6);

    auto *bar = new QHBoxLayout;
    bar->setSpacing(16);

    auto *solKap = new QWidget;
    auto *sol = new QVBoxLayout(solKap);
    sol->setContentsMargins(0, 0, 0, 0);
    sol->setSpacing(2);

    if (!m_yol.isEmpty()) {
        auto *yolEtiket = new QLabel(m_yol.join(QString::fromUtf8("  ›  ")));
        yolEtiket->setObjectName("yolEtiket");
        yolEtiket->setWordWrap(true);
        sol->addWidget(yolEtiket);
    }

    m_baslik = new QLabel(m_itemId.isEmpty()
        ? QString::fromUtf8("Yeni Kalem Ekle")
        : QString::fromUtf8("Kalemi Düzelt"));
    m_baslik->setObjectName("sayfaBaslik");
    sol->addWidget(m_baslik);

    auto *altBaslik = new QLabel(QString::fromUtf8(
        "Ana kalem elde tuttuğun şeyin adı. Tedarikçiden gelen asıl "
        "kalemler içerik kutusunda duruyor."));
    altBaslik->setObjectName("sayfaAltBaslik");
    altBaslik->setWordWrap(true);
    sol->addWidget(altBaslik);

    bar->addWidget(solKap, 1);

    if (m_saticiSecilebilir) {
        bar->addWidget(saticiSatiri(), 0, Qt::AlignTop);
    }
    barDis->addLayout(bar);

    m_saticiUyari = new QLabel(QString::fromUtf8(
        "Satıcı seçilene kadar form kapalı: birim ve "
        "arayacağın kalemler satıcıya göre geliyor."));
    m_saticiUyari->setWordWrap(true);
    m_saticiUyari->setObjectName("saticiUyari");
    m_saticiUyari->setVisible(m_saticiSecilebilir);
    barDis->addWidget(m_saticiUyari);

    kok->addWidget(m_saticiKap);

    // İçerik kaydırılabilir: iki bölüm ve geçmiş bir ekrana sığmıyor.
    //
    // GRİ ZEMİN BURADAN GELİYORDU: QScrollArea'nın viewport'u varsayılan
    // olarak kendi zeminini boyuyor ve paletin gri penceresini basıyordu.
    // Hem boyama kapatılıyor hem de içerik penceresi kendi beyazını
    // söylüyor; ikisi birden olmadan gri bir yerden sızıyor.
    auto *scroll = new QScrollArea;
    scroll->setWidgetResizable(true);
    scroll->setFrameShape(QFrame::NoFrame);
    scroll->viewport()->setAutoFillBackground(false);

    auto *icerik = new QWidget;
    icerik->setObjectName("sayfaIcerik");
    icerik->setAttribute(Qt::WA_StyledBackground, true);
    m_icerik = icerik;
    auto *icLay = new QVBoxLayout(icerik);
    icLay->setContentsMargins(32, 22, 32, 28);
    icLay->setSpacing(28);

    // Bölümler DOĞAL yükseklikte duruyor ve sayfa kaydırılıyor. Birine
    // stretch verilseydi o bölüm kendi içinde kaydırma açardı: sayfanın
    // kenarındaki tek kaydırma çubuğu yeterli.
    icLay->addWidget(temelBilgilerKutusu());
    icLay->addWidget(anaKalemIcerigiKutusu());
    icLay->addWidget(asilKalemKutusu());
    icLay->addStretch(1);

    scroll->setWidget(icerik);

    // ── İKİ SEKME ──
    //
    // Hareket geçmişi formun en altında, uzun bir kaydırmanın ucunda
    // duruyordu; defter büyüdükçe erişilmez hâle geliyordu. Kendi
    // sekmesinde sayfanın TAMAMINI kaplıyor.
    //
    // Kaydırma alanı temel bilgiler sekmesinin İÇİNDE kalıyor: geçmiş
    // sekmesi kendi tablosunda kaydırıyor ve iki kaydırma çubuğunun iç
    // içe geçmesi engelleniyor.
    m_sekmeler = new QTabWidget;
    m_sekmeler->setObjectName("kalemSekmeleri");
    m_sekmeler->setDocumentMode(true);
    m_sekmeler->addTab(scroll, QString::fromUtf8("Temel Bilgiler"));

    auto *gecmisSayfa = new QWidget;
    gecmisSayfa->setObjectName("sayfaIcerik");
    gecmisSayfa->setAttribute(Qt::WA_StyledBackground, true);
    auto *gecmisLay = new QVBoxLayout(gecmisSayfa);
    gecmisLay->setContentsMargins(32, 22, 32, 22);
    gecmisLay->setSpacing(0);
    // Kutu SAYFAYI DOLDURUYOR: doğal yüksekliğinde bıraksaydık tablo
    // yine kısa kalır ve sekmenin altı boş dururdu.
    gecmisLay->addWidget(hareketGecmisiKutusu(), 1);
    m_sekmeler->addTab(gecmisSayfa, QString::fromUtf8("Hareket Geçmişi"));

    // YENİ KALEMDE GEÇMİŞ SEKMESİ YOK: henüz hareketi olamaz ve boş bir
    // sekme kullanıcıya bir şey sormuyor.
    m_sekmeler->setTabVisible(1, !m_itemId.isEmpty());

    kok->addWidget(m_sekmeler, 1);

    // Satıcı seçilmeden form kapalı: birim ve içerik aramasının
    // hepsi bir satıcıya ait (ADR-0036). Satıcı belli değilken açık
    // dursalardı boş listeler görünür, kullanıcı sebebini anlamazdı.
    if (m_saticiSecilebilir) {
        m_icerik->setEnabled(false);
    }

    m_hata = new QLabel;
    m_hata->setWordWrap(true);
    m_hata->setObjectName("hataSatiri");
    m_hata->hide();

    // Hata ve düğme şeridi kaydırma alanının DIŞINDA; kenar boşluğunu
    // kendileri veriyor çünkü kök düzende boşluk kalmadı.
    auto *hataSatir = new QHBoxLayout;
    hataSatir->setContentsMargins(32, 0, 32, 0);
    hataSatir->addWidget(m_hata);
    kok->addLayout(hataSatir);

    auto *altSatir = new QHBoxLayout;
    altSatir->setContentsMargins(32, 8, 32, 18);
    altSatir->addStretch();
    auto *iptal = new QPushButton(QString::fromUtf8("İptal"));
    iptal->setObjectName("secondaryBtn");
    connect(iptal, &QPushButton::clicked, this,
            [this] { emit vazgecildi(); });
    altSatir->addWidget(iptal);

    m_kaydetBtn = new QPushButton(QString::fromUtf8("Kaydet"));
    m_kaydetBtn->setObjectName("primaryBtn");
    m_kaydetBtn->setDefault(true);
    connect(m_kaydetBtn, &QPushButton::clicked, this, [this] {
        // İÇERİK FORMU AÇIKSA ÖNCE O KAPANIYOR.
        //
        // Formun kendi İptal/Kaydet şeridi yok: sayfanın şeridiyle üst
        // üste iki kat duruyordu. Tek şerit kaldı ve iki işi de o
        // yapıyor — açık satır formu varsa önce onu yazıyor, yoksa
        // doğrudan kalemi kaydediyor.
        if (m_icerikKutusu && m_icerikKutusu->formAcikMi()) {
            m_icerikKutusu->acikFormuKaydet();
            return;
        }
        // Hangi düğmeye basıldıysa haberi O düğme veriyor.
        m_basariDugmesi = m_kaydetBtn;
        kaydet();
    });
    altSatir->addWidget(m_kaydetBtn);
    kok->addLayout(altSatir);
}

// ───────── Satıcı seçimi ─────────

QWidget *ItemEditForm::saticiSatiri()
{
    // Satıcı seçimi bir KART: yuvarlak baş harf, üstte küçük etiket, altta
    // seçim. Düz bir açılır kutu sayfanın en önemli bağlamını (bu kalem
    // kimin) sıradan bir alan gibi gösteriyordu.
    auto *kart = new QWidget;
    kart->setObjectName("saticiKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);

    auto *lay = new QHBoxLayout(kart);
    lay->setContentsMargins(12, 8, 12, 8);
    lay->setSpacing(10);

    m_saticiRozet = new QLabel("?");
    m_saticiRozet->setFixedSize(34, 34);
    m_saticiRozet->setAlignment(Qt::AlignCenter);
    m_saticiRozet->setStyleSheet(
        "background:#CBD5E1; color:#FFFFFF; border-radius:17px;"
        " font-size:15px; font-weight:800;");
    lay->addWidget(m_saticiRozet);

    auto *metinKap = new QWidget;
    auto *metin = new QVBoxLayout(metinKap);
    metin->setContentsMargins(0, 0, 0, 0);
    metin->setSpacing(1);

    auto *etiket = new QLabel(QString::fromUtf8("SATICI"));
    etiket->setObjectName("saticiEtiket");
    metin->addWidget(etiket);

    m_satici = new QComboBox;
    m_satici->setObjectName("saticiSecim");
    m_satici->setMinimumWidth(210);

    // QListView ZORUNLU: Windows'ta açılır listenin varsayılan görünümü
    // işletim sisteminin kendi çizimi ve stil kurallarını dinlemiyor.
    // Görünüm QListView yapılınca satırların dolgusu, yüksekliği ve
    // seçili rengi bizim kuralımıza geçiyor.
    //
    // Yapıcısına ana pencere VERİLMİYOR: setView zaten görünümü açılır
    // kabın içine taşıyor, önceden kutuya bağlanınca kutunun içinde
    // artık bir şerit kalıyordu.
    m_satici->setView(new QListView);

    m_satici->addItem(QString::fromUtf8("Satıcı seçiniz"), QString());
    metin->addWidget(m_satici);
    lay->addWidget(metinKap);

    lay->addWidget(ipucu(QString::fromUtf8(
        "Kalem bir satıcıya ait. Birim listesi ve içerikte aranabilecek "
        "kalemler seçilen satıcıdan geliyor.\n\n"
        "Satıcı değiştirilirse içerik satırları siliniyor: bir satıcının "
        "kalemi başka satıcının içeriğine giremez.")));

    // currentIndexChanged, listeyi DOLDURURKEN de doğuyor. Doldurma
    // sırasında sinyal blockSignals ile susturuluyor (saticilariYukle),
    // burada yalnız kullanıcının seçimi işleniyor.
    connect(m_satici, QOverload<int>::of(&QComboBox::currentIndexChanged),
            this, [this](int) {
        saticiyiUygula(m_satici->currentData().toString());
    });

    m_saticiKart = kart;
    return kart;
}

// saticiRozetiniTazele, yuvarlak baş harfi ve kartın rengini seçime göre
// günceller.
void ItemEditForm::saticiRozetiniTazele()
{
    if (!m_saticiRozet || !m_saticiKart) return;

    const bool secildi = !m_sellerId.isEmpty();
    const QString ad = secildi ? m_satici->currentText().trimmed() : QString();

    m_saticiRozet->setText(ad.isEmpty()
        ? QString("?") : ad.left(1).toUpper());
    m_saticiRozet->setStyleSheet(QString(
        "background:%1; color:#FFFFFF; border-radius:17px;"
        " font-size:15px; font-weight:800;")
        .arg(secildi ? "#1D4ED8" : "#CBD5E1"));

    // Seçilmemişken kart uyarı rengine dönüyor: kullanıcı formun neden
    // kapalı olduğunu kartın kendisinden görüyor.
    m_saticiKart->setStyleSheet(secildi
        ? "QWidget#saticiKart { background:#F8FAFC;"
          " border:1px solid #E2E8F0; border-radius:12px; }"
        : "QWidget#saticiKart { background:#FFFBEB;"
          " border:1px solid #FDE68A; border-radius:12px; }");
}

void ItemEditForm::saticilariYukle()
{
    m_api->listCatalogSellers([this, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonArray sellers) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(QString::fromUtf8(
                "Satıcı listesi alınamadı. Sunucuya ulaşılamıyor olabilir."));
            m_hata->show();
            return;
        }
        if (sellers.isEmpty()) {
            m_hata->setText(QString::fromUtf8(
                "Kayıtlı satıcı yok. Kalem açmadan önce İş Ortakları "
                "ekranından satıcı eklenmesi gerekiyor."));
            m_hata->show();
            return;
        }

        // Doldururken sinyal susturuluyor: her addItem bir
        // currentIndexChanged doğuruyor ve saticiyiUygula yarım dolu
        // listeyle çalışırdı.
        m_satici->blockSignals(true);
        m_satici->clear();
        if (sellers.size() > 1) {
            m_satici->addItem(QString::fromUtf8("Satıcı seçiniz"), QString());
        }
        for (const auto &v : sellers) {
            const auto o = v.toObject();
            m_satici->addItem(o["name"].toString(), o["id"].toString());
        }
        m_satici->setCurrentIndex(0);
        m_satici->blockSignals(false);

        // Tek satıcı varsa seçim diye bir şey yok: kutu onu gösteriyor ve
        // form açık geliyor.
        if (sellers.size() == 1) {
            saticiyiUygula(m_satici->currentData().toString());
        }
    });
}

void ItemEditForm::saticiyiUygula(const QString &sellerId)
{
    m_sellerId = sellerId;

    const bool secildi = !sellerId.isEmpty();
    if (m_icerik) m_icerik->setEnabled(secildi);
    if (m_saticiUyari) m_saticiUyari->setVisible(!secildi);
    saticiRozetiniTazele();

    // İçerik kutusu yeni satıcıya bağlanıyor; eski satıcının satırları
    // siliniyor (ItemContentBox::saticiyiAyarla).
    if (m_icerikKutusu) m_icerikKutusu->saticiyiAyarla(sellerId);

    // Ad önerileri de eski satıcınındı: başka satıcının kalem adı öneri
    // listesinde kalmıyor (ADR-0036).
    if (m_adAramaGecikme) m_adAramaGecikme->stop();
    if (m_adOnerileri) m_adOnerileri->setStringList({});

    if (!secildi) return;

    m_hata->hide();
    listeleriYukle();
}

// ───────── Kutular ─────────

QWidget *ItemEditForm::temelBilgilerKutusu()
{
    // TEMEL BİLGİLER tek bölüm ince çerçeveli: ana kalemin kimliği bu iki
    // alandan ibaret ve kart onları bir arada tutuyor.
    QWidget *g = nullptr;
    auto *kap = bolum(QString::fromUtf8("TEMEL BİLGİLER"), "bolumBaslikMavi",
                      true, &g);
    auto *form = new QFormLayout(g);
    form->setContentsMargins(22, 20, 22, 20);
    form->setSpacing(10);
    form->setLabelAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    // Etiket kutunun YANINDA kalıyor, üstüne çıkmıyor. Windows'ta
    // QFormLayout dar yerde satırı kendiliğinden sarıyor ve etiketi
    // kutunun üstüne atıyordu.
    form->setRowWrapPolicy(QFormLayout::DontWrapRows);
    form->setFormAlignment(Qt::AlignLeft | Qt::AlignTop);

    m_ad = new QLineEdit;
    m_ad->setObjectName("formInput");
    m_ad->setPlaceholderText(QString::fromUtf8("A4 Kağıt"));
    etiketliSatir(form, QString::fromUtf8("Ana Kalem Adı"), QString::fromUtf8(
        "Elde tuttuğun şeyi dükkanda ne diye anıyorsan onu yaz.\n\n"
        "Tedarikçinin verdiği uzun ad buraya değil, içerik kutusundaki "
        "asıl kalem satırına yazılıyor."), m_ad, true);

    // Eksik alan doldurulunca uyarı KENDİLİĞİNDEN kalkıyor. Uyarının
    // ekranda kalması, kullanıcı alanı doldurduktan sonra hâlâ bir sorun
    // varmış gibi gösteriyordu.
    //
    // m_adHatali olmadan yazılmıştı ve her TUŞ VURUŞUNDA setStyleSheet
    // çağırıyordu. Qt'de o çağrı pencerenin stilini baştan hesaplatıyor;
    // yazarken gözle görülür takılmanın sebeplerinden biri buydu. Artık
    // yalnız gerçekten işaretliyken bir kez temizliyor.
    connect(m_ad, &QLineEdit::textChanged, this, [this](const QString &metin) {
        // Yazmaya başlayınca eşleşen ana kalem adları öneriliyor.
        if (m_adAramaGecikme) m_adAramaGecikme->start();

        if (!m_adHatali || metin.trimmed().isEmpty()) return;
        m_adHatali = false;
        m_ad->setStyleSheet({});
        if (m_hata) m_hata->hide();
    });

    adOnerileriniKur();

    // Tür: DÖRT radyo ve her birinin açıklaması altında. Ayırt edici soru
    // ekranda yazılı olmak zorunda, yoksa kullanıcı tahmin ediyor.
    //
    // SIRA SUNUCUDAN GELEN SIRA: domain.AllItemTypes ile aynı
    // (üretim · al-sat · sarf · işletme). Metinler de sunucudaki
    // ItemTypeText / ItemTypeDescription ile aynı tutuluyor.
    auto *turKap = new QWidget;
    auto *turLay = new QVBoxLayout(turKap);
    turLay->setContentsMargins(0, 0, 0, 0);
    turLay->setSpacing(4);

    auto turSatiri = [&](QRadioButton **hedef, const QString &ad,
                         const QString &aciklama) {
        auto *r = new QRadioButton(ad);
        r->setObjectName("turSecim");
        turLay->addWidget(r);
        auto *a = new QLabel(aciklama);
        a->setWordWrap(true);
        a->setObjectName("turAciklama");
        turLay->addWidget(a);
        *hedef = r;
    };

    turSatiri(&m_turUretim, QString::fromUtf8("Üretim bileşeni"),
        QString::fromUtf8("Ürünün içine giren şey: bobin, kumaş, "
                          "granül, düğme."));
    turSatiri(&m_turAlSat, QString::fromUtf8("Al-sat bileşeni"),
        QString::fromUtf8("Hazır alınıp doğrudan satılan şey: bebek "
                          "bezi, ıslak mendil, sabun."));
    turSatiri(&m_turSarf, QString::fromUtf8("Sarf bileşeni"),
        QString::fromUtf8("Siparişi hazırlarken tükenen ama ürünün "
                          "içinde olmayan şey: kargo kutusu, bant, etiket."));
    turSatiri(&m_turIsletme, QString::fromUtf8("İşletme bileşeni"),
        QString::fromUtf8("Üretimi mümkün kılan ama hiçbir ürünün içine "
                          "girmeyen şey: kesme bıçağı, kalıp, makine yağı, "
                          "ofis gideri."));
    m_turUretim->setChecked(true);

    // Tür içerik kutusuna da geçiyor: asıl kalem açılırken türünü ana
    // kalemden alıyor, satır formu türü sormuyor.
    auto turuAktar = [this] {
        if (!m_icerikKutusu) return;
        QString tur = QStringLiteral("production_component");
        if (m_turAlSat->isChecked())   tur = QStringLiteral("resale_good");
        if (m_turSarf->isChecked())    tur = QStringLiteral("fulfillment_consumable");
        if (m_turIsletme->isChecked()) tur = QStringLiteral("operating_supply");
        m_icerikKutusu->turuAyarla(tur);
    };
    for (QRadioButton *r : {m_turUretim, m_turAlSat, m_turSarf, m_turIsletme}) {
        connect(r, &QRadioButton::toggled, this,
                [turuAktar](bool secili) { if (secili) turuAktar(); });
    }

    auto *turBasligi = new QWidget;
    auto *tbLay = new QHBoxLayout(turBasligi);
    tbLay->setContentsMargins(0, 0, 0, 0);
    auto *tbEtiket = new QLabel(QString::fromUtf8("Tür *"));
    tbEtiket->setObjectName("fieldLabel");
    tbLay->addWidget(tbEtiket);
    tbLay->addWidget(ipucu(QString::fromUtf8(
        "Tür, kalemin NE OLDUĞUNU değil, tüketildiğinde MALİYETİN "
        "NEREYE BİNDİĞİNİ söyler.\n\n"
        "Ayırt edici soru tek: ürünün içine giriyor mu?")));
    tbLay->addStretch();
    form->addRow(turBasligi, turKap);

    // Stok kodu ve barkod BU BÖLÜMDE YOK. İkisi de tedarikçiden gelen asıl
    // kalemin bilgisi ve içerik satırında duruyor; ana kalemin iç kodunu
    // sunucu üretiyor. Bunu anlatan açıklama kutusu ekrandan KALDIRILDI:
    // sayfanın en görünür yerinde durup yer kaplıyordu ve orada
    // olmayan bir alanı anlatıyordu. Bilgi, aşağıdaki içerik bölümünün
    // kendi açıklamasında zaten var.

    return kap;
}

void ItemEditForm::adOnerileriniKur()
{
    // Gecikme: her harfte sunucuya istek atılmıyor, yazma durduktan
    // 300 ms sonra tek istek gidiyor.
    m_adAramaGecikme = new QTimer(this);
    m_adAramaGecikme->setSingleShot(true);
    m_adAramaGecikme->setInterval(300);
    connect(m_adAramaGecikme, &QTimer::timeout,
            this, &ItemEditForm::adOnerileriniAra);

    m_adOnerileri = new QStringListModel(this);

    m_adTamamlayici = new QCompleter(m_adOnerileri, this);
    // SÜZGEÇSİZ: süzmeyi sunucu yaptı. Qt'nin kendi ön ek süzgeci açık
    // kalsaydı, sunucunun "içinde geçiyor" diye bulduğu sonuçları
    // (örneğin "Fotokopi A4" ararken "A4") listeden tekrar atardı.
    m_adTamamlayici->setCompletionMode(QCompleter::UnfilteredPopupCompletion);
    m_adTamamlayici->setCaseSensitivity(Qt::CaseInsensitive);
    // On ad + "Tüm Ana Kalemleri Gör" satırı: on bir satır kaydırmasız
    // görünüyor.
    m_adTamamlayici->setMaxVisibleItems(kAdOnerisiSiniri + 1);
    m_ad->setCompleter(m_adTamamlayici);

    // Açılır liste ÜST PENCERE: sayfanın stil tablosu ona ulaşmıyor, bu
    // yüzden stili doğrudan veriliyor. Tek çağrı, kurulumda.
    if (auto *liste = m_adTamamlayici->popup()) {
        liste->setStyleSheet(QStringLiteral(R"(
            QAbstractItemView {
                background:#FFFFFF; border:1px solid #E2E8F0;
                border-radius:8px; padding:4px; outline:none;
                selection-background-color:transparent; }
            QAbstractItemView::item {
                min-height:30px; padding:4px 10px; border:none;
                border-radius:6px;
                color:#0F172A; font-size:13px; font-weight:600; }
            QAbstractItemView::item:hover    { background:#F1F5F9; }
            QAbstractItemView::item:selected { background:#E0F2FE;
                                               color:#0369A1; }
        )"));
    }

    // Kutuya odaklanınca liste YAZILMADAN açılıyor: kullanıcı önce neler
    // olduğunu görüyor, sonra yazarak daraltıyor.
    m_ad->installEventFilter(this);

    connect(m_adTamamlayici, QOverload<const QString &>::of(&QCompleter::activated),
            this, [this](const QString &secilen) {
        // "Tüm Ana Kalemleri Gör" bir ad DEĞİL, düğme. QCompleter onu
        // seçince kutuya yazdı; geri alınıyor ve tam liste isteniyor.
        if (!m_adTumunuGorSatiri.isEmpty() && secilen == m_adTumunuGorSatiri) {
            m_ad->setText(m_adAramaMetni);
            m_adSecimYapildi = true;
            m_adAramaGecikme->stop();
            if (auto *liste = m_adTamamlayici->popup()) liste->hide();
            tumAnaKalemleriGoster();
            return;
        }

        // Gerçek bir ad seçildi: liste KAPANIYOR ve kapalı kalıyor.
        //
        // İki şey birden iptal ediliyor: bekleyen arama (yoksa 300 ms
        // sonra aynı ad için yeni bir arama dönüp listeyi tekrar açardı)
        // ve seçimden sonraki odak dönüşünün liste açması.
        m_adTumunuGoster = false;
        m_adSecimYapildi = true;
        m_adAramaGecikme->stop();
        m_adOnerileri->setStringList({});
        if (auto *liste = m_adTamamlayici->popup()) liste->hide();
    });
}

bool ItemEditForm::eventFilter(QObject *nesne, QEvent *olay)
{
    if (nesne == m_ad && olay->type() == QEvent::FocusIn) {
        // Seçimden hemen sonraki odak DÖNÜŞÜ liste açmıyor: liste kapandı,
        // odak kutuya geri geldi ve burası onu yeniden açıyordu.
        if (m_adSecimYapildi) {
            m_adSecimYapildi = false;
            return QWidget::eventFilter(nesne, olay);
        }
        // Odakta liste SIFIRDAN açılıyor: önceki "tümünü göster" durumu
        // taşınmıyor, kullanıcı yeniden ilk on adı görüyor.
        m_adTumunuGoster = false;
        m_adAramaGecikme->stop();
        adOnerileriniAra();
    }
    return QWidget::eventFilter(nesne, olay);
}

// adOnerileriniAra, kutuya yazılan metinle eşleşen kalem adlarını getirir.
//
// Seçmek var olan kalemi AÇMIYOR, yalnız adı kutuya yazıyor. Kullanıcının
// kararı: aynı A4 topunun her markası ayrı satır olduğu için "ada tıklayınca
// hangisi gelecek" sorusunun tek cevabı yok; kutu serbest metin kalıyor.
void ItemEditForm::adOnerileriniAra()
{
    if (m_sellerId.isEmpty()) {
        m_adOnerileri->setStringList({});
        return;
    }

    const QString metin = m_ad->text().trimmed();
    m_adAramaMetni = metin;

    // Metin BOŞ olabilir ve bu normal: kutuya odaklanıldığında henüz
    // hiçbir şey yazılmamış oluyor ve liste bütün ana kalemleri gösteriyor.
    const bool tumu  = m_adTumunuGoster;
    const int  sinir = tumu ? kTumAdSiniri : kAdOnerisiSiniri;

    m_api->listCatalogRootNames(m_sellerId, metin, sinir,
                                [this, metin, tumu,
                                 kendim = QPointer<ItemEditForm>(this)]
                                (bool ok, QStringList adlar, int toplam) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;
        // Kullanıcı istek dönene kadar yazmaya devam ettiyse bu sonuç
        // eskimiş demek; listeyi onunla doldurmak yanlış öneri gösterir.
        if (m_ad->text().trimmed() != metin) return;

        // Listenin sonuna "Tüm Ana Kalemleri Gör" YALNIZ gösterilmeyen ad
        // kaldıysa konuyor. Hepsi zaten ekrandaysa o satır yalan söylerdi.
        m_adTumunuGorSatiri.clear();
        if (!tumu && toplam > adlar.size()) {
            m_adTumunuGorSatiri =
                QString::fromUtf8("Tüm Ana Kalemleri Gör (%1)").arg(toplam);
            adlar.append(m_adTumunuGorSatiri);
        }
        m_adOnerileri->setStringList(adlar);

        // Kutu hâlâ kullanıcının elindeyse liste açılıyor. Odak başka
        // yere geçtiyse açılmıyor: ekranın ortasına kendiliğinden liste
        // düşmesin.
        if (!adlar.isEmpty() && m_ad->hasFocus()) {
            m_adTamamlayici->complete();
        }
    });
}

QWidget *ItemEditForm::anaKalemIcerigiKutusu()
{
    // Bu bölüm ÇERÇEVESİZ: içindeki tablo zaten kendi çerçevesini
    // taşıyor, bir de dış çerçeve çizmek kutu içinde kutu demek.
    QWidget *g = nullptr;
    auto *kap = bolum(QString::fromUtf8("ANA KALEM İÇERİĞİ"),
                      "bolumBaslikYesil", false, &g, true);
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);

    auto *bilgi = new QWidget;
    auto *bLay = new QHBoxLayout(bilgi);
    bLay->setContentsMargins(0, 0, 0, 0);
    auto *bEtiket = new QLabel(QString::fromUtf8(
        "Tedarikçiden gelen asıl kalemler. Her satır kendi stok kodunu, "
        "barkodunu, tedarikçisini ve fiyatını taşıyor."));
    bEtiket->setObjectName("bolumNotu");
    bEtiket->setWordWrap(true);
    bLay->addWidget(bEtiket, 1);
    bLay->addWidget(ipucu(QString::fromUtf8(
        "Aynı ana kalemin altında birden çok asıl kalem olabiliyor: aynı "
        "A4 kağıdı üç ayrı markadan, üç ayrı stok koduyla, üç ayrı "
        "fiyatla.\n\n"
        "\"+ Yeni Kalem\" bu kutunun içinde bir form açıyor; sayfa "
        "değişmiyor ve yukarıda girdiklerin ekranda kalıyor.")));
    lay->addWidget(bilgi);

    m_icerikKutusu = new ItemContentBox(m_api, m_sellerId);
    lay->addWidget(m_icerikKutusu);
    // Satır eklenince / değişince arkadaki listeler tazelensin: sayfadan
    // çıkılmadığı için kendiliğinden tazelenmiyorlar.
    // DÜĞME YAZISI DURUMA GÖRE: satır formu açıkken yapılacak iş kalemi
    // kaydetmek değil, satırı eklemek. Yazı bunu söylemek zorunda.
    connect(m_icerikKutusu, &ItemContentBox::formDurumu, this,
            [this](bool acik) {
        if (!m_kaydetBtn) return;
        if (acik) {
            if (m_kaydetYazisi.isEmpty()) m_kaydetYazisi = m_kaydetBtn->text();
            m_kaydetBtn->setText(QString::fromUtf8("Kalemi Ekle"));
        } else if (!m_kaydetYazisi.isEmpty()) {
            m_kaydetBtn->setText(m_kaydetYazisi);
            m_kaydetYazisi.clear();
        }
    });

    connect(m_icerikKutusu, &ItemContentBox::degisti, this,
            [this] { emit icerikDegisti(); });
    // Kutunun başlığı da onunla birlikte görünüp kayboluyor: kutu
    // gizlenince başlık tek başına ortada kalırdı.
    m_icerikBilgi = bilgi;

    // ANA KALEM ARTIK BİR KALEM DEĞİL, KATEGORİ.
    //
    // Önceden burada bir kalem açılıyordu ve Kalemler listesinde asıl
    // kalemin yanında ikinci satır olarak çıkıyordu. Oysa "A4 Kağıdı"
    // sayılabilen bir şey değil: stok kodu, bakiyesi, hareketi yok.
    // Artık yalnız bir AD ve asıl kalemle birlikte sunucuya gidiyor.
    m_icerikKutusu->anaKalemAdiSaglayiciAyarla([this] {
        return m_ad->text().trimmed();
    });

    // Ana kalemin adı satır formunun üst şeridinde yazıyor: kullanıcı
    // neyin içine kalem eklediğini formun kendisinde görmek zorunda.
    connect(m_ad, &QLineEdit::textChanged, this, [this](const QString &ad) {
        m_icerikKutusu->anaKalemiAyarla(ad.trimmed(),
                                        m_yuklenen["unit_name"].toString());
    });

    // Alt seviye satırın geçiş düğmesi: o kalemin KENDİ ekranı açılıyor.
    connect(m_icerikKutusu, &ItemContentBox::kalemEkraniIstendi, this,
            [this](const QString &itemId) {
        ItemEditForm::duzeltPencerede(m_api, m_sellerId, itemId, this);
    });

    return kap;
}

// ───────── Yardımcılar ─────────

QWidget *ItemEditForm::ipucu(const QString &metin)
{
    auto *l = new QLabel(QString::fromUtf8("ⓘ"));
    l->setToolTip(metin);
    l->setCursor(Qt::WhatsThisCursor);
    l->setObjectName("ipucuSimge");
    l->setFixedWidth(20);
    l->setAlignment(Qt::AlignCenter);
    return l;
}

void ItemEditForm::etiketliSatir(QFormLayout *form, const QString &etiket,
                                   const QString &aciklama, QWidget *alan,
                                   bool zorunlu)
{
    auto *kap = new QWidget;
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);
    lay->addWidget(alan, 1);
    lay->addWidget(ipucu(aciklama));

    // Etiket ELLE kuruluyor, addRow'un metin aşırı yüklemesiyle değil.
    //
    // İki sebep: QFormLayout'un kendi ürettiği etiket objectName taşımıyor
    // ve stil tablosundaki #formEtiket kuralına girmiyordu; ayrıca dikey
    // hizası yerleşimin genel ayarına kalıyor ve kutunun üstünde duruyordu.
    // Burada kurulunca etiket kutunun ORTASINA hizalanıyor.
    auto *etiketAlani = new QLabel(zorunlu ? etiket + " *" : etiket);
    etiketAlani->setObjectName("formEtiket");
    etiketAlani->setAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    etiketAlani->setMinimumHeight(alan->sizeHint().height());

    form->addRow(etiketAlani, kap);
}

// tumAnaKalemleriGoster, butun ana kalemleri kendi penceresinde acar.
//
// Acilir liste en cok on ad gosteriyor; tamami burada. Pencere kendi arama
// kutusunu tasiyor: yuz adlik listede kaydirmak yerine yazarak daraliyor.
void ItemEditForm::tumAnaKalemleriGoster()
{
    if (m_sellerId.isEmpty()) return;

    m_api->listCatalogRootNames(m_sellerId, QString(), kTumAdSiniri,
        [this, kendim = QPointer<ItemEditForm>(this)]
        (bool ok, QStringList adlar, int) {
        if (!kendim) return;
        if (!ok || adlar.isEmpty()) return;

        const QString secilen = listeSecimKutusu(
            this, QString::fromUtf8("Ana Kalemler"), adlar);
        if (secilen.isEmpty()) return;

        // Secim kutuya yaziliyor ve bekleyen arama iptal ediliyor: yoksa
        // metin degisikligi yeni bir arama dogurup listeyi acardi.
        m_adSecimYapildi = true;
        m_ad->setText(secilen);
        m_adAramaGecikme->stop();
        m_adOnerileri->setStringList({});
    });
}

QString ItemEditForm::secilenTur() const

{
    if (m_turAlSat && m_turAlSat->isChecked())
        return QStringLiteral("resale_good");
    if (m_turSarf && m_turSarf->isChecked())
        return QStringLiteral("fulfillment_consumable");
    if (m_turIsletme && m_turIsletme->isChecked())
        return QStringLiteral("operating_supply");
    return QStringLiteral("production_component");
}

QWidget *ItemEditForm::asilKalemKutusu()
{
    QWidget *g = nullptr;
    m_asilKap = bolum(QString::fromUtf8("ASIL KALEM BİLGİLERİ"),
                      "bolumBaslikGri", true, &g, true);
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(0);

    // İçerik kutusundaki formun AYNISI ve kendi "Kalemi Güncelle" / "İptal"
    // düğmeleri var.
    //
    // O DÜĞMELER BAĞLANMAK ZORUNDA. Bağlanmadıkları sürece form ekranda
    // duruyor, kullanıcı "Kalemi Güncelle"ye basıyor ve HİÇBİR ŞEY
    // olmuyordu: sayfanın kendi Kaydet düğmesi ayrı bir yerdeydi ve
    // kullanıcının onu bulması gerekiyordu. Ekranda duran bir düğmenin
    // çalışmaması, olmayan düğmeden kötü.
    //
    // İkisi de sayfanın kendi işine bağlanıyor: aynı ekranda iki ayrı
    // kaydetme yolu olmuyor, bir işin iki kapısı oluyor.
    m_asilForm = new ItemRowForm(m_api, m_sellerId, QString());
    // KENDİ DÜĞMELERİ KALKIYOR: sayfanın en altındaki İptal/Güncelle
    // bu formdaki her şeyi de kaydediyor. İki şerit aynı ekranda
    // durunca kullanıcı hangisinin neyi kaydettiğini bilemiyordu.
    m_asilForm->kendiDugmeleriniGizle();
    connect(m_asilForm, &ItemRowForm::kaydedildi, this,
            [this](const QJsonObject &) {
        // Hangi düğmeye basıldıysa haberi O düğme veriyor.
        m_basariDugmesi = nullptr;
        kaydet();
    });
    connect(m_asilForm, &ItemRowForm::vazgecildi, this,
            [this] { emit vazgecildi(); });
    lay->addWidget(m_asilForm);

    // Yeni kalemde gösterilecek asıl kalem yok; kalem yüklenince açılıyor.
    m_asilKap->setVisible(false);
    return m_asilKap;
}

namespace {

// kSatirYuksekligi, hareket defterinin satır yüksekliği.
const int kSatirYuksekligi = 46;


// Hareket defteri kolonları. Numara yerine AD kullanılıyor: on bir sayıyı
// elle yazarken biri kayınca hepsi kayıyor ve hata ancak ekranda görülüyor.
enum GecmisKolon {
    KolonIslem        = 0,
    KolonKalemAdi     = 1,
    KolonStokKodu     = 2,
    KolonBarkod       = 3,
    KolonBirim        = 4,
    KolonMiktar       = 5,
    KolonMarka        = 6,
    KolonKDV          = 7,
    KolonTarih        = 8,
    KolonDetay        = 9,
    KolonSatirIslem   = 10,
    KolonSayisi       = 11,
};

} // namespace

QWidget *ItemEditForm::hareketGecmisiKutusu()
{
    // BAŞLIK YOK: sekmenin kendi adı zaten "Hareket Geçmişi". Kutu
    // sarmalayıcısı da kullanılmıyor — sarmalayıcı içeriğine esneklik
    // vermiyor ve tablo sayfanın ortasında asılı kalıyordu.
    m_gecmisKap = new QWidget;
    QWidget *g = m_gecmisKap;
    auto *lay = new QVBoxLayout(g);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(10);

    // AÇIKLAMA PARAGRAFI KALDIRILDI: başlık ne olduğunu söylüyor ve
    // kolonlar gerisini anlatıyor.

    // Kapanmış hareketler VARSAYILAN OLARAK GİZLİ.
    //
    // Bir düzeltme üç satır ediyor: asıl hareket, onu kapatan ters kayıt
    // ve yeni doğrusu. Günlük işte kullanıcı yalnız sonucu görmek istiyor.
    // Satırlar silinmiyor, yalnız gizleniyor.
    {
        auto *ust = new QHBoxLayout;
        ust->setContentsMargins(0, 0, 0, 0);
        ust->setSpacing(12);
        m_ustSatir = ust;
        m_kapanmislariGoster = new QCheckBox(QString::fromUtf8(
            "Kapanmış hareketleri göster"));
        m_kapanmislariGoster->setObjectName("gecmisSuzgec");
        m_kapanmislariGoster->setCursor(Qt::PointingHandCursor);
        m_kapanmislariGoster->setToolTip(QString::fromUtf8(
            "Ters kayıtla kapatılmış hareketler ve onların ters kayıtları.\n\n"
            "Gizliyken de bakiye değişmiyor: kapanmış hareket ve tersi\n"
            "birbirini sıfırlıyor."));
        connect(m_kapanmislariGoster, &QCheckBox::toggled,
                this, [this](bool) { gecmisiYukle(); });
        ust->addStretch();
        ust->addWidget(m_kapanmislariGoster);
        lay->addLayout(ust);
    }

    // YÖN SEKMELERİ: girişler ve çıkışlar ayrı listelerde.
    //
    // Tek listede art arda dizildiklerinde "bu kalemden ne çıkmış"
    // sorusu göz taramasıyla cevaplanamıyor; defter büyüdükçe daha da
    // zorlaşıyor. Süzgeç ÇİZİMDE, istekte değil: liste zaten elde ve
    // sekme değiştirmek yeni istek atmıyor.
    m_yonSekmeleri = new QTabBar;
    m_yonSekmeleri->setObjectName("gecmisYon");
    m_yonSekmeleri->addTab(QString::fromUtf8("Açılış ve Giriş"));
    m_yonSekmeleri->addTab(QString::fromUtf8("Çıkış"));
    m_yonSekmeleri->setExpanding(false);
    m_yonSekmeleri->setDrawBase(true);
    m_yonSekmeleri->setCursor(Qt::PointingHandCursor);
    connect(m_yonSekmeleri, &QTabBar::currentChanged, this, [this](int) {
        gecmisiCiz(m_gecmisHam);
    });
    // Sekmeler SOLDA, kapanmış kutusu sağda — aynı satırda.
    if (m_ustSatir) m_ustSatir->insertWidget(0, m_yonSekmeleri);

    // KOLON SIRASI: İşlem başta, tarih SON veri kolonu.
    //
    // Kullanıcı önce "ne oldu" sorusunu okuyor, "ne zaman oldu" sorusunu
    // sonra. Tarih başta dururken göz her satırda önce tarihi görüyordu ve
    // hareketin kendisi ikinci sıraya düşüyordu.
    m_gecmis = new QTableWidget(0, KolonSayisi);
    m_gecmis->setHorizontalHeaderLabels({
        QString::fromUtf8("İşlem"),
        QString::fromUtf8("Kalem adı"),
        QString::fromUtf8("Stok kodu"),
        QString::fromUtf8("Barkod"),
        QString::fromUtf8("Birim"),
        QString::fromUtf8("Miktar"),
        QString::fromUtf8("Tedarikçi markası"),
        QString::fromUtf8("KDV oranı"),
        QString::fromUtf8("Tarih"),
        QString::fromUtf8("Detay"),
        QString::fromUtf8("İşlemler"),
    });
    m_gecmis->setObjectName("gecmisTablo");
    m_gecmis->horizontalHeader()->setStretchLastSection(false);
    m_gecmis->horizontalHeader()->setSectionResizeMode(
        KolonKalemAdi, QHeaderView::Stretch);
    m_gecmis->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_gecmis->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_gecmis->verticalHeader()->setVisible(false);
    m_gecmis->setShowGrid(false);

    // ALTERNATİF SATIR RENGİ YOK, satır ÇİZGİSİ var.
    //
    // İki satırın zemini farklı olunca tablo çizgili kâğıda benziyor ve
    // satır sonundaki renkli düğmeler zeminle kavga ediyordu. Tek zemin ve
    // ince ayırıcı çizgi hem sakin duruyor hem satırları ayırıyor.
    m_gecmis->setAlternatingRowColors(false);

    // Satır yüksekliği: düğmeler ve iki satırlık içerik rahat sığsın.
    m_gecmis->verticalHeader()->setDefaultSectionSize(kSatirYuksekligi);
    m_gecmis->setVerticalScrollBarPolicy(Qt::ScrollBarAsNeeded);
    m_gecmis->setHorizontalScrollBarPolicy(Qt::ScrollBarAsNeeded);
    lay->addWidget(m_gecmis, 1);

    // BOŞ YAZISI TABLONUN YERİNİ ALIYOR ve esnekliğini devralıyor.
    // Esnekliği olmazsa tablo gizlendiğinde boşluğu kimse doldurmuyor
    // ve yazı sayfanın ortasında asılı kalıyor.
    m_gecmisBos = new QLabel(QString::fromUtf8("Bu kalemin hareketi yok."));
    m_gecmisBos->setAlignment(Qt::AlignCenter);
    m_gecmisBos->setObjectName("gecmisBos");
    m_gecmisBos->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Expanding);
    m_gecmisBos->hide();
    lay->addWidget(m_gecmisBos, 1);

    // KUTU GİZLENMİYOR. Yeni kalemde zaten SEKMENİN KENDİSİ gizli;
    // bir de kutuyu gizlemek, düzenin kutuya yer ayırmaması demek
    // oluyordu ve sekme açıldığında tablo doğal boyunda (bir avuç
    // piksel) kalıp sayfanın ortasında asılı duruyordu.
    return m_gecmisKap;
}

void ItemEditForm::gecmisiYukle()
{
    if (m_itemId.isEmpty()) return;

    const bool kapanmislar = m_kapanmislariGoster &&
                             m_kapanmislariGoster->isChecked();

    // Son 50 hareket: geçmiş kutusu özet, defterin tamamı değil.
    m_api->listCatalogItemMovements(m_itemId, m_sellerId, kapanmislar, 50, 0,
        [this, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonObject data) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        // Kutu HER DURUMDA görünüyor. Önceden yalnız başarıda
        // gösteriliyordu ve istek düşünce bölüm hiç yokmuş gibi
        // kayboluyordu: kullanıcı geçmişin olmadığını sanıyordu.
        m_gecmisKap->setVisible(true);
        if (!ok) {
            m_gecmis->hide();
            m_gecmisBos->setText(QString::fromUtf8(
                "Hareket geçmişi okunamadı."));
            m_gecmisBos->show();
            return;
        }
        m_gecmisBos->setText(QString::fromUtf8("Bu kalemin hareketi yok."));

        gecmisiCiz(data["movements"].toArray());
    });
}

// gecmisiCiz, hareket listesini tabloya çizer.
//
// İsteğin geri çağrımından AYRILDI: ekranın bu kısmı ağ olmadan
// sınanabilsin diye. Testte canlı bir yanıt yerine elde yazılmış JSON
// veriliyor ve çizilen tabloya bakılıyor.
void ItemEditForm::gecmisiCiz(const QJsonArray &ham)
{
    // HAM LİSTE SAKLANIYOR: sekme değişince yeniden çizilecek ve
    // sunucuya ikinci kez gidilmeyecek.
    m_gecmisHam = ham;

    const bool cikisSekmesi = m_yonSekmeleri &&
                              m_yonSekmeleri->currentIndex() == 1;
    QJsonArray hareketler;
    for (const auto &v : ham) {
        if (v.toObject()["inbound"].toBool() == cikisSekmesi) continue;
        hareketler.append(v);
    }

    m_gecmis->setRowCount(0);
    if (hareketler.isEmpty()) {
        m_gecmis->hide();
        m_gecmisBos->show();
        return;
    }
    m_gecmisBos->hide();
    m_gecmis->show();

    for (const auto &v : hareketler) {
        const auto h = v.toObject();
        const int row = m_gecmis->rowCount();
        m_gecmis->insertRow(row);

        const bool kapanmis = h["reversed"].toBool();
        const bool tersKayit =
            !h["reverses_movement_id"].toString().isEmpty();
        const bool duzeltme =
            !h["corrects_movement_id"].toString().isEmpty();

        // İŞLEM adı baş harfleri büyük geliyor (sunucu böyle
        // gönderiyor): "Açılış", "Mal Girişi".
        QString islem = h["kind_text"].toString();
        if (duzeltme)  islem += QString::fromUtf8("  (düzeltme)");
        if (tersKayit) islem += QString::fromUtf8("  (geri alma)");
        if (kapanmis)  islem += QString::fromUtf8("  (kapatıldı)");
        auto *islemHucre = new QTableWidgetItem(islem);
        if (kapanmis || tersKayit) {
            islemHucre->setForeground(QColor("#94A3B8"));
        }
        m_gecmis->setItem(row, KolonIslem, islemHucre);

        m_gecmis->setItem(row, KolonKalemAdi,
            new QTableWidgetItem(h["item_name"].toString()));
        m_gecmis->setItem(row, KolonStokKodu,
            new QTableWidgetItem(h["stock_code"].toString()));
        m_gecmis->setItem(row, KolonBarkod,
            new QTableWidgetItem(h["barcode"].toString()));
        m_gecmis->setItem(row, KolonBirim,
            new QTableWidgetItem(h["unit_name"].toString()));

        // Miktar MUTLAK değer, yön işaretle gösteriliyor: kullanıcı
        // defterdeki eksi sayıyı okumak zorunda kalmıyor.
        const bool giris = h["inbound"].toBool();
        auto *miktar = new QTableWidgetItem(
            (giris ? QString::fromUtf8("+ ") : QString::fromUtf8("− "))
            + h["quantity"].toString());
        miktar->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);
        miktar->setForeground(QColor(kapanmis || tersKayit ? "#94A3B8"
                                    : (giris ? "#15803D" : "#B42318")));
        // ÜRETİM TÜKETİMİ TEMSİLİ: bu satır deftere yazılıyor ama kalemin
        // eldeki miktarını düşürmüyor. Kullanıcı eksi işaretli sayıyı
        // görünce "stoğum düştü" sanıyor; uyarı sayının KENDİ hücresinde
        // duruyor, çünkü bakılan yer orası.
        if (h["kind"].toString() == "production_consumption") {
            miktar->setText(miktar->text() + QString::fromUtf8("  (temsilî)"));
            miktar->setToolTip(QString::fromUtf8(
                "TEMSİLÎ TÜKETİM — eldeki miktar bu satırdan DÜŞMEZ.\n\n"
                "Bu sayı, o üretim için bu bileşenden ne kadar gittiğini "
                "gösteriyor. Kalemin gerçek stoğu yalnız stok girişi, stok "
                "çıkışı ve sipariş geldikçe değişiyor."));
        }
        m_gecmis->setItem(row, KolonMiktar, miktar);

        // Dondurulmuş marka: o günkü hâli. Boşsa göç öncesi yazılmış
        // hareket; kalemin bugünkü markası buraya KOPYALANMIYOR.
        m_gecmis->setItem(row, KolonMarka,
            new QTableWidgetItem(h["supplier_brand"].toString()));

        const QString kdv = h["vat_rate"].toString();
        auto *kdvHucre = new QTableWidgetItem(
            kdv.isEmpty() ? QString() : kdv + " %");
        kdvHucre->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);
        m_gecmis->setItem(row, KolonKDV, kdvHucre);

        // ── Tarih hücresi: İKİ AYRI ZAMAN ──
        //
        // Üstte SEVKİYAT TARİHİ: malın fiziken hareket ettiği gün.
        // Saati yok ve bilerek yok — fişin günü var, saati değil.
        //
        // Altta KAYIT ANI: bu satırın deftere ne zaman yazıldığı,
        // saatiyle. İkisi aynı gün olmak zorunda değil: mal 6 Aralık
        // gelmiş, kayıt 10 Aralık 17:45'te girilmiş olabilir.
        //
        // Sunucu kayıt anını saat dilimiyle (UTC) gönderiyor; çeviri
        // burada yapılıyor, yoksa konteynerin saati görünürdü.
        {
            const QDate sevkiyat =
                QDate::fromString(h["date"].toString(), Qt::ISODate);
            const QDateTime kayit =
                QDateTime::fromString(h["created_at"].toString(),
                                      Qt::ISODate).toLocalTime();

            QString metin = sevkiyat.isValid()
                ? sevkiyat.toString("dd.MM.yyyy")
                : h["date"].toString();
            QString ipucu = QString::fromUtf8("Sevkiyat tarihi: %1")
                .arg(metin);

            if (kayit.isValid()) {
                // Aynı günse yalnız saat; başka günse gün de yazılıyor,
                // yoksa saat yanlış güne aitmiş gibi okunuyor.
                metin += "\n" + (kayit.date() == sevkiyat
                    ? kayit.toString("HH:mm")
                    : kayit.toString("dd.MM HH:mm"));
                ipucu += QString::fromUtf8("\nDeftere yazıldığı an: %1")
                    .arg(kayit.toString("dd.MM.yyyy HH:mm"));
            }

            auto *tarihHucre = new QTableWidgetItem(metin);
            tarihHucre->setToolTip(ipucu);
            m_gecmis->setItem(row, KolonTarih, tarihHucre);
        }

        // ── Detay ──
        const QString hareketId = h["id"].toString();
        {
            auto *btn = new QPushButton(QString::fromUtf8("Detayı Gör"));
            btn->setObjectName("satirDetay");
            btn->setCursor(Qt::PointingHandCursor);
            connect(btn, &QPushButton::clicked, this, [this, hareketId] {
                hareketDetayi(hareketId);
            });
            m_gecmis->setCellWidget(row, KolonDetay, btn);
        }

        // ── Düzelt / Geri Al ──
        //
        // İkisi de YENİ satır yazıyor; hiçbir şey silinmiyor. Fark
        // şu: Düzelt tersi YANINDA doğrusunu da yazıyor, Geri Al
        // yalnız tersini.
        //
        // Kapanmış satırda ve ters kayıtta düğme YOK: kapanmış
        // hareket ikinci kez kapatılamıyor.
        {
            auto *kap = new QWidget;
            auto *kapLay = new QHBoxLayout(kap);
            kapLay->setContentsMargins(4, 0, 4, 0);
            kapLay->setSpacing(4);

            // AÇILIŞ SATIRINDA DÜĞME YOK.
            //
            // Açılış defterin BAŞLANGIÇ NOKTASI: geri alınırsa kalemin
            // nereden başladığı kayboluyor. Yerine ne yapılacağını
            // söyleyen bir not duruyor — boş hücre bırakmak kullanıcıyı
            // "neden burada düğme yok" diye bırakıyordu.
            const bool acilis =
                h["kind"].toString() == QLatin1String("opening");

            if (acilis) {
                auto *not_ = new QLabel(QString::fromUtf8(
                    "açılış — geri alınmaz"));
                not_->setObjectName("satirAcilisNotu");
                not_->setToolTip(QString::fromUtf8(
                    "Açılış hareketi defterin başlangıç noktası: "
                    "\"bu kalemi sisteme koyduğumda elimde şu kadar "
                    "vardı\" demek.\n\n"
                    "Geri alınırsa kalemin nereden başladığı kayboluyor "
                    "ve bütün bakiye o noktadan sayıldığı için defter "
                    "dayanaksız kalıyor.\n\n"
                    "Miktarı yanlışsa yukarıdaki ELDEKİ MİKTAR "
                    "kutusundan düzeltiliyor."));
                kapLay->addWidget(not_);
            } else if (!kapanmis && !tersKayit) {
                auto *duzelt =
                    new QPushButton(QString::fromUtf8("Düzelt"));
                duzelt->setObjectName("satirDuzelt");
                duzelt->setCursor(Qt::PointingHandCursor);
                duzelt->setToolTip(QString::fromUtf8(
                    "Yanlış girilmiş hareketi düzeltir.\n\n"
                    "Eski satır silinmiyor: tersi yazılıyor ve yanına\n"
                    "doğrusu geliyor. Üç satır da defterde duruyor."));
                connect(duzelt, &QPushButton::clicked, this, [this, h] {
                    hareketiDuzelt(h);
                });
                kapLay->addWidget(duzelt);

                auto *geriAl =
                    new QPushButton(QString::fromUtf8("Geri Al"));
                geriAl->setObjectName("satirGeriAl");
                geriAl->setCursor(Qt::PointingHandCursor);
                geriAl->setToolTip(QString::fromUtf8(
                    "Hareket HİÇ olmamalıydıysa kullanılır.\n\n"
                    "Yalnız ters kayıt yazılıyor; yeni hareket\n"
                    "oluşmuyor."));
                const QString ozet = islem + "  " +
                    h["quantity"].toString() + " " +
                    h["unit_name"].toString();
                connect(geriAl, &QPushButton::clicked, this,
                        [this, hareketId, ozet] {
                    hareketiGeriAl(hareketId, ozet);
                });
                kapLay->addWidget(geriAl);
            }
            kapLay->addStretch();
            m_gecmis->setCellWidget(row, KolonSatirIslem, kap);
        }
    }
    m_gecmis->resizeColumnsToContents();
    m_gecmis->horizontalHeader()->setSectionResizeMode(
        KolonKalemAdi, QHeaderView::Stretch);

    // EYLEM KOLONLARININ GENİŞLİĞİ ELLE VERİLİYOR.
    //
    // ResizeToContents hücre gerecinin sizeHint'ine bakıyor ve düğme
    // stil sayfasından gelen iç boşluğu o hesaba katmıyor: kolonlar
    // dar kalıyor ve yazılar "etayı G" diye kesiliyordu. Düğmelerin
    // kendi istediği genişlik toplanıp kolona veriliyor.
    auto kolonuSigdir = [this](int kolon) {
        int en = 0;
        for (int r = 0; r < m_gecmis->rowCount(); ++r) {
            if (QWidget *w = m_gecmis->cellWidget(r, kolon)) {
                en = qMax(en, w->sizeHint().width());
            }
        }
        m_gecmis->horizontalHeader()->setSectionResizeMode(
            kolon, QHeaderView::Fixed);
        // Kenar boşluğu: hücre dolgusu artı küçük bir pay.
        m_gecmis->setColumnWidth(kolon, en + 28);
    };
    kolonuSigdir(KolonDetay);
    kolonuSigdir(KolonSatirIslem);

    // TABLO SEKMEYİ DOLDURUYOR; sabit yükseklik YOK.
    //
    // Eski hâlinde yükseklik içeriğe eşitleniyordu, çünkü defter o
    // zaman kaydırılabilir bir sayfanın ortasındaydı ve belirsiz
    // yükseklik bölümü kesiyordu. Defter artık kendi sekmesinde ve o
    // sabit yükseklik tabloyu 91 piksele hapsediyordu: tablo sayfanın
    // ortasında asılı kalıyor, üstünde altında kocaman boşluk oluyordu.
    m_gecmis->setMinimumHeight(0);
    m_gecmis->setMaximumHeight(QWIDGETSIZE_MAX);
    m_gecmis->updateGeometry();
}

void ItemEditForm::hareketDetayi(const QString &movementId)
{
    m_api->getCatalogMovement(movementId, m_sellerId,
        [this, kendim = QPointer<ItemEditForm>(this)]
        (bool ok, QJsonObject detay, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Hareket detayı"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Detay okunamadı.") : hata);
            return;
        }
        hareketDetayiniGoster(this, detay);
    });
}

void ItemEditForm::hareketiGeriAl(const QString &movementId,
                                  const QString &ozet)
{
    if (!onayKutusu(this, QString::fromUtf8("Hareketi geri al"),
            QString::fromUtf8("\"%1\" geri alınsın mı?").arg(ozet),
            QString::fromUtf8(
                "Hareket SİLİNMİYOR: tersini taşıyan yeni bir satır "
                "yazılıyor ve eldeki miktar bu hareket girilmeden önceki "
                "hâline dönüyor. İki satır da defterde duruyor.\n\n"
                "Hareket olmalıydı ama yanlış girildiyse Geri Al değil "
                "DÜZELT kullanılıyor."),
            QString::fromUtf8("Evet, geri al"))) {
        return;
    }

    m_api->reverseCatalogMovement(movementId, m_sellerId,
        [this, kendim = QPointer<ItemEditForm>(this)]
        (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Hareket geri alınamadı"),
                        hata.isEmpty()
                            ? QString::fromUtf8("İşlem başarısız.") : hata);
            return;
        }
        // SÜZGECE DOKUNULMUYOR.
        //
        // Önceden burada "kapanmış hareketleri göster" kendiliğinden
        // işaretleniyordu ki kullanıcı satırın silinmediğini görsün. İki
        // şeyi birden bozuyordu:
        //
        //  1. Yalnız bu işlemin iki satırını değil, kalemin BÜTÜN kapanmış
        //     geçmişini açıyordu — tek geri almadan sonra dokuz satır.
        //  2. İşaretlemek ikinci bir liste isteği doğuruyor ve aşağıdaki
        //     kalemiYukle'nin isteğiyle yarışıyordu; hangisi sonra gelirse
        //     ekran ona kalıyordu.
        //
        // Ne olduğunu onay kutusu zaten anlatıyor: "hareket silinmiyor,
        // tersi yazılıyor". Görmek isteyen süzgeci kendisi açıyor.

        // Bakiye değişti: kalemin tamamı yeniden okunuyor.
        kalemiYukle();
    });
}

// hareketiDuzelt, düzeltilmiş miktarı sorar ve tek istekte yazar.
//
// SORULAN TEK ŞEY MİKTAR. Düzeltmenin ezici çoğunluğu yanlış miktar;
// tedarikçi ya da marka yanlışsa hareket geri alınıp yeni hareket
// yazılıyor. Buraya on alanlık bir form koymak her düzeltmeyi on alan
// doldurmak hâline getirirdi.
void ItemEditForm::hareketiDuzelt(const QJsonObject &hareket)
{
    const QString hareketId = hareket["id"].toString();
    const QString birim = hareket["unit_name"].toString();

    const QString yeni = miktarDuzeltKutusu(this, hareket["kind_text"].toString(),
                                            hareket["quantity"].toString(), birim);
    if (yeni.isEmpty()) return;

    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["quantity"]  = yeni;
    // Dondurulmuş alanlar OLDUĞU GİBİ geri gönderiliyor: düzeltilen şey
    // miktar, o günün tedarikçisi ve fiyatı değil.
    body["unit_price"]       = hareket["unit_price"].toString();
    body["supplier_id"]      = hareket["supplier_id"].toString();
    body["supplier_barcode"] = hareket["supplier_barcode"].toString();
    body["purchase_url"]     = hareket["purchase_url"].toString();
    body["vat_rate"]         = hareket["vat_rate"].toString();
    body["description"]      = hareket["description"].toString();
    body["reason"]           = hareket["reason"].toString();
    body["reason_note"]      = hareket["reason_note"].toString();

    m_api->correctCatalogMovement(hareketId, body,
        [this, kendim = QPointer<ItemEditForm>(this)]
        (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Hareket düzeltilemedi"),
                        hata.isEmpty()
                            ? QString::fromUtf8("İşlem başarısız.") : hata);
            return;
        }
        // Süzgece dokunulmuyor (gerekçe hareketiGeriAl içinde).
        kalemiYukle();
    });
}
void ItemEditForm::listeleriYukle()
{
    // ── Varsayılan birim kurulumu ──
    //
    // Birim BU FORMDA SORULMUYOR ama içerik kutusundaki satır formu birim
    // soruyor. Birimlerin VAR OLMASI gerekiyor; burada kurulup bırakılıyor,
    // liste çekilmiyor çünkü bu formun gösterecek bir birim kutusu yok.
    //
    // Kurulum iki iş yapıyor: eksik birimleri açıyor ve daha önceki bir
    // sürümün küçük harfle yazdığı adların yazımını düzeltiyor
    // ("adet" -> "Adet").
    //
    // Her form açılışında değil, oturumda satıcı başına bir kez: kurulum
    // bir YAZMA işi ve ekran her açıldığında yazmaya gitmek gereksiz.
    static QSet<QString> kurulanSaticilar;

    if (kurulanSaticilar.contains(m_sellerId)) return;

    kurulanSaticilar.insert(m_sellerId);
    const QString satici = m_sellerId;
    m_api->seedCatalogDefaultUnits(satici,
        [satici](bool ok, QJsonArray) {
        // Kurulum başarısızsa satıcı işaretten çıkıyor ki bir sonraki
        // açılışta tekrar denensin.
        if (!ok) kurulanSaticilar.remove(satici);
    });

    // Marka ve tedarikçi listeleri BU FORMDA ÇEKİLMİYOR: ikisi de asıl
    // kalemin bilgisi oldu ve satır formu kendi listelerini kendisi
    // çekiyor.
}

// ───────── Yükleme ve kaydetme ─────────

void ItemEditForm::kalemiYukle()
{
    m_api->getCatalogItem(m_itemId, m_sellerId,
        [this, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonObject item, QString hata) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Kalem alınamadı.") : hata);
            m_hata->show();
            return;
        }
        formuDoldur(item);
        gecmisiYukle();
    });
}

void ItemEditForm::formuDoldur(const QJsonObject &item)
{
    // Ham hâli saklanıyor: bu formda sorulmayan alanlar kaydetmede olduğu
    // gibi geri gönderiliyor.
    m_yuklenen = item;

    // Ana Kalem Adi kutusu KATEGORI adini gosteriyor, kalemin kendi adini
    // degil. Kalemin adi asil kalem formunda duruyor.
    m_ad->setText(item["root_name"].toString());
    // Düzeltmeye girerken kutu programdan dolduruldu, kullanıcı yazmadı:
    // bekleyen öneri araması iptal ediliyor, yoksa sayfa açılır açılmaz
    // altında öneri listesi beliriyordu.
    if (m_adAramaGecikme) m_adAramaGecikme->stop();

    // Asıl kalem bilgileri: kalemin kendi alanları aynı formda açılıyor.
    if (m_asilForm && m_asilKap) {
        QJsonObject kalem = item;
        // Başlangıç miktarı kutusu ELDEKİ miktarı gösteriyor: kalemin tek
        // hareketi açılışsa ikisi aynı sayı ve düzeltilebilen de o.
        // Üzerine giriş çıkış bindiyse sunucu düzeltmeyi reddediyor ve
        // sebebini söylüyor.
        // KİLİTLİ açılışta kutu BAKİYEYİ gösteriyor ve salt okunur:
        // başlangıç miktarı artık düzeltilemiyor, düzeltme hareket
        // defterindeki Düzelt ile yapılıyor.
        //
        // KİLİTSİZ açılışta (kalemin tek hareketi açılış) kutu açılışın
        // KENDİ miktarını gösteriyor ve düzeltilebiliyor. İkisi o durumda
        // zaten aynı sayı.
        kalem["opening_locked"] = item["opening_locked"];
        kalem["opening_quantity"] = item["opening_locked"].toBool()
            ? item["balance"]
            : item["opening_quantity"];
        // Birim maliyeti kutusu SON GİRİLEN maliyeti gösteriyor.
        //
        // Kalemin üstünde birim maliyet alanı yok ve olmaması doğru: fiyat
        // her alışta değişiyor. Sunucu son fiyatı defterden okuyup
        // last_unit_price olarak gönderiyor; kutu onu gösteriyor.
        kalem["opening_unit_price"] = item["last_unit_price"];

        QJsonObject satir;
        satir["item"]              = kalem;
        satir["component_item_id"] = item["id"];
        m_asilForm->doldur(satir);
        // Soruda gösterilecek ESKİ değer ve birim burada saklanıyor.
        m_eskiMiktar = kalem["opening_quantity"].toString();
        m_birimAdi   = item["unit_name"].toString();
        m_asilKap->setVisible(true);
    }

    const QString tur = item["item_type"].toString();
    if (tur == "resale_good")                m_turAlSat->setChecked(true);
    else if (tur == "fulfillment_consumable") m_turSarf->setChecked(true);
    else if (tur == "operating_supply")       m_turIsletme->setChecked(true);
    else                                      m_turUretim->setChecked(true);

    // Birim ARTIK BU FORMDA SORULMUYOR. Sunucudan gelen değeri
    // m_yuklenen taşıyor ve kaydetme onu olduğu gibi geri gönderiyor;
    // asıl kalemlerin birimi içerik kutusundaki satır formunda duruyor.
    m_icerikKutusu->anaKalemiAyarla(item["name"].toString(),
                                    item["unit_name"].toString());

    // DÜZELTMEDE İÇERİK KUTUSU KAPALI.
    //
    // Bu kutu iki ayrı iş görüyordu ve karışıklığın kaynağı buydu: YENİ
    // sayfada "bu kategoriye eklediğim kalemler", DÜZELTMEDE ise kalemin
    // REÇETESİ. Reçete artık asıl kalem formunun içinde, "Neyden oluşur"
    // bölümünde duruyor; kutu açık kalsaydı aynı reçete ekranda iki kez
    // görünür ve iki ayrı yerden düzeltilebilirdi.
    //
    // Yeni sayfada kutu yerinde: orada kategoriye kalem ekleniyor.
    m_icerikKutusu->hide();
    if (m_icerikBilgi) m_icerikBilgi->hide();
}

bool ItemEditForm::zorunluAlanlariDenetle()
{
    // GÖMÜLÜ ASIL KALEM FORMU DA SINANIYOR: kendi düğmesi kalktığı için
    // denetimini artık sayfa yapıyor. Yapılmazsa eksik alan sessizce
    // sunucuya gider ve hata orada patlardı.
    if (m_asilKap && m_asilKap->isVisible() && m_asilForm) {
        if (!m_asilForm->denetle()) return false;
    }

    // ELDEKİ MİKTAR DEĞİŞTİYSE NE DEMEK OLDUĞU SORULUYOR.
    //
    // Aynı kutuya yazılan aynı sayı iki ayrı şey anlatabiliyor:
    // "yanlış yazmışım" ile "saydım, bu kadar çıktı". Sistem tahmin
    // edemiyor; yanlış tahmin ya defteri kirletiyor ya da gerçek bir
    // sayımı yok sayıyordu.
    if (m_asilKap && m_asilKap->isVisible() && m_asilForm &&
        m_asilForm->miktarSorusuGerekli()) {
        const QJsonObject k = m_asilForm->satir()["item"].toObject();
        const QString mod = miktarModuKutusu(this, m_eskiMiktar,
            k["opening_quantity"].toString(), m_birimAdi);
        // Vazgeçildi: hiçbir şey kaydedilmiyor.
        if (mod.isEmpty()) return false;
        m_asilForm->miktarModunuAyarla(mod);
    }

    QStringList eksik;
    const QString vurgu = "border:1px solid #EF5350;";

    if (m_adHatali) {
        m_adHatali = false;
        m_ad->setStyleSheet({});
    }

    // Satıcı en başta sınanıyor: o seçilmeden diğer alanların hiçbiri
    // doldurulamıyor, dolayısıyla "kalem adı eksik" demek yanıltıcı olurdu.
    if (m_saticiSecilebilir && m_sellerId.isEmpty()) {
        m_hata->setText(QString::fromUtf8(
            "Önce satıcı seçiniz: kalem bir satıcıya ait."));
        m_hata->show();
        return false;
    }

    if (m_ad->text().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("kalem adı");
        m_adHatali = true;
        m_ad->setStyleSheet(vurgu);
    }
    // Stok kodu ve BİRİM sınanmıyor: ikisi de bu formda sorulmuyor.
    // Stok kodunu sunucu üretiyor; birim düzeltmede olduğu gibi
    // korunuyor.
    //
    // Tür her zaman seçili (radyo), ama yine de sınanıyor: ileride
    // "seçilmedi" hâli eklenirse bu kontrol yerinde kalsın.
    if (!m_turUretim->isChecked() && !m_turAlSat->isChecked() &&
        !m_turSarf->isChecked() && !m_turIsletme->isChecked()) {
        eksik << QString::fromUtf8("tür");
    }

    if (!eksik.isEmpty()) {
        m_hata->setText(QString::fromUtf8("Zorunlu alan eksik: ") +
                        eksik.join(", "));
        m_hata->show();
        return false;
    }

    m_hata->hide();
    return true;
}

void ItemEditForm::kaydet()
{
    if (!zorunluAlanlariDenetle()) return;

    // YENİ sayfa: kaydedilecek bir KALEM yok.
    //
    // Ana kalem bir kalem değil, kategori; asıl kalemler ise içerik
    // kutusunda eklenirken zaten sunucuya yazıldı. Geriye yapılacak bir
    // şey kalmıyor.
    if (m_itemId.isEmpty()) {
        if (m_icerikKutusu->satirlar().isEmpty()) {
            m_hata->setText(QString::fromUtf8(
                "Ana kalem tek başına kaydedilmiyor: bir kategori adı, "
                "sayılan bir şey değil. İçeriğe en az bir asıl kalem "
                "ekleyin."));
            m_hata->show();
            return;
        }
        // HABER BASILAN DÜĞMENİN ÜSTÜNDE. Önceden bu dalın tepkisi
        // "listeye dönmek"ti; sayfadan çıkmayı kaldırınca geriye hiçbir
        // tepki kalmamıştı — kayıt oluyor ama kullanıcı olduğunu
        // göremiyordu.
        if (m_basariDugmesi) dugmeBasariGoster(m_basariDugmesi, this);
        // Kaydetmek defterde satır doğurabiliyor; geçmiş yeniden okunuyor.
        gecmisiYukle();
        emit kaydedildi(m_kaydedilen);
        return;
    }

    const QString tur = secilenTur();

    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["item_type"] = tur;
    // Ana Kalem Adı kutusu KATEGORİ adı; kalemin kendi adı asıl kalem
    // formunda duruyor.
    body["group_name"] = m_ad->text().trimmed();

    // Bu formda SORULMAYAN alanlar olduğu gibi geri gönderiliyor. Boş
    // gönderilse düzeltilen her ana kalem barkodunu, markasını, rafını ve
    // açıklamasını kaybederdi — formdan kalkmaları o alanların silinmesi
    // anlamına gelmiyor.
    // Düzeltmede asıl kalem formu açık: SORULMAYAN alanlar artık orada
    // soruluyor ve kaynak m_yuklenen değil o form. Form kapalıyken
    // (yeni kalem) eski davranış sürüyor.
    QJsonObject kaynak = m_yuklenen;
    if (m_asilForm && m_asilKap && m_asilKap->isVisible()) {
        kaynak = m_asilForm->satir()["item"].toObject();

        // Eldeki miktar HER ZAMAN gönderiliyor.
        //
        // Sunucu ne yapacağını kendisi biliyor: kalemin tek hareketi
        // açılışsa o satırı düzeltiyor, üzerine giriş çıkış bindiyse
        // aradaki farkı SAYIM FARKI hareketi olarak yazıyor. Değer
        // değişmemişse hiçbir şey yazmıyor.
        body["opening_quantity"]   = kaynak["opening_quantity"].toString();
        body["quantity_mode"]      = kaynak["quantity_mode"].toString();
        body["opening_unit_price"] = kaynak["opening_unit_price"].toString();
    }

    body["name"]                = kaynak["name"].toString();
    body["stock_code"]          = kaynak["stock_code"].toString();
    // Birim de bunlardan biri: ana kalemin birimi artık sorulmuyor.
    // YENİ ana kalemde boş gidiyor ve sunucu onu kendisi belirliyor.
    body["unit_id"]             = kaynak["unit_id"].toString();
    body["barcode"]             = kaynak["barcode"].toString();
    body["supplier_barcode"]    = kaynak["supplier_barcode"].toString();
    body["production_cost"]     = kaynak["production_cost"].toString();
    body["vat_rate"]            = kaynak["vat_rate"].toString();
    body["low_stock_threshold"] = kaynak["low_stock_threshold"].toString();
    body["brand_id"]            = kaynak["brand_id"].toString();
    body["shelf_location"]      = kaynak["shelf_location"].toString();
    body["purchase_url"]        = kaynak["purchase_url"].toString();
    body["description"]         = kaynak["description"].toString();
    body["default_supplier_id"] = kaynak["default_supplier_id"].toString();

    m_kaydetBtn->setEnabled(false);
    m_hata->hide();

    auto devam = [this](const QJsonObject &item) {
        m_kaydedilen = item;
        const QString id = item["id"].toString();

        // bilesenleriYaz, reçete satırlarını yazıp işi bitiriyor.
        //
        // Reçete ASIL KALEM FORMUNDAN okunuyor, içerik kutusundan değil:
        // reçete kalemin kendi tanımı ("bir poşet için 0,25 A4") ve
        // kalemin tanımı o formda duruyor. İçerik kutusu bir kategorinin
        // kalemlerini listeliyor; kategori üyeliği group_name ile zaten
        // kayıtlı ve ayrıca bileşen satırı yazmıyor.
        auto bilesenleriYaz = [this, id] {
            QJsonArray lines;
            if (m_asilForm && m_asilKap && m_asilKap->isVisible()) {
                lines = m_asilForm->satir()["item"]
                            .toObject()["components"].toArray();
            }
            m_api->setCatalogComponents(id, m_sellerId, lines,
                [this, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonArray, QString hata) {
                // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
                if (!kendim) return;
                m_kaydetBtn->setEnabled(true);
                if (!ok) {
                    // Çevrim hatası mesajı çevrimin hangi kalemlerden
                    // geçtiğini yazıyor; olduğu gibi gösteriliyor.
                    m_hata->setText(hata);
                    m_hata->show();
                    return;
                }
                // HABER BASILAN DÜĞMENİN ÜSTÜNDE veriliyor, ekranın
                // köşesinde değil: kullanıcı bastığı yere bakıyor.
                if (m_basariDugmesi) {
                    dugmeBasariGoster(m_basariDugmesi, this);
                } else if (m_asilForm) {
                    m_asilForm->kaydedildiGoster();
                }
                // SAYFADAN ÇIKILMIYOR: kullanıcı aynı formu arka arkaya
                // kaydedebilmek istiyor. Listeler yine de tazeleniyor.
                //
                // HAREKET GEÇMİŞİ DE TAZELENİYOR. Kaydetmek defterde yeni
                // satır doğurabiliyor: eldeki miktar değiştiyse sunucu bir
                // SAYIM FARKI hareketi yazıyor. Geçmiş yeniden okunmazsa o
                // satır ancak sayfaya girip çıkınca görünüyordu ve kullanıcı
                // kaydın işlemediğini sanıyordu.
                gecmisiYukle();
                emit kaydedildi(m_kaydedilen);
            });
        };

        // ÖZELLİKLER AYRI UÇTAN YAZILIYOR.
        //
        // Güncelleme isteği özellik ALMIYOR (UpdateItemRequest'te öyle bir
        // alan yok); özelliklerin kendi ucu var. Bu çağrı olmadığı için
        // Güncelle sayfasında kurulan formül ve eklenen özellikler
        // sunucuya hiç gitmiyordu: ekranda görünüyor, kaydediliyor gibi
        // duruyor, sayfa yeniden açıldığında yok oluyorlardı.
        //
        // Sıra önemli: özellikler ÖNCE yazılıyor. Reçete satırları
        // başarısız olsa bile kalemin kendi tarifi kaydedilmiş oluyor.
        if (m_asilForm && m_asilKap && m_asilKap->isVisible()) {
            const QJsonArray ozellikler =
                m_asilForm->satir()["item"].toObject()["attributes"].toArray();
            m_api->setCatalogItemAttributes(id, m_sellerId, ozellikler,
                [this, bilesenleriYaz,
                 kendim = QPointer<ItemEditForm>(this)](bool ok, QString hata) {
                if (!kendim) return;
                if (!ok) {
                    m_kaydetBtn->setEnabled(true);
                    m_hata->setText(hata.isEmpty()
                        ? QString::fromUtf8("Kalem özellikleri kaydedilemedi.")
                        : hata);
                    m_hata->show();
                    return;
                }
                bilesenleriYaz();
            });
            return;
        }
        bilesenleriYaz();
    };

    if (m_itemId.isEmpty()) {
        m_api->createCatalogItem(body,
            [this, devam, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonObject item, QString hata) {
            // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
            if (!kendim) return;
            if (!ok) {
                m_kaydetBtn->setEnabled(true);
                m_hata->setText(hata);
                m_hata->show();
                return;
            }
            devam(item);
        });
        return;
    }

    m_api->updateCatalogItem(m_itemId, body,
        [this, devam, kendim = QPointer<ItemEditForm>(this)](bool ok, QJsonObject item, QString hata) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_kaydetBtn->setEnabled(true);
            m_hata->setText(hata);
            m_hata->show();
            return;
        }
        devam(item);
    });
}
