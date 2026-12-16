// ROL:     DRIVING ADAPTER
//          Kalemler listesi ekranı. Satıcının kalemlerini eldeki miktarıyla
//          gösterir, süzer ve sayfalar.
//
//          Sayfa (QStackedWidget'ın bir sayfası) olması doğru: menüde tek
//          bir yeri var ve aynı anda birden fazla örneğine gerek yok. Kalem
//          penceresi bunun tersi — üç kapıdan açıldığı ve kendi içinden
//          yeniden açıldığı için QDialog.
// KALIP:   -

#ifndef ITEMLISTPAGE_H
#define ITEMLISTPAGE_H

#include <QJsonArray>
#include <QWidget>

#include "apiclient.h"

class QCheckBox;
class QComboBox;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QTimer;

// ItemListPage, kalem listesi sayfası.
class ItemListPage : public QWidget
{
    Q_OBJECT

public:
    explicit ItemListPage(ApiClient *api, QWidget *parent = nullptr);

public slots:
    // yenile, satıcı listesini ve ardından kalemleri tazeler. Sayfa
    // gösterildiğinde çağrılıyor.
    void yenile();

signals:

    // stokHareketiIstendi, İşlemler menüsünden "Stok Girişi Yap" ya da
    // "Stok Çıkışı Yap" seçildiğinde doğar.
    //
    // giris true ise giriş ekranı, false ise çıkış ekranı açılıyor. İki ayrı
    // sinyal YOK: açılan ekran aynı, yalnız kipi değişiyor.
    void stokHareketiIstendi(const QString &sellerId, const QString &itemId,
                             bool giris);

    // yeniKalemIstendi, "+ Yeni Kalem" düğmesine basıldığında doğar.
    //
    // Sayfa formu kendisi açmıyor: form artık sayfa yığınında duruyor ve
    // yığını bilen tek yer ana pencere.
    void yeniKalemIstendi(const QString &sellerId);

    // kalemDuzenlemeIstendi, satırdaki "Düzelt" düğmesine basıldığında doğar.
    void kalemDuzenlemeIstendi(const QString &sellerId, const QString &itemId);

private slots:
    void kalemleriYukle();
    // anaKalemleriYukle, süzgeç kutusunu kategorilerle doldurur.
    void anaKalemleriYukle();
    void yeniKalem();

private:
    void araYuzuKur();
    void tabloyuDoldur(const QJsonArray &items);
    void sayaclariGuncelle();

    // islemHucresi, satırın sonundaki `Güncelle` ve `Sil` düğmelerini kurar.
    //
    // Kimlik ve ad DEĞERLE yakalanıyor. Güvenli, çünkü liste her
    // tazelendiğinde tablo baştan kuruluyor ve düğmeler yeni kimliklerle
    // yeniden doğuyor. Satır numarasından okunsaydı sıralama değiştiğinde
    // kayardı.
    QWidget *islemHucresi(const QString &itemId, const QString &ad);

    // kalemiSil, onay sorar ve sunucuya siler.
    //
    // Engeli SUNUCU koyuyor, bu ekran değil: hareketi olan ya da başka bir
    // kalemin içeriğinde geçen kalem silinmiyor. Ekranda kontrol etmek,
    // liste çekildikten sonra açılan boşlukta yanlış karar vermek olurdu.
    void kalemiSil(const QString &itemId, const QString &ad);

    // silmeyiGonder, silme isteğini atar; onaylanabilir engelde tekrar
    // sorup `onaylandi` ile yeniden dener.
    void silmeyiGonder(const QString &itemId, const QString &ad,
                       bool onaylandi);

    // sorguKur, süzgeçleri ve sayfalamayı sorgu dizesine çevirir.
    //
    // Süzgeç SUNUCUDA uygulanıyor, ekranda değil: ekranda süzmek bütün
    // satırları çekmeyi gerektirir ve sayaç o zaman süzülmüş sonucun değil
    // çekilen sayfanın toplamını gösterir.
    QString sorguKur() const;

    // secimdekiKalem, seçili satırın kalem kimliğini verir; seçim yoksa boş.
    QString secimdekiKalem() const;

    ApiClient *m_api = nullptr;

    QJsonArray m_saticilar;
    QString    m_sellerId;

    QComboBox *m_satici = nullptr;
    QLineEdit *m_arama = nullptr;
    QComboBox *m_tur = nullptr;
    // m_anaKalem, ANA KALEM süzgeci. Kullanıcı "A4 Kağıt'ın altındakiler"
    // demek istediğinde adı yazmak zorunda kalmıyor.
    QComboBox *m_anaKalem = nullptr;
    QCheckBox *m_eksideki = nullptr;

    // m_aramaGecikme, her harfte istek atılmasını engelliyor.
    QTimer *m_aramaGecikme = nullptr;

    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;

    QComboBox   *m_sayfaBoyu = nullptr;
    QPushButton *m_oncekiBtn = nullptr;
    QPushButton *m_sonrakiBtn = nullptr;
    QLabel      *m_sayac = nullptr;

    // Satır işlemleri üst çubukta DEĞİL: satırın kendi İşlemler
    // menüsünde. Toplu hareket girişi ekranı sidebar'dan açılıyor.

    int m_offset = 0;
    int m_toplam = 0;
    int m_gorunen = 0;
};

#endif // ITEMLISTPAGE_H
