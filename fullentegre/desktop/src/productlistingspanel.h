// ROL:     DRIVING ADAPTER
//          Ana Ürünler listesinde ürün satırı açılınca görünen bölüm:
//          satıcı → varyant → pazaryeri ilanları (change 20).
//
//          ÜÇ SEVİYE, İKİ GİRİŞ NOKTASI:
//            satıcı başlığı   — katlanır, giriş yok
//            varyant başlığı  — katlanır, stok/fiyat kutusu ve
//                               Toplu Güncelle'si var
//            pazaryeri satırı — katlanmaz, kendi stok/fiyat kutusu ve
//                               Güncelle'si var
//
//          TEK VARYANTLI ÜRÜNDE VARYANT BAŞLIĞI YAZILMIYOR. "Varyant 1"
//          diye bir satır, varyantsız üründe yalnız gürültü; stok ve
//          fiyat kutusu o zaman ürün satırında duruyor.
//
//          EKRANDA PAZARYERİ ADINA BAKAN KOŞUL YOK (ADR-0054 §3):
//          hangi işlemin açık olduğunu sunucudan gelen izin matrisi
//          söylüyor. Beşinci pazaryeri eklendiğinde bu dosya
//          değişmiyor.
// KALIP:   Composite (GoF, yapısal)

#ifndef PRODUCTLISTINGSPANEL_H
#define PRODUCTLISTINGSPANEL_H

#include <QHash>
#include <QJsonObject>
#include <QVector>
#include <QWidget>

class QAbstractButton;
class QCheckBox;
class QGridLayout;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QVBoxLayout;

// IlanSatiri, bir pazaryeri ilanının ekrandaki hâli.
//
// SATIR BAŞINA KUTULAR AYRI DURUYOR: stok ve fiyat satır bazında da
// yazılabiliyor ve Toplu Güncelle onların üstüne yazıyor. İkisini de
// tutmazsak hangi değerin gönderileceği belirsiz kalır.
struct IlanSatiri {
    QString publicationId;
    QString sellerId;
    QString variantId;
    QString channel;

    QCheckBox   *tik = nullptr;
    QLineEdit   *stok = nullptr;
    QLineEdit   *fiyat = nullptr;
    QPushButton *guncelleBtn = nullptr;
    QPushButton *islemlerBtn = nullptr;

    // pencereler, satırın ızgaradaki bütün hücreleri. Varyant
    // katlanınca hepsi birlikte gizleniyor: ızgarada satırın tamamını
    // tek hamlede saklayacak bir kap yok.
    QVector<QWidget *> pencereler;

    // hamStatu, pazaryerinin KENDİ statü adı. Çevrilmiyor
    // (ADR-0054 §1).
    QString hamStatu;

    // acikIsler, o statüde izin verilen işler; kapaliSebepler ise
    // kapalı olanların sebebi.
    QStringList             acikIsler;
    QHash<QString, QString> kapaliSebepler;
};

// VaryantBolumu, bir varyantın başlığı ve altındaki ilanlar.
struct VaryantBolumu {
    QString variantId;
    QString etiket;

    QWidget     *baslik = nullptr;
    QLineEdit   *stok = nullptr;
    QLineEdit   *fiyat = nullptr;
    QLabel      *sayac = nullptr;
    QPushButton *topluBtn = nullptr;

    QVector<int> satirlar;   // m_satirlar içindeki sıralar
};

// ProductListingsPanel, ürünün ilanlarını çizer.
class ProductListingsPanel : public QWidget
{
    Q_OBJECT

public:
    explicit ProductListingsPanel(QWidget *parent = nullptr);

    // ciz, sunucudan gelen ilan yanıtını panele yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // yerleşimi, tik kuralını ve düğme durumlarını denetleyebiliyor.
    void ciz(const QJsonObject &yanit);

    // varyantliMi, üründe birden çok varyant olup olmadığını söyler.
    //
    // ÜRÜN SATIRI BUNA BAKIYOR: tek varyantlıysa stok/fiyat kutusu
    // orada duruyor, çok varyantlıysa varyant başlıklarına iniyor.
    bool varyantliMi() const { return m_varyantlar.size() > 1; }

    // Ekran testinin ölçmesi için.
    QVector<QString> saticiBasliklari() const { return m_saticiAdlari; }

    // saticiGovdeleri, satıcı bölümlerinin gövdeleri. Ekran testi
    // hangisinin açık olduğunu buradan ölçüyor.
    QVector<QWidget *> saticiGovdeleri() const { return m_saticiGovdeleri; }

    // saticiOklari, satıcı başlıklarındaki açma okları. Ekran testi
    // tıklamayı bunlar üzerinden yapıyor.
    QVector<QAbstractButton *> saticiOklari() const { return m_saticiOklari; }
    QVector<VaryantBolumu> varyantlar() const { return m_varyantlar; }
    QVector<IlanSatiri> satirlar() const { return m_satirlar; }
    QTableWidget *gonderimTablosu() const { return m_gonderim; }
    QLabel *bosYazisi() const { return m_bos; }

    // topluGuncelle, verilen stok ve fiyatı TİKLİ satırlara yazar.
    //
    // ÜRÜN SATIRINDAKİ DÜĞME DE BUNU ÇAĞIRIYOR: tek varyantlı üründe
    // kutular orada duruyor ama yazma kuralı aynı.
    //
    // TİKSİZ SATIR HİÇ DEĞİŞMİYOR — ne kutusu ne gönderilen değer.
    void topluGuncelle(const QString &stok, const QString &fiyat);

signals:
    // ilanGuncellenmekIstendi, tek bir ilanın Güncelle düğmesine
    // basıldığında doğar.
    void ilanGuncellenmekIstendi(const QString &publicationId,
                                 const QString &stok,
                                 const QString &fiyat);

    // ilanIslemiIstendi, İşlemler menüsünden bir iş seçildiğinde doğar.
    void ilanIslemiIstendi(const QString &publicationId,
                           const QString &islem);

    // yerlesimDegisti, bir satıcı ya da varyant katlanıp açıldığında
    // doğar.
    //
    // PANELİ TAŞIYAN SATIR BOYUNU YENİDEN ÖLÇMEK ZORUNDA: panel
    // tablonun tek bir satırının içinde duruyor ve o satırın boyu
    // kendiliğinden küçülmüyor. Katlanan bölümden sonra satır eski
    // boyunda kalıp kocaman bir boşluk bırakıyordu.
    void yerlesimDegisti();

    // topluGuncellemeIstendi, tikli satırların listesiyle birlikte
    // doğar. Boş listeyle doğmuyor: tiksizken sunucuya gitmenin anlamı
    // yok.
    void topluGuncellemeIstendi(const QStringList &publicationIds,
                                const QString &stok, const QString &fiyat);

private:
    void temizle();

    // saticiyiAc, verilen satıcıyı açar ve ÖTEKİLERİ KAPATIR.
    //
    // AYNI ANDA TEK SATICI: iki satıcının yirmi dört satırı birlikte
    // açıkken kullanıcı hangi satıcıya baktığını kaybediyor.
    void saticiyiAc(QWidget *govde);

    QWidget *saticiBasligiKur(const QString &ad);
    void kolonBasliklariKur(QGridLayout *izgara, int izgaraSatiri);
    // varyantBasligiKur, varyant başlığını IZGARANIN KENDİ
    // KOLONLARINA yerleştirir.
    //
    // KAPLAYAN TEK PENCERE DEĞİL: varyantın stok ve fiyat kutusu,
    // altındaki ilan satırlarının STOK ve FİYAT kolonlarıyla aynı
    // hizada durmak zorunda. Kaplayan bir pencerede dururken hiza
    // tutmuyordu.
    VaryantBolumu varyantBasligiKur(const QJsonObject &varyant,
                                    QGridLayout *izgara, int izgaraSatiri);
    void ilanSatiriKur(const QJsonObject &ilan, const QString &sellerId,
                       QGridLayout *izgara, int izgaraSatiri, int &sira);
    void sayaclariTazele();
    void gonderimleriCiz(const QJsonArray &isler);

    QVBoxLayout *m_govde = nullptr;
    QLabel      *m_bos = nullptr;

    QVector<QString>       m_saticiAdlari;
    QVector<QWidget *>     m_saticiGovdeleri;
    QVector<QAbstractButton *> m_saticiOklari;
    QVector<VaryantBolumu> m_varyantlar;
    QVector<IlanSatiri>    m_satirlar;

    QTableWidget *m_gonderim = nullptr;
    QLabel       *m_gonderimBaslik = nullptr;
};

#endif // PRODUCTLISTINGSPANEL_H
