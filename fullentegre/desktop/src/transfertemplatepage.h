// ROL:     DRIVING ADAPTER
//          Aktarım Şablonları ekranı.
//
//          ŞABLON SATICI × KANAL BAŞINA (change 19, 8. karar): her
//          satıcının kendi kanal panelindeki depo adresi, kargo
//          anlaşması ve şablon adı farklı. Yalnız kanala ait bir şablon
//          hangi depodan çıkacağını söyleyemiyor.
//
//          FORM ALANLARI KANALDAN GELİYOR. Burada kanal başına ayrı
//          form kodu YOK: sunucunun döndüğü şema okunup alanlar ondan
//          çiziliyor. Dördü farklı şey istiyor ve ortak bir şekil
//          dayatmak her kanalda alanların çoğunu boş bırakırdı.
//
//          DEPO ADRESİ DE ŞEMADAN GELİYOR, AYRI KUTUSU YOK. Önceki
//          hâlinde sayfanın kendi "Depo Adresi" kutusu vardı ve
//          kaydederken şablona `warehouse_address_id` diye bir anahtar
//          koyuyordu; hiçbir kanal o anahtarı tanımadığı için şablon
//          reddediliyordu. Adres zaten kanalın kendi alanı: Trendyol
//          sevkiyat ve iade deposunun sayısal kimliğini, Hepsiburada
//          adres etiketini istiyor, n11 ile Pazarama hiç istemiyor.
// KALIP:   -

#ifndef TRANSFERTEMPLATEPAGE_H
#define TRANSFERTEMPLATEPAGE_H

#include <QJsonArray>
#include <QJsonObject>
#include <QMap>
#include <QWidget>

class ApiClient;
class QComboBox;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QVBoxLayout;

// TransferTemplatePage, bir kanalın aktarım şablonları.
class TransferTemplatePage : public QWidget
{
    Q_OBJECT

public:
    explicit TransferTemplatePage(ApiClient *api, QWidget *parent = nullptr);

    // kanaliAc, sayfayı bir kanala ayarlar ve listesini ister.
    //
    // sellerId BOŞ GELEBİLİYOR: menüden doğrudan girilen yolda
    // çağıranın elinde kimlik yok. Sayfa o zaman kimliği KENDİ çözüyor
    // (bkz. saticilariCiz); önceki hâlinde boş kimlikle açılan sayfa
    // hiçbir yükleme yapmıyor ve bomboş duruyordu.
    void kanaliAc(const QString &kanal, const QString &kanalAdi,
                  const QString &sellerId);

    void yenile();

    QString kanal() const { return m_kanal; }

    // sellerId, kaydın sahibi firma. Menüden girilen yolda sayfa bunu
    // kendi çözüyor.
    QString sellerId() const { return m_sellerId; }

    // ── Ağ çağrısından ayrı, ekran testi için ──

    // saticilariCiz, satıcı kutusunu doldurur ve kimliği çözer.
    //
    // Her kayıt: id, name. İLK SATICI SEÇİLİ GELİYOR: tek satıcılı
    // kurulumda kullanıcıya seçtirecek bir şey yok, boş kutu da kayıt
    // düğmesini sebepsiz kilitliyordu.
    void saticilariCiz(const QJsonArray &saticilar);

    // sablonlariCiz, listeyi ve FORMU çizer.
    //
    // Yanıt hem şablonları hem şemayı taşıyor; form alanları şemadan
    // üretiliyor.
    void sablonlariCiz(const QJsonObject &yanit);

    QTableWidget *tablo() const { return m_tablo; }
    QLabel       *bosSatiri() const { return m_bos; }
    QLineEdit    *adKutusu() const { return m_ad; }
    QComboBox    *saticiKutusu() const { return m_satici; }
    QPushButton  *kaydetDugmesi() const { return m_kaydetBtn; }
    QLabel       *hataSatiri() const { return m_hata; }
    QLabel       *basariSatiri() const { return m_basari; }

    // alan, şemadan üretilmiş bir form alanını döner.
    QWidget *alan(const QString &anahtar) const;
    int      alanSayisi() const { return m_alanlar.size(); }

public slots:
    // kaydet, formu şablon olarak yazar. Satıcısız kayıt REDDEDİLİYOR.
    void kaydet();

protected:
    // resizeEvent, kolon genişliklerini yeniden dağıtır.
    //
    // KOLONLAR İÇERİĞE GÖRE ÖLÇÜLMÜYOR: kolonların bir kısmı düğme
    // taşıyor ve içeriğe göre ölçüm hücre widget'ını görmüyor, o
    // kolonları sıfıra yakın bırakıp yazıyı kırpıyor.
    void resizeEvent(QResizeEvent *olay) override;

private:
    // kolonlariOlcekle, hiçbir kolon tablonun %38'ini geçmeyecek
    // biçimde genişlikleri dağıtır.
    void kolonlariOlcekle();

    void araYuzuKur();
    void formuTemizle();
    void saticilariYukle();
    QJsonObject alanDegerleri(QString *hata) const;

    ApiClient *m_api = nullptr;

    QString m_kanal;
    QString m_kanalAdi;
    QString m_sellerId;

    // m_duzeltilenId boşsa yeni şablon; doluysa güncelleme.
    QString m_duzeltilenId;

    // m_sema, sunucudan gelen form şeması.
    QJsonArray m_sema;

    QLabel       *m_baslik = nullptr;
    QLabel       *m_altYazi = nullptr;
    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;

    QLineEdit *m_ad = nullptr;
    QComboBox *m_satici = nullptr;
    QWidget   *m_alanKap = nullptr;
    QVBoxLayout *m_alanLay = nullptr;
    QMap<QString, QWidget *> m_alanlar;

    QPushButton *m_kaydetBtn = nullptr;
    QPushButton *m_vazgecBtn = nullptr;
    QLabel      *m_hata = nullptr;
    QLabel      *m_basari = nullptr;
};

#endif // TRANSFERTEMPLATEPAGE_H
