// ROL:     DRIVING ADAPTER
//          Toplu Sevkiyat Girişi ekranı: tek teslimatta gelen bütün
//          kalemler tek sevkiyatta, tek kaydetmeyle giriyor.
//
//          İki sekme: Yeni Sevkiyat (giriş formu) · Sevkiyatlar
//          (kaydedilmişlerin listesi, süzgeç + tablo).
//
//          Fiş türü satırların YÖNÜNÜ ve hangi alanların sorulacağını
//          belirliyor, o yüzden tür değişince başlık alanları ve satır
//          kolonları değişiyor. Çıkış ve Fire HENÜZ KAPALI.
//
//          ÜRETİM BURADA BİLEŞEN DÜŞÜRMÜYOR. Eskiden düşürüyordu ve
//          yanlıştı: bir kalemin reçetesi olması onu her girişte
//          ÜRETTİĞİMİZ anlamına gelmiyor, aynı malı hazır da alıyoruz.
//          Bileşen tüketimi sipariş geldiğinde oluyor; bu ekran yalnız
//          stok ekliyor.
// KALIP:   -

#ifndef STOCKDOCUMENTPAGE_H
#define STOCKDOCUMENTPAGE_H

#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QMap>
#include <QWidget>

#include "apiclient.h"

class QCheckBox;
class QComboBox;
class QDateEdit;
class QHBoxLayout;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QTabWidget;
class QWidget;

// StockDocumentPage, fiş giriş ekranı.
class StockDocumentPage : public QWidget
{
    Q_OBJECT

public:
    explicit StockDocumentPage(ApiClient *api, QWidget *parent = nullptr);

    // sevkiyatlariCiz, sunucudan gelen fiş dizisini tabloya yazar.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // kolonları, düğmeleri ve genişlikleri denetleyebiliyor.
    void sevkiyatlariCiz(const QJsonArray &fisler);

    // sevkiyatTablosu ve sekmeler, ekran testinin yerleşimi ölçmesi için.
    QTableWidget *sevkiyatTablosu() const { return m_fisTablo; }
    QTabWidget *sekmeler() const { return m_sekmeler; }

public slots:
    // yenile, satıcı listesini ve fiş listesini tazeler.
    void yenile();

    // kalemleBasla, listedeki satırdan gelindiğinde o kalemi ilk satıra
    // yerleştirir. Kullanıcı kalemi ikinci kez aramıyor.
    void kalemleBasla(const QString &sellerId, const QString &itemId);

private slots:
    void turDegisti();
    void varOlanKalemEkle();
    void yeniKalemEkle();
    void kaydet();
    void yeniTedarikciEkle();

    // sevkiyatDetayi, kaydedilmiş sevkiyatın satırlarını pencerede açar.
    void sevkiyatDetayi(const QString &fisID);
    // fisleriSuz, süzgeçlere uymayan satırları gizler.
    void fisleriSuz();
    // tedarikciSuzgeciniDoldur, sevkiyat listesinin tedarikçi süzgecini
    // elde olan tedarikçilerle doldurur.
    void tedarikciSuzgeciniDoldur();
    // sevkiyatiGeriAl, sevkiyatı ters fişle kapatır. SİLMİYOR.
    void sevkiyatiGeriAl(const QString &fisID);
    void fisleriYukle();

private:
    void araYuzuKur();
    QWidget *baslikKutusu();
    QWidget *satirlarKutusu();
    QWidget *fisListesiKutusu();

    void listeleriYukle();
    void baslikAlanlariniTazele();
    void kolonlariTazele();

    // SatirAlanlari, bir fiş satırının hücre gereçleri ve yanında taşıdığı
    // kalem bilgisi.
    //
    // Satır kendi kalem bilgisini taşıyor çünkü miktar değişince tüketim
    // listesini yeniden hesaplamak gerekiyor ve her değişiklikte sunucuya
    // sorulmuyor.
    struct SatirAlanlari {
        QString itemId;
        QString ad;
        QString stokKodu;
        QString birim;
        QString markaAdi;
        // defterdeki, sayım fişinde eldeki miktarın metni.
        QString defterdeki;
        // receteSatirlari doluysa kalem üretiliyor: bu satır kaydedilince
        // bileşenleri düşecek.
        QJsonArray receteSatirlari;

        QLineEdit *miktar = nullptr;
        QLineEdit *fiyat = nullptr;

        // tedBarkod, TEDARİKÇİNİN kendi barkodu. Kalemin barkodu değil:
        // aynı mal her tedarikçide başka barkodla gelebiliyor ve bu
        // değer harekete donuyor.
        QLineEdit *tedBarkod = nullptr;
        // kdv, bu girişin KDV oranı. Kalemin bugünkü oranı varsayılan;
        // fatura başka oran yazıyorsa satırda değiştiriliyor.
        QLineEdit *kdv = nullptr;
        // toplam, adet × alış fiyatı. Kullanıcı hesap yapmasın diye
        // satırda canlı yazılıyor; sunucuya gönderilmiyor.
        QLabel *toplam = nullptr;
        QComboBox *tedarikci = nullptr;
        // tedarikciElle true ise kullanıcı bu satırın tedarikçisini kendi
        // seçti; üstteki ortak seçim artık bu satırı bozmuyor.
        bool tedarikciElle = false;
        QComboBox *sebep = nullptr;
        QLineEdit *sebepNotu = nullptr;
        QLineEdit *aciklama = nullptr;
        QLabel *fark = nullptr;
    };

    // satirEkle, tabloya bir satır kurar ve kalemi yerleştirir.
    void satirEkle(const QJsonObject &item);

    // miktariTazele, ambalaj kutularından miktarı hesaplar.
    //
    // Ambalaj boşken miktar elle yazılıyor ve bu fonksiyon dokunmuyor.
    void miktariTazele(int satirIndeks);

    // receteYukle, satırın kalemi reçeteliyse bileşenlerini getirir.
    void receteYukle(int satirIndeks);

    // dusecekleriTazele, bütün üretim satırlarının tüketeceği miktarları
    // kaydetmeden ÖNCE ekrana yazar.
    //
    // Hesap burada GÖRÜNTÜ içindir; defterdeki gerçek miktarı sunucu
    // hesaplıyor ve o hesap ondalık kaybı olmayan tam sayı aritmetiğiyle
    // yapılıyor.
    void dusecekleriTazele();

    // istekKur, ekrandaki fişi sunucu isteğine çevirir. Eksik alan varsa
    // hata metnini döndürüyor.
    QJsonObject istekKur(QString *hata) const;

    // gonder, isteği yollar. onay true ise eksiye düşme uyarısı onaylanmış
    // olarak gidiyor.
    void gonder(const QJsonObject &istek, bool onay);

    // formuTemizle, kaydetmeden sonra ekranı boşaltır.
    void formuTemizle();

    // seciliTur, ekranda işaretli fiş türünün sunucu kodunu verir.
    QString seciliTur() const;

    ApiClient *m_api = nullptr;

    QJsonArray m_saticilar;
    QString    m_sellerId;
    QJsonArray m_tedarikciler;

    // m_sekmeler, sayfanın iki sekmesi: yeni sevkiyat / sevkiyatlar.
    QTabWidget *m_sekmeler = nullptr;
    // m_ustDugmeler, kalem ekleme düğmelerinin durduğu başlık satırı.
    QHBoxLayout *m_ustDugmeler = nullptr;

    QComboBox *m_satici = nullptr;

    // ── Tür seçimi ──
    QComboBox *m_tur = nullptr;

    // ── Başlık ──
    QWidget   *m_ortakTedarikciKap = nullptr;
    QComboBox *m_ortakTedarikci = nullptr;
    QWidget   *m_irsaliyeKap = nullptr;
    QLineEdit *m_irsaliyeNo = nullptr;
    QWidget   *m_sayanKap = nullptr;
    QLineEdit *m_sayan = nullptr;
    QDateEdit *m_tarih = nullptr;

    // ── Satırlar ──
    QTableWidget *m_tablo = nullptr;
    QList<SatirAlanlari> m_satirlar;
    QLabel *m_dusecekler = nullptr;
    QLabel *m_hata = nullptr;
    QPushButton *m_kaydetBtn = nullptr;

    // ── Fiş listesi ──
    // Sevkiyat listesi süzgeçleri.
    QLineEdit *m_fisAraNo = nullptr;
    QLineEdit *m_fisAraIrsaliye = nullptr;
    QComboBox *m_fisAraTur = nullptr;
    QComboBox *m_fisAraTedarikci = nullptr;
    QDateEdit *m_fisAraBaslangic = nullptr;
    QDateEdit *m_fisAraBitis = nullptr;

    QTableWidget *m_fisTablo = nullptr;
    QLabel *m_fisBos = nullptr;

    // m_oncekiTurIndeks, tür değişimi iptal edilince geri dönülecek seçim.
    int m_oncekiTurIndeks = 0;
};

#endif // STOCKDOCUMENTPAGE_H
