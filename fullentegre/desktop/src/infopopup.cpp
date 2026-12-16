// ROL:     DRIVING ADAPTER
//          infopopup.h'deki açıklama balonunun gövdesi.
// KALIP:   -

#include "infopopup.h"

#include <QGraphicsDropShadowEffect>
#include <QGuiApplication>
#include <QLabel>
#include <QScreen>
#include <QVBoxLayout>

InfoPopup::InfoPopup(QWidget *parent)
    : QFrame(parent, Qt::Popup)
{
    setObjectName("bilgiBalonu");
    setAttribute(Qt::WA_StyledBackground, true);
    // AÇIK ZEMİN, KOYU YAZI: koyu zeminli balon formun içinde delik
    // gibi duruyor ve uzun metin okunmuyordu.
    setStyleSheet(QStringLiteral(
        "#bilgiBalonu { background:#FFFFFF; border:1px solid #CBD5E1;"
        " border-radius:12px; }"
        "#bilgiBalonuBaslik { color:#0F172A; font-size:13px;"
        " font-weight:800; }"
        "#bilgiBalonuGovde { color:#334155; font-size:13px; }"));

    setFixedWidth(kGenislik);

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(8);

    m_baslik = new QLabel;
    m_baslik->setObjectName("bilgiBalonuBaslik");
    m_baslik->setWordWrap(true);
    lay->addWidget(m_baslik);

    m_govde = new QLabel;
    m_govde->setObjectName("bilgiBalonuGovde");
    m_govde->setWordWrap(true);
    // YÜKSEKLİK GENİŞLİĞE BAĞLI: söylenmezse yerleşim sarmalanan
    // yazıyı tek satır sanıp balonu yassı açıyor.
    {
        QSizePolicy pol(QSizePolicy::Preferred, QSizePolicy::Minimum);
        pol.setHeightForWidth(true);
        m_govde->setSizePolicy(pol);
    }
    lay->addWidget(m_govde);

    // GÖLGE: balon formun üstünde duruyor; kenarlık tek başına onu
    // zeminden ayırmaya yetmiyor.
    auto *golge = new QGraphicsDropShadowEffect(this);
    golge->setBlurRadius(24);
    golge->setOffset(0, 6);
    golge->setColor(QColor(15, 23, 42, 46));
    setGraphicsEffect(golge);
}

void InfoPopup::goster(QWidget *capa, const QString &baslik,
                       const QString &govde)
{
    m_baslik->setText(baslik);
    m_baslik->setVisible(!baslik.isEmpty());
    m_govde->setText(govde);

    // GENİŞLİK SABİT KALIYOR, yükseklik içeriğe göre hesaplanıyor.
    const int ic = kGenislik - layout()->contentsMargins().left()
                             - layout()->contentsMargins().right();
    int yukseklik = layout()->contentsMargins().top()
                  + layout()->contentsMargins().bottom();
    if (!baslik.isEmpty()) {
        yukseklik += m_baslik->heightForWidth(ic) + layout()->spacing();
    }
    yukseklik += m_govde->heightForWidth(ic);
    setFixedSize(kGenislik, yukseklik);

    if (!capa) {
        show();
        return;
    }

    QPoint konum = capa->mapToGlobal(QPoint(0, capa->height() + 8));
    // EKRANIN DIŞINA TAŞMIYOR: tablonun sağ ucundaki ⓘ balonu sağa
    // açsaydı balonun yarısı ekran dışında kalırdı.
    if (QScreen *ekran = QGuiApplication::screenAt(konum)) {
        const QRect sinir = ekran->availableGeometry();
        if (konum.x() + kGenislik > sinir.right()) {
            konum.setX(sinir.right() - kGenislik - 8);
        }
        if (konum.x() < sinir.left()) konum.setX(sinir.left() + 8);
        if (konum.y() + yukseklik > sinir.bottom()) {
            // ALTTA YER YOKSA ÜSTTE AÇILIYOR.
            konum.setY(capa->mapToGlobal(QPoint(0, 0)).y() - yukseklik - 8);
        }
    }
    move(konum);
    show();
}
