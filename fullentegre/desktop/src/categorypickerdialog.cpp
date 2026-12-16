// ROL:     DRIVING ADAPTER
//          Kategori seçme penceresinin uygulaması.
// KALIP:   -

#include "categorypickerdialog.h"

#include "apiclient.h"
#include "smartcategorybrowser.h"

#include <QHBoxLayout>
#include <QLabel>
#include <QPointer>
#include <QPushButton>
#include <QVBoxLayout>

CategoryPickerDialog::CategoryPickerDialog(ApiClient *api,
                                           const QString &sellerId,
                                           QWidget *parent)
    : QDialog(parent), m_api(api), m_sellerId(sellerId)
{
    araYuzuKur();
    seviyeyiYukle(QString());
}

void CategoryPickerDialog::araYuzuKur()
{
    setWindowTitle(QString::fromUtf8("Kategori seç"));
    setModal(true);
    resize(760, 560);
    setStyleSheet(QStringLiteral(R"(
        QDialog { background:#F5F7FA; }
        #secUyari { color:#B45309; font-size:12px; font-weight:700; }
        QPushButton#secVazgec {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:8px;
            padding:9px 18px; font-size:13px; font-weight:600;
        }
        QPushButton#secOnay {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:8px; padding:9px 22px;
            font-size:13px; font-weight:800;
        }
        QPushButton#secOnay:hover { background:#0284C7; }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(20, 18, 20, 16);
    kok->setSpacing(10);

    m_gorunum = new SmartCategoryBrowser;
    connect(m_gorunum, &SmartCategoryBrowser::seviyeIstendi,
            this, &CategoryPickerDialog::seviyeyiYukle);
    connect(m_gorunum, &SmartCategoryBrowser::aramaIstendi,
            this, &CategoryPickerDialog::ara);
    // UÇ KATEGORİDE ÇİFT TIKLAMA doğrudan seçiyor: kullanıcı aradığını
    // bulduğunda alt sıradaki düğmeye uzanmak zorunda kalmıyor.
    connect(m_gorunum, &SmartCategoryBrowser::ucSecildi,
            this, [this](const QJsonObject &kategori) {
        m_secilen = kategori;
        accept();
    });
    kok->addWidget(m_gorunum, 1);

    auto *altSira = new QHBoxLayout;
    altSira->setSpacing(10);

    m_uyari = new QLabel;
    m_uyari->setObjectName("secUyari");
    m_uyari->setWordWrap(true);
    m_uyari->hide();
    altSira->addWidget(m_uyari, 1);

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("secVazgec");
    vazgec->setCursor(Qt::PointingHandCursor);
    connect(vazgec, &QPushButton::clicked, this, &QDialog::reject);
    altSira->addWidget(vazgec);

    m_secBtn = new QPushButton(QString::fromUtf8("Bu Kategoriyi Seç"));
    m_secBtn->setObjectName("secOnay");
    m_secBtn->setCursor(Qt::PointingHandCursor);
    m_secBtn->setDefault(true);
    connect(m_secBtn, &QPushButton::clicked, this, [this] {
        if (secimiDene()) accept();
    });
    altSira->addWidget(m_secBtn);

    kok->addLayout(altSira);
}

bool CategoryPickerDialog::secimiDene()
{
    const QJsonObject satir = m_gorunum->secilenSatir();
    if (satir.isEmpty()) {
        m_uyari->setText(QString::fromUtf8("Önce listeden bir kategori seç."));
        m_uyari->show();
        return false;
    }

    // ÜST KATEGORİ SEÇİLEMİYOR ve SEBEBİ YAZILIYOR (ADR-0044 §6).
    //
    // Sunucu da reddediyor; ama kullanıcıyı formu doldurduktan sonra
    // hata mesajına düşürmek yerine burada söylemek gerekiyor.
    if (!satir["leaf"].toBool()) {
        m_uyari->setText(QString::fromUtf8(
            "\"%1\" bir üst kategori. Ürün yalnız en alt kategoriye "
            "bağlanabiliyor — satıra çift tıklayıp alt kategorilere in.")
            .arg(satir["name"].toString()));
        m_uyari->show();
        return false;
    }

    m_uyari->hide();
    m_secilen = satir;
    return true;
}

void CategoryPickerDialog::seviyeyiYukle(const QString &ustKimlik)
{
    m_bulunulanUst = ustKimlik;
    m_uyari->hide();
    m_api->listCatalogCategoryTree(m_sellerId, ustKimlik, QString(),
        [this, kendim = QPointer<CategoryPickerDialog>(this)]
        (bool ok, QJsonObject data, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_gorunum->hataGoster(hata.isEmpty()
                ? QString::fromUtf8("Kategori kaynağına ulaşılamıyor. "
                                    "Kategori seçilemiyor.")
                : hata);
            return;
        }
        m_gorunum->seviyeyiCiz(data);
    });
}

void CategoryPickerDialog::ara(const QString &metin)
{
    if (metin.isEmpty()) {
        seviyeyiYukle(m_bulunulanUst);
        return;
    }
    if (metin.size() < 2) return;

    m_api->searchCatalogCategoryTree(m_sellerId, metin, QString(),
        [this, kendim = QPointer<CategoryPickerDialog>(this)]
        (bool ok, QJsonObject data, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_gorunum->hataGoster(hata.isEmpty()
                ? QString::fromUtf8("Arama yapılamadı.") : hata);
            return;
        }
        m_gorunum->aramaSonucuCiz(data);
    });
}
