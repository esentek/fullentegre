// ROL:     DRIVING ADAPTER
//          Hareket detayı penceresi. Başlık movementdetaildialog.h içinde.
// KALIP:   -

#include "movementdetaildialog.h"

#include <QDateTime>
#include <QDialog>
#include <QFrame>
#include <QGridLayout>
#include <QHBoxLayout>
#include <QJsonArray>
#include <QLabel>
#include <QPushButton>
#include <QScrollArea>
#include <QVBoxLayout>

namespace {

// kPencereStili, pencerenin BÜTÜN görünüm kuralları, tek çağrıda.
//
// Kurallar pencere pencere dağıtıldığında her setStyleSheet çağrısı stili
// baştan hesaplatıyor; burada ADLA eşleşiyor ve pencere yalnız adını
// söylüyor.
const char *kPencereStili = R"(
    QDialog { background:#F6F8FA; }

    /* Üst şerit: hangi hareket olduğunu tek satırda söylüyor. */
    #ustSerit { background:#FFFFFF; border-bottom:1px solid #E6EAEF; }
    #islemEtiket {
        color:#94A3B8; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #islemAdi { color:#1A2332; font-size:22px; font-weight:800; }
    #islemTarih { color:#64748B; font-size:12px; }

    /* Miktar rozeti: yön rengi burada, başlıkta değil. Başlık hareketin
       ADINI söylüyor, rozet ETKİSİNİ. */
    #miktarRozetGiris {
        color:#15803D; background:#ECFDF5; border:1px solid #A7F3D0;
        border-radius:10px; padding:8px 14px;
        font-size:15px; font-weight:800;
    }
    #miktarRozetCikis {
        color:#B42318; background:#FEF3F2; border:1px solid #FECDCA;
        border-radius:10px; padding:8px 14px;
        font-size:15px; font-weight:800;
    }

    /* Durum şeritleri: kapanmış ve düzeltme satırı kendini söylüyor. */
    #durumKapali {
        color:#92400E; background:#FFFBEB; border:1px solid #FDE68A;
        border-radius:10px; padding:10px 14px; font-size:12px;
    }
    #durumDuzeltme {
        color:#1E40AF; background:#EFF6FF; border:1px solid #BFDBFE;
        border-radius:10px; padding:10px 14px; font-size:12px;
    }

    /* Bölüm kartı: iki bilgi kümesi iki ayrı kutuda duruyor ki hangisinin
       donduğu, hangisinin bugünün değeri olduğu bakışta anlaşılsın. */
    #bolumKart {
        background:#FFFFFF; border:1px solid #E6EAEF; border-radius:14px;
    }
    #bolumBaslikDondu {
        color:#0F766E; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #bolumBaslikGuncel {
        color:#7C3AED; font-size:11px; font-weight:800; letter-spacing:0.6px;
    }
    #bolumNot { color:#64748B; font-size:11px; }

    #alanEtiket { color:#64748B; font-size:12px; }
    #alanDeger  { color:#1A2332; font-size:13px; font-weight:600; }
    #alanBos    { color:#A3AEBE; font-size:12px; font-style:italic; }

    #altBaslik {
        color:#64748B; font-size:11px; font-weight:800; letter-spacing:0.5px;
    }
    #listeSatiri {
        color:#1A2332; font-size:12px; font-weight:600;
        background:#F8FAFC; border:1px solid #EEF2F7;
        border-radius:8px; padding:7px 10px;
    }

    #altSerit { background:#FFFFFF; border-top:1px solid #E6EAEF; }
    QPushButton#kapatBtn {
        background:#2F6FED; color:#FFFFFF; border:none;
        border-radius:9px; padding:9px 24px;
        font-size:13px; font-weight:700;
    }
    QPushButton#kapatBtn:hover { background:#2a63d4; }
)";

// bosYerine, boş gelen dondurulmuş alanı açıklıyor.
//
// Göç öncesi yazılmış hareketlerde marka, tedarikçi barkodu, satın alma
// linki ve KDV oranı YOK. Kalemin bugünkü değeri o satıra kopyalanmıyor:
// kopyalamak olmayan bir geçmiş uydurmak olurdu. Boşluk da sessiz kalmıyor,
// sebebini söylüyor.
QString bosYerine(const QString &deger)
{
    return deger.trimmed().isEmpty()
               ? QString::fromUtf8("o gün kaydedilmemiş")
               : deger;
}

// bolumKarti, başlıklı bir bilgi kutusu kurar ve içine koyulacak düzeni
// döndürür.
QVBoxLayout *bolumKarti(QVBoxLayout *ana, const QString &baslik,
                        const QString &baslikAdi, const QString &not_)
{
    auto *kart = new QWidget;
    kart->setObjectName("bolumKart");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    auto *lay = new QVBoxLayout(kart);
    lay->setContentsMargins(20, 16, 20, 18);
    lay->setSpacing(10);

    auto *b = new QLabel(baslik);
    b->setObjectName(baslikAdi);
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

// alanIzgarasi, etiket–değer çiftlerini iki kolonda dizer.
QGridLayout *alanIzgarasi(QVBoxLayout *kart)
{
    auto *izgara = new QGridLayout;
    izgara->setHorizontalSpacing(16);
    izgara->setVerticalSpacing(9);
    izgara->setColumnMinimumWidth(0, 140);
    izgara->setColumnStretch(1, 1);
    kart->addLayout(izgara);
    return izgara;
}

// alanEkle, ızgaraya bir etiket–değer çifti koyar.
void alanEkle(QGridLayout *izgara, int satir, const QString &etiket,
              const QString &deger, bool bos)
{
    auto *et = new QLabel(etiket);
    et->setObjectName("alanEtiket");
    izgara->addWidget(et, satir, 0, Qt::AlignTop);

    auto *dg = new QLabel(bos ? QString::fromUtf8("— ") + deger : deger);
    dg->setObjectName(bos ? "alanBos" : "alanDeger");
    dg->setWordWrap(true);
    dg->setTextInteractionFlags(Qt::TextSelectableByMouse);
    izgara->addWidget(dg, satir, 1);
}

// listeBolumu, bir alt başlık ve altına satır kutuları koyar.
void listeBolumu(QVBoxLayout *kart, const QString &baslik,
                 const QStringList &satirlar, const QString &bosMetin)
{
    auto *b = new QLabel(baslik);
    b->setObjectName("altBaslik");
    kart->addSpacing(4);
    kart->addWidget(b);

    if (satirlar.isEmpty()) {
        auto *bos = new QLabel(QString::fromUtf8("— ") + bosMetin);
        bos->setObjectName("alanBos");
        kart->addWidget(bos);
        return;
    }
    for (const QString &s : satirlar) {
        auto *satir = new QLabel(s);
        satir->setObjectName("listeSatiri");
        satir->setWordWrap(true);
        kart->addWidget(satir);
    }
}

} // namespace

void hareketDetayiniGoster(QWidget *ebeveyn, const QJsonObject &detay)
{
    QDialog pencere(ebeveyn);
    pencere.setWindowTitle(QString::fromUtf8("Hareket detayı"));
    pencere.setMinimumSize(620, 560);
    pencere.resize(680, 720);
    pencere.setStyleSheet(QString::fromUtf8(kPencereStili));

    auto *dis = new QVBoxLayout(&pencere);
    dis->setContentsMargins(0, 0, 0, 0);
    dis->setSpacing(0);

    // ── Üst şerit ──
    //
    // Başlık hareketin ADI: "Hareket işlemi — Açılış". Miktar başlıkta
    // DEĞİL, sağdaki rozette: başlık ne olduğunu söylüyor, rozet ne kadar
    // olduğunu.
    {
        auto *serit = new QWidget;
        serit->setObjectName("ustSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *lay = new QHBoxLayout(serit);
        lay->setContentsMargins(24, 18, 24, 18);
        lay->setSpacing(16);

        auto *sol = new QVBoxLayout;
        sol->setSpacing(3);
        auto *et = new QLabel(QString::fromUtf8("HAREKET İŞLEMİ"));
        et->setObjectName("islemEtiket");
        sol->addWidget(et);
        auto *ad = new QLabel(detay["kind_text"].toString());
        ad->setObjectName("islemAdi");
        sol->addWidget(ad);
        // İKİ AYRI ZAMAN. Sevkiyat tarihi malın fiziken hareket ettiği GÜN
        // ve saati yok; kayıt anı ise bu satırın deftere ne zaman
        // yazıldığı, saatiyle. Aynı gün olmak zorunda değiller.
        //
        // Sunucu kayıt anını saat dilimiyle gönderiyor; çeviri burada
        // yapılıyor, yoksa konteynerin saati görünürdü.
        const QDate sevkiyat =
            QDate::fromString(detay["date"].toString(), Qt::ISODate);
        const QDateTime kayit =
            QDateTime::fromString(detay["created_at"].toString(),
                                  Qt::ISODate).toLocalTime();

        QString zaman = sevkiyat.isValid()
            ? QString::fromUtf8("Sevkiyat: %1")
                  .arg(sevkiyat.toString("dd.MM.yyyy"))
            : detay["date"].toString();
        if (kayit.isValid()) {
            zaman += QString::fromUtf8("   \u00B7   Deftere yazıldı: %1")
                .arg(kayit.toString("dd.MM.yyyy HH:mm"));
        }

        auto *tarih = new QLabel(zaman);
        tarih->setObjectName("islemTarih");
        sol->addWidget(tarih);
        lay->addLayout(sol, 1);

        const bool giris = detay["inbound"].toBool();
        auto *rozet = new QLabel(QString::fromUtf8("%1%2 %3")
            .arg(giris ? QString::fromUtf8("+") : QString::fromUtf8("−"),
                 detay["quantity"].toString(),
                 detay["unit_name"].toString()));
        rozet->setObjectName(giris ? "miktarRozetGiris" : "miktarRozetCikis");
        lay->addWidget(rozet, 0, Qt::AlignVCenter);

        dis->addWidget(serit);
    }

    auto *kaydirma = new QScrollArea;
    kaydirma->setWidgetResizable(true);
    kaydirma->setFrameShape(QFrame::NoFrame);
    auto *govde = new QWidget;
    auto *lay = new QVBoxLayout(govde);
    lay->setContentsMargins(24, 20, 24, 20);
    lay->setSpacing(14);

    // ── Durum şeritleri ──
    if (detay["reversed"].toBool()) {
        auto *e = new QLabel(QString::fromUtf8(
            "Bu hareket ters kayıtla KAPATILMIŞ. Satır defterde duruyor, "
            "bakiyeye etkisi kalmadı."));
        e->setObjectName("durumKapali");
        e->setWordWrap(true);
        lay->addWidget(e);
    }
    if (!detay["corrects_movement_id"].toString().isEmpty()) {
        auto *e = new QLabel(QString::fromUtf8(
            "Bu satır bir DÜZELTME: yanlış girilmiş bir hareketin yerine "
            "yazıldı. Eski satır ve tersi defterde duruyor."));
        e->setObjectName("durumDuzeltme");
        e->setWordWrap(true);
        lay->addWidget(e);
    }

    // ── Dondurulmuş bölüm ──
    {
        auto *kart = bolumKarti(lay,
            QString::fromUtf8("O GÜN KAYDEDİLEN"), "bolumBaslikDondu",
            QString::fromUtf8(
                "Bu değerler hareketle birlikte donduruldu. Kalem sonradan "
                "değiştirildiyse bile burada o günkü hâli duruyor."));

        auto *izgara = alanIzgarasi(kart);
        int s = 0;
        const struct { const char *etiket; const char *anahtar; } kimlik[] = {
            {"Asıl kalem adı", "item_name"},
            {"Stok kodu", "stock_code"},
            {"Barkod", "barcode"},
            {"Birim", "unit_name"},
        };
        for (const auto &a : kimlik) {
            const QString d = detay[QLatin1String(a.anahtar)].toString();
            alanEkle(izgara, s++, QString::fromUtf8(a.etiket), bosYerine(d),
                     d.trimmed().isEmpty());
        }
        alanEkle(izgara, s++, QString::fromUtf8("Miktar"),
                 detay["quantity"].toString() + " " +
                     detay["unit_name"].toString(), false);

        const struct { const char *etiket; const char *anahtar; } alinan[] = {
            {"Tedarikçi ismi", "supplier_name"},
            {"Tedarikçi markası", "supplier_brand"},
            {"Tedarikçi barkodu", "supplier_barcode"},
            {"Birim maliyeti", "unit_price"},
            {"Satın alma linki", "purchase_url"},
            {"KDV oranı", "vat_rate"},
            {"Açıklama", "description"},
        };
        for (const auto &a : alinan) {
            const QString d = detay[QLatin1String(a.anahtar)].toString();
            alanEkle(izgara, s++, QString::fromUtf8(a.etiket), bosYerine(d),
                     d.trimmed().isEmpty());
        }

        const QString sebep = detay["reason_text"].toString();
        if (!sebep.isEmpty()) {
            QString metin = sebep;
            if (!detay["reason_note"].toString().isEmpty()) {
                metin += QString::fromUtf8(" — ") +
                         detay["reason_note"].toString();
            }
            alanEkle(izgara, s++, QString::fromUtf8("Sebep"), metin, false);
        }
    }

    // ── Güncel bölüm ──
    {
        const QJsonObject guncel = detay["current"].toObject();

        auto *kart = bolumKarti(lay,
            QString::fromUtf8("KALEMİN BUGÜNKÜ HÂLİ"), "bolumBaslikGuncel",
            QString::fromUtf8(
                "Aşağıdakiler kalemin TANIMI, bir teslimatın bilgisi değil. "
                "Bu yüzden harekete dondurulmuyor: her zaman güncel hâli "
                "okunuyor."));

        auto *izgara = alanIzgarasi(kart);
        int s = 0;
        alanEkle(izgara, s++, QString::fromUtf8("Eldeki miktar"),
                 guncel["balance"].toString() + " " +
                     guncel["unit_name"].toString(), false);

        const QString esik = guncel["low_stock_threshold"].toString();
        alanEkle(izgara, s++, QString::fromUtf8("Kritik stok"),
                 esik.isEmpty() ? QString::fromUtf8("tanımlanmamış") : esik,
                 esik.isEmpty());

        const QString anaKalem = guncel["root_name"].toString();
        alanEkle(izgara, s++, QString::fromUtf8("Ana kalem"),
                 anaKalem.isEmpty() ? QString::fromUtf8("yok") : anaKalem,
                 anaKalem.isEmpty());

        QStringList ozellikler;
        for (const auto &v : guncel["attributes"].toArray()) {
            const auto o = v.toObject();
            ozellikler << QString::fromUtf8("%1  ·  %2")
                .arg(o["key"].toString(), o["value"].toString());
        }
        listeBolumu(kart, QString::fromUtf8("KALEM ÖZELLİKLERİ"), ozellikler,
                    QString::fromUtf8("özellik yok"));

        QStringList recete;
        for (const auto &v : guncel["components"].toArray()) {
            const auto o = v.toObject();
            recete << QString::fromUtf8("%1  ·  %2 %3")
                .arg(o["component_name"].toString(),
                     o["quantity"].toString(),
                     o["unit_name"].toString());
        }
        listeBolumu(kart, QString::fromUtf8("KALEM REÇETESİ"), recete,
                    QString::fromUtf8("reçete yok (al-sat kalem)"));

        const QString aciklama = guncel["description"].toString();
        if (!aciklama.isEmpty()) {
            listeBolumu(kart, QString::fromUtf8("KALEMİN AÇIKLAMASI"),
                        {aciklama}, QString());
        }
    }

    lay->addStretch();
    kaydirma->setWidget(govde);
    dis->addWidget(kaydirma, 1);

    // ── Alt şerit ──
    {
        auto *serit = new QWidget;
        serit->setObjectName("altSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        auto *lay2 = new QHBoxLayout(serit);
        lay2->setContentsMargins(24, 14, 24, 14);

        auto *not_ = new QLabel(QString::fromUtf8(
            "Buradaki hiçbir değer düzenlenemiyor. Yanlış girilmiş hareket "
            "defterde Düzelt ile onarılıyor."));
        not_->setObjectName("bolumNot");
        not_->setWordWrap(true);
        lay2->addWidget(not_, 1);

        auto *kapat = new QPushButton(QString::fromUtf8("Kapat"));
        kapat->setObjectName("kapatBtn");
        kapat->setCursor(Qt::PointingHandCursor);
        QObject::connect(kapat, &QPushButton::clicked,
                         &pencere, &QDialog::accept);
        lay2->addWidget(kapat, 0, Qt::AlignRight);

        dis->addWidget(serit);
    }

    pencere.exec();
}
