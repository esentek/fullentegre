// ROL:     DRIVING ADAPTER
//          Henüz yapılmamış bir ekranın yerinde duran sayfa.
// KALIP:   -

#include "pendingpage.h"

#include <QLabel>
#include <QVBoxLayout>

PendingPage::PendingPage(const QString &baslik, const QString &durum,
                         const QString &ayrinti, QWidget *parent)
    : QWidget(parent)
{
    setStyleSheet(QStringLiteral(R"(
        QWidget { background:#F5F7FA; }
        #pageTitle { color:#1A2332; font-size:22px; font-weight:800; }
        #durumKutu {
            color:#92400E; background:#FFFBEB; border:1px solid #FDE68A;
            border-radius:12px; padding:14px 18px;
            font-size:14px; font-weight:700;
        }
        #ayrinti { color:#475569; font-size:13px; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(28, 24, 28, 22);
    lay->setSpacing(14);

    auto *b = new QLabel(baslik);
    b->setObjectName("pageTitle");
    lay->addWidget(b);

    auto *d = new QLabel(durum);
    d->setObjectName("durumKutu");
    d->setWordWrap(true);
    lay->addWidget(d);

    auto *a = new QLabel(ayrinti);
    a->setObjectName("ayrinti");
    a->setWordWrap(true);
    lay->addWidget(a);

    // BOŞLUK ALTTA: metin sayfanın üstünde kalıyor. Ortalanırsa "yükleniyor"
    // gibi duruyor ve kullanıcı bekliyor.
    lay->addStretch();
}
