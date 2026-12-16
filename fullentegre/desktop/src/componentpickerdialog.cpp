// ROL:     DRIVING ADAPTER
//          Bileşen seçme penceresinin uygulaması.
// KALIP:   -

#include "componentpickerdialog.h"
#include "apiclient.h"

#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QLabel>
#include <QLineEdit>
#include <QPointer>
#include <QPushButton>
#include <QTimer>
#include <QTreeWidget>
#include <QVBoxLayout>

namespace {

// Kolonlar. Kategori satırında stok kodu, barkod ve birim BOŞ: kategori
// sayılan bir şey değil, altındaki kalemlerin başlığı.
enum Kolon {
    KolonAd      = 0,
    KolonStok    = 1,
    KolonBarkod  = 2,
    KolonBirim   = 3,
    KolonEldeki  = 4,
    KolonSayisi  = 5,
};

// Ağaç satırının taşıdığı veri.
const int RolTur = Qt::UserRole;      // "group" ya da "item"
const int RolID  = Qt::UserRole + 1;
const int RolAd  = Qt::UserRole + 2;
const int RolBirim = Qt::UserRole + 3;

// pencereStili, bütün görünüm kuralları tek çağrıda.
QString pencereStili()
{
    return QStringLiteral(R"(
        QDialog { background:#FFFFFF; }

        #baslik   { color:#0F172A; font-size:15px; font-weight:800; }
        #aciklama { color:#64748B; font-size:12px; }
        #listeBos { color:#94A3B8; font-size:13px; padding:30px; }

        QLineEdit {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:8px 10px; font-size:13px;
        }
        QLineEdit:focus { border:1px solid #0EA5E9; }

        QTreeWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:10px; font-size:13px; outline:none;
        }
        /* Satırın tıklanabilir olduğu GÖRÜNMEK zorunda: fare üstüne
           gelince zemin değişiyor, seçilince mavi kalıyor. Kullanıcı
           hangi satırın seçili olduğunu "Seç"e basmadan önce görüyor. */
        QTreeWidget::item { padding:7px 6px; border:none;
                            border-bottom:1px solid #F1F5F9; color:#0F172A; }
        QTreeWidget::item:hover    { background:#F1F5F9; }
        QTreeWidget::item:selected { background:#E0F2FE; color:#0369A1; }
        QHeaderView::section {
            background:#F8FAFC; border:none;
            border-bottom:1px solid #E2E8F0;
            padding:9px 8px; font-size:11px; font-weight:800;
            letter-spacing:0.4px; color:#64748B;
        }

        QPushButton#vazgecBtn {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#secBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:8px; padding:9px 24px;
            font-size:13px; font-weight:800;
        }
        QPushButton#secBtn:disabled { background:#CBD5E1; }
    )");
}

} // namespace

ComponentPickerDialog::ComponentPickerDialog(ApiClient *api,
                                             const QString &sellerId,
                                             const QString &haricTutulan,
                                             QWidget *parent)
    : QDialog(parent), m_api(api), m_sellerId(sellerId),
      m_haricTutulan(haricTutulan)
{
    araYuzuKur();
    agaciYukle();
}

void ComponentPickerDialog::araYuzuKur()
{
    setWindowTitle(QString::fromUtf8("Bileşen Seç"));
    setModal(true);
    setMinimumSize(760, 520);
    setStyleSheet(pencereStili());

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(22, 20, 22, 16);
    kok->setSpacing(12);

    auto *bas = new QLabel(QString::fromUtf8("Bileşen seç"));
    bas->setObjectName("baslik");
    kok->addWidget(bas);

    auto *ack = new QLabel(QString::fromUtf8(
        "ANA KALEM seçersen tüketim o kategorinin TOPLAMINDAN düşer: ilk "
        "alınan marka önce tükenir, bitince sıradakine geçilir. Miktarı "
        "ana kalem biriminden yazarsın.\n"
        "ASIL KALEM seçersen yalnız o markadan, kendi biriminden düşer.\n"
        "Ana kalem satırına tıkla, altındakiler açılsın. Satırı seçip "
        "\"Seç\"e bas ya da çift tıkla."));
    ack->setObjectName("aciklama");
    ack->setWordWrap(true);
    kok->addWidget(ack);

    m_arama = new QLineEdit;
    m_arama->setPlaceholderText(QString::fromUtf8("Ana kalem adı ile ara"));
    kok->addWidget(m_arama);

    m_aramaGecikme = new QTimer(this);
    m_aramaGecikme->setSingleShot(true);
    m_aramaGecikme->setInterval(350);
    connect(m_arama, &QLineEdit::textChanged, this,
            [this] { m_aramaGecikme->start(); });
    connect(m_aramaGecikme, &QTimer::timeout,
            this, &ComponentPickerDialog::agaciYukle);

    m_agac = new QTreeWidget;
    m_agac->setColumnCount(KolonSayisi);
    m_agac->setHeaderLabels({
        QString::fromUtf8("AD"), QString::fromUtf8("STOK KODU"),
        QString::fromUtf8("BARKOD"), QString::fromUtf8("BİRİM"),
        QString::fromUtf8("MEVCUT STOK"),
    });
    // Satırın tıklanabilir olduğu imleçten de anlaşılıyor.
    m_agac->setCursor(Qt::PointingHandCursor);
    m_agac->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_agac->setSelectionMode(QAbstractItemView::SingleSelection);
    m_agac->setRootIsDecorated(true);
    m_agac->setUniformRowHeights(true);
    m_agac->header()->setStretchLastSection(false);
    m_agac->header()->setSectionResizeMode(KolonAd, QHeaderView::Stretch);
    for (int i = 1; i < KolonSayisi; ++i)
        m_agac->header()->setSectionResizeMode(i, QHeaderView::ResizeToContents);
    kok->addWidget(m_agac, 1);

    m_bos = new QLabel;
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    kok->addWidget(m_bos, 1);

    connect(m_agac, &QTreeWidget::itemSelectionChanged, this, [this] {
        const auto secili = m_agac->selectedItems();
        m_secBtn->setEnabled(!secili.isEmpty());
    });
    // ANA KALEM SATIRINA TIKLAMAK ALTINI AÇIYOR.
    //
    // Kullanıcı yandaki küçük üçgeni bulmak zorunda değil: satırın
    // kendisi de açıyor. Asıl kalem satırında tıklamak yalnız seçiyor —
    // onun altı yok.
    connect(m_agac, &QTreeWidget::itemClicked, this,
            [](QTreeWidgetItem *it, int) {
        if (it->childCount() > 0) it->setExpanded(!it->isExpanded());
    });

    // Çift tıklamak doğrudan seçip pencereyi kapatıyor. Tek tıklama +
    // "Seç" düğmesi de aynı işi yapıyor: kullanıcı çift tıklamayı
    // bilmek zorunda değil.
    connect(m_agac, &QTreeWidget::itemDoubleClicked, this,
            [this](QTreeWidgetItem *, int) { secimiOnayla(); });

    auto *alt = new QHBoxLayout;
    alt->addStretch();
    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("vazgecBtn");
    vazgec->setCursor(Qt::PointingHandCursor);
    connect(vazgec, &QPushButton::clicked, this, &QDialog::reject);
    alt->addWidget(vazgec);

    m_secBtn = new QPushButton(QString::fromUtf8("Seç"));
    m_secBtn->setObjectName("secBtn");
    m_secBtn->setCursor(Qt::PointingHandCursor);
    m_secBtn->setEnabled(false);
    connect(m_secBtn, &QPushButton::clicked,
            this, &ComponentPickerDialog::secimiOnayla);
    alt->addWidget(m_secBtn);
    kok->addLayout(alt);
}

void ComponentPickerDialog::agaciYukle()
{
    if (m_sellerId.isEmpty()) {
        m_agac->hide();
        m_bos->setText(QString::fromUtf8("Satıcı seçilmedi."));
        m_bos->show();
        return;
    }

    m_api->listCatalogItemTree(m_sellerId, m_haricTutulan,
        [this, kendim = QPointer<ComponentPickerDialog>(this)](
            bool ok, QJsonObject yanit) {
        // Pencere kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_agac->hide();
            m_bos->setText(QString::fromUtf8("Kalem listesi alınamadı."));
            m_bos->show();
            return;
        }
        agaciDoldur(yanit);
    });
}

void ComponentPickerDialog::agaciDoldur(const QJsonObject &yanit)
{
    m_agac->clear();

    const QJsonArray gruplar = yanit["groups"].toArray();
    if (gruplar.isEmpty()) {
        m_agac->hide();
        m_bos->setText(m_arama->text().trimmed().isEmpty()
            ? QString::fromUtf8("Henüz kalem yok.")
            : QString::fromUtf8("Aramaya uyan ana kalem yok."));
        m_bos->show();
        return;
    }
    m_bos->hide();
    m_agac->show();

    QFont kalin = m_agac->font();
    kalin.setWeight(QFont::DemiBold);

    for (const auto &gv : gruplar) {
        const auto g = gv.toObject();

        auto *ust = new QTreeWidgetItem(m_agac);
        ust->setText(KolonAd, g["name"].toString());
        ust->setFont(KolonAd, kalin);
        // Kategorinin stok kodu, barkodu ve birimi YOK. Kolonlar boş
        // kalıyor: uydurulmuş bir kod, olmayan koddan kötü.
        // Toplam BOŞ GELEBİLİR: hiçbir kaleminde toplam formülü
        // kurulmamış. O kategoriden tüketim yapılamıyor ve bunun satırda
        // görünmesi gerekiyor.
        const QString toplam = g["balance"].toString();
        ust->setText(KolonEldeki, toplam.isEmpty()
            ? QString::fromUtf8("— formül yok") : toplam);
        if (toplam.isEmpty()) ust->setForeground(KolonEldeki, QColor("#B91C1C"));
        ust->setTextAlignment(KolonEldeki, Qt::AlignRight | Qt::AlignVCenter);
        ust->setData(0, RolTur, QStringLiteral("group"));
        ust->setData(0, RolID, g["id"].toString());
        ust->setData(0, RolAd, g["name"].toString());
        ust->setToolTip(KolonAd, QString::fromUtf8(
            "Bunu seçersen tüketim kategorinin TOPLAMINDAN düşer: ilk "
            "alınan marka önce tükenir, bitince sıradakine geçilir.\n\n"
            "Mevcut stok sütunundaki sayı ana kalem birimindedir: "
            "kalemlerin \"Ana Kalem Cinsinden Toplam Miktar\" "
            "sonuçlarının toplamı."));
        ust->setToolTip(KolonEldeki, ust->toolTip(KolonAd));

        for (const auto &kv : g["items"].toArray()) {
            const auto k = kv.toObject();
            auto *alt = new QTreeWidgetItem(ust);
            alt->setText(KolonAd, k["name"].toString());
            alt->setText(KolonStok, k["stock_code"].toString());
            alt->setText(KolonBarkod, k["barcode"].toString());
            alt->setText(KolonBirim, k["unit_name"].toString());
            // MEVCUT STOK kolonu ANA KALEM CİNSİNDEN: satırların toplamı
            // üstteki kategori sayısını veriyor. Kendi bakiyesi ipucunda.
            const QString toplamAK = k["balance"].toString();
            alt->setText(KolonEldeki, toplamAK.isEmpty()
                ? QString::fromUtf8("— formül yok") : toplamAK);
            if (toplamAK.isEmpty())
                alt->setForeground(KolonEldeki, QColor("#B91C1C"));
            alt->setTextAlignment(KolonEldeki,
                                  Qt::AlignRight | Qt::AlignVCenter);
            alt->setToolTip(KolonEldeki, QString::fromUtf8(
                "Ana kalem cinsinden: ") + (toplamAK.isEmpty()
                    ? QString::fromUtf8("hesaplanamıyor") : toplamAK) +
                QString::fromUtf8("\nKendi defterinde: ") +
                k["own_balance"].toString() + " " +
                k["unit_name"].toString() +
                QString::fromUtf8("\n\nBu kalemi seçersen tüketim kendi "
                                  "biriminden düşer."));
            alt->setData(0, RolTur, QStringLiteral("item"));
            alt->setData(0, RolID, k["id"].toString());
            alt->setData(0, RolAd, k["name"].toString());
            alt->setData(0, RolBirim, k["unit_name"].toString());
        }
    }

    // Arama yapıldıysa ağaç açık geliyor: kullanıcı aradığı şeyi bir
    // tıklama daha yapmadan görmek istiyor.
    if (!m_arama->text().trimmed().isEmpty()) m_agac->expandAll();
}

void ComponentPickerDialog::secimiOnayla()
{
    const auto secili = m_agac->selectedItems();
    if (secili.isEmpty()) return;

    QTreeWidgetItem *it = secili.first();
    QJsonObject out;
    out["kind"]      = it->data(0, RolTur).toString();
    out["id"]        = it->data(0, RolID).toString();
    out["name"]      = it->data(0, RolAd).toString();
    out["unit_name"] = it->data(0, RolBirim).toString();

    m_secilen = out;
    accept();
}

QJsonObject ComponentPickerDialog::sec(ApiClient *api, const QString &sellerId,
                                       const QString &haricTutulan,
                                       QWidget *parent)
{
    ComponentPickerDialog d(api, sellerId, haricTutulan, parent);
    if (d.exec() != QDialog::Accepted) return {};
    return d.secilen();
}
