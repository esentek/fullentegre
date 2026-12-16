// ROL:     DRIVING ADAPTER
//          Asıl kalem formu: ana kalemin içeriğindeki BİR satırı doğuran ve
//          düzelten form.
//
//          İçerik kutusunun İÇİNDE, satırın yerinde açılıyor — ne sayfa
//          değiştiriyor ne pencere açıyor. Sebebi şu: kullanıcı ana kalemin
//          adını, kategorisini ve birimini yazmış durumda. Pencere açılsa o
//          bilgiler görünmez oluyor ve kullanıcı neyin içine kalem
//          eklediğini ekranda göremiyor.
//
//          Form kendi kabuğunu bilmiyor: yalnız "kaydedildi" ya da
//          "vazgeçildi" diye haber veriyor.
// KALIP:   -

#ifndef ITEMROWFORM_H
#define ITEMROWFORM_H

#include <QHash>
#include <QJsonArray>
#include <QJsonObject>

#include "formulabuilder.h"
#include <QList>
#include <QWidget>

class ApiClient;
class QComboBox;
class QFormLayout;
class QLabel;
class QLineEdit;
class QHBoxLayout;
class QPushButton;
class QTextEdit;
class QGridLayout;
class QVBoxLayout;

// ItemRowForm, bir içerik satırının bütün alanlarını gösterir.
//
// Satır ile form AYNI veriyi iki durumda gösteriyor: kapalıyken satır,
// açıkken form. O yüzden form hem veriyi alıyor (doldur) hem veriyi
// veriyor (satir).
class ItemRowForm : public QWidget
{
    Q_OBJECT

public:
    ItemRowForm(ApiClient *api, const QString &sellerId,
                const QString &anaKalemAdi, QWidget *parent = nullptr);

    // doldur, var olan bir satırı forma yazar. Boş nesne verilirse form
    // boş açılıyor (yeni kalem).
    void doldur(const QJsonObject &satir);

    // satir, formdaki hâli satır nesnesi olarak verir.
    QJsonObject satir() const;


    // denetle, zorunlu alanları sınar ve eksikse ekranda gösterir.
    //
    // PUBLIC: form bir sayfanın içine gömüldüğünde kendi kaydet düğmesi
    // olmuyor ve denetimi o sayfa yapıyor.
    bool denetle();

    // kendiDugmeleriniGizle, formun KENDİ İptal/Kaydet şeridini kaldırır.
    //
    // Form bir sayfanın içine gömüldüğünde o sayfanın kendi düğmeleri
    // var. İki düğme şeridi aynı ekranda durunca kullanıcı hangisinin
    // neyi kaydettiğini bilemiyor; gömülü formda şerit kalkıyor ve
    // kaydetme tek kapıdan geçiyor.
    void kendiDugmeleriniGizle();

    // miktarSorusuGerekli, eldeki miktarın değişip değişmediğini söyler.
    bool miktarSorusuGerekli() const;
    // miktarModunuAyarla, "correct" ya da "count" cevabını saklar.
    void miktarModunuAyarla(const QString &mod);

signals:
    void kaydedildi(const QJsonObject &satir);
    void vazgecildi();

private slots:
    void ozellikKutusunuAc();
    // bilesenEkle, var olan bir kalemi reçeteye ekler.
    void bilesenEkle();
    void yeniBirimEkle();
    void yeniMarkaEkle();
    void yeniTedarikciEkle();

private:
    void araYuzuKur();

    // listeleriYukle, birim / marka / tedarikçi listelerini çeker.
    //
    // deneme kaçıncı denemede olduğumuz. Liste alınamazsa kutu BOŞ kalıyor
    // ve birim zorunlu bir alan: kullanıcı kaydedemiyor ama neden
    // kaydedemediğini de göremiyor. Sunucu bir an için erişilemez olduğunda
    // (yeniden başlatma, ağ kesintisi) tam olarak bu oluyordu.
    void listeleriYukle(int deneme = 0);

    // listeleriTekrarDene, başarısız yüklemeyi bir süre sonra yineler.
    // Birkaç denemeden sonra pes edip hatayı EKRANA yazıyor.
    void listeleriTekrarDene(int deneme);
    void ozellikEkle(const QString &anahtar, const QString &deger,
                     const QString &tur,
                     const QJsonArray &formul = {});

    // birimCeviriciKutusu, üst şeritteki küçük hesap makinesi.
    //
    // Reçete miktarı bileşenin kendi biriminde yazılıyor; kullanıcı
    // çoğu zaman başka bir birimde düşünüyor.
    QWidget *birimCeviriciKutusu();

    // formulDegiskenleri, formül kurucusunda seçilebilen değişkenler:
    // bu formun alanları ve bu kalemin sayısal özellikleri.
    //
    // yalnizMiktar true ise KDV oranı ve kritik stok listeye girmiyor.
    // Toplam formülü onu kullanıyor: çıkan sayı bir MİKTAR olmak zorunda
    // ve orana oran katmak miktarı bozar.
    QList<FormulaVariable> formulDegiskenleri(bool yalnizMiktar = false) const;

    // alanDegerleri, formdaki alanların O ANKİ değerleri (anahtar -> metin).
    // Formül hesabı bunları okuyor.
    QHash<QString, QString> alanDegerleri() const;

    // ozellikDegerleri, bu kalemin özelliklerinin O ANKİ değerleri.
    //
    // Formül türündeki özellikler de çözülüyor: biri diğerini çağırabiliyor
    // ve çağrılanın değeri çağırandan önce bilinmek zorunda.
    QHash<QString, QString> ozellikDegerleri() const;

    // toplamiTazele, toplam satırındaki formülü ve SONUCU yeniden yazar.
    // Miktar, özellik ya da formül değişince çağrılıyor.
    void toplamiTazele();

    // kaynaklariYukle, formülde seçilebilen değerlerin ağacını çeker.
    void kaynaklariYukle();
    void ozellikleriCiz();
    // receteyiCiz, reçete satırlarını baştan çizer.
    void receteyiCiz();

    // satirEkle, etiket + (i) + alan üçlüsünü forma koyar.
    // satirEkle, etiketi KENDİ QLabel'ıyla koyan sürüm: yazısı sonradan
    // değişecek satır için.
    void satirEkle(QFormLayout *form, QLabel *etiket,
                   const QString &aciklama, QWidget *alan);

    void satirEkle(QFormLayout *form, const QString &etiket,
                   const QString &aciklama, QWidget *alan,
                   bool zorunlu = false);

    ApiClient *m_api = nullptr;
    QString    m_sellerId;
    QString    m_anaKalemAdi;

    // m_kaynak, forma yüklenen satırın ham hâli.
    //
    // NEDEN SAKLANIYOR: kalemin raf ve açıklama gibi bu formda SORULMAYAN
    // alanları var. Kaydetme bunları olduğu gibi geri gönderiyor; yoksa
    // formdan geçen her kalem o alanlarını kaybederdi.
    QJsonObject m_kaynak;

    QLineEdit *m_ad = nullptr;

    // m_adHatali, ad kutusunun ŞU AN kırmızı işaretli olup olmadığını
    // tutuyor. Olmadan her tuş vuruşunda stil temizleniyordu ve Qt her
    // seferinde formun stilini baştan hesaplıyordu.
    bool       m_adHatali = false;

    // m_listeTekrari, bir yineleme zaten kuyruğa alındı mı. Üç liste aynı
    // anda başarısız olunca üç yineleme kurulmasın diye.
    bool       m_listeTekrari = false;

    QLineEdit *m_stokKodu = nullptr;
    QLineEdit *m_barkod = nullptr;
    QComboBox *m_birim = nullptr;
    QPushButton *m_yeniBirim = nullptr;
    QLineEdit *m_baslangicMiktar = nullptr;
    // m_baslangicEtiket, miktar kutusunun yazısı.
    //
    // YENİ kalemde "Başlangıç miktarı": o an elde olan ve açılış hareketi
    // olarak yazılacak sayı. VAR OLAN kalemde "Eldeki miktar": kutu artık
    // bakiyeyi gösteriyor ve bakiye hareketlerin toplamı — her çıkışta
    // azalıyor. Aynı yazı ikisine birden uymuyordu ve kullanıcı düzeltme
    // ekranında "başlangıç" yazan kutuda güncel stoğu görüp şaşırıyordu.
    QLabel *m_baslangicEtiket = nullptr;

    // m_temsiliMiktar, eldeki miktarın altındaki açıklama düğmesi.
    QPushButton *m_temsiliMiktar = nullptr;
    QPushButton *m_iptalBtn = nullptr;

    // m_yuklenenMiktar, forma yüklendiğinde kutuda duran miktar.
    QString m_yuklenenMiktar;
    // m_miktarModu, eldeki miktar değişince ne yapılacağı:
    // "correct" bir önceki girişi düzelt, "count" yeni sayım gir.
    QString m_miktarModu = "correct";
    QHBoxLayout *m_dugmeSeridi = nullptr;
    QComboBox *m_tedarikci = nullptr;
    QPushButton *m_yeniTedarikci = nullptr;
    QComboBox *m_marka = nullptr;
    QPushButton *m_yeniMarka = nullptr;
    // m_tedarikciBarkod, TEDARİKÇİNİN kendi barkodu.
    //
    // m_barkod bizim bastığımız etiket, bu ise malın kutusunda yazan kod.
    // İkisi farklı şeyler ve biri ötekinin yerine geçmiyor. Markanın hemen
    // altında duruyor: üçü bir arada okunuyor.
    QLineEdit *m_tedarikciBarkod = nullptr;
    QLineEdit *m_birimMaliyet = nullptr;
    // m_uretimMaliyet, ÜRETTİRİRKEN ödenen birim fiyat.
    //
    // Birim maliyetinden ayrı: o satın alırken ödediğin, bu ürettirirken
    // ödediğin. Aynı kalemi bir gün hazır alıyorsun, bir gün
    // ürettiriyorsun; tek alana sıkıştırmak ikisinden birini bozardı.
    QLineEdit *m_uretimMaliyet = nullptr;
    QLineEdit *m_satinAlmaLinki = nullptr;
    QComboBox *m_kdv = nullptr;
    QLineEdit *m_kritikStok = nullptr;
    QTextEdit *m_aciklama = nullptr;

    // --- Özellikler ---
    //
    // Özellik satırı listede KUTU olarak yaşıyor: adı ve türü sabit,
    // DEĞERİ satır içinde düzeltilebiliyor. Eklemek yine küçük bir
    // kutudan geçiyor çünkü değer TÜRÜ bir kez sorulmak zorunda ve türü
    // satır içinde sormak satırı okunmaz hâle getiriyor.
    struct Ozellik {
        QString anahtar;
        QString deger;
        QString tur;        // "text", "number" ya da "formula"
        // formul, SISTEM DEGISKENI turundeki ozelligin belirtecleri.
        // Degeri kullanici yazmiyor; sunucu her okumada hesapliyor.
        QJsonArray formul;
        // yeni, satırın BU OTURUMDA eklendiğini söylüyor. Yalnız çerçeve
        // rengini belirliyor, sunucuya gitmiyor.
        bool    yeni = false;
    };
    QList<Ozellik> m_ozellikler;

    // m_toplamFormulu, "Ana kalem cinsinden toplam miktar" formülü.
    //
    // Ayrı bir mekanizma DEĞİL: kaydedilince sabit adlı bir FORMÜL
    // özelliğine dönüşüyor ve Ana Kalemler sayfasında o ad kolon açıyor.
    // --- Dış kaynaklar ---
    //
    // m_kaynaklar, formülde seçilebilen BÜTÜN değerlerin ağacı: ana kalem
    // → asıl kalem → değer. Sunucudan bir kez geliyor.
    //
    // m_disDegerler aynı ağacın hesap hâli: ekranda sonucu hesaplamak
    // için. İkisi ayrı çünkü biri seçicinin, öteki hesabın işi.
    QList<FormulaSourceGroup> m_kaynaklar;
    QHash<QString, QString>   m_disDegerler;

    // --- Reçete ---
    //
    // "Bu kalemden BİR ADET için hangi kalemden ne kadar gidiyor."
    //
    // ÖZELLİK DEĞİL ve karıştırılmaması gerekiyor: özellik bir sayı
    // söylüyor, reçete TÜKETİYOR. "Bir topta 100 yaprak var" özellik;
    // "bir poşet için 0,25 A4 gidiyor" reçete.
    //
    // REÇETE STOKTAN DÜŞÜRMÜYOR. Poşete üretim girişi yapılınca A4'ün
    // defteri değişmiyor; tüketim yalnız TEMSİLÎ olarak kaydın üstünde
    // donuyor. Bir kalemin reçetesi olması onu her girişte ürettiğimiz
    // anlamına gelmiyor. Gerçek düşüm sipariş geldiğinde oluyor.
    struct Bilesen {
        // itemId ya da groupId dolu; ikisi birden değil.
        //
        // KATEGORİ seçilirse tüketim o kategorinin havuzundan FIFO ile
        // düşüyor: ilk alınan marka önce tükeniyor. Kalem seçilirse yalnız
        // o kalemden.
        QString itemId;
        QString groupId;
        QString ad;

        // islem ve sayi, miktarın NASIL yazıldığı: "bir adedin" üstünde
        // işlem. "× 0,25" ile "÷ 4" aynı sonucu veriyor ve kullanıcı
        // hangisini düşünüyorsa onu yazıyor.
        QString islem;   // "*", "/", "+", "-", "%"
        QString sayi;

        // miktar, hesaplanmış sonuç: bir adet için gereken miktar.
        // Sunucuya giden bu.
        QString miktar;
        QString birimAdi;
        QString not_;

        // eklendi, satırın ONAYLANIP onaylanmadığı.
        //
        // Yeni seçilen bileşen TASLAK: işlem ve sayı girilip "Ekle"ye
        // basılana kadar reçeteye girmiyor. Onaylanmamış satır sunucuya
        // da gitmiyor. Ayrım olmadan yarım kalmış bir satır sessizce
        // kaydedilirdi.
        bool eklendi = false;

        // olcuKind ve olcuKey, miktarın HANGİ ÖLÇÜDE yazıldığı.
        //
        // "0,25" sayısının kalemin kendi birimi mi yoksa onun bir
        // sayısal özelliği mi olduğunu bu söylüyor. Seçilmeden satır
        // eklenemiyor: sistem tahmin ederse kullanıcı beklediği sayıyı
        // göremiyor.
        QString olcuKind;
        QString olcuKey;

        // olculer, bu bileşen için seçilebilecek ölçüler. Sunucudan
        // geliyor; hiçbir ölçü adı ekranda yazılı değil.
        QJsonArray olculer;
        bool       olculerGeldi = false;
    };

    // olculeriYukle, bir bileşenin ölçü seçeneklerini sunucudan ister.
    void olculeriYukle(const QString &itemId, const QString &groupId);

    // temsiliMiktariAc, "üretim sonucu temsilî miktar" penceresini açar.
    //
    // YALNIZ OKUR: stok üretimde düşmüyor, sipariş geldikçe düşüyor.
    void temsiliMiktariAc();

    // bilesenMiktari, "1 <işlem> sayı" hesabının sonucunu verir.
    //
    // Reçete miktarı ÜST KALEMİN BİR BİRİMİ için yazılıyor; işlem de o bir
    // birimin üstünde çalışıyor. "× 0,25" bir A4'ün çeyreği, "÷ 4" de aynı
    // şey. Boş dönerse sayı okunamadı.
    static QString bilesenMiktari(const QString &islem, const QString &sayi);
    QList<Bilesen> m_bilesenler;

    QGridLayout *m_receteLayout = nullptr;
    QLabel      *m_receteBos    = nullptr;

    QJsonArray m_toplamFormulu;
    // m_toplamOzet formülün okunur hâlini, m_toplamSonuc ekranda
    // hesaplanan sonucu gösteriyor.
    QLabel    *m_toplamOzet  = nullptr;
    QLabel    *m_toplamSonuc = nullptr;
    QGridLayout   *m_ozellikLayout = nullptr;
    QLabel        *m_ozellikBos = nullptr;

    QLabel *m_hata = nullptr;

    // m_ekleBtn, alt köşedeki onay düğmesi. Yazısı duruma göre değişiyor:
    // yeni satırda "Kalemi Ekle", düzeltmede "Kalemi Güncelle".
    QPushButton *m_ekleBtn = nullptr;

public:
    // kaydedildiGoster, kaydetme başarılı olunca DÜĞMENİN ÜSTÜNDE haber
    // verir: yazı yeşile dönüp "Güncellendi" der, kullanıcı formda bir
    // şeye dokununca eski hâline döner.
    //
    // Bildirim ekranın köşesinde değil burada: kullanıcı bastığı yere
    // bakıyor ve başka bir köşede beliren yazıyı çoğu zaman görmüyor.
    void kaydedildiGoster();
};

#endif // ITEMROWFORM_H
