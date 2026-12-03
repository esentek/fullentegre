// Pazaryerine özel kimlik bilgisi SAYFASI.
//
// Önceden küçük bir modal pencereydi. Hata metni uzun olduğunda kutu büyüyor
// ve alttaki düğmeler ekrandan taşıyordu; kullanıcı ne yapacağını göremiyordu.
// Artık ızgaranın yerini alan tam genişlikte bir sayfa: yer sıkıntısı yok,
// Geri ile kartlara dönülüyor.
//
// Alanlar SUNUCUDAN gelir (/connections/platforms): hangi alanlar, hangisi
// gizli, hangisi zorunlu, ve anahtarın satıcı panelinde nereden alınacağı.
// Masaüstüne gömülmez — yeni bir pazaryeri eklendiğinde bu dosya değişmez.
//
// Akış:
//   yeni kayıt      -> [API bilgilerini kaydet ve bağlan]
//   mevcut kayıt    -> [API bilgilerini güncelle ve bağlan] [Bağlantıyı kes]
//
// Kaydet önce şifreli olarak yazar, sonra pazaryerine gerçek doğrulama isteği
// atar. Sonuç sayfanın içinde gösterilir; başarısız olsa bile kayıt silinmez.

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
    PlatformCredentialPage(ApiClient *api,
                           const QString &businessPartnerId,
                           const QJsonObject &platform,
                           const QJsonObject &connection,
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
    // ızgara bunları alıp bağlantıları oluşturur.
    //
    // Spec gereği müşteri ile bağlantısı birlikte oluşuyor; kullanıcı önce
    // kaydedip sonra geri dönmek zorunda kalmıyor.
    bool collected() const { return m_collected; }
    QJsonObject collectedCredentials() const { return m_collectedCreds; }

signals:
    // Kullanıcı Geri'ye bastı ya da toplama kipinde bilgiler alındı.
    // Izgara bunu dinleyip kart görünümüne dönüyor.
    void closed();

private:
    void buildHeader(QVBoxLayout *lay, const QJsonObject &connection);
    void buildFields(QVBoxLayout *lay);
    void buildGuide(QVBoxLayout *lay);
    void buildButtons(QVBoxLayout *lay);

    // Formdaki değerleri toplar. Dokunulmayan gizli alan maskeli hâliyle
    // gönderilir; sunucu onu "değiştirilmedi" sayıp saklı değeri korur.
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
    QMap<QString, QString> m_maskedInitial; // gizli alanın açılıştaki maskesi

    QLabel *m_result = nullptr;
    QPushButton *m_saveBtn = nullptr;
    QPushButton *m_disconnectBtn = nullptr;
};

#endif // PLATFORMCREDENTIALPAGE_H
