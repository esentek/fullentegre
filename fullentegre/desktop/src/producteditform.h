// ROL:     DRIVING ADAPTER
//          Tekil Ürün Ekle / Ürünü Güncelle formu.
//
//          ÜRÜN KALEMDEN AYRI BİR KAYIT (ADR-0043). Bu form satışın
//          dilini soruyor: satış başlığı, marka, etiketler, açıklama,
//          görseller, kategori.
//
//          BARKOD, FİYAT VE KDV ÜRÜN DÜZEYİNDE DEĞİL (change 19):
//          satılan birim varyant, o yüzden o alanlar varyant kutusunda.
//
//          KANAL ADI GEÇMİYOR. Kanal listesi, kanal rengi ve ürün
//          yükleme desteği VERİDEN geliyor; kanal kuralı yalnız sunucu
//          tarafındaki adaptörde duruyor. Form adaptöre "bu değerleri
//          göndersem ne gider" diye soruyor ve dönen cevabı gösteriyor.
// KALIP:   -

#ifndef PRODUCTEDITFORM_H
#define PRODUCTEDITFORM_H

#include <functional>

#include <QHash>
#include <QTimer>
#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QMap>
#include <QPixmap>
#include <QSet>
#include <QStringList>
#include <QWidget>

class ApiClient;
class QCheckBox;
class QGridLayout;
class QComboBox;
class QFrame;
class QToolButton;
class CategoryDropdown;
class InfoPopup;
class QLabel;
class QLineEdit;
class QPushButton;
class QStackedWidget;
class QTableWidget;
class QTextEdit;
class QVBoxLayout;

// ProductEditForm, ürün tanımlama formu.
class ProductEditForm : public QWidget
{
    Q_OBJECT

public:
    explicit ProductEditForm(ApiClient *api, QWidget *parent = nullptr);

    // yeniUrun, formu boş olarak açar.
    void yeniUrun(const QString &sellerId);

    // yeniUrun(), satıcıyı KENDİ çözer.
    //
    // Menüden doğrudan gelindiğinde elde satıcı kimliği olmuyor; ürün
    // listesinden gelen yolda oluyor. Kimliksiz açılan form hiçbir şey
    // yüklemiyordu: kategori, marka, ürün sahibi ve kanal kutularının
    // hepsi boş kalıyor ve sebebi hiçbir yerde yazmıyordu.
    //
    // Katalog FİRMAYA ait (ADR-0048): burada seçilecek bir satıcı yok,
    // firmanın kendi kaydı kullanılıyor.
    void yeniUrun();

    // doluMu, formda kullanıcının girdiği bir şey var mı. Sayfa
    // değiştirilip dönüldüğünde formun silinmemesi için.
    bool doluMu() const;

protected:
    bool eventFilter(QObject *nesne, QEvent *olay) override;

public:

    // yeniAcilanKalemiBagla, kalem ekranında açılan kalemi ürüne bağlar.
    void yeniAcilanKalemiBagla(const QJsonObject &kalem);

    // firmaYanitiniUygula, firma sorgusunun yanıtını forma uygular.
    // Testten de çağrılıyor: sunucusuz testte ağ yanıtı hiç gelmiyor.
    void firmaYanitiniUygula(bool ok, const QJsonArray &sellers);

    // urunuDuzelt, var olan ürünü yükleyip formu doldurur.
    void urunuDuzelt(const QString &sellerId, const QString &productId);

    // urunDetayiniAc, ürünü DETAY KİPİNDE açar.
    //
    // EKLEME FORMUNDAN FARKI: ürün artık pazaryerlerinde yayında.
    // Kategori, sistem kodu, barkod ve satıcı kodu kilitleniyor —
    // ilan açıldıktan sonra barkod pazaryerindeki kaydın kimliği,
    // değişirse o ilanla bağımız kopuyor. Kategori eşleşmesi ve
    // gönderim şablonu kutuları da kalkıyor: ilk gönderimde
    // kullanıldılar, bir daha değişmiyorlar.
    void urunDetayiniAc(const QString &sellerId, const QString &productId);

    // detayKipiniAc, formu detay kipine geçirir — ÜRÜN YÜKLEMEDEN.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: kipin ne yaptığı (kilitler,
    // kalkan bölüm, düğme adları) yüklenen veriye bağlı değil, ekran
    // testi onu sunucusuz denetleyebiliyor.
    void detayKipiniAc();

    // detayKipinde, ekran testinin ölçmesi için.
    bool detayKipinde() const { return m_detayKipi; }

    // sekmeSeridi, detay kipindeki iki sekme. Ekran testi buradan
    // okuyor.
    QWidget *sekmeSeridi() const { return m_sekmeSerit; }

    // duzeltmeKipinde, formun var olan bir ürünü düzelttiğini söyler.
    //
    // SAYFA TAZELEME KANCASI BUNA BAKIYOR: düzeltme yüklenirken araya
    // girip formu sıfırlarsa kayıt yeni ürün olarak açılır ve ekranda
    // bir varyant fazla görünür.
    bool duzeltmeKipinde() const { return !m_urunId.isEmpty(); }

    // Ekran testinin ölçmesi için.
    QPushButton  *kaydetDugmesi() const { return m_kaydetBtn; }
    QPushButton  *kanallaraEkleDugmesi() const { return m_kanallaraBtn; }
    // kalemTablosu, BİR VARYANTIN kalem tablosu (ADR-0049 §1).
    QTableWidget *kalemTablosu(int sira) const;
    QLabel       *kalemBosSatiri(int sira) const;
    // varyantStokKutusu, sunucunun hesapladığı stoğu gösteren salt
    // okunur kutu (ADR-0049 §2).
    QLineEdit    *varyantStokKutusu(int sira) const;
    int           gorselSayisi() const { return m_gorseller.size(); }
    QLineEdit    *baslikKutusu() const { return m_baslik; }
    // sistemKoduKutusu, kullanıcının İÇ KODU (ADR-0051 §1). Ürünün
    // alanı: bütün varyantlar aynı kodu paylaşıyor.
    QLineEdit    *sistemKoduKutusu() const { return m_sistemKodu; }
    QComboBox    *kategoriKutusu() const { return m_kategori; }
    QComboBox    *sahipKutusu() const { return m_sahip; }
    QLineEdit    *gorselUrlKutusu() const { return m_gorselUrl; }
    QLabel       *gorselSayaci() const { return m_gorselSayac; }
    QLabel       *gorselHataSatiri() const { return m_gorselHata; }
    QLabel       *eksikSatiri() const { return m_eksikSatir; }

    // ── Kategori kaynağı (ADR-0044) ──
    //
    // Sistem modunda kategori bir AÇILIR KUTU: kendi ağacımız küçük ve
    // tamamı listeye sığıyor. Akıllı modda kutu yerine SEÇ DÜĞMESİ var:
    // yirmi binden fazla kategori açılır kutuya sığmıyor.
    QStackedWidget *kategoriYigini() const { return m_kategoriYigin; }
    // akilliKategoriKutusu, kategori ARAMA kutusu. Seçilen kategori
    // de burada yazıyor: aranan yer ile seçilen yer aynı.
    QLineEdit      *akilliKategoriKutusu() const { return m_akilliKategoriArama; }
    CategoryDropdown *kategoriPaneli() const { return m_kategoriPaneli; }
    QLabel         *akilliKategoriUyarisi() const { return m_akilliKategoriUyari; }
    QString         kategoriModu() const { return m_kategoriMod; }

    // kategoriKaynaginiUygula, kategori alanını aktif kaynağa göre kurar.
    void kategoriKaynaginiUygula(const QJsonObject &ayar);

    // akilliKategoriyiSec, seçilen uç kategoriyi forma yazar.
    void akilliKategoriyiSec(const QJsonObject &kategori);

    // akilliKategoriUyarisiniYaz, seçilen uç kategorinin eşleşme durumunu
    // kategori alanının altına yazar (ADR-0046).
    void akilliKategoriUyarisiniYaz(const QJsonObject &kategori);


    // ── Varyantlar (change 19) ──
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi varyantı doğrudan
    // kurup kanal satırlarının üretildiğini ölçebiliyor.

    // varyantEkle, boş bir varyant kutusu açar ve sırasını döner.
    int varyantEkle();
    int varyantSayisi() const { return m_varyantlar.size(); }
    QPushButton *varyantEkleDugmesi() const { return m_varyantEkleBtn; }


    QLabel      *varyantBosSatiri() const { return m_varyantBos; }

    // varyantKutusu, sıradaki varyantın kutusunu döner (1'den başlıyor).
    QWidget *varyantKutusu(int sira) const;

    // varyantAlani, varyantın bir alanını döner: "barcode",
    // "merchant_sku", "list_price", "sale_price", "stock", "vat_rate",
    // "label", "system_code".
    QLineEdit *varyantAlani(int sira, const QString &alan) const;
    // varyantKatlamaDugmesi, varyantın kendi katlama oku.
    QToolButton *varyantKatlamaDugmesi(int sira) const;

    // varyantKimligi, kayıttan okunan varyant kimliği (ADR-0052).
    QString varyantKimligi(int sira) const;
    void    varyantKimliginiYaz(int sira, const QString &kimlik);

    // kanalSatirlariniAc, "Ekle" düğmesinin karşılığı: varyantın kanal
    // satırlarını açar. Satırlar ÜRÜN YÜKLEME DESTEĞİ OLAN kanallar
    // için üretiliyor; hangisine gerçekten gideceğine Kanallar
    // bölümündeki seçim karar veriyor.
    void kanalSatirlariniAc(int sira);

    // kanalSatiri, varyantın bir kanal satırını döner.
    QWidget *kanalSatiri(int sira, const QString &kanal) const;
    QLineEdit *kanalAlani(int sira, const QString &kanal,
                          const QString &alan) const;
    QLabel *kanalAlanBilgisi(int sira, const QString &kanal,
                             const QString &alan) const;
    QPushButton *kanalDuzenleDugmesi(int sira, const QString &kanal) const;
    QLabel *kanalNotSatiri(int sira, const QString &kanal) const;
    QPushButton *barkodBilgiDugmesi(int sira) const;
    QLabel *barkodKatalogSatiri(int sira) const;

    // ── Veriden gelen listeler ──
    //
    // Hepsi public ve ağ çağrısından ayrı: ekran testi sunucunun yerine
    // geçip aynı JSON'u veriyor.

    // kanallariCiz, kanal listesini çizer.
    //
    // Her kayıt: channel, label, color, product_upload (bool),
    // product_upload_note. Renk VERİDEN geliyor; gelmezse kanal kodundan
    // türetiliyor. Kodda kanal adı geçen koşul YOK.
    void kanallariCiz(const QJsonArray &kanallar);

    // kanalKutusu, bir kanalın kutusunu döner.
    QWidget  *kanalKutusu(const QString &kanal) const;
    // detayKipiniUygula, detay kipinin kilitlerini ve düğmelerini
    // forma geçirir.
    void detayKipiniUygula();

    // varyantKilitleriniUygula, varyant ve pazaryeri satırlarındaki
    // kilitleri kurar. Varyantlar sonradan da çizildiği için ayrı.
    void varyantKilitleriniUygula();

    // ilanDurumlariniUygula, pazaryeri satırlarını ilan durumuna göre
    // açar ya da kapatır.
    //
    // ORTAK GÜNCELLEME YALNIZ SATIŞTAKİ İLANLAR İÇİN: arşivdeki,
    // onaydaki ve pasifteki ilanın her birinin kendi süreci var ve
    // tek düğmeyle hepsini birden güncellemek mümkün değil. Onlar
    // satır satır, kendi işlem menüsünden yönetiliyor.
    void ilanDurumlariniUygula(const QJsonObject &yanit);

    // ilanDurumlariniYukle, ilan durumlarını sunucudan ister.
    void ilanDurumlariniYukle();

    // kapsamKartiniKur, sayfanın kapsamını anlatan kartı kurar.
    void kapsamKartiniKur();

    // saticiSayfasiniKur, ikinci sekmenin sayfasını kurar.
    void saticiSayfasiniKur();

    // sekmeyiSec, iki sekme arasında geçiş yapar.
    void sekmeyiSec(bool ortak);

    // saticiSecimleriniTazele, satıcı ve pazaryeri açılır kutularını
    // o ürünün gerçek ilanlarından doldurur.
    void saticiSecimleriniTazele();

    // pazarSecimleriniTazele, seçili satıcının hesabı olan
    // pazaryerlerini yazar.
    void pazarSecimleriniTazele();

    // secileniAc, seçilen satıcı-pazaryeri çiftinin ilanını açar.
    void secileniAc();

    // secileniCiz, o ilanın durumunu, değiştirilebilir alanlarını ve
    // yapılabilir işlemlerini çizer.
    //
    // TAMAMI VERİDEN: ekranda pazaryeri adına bakan tek bir koşul yok
    // (ADR-0054 §3). Sunucu her ilan için şu altısını dönüyor, ekran
    // onları çiziyor:
    //
    //   external_status   pazaryerinin KENDİ değeri, çevrilmiyor
    //   status_group      aktif · onay · pasif
    //   status_detail     onay_bekliyor · revize_gerekli · tukendi ·
    //                     fiyat_gerekli · kilitli · arsivde ·
    //                     satisa_kapali
    //   status_reason     satışa durdurulma / ret sebebi, varsa
    //   editable_fields   o durumda değiştirilebilen alanlar
    //   allowed_actions   o durumda yapılabilen işlemler
    //   blocked_actions   yapılamayanlar ve SEBEPLERİ
    //
    // Beşinci pazaryeri eklendiğinde bu dosya değişmiyor.
    void secileniCiz(const QJsonObject &ilan, const QString &kanal,
                     bool ilanVar);

    QCheckBox *kanalSecimKutusu(const QString &kanal) const;
    QCheckBox *kanalSaticiKutusu(const QString &kanal,
                                 const QString &saticiId) const;
    QLabel   *kanalDestekYazisi(const QString &kanal) const;

    // kanalKategoriKutusu, bir pazaryerinin kategori açılır kutusu.
    // Sistem kategorisi seçilince eşleşmeden kendiliğinden doluyor.
    QLineEdit *kanalKategoriKutusu(const QString &kanal) const;
    QString    kanalKategoriKimligi(const QString &kanal) const;

    // kanalKategoriPaneliniAc, o pazaryerinin kategori ağacını açar.
    //
    // PUBLIC: ekran testi paneli fare olayı üretmeden açıyor.
    void kanalKategoriPaneliniAc(const QString &kod);
    QLabel    *kanalKategoriYolu(const QString &kanal) const;
    QLabel   *kanalBosSatiri() const { return m_kanalBos; }
    QLabel   *kosulluEslesmeUyarisi() const { return m_kosulluUyari; }
    QString   kanalRengi(const QString &kanal) const;

    // kanalOzellikleriniCiz, bir kanalın öznitelik formunu çizer.
    //
    // Zorunlular ÜSTTE ve açık, opsiyoneller KAPALI ve sayısı başlıkta.
    // Varyant yapan öznitelik VARYANT BAŞINA bir satır.
    void kanalOzellikleriniCiz(const QString &kanal, const QJsonObject &form);
    QWidget     *kanalZorunluKutusu(const QString &kanal) const;
    QLabel      *kanalKategoriUyarisi(const QString &kanal) const;
    QLabel      *kanalZorunluBasligi(const QString &kanal) const;
    // kanalOzellikKutusu, bir özniteliğin kutusu. varyantSira sıfırsa
    // öznitelik varyant başına sorulmuyor demek.
    QComboBox   *kanalOzellikKutusu(const QString &kanal,
                                    const QString &oznitelikKimlik,
                                    int varyantSira = 0) const;
    QPushButton *kanalOpsiyonelBasligi(const QString &kanal) const;
    QWidget     *kanalOpsiyonelKutusu(const QString &kanal) const;

    // kanalSaticilariniCiz, kanalın satıcılarını ve şablonlarını çizer.
    //
    // Her kayıt: id, name, templates[{id,name}]. Şablonu olmayan satıcı
    // uyarılıyor ve şablonun nereden ekleneceği yazılıyor.
    void kanalSaticilariniCiz(const QString &kanal, const QJsonArray &saticilar);

    // kanalSaticilariniUygula, pazaryeri kodundan satıcı listesine olan
    // eşlemeyi bütün kutulara yazar.
    void kanalSaticilariniUygula(const QJsonObject &kanalBasina);

    // kanalKurallariniUygula, pazaryeri alan kurallarını ⓘ'lere yazar.
    void kanalKurallariniUygula(const QJsonArray &kurallar);

    // kanalOnizlemesiniUygula, sunucunun türettiği değerleri satırlara
    // yazar. Testten de çağrılıyor.
    void kanalOnizlemesiniUygula(int sira, const QJsonArray &degerler);
    QWidget *kanalSaticiKutusu(const QString &kanal) const;

    // kanalDegerleriniCiz, sunucudan gelen kanal kurulumunu satırlara
    // yazar: hesaplanmış değerler, elle yazılmış işaretleri ve
    // notices. SESSİZ KIRPMA YOK.
    void kanalDegerleriniCiz(const QJsonObject &kurulum);

    // barkodKatalogSonucunuCiz, /catalog/barcode-catalog yanıtını
    // varyantın ⓘ işaretine ve satırına yazar.
    void barkodKatalogSonucunuCiz(int sira, const QJsonObject &sonuc);

    // urunSahipleriniCiz, ürün sahibi kutusunu doldurur.
    void urunSahipleriniCiz(const QJsonArray &sahipler);

    // istekKur, formu sunucu isteğine çevirir. Eksik alan varsa hata
    // metnini döndürüyor.
    //
    // PUBLIC: ekran testi ağ çağrısı yapmadan hangi alanın gittiğini
    // okuyor. Sessizce düşen bir alan ancak böyle yakalanıyor.
    QJsonObject istekKur(QString *hata) const;

    // kalemleriCiz, BİR VARYANTIN kalem bağlarını tabloya yazar
    // (ADR-0049 §1).
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi tabloyu doldurup
    // kolon genişliklerini ölçebiliyor.
    void kalemleriCiz(int sira, const QJsonArray &kalemler);

    // eksikleriYenile, alt satırdaki eksik listesini ve düğmelerin
    // pasifliğini günceller.
    void eksikleriYenile();

signals:
    void kaydedildi();
    void vazgecildi();

    // aktarimSablonlariIstendi, "Aktarım Şablonları'ndan ekle" yazısının
    // yanındaki kısa yol. Menüye gitmeyi ekran değil ana pencere biliyor.
    void aktarimSablonlariIstendi();

    // yeniKalemIstendi, "+ Yeni Kalem Ekle" kısa yolu.
    void yeniKalemIstendi(const QString &sellerId);

private slots:
    void kalemEkle(int sira);
    void kaydet();
    // eksikler, doldurulmamış zorunlu alanları listeler. pazaraGonder
    // true ise gönderim için gerekenler de aranıyor.
    QStringList eksikler(bool pazaraGonder) const;
    void hataGoster(const QString &metin);
    void hatayiTemizle();
    void kaydetmeyiBaslat(bool kanallarDa);
    void gorselleriYukle(std::function<void(bool)> bitti);
    void kanallaraKaydet();

private:
    void araYuzuKur();
    void kategorileriYukle();
    void kategoriKaynaginiYukle();
    void markalariYukle();
    void sahipleriYukle();

    // kanalSaticilariniYukle, pazaryeri kutularının altındaki satıcı
    // listesini sunucudan getirir.
    void kanalSaticilariniYukle();
    void kanalKurallariniYukle();
    void kanalOnizlemesiniIste(int sira);
    void kanalBilgiSimgeleriniTazele();
    void kanalSablonlariniYukle();
    void kanalSaticilariniDagit();
    void kategoriPaneliniAc();
    void firmayiCozVeAc();
    void formuAc(const QString &sellerId);
    void durumSeridiniGoster(const QString &mesaj);
    void durumSeridiniGizle();
    void kanallariYukle();
    void formuTemizle();

    // ── Etiketler ──

    // ── Görseller ──
    //
    // İLK GÖRSEL VİTRİN: pazaryerleri ilanın kapağını listenin ilk
    // görselinden alıyor, o yüzden sıra anlamlı.
    void gorselDosyalariEkle(const QStringList &yollar);
    void gorselUrlEkle();
    void gorselleriCiz();
    void gorselUyarisi(const QString &metin);


    // kanalIstegiKur, kanal kurulumu isteğini kurar: hedefler ve YALNIZ
    // ELLE YAZILAN değerler.
    QJsonObject kanalIstegiKur() const;

    void sunucuyaGonder(QJsonObject istek, bool kanallarDa);
    void kanalKurulumunuGonder(const QString &urunId);

    // gonderimEngelleriniGoster, gönderim işi AÇILMAYAN hedefleri
    // hedef başına bir satır olarak yazar (change 20 · 8.4).
    //
    // TRUE dönerse engel var ve sayfa değişmiyor: kullanıcı sebebi
    // okumadan ekrandan çıkarsa eksikliği hiç görmez.
    bool gonderimEngelleriniGoster(const QJsonObject &kurulum);

    // barkoduKatalogdaAra, varyantın barkodunu kanalların kataloğunda
    // sorar.
    void barkoduKatalogdaAra(int sira);



    // Gorsel, formda duran tek bir görsel.
    //
    // yerel=true ise kaynak bir dosya yolu, değilse bir adres.
    struct Gorsel {
        QString kaynak;
        bool    yerel = true;
        QPixmap onizleme;

        // kimlik, yüklenen dosyanın SUNUCUDAKİ kimliği.
        //
        // YEREL YOL SUNUCUYA GÖNDERİLMİYOR (ADR-0036 §16): sunucunun
        // dosya yolunu istemci yazamamalı. Dosya önce yükleme ucuna
        // gidiyor, uç kimliği dönüyor, ürün kaydına o kimlik giriyor.
        QString kimlik;
    };

    // Kanal, veriden gelen bir kanal kaydı.
    //
    // RENK DE VERİDEN: kanal kaydı renk taşımıyorsa kanal kodundan
    // türetiliyor. Kodda kanal adı geçen koşul yazılmıyor.
    struct Kanal {
        QString kod;
        QString ad;
        QString renk;
        bool    urunYukleme = true;
        QString urunYuklemeNotu;

        // bagli, bu pazaryerinde hesabı olan en az bir firma olduğunu
        // söyler. Bağlantı listesinden geliyor; kodda pazaryeri adı
        // geçen koşul yok.
        bool    bagli = false;
    };

    // KanalSatiri, bir varyantın bir kanaldaki değerleri.
    //
    // SATIR (VARYANT × KANAL) DÜZEYİNDE: ürün düzeyinde tutulsaydı çok
    // varyantlı üründe yalnız ilk varyantın değeri saklanırdı.
    struct KanalSatiri {
        QString kanal;
        QWidget *kap = nullptr;
        QMap<QString, QLineEdit *> alanlar;

        // alanBilgileri, alan başına ⓘ simgesi. O alanın değeri kanal
        // kuralı yüzünden değiştiyse sebebi ipucunda yazıyor.
        QMap<QString, QLabel *> alanBilgileri;

        // alanNotlari, sunucunun o alan için döndürdüğü not. Kural
        // metninin önünde duruyor: değerin ne olduğu, kuralın ne
        // dediğinden daha acil.
        QMap<QString, QString> alanNotlari;

        // turetilmisDegerler, sunucunun o alan için hesapladığı değer.
        // "Elle yazıldı mı" kararı buna bakıyor: ortak değere bakılsaydı
        // kanal son eki de kullanıcı yazmış sayılırdı.
        QMap<QString, QString> turetilmisDegerler;

        // tik, DETAY KİPİNDE o pazaryerine gönderilip
        // gönderilmeyeceğini söyler.
        //
        // "Sistemde ve Pazaryerlerinde Güncelle" YALNIZ TİKLİ
        // satırlara gidiyor: kullanıcı bir pazaryerindeki ilana
        // dokunmak istemeyebilir ve dokunmamanın yolu tiki kaldırmak.
        QCheckBox *tik = nullptr;

        // durumRozet, PAZARYERİ DURUMU — pazaryerinin kendi kelimesi
        // (ADR-0054 §1), çevrilmiyor.
        QLabel *durumRozet = nullptr;

        // kutuKap, satırın ve altındaki not satırının kabı. Satırları
        // yeniden sıralamak (satıştakiler üstte) bunun üzerinden
        // yapılıyor.
        QWidget *kutuKap = nullptr;

        // guncellenebilir, o ilanın stok/fiyat güncellemesini kabul
        // edip etmediği. İZİN MATRİSİNDEN geliyor (ADR-0054 §3);
        // ekranda pazaryeri adına bakan koşul yok.
        bool guncellenebilir = false;

        QPushButton *duzenleBtn = nullptr;
        QLabel *notlar = nullptr;

        // "ETKİN" DİYE BİR DURUM YOK: satırı olan pazaryerine ürün
        // gidiyor. Gidemeyecek olan hiç satır açmıyor, kararı
        // kanalSatirininEtkinligi veriyor.
        // elleYazilan, kullanıcının kendi yazdığı alanlar. Ortak değer
        // değişse bile korunuyorlar.
        QSet<QString> elleYazilan;
        bool acik = false;
    };

    // Varyant, formdaki bir varyant kutusu.
    // KalemSatiri, ürünün bir kaleme bağı.
    struct KalemSatiri {
        QString itemId;
        QString ad;
        QString stokKodu;
        QString birim;
        QString bakiye;
        QLineEdit *miktar = nullptr;
    };

    struct Varyant {
        QWidget *kutu = nullptr;
        QLabel  *baslik = nullptr;
        QMap<QString, QLineEdit *> alanlar;
        QPushButton *ekleBtn = nullptr;
        QPushButton *barkodBilgi = nullptr;
        QLabel  *barkodKatalog = nullptr;
        // KALEM BAĞI VARYANTTA (ADR-0049 §1): her varyantın kendi
        // kalemleri ve adetleri var. Satılan birim varyant ve
        // pazaryeri stoğu barkod başına soruluyor; bağ üründe
        // kalsaydı bütün varyantlar aynı sayıyı gösterirdi.
        QTableWidget *kalemTablo = nullptr;
        QLabel       *kalemBos = nullptr;
        QList<KalemSatiri> kalemler;

        // stok, PAZARYERİNE AÇILAN miktar (ADR-0050 §1). Kullanıcı
        // giriyor; sistem hesaplamıyor.
        QLineEdit *stok = nullptr;

        // kalemStok, bağlı kalemlerin defterinden HESAPLANAN sayıyı
        // yazan satır. İki sayı yan yana duruyor çünkü farkı kullanıcı
        // yönetiyor (ADR-0050 §2).
        QLabel *kalemStok = nullptr;

        // varyantGuncelleBtn, DETAY KİPİNDE varyantın kendi kaydet
        // düğmesi. YALNIZ BİZDE yazıyor, pazaryerine gitmiyor.
        QPushButton *varyantGuncelleBtn = nullptr;

        QWidget *kanalKap = nullptr;
        QList<KanalSatiri> kanalSatirlari;

        // katlaBtn ve govde, varyantın kendi katlama düğmesi ve
        // gövdesi. Her varyant ayrı ayrı kapanabiliyor; yeni varyant
        // eklendiğinde ötekiler kendiliğinden kapanıyor.
        QToolButton *katlaBtn = nullptr;
        QWidget     *govde = nullptr;

        // kimlik, KAYITTAKİ varyantın kimliği (ADR-0052).
        //
        // GERİ GÖNDERİLİYOR: gönderilmezse sunucu bunu yeni varyant
        // sayıyor, eski satır siliniyor ve kimliğe bağlı kanal yayını
        // ile öznitelik değerleri onunla birlikte düşüyor. Yeni
        // varyantta boş.
        QString kimlik;

        // kanalSatirlariAcildi, kullanıcının "Ekle"ye bastığını söyler.
        //
        // SATIR SAYISINDAN AYRI: bağlı pazaryeri yokken "Ekle" basılmış
        // olsa bile liste boş kalıyor. Bu bayrak olmasaydı bağlantılar
        // sonradan geldiğinde o varyantın satırları hiç açılmazdı.
        bool kanalSatirlariAcildi = false;
    };

public:
    // varyantlar, ekran testinin pazaryeri satırlarını ölçmesi için.
    //
    // STRUCT'TAN SONRA: Varyant burada tanımlandığı için erişimci de
    // burada duruyor.
    const QList<Varyant> &varyantlar() const { return m_varyantlar; }

    // varyantKimliginiYazTest ve ilanDurumlariniUygulaTest, AĞ
    // ÇAĞRISINDAN AYRI giriş noktaları: sunucusuz testte ilan
    // durumlarının satırlara nasıl yansıdığı denetleniyor.
    void varyantKimliginiYazTest(int sira, const QString &kimlik)
    { varyantKimliginiYaz(sira, kimlik); }
    void ilanDurumlariniUygulaTest(const QJsonObject &yanit)
    { ilanDurumlariniUygula(yanit); }

private:

    // KanalKutusu, Kanallar bölümündeki bir kanal kutusu.
    struct KanalKutusu {
        QString kanal;
        QWidget *kutu = nullptr;
        QCheckBox *secim = nullptr;
        QWidget *govde = nullptr;
        // kategori, O PAZARYERİNİN kategori kutusu.
        //
        // AÇILIR KUTU DEĞİL, TIKLANAN KUTU: pazaryeri ağaçları binlerce
        // kategori taşıyor ve hiçbiri tek listeye sığmıyor. Kutuya
        // tıklanınca o pazaryerinin ağacı arama kutusuyla açılıyor.
        QLineEdit *kategori = nullptr;
        QLabel *kategoriYol = nullptr;

        // kategoriKimlik, seçili kategorinin pazaryerindeki kimliği.
        // Kutuda AD yazıyor; kayda giden bu.
        QString kategoriKimlik;

        // kategoriOzellikKimlik, öznitelik şeması en son hangi kategori
        // için çekildi. Aynı kategori için ikinci kez istenmesin diye.
        QString kategoriOzellikKimlik;

        // kategoriUyari, O PAZARYERİNE ait eşleşme uyarısı.
        //
        // KUTUNUN GÖVDESİNİN DIŞINDA duruyor: gövde ancak pazaryeri
        // seçilince açılıyor, uyarı ise seçmeden önce görünmeli.
        QLabel *kategoriUyari = nullptr;
        QWidget *zorunluKap = nullptr;
        QLabel  *zorunluBaslik = nullptr;
        QPushButton *opsiyonelBaslik = nullptr;
        QWidget *opsiyonelKap = nullptr;
        QWidget *saticiKap = nullptr;
        QLabel *destekYazi = nullptr;
        // ozellikFormu, sunucudan gelen öznitelik şeması. SAKLANIYOR:
        // sonradan varyant eklenince varyant başına sorulan alanların
        // yeniden çizilmesi gerekiyor ve şemayı kanaldan bir daha
        // istemek hız sınırını yiyor.
        QJsonObject ozellikFormu;
        // Öznitelik alanları: anahtar "<oznitelikKimligi>#<varyantSira>".
        QMap<QString, QComboBox *> ozellikler;
        // Satıcı seçimleri ve şablonları.
        QMap<QString, QCheckBox *> saticiSecimleri;
        QMap<QString, QComboBox *> saticiSablonlari;
    };

    void kalemSatiriEkle(int sira, const QJsonObject &kalem,
                         const QString &miktar);

    // kalemTablosununBoyunuAyarla, tabloyu satır sayısı kadar yükseltir.
    void kalemTablosununBoyunuAyarla(Varyant &v);

    const Varyant *varyant(int sira) const;
    Varyant *varyant(int sira);
    const KanalKutusu *kanal(const QString &kod) const;
    KanalKutusu *kanal(const QString &kod);
    void varyantBasliklariniYenile();
    void kanalSatiriniCiz(Varyant &v, KanalSatiri &s);
    // kanalSatirininEtkinligi, o pazaryerine ürün gidip gidemeyeceğini
    // ve gidemiyorsa sebebini söyler.
    QString kanalAdiniBul(const QString &kod) const;
    void bilgiBalonunuAc(QWidget *simge);
    void kanalKutulariniTazele();
    void kanalKategorileriniUygula();
    void kanalUyarisiniYaz(const KanalKutusu &kk, const QString &metin);
    void kanalKategorisiniSec(const QString &kod, const QString &kimlik,
                              const QString &ad, const QString &yol);
    void kanalOzellikleriniIste(const QString &kod);
    void kanalSatirininEtkinligi(const Kanal &k, bool *etkin,
                                 QString *sebep) const;
    // kanalSatirlariniTazele, bağlantı listesi gelince satırların
    // sönük/etkin durumunu yeniden hesaplar.
    void kanalSatirlariniTazele();
    void kanalSatirininKipiniUygula(KanalSatiri &s);
    void ozellikSatirlariniYenile();

    ApiClient *m_api = nullptr;

    QString m_sellerId;
    // m_urunId boşsa YENİ ürün; doluysa düzeltme.
    QString m_urunId;

    QLabel    *m_baslikEtiket = nullptr;
    QLineEdit *m_baslik = nullptr;
    QLineEdit *m_sistemKodu = nullptr;
    QTextEdit *m_aciklama = nullptr;
    QPushButton *m_aiBtn = nullptr;
    QLabel *m_durumSeridi = nullptr;
    QComboBox *m_kategori = nullptr;
    QComboBox *m_marka = nullptr;
    QComboBox *m_sahip = nullptr;

    // m_kategoriMod, açık kategori kaynağı: "system" ya da "smart".
    QString m_kategoriMod;

    QStackedWidget *m_kategoriYigin = nullptr;
    QLineEdit        *m_akilliKategoriArama = nullptr;
    CategoryDropdown *m_kategoriPaneli = nullptr;

    // m_kanalSaticilari, pazaryeri kodundan o pazaryerinde hesabı olan
    // satıcılara. Şablonlar her satıcının altında duruyor.
    QHash<QString, QJsonArray> m_kanalSaticilari;

    // m_kanalKurallari, kanal -> alan -> kural metni.
    QHash<QString, QHash<QString, QString>> m_kanalKurallari;
    QLabel         *m_akilliKategoriUyari = nullptr;

    QString m_akilliKategoriPazaryeri;
    QString m_akilliKategoriKimlik;

    // m_akilliKategoriSecim, seçilen kategori düğümünün TAMAMI.
    //
    // SAKLANIYOR ÇÜNKÜ EŞLEŞME ONUN İÇİNDE: pazaryeri kategorileri
    // düğümün matches dizisinden geliyor (ADR-0046) ve pazaryeri
    // kutuları kategori seçildikten sonra da yeniden çizilebiliyor.
    QJsonObject m_akilliKategoriSecim;


    QList<Gorsel> m_gorseller;
    QWidget      *m_gorselKap = nullptr;
    QFrame       *m_birakAlani = nullptr;
    QLabel       *m_gorselSayac = nullptr;
    QLineEdit    *m_gorselUrl = nullptr;
    QLabel       *m_gorselHata = nullptr;


    // ── Varyantlar ──
    QWidget     *m_varyantKap = nullptr;
    QLabel      *m_varyantBos = nullptr;
    QPushButton *m_varyantEkleBtn = nullptr;
    QList<Varyant> m_varyantlar;

    // m_kalemIsteyenVaryant, "+ Yeni Kalem Oluştur" düğmesine hangi
    // varyanttan basıldığı. Kalem ekranından dönünce açılan kalem o
    // varyanta bağlanıyor; sıfırsa bağlanmıyor.
    int m_kalemIsteyenVaryant = 0;

    // m_eksikGoster, eksik listesinin yazılıp yazılmayacağı.
    //
    // FORM AÇILIR AÇILMAZ YAZILMIYOR: boş formda on dört maddelik bir
    // kırmızı liste kullanıcıyı daha ilk saniyede karşılıyordu. Liste
    // ilk kayıt denemesinden sonra açılıyor ve doldukça kısalıyor.
    bool m_eksikGoster = false;

    // ── Detay kipi ──
    //
    // Ana Ürünler'den "Detaya Git" ile açılan hâl. Ekleme formuyla
    // aynı ekran ama ürün artık yayında: bazı alanlar kilitli, bazı
    // bölümler yok.
    bool m_detayKipi = false;

    // GENEL BİLGİLER IZGARASI VE KUTULARI: detay kipinde sıra
    // değişiyor (başlık + sahibi üstte, kategori + sistem kodu altta)
    // ve sistem kodu varyant listesinden buraya taşınıyor.
    QGridLayout *m_genelIzgara = nullptr;
    QWidget *m_kutuBaslik = nullptr;
    QWidget *m_kutuKategori = nullptr;
    QWidget *m_kutuMarka = nullptr;
    QWidget *m_kutuSahip = nullptr;
    QWidget *m_sistemKodKap = nullptr;

    // m_altYazi, sayfa başlığının altındaki açıklama. Detay kipinde
    // sayfanın kapsamını söyleyen metinle değişiyor.
    QLabel *m_altYazi = nullptr;

    // m_kilitNotu, kategori ve sistem kodunun neden kilitli olduğunu
    // yazan satır. Yalnız detay kipinde var.
    QLabel *m_kilitNotu = nullptr;

    // m_kapsamKart, sayfanın kapsamını anlatan kart. Yalnız detay
    // kipinde görünüyor.
    QWidget *m_kapsamKart = nullptr;

    // ── Sekme 2: satıcı ve pazaryerine göre ──
    //
    // AYRI SAYFA, ayrı kart kümesi. Sekmeye basınca ortak sayfanın
    // kartları gizleniyor, bu sayfa görünüyor.
    QWidget   *m_saticiSayfa = nullptr;
    QComboBox *m_saticiSecim = nullptr;
    QComboBox *m_pazarSecim = nullptr;
    QWidget   *m_saticiIcerik = nullptr;
    QPushButton *m_secBtn = nullptr;
    QLabel    *m_sekmeNot = nullptr;

    // m_ilanSaticilari, ilan sorgusundan gelen satıcı listesi. İkinci
    // sekmenin açılır kutusu bundan doluyor.
    QJsonArray m_ilanSaticilari;

    // m_sekmeBagli, sekme düğmelerinin sinyali bir kez bağlandı mı.
    bool m_sekmeBagli = false;

    QWidget     *m_sekmeSerit = nullptr;
    QPushButton *m_sekmeOrtak = nullptr;
    QPushButton *m_sekmeSatici = nullptr;

    // ── Kanallar ──
    QWidget *m_kanalKap = nullptr;
    QLabel  *m_kanalBos = nullptr;
    QLabel  *m_kosulluUyari = nullptr;

    // m_bilgiBalonu, ⓘ simgelerinin paylaştığı tek açıklama balonu.
    InfoPopup *m_bilgiBalonu = nullptr;

    // m_kanalKategoriPaneli, pazaryeri kategori ağacının paylaşılan
    // paneli; m_kanalKategoriKanali hangi kutudan açıldığını söyler.
    CategoryDropdown *m_kanalKategoriPaneli = nullptr;
    QString           m_kanalKategoriKanali;
    QList<Kanal> m_kanallar;
    QList<KanalKutusu> m_kanalKutulari;

    QLabel      *m_hata = nullptr;
    QLabel      *m_eksikSatir = nullptr;
    QPushButton *m_kaydetBtn = nullptr;
    QPushButton *m_kanallaraBtn = nullptr;
};

#endif // PRODUCTEDITFORM_H
