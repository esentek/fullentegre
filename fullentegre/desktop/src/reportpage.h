// ROL:     DRIVING ADAPTER
//          Üretim ve Tedarik raporu sayfası.
//
//          TEK SINIF, İKİ RAPOR. İkisinin iskeleti aynı: üstte süzgeç
//          çubuğu, altta tablo, en altta toplam şeridi. Ayrıldıkları yer
//          yalnız kolonlar ve çağrılan uç.
//
//          İki ayrı sınıf yazmak aynı süzgeç kodunu iki kere yazmak
//          olurdu; biri düzeltilip öteki unutulduğunda da iki rapor
//          birbirinden ayrışırdı.
// KALIP:   -

#ifndef REPORTPAGE_H
#define REPORTPAGE_H

#include <QJsonArray>
#include <QJsonObject>
#include <QWidget>

class ApiClient;
class QCheckBox;
class QComboBox;
class QDateEdit;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;

// ReportPage, bir dönem raporunu listeler.
class ReportPage : public QWidget
{
    Q_OBJECT

public:
    // Tur, hangi raporun gösterildiği.
    enum class Tur {
        // Uretim, "ne ürettik, kaça mal oldu".
        Uretim,
        // Tedarik, "dışarıdan ne aldık, kimden, kaça".
        Tedarik,
    };

    explicit ReportPage(ApiClient *api, Tur tur, QWidget *parent = nullptr);

    // satirlariCiz, verilen satırları tabloya çizer.
    //
    // İSTEKTEN AYRI DURUYOR ve bu kasıtlı: ekran testi sunucuya bağlı
    // olmadan elde yazılmış satırları verip ÇİZİLEN sonuca bakıyor.
    // Kırpılmış başlık, kayık hizalama ve boş düğme ancak böyle görülüyor.
    void satirlariCiz(const QJsonArray &satirlar);

    // tablo, çizilen tabloyu verir — ekran testi buradan okuyor.
    QTableWidget *tablo() const { return m_tablo; }

public slots:
    // yenile, satıcı listesini ve raporu tazeler.
    void yenile();

private:
    void araYuzuKur();
    QWidget *suzgecKutusu();
    void saticilariYukle();
    void kalemleriYukle();
    void raporuYukle();

    // detayiGoster, satırın detay penceresini açar.
    //
    // YALNIZ OKUR. Pencere hiçbir şey yazmıyor: ne üretim kaydını, ne
    // bileşenlerin stoğunu. Stok yalnız stok girişi ve stok çıkışıyla
    // değişiyor.
    void detayiGoster(int satir);

    // maliyetiKaydet, satırdaki maliyeti ve notu sunucuya yazar.
    //
    // YALNIZ ÜRETİM RAPORUNDA: tedarikte ödenen fiyat hareketin kendi
    // alanı ve oradan düzeltiliyor.
    void maliyetiKaydet(int satir);

    ApiClient *m_api = nullptr;
    Tur        m_tur = Tur::Uretim;

    QJsonArray m_saticilar;
    QString    m_sellerId;

    QComboBox *m_satici = nullptr;
    QComboBox *m_kalem = nullptr;
    QComboBox *m_personel = nullptr;
    QWidget   *m_personelSatiri = nullptr;
    // m_sevkiyatTuru, tekli / çoklu sevkiyat süzgeci.
    QComboBox *m_sevkiyatTuru = nullptr;
    QLineEdit *m_arama = nullptr;
    QDateEdit *m_baslangic = nullptr;
    QDateEdit *m_bitis = nullptr;

    // m_kapanmislariGoster, geri alınmış satırları da listeler.
    //
    // Varsayılan KAPALI: geri alınan üretim olmamış sayılıyor ve
    // "bu ay ne ürettik" sorusunu bozuyor. Hareket defterindeki kutunun
    // aynısı — kayıt silinmiyor, gizleniyor.
    QCheckBox *m_kapanmislariGoster = nullptr;

    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;
    QLabel       *m_toplam = nullptr;
    QLabel       *m_hata = nullptr;

    // m_satirlar, çizilen satırların ham hâli. Düzeltme isteği kimliği
    // buradan okuyor.
    QJsonArray m_satirlar;

    // m_cizimSuruyor, tablo doldurulurken hücre değişimi sinyali
    // kaydetmeyi tetiklemesin diye.
    bool m_cizimSuruyor = false;
};

#endif // REPORTPAGE_H
