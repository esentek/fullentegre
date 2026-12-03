#include "platformcredentialpage.h"

#include "apiclient.h"

#include <QCheckBox>
#include <QHBoxLayout>
#include <QJsonArray>
#include <QLabel>
#include <QLineEdit>
#include <QPushButton>
#include <QVBoxLayout>

namespace {

// Kart ve buton biçimleri uygulamanın geri kalanıyla aynı dili konuşuyor.
const char *kPrimaryBtn =
    "QPushButton{background:qlineargradient(x1:0,y1:0,x2:1,y2:0,"
    "stop:0 #00BCD4,stop:1 #26C6DA);color:white;border:none;"
    "border-radius:8px;padding:10px 18px;font-size:13px;font-weight:600;}"
    "QPushButton:hover{background:#00ACC1;}"
    "QPushButton:disabled{background:#B0BEC5;}";

const char *kGhostBtn =
    "QPushButton{background:#FFFFFF;color:#EF5350;border:1px solid #FFCDD2;"
    "border-radius:8px;padding:10px 18px;font-size:13px;font-weight:600;}"
    "QPushButton:hover{background:#FFEBEE;}"
    "QPushButton:disabled{color:#B0BEC5;border-color:#ECEFF1;}";

const char *kInput =
    "QLineEdit{background:#FFFFFF;border:1px solid #DDE3EA;border-radius:8px;"
    "padding:9px 12px;font-size:13px;color:#1A2332;}"
    "QLineEdit:focus{border:1px solid #00BCD4;}";

} // namespace

PlatformCredentialPage::PlatformCredentialPage(
    ApiClient *api,
    const QString &businessPartnerId,
    const QJsonObject &platform,
    const QJsonObject &connection,
    QWidget *parent)
    : QWidget(parent)
    , m_api(api)
    , m_businessPartnerId(businessPartnerId)
    , m_platform(platform)
    , m_connectionId(connection.value("id").toString())
    , m_collectMode(businessPartnerId.isEmpty())
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(12);

    buildHeader(lay, connection);
    buildFields(lay);
    buildGuide(lay);

    // Sonuç satırı: başta görünmez, kaydet-ve-bağlan sonrası doluyor.
    // Sayfa olduğu için yer sıkıntısı yok; uzun hata metni düğmeleri
    // ekrandan itmiyor.
    m_result = new QLabel;
    m_result->setWordWrap(true);
    m_result->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::MinimumExpanding);
    m_result->setTextInteractionFlags(Qt::TextSelectableByMouse);
    m_result->hide();
    lay->addWidget(m_result);

    buildButtons(lay);
    lay->addStretch();
}

// Başlık: Geri düğmesi, pazaryeri adı ve bağlantı durumu rozeti.
void PlatformCredentialPage::buildHeader(QVBoxLayout *lay,
                                         const QJsonObject &connection)
{
    const QString label = m_platform.value("label").toString();

    auto *backBtn = new QPushButton(QString::fromUtf8("\342\206\220  Geri"));
    backBtn->setStyleSheet(
        "QPushButton{background:transparent;border:none;color:#00838F;"
        "font-size:13px;font-weight:600;padding:4px 0;text-align:left;}"
        "QPushButton:hover{color:#006064;}");
    backBtn->setCursor(Qt::PointingHandCursor);
    backBtn->setMaximumWidth(90);
    connect(backBtn, &QPushButton::clicked, this,
            &PlatformCredentialPage::closed);
    lay->addWidget(backBtn, 0, Qt::AlignLeft);

    auto *title = new QLabel(label + QString::fromUtf8(" API ba\304\237lant\304\261s\304\261"));
    title->setStyleSheet("font-size:19px;font-weight:700;color:#1A2332;");
    lay->addWidget(title);

    // Durum rozeti: bağlantının o anki hâli, formun üstünde.
    if (!m_collectMode && !m_connectionId.isEmpty()) {
        const bool connected = connection.value("connected").toBool();
        auto *badge = new QLabel(connected
            ? QString::fromUtf8("\342\234\223  Ba\304\237l\304\261")
            : QString::fromUtf8("\342\227\217  Ba\304\237l\304\261 de\304\237il"));
        badge->setStyleSheet(connected
            ? "background:#E8F5E9;border:1px solid #A5D6A7;border-radius:8px;"
              "padding:8px 14px;font-size:13px;font-weight:700;color:#2E7D32;"
            : "background:#FFEBEE;border:1px solid #FFCDD2;border-radius:8px;"
              "padding:8px 14px;font-size:13px;font-weight:700;color:#C62828;");
        lay->addWidget(badge, 0, Qt::AlignLeft);
    }

    QString subText;
    if (m_collectMode) {
        subText = QString::fromUtf8(
            "API bilgilerini girin. M\303\274\305\237teri kaydedildi\304\237inde "
            "ba\304\237lant\304\261 da olu\305\237turulup do\304\237rulanacak.");
    } else if (m_connectionId.isEmpty()) {
        subText = QString::fromUtf8("API bilgilerini girin ve ba\304\237lan\304\261n.");
    } else {
        subText = QString::fromUtf8("Kay\304\261tl\304\261 bilgileri g\303\274ncelleyin.");
    }
    auto *sub = new QLabel(subText);
    sub->setWordWrap(true);
    sub->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::MinimumExpanding);
    sub->setStyleSheet("font-size:12px;color:#78909C;");
    lay->addWidget(sub);
    lay->addSpacing(4);
}

void PlatformCredentialPage::buildFields(QVBoxLayout *lay)
{
    const QJsonArray fields = m_platform.value("fields").toArray();

    for (const auto &v : fields) {
        const auto f = v.toObject();
        const QString key = f.value("key").toString();
        const QString label = f.value("label").toString();
        const bool secret = f.value("secret").toBool();
        const bool required = f.value("required").toBool();

        auto *cap = new QLabel(required ? label + " *" : label);
        cap->setStyleSheet(
            "font-size:12px;font-weight:600;color:#546E7A;margin-top:6px;");
        lay->addWidget(cap);

        auto *row = new QHBoxLayout;
        row->setSpacing(8);

        auto *edit = new QLineEdit;
        edit->setStyleSheet(kInput);
        edit->setMinimumHeight(38);
        if (secret) {
            edit->setEchoMode(QLineEdit::Password);
        }
        row->addWidget(edit, 1);

        // Gizli alan için göz düğmesi. Kullanıcının YAZDIĞINI gösterir;
        // kayıtlı değerin düz metni sunucudan hiç gelmiyor.
        if (secret) {
            auto *eye = new QPushButton(QString::fromUtf8("G\303\266ster"));
            eye->setCheckable(true);
            eye->setMinimumHeight(38);
            eye->setStyleSheet(
                "QPushButton{background:#FFFFFF;border:1px solid #DDE3EA;"
                "border-radius:8px;padding:0 12px;font-size:12px;color:#546E7A;}"
                "QPushButton:checked{background:#E0F7FA;color:#00838F;}");
            connect(eye, &QPushButton::toggled, this, [edit, eye](bool on) {
                edit->setEchoMode(on ? QLineEdit::Normal : QLineEdit::Password);
                eye->setText(on ? QString::fromUtf8("Gizle")
                                : QString::fromUtf8("G\303\266ster"));
            });
            row->addWidget(eye);
        }

        lay->addLayout(row);
        m_edits.insert(key, edit);
    }
}

void PlatformCredentialPage::buildGuide(QVBoxLayout *lay)
{
    const QString guide = m_platform.value("guide").toString();
    if (guide.isEmpty()) {
        return;
    }

    lay->addSpacing(8);

    auto *box = new QLabel(guide);
    box->setWordWrap(true);
    box->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::MinimumExpanding);
    box->setTextInteractionFlags(Qt::TextSelectableByMouse);
    box->setStyleSheet(
        "background:#E3F2FD;border:1px solid #BBDEFB;border-radius:8px;"
        "padding:10px 12px;font-size:12px;color:#1565C0;");
    lay->addWidget(box);
}

void PlatformCredentialPage::buildButtons(QVBoxLayout *lay)
{
    lay->addSpacing(8);

    auto *row = new QHBoxLayout;
    row->setSpacing(10);

    QString saveText;
    if (m_collectMode) {
        // Toplama kipinde doğrulama yapılamaz: ortada daha kayıt yok.
        saveText = QString::fromUtf8("API bilgilerini kaydet");
    } else if (m_connectionId.isEmpty()) {
        saveText = QString::fromUtf8("API bilgilerini kaydet ve ba\304\237lan");
    } else {
        saveText = QString::fromUtf8("API bilgilerini g\303\274ncelle ve ba\304\237lan");
    }
    m_saveBtn = new QPushButton(saveText);
    m_saveBtn->setStyleSheet(kPrimaryBtn);
    m_saveBtn->setMinimumHeight(40);
    connect(m_saveBtn, &QPushButton::clicked,
            this, &PlatformCredentialPage::saveAndConnect);
    row->addWidget(m_saveBtn);

    // Bağlantıyı kes yalnız mevcut kayıtta anlamlı.
    if (!m_collectMode && !m_connectionId.isEmpty()) {
        m_disconnectBtn = new QPushButton(
            QString::fromUtf8("Ba\304\237lant\304\261y\304\261 kes"));
        m_disconnectBtn->setStyleSheet(kGhostBtn);
        m_disconnectBtn->setMinimumHeight(40);
        connect(m_disconnectBtn, &QPushButton::clicked,
                this, &PlatformCredentialPage::disconnectConnection);
        row->addWidget(m_disconnectBtn);
    }

    // Düğmeler sayfanın soluna yaslanıyor, sağa yayılmıyor: tam genişlikte
    // bir "Kaydet" düğmesi ekranın dörtte üçünü kaplardı.
    row->addStretch();
    lay->addLayout(row);
}

QJsonObject PlatformCredentialPage::collectCredentials() const
{
    QJsonObject out;
    for (auto it = m_edits.constBegin(); it != m_edits.constEnd(); ++it) {
        out.insert(it.key(), it.value()->text());
    }
    return out;
}

QString PlatformCredentialPage::firstEmptyRequired() const
{
    const QJsonArray fields = m_platform.value("fields").toArray();
    for (const auto &v : fields) {
        const auto f = v.toObject();
        if (!f.value("required").toBool()) {
            continue;
        }
        auto *edit = m_edits.value(f.value("key").toString());
        if (edit && edit->text().trimmed().isEmpty()) {
            return f.value("label").toString();
        }
    }
    return {};
}

void PlatformCredentialPage::saveAndConnect()
{
    const QString eksik = firstEmptyRequired();
    if (!eksik.isEmpty()) {
        showWarning(eksik + QString::fromUtf8(" alan\304\261 bo\305\237 b\304\261rak\304\261lamaz."));
        return;
    }

    const QJsonObject creds = collectCredentials();

    // Toplama kipi: ortada henüz iş ortağı kaydı yok, sunucuya gidilmez.
    // Bilgiler ızgarada bekler; müşteri kaydedilince bağlantı oluşturulup
    // doğrulanır.
    if (m_collectMode) {
        m_collected = true;
        m_collectedCreds = creds;
        emit closed();
        return;
    }

    setBusy(true);
    showInfo(QString::fromUtf8("Kaydediliyor..."));

    if (m_connectionId.isEmpty()) {
        QJsonObject body;
        body.insert("business_partner_id", m_businessPartnerId);
        body.insert("platform", m_platform.value("key").toString());
        body.insert("credentials", creds);

        m_api->createConnection(body,
            [this](bool ok, QJsonObject conn, QString err) {
            if (!ok) {
                setBusy(false);
                showWarning(err.isEmpty()
                    ? QString::fromUtf8("Kaydedilemedi.")
                    : err);
                return;
            }
            m_changed = true;
            m_connectionId = conn.value("id").toString();
            verify(m_connectionId);
        });
        return;
    }

    QJsonObject body;
    body.insert("credentials", creds);

    m_api->updateConnection(m_connectionId, body,
        [this](bool ok, QJsonObject, QString err) {
        if (!ok) {
            setBusy(false);
            showWarning(err.isEmpty()
                ? QString::fromUtf8("G\303\274ncellenemedi.")
                : err);
            return;
        }
        m_changed = true;
        verify(m_connectionId);
    });
}

void PlatformCredentialPage::verify(const QString &connectionId)
{
    showInfo(QString::fromUtf8(
        "Kaydedildi. Pazaryerine ba\304\237lan\304\261l\304\261yor..."));

    m_api->testConnection(connectionId,
        [this](bool reached, QString outcome, QString message) {
        setBusy(false);
        m_changed = true;

        if (!reached) {
            showWarning(message);
            return;
        }

        if (outcome == "ok") {
            showSuccess(message.isEmpty()
                ? QString::fromUtf8("Ba\304\237land\304\261.")
                : message);
            return;
        }

        // bad_credentials · unreachable · pending_authorization
        //
        // Üçü de uyarı kutusunda gösteriliyor ama metinleri sunucudan
        // geliyor: "bilgileriniz yanlış" ile "pazaryerine ulaşılamadı"
        // arasındaki ayrımı backend yapıyor, burada yeniden yorumlanmıyor.
        showWarning(message);
    });
}

void PlatformCredentialPage::disconnectConnection()
{
    if (m_connectionId.isEmpty()) {
        return;
    }

    setBusy(true);
    showInfo(QString::fromUtf8("Ba\304\237lant\304\261 kesiliyor..."));

    m_api->disconnectConnection(m_connectionId, [this](bool ok, QString err) {
        setBusy(false);
        if (!ok) {
            showWarning(err.isEmpty()
                ? QString::fromUtf8("Ba\304\237lant\304\261 kesilemedi.")
                : err);
            return;
        }
        m_changed = true;
        showInfo(QString::fromUtf8(
            "Ba\304\237lant\304\261 kesildi. API bilgileri sakl\304\261 kald\304\261; "
            "tekrar ba\304\237lanmak i\303\247in kaydet ve ba\304\237lan."));
    });
}

void PlatformCredentialPage::showInfo(const QString &text)
{
    m_result->setText(text);
    m_result->setStyleSheet(
        "background:#ECEFF1;border:1px solid #CFD8DC;border-radius:8px;"
        "padding:10px 12px;font-size:12px;color:#546E7A;");
    m_result->show();
}

void PlatformCredentialPage::showSuccess(const QString &text)
{
    m_result->setText(QString::fromUtf8("\342\234\223  ") + text);
    m_result->setStyleSheet(
        "background:#E8F5E9;border:1px solid #A5D6A7;border-radius:8px;"
        "padding:10px 12px;font-size:12px;font-weight:600;color:#2E7D32;");
    m_result->show();
}

void PlatformCredentialPage::showWarning(const QString &text)
{
    m_result->setText(text);
    m_result->setStyleSheet(
        "background:#FFF3E0;border:1px solid #FFCC80;border-radius:8px;"
        "padding:10px 12px;font-size:12px;color:#E65100;");
    m_result->show();
}

void PlatformCredentialPage::clearResult()
{
    m_result->clear();
    m_result->hide();
}

void PlatformCredentialPage::setBusy(bool busy)
{
    m_saveBtn->setEnabled(!busy);
    if (m_disconnectBtn) {
        m_disconnectBtn->setEnabled(!busy);
    }
}
