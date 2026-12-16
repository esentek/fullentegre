// Ana pencere. Header + kapanır/açılır sidebar + içerik alanı.
// Rolüne göre menü görünürlüğü (ADR-0038).
// Sidebar iç içe (nested) menü yapısı: bölüm → alt menü → yaprak.

#ifndef MAINWINDOW_H
#define MAINWINDOW_H

#include <QList>
#include <QMainWindow>
#include <QStackedWidget>
#include <QLineEdit>
#include <QLabel>
#include <QPushButton>
#include <QVector>
#include <QMap>
#include <functional>

#include "apiclient.h"

class QHBoxLayout;
class UserManager;
class OrderPanel;
class QVBoxLayout;
class ItemEditForm;
class ItemGroupDetailPage;
class ItemMovementPage;
class ReportPage;
class ItemGroupPage;
class ProductCategoryPage;
class ProductListPage;
class ProductEditForm;
class TransferTemplatePage;
class UnlinkedListingsPage;
class ItemListPage;
class StockDocumentPage;

class MainWindow : public QMainWindow
{
    Q_OBJECT
public:
    explicit MainWindow(ApiClient *api,
                        const QString &firstName,
                        const QString &lastName,
                        QWidget *parent = nullptr);

private slots:
    void onLogout();
    void onSessionExpired();
    void toggleSidebar();

private:
    void setupUi();
    void buildSidebar();
    void buildHeader();
    void buildPages();
    void navigateTo(int pageIndex);
    void setActiveButton(int index);
    QWidget *makePlaceholder(const QString &title, const QString &desc);

    ApiClient *m_api;
    QString m_firstName;
    QString m_lastName;

    // ── Sidebar ──
    QWidget *m_sidebar;
    QWidget *m_brandText;
    QLabel *m_brandLabel;
    QLabel *m_brandSub;
    QHBoxLayout *m_brandRow;
    QPushButton *m_toggleBtn;
    QPushButton *m_logoutBtn;
    bool m_expanded = true;
    int m_activeIdx = -1;

    // Bölüm (OPERASYON / YÖNETİM) — container ile aç/kapat
    struct Section {
        QPushButton *btn;
        QWidget *container;
        bool open;
        QString title;
    };
    QVector<Section> m_sections;
    void toggleSection(int idx);

    // Alt menü (iç içe açılır yapı) — container ile aç/kapat
    struct SubMenu {
        QPushButton *btn;
        QWidget *container;
        bool open;
        QString icon;
        QString text;
        bool topLevel;
    };
    QVector<SubMenu> m_submenus;
    void toggleSubmenu(int idx);

    // Yaprak menü öğeleri (sayfa navigasyonu veya dialog)
    struct SidebarItem {
        QPushButton *btn;
        QString icon;
        QString text;
        int page;      // >=0 navigasyon, -1 dialog eylemi
        bool topLevel; // kapanık modda görünür
    };
    QVector<SidebarItem> m_items;

    // ── Header ──
    QWidget *m_header;
    QLineEdit *m_searchBox;
    QLabel *m_userLabel;
    QLabel *m_avatarLabel;

    // ── Content ──
    QStackedWidget *m_pages;

    // --- Gezinti geçmişi ---
    //
    // Geri düğmesi tek yerde: sayfalar aynı yığının içinde ve geçmişi
    // tutan da yığın. Her sayfaya kendi düğmesini koymak aynı kodu on kez
    // yazmak olurdu.
    QPushButton *m_geriBtn = nullptr;
    QList<int>   m_gezintiGecmisi;
    int          m_oncekiSayfa = -1;
    // m_geriGidiyor, geri giderken yığına eklememek için. Eklenseydi geri
    // düğmesi iki sayfa arasında gidip gelir, hiçbir zaman bitmezdi.
    bool         m_geriGidiyor = false;

    void geriGit();
    UserManager *m_userMgr = nullptr;
    OrderPanel *m_orderPanel = nullptr;
    ItemListPage *m_itemList = nullptr;

    // m_itemGroups, Ana Kalemler sayfası: kategoriler ve toplamlar.
    ItemGroupPage *m_itemGroups = nullptr;

    // ── Ürün Yönetimi (ADR-0043) ──
    //
    // Ürün kalemden AYRI bir kayıt: kalem deponun dilini taşıyor,
    // ürün satışın dilini. Sayfalar da ayrı duruyor.
    ProductCategoryPage *m_urunKategorileri = nullptr;
    ProductListPage     *m_urunler = nullptr;
    ProductEditForm     *m_urunFormu = nullptr;

    // m_aktarimSablonlari, Aktarım Şablonları sayfası.
    //
    // TEK SAYFA, KANAL BAŞINA DEĞİL: alanlar kanaldan geliyor ve sayfa
    // hangi kanalı göstereceğini menüden öğreniyor. Kanal başına ayrı
    // sayfa açmak aynı formun dört kopyasını doğururdu.
    TransferTemplatePage *m_aktarimSablonlari = nullptr;

    // m_pazaryeriUrunleri, bağlanmamış ilanlar sayfası (change 20).
    UnlinkedListingsPage *m_pazaryeriUrunleri = nullptr;

    // m_sablonMenuLay, Aktarım Şablonları alt menüsünün kabı.
    //
    // ALT SATIRLAR VERİDEN: bağlı kanallar listesi sunucudan gelince
    // buraya yazılıyor. Menü sayfalardan önce kuruluyor ve o sırada
    // elinde kanal listesi olmuyor.
    QVBoxLayout *m_sablonMenuLay = nullptr;

    // aktarimSablonMenusunuYukle, alt satırları bağlı kanallardan kurar.
    void aktarimSablonMenusunuYukle();

    // m_sellerIdForNewItem, ürün formunun hangi satıcı için açılacağı.
    //
    // Form sayfa yığınında DURUYOR ve menüden doğrudan da açılabiliyor;
    // o durumda listeden gelen satıcı bilgisi olmuyor. Son seçilen
    // satıcı burada tutuluyor.
    QString m_sellerIdForNewItem;
    ItemGroupDetailPage *m_itemGroupDetail = nullptr;
    ItemMovementPage *m_itemMovement = nullptr;
    ReportPage *m_uretimRaporu = nullptr;
    ReportPage *m_tedarikRaporu = nullptr;
    StockDocumentPage *m_stockDoc = nullptr;

    // Sayfa 19 — Kalem formu.
    //
    // Sayfa yığınındaki her sayfa TEK bir örnek olmak zorunda, kalem formu
    // ise her açılışta temiz başlamalı. Bu yüzden yığına formun kendisi
    // değil BOŞ BİR KAP giriyor; form her açılışta kabın içine yeniden
    // kuruluyor. Böylece "formu sıfırla" diye bir iş yok — eski form
    // siliniyor, yenisi doğuyor.
    QWidget      *m_kalemFormuKabi = nullptr;
    QVBoxLayout  *m_kalemFormuLayout = nullptr;
    ItemEditForm *m_kalemFormu = nullptr;

    // kalemFormunuAc, kalem formu sayfasını kurar ve o sayfaya geçer.
    //
    // itemId boşsa yeni kalem, doluysa düzeltme. sellerId boşsa formun
    // kendisi satıcıyı ilk satırında soruyor (menüden gelen yol).
    // tekilUrunFormunuAc, menüden "Tekil Ürün Ekle" seçildiğinde
    // formu DÜZELTME KİPİNDEN ÇIKARARAK açıyor. Yarım kalan yeni ürün
    // formu korunuyor; yalnız güncelleme kipi sıfırlanıyor.
    void tekilUrunFormunuAc();

    void kalemFormunuAc(const QString &sellerId, const QString &itemId);

    // m_kalemFormuDonus, form kapandığında geri dönülecek sayfa.
    //
    // Listeden girildiyse listeye, menüden girildiyse yine listeye
    // dönülüyor; kullanıcı kaydettiği kalemi görmek istiyor.
    int m_kalemFormuDonus = 2;

    // Sayfa gösterildiğinde verisini tazeleyen fonksiyonlar (index -> yükle).
    QMap<int, std::function<void()>> m_pageReloaders;
};

#endif // MAINWINDOW_H
