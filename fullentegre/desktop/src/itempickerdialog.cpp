// ROL:     DRIVING ADAPTER
//          Kalem seçme penceresinin uygulaması.
// KALIP:   -

#include "itempickerdialog.h"
#include "apiclient.h"
#include "theme.h"

#include <QPointer>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QPushButton>
#include <QTableWidget>
#include <QTimer>
#include <QUrlQuery>
#include <QJsonDocument>
#include <QColor>
#include <QFont>
#include <QVBoxLayout>

namespace {

enum Kolon {
    KolonAd = 0,
    KolonStokKodu,
    KolonBarkod,
    KolonBirim,
    KolonBakiye,
    KolonSayisi,
};

} // namespace

ItemPickerDialog::ItemPickerDialog(ApiClient *api, const QString &sellerId,
                                   const QString &haricTutulan,
                                   QWidget *parent)
    : QDialog(parent), m_api(api), m_sellerId(sellerId),
      m_haricTutulan(haricTutulan)
{
    araYuzuKur();
    kalemleriYukle();
}

QJsonObject ItemPickerDialog::sec(ApiClient *api, const QString &sellerId,
                                  const QString &haricTutulan,
                                  QWidget *parent)
{
    ItemPickerDialog d(api, sellerId, haricTutulan, parent);
    if (d.exec() != QDialog::Accepted) return {};
    return d.secilen();
}

void ItemPickerDialog::araYuzuKur()
{
    setWindowTitle(QString::fromUtf8("Kalem Seç"));
    setMinimumSize(820, 600);
    setStyleSheet(Theme::contentStyle() +
        "QDialog { background:#FFFFFF; }");

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(24, 20, 24, 18);
    kok->setSpacing(10);

    // ── Başlık ──
    auto *baslik = new QLabel(QString::fromUtf8("Var Olan Kalem Seç"));
    baslik->setStyleSheet("color:#000000; font-size:17px; font-weight:800;");
    kok->addWidget(baslik);

    auto *alt = new QLabel(QString::fromUtf8(
        "Bileşen elle yazılamıyor — birimi seçtiğin kalemden geliyor."));
    alt->setStyleSheet("color:#6B7280; font-size:12px;");
    kok->addWidget(alt);

    // ── Arama kutusu ──
    //
    // Küçük ve sola yaslı. Ekranın ortasında büyük bir kutu, asıl işin
    // arama olduğunu söylüyordu; oysa asıl iş listeden SEÇMEK. Arama
    // listeyi daraltan bir araç, ekranın konusu değil.
    auto *aramaKap = new QWidget;
    aramaKap->setObjectName("aramaKap");
    aramaKap->setAttribute(Qt::WA_StyledBackground, true);
    aramaKap->setFixedHeight(34);
    aramaKap->setMaximumWidth(360);
    aramaKap->setStyleSheet(
        "QWidget#aramaKap { background:#FFFFFF; border:1px solid #D1D5DB;"
        " border-radius:7px; }");
    auto *aLay = new QHBoxLayout(aramaKap);
    aLay->setContentsMargins(10, 0, 8, 0);
    aLay->setSpacing(7);

    auto *buyutec = new QLabel(QString::fromUtf8("\xF0\x9F\x94\x8D"));
    buyutec->setStyleSheet("font-size:12px;");
    aLay->addWidget(buyutec);

    m_arama = new QLineEdit;
    m_arama->setPlaceholderText(QString::fromUtf8("Ad, stok kodu ya da barkod"));
    m_arama->setStyleSheet(
        "QLineEdit { border:none; background:transparent; font-size:13px;"
        " color:#111827; padding:0; }");
    m_arama->setClearButtonEnabled(true);
    aLay->addWidget(m_arama, 1);

    auto *aramaSatir = new QHBoxLayout;
    aramaSatir->addWidget(aramaKap);
    aramaSatir->addStretch();
    kok->addLayout(aramaSatir);

    // Yazdıkça aranıyor, ama her harfte değil. Gecikme olmasaydı "granül"
    // yazarken altı istek giderdi ve sonuncusu ilk dönmediğinde liste
    // yanlış sonucu gösterirdi.
    m_aramaGecikme = new QTimer(this);
    m_aramaGecikme->setSingleShot(true);
    m_aramaGecikme->setInterval(300);
    connect(m_aramaGecikme, &QTimer::timeout, this,
            &ItemPickerDialog::kalemleriYukle);
    connect(m_arama, &QLineEdit::textChanged, this, [this] {
        // Arama değişince ilk sayfaya dönülüyor: üçüncü sayfadayken yeni
        // arama yapılsa sonuç bir sayfaya sığar ve ekran boş görünürdü.
        m_offset = 0;
        m_aramaGecikme->start();
    });

    // ── "Kalemler" başlığı ve sayaç ──
    auto *listeBasligi = new QHBoxLayout;
    listeBasligi->setContentsMargins(0, 6, 0, 0);

    auto *lb = new QLabel(QString::fromUtf8("Kalemler"));
    lb->setStyleSheet("color:#000000; font-size:13px; font-weight:800;");
    listeBasligi->addWidget(lb);

    // Sayaç başlığın yanında: kaç kalem arasından seçildiği, listenin
    // kendisine bakmadan okunuyor.
    m_sayac = new QLabel;
    m_sayac->setStyleSheet("color:#6B7280; font-size:12px;");
    listeBasligi->addSpacing(10);
    listeBasligi->addWidget(m_sayac);
    listeBasligi->addStretch();
    kok->addLayout(listeBasligi);

    // ── Liste ──
    //
    // Tablo ve "kalem yok" yazısı AYNI kabın içinde duruyor ve esneyen
    // kap bu. Ayrı dursalardı tablo gizlendiğinde boşluk ekrana dağılır,
    // yazı ortada asılı kalırdı.
    auto *listeKap = new QWidget;
    auto *lkLay = new QVBoxLayout(listeKap);
    lkLay->setContentsMargins(0, 0, 0, 0);
    lkLay->setSpacing(0);

    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("Kalem adı"),
        QString::fromUtf8("Stok kodu"),
        QString::fromUtf8("Barkod"),
        QString::fromUtf8("Birim"),
        QString::fromUtf8("Eldeki"),
    });
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->setShowGrid(false);
    m_tablo->setAlternatingRowColors(true);
    m_tablo->verticalHeader()->setDefaultSectionSize(32);
    m_tablo->horizontalHeader()->setStretchLastSection(false);
    m_tablo->horizontalHeader()->setSectionResizeMode(
        KolonAd, QHeaderView::Stretch);
    for (int k = KolonStokKodu; k < KolonSayisi; ++k) {
        m_tablo->horizontalHeader()->setSectionResizeMode(
            k, QHeaderView::ResizeToContents);
    }
    m_tablo->setStyleSheet(
        "QTableWidget { border:1px solid #E5E7EB; border-radius:8px;"
        " background:#FFFFFF; font-size:13px; color:#111827; }"
        "QTableWidget::item { padding:5px 10px; }"
        "QTableWidget::item:selected { background:#E0ECFF; color:#000000; }"
        "QHeaderView::section { background:#F9FAFB; color:#374151;"
        " font-weight:700; font-size:11px; border:none;"
        " border-bottom:1px solid #E5E7EB; padding:7px 10px; }");
    lkLay->addWidget(m_tablo, 1);

    m_bos = new QLabel;
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->setWordWrap(true);
    m_bos->setStyleSheet(
        "color:#9CA3AF; font-size:13px; border:1px solid #E5E7EB;"
        "border-radius:8px; background:#FAFAFA; padding:28px 16px;");
    m_bos->hide();
    lkLay->addWidget(m_bos, 1);

    kok->addWidget(listeKap, 1);

    // Çift tıklama seçip kapatıyor: listeden seçmenin en kısa yolu.
    connect(m_tablo, &QTableWidget::itemDoubleClicked, this,
            [this](QTableWidgetItem *) { secimiOnayla(); });
    connect(m_tablo, &QTableWidget::itemSelectionChanged, this, [this] {
        m_secBtn->setEnabled(!m_tablo->selectedItems().isEmpty());
    });

    // ── Alt satır: sayfalama solda, düğmeler sağda ──
    auto *altSatir = new QHBoxLayout;
    altSatir->setSpacing(6);

    m_sayfaLayout = new QHBoxLayout;
    m_sayfaLayout->setSpacing(4);
    altSatir->addLayout(m_sayfaLayout);
    altSatir->addStretch();

    auto *iptal = new QPushButton(QString::fromUtf8("İptal"));
    iptal->setObjectName("secondaryBtn");
    connect(iptal, &QPushButton::clicked, this, &QDialog::reject);
    altSatir->addWidget(iptal);

    m_secBtn = new QPushButton(QString::fromUtf8("Seç"));
    m_secBtn->setObjectName("primaryBtn");
    m_secBtn->setDefault(true);
    m_secBtn->setEnabled(false);
    connect(m_secBtn, &QPushButton::clicked, this,
            &ItemPickerDialog::secimiOnayla);
    altSatir->addWidget(m_secBtn);
    kok->addLayout(altSatir);
}

QString ItemPickerDialog::sorguKur() const
{
    QUrlQuery q;
    q.addQueryItem("seller_id", m_sellerId);
    const QString arama = m_arama->text().trimmed();
    if (!arama.isEmpty()) q.addQueryItem("search", arama);
    q.addQueryItem("limit", QString::number(kSayfaBoyu));
    q.addQueryItem("offset", QString::number(m_offset));
    return "?" + q.toString(QUrl::FullyEncoded);
}

void ItemPickerDialog::kalemleriYukle()
{
    if (m_sellerId.isEmpty()) {
        m_tablo->hide();
        m_bos->setText(QString::fromUtf8("Satıcı seçilmedi."));
        m_bos->show();
        return;
    }

    m_api->listCatalogItems(sorguKur(), [this, kendim = QPointer<ItemPickerDialog>(this)](bool ok, QJsonObject data) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_tablo->setRowCount(0);
            m_tablo->hide();
            m_toplam = 0;
            m_bos->setText(QString::fromUtf8("Kalemler alınamadı."));
            m_bos->show();
            sayfalamayiKur();
            return;
        }
        m_toplam = data["page"].toObject()["total"].toInt();
        tabloyuDoldur(data["items"].toArray());
        sayfalamayiKur();
    });
}

void ItemPickerDialog::tabloyuDoldur(const QJsonArray &items)
{
    m_tablo->setRowCount(0);
    m_secBtn->setEnabled(false);

    if (items.isEmpty()) {
        m_tablo->hide();
        m_bos->setText(m_arama->text().trimmed().isEmpty()
            ? QString::fromUtf8(
                  "Bu satıcıda henüz kalem yok. \"+ Yeni Kalem\" ile aç.")
            : QString::fromUtf8(
                  "Eşleşen kalem yok. \"+ Yeni Kalem\" ile açabilirsin."));
        m_bos->show();
        return;
    }
    m_bos->hide();
    m_tablo->show();

    for (const auto &v : items) {
        const auto it = v.toObject();

        // Kalemin kendisi listede görünmüyor: kendi reçetesine giremez.
        if (!m_haricTutulan.isEmpty() &&
            it["id"].toString() == m_haricTutulan) {
            continue;
        }

        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        auto hucre = [&](int kolon, const QString &metin) {
            auto *h = new QTableWidgetItem(metin);
            m_tablo->setItem(row, kolon, h);
            return h;
        };

        // Satırın tamamı ilk hücrede taşınıyor: seçilince kalemin birimi
        // ve adı satıra yerleşmek zorunda, ikinci bir istek atılmıyor.
        auto *adHucre = hucre(KolonAd, it["name"].toString());
        adHucre->setData(Qt::UserRole,
                         QString::fromUtf8(QJsonDocument(it).toJson(
                             QJsonDocument::Compact)));

        hucre(KolonStokKodu, it["stock_code"].toString());
        hucre(KolonBarkod, it["barcode"].toString());
        hucre(KolonBirim, it["unit_name"].toString());

        auto *bakiye = hucre(KolonBakiye, it["balance"].toString());
        bakiye->setTextAlignment(Qt::AlignRight | Qt::AlignVCenter);

        // Eksi bakiye kırmızı: girilmemiş bir giriş hareketinin işareti.
        if (it["balance"].toString().startsWith('-')) {
            bakiye->setForeground(QColor("#B91C1C"));
            QFont f = bakiye->font();
            f.setBold(true);
            bakiye->setFont(f);
        }
    }
}

void ItemPickerDialog::sayfalamayiKur()
{
    // Önceki sayfa düğmeleri siliniyor; toplam değişince sayıları da
    // değişiyor.
    while (QLayoutItem *eski = m_sayfaLayout->takeAt(0)) {
        if (eski->widget()) eski->widget()->deleteLater();
        delete eski;
    }

    const int sayfaSayisi = m_toplam <= 0
        ? 0 : (m_toplam + kSayfaBoyu - 1) / kSayfaBoyu;
    const int suAnki = m_offset / kSayfaBoyu;

    // Sayaç "Kalemler" başlığının yanında duruyor; sıfırken boş kalıyor,
    // çünkü listenin yerindeki kutu durumu zaten anlatıyor.
    m_sayac->setText(m_toplam == 0
        ? QString()
        : QString::fromUtf8("%1 kalem").arg(m_toplam));

    // Tek sayfa varsa sayfa düğmesi çizilmiyor: tıklanacak bir şey yok.
    if (sayfaSayisi <= 1) return;

    auto sayfaDugmesi = [this, suAnki](int sayfa) {
        auto *b = new QPushButton(QString::number(sayfa + 1));
        b->setFixedSize(30, 28);
        b->setCursor(Qt::PointingHandCursor);
        const bool aktif = sayfa == suAnki;
        b->setStyleSheet(aktif
            ? "QPushButton { background:#111827; color:#FFFFFF;"
              " border:none; border-radius:6px; font-weight:700;"
              " font-size:12px; }"
            : "QPushButton { background:#FFFFFF; color:#374151;"
              " border:1px solid #E5E7EB; border-radius:6px;"
              " font-size:12px; }"
              "QPushButton:hover { background:#F3F4F6; }");
        connect(b, &QPushButton::clicked, this, [this, sayfa] {
            m_offset = sayfa * kSayfaBoyu;
            kalemleriYukle();
        });
        m_sayfaLayout->addWidget(b);
    };

    // Çok sayfa varsa hepsi çizilmiyor: su anki sayfanın iki komşusu,
    // ilk ve son sayfa, arada "…". Yüz sayfalık bir şerit tıklanamaz.
    const int pencere = 2;
    int oncekiCizilen = -1;
    for (int s = 0; s < sayfaSayisi; ++s) {
        const bool cizilsin = s == 0 || s == sayfaSayisi - 1 ||
                              qAbs(s - suAnki) <= pencere;
        if (!cizilsin) continue;
        if (oncekiCizilen >= 0 && s - oncekiCizilen > 1) {
            auto *nokta = new QLabel(QString::fromUtf8("…"));
            nokta->setStyleSheet("color:#9CA3AF; font-size:13px;");
            m_sayfaLayout->addWidget(nokta);
        }
        sayfaDugmesi(s);
        oncekiCizilen = s;
    }
}

void ItemPickerDialog::secimiOnayla()
{
    const auto secili = m_tablo->selectedItems();
    if (secili.isEmpty()) return;

    const int row = secili.first()->row();
    auto *adHucre = m_tablo->item(row, KolonAd);
    if (!adHucre) return;

    const QByteArray ham = adHucre->data(Qt::UserRole).toString().toUtf8();
    m_secilen = QJsonDocument::fromJson(ham).object();
    if (m_secilen.isEmpty()) return;

    accept();
}
