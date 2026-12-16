// ROL:     DRIVING ADAPTER
//          Katlanan bölümleri açan ok. Ürün satırında, satıcı
//          başlığında ve varyant şeridinde aynı ok kullanılıyor.
//
//          KENDİ ÇİZİYOR, YAZI TİPİNDEN GELMİYOR: "▸" ve "▾"
//          işaretleri her yazı tipinde aynı çıkmıyor; kimi kurulumda
//          pikseli kaymış gibi, kimi kurulumda boş kare görünüyor.
//          Çizilen ok her yerde aynı ve açılırken dönüyor.
// KALIP:   -

#ifndef CHEVRON_H
#define CHEVRON_H

#include <QAbstractButton>
#include <QColor>
#include <QPainter>
#include <QPainterPath>
#include <QPointF>

// ChevronDugmesi, katlanan bölümün açma oku.
class ChevronDugmesi : public QAbstractButton
{
public:
    explicit ChevronDugmesi(int kenar = 24, QWidget *ebeveyn = nullptr)
        : QAbstractButton(ebeveyn)
    {
        // ADI SABİT: başlığın içinden aranırken kullanılıyor.
        // findChild<ChevronDugmesi*> Q_OBJECT isterdi; onu bir başlık
        // içi sınıfa koymak ayrıca moc dosyası gerektiriyor ve bu
        // kadarı için gereksiz.
        setObjectName(QStringLiteral("katlaOk"));
        setCursor(Qt::PointingHandCursor);
        setFixedSize(kenar, kenar);
        setFocusPolicy(Qt::NoFocus);
        setAttribute(Qt::WA_Hover, true);
    }

    // acikMi, oku açık (aşağı bakan) ya da kapalı (sağa bakan) yapar.
    void acikMi(bool acik)
    {
        if (m_acik == acik) return;
        m_acik = acik;
        update();
    }

    bool acik() const { return m_acik; }

protected:
    void paintEvent(QPaintEvent *) override
    {
        QPainter p(this);
        p.setRenderHint(QPainter::Antialiasing, true);

        // YUVARLAK ZEMİN: ok tek başına iki çizgi olunca satırda
        // görünmüyor ve tıklanacak yer belli olmuyor.
        p.setPen(Qt::NoPen);
        p.setBrush(m_acik ? QColor(219, 234, 254) : QColor(241, 245, 249));
        p.drawEllipse(QRectF(0.5, 0.5, width() - 1.0, height() - 1.0));

        QPen kalem(m_acik ? QColor(29, 110, 214) : QColor(100, 116, 139));
        kalem.setWidthF(width() * 0.085);
        kalem.setCapStyle(Qt::RoundCap);
        kalem.setJoinStyle(Qt::RoundJoin);
        p.setPen(kalem);
        p.setBrush(Qt::NoBrush);

        // AYNI ŞEKİL DÖNÜYOR, iki ayrı işaret çizilmiyor: dönen ok
        // "bu açıldı" bilgisini iki işaretten daha açık veriyor.
        //
        // YARIM PİKSEL KAYDIRMA: tek sayı genişlikte merkez tam
        // piksele denk gelmiyor ve çizgi bulanık çıkıyordu.
        p.translate(QPointF(width() / 2.0, height() / 2.0));
        p.rotate(m_acik ? 90.0 : 0.0);

        const qreal g = width() * 0.115;   // yatay yarıçap
        const qreal y = width() * 0.195;   // dikey yarıçap
        QPainterPath yol;
        yol.moveTo(-g, -y);
        yol.lineTo(g, 0);
        yol.lineTo(-g, y);
        p.drawPath(yol);
    }

private:
    bool m_acik = false;
};

#endif // CHEVRON_H
