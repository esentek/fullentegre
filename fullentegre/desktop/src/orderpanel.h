// Sipariş paneli — pazaryeri siparişlerinin tek ekranda yönetimi.
//
// Firmanın her sabah her satıcının her pazaryeri panelini tek tek
// dolaşmasının yerini alıyor.
//
// YERLEŞİM
//
//   +----------------+--------------------------------------------------+
//   |                |  SATICILAR  sekmeler      Gönderilmeyi Bekleyen  |
//   |                +--------------------------------------------------+
//   |                |  Filtrele  |   Yeni  Gönderime Hazır  ...        |
//   |                +--------------------------------------------------+
//   |                |  [süzgeç — açılır kapanır, tabloyu gizlemez]     |
//   |                +--------------------------------------------------+
//   | PAZARYERLERİ   |  Toplu İşlemler            N sipariş     Canlı   |
//   |  Tümü      10  +--------------------------------------------------+
//   |  Trendyol   5  |  ☐ Müşteri İsmi │ Ürün Adı │ ... │ İşlemler      |
//   |  Hepsiburada 5 |  ---------------------- satırlar ---------------- |
//   | Panel Bilgi    |                                                  |
//   |   Tablosu      |                                                  |
//   +----------------+--------------------------------------------------+
//
// Pazaryeri sütunu SOLDA ve tam boy; satıcı sekmeleri ile statü satırı
// tablonun başladığı yerden başlıyor. "PAZARYERLERİ" başlığı "Toplu
// İşlemler" düğmesiyle aynı hizada: iki sütun ayrı yerleşimlerde yaşadığı
// için hiza, şerit yüksekliklerinden elle hesaplanıyor.
//
// SÜTUNLAR: seçim · müşteri · ürün (tutarlar burada) · kargo firması ·
// sipariş bilgileri · pazaryeri durumu · işlemler. Fiyatın ayrı sütunu yok;
// tutar kaleme ait ve bir pakette kaç kalem olduğu satırdan satıra
// değişiyor. Pazaryeri adı ile o pazaryerindeki durum TEK sütunda, çünkü
// durum tek başına anlamsız: "Paketlenecek" yalnız Hepsiburada'nın
// sözlüğünde var.
//
// Üç eksen de DİNAMİK:
//
//   satici sekmeleri   — baglantisi olan is ortaklari (ilki firmanin kendisi)
//   pazaryeri listesi  — baglantisi kurulmus pazaryerleri
//   statu satiri       — bizim lokal durumlarimiz, sirasi sunucudan
//
// Hiçbirinde sabit liste yok; hepsi sunucudan geliyor. Yeni bir pazaryeri
// eklendiğinde bu dosya değişmiyor.
//
// HANGİ DÜĞMENİN GÖRÜNECEĞİNE SUNUCU KARAR VERİYOR. Yanıttaki can_prepare,
// can_unpack ve can_label alanları pazaryerinin yetenek beyanından
// türetiliyor; burada pazaryeri adı geçen hiçbir koşul yok. Pazaryerinin
// kendi durum adı da sunucudan Türkçeleşmiş geliyor (channel_status_label).
//
// Onay ve hata pencereleri işletim sisteminin kutusu değil; panelin kendi
// biçiminde çizilen çerçevesiz pencereler (orderpanel.cpp, uyari()).
#ifndef ORDERPANEL_H
#define ORDERPANEL_H

#include <QJsonArray>
#include <QJsonObject>
#include <QButtonGroup>
#include <QComboBox>
#include <QRadioButton>
#include <QMap>
#include <QString>
#include <QStringList>
#include <QWidget>

class ApiClient;
class QPushButton;
class QHBoxLayout;
class QLabel;
class QPushButton;
class QScrollArea;
class QTimer;
class QVBoxLayout;

class OrderPanel : public QWidget
{
    Q_OBJECT
public:
    explicit OrderPanel(ApiClient *api, QWidget *parent = nullptr);

    // Sayfaya her girişte çağrılıyor: satıcılar ve liste tazeleniyor.
    void reload();

private:
    // --- Kurulum ---
    void buildSidebar(QHBoxLayout *root);   // pazaryerleri sütunu (tam boy)
    void buildHeader(QVBoxLayout *lay);     // satıcı sekmeleri + bekleyen sayacı
    void buildToolbar(QVBoxLayout *lay);    // filtre düğmesi + statü satırı
    void buildFilterPanel(QVBoxLayout *lay);// açılır kapanır süzgeç
    void buildTable(QVBoxLayout *lay);      // toplu işlem + başlık + liste

    // --- Veri ---
    void loadSellers();
    void loadPackages();
    void loadPendingCount();
    void loadCapabilities();

    // --- Çizim ---
    void rebuildSellerTabs();
    void rebuildMarketplaceBar();
    void rebuildStatusTabs();
    void rebuildList();
    QWidget *buildRow(const QJsonObject &pkg);

    // --- İşlemler ---
    void preparePackage(const QString &id);
    void unpackPackage(const QString &id);
    void prepareSelected();
    void unpackSelected();
    void rebuildBulkMenu();
    void showDetail(const QJsonObject &pkg);
    void showCapabilityTable();

    // --- Kargo firması değiştirme ---

    // changeCarrier, tek paket için kutuyu açar.
    //
    // Kutu şunu gösteriyor: üstte paketin şu anki firması, altında
    // pazaryerinin izin verdiği firmalar. Liste PAZARYERİNDEN geliyor,
    // elle yazılmıyor.
    void changeCarrier(const QString &packageID);

    // changeCarrierBulk, seçili paketler için kutuyu açar.
    //
    // Seçimde birden çok pazaryeri varsa her biri için AYRI firma
    // seçimi sunuluyor: bir pazaryerinin kodu diğerinin paketine
    // gönderilirse reddedilir.
    void changeCarrierBulk();

    // carrierSonucu, değiştirme sonucunu kullanıcıya gösterir.
    //
    // errorCode üç durumu ayırıyor ve her biri farklı renk ve farklı
    // yönlendirme alıyor: başka firma seç / bekle / sonra dene.
    void carrierSonucu(bool ok, const QString &errorCode,
                       const QString &message, const QString &yeniFirma);

    // carrierBulkSonraki, pazaryerlerini sırayla gezip her biri için firma
    // seçtirir. Özyineli çünkü ağ çağrıları geri çağrımlı; döngü içinde
    // beklenemiyor.
    void carrierBulkSonraki(const QMap<QString, QStringList> &gruplar,
                            const QStringList &sira, int i,
                            QJsonArray toplanan);

    // carrierTopluSonuc, paket başına sonucu gösterir.
    void carrierTopluSonuc(const QJsonArray &results);
    void toggleFilter();

    // marketplaceOf, paketin pazaryerini listeden bulur. Onay metinleri ve
    // yetenek beyanı aramaları buna dayanıyor.
    QString marketplaceOf(const QString &packageID) const;

    // paketBul, listedeki paketi kimliğinden bulur. Onay kutusunun çıkıp
    // çıkmayacağına paketin kendi alanları karar veriyor
    // (prepare_notifies / unpack_notifies).
    QJsonObject paketBul(const QString &packageID) const;

    // Seçim değişince toplu işlem çubuğu güncelleniyor.
    void selectionChanged();

    // Sorgu dizesini seçimlerden ve süzgeçten kurar.
    QString buildQuery() const;

    // --- Sayfalama ---

    // buildPager, tablonun altındaki gezinme şeridini kurar.
    void buildPager(QVBoxLayout *lay);
    // rebuildPager, şeridi sunucudan gelen toplam sayıya göre günceller.
    void rebuildPager();
    // gotoPage, verilen sayfaya gider. Sınır dışı sayfa yok sayılıyor.
    void gotoPage(int sayfa);
    // resetPage, ilk sayfaya döner ve seçimi temizler.
    //
    // Sekme, satıcı, pazaryeri ya da süzgeç değişince çağrılıyor: 5.
    // sayfadayken sekme değiştirince o sekmenin 5. sayfası boş olabilir ve
    // kullanıcı sebebini anlamadan boş liste görür.
    void resetPage();

    ApiClient *m_api;

    // --- Seçim durumu ---
    QString m_sellerID;
    QString m_marketplace;          // boş = tümü
    QString m_status = "new";

    // --- Süzgeç alanları ---
    QMap<QString, QString> m_filter;

    // --- Sayfalama durumu ---
    //
    // m_pageSize kullanıcının seçtiği sayfa boyu (20/50/100), m_offset
    // kaçıncı satırdan başladığı, m_total sunucunun bildirdiği toplam.
    //
    // Toplam SUNUCUDAN geliyor, listeden sayılmıyor: dönen satır sayısı
    // yalnız o sayfayı anlatıyor.
    int m_pageSize = 50;
    int m_offset   = 0;
    int m_total    = 0;

    // --- Sunucudan gelen veri ---
    QJsonArray m_sellers;
    QJsonArray m_packages;
    QJsonArray m_statusCounts;
    QJsonArray m_marketplaceCounts;
    QJsonArray m_capabilities;

    QStringList m_selected;

    // --- Arayüz ---
    QWidget     *m_sellerTabs     = nullptr;
    QWidget     *m_statusTabs     = nullptr;
    QWidget     *m_marketplaceBar = nullptr;
    QWidget     *m_filterPanel    = nullptr;
    QWidget     *m_listHost       = nullptr;
    QScrollArea *m_scroll         = nullptr;
    QLabel      *m_pendingLabel   = nullptr;
    QLabel      *m_countLabel     = nullptr;
    QLabel      *m_emptyLabel     = nullptr;
    QPushButton *m_bulkBtn        = nullptr;
    QPushButton *m_filterBtn      = nullptr;
    QPushButton *m_selectAll      = nullptr;
    QTimer      *m_refreshTimer   = nullptr;

    // --- Sayfa gezinme şeridi ---
    QWidget     *m_pager          = nullptr;
    QLabel      *m_pageInfo       = nullptr;
    QPushButton *m_prevBtn        = nullptr;
    QPushButton *m_nextBtn        = nullptr;
    QComboBox   *m_pageSizeBox    = nullptr;
};

#endif // ORDERPANEL_H
