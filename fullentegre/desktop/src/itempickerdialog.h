// ROL:     DRIVING ADAPTER
//          "Var olan kalemi seç" penceresi. Reçete satırının ve fiş
//          satırının bileşen seçimini besliyor.
//
//          Neden ayrı bir ekran: bileşen serbest metin olarak YAZILAMIYOR,
//          var olan kalemler arasından seçiliyor. Seçim tek satırlık bir
//          açılır kutuya sığmıyor — kullanıcı kalemi stok kodundan,
//          barkodundan ya da adından arıyor ve elindeki miktarı görerek
//          karar veriyor.
// KALIP:   -

#ifndef ITEMPICKERDIALOG_H
#define ITEMPICKERDIALOG_H

#include <QDialog>
#include <QJsonArray>
#include <QJsonObject>

class ApiClient;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QTimer;
class QHBoxLayout;

// ItemPickerDialog, kalem seçme penceresi.
class ItemPickerDialog : public QDialog
{
    Q_OBJECT

public:
    // hariçTutulan: listeden çıkarılacak kalem kimliği.
    //
    // Kalemin kendisi kendi reçetesine giremez — çevrim olur ve sunucu da
    // reddeder. Listeden erken çıkarmak kullanıcıyı hata mesajına
    // düşürmekten iyi.
    ItemPickerDialog(ApiClient *api, const QString &sellerId,
                     const QString &haricTutulan = {},
                     QWidget *parent = nullptr);

    // sec, pencereyi açar ve seçilen kalemi döner. Vazgeçilirse boş.
    static QJsonObject sec(ApiClient *api, const QString &sellerId,
                           const QString &haricTutulan, QWidget *parent);

    QJsonObject secilen() const { return m_secilen; }

private slots:
    void kalemleriYukle();
    void secimiOnayla();

private:
    void araYuzuKur();
    void tabloyuDoldur(const QJsonArray &items);
    void sayfalamayiKur();
    QString sorguKur() const;

    ApiClient  *m_api = nullptr;
    QString     m_sellerId;
    QString     m_haricTutulan;
    QJsonObject m_secilen;

    QLineEdit    *m_arama = nullptr;
    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;
    QLabel       *m_sayac = nullptr;
    QHBoxLayout  *m_sayfaLayout = nullptr;
    QPushButton  *m_secBtn = nullptr;

    // m_aramaGecikme, her harfte sunucuya gitmemek için.
    //
    // Gecikme olmasaydı "granül" yazarken altı istek giderdi ve sonuncusu
    // ilk dönmediğinde liste yanlış sonucu gösterirdi.
    QTimer *m_aramaGecikme = nullptr;

    int m_offset = 0;
    int m_toplam = 0;

    // Sayfa başına kalem. Sabit: bu pencere seçim yapmak için, liste
    // gezmek için değil. Sayfa başına seçim kutusu eklemek kullanıcıya
    // cevaplayacak fazladan bir soru verirdi.
    static constexpr int kSayfaBoyu = 20;
};

#endif // ITEMPICKERDIALOG_H
