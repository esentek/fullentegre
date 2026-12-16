// ROL:     DRIVING ADAPTER
//          "Ana kalem içeriği" kutusunun gövdesi: ana kalemin içindeki
//          asıl kalemler.
//
//          İki iş birden yapıyor ve ikisi ayrı kurallara tabi:
//            BİRİNCİ SEVİYE  düzenlenebilir — bu kalemin kendi içeriği
//            ALT SEVİYELER   salt okunur    — başka kalemlerin içeriği
//
//          Birinci seviye satırı YERİNDE düzeltiliyor: "Güncelle" satırın
//          altında aynı formu açıyor. Alt seviyeyi buradan düzenlemek başka
//          bir kalemin içeriğini değiştirmek demek ve o kalem başka
//          ürünlerde de kullanılıyor olabilir; düzeltme o kalemin kendi
//          ekranından yapılıyor.
// KALIP:   Composite (GoF, yapısal) — ağacın her düğümü aynı arayüzle

#ifndef ITEMCONTENTBOX_H
#define ITEMCONTENTBOX_H

#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QStringList>
#include <functional>
#include <QWidget>

class ApiClient;
class ItemRowForm;
class QHBoxLayout;
class QLabel;
class QPushButton;
class QTreeWidget;
class QVBoxLayout;
class QTreeWidgetItem;

// ItemContentBox, ana kalemin içerik satırlarını gösterir ve düzenler.
class ItemContentBox : public QWidget
{
    Q_OBJECT

public:
    ItemContentBox(ApiClient *api, const QString &sellerId,
                   QWidget *parent = nullptr);

    // kalemiAyarla, kutunun hangi ana kaleme ait olduğunu söyler.
    //
    // Yeni kalemde boş: kalem henüz yok, satırlar yalnız bellekte duruyor
    // ve ana kalem kaydedildikten sonra yazılıyor.
    void kalemiAyarla(const QString &itemId);

    // anaKalemiAyarla, satır formunun üst şeridinde yazacak adı ve toplam
    // satırının başlığında kullanılacak birimi verir.
    void anaKalemiAyarla(const QString &ad, const QString &birimAdi);

    // AnaKalemAdiSaglayici, sayfadaki ANA KALEM ADINI veren işlev.
    //
    // Ana kalem bir KALEM DEĞİL, kategori: stok kodu, bakiyesi, hareketi
    // yok. O yüzden ayrıca açılmıyor; adı asıl kalemle birlikte sunucuya
    // gidiyor ve sunucu kategoriyi bul-ya-da-aç yapıyor.
    using AnaKalemAdiSaglayici = std::function<QString()>;

    void anaKalemAdiSaglayiciAyarla(AnaKalemAdiSaglayici islev);

    // turuAyarla, ana kalemin türünü verir.
    //
    // Asıl kalem türünü ANA KALEMDEN alıyor: satır formu türü sormuyor ve
    // sorması da gerekmiyor — "üretim bileşeni" bir ana kalemin içindeki
    // asıl kalem de üretim bileşeni. Sorulsaydı kullanıcı her satırda aynı
    // cevabı vermek zorunda kalırdı.
    void turuAyarla(const QString &tur);

    // saticiyiAyarla, hangi satıcının kalemleri arasında arayacağını
    // değiştirir.
    //
    // Satıcı değişince satırlar SİLİNİYOR: kalemler bir satıcıya ait
    // (ADR-0036) ve eski satıcının kalemi yeni satıcının içeriğine
    // giremiyor.
    void saticiyiAyarla(const QString &sellerId);

    // satirlariYukle, sunucudan gelen birinci seviye satırları yerleştirir.
    void satirlariYukle(const QJsonArray &lines);

    // satirlar, kaydedilecek satırları döndürür: her biri
    // {component_item_id, quantity, note}.
    QJsonArray satirlar() const;

    // formAcikMi, satır formunun açık olup olmadığını söyler.
    bool formAcikMi() const { return m_acikForm != -2; }

    // acikFormuKaydet, açık satır formunu kaydeder.
    //
    // Doğrulama geçmezse false döner ve form açık kalır: sayfa da
    // kaydetmiyor, yoksa kullanıcının yazdığı satır sessizce kaybolurdu.
    bool acikFormuKaydet();

    // yeniKalemler, henüz sunucuda olmayan satırların kalem gövdelerini
    // döndürür.
    //
    // Normalde BOŞ dönüyor: satır formu kaydedilince asıl kalem hemen
    // sunucuda açılıyor ve satır kimliğini orada alıyor. Bu metot yalnız
    // yazma başarısız olduğunda elde kalanı görmek için duruyor.
    QJsonArray yeniKalemler() const;

signals:
    // degisti, satır eklenince / silinince / değişince doğuyor.
    void degisti();

    // formDurumu, satır formu AÇILINCA true, KAPANINCA false doğuyor.
    //
    // Sayfanın alt düğme şeridi buna bakıyor: form açıkken "Kaydet"
    // yerine "Kalemi Ekle" yazıyor ve o düğme önce formu kapatıyor.
    // Formun KENDİ düğmeleri yok; iki kat İptal/Kaydet şeridi üst üste
    // duruyordu ve kullanıcı hangisine basacağını bilemiyordu.
    void formDurumu(bool acik);

    // kalemEkraniIstendi, bir ALT SEVİYE satırının sonundaki geçiş
    // düğmesine basıldığında doğuyor. O ekranı açan taraf ItemEditForm.
    void kalemEkraniIstendi(const QString &itemId);

public slots:
    // kalemiSatiraYerlestir, seçiciden ya da açılan pencereden dönen kalemi
    // satır olarak ekliyor.
    void kalemiSatiraYerlestir(const QJsonObject &item);

private slots:
    void satirAcildi(QTreeWidgetItem *item);

private:
    // yenidenCiz, ağacı m_satirlar'dan baştan kuruyor.
    //
    // NEDEN BAŞTAN: kolon kümesi satırlara bağlı — sayısal özellikler kolon
    // açıyor. Satır eklenince kolonlar değişebiliyor ve tek tek hücre
    // güncellemek bu durumda indeks kaymasına açık. Listede en çok birkaç
    // satır oluyor, baştan çizmek ucuz.
    void yenidenCiz();

    // kolonlariBelirle, sabit kolonların üstüne listedeki SAYI türündeki
    // özelliklerin kolonlarını ekliyor.
    void kolonlariBelirle();


    void altSeviyeYukle(QTreeWidgetItem *item);

    // formuAc, satır formunu açıyor. indeks -1 ise yeni kalem.
    //
    // Kutuda EN ÇOK BİR form açık: ikinci "Güncelle" birincisini kapatıyor.
    // İki açık form aynı anda düzenlenirse hangisinin kaydedilmediği
    // kullanıcıya görünmüyor.
    void formuAc(int indeks);
    void formuKapat();

    // isaretiTazele, düzeltilen satırı listede işaretler.
    void isaretiTazele();

    // boyutuAyarla, ağacı satır sayısına göre boyutlandırır ve içerik
    // boşken gizler.
    void boyutuAyarla();

    void toplamlariCiz();
    void toplamiHizala();

    // normalize, sunucudan gelen satırı ya da seçiciden gelen kalemi tek
    // biçime çeviriyor: {component_item_id, quantity, note, item{...}}.
    static QJsonObject satirdanNormalize(const QJsonObject &line);
    static QJsonObject kalemdenNormalize(const QJsonObject &item);

    ApiClient *m_api = nullptr;
    QString    m_sellerId;
    QString    m_itemId;

    // m_anaKalemAdiVer, sayfadaki ana kalem adını veren işlev.
    AnaKalemAdiSaglayici m_anaKalemAdiVer;
    QString    m_anaKalemAdi;
    QString    m_anaKalemBirimi;

    // m_anaKalemTuru, asıl kalem açılırken kullanılan tür. Ana kalemden
    // geliyor; satır formu türü sormuyor.
    QString    m_anaKalemTuru = QStringLiteral("production_component");

    // satiriSunucuyaYaz, satır formundan dönen asıl kalemi SUNUCUYA yazar.
    //
    // Kalem burada açılıyor, ana kalem kaydedilirken değil: satır
    // kaydedilir kaydedilmez gerçek bir kalem olmak zorunda, yoksa stok
    // kodu (sunucu üretiyor) ve kimliği ekranda boş kalıyor ve içerik
    // satırı hiçbir şeye bağlanamıyor.
    //
    // Sayfa vazgeçilirse ortada sahipsiz bir asıl kalem kalıyor. Zararsız:
    // hareketi ve üstü olmadığı için Kalemler listesinden silinebiliyor.
    void satiriSunucuyaYaz(int hedef, const QJsonObject &satir);


    // m_satirlar, birinci seviye satırların TEK doğru kaynağı. Ağaç bunun
    // çizimi; ağaçtan okunan tek şey miktar kutuları.
    QList<QJsonObject> m_satirlar;

    // m_sayiKolonlari, sayısal özelliklerin kolon adları. Sıra sabit
    // tutuluyor ki yeniden çizimde kolonlar yer değiştirmesin.
    QStringList m_sayiKolonlari;

    // m_acikForm: -2 kapalı, -1 yeni kalem, >=0 o indeksteki satır.
    int          m_acikForm = -2;
    ItemRowForm *m_form = nullptr;
    QWidget     *m_formKabi = nullptr;
    QVBoxLayout *m_formLayout = nullptr;
    QLabel      *m_formBaslik = nullptr;

    QTreeWidget *m_agac = nullptr;

    // Toplam şeridi ağacın DIŞINDA, tablonun altında. Ağacın son satırı
    // olduğunda kalem satırı sanılıyordu; ayrı şerit olunca tablonun
    // bittiği yer görünüyor. Hücreleri kolon genişliklerini izliyor.
    QWidget      *m_toplamSerit = nullptr;
    QHBoxLayout  *m_toplamLayout = nullptr;
    QList<QLabel *> m_toplamHucre;

    QPushButton *m_yeniBtn = nullptr;
    QLabel      *m_bos = nullptr;
};

#endif // ITEMCONTENTBOX_H
