// ROL:     DRIVING ADAPTER
//          "Üretim sonucu temsilî miktar" penceresi.
//
//          YALNIZ GÖSTERİM. Pencere hiçbir şey yazmıyor ve hiçbir kalemin
//          stoğunu değiştirmiyor.
//
//          NİÇİN VAR: kalemin stoğu ÜRETİMDE DÜŞMÜYOR — sipariş geldikçe
//          düşüyor, çünkü üretim her zaman olmuyor ve mal çoğu zaman
//          sipariş geldikçe hazırlanıyor. İkisinde birden düşürülse aynı
//          tüketim iki kez sayılırdı.
//
//          Ama kullanıcının "ürettiklerim de hesaba katılırsa elimde ne
//          kalır" sorusu meşru. Bu pencere o soruyu cevaplıyor.
// KALIP:   -

#ifndef REPRESENTATIVEUSEDIALOG_H
#define REPRESENTATIVEUSEDIALOG_H

#include <QJsonObject>

class QWidget;

// temsiliMiktariGoster, kalemin üretimlerde temsilen tükenen miktarını
// pencerede gösterir.
//
// veri, GET /catalog/items/{id}/representative-use yanıtı.
void temsiliMiktariGoster(QWidget *ebeveyn, const QString &kalemAdi,
                          const QJsonObject &veri);

#endif // REPRESENTATIVEUSEDIALOG_H
