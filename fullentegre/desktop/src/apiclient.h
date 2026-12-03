// API istemcisi: backend'e HTTP istekleri gönderir. Her isteğe Bearer başlığı
// ekler; access dolunca arka planda refresh ile yeniler (ADR-0022).

#ifndef APICLIENT_H
#define APICLIENT_H

#include <QObject>
#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <functional>

class ApiClient : public QObject
{
    Q_OBJECT
public:
    explicit ApiClient(QObject *parent = nullptr);

    void setBaseUrl(const QString &url);
    void setAccessToken(const QString &token);
    void setRefreshToken(const QString &token);

    // Kimlik doğrulama
    void login(const QString &firstName, const QString &lastName,
               const QString &password,
               std::function<void(bool ok, QJsonObject data)> callback);
    void refresh(std::function<void(bool ok, QString newAccess)> callback);
    void logout(std::function<void(bool ok)> callback);

    // Kullanıcı yönetimi
    void listUsers(std::function<void(bool ok, QJsonArray users)> callback);
    void createUser(const QJsonObject &body,
                    std::function<void(bool ok, QString error)> callback);
    void updateUser(const QString &id, const QJsonObject &body,
                    std::function<void(bool ok, QString error)> callback);

    // İş ortağı (BusinessPartner)
    void getOwner(std::function<void(bool ok, QJsonObject partner)> callback);
    void updateBusinessPartner(const QString &id, const QJsonObject &body,
                     std::function<void(bool ok, QString error)> callback);
    void listCustomers(std::function<void(bool ok, QJsonArray customers)> callback);
    // Oluşan kaydı döndürür; kimliği, aynı sayfadan API bağlantısı eklemek
    // için gerekiyor (müşteri kaydedilmeden bağlantı eklenemez).
    void createBusinessPartner(const QJsonObject &body,
                     std::function<void(bool ok, QJsonObject partner,
                                        QString error)> callback);
    void deleteBusinessPartner(const QString &id,
                     std::function<void(bool ok, QString error)> callback);

    // Platform bağlantıları (Connection)
    //
    // createConnection ve updateConnection oluşan/güncellenen kaydı döndürür;
    // kimliği doğrulama çağrısı için gerekiyor (kaydet-ve-bağlan akışı).
    void listPlatforms(std::function<void(bool ok, QJsonArray platforms)> callback);
    void listConnections(const QString &businessPartnerId,
                         std::function<void(bool ok, QJsonArray conns)> callback);
    void getConnection(const QString &id,
                       std::function<void(bool ok, QJsonObject conn)> callback);
    void createConnection(const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    void updateConnection(const QString &id, const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    void deleteConnection(const QString &id,
                          std::function<void(bool ok, QString error)> callback);

    // Doğrulama dört sonuçtan birini döner ve HEPSİ HTTP 200'dür; başarısızlık
    // istemcinin hatası değil, doğrulamanın sonucudur. Bu yüzden callback
    // "ok" değil "outcome" taşıyor:
    //   ok · bad_credentials · unreachable · pending_authorization
    void testConnection(const QString &id,
                        std::function<void(bool reached, QString outcome,
                                           QString message)> callback);

    // Bağlantıyı kes: kimlik bilgisi silinmez, durum "bağlı değil" olur.
    void disconnectConnection(const QString &id,
                              std::function<void(bool ok, QString error)> callback);

    // Sipariş paneli
    //
    // Panel satır listesini ve sayaçları TEK istekte alır: sekme ve kenar
    // çubuğu sayıları aynı yanıtta gelir.
    void listOrderPackages(const QString &query,
                           std::function<void(bool ok, QJsonObject data)> callback);
    void getOrderPackage(const QString &id, const QString &sellerId,
                         std::function<void(bool ok, QJsonObject pkg)> callback);
    void listOrderSellers(std::function<void(bool ok, QJsonArray sellers)> callback);
    void pendingShipmentCount(std::function<void(bool ok, int count)> callback);
    void listMarketplaceCapabilities(
        std::function<void(bool ok, QJsonArray caps)> callback);

    // Hazırlama ve bozma. Pazaryerine bildirim gerekip gerekmediğine SUNUCU
    // karar verir; burada pazaryeri adı geçmez.
    void preparePackage(const QString &id, const QString &sellerId,
                        std::function<void(bool ok, QJsonObject pkg,
                                           QString error)> callback);
    void unpackPackage(const QString &id, const QString &sellerId,
                       std::function<void(bool ok, QJsonObject pkg,
                                          QString error)> callback);
    void unpackPackages(const QString &sellerId, const QStringList &ids,
                        std::function<void(bool ok, QJsonArray results,
                                           QString error)> callback);
    void preparePackages(const QString &sellerId, const QStringList &ids,
                         std::function<void(bool ok, QJsonArray results,
                                            QString error)> callback);

    // --- Kargo firması değiştirme ---

    // listCarriers, paket için seçilebilir kargo firmalarını getirir.
    // Liste pazaryerinden geliyor; elle yazılmıyor.
    void listCarriers(const QString &id, const QString &sellerId,
                      std::function<void(bool ok, QString currentCarrier,
                                         QJsonArray carriers,
                                         QString error)> callback);

    // changeCarrier, tek paketin kargo firmasını değiştirir.
    //
    // errorCode AYRI taşınıyor: "firma kabul edilmedi" ile "çok sık
    // denediniz" farklı şeyler ve kullanıcı farklı davranmalı. Tek metin
    // taşınırsa arayüz ikisini ayırt edemez.
    void changeCarrier(const QString &id, const QString &sellerId,
                       const QString &carrierCode, const QString &carrierName,
                       std::function<void(bool ok, QJsonObject pkg,
                                          QString errorCode,
                                          QString error)> callback);

    // changeCarriers, toplu değiştirme. Seçim PAKET BAŞINA kod taşıyor:
    // paketler farklı pazaryerlerine ait olabilir ve her pazaryerinin
    // kodları başkadır.
    void changeCarriers(const QString &sellerId, const QJsonArray &selections,
                        std::function<void(bool ok, QJsonArray results,
                                           QString error)> callback);

    // Etkinlik
    void listActivity(int limit, int offset,
                      std::function<void(bool ok, QJsonArray entries)> callback);

signals:
    void tokenRefreshed(const QString &newAccess);
    void sessionExpired();

private:
    QNetworkRequest buildRequest(const QString &path) const;

    // send, bütün isteklerin geçtiği tek kapı.
    //
    // 401 gelirse refresh jetonuyla yeni access jetonu alıp isteği BİR KEZ
    // tekrar dener. Access jetonu 15 dakika geçerli; yenileme devrede
    // olmadığı sürece uygulama açık kaldıkça her çağrı sessizce başarısız
    // oluyor ve ekranlar boş görünüyordu.
    //
    // verb: "GET" | "POST" | "PUT" | "DELETE".
    // retried: iç kullanım; yenilemeden sonraki tekrar denemede true.
    void send(const QString &verb, const QString &path,
              const QByteArray &body,
              std::function<void(int status, QByteArray data)> done,
              bool retried = false);

    // Yanıt gövdesindeki "message" alanı; yoksa boş dize.
    static QString errorMessage(const QByteArray &data);

    QNetworkAccessManager m_net;
    QString m_baseUrl;
    QString m_accessToken;
    QString m_refreshToken;
    bool m_refreshing = false;

    // Yenileme sürerken gelen 401'lerin geri çağrıları. Tek bir yenileme
    // isteği atılıyor; biten yenileme hepsini birden uyandırıyor. Kuyruk
    // olmasaydı eşzamanlı istekler sessizce düşerdi.
    QList<std::function<void(bool)>> m_refreshWaiters;
};

#endif // APICLIENT_H
