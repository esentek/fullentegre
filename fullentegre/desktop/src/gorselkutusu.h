// ROL:     DRIVING ADAPTER
//          Ürün görselini yuvarlak köşeli kare olarak çizen pencere.
//
//          QLabel + QPixmap KULLANILMIYOR. QLabel pixmap'i kendi
//          dikdörtgenine sığdırmıyor, TAŞAN KISMINI KESİYOR: resim
//          penceresinden bir piksel bile büyükse alt kenarı düz
//          kesiliyor ve üst köşeleri yuvarlak, alt köşeleri kare bir
//          şekil çıkıyor. Aygıt piksel oranının pencereninkiyle
//          tutmadığı her durumda bu oluyor.
//
//          BU PENCERE HER ÇİZİMDE KENDİ ÖLÇÜSÜNE BAKIYOR: ne kadar
//          yer varsa yuvarlak kare o kadar. Boyut uyuşmazlığı diye
//          bir durum kalmıyor.
//
//          KÖŞELER KIRPMAYLA DEĞİL DOLGUYLA yapılıyor: Qt'de kırpma
//          kenar yumuşatması uygulamıyor ve köşelerde basamaklı koyu
//          kırıntılar bırakıyor. Görsel bir fırça olarak veriliyor,
//          yuvarlak dikdörtgen onunla doldurulıyor.
// KALIP:   -

#ifndef GORSELKUTUSU_H
#define GORSELKUTUSU_H

#include <QBrush>
#include <QPainter>
#include <QPixmap>
#include <QTransform>
#include <QWidget>

// GorselKutusu, ürün görselini yuvarlak köşeli kare olarak çizer.
class GorselKutusu : public QWidget
{
public:
    explicit GorselKutusu(int kenar, QWidget *ebeveyn = nullptr)
        : QWidget(ebeveyn)
    {
        // ADI SABİT: hücrenin içinden aranırken kullanılıyor.
        // findChild<GorselKutusu*> Q_OBJECT isterdi; onu bir başlık
        // içi sınıfa koymak ayrıca moc dosyası gerektiriyor.
        setObjectName(QStringLiteral("vitrin"));
        setFixedSize(kenar, kenar);
        setAttribute(Qt::WA_TranslucentBackground, true);
    }

    // gorseliKoy, çizilecek görseli verir. Boş bırakılırsa yer tutucu
    // koli işareti çiziliyor.
    void gorseliKoy(const QPixmap &p)
    {
        m_gorsel = p;
        update();
    }

protected:
    void paintEvent(QPaintEvent *) override
    {
        QPainter p(this);
        p.setRenderHint(QPainter::Antialiasing, true);
        p.setRenderHint(QPainter::SmoothPixmapTransform, true);

        // YARIM PİKSEL İÇERİ: tam kenardan başlayan yuvarlak köşe
        // bir piksellik tırtıklı iz bırakıyor.
        const QRectF kare(0.5, 0.5, width() - 1.0, height() - 1.0);
        const qreal yaricap = width() * 0.25;

        if (m_gorsel.isNull()) {
            yerTutucuCiz(p, kare, yaricap);
            return;
        }

        // GÖRSEL AYGIT PİKSELİNDE ÖLÇEKLENİYOR, sonra fırçanın
        // dönüşümü onu mantıksal koordinata geri indiriyor. Böylece
        // yüksek çözünürlüklü ekranda da keskin çıkıyor.
        const qreal oran = devicePixelRatioF();
        const int fiziksel = qRound(width() * oran);

        QPixmap olcekli = m_gorsel.scaled(fiziksel, fiziksel,
                                          Qt::KeepAspectRatioByExpanding,
                                          Qt::SmoothTransformation);
        // ORTADAN KIRPILIYOR: ürün görselinin konusu ortada duruyor.
        const qreal dx = (olcekli.width() / oran - width()) / 2.0;
        const qreal dy = (olcekli.height() / oran - height()) / 2.0;

        QTransform t;
        t.translate(-dx, -dy);
        t.scale(1.0 / oran, 1.0 / oran);

        QBrush firca(olcekli);
        firca.setTransform(t);
        p.setPen(Qt::NoPen);
        p.setBrush(firca);
        p.drawRoundedRect(kare, yaricap, yaricap);

        // İNCE ÇERÇEVE: açık renkli görsel beyaz zeminde kaybolmasın.
        p.setBrush(Qt::NoBrush);
        p.setPen(QPen(QColor(15, 23, 42, 30), 1.0));
        p.drawRoundedRect(kare, yaricap, yaricap);
    }

private:
    // yerTutucuCiz, görseli olmayan ürün için koli işareti.
    //
    // YAZI TİPİNDEN EMOJİ KULLANILMIYOR: her kurulumda aynı
    // görünmüyor ve bazılarında renkli bir karikatür çıkıyor.
    void yerTutucuCiz(QPainter &p, const QRectF &kare, qreal yaricap)
    {
        p.setPen(QPen(QColor(226, 232, 240), 1.0));
        p.setBrush(QColor(248, 250, 252));
        p.drawRoundedRect(kare, yaricap, yaricap);

        QPen kalem(QColor(148, 163, 184));
        kalem.setWidthF(1.3);
        kalem.setCapStyle(Qt::RoundCap);
        kalem.setJoinStyle(Qt::RoundJoin);
        p.setPen(kalem);
        p.setBrush(Qt::NoBrush);

        const qreal m = width() * 0.27;
        const QRectF govde(m, m, width() - 2 * m, height() - 2 * m);
        p.drawRect(govde);
        p.drawLine(QPointF(govde.left(), govde.top() + govde.height() / 3.0),
                   QPointF(govde.right(), govde.top() + govde.height() / 3.0));
        p.drawLine(QPointF(govde.center().x(),
                           govde.top() + govde.height() / 3.0),
                   QPointF(govde.center().x(), govde.bottom()));
    }

    QPixmap m_gorsel;
};

#endif // GORSELKUTUSU_H
