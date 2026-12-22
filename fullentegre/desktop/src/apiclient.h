// API istemcisi: backend'e HTTP istekleri gÃ¶nderir. Her isteÄŸe Bearer baÅŸlÄ±ÄŸÄ±
// ekler; access dolunca arka planda refresh ile yeniler (ADR-0022).

#ifndef APICLIENT_H
#define APICLIENT_H

#include <QObject>
#include <QJsonArray>
#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QList>
#include <QPair>
#include <QStringList>
#include <functional>
#include <memory>

// SANAL METOTLAR TEST Ä°Ã‡Ä°N.
//
// Ekran testlerinde sunucu yok; sanal iÅŸaretli uÃ§lar sahte bir istemciyle
// karÅŸÄ±lanÄ±yor ve formun YÃœKLEME ZÄ°NCÄ°RÄ°NÄ°N TAMAMI sÄ±nanabiliyor.
// Bunlar sanal olmadan testler yalnÄ±z Ã§izim fonksiyonlarÄ±nÄ±
// Ã§aÄŸÄ±rabiliyordu: Ã§izim doÄŸru Ã§alÄ±ÅŸÄ±yor ama Ã¼retimde onu kimsenin
// Ã§aÄŸÄ±rmadÄ±ÄŸÄ± hata testlerden kaÃ§tÄ±.
class ApiClient : public QObject
{
    Q_OBJECT
public:
    explicit ApiClient(QObject *parent = nullptr);

    // Sunucu adresini kurar. Adres isAllowedServerUrl'den geÃ§mezse KURMAZ
    // ve false dÃ¶ner; o durumda hiÃ§bir istek bir yere gitmez.
    bool setBaseUrl(const QString &url);
    QString baseUrl() const { return m_baseUrl; }

    // SUNUCU ADRESÄ° DENETÄ°MÄ°.
    //
    // Åifre, jeton ve pazaryeri anahtarlarÄ± bu adrese gidiyor. "http://"
    // ÅŸifresiz; baÅŸka bir makineye http ile baÄŸlanÄ±lÄ±rsa aynÄ± aÄŸdaki herkes
    // bunlarÄ± okuyabilir. Bu yÃ¼zden http yalnÄ±z bu makineye (localhost,
    // 127.0.0.1, ::1) kabul ediliyor, baÅŸka her adres https olmak zorunda.
    // reason doluysa reddin TÃ¼rkÃ§e sebebi yazÄ±lÄ±yor.
    static bool isAllowedServerUrl(const QString &url,
                                   QString *reason = nullptr);

    // Yenileme yanÄ±tÄ±nda yeni bir refresh jetonu varsa onu, yoksa
    // elimizdekini dÃ¶ndÃ¼rÃ¼r. Sunucu jetonu her yenilemede deÄŸiÅŸtirebiliyor
    // (rotation); eskisi bir daha kabul edilmiyor, yenisi saklanmazsa
    // sonraki aÃ§Ä±lÄ±ÅŸta oturum dÃ¼ÅŸer.
    static QString rotatedRefreshToken(const QJsonObject &refreshResponse,
                                       const QString &current);

    // Ã‡Ä±kÄ±ÅŸ isteÄŸinin gÃ¶vdesi. Refresh jetonu gÃ¶nderiliyor ki sunucu onu
    // da geÃ§ersiz kÄ±lsÄ±n; jeton yoksa gÃ¶vde boÅŸ.
    static QByteArray logoutBody(const QString &refreshToken);
    void setAccessToken(const QString &token);
    void setRefreshToken(const QString &token);

    // Kimlik doÄŸrulama
    void login(const QString &firstName, const QString &lastName,
               const QString &password,
               std::function<void(bool ok, QJsonObject data)> callback);
    void refresh(std::function<void(bool ok, QString newAccess)> callback);
    void logout(std::function<void(bool ok)> callback);

    // KullanÄ±cÄ± yÃ¶netimi
    void listUsers(std::function<void(bool ok, QJsonArray users)> callback);
    void createUser(const QJsonObject &body,
                    std::function<void(bool ok, QString error)> callback);
    void updateUser(const QString &id, const QJsonObject &body,
                    std::function<void(bool ok, QString error)> callback);

    // Ä°ÅŸ ortaÄŸÄ± (BusinessPartner)
    void getOwner(std::function<void(bool ok, QJsonObject partner)> callback);
    void updateBusinessPartner(const QString &id, const QJsonObject &body,
                     std::function<void(bool ok, QString error)> callback);
    void listCustomers(std::function<void(bool ok, QJsonArray customers)> callback);
    // OluÅŸan kaydÄ± dÃ¶ndÃ¼rÃ¼r; kimliÄŸi, aynÄ± sayfadan API baÄŸlantÄ±sÄ± eklemek
    // iÃ§in gerekiyor (mÃ¼ÅŸteri kaydedilmeden baÄŸlantÄ± eklenemez).
    void createBusinessPartner(const QJsonObject &body,
                     std::function<void(bool ok, QJsonObject partner,
                                        QString error)> callback);
    void deleteBusinessPartner(const QString &id,
                     std::function<void(bool ok, QString error)> callback);

    // Platform baÄŸlantÄ±larÄ± (Connection)
    //
    // createConnection ve updateConnection oluÅŸan/gÃ¼ncellenen kaydÄ± dÃ¶ndÃ¼rÃ¼r;
    // kimliÄŸi doÄŸrulama Ã§aÄŸrÄ±sÄ± iÃ§in gerekiyor (kaydet-ve-baÄŸlan akÄ±ÅŸÄ±).
    virtual void listPlatforms(std::function<void(bool ok, QJsonArray platforms)> callback);
    virtual void listConnections(const QString &businessPartnerId,
                         std::function<void(bool ok, QJsonArray conns)> callback);

    // TEK KAYITLIK Ã‡AÄRILAR SAHÄ°BÄ° DE GÃ–NDERÄ°YOR (ADR-0036 kural 10).
    //
    // Sunucu baÄŸlantÄ±yÄ± "kimlik + iÅŸ ortaÄŸÄ±" ikilisiyle buluyor; yalnÄ±z
    // kimlikle gelen istek 400, baÅŸka iÅŸ ortaÄŸÄ±nÄ±n kaydÄ± 404 alÄ±yor.
    virtual void getConnection(const QString &id,
                       const QString &businessPartnerId,
                       std::function<void(bool ok, QJsonObject conn)> callback);
    virtual void createConnection(const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    virtual void updateConnection(const QString &id,
                          const QString &businessPartnerId,
                          const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    void deleteConnection(const QString &id,
                          const QString &businessPartnerId,
                          std::function<void(bool ok, QString error)> callback);

    // DoÄŸrulama dÃ¶rt sonuÃ§tan birini dÃ¶ner ve HEPSÄ° HTTP 200'dÃ¼r; baÅŸarÄ±sÄ±zlÄ±k
    // istemcinin hatasÄ± deÄŸil, doÄŸrulamanÄ±n sonucudur. Bu yÃ¼zden callback
    // "ok" deÄŸil "outcome" taÅŸÄ±yor:
    //   ok Â· bad_credentials Â· unreachable Â· pending_authorization
    virtual void testConnection(const QString &id,
                        const QString &businessPartnerId,
                        std::function<void(bool reached, QString outcome,
                                           QString message)> callback);

    // BaÄŸlantÄ±yÄ± kes: kimlik bilgisi silinmez, durum "baÄŸlÄ± deÄŸil" olur.
    void disconnectConnection(const QString &id,
                              const QString &businessPartnerId,
                              std::function<void(bool ok, QString error)> callback);

    // SipariÅŸ paneli
    //
    // Panel satÄ±r listesini ve sayaÃ§larÄ± TEK istekte alÄ±r: sekme ve kenar
    // Ã§ubuÄŸu sayÄ±larÄ± aynÄ± yanÄ±tta gelir.
    void listOrderPackages(const QString &query,
                           std::function<void(bool ok, QJsonObject data)> callback);
    void getOrderPackage(const QString &id, const QString &sellerId,
                         std::function<void(bool ok, QJsonObject pkg)> callback);
    void listOrderSellers(std::function<void(bool ok, QJsonArray sellers)> callback);
    void pendingShipmentCount(std::function<void(bool ok, int count)> callback);
    void listMarketplaceCapabilities(
        std::function<void(bool ok, QJsonArray caps)> callback);

    // HazÄ±rlama ve bozma. Pazaryerine bildirim gerekip gerekmediÄŸine SUNUCU
    // karar verir; burada pazaryeri adÄ± geÃ§mez.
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

    // --- Kargo firmasÄ± deÄŸiÅŸtirme ---

    // listCarriers, paket iÃ§in seÃ§ilebilir kargo firmalarÄ±nÄ± getirir.
    // Liste pazaryerinden geliyor; elle yazÄ±lmÄ±yor.
    void listCarriers(const QString &id, const QString &sellerId,
                      std::function<void(bool ok, QString currentCarrier,
                                         QJsonArray carriers,
                                         QString error)> callback);

    // changeCarrier, tek paketin kargo firmasÄ±nÄ± deÄŸiÅŸtirir.
    //
    // errorCode AYRI taÅŸÄ±nÄ±yor: "firma kabul edilmedi" ile "Ã§ok sÄ±k
    // denediniz" farklÄ± ÅŸeyler ve kullanÄ±cÄ± farklÄ± davranmalÄ±. Tek metin
    // taÅŸÄ±nÄ±rsa arayÃ¼z ikisini ayÄ±rt edemez.
    void changeCarrier(const QString &id, const QString &sellerId,
                       const QString &carrierCode, const QString &carrierName,
                       std::function<void(bool ok, QJsonObject pkg,
                                          QString errorCode,
                                          QString error)> callback);

    // changeCarriers, toplu deÄŸiÅŸtirme. SeÃ§im PAKET BAÅINA kod taÅŸÄ±yor:
    // paketler farklÄ± pazaryerlerine ait olabilir ve her pazaryerinin
    // kodlarÄ± baÅŸkadÄ±r.
    void changeCarriers(const QString &sellerId, const QJsonArray &selections,
                        std::function<void(bool ok, QJsonArray results,
                                           QString error)> callback);

    // --- Katalog: Kalem ve ÃœrÃ¼n YÃ¶netimi ---
    //
    // BÃ¼tÃ¼n uÃ§larda seller_id ZORUNLU: kayÄ±t sahipliÄŸi gereÄŸi hiÃ§bir sorgu
    // yalnÄ±z kimlikle Ã§alÄ±ÅŸmÄ±yor (ADR-0036).
    //
    // OndalÄ±k alanlar METÄ°N olarak taÅŸÄ±nÄ±yor (miktar, fiyat, KDV). double'a
    // Ã§evrilirse tam deÄŸer kaybolabiliyor ve defterin tek iÅŸi toplamak.

    // Listeden seÃ§ilen kayÄ±tlar. ÃœÃ§Ã¼ de aynÄ± kalÄ±pta: listede yoksa yerinde
    // eklenir ve yalnÄ±z ad sorulur.
    void listCatalogUnits(const QString &sellerId,
                          std::function<void(bool ok, QJsonArray units)> callback);
    // seedCatalogDefaultUnits, satÄ±cÄ±nÄ±n eksik varsayÄ±lan birimlerini
    // aÃ§ar ve TÃœM birim listesini dÃ¶ner. Tekrar Ã§aÄŸrÄ±labilir.
    void seedCatalogDefaultUnits(const QString &sellerId,
                                 std::function<void(bool ok, QJsonArray units)> callback);
    void createCatalogUnit(const QString &sellerId, const QString &name,
                           std::function<void(bool ok, QJsonObject unit,
                                              QString error)> callback);
    void listCatalogBrands(const QString &sellerId,
                           std::function<void(bool ok, QJsonArray brands)> callback);
    void createCatalogBrand(const QString &sellerId, const QString &name,
                            std::function<void(bool ok, QJsonObject brand,
                                               QString error)> callback);
    // TedarikÃ§i listesi Ä°ÅŸ ortaklarÄ±'ndan geliyor ve FÄ°RMA Ã‡APINDA.
    void listCatalogSuppliers(const QString &sellerId,
                              std::function<void(bool ok, QJsonArray suppliers)> callback);

    // listCatalogComponentBases, bir bileÅŸenin SEÃ‡Ä°LEBÄ°LECEK Ã–LÃ‡ÃœLERÄ°NÄ°
    // getirir: kalemin kendi birimi, ana kalem toplamÄ± ve sayÄ±sal
    // Ã¶zellikleri. SeÃ§enekler kalemin kendi verisinden geliyor; hiÃ§bir
    // Ã¶lÃ§Ã¼ adÄ± ekranda yazÄ±lÄ± deÄŸil.
    //
    // itemId ya da groupId veriliyor, ikisi birden deÄŸil.
    // getCatalogRepresentativeUse, kalemin ÃœRETÄ°MLERDE temsilen
    // tÃ¼kettiÄŸi miktarÄ± getirir. UÃ§ hiÃ§bir ÅŸey yazmÄ±yor: stok sipariÅŸ
    // geldikÃ§e dÃ¼ÅŸÃ¼yor.
    void getCatalogRepresentativeUse(const QString &itemId,
                                     const QString &sellerId,
                                     std::function<void(bool ok, QJsonObject data,
                                                        QString error)> callback);

    void listCatalogComponentBases(const QString &sellerId,
                                   const QString &itemId,
                                   const QString &groupId,
                                   std::function<void(bool ok, QJsonArray bases)> callback);

    // listCatalogSellers, satÄ±cÄ± hesaplarÄ±nÄ± getirir.
    //
    // Kalem ekranlarÄ± iÅŸe bu listeyle baÅŸlÄ±yor. listOrderSellers KULLANILMIYOR:
    // o uÃ§ panel.siparisler izninin arkasÄ±nda ve yalnÄ±z pazaryeri baÄŸlantÄ±sÄ±
    // olan satÄ±cÄ±larÄ± veriyor â€” pazaryerine hiÃ§ baÄŸlanmamÄ±ÅŸ bir satÄ±cÄ±nÄ±n da
    // kalemi olur.
    virtual void listCatalogSellers(std::function<void(bool ok, QJsonArray sellers)> callback);

    // Kalem listesi. query hazÄ±r sorgu dizesi taÅŸÄ±yor (sÃ¼zgeÃ§ + sayfalama);
    // yanÄ±t satÄ±rlarÄ± ve TOPLAM kayÄ±t sayÄ±sÄ±nÄ± birlikte veriyor.
    void listCatalogItems(const QString &query,
                          std::function<void(bool ok, QJsonObject data)> callback);
    // Arama kutusu: reÃ§ete ve fiÅŸ satÄ±rÄ±nÄ±n kalem seÃ§imi.
    void searchCatalogItems(const QString &sellerId, const QString &search,
                            std::function<void(bool ok, QJsonArray items)> callback);
    void getCatalogItem(const QString &id, const QString &sellerId,
                        std::function<void(bool ok, QJsonObject item,
                                           QString error)> callback);
    void createCatalogItem(const QJsonObject &body,
                           std::function<void(bool ok, QJsonObject item,
                                              QString error)> callback);
    void updateCatalogItem(const QString &id, const QJsonObject &body,
                           std::function<void(bool ok, QJsonObject item,
                                              QString error)> callback);
    void setCatalogItemAttributes(const QString &id, const QString &sellerId,
                                  const QJsonArray &attributes,
                                  std::function<void(bool ok, QString error)> callback);

    // getCatalogItemGroup, bir ANA KALEMÄ° altÄ±ndaki kalemlerle getirir.
    void getCatalogItemGroup(const QString &id, const QString &sellerId,
                             std::function<void(bool, QJsonObject)> callback);

    // updateCatalogItemGroup, ana kalemin adÄ±nÄ± deÄŸiÅŸtirir.
    //
    // itemType dolu verilirse ALTINDAKÄ° BÃœTÃœN kalemlerin tÃ¼rÃ¼ de deÄŸiÅŸir;
    // boÅŸ bÄ±rakÄ±lÄ±rsa kalemlerin tÃ¼rÃ¼ne dokunulmaz.
    void updateCatalogItemGroup(const QString &id, const QString &sellerId,
                                const QString &name, const QString &itemType,
                                std::function<void(bool, QString)> callback);

    // deleteCatalogItemGroup, ana kalemi siler. AltÄ±ndaki kalemler
    // SÄ°LÄ°NMEZ, kategorisiz kalÄ±r; geri Ã§aÄŸrÄ±m kaÃ§ kalemin kategorisiz
    // kaldÄ±ÄŸÄ±nÄ± sÃ¶yler.
    void deleteCatalogItemGroup(const QString &id, const QString &sellerId,
                                std::function<void(bool, int, QString)> callback);

    // listCatalogItemTree, bileÅŸen seÃ§icisinin aÄŸacÄ±nÄ± getirir:
    // ana kalem â†’ asÄ±l kalem.
    //
    // ReÃ§eteye ana kalem de yazÄ±labiliyor; dÃ¼z kalem listesinde kategori
    // seÃ§ilemiyordu.
    void listCatalogItemTree(const QString &sellerId,
                             const QString &haricTutulan,
                             std::function<void(bool, QJsonObject)> callback);

    // listCatalogFormulaSources, formÃ¼lde seÃ§ilebilen bÃ¼tÃ¼n deÄŸerleri
    // getirir: ana kalem â†’ asÄ±l kalem â†’ deÄŸer aÄŸacÄ±.
    //
    // Kalem Ã¶zelliÄŸi formÃ¼lÃ¼ BAÅKA kalemlerin deÄŸerlerini Ã§aÄŸÄ±rabiliyor ve
    // kullanÄ±cÄ± seÃ§tiÄŸi deÄŸerin o anki sayÄ±sÄ±nÄ± gÃ¶rmek zorunda.
    void listCatalogFormulaSources(const QString &sellerId,
                                   std::function<void(bool, QJsonObject)> callback);

    // â”€â”€ ÃœrÃ¼n ve Ã¼rÃ¼n kategorisi (ADR-0043) â”€â”€
    //
    // ÃœRÃœN KALEMDEN AYRI BÄ°R KAYIT: kalem deponun dilini taÅŸÄ±yor,
    // Ã¼rÃ¼n satÄ±ÅŸÄ±n dilini. ÃœrÃ¼nÃ¼n stoÄŸu kendi alanÄ± deÄŸil â€” baÄŸlÄ±
    // kalemlerin defterinden okunuyor.

    void listCatalogProducts(const QString &query,
                             std::function<void(bool ok, QJsonObject data)> callback);
    void getCatalogProduct(const QString &id, const QString &sellerId,
                           std::function<void(bool ok, QJsonObject data)> callback);
    void createCatalogProduct(const QJsonObject &body,
                              std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    void updateCatalogProduct(const QString &id, const QJsonObject &body,
                              std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    void deleteCatalogProduct(const QString &id, const QString &sellerId,
                              std::function<void(bool ok, QString hata)> callback);

    // â”€â”€ Kanal kurulumu, ÅŸablon ve gÃ¶rsel (change 19) â”€â”€
    //
    // KANAL KURULUMU ÃœRÃœN KAYDINDAN AYRI: ekrandaki iki dÃ¼ÄŸmeye birebir
    // karÅŸÄ±lÄ±k geliyor. "Sadece Sisteme Ekle" yalnÄ±z Ã¼rÃ¼n ucuna,
    // "Sisteme ve Kanallara Ekle" ikisine gidiyor.
    //
    // HiÃ§birinde KANAL ADI GEÃ‡MÄ°YOR: kanal kodu Ã§aÄŸÄ±ranÄ±n elinden
    // geliyor ve veriden okunuyor.
    void getCatalogProductChannels(const QString &id, const QString &sellerId,
                                   std::function<void(bool ok, QJsonObject data)> callback);

    // saveCatalogProductChannels, hedefleri ve ELLE YAZILAN deÄŸerleri yazar.
    //
    // TÃ¼retilmiÅŸ alanlar gÃ¶nderilmiyor: sunucu onlarÄ± kanal kuralÄ±ndan
    // hesaplÄ±yor. Ä°ki hesap olsaydÄ± biri Ã¶tekinden sapardÄ±.
    void saveCatalogProductChannels(const QString &id, const QJsonObject &body,
                                    std::function<void(bool ok, QJsonObject data,
                                                       QString hata)> callback);

    // â”€â”€ Ä°lanlar ve gÃ¶nderim durumu (change 20) â”€â”€

    // getCatalogProductListings, Ã¼rÃ¼nÃ¼n pazaryeri ilanlarÄ±nÄ± SATICIYA
    // GÃ–RE GRUPLANMIÅ getirir.
    //
    // KANAL KURULUMUNDAN AYRI UÃ‡: kurulum bizim yazdÄ±ÄŸÄ±mÄ±z deÄŸerler,
    // ilan pazaryerinin dÃ¶ndÃ¼rdÃ¼ÄŸÃ¼ durum. Her satÄ±rda o ham statÃ¼de
    // aÃ§Ä±k olan iÅŸlemler ve kapalÄ± olanlarÄ±n sebepleri de geliyor â€”
    // ekran dÃ¼ÄŸmeleri ondan Ã§iziyor ve kanal adÄ±na bakan tek bir koÅŸul
    // taÅŸÄ±mÄ±yor.
    // listListingCounts, ekrandaki Ã¼rÃ¼nlerin ilan sayÄ±larÄ±nÄ± TEK
    // Ã§aÄŸrÄ±da ister.
    //
    // KATALOG DEÄÄ°L LÄ°STELEME UCU: ilan Listeleme context'inin verisi
    // (ADR-0055) ve katalog Ã¼rÃ¼n listesi onu okuyamÄ±yor. Ekran iki ucu
    // ayrÄ± Ã§aÄŸÄ±rÄ±p birleÅŸtiriyor.
    virtual void listListingCounts(const QString &sellerId,
                                   const QStringList &productIds,
                                   std::function<void(bool, QJsonObject)> callback);

    virtual void getCatalogProductListings(
        const QString &id, const QString &sellerId,
        std::function<void(bool ok, QJsonObject data)> callback);

    // listSellerListings, bir satÄ±cÄ±nÄ±n bir pazaryerindeki ilanlarÄ±nÄ±
    // kovalarÄ±yla birlikte getirir (SatÄ±cÄ± / Pazaryeri ÃœrÃ¼nleri ekranÄ±).
    //
    // SATIRLAR, SAYAÃ‡LAR VE SEBEP LÄ°STESÄ° TEK Ä°STEKTE: kovalarÄ±n
    // sayÄ±sÄ±, o kovadaki satÄ±rlar ve satÄ±ÅŸa durdurulma nedenlerinin
    // daÄŸÄ±lÄ±mÄ± aynÄ± yanÄ±tta geliyor. AyrÄ± Ã§aÄŸrÄ±lar olsaydÄ± kullanÄ±cÄ±
    // sayÄ±sÄ± deÄŸiÅŸmiÅŸ bir kovanÄ±n eski satÄ±rlarÄ±nÄ± gÃ¶rÃ¼rdÃ¼.
    //
    // targetPartnerId AYRI BÄ°R SÃœZGEÃ‡: sellerId kaydÄ±n sahipliÄŸini
    // taÅŸÄ±yor (ADR-0036) ve zorunlu; targetPartnerId aynÄ± satÄ±cÄ±nÄ±n
    // birden Ã§ok maÄŸazasÄ± olduÄŸunda birini seÃ§iyor. Ekran onu boÅŸ
    // bÄ±rakÄ±yor, Ã§Ã¼nkÃ¼ sekme zaten satÄ±cÄ±yÄ± seÃ§iyor.
    //
    // KOVA SÃœZGECÄ° ADI SABÄ°T DEÄÄ°L: her pazaryerinin kendi kova
    // gruplarÄ± var ve sunucu onlarÄ± `filters` dizisiyle bildiriyor.
    // Ä°stemci grup anahtarÄ±nÄ± da deÄŸerini de o diziden alÄ±yor; burada
    // "status_group" gibi bir alan adÄ± yazÄ±lÄ± deÄŸil (ADR-0054 Â§3).
    // Gruplar arasÄ±nda VE mantÄ±ÄŸÄ± var: her Ã§ift bir parametre.
    //
    // reasons iÅŸaretlenen her sebep iÃ§in bir `reason` parametresi
    // Ã¼retiyor ve aralarÄ±nda VEYA var.
    virtual void listSellerListings(
        const QString &sellerId, const QString &targetPartnerId,
        const QString &channel,
        const QList<QPair<QString, QString>> &filters,
        const QStringList &reasons,
        const QString &search, const QString &origin,
        int limit, int offset,
        std::function<void(bool ok, QJsonObject data)> callback);

    // refreshSellerListings, bir mağazanın ilanlarını CANLI çekmeyi
    // başlatır (asenkron). İstek anında dönüyor; çekme arka planda
    // koşuyor. status: "started" · "skipped" (son çekim tazeyse) ·
    // "running" (zaten çekiliyor). sellerListingsRefreshStatus ile
    // izlenir.
    virtual void refreshSellerListings(
        const QString &sellerId, const QString &targetPartnerId,
        const QString &channel,
        std::function<void(bool ok, QString status,
                           QString lastRunAt)> callback);

    // sellerListingsRefreshStatus, canlı çekmenin durumunu sorgular.
    // refreshing false'a dönünce ve lastRunAt ilerleyince ekran listeyi
    // yeniden okuyor.
    virtual void sellerListingsRefreshStatus(
        const QString &sellerId, const QString &targetPartnerId,
        const QString &channel,
        std::function<void(bool ok, bool refreshing,
                           QString lastRunAt)> callback);

    // listChannelStores, ilan Ã§ekilebilen pazaryerlerini ve her
    // birinde DOÄRULANMIÅ hesabÄ± olan satÄ±cÄ±larÄ± getirir.
    //
    // TEK Ã‡AÄRI: ekran bunu Ã¶nce satÄ±cÄ± listesi + satÄ±cÄ± baÅŸÄ±na bir
    // `/connections` Ã§aÄŸrÄ±sÄ±yla kuruyordu; on satÄ±cÄ±da on bir istek
    // ediyordu ve kenar hepsi dÃ¶nene kadar boÅŸ duruyordu.
    //
    // Ä°LAN OKUMA ADAPTÃ–RÃœ OLMAYAN KANAL LÄ°STEDE YOK: baÄŸlantÄ± kurulmuÅŸ
    // olabilir ama o pazaryerinin ilan okuma kodu henÃ¼z yazÄ±lmamÄ±ÅŸ
    // olabilir; listelenirse kullanÄ±cÄ± hiÃ§ dolmayacak bir sekmeye
    // tÄ±klardÄ±.
    virtual void listChannelStores(
        std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogUnlinkedListings, pazaryerinde var olan ama bizde
    // karÅŸÄ±lÄ±ÄŸÄ± kurulmamÄ±ÅŸ ilanlarÄ± getirir.
    virtual void listCatalogUnlinkedListings(
        const QString &sellerId, int limit, int offset,
        std::function<void(bool ok, QJsonObject data)> callback);

    // linkCatalogListing, baÄŸlanmamÄ±ÅŸ ilanÄ± varyanta baÄŸlar.
    virtual void linkCatalogListing(
        const QString &publicationId, const QJsonObject &body,
        std::function<void(bool ok, QString hata)> callback);

    // unlinkSellerListing, ilanÄ±n ana Ã¼rÃ¼n baÄŸÄ±nÄ± kaldÄ±rÄ±r.
    //
    // Ä°LAN SÄ°LÄ°NMÄ°YOR: pazaryerindeki ilan yerinde duruyor, yalnÄ±z
    // bizdeki Ã¼rÃ¼n atfÄ± kalkÄ±yor. YanlÄ±ÅŸ Ã¼rÃ¼ne baÄŸlanmÄ±ÅŸ bir ilanÄ±
    // dÃ¼zeltmenin tek yolu bu.
    virtual void unlinkSellerListing(
        const QString &publicationId, const QString &sellerId,
        std::function<void(bool ok, QString hata)> callback);

    // setSellerListingOrigin, ilanin mensesini (firma / dropshipping)
    // ELLE tanimlar. Mense kuralinin yanildigi ilanlarda kullanicinin
    // karari burada sunucuya yaziliyor; pazaryerine istek gitmiyor.
    //
    // KODLARLA ESLESIYOR: satir kimligi degil (kanal, barkod, stok kodu)
    // gidiyor — ayni ilan baglaninca kimligi degisiyor ama kodlari
    // degismiyor.
    virtual void setSellerListingOrigin(
        const QString &sellerId, const QString &channel,
        const QString &barcode, const QString &merchantSku,
        const QString &origin,
        std::function<void(bool ok, QString hata)> callback);

    // listCatalogChannelAttributes, kanal kategorisinin Ã¶znitelik formunu
    // getirir: zorunlular ve opsiyoneller AYRI listede.
    // listCatalogChannelRules, pazaryerlerinin ALAN KURALLARININ
    // anlatÄ±mÄ±nÄ± getirir.
    //
    // EKRAN KURAL BÄ°LMÄ°YOR: her alanÄ±n yanÄ±ndaki â“˜ bu listeden
    // doluyor. BeÅŸinci kanal eklendiÄŸinde masaÃ¼stÃ¼nde tek satÄ±r
    // deÄŸiÅŸmiyor.
    // previewCatalogChannelValues, ortak deÄŸerlerin pazaryeri
    // kuralÄ±ndan geÃ§miÅŸ hÃ¢lini getirir. HÄ°Ã‡BÄ°R ÅEY KAYDETMÄ°YOR.
    //
    // EKRAN KURAL BÄ°LMÄ°YOR: "_ty ekle" gibi bir kural masaÃ¼stÃ¼nde
    // yaÅŸasaydÄ± aynÄ± kural iki yerde durur ve biri Ã¶tekinden saparsa
    // kullanÄ±cÄ± ekranda bir ÅŸey gÃ¶rÃ¼p kanala baÅŸkasÄ±nÄ± gÃ¶nderirdi.
    virtual void previewCatalogChannelValues(
        const QJsonObject &body,
        std::function<void(bool ok, QJsonArray values)> callback);

    virtual void listCatalogChannelRules(
        std::function<void(bool ok, QJsonArray rules)> callback);

    virtual void listCatalogChannelAttributes(const QString &sellerId,
                                      const QString &channel,
                                      const QString &categoryExternalId,
                                      bool refresh,
                                      std::function<void(bool ok, QJsonObject data)> callback);

    // checkCatalogBarcodeCatalogs, barkodu kanallarÄ±n kataloÄŸunda arar.
    //
    // GÃ¶nderim ENGELLENMÄ°YOR, sÃ¶yleniyor: ortak Ã¼rÃ¼n sayfasÄ±nda durmanÄ±n
    // mÄ± yoksa ayrÄ± sayfa aÃ§manÄ±n mÄ± daha iyi olduÄŸu ticari bir karar.
    void checkCatalogBarcodeCatalogs(const QString &sellerId,
                                     const QStringList &barcodes,
                                     const QStringList &channels,
                                     std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogTransferTemplates, bir kanalÄ±n ÅŸablonlarÄ±nÄ± ve FORM
    // ÅEMASINI getirir. Åema da dÃ¶nÃ¼yor Ã§Ã¼nkÃ¼ form alanlarÄ± kanaldan
    // geliyor; masaÃ¼stÃ¼nde kanal baÅŸÄ±na ayrÄ± form kodu yazÄ±lmÄ±yor.
    virtual void listCatalogTransferTemplates(const QString &sellerId,
                                      const QString &channel,
                                      const QString &targetPartnerId,
                                      std::function<void(bool ok, QJsonObject data)> callback);
    // createCatalogTransferTemplate SANAL: kaydetme sonrasÄ± akÄ±ÅŸ (form
    // boÅŸalÄ±yor, liste tazeleniyor) ekran testinde sunucusuz
    // sÄ±nanÄ±yor.
    virtual void createCatalogTransferTemplate(const QJsonObject &body,
                                       std::function<void(bool ok, QJsonObject data,
                                                          QString hata)> callback);
    void updateCatalogTransferTemplate(const QString &id, const QJsonObject &body,
                                       std::function<void(bool ok, QJsonObject data,
                                                          QString hata)> callback);
    void deleteCatalogTransferTemplate(const QString &id, const QString &sellerId,
                                       std::function<void(bool ok, QString hata)> callback);

    // uploadCatalogProductImage, dosyayÄ± sunucuya yÃ¼kler ve kanalÄ±n
    // eriÅŸeceÄŸi adresi dÃ¶ner. BiÃ§im Ä°Ã‡ERÄ°KTEN doÄŸrulanÄ±yor.
    void uploadCatalogProductImage(const QJsonObject &body,
                                   std::function<void(bool ok, QJsonObject data,
                                                      QString hata)> callback);

    // listCatalogProductCategories, Ã¼rÃ¼n kategorisi AÄACINI getirir.
    //
    // Ã‡ocuklar Ã¼st dÃ¼ÄŸÃ¼mÃ¼n iÃ§inde: ekran aÄŸacÄ± tek yanÄ±ttan Ã§iziyor.
    void listCatalogProductCategories(const QString &sellerId,
                                      std::function<void(bool ok, QJsonObject data)> callback);
    void createCatalogProductCategory(const QJsonObject &body,
                                      std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    void updateCatalogProductCategory(const QString &id, const QJsonObject &body,
                                      std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    // deleteCatalogProductCategory, kaÃ§ Ã¼rÃ¼nÃ¼n KATEGORÄ°SÄ°Z kaldÄ±ÄŸÄ±nÄ± da
    // veriyor; Ã¼rÃ¼nler silinmiyor.
    void deleteCatalogProductCategory(const QString &id, const QString &sellerId,
                                      std::function<void(bool ok, int kategorisizKalan, QString hata)> callback);

    // â”€â”€ Kategori kaynaÄŸÄ± (ADR-0044) â”€â”€
    //
    // AÄŸaÃ§ Ä°KÄ° KAYNAKTAN gelebiliyor: kendi kurduÄŸumuz sistem aÄŸacÄ± ya da
    // pazaryerinden gelen akÄ±llÄ± servis aÄŸacÄ±. Ekran hangisinin aÃ§Ä±k
    // olduÄŸunu KENDÄ° TUTMUYOR, sunucuya soruyor; uÃ§lar iki modda da aynÄ±
    // ve yanÄ±ttaki "mode" alanÄ± hangi kaynaktan geldiÄŸini sÃ¶ylÃ¼yor.

    // getCatalogCategorySource, aÃ§Ä±k kaynaÄŸÄ± ve seÃ§enek listesini getirir.
    //
    // SEÃ‡ENEK METÄ°NLERÄ° SUNUCUDAN GELÄ°YOR: aynÄ± cÃ¼mle ayarlar penceresinde,
    // kategori sayfasÄ±nda ve Ã¼rÃ¼n formunda gÃ¶rÃ¼nÃ¼yor; Ã¼Ã§ yerde ayrÄ± yazÄ±lsa
    // zamanla ayrÄ±ÅŸÄ±rdÄ±.
    void getCatalogCategorySource(const QString &sellerId,
                                  std::function<void(bool ok, QJsonObject data)> callback);

    void setCatalogCategorySource(const QString &sellerId, const QString &mode,
                                  std::function<void(bool ok, QJsonObject data,
                                                     QString hata)> callback);

    // listCatalogCategoryTree, aÄŸacÄ±n BÄ°R SEVÄ°YESÄ°NÄ° getirir.
    //
    // AÄAÃ‡ BÃœTÃœN HÃ‚LDE TAÅINMIYOR: akÄ±llÄ± modda yirmi binden fazla kategori
    // var, hepsini tek yanÄ±tta getirmek aÄŸÄ± da ekranÄ± da kilitliyor.
    // parentExternalId boÅŸsa kÃ¶k seviye isteniyor.
    //
    // marketplace BOÅSA satÄ±cÄ±nÄ±n AÃ‡IK KAYNAÄI geliyor. Dolu olduÄŸunda
    // o pazaryerinin kendi aÄŸacÄ± geliyor: Ã¼rÃ¼n formunda her
    // pazaryerinin kategori kutusu kendi aÄŸacÄ±nÄ± aÃ§Ä±yor.
    virtual void listCatalogCategoryTree(
        const QString &sellerId, const QString &parentExternalId,
        const QString &marketplace,
        std::function<void(bool ok, QJsonObject data, QString hata)> callback);

    // searchCatalogCategoryTree, kategori arar.
    //
    // ARAMA KAYNAKTA YAPILIYOR: yirmi bin kategoriyi istemciye indirip
    // orada sÃ¼zmek yerine sorgu kaynaÄŸa gidiyor.
    virtual void searchCatalogCategoryTree(
        const QString &sellerId, const QString &search,
        const QString &marketplace,
        std::function<void(bool ok, QJsonObject data, QString hata)> callback);

    // listCatalogCategoryChanges, kullanÄ±cÄ±nÄ±n GÃ–RMEDÄ°ÄÄ° aÄŸaÃ§
    // deÄŸiÅŸikliklerini etkilenen Ã¼rÃ¼n sayÄ±larÄ±yla getirir.
    //
    // Sistem modunda liste her zaman boÅŸ: kendi kurduÄŸumuz aÄŸaÃ§ kendi
    // kendine deÄŸiÅŸmiyor.
    void listCatalogCategoryChanges(const QString &sellerId,
                                    std::function<void(bool ok, QJsonObject data)> callback);

    // markCatalogCategoryChangesSeen, "Okudum, kapat" dÃ¼ÄŸmesinin karÅŸÄ±lÄ±ÄŸÄ±.
    //
    // SÄ±ra numarasÄ± geri gÃ¶nderiliyor: kullanÄ±cÄ± EKRANDA GÃ–RDÃœÄÃœ kadarÄ±nÄ±
    // okumuÅŸ sayÄ±lÄ±yor, o sÄ±rada gelen yeni kayÄ±t okunmuÅŸ sayÄ±lmÄ±yor.
    // listCatalogMarketplaceCategoryReport, dÃ¶rt pazaryerinin kategori
    // durumunu ve deÄŸiÅŸikliklerini getirir (ADR-0047 Â§5).
    void listCatalogMarketplaceCategoryReport(
        const QString &sellerId,
        std::function<void(bool, QJsonObject)> callback);

    void markCatalogCategoryChangesSeen(const QString &sellerId, qint64 sequence,
                                        std::function<void(bool ok, QString hata)> callback);

    // listCatalogItemGroups, ANA KALEMLERÄ° toplamlarÄ±yla getirir.
    //
    // Ana kalem bir KALEM DEÄÄ°L, kategori. YanÄ±ttaki numbers, o
    // kategorideki sayÄ±sal Ã¶zelliklerin aÄŸÄ±rlÄ±klÄ± toplamÄ±.
    void listCatalogItemGroups(const QString &query,
                               std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogRootNames, ANA KALEM adlarÄ±nÄ± getirir.
    //
    // Ana kalem = hiÃ§bir kalemin bileÅŸeni olmayan kalem. Ana Kalem AdÄ±
    // kutusunun aÃ§Ä±lÄ±r listesi bunu kullanÄ±yor; arama ucu kullanÄ±lmÄ±yor
    // Ã§Ã¼nkÃ¼ o asÄ±l kalemleri de dÃ¶ndÃ¼rÃ¼yor.
    //
    // total, sÃ¼zgece uyan TEKÄ°L ad sayÄ±sÄ± â€” dÃ¶nen kadarÄ± deÄŸil. Ekran
    // "TÃ¼m Ana Kalemleri GÃ¶r" satÄ±rÄ±nÄ± buna bakarak koyuyor.
    void listCatalogRootNames(const QString &sellerId, const QString &search,
                              int limit,
                              std::function<void(bool ok, QStringList names,
                                                 int total)> callback);

    // deleteCatalogItem, kalemi siler.
    //
    // Sunucu REDDEDEBÄ°LÄ°R: hareketi olan ya da baÅŸka bir kalemin iÃ§eriÄŸinde
    // geÃ§en kalem silinmiyor. Sebep error iÃ§inde TÃ¼rkÃ§e geliyor ve
    // kullanÄ±cÄ±ya olduÄŸu gibi gÃ¶steriliyor.
    // force true ise hareket geÃ§miÅŸinin de silinmesi ONAYLANMIÅ demek.
    // YanÄ±ttaki code, ekranÄ±n onaylanabilir engeli ayÄ±rt etmesi iÃ§in.
    void deleteCatalogItem(const QString &id, const QString &sellerId,
                           bool force,
                           std::function<void(bool ok, QString error,
                                              QString code)> callback);

    // ReÃ§ete. Yazma bÃ¼tÃ¼n kÃ¼meyi deÄŸiÅŸtiriyor; okuma TEK SEVÄ°YE veriyor,
    // Ã§Ã¼nkÃ¼ aÄŸaÃ§ kapalÄ± geliyor ve her aÃ§Ä±lÄ±ÅŸ ayrÄ± bir istek.
    void setCatalogComponents(const QString &id, const QString &sellerId,
                              const QJsonArray &lines,
                              std::function<void(bool ok, QJsonArray saved,
                                                 QString error)> callback);
    void listCatalogComponentChildren(const QString &id, const QString &sellerId,
                                      std::function<void(bool ok, QJsonArray lines,
                                                         QString error)> callback);

    // Kalemin hareket ve tedarikÃ§i geÃ§miÅŸi.
    //
    // includeClosed false ise KAPANMIÅ satÄ±rlar ve onlarÄ±n ters hareketleri
    // listeye girmiyor. SÃ¼zgeÃ§ sunucuda: liste sayfalÄ±, elli satÄ±r isteyip
    // yirmisini ekranda gizlemek sayfa boyutunu yanlÄ±ÅŸ gÃ¶sterir.
    void listCatalogItemMovements(const QString &id, const QString &sellerId,
                                  bool includeClosed, int limit, int offset,
                                  std::function<void(bool ok, QJsonObject data)> callback);

    // Hareketin detayÄ±: dondurulmuÅŸ alanlar + kalemin gÃ¼ncel hÃ¢li.
    //
    // KAPANMIÅ hareketin detayÄ± da aÃ§Ä±lÄ±yor.
    void getCatalogMovement(const QString &id, const QString &sellerId,
                            std::function<void(bool ok, QJsonObject detail,
                                               QString error)> callback);

    // TEK KALEMLÄ°K stok hareketi: kalem listesindeki satÄ±rdan aÃ§Ä±lan ekranÄ±n
    // ucu. YanÄ±t fiÅŸ ucuyla aynÄ±: kayÄ±t yazÄ±ldÄ± ya da eksiye dÃ¼ÅŸme onayÄ±
    // bekleniyor.
    void createCatalogItemMovement(const QString &id, const QJsonObject &body,
                                   std::function<void(bool ok, QJsonObject result,
                                                      QString error)> callback);

    // Hareketi DÃœZELT: ters hareketi ve yeni doÄŸrusunu tek iÅŸlemde yazÄ±yor.
    void correctCatalogMovement(const QString &id, const QJsonObject &body,
                                std::function<void(bool ok, QJsonObject result,
                                                   QString error)> callback);

    // FiÅŸ. POST'un yanÄ±tÄ± Ä°KÄ° SONUÃ‡ birden taÅŸÄ±yor: kayÄ±t yazÄ±ldÄ±
    // (document_id dolu) ya da eksiye dÃ¼ÅŸme onayÄ± bekleniyor
    // (needs_confirmation true + shortfalls). Onay kaydÄ± engellemiyor,
    // yalnÄ±z kullanÄ±cÄ±ya soruyor.
    void listCatalogDocuments(const QString &query,
                              std::function<void(bool ok, QJsonObject data)> callback);
    void getCatalogDocument(const QString &id, const QString &sellerId,
                            std::function<void(bool ok, QJsonObject doc,
                                               QString error)> callback);
    void createCatalogDocument(const QJsonObject &body,
                               std::function<void(bool ok, QJsonObject result,
                                                  QString error)> callback);
    // Ters fiÅŸ ve ters hareket: ikisi de YENÄ° kayÄ±t yazÄ±yor, hiÃ§bir ÅŸey
    // silinmiyor.
    void reverseCatalogDocument(const QString &id, const QString &sellerId,
                                std::function<void(bool ok, QJsonObject result,
                                                   QString error)> callback);
    void reverseCatalogMovement(const QString &id, const QString &sellerId,
                                std::function<void(bool ok, QJsonObject movement,
                                                   QString error)> callback);

    // Ãœretim kaydÄ±: YALNIZ OKUMA.
    //
    // Yazma ucu yok ve bilerek yok: reÃ§etesi olan kaleme mal giriÅŸi fiÅŸiyle
    // giriÅŸ yapÄ±lÄ±nca kayÄ±t fiÅŸin iÃ§inden doÄŸuyor. Ä°ptal de fiÅŸin iÅŸi â€”
    // reverseCatalogDocument kaydÄ±n hareketlerini de geri alÄ±yor.
    void listCatalogProduction(const QString &query,
                               std::function<void(bool ok, QJsonObject data)> callback);
    void getCatalogProduction(const QString &id, const QString &sellerId,
                              std::function<void(bool ok, QJsonObject record,
                                                 QString error)> callback);

    // Ãœretim kaydÄ±nÄ±n MALÄ°YETÄ° ve notu dÃ¼zeltiliyor; miktarÄ± deÄŸil.
    void updateCatalogProductionRecord(const QString &id,
                                       const QJsonObject &body,
                                       std::function<void(bool ok,
                                                          QString error)> callback);

    // Raporlar: "ne Ã¼rettik" ve "ne aldÄ±k" ayrÄ± sorular, ayrÄ± uÃ§lar.
    void listCatalogProductionReport(const QString &query,
                                     std::function<void(bool ok, QJsonObject data)> callback);
    void listCatalogSupplyReport(const QString &query,
                                 std::function<void(bool ok, QJsonObject data)> callback);

    // Etkinlik
    void listActivity(int limit, int offset,
                      std::function<void(bool ok, QJsonArray entries)> callback);

signals:
    void tokenRefreshed(const QString &newAccess);
    void sessionExpired();

private:
    QNetworkRequest buildRequest(const QString &path) const;

    // send, bÃ¼tÃ¼n isteklerin geÃ§tiÄŸi tek kapÄ±.
    //
    // 401 gelirse refresh jetonuyla yeni access jetonu alÄ±p isteÄŸi BÄ°R KEZ
    // tekrar dener. Access jetonu 15 dakika geÃ§erli; yenileme devrede
    // olmadÄ±ÄŸÄ± sÃ¼rece uygulama aÃ§Ä±k kaldÄ±kÃ§a her Ã§aÄŸrÄ± sessizce baÅŸarÄ±sÄ±z
    // oluyor ve ekranlar boÅŸ gÃ¶rÃ¼nÃ¼yordu.
    //
    // verb: "GET" | "POST" | "PUT" | "DELETE".
    // retried: iÃ§ kullanÄ±m; yenilemeden sonraki tekrar denemede true.
    // â”€â”€ Toplu sipariÅŸ istekleri: sunucu sÄ±nÄ±rÄ±na gÃ¶re parÃ§alama â”€â”€
    //
    // kTopluSinir, sunucunun tek istekte kabul ettiÄŸi en Ã§ok paket
    // (order modÃ¼lÃ¼ Â· MaxBatchSize). AyrÄ±ntÄ± topluGonder'in baÅŸÄ±nda.
    static constexpr int kTopluSinir = 200;

    struct TopluIstek {
        QString path;
        QString sellerId;
        QString alan;
        QJsonArray hepsi;
        QJsonArray sonuclar;
        std::function<void(bool, QJsonArray, QString)> callback;
    };

    void topluGonder(const QString &path, const QString &sellerId,
                     const QString &alan, const QJsonArray &hepsi,
                     std::function<void(bool, QJsonArray, QString)> callback);
    void topluParca(std::shared_ptr<TopluIstek> d, int bas);

    void send(const QString &verb, const QString &path,
              const QByteArray &body,
              std::function<void(int status, QByteArray data)> done,
              bool retried = false);

    // YanÄ±t gÃ¶vdesindeki "message" alanÄ±; yoksa boÅŸ dize.
    static QString errorMessage(const QByteArray &data);

    QNetworkAccessManager m_net;
    QString m_baseUrl;
    QString m_accessToken;
    QString m_refreshToken;
    bool m_refreshing = false;

    // Yenileme sÃ¼rerken gelen 401'lerin geri Ã§aÄŸrÄ±larÄ±. Tek bir yenileme
    // isteÄŸi atÄ±lÄ±yor; biten yenileme hepsini birden uyandÄ±rÄ±yor. Kuyruk
    // olmasaydÄ± eÅŸzamanlÄ± istekler sessizce dÃ¼ÅŸerdi.
    QList<std::function<void(bool)>> m_refreshWaiters;
};

#endif // APICLIENT_H
