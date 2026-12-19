// Giriş ekranı. Gradient arka plan, ortada glassmorphism kart.
// Ad, soyad, şifre alanları (ADR-0032). Başarılı girişte jeton
// kasaya yazılır, ana pencere açılır.

#include "loginwindow.h"
#include "mainwindow.h"
#include "tokenvault.h"

#include <QVBoxLayout>
#include <QHBoxLayout>
#include <QSettings>

LoginWindow::LoginWindow(QWidget *parent)
    : QWidget(parent)
    , m_api(new ApiClient(this))
{
    setWindowTitle("FullEntegre");
    setMinimumSize(500, 450);
    resize(800, 600);
    setObjectName("loginBg");
    setAttribute(Qt::WA_StyledBackground, true);
    setupUi();
    tryAutoLogin();
}

void LoginWindow::setupUi()
{
    auto *outer = new QVBoxLayout(this);
    outer->addStretch();

    auto *row = new QHBoxLayout;
    row->addStretch();

    // --- Kart ---
    auto *card = new QWidget;
    card->setObjectName("loginCard");
    card->setAttribute(Qt::WA_StyledBackground, true);
    card->setFixedWidth(400);

    auto *cl = new QVBoxLayout(card);
    cl->setSpacing(0);
    cl->setContentsMargins(40, 36, 40, 32);

    auto *logo = new QLabel("FullEntegre");
    logo->setObjectName("loginTitle");
    logo->setAlignment(Qt::AlignCenter);
    cl->addWidget(logo);

    cl->addSpacing(4);

    auto *sub = new QLabel(QString::fromUtf8("YAZAN TEKNOLOJ\304\260"));
    sub->setObjectName("loginSub");
    sub->setAlignment(Qt::AlignCenter);
    cl->addWidget(sub);

    cl->addSpacing(32);

    // Ad
    auto *fnLbl = new QLabel("Ad");
    fnLbl->setObjectName("loginFieldLabel");
    cl->addWidget(fnLbl);
    cl->addSpacing(4);
    m_firstName = new QLineEdit;
    m_firstName->setObjectName("loginInput");
    m_firstName->setPlaceholderText(QString::fromUtf8("Ad\304\261n\304\261z"));
    cl->addWidget(m_firstName);

    cl->addSpacing(16);

    // Soyad
    auto *lnLbl = new QLabel("Soyad");
    lnLbl->setObjectName("loginFieldLabel");
    cl->addWidget(lnLbl);
    cl->addSpacing(4);
    m_lastName = new QLineEdit;
    m_lastName->setObjectName("loginInput");
    m_lastName->setPlaceholderText(QString::fromUtf8("Soyad\304\261n\304\261z"));
    cl->addWidget(m_lastName);

    cl->addSpacing(16);

    // Şifre
    auto *pwLbl = new QLabel(QString::fromUtf8("\305\236ifre"));
    pwLbl->setObjectName("loginFieldLabel");
    cl->addWidget(pwLbl);
    cl->addSpacing(4);
    m_password = new QLineEdit;
    m_password->setObjectName("loginInput");
    m_password->setPlaceholderText(QString::fromUtf8("\305\236ifreniz"));
    m_password->setEchoMode(QLineEdit::Password);
    cl->addWidget(m_password);

    cl->addSpacing(8);

    m_errorLabel = new QLabel;
    m_errorLabel->setObjectName("loginError");
    m_errorLabel->setWordWrap(true);
    cl->addWidget(m_errorLabel);

    cl->addSpacing(16);

    m_loginBtn = new QPushButton(QString::fromUtf8("Giri\305\237 Yap"));
    m_loginBtn->setObjectName("loginBtn");
    m_loginBtn->setDefault(true);
    cl->addWidget(m_loginBtn);

    cl->addSpacing(20);

    // Son başarılı girişin adresi hatırlanıyor; ilk açılışta yerel sunucu.
    m_serverUrl = new QLineEdit(
        QSettings().value("server/url", "http://localhost:18080").toString());
    m_serverUrl->setObjectName("serverInput");
    m_serverUrl->setPlaceholderText("Sunucu adresi");
    cl->addWidget(m_serverUrl);

    row->addWidget(card);
    row->addStretch();
    outer->addLayout(row);
    outer->addStretch();

    connect(m_loginBtn, &QPushButton::clicked,
            this, &LoginWindow::onLoginClicked);
}

void LoginWindow::tryAutoLogin()
{
    QString access = TokenVault::loadAccessToken();
    QString refresh = TokenVault::loadRefreshToken();

    // JETON YALNIZ ALINDIĞI SUNUCUYA GİDİYOR.
    //
    // Eskiden otomatik giriş kutudaki varsayılan adresi kullanıyordu;
    // girişte yazılan adres hiç saklanmadığı için refresh jetonu başka bir
    // sunucuya gönderilebiliyordu. Artık jetonla birlikte saklanan adres
    // kullanılıyor; adres yoksa ya da artık kabul edilmiyorsa otomatik
    // giriş yapılmıyor ve kullanıcı yeniden giriş yapıyor.
    const QString server = TokenVault::loadServerUrl();

    if (!access.isEmpty() && !refresh.isEmpty() && !server.isEmpty()) {
        if (!m_api->setBaseUrl(server))
            return;
        m_serverUrl->setText(server);
        m_api->setAccessToken(access);
        m_api->setRefreshToken(refresh);

        m_api->refresh([this](bool ok, QString) {
            if (ok) {
                QSettings s;
                QString fn = s.value("user/firstName", "Kullan\304\261c\304\261").toString();
                QString ln = s.value("user/lastName").toString();
                auto *main = new MainWindow(m_api, fn, ln);
                main->showMaximized();
                this->close();
            }
        });
    }
}

void LoginWindow::onLoginClicked()
{
    m_errorLabel->clear();
    m_loginBtn->setEnabled(false);

    QString firstName = m_firstName->text().trimmed();
    QString lastName  = m_lastName->text().trimmed();
    QString password  = m_password->text();

    if (firstName.isEmpty() || lastName.isEmpty() || password.isEmpty()) {
        m_errorLabel->setText(QString::fromUtf8(
            "Ad, soyad ve \305\237ifre bo\305\237 olamaz."));
        m_loginBtn->setEnabled(true);
        return;
    }

    const QString server = m_serverUrl->text().trimmed();
    QString neden;
    if (!ApiClient::isAllowedServerUrl(server, &neden)) {
        m_errorLabel->setText(neden);
        m_loginBtn->setEnabled(true);
        return;
    }
    m_api->setBaseUrl(server);

    m_api->login(firstName, lastName, password,
        [this, firstName, lastName](bool ok, QJsonObject data) {
            m_loginBtn->setEnabled(true);

            if (ok) {
                QSettings s;
                s.setValue("user/firstName", firstName);
                s.setValue("user/lastName", lastName);
                s.setValue("server/url", m_api->baseUrl());

                auto *main = new MainWindow(m_api, firstName, lastName);
                main->showMaximized();
                this->close();
            } else {
                QString msg = data["message"].toString();
                if (msg.isEmpty())
                    msg = QString::fromUtf8(
                        "Giri\305\237 ba\305\237ar\304\261s\304\261z. "
                        "Bilgileri kontrol edin.");
                m_errorLabel->setText(msg);
            }
        });
}
