// ROL:     DRIVING ADAPTER
//          marketplacecategorydialog.h'deki pencerenin gövdesi.
// KALIP:   -

#include "marketplacecategorydialog.h"

#include <QDateTime>
#include <QDialogButtonBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QLabel>
#include <QListWidget>
#include <QPushButton>
#include <QStackedWidget>
#include <QTableWidget>
#include <QVBoxLayout>

namespace {

// zamanYazisi, ISO zamanı okunur hâle çevirir. Boşsa boş döner.
QString zamanYazisi(const QString &iso)
{
    if (iso.isEmpty()) return QString();
    const QDateTime an = QDateTime::fromString(iso, Qt::ISODate);
    if (!an.isValid()) return iso;
    return an.toLocalTime().toString(QString::fromUtf8("d MMMM yyyy, HH:mm"));
}

// degisimAdi, değişim türünü kullanıcının diline çevirir.
QString degisimAdi(const QString &kind)
{
    if (kind == QLatin1String("added"))   return QString::fromUtf8("eklendi");
    if (kind == QLatin1String("removed")) return QString::fromUtf8("silindi");
    if (kind == QLatin1String("renamed")) return QString::fromUtf8("adı değişti");
    return kind;
}

} // namespace

MarketplaceCategoryDialog::MarketplaceCategoryDialog(const QJsonObject &rapor,
                                                     QWidget *parent)
    : QDialog(parent)
{
    setWindowTitle(QString::fromUtf8("Pazaryeri Kategori Bildirimi"));
    setModal(true);
    // BÜYÜK PENCERE: dört sekme ve her birinde tablo var; küçük pencerede
    // tablo iki satır gösterip kaydırmaya zorluyordu.
    resize(1040, 640);

    setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }
        #bildirimBaslik { color:#0F172A; font-size:17px; font-weight:800; }
        #bildirimAltYazi { color:#64748B; font-size:12px; }
        #eslestirmeUyarisi {
            background:#FFFBEB; color:#92400E;
            border:1px solid #FDE68A; border-radius:10px;
            padding:12px 14px; font-size:13px; font-weight:600;
        }
        QListWidget#pazaryeriMenusu {
            background:#F8FAFC; border:1px solid #E6EAEF;
            border-radius:12px; padding:6px; font-size:13px;
        }
        QListWidget#pazaryeriMenusu::item {
            padding:10px 12px; border-radius:8px; color:#334155;
        }
        QListWidget#pazaryeriMenusu::item:selected {
            background:#0EA5E9; color:#FFFFFF; font-weight:700;
        }
        #sekmeOzeti { color:#475569; font-size:13px; }
        #sekmeOzeti[sorunlu="true"] { color:#B91C1C; font-weight:600; }
        #sekmeBos { color:#94A3B8; font-size:13px; padding:28px; }
        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:12px; font-size:13px; color:#1A2332;
        }
        QHeaderView::section {
            background:#F8FAFC; color:#64748B; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:9px 8px; font-size:11px; font-weight:800;
        }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(22, 20, 22, 18);
    lay->setSpacing(12);

    auto *baslik = new QLabel(QString::fromUtf8("Pazaryeri Kategori Bildirimi"));
    baslik->setObjectName("bildirimBaslik");
    lay->addWidget(baslik);

    auto *altYazi = new QLabel(QString::fromUtf8(
        "Pazaryerlerinin kategori ağaçları her gece çekiliyor. Aşağıda "
        "her pazaryerinde ne olduğunu görüyorsun."));
    altYazi->setObjectName("bildirimAltYazi");
    altYazi->setWordWrap(true);
    lay->addWidget(altYazi);

    // EŞLEŞTİRME UYARISI EN ÜSTTE ve yalnız gerektiğinde.
    //
    // Yeni kategori gelmişse diğer pazaryerlerinde karşılığı henüz yok;
    // kullanıcının eşleştirmeyi başlatması gerekiyor. Uyarı her zaman
    // dursaydı okunmaz hâle gelirdi.
    m_uyari = new QLabel(QString::fromUtf8(
        "Yeni kategoriler geldi. Bunların diğer pazaryerlerindeki "
        "karşılıkları henüz yok — eşleştirmenin yapılması gerekiyor."));
    m_uyari->setObjectName("eslestirmeUyarisi");
    m_uyari->setWordWrap(true);
    m_uyari->setVisible(rapor["needs_matching"].toBool());
    lay->addWidget(m_uyari);

    auto *govde = new QWidget;
    auto *gLay = new QHBoxLayout(govde);
    gLay->setContentsMargins(0, 0, 0, 0);
    gLay->setSpacing(14);

    m_menu = new QListWidget;
    m_menu->setObjectName("pazaryeriMenusu");
    m_menu->setFixedWidth(210);
    gLay->addWidget(m_menu);

    m_yigin = new QStackedWidget;
    gLay->addWidget(m_yigin, 1);

    const QJsonArray pazaryerleri = rapor["marketplaces"].toArray();
    for (const auto &v : pazaryerleri) {
        const QJsonObject pazaryeri = v.toObject();

        // MENÜDE DEĞİŞİKLİK SAYISI DA VAR: kullanıcı hangi sekmeye
        // bakacağını açmadan görüyor.
        const int sayi = pazaryeri["change_count"].toInt();
        QString etiket = pazaryeriAdi(pazaryeri["marketplace"].toString());
        if (sayi > 0) etiket += QString::fromUtf8("   (%1)").arg(sayi);
        m_menu->addItem(etiket);

        m_yigin->addWidget(sekmeKur(pazaryeri));
    }

    connect(m_menu, &QListWidget::currentRowChanged,
            m_yigin, &QStackedWidget::setCurrentIndex);
    if (m_menu->count() > 0) m_menu->setCurrentRow(0);

    lay->addWidget(govde, 1);

    auto *dugmeler = new QDialogButtonBox(QDialogButtonBox::Close);
    dugmeler->button(QDialogButtonBox::Close)
        ->setText(QString::fromUtf8("Kapat"));
    connect(dugmeler, &QDialogButtonBox::rejected, this, &QDialog::reject);
    lay->addWidget(dugmeler);
}

QWidget *MarketplaceCategoryDialog::sekmeKur(const QJsonObject &pazaryeri)
{
    auto *sayfa = new QWidget;
    auto *lay = new QVBoxLayout(sayfa);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(10);

    auto *ozet = new QLabel(ozetMetni(pazaryeri));
    ozet->setObjectName("sekmeOzeti");
    ozet->setWordWrap(true);
    // SORUNLU SEKME AYRI RENKTE: çekilememiş bir pazaryeri sekmeyi
    // açmadan da fark edilmeli.
    ozet->setProperty("sorunlu",
                      !pazaryeri["failure"].toString().isEmpty() ||
                          pazaryeri["last_success_at"].toString().isEmpty());
    lay->addWidget(ozet);

    const QJsonArray degisiklikler = pazaryeri["changes"].toArray();
    if (degisiklikler.isEmpty()) {
        // BOŞ TABLO GÖSTERİLMİYOR: "değişiklik yok" cümlesi, boş bir
        // tablodan daha açık.
        auto *bos = new QLabel(QString::fromUtf8(
            "Bu pazaryerinin kategori ağacında değişiklik yok."));
        bos->setObjectName("sekmeBos");
        bos->setAlignment(Qt::AlignCenter);
        lay->addWidget(bos, 1);
        return sayfa;
    }

    auto *tablo = new QTableWidget;
    tablo->setColumnCount(4);
    tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("NE OLDU"),
        QString::fromUtf8("KATEGORİ"),
        QString::fromUtf8("ETKİLENEN ÜRÜN"),
        QString::fromUtf8("NE ZAMAN"),
    });
    tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    tablo->verticalHeader()->setVisible(false);
    tablo->horizontalHeader()->setSectionResizeMode(1, QHeaderView::Stretch);
    tablo->setRowCount(degisiklikler.size());

    int satir = 0;
    for (const auto &v : degisiklikler) {
        const QJsonObject d = v.toObject();

        tablo->setItem(satir, 0,
                       new QTableWidgetItem(degisimAdi(d["kind"].toString())));

        QString kategori = d["category_path"].toString();
        if (d["kind"].toString() == QLatin1String("renamed")) {
            kategori = QString::fromUtf8("%1  →  %2")
                           .arg(d["old_name"].toString(),
                                d["new_name"].toString());
        }
        tablo->setItem(satir, 1, new QTableWidgetItem(kategori));

        // ETKİLENEN ÜRÜN SAYISI ASIL BİLGİ: "Diş Macunu silindi" tek
        // başına bilgi, "senin 3 ürünün oradaydı" eyleme çağrı.
        const int etkilenen = d["affected_products"].toInt();
        auto *etkiHucre = new QTableWidgetItem(
            etkilenen > 0 ? QString::number(etkilenen)
                          : QString::fromUtf8("yok"));
        etkiHucre->setTextAlignment(Qt::AlignCenter);
        if (etkilenen > 0) etkiHucre->setForeground(QColor("#B91C1C"));
        tablo->setItem(satir, 2, etkiHucre);

        tablo->setItem(satir, 3,
                       new QTableWidgetItem(zamanYazisi(d["detected_at"].toString())));
        ++satir;
    }

    lay->addWidget(tablo, 1);
    return sayfa;
}

QString MarketplaceCategoryDialog::ozetMetni(const QJsonObject &pazaryeri)
{
    const QString hata = pazaryeri["failure"].toString();
    const QString basari = zamanYazisi(pazaryeri["last_success_at"].toString());
    const int kategori = pazaryeri["category_count"].toInt();

    if (!hata.isEmpty()) {
        // HATA METNİ OLDUĞU GİBİ YAZILIYOR: "bağlantı yok" ile
        // "çekilemedi" ayrımını o metin taşıyor (ADR-0047 §3).
        QString metin = QString::fromUtf8("Son çekim başarısız: %1").arg(hata);
        if (!basari.isEmpty()) {
            metin += QString::fromUtf8(
                         "  ·  En son %1 tarihinde çekilmişti (%2 kategori).")
                         .arg(basari).arg(kategori);
        } else {
            metin += QString::fromUtf8("  ·  Bu ağaç hiç çekilemedi.");
        }
        return metin;
    }

    if (basari.isEmpty()) {
        return QString::fromUtf8("Bu pazaryerinin ağacı henüz çekilmedi.");
    }
    return QString::fromUtf8("Son çekim: %1  ·  %2 kategori")
        .arg(basari).arg(kategori);
}

QString MarketplaceCategoryDialog::pazaryeriAdi(const QString &kod)
{
    if (kod == QLatin1String("trendyol")) return QStringLiteral("Trendyol");
    if (kod == QLatin1String("hepsiburada")) return QStringLiteral("Hepsiburada");
    if (kod == QLatin1String("n11")) return QStringLiteral("N11");
    if (kod == QLatin1String("pazarama")) return QStringLiteral("Pazarama");
    return kod;
}

QTableWidget *MarketplaceCategoryDialog::sekmeTablosu(int sekme) const
{
    QWidget *sayfa = m_yigin->widget(sekme);
    if (!sayfa) return nullptr;
    return sayfa->findChild<QTableWidget *>();
}

QLabel *MarketplaceCategoryDialog::sekmeOzeti(int sekme) const
{
    QWidget *sayfa = m_yigin->widget(sekme);
    if (!sayfa) return nullptr;
    return sayfa->findChild<QLabel *>("sekmeOzeti");
}
