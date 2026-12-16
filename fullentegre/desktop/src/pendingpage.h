// ROL:     DRIVING ADAPTER
//          Henüz yapılmamış bir ekranın yerinde duran sayfa.
//
//          NİÇİN VAR: menüde maddesi olup açılınca boş kalan sayfa
//          "burada hiç veri yok" diye okunuyor. Oysa veri var — başka
//          yerde duruyor ve biz henüz çekemiyoruz. Yanlış okunan boş
//          ekran, olmayan ekrandan kötü.
//
//          Sayfa neyin eksik olduğunu ve hangi işle geleceğini yazıyor.
// KALIP:   -

#ifndef PENDINGPAGE_H
#define PENDINGPAGE_H

#include <QString>
#include <QWidget>

// PendingPage, bekleyen bir ekranın yerinde duran açıklama sayfası.
class PendingPage : public QWidget
{
    Q_OBJECT

public:
    // baslik   — sayfanın menüdeki adı
    // durum    — tek cümlede neyin eksik olduğu
    // ayrinti  — niçin eksik ve neyle geleceği
    PendingPage(const QString &baslik, const QString &durum,
                const QString &ayrinti, QWidget *parent = nullptr);
};

#endif // PENDINGPAGE_H
