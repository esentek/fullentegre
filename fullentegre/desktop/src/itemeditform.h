// ROL:     DRIVING ADAPTER
//          Ana kalem formu. TEK form, üç kabukta yaşıyor:
//
//          SAYFA  — menüden "Yeni Kalem Ekle" ve listeden "Düzelt".
//                   Sayfa yığınına giriyor, sidebar açık kalıyor.
//
//          PENCERE — fiş satırındaki "+ Yeni Kalem Girişi". ALT GÖREV:
//                   açan ekranın yarım dolu formu ekranda duruyor ve
//                   kapanınca dönen kalemi kendi satırına yerleştirmek
//                   zorunda.
//
//          Üçüncü kapı bu sınıfın değil: ana kalemin içeriğindeki asıl
//          kalemler ItemRowForm ile, içerik kutusunun İÇİNDE açılıyor.
//
//          Kabuğu form seçmiyor: form yalnız "kaydedildi" ya da
//          "vazgeçildi" diye haber veriyor, ne yapılacağına açan taraf
//          karar veriyor.
// KALIP:   -

#ifndef ITEMEDITFORM_H
#define ITEMEDITFORM_H

#include <QWidget>
#include <QJsonArray>
#include <QJsonObject>
#include <QStringList>

class ApiClient;
class ItemContentBox;
class ItemRowForm;
class QCheckBox;
class QHBoxLayout;
class QTabBar;
class QTabWidget;
class QComboBox;
class QCompleter;
class QFormLayout;
class QLabel;
class QLineEdit;
class QPushButton;
class QRadioButton;
class QStringListModel;
class QTableWidget;
class QTimer;
class QVBoxLayout;

// ItemEditForm, ana kalem açma / düzeltme formu.
class ItemEditForm : public QWidget
{
    Q_OBJECT

public:
    // Yeni kalem açmak için.
    //
    // sellerId boş verilirse form satıcıyı kendi üst şeridinde soruyor.
    //
    // yol: formun üstünde gösterilecek yol (breadcrumb). İç içe açıldığında
    // hangi kalemden hangisine inildiği görünmek zorunda; boş verilirse yol
    // çubuğu çıkmıyor.
    ItemEditForm(ApiClient *api, const QString &sellerId,
                 const QStringList &yol = {}, QWidget *parent = nullptr);

    // Var olan kalemi düzeltmek için.
    static ItemEditForm *duzelt(ApiClient *api, const QString &sellerId,
                                const QString &itemId,
                                QWidget *parent = nullptr);

    // yeniPencerede, formu kendi penceresinde açar ve kapanmasını bekler.
    static QJsonObject yeniPencerede(ApiClient *api, const QString &sellerId,
                                     const QStringList &yol,
                                     QWidget *parent);

    // duzeltPencerede, var olan kalemi kendi penceresinde açar.
    static QJsonObject duzeltPencerede(ApiClient *api, const QString &sellerId,
                                       const QString &itemId,
                                       QWidget *parent);

    QJsonObject kaydedilenKalem() const { return m_kaydedilen; }

    // secilenTur, radyo düğmelerinden seçili türün sunucu kodunu verir.
    //
    // PUBLIC: ekran testi al-sat bileşeni seçilince gerçekten
    // "resale_good" döndüğünü denetliyor (ADR-0042).
    QString secilenTur() const;

signals:
    void kaydedildi(const QJsonObject &item);
    void vazgecildi();

    // icerikDegisti, içerik kutusunda satır eklenince / değişince /
    // silinince doğuyor.
    //
    // Sayfadan çıkılmıyor ama ARKADAKİ listeler bayatlıyordu: kullanıcı
    // burada kalem ekleyip Asıl Kalemler'e geçtiğinde eski listeyi
    // görüyordu.
    void icerikDegisti();

private slots:
    void kaydet();

private:
    void araYuzuKur();

    // temelBilgilerKutusu, ANA KALEMİN kimliği: ad ve tür.
    //
    // Birim, stok kodu ve barkod BURADA DEĞİL: onlar tedarikçiden gelen asıl
    // kalemin bilgisi ve içerik kutusundaki satırda duruyor. Ana kalemin
    // stok kodu kullanıcıya hiç sorulmuyor, otomatik üretiliyor.
    QWidget *temelBilgilerKutusu();

    // anaKalemIcerigiKutusu, ana kalemin içindeki asıl kalemler.
    QWidget *anaKalemIcerigiKutusu();

    // saticiSatiri, sayfanın en üstündeki satıcı şeridi.
    //
    // YALNIZ menüden açılan YENİ kalemde görünüyor. Diğer kapıda (fiş
    // satırı) satıcı geldiği ekrandan belli; orada sormak hem gereksiz hem
    // tehlikeli olurdu.
    QWidget *saticiSatiri();

    void saticilariYukle();

    // saticiRozetiniTazele, satıcı kartının baş harfini ve rengini seçime
    // göre günceller.
    void saticiRozetiniTazele();

    // saticiyiUygula, seçilen satıcıyı forma bağlar: birim listesi
    // o satıcıdan yeniden çekilir, içerik temizlenir.
    void saticiyiUygula(const QString &sellerId);

    // asilKalemKutusu, DÜZELTİLEN kalemin kendi alanlarını gösterir:
    // stok kodu, barkod, birim, başlangıç miktarı, tedarikçi, marka,
    // birim maliyeti, KDV, kritik stok ve özellikler.
    //
    // İçerik kutusundaki ItemRowForm'un AYNISI kullanılıyor, yeniden
    // yazılmıyor: aynı alanların iki kopyası olsaydı biri eksik kalırdı.
    //
    // YALNIZ var olan kalemde görünüyor; yeni kalemde gösterilecek bir
    // asıl kalem yok.
    QWidget *asilKalemKutusu();

    // hareketGecmisiKutusu, kalemin hareketlerini listeler.
    // YALNIZ var olan kalemde görünüyor: yeni kalemin hareketi yok.
    QWidget *hareketGecmisiKutusu();

    void listeleriYukle();
    void kalemiYukle();
    void gecmisiYukle();

public:
    // gecmisiCiz, hareket listesini TABLOYA çizer.
    //
    // İsteğin dışına ALINDI ve public: ekranın bu kısmı ağ olmadan
    // sınanabiliyor. Dokuz satır patlaması, boş düğme yazıları ve açılış
    // satırının düğmesiz kalması gibi hatalar ancak çizilmiş tabloya
    // bakarak yakalanıyor — uca bakarak değil.
    void gecmisiCiz(const QJsonArray &hareketler);

    // gecmisTablosu, çizilen tabloyu testin okuması için verir.
    QTableWidget *gecmisTablosu() const { return m_gecmis; }

private:

    // hareketDetayi, satırın detay penceresini açar.
    void hareketDetayi(const QString &movementId);

    // hareketiGeriAl, hareketi ters kayıtla kapatır — hareket HİÇ
    // olmamalıydı demektir.
    void hareketiGeriAl(const QString &movementId, const QString &ozet);

    // hareketiDuzelt, yanlış girilmiş hareketi düzeltir: ters kayıt ve yeni
    // doğrusu TEK işlemde yazılıyor.
    void hareketiDuzelt(const QJsonObject &hareket);
    void formuDoldur(const QJsonObject &item);

    // zorunluAlanlariDenetle, sorulan üç alanı sınar ve eksik olanı
    // ekranda işaretler. Stok kodu sınanmıyor: sorulmuyor ve sunucu
    // tarafından üretiliyor.
    bool zorunluAlanlariDenetle();

    static QWidget *ipucu(const QString &metin);

    void etiketliSatir(QFormLayout *form, const QString &etiket,
                       const QString &aciklama, QWidget *alan,
                       bool zorunlu = false);

    ApiClient *m_api = nullptr;
    QString    m_sellerId;
    QString    m_itemId;          // boşsa yeni kalem
    QStringList m_yol;
    QJsonObject m_kaydedilen;

    // m_yuklenen, düzeltilen kalemin sunucudan gelen ham hâli.
    //
    // NEDEN SAKLANIYOR: raf, açıklama, marka, KDV gibi alanlar artık bu
    // formda SORULMUYOR — asıl kalemin bilgisi oldular. Kaydetme onları
    // olduğu gibi geri gönderiyor; yoksa bu formdan geçen her ana kalem o
    // alanlarını kaybederdi.
    QJsonObject m_yuklenen;

    QLabel *m_baslik = nullptr;

    // --- Satıcı seçimi ---
    bool       m_saticiSecilebilir = false;
    QComboBox *m_satici = nullptr;
    QWidget   *m_saticiKap = nullptr;
    QWidget   *m_saticiKart = nullptr;
    QLabel    *m_saticiRozet = nullptr;
    QWidget   *m_icerik = nullptr;   // satıcı seçilene kadar kapalı
    QLabel    *m_saticiUyari = nullptr;

    // --- Temel bilgiler ---
    QLineEdit *m_ad = nullptr;

    // m_adHatali, ad kutusunun ŞU AN kırmızı işaretli olup olmadığını
    // tutuyor. Olmadan her tuş vuruşunda stil temizleniyordu ve Qt her
    // seferinde sayfanın stilini baştan hesaplıyordu.
    bool m_adHatali = false;

    // --- Ad önerileri ---
    //
    // Kutu SERBEST METİN olmaya devam ediyor: öneri yalnız yazmayı
    // kısaltıyor. Seçmek var olan kalemi AÇMIYOR, yalnız adı kutuya
    // yazıyor — aynı adda ikinci bir ana kalem açılabilir ve bu bilerek
    // böyle (ad tekil değil, yalnız stok kodu tekil).
    QCompleter       *m_adTamamlayici = nullptr;
    QStringListModel *m_adOnerileri = nullptr;

    // m_adAramaGecikme, her harfte sunucuya istek atılmasını engelliyor.
    // Liste sayfasındaki arama kutusuyla aynı kalıp.
    QTimer *m_adAramaGecikme = nullptr;

    // m_adTumunuGoster, bir sonraki aramanın TAM listeyi isteyip
    // istemediği. "Tüm Ana Kalemleri Gör" satırına basılınca bir seferlik
    // açılıyor, listede gezinme bitince kapanıyor.
    bool m_adTumunuGoster = false;

    // m_adSecimYapildi, az önce listeden bir ad SEÇİLDİĞİNİ tutuyor.
    //
    // Seçimden sonra açılır liste kapanıyor ve odak kutuya geri dönüyor;
    // odak olayı yeni bir arama başlatıp listeyi tekrar açıyordu. Ekranda
    // yanıp sönme olarak görünen şey buydu.
    bool m_adSecimYapildi = false;

    // m_adTumunuGorSatiri, listenin sonundaki "Tüm Ana Kalemleri Gör (N)"
    // satırının METNİ.
    //
    // Saklanıyor çünkü seçim geldiğinde o satırın ad mı yoksa düğme mi
    // olduğu ancak metin karşılaştırmasıyla anlaşılıyor: QCompleter
    // satırlara tür bilgisi taşımıyor.
    QString m_adTumunuGorSatiri;

    // m_adAramaMetni, son aramanın yapıldığı metin. "Tüm Ana Kalemleri
    // Gör" seçilince kutuya geri yazılıyor.
    QString m_adAramaMetni;



    // tumAnaKalemleriGoster, bütün ana kalemleri kendi penceresinde açar.
    void tumAnaKalemleriGoster();

    void adOnerileriniKur();
    void adOnerileriniAra();

    // eventFilter, Ana Kalem Adı kutusuna odaklanıldığını yakalıyor.
    //
    // QLineEdit odak için sinyal vermiyor; liste daha hiçbir harf
    // yazılmadan açılmak zorunda olduğu için olay doğrudan dinleniyor.
    bool eventFilter(QObject *nesne, QEvent *olay) override;

    // Dört tür ve ekrandaki sıra (ADR-0042). Sıra sunucudaki
    // domain.AllItemTypes ile aynı olmak zorunda; iki yerde ayrışırsa
    // ekran dört seçenek gösterip sunucu üçünü kabul eder hâle geliyor.
    QRadioButton *m_turUretim = nullptr;
    QRadioButton *m_turAlSat = nullptr;
    QRadioButton *m_turSarf = nullptr;
    QRadioButton *m_turIsletme = nullptr;

    // --- Ana kalem içeriği ---
    ItemContentBox *m_icerikKutusu = nullptr;
    // m_icerikBilgi, içerik kutusunun başlık şeridi. Kutu gizlenince o da
    // gizleniyor; yoksa başlık tek başına ortada kalıyor.
    QWidget *m_icerikBilgi = nullptr;

    // m_basariDugmesi, SON BASILAN kaydetme düğmesi. Başarı haberi onun
    // üstünde veriliyor; boşsa haber asıl kalem formunun kendi düğmesine
    // gidiyor. Kullanıcı bastığı yere bakıyor.
    QPushButton *m_basariDugmesi = nullptr;

    // --- Asıl kalem bilgileri ---
    //
    // Düzeltmede gösteriliyor: listedeki satır çoğunlukla bir ASIL kalem
    // ve onun kendi alanları ana kalem formunda hiç yok.
    QWidget    *m_asilKap = nullptr;
    ItemRowForm *m_asilForm = nullptr;

    // --- Hareket geçmişi ---
    QWidget      *m_gecmisKap = nullptr;
    QTableWidget *m_gecmis = nullptr;
    QLabel       *m_gecmisBos = nullptr;

    // m_kapanmislariGoster, kapanmış hareketlerin de listelenmesi.
    //
    // VARSAYILANI KAPALI: bir düzeltme üç satır ediyor (asıl · tersi ·
    // doğrusu) ve kullanıcı günlük işte yalnız yaşayan hareketi görmek
    // istiyor. Kapanmış satırlar silinmiyor, yalnız gizleniyor; bakiye de
    // değişmiyor çünkü kapanmış hareket ve tersi birbirini sıfırlıyor.
    QCheckBox *m_kapanmislariGoster = nullptr;

    // m_yonSekmeleri, giriş ve çıkış listelerini ayıran sekmeler.
    QTabBar *m_yonSekmeleri = nullptr;
    // m_ustSatir, sekmelerin ve süzgeç kutusunun paylaştığı satır.
    QHBoxLayout *m_ustSatir = nullptr;
    // m_gecmisHam, sunucudan gelen listenin ham hâli. Sekme değişince
    // yeniden çizim buradan yapılıyor; ikinci istek atılmıyor.
    QJsonArray m_gecmisHam;

    // m_sekmeler, sayfanın üst sekmeleri: temel bilgiler / hareket
    // geçmişi.
    QTabWidget *m_sekmeler = nullptr;

    // m_eskiMiktar ve m_birimAdi, eldeki miktar sorusunda gösterilen
    // "şu kadardı → bu kadar oldu" şeridinin kaynağı.
    QString m_eskiMiktar;
    QString m_birimAdi;

    QPushButton *m_kaydetBtn = nullptr;
    // m_kaydetYazisi, satır formu açılmadan önceki düğme yazısı.
    // Form kapanınca geri yazılıyor: "Kaydet" ile "Güncelle" ayrı
    // sayfalarda kullanılıyor ve sabit bir yazıya dönülemiyor.
    QString m_kaydetYazisi;
    QLabel *m_hata = nullptr;
};

#endif // ITEMEDITFORM_H
