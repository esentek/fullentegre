// ROL:     DRIVING ADAPTER
//          Ana Ürünler ekranı: bizim sistemimizdeki ürünlerin listesi.
//
//          ÜRÜNÜN STOĞU KENDİ ALANI DEĞİL (ADR-0043): bağlı kalemlerin
//          defterinden okunuyor. Birden çok kaleme bağlı üründe en
//          kısıtlı kalem belirliyor ve o kalemin adı ipucunda duruyor.
// KALIP:   -

#ifndef PRODUCTLISTPAGE_H
#define PRODUCTLISTPAGE_H

#include <QHash>
#include <QJsonArray>
#include <QJsonObject>
#include <QWidget>

class ApiClient;
class GorselKutusu;
class ProductListingsPanel;
class QAbstractButton;
class QComboBox;
class QLabel;
class QLineEdit;
class QNetworkAccessManager;
class QResizeEvent;
class QShowEvent;
class QPushButton;
class QTableWidget;
class QTimer;

// ProductListPage, ürün listesi sayfası.
class ProductListPage : public QWidget
{
    Q_OBJECT

public:
    explicit ProductListPage(ApiClient *api, QWidget *parent = nullptr);

    // urunleriCiz, sunucudan gelen ürün dizisini tabloya yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // kolonları ve stok sütununu denetleyebiliyor.
    void urunleriCiz(const QJsonArray &urunler);

    // tablo ve sellerId, ekran testinin ölçmesi için.
    QTableWidget *tablo() const { return m_tablo; }

    // satiriAcKapat, ürün satırının altındaki ilan bölümünü açar ya da
    // kapatır.
    //
    // PUBLIC: ekran testi oku tıklamadan da açıp yerleşimi
    // denetleyebiliyor.
    void satiriAcKapat(const QString &productId);

    // acikSatir, o an açık olan ürünün kimliği; hiçbiri açık değilse
    // boş.
    QString acikSatir() const { return m_acikUrun; }

    // detaySatiri, ilan bölümünün tablodaki satır sırası; kapalıyken -1.
    int detaySatiri() const { return m_detaySatiri; }

    // ilanPaneli, seçili ürünün pazaryeri ilanları (change 20 · 8.1).
    //
    // AYRI BİR BÖLÜM, tabloya kolon olarak değil: bir üründe iki
    // satıcı × dört pazaryeri × üç varyant = yirmi dört ilan olabiliyor
    // ve bunu satıra sığdırmanın yolu yok.
    ProductListingsPanel *ilanPaneli() const { return m_ilanlar; }

    // ilanSayilariniUygula, ürün başına ilan sayısını İLAN kolonuna ve
    // satır rengine yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // hem sayıyı hem rengi denetleyebiliyor.
    void ilanSayilariniUygula(const QJsonObject &yanit);

    // ilanlariCiz, sunucudan gelen ilan yanıtını panele yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // satıcı başlıklarını ve düğme durumlarını denetleyebiliyor.
    void ilanlariCiz(const QString &urunBaslik, const QJsonObject &yanit);

    // kolonlariYerlestir, ÜRÜN kolonunu artan yere oturtur.
    //
    // PUBLIC: ekran testi gerçek bir pencere boyunda çağırıp
    // kolonların toplamını ölçebiliyor.
    void kolonlariYerlestir();

public slots:
    void yenile();

protected:
    void resizeEvent(QResizeEvent *olay) override;
    void showEvent(QShowEvent *olay) override;

signals:
    // urunDuzeltmeIstendi, satırın İşlemler menüsünden "Güncelle"
    // seçildiğinde doğar.
    void urunDuzeltmeIstendi(const QString &sellerId, const QString &productId);

    // yeniUrunIstendi, "+ Yeni Ürün" düğmesine basıldığında doğar.
    void yeniUrunIstendi(const QString &sellerId);

    // urunDetayiIstendi, satırdaki "Detaya Git" düğmesinden doğar.
    //
    // DÜZELTMEDEN AYRI SİNYAL: "Detaya Git" ana ürün sayfasına girecek,
    // ekleme formuna değil (tasarım notu §1). Sayfa yazılana kadar
    // mainwindow onu düzeltme formuna bağlıyor; sayfa gelince yalnız o
    // bağ değişiyor.
    void urunDetayiIstendi(const QString &sellerId, const QString &productId);

private slots:
    void urunleriYukle();
    void ilanlariYukle(const QString &productId, const QString &baslik);
    void urunuSil(const QString &productId, const QString &baslik);

private:
    void araYuzuKur();
    void saticilariYukle();
    void kategorileriYukle();
    void detayiKapat();
    void ilanSayilariniYukle();
    void satiriBoya(int row, bool ilanliMi);
    void detayYuksekliginiTazele();
    void detayiOlc();
    void gorseliYukle(const QString &adres, GorselKutusu *hedef);

    ApiClient *m_api = nullptr;

    QJsonArray m_saticilar;
    QString    m_sellerId;

    QComboBox *m_satici = nullptr;
    QComboBox *m_kategori = nullptr;
    QLineEdit *m_arama = nullptr;
    QTimer    *m_aramaGecikme = nullptr;

    QTableWidget *m_tablo = nullptr;

    // ── İlan bölümü (change 20) ──
    //
    // TEK PANEL, SATIR İÇİNE TAŞINIYOR: açılan ürün satırının altına
    // kaplayan bir satır ekleniyor ve kart o satıra konuyor. Her ürün
    // için ayrı panel kurmak yüz satırlık listede yüz panel ederdi.
    QWidget              *m_ilanKart = nullptr;
    QLabel               *m_ilanBaslik = nullptr;
    ProductListingsPanel *m_ilanlar = nullptr;

    // m_acikUrun, açık olan ürünün kimliği; m_detaySatiri onun altındaki
    // kaplayan satırın sırası.
    QString m_acikUrun;
    int     m_detaySatiri = -1;

    // m_oklar, ürün kimliğinden açma okuna. Satır sırası ekleme/silmeyle
    // kaydığı için sıra değil kimlik saklanıyor.
    //
    // OK KENDİ ÇİZDİĞİ BİR DÜĞME (ChevronDugmesi, .cpp içinde): başlık
    // onu tanımıyor, taban tipiyle saklanıyor.
    QHash<QString, QAbstractButton *> m_oklar;

    // m_islemGenisligi, İŞLEMLER kolonunun ölçülmüş genişliği.
    //
    // Üç düğmenin yazıyla birlikte kapladığı yer ekranın ölçekleme
    // oranına göre değiştiği için sabit verilemiyor; ilk satır
    // çizilirken ölçülüyor.
    int m_islemGenisligi = 300;

    // m_ilanRozetleri, ürün kimliğinden İLAN kolonundaki rozete. Sayı
    // ayrı bir sorgudan geldiği için satır çizildikten sonra
    // dolduruluyor.
    QHash<QString, QLabel *> m_ilanRozetleri;

    // m_gorselAgi, vitrin görsellerini indiren ağ yöneticisi. Satır
    // başına yeni bir yönetici kurmak yüz satırda yüz bağlantı havuzu
    // ederdi.
    QNetworkAccessManager *m_gorselAgi = nullptr;
    QLabel       *m_bos = nullptr;
    QLabel       *m_sayac = nullptr;
};

#endif // PRODUCTLISTPAGE_H
