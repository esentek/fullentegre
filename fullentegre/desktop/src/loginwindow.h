// Giriş ekranı: ad, soyad, şifre alanları (ADR-0032).
// Opsiyonel sunucu adresi alanı.

#ifndef LOGINWINDOW_H
#define LOGINWINDOW_H

#include <QWidget>
#include <QLineEdit>
#include <QPushButton>
#include <QLabel>

#include "apiclient.h"

class LoginWindow : public QWidget
{
    Q_OBJECT
public:
    explicit LoginWindow(QWidget *parent = nullptr);

private slots:
    void onLoginClicked();

private:
    void setupUi();
    void tryAutoLogin();

    QLineEdit *m_firstName;
    QLineEdit *m_lastName;
    QLineEdit *m_password;
    QLineEdit *m_serverUrl;
    QPushButton *m_loginBtn;
    QLabel *m_errorLabel;

    ApiClient *m_api;
};

#endif // LOGINWINDOW_H
