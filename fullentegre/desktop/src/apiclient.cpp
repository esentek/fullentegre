// Backend API istemcisi. Her isteğe Authorization: Bearer başlığı ekler.
// 401 döndüğünde refresh jeton ile yenileme dener; başarısızsa oturum
// kapanır (sessionExpired sinyali).

#include "apiclient.h"
#include "tokenvault.h"

#include <QJsonDocument>
#include <QJsonArray>
#include <QUrlQuery>

ApiClient::ApiClient(QObject *parent)
    : QObject(parent)
{
}

void ApiClient::setBaseUrl(const QString &url)
{
    m_baseUrl = url;
}

void ApiClient::setAccessToken(const QString &token)
{
    m_accessToken = token;
}

void ApiClient::setRefreshToken(const QString &token)
{
    m_refreshToken = token;
}

QNetworkRequest ApiClient::buildRequest(const QString &path) const
{
    QNetworkRequest req(QUrl(m_baseUrl + path));
    req.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    if (!m_accessToken.isEmpty())
        req.setRawHeader("Authorization",
                         ("Bearer " + m_accessToken).toUtf8());
    return req;
}

void ApiClient::login(const QString &firstName, const QString &lastName,
                      const QString &password,
                      std::function<void(bool, QJsonObject)> callback)
{
    QJsonObject body;
    body["first_name"] = firstName;
    body["last_name"] = lastName;
    body["password"] = password;

    auto *reply = m_net.post(
        buildRequest("/api/v1/auth/login"),
        QJsonDocument(body).toJson(QJsonDocument::Compact));

    connect(reply, &QNetworkReply::finished, this, [this, reply, callback]() {
        reply->deleteLater();
        auto doc = QJsonDocument::fromJson(reply->readAll());
        bool ok = reply->attribute(
            QNetworkRequest::HttpStatusCodeAttribute).toInt() == 200;

        if (ok) {
            auto obj = doc.object();
            m_accessToken = obj["access_token"].toString();
            m_refreshToken = obj["refresh_token"].toString();

            TokenVault::saveAccessToken(m_accessToken);
            TokenVault::saveRefreshToken(m_refreshToken);
        }

        callback(ok, doc.object());
    });
}

void ApiClient::refresh(std::function<void(bool, QString)> callback)
{
    // Yenileme sürerken gelen istek kuyruğa giriyor. Eskiden sessizce
    // düşürülüyordu: aynı anda iki çağrı 401 alırsa ikincisinin geri
    // çağrısı hiç çalışmıyor ve ekran sonsuza kadar boş kalıyordu.
    if (m_refreshing) {
        m_refreshWaiters.append([callback](bool ok) {
            callback(ok, {});
        });
        return;
    }
    m_refreshing = true;

    QJsonObject body;
    body["refresh_token"] = m_refreshToken;

    auto *reply = m_net.post(
        buildRequest("/api/v1/auth/refresh"),
        QJsonDocument(body).toJson(QJsonDocument::Compact));

    connect(reply, &QNetworkReply::finished, this, [this, reply, callback]() {
        reply->deleteLater();
        m_refreshing = false;

        auto doc = QJsonDocument::fromJson(reply->readAll());
        int status = reply->attribute(
            QNetworkRequest::HttpStatusCodeAttribute).toInt();

        const bool ok = (status == 200);
        QString newAccess;
        if (ok) {
            newAccess = doc.object()["access_token"].toString();
            m_accessToken = newAccess;
            TokenVault::saveAccessToken(newAccess);
            emit tokenRefreshed(newAccess);
        } else {
            // Refresh jetonu da geçersiz: oturum gerçekten bitti.
            emit sessionExpired();
        }

        callback(ok, newAccess);

        // Bekleyenleri uyandır. Liste önce boşaltılıyor; geri çağrılardan
        // biri yeni bir yenileme başlatırsa kuyruk karışmasın.
        const auto waiters = m_refreshWaiters;
        m_refreshWaiters.clear();
        for (const auto &w : waiters) {
            w(ok);
        }
    });
}

// send, bütün isteklerin geçtiği tek kapı. 401'de jetonu yenileyip bir kez
// tekrar dener.
void ApiClient::send(const QString &verb, const QString &path,
                     const QByteArray &body,
                     std::function<void(int, QByteArray)> done,
                     bool retried)
{
    QNetworkRequest req = buildRequest(path);

    QNetworkReply *reply = nullptr;
    if (verb == "GET") {
        reply = m_net.get(req);
    } else if (verb == "POST") {
        reply = m_net.post(req, body);
    } else if (verb == "PUT") {
        reply = m_net.put(req, body);
    } else {
        reply = m_net.deleteResource(req);
    }

    connect(reply, &QNetworkReply::finished, this,
            [this, reply, verb, path, body, done, retried]() {
        reply->deleteLater();
        const int status = reply->attribute(
            QNetworkRequest::HttpStatusCodeAttribute).toInt();
        const QByteArray data = reply->readAll();

        // Access jetonu 15 dakikada doluyor. Bir kez yenileyip tekrar dene;
        // ikinci 401'de uğraşmayı bırak, oturum gerçekten bitmiştir.
        if (status == 401 && !retried && !m_refreshToken.isEmpty()) {
            refresh([this, verb, path, body, done](bool ok, QString) {
                if (!ok) {
                    done(401, {});
                    return;
                }
                send(verb, path, body, done, true);
            });
            return;
        }

        done(status, data);
    });
}

QString ApiClient::errorMessage(const QByteArray &data)
{
    return QJsonDocument::fromJson(data).object()["message"].toString();
}

void ApiClient::logout(std::function<void(bool)> callback)
{
    auto *reply = m_net.post(
        buildRequest("/api/v1/auth/logout"), QByteArray());

    connect(reply, &QNetworkReply::finished, this, [reply, callback]() {
        reply->deleteLater();
        TokenVault::clearAll();
        int status = reply->attribute(
            QNetworkRequest::HttpStatusCodeAttribute).toInt();
        callback(status == 204 || status == 200);
    });
}

void ApiClient::listUsers(std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/users/", {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::createUser(const QJsonObject &body,
                           std::function<void(bool, QString)> callback)
{
    send("POST", "/api/v1/users/",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        callback(status == 201, status == 201 ? QString() : errorMessage(data));
    });
}

void ApiClient::updateUser(const QString &id, const QJsonObject &body,
                           std::function<void(bool, QString)> callback)
{
    send("PUT", "/api/v1/users/" + id,
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        callback(status == 204, status == 204 ? QString() : errorMessage(data));
    });
}

// ── İş ortağı (BusinessPartner) ──

void ApiClient::getOwner(std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/business-partners/owner", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::updateBusinessPartner(const QString &id, const QJsonObject &body,
                            std::function<void(bool, QString)> callback)
{
    send("PUT", "/api/v1/business-partners/" + id,
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        callback(status == 200, status == 200 ? QString() : errorMessage(data));
    });
}

void ApiClient::listCustomers(std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/business-partners", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::createBusinessPartner(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/business-partners",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::deleteBusinessPartner(const QString &id,
                            std::function<void(bool, QString)> callback)
{
    send("DELETE", "/api/v1/business-partners/" + id, {},
         [callback](int status, QByteArray data) {
        callback(status == 204, status == 204 ? QString() : errorMessage(data));
    });
}

// ── Connection ──

void ApiClient::listPlatforms(std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/connections/platforms", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::listConnections(const QString &businessPartnerId,
                                std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/connections?business_partner_id=" + businessPartnerId,
         {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::getConnection(const QString &id,
                              std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/connections/" + id, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::createConnection(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/connections",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::updateConnection(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/connections/" + id,
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::deleteConnection(const QString &id,
                                 std::function<void(bool, QString)> callback)
{
    send("DELETE", "/api/v1/connections/" + id, {},
         [callback](int status, QByteArray data) {
        callback(status == 204, status == 204 ? QString() : errorMessage(data));
    });
}

// Doğrulamanın dört sonucu da HTTP 200 ile gelir; başarısızlık istemcinin
// hatası değil, doğrulamanın sonucudur. Bu yüzden HTTP koduna değil yanıttaki
// "status" alanına bakılıyor.
//
// reached: sunucuya ulaşıldı ve anlamlı bir yanıt geldi mi. false ise outcome
// boştur ve message ağ hatasını anlatır — bu bizim backend'imize
// ulaşamadığımız durum, pazaryerine değil.
void ApiClient::testConnection(
    const QString &id,
    std::function<void(bool, QString, QString)> callback)
{
    send("POST", "/api/v1/connections/" + id + "/test", {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();

        if (status == 200) {
            callback(true, o["status"].toString(), o["message"].toString());
            return;
        }
        // 400/404 gibi durumlar: doğrulama hiç yapılamadı.
        QString msg = o["message"].toString();
        if (msg.isEmpty()) {
            msg = QString::fromUtf8(
                "Sunucuya ula\304\237\304\261lamad\304\261. Ba\304\237lant\304\261n\304\261z\304\261 kontrol edin.");
        }
        callback(false, {}, msg);
    });
}

void ApiClient::disconnectConnection(
    const QString &id, std::function<void(bool, QString)> callback)
{
    send("POST", "/api/v1/connections/" + id + "/disconnect", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, status == 200 ? QString() : errorMessage(data));
    });
}

// ── Activity ──

void ApiClient::listActivity(int limit, int offset,
                             std::function<void(bool, QJsonArray)> callback)
{
    const QString path = QString("/api/v1/activity?limit=%1&offset=%2")
                             .arg(limit).arg(offset);
    send("GET", path, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

// ── Sipariş paneli ──

void ApiClient::listOrderPackages(
    const QString &query,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/orders/packages" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getOrderPackage(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject)> callback)
{
    const QString path = "/api/v1/orders/packages/" + id +
                         "?seller_id=" + sellerId;
    send("GET", path, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listOrderSellers(
    std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/orders/sellers", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::pendingShipmentCount(std::function<void(bool, int)> callback)
{
    send("GET", "/api/v1/orders/pending-shipments", {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["count"].toInt());
    });
}

void ApiClient::listMarketplaceCapabilities(
    std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/orders/capabilities", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::preparePackage(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;

    send("POST", "/api/v1/orders/packages/" + id + "/prepare",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::unpackPackage(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;

    send("POST", "/api/v1/orders/packages/" + id + "/unpack",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::preparePackages(
    const QString &sellerId, const QStringList &ids,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    QJsonArray arr;
    for (const auto &id : ids) {
        arr.append(id);
    }
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["package_ids"] = arr;

    send("POST", "/api/v1/orders/packages/prepare",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o["results"].toArray(), {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

// unpackPackages, toplu hazırlamanın aynadaki eşi. Gövde ve yanıt biçimi
// aynı; sunucu paket başına sonucu döndürüyor.
void ApiClient::unpackPackages(
    const QString &sellerId, const QStringList &ids,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    QJsonArray arr;
    for (const auto &id : ids) {
        arr.append(id);
    }
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["package_ids"] = arr;

    send("POST", "/api/v1/orders/packages/unpack",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o["results"].toArray(), {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

// --- Kargo firması değiştirme ---

void ApiClient::listCarriers(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QString, QJsonArray, QString)> callback)
{
    const QString path = "/api/v1/orders/packages/" + id +
                         "/carriers?seller_id=" + sellerId;

    send("GET", path, {}, [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o["current_carrier"].toString(),
                     o["carriers"].toArray(), {});
        } else {
            callback(false, {}, {}, o["message"].toString());
        }
    });
}

void ApiClient::changeCarrier(
    const QString &id, const QString &sellerId,
    const QString &carrierCode, const QString &carrierName,
    std::function<void(bool, QJsonObject, QString, QString)> callback)
{
    QJsonObject body;
    body["seller_id"]    = sellerId;
    body["carrier_code"] = carrierCode;
    body["carrier_name"] = carrierName;

    send("POST", "/api/v1/orders/packages/" + id + "/carrier",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {}, {});
        } else {
            // HATA KODU TAŞINIYOR. Sunucu üç durumu ayırıyor:
            // cargo.carrier_rejected, cargo.change_too_soon,
            // cargo.marketplace_unreachable. Arayüz hangisinin olduğunu
            // bilmeden doğru rengi ve doğru yönlendirmeyi veremez.
            callback(false, {}, o["code"].toString(), o["message"].toString());
        }
    });
}

void ApiClient::changeCarriers(
    const QString &sellerId, const QJsonArray &selections,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    QJsonObject body;
    body["seller_id"]  = sellerId;
    body["selections"] = selections;

    send("POST", "/api/v1/orders/packages/carrier",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o["results"].toArray(), {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}
