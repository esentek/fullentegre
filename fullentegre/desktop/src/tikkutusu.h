// ROL:     DRIVING ADAPTER
//          Kendi çizdiği onay kutusu.
//
//          BİÇİM SAYFASIYLA YAPILAMIYOR: Qt'nin onay kutusu işaretini
//          bir görsel dosyasından alıyor. Dosya verilmeyince seçili
//          kutu içi dolu mavi bir KARE olarak çıkıyor ve tike
//          benzemiyor. Çizilen kutu her kurulumda aynı görünüyor ve
//          içinde gerçek bir tik var.
// KALIP:   -

#ifndef TIKKUTUSU_H
#define TIKKUTUSU_H

#include <QCheckBox>
#include <QColor>
#include <QPainter>
#include <QPainterPath>
#include <QRectF>

// TikKutusu, tik işaretini kendi çizen onay kutusu.
class TikKutusu : public QCheckBox
{
public:
    explicit TikKutusu(int kenar = 22, QWidget *ebeveyn = nullptr)
        : QCheckBox(ebeveyn)
    {
        setObjectName(QStringLiteral("tikKutusu"));
        setCursor(Qt::PointingHandCursor);
        setFixedSize(kenar, kenar);
        setFocusPolicy(Qt::NoFocus);
    }

protected:
    void paintEvent(QPaintEvent *) override
    {
        QPainter p(this);
        p.setRenderHint(QPainter::Antialiasing, true);

        const QRectF kutu(3.5, 3.5, width() - 7.0, height() - 7.0);
        const bool secili = isChecked();
        const bool acik = isEnabled();

        QColor cerceve = secili ? QColor(47, 124, 246) : QColor(203, 213, 225);
        QColor dolgu   = secili ? QColor(47, 124, 246) : QColor(255, 255, 255);
        if (!acik) {
            cerceve = QColor(214, 221, 230);
            dolgu   = secili ? QColor(186, 203, 228) : QColor(244, 247, 250);
        }

        p.setPen(QPen(cerceve, 1.4));
        p.setBrush(dolgu);
        p.drawRoundedRect(kutu, 5, 5);

        if (!secili) return;

        // TİK İŞARETİ: iki çizgi, kutunun içinde oranlı. Kutu boyu
        // değişince işaret de büyüyor.
        QPen kalem(QColor(255, 255, 255));
        kalem.setWidthF(1.9);
        kalem.setCapStyle(Qt::RoundCap);
        kalem.setJoinStyle(Qt::RoundJoin);
        p.setPen(kalem);
        p.setBrush(Qt::NoBrush);

        QPainterPath tik;
        tik.moveTo(kutu.left() + kutu.width() * 0.24,
                   kutu.top() + kutu.height() * 0.52);
        tik.lineTo(kutu.left() + kutu.width() * 0.44,
                   kutu.top() + kutu.height() * 0.72);
        tik.lineTo(kutu.left() + kutu.width() * 0.78,
                   kutu.top() + kutu.height() * 0.30);
        p.drawPath(tik);
    }
};

#endif // TIKKUTUSU_H
