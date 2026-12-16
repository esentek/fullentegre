// ROL:     DRIVING ADAPTER
//          Formül kurucu penceresinin uygulaması.
// KALIP:   Builder (GoF, yaratımsal)

#include "formulabuilder.h"

#include <QComboBox>
#include <QDialog>
#include <QHBoxLayout>
#include <QJsonObject>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPushButton>
#include <QStyle>
#include <QVBoxLayout>

namespace {

// kurucuStili, pencerenin bütün görünüm kuralları, tek çağrıda.
QString kurucuStili()
{
    return QStringLiteral(R"(
        QDialog { background:#FFFFFF; }

        #baslik    { color:#0F172A; font-size:15px; font-weight:800; }
        #aciklama  { color:#64748B; font-size:12px; }
        #bolumAdi  { color:#475569; font-size:11px; font-weight:800;
                     letter-spacing:0.6px; }

        /* Kurulan formül: tek satırda, okunur. Kullanıcı ne kurduğunu
           her adımda görüyor. */
        #formulSerit {
            background:#F8FAFC; border:1px solid #E2E8F0;
            border-radius:10px; padding:14px 16px;
            color:#0F172A; font-size:14px; font-weight:700;
        }
        #formulBos { color:#94A3B8; font-weight:500; }
        #hataSerit { color:#DC2626; font-size:12px; font-weight:600; }

        QComboBox, QLineEdit {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:7px 10px; font-size:13px; min-height:20px;
        }
        QComboBox:hover, QLineEdit:focus { border:1px solid #0EA5E9; }
        QComboBox::drop-down { border:none; width:22px; }
        QComboBox QAbstractItemView {
            background:#FFFFFF; border:1px solid #E2E8F0;
            padding:4px; outline:none;
            selection-background-color:transparent;
        }
        QComboBox QAbstractItemView::item {
            min-height:30px; padding:4px 10px; border-radius:6px;
            color:#0F172A; font-size:13px; font-weight:600;
        }
        QComboBox QAbstractItemView::item:hover    { background:#F1F5F9; }
        QComboBox QAbstractItemView::item:selected { background:#E0F2FE;
                                                     color:#0369A1; }

        QPushButton#islemBtn {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            min-width:44px; padding:8px 0px;
            font-size:15px; font-weight:800;
        }
        QPushButton#islemBtn:hover { background:#E0F2FE; }

        QPushButton#ekleBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:8px; padding:8px 18px;
            font-size:13px; font-weight:800;
        }
        QPushButton#ekleBtn:hover { background:#0284C7; }

        QPushButton#geriAlBtn, QPushButton#temizleBtn {
            background:#FFFFFF; color:#64748B;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:7px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#geriAlBtn:hover, QPushButton#temizleBtn:hover {
            background:#F1F5F9; }

        QPushButton#vazgecBtn {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:8px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#kaydetBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:8px; padding:9px 24px;
            font-size:13px; font-weight:800;
        }
        QPushButton#kaydetBtn:disabled { background:#CBD5E1; }
    )");
}

// disAnahtar, dış başvurunun harita anahtarı.
//
// Sunucudaki domain.Reference.MapKey() ile AYNI biçim. İki taraf aynı
// anahtarı kurmak zorunda: ekranda çıkan sonuç ile sunucunun hesapladığı
// aynı olmak zorunda, yoksa kullanıcı hangisine güveneceğini bilemez.
QString disAnahtar(const QString &tur, const QString &id, const QString &anahtar)
{
    return tur + "|" + id + "|" + anahtar;
}

// islemSimgesi, işlemi ekranda görünen haline çevirir.
QString islemSimgesi(const QString &op)
{
    if (op == "*") return QString::fromUtf8("×");
    if (op == "/") return QString::fromUtf8("÷");
    if (op == "%") return QString::fromUtf8("%");
    return op;
}

QJsonObject belirtec(const QString &k, const QString &v = {})
{
    QJsonObject o;
    o["k"] = k;
    if (!v.isEmpty()) o["v"] = v;
    return o;
}

// ── Hesap ─────────────────────────────────────────────────────────────────

// sayiOku, ekrandaki ondalık metni sayıya çevirir. Hem virgül hem nokta
// kabul ediliyor: Türkçe klavyede virgül yazılıyor.
double sayiOku(const QString &metin, bool *ok)
{
    QString ham = metin.trimmed();
    ham.replace(',', '.');
    if (ham.isEmpty()) {
        *ok = false;
        return 0;
    }
    return ham.toDouble(ok);
}

// miktarMetni, sonucu sunucunun yazdığı biçime çeviriyor: altı ondalık
// haneye yuvarlanıp sondaki sıfırlar atılıyor.
//
// Ayırıcı NOKTA, çünkü listelerde ve Ana Kalemler sayfasında sunucunun
// gönderdiği sayı da noktalı yazılıyor. İki ekranda iki ayrı yazım,
// kullanıcının "aynı mı değil mi" sorusunu cevaplanamaz yapardı.
QString miktarMetni(double d)
{
    QString s = QString::number(d, 'f', 6);
    if (s.contains('.')) {
        while (s.endsWith('0')) s.chop(1);
        if (s.endsWith('.')) s.chop(1);
    }
    if (s == "-0") s = "0";
    return s;
}

// Hesapci, sunucudaki çözümleyicinin ekran karşılığı: öncelikli iniş
// (precedence climbing).
//
// Bilinmeyen HATA DEĞİL: değeri girilmemiş bir alanla yapılan her işlemin
// sonucu da bilinmeyen ve yukarı doğru öyle taşınıyor.
struct Hesapci {
    const QJsonArray &t;
    const QHash<QString, QString> &alanlar;
    const QHash<QString, QString> &ozellikler;
    const QHash<QString, QString> &dis;
    int  i = 0;
    bool bozuk = false;

    static int oncelik(const QString &op)
    {
        if (op == "+" || op == "-") return 1;
        if (op == "*" || op == "/" || op == "%") return 2;
        return 0;
    }

    double terim(bool *bilinen)
    {
        *bilinen = false;
        if (i >= t.size()) { bozuk = true; return 0; }

        const QJsonObject o = t[i].toObject();
        const QString k = o["k"].toString();
        const QString v = o["v"].toString();

        if (k == QLatin1String("(")) {
            ++i;
            const double ic = ifade(0, bilinen);
            if (bozuk) return 0;
            if (i >= t.size() || t[i].toObject()["k"].toString() != QLatin1String(")")) {
                bozuk = true;
                return 0;
            }
            ++i;
            return ic;
        }
        if (k == QLatin1String("num")) {
            ++i;
            bool ok = false;
            const double d = sayiOku(v, &ok);
            if (!ok) { bozuk = true; return 0; }
            *bilinen = true;
            return d;
        }
        if (k == QLatin1String("field") || k == QLatin1String("attr")) {
            ++i;
            const QString ham = (k == QLatin1String("field")
                ? alanlar.value(v) : ozellikler.value(v));
            bool ok = false;
            const double d = sayiOku(ham, &ok);
            // Okunamayan değer BOZUK değil, bilinmeyen: kullanıcı kutuya
            // yazmayı henüz bitirmemiş olabiliyor ve yarım yazıyı hata
            // saymak ekranı yazdıkça kırmızıya çevirirdi.
            if (!ok) return 0;
            *bilinen = true;
            return d;
        }
        if (k == QLatin1String("item") || k == QLatin1String("group")) {
            ++i;
            if (v.trimmed().isEmpty()) { bozuk = true; return 0; }
            const QString anahtar = (k == QLatin1String("item"))
                ? disAnahtar(k, v, o["f"].toString())
                : disAnahtar(k, v, QString());
            bool ok = false;
            const double d = sayiOku(dis.value(anahtar), &ok);
            // Çağrılan kayıt yoksa ya da değeri bilinmiyorsa sonuç
            // bilinmeyen: silinmiş bir kalem hesabı sıfırlamıyor.
            if (!ok) return 0;
            *bilinen = true;
            return d;
        }
        bozuk = true;
        return 0;
    }

    double ifade(int enDusuk, bool *bilinen)
    {
        bool solBilinen = false;
        double sol = terim(&solBilinen);
        if (bozuk) { *bilinen = false; return 0; }

        while (i < t.size()) {
            const QJsonObject o = t[i].toObject();
            if (o["k"].toString() != QLatin1String("op")) break;

            const QString op = o["v"].toString();
            const int onc = oncelik(op);
            if (onc == 0) { bozuk = true; *bilinen = false; return 0; }
            if (onc < enDusuk) break;
            ++i;

            // Sol bağlamalı: aynı öncelikte soldan sağa. "8 ÷ 4 ÷ 2" = 1.
            bool sagBilinen = false;
            const double sag = ifade(onc + 1, &sagBilinen);
            if (bozuk) { *bilinen = false; return 0; }

            if (!solBilinen || !sagBilinen) {
                solBilinen = false;
                sol = 0;
                continue;
            }
            if (op == "+")      sol = sol + sag;
            else if (op == "-") sol = sol - sag;
            else if (op == "*") sol = sol * sag;
            else if (op == "/") {
                if (sag == 0) { bozuk = true; *bilinen = false; return 0; }
                sol = sol / sag;
            }
            // Yüzde: "a'nın b yüzdesi". 200 % 25 = 50.
            else if (op == "%") sol = sol * sag / 100.0;
        }
        *bilinen = solBilinen;
        return sol;
    }
};

} // namespace

QList<FormulaSourceGroup> kaynaklariCoz(const QJsonObject &yanit)
{
    QList<FormulaSourceGroup> out;
    for (const auto &gv : yanit["groups"].toArray()) {
        const auto go = gv.toObject();
        FormulaSourceGroup g;
        g.id     = go["id"].toString();
        g.ad     = go["name"].toString();
        g.toplam = go["total"].toString();

        for (const auto &kv : go["items"].toArray()) {
            const auto ko = kv.toObject();
            FormulaSourceItem k;
            k.id = ko["id"].toString();
            k.ad = ko["name"].toString();
            for (const auto &dv : ko["values"].toArray()) {
                const auto d = dv.toObject();
                k.degerler.append({d["kind"].toString(), d["key"].toString(),
                                   d["label"].toString(), d["amount"].toString()});
            }
            g.kalemler.append(k);
        }
        out.append(g);
    }
    return out;
}

QHash<QString, QString> disDegerler(const QList<FormulaSourceGroup> &kaynaklar)
{
    QHash<QString, QString> out;
    for (const auto &g : kaynaklar) {
        if (!g.toplam.isEmpty())
            out.insert(disAnahtar("group", g.id, QString()), g.toplam);
        for (const auto &k : g.kalemler) {
            for (const auto &d : k.degerler) {
                // Boş değer haritaya GİRMİYOR: bilinmeyen kalması gerekiyor.
                // Sıfır yazılsaydı çözülemeyen bir formül sessizce sıfır
                // gibi davranırdı.
                if (d.miktar.isEmpty()) continue;
                out.insert(disAnahtar("item", k.id, d.anahtar), d.miktar);
            }
        }
    }
    return out;
}

// kaynakEtiketi, dış başvurunun GÜNCEL adını kaynak ağacından kurar.
//
// Belirteçte saklı etiket yedek: kayıt yeniden adlandırıldıysa o ad
// bayatlıyor. Ağaç elde olduğunda güncel ad yazılıyor.
static QString kaynakEtiketi(const QJsonObject &t,
                             const QList<FormulaSourceGroup> &kaynaklar)
{
    const QString k  = t["k"].toString();
    const QString id = t["v"].toString();

    for (const auto &g : kaynaklar) {
        if (k == QLatin1String("group")) {
            if (g.id == id) return g.ad + QString::fromUtf8(".Toplam");
            continue;
        }
        for (const auto &kl : g.kalemler) {
            if (kl.id != id) continue;
            const QString anahtar = t["f"].toString();
            for (const auto &d : kl.degerler) {
                if (d.anahtar == anahtar)
                    return g.ad + "." + kl.ad + "." + d.etiket;
            }
            // Kalem var ama o değeri yok: özellik kaldırılmış olabiliyor.
            return g.ad + "." + kl.ad + "." + anahtar;
        }
    }
    // Ağaçta yok: kayıt silinmiş. Belirteçte saklı son bilinen ad
    // kullanılıyor; "bilinmeyen kimlik" yazmaktan iyi.
    const QString yedek = t["l"].toString();
    return yedek.isEmpty() ? QString::fromUtf8("(silinmiş kayıt)") : yedek;
}

QString formulMetni(const QJsonArray &tokens,
                    const QList<FormulaVariable> &degiskenler)
{
    return formulMetni(tokens, degiskenler, {});
}

QString formulMetni(const QJsonArray &tokens,
                    const QList<FormulaVariable> &degiskenler,
                    const QList<FormulaSourceGroup> &kaynaklar)
{
    QStringList parcalar;
    for (const auto &v : tokens) {
        const auto t = v.toObject();
        const QString k = t["k"].toString();
        const QString d = t["v"].toString();

        if (k == "op") {
            parcalar << islemSimgesi(d);
        } else if (k == "num") {
            parcalar << d;
        } else if (k == "(" || k == ")") {
            parcalar << k;
        } else if (k == "item" || k == "group") {
            parcalar << kaynakEtiketi(t, kaynaklar);
        } else {
            // Değişken ETİKETİYLE gösteriliyor: kullanıcı anahtarı değil
            // ekranda gördüğü adı tanıyor.
            QString etiket = d;
            for (const auto &dg : degiskenler) {
                if (dg.tur == k && dg.anahtar == d) {
                    etiket = dg.etiket;
                    break;
                }
            }
            parcalar << etiket;
        }
    }
    return parcalar.join(" ");
}

QString formulSonucu(const QJsonArray &tokens,
                     const QHash<QString, QString> &alanlar,
                     const QHash<QString, QString> &ozellikler,
                     const QHash<QString, QString> &dis)
{
    if (tokens.isEmpty()) return {};

    Hesapci h{tokens, alanlar, ozellikler, dis};
    bool bilinen = false;
    const double d = h.ifade(0, &bilinen);

    // Artakalan belirteç varsa formül bozuk: çözümleyici duruyor ama dizi
    // bitmiyor. "5 ×" gibi yarım bir formül buraya düşüyor.
    if (h.bozuk || h.i != tokens.size() || !bilinen) return {};
    return miktarMetni(d);
}

QJsonArray formulKur(QWidget *ebeveyn,
                     const QString &ozellikAdi,
                     const QList<FormulaVariable> &degiskenler,
                     const QJsonArray &baslangic,
                     const QList<FormulaSourceGroup> &kaynaklar)
{
    QDialog d(ebeveyn);
    d.setWindowTitle(QString::fromUtf8("Formül"));
    d.setModal(true);
    d.setMinimumWidth(620);
    d.setStyleSheet(kurucuStili());

    QJsonArray tokens = baslangic;

    auto *kok = new QVBoxLayout(&d);
    kok->setContentsMargins(24, 22, 24, 18);
    kok->setSpacing(14);

    auto *bas = new QLabel(ozellikAdi.isEmpty()
        ? QString::fromUtf8("Formül")
        : QString::fromUtf8("Formül — %1").arg(ozellikAdi));
    bas->setObjectName("baslik");
    kok->addWidget(bas);

    auto *ack = new QLabel(kaynaklar.isEmpty()
        ? QString::fromUtf8(
            "Değeri başka değerlerden hesaplanıyor. Değişkeni seç, işlemi "
            "seç, ekle. Çarpma ve bölme toplamadan önce bağlar; sırayı "
            "değiştirmek için parantez kullan.")
        : QString::fromUtf8(
            "Değeri başka değerlerden hesaplanıyor. Önce NEREDEN (bu kalem "
            "ya da bir ana kalem), sonra NEYİ seç ve ekle. Parantez içindeki "
            "sayılar o değerin şu anki hâli.\n"
            "Çarpma ve bölme toplamadan önce bağlar; sırayı değiştirmek için "
            "parantez kullan."));
    ack->setObjectName("aciklama");
    ack->setWordWrap(true);
    kok->addWidget(ack);

    // ── Kurulan formül ──
    auto *serit = new QLabel;
    serit->setObjectName("formulSerit");
    serit->setWordWrap(true);
    serit->setMinimumHeight(54);
    kok->addWidget(serit);

    auto *hata = new QLabel;
    hata->setObjectName("hataSerit");
    hata->hide();
    kok->addWidget(hata);

    // ── Değer ekleme satırı ──
    auto *degerAdi = new QLabel(QString::fromUtf8("DEĞER"));
    degerAdi->setObjectName("bolumAdi");
    kok->addWidget(degerAdi);

    // ── Kaynak seçimi ──
    //
    // İKİ KADEME ve bilerek: kaynak ağacı düz bir listeye sığmıyor. Üç
    // kategori × beş kalem × dört değer altmış satır eder ve hiçbiri
    // okunmaz. Kullanıcı önce "nereden", sonra "neyi" seçiyor.
    //
    // Kaynak listesi BOŞSA kademe hiç açılmıyor: ana kalem cinsinden
    // toplam formülü tek combo ile kuruluyor, çünkü o toplam kalemin kendi
    // miktarından çıkmak zorunda.
    const bool kaynakVar = !kaynaklar.isEmpty();

    // kaynakSabit / kaynakBuKalem, kaynak combosunun özel satırları.
    const int kaynakSabit   = -1;
    const int kaynakBuKalem = -2;

    QComboBox *kaynak = nullptr;
    if (kaynakVar) {
        auto *kaynakSatir = new QHBoxLayout;
        kaynakSatir->setSpacing(8);
        auto *ke = new QLabel(QString::fromUtf8("Nereden"));
        ke->setObjectName("aciklama");
        ke->setMinimumWidth(62);
        kaynakSatir->addWidget(ke);

        kaynak = new QComboBox;
        kaynak->setView(new QListView);
        kaynak->addItem(QString::fromUtf8("— Sabit sayı —"), kaynakSabit);
        kaynak->addItem(QString::fromUtf8("Bu kalem"), kaynakBuKalem);
        for (int i = 0; i < kaynaklar.size(); ++i) {
            kaynak->addItem(kaynaklar[i].ad, i);
        }
        kaynak->setCurrentIndex(1); // "Bu kalem"
        kaynakSatir->addWidget(kaynak, 1);
        kok->addLayout(kaynakSatir);
    }

    auto *degerSatir = new QHBoxLayout;
    degerSatir->setSpacing(8);
    if (kaynakVar) {
        auto *de = new QLabel(QString::fromUtf8("Neyi"));
        de->setObjectName("aciklama");
        de->setMinimumWidth(62);
        degerSatir->addWidget(de);
    }

    auto *degisken = new QComboBox;
    degisken->setView(new QListView);
    degisken->setMinimumWidth(260);
    degerSatir->addWidget(degisken, 1);

    auto *sabit = new QLineEdit;
    sabit->setPlaceholderText(QString::fromUtf8("0,25"));
    sabit->setMaximumWidth(120);
    degerSatir->addWidget(sabit);

    auto *degerEkle = new QPushButton(QString::fromUtf8("Ekle"));
    degerEkle->setObjectName("ekleBtn");
    degerEkle->setCursor(Qt::PointingHandCursor);
    degerSatir->addWidget(degerEkle);
    kok->addLayout(degerSatir);

    // degerleriTazele, seçilen kaynağa göre değer listesini kuruyor.
    //
    // Her satırın verisi HAZIR BELİRTEÇ: "Ekle" düğmesi onu olduğu gibi
    // formüle koyuyor. Anahtarı ayrıca ayrıştırmak gerekmiyor ve yazım
    // hatası ihtimali kalmıyor.
    auto degerleriTazele = [&kaynaklar, kaynak, degisken, sabit, degiskenler,
                            kaynakSabit, kaynakBuKalem, kaynakVar] {
        const int secim = kaynakVar ? kaynak->currentData().toInt()
                                    : kaynakBuKalem;

        degisken->clear();
        if (secim == kaynakSabit) {
            // Sabit sayıda değer listesi yok: sayı kutuya yazılıyor.
            degisken->hide();
            sabit->show();
            sabit->setFocus();
            return;
        }
        degisken->show();
        // Kilitli gösterilmiyor, kaldırılıyor: kilitli bir kutu "burada
        // bir şey olacak ama olmuyor" diyor ve kullanıcı neden
        // yazamadığını arıyor. Olmayan kutunun sorusu da olmuyor.
        sabit->hide();
        sabit->clear();

        if (secim == kaynakBuKalem) {
            if (!kaynakVar) {
                // Tek combolu pencere: sabit sayı da bu listede duruyor.
                degisken->addItem(QString::fromUtf8("— Sabit sayı —"),
                                  QJsonObject());
            }
            for (const auto &dg : degiskenler) {
                QJsonObject t;
                t["k"] = dg.tur;
                t["v"] = dg.anahtar;
                degisken->addItem(dg.etiket, QVariant(t));
            }
            return;
        }

        if (secim < 0 || secim >= kaynaklar.size()) return;
        const FormulaSourceGroup &g = kaynaklar[secim];

        // Kategorinin TOPLAMI en başta: kullanıcının en çok isteyeceği
        // değer o.
        {
            QJsonObject t;
            t["k"] = QStringLiteral("group");
            t["v"] = g.id;
            t["l"] = g.ad + QString::fromUtf8(".Toplam");
            QString yazi = g.ad + QString::fromUtf8(".Toplam");
            if (!g.toplam.isEmpty()) yazi += "   (" + g.toplam + ")";
            else yazi += QString::fromUtf8("   (kurulmadı)");
            degisken->addItem(yazi, QVariant(t));
        }

        for (const auto &kl : g.kalemler) {
            for (const auto &dv : kl.degerler) {
                QJsonObject t;
                t["k"] = QStringLiteral("item");
                t["v"] = kl.id;
                t["f"] = dv.anahtar;
                t["l"] = g.ad + "." + kl.ad + "." + dv.etiket;
                QString yazi = kl.ad + "." + dv.etiket;
                if (!dv.miktar.isEmpty()) yazi += "   (" + dv.miktar + ")";
                else yazi += QString::fromUtf8("   (bilinmiyor)");
                degisken->addItem(yazi, QVariant(t));
            }
        }
    };
    if (kaynakVar) {
        QObject::connect(kaynak, &QComboBox::currentIndexChanged, &d,
                         [degerleriTazele](int) { degerleriTazele(); });
    } else {
        // Tek combolu pencerede sabit sayı listenin kendi satırı: seçim
        // değişince kutu açılıp kapanıyor.
        QObject::connect(degisken, &QComboBox::currentIndexChanged, &d,
                         [degisken, sabit](int) {
            const bool sabitSecili =
                degisken->currentData().toJsonObject().isEmpty();
            sabit->setVisible(sabitSecili);
            if (!sabitSecili) sabit->clear();
        });
    }
    degerleriTazele();

    // ── İşlem ve parantez ──
    auto *islemAdi = new QLabel(QString::fromUtf8("İŞLEM VE PARANTEZ"));
    islemAdi->setObjectName("bolumAdi");
    kok->addWidget(islemAdi);

    auto *islemSatir = new QHBoxLayout;
    islemSatir->setSpacing(8);

    // serideTazele, şeridi ve kaydet düğmesinin durumunu günceller.
    QPushButton *kaydet = nullptr;
    auto tazele = [&tokens, serit, hata, degiskenler, &kaynaklar, &kaydet] {
        if (tokens.isEmpty()) {
            serit->setText(QString::fromUtf8("Henüz boş"));
            serit->setObjectName("formulBos");
        } else {
            serit->setText(formulMetni(tokens, degiskenler, kaynaklar));
            serit->setObjectName("formulSerit");
        }
        serit->style()->unpolish(serit);
        serit->style()->polish(serit);

        // Parantez dengesi EKRANDA sınanıyor: kullanıcı kapanmamış
        // parantezi kaydetmeye çalışmadan önce görsün.
        int acik = 0;
        for (const auto &v : tokens) {
            const QString k = v.toObject()["k"].toString();
            if (k == "(") ++acik;
            if (k == ")") --acik;
            if (acik < 0) break;
        }
        const bool dengeli = (acik == 0);
        if (!dengeli) {
            hata->setText(QString::fromUtf8("Kapanmamış parantez var."));
            hata->show();
        } else {
            hata->hide();
        }
        if (kaydet) kaydet->setEnabled(!tokens.isEmpty() && dengeli);
    };

    auto islemDugmesi = [&](const QString &op) {
        auto *b = new QPushButton(islemSimgesi(op));
        b->setObjectName("islemBtn");
        b->setCursor(Qt::PointingHandCursor);
        QObject::connect(b, &QPushButton::clicked, &d, [&tokens, op, &tazele] {
            tokens.append(belirtec(op == "(" || op == ")" ? op : "op",
                                   op == "(" || op == ")" ? QString() : op));
            tazele();
        });
        islemSatir->addWidget(b);
    };
    for (const QString &op : {"+", "-", "*", "/", "%"}) islemDugmesi(op);
    islemSatir->addSpacing(12);
    for (const QString &p : {"(", ")"}) islemDugmesi(p);

    islemSatir->addStretch();

    auto *geriAl = new QPushButton(QString::fromUtf8("← Geri al"));
    geriAl->setObjectName("geriAlBtn");
    geriAl->setCursor(Qt::PointingHandCursor);
    QObject::connect(geriAl, &QPushButton::clicked, &d, [&tokens, &tazele] {
        if (!tokens.isEmpty()) tokens.removeLast();
        tazele();
    });
    islemSatir->addWidget(geriAl);

    auto *temizle = new QPushButton(QString::fromUtf8("Temizle"));
    temizle->setObjectName("temizleBtn");
    temizle->setCursor(Qt::PointingHandCursor);
    QObject::connect(temizle, &QPushButton::clicked, &d, [&tokens, &tazele] {
        tokens = QJsonArray();
        tazele();
    });
    islemSatir->addWidget(temizle);
    kok->addLayout(islemSatir);

    QObject::connect(degerEkle, &QPushButton::clicked, &d,
                     [&tokens, degisken, sabit, hata, &tazele] {
        // Sabit sayı kutusu açıksa sayı oradan geliyor; değilse seçilen
        // satırın HAZIR belirteci olduğu gibi formüle giriyor.
        if (sabit->isVisible()) {
            const QString s = sabit->text().trimmed();
            if (s.isEmpty()) {
                hata->setText(QString::fromUtf8("Sabit sayı boş."));
                hata->show();
                return;
            }
            tokens.append(belirtec("num", s));
            sabit->clear();
        } else {
            const QJsonObject t = degisken->currentData().toJsonObject();
            if (t.isEmpty()) {
                hata->setText(QString::fromUtf8("Değer seçilmedi."));
                hata->show();
                return;
            }
            tokens.append(t);
        }
        tazele();
    });

    // ── Alt düğmeler ──
    kok->addSpacing(6);
    auto *alt = new QHBoxLayout;
    alt->addStretch();

    auto *vazgec = new QPushButton(QString::fromUtf8("Vazgeç"));
    vazgec->setObjectName("vazgecBtn");
    vazgec->setCursor(Qt::PointingHandCursor);
    QObject::connect(vazgec, &QPushButton::clicked, &d, &QDialog::reject);
    alt->addWidget(vazgec);

    kaydet = new QPushButton(QString::fromUtf8("Formülü Kaydet"));
    kaydet->setObjectName("kaydetBtn");
    kaydet->setCursor(Qt::PointingHandCursor);
    QObject::connect(kaydet, &QPushButton::clicked, &d, &QDialog::accept);
    alt->addWidget(kaydet);
    kok->addLayout(alt);

    tazele();

    if (d.exec() != QDialog::Accepted) return {};
    return tokens;
}
