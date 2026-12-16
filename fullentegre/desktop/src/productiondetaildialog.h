// ROL:     DRIVING ADAPTER
//          Üretim kaydı detayı penceresi.
//
//          YALNIZ GÖSTERİM. Pencere hiçbir şey yazmıyor, hiçbir kalemin
//          stoğunu değiştirmiyor. Bileşenlerin yanında görünen "bugünkü
//          stok" defterden okunmuş bir toplam: bilgi olsun diye orada.
//          Stok yalnız stok girişi ve stok çıkışıyla değişiyor.
//
//          İKİ MİKTAR AYRI DURUYOR ve ayrı durmaları şart:
//
//            TÜKETİLEN   — o üretimde bu bileşenden ne kadar gittiği.
//                          Kaydın üstünde donmuş, reçete sonradan
//                          değişse bile değişmiyor.
//            BUGÜNKÜ     — bileşenin şu andaki eldeki miktarı. O günün
//                          değeri değil, bugünün değeri.
//
//          Ayrı durmazsa kullanıcı hangi sayının o güne, hangisinin
//          bugüne ait olduğunu bilemiyor.
// KALIP:   -

#ifndef PRODUCTIONDETAILDIALOG_H
#define PRODUCTIONDETAILDIALOG_H

#include <QJsonObject>

class QWidget;

// uretimDetayiniGoster, bir üretim kaydının detayını pencerede gösterir.
//
// detay, GET /catalog/production/{id} yanıtı.
void uretimDetayiniGoster(QWidget *ebeveyn, const QJsonObject &detay);

#endif // PRODUCTIONDETAILDIALOG_H
