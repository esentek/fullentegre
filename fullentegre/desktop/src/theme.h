// Uygulama genelinde renk paleti ve QSS stilleri.
// Turkuaz/çiyan gradient, glassmorphism, modern tasarım.

#ifndef THEME_H
#define THEME_H

#include <QFontDatabase>
#include <QString>
#include <QStringList>

// Statik kitaplıktaki kaynakların başlatıcısı. Ad alanının DIŞINDA
// olmak zorunda: bağlayıcının aradığı simge global.
extern int qInitResources_fonts();

inline void fullentegreKaynaklariAc()
{
    static const int acildi = qInitResources_fonts();
    Q_UNUSED(acildi);
}

namespace Theme {

// fontlariYukle, uygulamanın kendi fontunu kaydeder.
//
// FONT UYGULAMAYLA GELİYOR, sistemden beklenmiyor: Nunito Windows'ta
// kurulu değil ve kurulu sayılsaydı makineden makineye değişen bir
// ekran çıkardı. Üç ağırlık yeterli: normal, yarı kalın, kalın.
//
// Qt kaynaklarından okunuyor, yani çalıştırılabilir dosyanın içinden;
// yanında taşınan bir klasör yok, eksik kalamıyor.
inline void fontlariYukle()
{
    // STATİK KİTAPLIKTAKİ KAYNAK ELLE AÇILIYOR.
    //
    // qrc dosyası STATİK bir kitaplığın içinde derleniyor ve
    // bağlayıcı, hiçbir yerden çağrılmayan kaynak başlatıcısını
    // ikiliye koymuyor. Sonuç sessiz: ":/fonts/..." ve
    // ":/pazaryeri/..." yolları çalışma anında YOK gibi davranıyor,
    // hata verilmiyor, ekran yedek yazı tipine ve harf yer
    // tutucusuna düşüyor. Amblemlerin görünmemesinin sebebi buydu.
    //
    // Q_INIT_RESOURCE makrosu burada KULLANILAMIYOR: çağrıyı
    // bulunduğu ad alanında üretiyor ve Theme:: içinde aranan
    // simge bulunamıyor. Bildirim ad alanının dışında duruyor.
    fullentegreKaynaklariAc();

    const QStringList dosyalar = {
        QStringLiteral(":/fonts/Nunito-Regular.ttf"),
        QStringLiteral(":/fonts/Nunito-SemiBold.ttf"),
        QStringLiteral(":/fonts/Nunito-Bold.ttf"),
    };
    for (const QString &d : dosyalar) {
        QFontDatabase::addApplicationFont(d);
    }
}

inline QString globalStyle()
{
    return QStringLiteral(R"(
        * {
            /* NUNITO ÖNCE: uygulamayla birlikte geliyor. Segoe UI
               yedek, çünkü font yüklenemezse ekran yazısız kalmamalı. */
            font-family: "Nunito", "Segoe UI", sans-serif;
        }
        QMainWindow {
            background: #F5F7FA;
        }
        QDialog {
            background: #FFFFFF;
        }
        QToolTip {
            background: #1A2332;
            color: #ECEFF1;
            border: none;
            border-radius: 4px;
            padding: 6px 10px;
            font-size: 12px;
        }
    )");
}

inline QString headerStyle()
{
    return QStringLiteral(R"(
        #header {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #FFFFFF, stop:1 #F0FAFB);
            border-bottom: 1px solid #E0E6ED;
            min-height: 56px;
            max-height: 56px;
        }
        #searchBox {
            background: #F5F7FA;
            border: 1px solid #E0E6ED;
            border-radius: 20px;
            padding: 8px 20px;
            font-size: 13px;
            color: #1A2332;
            min-width: 280px;
            max-width: 400px;
        }
        #searchBox:focus {
            border: 1px solid #00BCD4;
            background: #FFFFFF;
        }
        #headerBtn {
            background: transparent;
            border: none;
            border-radius: 20px;
            padding: 8px;
            font-size: 16px;
            color: #6B7B8D;
            min-width: 40px;
            max-width: 40px;
            min-height: 40px;
            max-height: 40px;
        }
        #headerBtn:hover {
            background: #F0FAFB;
            color: #00BCD4;
        }
        /* Geri düğmesi YAZILI, bu yüzden headerBtn'in kare ölçüsünü
           kullanamıyor: o kutu 40 piksel genişliğinde ve ikon için
           yapılmış, yazıyı kırpıyordu. */
        #geriBtn {
            background: #FFFFFF;
            border: 1px solid #E2E8F0;
            border-radius: 9px;
            padding: 7px 16px 7px 12px;
            font-size: 13px;
            font-weight: 700;
            color: #334155;
        }
        #geriBtn:hover {
            background: #F1F5F9;
            border: 1px solid #CBD5E1;
            color: #0F172A;
        }
        #geriBtn:pressed { background: #E2E8F0; }
        #userLabel {
            color: #1A2332;
            font-size: 13px;
            font-weight: 500;
            padding-right: 8px;
        }
        #userAvatar {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:1,
                stop:0 #00BCD4, stop:1 #26C6DA);
            color: white;
            border-radius: 18px;
            min-width: 36px;
            max-width: 36px;
            min-height: 36px;
            max-height: 36px;
            font-size: 14px;
            font-weight: bold;
        }
    )");
}

inline QString sidebarStyle()
{
    return QStringLiteral(R"(
        #sidebar {
            background: qlineargradient(x1:0, y1:0, x2:0, y2:1,
                stop:0 #0F2027, stop:0.5 #203A43, stop:1 #2C5364);
        }
        #brandLabel {
            color: #ECEFF1;
            font-size: 18px;
            font-weight: 700;
        }
        #brandSub {
            color: #4DD0E1;
            font-size: 11px;
            font-weight: 400;
        }
        #toggleBtn {
            background: rgba(255,255,255,0.08);
            border: none;
            border-radius: 8px;
            color: #ECEFF1;
            font-size: 14px;
            padding: 0px;
            min-width: 36px;
            max-width: 36px;
            min-height: 36px;
            max-height: 36px;
        }
        #toggleBtn:hover {
            background: rgba(255,255,255,0.15);
        }
        #menuBtn {
            background: transparent;
            border: none;
            border-radius: 6px;
            color: #CFD8DC;
            font-weight: 500;
            text-align: left;
            padding: 0px 14px;
            margin: 2px 8px;
            min-height: 38px;
        }
        #menuBtn:hover {
            background: rgba(255,255,255,0.08);
            color: #ECEFF1;
        }
        #menuBtn[active="true"] {
            background: rgba(0,188,212,0.2);
            color: #4DD0E1;
            font-weight: 600;
        }
        #menuBtn[collapsed="true"] {
            text-align: center;
            padding: 0px;
            margin: 2px 4px;
            font-size: 16px;
        }
        #submenuToggle {
            background: transparent;
            border: none;
            border-radius: 6px;
            color: #CFD8DC;
            font-weight: 600;
            text-align: center;
            padding: 0px;
            margin: 2px 8px;
            min-height: 38px;
        }
        #submenuToggle:hover {
            background: rgba(255,255,255,0.06);
        }
        #submenuToggle[collapsed="true"] {
            text-align: center;
            padding: 0px;
            margin: 2px 4px;
            font-size: 16px;
            color: #CFD8DC;
        }
        #menuSection {
            background: transparent;
            border: none;
            padding: 0px;
            margin: 0px;
            min-height: 44px;
        }
        #menuSection:hover {
            background: rgba(255,255,255,0.04);
            border-radius: 6px;
        }
        #sidebarSep {
            background: rgba(255,255,255,0.08);
            min-height: 1px;
            max-height: 1px;
            margin: 4px 12px;
        }
        #logoutBtn {
            background: rgba(239,83,80,0.15);
            border: none;
            border-radius: 8px;
            color: #EF5350;
            font-size: 13px;
            text-align: left;
            padding: 10px 16px;
            margin: 2px 8px;
            min-height: 36px;
        }
        #logoutBtn:hover {
            background: rgba(239,83,80,0.25);
        }
        #logoutBtn[collapsed="true"] {
            text-align: center;
            padding: 10px 0px;
            margin: 2px 4px;
            font-size: 16px;
        }
    )");
}

inline QString contentStyle()
{
    return QStringLiteral(R"(
        #contentArea {
            background: #F5F7FA;
        }
        #pageTitle {
            color: #1A2332;
            font-size: 22px;
            font-weight: 700;
        }
        #pageSubtitle {
            color: #6B7B8D;
            font-size: 13px;
        }
        #card {
            background: #FFFFFF;
            border: 1px solid #E8ECF0;
            border-radius: 12px;
        }
        QTableWidget {
            background: #FFFFFF;
            border: 1px solid #E8ECF0;
            border-radius: 12px;
            gridline-color: #F0F2F5;
            font-size: 13px;
            selection-background-color: #E0F7FA;
            selection-color: #1A2332;
        }
        QTableWidget::item {
            padding: 10px 12px;
            border-bottom: 1px solid #F0F2F5;
        }
        QHeaderView::section {
            background: #FAFBFC;
            border: none;
            border-bottom: 2px solid #E8ECF0;
            padding: 10px 12px;
            font-size: 12px;
            font-weight: 600;
            color: #6B7B8D;
        }
        QPushButton#primaryBtn {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #00BCD4, stop:1 #26C6DA);
            color: white;
            border: none;
            border-radius: 8px;
            padding: 10px 24px;
            font-size: 13px;
            font-weight: 600;
        }
        QPushButton#primaryBtn:hover {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #00ACC1, stop:1 #00BCD4);
        }
        QPushButton#primaryBtn:disabled {
            background: #B0BEC5;
        }
        QPushButton#secondaryBtn {
            background: #F5F7FA;
            color: #1A2332;
            border: 1px solid #E0E6ED;
            border-radius: 8px;
            padding: 10px 24px;
            font-size: 13px;
            font-weight: 500;
        }
        QPushButton#secondaryBtn:hover {
            background: #E8ECF0;
        }
        QPushButton#dangerBtn {
            background: rgba(239,83,80,0.1);
            color: #EF5350;
            border: 1px solid rgba(239,83,80,0.2);
            border-radius: 8px;
            padding: 10px 24px;
            font-size: 13px;
            font-weight: 500;
        }
        QPushButton#dangerBtn:hover {
            background: rgba(239,83,80,0.2);
        }
        /* ─── Kategori tablosu (ADR-0046 ekranı) ───────────────────────

           SATIR İÇİ DÜĞMELER OKUNUR OLMAK ZORUNDA. Önceki hâlde pasif
           düğmenin yazısı zeminle aynı tonda kalıyordu ve kullanıcı
           düğmenin ne yazdığını göremiyordu; pasif olması okunmaz olması
           demek değil. */
        QPushButton#tabloIslemBtn {
            background: #FFFFFF;
            color: #35506B;
            border: 1px solid #DCE3EB;
            border-radius: 7px;
            padding: 5px 14px;
            font-size: 12px;
            font-weight: 600;
        }
        QPushButton#tabloIslemBtn:hover {
            background: #EEF6F8;
            border-color: #00BCD4;
            color: #00838F;
        }
        QPushButton#tabloIslemBtn:disabled {
            background: #F7F9FB;
            color: #9AA8B8;
            border-color: #E6EBF1;
        }
        QPushButton#tabloSilBtn {
            background: #FFFFFF;
            color: #D1495B;
            border: 1px solid #F3D5D9;
            border-radius: 7px;
            padding: 5px 14px;
            font-size: 12px;
            font-weight: 600;
        }
        QPushButton#tabloSilBtn:hover {
            background: #FDEEF0;
            border-color: #EF5350;
        }
        QPushButton#tabloSilBtn:disabled {
            background: #F7F9FB;
            color: #9AA8B8;
            border-color: #E6EBF1;
        }

        /* ALT KATEGORİ DÜĞMESİ, satırın asıl eylemi: kullanıcı buraya
           basıp bir seviye aşağı iniyor. Sayı düğmenin İÇİNDE, ayrı bir
           kolonda değil — "15" ile "alt kategoriler" iki ayrı hücrede
           durunca göz ikisini birleştirmek zorunda kalıyordu. */
        QPushButton#altKategoriBtn {
            background: #E8F7FA;
            color: #00838F;
            border: 1px solid #B6E7EF;
            border-radius: 14px;
            padding: 5px 16px;
            font-size: 12px;
            font-weight: 600;
        }
        QPushButton#altKategoriBtn:hover {
            background: #00BCD4;
            color: #FFFFFF;
            border-color: #00BCD4;
        }

        /* PAZARYERİ ÇİPİ. Eşleşeni olan pazaryeri YANIYOR, olmayan sönük
           duruyor; ikisi de listede kalıyor ki kullanıcı hangi
           pazaryerinde karşılık olmadığını görebilsin. */
        QLabel#eslesmeCipi {
            background: #F2F4F7;
            color: #97A3B2;
            border: 1px solid #E4E8ED;
            border-radius: 11px;
            padding: 3px 11px;
            font-size: 11px;
            font-weight: 600;
        }
        QLabel#eslesmeCipi[durum="resolved"] {
            background: #E6F7EE;
            color: #1B7F4F;
            border-color: #B6E6CC;
        }
        QLabel#eslesmeCipi[durum="default"] {
            background: #FFF5E5;
            color: #A8651B;
            border-color: #F6DDB4;
        }
        QLabel#eslesmeCipi[durum="unavailable"] {
            background: #FDEEF0;
            color: #B23A4B;
            border-color: #F3D0D6;
        }
        QLabel#eslesmeCipi[durum="manual"] {
            background: #FDEEF0;
            color: #B23A4B;
            border-color: #F3D0D6;
        }

        /* DURUM ROZETİ: "üst kategori" ile "uç kategori" arasındaki fark
           satırda ne yapılabileceğini belirliyor, o yüzden düz yazı değil
           rozet. */
        QLabel#durumRozeti {
            background: #F2F4F7;
            color: #5A6B7D;
            border-radius: 11px;
            padding: 3px 12px;
            font-size: 11px;
            font-weight: 600;
        }
        QLabel#durumRozeti[uc="true"] {
            background: #E8F7FA;
            color: #00838F;
        }

        /* AYAR SİMGESİ: kare kutu, yanındaki düğmeyle aynı yükseklikte. */
        /* Başlık satırındaki sayaç. */
        QLabel#basliksayac {
            color: #6B7B8D;
            font-size: 12px;
            font-weight: 600;
        }

        QLineEdit#formInput {
            background: #F5F7FA;
            border: 1px solid #E0E6ED;
            border-radius: 8px;
            padding: 12px 16px;
            font-size: 15px;
            color: #1A2332;
        }
        /* Salt okunur kutu: PASİF DE DEĞİL, SOLUK DA DEĞİL.

           Buradaki sayı kullanıcının okumak istediği asıl bilgi — eldeki
           miktar. Griye boyamak onu "bozuk alan" gibi gösteriyordu. Yazı
           tam okunur, hatta kalın; yalnız içine yazılamıyor, çünkü o sayı
           hareketlerin toplamı ve elle değiştirilen bir şey değil. */
        QLineEdit#formInput[saltOkunur="true"] {
            background: #FFFFFF;
            color: #1A2332;
            border: 1px solid #E2E8F0;
            font-weight: 700;
        }
        QLineEdit#formInput:focus {
            border: 1px solid #00BCD4;
            background: #FFFFFF;
        }
        QComboBox#formCombo {
            background: #F5F7FA;
            border: 1px solid #E0E6ED;
            border-radius: 8px;
            padding: 10px 14px;
            font-size: 13px;
            color: #1A2332;
        }
        QComboBox#formCombo:focus {
            border: 1px solid #00BCD4;
        }
        QComboBox#formCombo::drop-down {
            border: none;
            width: 30px;
        }
        QCheckBox {
            spacing: 8px;
            font-size: 13px;
            color: #1A2332;
        }
        QCheckBox::indicator {
            width: 18px;
            height: 18px;
            border-radius: 5px;
            border: 2px solid #CBD5E1;
            background: #FFFFFF;
        }
        QCheckBox::indicator:hover {
            border: 2px solid #94A3B8;
        }
        /* SEÇİLİ KUTUDA TİK VAR.
           Önce yalnız içi dolu bir kareydi: seçili mi değil mi ancak
           rengi hatırlayan anlıyordu. Tik evrensel işaret. */
        QCheckBox::indicator:checked {
            background: #2563EB;
            border: 2px solid #2563EB;
            image: url(:/simgeler/tik.svg);
        }
        QCheckBox::indicator:disabled {
            border: 2px solid #E2E8F0;
            background: #F1F5F9;
        }
        QGroupBox {
            font-weight: 600;
            font-size: 13px;
            color: #1A2332;
            border: 1px solid #E8ECF0;
            border-radius: 8px;
            margin-top: 16px;
            padding: 24px 12px 8px 12px;
        }
        QGroupBox::title {
            subcontrol-origin: margin;
            subcontrol-position: top left;
            padding: 0 8px;
        }
        QListWidget {
            background: #FFFFFF;
            border: 1px solid #E8ECF0;
            border-radius: 8px;
            padding: 4px;
            font-size: 13px;
        }
        QListWidget::item {
            padding: 8px 12px;
            border-bottom: 1px solid #F0F2F5;
        }
        QListWidget::item:selected {
            background: #E0F7FA;
            color: #1A2332;
        }
        #statValue {
            font-size: 32px;
            font-weight: 700;
        }
        #statLabel {
            font-size: 13px;
            color: #6B7B8D;
        }
        #fieldLabel {
            font-size: 14px;
            font-weight: 600;
            color: #455A64;
        }
    )");
}

inline QString loginStyle()
{
    return QStringLiteral(R"(
        #loginBg {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:1,
                stop:0 #0F2027, stop:0.4 #203A43, stop:1 #2C5364);
        }
        #loginCard {
            background: rgba(255,255,255,0.95);
            border-radius: 16px;
        }
        #loginTitle {
            color: #1A2332;
            font-size: 24px;
            font-weight: 700;
        }
        #loginSub {
            color: #00BCD4;
            font-size: 12px;
            font-weight: 500;
            letter-spacing: 2px;
        }
        #loginInput {
            background: #F5F7FA;
            border: 1px solid #E0E6ED;
            border-radius: 10px;
            padding: 12px 16px;
            font-size: 14px;
            color: #1A2332;
            min-height: 20px;
        }
        #loginInput:focus {
            border: 1px solid #00BCD4;
            background: #FFFFFF;
        }
        #loginBtn {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #00BCD4, stop:1 #26C6DA);
            color: white;
            border: none;
            border-radius: 10px;
            padding: 14px;
            font-size: 15px;
            font-weight: 600;
            min-height: 20px;
        }
        #loginBtn:hover {
            background: qlineargradient(x1:0, y1:0, x2:1, y2:0,
                stop:0 #00ACC1, stop:1 #00BCD4);
        }
        #loginBtn:disabled {
            background: #B0BEC5;
        }
        #loginError {
            color: #EF5350;
            font-size: 12px;
        }
        #loginFieldLabel {
            color: #6B7B8D;
            font-size: 12px;
            font-weight: 600;
        }
        #serverInput {
            background: transparent;
            border: none;
            border-bottom: 1px solid #E0E6ED;
            border-radius: 0;
            padding: 6px 0px;
            font-size: 12px;
            color: #90A4AE;
        }
        #serverInput:focus {
            border-bottom: 1px solid #00BCD4;
            color: #1A2332;
        }
    )");
}

} // namespace Theme

#endif // THEME_H
