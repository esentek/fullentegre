// ROL:     DRIVING ADAPTER
//          Satıcı / Pazaryeri Ürünleri ekranı: bir satıcının bir
//          pazaryerindeki ilanları, o pazaryerinin kendi panelindeki
//          gibi kovalara ayrılmış hâlde.
//
//          NEDEN PAZARYERİNİN PANELİNİ TAKLİT EDİYOR: kullanıcı
//          ilanlarını o panelde öğrendi. "Satışa Kapalı" ya da "Fiyatı
//          Girilmesi Gerekenler" onun bildiği kelimeler; bizim
//          ürettiğimiz bir sınıflandırma aynı ilanı başka bir yere
//          koyar ve kullanıcı iki ekranı karşılaştıramaz.
//
//          KOVALAR BU DOSYADA YAZILI DEĞİL. Sunucu `filters` dizisini
//          veriyor, ekran onu dolaşıp rozet çiziyor: kaç grup, kaç
//          rozet, hangi ad, hangi renk, alt kırılım var mı — hepsi
//          veriden. Pazaryerlerinin panelleri birbirine benzemiyor
//          (Hepsiburada dört kova + ayrı bir "API STATÜSÜ" kutusu,
//          Trendyol üç kova + alt kırılım, n11 sekiz kova) ve ortak bir
//          şablon dayatmak ekranı hepsine yanlış yapardı.
//
//          EKRANDA PAZARYERİ ADINA BAKAN KOŞUL YOK (ADR-0054 §3):
//          hangi pazaryerleri görünecek, hangi satıcıların hesabı var,
//          hangi kovalar çizilecek, satırda hangi iş açık — hepsi
//          sunucudan geliyor. Ham statü, satışa durdurulma nedeni ve
//          hata metni de çevrilmiyor (ADR-0054 §1, §4).
//
//          NEDEN BAĞLAMA BURADA: ilanların çoğu bizden önce açılmış ve
//          onları silip yeniden açmak söz konusu değil. Bağ kurulana
//          kadar o ilanlara stok ve fiyat güncellemesi gitmiyor, gelen
//          siparişte de stok düşemiyor — sipariş satırı ilana, ilan
//          ürüne, ürün kaleme bağlı.
//
//          SINIF ADI ESKİ KALDI: ekran bağlanmamış ilan listesi olarak
//          doğdu, sonra pazaryeri panelinin tamamına büyüdü. Adı
//          değiştirmek ana pencereyi ve testleri ilgisiz yerden
//          dokundurmak olurdu.
// KALIP:   -

#ifndef UNLINKEDLISTINGSPAGE_H
#define UNLINKEDLISTINGSPAGE_H

#include <QHash>
#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QPair>
#include <QString>
#include <QStringList>
#include <QVector>
#include <QWidget>

class ApiClient;
class GorselKutusu;
class InfoPopup;
class QAbstractButton;
class QCheckBox;
class QHBoxLayout;
class QLabel;
class QLineEdit;
class QMenu;
class QNetworkAccessManager;
class QButtonGroup;
class QPushButton;
class QResizeEvent;
class QTableWidget;
class QTimer;
class QVBoxLayout;

// UnlinkedListingsPage, Satıcı / Pazaryeri Ürünleri ekranı.
class UnlinkedListingsPage : public QWidget
{
    Q_OBJECT

public:
    explicit UnlinkedListingsPage(ApiClient *api, QWidget *parent = nullptr);

    // ilanlariCiz, sunucudan gelen yanıtı tabloya, kova rozetlerine ve
    // sebep süzgecine yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // kolonları, kovaları, hatayı ve boş durumu denetleyebiliyor.
    //
    // ALAN EKSİKSE SATIR YİNE ÇİZİLİYOR: uç henüz yazılırken yarım
    // yanıt gelebiliyor ve ekranın çökmemesi gerekiyor.
    void ilanlariCiz(const QJsonObject &yanit);

    // kurulumuCiz, sol kenarı (satıcılar) ve üst sekmeleri
    // (pazaryerleri) verilen veriden kurar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi uydurma bir pazaryeri
    // kodu verip ekranın onu da çizdiğini denetleyebiliyor.
    //
    // platformlar: /connections/platforms yanıtı (key, label).
    // kanalSaticilari: kanal kodu -> o kanalda hesabı DOĞRULANMIŞ
    //   satıcılar ({id, name}). Ekran bu tabloyu TERS ÇEVİRİYOR:
    //   kenarda satıcı, sekmede o satıcının pazaryerleri duruyor.
    // firmaId: kurulumun sahibi firma — isteğe `seller_id` olarak
    //   giden kimlik. Mağaza kimlikleri `target_partner_id`; ikisi
    //   ayrı soru (ADR-0036 · ADR-0048 §4).
    void kurulumuCiz(const QJsonArray &platformlar,
                     const QHash<QString, QJsonArray> &kanalSaticilari,
                     const QString &firmaId = QString());

    // ── Ekran testinin ölçmesi için ──
    QTableWidget *tablo() const { return m_tablo; }
    QLabel *bosYazisi() const { return m_bos; }
    QLabel *hataYazisi() const { return m_hata; }
    QLabel *baslikYazisi() const { return m_baslik; }
    QLabel *bagYazisi() const { return m_bagYazi; }
    QLabel *toplamYazisi() const { return m_toplamYazi; }

    // menseSegmentleri, [Toplam, Firma, Dropshipping] segment düğmeleri.
    // Gövde .cpp'de: QPushButton burada yalnız ileri bildirimli, üst
    // sınıfa dönüşüm tam tanım istiyor.
    QVector<QAbstractButton *> menseSegmentleri() const;
    QLabel *varyantYazisi() const { return m_varyantYazi; }
    QLineEdit *aramaKutusu() const { return m_arama; }

    // KENAR SATICI, SEKME PAZARYERİ. Önce tersiydi; adlar da o yüzden
    // değişti — ölçen testin neye baktığı adından okunsun.
    QVector<QAbstractButton *> saticiDugmeleri() const { return m_saticiDugmeleri; }
    QVector<QAbstractButton *> pazaryeriSekmeleri() const { return m_kanalSekmeleri; }

    // rozetler, bir grubun ÜST SEVİYE rozetleri; grup kodu boş
    // verilirse bütün grupların üst seviye rozetleri.
    QVector<QAbstractButton *> rozetler(const QString &grup = QString()) const;

    // altRozetler, O AN GÖRÜNEN alt rozetler. Kapalı olanlar listeye
    // girmiyor: testin sorusu "açıldı mı", "kuruldu mu" değil.
    QVector<QAbstractButton *> altRozetler(const QString &grup = QString()) const;

    // grupKutusu ve grupBilgiDugmesi, etiketli grubun çerçevesi ve
    // başlığındaki ⓘ düğmesi. Etiketsiz grupta ikisi de nullptr.
    QWidget *grupKutusu(const QString &grup) const;
    QPushButton *grupBilgiDugmesi(const QString &grup) const;

    // sebepKutusu, SATIŞA DURDURULMA NEDENİ çoklu seçim düğmesi.
    //
    // SEKME DEĞİL TEK DÜĞME: bir pazaryerinde yirmiye yakın sebep
    // olabiliyor ve her biri rozet olsaydı şerit ekranı yerdi.
    QPushButton *sebepKutusu() const { return m_sebepBtn; }

    // sebepSecenekleri, sebep listesindeki onay kutuları. Menü
    // açılmadan da kuruluyor: ekran testi tıklamadan işaretleyip
    // isteğe ne gittiğine bakabiliyor.
    QVector<QCheckBox *> sebepSecenekleri() const;

    // secilenSebepler, isteğe giden sebep süzgeci. Kodu olan sebep
    // koduyla, olmayan metniyle gidiyor.
    QStringList secilenSebepler() const;

    QString secimPazaryeri() const { return m_kanal; }
    QString secimSatici() const { return m_magazaId; }

    // secimFirma, isteğe `seller_id` olarak giden kimlik.
    QString secimFirma() const { return m_firmaId; }

    // secim, bir gruptaki seçili kova kodu; seçim yoksa boş.
    QString secim(const QString &grup) const { return m_secim.value(grup); }

    // filtreSec, bir grupta bir kovayı seçer; aynı kod ikinci kez
    // verilirse seçim kalkar ve o grubun süzgeci düşer.
    //
    // PUBLIC: ekran testi rozete basmadan da seçip isteğe neyin
    // gittiğine bakabiliyor.
    void filtreSec(const QString &grup, const QString &kod);

    void pazaryeriSec(const QString &kanal);
    void saticiSec(const QString &sellerId);

public slots:
    void yenile();

protected:
    // resizeEvent, pencere boyu değişince kolonları yeniden ölçer.
    //
    // GEREKLİ: kolon genişliği içeriğe göre hesaplanıyor ve pencere
    // daraldığında hücre pencereleri eski genişliğinde kalıp içindeki
    // kutuyu sağdan kestiriyordu.
    void resizeEvent(QResizeEvent *olay) override;

signals:
    // ilanIslemiIstendi, PAZARYERİ İŞLEMLERİ menüsünden bir iş
    // seçildiğinde doğar. İşin kodu sunucudan geldiği gibi gidiyor.
    void ilanIslemiIstendi(const QString &publicationId,
                           const QString &islem);

private slots:
    void ilanlariYukle();

private:
    // FiltreRozeti, bir kova rozetinin ekrandaki hâli.
    struct FiltreRozeti {
        QAbstractButton *dugme = nullptr;
        QString grup;      // hangi süzgeç grubunun parçası
        QString kod;       // isteğe giden değer
        QString ebeveyn;   // alt rozette üst rozetin kodu; üstte boş

        // sebepli, bu kova seçiliyken SEBEP SÜZGECİ gösterilsin mi.
        // Sunucudan geliyor; ekranda kova adına bakan koşul yok
        // (ADR-0054 §3).
        bool sebepli = false;
    };

    // GrupKabi, bir süzgeç grubunun pencereleri.
    struct GrupKabi {
        QString      anahtar;
        QWidget     *kap = nullptr;       // etiketli grupta çerçeve
        QPushButton *bilgi = nullptr;     // başlıktaki ⓘ
        QWidget     *altSerit = nullptr;  // alt rozetlerin şeridi
    };

    // SebepSatiri, sebep listesindeki bir satır.
    struct SebepSatiri {
        QCheckBox *tik = nullptr;
        QLabel    *sayi = nullptr;
        QString    deger;   // isteğe giden değer: kod varsa kod
    };

    void araYuzuKur();
    QWidget *kenarKur();
    QWidget *suzgecKartiKur();
    QLayout *menseSeritKur();
    QPushButton *menseSegKur(const QString &etiket, const QString &kod);
    void menseSec(const QString &kod);
    void menseSayilariniYaz(int tumu, int firma, int dropshipping);
    void yuklemeDurumunuGoster();
    void canliTazele();
    void pollTazele();
    void guncellemeyiDurdur();
    void tabloKur();

    // kolonlariOlc, yalnız pencere taşıyan kolonların genişliğini ölçer.
    //
    // QHeaderView::ResizeToContents HÜCRE PENCERESİNİ GÖRMÜYOR: içeriğe
    // göre ölçerken yalnız model öğelerine bakıyor, setCellWidget ile
    // konan pencereyi hiç sormuyor. O yüzden görsel, rozet ve düğme
    // sütunları başlık yazısı kadar daralıyor ve içindeki kutu SAĞDAN
    // KESİLİYORDU.
    void kolonlariOlc();

    // tabloyuSigdir, kolonların toplamını görünen alana oturtur.
    void tabloyuSigdir();
    void tabloYuksekligiOturt();

    void kaynaklariYukle();
    void kanallariCiz();
    void saticilariCiz();
    void baslikTazele();

    void gruplariCiz(const QJsonArray &gruplar);
    void gruplariTemizle();
    void rozetDurumunuTazele();
    QList<QPair<QString, QString>> secimListesi() const;

    void sebepleriCiz(const QJsonArray &sebepler);
    void sebepleriTemizle();
    void sebepBasliginiTazele();

    // yuklemeyiPlanla, listeyi SIRADAKİ olay turunda yeniler.
    //
    // DOĞRUDAN ÇAĞRILMIYOR: rozet ve onay kutusu kendi sinyalinin
    // içinden yeniliyor ve gelen yanıt o rozeti yeniden kurarsa
    // tıklanan pencere kendi sinyalinin içinde silinirdi.
    void yuklemeyiPlanla();

    void gorseliYukle(const QString &adres, GorselKutusu *hedef);
    void bilgiyiAc(QWidget *capa, const QString &baslik,
                   const QString &govde);

    // Satırın bileşik hücreleri. Ayrı fonksiyonlar, çünkü her biri
    // birkaç pencereden oluşuyor ve satır çizimi okunmaz hâle
    // geliyordu.
    QWidget *baslikHucresi(const QJsonObject &ilan);
    QWidget *anaUrunHucresi(const QJsonObject &ilan);
    QWidget *durumHucresi(const QJsonObject &ilan);
    QWidget *islemHucresi(const QJsonObject &ilan);
    QWidget *pazaryeriIslemHucresi(const QJsonObject &ilan);

    // menseAta, ilanın menşesini (firma / dropshipping) elle tanımlar ve
    // listeyi tazeler. İşlemler menüsündeki iki seçenek bunu çağırıyor.
    void menseAta(const QString &barkod, const QString &stokKodu,
                  const QString &kod);

    // kodHucresineTiklandi, barkod / stok kodu hücresine tıklamayı
    // karşılar; kırpılmış kodun tam hâlini kopyalanabilir kutuda açar.
    void kodHucresineTiklandi(int satir, int kolon);
    void kodKutusuGoster(const QString &baslik, const QString &deger);

    void bagla(const QString &publicationId, const QString &kanal,
               const QString &barkod);
    void bagiKaldir(const QString &publicationId, const QString &urunAdi);

    ApiClient *m_api = nullptr;

    // m_platformAdlari, kanal kodundan sunucunun verdiği etikete.
    // Ekranda kanal adı yazılı değil; buradan okunuyor.
    QHash<QString, QString> m_platformAdlari;

    // m_magazaKanallari, satıcı kimliğinden o satıcının hesabı
    // DOĞRULANMIŞ pazaryerlerine. Sol kenar anahtarlarından, üst
    // sekmeler seçili satıcının değerinden çiziliyor.
    QHash<QString, QStringList> m_magazaKanallari;

    // m_magazaSirasi kenardaki sıra (ada göre), m_magazaAdlari
    // kimlikten ada. QHash sırasızdır ve kenar her açılışta başka
    // sırada diziliyordu.
    QVector<QString>        m_magazaSirasi;
    QHash<QString, QString> m_magazaAdlari;

    // m_kanalSirasi, sunucunun verdiği pazaryeri sırası. Sekmeler bu
    // sırayı koruyor ki satıcı değiştirildiğinde pazaryerleri yer
    // değiştirmesin.
    QVector<QString> m_kanalSirasi;

    QString m_kanal;      // seçili pazaryeri kodu
    QString m_magazaId;   // seçili satıcı — isteğe `target_partner_id`
    QString m_magazaAdi;

    // m_origin, menşe segmenti: "" (tümü) · "firma" · "dropshipping".
    // İsteğe `origin` olarak gidiyor. VARSAYILAN "firma": sayfa firma
    // ürünleriyle açılıyor, segment şeridinde de Firma seçili başlıyor.
    QString m_origin = QStringLiteral("firma");

    // m_firmaId, kurulumun sahibi firma — isteğe `seller_id`.
    //
    // MAĞAZA KİMLİĞİYLE KARIŞTIRILMIYOR: kayıt sahipliği her zaman
    // firmada (ADR-0036 · ADR-0048 §4), mağaza yalnız ilanın nerede
    // durduğunu söylüyor.
    QString m_firmaId;

    QWidget     *m_kenar = nullptr;
    QVBoxLayout *m_kenarGovde = nullptr;
    QHBoxLayout *m_sekmeSerit = nullptr;

    // m_ustSerit etiketsiz grupların, m_kutuSerit etiketli grupların
    // yeri. Etiketsiz grup sayaçların yanında, etiketli grup altında
    // kendi çerçevesinde duruyor.
    QHBoxLayout *m_ustSerit = nullptr;
    QHBoxLayout *m_kutuSerit = nullptr;

    QLabel    *m_baslik = nullptr;

    // CANLI TAZELEME: sayfa DB'deki son veriyle anında açılıyor, aynı
    // anda arka planda o mağazanın ilanları pazaryerinden canlı
    // çekiliyor. m_guncelleniyorYazi gösterge, m_pollZaman çekme
    // bitti mi diye durum sorguluyor.
    QLabel *m_guncelleniyorYazi = nullptr;
    QTimer *m_pollZaman = nullptr;
    int     m_pollSayac = 0;         // zaman aşımı koruması
    QString m_refreshOncekiZaman;    // çekmeden önceki last_run_at
    QString m_sonCekimZaman;         // listede gelen last_run_at
    QString m_refreshMagaza;         // tazelenen bağlam: mağaza
    QString m_refreshKanal;          // tazelenen bağlam: pazaryeri

    // MENŞE SEGMENTLERİ: Toplam İlanlar / Firma Ürünleri / Dropshipping.
    // Her biri kendi sayısını gösteriyor; biri seçilince kovalar o
    // menşeye göre daralıyor.
    QButtonGroup *m_menseGrubu = nullptr;
    QPushButton  *m_segTumu = nullptr;
    QPushButton  *m_segFirma = nullptr;
    QPushButton  *m_segDrop = nullptr;

    // m_toplamYazi ARTIK GÖRÜNMÜYOR: toplam sayı "Toplam İlanlar"
    // segmentinde. Sayfa toplamını (seçili menşeye göre) hâlâ tutuyor,
    // ekran testi oradan okuyor.
    QLabel    *m_toplamYazi = nullptr;
    QLabel    *m_varyantYazi = nullptr;
    QLabel    *m_bagYazi = nullptr;
    QLineEdit *m_arama = nullptr;
    QTimer    *m_aramaGecikme = nullptr;
    QTimer    *m_yukleGecikme = nullptr;

    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;
    QLabel       *m_hata = nullptr;
    QLabel       *m_sayac = nullptr;
    QPushButton  *m_oncekiBtn = nullptr;
    QPushButton  *m_sonrakiBtn = nullptr;
    InfoPopup    *m_balon = nullptr;

    QVector<QAbstractButton *> m_saticiDugmeleri;   // sol kenar
    QVector<QAbstractButton *> m_kanalSekmeleri;    // üst şerit

    // SEÇİM GRUPLARI: işaretli düğmeye ikinci kez tıklandığında
    // işaret KALKMASIN diye.
    //
    // Yaşanmış hata: düğmeler yalnız `setCheckable(true)` idi. Zaten
    // seçili olana tıklayınca Qt işareti kaldırıyor, seçim işleyicisi
    // de "zaten seçili" diye erken dönüyordu — ekranda hiçbir satıcı
    // seçili görünmüyor ama liste eski satıcıyı göstermeye devam
    // ediyordu. QButtonGroup'un dışlamalı kipi bunu kökten kapatıyor.
    QButtonGroup *m_saticiGrubu = nullptr;
    QButtonGroup *m_kanalGrubu = nullptr;

    // m_istekNo, en son atılan ilan isteğinin sırası.
    //
    // GEÇ KALMIŞ YANIT YUTULUYOR: büyük bir satıcıdan küçüğüne
    // geçildiğinde birincinin yanıtı arkadan gelip tabloyu yeniden
    // dolduruyordu.
    int m_istekNo = 0;

    // m_rozetler bütün kova rozetleri, m_gruplar grup kapları.
    // m_filtreImzasi gelen grupların yapısının özeti: aynıysa rozetler
    // yeniden kurulmuyor, yalnız sayılar tazeleniyor.
    QVector<FiltreRozeti> m_rozetler;
    QVector<GrupKabi>     m_gruplar;
    QString               m_filtreImzasi;

    // m_secim, grup anahtarından o gruptaki seçili koda. Gruplar arası
    // VE mantığı: her grup kendi parametresini ekliyor.
    QHash<QString, QString> m_secim;

    QPushButton         *m_sebepBtn = nullptr;
    QMenu               *m_sebepMenu = nullptr;
    QVector<SebepSatiri> m_sebepKutulari;

    // m_gorselAgi, ilan görsellerini indiren ağ yöneticisi. Satır
    // başına yeni bir yönetici kurmak yüz satırda yüz bağlantı havuzu
    // ederdi.
    QNetworkAccessManager *m_gorselAgi = nullptr;

    int m_offset = 0;
    int m_toplam = 0;
    int m_sayfaBoyu = 50;
};

#endif // UNLINKEDLISTINGSPAGE_H
