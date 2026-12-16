// API istemcisi: backend'e HTTP istekleri gönderir. Her isteğe Bearer başlığı
// ekler; access dolunca arka planda refresh ile yeniler (ADR-0022).

#ifndef APICLIENT_H
#define APICLIENT_H

#include <QObject>
#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QList>
#include <QPair>
#include <QStringList>
#include <functional>

// SANAL METOTLAR TEST İÇİN.
//
// Ekran testlerinde sunucu yok; sanal işaretli uçlar sahte bir istemciyle
// karşılanıyor ve formun YÜKLEME ZİNCİRİNİN TAMAMI sınanabiliyor.
// Bunlar sanal olmadan testler yalnız çizim fonksiyonlarını
// çağırabiliyordu: çizim doğru çalışıyor ama üretimde onu kimsenin
// çağırmadığı hata testlerden kaçtı.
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
    virtual void listPlatforms(std::function<void(bool ok, QJsonArray platforms)> callback);
    virtual void listConnections(const QString &businessPartnerId,
                         std::function<void(bool ok, QJsonArray conns)> callback);
    virtual void getConnection(const QString &id,
                       std::function<void(bool ok, QJsonObject conn)> callback);
    virtual void createConnection(const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    virtual void updateConnection(const QString &id, const QJsonObject &body,
                          std::function<void(bool ok, QJsonObject conn,
                                             QString error)> callback);
    void deleteConnection(const QString &id,
                          std::function<void(bool ok, QString error)> callback);

    // Doğrulama dört sonuçtan birini döner ve HEPSİ HTTP 200'dür; başarısızlık
    // istemcinin hatası değil, doğrulamanın sonucudur. Bu yüzden callback
    // "ok" değil "outcome" taşıyor:
    //   ok · bad_credentials · unreachable · pending_authorization
    virtual void testConnection(const QString &id,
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

    // --- Katalog: Kalem ve Ürün Yönetimi ---
    //
    // Bütün uçlarda seller_id ZORUNLU: kayıt sahipliği gereği hiçbir sorgu
    // yalnız kimlikle çalışmıyor (ADR-0036).
    //
    // Ondalık alanlar METİN olarak taşınıyor (miktar, fiyat, KDV). double'a
    // çevrilirse tam değer kaybolabiliyor ve defterin tek işi toplamak.

    // Listeden seçilen kayıtlar. Üçü de aynı kalıpta: listede yoksa yerinde
    // eklenir ve yalnız ad sorulur.
    void listCatalogUnits(const QString &sellerId,
                          std::function<void(bool ok, QJsonArray units)> callback);
    // seedCatalogDefaultUnits, satıcının eksik varsayılan birimlerini
    // açar ve TÜM birim listesini döner. Tekrar çağrılabilir.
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
    // Tedarikçi listesi İş ortakları'ndan geliyor ve FİRMA ÇAPINDA.
    void listCatalogSuppliers(const QString &sellerId,
                              std::function<void(bool ok, QJsonArray suppliers)> callback);

    // listCatalogComponentBases, bir bileşenin SEÇİLEBİLECEK ÖLÇÜLERİNİ
    // getirir: kalemin kendi birimi, ana kalem toplamı ve sayısal
    // özellikleri. Seçenekler kalemin kendi verisinden geliyor; hiçbir
    // ölçü adı ekranda yazılı değil.
    //
    // itemId ya da groupId veriliyor, ikisi birden değil.
    // getCatalogRepresentativeUse, kalemin ÜRETİMLERDE temsilen
    // tükettiği miktarı getirir. Uç hiçbir şey yazmıyor: stok sipariş
    // geldikçe düşüyor.
    void getCatalogRepresentativeUse(const QString &itemId,
                                     const QString &sellerId,
                                     std::function<void(bool ok, QJsonObject data,
                                                        QString error)> callback);

    void listCatalogComponentBases(const QString &sellerId,
                                   const QString &itemId,
                                   const QString &groupId,
                                   std::function<void(bool ok, QJsonArray bases)> callback);

    // listCatalogSellers, satıcı hesaplarını getirir.
    //
    // Kalem ekranları işe bu listeyle başlıyor. listOrderSellers KULLANILMIYOR:
    // o uç panel.siparisler izninin arkasında ve yalnız pazaryeri bağlantısı
    // olan satıcıları veriyor — pazaryerine hiç bağlanmamış bir satıcının da
    // kalemi olur.
    virtual void listCatalogSellers(std::function<void(bool ok, QJsonArray sellers)> callback);

    // Kalem listesi. query hazır sorgu dizesi taşıyor (süzgeç + sayfalama);
    // yanıt satırları ve TOPLAM kayıt sayısını birlikte veriyor.
    void listCatalogItems(const QString &query,
                          std::function<void(bool ok, QJsonObject data)> callback);
    // Arama kutusu: reçete ve fiş satırının kalem seçimi.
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

    // getCatalogItemGroup, bir ANA KALEMİ altındaki kalemlerle getirir.
    void getCatalogItemGroup(const QString &id, const QString &sellerId,
                             std::function<void(bool, QJsonObject)> callback);

    // updateCatalogItemGroup, ana kalemin adını değiştirir.
    //
    // itemType dolu verilirse ALTINDAKİ BÜTÜN kalemlerin türü de değişir;
    // boş bırakılırsa kalemlerin türüne dokunulmaz.
    void updateCatalogItemGroup(const QString &id, const QString &sellerId,
                                const QString &name, const QString &itemType,
                                std::function<void(bool, QString)> callback);

    // deleteCatalogItemGroup, ana kalemi siler. Altındaki kalemler
    // SİLİNMEZ, kategorisiz kalır; geri çağrım kaç kalemin kategorisiz
    // kaldığını söyler.
    void deleteCatalogItemGroup(const QString &id, const QString &sellerId,
                                std::function<void(bool, int, QString)> callback);

    // listCatalogItemTree, bileşen seçicisinin ağacını getirir:
    // ana kalem → asıl kalem.
    //
    // Reçeteye ana kalem de yazılabiliyor; düz kalem listesinde kategori
    // seçilemiyordu.
    void listCatalogItemTree(const QString &sellerId,
                             const QString &haricTutulan,
                             std::function<void(bool, QJsonObject)> callback);

    // listCatalogFormulaSources, formülde seçilebilen bütün değerleri
    // getirir: ana kalem → asıl kalem → değer ağacı.
    //
    // Kalem özelliği formülü BAŞKA kalemlerin değerlerini çağırabiliyor ve
    // kullanıcı seçtiği değerin o anki sayısını görmek zorunda.
    void listCatalogFormulaSources(const QString &sellerId,
                                   std::function<void(bool, QJsonObject)> callback);

    // ── Ürün ve ürün kategorisi (ADR-0043) ──
    //
    // ÜRÜN KALEMDEN AYRI BİR KAYIT: kalem deponun dilini taşıyor,
    // ürün satışın dilini. Ürünün stoğu kendi alanı değil — bağlı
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

    // ── Kanal kurulumu, şablon ve görsel (change 19) ──
    //
    // KANAL KURULUMU ÜRÜN KAYDINDAN AYRI: ekrandaki iki düğmeye birebir
    // karşılık geliyor. "Sadece Sisteme Ekle" yalnız ürün ucuna,
    // "Sisteme ve Kanallara Ekle" ikisine gidiyor.
    //
    // Hiçbirinde KANAL ADI GEÇMİYOR: kanal kodu çağıranın elinden
    // geliyor ve veriden okunuyor.
    void getCatalogProductChannels(const QString &id, const QString &sellerId,
                                   std::function<void(bool ok, QJsonObject data)> callback);

    // saveCatalogProductChannels, hedefleri ve ELLE YAZILAN değerleri yazar.
    //
    // Türetilmiş alanlar gönderilmiyor: sunucu onları kanal kuralından
    // hesaplıyor. İki hesap olsaydı biri ötekinden sapardı.
    void saveCatalogProductChannels(const QString &id, const QJsonObject &body,
                                    std::function<void(bool ok, QJsonObject data,
                                                       QString hata)> callback);

    // ── İlanlar ve gönderim durumu (change 20) ──

    // getCatalogProductListings, ürünün pazaryeri ilanlarını SATICIYA
    // GÖRE GRUPLANMIŞ getirir.
    //
    // KANAL KURULUMUNDAN AYRI UÇ: kurulum bizim yazdığımız değerler,
    // ilan pazaryerinin döndürdüğü durum. Her satırda o ham statüde
    // açık olan işlemler ve kapalı olanların sebepleri de geliyor —
    // ekran düğmeleri ondan çiziyor ve kanal adına bakan tek bir koşul
    // taşımıyor.
    // listListingCounts, ekrandaki ürünlerin ilan sayılarını TEK
    // çağrıda ister.
    //
    // KATALOG DEĞİL LİSTELEME UCU: ilan Listeleme context'inin verisi
    // (ADR-0055) ve katalog ürün listesi onu okuyamıyor. Ekran iki ucu
    // ayrı çağırıp birleştiriyor.
    virtual void listListingCounts(const QString &sellerId,
                                   const QStringList &productIds,
                                   std::function<void(bool, QJsonObject)> callback);

    virtual void getCatalogProductListings(
        const QString &id, const QString &sellerId,
        std::function<void(bool ok, QJsonObject data)> callback);

    // listSellerListings, bir satıcının bir pazaryerindeki ilanlarını
    // kovalarıyla birlikte getirir (Satıcı / Pazaryeri Ürünleri ekranı).
    //
    // SATIRLAR, SAYAÇLAR VE SEBEP LİSTESİ TEK İSTEKTE: kovaların
    // sayısı, o kovadaki satırlar ve satışa durdurulma nedenlerinin
    // dağılımı aynı yanıtta geliyor. Ayrı çağrılar olsaydı kullanıcı
    // sayısı değişmiş bir kovanın eski satırlarını görürdü.
    //
    // targetPartnerId AYRI BİR SÜZGEÇ: sellerId kaydın sahipliğini
    // taşıyor (ADR-0036) ve zorunlu; targetPartnerId aynı satıcının
    // birden çok mağazası olduğunda birini seçiyor. Ekran onu boş
    // bırakıyor, çünkü sekme zaten satıcıyı seçiyor.
    //
    // KOVA SÜZGECİ ADI SABİT DEĞİL: her pazaryerinin kendi kova
    // grupları var ve sunucu onları `filters` dizisiyle bildiriyor.
    // İstemci grup anahtarını da değerini de o diziden alıyor; burada
    // "status_group" gibi bir alan adı yazılı değil (ADR-0054 §3).
    // Gruplar arasında VE mantığı var: her çift bir parametre.
    //
    // reasons işaretlenen her sebep için bir `reason` parametresi
    // üretiyor ve aralarında VEYA var.
    virtual void listSellerListings(
        const QString &sellerId, const QString &targetPartnerId,
        const QString &channel,
        const QList<QPair<QString, QString>> &filters,
        const QStringList &reasons,
        const QString &search, int limit, int offset,
        std::function<void(bool ok, QJsonObject data)> callback);

    // listChannelStores, ilan çekilebilen pazaryerlerini ve her
    // birinde DOĞRULANMIŞ hesabı olan satıcıları getirir.
    //
    // TEK ÇAĞRI: ekran bunu önce satıcı listesi + satıcı başına bir
    // `/connections` çağrısıyla kuruyordu; on satıcıda on bir istek
    // ediyordu ve kenar hepsi dönene kadar boş duruyordu.
    //
    // İLAN OKUMA ADAPTÖRÜ OLMAYAN KANAL LİSTEDE YOK: bağlantı kurulmuş
    // olabilir ama o pazaryerinin ilan okuma kodu henüz yazılmamış
    // olabilir; listelenirse kullanıcı hiç dolmayacak bir sekmeye
    // tıklardı.
    virtual void listChannelStores(
        std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogUnlinkedListings, pazaryerinde var olan ama bizde
    // karşılığı kurulmamış ilanları getirir.
    virtual void listCatalogUnlinkedListings(
        const QString &sellerId, int limit, int offset,
        std::function<void(bool ok, QJsonObject data)> callback);

    // linkCatalogListing, bağlanmamış ilanı varyanta bağlar.
    virtual void linkCatalogListing(
        const QString &publicationId, const QJsonObject &body,
        std::function<void(bool ok, QString hata)> callback);

    // unlinkSellerListing, ilanın ana ürün bağını kaldırır.
    //
    // İLAN SİLİNMİYOR: pazaryerindeki ilan yerinde duruyor, yalnız
    // bizdeki ürün atfı kalkıyor. Yanlış ürüne bağlanmış bir ilanı
    // düzeltmenin tek yolu bu.
    virtual void unlinkSellerListing(
        const QString &publicationId, const QString &sellerId,
        std::function<void(bool ok, QString hata)> callback);

    // listCatalogChannelAttributes, kanal kategorisinin öznitelik formunu
    // getirir: zorunlular ve opsiyoneller AYRI listede.
    // listCatalogChannelRules, pazaryerlerinin ALAN KURALLARININ
    // anlatımını getirir.
    //
    // EKRAN KURAL BİLMİYOR: her alanın yanındaki ⓘ bu listeden
    // doluyor. Beşinci kanal eklendiğinde masaüstünde tek satır
    // değişmiyor.
    // previewCatalogChannelValues, ortak değerlerin pazaryeri
    // kuralından geçmiş hâlini getirir. HİÇBİR ŞEY KAYDETMİYOR.
    //
    // EKRAN KURAL BİLMİYOR: "_ty ekle" gibi bir kural masaüstünde
    // yaşasaydı aynı kural iki yerde durur ve biri ötekinden saparsa
    // kullanıcı ekranda bir şey görüp kanala başkasını gönderirdi.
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

    // checkCatalogBarcodeCatalogs, barkodu kanalların kataloğunda arar.
    //
    // Gönderim ENGELLENMİYOR, söyleniyor: ortak ürün sayfasında durmanın
    // mı yoksa ayrı sayfa açmanın mı daha iyi olduğu ticari bir karar.
    void checkCatalogBarcodeCatalogs(const QString &sellerId,
                                     const QStringList &barcodes,
                                     const QStringList &channels,
                                     std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogTransferTemplates, bir kanalın şablonlarını ve FORM
    // ŞEMASINI getirir. Şema da dönüyor çünkü form alanları kanaldan
    // geliyor; masaüstünde kanal başına ayrı form kodu yazılmıyor.
    virtual void listCatalogTransferTemplates(const QString &sellerId,
                                      const QString &channel,
                                      const QString &targetPartnerId,
                                      std::function<void(bool ok, QJsonObject data)> callback);
    // createCatalogTransferTemplate SANAL: kaydetme sonrası akış (form
    // boşalıyor, liste tazeleniyor) ekran testinde sunucusuz
    // sınanıyor.
    virtual void createCatalogTransferTemplate(const QJsonObject &body,
                                       std::function<void(bool ok, QJsonObject data,
                                                          QString hata)> callback);
    void updateCatalogTransferTemplate(const QString &id, const QJsonObject &body,
                                       std::function<void(bool ok, QJsonObject data,
                                                          QString hata)> callback);
    void deleteCatalogTransferTemplate(const QString &id, const QString &sellerId,
                                       std::function<void(bool ok, QString hata)> callback);

    // uploadCatalogProductImage, dosyayı sunucuya yükler ve kanalın
    // erişeceği adresi döner. Biçim İÇERİKTEN doğrulanıyor.
    void uploadCatalogProductImage(const QJsonObject &body,
                                   std::function<void(bool ok, QJsonObject data,
                                                      QString hata)> callback);

    // listCatalogProductCategories, ürün kategorisi AĞACINI getirir.
    //
    // Çocuklar üst düğümün içinde: ekran ağacı tek yanıttan çiziyor.
    void listCatalogProductCategories(const QString &sellerId,
                                      std::function<void(bool ok, QJsonObject data)> callback);
    void createCatalogProductCategory(const QJsonObject &body,
                                      std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    void updateCatalogProductCategory(const QString &id, const QJsonObject &body,
                                      std::function<void(bool ok, QJsonObject data, QString hata)> callback);
    // deleteCatalogProductCategory, kaç ürünün KATEGORİSİZ kaldığını da
    // veriyor; ürünler silinmiyor.
    void deleteCatalogProductCategory(const QString &id, const QString &sellerId,
                                      std::function<void(bool ok, int kategorisizKalan, QString hata)> callback);

    // ── Kategori kaynağı (ADR-0044) ──
    //
    // Ağaç İKİ KAYNAKTAN gelebiliyor: kendi kurduğumuz sistem ağacı ya da
    // pazaryerinden gelen akıllı servis ağacı. Ekran hangisinin açık
    // olduğunu KENDİ TUTMUYOR, sunucuya soruyor; uçlar iki modda da aynı
    // ve yanıttaki "mode" alanı hangi kaynaktan geldiğini söylüyor.

    // getCatalogCategorySource, açık kaynağı ve seçenek listesini getirir.
    //
    // SEÇENEK METİNLERİ SUNUCUDAN GELİYOR: aynı cümle ayarlar penceresinde,
    // kategori sayfasında ve ürün formunda görünüyor; üç yerde ayrı yazılsa
    // zamanla ayrışırdı.
    void getCatalogCategorySource(const QString &sellerId,
                                  std::function<void(bool ok, QJsonObject data)> callback);

    void setCatalogCategorySource(const QString &sellerId, const QString &mode,
                                  std::function<void(bool ok, QJsonObject data,
                                                     QString hata)> callback);

    // listCatalogCategoryTree, ağacın BİR SEVİYESİNİ getirir.
    //
    // AĞAÇ BÜTÜN HÂLDE TAŞINMIYOR: akıllı modda yirmi binden fazla kategori
    // var, hepsini tek yanıtta getirmek ağı da ekranı da kilitliyor.
    // parentExternalId boşsa kök seviye isteniyor.
    //
    // marketplace BOŞSA satıcının AÇIK KAYNAĞI geliyor. Dolu olduğunda
    // o pazaryerinin kendi ağacı geliyor: ürün formunda her
    // pazaryerinin kategori kutusu kendi ağacını açıyor.
    virtual void listCatalogCategoryTree(
        const QString &sellerId, const QString &parentExternalId,
        const QString &marketplace,
        std::function<void(bool ok, QJsonObject data, QString hata)> callback);

    // searchCatalogCategoryTree, kategori arar.
    //
    // ARAMA KAYNAKTA YAPILIYOR: yirmi bin kategoriyi istemciye indirip
    // orada süzmek yerine sorgu kaynağa gidiyor.
    virtual void searchCatalogCategoryTree(
        const QString &sellerId, const QString &search,
        const QString &marketplace,
        std::function<void(bool ok, QJsonObject data, QString hata)> callback);

    // listCatalogCategoryChanges, kullanıcının GÖRMEDİĞİ ağaç
    // değişikliklerini etkilenen ürün sayılarıyla getirir.
    //
    // Sistem modunda liste her zaman boş: kendi kurduğumuz ağaç kendi
    // kendine değişmiyor.
    void listCatalogCategoryChanges(const QString &sellerId,
                                    std::function<void(bool ok, QJsonObject data)> callback);

    // markCatalogCategoryChangesSeen, "Okudum, kapat" düğmesinin karşılığı.
    //
    // Sıra numarası geri gönderiliyor: kullanıcı EKRANDA GÖRDÜĞÜ kadarını
    // okumuş sayılıyor, o sırada gelen yeni kayıt okunmuş sayılmıyor.
    // listCatalogMarketplaceCategoryReport, dört pazaryerinin kategori
    // durumunu ve değişikliklerini getirir (ADR-0047 §5).
    void listCatalogMarketplaceCategoryReport(
        const QString &sellerId,
        std::function<void(bool, QJsonObject)> callback);

    void markCatalogCategoryChangesSeen(const QString &sellerId, qint64 sequence,
                                        std::function<void(bool ok, QString hata)> callback);

    // listCatalogItemGroups, ANA KALEMLERİ toplamlarıyla getirir.
    //
    // Ana kalem bir KALEM DEĞİL, kategori. Yanıttaki numbers, o
    // kategorideki sayısal özelliklerin ağırlıklı toplamı.
    void listCatalogItemGroups(const QString &query,
                               std::function<void(bool ok, QJsonObject data)> callback);

    // listCatalogRootNames, ANA KALEM adlarını getirir.
    //
    // Ana kalem = hiçbir kalemin bileşeni olmayan kalem. Ana Kalem Adı
    // kutusunun açılır listesi bunu kullanıyor; arama ucu kullanılmıyor
    // çünkü o asıl kalemleri de döndürüyor.
    //
    // total, süzgece uyan TEKİL ad sayısı — dönen kadarı değil. Ekran
    // "Tüm Ana Kalemleri Gör" satırını buna bakarak koyuyor.
    void listCatalogRootNames(const QString &sellerId, const QString &search,
                              int limit,
                              std::function<void(bool ok, QStringList names,
                                                 int total)> callback);

    // deleteCatalogItem, kalemi siler.
    //
    // Sunucu REDDEDEBİLİR: hareketi olan ya da başka bir kalemin içeriğinde
    // geçen kalem silinmiyor. Sebep error içinde Türkçe geliyor ve
    // kullanıcıya olduğu gibi gösteriliyor.
    // force true ise hareket geçmişinin de silinmesi ONAYLANMIŞ demek.
    // Yanıttaki code, ekranın onaylanabilir engeli ayırt etmesi için.
    void deleteCatalogItem(const QString &id, const QString &sellerId,
                           bool force,
                           std::function<void(bool ok, QString error,
                                              QString code)> callback);

    // Reçete. Yazma bütün kümeyi değiştiriyor; okuma TEK SEVİYE veriyor,
    // çünkü ağaç kapalı geliyor ve her açılış ayrı bir istek.
    void setCatalogComponents(const QString &id, const QString &sellerId,
                              const QJsonArray &lines,
                              std::function<void(bool ok, QJsonArray saved,
                                                 QString error)> callback);
    void listCatalogComponentChildren(const QString &id, const QString &sellerId,
                                      std::function<void(bool ok, QJsonArray lines,
                                                         QString error)> callback);

    // Kalemin hareket ve tedarikçi geçmişi.
    //
    // includeClosed false ise KAPANMIŞ satırlar ve onların ters hareketleri
    // listeye girmiyor. Süzgeç sunucuda: liste sayfalı, elli satır isteyip
    // yirmisini ekranda gizlemek sayfa boyutunu yanlış gösterir.
    void listCatalogItemMovements(const QString &id, const QString &sellerId,
                                  bool includeClosed, int limit, int offset,
                                  std::function<void(bool ok, QJsonObject data)> callback);

    // Hareketin detayı: dondurulmuş alanlar + kalemin güncel hâli.
    //
    // KAPANMIŞ hareketin detayı da açılıyor.
    void getCatalogMovement(const QString &id, const QString &sellerId,
                            std::function<void(bool ok, QJsonObject detail,
                                               QString error)> callback);

    // TEK KALEMLİK stok hareketi: kalem listesindeki satırdan açılan ekranın
    // ucu. Yanıt fiş ucuyla aynı: kayıt yazıldı ya da eksiye düşme onayı
    // bekleniyor.
    void createCatalogItemMovement(const QString &id, const QJsonObject &body,
                                   std::function<void(bool ok, QJsonObject result,
                                                      QString error)> callback);

    // Hareketi DÜZELT: ters hareketi ve yeni doğrusunu tek işlemde yazıyor.
    void correctCatalogMovement(const QString &id, const QJsonObject &body,
                                std::function<void(bool ok, QJsonObject result,
                                                   QString error)> callback);

    // Fiş. POST'un yanıtı İKİ SONUÇ birden taşıyor: kayıt yazıldı
    // (document_id dolu) ya da eksiye düşme onayı bekleniyor
    // (needs_confirmation true + shortfalls). Onay kaydı engellemiyor,
    // yalnız kullanıcıya soruyor.
    void listCatalogDocuments(const QString &query,
                              std::function<void(bool ok, QJsonObject data)> callback);
    void getCatalogDocument(const QString &id, const QString &sellerId,
                            std::function<void(bool ok, QJsonObject doc,
                                               QString error)> callback);
    void createCatalogDocument(const QJsonObject &body,
                               std::function<void(bool ok, QJsonObject result,
                                                  QString error)> callback);
    // Ters fiş ve ters hareket: ikisi de YENİ kayıt yazıyor, hiçbir şey
    // silinmiyor.
    void reverseCatalogDocument(const QString &id, const QString &sellerId,
                                std::function<void(bool ok, QJsonObject result,
                                                   QString error)> callback);
    void reverseCatalogMovement(const QString &id, const QString &sellerId,
                                std::function<void(bool ok, QJsonObject movement,
                                                   QString error)> callback);

    // Üretim kaydı: YALNIZ OKUMA.
    //
    // Yazma ucu yok ve bilerek yok: reçetesi olan kaleme mal girişi fişiyle
    // giriş yapılınca kayıt fişin içinden doğuyor. İptal de fişin işi —
    // reverseCatalogDocument kaydın hareketlerini de geri alıyor.
    void listCatalogProduction(const QString &query,
                               std::function<void(bool ok, QJsonObject data)> callback);
    void getCatalogProduction(const QString &id, const QString &sellerId,
                              std::function<void(bool ok, QJsonObject record,
                                                 QString error)> callback);

    // Üretim kaydının MALİYETİ ve notu düzeltiliyor; miktarı değil.
    void updateCatalogProductionRecord(const QString &id,
                                       const QJsonObject &body,
                                       std::function<void(bool ok,
                                                          QString error)> callback);

    // Raporlar: "ne ürettik" ve "ne aldık" ayrı sorular, ayrı uçlar.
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
