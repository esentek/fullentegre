// Kullanıcı yönetim ekranı: listeleme, ekleme, düzenleme, pasife alma.
// Ekleme/düzenleme ayrı diyalog penceresinde açılır (ADR-0038).

#ifndef USERMANAGER_H
#define USERMANAGER_H

#include <QWidget>
#include <QTableWidget>
#include <QPushButton>
#include <QJsonObject>

#include "apiclient.h"

class UserManager : public QWidget
{
    Q_OBJECT
public:
    explicit UserManager(ApiClient *api, QWidget *parent = nullptr);

public slots:
    void refreshList();
    void showAddDialog();

private slots:
    void onEditClicked();
    void onToggleActive();

private:
    void setupUi();
    void showUserDialog(const QString &editId = QString(),
                        const QJsonObject &userData = QJsonObject());

    ApiClient *m_api;
    QTableWidget *m_table;
    QPushButton *m_toggleBtn;
};

#endif // USERMANAGER_H
