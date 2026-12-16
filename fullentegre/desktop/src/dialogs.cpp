// ROL:     DRIVING ADAPTER
//          Onay ve uyarı kutularının uygulaması.
// KALIP:   -

#include "dialogs.h"

#include <QDialog>
#include <QHBoxLayout>
#include <QLabel>
#include <QLineEdit>
#include <QListWidget>
#include <QPushButton>
#include <QApplication>
#include <QEvent>
#include <QPointer>
#include <QTimer>
#include <QVBoxLayout>

namespace {

// kutuStili, iki kutunun da görünümü. Tek yerde duruyor ve kutu başına
// bir kez veriliyor.
QString kutuStili()
{
    return QStringLiteral(R"(
        QDialog { background:#FFFFFF; }

        #kutuSimge   { font-size:26px; }
        #kutuSoru    { color:#0F172A; font-size:15px; font-weight:800; }
        #kutuAciklama{ color:#64748B; font-size:13px; }

        QPushButton#kutuVazgec {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#kutuVazgec:hover { background:#E2E8F0; }

        QPushButton#kutuOnay {
            background:#DC2626; color:#FFFFFF;
            border:none; border-radius:8px;
            padding:9px 22px; font-size:13px; font-weight:800;
        }
        QPushButton#kutuOnay:hover { background:#B91C1C; }

        QPushButton#kutuTamam {
            background:#0EA5E9; color:#FFFFFF;
            border:none; border-radius:8px;
            padding:9px 24px; font-size:13px; font-weight:800;
        }
        QPushButton#kutuTamam:hover { background:#0284C7; }
    )");
}

// kutuKur, iki kutunun ortak gövdesini kurar ve gövde yerleşimini verir.
QDialog *kutuKur(QWidget *ebeveyn, const QString &baslik,
                 const QString &simge, const QString &soru,
                 const QString &aciklama, QHBoxLayout **altSira)
{
    auto *d = new QDialog(ebeveyn);
    d->setWindowTitle(baslik);
    d->setModal(true);
    d->setMinimumWidth(430);
    d->setStyleSheet(kutuStili());

    auto *kok = new QVBoxLayout(d);
    kok->setContentsMargins(26, 24, 26, 20);
    kok->setSpacing(14);

    auto *ust = new QHBoxLayout;
    ust->setSpacing(14);

    auto *s = new QLabel(simge);
    s->setObjectName("kutuSimge");
    s->setAlignment(Qt::AlignTop | Qt::AlignHCenter);
    s->setFixedWidth(34);
    ust->addWidget(s);

    auto *metinler = new QVBoxLayout;
    metinler->setSpacing(6);

    auto *soruEt = new QLabel(soru);
    soruEt->setObjectName("kutuSoru");
    soruEt->setWordWrap(true);
    metinler->addWidget(soruEt);

    if (!aciklama.isEmpty()) {
        auto *a = new QLabel(aciklama);
        a->setObjectName("kutuAciklama");
        a->setWordWrap(true);
        metinler->addWidget(a);
    }
    ust->addLayout(metinler, 1);
    kok->addLayout(ust);
    kok->addSpacing(6);

    auto *alt = new QHBoxLayout;
    alt->addStretch();
    kok->addLayout(alt);

    *altSira = alt;
    return d;
}

} // namespace

bool onayKutusu(QWidget *ebeveyn, const QString &baslik, const QString &soru,
                const QString &aciklama, const QString &onayYazi)
{
    QHBoxLayout *alt = nullptr;
    QDialog *d = kutuKur(ebeveyn, baslik, QString::fromUtf8("⚠"),
                         soru, aciklama, &alt);

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("kutuVazgec");
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, d, &QDialog::reject);
    alt->addWidget(vazgec);

    auto *onay = new QPushButton(onayYazi);
    onay->setObjectName("kutuOnay");
    onay->setCursor(Qt::PointingHandCursor);
    QObject::connect(onay, &QPushButton::clicked, d, &QDialog::accept);
    alt->addWidget(onay);

    // Varsayılan VAZGEÇ: enter'a basan kullanıcı yanlışlıkla silmesin.
    vazgec->setDefault(true);
    vazgec->setFocus();

    const bool onaylandi = (d->exec() == QDialog::Accepted);
    d->deleteLater();
    return onaylandi;
}

void uyariKutusu(QWidget *ebeveyn, const QString &baslik, const QString &mesaj)
{
    QHBoxLayout *alt = nullptr;
    QDialog *d = kutuKur(ebeveyn, baslik, QString::fromUtf8("ⓘ"),
                         mesaj, QString(), &alt);

    auto *tamam = new QPushButton(QString::fromUtf8("Tamam"));
    tamam->setObjectName("kutuTamam");
    tamam->setCursor(Qt::PointingHandCursor);
    QObject::connect(tamam, &QPushButton::clicked, d, &QDialog::accept);
    alt->addWidget(tamam);
    tamam->setDefault(true);
    tamam->setFocus();

    d->exec();
    d->deleteLater();
}

QString listeSecimKutusu(QWidget *ebeveyn, const QString &baslik,
                         const QStringList &adlar)
{
    QDialog d(ebeveyn);
    d.setWindowTitle(baslik);
    d.setModal(true);
    d.setMinimumSize(460, 520);
    d.setStyleSheet(kutuStili() + QStringLiteral(R"(
        QLineEdit#kutuArama {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:9px 12px; font-size:13px;
        }
        QLineEdit#kutuArama:focus { border:1px solid #0EA5E9; }

        QListWidget#kutuListe {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:10px; padding:4px; outline:none;
        }
        QListWidget#kutuListe::item {
            min-height:34px; padding:6px 10px; border:none;
            border-radius:6px; color:#0F172A;
            font-size:13px; font-weight:600;
        }
        QListWidget#kutuListe::item:hover    { background:#F1F5F9; }
        QListWidget#kutuListe::item:selected { background:#E0F2FE;
                                               color:#0369A1; }
        #kutuSayac { color:#94A3B8; font-size:12px; }
    )"));

    auto *kok = new QVBoxLayout(&d);
    kok->setContentsMargins(22, 20, 22, 18);
    kok->setSpacing(12);

    auto *bas = new QLabel(baslik);
    bas->setObjectName("kutuSoru");
    kok->addWidget(bas);

    auto *arama = new QLineEdit;
    arama->setObjectName("kutuArama");
    arama->setPlaceholderText(QString::fromUtf8("Ad ile daralt"));
    kok->addWidget(arama);

    auto *liste = new QListWidget;
    liste->setObjectName("kutuListe");
    liste->addItems(adlar);
    kok->addWidget(liste, 1);

    auto *sayac = new QLabel;
    sayac->setObjectName("kutuSayac");
    kok->addWidget(sayac);

    // Süzgeç EKRANDA: liste zaten elde, sunucuya ikinci kez gitmeye gerek
    // yok. Daraltma her harfte anında oluyor.
    auto suz = [liste, sayac, adlar](const QString &metin) {
        const QString m = metin.trimmed();
        int gorunen = 0;
        for (int i = 0; i < liste->count(); ++i) {
            const bool uyuyor = m.isEmpty()
                || liste->item(i)->text().contains(m, Qt::CaseInsensitive);
            liste->item(i)->setHidden(!uyuyor);
            if (uyuyor) ++gorunen;
        }
        sayac->setText(QString::fromUtf8("%1 ana kalem").arg(gorunen));
    };
    QObject::connect(arama, &QLineEdit::textChanged, &d, suz);
    suz({});

    auto *alt = new QHBoxLayout;
    alt->addStretch();
    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("kutuVazgec");
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, &d, &QDialog::reject);
    alt->addWidget(vazgec);

    auto *sec = new QPushButton(QString::fromUtf8("Seç"));
    sec->setObjectName("kutuTamam");
    sec->setCursor(Qt::PointingHandCursor);
    sec->setEnabled(false);
    QObject::connect(sec, &QPushButton::clicked, &d, &QDialog::accept);
    alt->addWidget(sec);
    kok->addLayout(alt);

    QObject::connect(liste, &QListWidget::currentRowChanged, &d,
                     [sec](int satir) { sec->setEnabled(satir >= 0); });
    // Çift tıklama seçip kapatıyor: iki hareket yerine bir hareket.
    QObject::connect(liste, &QListWidget::itemDoubleClicked, &d,
                     [&d](QListWidgetItem *) { d.accept(); });

    arama->setFocus();
    if (d.exec() != QDialog::Accepted) return {};
    auto *secili = liste->currentItem();
    return secili ? secili->text() : QString();
}


namespace {

// BasariGeriAlici, başarı yazısını ilk dokunuşta geri alan gözcü.
//
// Süzgeç UYGULAMANIN tamamına kuruluyor, izlenen pencereye değil: Qt'de
// olay süzgeci yalnız kurulduğu nesneye GELEN olayları görüyor. Formun
// üstüne kurulsaydı içindeki kutuya yazılan harf hiç görünmezdi.
//
// Süzgeç ilk dokunuşta kendini kaldırıyor; uygulama çapında kalıcı bir
// gözcü bırakmıyor.
class BasariGeriAlici : public QObject
{
public:
    BasariGeriAlici(QPushButton *dugme, const QString &eskiYazi,
                    const QString &eskiStil, QWidget *izlenen)
        : QObject(dugme), m_dugme(dugme), m_yazi(eskiYazi),
          m_stil(eskiStil), m_izlenen(izlenen)
    {
        if (qApp) qApp->installEventFilter(this);
    }

protected:
    bool eventFilter(QObject *nesne, QEvent *olay) override
    {
        if (olay->type() == QEvent::KeyPress ||
            olay->type() == QEvent::MouseButtonPress) {
            auto *w = qobject_cast<QWidget *>(nesne);
            // Yalnız İZLENEN alanın içindeki dokunuş sayılıyor: başka bir
            // pencereye tıklamak kaydedilmemiş değişiklik demek değil.
            if (m_izlenen && w &&
                (w == m_izlenen || m_izlenen->isAncestorOf(w))) {
                geriAl();
            }
        }
        return QObject::eventFilter(nesne, olay);
    }

private:
    void geriAl()
    {
        if (qApp) qApp->removeEventFilter(this);
        if (m_dugme) {
            m_dugme->setText(m_yazi);
            m_dugme->setStyleSheet(m_stil);
        }
        deleteLater();
    }

    QPointer<QPushButton> m_dugme;
    QString               m_yazi;
    QString               m_stil;
    QPointer<QWidget>     m_izlenen;
};

} // namespace

void dugmeBasariGoster(QPushButton *dugme, const QString &basariYazi,
                       QWidget *izlenen)
{
    if (!dugme) return;

    // Eski yazı ve stil saklanıyor: geri dönüş onlara.
    const QString eskiYazi = dugme->property("eskiYazi").isValid()
        ? dugme->property("eskiYazi").toString() : dugme->text();
    const QString eskiStil = dugme->property("eskiStil").isValid()
        ? dugme->property("eskiStil").toString() : dugme->styleSheet();
    dugme->setProperty("eskiYazi", eskiYazi);
    dugme->setProperty("eskiStil", eskiStil);

    dugme->setText(basariYazi);
    dugme->setStyleSheet(QStringLiteral(
        "background:#059669; color:#FFFFFF; border:none;"
        "border-radius:8px; padding:10px 22px;"
        "font-size:13px; font-weight:800;"));

    new BasariGeriAlici(dugme, eskiYazi, eskiStil, izlenen);
}

void dugmeBasariGoster(QPushButton *dugme, QWidget *izlenen)
{
    if (!dugme) return;

    // Eski yazı ÖNCE okunuyor: düğme zaten başarı hâlindeyse üstündeki
    // yazı "Güncellendi" ve ondan yeni bir fiil çıkarılamaz.
    const QString yazi = dugme->property("eskiYazi").isValid()
        ? dugme->property("eskiYazi").toString() : dugme->text();

    QString basari = QString::fromUtf8("Tamam");
    if (yazi.contains(QString::fromUtf8("Güncelle"), Qt::CaseInsensitive))
        basari = QString::fromUtf8("Güncellendi");
    else if (yazi.contains(QString::fromUtf8("Kaydet"), Qt::CaseInsensitive))
        basari = QString::fromUtf8("Kaydedildi");
    else if (yazi.contains(QString::fromUtf8("Ekle"), Qt::CaseInsensitive))
        basari = QString::fromUtf8("Eklendi");
    else if (yazi.contains(QString::fromUtf8("Sil"), Qt::CaseInsensitive))
        basari = QString::fromUtf8("Silindi");

    dugmeBasariGoster(dugme, basari, izlenen);
}

// ───────── Miktar düzeltme ─────────

QString miktarDuzeltKutusu(QWidget *ebeveyn, const QString &islemAdi,
                           const QString &eskiMiktar, const QString &birim)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(QString::fromUtf8("Hareketi düzelt"));
    pencere.setMinimumWidth(460);
    pencere.setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }
        #duzeltBaslik { color:#1A2332; font-size:17px; font-weight:800; }
        #duzeltAlt    { color:#64748B; font-size:12px; }

        /* Eski değer: dokunulmayan bilgi, soluk ve kutulu. */
        #eskiKutu {
            background:#F6F8FA; border:1px solid #E6EAEF;
            border-radius:10px;
        }
        #eskiEtiket { color:#94A3B8; font-size:11px; font-weight:800;
                      letter-spacing:0.5px; }
        #eskiDeger  { color:#475569; font-size:15px; font-weight:700; }

        #yeniEtiket { color:#334155; font-size:12px; font-weight:700; }
        QLineEdit#yeniKutu {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:9px; padding:9px 12px;
            color:#1A2332; font-size:15px; font-weight:700;
        }
        QLineEdit#yeniKutu:focus { border:1px solid #2F6FED; }

        /* Kural açıklaması: engel değil BİLGİ, o yüzden amber. */
        #kuralKutu {
            color:#92400E; background:#FFFBEB; border:1px solid #FDE68A;
            border-radius:10px; padding:11px 13px; font-size:12px;
        }

        QPushButton#onayBtn {
            background:#2F6FED; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#onayBtn:hover { background:#2a63d4; }
        QPushButton#onayBtn:disabled { background:#A9C2F5; }
        QPushButton#vazgecBtn {
            background:#FFFFFF; color:#475569;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#vazgecBtn:hover { background:#F3F6FA; }
    )"));

    auto *lay = new QVBoxLayout(&pencere);
    lay->setContentsMargins(26, 22, 26, 20);
    lay->setSpacing(14);

    {
        auto *baslik = new QLabel(QString::fromUtf8("Hareketi düzelt"));
        baslik->setObjectName("duzeltBaslik");
        lay->addWidget(baslik);

        auto *alt = new QLabel(QString::fromUtf8(
            "Yanlış girilmiş miktarı düzeltiyorsun. Hareketin kendisi: %1")
            .arg(islemAdi));
        alt->setObjectName("duzeltAlt");
        alt->setWordWrap(true);
        lay->addWidget(alt);
    }

    {
        auto *kutu = new QWidget;
        kutu->setObjectName("eskiKutu");
        kutu->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kutu);
        kLay->setContentsMargins(14, 10, 14, 12);
        kLay->setSpacing(3);

        auto *et = new QLabel(QString::fromUtf8("GİRİLEN MİKTAR"));
        et->setObjectName("eskiEtiket");
        kLay->addWidget(et);

        auto *dg = new QLabel(eskiMiktar + " " + birim);
        dg->setObjectName("eskiDeger");
        kLay->addWidget(dg);

        lay->addWidget(kutu);
    }

    QLineEdit *yeni = nullptr;
    {
        auto *et = new QLabel(QString::fromUtf8("Doğru miktar ne olacak?"));
        et->setObjectName("yeniEtiket");
        lay->addWidget(et);

        yeni = new QLineEdit(eskiMiktar);
        yeni->setObjectName("yeniKutu");
        yeni->selectAll();
        lay->addWidget(yeni);
    }

    {
        auto *kural = new QLabel(QString::fromUtf8(
            "Eski satır SİLİNMİYOR. Defterde üç satır oluşacak: eski "
            "satır, onu kapatan ters kayıt ve bu miktarla yazılan yeni "
            "satır. Eldeki miktar yalnız yeni satır kadar etkilenecek."));
        kural->setObjectName("kuralKutu");
        kural->setWordWrap(true);
        lay->addWidget(kural);
    }

    QPushButton *onay = nullptr;
    {
        auto *bar = new QHBoxLayout;
        bar->addStretch();

        auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
        vazgec->setObjectName("vazgecBtn");
        vazgec->setCursor(Qt::PointingHandCursor);
        QObject::connect(vazgec, &QPushButton::clicked,
                         &pencere, &QDialog::reject);
        bar->addWidget(vazgec);

        onay = new QPushButton(QString::fromUtf8("Düzeltmeyi Yaz"));
        onay->setObjectName("onayBtn");
        onay->setCursor(Qt::PointingHandCursor);
        onay->setDefault(true);
        QObject::connect(onay, &QPushButton::clicked,
                         &pencere, &QDialog::accept);
        bar->addWidget(onay);

        lay->addLayout(bar);
    }

    // Boş miktarla düzeltme yazılamıyor: düğme kutuyu izliyor.
    auto tazele = [onay, yeni] {
        onay->setEnabled(!yeni->text().trimmed().isEmpty());
    };
    QObject::connect(yeni, &QLineEdit::textChanged, &pencere, tazele);
    tazele();

    yeni->setFocus();
    if (pencere.exec() != QDialog::Accepted) return {};
    return yeni->text().trimmed();
}

// miktarModuKutusu, eldeki miktar değiştirildiğinde NE YAPILACAĞINI sorar.
//
// NİÇİN SORULUYOR: aynı kutuya aynı şekilde yazılan iki sayı iki ayrı şey
// anlatabiliyor. "Yanlış yazmışım, 76 değil 30'du" ile "saydım, 30 çıktı"
// aynı değil: birincisi geçmişin düzeltilmesi, ikincisi bugünün kaydı.
// Sistem bunu tahmin edemiyor ve yanlış tahmin ya defteri kirletiyor ya
// gerçek bir sayımı yok sayıyordu.
QString miktarModuKutusu(QWidget *ebeveyn, const QString &eski,
                         const QString &yeni, const QString &birim)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(QString::fromUtf8("Eldeki miktar"));
    pencere.setMinimumWidth(520);
    pencere.setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }
        #modBaslik { color:#1A2332; font-size:17px; font-weight:800; }
        #modAlt    { color:#64748B; font-size:12px; }

        #modSerit {
            background:#F6F8FA; border:1px solid #E6EAEF;
            border-radius:10px; padding:12px 14px;
            color:#1A2332; font-size:14px; font-weight:700;
        }

        /* İki seçenek de BİRİNCİL görünüyor: biri doğru öteki yanlış
           değil, ikisi iki ayrı iş. Birini soluk yapmak kullanıcıyı
           yönlendirirdi. */
        QPushButton#modBtn {
            background:#FFFFFF; color:#1A2332;
            border:1px solid #D8DEE6; border-radius:10px;
            padding:12px 16px; font-size:13px; font-weight:700;
            text-align:left;
        }
        QPushButton#modBtn:hover {
            background:#EFF5FF; border:1px solid #2F6FED; color:#1E40AF;
        }
        #modNot { color:#64748B; font-size:11px; }

        QPushButton#modVazgec {
            background:transparent; color:#64748B; border:none;
            padding:8px 12px; font-size:12px; font-weight:700;
        }
        QPushButton#modVazgec:hover { color:#1A2332; }
    )"));

    auto *lay = new QVBoxLayout(&pencere);
    lay->setContentsMargins(24, 22, 24, 18);
    lay->setSpacing(10);

    auto *baslik = new QLabel(QString::fromUtf8("Eldeki miktar değişti"));
    baslik->setObjectName("modBaslik");
    lay->addWidget(baslik);

    auto *alt = new QLabel(QString::fromUtf8(
        "Bu değişiklik ne anlama geliyor?"));
    alt->setObjectName("modAlt");
    lay->addWidget(alt);

    auto *serit = new QLabel(
        eski + " " + birim + QString::fromUtf8("   →   ") + yeni + " " + birim);
    serit->setObjectName("modSerit");
    serit->setAttribute(Qt::WA_StyledBackground, true);
    serit->setAlignment(Qt::AlignCenter);
    lay->addWidget(serit);
    lay->addSpacing(4);

    QString secim;

    auto secenek = [&](const QString &yazi, const QString &not_,
                       const QString &deger) {
        auto *b = new QPushButton(yazi);
        b->setObjectName("modBtn");
        b->setCursor(Qt::PointingHandCursor);
        QObject::connect(b, &QPushButton::clicked, &pencere,
                         [&pencere, &secim, deger] {
            secim = deger;
            pencere.accept();
        });
        lay->addWidget(b);

        auto *n = new QLabel(not_);
        n->setObjectName("modNot");
        n->setWordWrap(true);
        lay->addWidget(n);
        lay->addSpacing(6);
    };

    secenek(QString::fromUtf8("Önceki Girişi Düzelt"),
            QString::fromUtf8(
                "Yanlış yazmışım. Son girişin miktarı düzeltilir, hareket "
                "geçmişine yeni satır eklenmez."),
            "correct");

    secenek(QString::fromUtf8("Yeni Sayım Gir"),
            QString::fromUtf8(
                "Saydım, bu kadar çıktı. Aradaki fark hareket geçmişine "
                "Sayım Farkı olarak yazılır; geçmiş satırlar değişmez."),
            "count");

    auto *altSatir = new QHBoxLayout;
    altSatir->addStretch();
    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("modVazgec");
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, &pencere, &QDialog::reject);
    altSatir->addWidget(vazgec);
    lay->addLayout(altSatir);

    pencere.exec();
    return secim;
}

// metinKutusu, tek satırlık bir ad sorar.
//
// Qt'nin hazır QInputDialog'u işletim sisteminin kendi görünümünü kullanıyor:
// gri bant, sistem yazı tipi, kare köşeler. Uygulamanın geri kalanı bambaşka
// göründüğü için o kutu ekranın ortasında yamalı duruyordu.
QString metinKutusu(QWidget *ebeveyn, const QString &baslik,
                    const QString &aciklama, const QString &etiket,
                    const QString &yerTutucu, const QString &onayYazi)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(baslik);
    pencere.setMinimumWidth(440);
    pencere.setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }
        #mkBaslik { color:#1A2332; font-size:17px; font-weight:800; }
        #mkAlt    { color:#64748B; font-size:12px; }
        #mkEtiket { color:#334155; font-size:12px; font-weight:700; }
        QLineEdit#mkKutu {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:9px; padding:10px 12px;
            color:#1A2332; font-size:15px; font-weight:600;
        }
        QLineEdit#mkKutu:focus { border:1px solid #2F6FED; }
        QPushButton#onayBtn {
            background:#2F6FED; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#onayBtn:hover { background:#2a63d4; }
        QPushButton#onayBtn:disabled { background:#A9C2F5; }
        QPushButton#vazgecBtn {
            background:#FFFFFF; color:#475569;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#vazgecBtn:hover { background:#F3F6FA; }
    )"));

    auto *lay = new QVBoxLayout(&pencere);
    lay->setContentsMargins(26, 22, 26, 20);
    lay->setSpacing(13);

    auto *bas = new QLabel(baslik);
    bas->setObjectName("mkBaslik");
    lay->addWidget(bas);

    if (!aciklama.isEmpty()) {
        auto *alt = new QLabel(aciklama);
        alt->setObjectName("mkAlt");
        alt->setWordWrap(true);
        lay->addWidget(alt);
    }

    auto *et = new QLabel(etiket);
    et->setObjectName("mkEtiket");
    lay->addWidget(et);

    auto *kutu = new QLineEdit;
    kutu->setObjectName("mkKutu");
    kutu->setPlaceholderText(yerTutucu);
    lay->addWidget(kutu);

    auto *bar = new QHBoxLayout;
    bar->addStretch();

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("vazgecBtn");
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, &pencere, &QDialog::reject);
    bar->addWidget(vazgec);

    auto *onay = new QPushButton(onayYazi);
    onay->setObjectName("onayBtn");
    onay->setCursor(Qt::PointingHandCursor);
    onay->setDefault(true);
    QObject::connect(onay, &QPushButton::clicked, &pencere, &QDialog::accept);
    bar->addWidget(onay);

    lay->addLayout(bar);

    // Boş adla kayıt açılamıyor: düğme kutuyu izliyor.
    auto tazele = [onay, kutu] {
        onay->setEnabled(!kutu->text().trimmed().isEmpty());
    };
    QObject::connect(kutu, &QLineEdit::textChanged, &pencere, tazele);
    QObject::connect(kutu, &QLineEdit::returnPressed, &pencere, [onay] {
        if (onay->isEnabled()) onay->click();
    });
    tazele();

    kutu->setFocus();
    if (pencere.exec() != QDialog::Accepted) return {};
    return kutu->text().trimmed();
}
