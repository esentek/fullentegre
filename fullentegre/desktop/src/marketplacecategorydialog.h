// ROL:     DRIVING ADAPTER
//          Pazaryeri kategori bildirimi penceresi: dört pazaryerinin
//          ağacında ne olduğunu yan menülü tek pencerede gösterir
//          (ADR-0047 §3, §5).
//
//          Değişiklik ŞERİDİNDEN AYRI. Şerit kategoriler sayfasının
//          üstünde durur ve yalnız GÖRÜLMEMİŞ değişikliği söyler; bu
//          pencere her pazaryerinde NE OLDUĞUNU ve ağacın ne kadar bayat
//          olduğunu gösterir. İkisi ayrı soru.
// KALIP:   -

#ifndef MARKETPLACECATEGORYDIALOG_H
#define MARKETPLACECATEGORYDIALOG_H

#include <QDialog>
#include <QJsonObject>
#include <QString>

class QLabel;
class QListWidget;
class QStackedWidget;
class QTableWidget;

// MarketplaceCategoryDialog, pazaryeri kategori bildirimlerini gösterir.
class MarketplaceCategoryDialog : public QDialog
{
    Q_OBJECT

public:
    // Pencere HAZIR VERİYLE kuruluyor, ağ çağrısı yapmıyor.
    //
    // Ekran testi gerçek yanıtı verip içeriği denetleyebiliyor; pencere
    // kendi isteğini atsaydı test ağ beklemek zorunda kalırdı.
    explicit MarketplaceCategoryDialog(const QJsonObject &rapor,
                                       QWidget *parent = nullptr);

    // Ekran testinin ölçtüğü parçalar.
    QListWidget    *pazaryeriMenusu() const { return m_menu; }
    QStackedWidget *sekmeler() const { return m_yigin; }
    QLabel         *eslestirmeUyarisi() const { return m_uyari; }

    // sekmeTablosu, verilen sekmedeki değişiklik tablosu; yoksa nullptr.
    QTableWidget *sekmeTablosu(int sekme) const;

    // sekmeOzeti, verilen sekmedeki durum yazısı; yoksa nullptr.
    QLabel *sekmeOzeti(int sekme) const;

private:
    // sekmeKur, bir pazaryerinin sayfasını kurar.
    QWidget *sekmeKur(const QJsonObject &pazaryeri);

    // ozetMetni, son çekim durumunu tek cümleye indirger.
    //
    // "BAĞLANTI YOK" İLE "ÇEKİLEMEDİ" AYRI CÜMLE: ikisi kullanıcıya
    // söylenecek ayrı şey ve ikincisi onun düzeltebileceği bir durum
    // değil (ADR-0047 §3).
    static QString ozetMetni(const QJsonObject &pazaryeri);

    // pazaryeriAdi, pazaryeri kodunu ekranda görünen adına çevirir.
    static QString pazaryeriAdi(const QString &kod);

    QListWidget    *m_menu = nullptr;
    QStackedWidget *m_yigin = nullptr;
    QLabel         *m_uyari = nullptr;
};

#endif // MARKETPLACECATEGORYDIALOG_H
