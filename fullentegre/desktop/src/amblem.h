// ROL:     DRIVING ADAPTER
//          Pazaryeri amblemini istenen kutuya oturtur.
//
//          QPixmap(":/...svg") DOĞRUDAN KULLANILMIYOR. O yol SVG'yi
//          dosyanın kendi varsayılan boyunda açıyor (Hepsiburada
//          281×48, n11 552×182); sonra ölçeklenince hem bulanık
//          çıkıyor hem de en-boy oranları tutmadığı için kimi amblem
//          kutuya sığmıyor, kenarından kesiliyor.
//
//          BURADA SVG İSTENEN BOYDA ÇİZİLİYOR: oran korunuyor, kutuya
//          sığdırılıyor ve aygıt piksel oranı veriliyor — yüksek
//          çözünürlüklü ekranda da keskin.
// KALIP:   -

#ifndef AMBLEM_H
#define AMBLEM_H

#include <QGuiApplication>
#include <QPainter>
#include <QPixmap>
#include <QScreen>
#include <QSize>
#include <QString>
#include <QSvgRenderer>

namespace Amblem {

// ekranOrani, çizimin yapılacağı aygıt piksel oranı.
inline qreal ekranOrani()
{
    if (QGuiApplication::primaryScreen()) {
        return QGuiApplication::primaryScreen()->devicePixelRatio();
    }
    return 1.0;
}

// pazaryeri, kanal kodunun amblemini verilen kutuya sığdırır.
//
// Kanal kodundan dosya adına: ":/pazaryeri/<kod>.svg". Amblemi
// olmayan kanalda boş pixmap dönüyor; çağıran harf rozetine düşüyor.
inline QPixmap pazaryeri(const QString &kod, int enGenis, int enBoy)
{
    QSvgRenderer cizici(QString(":/pazaryeri/%1.svg").arg(kod));
    if (!cizici.isValid()) return QPixmap();

    const QSizeF asil = cizici.defaultSize();
    if (asil.isEmpty()) return QPixmap();

    // KUTUYA SIĞDIRMA: iki orandan KÜÇÜĞÜ alınıyor. Büyüğü alınsaydı
    // uzun amblem (Hepsiburada) kutunun yanlarından taşıp kesilirdi.
    const qreal olcek = qMin(enGenis / asil.width(), enBoy / asil.height());
    const qreal oran = ekranOrani();

    const int w = qMax(1, qRound(asil.width() * olcek * oran));
    const int h = qMax(1, qRound(asil.height() * olcek * oran));

    QPixmap pm(w, h);
    pm.fill(Qt::transparent);
    {
        QPainter p(&pm);
        p.setRenderHint(QPainter::Antialiasing, true);
        p.setRenderHint(QPainter::SmoothPixmapTransform, true);
        cizici.render(&p, QRectF(0, 0, w, h));
    }
    pm.setDevicePixelRatio(oran);
    return pm;
}

} // namespace Amblem

#endif // AMBLEM_H
