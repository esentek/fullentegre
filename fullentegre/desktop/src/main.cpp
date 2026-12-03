// Masaüstü uygulamasının giriş noktası. Tema yüklenir, giriş ekranı açılır.

#include <QApplication>
#include "loginwindow.h"
#include "theme.h"

int main(int argc, char *argv[])
{
    QApplication app(argc, argv);
    app.setApplicationName("FullEntegre");
    app.setOrganizationName("YazanTeknoloji");

    app.setStyleSheet(
        Theme::globalStyle() +
        Theme::headerStyle() +
        Theme::sidebarStyle() +
        Theme::contentStyle() +
        Theme::loginStyle()
    );

    LoginWindow login;
    login.show();

    return app.exec();
}
