// ROL:     DRIVING ADAPTER
//          "Üretim sonucu temsilî miktar" penceresi. Başlık
//          representativeusedialog.h içinde.
// KALIP:   -

#include "representativeusedialog.h"

#include <QDate>
#include <QDialog>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QLabel>
#include <QPushButton>
#include <QTableWidget>
#include <QVBoxLayout>

namespace {

const char *kPencereStili = R"(
    QDialog { background:#F6F8FA; }

    #ustSerit { background:#FFFFFF; border-bottom:1px solid #E6EAEF; }
    #ustEtiket {
        color:#94A3B8; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #ustAd { color:#1A2332; font-size:20px; font-weight:800; }
    #ustEldeki {
        color:#1A2332; background:#F1F5F9; border:1px solid #E6EAEF;
        border-radius:10px; padding:8px 16px;
        font-size:15px; font-weight:800; }

    #uyariSerit {
        color:#1E40AF; background:#EFF6FF; border:1px solid #BFDBFE;
        border-radius:10px; padding:10px 14px; font-size:12px;
    }


    #bolumBaslik {
        color:#0F766E; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #alanBos { color:#A3AEBE; font-size:12px; font-style:italic; }

    QTableWidget#temsiliTablo {
        background:#FFFFFF; border:1px solid #E6EAEF; border-radius:10px;
        gridline-color:transparent; font-size:13px;
        alternate-background-color:#FAFBFD;
        selection-background-color:#F1F6FF; selection-color:#1A2332;
    }
    QTableWidget#temsiliTablo::item {
        padding:6px 10px; border-bottom:1px solid #EEF2F7; color:#1A2332;
    }
    QTableWidget#temsiliTablo QHeaderView::section {
        background:#F6F8FA; color:#64748B;
        border:none; border-bottom:1px solid #E6EAEF;
        padding:10px 10px; font-size:11px; font-weight:800;
    }

    #altSerit { background:#FFFFFF; border-top:1px solid #E6EAEF; }
    QPushButton#kapatBtn {
        background:#2F6FED; color:#FFFFFF; border:none;
        border-radius:9px; padding:9px 24px;
        font-size:13px; font-weight:700;
    }
    QPushButton#kapatBtn:hover { background:#2a63d4; }
)";

// kisaSayi, sunucunun altı ondalıklı sayısını okunur hâle getiriyor.
QString kisaSayi(const QString &ham, int azamiBasamak = 2)
{
    const QString s = ham.trimmed();
    if (s.isEmpty()) return QString();
    bool oldu = false;
    const double d = s.toDouble(&oldu);
    if (!oldu) return s;
    QString out = QString::number(d, 'f', azamiBasamak);
    if (out.contains('.')) {
        while (out.endsWith('0')) out.chop(1);
        if (out.endsWith('.')) out.chop(1);
    }
    return out;
}

} // namespace

void temsiliMiktariGoster(QWidget *ebeveyn, const QString &kalemAdi,
                          const QJsonObject &veri)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(QString::fromUtf8("Üretim Sonucu Temsilî Miktar"));
    pencere.setStyleSheet(QString::fromUtf8(kPencereStili));
    pencere.setMinimumWidth(1180);
    pencere.setMinimumHeight(760);

    const QString birim = veri["unit_name"].toString();

    auto *ana = new QVBoxLayout(&pencere);
    ana->setContentsMargins(0, 0, 0, 0);
    ana->setSpacing(0);

    // ── Üst şerit ──
    {
        auto *serit = new QWidget;
        serit->setObjectName("ustSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *lay = new QVBoxLayout(serit);
        lay->setContentsMargins(24, 18, 24, 18);
        lay->setSpacing(3);

        auto *e = new QLabel(QString::fromUtf8("ÜRETİM SONUCU TEMSİLÎ MİKTAR"));
        e->setObjectName("ustEtiket");
        lay->addWidget(e);

        // BAŞLIK SATIRI: kalem adı solda, ELDEKİ MİKTAR sağda.
        //
        // Üç ayrı sayı kutusu vardı ve ikisi aşağıdaki tablonun son
        // kolonunda zaten yazıyordu; aynı sayıyı iki yerde göstermek
        // "hangisi doğru" sorusunu doğuruyordu. Geriye tabloda
        // olmayan tek sayı kaldı: bugünkü gerçek stok.
        auto *satir = new QHBoxLayout;
        satir->setSpacing(16);

        auto *ad = new QLabel(kalemAdi);
        ad->setObjectName("ustAd");
        ad->setWordWrap(true);
        satir->addWidget(ad, 1);

        auto *eldeki = new QLabel(QString::fromUtf8("Eldeki miktar:  ") +
            kisaSayi(veri["on_hand"].toString()) + " " + birim);
        eldeki->setObjectName("ustEldeki");
        eldeki->setToolTip(QString::fromUtf8(
            "Defterdeki gerçek stok: giriş, çıkış ve siparişlerin "
            "toplamı."));
        satir->addWidget(eldeki, 0, Qt::AlignVCenter);

        lay->addLayout(satir);

        ana->addWidget(serit);
    }

    auto *govde = new QVBoxLayout;
    govde->setContentsMargins(24, 18, 24, 18);
    govde->setSpacing(14);

    // Pencerenin ne OLMADIĞINI en başta söylüyor.
    {
        auto *s = new QLabel(QString::fromUtf8(
            "Kalemlerin stoğu SİPARİŞ GELDİKÇE düşer. Bu kalem başka bir "
            "kalemin üretim reçetesindeyse, o kalemden üretim yapıldığında "
            "bu kalemin stoğu DÜŞMEZ — çünkü üretim her zaman olmuyor; mal "
            "çoğu zaman sipariş geldikçe hazırlanıyor ve o anda tükeniyor.\n\n"
            "Aşağıdaki tablo yalnız gösterim: hiçbir sayı deftere yazılmadı."));
        s->setObjectName("uyariSerit");
        s->setWordWrap(true);
        govde->addWidget(s);
    }

    // ── Liste ──
    {
        auto *b = new QLabel(QString::fromUtf8(
            "BU KALEMİ TÜKETEN ÜRETİMLER"));
        b->setObjectName("bolumBaslik");
        govde->addWidget(b);

        const QJsonArray satirlar = veri["rows"].toArray();
        // TABLO BOŞKEN DE ÇİZİLİYOR: kolon başlıkları hangi bilginin
        // nerede duracağını söylüyor. Tablonun hiç olmaması "burada ne
        // olacaktı" sorusunu cevapsız bırakıyordu.
        if (satirlar.isEmpty()) {
            auto *bos = new QLabel(QString::fromUtf8(
                "Bu kalem hiçbir üretim reçetesinde kullanılmamış — "
                "üretimlerde temsilen giden miktar sıfır."));
            bos->setObjectName("alanBos");
            bos->setWordWrap(true);
            govde->addWidget(bos);
        }
        {
            auto *t = new QTableWidget(0, 6);
            t->setObjectName("temsiliTablo");
            t->setHorizontalHeaderLabels({
                QString::fromUtf8("Üretilen kalem"),
                QString::fromUtf8("Stok kodu"),
                QString::fromUtf8("Tarih"),
                QString::fromUtf8("Üretilen"),
                QString::fromUtf8("Bu kalemden giden"),
                QString::fromUtf8("Sonrasında temsilî kalan"),
            });
            t->verticalHeader()->setVisible(false);
            t->setShowGrid(false);
            t->setAlternatingRowColors(true);
            t->setSelectionBehavior(QAbstractItemView::SelectRows);
            t->setEditTriggers(QAbstractItemView::NoEditTriggers);
            t->horizontalHeader()->setDefaultAlignment(Qt::AlignCenter);
            t->horizontalHeader()->setMinimumSectionSize(120);

            // TEMSİLÎ KALAN SATIR SATIR: liste yeniden eskiye sıralı,
            // bu yüzden bugünkü kalandan geriye doğru yürünüyor. Bir
            // satırın değeri "o üretimden sonra elde kalan" oluyor.
            bool oldu = false;
            double kalan = veri["remaining"].toString().toDouble(&oldu);
            if (!oldu) kalan = 0;

            for (const auto &v : satirlar) {
                const auto r = v.toObject();
                const int row = t->rowCount();
                t->insertRow(row);

                auto koy = [t, row](int k, const QString &metin,
                                    Qt::Alignment hiza) {
                    auto *h = new QTableWidgetItem(metin);
                    h->setFlags(h->flags() & ~Qt::ItemIsEditable);
                    h->setTextAlignment(hiza | Qt::AlignVCenter);
                    t->setItem(row, k, h);
                    return h;
                };

                koy(0, r["parent_item_name"].toString(), Qt::AlignLeft);
                koy(1, r["parent_stock_code"].toString(), Qt::AlignCenter);

                const QDate tarih = QDate::fromString(
                    r["date"].toString().left(10), Qt::ISODate);
                koy(2, tarih.isValid() ? tarih.toString("dd.MM.yyyy")
                                       : r["date"].toString(),
                    Qt::AlignCenter);
                koy(3, kisaSayi(r["produced_quantity"].toString()),
                    Qt::AlignCenter);
                koy(4, kisaSayi(r["quantity"].toString(), 4) + " " +
                           r["unit_name"].toString(), Qt::AlignCenter);

                // Geri alınan üretim tüketmedi: kalanı değiştirmiyor.
                const QString kalanMetin =
                    QString::number(kalan, 'f', 4);
                koy(5, kisaSayi(kalanMetin) + " " + birim, Qt::AlignCenter);
                if (!r["reversed"].toBool()) {
                    kalan += r["quantity"].toString().toDouble();
                }

                // Geri alınmış üretim toplamda YOK; satır soluk duruyor ki
                // kullanıcı neyin neden sayılmadığını görsün.
                if (r["reversed"].toBool()) {
                    for (int k = 0; k < t->columnCount(); ++k) {
                        if (auto *h = t->item(row, k)) {
                            h->setForeground(QColor("#94A3B8"));
                        }
                    }
                    if (auto *h = t->item(row, 0)) {
                        h->setText(h->text() +
                                   QString::fromUtf8("  (geri alındı)"));
                        h->setToolTip(QString::fromUtf8(
                            "Bu üretim geri alındı; toplama girmiyor."));
                    }
                }
            }

            t->horizontalHeader()->setSectionResizeMode(
                QHeaderView::ResizeToContents);
            t->horizontalHeader()->setSectionResizeMode(0, QHeaderView::Stretch);
            t->setMinimumHeight(140);
            govde->addWidget(t, 1);
        }
    }

    govde->addStretch();
    ana->addLayout(govde, 1);

    // ── Alt şerit ──
    {
        auto *serit = new QWidget;
        serit->setObjectName("altSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *lay = new QHBoxLayout(serit);
        lay->setContentsMargins(24, 14, 24, 14);
        lay->addStretch();
        auto *kapat = new QPushButton(QString::fromUtf8("Kapat"));
        kapat->setObjectName("kapatBtn");
        kapat->setCursor(Qt::PointingHandCursor);
        QObject::connect(kapat, &QPushButton::clicked,
                         &pencere, &QDialog::accept);
        lay->addWidget(kapat);
        ana->addWidget(serit);
    }

    pencere.exec();
}
