// Masaüstü uygulamasının giriş noktası. Tema ve Türkçe çeviri yüklenir,
// giriş ekranı açılır.

#include <QApplication>
#include <QLibraryInfo>
#include <QTranslator>
#include "crashlog.h"
#include "loginwindow.h"
#include "theme.h"

namespace {

// turkceyiYukle, Qt'nin KENDİ metinlerini Türkçeye çevirir.
//
// Uygulamanın yazdığı her metin zaten Türkçe, ama Qt'nin hazır
// pencerelerindeki düğmeler İngilizce geliyordu: "OK", "Cancel", "Yes",
// "No", sağ tık menüsündeki "Copy", "Paste". Kullanıcı aynı ekranda hem
// "Kaydet" hem "Cancel" görüyordu.
//
// Düğme metinleri tek tek elle yazılabilirdi ama bu, her yeni pencerede
// unutulabilecek bir iş olurdu. Çeviri dosyası hepsini birden çözüyor.
//
// İki yere bakılıyor: önce uygulamanın yanındaki translations klasörü
// (dağıtımda oraya kopyalanıyor), bulunamazsa Qt'nin kendi kurulum yolu
// (geliştirme makinesinde orada duruyor).
void turkceyiYukle(QApplication &app)
{
    auto *ceviri = new QTranslator(&app);

    const QStringList yollar = {
        app.applicationDirPath() + "/translations",
        QLibraryInfo::path(QLibraryInfo::TranslationsPath),
    };

    for (const QString &yol : yollar) {
        if (ceviri->load("qtbase_tr", yol)) {
            app.installTranslator(ceviri);
            return;
        }
    }
    // Bulunamazsa uygulama yine açılıyor; yalnız Qt düğmeleri İngilizce
    // kalıyor. Çeviri eksikliği uygulamayı durduracak bir şey değil.
}

} // namespace

int main(int argc, char *argv[])
{
    // EN BASTA: daha sonra kurulursa arada olusan cokme yakalanmadan
    // geciyor. Yigin izi calistirilabilir dosyanin yanindaki cokme.log
    // dosyasina yaziliyor.
    cokmeGunluguKur();

    QApplication app(argc, argv);
    app.setApplicationName("FullEntegre");
    app.setOrganizationName("YazanTeknoloji");

    // FONT STİLDEN ÖNCE: stil "Nunito" diyor, font o anda kayıtlı
    // değilse Qt yedek fonta düşüyor ve bir daha dönmüyor.
    Theme::fontlariYukle();

    turkceyiYukle(app);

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
