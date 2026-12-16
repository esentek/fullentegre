// ROL:     DRIVING ADAPTER
//          Pazaryerine özel kimlik bilgisi SAYFASI. Kullanıcının girdiğini
//          /connections uçlarına taşır.
// KALIP:   -

// Önceden küçük bir modal pencereydi. Hata metni uzun olduğunda kutu büyüyor
// ve alttaki düğmeler ekrandan taşıyordu; kullanıcı ne yapacağını göremiyordu.
// Artık ızgaranın yerini alan tam genişlikte bir sayfa: yer sıkıntısı yok,
// Geri ile kartlara dönülüyor.
//
// Alanlar SUNUCUDAN gelir (/connections/platforms): hangi alanlar, hangisi
// gizli, hangisi zorunlu, ve anahtarın satıcı panelinde nereden alınacağı.
// Masaüstüne gömülmez — yeni bir pazaryeri eklendiğinde bu dosya değişmez.
//
// Düğme ÜÇ KİPTE DE AYNI ŞEYİ VAAT EDİYOR: "API bilgilerini kaydet ve bağlan".
// Eskiden müşteri ekleme formunda yalnız "kaydet" yazıyordu ve bağlanma adımı
// yoktu; kullanıcı iki ekranda iki farklı davranış görüyordu.
//
//   yeni kayıt      -> [API bilgilerini kaydet ve bağlan]
//   mevcut kayıt    -> [API bilgilerini kaydet ve bağlan] [Bağlantıyı kes]
//   toplama kipi    -> [API bilgilerini kaydet ve bağlan]
//
// Kaydet önce şifreli olarak yazar, sonra pazaryerine gerçek doğrulama isteği
// atar. Sonuç sayfanın içinde gösterilir; başarısız olsa bile kayıt silinmez.
//
// AÇILIŞTA KUTULAR DOLU GELİYOR. İki kaynaktan:
//
//   kayıtlı bağlantı -> /connections/{id} maskeli değer döner ("****1234")
//   toplama kipi     -> ızgarada bekleyen, henüz gönderilmemiş değer
//
// Eskiden hiçbiri okunmuyordu: kullanıcı bilgilerini kaydedip forma geri
// döndüğünde bomboş kutular görüyor ve kaydın silindiğini sanıyordu.

#ifndef PLATFORMCREDENTIALPAGE_H
#define PLATFORMCREDENTIALPAGE_H

#include <QJsonObject>
#include <QMap>
#include <QString>
#include <QWidget>

class ApiClient;
class QLabel;
class QLineEdit;
class QPushButton;
class QVBoxLayout;

class PlatformCredentialPage : public QWidget
{
    Q_OBJECT
public:
    // platform: /connections/platforms girdisi (key, label, guide, fields).
    // connection: varsa mevcut bağlantı kaydı (id, status); yoksa boş.
    // pending: toplama kipinde ızgarada bekleyen, henüz gönderilmemiş bilgi.
    PlatformCredentialPage(ApiClient *api,
                           const QString &businessPartnerId,
                           const QJsonObject &platform,
                           const QJsonObject &connection,
                           const QJsonObject &pending = {},
                           QWidget *parent = nullptr);

    // Sayfa kapandığında ızgaranın yenilenmesi gerekiyor mu.
    bool changed() const { return m_changed; }

    // Hangi pazaryerinin sayfası. Izgara kapanışta bekleyen bilgiyi bu
    // anahtarla saklıyor.
    QString platformKey() const
    {
        return m_platform.value("key").toString();
    }

    // TOPLAMA KİPİ: iş ortağı kimliği henüz yoksa (müşteri ekleme formu)
    // bilgiler sunucuya gönderilmez, burada tutulur. Müşteri kaydedildiğinde
    // ızgara bunları alıp bağlantıları oluşturur ve doğrular.
    //
    // Spec gereği müşteri ile bağlantısı birlikte oluşuyor; kullanıcı önce
    // kaydedip sonra geri dönmek zorunda kalmıyor.
    bool collected() const { return m_collected; }
    QJsonObject collectedCredentials() const { return m_collectedCreds; }

    // --- Ekran testinin ölçtükleri ---
    //
    // Formun yüklenme zinciri ağ geri çağrımının içinde bittiği için test
    // kutulara ve düğmeye bakmak zorunda: "kaydedildi dedi ama kutu boş"
    // hatası ancak böyle görülüyor.
    QLineEdit *fieldEdit(const QString &key) const { return m_edits.value(key); }
    QPushButton *saveButton() const { return m_saveBtn; }
    QLabel *resultLabel() const { return m_result; }

signals:
    // Kullanıcı Geri'ye bastı ya da toplama kipinde bilgiler alındı.
    // Izgara bunu dinleyip kart görünümüne dönüyor.
    void closed();

private:
    void buildHeader(QVBoxLayout *lay, const QJsonObject &connection);
    void buildFields(QVBoxLayout *lay);
    void buildGuide(QVBoxLayout *lay);
    void buildButtons(QVBoxLayout *lay);

    // Kutuları açılışta doldurur. Toplama kipinde bekleyen değerlerle,
    // kayıtlı bağlantıda sunucunun döndürdüğü maskeli değerlerle.
    void prefill(const QJsonObject &pending);
    void loadStoredCredentials();

    // Formdaki değerleri toplar. Açılışta gelen maskesi hâlâ duran alan
    // HİÇ gönderilmez; sunucu gelmeyen alanın saklı değerini koruyor.
    QJsonObject collectCredentials() const;

    // Zorunlu alan boşsa adını döndürür; hepsi doluysa boş dize.
    QString firstEmptyRequired() const;

    void saveAndConnect();
    void disconnectConnection();
    void verify(const QString &connectionId);

    void showInfo(const QString &text);
    void showSuccess(const QString &text);
    void showWarning(const QString &text);
    void clearResult();
    void setBusy(bool busy);

    ApiClient *m_api;
    QString m_businessPartnerId;
    QJsonObject m_platform;
    QString m_connectionId;   // boşsa yeni kayıt
    bool m_changed = false;

    // Toplama kipi: iş ortağı kimliği yokken doldurulur.
    bool m_collectMode = false;
    bool m_collected = false;
    QJsonObject m_collectedCreds;

    QMap<QString, QLineEdit*> m_edits;      // alan anahtarı -> kutu
    QMap<QString, QString> m_maskedInitial; // alanın açılıştaki maskesi

    QLabel *m_result = nullptr;
    QLabel *m_sub = nullptr;  // başlık altındaki açıklama satırı
    QPushButton *m_saveBtn = nullptr;
    QPushButton *m_disconnectBtn = nullptr;
};

#endif // PLATFORMCREDENTIALPAGE_H
