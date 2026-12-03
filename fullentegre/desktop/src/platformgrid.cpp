#include "platformgrid.h"

#include "apiclient.h"
#include "platformcredentialpage.h"

#include <QCoreApplication>
#include <QGridLayout>
#include <QJsonArray>
#include <QLabel>
#include <QPixmap>
#include <QPushButton>
#include <QStackedWidget>
#include <QVBoxLayout>

namespace {

// Durum rozeti kartı büyüttü: küçük yazı yerine tam genişlikte kutu var.
const int kCardHeight = 196;
const int kColumns = 4;
const int kSpacing = 14;

const char *kPrimaryBtn =
    "QPushButton{background:qlineargradient(x1:0,y1:0,x2:1,y2:0,"
    "stop:0 #00BCD4,stop:1 #26C6DA);color:white;border:none;"
    "border-radius:8px;padding:7px;font-size:12px;font-weight:600;}"
    "QPushButton:hover{background:#00ACC1;}";

const char *kOutlineBtn =
    "QPushButton{background:#FFFFFF;color:#00838F;border:1px solid #B2EBF2;"
    "border-radius:8px;padding:7px;font-size:12px;font-weight:600;}"
    "QPushButton:hover{background:#E0F7FA;}";

const char *kDisabledBtn =
    "QPushButton{background:#ECEFF1;color:#B0BEC5;border:none;"
    "border-radius:8px;padding:7px;font-size:12px;font-weight:500;}";

// Durum rozeti biçimleri. Bağlantının kurulup kurulmadığı karta bakar bakmaz
// anlaşılsın diye küçük yazı değil dolgulu kutu kullanılıyor.
const char *kBadgeConnected =
    "background:#E8F5E9;border:1px solid #A5D6A7;border-radius:7px;"
    "padding:5px 8px;font-size:12px;font-weight:700;color:#2E7D32;";

const char *kBadgeFailed =
    "background:#FFEBEE;border:1px solid #FFCDD2;border-radius:7px;"
    "padding:5px 8px;font-size:12px;font-weight:700;color:#C62828;";

const char *kBadgePending =
    "background:#FFF3E0;border:1px solid #FFCC80;border-radius:7px;"
    "padding:5px 8px;font-size:12px;font-weight:700;color:#E65100;";

const char *kBadgeNeutral =
    "background:#ECEFF1;border:1px solid #CFD8DC;border-radius:7px;"
    "padding:5px 8px;font-size:12px;font-weight:600;color:#78909C;";

} // namespace

PlatformGrid::PlatformGrid(ApiClient *api, QWidget *parent)
    : QWidget(parent)
    , m_api(api)
{
    auto *root = new QVBoxLayout(this);
    root->setContentsMargins(0, 0, 0, 0);
    root->setSpacing(0);

    // Yığın: kartlar ile kimlik bilgisi sayfası yer değiştiriyor. Yığın
    // ızgaranın içinde olduğu için Müşteri Ekle formundaki diğer alanlar
    // yerinde kalıyor — Geri'ye basınca form aynen dolu bulunuyor.
    m_stack = new QStackedWidget;
    root->addWidget(m_stack);

    auto *cardsPage = new QWidget;
    auto *outer = new QVBoxLayout(cardsPage);
    outer->setContentsMargins(0, 0, 0, 0);
    outer->setSpacing(10);

    m_hint = new QLabel;
    m_hint->setWordWrap(true);
    // İçerik kadar büyüsün: uzun hata metni satıra gömülmesin.
    m_hint->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::MinimumExpanding);
    m_hint->setTextInteractionFlags(Qt::TextSelectableByMouse);
    m_hint->setStyleSheet("font-size:12px;color:#78909C;");
    m_hint->hide();
    outer->addWidget(m_hint);

    auto *gridHost = new QWidget;
    m_grid = new QGridLayout(gridHost);
    m_grid->setContentsMargins(0, 0, 0, 0);
    m_grid->setSpacing(kSpacing);
    outer->addWidget(gridHost);

    m_stack->addWidget(cardsPage);
}

void PlatformGrid::setBusinessPartnerId(const QString &id)
{
    const bool yeniKayit = m_businessPartnerId.isEmpty() && !id.isEmpty();
    m_businessPartnerId = id;

    // Müşteri yeni kaydedildi ve bekleyen bilgi varsa onları bağlantıya
    // çevir; kullanıcı girdiği anahtarları ikinci kez yazmak zorunda
    // kalmasın.
    if (yeniKayit && !m_pending.isEmpty()) {
        flushPending();
        return;
    }
    reload();
}

void PlatformGrid::clearPending()
{
    m_pending.clear();
}

void PlatformGrid::reload()
{
    if (m_platforms.isEmpty()) {
        loadPlatforms();
        return;
    }
    loadConnections();
}

void PlatformGrid::loadPlatforms()
{
    m_api->listPlatforms([this](bool ok, QJsonArray platforms) {
        if (!ok) {
            m_hint->setText(QString::fromUtf8(
                "Pazaryeri listesi al\304\261namad\304\261. Sunucu ba\304\237lant\304\261s\304\261n\304\261 kontrol edin."));
            m_hint->show();
            return;
        }
        m_platforms = platforms;
        loadConnections();
    });
}

void PlatformGrid::loadConnections()
{
    m_connections.clear();

    // İş ortağı yoksa (müşteri henüz kaydedilmemiş) sunucuda bağlantı da
    // yoktur. Kartlar yine de kullanılabilir: girilen bilgiler bekletilir,
    // kayıt oluşunca gönderilir.
    if (m_businessPartnerId.isEmpty()) {
        m_hint->setText(m_pending.isEmpty()
            ? QString::fromUtf8(
                "API bilgilerini \305\237imdi girebilirsiniz; m\303\274\305\237teri "
                "kaydedildi\304\237inde ba\304\237lant\304\261lar da olu\305\237turulacak.")
            : QString::fromUtf8(
                "Girilen API bilgileri bekliyor. M\303\274\305\237teriyi kaydedince "
                "ba\304\237lant\304\261lar olu\305\237turulup do\304\237rulanacak."));
        m_hint->show();
        rebuild();
        return;
    }

    m_hint->hide();

    m_api->listConnections(m_businessPartnerId,
        [this](bool ok, QJsonArray conns) {
        if (ok) {
            for (const auto &v : conns) {
                const auto o = v.toObject();
                m_connections.insert(o.value("platform").toString(), o);
            }
        }
        rebuild();
    });
}

void PlatformGrid::rebuild()
{
    // Eski kartları temizle.
    while (QLayoutItem *item = m_grid->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->deleteLater();
        }
        delete item;
    }

    // Bağlanabilenler üstte, kullanılamayanlar altta: kullanıcının ilgilendiği
    // kartlar önce görünsün.
    QJsonArray ready, unavailable;
    for (const auto &v : m_platforms) {
        const auto o = v.toObject();
        if (o.value("can_connect").toBool()) {
            ready.append(o);
        } else {
            unavailable.append(o);
        }
    }

    int i = 0;
    for (const QJsonArray &group : {ready, unavailable}) {
        for (const auto &v : group) {
            m_grid->addWidget(buildCard(v.toObject()), i / kColumns, i % kColumns);
            ++i;
        }
    }

    // Satırların yer ayırması için en az yükseklik; yoksa ana yerleşim
    // sıkıştırınca alt satırlar gizlenebiliyor.
    const int rows = (i + kColumns - 1) / kColumns;
    if (rows > 0) {
        setMinimumHeight(rows * kCardHeight + (rows - 1) * kSpacing + 24);
    }
}

QWidget *PlatformGrid::buildCard(const QJsonObject &platform)
{
    const QString key = platform.value("key").toString();
    const QString label = platform.value("label").toString();
    const QString availability = platform.value("availability").toString();
    const bool canConnect = platform.value("can_connect").toBool();

    const QJsonObject conn = m_connections.value(key);
    const bool hasConn = !conn.isEmpty();
    const bool connected = conn.value("connected").toBool();

    auto *card = new QWidget;
    card->setObjectName("card");
    card->setAttribute(Qt::WA_StyledBackground, true);
    card->setFixedHeight(kCardHeight);

    auto *cl = new QVBoxLayout(card);
    cl->setContentsMargins(10, 14, 10, 12);
    cl->setSpacing(4);

    // Logo. logos/<ad>.png yoksa harf yer tutucusu.
    auto *logo = new QLabel;
    logo->setFixedSize(58, 58);
    logo->setAlignment(Qt::AlignCenter);
    const QPixmap pm(QCoreApplication::applicationDirPath() + "/logos/" + key + ".png");
    if (!pm.isNull()) {
        logo->setPixmap(pm.scaled(58, 58, Qt::KeepAspectRatio,
                                  Qt::SmoothTransformation));
    } else {
        logo->setText(label.left(1).toUpper());
        logo->setStyleSheet(
            "background:#E0F7FA;color:#00838F;border-radius:12px;"
            "font-weight:700;font-size:24px;");
    }
    cl->addWidget(logo, 0, Qt::AlignHCenter);

    auto *name = new QLabel(label);
    name->setAlignment(Qt::AlignCenter);
    name->setStyleSheet("font-size:13px;font-weight:600;color:#1A2332;");
    cl->addWidget(name);

    cl->addStretch();

    // Durum rozeti düğmenin hemen üstünde ve kart genişliğinde: bağlantının
    // kurulup kurulmadığı karta bakar bakmaz anlaşılsın.
    auto *status = new QLabel;
    status->setAlignment(Qt::AlignCenter);
    status->setMinimumHeight(28);
    cl->addWidget(status);

    auto *btn = new QPushButton;
    btn->setMinimumHeight(32);

    if (!canConnect) {
        // İki ayrı sebep, iki ayrı metin: biri pazaryerinin API desteğinin
        // olmaması, diğeri bizim tarafta yetkilendirme akışının yazılmamış
        // olması.
        if (availability == "deferred") {
            status->setText(QString::fromUtf8("Haz\304\261rlan\304\261yor"));
            btn->setText(QString::fromUtf8("Haz\304\261rlan\304\261yor"));
            btn->setToolTip(QString::fromUtf8(
                "Bu servis taray\304\261c\304\261 \303\274zerinden yetki verme "
                "gerektiriyor; hen\303\274z desteklenmiyor."));
        } else {
            status->setText(QString::fromUtf8("Yak\304\261nda"));
            btn->setText(QString::fromUtf8("Yak\304\261nda"));
            btn->setToolTip(QString::fromUtf8(
                "Bu servisin API destegi henuz yok."));
        }
        status->setStyleSheet(kBadgeNeutral);
        btn->setStyleSheet(kDisabledBtn);
        btn->setEnabled(false);
        cl->addWidget(btn);
        return card;
    }

    const bool pending = m_pending.contains(key);

    if (pending) {
        // Bilgiler girildi ama henüz gönderilmedi: müşteri kaydını bekliyor.
        status->setText(QString::fromUtf8("\342\227\217  Bilgiler girildi"));
        status->setStyleSheet(kBadgePending);
        btn->setText(QString::fromUtf8("API bilgilerini d\303\274zenle"));
        btn->setStyleSheet(kOutlineBtn);
    } else if (!hasConn) {
        status->setText(QString::fromUtf8("Ba\304\237l\304\261 de\304\237il"));
        status->setStyleSheet(kBadgeNeutral);
        btn->setText(QString::fromUtf8("API bilgilerini gir"));
        btn->setStyleSheet(kPrimaryBtn);
    } else if (connected) {
        status->setText(QString::fromUtf8("\342\234\223  Ba\304\237l\304\261"));
        status->setStyleSheet(kBadgeConnected);
        btn->setText(QString::fromUtf8("API bilgilerini g\303\274ncelle"));
        btn->setStyleSheet(kOutlineBtn);
    } else {
        status->setText(QString::fromUtf8("\342\234\225  Ba\304\237l\304\261 de\304\237il"));
        status->setStyleSheet(kBadgeFailed);
        btn->setText(QString::fromUtf8("API bilgilerini g\303\274ncelle"));
        btn->setStyleSheet(kOutlineBtn);
    }

    // Kimlik olsun olmasın form açılabilir: kimlik yoksa bilgiler bekletilir.
    connect(btn, &QPushButton::clicked, this, [this, platform]() {
        openEditor(platform);
    });

    cl->addWidget(btn);
    return card;
}

void PlatformGrid::openEditor(const QJsonObject &platform)
{
    const QString key = platform.value("key").toString();

    // Önceki sayfa kalmasın: her açılışta kayıtlı bilgilerle yeniden kuruluyor.
    if (m_editor) {
        m_stack->removeWidget(m_editor);
        m_editor->deleteLater();
    }

    m_editor = new PlatformCredentialPage(m_api, m_businessPartnerId, platform,
                                          m_connections.value(key), this);
    connect(m_editor, &PlatformCredentialPage::closed,
            this, &PlatformGrid::closeEditor);

    m_stack->addWidget(m_editor);
    m_stack->setCurrentWidget(m_editor);
}

void PlatformGrid::closeEditor()
{
    if (!m_editor) {
        return;
    }

    const QString key = m_editor->platformKey();
    const bool collected = m_editor->collected();
    const bool changed = m_editor->changed();
    const QJsonObject creds = m_editor->collectedCredentials();

    m_stack->setCurrentIndex(0);
    m_stack->removeWidget(m_editor);
    m_editor->deleteLater();
    m_editor = nullptr;

    // Toplama kipi: bilgiler sunucuya gitmedi, burada bekliyor.
    if (collected) {
        m_pending.insert(key, creds);
        loadConnections(); // ipucu metnini ve kart durumunu tazeler
        return;
    }

    // Sayfa kimlik bilgisini kaydettiyse ya da bağlantıyı kestiyse kart
    // durumu değişmiş olabilir.
    if (changed) {
        loadConnections();
    }
}

// Bekleyen bilgileri bağlantıya çevirir: her biri için kayıt açılır, sonra
// doğrulanır. Hepsi bitince kartlar tazelenir.
//
// Sayaç kullanılıyor çünkü istekler paralel gidiyor; hangisinin en son
// biteceği belli değil.
void PlatformGrid::flushPending()
{
    m_hint->setText(QString::fromUtf8(
        "API ba\304\237lant\304\261lar\304\261 olu\305\237turuluyor..."));
    m_hint->show();

    const auto pending = m_pending;
    m_pending.clear();
    m_flushRemaining = static_cast<int>(pending.size());

    for (auto it = pending.constBegin(); it != pending.constEnd(); ++it) {
        QJsonObject body;
        body.insert("business_partner_id", m_businessPartnerId);
        body.insert("platform", it.key());
        body.insert("credentials", it.value());

        m_api->createConnection(body,
            [this](bool ok, QJsonObject conn, QString) {
            if (!ok) {
                if (--m_flushRemaining <= 0) {
                    loadConnections();
                }
                return;
            }
            // Kayıt açıldı; şimdi doğrula.
            m_api->testConnection(conn.value("id").toString(),
                [this](bool, QString, QString) {
                if (--m_flushRemaining <= 0) {
                    loadConnections();
                }
            });
        });
    }

    if (m_flushRemaining <= 0) {
        loadConnections();
    }
}
