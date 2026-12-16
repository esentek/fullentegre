// Kullanıcı yönetim ekranı. Modern tablo + diyalog ile ekleme/düzenleme.
// Rol seçildiğinde varsayılan panel izinleri işaretlenir (ADR-0038).
// Sunucu yetkisi esas; istemci izinleri yalnız kolaylık.

#include "usermanager.h"

#include <QVBoxLayout>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonDocument>
#include <QJsonObject>
#include <QJsonArray>
#include <QMessageBox>
#include <QDialog>
#include <QLabel>
#include <QLineEdit>
#include <QComboBox>
#include <QCheckBox>
#include <QGroupBox>
#include <QPointer>
#include <QMap>

static const QStringList ROLES = {
    "admin", "yonetici", "depo", "kargo_hazirlama", "pazaryeri"
};

static const QStringList PANEL_KEYS = {
    "siparis_listesi", "siparis_detay", "stok_takibi",
    "urun_yonetimi", "kargo_hazirlama", "iade_yonetimi",
    "musteri_mesajlari", "finans_rapor", "pazaryeri_ayarlari",
    "kullanici_yonetimi", "sistem_ayarlari", "etkinlik_kaydi"
};

static const QMap<QString, QStringList> ROLE_DEFAULTS = {
    {"admin", PANEL_KEYS},
    {"yonetici", {"siparis_listesi", "siparis_detay", "stok_takibi",
                  "urun_yonetimi", "kargo_hazirlama", "iade_yonetimi",
                  "musteri_mesajlari", "finans_rapor", "pazaryeri_ayarlari",
                  "kullanici_yonetimi"}},
    {"depo", {"siparis_listesi", "stok_takibi", "urun_yonetimi"}},
    {"kargo_hazirlama", {"siparis_listesi", "siparis_detay", "kargo_hazirlama"}},
    {"pazaryeri", {"siparis_listesi", "siparis_detay", "musteri_mesajlari",
                   "pazaryeri_ayarlari"}}
};

static const QMap<QString, QString> PERM_LABELS = {
    {"siparis_listesi",    QString::fromUtf8("Sipari\305\237 Listesi")},
    {"siparis_detay",      QString::fromUtf8("Sipari\305\237 Detay")},
    {"stok_takibi",        QString::fromUtf8("Stok Takibi")},
    {"urun_yonetimi",      QString::fromUtf8("\303\234r\303\274n Y\303\266netimi")},
    {"kargo_hazirlama",    QString::fromUtf8("Kargo Haz\304\261rlama")},
    {"iade_yonetimi",      QString::fromUtf8("\304\260ade Y\303\266netimi")},
    {"musteri_mesajlari",  QString::fromUtf8("M\303\274\305\237teri Mesajlar\304\261")},
    {"finans_rapor",       "Finans Rapor"},
    {"pazaryeri_ayarlari", QString::fromUtf8("Pazaryeri Ayarlar\304\261")},
    {"kullanici_yonetimi", QString::fromUtf8("Kullan\304\261c\304\261 Y\303\266netimi")},
    {"sistem_ayarlari",    QString::fromUtf8("Sistem Ayarlar\304\261")},
    {"etkinlik_kaydi",     QString::fromUtf8("Etkinlik Kayd\304\261")}
};

static void applyDefaults(const QString &role,
                           const QMap<QString, QCheckBox *> &checks)
{
    QStringList defs = ROLE_DEFAULTS.value(role);
    for (auto it = checks.constBegin(); it != checks.constEnd(); ++it)
        it.value()->setChecked(defs.contains(it.key()));
}

// ───────── Kurucu ─────────

UserManager::UserManager(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    setupUi();
    refreshList();
}

void UserManager::setupUi()
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 32);

    auto *title = new QLabel(
        QString::fromUtf8("Kullan\304\261c\304\261lar"));
    title->setObjectName("pageTitle");
    lay->addWidget(title);

    auto *sub = new QLabel(
        QString::fromUtf8("Sistem kullan\304\261c\304\261lar\304\261 "
                          "ve yetkileri"));
    sub->setObjectName("pageSubtitle");
    lay->addWidget(sub);
    lay->addSpacing(16);

    // Buton çubuğu
    auto *bar = new QHBoxLayout;

    auto *addBtn = new QPushButton(
        QString::fromUtf8("+ Yeni Kullan\304\261c\304\261"));
    addBtn->setObjectName("primaryBtn");
    connect(addBtn, &QPushButton::clicked,
            this, &UserManager::showAddDialog);
    bar->addWidget(addBtn);

    bar->addStretch();

    m_toggleBtn = new QPushButton("Pasife Al");
    m_toggleBtn->setObjectName("dangerBtn");
    m_toggleBtn->setEnabled(false);
    connect(m_toggleBtn, &QPushButton::clicked,
            this, &UserManager::onToggleActive);
    bar->addWidget(m_toggleBtn);

    auto *refreshBtn = new QPushButton("Yenile");
    refreshBtn->setObjectName("secondaryBtn");
    connect(refreshBtn, &QPushButton::clicked,
            this, &UserManager::refreshList);
    bar->addWidget(refreshBtn);

    lay->addLayout(bar);
    lay->addSpacing(8);

    // Tablo
    m_table = new QTableWidget(0, 4);
    m_table->setHorizontalHeaderLabels({"Ad", "Soyad", "Rol", "Durum"});
    m_table->horizontalHeader()->setStretchLastSection(true);
    m_table->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_table->setSelectionMode(QAbstractItemView::SingleSelection);
    m_table->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_table->verticalHeader()->setVisible(false);
    m_table->setShowGrid(false);
    m_table->setAlternatingRowColors(true);
    lay->addWidget(m_table, 1);

    connect(m_table, &QTableWidget::cellDoubleClicked,
            this, [this](int, int) { onEditClicked(); });

    connect(m_table, &QTableWidget::currentCellChanged,
            this, [this](int row, int, int, int) {
        if (row < 0) { m_toggleBtn->setEnabled(false); return; }
        m_toggleBtn->setEnabled(true);
        bool active = m_table->item(row, 0)
                          ->data(Qt::UserRole + 1).toBool();
        m_toggleBtn->setText(active ? "Pasife Al" : "Aktife Al");
    });
}

// ───────── Liste ─────────

void UserManager::refreshList()
{
    m_api->listUsers([this, kendim = QPointer<UserManager>(this)](bool ok, QJsonArray users) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        m_table->setRowCount(0);
        if (!ok) {
            QMessageBox::warning(this, "Hata",
                QString::fromUtf8("Kullan\304\261c\304\261 listesi "
                                  "y\303\274klenemedi."));
            return;
        }

        for (int i = 0; i < users.size(); ++i) {
            auto u = users[i].toObject();
            int row = m_table->rowCount();
            m_table->insertRow(row);

            auto *idItem = new QTableWidgetItem(
                u["first_name"].toString());
            idItem->setData(Qt::UserRole, u["id"].toString());
            idItem->setData(Qt::UserRole + 1, u["is_active"].toBool());

            QJsonArray perms = u["permissions"].toArray();
            QStringList pl;
            for (const auto &p : perms) pl.append(p.toString());
            idItem->setData(Qt::UserRole + 2, pl.join(","));

            m_table->setItem(row, 0, idItem);
            m_table->setItem(row, 1,
                new QTableWidgetItem(u["last_name"].toString()));
            m_table->setItem(row, 2,
                new QTableWidgetItem(u["role"].toString()));
            m_table->setItem(row, 3,
                new QTableWidgetItem(
                    u["is_active"].toBool() ? "Aktif" : "Pasif"));
        }
        m_toggleBtn->setEnabled(false);
    });
}

// ───────── Ekleme / Düzenleme ─────────

void UserManager::showAddDialog()
{
    showUserDialog();
}

void UserManager::onEditClicked()
{
    int row = m_table->currentRow();
    if (row < 0) return;

    auto *item = m_table->item(row, 0);
    QString id = item->data(Qt::UserRole).toString();

    QJsonObject ud;
    ud["first_name"] = item->text();
    ud["last_name"]  = m_table->item(row, 1)->text();
    ud["role"]       = m_table->item(row, 2)->text();

    QString permStr = item->data(Qt::UserRole + 2).toString();
    QJsonArray pa;
    for (const auto &p : permStr.split(",", Qt::SkipEmptyParts))
        pa.append(p);
    ud["permissions"] = pa;

    showUserDialog(id, ud);
}

void UserManager::showUserDialog(const QString &editId,
                                  const QJsonObject &userData)
{
    auto *dlg = new QDialog(this);
    dlg->setAttribute(Qt::WA_DeleteOnClose);
    dlg->setWindowTitle(editId.isEmpty()
        ? QString::fromUtf8("Kullan\304\261c\304\261 Ekle")
        : QString::fromUtf8("Kullan\304\261c\304\261 D\303\274zenle"));
    dlg->setModal(true);
    dlg->setFixedWidth(420);

    auto *lay = new QVBoxLayout(dlg);
    lay->setSpacing(8);
    lay->setContentsMargins(24, 20, 24, 20);

    // Yardımcı: etiket + input
    auto field = [&](const QString &label) -> QLineEdit * {
        auto *lbl = new QLabel(label);
        lbl->setObjectName("fieldLabel");
        lay->addWidget(lbl);
        auto *inp = new QLineEdit;
        inp->setObjectName("formInput");
        lay->addWidget(inp);
        return inp;
    };

    auto *firstName = field("Ad");
    auto *lastName  = field("Soyad");
    auto *phone     = field("Telefon");
    phone->setPlaceholderText("Opsiyonel");
    auto *password  = field(QString::fromUtf8("\305\236ifre"));
    password->setEchoMode(QLineEdit::Password);
    password->setPlaceholderText(editId.isEmpty()
        ? QString::fromUtf8("En az 8 karakter")
        : QString::fromUtf8("Bo\305\237 b\304\261rak\304\261l\304\261rsa "
                            "de\304\237i\305\237mez"));

    // Rol
    auto *roleLbl = new QLabel("Rol");
    roleLbl->setObjectName("fieldLabel");
    lay->addWidget(roleLbl);
    auto *roleCombo = new QComboBox;
    roleCombo->setObjectName("formCombo");
    for (const auto &r : ROLES) roleCombo->addItem(r);
    lay->addWidget(roleCombo);

    // İzinler
    auto *permGroup = new QGroupBox(
        QString::fromUtf8("Panel \304\260zinleri"));
    auto *permLay = new QVBoxLayout(permGroup);
    QMap<QString, QCheckBox *> permChecks;
    for (const auto &key : PANEL_KEYS) {
        auto *cb = new QCheckBox(PERM_LABELS.value(key, key));
        permChecks[key] = cb;
        permLay->addWidget(cb);
    }
    lay->addWidget(permGroup);

    // Rol değişince varsayılan izinleri uygula
    connect(roleCombo, &QComboBox::currentTextChanged, dlg,
            [permChecks, editId](const QString &role) {
        if (editId.isEmpty()) applyDefaults(role, permChecks);
    });

    // Düzenleme modunda alanları doldur
    if (!editId.isEmpty()) {
        firstName->setText(userData["first_name"].toString());
        lastName->setText(userData["last_name"].toString());
        int idx = roleCombo->findText(userData["role"].toString());
        if (idx >= 0) roleCombo->setCurrentIndex(idx);
        QJsonArray pa = userData["permissions"].toArray();
        for (const auto &p : pa) {
            if (permChecks.contains(p.toString()))
                permChecks[p.toString()]->setChecked(true);
        }
    } else {
        applyDefaults(roleCombo->currentText(), permChecks);
    }

    lay->addSpacing(12);

    // Butonlar
    auto *btnRow = new QHBoxLayout;
    auto *cancelBtn = new QPushButton(
        QString::fromUtf8("\304\260ptal"));
    cancelBtn->setObjectName("secondaryBtn");
    auto *saveBtn = new QPushButton("Kaydet");
    saveBtn->setObjectName("primaryBtn");
    btnRow->addWidget(cancelBtn);
    btnRow->addStretch();
    btnRow->addWidget(saveBtn);
    lay->addLayout(btnRow);

    connect(cancelBtn, &QPushButton::clicked,
            dlg, &QDialog::close);

    QPointer<QDialog> safe(dlg);

    connect(saveBtn, &QPushButton::clicked, dlg,
        [=]() {
            QString first = firstName->text().trimmed();
            QString last  = lastName->text().trimmed();
            QString pass  = password->text();
            QString role  = roleCombo->currentText();

            if (first.isEmpty() || last.isEmpty()) {
                QMessageBox::warning(dlg, "Hata",
                    QString::fromUtf8(
                        "Ad ve soyad bo\305\237 olamaz."));
                return;
            }
            if (editId.isEmpty() && pass.length() < 8) {
                QMessageBox::warning(dlg, "Hata",
                    QString::fromUtf8(
                        "\305\236ifre en az 8 karakter olmal\304\261."));
                return;
            }

            QJsonObject body;
            body["first_name"] = first;
            body["last_name"]  = last;
            body["role"]       = role;
            if (!phone->text().trimmed().isEmpty())
                body["phone"] = phone->text().trimmed();
            if (!pass.isEmpty())
                body["password"] = pass;

            QJsonArray perms;
            for (auto it = permChecks.constBegin();
                 it != permChecks.constEnd(); ++it) {
                if (it.value()->isChecked())
                    perms.append(it.key());
            }
            body["permissions"] = perms;

            saveBtn->setEnabled(false);
            cancelBtn->setEnabled(false);

            auto done = [safe, saveBtn, cancelBtn, this]
                        (bool ok, QString error) {
                if (!safe) return;
                if (ok) {
                    safe->close();
                    refreshList();
                } else {
                    saveBtn->setEnabled(true);
                    cancelBtn->setEnabled(true);
                    QMessageBox::warning(safe, "Hata",
                        error.isEmpty()
                            ? QString::fromUtf8(
                                "\304\260\305\237lem ba\305\237ar"
                                "\304\261s\304\261z.")
                            : error);
                }
            };

            if (editId.isEmpty())
                m_api->createUser(body, done);
            else
                m_api->updateUser(editId, body, done);
        });

    dlg->show();
}

// ───────── Pasif/Aktif ─────────

void UserManager::onToggleActive()
{
    int row = m_table->currentRow();
    if (row < 0) return;

    auto *item = m_table->item(row, 0);
    QString id = item->data(Qt::UserRole).toString();
    bool active = item->data(Qt::UserRole + 1).toBool();

    QJsonObject body;
    body["is_active"] = !active;

    m_api->updateUser(id, body, [this, kendim = QPointer<UserManager>(this)](bool ok, QString error) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (ok) {
            refreshList();
        } else {
            QMessageBox::warning(this, "Hata",
                error.isEmpty()
                    ? QString::fromUtf8(
                        "\304\260\305\237lem ba\305\237ar"
                        "\304\261s\304\261z.")
                    : error);
        }
    });
}
