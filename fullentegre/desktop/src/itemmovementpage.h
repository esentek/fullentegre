// ROL:     DRIVING ADAPTER
//          Tek kalemlik stok giriş / çıkış sayfası.
//
//          Kalem listesindeki satırın İşlemler menüsünden açılıyor. Toplu
//          Hareket Girişi ekranının yerine GEÇMİYOR: o ekran tek
//          teslimatta gelen on kalemi tek fişe yazmak için. Bu sayfa tek
//          kalem için ve kalem zaten seçilmiş olarak geliyor — satıcı, fiş
//          türü ve tarih yeniden sorulmuyor.
//
//          İKİ KİP, TEK SAYFA: giriş ve çıkış aynı iskeleti kullanıyor,
//          yalnız sorulan alanlar değişiyor. Çıkışta satın alma bilgisi
//          (tedarikçi, maliyet, link, KDV) hiç görünmüyor — çıkışta satın
//          alma yok.
// KALIP:   -

#ifndef ITEMMOVEMENTPAGE_H
#define ITEMMOVEMENTPAGE_H

#include <QJsonArray>
#include <QList>
#include <QJsonObject>
#include <QWidget>

class ApiClient;
class QComboBox;
class QFormLayout;
class QDateEdit;
class QLabel;
class QLineEdit;
class QPushButton;
class QTextEdit;
class QVBoxLayout;

// ItemMovementPage, bir kalemin stoğuna giriş ya da çıkış yapar.
class ItemMovementPage : public QWidget
{
    Q_OBJECT

public:
    explicit ItemMovementPage(ApiClient *api, QWidget *parent = nullptr);

    // ac, sayfayı belirli bir kalemle ve kiple doldurur.
    //
    // giris true ise stok girişi, false ise stok çıkışı.
    void ac(const QString &itemId, const QString &sellerId, bool giris);

signals:
    // kaydedildi, hareket yazıldığında doğar. Ana pencere kullanıcıyı o
    // kalemin düzeltme sayfasına götürüyor: kullanıcı girdiği değerlerin
    // kalemin üstünde durduğunu orada görüyor.
    void kaydedildi(const QString &itemId, const QString &sellerId);

private:
    void araYuzuKur();

    // satirEkle, forma bir alan koyar ve satırın KAPSAYICISINI döndürür.
    //
    // Kapsayıcı gerekiyor: kip değişince satır etiketiyle birlikte
    // görünüp kaybolmak zorunda ve QFormLayout satırı ancak kapsayıcıdan
    // bulunuyor.
    QWidget *satirEkle(QFormLayout *form, const QString &etiket,
                       const QString &ipucu, QWidget *alan);
    QWidget *satirEkle(QFormLayout *form, QLabel *etiket,
                       const QString &ipucu, QWidget *alan);

    // girisSatiri / cikisSatiri, satırı ekleyip ilgili kip listesine yazar.
    void girisSatiri(QFormLayout *form, const QString &etiket,
                     const QString &ipucu, QWidget *alan);
    void cikisSatiri(QFormLayout *form, const QString &etiket,
                     const QString &ipucu, QWidget *alan);

    // satiriGoster, satırı etiketiyle birlikte gösterir ya da gizler.
    void satiriGoster(QWidget *satir, bool goster);

    void yeniTedarikciEkle();
    void yeniMarkaEkle();

    void kipiTazele();

    // uretimSecildiMi, giriş türü kutusunda üretimin seçili olup olmadığı.
    bool uretimSecildiMi() const;

    // receteUyarisiniTazele, uyarı kutusunu duruma göre gösterir.
    void receteUyarisiniTazele();
    // kalemiYukle / listeleriYukle, DENEME sayısıyla çağrılıyor.
    //
    // İstek sessizce düşünce sayfa yarı dolu kalıyordu ve ancak kullanıcı
    // çıkıp yeniden girince düzeliyordu. Aynı tuzak birim kutusunda da
    // vardı; çözümü de aynı: birkaç kez yeniden dene, sonunda hatayı
    // ekranda söyle.
    void kalemiYukle(int deneme = 0);
    void listeleriYukle(int deneme = 0);
    void receteyiYukle();
    // secimleriUygula, kalemden gelen tedarikçi ve marka seçimini kutulara
    // yerleştirir.
    //
    // İKİ YERDEN çağrılıyor ve çağrılmak zorunda: kalem ile listeler AYRI
    // isteklerle geliyor ve hangisinin önce döneceği belli değil. Yalnız
    // kalem geldiğinde uygulanırsa liste sonra gelip kutuyu sıfırlıyor;
    // yalnız liste geldiğinde uygulanırsa kalem henüz okunmamış oluyor.
    void secimleriUygula();

    void kaydet();
    void gonder(bool onay);
    QJsonObject istekKur(QString *hata) const;

    ApiClient *m_api = nullptr;
    QString    m_itemId;
    QString    m_sellerId;
    bool       m_giris = true;

    // m_form, girilecek alanların düzeni.
    //
    // İŞARETÇİ SAKLANIYOR çünkü satırı etiketiyle birlikte gizlemek için
    // labelForField gerekiyor ve o yalnız düzenin kendisinden sorulabiliyor.
    // Satırın kapsayıcısından düzene ulaşmak İŞE YARAMIYOR: kapsayıcının
    // ebeveyni sayfanın kendisi ve sayfanın düzeni dıştaki dikey düzen.
    QFormLayout *m_form = nullptr;

    QJsonObject m_kalem;
    // m_kalemGeldi, kalemin okunup okunmadığı. Seçim ancak kalem geldikten
    // sonra uygulanabiliyor.
    bool m_kalemGeldi = false;
    QJsonArray  m_saticilar;

    QLabel *m_baslik = nullptr;
    QLabel *m_altBaslik = nullptr;

    // ── Salt okunur kimlik ──
    //
    // Stok kodu ve barkod BU SİSTEMİN ürettiği kodlar; hareket girerken
    // değiştirilmiyor. Değiştirilecekse kalemin kendi ekranından.
    QLabel *m_ad = nullptr;
    QLabel *m_stokKodu = nullptr;
    QLabel *m_barkod = nullptr;
    QLabel *m_birim = nullptr;
    QLabel *m_eldeki = nullptr;

    // m_tarih, SEVKİYAT TARİHİ: malın fiziken geldiği ya da çıktığı gün.
    //
    // Kaydın girildiği günle aynı olmak zorunda değil: mal dün geldiyse
    // dünün tarihi yazılıyor. Defter malın hareket ettiği günü anlatıyor,
    // kaydın girildiği günü değil.
    //
    // Varsayılanı BUGÜN: en sık durum bu ve kullanıcı her girişte tarih
    // doldurmuyor.
    QDateEdit *m_tarih = nullptr;

    // m_girisTuru, girişin NEREDEN geldiği: üretim mi tedarik mi.
    //
    // REÇETEDEN TÜRETİLMİYOR. Bir kalemin reçetesi olması onu her girişte
    // ÜRETTİĞİMİZ anlamına gelmiyor: aynı poşeti kendimiz de üretiyor
    // olabiliriz, hazır da alıyor olabiliriz. Soruyu kullanıcı
    // cevaplıyor.
    //
    // Varsayılan TEDARİK: sorulmadan kimsenin bileşeni eksilmiyor.
    QComboBox *m_girisTuru = nullptr;
    QWidget   *m_girisTuruSatiri = nullptr;

    QLabel    *m_miktarEtiket = nullptr;
    QLineEdit *m_miktar = nullptr;

    // ── Yalnız girişte görünen alanlar ──
    //
    // Ayrı bir kutuda DEĞİL, aynı formun satırları: ayrı kutu kendi etiket
    // kolonunu açıyor ve kutular öteki satırlardan farklı yerden
    // başlıyordu. Kip değişince bu listedeki satırlar birden gizleniyor.
    QList<QWidget *> m_girisSatirlari;
    QComboBox   *m_tedarikci = nullptr;
    QPushButton *m_yeniTedarikci = nullptr;
    QComboBox   *m_marka = nullptr;
    QPushButton *m_yeniMarka = nullptr;
    QLineEdit   *m_tedarikciBarkod = nullptr;
    QLineEdit   *m_birimMaliyet = nullptr;
    // m_uretimMaliyet, ÜRETİM girişinin birim maliyeti.
    //
    // Yalnız üretim seçiliyken görünüyor: tedarikte ödenen para birim
    // maliyetidir, üretim maliyeti değil. Kalemdeki değer varsayılan
    // geliyor, üstüne yazılabiliyor.
    QLineEdit   *m_uretimMaliyet = nullptr;
    QWidget     *m_uretimMaliyetSatiri = nullptr;
    QLineEdit   *m_satinAlmaLinki = nullptr;
    QComboBox   *m_kdv = nullptr;
    QLineEdit   *m_irsaliye = nullptr;

    // ── Yalnız çıkışta görünen alanlar ──
    //
    // Sebep listesi dört seçenek gösteriyor: Satış · Ziyan · Fire · Numune.
    // Fire seçilince ALTINDAKİ ikinci liste açılıyor, çünkü fire kendi
    // sebebiyle (yırtık, bozuk, makine hatası, son kullanma) kaydediliyor —
    // fire analizi o sebeplere göre gruplanıyor.
    QList<QWidget *> m_cikisSatirlari;
    QComboBox *m_sebep = nullptr;
    QWidget   *m_fireSatiri = nullptr;
    QComboBox *m_fireSebebi = nullptr;
    QLineEdit *m_sebepNotu = nullptr;

    // m_aciklama, hareketin kendi notu.
    //
    // TEK SATIR DEĞİL: buraya cümle yazılıyor ("Yazan Kağıt'tan alınıyor,
    // 500'lü topları kalmadığı için..."). Tek satırlık kutuda yazının
    // başı kayboluyordu.
    QTextEdit *m_aciklama = nullptr;

    // m_receteKutusu, reçetesi olan kalemde ne kadar bileşen düşeceğini
    // KAYDETMEDEN ÖNCE gösteriyor.
    //
    // Reçetesi olan kaleme giriş yapmak üretimdir: bileşenler düşüyor ve
    // üretim kaydı doğuyor. Kullanıcı "sadece stok ekliyorum" diye düşünüp
    // bileşenlerin azalmasına şaşırmamalı.
    QWidget     *m_receteKutusu = nullptr;
    QVBoxLayout *m_receteLayout = nullptr;
    QJsonArray   m_receteSatirlari;
    // m_receteVar, kalemin reçetesi olup olmadığı. Üretim seçeneği ancak
    // reçete varsa seçilebiliyor: reçetesiz kalemde düşecek bileşen yok.
    bool m_receteVar = false;

    QLabel      *m_hata = nullptr;
    QPushButton *m_kaydetBtn = nullptr;
};

#endif // ITEMMOVEMENTPAGE_H
