// ROL:     DRIVING ADAPTER
//          Kategori kaynağı seçim penceresinin uygulaması.
// KALIP:   -

#include "categorysourcedialog.h"

#include <QButtonGroup>
#include <QHBoxLayout>
#include <QJsonArray>
#include <QLabel>
#include <QPushButton>
#include <QRadioButton>
#include <QStyle>
#include <QVBoxLayout>

namespace {

// kModRolu, düğmenin hangi modu temsil ettiğini taşıyan property adı.
constexpr const char *kModRolu = "kategoriKaynagiModu";

} // namespace

CategorySourceDialog::CategorySourceDialog(const QJsonObject &ayar,
                                           QWidget *parent)
    : QDialog(parent)
{
    m_acilistaki = ayar["mode"].toString();
    araYuzuKur(ayar);
}

void CategorySourceDialog::araYuzuKur(const QJsonObject &ayar)
{
    setWindowTitle(QString::fromUtf8("Kategori Ayarları"));
    setModal(true);
    setMinimumWidth(520);
    setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }

        #ayarBaslik { color:#0F172A; font-size:16px; font-weight:800; }
        #ayarAlt    { color:#64748B; font-size:12px; }

        #secenekKarti {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:12px;
        }
        #secenekKartiSecili {
            background:#F0F9FF; border:2px solid #0EA5E9;
            border-radius:12px;
        }
        QRadioButton { color:#0F172A; font-size:14px; font-weight:800;
                       spacing:9px; }
        #secenekAciklama { color:#475569; font-size:12px; }

        QPushButton#ayarVazgec {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#ayarVazgec:hover { background:#E2E8F0; }
        QPushButton#ayarKaydet {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:8px; padding:9px 24px;
            font-size:13px; font-weight:800;
        }
        QPushButton#ayarKaydet:hover { background:#0284C7; }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(26, 24, 26, 20);
    kok->setSpacing(12);

    auto *baslik = new QLabel(QString::fromUtf8("Kategoriler nereden gelsin?"));
    baslik->setObjectName("ayarBaslik");
    kok->addWidget(baslik);

    auto *alt = new QLabel(QString::fromUtf8(
        "Tek kaynak açık olur. Değiştirdiğinde var olan ürünlerin diğer "
        "kaynaktaki kategorisi silinmiyor; geri döndüğünde yerinde "
        "duruyor."));
    alt->setObjectName("ayarAlt");
    alt->setWordWrap(true);
    kok->addWidget(alt);
    kok->addSpacing(4);

    // TEK SEÇİM: QButtonGroup düğmeleri birbirine bağlıyor. Kartlar ayrı
    // ebeveynlerde durduğu için Qt'nin kendiliğinden kurduğu teklik
    // yetmiyor.
    auto *grup = new QButtonGroup(this);
    grup->setExclusive(true);

    for (const auto &v : ayar["options"].toArray()) {
        const QJsonObject o = v.toObject();
        const QString mod = o["mode"].toString();
        const bool secili = mod == m_acilistaki;

        auto *kart = new QWidget;
        kart->setObjectName(secili ? "secenekKartiSecili" : "secenekKarti");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(16, 14, 16, 14);
        kLay->setSpacing(6);

        auto *dugme = new QRadioButton(o["title"].toString());
        dugme->setObjectName("kaynakSecenek_" + mod);
        dugme->setProperty(kModRolu, mod);
        dugme->setChecked(secili);
        dugme->setCursor(Qt::PointingHandCursor);
        grup->addButton(dugme);
        m_secenekler.append(dugme);
        kLay->addWidget(dugme);

        // AÇIKLAMA CÜMLESİ SUNUCUDAN: kullanıcı iki kaynağın farkını
        // ancak burada okuyor, başlıklar ikisi de "FullEntegre ..." diye
        // başlıyor ve tek başına ayırt etmiyor.
        auto *aciklama = new QLabel(o["description"].toString());
        aciklama->setObjectName("secenekAciklama");
        aciklama->setWordWrap(true);
        // Yazı radyo düğmesinin METNİYLE HİZALI: işaretleme kutusunun
        // altına kaymış açıklama ikinci bir seçenek gibi duruyor.
        aciklama->setContentsMargins(26, 0, 0, 0);
        kLay->addWidget(aciklama);

        // Kartın seçili görünümü işaretlemeyle birlikte değişiyor.
        connect(dugme, &QRadioButton::toggled, kart, [kart](bool acik) {
            kart->setObjectName(acik ? "secenekKartiSecili" : "secenekKarti");
            // Qt stil sayfasını nesne adı değişince kendiliğinden
            // yenilemiyor; zorlanması gerekiyor.
            kart->style()->unpolish(kart);
            kart->style()->polish(kart);
        });

        kok->addWidget(kart);
    }

    kok->addSpacing(6);

    auto *altSira = new QHBoxLayout;
    altSira->addStretch();

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("ayarVazgec");
    vazgec->setCursor(Qt::PointingHandCursor);
    connect(vazgec, &QPushButton::clicked, this, &QDialog::reject);
    altSira->addWidget(vazgec);

    auto *kaydet = new QPushButton(QString::fromUtf8("Kaydet"));
    kaydet->setObjectName("ayarKaydet");
    kaydet->setCursor(Qt::PointingHandCursor);
    kaydet->setDefault(true);
    connect(kaydet, &QPushButton::clicked, this, &QDialog::accept);
    altSira->addWidget(kaydet);

    kok->addLayout(altSira);
}

QString CategorySourceDialog::secilenMod() const
{
    for (auto *d : m_secenekler) {
        if (d->isChecked()) return d->property(kModRolu).toString();
    }
    // SEÇENEK GELMEDİYSE açılıştaki mod döner: boş dize sunucuya
    // gönderilip "geçersiz kaynak" hatası almaktan iyi.
    return m_acilistaki;
}
