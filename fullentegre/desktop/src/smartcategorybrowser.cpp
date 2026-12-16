// ROL:     DRIVING ADAPTER
//          Akıllı kategori kaynağı görünümünün uygulaması.
// KALIP:   -

#include "smartcategorybrowser.h"

#include "categorymatchsummary.h"

#include <QColor>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QLabel>
#include <QLineEdit>
#include <QPushButton>
#include <QSizePolicy>
#include <QStringList>
#include <QStyle>
#include <QTableWidget>
#include <QTimer>
#include <QVBoxLayout>

namespace {

// Kolon sırası: KATEGORİ ADI · ALT KATEGORİLER · ÜRÜNLER ·
// [PAZARYERİ EŞLEŞMESİ] · DURUM · İŞLEMLER.
//
// EŞLEŞME DURUMDAN ÖNCE: ikisi de o satır hakkında bilgi, ama eşleşme
// kategorinin dışarıyla ilişkisini, durum kendi içindeki yerini anlatıyor.
// Kullanıcı önce "bu kategori nereye çıkıyor"u, sonra "burada ne
// yapabilirim"i okuyor. İŞLEMLER en sonda, çünkü eylem okumadan sonra
// geliyor.
enum Kolon {
    kAd   = 0,
    kAlt  = 1,
    kUrun = 2,
};

// kKimlikRolu, satırın kategori kimliğini taşıyan rol.
constexpr int kKimlikRolu = Qt::UserRole + 1;

// kAltSayiRolu, satırın alt kategori sayısını taşıyan rol. Gezinme
// kararı buna bakıyor: çocuğu olmayan satıra inilmiyor.
constexpr int kAltSayiRolu = Qt::UserRole + 2;

// kVeriRolu, satırın tam kaydını taşıyan rol.
constexpr int kVeriRolu = Qt::UserRole + 3;

// kAramaGecikmesi, her harfte sunucuya gitmeyi engelliyor.
constexpr int kAramaGecikmesi = 320;

} // namespace

SmartCategoryBrowser::SmartCategoryBrowser(QWidget *parent)
    : QWidget(parent)
{
    araYuzuKur();
}

void SmartCategoryBrowser::araYuzuKur()
{
    setStyleSheet(QStringLiteral(R"(
        #akilliAltYazi { color:#64748B; font-size:12px; }
        /* YOL ŞERİDİ SAYFANIN İKİNCİ BAŞLIĞI: kullanıcının ağacın
           neresinde olduğunu söyleyen tek yer, o yüzden gövde yazısından
           belirgin biçimde büyük. */
        #yolKok, #yolAdim {
            background:transparent; border:none; color:#0EA5E9;
            font-size:16px; font-weight:700; padding:2px 4px;
        }
        #yolKok:hover, #yolAdim:hover { color:#0369A1; }
        #yolSon {
            background:transparent; border:none; color:#0F172A;
            font-size:17px; font-weight:800; padding:2px 4px;
        }
        #yolAyrac { color:#94A3B8; font-size:15px; font-weight:700; }

        QLineEdit#kategoriArama {
            background:#FFFFFF; border:1px solid #D8DEE6;
            border-radius:9px; padding:8px 12px;
            font-size:13px; color:#1A2332;
        }
        QLineEdit#kategoriArama:focus { border:1px solid #0EA5E9; }

        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; font-size:13px; color:#1A2332;
        }
        QTableWidget::item { padding:7px 6px; }
        QTableWidget::item:selected { background:#E0F2FE; color:#0F172A; }
        QHeaderView::section {
            background:#F8FAFC; color:#64748B; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:10px 8px; font-size:11px; font-weight:800;
            letter-spacing:0.4px;
        }

        /* HÜCRE KAPLARI SAYDAM. Kap kendi zeminini boyarsa satırın
           seçili/üzerine gelinmiş hâli kabın altında kalıyor ve hücre
           komşularından farklı renkte bir kutu gibi duruyor. */
        QWidget#hucreKap { background:transparent; }

        /* ALT KATEGORİ DÜĞMESİ, satırın asıl eylemi.
           ÜZERİNE GELİNCE KOYULAŞIYOR, beyazlaşmıyor: beyaz zeminde beyaz
           yazı okunmuyordu. */
        QPushButton#altKategoriBtn {
            background:#FFFFFF; color:#0369A1;
            border:1px solid #BAE6FD; border-radius:15px;
            padding:6px 16px; font-size:12px; font-weight:700;
        }
        QPushButton#altKategoriBtn:hover {
            background:#0EA5E9; color:#FFFFFF; border-color:#0EA5E9;
        }

        /* SATIR İÇİ DÜĞMELER OKUNUR. Pasif olmaları okunmaz olmaları
           demek değil; önceki tonlar zeminle neredeyse aynıydı. */
        QPushButton#tabloIslemBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:600;
        }
        QPushButton#tabloIslemBtn:hover {
            background:#F3F6FA; border-color:#0EA5E9; color:#0369A1;
        }
        QPushButton#tabloIslemBtn:disabled {
            background:#FFFFFF; color:#7C8A9A; border-color:#E2E8F0;
        }
        QPushButton#tabloSilBtn {
            background:#FFFFFF; color:#DC2626;
            border:1px solid #FCA5A5; border-radius:8px;
            padding:6px 14px; font-size:12px; font-weight:600;
        }
        QPushButton#tabloSilBtn:hover { background:#FEE2E2; }
        QPushButton#tabloSilBtn:disabled {
            background:#FFFFFF; color:#B98A8A; border-color:#F0D6D6;
        }

        /* PAZARYERİ ÇİPİ: eşleşeni olan yanıyor, olmayan sönük. */
        QLabel#eslesmeCipi {
            background:#F8FAFC; color:#94A3B8;
            border:1px solid #E6EAEF; border-radius:13px;
            padding:5px 13px; font-size:11px; font-weight:700;
        }
        QLabel#eslesmeCipi[durum="resolved"] {
            background:#ECFDF5; color:#047857; border-color:#A7F3D0;
        }
        QLabel#eslesmeCipi[durum="default"] {
            background:#FFFBEB; color:#B45309; border-color:#FDE68A;
        }
        QLabel#eslesmeCipi[durum="unavailable"],
        QLabel#eslesmeCipi[durum="manual"] {
            background:#FEF2F2; color:#B91C1C; border-color:#FECACA;
        }
        /* KIRIK EŞLEŞME EN GÖZE ÇARPAN: hedef pazaryerinden silinmiş bir
           kategori, kurulmuş bir eşleştirmenin bozulması demek. */
        QLabel#eslesmeCipi[durum="broken"] {
            background:#B91C1C; color:#FFFFFF; border-color:#991B1B;
        }

        /* ARAMA ŞERİDİ */
        QPushButton#araBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:9px; padding:8px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#araBtn:hover { background:#0284C7; }
        QPushButton#geriBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:8px 16px; font-size:13px; font-weight:600;
        }
        QPushButton#geriBtn:hover { background:#F3F6FA; }
        QPushButton#geriBtn:disabled {
            background:#FFFFFF; color:#A9B4C0; border-color:#E8ECF1;
        }
        #akilliDurum { color:#94A3B8; font-size:13px; padding:26px; }
        #akilliDurumHata { color:#B91C1C; font-size:13px; padding:26px; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(10);

    // ── Geri düğmesi ──
    //
    // BU GÖRÜNÜMÜN LAYOUT'UNA EKLENMİYOR. Düğmenin ne yaptığını ağaç
    // biliyor (hangi seviyeye dönüleceğini yalnız burası hesaplıyor), ama
    // NEREDE duracağına sayfa karar veriyor: sayfa başlığının üstünde.
    // Mantık burada, yerleşim sayfada; ikisi birbirine karışmıyor.
    m_geriBtn = new QPushButton(QString::fromUtf8("←  Geri"));
    m_geriBtn->setObjectName("geriBtn");
    m_geriBtn->setCursor(Qt::PointingHandCursor);
    m_geriBtn->setEnabled(false);
    // KÖKTE GİZLİ: pasif bir düğme sayfanın en tepesinde dururken
    // "bozuk mu" sorusunu doğuruyor. Dönülecek yer yoksa düğme yok.
    m_geriBtn->hide();
    connect(m_geriBtn, &QPushButton::clicked, this, [this] {
        emit seviyeIstendi(m_ustKimlik);
    });

    // ── Alt yazı ──
    //
    // SABİT YÜKSEKLİK: tablo gizlendiğinde artan yeri etiketler
    // paylaşıyor ve yazı ekranın ortasına kayıyordu.
    m_altYazi = new QLabel(QString::fromUtf8(
        "Bu ağaç pazaryerinden geliyor ve burada düzenlenemiyor. Alt "
        "kategorilere inmek için satırdaki düğmeye bas."));
    m_altYazi->setObjectName("akilliAltYazi");
    m_altYazi->setWordWrap(true);
    m_altYazi->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_altYazi);

    // ── Yol şeridi ──
    m_yol = new QWidget;
    m_yol->setObjectName("yolSeridi");
    m_yol->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    m_yolLay = new QHBoxLayout(m_yol);
    m_yolLay->setContentsMargins(0, 0, 0, 0);
    m_yolLay->setSpacing(2);
    lay->addWidget(m_yol);

    // ── Arama şeridi ──
    //
    // KUTU TÜM GENİŞLİĞİ KAPLAMIYOR. Sayfa boyunca uzanan bir arama
    // kutusu aradığı şeyin ne kadar uzun olabileceği hakkında yanlış
    // izlenim veriyor ve satırın geri kalanını boş bırakıyordu.
    {
        auto *aramaSatiri = new QWidget;
        aramaSatiri->setObjectName("hucreKap");
        aramaSatiri->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        auto *aLay = new QHBoxLayout(aramaSatiri);
        aLay->setContentsMargins(0, 0, 0, 0);
        aLay->setSpacing(8);

        m_arama = new QLineEdit;
        m_arama->setObjectName("kategoriArama");
        m_arama->setPlaceholderText(QString::fromUtf8(
            "Kategori ara — en az iki harf"));
        m_arama->setClearButtonEnabled(true);
        m_arama->setFixedWidth(360);
        m_arama->setSizePolicy(QSizePolicy::Fixed, QSizePolicy::Fixed);
        aLay->addWidget(m_arama);

        // ARA DÜĞMESİ: yazarken gecikmeli arama zaten çalışıyor, düğme
        // beklemeden aratıyor. İkisi aynı şeyi yapıyor ama kullanıcı
        // gecikmeyi bilmiyor ve bir şeye basmak istiyor.
        m_araBtn = new QPushButton(QString::fromUtf8("Ara"));
        m_araBtn->setObjectName("araBtn");
        m_araBtn->setCursor(Qt::PointingHandCursor);
        connect(m_araBtn, &QPushButton::clicked, this, [this] {
            emit aramaIstendi(m_arama->text().trimmed());
        });
        aLay->addWidget(m_araBtn);

        // ENTER DE ARATIYOR.
        connect(m_arama, &QLineEdit::returnPressed, this, [this] {
            emit aramaIstendi(m_arama->text().trimmed());
        });

        aLay->addStretch();
        lay->addWidget(aramaSatiri);
    }

    // ARAMA GECİKMELİ: her harfte sunucuya gitmek yirmi bin kategorili
    // kaynakta hem ağı hem kaynağı boşa yoruyor.
    auto *gecikme = new QTimer(this);
    gecikme->setSingleShot(true);
    gecikme->setInterval(kAramaGecikmesi);
    connect(gecikme, &QTimer::timeout, this, [this] {
        emit aramaIstendi(m_arama->text().trimmed());
    });
    connect(m_arama, &QLineEdit::textChanged, gecikme, [gecikme] {
        gecikme->start();
    });
    // Enter beklemeden gidiyor: kullanıcı yazıp durduğunda da,
    // Enter'a bastığında da aynı sonucu alıyor.
    connect(m_arama, &QLineEdit::returnPressed, this, [this, gecikme] {
        gecikme->stop();
        emit aramaIstendi(m_arama->text().trimmed());
    });

    // ── Tablo ──
    m_tablo = new QTableWidget;
    m_tablo->setObjectName("akilliTablo");
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->setShowGrid(false);
    kolonlariKur(false);
    lay->addWidget(m_tablo, 1);

    // ÇİFT TIKLAMA ALT SEVİYEYE İNİYOR.
    //
    // İŞLEMLER kolonundaki düğme kullanılmıyor: o kolon bu modda pasif
    // (ağaç düzenlenemiyor) ve gezinmeyi oraya koymak pasif bir kolonda
    // çalışan tek düğme demek olurdu.
    connect(m_tablo, &QTableWidget::cellDoubleClicked,
            this, [this](int satir, int) {
        auto *hucre = m_tablo->item(satir, kAd);
        if (!hucre) return;
        const QJsonObject kayit = hucre->data(kVeriRolu).toJsonObject();
        if (hucre->data(kAltSayiRolu).toInt() > 0) {
            emit seviyeIstendi(hucre->data(kKimlikRolu).toString());
            return;
        }
        // UÇ KATEGORİDE ÇİFT TIKLAMA "BUNU SEÇ" demek. Kategoriler
        // sayfası bunu dinlemiyor, seçme penceresi dinliyor.
        if (kayit["leaf"].toBool()) emit ucSecildi(kayit);
    });

    m_durum = new QLabel;
    m_durum->setObjectName("akilliDurum");
    m_durum->setAlignment(Qt::AlignCenter);
    m_durum->setWordWrap(true);
    m_durum->hide();
    // DURUM YAZISI ARTAN YERİ ALIYOR (stretch 1): tablo gizlendiğinde
    // boşluğu kimse almazsa QVBoxLayout onu üstteki etiketlere
    // dağıtıyor ve yerleşim bozuluyor.
    lay->addWidget(m_durum, 1);
}

void SmartCategoryBrowser::kolonlariKur(bool ucSeviye)
{
    QStringList basliklar{
        QString::fromUtf8("KATEGORİ ADI"),
        QString::fromUtf8("ALT KATEGORİLER"),
        QString::fromUtf8("ÜRÜNLER"),
        QString::fromUtf8("DURUM"),
    };
    if (ucSeviye) basliklar << QString::fromUtf8("PAZARYERİ EŞLEŞMESİ");
    basliklar << QString::fromUtf8("İŞLEMLER");

    m_tablo->setColumnCount(basliklar.size());
    m_tablo->setHorizontalHeaderLabels(basliklar);

    // BAŞLIKLAR ORTALI, kategori adı hariç. Ad sola yaslı kalıyor çünkü
    // altındaki metin de sola yaslı ve ikisi aynı hizada başlamazsa göz
    // kolonun nerede başladığını kaybediyor.
    for (int i = 0; i < basliklar.size(); ++i) {
        if (auto *h = m_tablo->horizontalHeaderItem(i)) {
            h->setTextAlignment(i == kAd ? (Qt::AlignLeft | Qt::AlignVCenter)
                                         : Qt::AlignCenter);
        }
    }

    auto *bas = m_tablo->horizontalHeader();
    bas->setHighlightSections(false);

    // GENİŞLİKLER ELLE VERİLİYOR, ResizeToContents ile değil.
    //
    // ResizeToContents yalnız HÜCRE METNİNİ ölçüyor; setCellWidget ile
    // konan düğme ve çipleri hiç görmüyor. O yüzden düğmeli kolonlar
    // metin genişliğinde kalıp içindeki yazıyı kırpıyordu — ekranda
    // "5 alt kategori →" yerine "alt kategori" görünüyordu.
    const int kDurumKolon = kUrun + 1;
    const int kEslesmeKolon = ucSeviye ? kDurumKolon + 1 : -1;
    const int kIslemKolon = basliklar.size() - 1;

    bas->setSectionResizeMode(kAd, QHeaderView::Interactive);
    bas->setSectionResizeMode(kAlt, QHeaderView::Fixed);
    bas->setSectionResizeMode(kUrun, QHeaderView::Fixed);
    bas->setSectionResizeMode(kDurumKolon, QHeaderView::Fixed);
    bas->setSectionResizeMode(kIslemKolon, QHeaderView::Fixed);

    m_tablo->setColumnWidth(kAlt, 180);
    m_tablo->setColumnWidth(kUrun, 140);
    m_tablo->setColumnWidth(kDurumKolon, 130);
    m_tablo->setColumnWidth(kIslemKolon, 180);

    // ARTAN YER: uç seviyede eşleşme kolonuna (yan yana çipler var),
    // üst seviyede kategori adına.
    if (ucSeviye) {
        bas->setSectionResizeMode(kEslesmeKolon, QHeaderView::Stretch);
        m_tablo->setColumnWidth(kAd, 260);
    } else {
        bas->setSectionResizeMode(kAd, QHeaderView::Stretch);
    }

    // SATIR YÜKSEKLİĞİ: hücrelerde düğme ve çip var, sabit küçük
    // yükseklikte kırpılıyorlardı.
    m_tablo->verticalHeader()->setDefaultSectionSize(48);
}

void SmartCategoryBrowser::seviyeyiCiz(const QJsonObject &seviye)
{
    const QJsonArray kategoriler = seviye["categories"].toArray();

    // UÇ SEVİYE EŞLEŞMEYE BAKARAK anlaşılıyor: sunucu eşleşmeyi yalnız uç
    // kategoride dolduruyor. Bağlı pazaryeri yoksa kolon hiç gelmiyor —
    // "eşleşme yok" demek yanlış olurdu, soru henüz anlamsız.
    bool ucSeviye = false;
    for (const auto &v : kategoriler) {
        if (!v.toObject()["matches"].toArray().isEmpty()) {
            ucSeviye = true;
            break;
        }
    }

    // ALT KATEGORİSİ OLANLAR ÜSTTE, UÇ KATEGORİLER ALTTA.
    //
    // Kaynak ikisini alfabetik olarak karıştırıyor ve ekranda "bir
    // inilebilir, bir inilemez" diye dönüşümlü bir liste çıkıyordu;
    // kullanıcı hangi satırın devam ettiğini her seferinde yeniden
    // okumak zorunda kalıyordu. İki öbek ayrılınca gezinme tek bakışta
    // anlaşılıyor; öbeklerin KENDİ İÇİNDEKİ sıra kaynaktan geldiği gibi
    // kalıyor (alfabetik).
    QJsonArray ustler;
    QJsonArray ucLar;
    for (const auto &v : kategoriler) {
        const QJsonObject k = v.toObject();
        if (k["child_count"].toInt() > 0) {
            ustler.append(k);
        } else {
            ucLar.append(k);
        }
    }

    m_tablo->setRowCount(0);
    kolonlariKur(ucSeviye);
    m_tablo->setRowCount(kategoriler.size());

    int satir = 0;
    for (const auto &v : ustler) satirYaz(satir++, v.toObject(), ucSeviye, false);
    for (const auto &v : ucLar)  satirYaz(satir++, v.toObject(), ucSeviye, false);

    yolSeridiniCiz(seviye);

    if (kategoriler.isEmpty()) {
        m_tablo->hide();
        m_durum->setObjectName("akilliDurum");
        m_durum->setText(QString::fromUtf8("Bu seviyede kategori yok."));
        m_durum->show();
    } else {
        m_durum->hide();
        m_tablo->show();
    }
}

void SmartCategoryBrowser::aramaSonucuCiz(const QJsonObject &sonuc)
{
    const QJsonArray kategoriler = sonuc["categories"].toArray();

    // ARAMA YALNIZ UÇ KATEGORİ DÖNDÜRÜYOR: üst kategori seçilemiyor ve
    // onu sonuçta göstermek seçilemeyecek satır göstermek olurdu. Bu
    // yüzden eşleşme kolonu arama sonucunda her zaman var.
    m_tablo->setRowCount(0);
    kolonlariKur(true);
    m_tablo->setRowCount(kategoriler.size());

    int satir = 0;
    for (const auto &v : kategoriler) {
        // YOL GÖSTERİLİYOR: "Çanta" sonucu tek başına hangi ağaçta
        // durduğunu söylemiyor.
        satirYaz(satir++, v.toObject(), true, true);
    }

    if (kategoriler.isEmpty()) {
        // SONUÇSUZ ARAMA YAZIYLA SÖYLENİYOR.
        //
        // Boş tablo "kategori kalmadı" gibi okunuyor; oysa olan şey
        // aramanın tutmaması.
        m_tablo->hide();
        m_durum->setObjectName("akilliDurum");
        m_durum->setText(QString::fromUtf8(
            "\"%1\" ile eşleşen kategori bulunamadı. Daha kısa bir "
            "parça yazmayı dene.").arg(m_arama->text().trimmed()));
        m_durum->show();
    } else {
        m_durum->hide();
        m_tablo->show();
    }
}

void SmartCategoryBrowser::hataGoster(const QString &mesaj)
{
    m_tablo->setRowCount(0);
    m_tablo->hide();
    m_durum->setObjectName("akilliDurumHata");
    m_durum->setText(mesaj);
    m_durum->show();
    // Nesne adı değişince Qt stil sayfasını kendiliğinden yenilemiyor.
    m_durum->style()->unpolish(m_durum);
    m_durum->style()->polish(m_durum);
}

void SmartCategoryBrowser::satirYaz(int satir, const QJsonObject &kategori,
                                    bool ucSeviye, bool yolGoster)
{
    const bool uc = kategori["leaf"].toBool();
    const int altSayi = kategori["child_count"].toInt();

    auto *ad = new QTableWidgetItem(yolGoster ? kategori["path"].toString()
                                              : kategori["name"].toString());
    ad->setData(kKimlikRolu, kategori["external_id"].toString());
    ad->setData(kAltSayiRolu, altSayi);
    ad->setData(kVeriRolu, kategori);
    m_tablo->setItem(satir, kAd, ad);

    // ALT KATEGORİLER HÜCRESİ BİR DÜĞME: satırın asıl eylemi aşağı
    // inmek. Önceki hâlde burada yalnız bir sayı duruyordu ve kullanıcının
    // satıra çift tıklaması gerektiğini bilmesi gerekiyordu — ekranda
    // yazmayan bir kural.
    //
    // UÇ KATEGORİDE DÜĞME YOK: inilecek yer yok, çizgi konuyor.
    if (altSayi > 0) {
        auto *inBtn = new QPushButton(
            QString::fromUtf8("%1 alt kategori  →").arg(altSayi));
        inBtn->setObjectName("altKategoriBtn");
        inBtn->setCursor(Qt::PointingHandCursor);
        const QString kimlik = kategori["external_id"].toString();
        connect(inBtn, &QPushButton::clicked, this, [this, kimlik] {
            emit seviyeIstendi(kimlik);
        });
        m_tablo->setCellWidget(satir, kAlt, hucreyeOrtala(inBtn));
    } else {
        // ÇİZGİ DEĞİL YAZI: "—" kullanıcıya veri eksik mi yoksa gerçekten
        // yok mu söylemiyordu. "Alt kategori yok" cümlesi cevabın
        // kendisi.
        auto *bos = new QTableWidgetItem(QString::fromUtf8("alt kategori yok"));
        bos->setTextAlignment(Qt::AlignCenter);
        bos->setForeground(QColor("#94A3B8"));
        m_tablo->setItem(satir, kAlt, bos);
    }

    // SIFIR ÇİZGİYLE GÖSTERİLİYOR: "0" yazmak eksik veri izlenimi
    // veriyor, oysa henüz ürün bağlanmamış kategoride doğal durum.
    const int urun = kategori["product_count"].toInt();
    auto *urunHucre = new QTableWidgetItem(
        urun > 0 ? QString::number(urun) : QString::fromUtf8("ürün yok"));
    urunHucre->setTextAlignment(Qt::AlignCenter);
    if (urun == 0) urunHucre->setForeground(QColor("#94A3B8"));
    m_tablo->setItem(satir, kUrun, urunHucre);

    // DURUM DÜZ YAZI, rozet değil.
    //
    // Rozet hücrenin tamamını kaplayan bir kutu gibi duruyordu ve kolon
    // genişledikçe kutu da genişliyordu; "üst kategori" bilgisi o kadar
    // yer hak etmiyor. Kolon dar, yazı ortalı, zemin yok.
    const int kDurumKolon = kUrun + 1;
    auto *durumHucre = new QTableWidgetItem(
        uc ? QString::fromUtf8("Uç kategori")
           : QString::fromUtf8("Üst kategori"));
    durumHucre->setTextAlignment(Qt::AlignCenter);
    durumHucre->setForeground(uc ? QColor("#0369A1") : QColor("#64748B"));
    m_tablo->setItem(satir, kDurumKolon, durumHucre);

    int sonrakiKolon = kDurumKolon + 1;
    if (ucSeviye) {
        m_tablo->setCellWidget(satir, sonrakiKolon, eslesmeHucresi(kategori));
        ++sonrakiKolon;
    }

    // İŞLEMLER PASİF: ağaç pazaryerinden geliyor, bizde değişmiyor.
    // Düğmeler HİÇ GÖSTERİLMİYOR değil, PASİF gösteriliyor: kolonun
    // sistem modunda dolu olduğunu ve burada neden dolu olmadığını
    // kullanıcı ancak böyle anlıyor. Pasif olmaları okunmaz olmaları
    // demek değil — yazıları tam okunur.
    const QString sebep = QString::fromUtf8(
        "Akıllı kaynakta ağaç düzenlenemiyor. Kendi ağacını kurmak için "
        "Kategori Ayarları'ndan sistem kategorisine geç.");

    auto *islemKap = new QWidget;
    islemKap->setObjectName("hucreKap");
    auto *islemLay = new QHBoxLayout(islemKap);
    islemLay->setContentsMargins(6, 0, 6, 0);
    islemLay->setSpacing(6);
    islemLay->addStretch();

    auto *duzelt = new QPushButton(QString::fromUtf8("Düzenle"));
    duzelt->setObjectName("tabloIslemBtn");
    duzelt->setEnabled(false);
    duzelt->setToolTip(sebep);
    islemLay->addWidget(duzelt);

    auto *sil = new QPushButton(QString::fromUtf8("Sil"));
    sil->setObjectName("tabloSilBtn");
    sil->setEnabled(false);
    sil->setToolTip(sebep);
    islemLay->addWidget(sil);

    islemLay->addStretch();
    m_tablo->setCellWidget(satir, sonrakiKolon, islemKap);
}

// hucreyeOrtala, bir widget'ı hücrenin ortasına yerleştiren kap üretir.
//
// DOĞRUDAN setCellWidget YETMİYOR: widget hücreyi baştan sona dolduruyor
// ve düğme hücre kadar genişliyor. Kap, düğmeyi kendi boyunda tutup
// ortalıyor.
QWidget *SmartCategoryBrowser::hucreyeOrtala(QWidget *ic)
{
    auto *kap = new QWidget;
    kap->setObjectName("hucreKap");
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(8, 0, 8, 0);
    lay->setSpacing(0);
    lay->addStretch();
    lay->addWidget(ic);
    lay->addStretch();
    return kap;
}

// eslesmeHucresi, pazaryeri çiplerini yan yana dizer.
//
// HER PAZARYERİ LİSTEDE, eşleşmesi olmayan da. Sönük duran bir çip
// "burada karşılık yok" diyor; çip hiç çizilmeseydi kullanıcı o
// pazaryerini aklından çıkarırdı ve ilan açarken şaşırırdı.
QWidget *SmartCategoryBrowser::eslesmeHucresi(const QJsonObject &kategori)
{
    auto *kap = new QWidget;
    kap->setObjectName("hucreKap");
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(10, 0, 10, 0);
    lay->setSpacing(6);

    const QJsonArray eslesmeler = kategori["matches"].toArray();
    const CategoryMatchSummary ozet = summarizeCategoryMatches(kategori);

    for (const auto &v : eslesmeler) {
        const QJsonObject m = v.toObject();
        const QString pazaryeri = m["marketplace"].toString();

        auto *cip = new QLabel(pazaryeriAdi(pazaryeri));
        cip->setObjectName("eslesmeCipi");
        // DURUM ÇİPİN RENGİNİ BELİRLİYOR (ADR-0046 §3): kesin eşleşme
        // yeşil, varsayılan amber, karşılığı olmayan ve elle seçilecek
        // kırmızı, hiç satırı olmayan sönük.
        cip->setProperty("durum", m["status"].toString(
            m["matched"].toBool() ? QStringLiteral("resolved")
                                  : QStringLiteral("unmapped")));

        QString ipucu = m["name"].toString();
        if (ipucu.isEmpty()) ipucu = QString::fromUtf8("karşılık yok");
        if (!m["required_attribute"].toString().isEmpty()) {
            ipucu += QString::fromUtf8("  ·  %1 bekleniyor")
                         .arg(m["required_attribute"].toString());
        }
        cip->setToolTip(ipucu);
        lay->addWidget(cip);
    }

    // UYARI ÇİPİ EN SONDA: eşleşmeyi değiştirmiyor, yanında duruyor
    // (ADR-0046 §4).
    if (!ozet.note.isEmpty()) {
        auto *uyari = new QLabel(QString::fromUtf8("uyarı"));
        uyari->setObjectName("eslesmeCipi");
        uyari->setProperty("durum", QStringLiteral("default"));
        uyari->setToolTip(ozet.note);
        lay->addWidget(uyari);
    }

    lay->addStretch();
    return kap;
}

// pazaryeriAdi, pazaryeri kodunu ekranda görünen adına çevirir.
QString SmartCategoryBrowser::pazaryeriAdi(const QString &kod)
{
    if (kod == QLatin1String("hepsiburada")) return QStringLiteral("Hepsiburada");
    if (kod == QLatin1String("n11")) return QStringLiteral("N11");
    if (kod == QLatin1String("pazarama")) return QStringLiteral("Pazarama");
    if (kod == QLatin1String("trendyol")) return QStringLiteral("Trendyol");
    return kod;
}

QJsonObject SmartCategoryBrowser::secilenSatir() const
{
    const int satir = m_tablo->currentRow();
    if (satir < 0) return {};
    auto *hucre = m_tablo->item(satir, kAd);
    if (!hucre) return {};
    return hucre->data(kVeriRolu).toJsonObject();
}

void SmartCategoryBrowser::yolSeridiniCiz(const QJsonObject &seviye)
{
    // Eski şerit sökülüyor. hide() + deleteLater(): silinen widget olay
    // döngüsü dönene kadar ebeveynin çocuğu olarak duruyor ve sayım
    // yapan ekran testi onu da sayıyor.
    while (QLayoutItem *item = m_yolLay->takeAt(0)) {
        if (QWidget *w = item->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete item;
    }

    const QJsonArray yol = seviye["breadcrumb"].toArray();

    // GERİ DÜĞMESİNİN HEDEFİ: yolun SONDAN BİR ÖNCEKİ basamağı. Kökte
    // ya da birinci seviyede hedef boş, yani köke dönülüyor; kökteyken
    // düğme pasif.
    m_ustKimlik.clear();
    if (yol.size() >= 2) {
        m_ustKimlik = yol[yol.size() - 2].toObject()["external_id"].toString();
    }
    if (m_geriBtn) {
        m_geriBtn->setEnabled(!yol.isEmpty());
        m_geriBtn->setVisible(!yol.isEmpty());
    }

    // KATEGORİ SAYISI YOL ŞERİDİNİN KÖKÜNDE. Sayfanın tepesinde ayrı bir
    // etiket olarak dururken hangi seviyeye ait olduğu belli değildi;
    // burada "bu seviyede kaç kategori var" sorusunun cevabı olarak
    // duruyor.
    const int sayi = seviye["categories"].toArray().size();
    QString kokYazi = QString::fromUtf8("Tüm Kategoriler");
    if (yol.isEmpty() && sayi > 0) {
        kokYazi += QString::fromUtf8("  (%1 kategori)").arg(sayi);
    }

    auto *kok = new QPushButton(kokYazi);
    kok->setObjectName(yol.isEmpty() ? "yolSon" : "yolKok");
    kok->setCursor(Qt::PointingHandCursor);
    kok->setFlat(true);
    kok->setEnabled(!yol.isEmpty());
    connect(kok, &QPushButton::clicked, this, [this] {
        emit seviyeIstendi(QString());
    });
    m_yolLay->addWidget(kok);

    for (int i = 0; i < yol.size(); ++i) {
        const QJsonObject adim = yol[i].toObject();
        const bool sonuncu = i == yol.size() - 1;

        auto *ayrac = new QLabel(QString::fromUtf8("›"));
        ayrac->setObjectName("yolAyrac");
        m_yolLay->addWidget(ayrac);

        QString adimYazi = adim["name"].toString();
        if (sonuncu && sayi > 0) {
            adimYazi += QString::fromUtf8("  (%1 kategori)").arg(sayi);
        }
        auto *dugme = new QPushButton(adimYazi);
        // SON BASAMAK TIKLANMIYOR: zaten orada duruyoruz ve tıklanabilir
        // görünmesi aynı yere gitmeyi öneriyor.
        dugme->setObjectName(sonuncu ? "yolSon" : "yolAdim");
        dugme->setFlat(true);
        dugme->setEnabled(!sonuncu);
        if (!sonuncu) {
            dugme->setCursor(Qt::PointingHandCursor);
            const QString kimlik = adim["external_id"].toString();
            connect(dugme, &QPushButton::clicked, this, [this, kimlik] {
                emit seviyeIstendi(kimlik);
            });
        }
        m_yolLay->addWidget(dugme);
    }

    m_yolLay->addStretch();
}
