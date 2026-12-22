// Backend API istemcisi. Her isteğe Authorization: Bearer başlığı ekler.
// 401 döndüğünde refresh jeton ile yenileme dener; başarısızsa oturum
// kapanır (sessionExpired sinyali).

#include "apiclient.h"
#include "tokenvault.h"

#include <QJsonDocument>
#include <QJsonArray>
#include <QUrlQuery>
#include <QUrl>

#include <memory>
#include <QHostAddress>

ApiClient::ApiClient(QObject *parent)
    : QObject(parent)
{
}

bool ApiClient::setBaseUrl(const QString &url)
{
    const QString temiz = url.trimmed();
    if (!isAllowedServerUrl(temiz)) {
        // Eski adres de bırakılmıyor: reddedilen adresten sonra giden bir
        // istek, kullanıcının artık kullanmadığı bir sunucuya gitmesin.
        m_baseUrl.clear();
        return false;
    }
    // Sondaki eğik çizgi atılıyor; yollar zaten "/api/..." ile başlıyor.
    m_baseUrl = temiz;
    while (m_baseUrl.endsWith('/'))
        m_baseUrl.chop(1);
    return true;
}

bool ApiClient::isAllowedServerUrl(const QString &url, QString *reason)
{
    auto red = [reason](const char *mesaj) {
        if (reason) *reason = QString::fromUtf8(mesaj);
        return false;
    };

    const QUrl u(url.trimmed(), QUrl::StrictMode);
    if (url.trimmed().isEmpty() || !u.isValid() || u.host().isEmpty())
        return red("Sunucu adresi geçersiz. Örnek: https://sunucu.firma.com");
    if (!u.userInfo().isEmpty())
        return red("Sunucu adresinde kullanıcı adı ya da şifre olamaz.");

    const QString sema = u.scheme().toLower();
    if (sema == QLatin1String("https"))
        return true;
    if (sema != QLatin1String("http"))
        return red("Sunucu adresi http:// ya da https:// ile başlamalı.");

    // http yalnız bu makineye.
    const QString host = u.host().toLower();
    if (host == QLatin1String("localhost"))
        return true;
    const QHostAddress adres(host);
    if (!adres.isNull() && adres.isLoopback())
        return true;

    return red("Başka bir makinedeki sunucuya yalnız https:// ile "
               "bağlanılabilir. http:// ile şifreniz ve anahtarlarınız "
               "ağda açık metin olarak gider.");
}

QString ApiClient::rotatedRefreshToken(const QJsonObject &refreshResponse,
                                       const QString &current)
{
    const QString yeni = refreshResponse.value("refresh_token").toString();
    return yeni.isEmpty() ? current : yeni;
}

QByteArray ApiClient::logoutBody(const QString &refreshToken)
{
    if (refreshToken.isEmpty())
        return {};
    QJsonObject body;
    body["refresh_token"] = refreshToken;
    return QJsonDocument(body).toJson(QJsonDocument::Compact);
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
            // Jeton hangi sunucudan alındıysa yalnız oraya gönderilir;
            // otomatik giriş bu adresi kullanıyor.
            TokenVault::saveServerUrl(m_baseUrl);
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

            // Sunucu yeni refresh jetonu verdiyse eskisinin yerine geçiyor.
            const QString yeniRefresh =
                rotatedRefreshToken(doc.object(), m_refreshToken);
            if (yeniRefresh != m_refreshToken) {
                m_refreshToken = yeniRefresh;
                TokenVault::saveRefreshToken(yeniRefresh);
            }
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
    // BOŞ KİMLİKLİ İSTEK HİÇ GÖNDERİLMİYOR.
    //
    // "/items//components" gibi bir yol sunucuda 404 doğuruyor ve 404'ün
    // mesajı kullanıcıya "beklenmeyen bir hata oluştu" diye çıkıyordu:
    // ne kullanıcı ne de biz hangi isteğin düştüğünü görebiliyorduk.
    // Kimliği boş bir istek zaten hiçbir işe yaramıyor; göndermeden önce
    // kesiliyor ve sebebi yazılıyor.
    // YALNIZ "//" engelleniyor, eğik çizgiyle BİTEN yol değil.
    //
    // İlk hâli sondaki eğik çizgiyi de boş kimlik sayıyordu ve
    // "/api/v1/users/" gibi gerçek uçları engelliyordu: giriş ekranında
    // kullanıcı listesi hiç yüklenmedi. Sondaki eğik çizgi bu projede
    // meşru bir uç biçimi; ortadaki boş bölüm ise her zaman hata.
    const QString yolGovdesi = path.section('?', 0, 0);
    if (yolGovdesi.contains(QStringLiteral("//"))) {
        QJsonObject hata;
        hata["code"]    = QStringLiteral("client.missing_id");
        hata["message"] = QString::fromUtf8(
            "Kayıt kimliği boş olduğu için istek gönderilemedi. "
            "Sayfayı kapatıp yeniden açın.");
        done(0, QJsonDocument(hata).toJson(QJsonDocument::Compact));
        return;
    }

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
        buildRequest("/api/v1/auth/logout"), logoutBody(m_refreshToken));

    // Jetonlar yanıt beklenmeden bellekten siliniyor: çıkış sunucuya
    // ulaşmasa da bu istemci onları bir daha kullanmasın.
    m_accessToken.clear();
    m_refreshToken.clear();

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

// sahipSorgusu, tek kayıtlık bağlantı çağrılarının sorgu dizesi.
static QString sahipSorgusu(const QString &businessPartnerId)
{
    return "?business_partner_id=" +
           QString::fromUtf8(QUrl::toPercentEncoding(businessPartnerId));
}

void ApiClient::getConnection(const QString &id,
                              const QString &businessPartnerId,
                              std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/connections/" + id + sahipSorgusu(businessPartnerId), {},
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
    const QString &id, const QString &businessPartnerId,
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    // SAHİP GÖVDEDE: sunucu güncellemede kimliği gövdeden okuyor.
    QJsonObject govde = body;
    govde["business_partner_id"] = businessPartnerId;
    send("PUT", "/api/v1/connections/" + id,
         QJsonDocument(govde).toJson(QJsonDocument::Compact),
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
                                 const QString &businessPartnerId,
                                 std::function<void(bool, QString)> callback)
{
    send("DELETE", "/api/v1/connections/" + id + sahipSorgusu(businessPartnerId), {},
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
    const QString &id, const QString &businessPartnerId,
    std::function<void(bool, QString, QString)> callback)
{
    send("POST", "/api/v1/connections/" + id + "/test" +
                 sahipSorgusu(businessPartnerId), {},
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
    const QString &id, const QString &businessPartnerId,
    std::function<void(bool, QString)> callback)
{
    send("POST", "/api/v1/connections/" + id + "/disconnect" +
                 sahipSorgusu(businessPartnerId), {},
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
    topluGonder("/api/v1/orders/packages/prepare", sellerId, "package_ids",
                arr, std::move(callback));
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
    topluGonder("/api/v1/orders/packages/unpack", sellerId, "package_ids",
                arr, std::move(callback));
}

// topluGonder, toplu sipariş isteğini sunucunun sınırına göre parçalar.
//
// SUNUCU TEK İSTEKTE EN ÇOK 200 PAKET KABUL EDİYOR (package.batch_too_large).
// Sınır, tek bir isteğin on binlerce paketle sunucuyu ve satıcının
// pazaryeri kotasını tüketmesini engelliyor. Ekran bunu bilmek zorunda
// değil: seçim burada 200'lük parçalara bölünüp SIRAYLA gönderiliyor ve
// paket başına sonuçlar tek listede birleşiyor.
//
// SIRAYLA, PARALEL DEĞİL: paralel gönderilseydi sınırın korumaya
// çalıştığı yük aynen geri gelirdi.
//
// BİR PARÇA BAŞARISIZ OLURSA DURULUYOR: o ana kadarki sonuçlar ve hata
// birlikte dönüyor; kullanıcı hangi paketlerin işlendiğini görüyor.
void ApiClient::topluGonder(
    const QString &path, const QString &sellerId, const QString &alan,
    const QJsonArray &hepsi,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    if (hepsi.isEmpty()) {
        callback(true, {}, {});
        return;
    }
    // DURUM ORTAK BİR YAPIDA: bekleyen ağ isteği onu canlı tutuyor, son
    // parça bitince kendiliğinden serbest kalıyor. Kendine referans
    // tutan bir fonksiyon nesnesi yok; döngü ve sızıntı da yok.
    auto d = std::make_shared<TopluIstek>();
    d->path = path;
    d->sellerId = sellerId;
    d->alan = alan;
    d->hepsi = hepsi;
    d->callback = std::move(callback);
    topluParca(d, 0);
}

void ApiClient::topluParca(std::shared_ptr<TopluIstek> d, int bas)
{
    QJsonArray parca;
    for (int i = bas; i < d->hepsi.size() && i < bas + kTopluSinir; ++i) {
        parca.append(d->hepsi.at(i));
    }
    QJsonObject body;
    body["seller_id"] = d->sellerId;
    body[d->alan] = parca;

    send("POST", d->path,
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [this, d, bas](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status != 200) {
            d->callback(false, d->sonuclar, o["message"].toString());
            return;
        }
        for (const auto &r : o["results"].toArray()) {
            d->sonuclar.append(r);
        }
        const int sonraki = bas + kTopluSinir;
        if (sonraki < d->hepsi.size()) {
            topluParca(d, sonraki);
            return;
        }
        d->callback(true, d->sonuclar, {});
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
    topluGonder("/api/v1/orders/packages/carrier", sellerId, "selections",
                selections, std::move(callback));
}

// ───────── Katalog: Kalem ve Ürün Yönetimi ─────────
//
// Üç kalıp tekrarlıyor ve üçü de aşağıda bir kez yazılmış:
//   adliListe  -> dizi döner (birim, marka, tedarikçi)
//   adliEkle   -> yalnız ad gönderir, kayıt ya da hata döner
//   nesneDon   -> tek nesne ya da hata mesajı döner

namespace {

// katalogYol, satıcı kimliğini sorgu dizesine ekler. Hiçbir katalog ucu
// satıcısız çağrılmıyor (ADR-0036).
QString katalogYol(const QString &son, const QString &sellerId)
{
    return "/api/v1/catalog" + son + "?seller_id=" + sellerId;
}

// enc, sorgu dizesine konan değeri kaçışlar.
//
// Barkod ve şablon adı gibi değerler kullanıcıdan geliyor ve içinde
// boşluk ya da & olabiliyor; kaçışlanmazsa sorgu parçalanıyor.
QString enc(const QString &deger)
{
    return QString::fromLatin1(QUrl::toPercentEncoding(deger));
}

} // namespace

void ApiClient::listCatalogUnits(
    const QString &sellerId, std::function<void(bool, QJsonArray)> callback)
{
    send("GET", katalogYol("/units", sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::getCatalogRepresentativeUse(
    const QString &itemId, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("GET", katalogYol("/items/" + itemId + "/representative-use",
                           sellerId), {},
         [callback](int status, QByteArray data) {
        const QJsonObject o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o, o["message"].toString());
    });
}

void ApiClient::listCatalogComponentBases(
    const QString &sellerId, const QString &itemId, const QString &groupId,
    std::function<void(bool, QJsonArray)> callback)
{
    QUrlQuery q;
    q.addQueryItem("seller_id", sellerId);
    if (!itemId.isEmpty())  q.addQueryItem("item_id", itemId);
    if (!groupId.isEmpty()) q.addQueryItem("group_id", groupId);
    send("GET", "/api/v1/catalog/component-bases?" + q.toString(QUrl::FullyEncoded),
         {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::seedCatalogDefaultUnits(
    const QString &sellerId, std::function<void(bool, QJsonArray)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;

    send("POST", "/api/v1/catalog/units/defaults", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::createCatalogUnit(
    const QString &sellerId, const QString &name,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["name"]      = name;

    send("POST", "/api/v1/catalog/units", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        // 201 de 200 de kabul: sunucu var olan birimi döndürürse hata değil,
        // kullanıcı zaten onu seçmek istiyordu.
        if (status == 201 || status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::listCatalogBrands(
    const QString &sellerId, std::function<void(bool, QJsonArray)> callback)
{
    send("GET", katalogYol("/brands", sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::createCatalogBrand(
    const QString &sellerId, const QString &name,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["name"]      = name;

    send("POST", "/api/v1/catalog/brands", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201 || status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::listCatalogSuppliers(
    const QString &sellerId, std::function<void(bool, QJsonArray)> callback)
{
    send("GET", katalogYol("/suppliers", sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::listCatalogSellers(
    std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/catalog/sellers", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).array());
    });
}

void ApiClient::listCatalogItems(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/items" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::searchCatalogItems(
    const QString &sellerId, const QString &search,
    std::function<void(bool, QJsonArray)> callback)
{
    const QString path = katalogYol("/items/search", sellerId) +
                         "&search=" + QUrl::toPercentEncoding(search);

    send("GET", path, {}, [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["items"].toArray());
    });
}

void ApiClient::getCatalogItem(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("GET", katalogYol("/items/" + id, sellerId), {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::createCatalogItem(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/items", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::updateCatalogItem(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/catalog/items/" + id, QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::listCatalogItemGroups(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/item-groups" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogItemGroup(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/item-groups/" + id + "?seller_id=" + sellerId,
         {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::updateCatalogItemGroup(
    const QString &id, const QString &sellerId, const QString &name,
    const QString &itemType, std::function<void(bool, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["name"]      = name;
    // Tür BOŞ gidebiliyor: o zaman kalemlerin türüne dokunulmuyor.
    if (!itemType.isEmpty()) body["item_type"] = itemType;

    send("PUT", "/api/v1/catalog/item-groups/" + id,
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        callback(status == 200, errorMessage(data));
    });
}

void ApiClient::deleteCatalogItemGroup(
    const QString &id, const QString &sellerId,
    std::function<void(bool, int, QString)> callback)
{
    send("DELETE", "/api/v1/catalog/item-groups/" + id +
                   "?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        const QJsonObject o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["orphaned"].toInt(), errorMessage(data));
    });
}

void ApiClient::listCatalogItemTree(
    const QString &sellerId, const QString &haricTutulan,
    std::function<void(bool, QJsonObject)> callback)
{
    QString yol = "/api/v1/catalog/item-tree?seller_id=" + sellerId;
    if (!haricTutulan.isEmpty()) yol += "&exclude_item_id=" + haricTutulan;
    send("GET", yol, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogFormulaSources(
    const QString &sellerId, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/formula-sources?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogRootNames(
    const QString &sellerId, const QString &search, int limit,
    std::function<void(bool, QStringList, int)> callback)
{
    QString path = katalogYol("/items/root-names", sellerId) +
                   "&limit=" + QString::number(limit);
    if (!search.isEmpty()) {
        path += "&search=" + QUrl::toPercentEncoding(search);
    }

    send("GET", path, {}, [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status != 200) {
            callback(false, {}, 0);
            return;
        }
        QStringList adlar;
        for (const auto &v : o["names"].toArray()) {
            adlar.append(v.toString());
        }
        callback(true, adlar, o["total"].toInt());
    });
}

void ApiClient::deleteCatalogItem(const QString &id, const QString &sellerId,
                                  bool force,
                                  std::function<void(bool, QString, QString)> callback)
{
    // Satıcı kimliği sorgu dizesinde: DELETE isteğinin gövdesi yok ve
    // sunucu kayıt sahipliğini sorgudan okuyor.
    QString yol = "/api/v1/catalog/items/" + id + "?seller_id=" + sellerId;
    if (force) yol += "&force=true";

    send("DELETE", yol, {}, [callback](int status, QByteArray data) {
        if (status == 204) {
            callback(true, {}, {});
            return;
        }
        // Hata KODU da dönüyor: ekran "onaylanabilir engel" ile
        // "onaylanamaz engel" arasını ayırmak zorunda.
        const auto o = QJsonDocument::fromJson(data).object();
        callback(false, o["message"].toString(), o["code"].toString());
    });
}

void ApiClient::setCatalogItemAttributes(
    const QString &id, const QString &sellerId, const QJsonArray &attributes,
    std::function<void(bool, QString)> callback)
{
    QJsonObject body;
    body["seller_id"]  = sellerId;
    body["attributes"] = attributes;

    send("PUT", "/api/v1/catalog/items/" + id + "/attributes",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        if (status == 200) {
            callback(true, {});
        } else {
            callback(false, QJsonDocument::fromJson(data).object()["message"].toString());
        }
    });
}

void ApiClient::setCatalogComponents(
    const QString &id, const QString &sellerId, const QJsonArray &lines,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["lines"]     = lines;

    send("PUT", "/api/v1/catalog/items/" + id + "/components",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        if (status == 200) {
            callback(true, QJsonDocument::fromJson(data).array(), {});
            return;
        }
        // Çevrim hatası mesajı çevrimin hangi kalemlerden geçtiğini yazıyor;
        // olduğu gibi kullanıcıya gösteriliyor.
        callback(false, {}, QJsonDocument::fromJson(data).object()["message"].toString());
    });
}

void ApiClient::listCatalogComponentChildren(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonArray, QString)> callback)
{
    send("GET", katalogYol("/items/" + id + "/components", sellerId), {},
         [callback](int status, QByteArray data) {
        if (status == 200) {
            callback(true, QJsonDocument::fromJson(data).array(), {});
        } else {
            callback(false, {}, QJsonDocument::fromJson(data).object()["message"].toString());
        }
    });
}

void ApiClient::listCatalogItemMovements(
    const QString &id, const QString &sellerId, bool includeClosed,
    int limit, int offset,
    std::function<void(bool, QJsonObject)> callback)
{
    const QString path = katalogYol("/items/" + id + "/movements", sellerId) +
                         "&include_closed=" +
                         (includeClosed ? QStringLiteral("true")
                                        : QStringLiteral("false")) +
                         "&limit=" + QString::number(limit) +
                         "&offset=" + QString::number(offset);

    send("GET", path, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogMovement(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("GET", katalogYol("/movements/" + id, sellerId), {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::createCatalogItemMovement(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/items/" + id + "/movements",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::correctCatalogMovement(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/movements/" + id + "/correct",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::listCatalogDocuments(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/documents" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogDocument(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("GET", katalogYol("/documents/" + id, sellerId), {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::createCatalogDocument(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/documents", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        // 201 iki sonuç birden taşıyor: kayıt yazıldı ya da onay bekleniyor.
        // Çağıran taraf needs_confirmation'a bakmak zorunda; "ok" tek başına
        // "kaydedildi" demiyor.
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::reverseCatalogDocument(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;

    send("POST", "/api/v1/catalog/documents/" + id + "/reverse",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::reverseCatalogMovement(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;

    send("POST", "/api/v1/catalog/movements/" + id + "/reverse",
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 201) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}

void ApiClient::updateCatalogProductionRecord(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QString)> callback)
{
    send("PUT", "/api/v1/catalog/production/" + id,
         QJsonDocument(body).toJson(), [callback](int status, QByteArray data) {
        if (status == 200) {
            callback(true, {});
        } else {
            callback(false, QJsonDocument::fromJson(data)
                                .object()["message"].toString());
        }
    });
}

void ApiClient::listCatalogProductionReport(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/reports/production" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogSupplyReport(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/reports/supply" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogProduction(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/production" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogProduction(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("GET", katalogYol("/production/" + id, sellerId), {},
         [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        if (status == 200) {
            callback(true, o, {});
        } else {
            callback(false, {}, o["message"].toString());
        }
    });
}



// ── Ürün ve ürün kategorisi (ADR-0043) ────────────────────────────────────

void ApiClient::listCatalogProducts(
    const QString &query, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/products" + query, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogProduct(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/products/" + id + "?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::createCatalogProduct(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/products", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 201, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::updateCatalogProduct(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/catalog/products/" + id, QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::deleteCatalogProduct(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QString)> callback)
{
    send("DELETE", "/api/v1/catalog/products/" + id +
                   "?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        callback(status == 204, errorMessage(data));
    });
}

// ── Kanal kurulumu, şablon ve görsel (change 19) ──────────────────────────

void ApiClient::getCatalogProductChannels(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/listing/products/" + id + "/channels?seller_id=" +
                enc(sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::saveCatalogProductChannels(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/listing/products/" + id + "/channels",
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::listListingCounts(
    const QString &sellerId, const QStringList &productIds,
    std::function<void(bool, QJsonObject)> callback)
{
    QStringList kodlanmis;
    for (const QString &id : productIds) kodlanmis << enc(id);
    send("GET", "/api/v1/listing/products/listing-counts?seller_id=" +
                enc(sellerId) + "&product_ids=" + kodlanmis.join(","), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::getCatalogProductListings(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/listing/products/" + id + "/listings?seller_id=" +
                enc(sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listSellerListings(
    const QString &sellerId, const QString &targetPartnerId,
    const QString &channel,
    const QList<QPair<QString, QString>> &filters,
    const QStringList &reasons,
    const QString &search, const QString &origin,
    int limit, int offset,
    std::function<void(bool, QJsonObject)> callback)
{
    // SELLER_ID HER ZAMAN GİDİYOR: kayıt sahipliği onunla doğrulanıyor
    // ve yalnız kimlikle çalışan sorgu yok (ADR-0036).
    QString yol = "/api/v1/listing/seller-listings?seller_id=" + enc(sellerId);

    // BOŞ SÜZGEÇ HİÇ GÖNDERİLMİYOR: boş bir parametre sunucuda "bu
    // değere eşit olanlar" diye okunabiliyor ve liste bomboş dönerdi.
    if (!targetPartnerId.isEmpty())
        yol += "&target_partner_id=" + enc(targetPartnerId);
    if (!channel.isEmpty()) yol += "&channel=" + enc(channel);

    // SÜZGEÇ ANAHTARI DA SUNUCUDAN: grup adı burada yazılı değil,
    // yanıttaki `filters[].key` ne ise o gidiyor.
    for (const QPair<QString, QString> &f : filters) {
        if (f.first.isEmpty() || f.second.isEmpty()) continue;
        yol += "&" + enc(f.first) + "=" + enc(f.second);
    }
    // SEBEP BAŞINA BİR PARAMETRE: virgülle birleştirilseydi sebebin
    // kendi metninde geçen virgül süzgeci ikiye bölerdi. Sebep metni
    // pazaryerinin elinde ve serbest yazılmış (ADR-0054 §4).
    for (const QString &sebep : reasons) {
        if (sebep.isEmpty()) continue;
        yol += "&reason=" + enc(sebep);
    }
    if (!search.isEmpty())       yol += "&search=" + enc(search);
    // MENŞE SÜZGECİ: firma / dropshipping. Boşsa gönderilmiyor (tümü).
    if (!origin.isEmpty())       yol += "&origin=" + enc(origin);

    yol += "&limit=" + QString::number(limit)
         + "&offset=" + QString::number(offset);

    send("GET", yol, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::refreshSellerListings(
    const QString &sellerId, const QString &targetPartnerId,
    const QString &channel,
    std::function<void(bool, QString, QString)> callback)
{
    QString yol = "/api/v1/listing/seller-listings/refresh?seller_id="
                  + enc(sellerId);
    if (!targetPartnerId.isEmpty())
        yol += "&target_partner_id=" + enc(targetPartnerId);
    if (!channel.isEmpty()) yol += "&channel=" + enc(channel);

    send("POST", yol, {}, [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        // 202 Accepted: çekme arka planda başladı. 200 de kabul.
        const bool ok = (status == 202 || status == 200);
        callback(ok, o["status"].toString(), o["last_run_at"].toString());
    });
}

void ApiClient::sellerListingsRefreshStatus(
    const QString &sellerId, const QString &targetPartnerId,
    const QString &channel,
    std::function<void(bool, bool, QString)> callback)
{
    QString yol = "/api/v1/listing/seller-listings/refresh-status?seller_id="
                  + enc(sellerId);
    if (!targetPartnerId.isEmpty())
        yol += "&target_partner_id=" + enc(targetPartnerId);
    if (!channel.isEmpty()) yol += "&channel=" + enc(channel);

    send("GET", yol, {}, [callback](int status, QByteArray data) {
        const auto o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["refreshing"].toBool(),
                 o["last_run_at"].toString());
    });
}

void ApiClient::listChannelStores(
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/listing/channel-stores", {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogUnlinkedListings(
    const QString &sellerId, int limit, int offset,
    std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/listing/listings/unlinked?seller_id=" +
                enc(sellerId) + "&limit=" + QString::number(limit) +
                "&offset=" + QString::number(offset), {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::linkCatalogListing(
    const QString &publicationId, const QJsonObject &body,
    std::function<void(bool, QString)> callback)
{
    send("PUT", "/api/v1/listing/listings/" + publicationId + "/link",
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, errorMessage(data));
    });
}

void ApiClient::unlinkSellerListing(
    const QString &publicationId, const QString &sellerId,
    std::function<void(bool, QString)> callback)
{
    // SELLER_ID SORGUDA: gövdesiz bir istek ve sahiplik yine de
    // doğrulanıyor (ADR-0036).
    send("DELETE", "/api/v1/listing/listings/" + publicationId +
                   "/link?seller_id=" + enc(sellerId), {},
         [callback](int status, QByteArray data) {
        const bool oldu = (status == 200 || status == 204);
        callback(oldu, oldu ? QString() : errorMessage(data));
    });
}

void ApiClient::setSellerListingOrigin(
    const QString &sellerId, const QString &channel,
    const QString &barcode, const QString &merchantSku,
    const QString &origin,
    std::function<void(bool, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["channel"] = channel;
    body["barcode"] = barcode;
    body["merchant_sku"] = merchantSku;
    body["origin"] = origin;

    send("PUT", "/api/v1/listing/seller-listings/origin",
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        const bool ok = (status == 200);
        callback(ok, ok ? QString() : errorMessage(data));
    });
}

void ApiClient::previewCatalogChannelValues(
    const QJsonObject &body,
    std::function<void(bool, QJsonArray)> callback)
{
    send("POST", "/api/v1/listing/channel-preview",
         QJsonDocument(body).toJson(QJsonDocument::Compact),
         [callback](int status, QByteArray data) {
        const QJsonObject o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["values"].toArray());
    });
}

void ApiClient::listCatalogChannelRules(
    std::function<void(bool, QJsonArray)> callback)
{
    send("GET", "/api/v1/listing/channel-rules", {},
         [callback](int status, QByteArray data) {
        const QJsonObject o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["rules"].toArray());
    });
}

void ApiClient::listCatalogChannelAttributes(
    const QString &sellerId, const QString &channel,
    const QString &categoryExternalId, bool refresh,
    std::function<void(bool, QJsonObject)> callback)
{
    QString yol = "/api/v1/listing/channel-attributes?seller_id=" +
                  enc(sellerId) +
                  "&channel=" + enc(channel) +
                  "&category_external_id=" +
                  enc(categoryExternalId);
    if (refresh) yol += "&refresh=true";
    send("GET", yol, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::checkCatalogBarcodeCatalogs(
    const QString &sellerId, const QStringList &barcodes,
    const QStringList &channels,
    std::function<void(bool, QJsonObject)> callback)
{
    QString yol = "/api/v1/listing/barcode-catalog?seller_id=" +
                  enc(sellerId);
    for (const QString &b : barcodes) {
        yol += "&barcode=" + enc(b);
    }
    for (const QString &k : channels) {
        yol += "&channel=" + enc(k);
    }
    send("GET", yol, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogTransferTemplates(
    const QString &sellerId, const QString &channel,
    const QString &targetPartnerId,
    std::function<void(bool, QJsonObject)> callback)
{
    QString yol = "/api/v1/listing/transfer-templates?seller_id=" +
                  enc(sellerId) +
                  "&channel=" + enc(channel);
    if (!targetPartnerId.isEmpty()) {
        yol += "&target_partner_id=" + enc(targetPartnerId);
    }
    send("GET", yol, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::createCatalogTransferTemplate(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/listing/transfer-templates",
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 201, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::updateCatalogTransferTemplate(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/listing/transfer-templates/" + id,
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::deleteCatalogTransferTemplate(
    const QString &id, const QString &sellerId,
    std::function<void(bool, QString)> callback)
{
    send("DELETE", "/api/v1/listing/transfer-templates/" + id +
                   "?seller_id=" + enc(sellerId), {},
         [callback](int status, QByteArray data) {
        callback(status == 204, errorMessage(data));
    });
}

void ApiClient::uploadCatalogProductImage(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/product-images", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 201, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::listCatalogProductCategories(
    const QString &sellerId, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/product-categories?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::createCatalogProductCategory(
    const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("POST", "/api/v1/catalog/product-categories", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 201, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::updateCatalogProductCategory(
    const QString &id, const QJsonObject &body,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    send("PUT", "/api/v1/catalog/product-categories/" + id, QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::deleteCatalogProductCategory(
    const QString &id, const QString &sellerId,
    std::function<void(bool, int, QString)> callback)
{
    send("DELETE", "/api/v1/catalog/product-categories/" + id +
                   "?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        const QJsonObject o = QJsonDocument::fromJson(data).object();
        callback(status == 200, o["orphaned_products"].toInt(),
                 errorMessage(data));
    });
}

void ApiClient::getCatalogCategorySource(
    const QString &sellerId, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/category-source?seller_id=" + sellerId, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::setCatalogCategorySource(
    const QString &sellerId, const QString &mode,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["mode"] = mode;
    send("PUT", "/api/v1/catalog/category-source", QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::listCatalogCategoryTree(
    const QString &sellerId, const QString &parentExternalId,
    const QString &marketplace,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QString path = "/api/v1/catalog/category-tree?seller_id=" + sellerId;
    if (!parentExternalId.isEmpty()) {
        path += "&parent_external_id=" +
                QUrl::toPercentEncoding(parentExternalId);
    }
    if (!marketplace.isEmpty()) {
        path += "&marketplace=" + QUrl::toPercentEncoding(marketplace);
    }
    send("GET", path, {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::searchCatalogCategoryTree(
    const QString &sellerId, const QString &search,
    const QString &marketplace,
    std::function<void(bool, QJsonObject, QString)> callback)
{
    QString path = "/api/v1/catalog/category-tree/search?seller_id=" +
                   sellerId + "&q=" + QUrl::toPercentEncoding(search);
    if (!marketplace.isEmpty()) {
        path += "&marketplace=" + QUrl::toPercentEncoding(marketplace);
    }
    send("GET", path, {},
         [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object(),
                 errorMessage(data));
    });
}

void ApiClient::listCatalogCategoryChanges(
    const QString &sellerId, std::function<void(bool, QJsonObject)> callback)
{
    send("GET", "/api/v1/catalog/category-tree/changes?seller_id=" + sellerId,
         {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::listCatalogMarketplaceCategoryReport(
    const QString &sellerId, std::function<void(bool, QJsonObject)> callback)
{
    send("GET",
         "/api/v1/catalog/category-tree/marketplace-report?seller_id=" + sellerId,
         {}, [callback](int status, QByteArray data) {
        callback(status == 200, QJsonDocument::fromJson(data).object());
    });
}

void ApiClient::markCatalogCategoryChangesSeen(
    const QString &sellerId, qint64 sequence,
    std::function<void(bool, QString)> callback)
{
    QJsonObject body;
    body["seller_id"] = sellerId;
    body["sequence"] = sequence;
    send("POST", "/api/v1/catalog/category-tree/changes/seen",
         QJsonDocument(body).toJson(),
         [callback](int status, QByteArray data) {
        callback(status == 200 || status == 204, errorMessage(data));
    });
}
