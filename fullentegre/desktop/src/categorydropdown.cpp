// ROL:     DRIVING ADAPTER
//          Kategori seçme açılır paneli (change 19).
// KALIP:   -

#include "categorydropdown.h"

#include <QHBoxLayout>
#include <QLabel>
#include <QLineEdit>
#include <QListWidget>
#include <QPointer>
#include <QPushButton>
#include <QTimer>
#include <QVBoxLayout>

#include "apiclient.h"

namespace {

// kEnAzArama, aramanın başladığı harf sayısı. Tek harf bütün ağacı
// getiriyor ve liste kullanılamaz oluyor.
constexpr int kEnAzArama = 2;

} // namespace

CategoryDropdown::CategoryDropdown(ApiClient *api, QWidget *parent)
    : QFrame(parent, Qt::Popup), m_api(api)
{
    setObjectName("katPanel");
    setAttribute(Qt::WA_StyledBackground, true);
    setStyleSheet(QStringLiteral(R"(
        #katPanel {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:10px;
        }
        #katArama {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:8px;
            padding:9px 12px; font-size:14px;
        }
        #katArama:focus { border:1px solid #2F6FED; }
        #katBaslik {
            color:#64748B; font-size:12px; font-weight:800;
            letter-spacing:0.4px;
        }
        #katGeri {
            border:none; background:transparent; color:#2F6FED;
            font-size:12px; font-weight:700; padding:0px;
        }
        #katGeri:hover { background:transparent; color:#1D4ED8; }
        QListWidget {
            border:none; background:#FFFFFF; outline:none;
            font-size:14px; color:#0F172A;
        }
        /* SATIRIN İÇ BOŞLUĞU KUTUDA DEĞİL, SATIR WIDGET'INDA.
           Satıra setItemWidget ile kendi widget'ımız konuyor; stil
           sayfasındaki padding o widget'a kalan yeri kırpıyor. Dokuz
           piksel üstten dokuz piksel alttan, üstüne genel temanın bir
           piksellik alt kenarlığı: yirmi altı piksellik satırda
           widget'a yedi piksel kalıyor ve YAZI HİÇ GÖRÜNMÜYORDU.
           Boşluk artık satırın kendi yerleşim kenarlarında. */
        QListWidget::item {
            padding:0px; border:none; border-radius:8px;
        }
        QListWidget::item:hover { background:#F1F5F9; color:#0F172A; }
        QListWidget::item:selected { background:#E8F0FE; color:#0F172A; }
        #katOk { color:#94A3B8; font-size:15px; font-weight:700; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(10, 10, 10, 10);
    lay->setSpacing(8);

    m_arama = new QLineEdit;
    m_arama->setObjectName("katArama");
    m_arama->setPlaceholderText(QString::fromUtf8("Kategori ara..."));
    m_arama->setClearButtonEnabled(true);
    lay->addWidget(m_arama);

    auto *ustSatir = new QHBoxLayout;
    ustSatir->setContentsMargins(2, 0, 2, 0);
    ustSatir->setSpacing(8);

    // GERİ TUŞU ÜSTTE: içine inilen seviyeden çıkmanın tek yolu.
    // Gizli başlıyor; kökteyken çıkacak yer yok.
    m_geri = new QPushButton(QString::fromUtf8("←  Geri"));
    m_geri->setObjectName("katGeri");
    m_geri->setCursor(Qt::PointingHandCursor);
    m_geri->hide();
    ustSatir->addWidget(m_geri);

    m_baslik = new QLabel;
    m_baslik->setObjectName("katBaslik");
    ustSatir->addWidget(m_baslik, 1);
    lay->addLayout(ustSatir);

    m_liste = new QListWidget;
    m_liste->setFrameShape(QFrame::NoFrame);
    m_liste->setMinimumHeight(360);
    m_liste->setVerticalScrollMode(QAbstractItemView::ScrollPerPixel);
    lay->addWidget(m_liste);

    m_aramaZaman = new QTimer(this);
    m_aramaZaman->setSingleShot(true);
    m_aramaZaman->setInterval(250);

    connect(m_aramaZaman, &QTimer::timeout, this,
            &CategoryDropdown::aramayiCalistir);
    connect(m_arama, &QLineEdit::textEdited, this,
            [this](const QString &) { m_aramaZaman->start(); });
    connect(m_liste, &QListWidget::currentRowChanged, this,
            [](int) { /* seçim yalnız tıklamayla işliyor */ });
    connect(m_liste, &QListWidget::itemClicked, this,
            [this](QListWidgetItem *it) {
        satiraTiklandi(m_liste->row(it));
    });
    connect(m_geri, &QPushButton::clicked, this,
            &CategoryDropdown::geriGit);
}

void CategoryDropdown::ac(QWidget *capa, const QString &sellerId,
                          const QString &baslik,
                          const QString &marketplace)
{
    m_sellerId = sellerId;
    m_kaynakAdi = baslik;
    m_pazaryeri = marketplace;
    m_yol.clear();
    m_aramaKipi = false;
    m_arama->clear();

    if (capa) {
        // PANEL KUTUNUN ALTINDA AÇILIYOR ve kutu kadar geniş: kullanıcı
        // tıkladığı yerin altında arıyor.
        const QPoint sol = capa->mapToGlobal(QPoint(0, capa->height() + 4));
        setFixedWidth(qMax(capa->width(), 420));
        move(sol);
    }
    // POPUP PENCERESİ YENİDEN GÖSTERİLİYOR.
    //
    // Qt bir Qt::Popup kapandığında fare yakalamasını bırakıyor ama
    // pencere "gizli" olarak duruyor. İkinci açılışta yalnız show()
    // çağırmak yetmiyordu: pencere gösteriliyor, fare yakalaması
    // kurulmadığı için ilk tıklamada kapanıyor ve kullanıcı paneli bir
    // daha hiç göremiyordu. raise + activateWindow yakalamayı yeniden
    // kuruyor.
    show();
    raise();
    activateWindow();
    m_arama->setFocus();
    seviyeyiYukle(QString());
}

void CategoryDropdown::basligiTazele()
{
    if (m_aramaKipi) {
        m_geri->hide();
        m_baslik->setText(QString::fromUtf8("ARAMA SONUÇLARI"));
        return;
    }
    if (m_yol.isEmpty()) {
        m_geri->hide();
        m_baslik->setText(m_kaynakAdi.toUpper());
        return;
    }
    m_geri->show();
    m_baslik->setText(m_yol.last()["name"].toString());
}

void CategoryDropdown::seviyeyiYukle(const QString &ustKimlik)
{
    if (!m_api || m_sellerId.isEmpty()) return;
    m_api->listCatalogCategoryTree(m_sellerId, ustKimlik, m_pazaryeri,
        [this, kendim = QPointer<CategoryDropdown>(this)]
        (bool ok, QJsonObject veri, QString) {
        if (!kendim || !ok) return;
        seviyeyiCiz(veri["categories"].toArray());
    });
}

void CategoryDropdown::seviyeyiCiz(const QJsonArray &kategoriler)
{
    m_liste->clear();
    m_satirlar.clear();

    for (const auto &v : kategoriler) {
        const QJsonObject k = v.toObject();
        m_satirlar.append(k);

        auto *item = new QListWidgetItem(m_liste);
        auto *satir = new QWidget;
        // İÇ BOŞLUK BURADA: stil sayfasındaki padding satır widget'ını
        // kırptığı için boşluk widget'ın kendi kenarlarında duruyor.
        auto *sLay = new QHBoxLayout(satir);
        sLay->setContentsMargins(12, 8, 12, 8);
        sLay->setSpacing(8);

        auto *ad = new QLabel(m_aramaKipi && !k["path"].toString().isEmpty()
                                  ? k["path"].toString()
                                  : k["name"].toString());
        ad->setStyleSheet(QStringLiteral("font-size:14px; color:#0F172A;"));
        sLay->addWidget(ad, 1);

        // ALT KATEGORİSİ OLAN SATIRDA OK: tıklanınca içine iniliyor.
        // Uç kategoride ok yok, çünkü orada tıklamak SEÇİYOR.
        if (!m_aramaKipi && k["child_count"].toInt() > 0) {
            auto *ok = new QLabel(QString::fromUtf8("›"));
            ok->setObjectName("katOk");
            sLay->addWidget(ok);
        }

        // SATIRIN YÜKSEKLİĞİ WIDGET'IN İSTEDİĞİ KADAR, en az otuz
        // altı piksel. Kısa kalırsa yazı kırpılıyor.
        QSize olcu = satir->sizeHint();
        olcu.setHeight(qMax(olcu.height(), 36));
        item->setSizeHint(olcu);
        m_liste->setItemWidget(item, satir);
    }

    basligiTazele();
}

void CategoryDropdown::satiraTiklandi(int satir)
{
    if (satir < 0 || satir >= m_satirlar.size()) return;
    const QJsonObject k = m_satirlar.at(satir);

    // ARAMA SONUCU HER ZAMAN SEÇİYOR: arayan kişi aradığı kategoriyi
    // bulmuş demektir, içine inmek istemiyor.
    if (!m_aramaKipi && k["child_count"].toInt() > 0) {
        m_yol.append(k);
        seviyeyiYukle(k["external_id"].toString());
        return;
    }

    emit secildi(k);
    hide();
}

void CategoryDropdown::geriGit()
{
    if (m_yol.isEmpty()) return;
    m_yol.removeLast();
    seviyeyiYukle(m_yol.isEmpty() ? QString()
                                  : m_yol.last()["external_id"].toString());
}

void CategoryDropdown::aramayiCalistir()
{
    const QString sorgu = m_arama->text().trimmed();
    if (sorgu.size() < kEnAzArama) {
        // ARAMA BOŞALINCA AĞACA DÖNÜLÜYOR: kullanıcı aramayı silip
        // gezinmeye devam edebilsin.
        m_aramaKipi = false;
        seviyeyiYukle(m_yol.isEmpty()
                          ? QString()
                          : m_yol.last()["external_id"].toString());
        return;
    }
    if (!m_api || m_sellerId.isEmpty()) return;

    m_api->searchCatalogCategoryTree(m_sellerId, sorgu, m_pazaryeri,
        [this, kendim = QPointer<CategoryDropdown>(this)]
        (bool ok, QJsonObject veri, QString) {
        if (!kendim || !ok) return;
        aramaSonucunuCiz(veri["categories"].toArray());
    });
}

void CategoryDropdown::aramaSonucunuCiz(const QJsonArray &kategoriler)
{
    m_aramaKipi = true;
    seviyeyiCiz(kategoriler);
}
