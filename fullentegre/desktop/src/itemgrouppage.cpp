// ROL:     DRIVING ADAPTER
//          Ana Kalemler ekranının uygulaması.
// KALIP:   -

#include "itemgrouppage.h"
#include "dialogs.h"

#include <QComboBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonObject>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPointer>
#include <QPushButton>
#include <QTableWidget>
#include <QTimer>
#include <QUrlQuery>
#include <QVBoxLayout>

namespace {

const int kSatirYuksekligi = 52;

// Kolonlar. Üç tane ve sabit: ad, kalem sayısı, toplam.
//
// Kalemin sayısal özellikleri BURAYA KOLON AÇMIYOR. Açtığında "A4 Adedi"
// diye bir kolon çıkıyor ve orada yazan sayı kategorinin toplamı değil,
// bir topta kaç yaprak olduğunun kalemler boyunca toplamı — kimsenin
// sormadığı bir sayı. Toplama neyin gireceğine kullanıcı kalem formundaki
// toplam formülüyle karar veriyor.
enum Kolon {
    KolonAd     = 0,
    KolonKalem  = 1,
    KolonToplam = 2,
    KolonIslem  = 3,
    KolonSayisi = 4,
};

const int kSatirDugmeYuksekligi = 28;

// sayfaStili, bu sayfanın BÜTÜN görünüm kuralları, tek çağrıda.
//
// Her setStyleSheet çağrısı o pencerenin ve altındaki bütün pencerelerin
// stilini baştan hesaplatıyor; satır başına çağrı yapılsaydı liste
// görünür şekilde kasardı.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #anaKalemlerSayfasi { background: transparent; }

        #araSerit  { color:#64748B; font-size:13px; font-weight:600; }
        #sayacYazi { color:#94A3B8; font-size:12px; }
        #listeBos  { color:#94A3B8; font-size:13px; padding:40px; }

        QTableWidget#grupTablosu {
            background:#FFFFFF;
            border:1px solid #E6EAEF;
            border-radius:12px;
            gridline-color:transparent;
            font-size:13px;
            outline:none;
            selection-background-color:#E0F2FE;
            selection-color:#0F172A;
        }
        QTableWidget#grupTablosu::item {
            padding:0px 14px;
            border:none;
            border-bottom:1px solid #F1F5F9;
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

        /* ── Filtre şeridi ──
           Kutular tek bir kart içinde duruyor: üç ayrı kenarlıklı kutu
           yan yana durduğunda hangisinin neye ait olduğu okunmuyordu. */
        #filtreKarti {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        /* SATICI ŞERİDİ kartın ÜST KENARINDA: satıcı bir süzgeç değil,
           hangi defterin açık olduğunu söylüyor. Asıl Kalemler sayfası
           da aynı yerleşimi kullanıyor. */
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
        QComboBox#filtreKutu QAbstractItemView::item:hover   { background:#F1F5F9; }
        QComboBox#filtreKutu QAbstractItemView::item:selected { background:#E0F2FE;
                                                                color:#0369A1; }

        /* ── Satır düğmeleri ── */
        QPushButton#satirGuncelle {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:7px;
            padding:0px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirGuncelle:hover { background:#E0F2FE;
                                          border:1px solid #7DD3FC; }
        QPushButton#satirSil {
            background:#FFFFFF; color:#B91C1C;
            border:1px solid #FECACA; border-radius:7px;
            padding:0px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirSil:hover { background:#FEF2F2;
                                     border:1px solid #F87171; }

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

ItemGroupPage::ItemGroupPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ItemGroupPage::araYuzuKur()
{
    setObjectName("anaKalemlerSayfasi");
    setStyleSheet(sayfaStili());

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 28);
    lay->setSpacing(0);

    auto *title = new QLabel(QString::fromUtf8("Ana Kalemler"));
    title->setObjectName("pageTitle");
    title->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(title);

    auto *sub = new QLabel(QString::fromUtf8(
        "Asıl kalemlerin üst başlıkları. Ana kalem sayılan bir şey değil: "
        "stok kodu, birimi ve hareketi yok. TOPLAM kolonu, altındaki her "
        "kalemde kurulan \"Ana Kalem Cinsinden Toplam Miktar\" formülünün "
        "sonuçlarını topluyor."));
    sub->setObjectName("pageSubtitle");
    sub->setWordWrap(true);
    sub->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(sub);
    lay->addSpacing(20);

    // ── Filtre şeridi ──
    //
    // Satıcı, arama ve ekleme TEK KART içinde. Üç ayrı kenarlıklı kutu yan
    // yana durduğunda hangisinin neye ait olduğu okunmuyordu; kart onları
    // tek bir araç çubuğu gibi gösteriyor.
    {
        auto *kart = new QWidget;
        kart->setObjectName("filtreKarti");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(0, 0, 0, 0);
        kLay->setSpacing(0);

        // ── Satıcı şeridi: kartın üst kenarı ──
        auto *serit = new QWidget;
        serit->setObjectName("filtreSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *serLay = new QHBoxLayout(serit);
        serLay->setContentsMargins(16, 10, 16, 10);
        serLay->setSpacing(10);
        kLay->addWidget(serit);

        // ── Süzgeçler: tür · ara ──
        auto *govde = new QWidget;
        auto *bar = new QHBoxLayout(govde);
        bar->setContentsMargins(16, 14, 16, 14);
        bar->setSpacing(14);
        kLay->addWidget(govde);

        auto *et = new QLabel(QString::fromUtf8("SATICI"));
        et->setObjectName("filtreEtiket");
        serLay->addWidget(et);

        m_satici = new QComboBox;
        m_satici->setObjectName("filtreKutu");
        m_satici->setMinimumWidth(240);
        m_satici->setView(new QListView);
        m_satici->setCursor(Qt::PointingHandCursor);
        serLay->addWidget(m_satici);
        serLay->addStretch();
        connect(m_satici, &QComboBox::currentIndexChanged, this, [this](int i) {
            if (i < 0 || i >= m_saticilar.size()) return;
            const QString yeni = m_saticilar[i].toObject()["id"].toString();
            if (yeni == m_sellerId) return;
            m_sellerId = yeni;
            gruplariYukle();
        });

        // ── BİLEŞEN TÜRÜ ──
        //
        // Tür ana kalemin KENDİ ALANI DEĞİL; süzgeç altında o türden EN AZ
        // BİR kalem bulunan ana kalemleri getiriyor (ADR-0042).
        auto *turKol = new QVBoxLayout;
        turKol->setSpacing(5);
        auto *tet = new QLabel(QString::fromUtf8("BİLEŞEN TÜRÜ"));
        tet->setObjectName("filtreEtiket");
        turKol->addWidget(tet);

        m_tur = new QComboBox;
        m_tur->setObjectName("filtreKutu");
        m_tur->setMinimumWidth(190);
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
        m_tur->setToolTip(QString::fromUtf8(
            "Altında bu türden EN AZ BİR kalem olan ana kalemler.\n\n"
            "Ana kalemin kendi türü yok: tür kalemin alanı."));
        turKol->addWidget(m_tur);
        bar->addLayout(turKol);
        connect(m_tur, &QComboBox::currentIndexChanged, this,
                [this](int) { gruplariYukle(); });

        auto *aramaKol = new QVBoxLayout;
        aramaKol->setSpacing(5);
        auto *aet = new QLabel(QString::fromUtf8("ARA"));
        aet->setObjectName("filtreEtiket");
        aramaKol->addWidget(aet);

        m_arama = new QLineEdit;
        m_arama->setObjectName("filtreKutu");
        m_arama->setPlaceholderText(
            QString::fromUtf8("Ana kalem adının bir parçasını yazın"));
        m_arama->setClearButtonEnabled(true);
        m_arama->setMinimumWidth(320);
        aramaKol->addWidget(m_arama);
        bar->addLayout(aramaKol, 1);

        // Her harfte istek atılmıyor.
        m_aramaGecikme = new QTimer(this);
        m_aramaGecikme->setSingleShot(true);
        m_aramaGecikme->setInterval(350);
        connect(m_arama, &QLineEdit::textChanged, this,
                [this] { m_aramaGecikme->start(); });
        connect(m_aramaGecikme, &QTimer::timeout,
                this, &ItemGroupPage::gruplariYukle);

        auto *btnKol = new QVBoxLayout;
        btnKol->setSpacing(5);
        auto *bos = new QLabel(" ");
        bos->setObjectName("filtreEtiket");
        btnKol->addWidget(bos);

        auto *yeniBtn = new QPushButton(QString::fromUtf8("+ Yeni Ana Kalem"));
        yeniBtn->setObjectName("primaryBtn");
        yeniBtn->setCursor(Qt::PointingHandCursor);
        yeniBtn->setToolTip(QString::fromUtf8(
            "Ana kalem tek başına kaydedilmiyor: kategori adı, sayılan bir "
            "şey değil.\nKalem formu açılıyor; kategori ilk asıl kalemle "
            "birlikte doğuyor."));
        connect(yeniBtn, &QPushButton::clicked, this, [this] {
            if (m_sellerId.isEmpty()) return;
            emit yeniAnaKalemIstendi(m_sellerId);
        });
        btnKol->addWidget(yeniBtn);
        bar->addLayout(btnKol);

        lay->addWidget(kart);
        lay->addSpacing(16);
    }

    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setObjectName("grupTablosu");
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->setFocusPolicy(Qt::NoFocus);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->verticalHeader()->setDefaultSectionSize(kSatirYuksekligi);
    m_tablo->setShowGrid(false);
    m_tablo->setAlternatingRowColors(false);
    m_tablo->setWordWrap(false);
    m_tablo->horizontalHeader()->setHighlightSections(false);
    m_tablo->horizontalHeader()->setFixedHeight(42);
    // ÇİFT TIKLAMA da açıyor: satır düğmesini bulmak zorunda olmayan
    // kullanıcı için ikinci bir yol.
    connect(m_tablo, &QTableWidget::itemDoubleClicked, this,
            [this](QTableWidgetItem *it) {
        if (!it) return;
        const QString grupID =
            m_tablo->item(it->row(), KolonAd)->data(Qt::UserRole).toString();
        if (!grupID.isEmpty()) emit anaKalemAcilsin(grupID, m_sellerId);
    });
    lay->addWidget(m_tablo, 1);

    m_bos = new QLabel;
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    lay->addWidget(m_bos, 1);

    m_sayac = new QLabel;
    m_sayac->setObjectName("sayacYazi");
    m_sayac->setContentsMargins(0, 14, 0, 0);
    lay->addWidget(m_sayac);
}

void ItemGroupPage::yenile()
{
    m_api->listCatalogSellers(
        [this, kendim = QPointer<ItemGroupPage>(this)](bool ok, QJsonArray sellers) {
        if (!kendim) return;
        if (!ok) {
            m_bos->setText(QString::fromUtf8(
                "Satıcı listesi alınamadı. Sunucu bağlantısını kontrol edin."));
            m_bos->show();
            m_tablo->hide();
            return;
        }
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

        gruplariYukle();
    });
}

void ItemGroupPage::gruplariYukle()
{
    if (m_sellerId.isEmpty()) {
        m_tablo->setRowCount(0);
        m_tablo->hide();
        m_bos->setText(QString::fromUtf8("Satıcı seçilmedi."));
        m_bos->show();
        return;
    }

    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    const QString arama = m_arama->text().trimmed();
    if (!arama.isEmpty()) q.addQueryItem("search", arama);
    const QString tur = m_tur ? m_tur->currentData().toString() : QString();
    if (!tur.isEmpty()) q.addQueryItem("item_type", tur);
    q.addQueryItem("limit", "100");

    m_api->listCatalogItemGroups("?" + q.toString(QUrl::FullyEncoded),
        [this, kendim = QPointer<ItemGroupPage>(this)](bool ok, QJsonObject data) {
        if (!kendim) return;
        if (!ok) {
            m_tablo->setRowCount(0);
            m_tablo->hide();
            m_bos->setText(QString::fromUtf8("Ana kalemler alınamadı."));
            m_bos->show();
            return;
        }
        tabloyuDoldur(data["groups"].toArray());
        m_sayac->setText(QString::fromUtf8("%1 ana kalem")
                             .arg(data["page"].toObject()["total"].toInt()));
    });
}

void ItemGroupPage::tabloyuDoldur(const QJsonArray &groups)
{
    m_tablo->setRowCount(0);

    if (groups.isEmpty()) {
        m_tablo->hide();
        m_bos->setText(m_arama->text().trimmed().isEmpty()
                       ? QString::fromUtf8(
                             "Henüz ana kalem yok. Kalem eklerken Ana Kalem "
                             "Adı yazdığınızda kendiliğinden açılıyor.")
                       : QString::fromUtf8("Aramaya uyan ana kalem yok."));
        m_bos->show();
        return;
    }
    m_bos->hide();
    m_tablo->show();

    QStringList basliklar = {
        QString::fromUtf8("ANA KALEM"),
        QString::fromUtf8("KALEM SAYISI"),
        QString::fromUtf8("TOPLAM"),
        QString(),
    };
    m_tablo->setColumnCount(basliklar.size());
    m_tablo->setHorizontalHeaderLabels(basliklar);

    // ANA KALEM BAŞLIĞI SOLDA. Veri solda duruyordu ama başlık kolonun
    // ortasındaydı; kolon geniş olduğu için ikisi arasında yarım ekran
    // boşluk kalıyor ve başlığın hangi sütuna ait olduğu okunmuyordu.
    if (auto *h = m_tablo->horizontalHeaderItem(KolonAd)) {
        h->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    }

    auto *bas = m_tablo->horizontalHeader();
    bas->setStretchLastSection(false);
    // Ad SOLDA ve geri kalan yeri o alıyor: kullanıcı satırı adından
    // tanıyor, sayılar sağda hizalı duruyor.
    bas->setSectionResizeMode(KolonAd, QHeaderView::Stretch);
    bas->setSectionResizeMode(KolonKalem, QHeaderView::ResizeToContents);
    bas->setSectionResizeMode(KolonToplam, QHeaderView::ResizeToContents);
    bas->setSectionResizeMode(KolonIslem, QHeaderView::Fixed);
    m_tablo->setColumnWidth(KolonIslem, 190);

    QFont kalin;
    bool kalinKuruldu = false;

    for (const auto &v : groups) {
        const auto g = v.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        const QString grupID = g["id"].toString();
        const QString grupAd = g["name"].toString();

        auto *ad = new QTableWidgetItem(grupAd);
        if (!kalinKuruldu) {
            kalin = ad->font();
            kalin.setWeight(QFont::DemiBold);
            kalinKuruldu = true;
        }
        ad->setFont(kalin);
        // Ad SOLA YASLI: metin sola, sayı sağa — gözün aradığı yer orası.
        ad->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
        ad->setData(Qt::UserRole, grupID);
        m_tablo->setItem(row, KolonAd, ad);

        const int kalemSayisi = g["item_count"].toInt();
        auto *sayi = new QTableWidgetItem(QString::number(kalemSayisi));
        sayi->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);
        m_tablo->setItem(row, KolonKalem, sayi);

        // Toplam BOŞ GELEBİLİR: altındaki hiçbir kalemde toplam formülü
        // kurulmamışsa toplam bilinmiyor. "0" yazmak "bu kategoride hiç
        // yok" demek olurdu ve o yalan olurdu.
        const QString toplam = g["total"].toString();
        auto *tp = new QTableWidgetItem(
            toplam.isEmpty() ? QString::fromUtf8("—") : toplam);
        tp->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);
        if (toplam.isEmpty()) {
            tp->setForeground(QColor("#CBD5E1"));
            tp->setToolTip(QString::fromUtf8(
                "Bu kategorideki kalemlerde \"Ana Kalem Cinsinden Toplam "
                "Miktar\" formülü kurulmamış."));
        } else {
            tp->setFont(kalin);
        }
        m_tablo->setItem(row, KolonToplam, tp);

        // İŞLEM HÜCRESİ: düğmeler satırın içinde. Sağ tık menüsü ya da
        // seçip üstteki düğmeye basmak, kullanıcının önce keşfetmesi
        // gereken bir yol olurdu.
        auto *islemKabi = new QWidget;
        auto *islemLay = new QHBoxLayout(islemKabi);
        islemLay->setContentsMargins(8, 0, 10, 0);
        islemLay->setSpacing(8);
        islemLay->addStretch();

        auto *guncelle = new QPushButton(QString::fromUtf8("Güncelle"));
        guncelle->setObjectName("satirGuncelle");
        guncelle->setCursor(Qt::PointingHandCursor);
        guncelle->setFixedHeight(kSatirDugmeYuksekligi);
        connect(guncelle, &QPushButton::clicked, this, [this, grupID] {
            emit anaKalemAcilsin(grupID, m_sellerId);
        });
        islemLay->addWidget(guncelle);

        auto *sil = new QPushButton(QString::fromUtf8("Sil"));
        sil->setObjectName("satirSil");
        sil->setCursor(Qt::PointingHandCursor);
        sil->setFixedHeight(kSatirDugmeYuksekligi);
        connect(sil, &QPushButton::clicked, this,
                [this, grupID, grupAd, kalemSayisi] {
            silmeyiSor(grupID, grupAd, kalemSayisi);
        });
        islemLay->addWidget(sil);

        m_tablo->setCellWidget(row, KolonIslem, islemKabi);
    }
}

void ItemGroupPage::silmeyiSor(const QString &grupID, const QString &ad,
                               int kalemSayisi)
{
    // UYARI NE OLACAĞINI SÖYLÜYOR, soyut bir "emin misiniz" sormuyor.
    // Kullanıcının bilmesi gereken şey kalemlerinin SİLİNMEYECEĞİ:
    // kategori bir ad, kalemler ise stok taşıyor.
    QString aciklama;
    if (kalemSayisi > 0) {
        aciklama = QString::fromUtf8(
            "Bu ana kaleme bağlı %1 asıl kalem var. Kalemler SİLİNMEYECEK; "
            "kategorisiz kalacak ve Asıl Kalemler listesinde durmaya devam "
            "edecek — sonra yeni bir ana kaleme alabilirsin.\n\n"
            "Bu ana kalemi reçetesinde kullanan satırlar da silinecek.\n\n"
            "Tavsiye edilmez.").arg(kalemSayisi);
    } else {
        aciklama = QString::fromUtf8(
            "Bu ana kalemin altında kalem yok; silmek bir şeyi "
            "kaybettirmiyor.");
    }

    if (!onayKutusu(this, QString::fromUtf8("Ana kalemi sil"),
                    QString::fromUtf8("\"%1\" silinsin mi?").arg(ad),
                    aciklama, QString::fromUtf8("Evet, sil"))) {
        return;
    }

    m_api->deleteCatalogItemGroup(grupID, m_sellerId,
        [this, ad, kendim = QPointer<ItemGroupPage>(this)](
            bool ok, int kategorisiz, QString hata) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Ana kalem silinemedi"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Ana kalem silinemedi.")
                            : hata);
            return;
        }
        // Kategorisiz kalan kalem sayısı SÖYLENMEK ZORUNDA: kullanıcı
        // kalemlerinin de silindiğini sanabilir. Satırın kaybolması bunu
        // anlatmıyor, o yüzden burada pencere açılıyor.
        if (kategorisiz > 0) {
            uyariKutusu(this, QString::fromUtf8("Ana kalem silindi"),
                QString::fromUtf8(
                    "\"%1\" silindi. %2 kalem kategorisiz kaldı; Asıl "
                    "Kalemler listesinde duruyorlar ve yeni bir ana kaleme "
                    "alınabilirler.").arg(ad).arg(kategorisiz));
        }
        gruplariYukle();
    });
}
