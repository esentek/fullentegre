// ROL:     DRIVING ADAPTER
//          Değişiklik şeridinin uygulaması.
// KALIP:   -

#include "categorychangebanner.h"

#include <QHBoxLayout>
#include <QJsonArray>
#include <QLabel>
#include <QLayoutItem>
#include <QPushButton>
#include <QSizePolicy>
#include <QVBoxLayout>

namespace {

// turAdi, değişim türünün Türkçe karşılığı.
QString turAdi(const QString &kod)
{
    if (kod == "added")   return QString::fromUtf8("yeni kategori");
    if (kod == "removed") return QString::fromUtf8("kategori silindi");
    if (kod == "renamed") return QString::fromUtf8("adı değişti");
    // Tanınmayan tür OLDUĞU GİBİ yazılıyor: sunucu yeni bir tür
    // eklediğinde şerit boş satır göstermiyor.
    return kod;
}

} // namespace

CategoryChangeBanner::CategoryChangeBanner(QWidget *parent)
    : QWidget(parent)
{
    araYuzuKur();
}

void CategoryChangeBanner::araYuzuKur()
{
    setObjectName("degisiklikSeridi");
    setAttribute(Qt::WA_StyledBackground, true);
    setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    setStyleSheet(QStringLiteral(R"(
        #degisiklikSeridi {
            background:#FFFBEB; border:1px solid #FCD34D;
            border-radius:12px;
        }
        #seritBaslik  { color:#92400E; font-size:13px; font-weight:800; }
        #seritSatir   { color:#78350F; font-size:12px; }
        #seritEtki    { color:#B45309; font-size:12px; font-weight:800; }
        QPushButton#seritOkudum {
            background:#FFFFFF; color:#92400E;
            border:1px solid #FCD34D; border-radius:8px;
            padding:7px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#seritOkudum:hover { background:#FEF3C7; }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(16, 13, 16, 13);
    kok->setSpacing(8);

    auto *ustSira = new QHBoxLayout;
    ustSira->setSpacing(10);

    m_baslik = new QLabel;
    m_baslik->setObjectName("seritBaslik");
    m_baslik->setWordWrap(true);
    ustSira->addWidget(m_baslik, 1);

    m_okudum = new QPushButton(QString::fromUtf8("Okudum, kapat"));
    m_okudum->setObjectName("seritOkudum");
    m_okudum->setCursor(Qt::PointingHandCursor);
    m_okudum->setSizePolicy(QSizePolicy::Fixed, QSizePolicy::Fixed);
    connect(m_okudum, &QPushButton::clicked, this, [this] {
        // ŞERİT HEMEN KAPANIYOR, sunucu cevabı beklenmiyor: kullanıcı
        // düğmeye bastıktan sonra şeridin durması "basmadım mı?"
        // sorusuna yol açıyor. Sunucu reddederse şerit sayfa yeniden
        // açıldığında geri geliyor.
        hide();
        emit okundu(m_sonSira);
    });
    ustSira->addWidget(m_okudum);
    kok->addLayout(ustSira);

    m_satirKabi = new QWidget;
    m_satirLay = new QVBoxLayout(m_satirKabi);
    m_satirLay->setContentsMargins(0, 0, 0, 0);
    m_satirLay->setSpacing(4);
    kok->addWidget(m_satirKabi);

    hide();
}

void CategoryChangeBanner::degisiklikleriCiz(const QJsonObject &liste)
{
    // Eski satırlar sökülüyor. hide() + deleteLater(): silinen widget
    // olay döngüsü dönene kadar ebeveynin çocuğu olarak duruyor.
    while (QLayoutItem *item = m_satirLay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete item;
    }

    const QJsonArray degisiklikler = liste["changes"].toArray();
    m_sonSira = static_cast<qint64>(liste["latest_sequence"].toDouble());

    if (degisiklikler.isEmpty()) {
        // OKUNMAMIŞ DEĞİŞİKLİK YOKKEN ŞERİT HİÇ ÇİZİLMİYOR: boş bir
        // uyarı kutusu ekranda yer kaplıyor ve hiçbir şey söylemiyor.
        hide();
        return;
    }

    m_baslik->setText(QString::fromUtf8(
        "Kategori ağacında %1 değişiklik var").arg(degisiklikler.size()));

    for (const auto &v : degisiklikler) {
        const QJsonObject d = v.toObject();

        auto *satir = new QWidget;
        auto *sLay = new QHBoxLayout(satir);
        sLay->setContentsMargins(0, 0, 0, 0);
        sLay->setSpacing(8);

        auto *yazi = new QLabel(satirYazisi(d));
        yazi->setObjectName("seritSatir");
        yazi->setWordWrap(true);
        sLay->addWidget(yazi, 1);

        // ETKİLENEN ÜRÜN SAYISI ASIL BİLGİ. "Bebek Diş Macunu silindi"
        // tek başına haber; "senin 3 ürünün oradaydı" eyleme çağrı.
        const int etkilenen = d["affected_products"].toInt();
        if (etkilenen > 0) {
            auto *etki = new QLabel(QString::fromUtf8("%1 ürünün etkilendi")
                                        .arg(etkilenen));
            etki->setObjectName("seritEtki");
            sLay->addWidget(etki);
        }

        m_satirLay->addWidget(satir);
    }

    show();
}

QString CategoryChangeBanner::satirYazisi(const QJsonObject &degisiklik) const
{
    const QString pazaryeri = degisiklik["marketplace"].toString();
    const QString tur = degisiklik["kind"].toString();
    const QString yol = degisiklik["category_path"].toString();

    // AD DEĞİŞİKLİĞİNDE ESKİ VE YENİ AD BİRLİKTE: yalnız yenisini
    // yazmak kullanıcıya hangi kategoriden bahsedildiğini
    // söylemiyor.
    if (tur == "renamed") {
        return QString::fromUtf8("%1 · %2 — \"%3\" → \"%4\"")
            .arg(pazaryeri, yol,
                 degisiklik["old_name"].toString(),
                 degisiklik["new_name"].toString());
    }
    return QString::fromUtf8("%1 · %2 — %3")
        .arg(pazaryeri, yol, turAdi(tur));
}
