// ROL:     DRIVING ADAPTER
//          Hareket detayı penceresi.
//
//          İKİ BÖLÜM gösteriyor ve ayrı durmaları şart:
//
//            DONDURULMUŞ — hareket girilirken elle yazılmış, hareketin
//                          üstünde kalmış değerler. Kalem sonradan değişse
//                          bile değişmiyorlar.
//            GÜNCEL      — kalemin bugünkü hâli: kritik stok, özellikler,
//                          reçete, ana kalem cinsinden toplam miktar.
//
//          Ayrı durmazsa kullanıcı hangi bilginin o günden donduğunu,
//          hangisinin bugünün değeri olduğunu bilemiyor.
//
//          HİÇBİR ALAN DÜZENLENEMİYOR: düzeltme `Düzelt` düğmesiyle
//          yapılıyor ve ters hareket + yeni satır yazıyor.
// KALIP:   -

#ifndef MOVEMENTDETAILDIALOG_H
#define MOVEMENTDETAILDIALOG_H

#include <QJsonObject>
#include <QString>

class QWidget;

// hareketDetayiniGoster, bir hareketin detayını pencerede gösterir.
//
// detay, GET /catalog/movements/{id} yanıtı.
void hareketDetayiniGoster(QWidget *ebeveyn, const QJsonObject &detay);

#endif // MOVEMENTDETAILDIALOG_H
