// Ana pencere. Header + kapanır/açılır sidebar + içerik alanı.
// Rolüne göre menü görünürlüğü (ADR-0038).
// Sidebar iç içe (nested) menü yapısı: bölüm → alt menü → yaprak.

#ifndef MAINWINDOW_H
#define MAINWINDOW_H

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
    UserManager *m_userMgr = nullptr;
    OrderPanel *m_orderPanel = nullptr;

    // Sayfa gösterildiğinde verisini tazeleyen fonksiyonlar (index -> yükle).
    QMap<int, std::function<void()>> m_pageReloaders;
};

#endif // MAINWINDOW_H
