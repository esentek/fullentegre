// ROL:     DRIVING ADAPTER
//          "Reçeteye bileşen seç" penceresi.
//
//          İKİ KADEMELİ AĞAÇ: önce ana kalemler, altlarında asıl kalemler.
//          İkisi de seçilebiliyor ve ayrımı kullanıcı yapıyor:
//
//            A4 Kağıt            seçilirse -> tüketim kategorinin
//                                             havuzundan, FIFO ile
//              Lutex 1 Top 250   seçilirse -> yalnız o markadan
//
//          Neden düz liste değil: kullanıcı reçeteye "A4 Kağıt" yazmak
//          istiyor. Kategoride üç marka varsa üçünü ayrı ayrı seçmek hem
//          yanlış (üçü birden gitmiyor) hem de marka değişince reçeteyi
//          elle düzeltmek demek.
// KALIP:   -

#ifndef COMPONENTPICKERDIALOG_H
#define COMPONENTPICKERDIALOG_H

#include <QDialog>
#include <QJsonObject>

class ApiClient;
class QLabel;
class QLineEdit;
class QPushButton;
class QTreeWidget;
class QTreeWidgetItem;
class QTimer;

// ComponentPickerDialog, bileşen seçme penceresi.
class ComponentPickerDialog : public QDialog
{
    Q_OBJECT

public:
    // haricTutulan: listeden çıkarılacak kalem kimliği. Kalemin kendisi
    // kendi reçetesine giremez — çevrim olur ve sunucu da reddeder.
    // Listeden erken çıkarmak kullanıcıyı hata mesajına düşürmekten iyi.
    ComponentPickerDialog(ApiClient *api, const QString &sellerId,
                          const QString &haricTutulan = {},
                          QWidget *parent = nullptr);

    // sec, pencereyi açar ve seçileni döner. Vazgeçilirse boş.
    //
    // Dönen nesne:
    //   kind       "item" ya da "group"
    //   id         seçilen kaydın kimliği
    //   name       ekranda gösterilecek ad
    //   unit_name  kalemde birim; kategoride BOŞ
    static QJsonObject sec(ApiClient *api, const QString &sellerId,
                           const QString &haricTutulan, QWidget *parent);

    QJsonObject secilen() const { return m_secilen; }

private slots:
    void agaciYukle();
    void secimiOnayla();

private:
    void araYuzuKur();
    void agaciDoldur(const QJsonObject &yanit);

    ApiClient  *m_api = nullptr;
    QString     m_sellerId;
    QString     m_haricTutulan;
    QJsonObject m_secilen;

    QLineEdit   *m_arama = nullptr;
    QTreeWidget *m_agac  = nullptr;
    QLabel      *m_bos   = nullptr;
    QPushButton *m_secBtn = nullptr;

    // m_aramaGecikme, her harfte sunucuya gitmemek için.
    QTimer *m_aramaGecikme = nullptr;
};

#endif // COMPONENTPICKERDIALOG_H
