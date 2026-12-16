// ROL:     DRIVING ADAPTER
//          Tek kalemlik stok giriş / çıkış sayfası. Başlık itemmovementpage.h
//          içinde.
// KALIP:   -

#include "itemmovementpage.h"

#include "apiclient.h"
#include "dialogs.h"

#include <QComboBox>
#include <QTextEdit>
#include <QDateEdit>
#include <QFormLayout>
#include <QFrame>
#include <QHBoxLayout>
#include <QInputDialog>
#include <QJsonDocument>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPointer>
#include <QPushButton>
#include <QStandardItemModel>
#include <QTimer>
#include <QVBoxLayout>

namespace {

// sayfaStili, bu sayfanın BÜTÜN görünüm kuralları, tek çağrıda.
//
// Her setStyleSheet çağrısı o pencerenin ve altındaki bütün pencerelerin
// stilini baştan hesaplatıyor; alan başına çağrı yapılsaydı sayfa görünür
// şekilde kasardı.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #stokHareketi { background: transparent; }

        #pageTitle {
            color:#1A2332; font-size:24px; font-weight:800;
            padding-bottom:2px;
        }
        #pageSubtitle { color:#64748B; font-size:13px; }

        #ustKart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #alanEtiket {
            color:#64748B; font-size:11px; font-weight:800;
            letter-spacing:0.4px;
        }

        QLabel { color:#334155; font-size:13px; }

        QLineEdit#formInput {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:7px 10px;
            color:#1A2332; font-size:13px;
        }
        QLineEdit#formInput:focus { border:1px solid #2F6FED; }

        QComboBox#formCombo {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:6px 10px;
            color:#1A2332; font-size:13px;
        }
        QComboBox#formCombo:focus { border:1px solid #2F6FED; }
        QComboBox#formCombo::drop-down { border:none; width:22px; }

        QDateEdit#formTarih {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:6px 10px;
            color:#1A2332; font-size:13px;
        }
        QDateEdit#formTarih:focus { border:1px solid #2F6FED; }
        QDateEdit#formTarih::drop-down { border:none; width:22px; }

        /* Takvim açılır penceresi ÜST SEVİYE: sayfanın stil sayfası ona
           kendiliğinden ulaşmıyor. */
        QCalendarWidget QAbstractItemView {
            background:#FFFFFF; selection-background-color:#2F6FED;
            selection-color:#FFFFFF; outline:none;
        }

        /* Açılır listenin kendisi ÜST SEVİYE bir pencere: sayfanın
           stil sayfası ona kendiliğinden ulaşmıyor, kuralı ayrı yazılıyor. */
        QComboBox QAbstractItemView {
            background:#FFFFFF; border:1px solid #D8DEE6;
            selection-background-color:#E8F0FE;
            selection-color:#1A2332; outline:none;
        }

        QTextEdit#formNot {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:8px; padding:6px 8px;
            color:#1A2332; font-size:13px;
        }
        QTextEdit#formNot:focus { border:1px solid #2F6FED; }

        #saltOkunurAlan {
            color:#1A2332; font-size:13px; font-weight:600;
            background:#F6F8FA; border:1px solid #E6EAEF;
            border-radius:8px; padding:7px 10px;
        }

        #ipucuRozet {
            color:#64748B; background:#EEF2F7;
            border:1px solid #D8DEE6; border-radius:9px;
            min-width:18px; max-width:18px;
            min-height:18px; max-height:18px;
            font-size:11px; font-weight:800;
            qproperty-alignment: AlignCenter;
        }

        /* Reçete uyarısı: engel değil BİLGİ. Kırmızı değil amber,
           çünkü kullanıcı yanlış bir şey yapmıyor — sonucu bilmesi
           gerekiyor. */
        #uyariKart {
            background:#FFFBEB; border:1px solid #FDE68A;
            border-radius:12px;
        }
        #uyariBaslik {
            color:#92400E; font-size:12px; font-weight:800;
            letter-spacing:0.3px;
        }
        #uyariNot { color:#92400E; font-size:12px; }
        #uyariSatir { color:#78350F; font-size:12px; font-weight:600; }

        #formHata {
            color:#B42318; background:#FEF3F2;
            border:1px solid #FECDCA; border-radius:8px;
            padding:8px 10px; font-size:12px;
        }

        QPushButton#primaryBtn {
            background:#2F6FED; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 20px;
            font-size:13px; font-weight:700;
        }
        QPushButton#primaryBtn:hover { background:#2a63d4; }
        QPushButton#primaryBtn:disabled { background:#A9C2F5; }

        QPushButton#secondaryBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:8px;
            padding:6px 10px; font-size:13px; font-weight:700;
        }
        QPushButton#secondaryBtn:hover { background:#F3F6FA; }
    )");
}

// kGenisKutu, açıklama kutusunun en az genişliği.
//
// Öteki kutular sayı ve kısa metin alıyor; buraya cümle yazılıyor.
const int kGenisKutu = 520;

// kNormalKutu, bütün alanların ortak genişliği.
//
// Aynı genişlik olmak ZORUNDA: farklı genişlikteki kutular formu
// merdivene çeviriyor ve göz her satırda yeni bir sağ kenar arıyor.
const int kNormalKutu = 320;

// saltOkunurEtiket, değiştirilemeyen bir değeri gösteren kutu.
QLabel *saltOkunurEtiket()
{
    auto *e = new QLabel(QString::fromUtf8("—"));
    e->setObjectName("saltOkunurAlan");
    e->setTextInteractionFlags(Qt::TextSelectableByMouse);
    e->setMinimumWidth(kNormalKutu);
    return e;
}
} // namespace

ItemMovementPage::ItemMovementPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ItemMovementPage::araYuzuKur()
{
    setObjectName("stokHareketi");
    setStyleSheet(sayfaStili());

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 28);
    lay->setSpacing(0);

    m_baslik = new QLabel(QString::fromUtf8("Stok Girişi"));
    m_baslik->setObjectName("pageTitle");
    m_baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_baslik);

    m_altBaslik = new QLabel;
    m_altBaslik->setObjectName("pageSubtitle");
    m_altBaslik->setWordWrap(true);
    m_altBaslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_altBaslik);
    lay->addSpacing(18);

    // ── Kalemin kimliği: ÜST KART ──
    //
    // Yan yana ve kartın içinde: bu bölüm GİRİLMİYOR, okunuyor. Form
    // satırı olarak dizilince girilecek alanlarla aynı görünüyordu ve
    // kullanıcı hangisine yazacağını aramak zorunda kalıyordu.
    {
        auto *kart = new QWidget;
        kart->setObjectName("ustKart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QHBoxLayout(kart);
        kLay->setContentsMargins(18, 14, 18, 16);
        kLay->setSpacing(22);

        m_ad = saltOkunurEtiket();
        m_stokKodu = saltOkunurEtiket();
        m_barkod = saltOkunurEtiket();
        m_birim = saltOkunurEtiket();
        m_eldeki = saltOkunurEtiket();

        struct Alan { const char *etiket; QLabel *hedef; int pay; };
        const Alan alanlar[] = {
            {"ASIL KALEM ADI", m_ad, 3},
            {"STOK KODU", m_stokKodu, 2},
            {"BARKOD", m_barkod, 2},
            {"BİRİM", m_birim, 1},
            {"ELDEKİ MİKTAR", m_eldeki, 2},
        };
        for (const auto &a : alanlar) {
            auto *kol = new QVBoxLayout;
            kol->setSpacing(5);
            auto *et = new QLabel(QString::fromUtf8(a.etiket));
            et->setObjectName("alanEtiket");
            kol->addWidget(et);
            // Kart içinde kutular esniyor: form genişliği buraya uymuyor.
            a.hedef->setMinimumWidth(0);
            a.hedef->setMaximumWidth(QWIDGETSIZE_MAX);
            kol->addWidget(a.hedef);
            kLay->addLayout(kol, a.pay);
        }
        lay->addWidget(kart);
        lay->addSpacing(16);
    }

    // ── TEK FORM ──
    //
    // Girilecek alanların hepsi TEK QFormLayout içinde ve bilerek: bölüm
    // bölüm ayrı düzen kullanılınca her düzenin kendi etiket kolonu
    // oluyor, en uzun etiketine göre genişliyor ve kutular farklı
    // yerlerden başlıyordu.
    auto *form = new QFormLayout;
    m_form = form;
    form->setSpacing(10);
    form->setLabelAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    form->setFormAlignment(Qt::AlignLeft | Qt::AlignTop);
    form->setFieldGrowthPolicy(QFormLayout::FieldsStayAtSizeHint);
    // ── Sevkiyat tarihi ──
    m_tarih = new QDateEdit(QDate::currentDate());
    m_tarih->setObjectName("formTarih");
    m_tarih->setCalendarPopup(true);
    m_tarih->setDisplayFormat("dd.MM.yyyy");
    satirEkle(form, QString::fromUtf8("Sevkiyat tarihi *"),
        QString::fromUtf8(
            "Malın fiziken geldiği ya da çıktığı gün.\n\n"
            "Kaydı bugün giriyorsan ama mal dün geldiyse dünün tarihini "
            "seç — defter malın hareket ettiği günü anlatıyor, kaydın "
            "girildiği günü değil."), m_tarih);

    // ── Giriş türü ──
    //
    // Miktardan ÖNCE soruluyor: "kaç tane" sorusunun anlamı "nereden
    // geldi" cevabına bağlı. Üretimde bileşenler düşüyor, tedarikte
    // düşmüyor.
    m_girisTuru = new QComboBox;
    m_girisTuru->setObjectName("formCombo");
    m_girisTuru->setView(new QListView);
    m_girisTuru->addItem(QString::fromUtf8("Tedarik"), "supply");
    m_girisTuru->addItem(QString::fromUtf8("Üretim"), "production");
    m_girisTuruSatiri = satirEkle(form, QString::fromUtf8("Giriş türü *"),
        QString::fromUtf8(
            "TEDARİK: mal dışarıdan alındı.\n\n"
            "ÜRETİM: bu kalem bizim ürettiğimiz bir kalem. O günkü "
            "reçetenin kopyasını saklayan bir üretim kaydı doğuyor.\n\n"
            "Bileşenlerin stoğu BU ANDA DÜŞMÜYOR: stok sipariş geldikçe "
            "düşüyor. Üretim kaydı yalnız o gün ne kadar bileşen "
            "gittiğini TEMSİLÎ olarak saklıyor.\n\n"
            "Reçetesi olmayan kalemde üretim seçilemiyor."), m_girisTuru);
    connect(m_girisTuru, &QComboBox::currentIndexChanged, this, [this] {
        receteUyarisiniTazele();
    });

    // ── Miktar ──
    m_miktar = new QLineEdit;
    m_miktar->setObjectName("formInput");
    m_miktar->setPlaceholderText("100");
    m_miktarEtiket = new QLabel(QString::fromUtf8("Eklenecek stok miktarı *"));
    satirEkle(form, m_miktarEtiket, QString::fromUtf8(
        "İŞARETSİZ yaz: yön ekranın kendisinden geliyor, eksi sayı "
        "yazılmıyor."), m_miktar);

    // ── Yalnız girişte: satın alma bilgisi ──
    //
    // Satırlar aynı forma giriyor ama kendi kaplarında: kip değişince
    // hepsi birden görünüp kayboluyor.
    m_girisSatirlari.clear();

    {
        auto *tedSatir = new QWidget;
        auto *tedLay = new QHBoxLayout(tedSatir);
        tedLay->setContentsMargins(0, 0, 0, 0);
        tedLay->setSpacing(8);
        m_tedarikci = new QComboBox;
        m_tedarikci->setObjectName("formCombo");
        m_tedarikci->setView(new QListView);
        m_tedarikci->addItem(QString::fromUtf8("(yok)"), QString());
        tedLay->addWidget(m_tedarikci, 1);
        m_yeniTedarikci = new QPushButton(QString::fromUtf8("+ Ekle"));
        m_yeniTedarikci->setObjectName("secondaryBtn");
        m_yeniTedarikci->setMinimumWidth(78);
        m_yeniTedarikci->setToolTip(QString::fromUtf8("Yeni tedarikçi ekle"));
        connect(m_yeniTedarikci, &QPushButton::clicked, this,
                &ItemMovementPage::yeniTedarikciEkle);
        tedLay->addWidget(m_yeniTedarikci);
        girisSatiri(form, QString::fromUtf8("Tedarikçi ismi *"),
            QString::fromUtf8(
                "Malı kimden aldın. Mal girişinde ZORUNLU: tedarikçisi "
                "olmayan giriş \"nereden geldi\" sorusunu cevapsız "
                "bırakıyor."), tedSatir);
    }

    {
        auto *markaSatir = new QWidget;
        auto *markaLay = new QHBoxLayout(markaSatir);
        markaLay->setContentsMargins(0, 0, 0, 0);
        markaLay->setSpacing(8);
        m_marka = new QComboBox;
        m_marka->setObjectName("formCombo");
        m_marka->setView(new QListView);
        m_marka->addItem(QString::fromUtf8("(yok)"), QString());
        markaLay->addWidget(m_marka, 1);
        m_yeniMarka = new QPushButton(QString::fromUtf8("+ Ekle"));
        m_yeniMarka->setObjectName("secondaryBtn");
        m_yeniMarka->setMinimumWidth(78);
        m_yeniMarka->setToolTip(QString::fromUtf8("Yeni marka ekle"));
        connect(m_yeniMarka, &QPushButton::clicked, this,
                &ItemMovementPage::yeniMarkaEkle);
        markaLay->addWidget(m_yeniMarka);
        girisSatiri(form, QString::fromUtf8("Tedarikçi markası"),
            QString::fromUtf8(
                "Tedarikçinin bu kalemi hangi marka adıyla sattığı."),
            markaSatir);
    }

    m_tedarikciBarkod = new QLineEdit;
    m_tedarikciBarkod->setObjectName("formInput");
    m_tedarikciBarkod->setPlaceholderText("4015110000000");
    girisSatiri(form, QString::fromUtf8("Tedarikçi barkodu"),
        QString::fromUtf8(
            "Malın geldiği kutuda yazan, TEDARİKÇİNİN verdiği kod.\n\n"
            "Yukarıdaki stok kodu ve barkod bizim ürettiğimiz kodlar; bu "
            "onların yerine geçmiyor."), m_tedarikciBarkod);

    m_birimMaliyet = new QLineEdit;
    m_birimMaliyet->setObjectName("formInput");
    m_birimMaliyet->setPlaceholderText("180,00");
    girisSatiri(form, QString::fromUtf8("Birim maliyeti"),
        QString::fromUtf8(
            "Bu girişin birim fiyatı. Her girişin kendi fiyatı var: "
            "kalemin sabit fiyatı yok."), m_birimMaliyet);

    m_uretimMaliyet = new QLineEdit;
    m_uretimMaliyet->setObjectName("formInput");
    m_uretimMaliyet->setPlaceholderText("2,50");
    m_uretimMaliyetSatiri = satirEkle(form,
        QString::fromUtf8("Üretim maliyeti"), QString::fromUtf8(
            "Bu üretimin birim maliyeti. Kalemdeki değer hazır geliyor; "
            "üstüne yazabilirsin — fiyat ürettiren kişiye göre değişiyor.\n\n"
            "Girdiğin değer ÜRETİM KAYDINA donuyor: kalemin fiyatı sonradan "
            "değişse de bu üretimin maliyeti değişmiyor."), m_uretimMaliyet);
    m_girisSatirlari.append(m_uretimMaliyetSatiri);

    m_satinAlmaLinki = new QLineEdit;
    m_satinAlmaLinki->setObjectName("formInput");
    m_satinAlmaLinki->setPlaceholderText("https://...");
    girisSatiri(form, QString::fromUtf8("Satın alma linki"),
        QString::fromUtf8(
            "Kalemin tedarikçideki sayfasının adresi."), m_satinAlmaLinki);

    m_kdv = new QComboBox;
    m_kdv->setObjectName("formCombo");
    m_kdv->setView(new QListView);
    m_kdv->addItem(QString::fromUtf8("(boş)"), QString());
    for (const QString &oran : {"0", "1", "8", "10", "18", "20"}) {
        m_kdv->addItem(oran + " %", oran);
    }
    girisSatiri(form, QString::fromUtf8("KDV oranı"), QString::fromUtf8(
        "Faturaya ve fiyat hesabına giren oran."), m_kdv);

    m_irsaliye = new QLineEdit;
    m_irsaliye->setObjectName("formInput");
    m_irsaliye->setPlaceholderText("IRS-2026-0147");
    girisSatiri(form, QString::fromUtf8("İrsaliye numarası"),
        QString::fromUtf8(
            "Malın geldiği irsaliyenin numarası. Fişi sonradan bulmak "
            "için."), m_irsaliye);

    // ── Yalnız çıkışta: sebep ──
    m_cikisSatirlari.clear();

    m_sebep = new QComboBox;
    m_sebep->setObjectName("formCombo");
    m_sebep->setView(new QListView);
    m_sebep->addItem(QString::fromUtf8("(seçilmedi)"), QString());
    m_sebep->addItem(QString::fromUtf8("Satış"), "sale");
    m_sebep->addItem(QString::fromUtf8("Ziyan"), "damaged");
    // Fire DEFTERDE ayrı bir fiş: fire analizi fire fişlerini kendi
    // sebepleriyle grupluyor ve çıkış fişine yazmak o analizi kör eder.
    m_sebep->addItem(QString::fromUtf8("Fire"), "scrap");
    m_sebep->addItem(QString::fromUtf8("Numune"), "sample");
    cikisSatiri(form, QString::fromUtf8("Sebep *"), QString::fromUtf8(
        "Çıkışın niçin yapıldığı. Liste kapalı: serbest metinde aynı "
        "sebep beş yazımla girilir ve \"en çok neden kaybediyoruz\" "
        "sorusu cevaplanamaz."), m_sebep);

    m_fireSebebi = new QComboBox;
    m_fireSebebi->setObjectName("formCombo");
    m_fireSebebi->setView(new QListView);
    m_fireSebebi->addItem(QString::fromUtf8("Yırtık"), "torn");
    m_fireSebebi->addItem(QString::fromUtf8("Bozuk"), "defective");
    m_fireSebebi->addItem(QString::fromUtf8("Makine hatası"), "machine_fault");
    m_fireSebebi->addItem(QString::fromUtf8("Son kullanma"), "expired");
    m_fireSatiri = satirEkle(form, QString::fromUtf8("Fire sebebi *"),
        QString::fromUtf8(
            "Fire kendi sebebiyle kaydediliyor: fire analizi \"en çok "
            "hangi sebepten fire veriyoruz\" sorusunu bu listeye göre "
            "cevaplıyor."), m_fireSebebi);
    m_fireSatiri->setVisible(false);

    connect(m_sebep, &QComboBox::currentIndexChanged, this, [this] {
        const bool fire = m_sebep->currentData().toString()
                          == QLatin1String("scrap");
        satiriGoster(m_fireSatiri, fire);
    });

    m_sebepNotu = new QLineEdit;
    m_sebepNotu->setObjectName("formInput");
    m_sebepNotu->setPlaceholderText(QString::fromUtf8("Serbest not"));
    cikisSatiri(form, QString::fromUtf8("Not"), QString::fromUtf8(
        "Listedeki sebep yetmiyorsa açıklaman."), m_sebepNotu);

    // ── Açıklama: iki kipte de var ──
    //
    // Tek GENİŞ kutu: buraya cümle yazılıyor, kod değil. Ötekiler sayı ve
    // kısa metin aldığı için dar duruyor.
    m_aciklama = new QTextEdit;
    m_aciklama->setObjectName("formNot");
    m_aciklama->setPlaceholderText(QString::fromUtf8(
        "Yazan Kağıt'tan alınıyor, 500'lü topları kalmadığı için 250'lik "
        "alındı"));
    m_aciklama->setMinimumWidth(kGenisKutu);
    // Üç satırlık yükseklik: bir cümle rahat sığıyor, form da şişmiyor.
    m_aciklama->setFixedHeight(76);
    satirEkle(form, QString::fromUtf8("Açıklama"), QString::fromUtf8(
        "Bu hareketin kendi notu. Hareketle birlikte DONUYOR: kalem "
        "sonradan değişse bile bu yazı olduğu gibi kalıyor."), m_aciklama);

    lay->addLayout(form);
    lay->addSpacing(14);
    // ── Reçete uyarısı ──
    {
        m_receteKutusu = new QWidget;
        m_receteKutusu->setObjectName("uyariKart");
        m_receteKutusu->setAttribute(Qt::WA_StyledBackground, true);
        m_receteLayout = new QVBoxLayout(m_receteKutusu);
        m_receteLayout->setContentsMargins(16, 12, 16, 14);
        m_receteLayout->setSpacing(6);
        m_receteKutusu->setVisible(false);
        lay->addWidget(m_receteKutusu);
        lay->addSpacing(12);
    }

    m_hata = new QLabel;
    m_hata->setObjectName("formHata");
    m_hata->setWordWrap(true);
    m_hata->hide();
    lay->addWidget(m_hata);

    lay->addStretch();

    {
        auto *bar = new QHBoxLayout;
        bar->addStretch();
        m_kaydetBtn = new QPushButton(QString::fromUtf8("Stok Girişi Yap"));
        m_kaydetBtn->setObjectName("primaryBtn");
        m_kaydetBtn->setCursor(Qt::PointingHandCursor);
        connect(m_kaydetBtn, &QPushButton::clicked,
                this, &ItemMovementPage::kaydet);
        bar->addWidget(m_kaydetBtn);
        lay->addLayout(bar);
    }
}

void ItemMovementPage::ac(const QString &itemId, const QString &sellerId,
                          bool giris)
{
    m_itemId = itemId;
    m_sellerId = sellerId;
    m_giris = giris;

    m_miktar->clear();
    m_aciklama->clear();
    m_tedarikciBarkod->clear();
    m_birimMaliyet->clear();
    m_uretimMaliyet->clear();
    m_satinAlmaLinki->clear();
    m_irsaliye->clear();
    m_sebepNotu->clear();
    m_sebep->setCurrentIndex(0);
    m_kdv->setCurrentIndex(0);
    m_hata->hide();
    m_tarih->setDate(QDate::currentDate());
    m_kalemGeldi = false;
    m_receteKutusu->setVisible(false);
    m_receteSatirlari = {};
    m_receteVar = false;
    // Varsayılan TEDARİK: sorulmadan kimsenin bileşeni eksilmiyor.
    m_girisTuru->setCurrentIndex(0);

    kipiTazele();
    listeleriYukle();
    kalemiYukle();

    // YERLEŞİM ZORLA TAZELENİYOR.
    //
    // Sayfa yığında duruyor ve görünür olmadan ölçüleri hesaplanmıyor;
    // ilk açılışta alanlar yarım çizilebiliyordu. Çıkıp yeniden girince
    // düzelmesinin sebebi buydu — ikinci açılışta yerleşim zaten
    // hesaplanmış oluyordu.
    if (m_form) m_form->activate();
    if (layout()) layout()->activate();
    updateGeometry();
}

// kipiTazele, giriş ve çıkış kiplerinin farkını uygular.
//
// Çıkışta satın alma kutusu TAMAMEN görünmüyor; pasif gösterilmiyor.
// Pasif alan "burada bir şey var ama dokunamıyorsun" diyor; çıkışta
// tedarikçi diye bir şey yok.
void ItemMovementPage::kipiTazele()
{
    m_baslik->setText(m_giris ? QString::fromUtf8("Stok Girişi")
                              : QString::fromUtf8("Stok Çıkışı"));
    m_altBaslik->setText(m_giris
        ? QString::fromUtf8(
            "Elinize gelen malı bu kalemin stoğuna ekler. Girdiğiniz "
            "tedarikçi, marka, maliyet ve KDV oranı hem bu hareketin "
            "üstünde kalır hem de kalemin son kullanılan değerleri olur.")
        : QString::fromUtf8(
            "Bu kalemin stoğundan düşer. Pazaryeri siparişlerinin çıkışı "
            "kendiliğinden yapılıyor; bu ekran elle yapılan çıkışlar için: "
            "toptan gönderi, ziyan, fire, numune."));
    m_miktarEtiket->setText(m_giris
        ? QString::fromUtf8("Eklenecek stok miktarı *")
        : QString::fromUtf8("Çıkacak miktar *"));
    satiriGoster(m_girisTuruSatiri, m_giris);
    for (QWidget *s : m_girisSatirlari) satiriGoster(s, m_giris);
    for (QWidget *s : m_cikisSatirlari) satiriGoster(s, !m_giris);
    // Fire sebebi yalnız ÇIKIŞTA ve yalnız Fire seçiliyken.
    satiriGoster(m_fireSatiri, !m_giris &&
        m_sebep->currentData().toString() == QLatin1String("scrap"));
    m_kaydetBtn->setText(m_giris ? QString::fromUtf8("Stok Girişi Yap")
                                 : QString::fromUtf8("Stok Çıkışı Yap"));
}

void ItemMovementPage::kalemiYukle(int deneme)
{
    m_api->getCatalogItem(m_itemId, m_sellerId,
        [this, deneme, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonObject item, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        if (!ok) {
            // ÜÇ DENEME, sonra ekranda söyle. Jeton tazelenirken düşen
            // istek sessizce kaybolmasın: sayfa yarı dolu kalıyordu.
            if (deneme < 2) {
                QTimer::singleShot(400, this, [this, deneme] {
                    kalemiYukle(deneme + 1);
                });
                return;
            }
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Kalem okunamadı. Sayfayı yeniden açın.")
                : hata);
            m_hata->show();
            return;
        }
        m_hata->hide();
        m_kalem = item;

        m_ad->setText(item["name"].toString());
        m_stokKodu->setText(item["stock_code"].toString());
        const QString barkod = item["barcode"].toString();
        m_barkod->setText(barkod.isEmpty() ? QString::fromUtf8("—") : barkod);
        m_birim->setText(item["unit_name"].toString());
        m_eldeki->setText(item["balance"].toString() + " " +
                          item["unit_name"].toString());

        // Son kullanılan değerler hazır geliyor: aynı tedarikçiden ikinci
        // kez mal geldiğinde kullanıcı hiçbir alanı yeniden yazmıyor.
        if (m_giris) {
            m_tedarikciBarkod->setText(item["supplier_barcode"].toString());
            m_satinAlmaLinki->setText(item["purchase_url"].toString());
            m_birimMaliyet->setText(item["last_unit_price"].toString());
            m_uretimMaliyet->setText(item["production_cost"].toString());
            const int kdvIdx = m_kdv->findData(item["vat_rate"].toString());
            if (kdvIdx >= 0) m_kdv->setCurrentIndex(kdvIdx);
        }
        m_kalemGeldi = true;
        secimleriUygula();

        // Reçete VARSA üretim seçilebiliyor; yoksa seçenek kapalı.
        m_receteVar = item["has_recipe"].toBool();
        if (auto *liste = qobject_cast<QStandardItemModel *>(
                m_girisTuru->model())) {
            if (auto *uretim = liste->item(1)) {
                uretim->setEnabled(m_receteVar);
                uretim->setToolTip(m_receteVar ? QString()
                    : QString::fromUtf8(
                          "Bu kalemin reçetesi yok: düşecek bileşen yok."));
            }
        }
        if (m_giris && m_receteVar) receteyiYukle();
        receteUyarisiniTazele();
    });
}

// secimleriUygula, kalemden gelen tedarikçi ve marka seçimini yerleştirir.
//
// Kalem ile listeler AYRI isteklerle geliyor ve hangisinin önce döneceği
// belli değil. Bu yüzden seçim İKİ callback'ten de çağrılıyor ve kalem
// gelmeden hiçbir şey yapmıyor.
void ItemMovementPage::secimleriUygula()
{
    if (!m_kalemGeldi || !m_giris) return;

    const int tedIdx =
        m_tedarikci->findData(m_kalem["default_supplier_id"].toString());
    if (tedIdx >= 0) m_tedarikci->setCurrentIndex(tedIdx);

    const int markaIdx = m_marka->findData(m_kalem["brand_id"].toString());
    if (markaIdx >= 0) m_marka->setCurrentIndex(markaIdx);
}

void ItemMovementPage::listeleriYukle(int deneme)
{
    m_api->listCatalogSuppliers(m_sellerId,
        [this, deneme, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonArray liste) {
        if (!kendim) return;
        if (!ok) {
            if (deneme < 2) {
                QTimer::singleShot(400, this, [this, deneme] {
                    listeleriYukle(deneme + 1);
                });
            }
            return;
        }
        m_saticilar = liste;
        const QString secili = m_tedarikci->currentData().toString();
        m_tedarikci->clear();
        m_tedarikci->addItem(QString::fromUtf8("(yok)"), QString());
        for (const auto &v : liste) {
            const auto o = v.toObject();
            m_tedarikci->addItem(o["name"].toString(), o["id"].toString());
        }
        const int idx = m_tedarikci->findData(secili);
        if (idx >= 0) m_tedarikci->setCurrentIndex(idx);
        secimleriUygula();
    });

    m_api->listCatalogBrands(m_sellerId,
        [this, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonArray liste) {
        if (!kendim || !ok) return;
        const QString secili = m_marka->currentData().toString();
        m_marka->clear();
        m_marka->addItem(QString::fromUtf8("(yok)"), QString());
        for (const auto &v : liste) {
            const auto o = v.toObject();
            m_marka->addItem(o["name"].toString(), o["id"].toString());
        }
        const int idx = m_marka->findData(secili);
        if (idx >= 0) m_marka->setCurrentIndex(idx);
        secimleriUygula();
    });
}

// receteyiYukle, reçetesi olan kalemde ne düşeceğini ekrana yazar.
//
// Hesap GÖRÜNTÜ içindir: defterdeki gerçek miktarı sunucu hesaplıyor ve o
// hesap ondalık kaybı olmayan tam sayı aritmetiğiyle yapılıyor.
void ItemMovementPage::receteyiYukle()
{
    m_api->listCatalogComponentChildren(m_itemId, m_sellerId,
        [this, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonArray satirlar, QString) {
        if (!kendim || !ok || satirlar.isEmpty()) return;
        m_receteSatirlari = satirlar;

        while (QLayoutItem *it = m_receteLayout->takeAt(0)) {
            if (it->widget()) it->widget()->deleteLater();
            delete it;
        }

        auto *baslik = new QLabel(QString::fromUtf8(
            "ÜRETİM GİRİŞİ"));
        baslik->setObjectName("uyariBaslik");
        m_receteLayout->addWidget(baslik);

        auto *not_ = new QLabel(QString::fromUtf8(
            "Giriş türü ÜRETİM seçili. Aşağıdaki bileşenlerin stoğu BU "
            "ANDA DÜŞMEZ — kalemlerin stoğu sipariş geldikçe düşüyor. "
            "Kaydedilince o günkü reçetenin kopyasını saklayan bir üretim "
            "kaydı doğacak ve bu bileşenlerden ne kadar gittiği üretim "
            "raporunda TEMSİLÎ olarak görünecek.\n\n"
            "Malı dışarıdan aldıysan giriş türünü TEDARİK yap."));
        not_->setObjectName("uyariNot");
        not_->setWordWrap(true);
        m_receteLayout->addWidget(not_);

        for (const auto &v : satirlar) {
            const auto o = v.toObject();
            auto *satir = new QLabel(QString::fromUtf8("• %1 — birim başına %2 %3")
                .arg(o["component_name"].toString(),
                     o["quantity"].toString(),
                     o["unit_name"].toString()));
            satir->setObjectName("uyariSatir");
            m_receteLayout->addWidget(satir);
        }
        receteUyarisiniTazele();
    });
}

bool ItemMovementPage::uretimSecildiMi() const
{
    return m_girisTuru &&
           m_girisTuru->currentData().toString() == QLatin1String("production");
}

// receteUyarisiniTazele, bileşen uyarısını duruma göre gösterir.
//
// Uyarı YALNIZ ÜRETİM seçiliyken çıkıyor. Önceden reçetesi olan her girişte
// çıkıyordu ve "yalnız stok eklemek istiyorsan reçeteyi boşalt" diyordu —
// yanlış bir çözüm öneriyordu. Doğru cevap reçeteyi boşaltmak değil, giriş
// türünü tedarik seçmek.
void ItemMovementPage::receteUyarisiniTazele()
{
    // Üretim maliyeti kutusu da yalnız üretimde: tedarikte ödenen para
    // birim maliyetidir, üretim maliyeti değil.
    satiriGoster(m_uretimMaliyetSatiri, m_giris && uretimSecildiMi());

    if (!m_receteKutusu) return;
    m_receteKutusu->setVisible(m_giris && m_receteVar && uretimSecildiMi() &&
                               !m_receteSatirlari.isEmpty());
}

QJsonObject ItemMovementPage::istekKur(QString *hata) const
{
    QJsonObject body;
    body["seller_id"] = m_sellerId;
    body["direction"] = m_giris ? "in" : "out";

    // Sevkiyat tarihi ZORUNLU ve her zaman dolu: takvim kutusu boş
    // bırakılamıyor. Yine de sınanıyor — geçersiz tarih sunucuya gitmiyor.
    if (!m_tarih->date().isValid()) {
        *hata = QString::fromUtf8("Sevkiyat tarihi zorunlu.");
        return {};
    }
    body["date"] = m_tarih->date().toString("yyyy-MM-dd");

    const QString miktar = m_miktar->text().trimmed();
    if (miktar.isEmpty()) {
        *hata = QString::fromUtf8("Miktar girilmedi.");
        return {};
    }
    body["quantity"] = miktar;
    body["description"] = m_aciklama->toPlainText().trimmed();

    if (m_giris) {
        body["entry_kind"] = m_girisTuru->currentData().toString();
        if (uretimSecildiMi()) {
            body["production_cost"] = m_uretimMaliyet->text().trimmed();
        }
        // Tedarikçi GİRİŞTE ZORUNLU: malı birinden aldın. Tedarikçisi
        // olmayan mal girişi "nereden geldi" sorusunu cevapsız bırakıyor ve
        // defterin tedarikçi geçmişi işini göremiyor.
        const QString tedarikci = m_tedarikci->currentData().toString();
        if (tedarikci.isEmpty()) {
            *hata = QString::fromUtf8("Tedarikçi seçilmedi.");
            return {};
        }
        body["unit_price"]        = m_birimMaliyet->text().trimmed();
        body["supplier_id"]       = tedarikci;
        body["supplier_brand_id"] = m_marka->currentData().toString();
        body["supplier_barcode"]  = m_tedarikciBarkod->text().trimmed();
        body["purchase_url"]      = m_satinAlmaLinki->text().trimmed();
        body["vat_rate"]          = m_kdv->currentData().toString();
        body["waybill_no"]        = m_irsaliye->text().trimmed();
        return body;
    }

    // Çıkışta sebep ZORUNLU: "neden eksildi" sorusunun cevabı olmayan
    // hareket defteri okunmaz yapıyor.
    const QString sebep = m_sebep->currentData().toString();
    if (sebep.isEmpty()) {
        *hata = QString::fromUtf8("Çıkış sebebi seçilmedi.");
        return {};
    }
    // Fire, listedeki tek seçenek değil bir KAPI: defterde kendi fişine ve
    // kendi sebebine yazılıyor.
    body["reason"] = sebep == QLatin1String("scrap")
                         ? m_fireSebebi->currentData().toString()
                         : sebep;
    body["reason_note"] = m_sebepNotu->text().trimmed();
    return body;
}

void ItemMovementPage::kaydet()
{
    m_hata->hide();
    QString hata;
    const QJsonObject body = istekKur(&hata);
    if (!hata.isEmpty()) {
        m_hata->setText(hata);
        m_hata->show();
        return;
    }
    gonder(false);
}

void ItemMovementPage::gonder(bool onay)
{
    QString hata;
    QJsonObject body = istekKur(&hata);
    if (!hata.isEmpty()) return;
    body["confirm_negative"] = onay;

    m_kaydetBtn->setEnabled(false);
    m_api->createCatalogItemMovement(m_itemId, body,
        [this, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonObject sonuc, QString hataMetni) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        m_kaydetBtn->setEnabled(true);

        if (!ok) {
            m_hata->setText(hataMetni.isEmpty()
                ? QString::fromUtf8("Hareket kaydedilemedi.") : hataMetni);
            m_hata->show();
            return;
        }

        // Eksiye düşme bir ENGEL DEĞİL, SORU. Fiilen yapılmış iş
        // kaydedilemezse kullanıcı uydurma bir giriş fişi açar ve o fiş
        // defteri kalıcı olarak bozar.
        if (sonuc["needs_confirmation"].toBool()) {
            QString liste;
            for (const auto &v : sonuc["shortfalls"].toArray()) {
                const auto o = v.toObject();
                liste += QString::fromUtf8("• %1: %2 %3\n")
                    .arg(o["item_name"].toString(),
                         o["shortfall"].toString(),
                         o["unit_name"].toString());
            }
            if (onayKutusu(this, QString::fromUtf8("Eksiye düşecek"),
                    QString::fromUtf8("Bu hareket bazı kalemleri eksiye "
                                      "düşürecek. Devam edilsin mi?"),
                    QString::fromUtf8(
                        "İşlem sonrası eldeki miktarlar:\n\n%1\n"
                        "Eksi bakiye bir hata değil: girilmemiş bir giriş "
                        "hareketinin görünür işareti.").arg(liste),
                    QString::fromUtf8("Evet, kaydet"))) {
                gonder(true);
            }
            return;
        }

        // Başarı DÜĞMENİN ÜSTÜNDE: kullanıcı bastığı yere bakıyor.
        //
        // Yazı ELLE veriliyor, düğmenin yazısından türetilmiyor: türetme
        // "Güncelle / Kaydet / Ekle / Sil" fiillerini tanıyor ve "Stok
        // Girişi Yap" hiçbirine uymadığı için "Tamam" çıkıyordu. Kullanıcı
        // hangi işi yaptıysa onun olduğunu okumak zorunda.
        dugmeBasariGoster(m_kaydetBtn,
            m_giris ? QString::fromUtf8("Stok Girişi Yapıldı")
                    : QString::fromUtf8("Stok Çıkışı Yapıldı"),
            this);

        // Sayfa DEĞİŞTİRMEK İÇİN bekleniyor.
        //
        // Hemen geçilse başarı yazısı hiç görünmezdi: ekran bir anda kalem
        // düzeltme sayfasına atlıyor ve kullanıcı kaydın olup olmadığını
        // bilmiyor. Yarım saniye yazıyı okutuyor, sonra geçiş oluyor.
        QTimer::singleShot(600, this, [this,
                                       kendim2 = QPointer<ItemMovementPage>(this)] {
            if (!kendim2) return;
            emit kaydedildi(m_itemId, m_sellerId);
        });
    });
}

// ───────── Form yardımcıları ─────────

QWidget *ItemMovementPage::satirEkle(QFormLayout *form, const QString &etiket,
                                     const QString &ipucu, QWidget *alan)
{
    return satirEkle(form, new QLabel(etiket), ipucu, alan);
}

QWidget *ItemMovementPage::satirEkle(QFormLayout *form, QLabel *etiket,
                                     const QString &ipucu, QWidget *alan)
{
    // Bütün alanlar AYNI genişlikte. Açıklama kutusu kendi genişliğini
    // zaten söylemiş oluyor; ona dokunulmuyor.
    if (alan->minimumWidth() < kNormalKutu) {
        alan->setMinimumWidth(kNormalKutu);
    }
    alan->setMaximumWidth(alan->minimumWidth());

    auto *kap = new QWidget;
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);
    lay->addWidget(alan, 0);
    if (!ipucu.isEmpty()) {
        auto *ip = new QLabel(QString::fromUtf8("?"));
        ip->setObjectName("ipucuRozet");
        ip->setToolTip(ipucu);
        ip->setCursor(Qt::WhatsThisCursor);
        lay->addWidget(ip, 0);
    }
    lay->addStretch(1);
    form->addRow(etiket, kap);
    return kap;
}

void ItemMovementPage::girisSatiri(QFormLayout *form, const QString &etiket,
                                   const QString &ipucu, QWidget *alan)
{
    m_girisSatirlari.append(satirEkle(form, etiket, ipucu, alan));
}

void ItemMovementPage::cikisSatiri(QFormLayout *form, const QString &etiket,
                                   const QString &ipucu, QWidget *alan)
{
    m_cikisSatirlari.append(satirEkle(form, etiket, ipucu, alan));
}

// satiriGoster, satırı ETİKETİYLE BİRLİKTE gösterir ya da gizler.
//
// Yalnız kapsayıcıyı gizlemek YETMİYOR: etiket ayrı bir pencere ve
// gizlenmeyince formda boş bir satır olarak duruyor — çıkış kipinde
// girişin etiketleri sahipsiz kalıyordu.
void ItemMovementPage::satiriGoster(QWidget *satir, bool goster)
{
    if (!satir) return;
    satir->setVisible(goster);
    if (!m_form) return;
    if (QWidget *etiket = m_form->labelForField(satir)) {
        etiket->setVisible(goster);
    }
}
void ItemMovementPage::yeniTedarikciEkle()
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

    QJsonObject body;
    body["role"]  = "supplier";
    body["title"] = ad;
    m_api->createBusinessPartner(body,
        [this, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonObject partner, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Yeni tedarikçi"), hata);
            return;
        }
        m_tedarikci->addItem(partner["title"].toString(),
                             partner["id"].toString());
        m_tedarikci->setCurrentIndex(m_tedarikci->count() - 1);
    });
}

void ItemMovementPage::yeniMarkaEkle()
{
    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni marka"),
        QString::fromUtf8("Tedarikçinin bu mala verdiği marka adı."),
        QString::fromUtf8("Marka adı"),
        QString::fromUtf8("örnek: CopyMaster"),
        QString::fromUtf8("Markayı Ekle"));
    if (ad.isEmpty()) return;

    m_api->createCatalogBrand(m_sellerId, ad,
        [this, kendim = QPointer<ItemMovementPage>(this)]
        (bool ok, QJsonObject marka, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Yeni marka"), hata);
            return;
        }
        m_marka->addItem(marka["name"].toString(), marka["id"].toString());
        m_marka->setCurrentIndex(m_marka->count() - 1);
    });
}
