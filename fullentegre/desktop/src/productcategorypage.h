// ROL:     DRIVING ADAPTER
//          Ürün Kategorileri ekranı: sattığımız ürünlerin sınıf ağacı.
//
//          ANA KALEMDEN AYRI (ADR-0043). Ana kalem depodaki kalemleri
//          gruplar ve stok toplamı taşır; bu ağaç sattığımız ürünleri
//          sınıflar ve stok taşımaz.
//
//          AĞAÇ İKİ KAYNAKTAN GELEBİLİYOR (ADR-0044): kurulumun kendi
//          kurduğu sistem ağacı ya da pazaryerinden gelen akıllı servis
//          ağacı. Hangisinin açık olduğunu ekran kendi tutmuyor, sunucuya
//          soruyor. TEK EKRANIN İKİ HÂLİ: iki ayrı sayfa yazılsa menüde
//          duruma göre görünüp kaybolan iki giriş olurdu.
// KALIP:   -

#ifndef PRODUCTCATEGORYPAGE_H
#define PRODUCTCATEGORYPAGE_H

#include <QJsonArray>
#include <QJsonObject>
#include <QWidget>

class ApiClient;
class CategoryChangeBanner;
class SmartCategoryBrowser;
class QComboBox;
class QLabel;
class QPushButton;
class QStackedWidget;
class QTreeWidget;
class QTreeWidgetItem;

// ProductCategoryPage, ürün kategorisi ağacını gösterir ve düzenler.
class ProductCategoryPage : public QWidget
{
    Q_OBJECT

public:
    explicit ProductCategoryPage(ApiClient *api, QWidget *parent = nullptr);

    // agaciCiz, sunucudan gelen SİSTEM ağacını çizer.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // ağacın kurulduğunu denetleyebiliyor.
    void agaciCiz(const QJsonArray &kategoriler);

    // kaynakAyariniUygula, aktif kaynağa göre sayfayı yeniden çizer.
    //
    // Ağ çağrısından ayrı ve public: ekran testi iki modu da verip
    // düğme durumlarını ve görünen tabloyu ölçebiliyor.
    void kaynakAyariniUygula(const QJsonObject &ayar);

    // Ekran testinin ölçtüğü parçalar.
    QTreeWidget          *agac() const { return m_agac; }
    QPushButton          *ayarlarDugmesi() const { return m_ayarlarBtn; }
    QPushButton          *bildirimDugmesi() const { return m_bildirimBtn; }
    QPushButton          *ekleDugmesi() const { return m_ekleBtn; }
    QPushButton          *duzeltDugmesi() const { return m_duzeltBtn; }
    QPushButton          *silDugmesi() const { return m_silBtn; }
    QStackedWidget       *yigin() const { return m_yigin; }
    SmartCategoryBrowser *akilliGorunum() const { return m_akilli; }
    CategoryChangeBanner *serit() const { return m_serit; }
    QString               aktifMod() const { return m_mod; }

public slots:
    void yenile();

private slots:
    void kategoriEkle();
    void kategoriDuzelt();
    void kategoriSil();

    // ayarlariAc, kaynak seçim penceresini açar.
    void ayarlariAc();

    // bildirimleriAc, pazaryeri kategori bildirimi penceresini açar.
    void bildirimleriAc();

private:
    void araYuzuKur();
    void kategorileriYukle();
    void saticilariYukle();

    // kaynagiYukle, hangi kaynağın açık olduğunu sunucuya sorar.
    void kaynagiYukle();

    // akilliSeviyeyiYukle, akıllı kaynaktan bir seviye ister.
    void akilliSeviyeyiYukle(const QString &ustKimlik);

    // akilliAra, arama metnini kaynağa gönderir. Metin boşsa bulunulan
    // seviyeye dönüyor.
    void akilliAra(const QString &metin);

    // degisiklikleriYukle, görülmemiş ağaç değişikliklerini ister.
    void degisiklikleriYukle();

    // dalCiz, bir kategori düğümünü ve altındakileri ağaca yazar.
    void dalCiz(const QJsonObject &kategori, QTreeWidgetItem *ust);

    // secilen, ağaçta işaretli kategoriyi verir; yoksa boş.
    QJsonObject secilen() const;

    // ustSecenekleri, üst kategori kutusunu dolduracak adları verir.
    //
    // KENDİSİ VE ALT AĞACI HARİÇ: kategori kendi altına taşınamıyor ve
    // seçeneği hiç göstermemek, seçtirip sonra reddetmekten iyi.
    void ustSecenekleriniDoldur(QComboBox *kutu, const QString &haricID) const;

    ApiClient *m_api = nullptr;

    // m_sellerId ekranda SEÇİLMİYOR: kategori ağacı satıcıya göre
    // değişen bir liste değil. Kimlik yalnız isteğin sahipliğini
    // kurmak için taşınıyor (ADR-0036).
    QString m_sellerId;

    // m_mod, açık kaynak: "system" ya da "smart". Sunucudan geliyor.
    QString m_mod;

    // m_kaynakAyari, sunucunun son verdiği ayar: mod + seçenek listesi.
    // Ayarlar penceresi bunu olduğu gibi kullanıyor.
    QJsonObject m_kaynakAyari;

    // m_akilliUst, akıllı modda bulunulan seviyenin üst kimliği.
    QString m_akilliUst;

    QStackedWidget       *m_yigin = nullptr;
    QTreeWidget          *m_agac = nullptr;
    QLabel               *m_bos = nullptr;
    QLabel               *m_sayac = nullptr;
    SmartCategoryBrowser *m_akilli = nullptr;
    CategoryChangeBanner *m_serit = nullptr;

    QPushButton *m_ayarlarBtn = nullptr;
    QPushButton *m_bildirimBtn = nullptr;
    QPushButton *m_ekleBtn = nullptr;
    QPushButton *m_duzeltBtn = nullptr;
    QPushButton *m_silBtn = nullptr;

    // m_duzKategoriler, sistem ağacının düz hâli: üst kutusunu
    // doldururken ve alt ağaç çıkarırken kullanılıyor.
    QJsonArray m_duzKategoriler;
};

#endif // PRODUCTCATEGORYPAGE_H
