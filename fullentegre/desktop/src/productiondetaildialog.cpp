// ROL:     DRIVING ADAPTER
//          Üretim kaydı detayı penceresi. Başlık productiondetaildialog.h
//          içinde.
// KALIP:   -

#include "productiondetaildialog.h"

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

// kPencereStili, pencerenin bütün görünüm kuralları, tek çağrıda.
const char *kPencereStili = R"(
    QDialog { background:#F6F8FA; }

    #ustSerit { background:#FFFFFF; border-bottom:1px solid #E6EAEF; }
    #islemEtiket {
        color:#94A3B8; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #islemAdi  { color:#1A2332; font-size:22px; font-weight:800; }
    #islemAlt  { color:#64748B; font-size:12px; }

    #miktarRozet {
        color:#15803D; background:#ECFDF5; border:1px solid #A7F3D0;
        border-radius:10px; padding:8px 14px;
        font-size:15px; font-weight:800;
    }

    #temsiliSerit {
        color:#1E40AF; background:#EFF6FF; border:1px solid #BFDBFE;
        border-radius:10px; padding:10px 14px; font-size:12px;
    }

    #bolumKart {
        background:#FFFFFF; border:1px solid #E6EAEF; border-radius:14px;
    }
    #bolumBaslik {
        color:#0F766E; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #bolumNot { color:#64748B; font-size:11px; }
    #alanBos  { color:#A3AEBE; font-size:12px; font-style:italic; }

    QTableWidget#bilesenTablo {
        background:#FFFFFF; border:1px solid #E6EAEF; border-radius:10px;
        gridline-color:transparent; font-size:13px;
        selection-background-color:#F1F6FF; selection-color:#1A2332;
        alternate-background-color:#FAFBFD;
    }
    QTableWidget#bilesenTablo::item {
        padding:8px 10px; border-bottom:1px solid #EEF2F7; color:#1A2332;
    }
    QTableWidget#bilesenTablo QHeaderView::section {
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
//
// Sunucu "44.000000" yazıyor; ekranda okunan sayı "44" olmalı. Altı sıfır
// bilgi taşımıyor, yalnız kolonu şişiriyor.
QString kisaSayi(const QString &ham, int azamiBasamak = 2)
{
    const QString s = ham.trimmed();
    if (s.isEmpty()) return QString();
    bool oldu = false;
    const double d = s.toDouble(&oldu);
    if (!oldu) return s; // Sayı değilse olduğu gibi: uydurmak yanlış olur.
    QString out = QString::number(d, 'f', azamiBasamak);
    if (out.contains('.')) {
        while (out.endsWith('0')) out.chop(1);
        if (out.endsWith('.')) out.chop(1);
    }
    return out;
}

// tarihMetni, ISO tarihi ekranın biçimine çeviriyor.
QString tarihMetni(const QString &ham)
{
    const QDate d = QDate::fromString(ham.left(10), Qt::ISODate);
    return d.isValid() ? d.toString("dd.MM.yyyy") : ham;
}

// bolumKarti, başlıklı bir bilgi kutusu kurar ve içine koyulacak düzeni
// döndürür.
QVBoxLayout *bolumKarti(QVBoxLayout *ana, const QString &baslik,
                        const QString &not_)
{
    auto *kart = new QWidget;
    kart->setObjectName("bolumKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    auto *lay = new QVBoxLayout(kart);
    lay->setContentsMargins(20, 16, 20, 18);
    lay->setSpacing(10);

    auto *b = new QLabel(baslik);
    b->setObjectName("bolumBaslik");
    lay->addWidget(b);

    if (!not_.isEmpty()) {
        auto *n = new QLabel(not_);
        n->setObjectName("bolumNot");
        n->setWordWrap(true);
        lay->addWidget(n);
    }

    ana->addWidget(kart);
    return lay;
}

// bilesenTablosu, dondurulmuş reçete kopyasını tabloya çiziyor.
//
// BİR SATIR İKİ AD TAŞIYABİLİYOR: kullanıcı reçeteye ANA KALEMİ yazmış
// olabiliyor ("A4 Kağıt") ve sistem o kategorinin altından ilk alınanı
// tüketiyor ("CopyMaster 1 Top 150 Adet A4 Kağıdı"). Yalnız seçilen kalem
// gösterilirse kullanıcı kendi yazdığı satırı tanıyamıyor.
//
// MİKTAR DA İKİ TANE: kullanıcı "0,25 × 100 = 25 yaprak" diye düşünüyor,
// defter o 25 yaprağın seçilen kalemden kaç BİRİM ettiğini yazıyor
// (150'lik topun 0,1667'si). İkisi de doğru; biri gizlenirse öteki yanlış
// görünüyor.
QWidget *bilesenTablosu(const QJsonArray &bilesenler)
{
    auto *t = new QTableWidget(0, 4);
    t->setObjectName("bilesenTablo");
    t->setHorizontalHeaderLabels({
        QString::fromUtf8("Bileşen"),
        QString::fromUtf8("Reçetede birim başına"),
        QString::fromUtf8("Bu üretimde tüketilen"),
        QString::fromUtf8("Bileşenin bugünkü stoğu"),
    });
    t->verticalHeader()->setVisible(false);
    t->setShowGrid(false);
    t->setWordWrap(true);
    t->setAlternatingRowColors(true);
    t->setSelectionBehavior(QAbstractItemView::SelectRows);
    t->setEditTriggers(QAbstractItemView::NoEditTriggers);
    t->horizontalHeader()->setDefaultAlignment(Qt::AlignCenter);
    t->horizontalHeader()->setMinimumSectionSize(160);

    for (const auto &v : bilesenler) {
        const auto b = v.toObject();
        const int row = t->rowCount();
        t->insertRow(row);

        auto koy = [t, row](int kolon, const QString &metin,
                            Qt::Alignment hiza) {
            auto *h = new QTableWidgetItem(metin);
            h->setFlags(h->flags() & ~Qt::ItemIsEditable);
            h->setTextAlignment(hiza | Qt::AlignVCenter);
            t->setItem(row, kolon, h);
            return h;
        };

        QString kalemAdi = b["component_name"].toString();
        if (kalemAdi.trimmed().isEmpty()) {
            kalemAdi = QString::fromUtf8("(adi okunamadi)");
        }
        const QString grupAdi  = b["from_group_name"].toString();
        const QString birim    = b["unit_name"].toString();
        const bool kategoriden = !grupAdi.trimmed().isEmpty();

        // BİRİM HER ZAMAN BİLEŞENİN KENDİ BİRİMİ.
        //
        // Ölçünün adı ("Ana Kalem Cinsinden Toplam") bir birim değil, bir
        // hesabın adı; miktarın yanında yazınca cümle okunmuyordu.
        // Kullanıcının bilmesi gereken tek şey bileşenin adet mi kilogram
        // mı olduğu.
        //
        // cevrimli: satır çevrimli bir ölçüyle hesaplanmış, yani deftere
        // yazılan sayı ile reçetedeki sayı aynı ölçekte değil.
        const QString olcuMiktar = b["basis_quantity"].toString();
        const bool cevrimli      = !olcuMiktar.trimmed().isEmpty();

        // ── Bileşen ──
        auto *ad = koy(0, kategoriden
                              ? grupAdi + "\n↳ " + kalemAdi
                              : kalemAdi,
                       Qt::AlignLeft);
        if (kategoriden) {
            ad->setToolTip(QString::fromUtf8(
                "Reçeteye ANA KALEM yazılmış: %1.\n\n"
                "Sistem o ana kalemin altındaki kalemlerden ilk alınanı "
                "tüketiyor ve o gün %2 seçilmiş.").arg(grupAdi, kalemAdi));
        }

        // ── Reçetede birim başına ──
        koy(1, kisaSayi(b["unit_quantity"].toString(), 4) + " " + birim,
            Qt::AlignCenter);

        // ── Bu üretimde tüketilen ──
        //
        // ÖLÇÜ CİNSİNDEN yazılıyor: reçetede "0,25" yazdıysan burada da
        // onun katı görünüyor. Defterdeki karşılığı (topun kesri) ipucuna
        // alındı — iki sayı yan yana yazılınca satır okunmuyordu.
        const QString deftere =
            kisaSayi(b["total_quantity"].toString(), 4) + " " + birim;
        auto *tuketilen = koy(2,
            cevrimli ? kisaSayi(olcuMiktar) + " " + birim : deftere,
            Qt::AlignCenter);
        if (cevrimli) {
            tuketilen->setToolTip(QString::fromUtf8(
                "Reçetedeki birim miktar × üretilen adet.\n\n"
                "Deftere yazılan karşılığı: %1 — aynı tüketim, kalemin "
                "kendi ölçeğinde. Bir paketin içinde kaç tane olduğuna "
                "göre iki sayı farklı çıkıyor.").arg(deftere));
        }

        // ── Bu üretimden sonra kalan (temsilî) ──
        //
        // Bugünkü stok EKSİ bu üretimin tüketimi, ikisi de aynı ölçüde.
        // Stoğu topla, tüketimi yaprakla göstermek karşılaştırılamaz iki
        // sayıyı yan yana koymak oluyordu.
        QString kalanMetin = kisaSayi(b["basis_remaining"].toString());
        if (kalanMetin.isEmpty()) {
            kalanMetin = kisaSayi(b["current_stock"].toString());
        }
        auto *stok = koy(3, kalanMetin.isEmpty()
                                ? QString::fromUtf8("—")
                                : kalanMetin + " " + birim,
                         Qt::AlignCenter);
        stok->setToolTip(QString::fromUtf8(
            "Bugünkü stok %1 %3; bu üretimin tüketimi düşülünce %2 %3 "
            "kalıyor.\n\n"
            "YALNIZ GÖSTERİM: bu üretim hiçbir stoğu düşürmedi. Stok "
            "sipariş geldikçe düşüyor.")
            .arg(kisaSayi(b["basis_stock"].toString()), kalanMetin, birim));
    }

    t->horizontalHeader()->setSectionResizeMode(QHeaderView::ResizeToContents);
    // Bileşen kolonu kalan yeri alıyor: iki satırlık ad en uzun metin.
    t->horizontalHeader()->setSectionResizeMode(0, QHeaderView::Stretch);
    t->resizeRowsToContents();

    int yukseklik = t->horizontalHeader()->height() + 6;
    for (int r = 0; r < t->rowCount(); ++r) yukseklik += t->rowHeight(r);
    t->setMinimumHeight(qBound(150, yukseklik, 380));
    t->setMaximumHeight(qBound(150, yukseklik, 380));
    return t;
}

} // namespace

void uretimDetayiniGoster(QWidget *ebeveyn, const QJsonObject &detay)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(QString::fromUtf8("Üretim Kaydı"));
    pencere.setStyleSheet(QString::fromUtf8(kPencereStili));
    pencere.setMinimumWidth(980);
    pencere.setMinimumHeight(660);

    auto *ana = new QVBoxLayout(&pencere);
    ana->setContentsMargins(0, 0, 0, 0);
    ana->setSpacing(0);

    // ── Üst şerit ──
    {
        auto *serit = new QWidget;
        serit->setObjectName("ustSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *lay = new QHBoxLayout(serit);
        lay->setContentsMargins(24, 18, 24, 18);
        lay->setSpacing(16);

        auto *sol = new QVBoxLayout;
        sol->setSpacing(3);
        auto *etiket = new QLabel(QString::fromUtf8("ÜRETİM KAYDI"));
        etiket->setObjectName("islemEtiket");
        sol->addWidget(etiket);

        auto *ad = new QLabel(detay["item_name"].toString());
        ad->setObjectName("islemAdi");
        ad->setWordWrap(true);
        sol->addWidget(ad);

        QStringList altParcalar;
        if (!detay["stock_code"].toString().isEmpty()) {
            altParcalar << detay["stock_code"].toString();
        }
        altParcalar << tarihMetni(detay["date"].toString());
        auto *alt = new QLabel(altParcalar.join(QString::fromUtf8("  ·  ")));
        alt->setObjectName("islemAlt");
        sol->addWidget(alt);
        lay->addLayout(sol, 1);

        auto *rozet = new QLabel(
            kisaSayi(detay["produced_quantity"].toString()) + " " +
            detay["unit_name"].toString());
        rozet->setObjectName("miktarRozet");
        rozet->setAlignment(Qt::AlignCenter);
        lay->addWidget(rozet, 0, Qt::AlignTop);

        ana->addWidget(serit);
    }

    auto *govde = new QVBoxLayout;
    govde->setContentsMargins(24, 18, 24, 18);
    govde->setSpacing(14);

    // Pencerenin ne OLMADIĞINI en başta söylüyor: kullanıcı aşağıdaki
    // stok sayılarını görünce "sistem bunları düştü mü" diye sormasın.
    {
        auto *s = new QLabel(QString::fromUtf8(
            "Bu pencere yalnız gösterim. Aşağıdaki bileşen stokları bilgi "
            "olsun diye okunuyor — bu pencere hiçbir kalemin stoğunu "
            "değiştirmiyor. Stok yalnız stok girişi ya da stok çıkışı "
            "yapıldığında değişir."));
        s->setObjectName("temsiliSerit");
        s->setWordWrap(true);
        govde->addWidget(s);
    }

    // ── Bileşenler ──
    {
        auto *lay = bolumKarti(govde,
            QString::fromUtf8("BU ÜRETİMDE KULLANILAN BİLEŞENLER"),
            QString::fromUtf8(
                "Tüketilen miktarlar kaydın KENDİ kopyasından geliyor: "
                "reçete sonradan düzeltilse bile bu kayıt o gün ne "
                "gittiğini söylemeye devam ediyor — bugün reçetede olup o "
                "gün olmayan bir bileşen burada görünmez. Sağdaki stok ise "
                "bugünün değeri."));

        const QJsonArray bilesenler = detay["components"].toArray();
        if (bilesenler.isEmpty()) {
            auto *bos = new QLabel(QString::fromUtf8(
                "Bu kaydın bileşen kopyası yok — kalem o gün reçetesiz "
                "üretilmiş."));
            bos->setObjectName("alanBos");
            bos->setWordWrap(true);
            lay->addWidget(bos);
        } else {
            lay->addWidget(bilesenTablosu(bilesenler));
        }
    }

    // ── Not ──
    if (!detay["note"].toString().trimmed().isEmpty()) {
        auto *lay = bolumKarti(govde, QString::fromUtf8("NOT"), QString());
        auto *n = new QLabel(detay["note"].toString());
        n->setWordWrap(true);
        lay->addWidget(n);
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
