// ROL:     DRIVING ADAPTER
//          Aktarım Şablonları ekranı.
// KALIP:   -

#include "transfertemplatepage.h"

#include "apiclient.h"
#include "dialogs.h"

#include <QComboBox>
#include <QFrame>
#include <QGridLayout>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPointer>
#include <QPushButton>
#include <QResizeEvent>
#include <QScrollArea>
#include <QTableWidget>
#include <QVBoxLayout>

namespace {

// kEylemKolonu, Güncelle + Sil düğmelerinin kolonu.
//
// SABİT GENİŞLİK: iki düğmenin yazısı kırpılmadan sığıyor.
constexpr int kEylemGenislik = 232;

// kEnFazlaKolonOrani, bir kolonun tablo genişliğinde alabileceği en
// büyük pay.
//
// Tek kolonun sayfayı yemesi, geri kalan kolonları okunamaz hâle
// getiriyordu.
constexpr double kEnFazlaKolonOrani = 0.38;

} // namespace

TransferTemplatePage::TransferTemplatePage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void TransferTemplatePage::araYuzuKur()
{
    setStyleSheet(QStringLiteral(R"(
        /* ZEMİN YALNIZ SAYFANIN KENDİSİNDE: bütün QWidget'lara zemin
           verildiğinde kartın içindeki yardımcı kaplar da gri boyanıyor
           ve beyaz kartın üstünde gri şeritler çıkıyordu. */
        TransferTemplatePage { background:#F5F7FA; }
        #pageTitle    { color:#1A2332; font-size:22px; font-weight:800; }
        #pageSubtitle { color:#64748B; font-size:13px; }
        #kart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #kartBaslik { color:#64748B; font-size:11px; font-weight:800;
                      letter-spacing:0.6px; }
        #alanEtiket { color:#334155; font-size:12px; font-weight:700; }
        #ipucu      { color:#94A3B8; font-size:11px; }
        #bosDurum   { color:#64748B; font-size:13px; }

        /* min-height ZORUNLU: en az boyut söylenmezse dar pencerede
           kutular yassılıp yazıyı kırpıyor. */
        QLineEdit#formInput, QComboBox#formInput {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:9px 12px; font-size:13px; min-height:18px;
        }
        QLineEdit#formInput:focus { border:1px solid #2F6FED; }
        QComboBox#formInput::drop-down { border:none; width:26px; }

        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:10px; font-size:13px; color:#1A2332;
            gridline-color:transparent;
        }
        QHeaderView::section {
            background:#F8FAFC; color:#64748B; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:9px 8px; font-size:11px; font-weight:800;
        }

        /* HOVER RENGİ İLE YAZI RENGİ AYNI DEĞİL: aynı olduğunda üzerine
           gelinen düğmenin yazısı kayboluyor. */
        QPushButton#primaryBtn {
            background:#0EA5E9; color:#FFFFFF; border:none;
            border-radius:9px; padding:10px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#primaryBtn:hover { background:#0284C7; color:#FFFFFF; }
        QPushButton#primaryBtn:disabled { background:#CBD5E1; color:#64748B; }
        QPushButton#secondaryBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:10px 18px; font-size:13px; font-weight:600;
        }
        QPushButton#secondaryBtn:hover { background:#F3F6FA; color:#0F172A; }
        QPushButton#kucukBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:7px;
            padding:6px 12px; font-size:12px; font-weight:600;
        }
        QPushButton#kucukBtn:hover { background:#F1F5F9; color:#0F172A; }
        QPushButton#tehlikeBtn {
            background:#FFFFFF; color:#DC2626;
            border:1px solid #FCA5A5; border-radius:7px;
            padding:6px 12px; font-size:12px; font-weight:600;
        }
        QPushButton#tehlikeBtn:hover { background:#FEF2F2; color:#991B1B; }

        #hataSatiri   { color:#DC2626; font-size:12px; }
        #basariSatiri { color:#047857; font-size:12px; font-weight:600; }
        #bilgiKutu {
            color:#92400E; background:#FFFBEB; border:1px solid #FDE68A;
            border-radius:10px; padding:10px 13px; font-size:12px;
        }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(28, 24, 28, 20);
    kok->setSpacing(14);

    m_baslik = new QLabel(QString::fromUtf8("Aktarım Şablonları"));
    m_baslik->setObjectName("pageTitle");
    m_baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    kok->addWidget(m_baslik);

    m_altYazi = new QLabel(QString::fromUtf8(
        "Kargo firması, depo adresi ve hazırlık süresi her üründe "
        "yeniden yazılmayacak kadar sabit, ama her satıcıda farklı. "
        "Şablon bu bilgiyi bir kez tanımlıyor."));
    m_altYazi->setObjectName("pageSubtitle");
    m_altYazi->setWordWrap(true);
    m_altYazi->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    kok->addWidget(m_altYazi);

    // ── Ekleme formu ──
    {
        auto *kart = new QWidget;
        kart->setObjectName("kart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(22, 18, 22, 20);
        kLay->setSpacing(14);

        auto *b = new QLabel(QString::fromUtf8("ŞABLON EKLE"));
        b->setObjectName("kartBaslik");
        b->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        kLay->addWidget(b);

        auto *izgara = new QGridLayout;
        izgara->setHorizontalSpacing(22);
        izgara->setVerticalSpacing(14);
        izgara->setColumnStretch(0, 1);
        izgara->setColumnStretch(1, 1);
        izgara->setColumnStretch(2, 1);

        auto alanKutusu = [](const QString &etiket, QWidget *alan) {
            auto *kap = new QWidget;
            auto *lay = new QVBoxLayout(kap);
            lay->setContentsMargins(0, 0, 0, 0);
            lay->setSpacing(6);
            auto *e = new QLabel(etiket);
            e->setObjectName("alanEtiket");
            e->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
            lay->addWidget(e);
            lay->addWidget(alan);
            return kap;
        };

        // SATICI EN BAŞTA: şablon satıcı × kanal başına ve geri kalan
        // her alan o satıcının kanal panelindeki tanımlara bakıyor.
        // Satıcı seçilmeden formun altı anlamsız.
        m_satici = new QComboBox;
        m_satici->setObjectName("formInput");
        m_satici->setView(new QListView);
        m_satici->setToolTip(QString::fromUtf8(
            "Şablon bir satıcıya ait: depo adresi ve kargo anlaşması "
            "satıcının kendi kanal panelinden geliyor."));
        izgara->addWidget(
            alanKutusu(QString::fromUtf8("Satıcı *"), m_satici),
            0, 0, Qt::AlignTop);

        m_ad = new QLineEdit;
        m_ad->setObjectName("formInput");
        m_ad->setPlaceholderText(QString::fromUtf8("örn. Ana Depo — Standart"));
        izgara->addWidget(
            alanKutusu(QString::fromUtf8("Şablon Adı *"), m_ad),
            0, 1, Qt::AlignTop);

        kLay->addLayout(izgara);

        // ── KANALDAN GELEN ALANLAR ──
        auto *semaBaslik = new QLabel(
            QString::fromUtf8("PAZARYERİNİN İSTEDİĞİ ALANLAR"));
        semaBaslik->setObjectName("kartBaslik");
        semaBaslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        kLay->addWidget(semaBaslik);

        m_alanKap = new QWidget;
        m_alanLay = new QVBoxLayout(m_alanKap);
        m_alanLay->setContentsMargins(0, 0, 0, 0);
        m_alanLay->setSpacing(12);
        kLay->addWidget(m_alanKap);

        m_hata = new QLabel;
        m_hata->setObjectName("hataSatiri");
        m_hata->setWordWrap(true);
        m_hata->hide();
        kLay->addWidget(m_hata);

        m_basari = new QLabel;
        m_basari->setObjectName("basariSatiri");
        m_basari->setWordWrap(true);
        m_basari->hide();
        kLay->addWidget(m_basari);

        auto *dugmeler = new QHBoxLayout;
        dugmeler->setSpacing(10);
        dugmeler->addStretch();

        m_vazgecBtn = new QPushButton(QString::fromUtf8("Formu Temizle"));
        m_vazgecBtn->setObjectName("secondaryBtn");
        m_vazgecBtn->setCursor(Qt::PointingHandCursor);
        connect(m_vazgecBtn, &QPushButton::clicked, this,
                [this] { formuTemizle(); });
        dugmeler->addWidget(m_vazgecBtn);

        m_kaydetBtn = new QPushButton(QString::fromUtf8("Şablonu Kaydet"));
        m_kaydetBtn->setObjectName("primaryBtn");
        m_kaydetBtn->setCursor(Qt::PointingHandCursor);
        connect(m_kaydetBtn, &QPushButton::clicked, this,
                &TransferTemplatePage::kaydet);
        dugmeler->addWidget(m_kaydetBtn);

        kLay->addLayout(dugmeler);
        kok->addWidget(kart);
    }

    // ── Liste ──
    {
        auto *kart = new QWidget;
        kart->setObjectName("kart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QVBoxLayout(kart);
        kLay->setContentsMargins(22, 18, 22, 20);
        kLay->setSpacing(12);

        auto *b = new QLabel(QString::fromUtf8("TANIMLI ŞABLONLAR"));
        b->setObjectName("kartBaslik");
        b->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        kLay->addWidget(b);

        // BOŞ LİSTE YAZIYLA SÖYLENİYOR: boş tablo "veri gelmedi" diye
        // okunuyor.
        m_bos = new QLabel(QString::fromUtf8(
            "Bu kanalda tanımlı şablon yok. Şablonu olmayan satıcıya "
            "gönderim hazırlanmıyor; üstteki formdan bir şablon ekle."));
        m_bos->setObjectName("bosDurum");
        m_bos->setWordWrap(true);
        m_bos->setAlignment(Qt::AlignCenter);
        kLay->addWidget(m_bos, 1);

        m_tablo = new QTableWidget(0, 3);
        m_tablo->setHorizontalHeaderLabels({
            QString::fromUtf8("SATICI"),
            QString::fromUtf8("ŞABLON"),
            QString(),
        });
        m_tablo->verticalHeader()->setVisible(false);
        m_tablo->setShowGrid(false);
        m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
        m_tablo->verticalHeader()->setDefaultSectionSize(46);
        m_tablo->horizontalHeader()->setSectionResizeMode(
            QHeaderView::Fixed);
        m_tablo->hide();
        kLay->addWidget(m_tablo, 1);

        kok->addWidget(kart, 1);
    }
}

void TransferTemplatePage::resizeEvent(QResizeEvent *olay)
{
    QWidget::resizeEvent(olay);
    kolonlariOlcekle();
}

void TransferTemplatePage::kolonlariOlcekle()
{
    if (!m_tablo) return;
    const int kolon = m_tablo->columnCount();
    if (kolon < 2) return;

    const int genislik = m_tablo->viewport()->width();
    if (genislik <= 0) return;

    const int kalan = qMax(80, genislik - kEylemGenislik);
    const int pay = qMin(static_cast<int>(genislik * kEnFazlaKolonOrani),
                         kalan / (kolon - 1));
    for (int k = 0; k < kolon - 1; ++k) m_tablo->setColumnWidth(k, pay);
    m_tablo->setColumnWidth(kolon - 1, kEylemGenislik);
}

void TransferTemplatePage::kanaliAc(const QString &kanal,
                                    const QString &kanalAdi,
                                    const QString &sellerId)
{
    m_kanal = kanal;
    m_kanalAdi = kanalAdi;
    m_sellerId = sellerId;
    m_baslik->setText(QString::fromUtf8("Aktarım Şablonları — %1")
                          .arg(kanalAdi.isEmpty() ? kanal : kanalAdi));
    formuTemizle();

    // KİMLİĞİN ÇAĞRI ÖNCESİNDE ELDE OLUP OLMADIĞI BURADA SAKLANIYOR:
    // satıcı yanıtı aynı karede gelebiliyor (sahte sunucu, önbellek) ve
    // o yanıt kimliği çözüyor. Sonradan m_sellerId'ye bakmak listeyi
    // iki kere istetirdi.
    const bool kimlikVardi = !m_sellerId.isEmpty();

    // SATICI LİSTESİ HER HÂLÜKÂRDA İSTENİYOR: hem satıcı kutusunu
    // dolduruyor hem de kimliği çözüyor.
    saticilariYukle();

    // KİMLİK ELDEYSE LİSTE HEMEN İSTENİYOR. Elde yoksa istek satıcı
    // yanıtı geldikten sonra atılıyor.
    if (kimlikVardi) yenile();
}

void TransferTemplatePage::yenile()
{
    if (m_kanal.isEmpty() || m_sellerId.isEmpty()) return;
    m_api->listCatalogTransferTemplates(m_sellerId, m_kanal, QString(),
        [this, kendim = QPointer<TransferTemplatePage>(this)]
        (bool ok, QJsonObject yanit) {
        if (!kendim || !ok) return;
        sablonlariCiz(yanit);
    });
}

// saticilariYukle, satıcı listesini sunucudan ister.
//
// KİMLİK BEKLEMİYOR. Önceki hâlinde m_sellerId boşsa erken dönüyordu;
// menüden girilen yolda kimlik zaten boş olduğu için satıcı kutusu hiç
// dolmuyor, kanal alanları hiç çizilmiyor ve Kaydet "satıcı seçilmedi"
// diyordu. Çözüm: kimliği de bu çağrı getiriyor.
void TransferTemplatePage::saticilariYukle()
{
    m_api->listCatalogSellers(
        [this, kendim = QPointer<TransferTemplatePage>(this)]
        (bool ok, QJsonArray saticilar) {
        if (!kendim) return;
        saticilariCiz(ok ? saticilar : QJsonArray());
    });
}

void TransferTemplatePage::saticilariCiz(const QJsonArray &saticilar)
{
    m_satici->clear();

    if (saticilar.isEmpty()) {
        // SESSİZ BOŞ KUTU YOK: sebep kutunun içinde yazıyor.
        m_satici->addItem(QString::fromUtf8(
            "satıcı listesi okunamadı"), QString());
        m_satici->setEnabled(false);
        m_hata->setText(QString::fromUtf8(
            "Satıcı listesi okunamadı; şablon kaydedilemez. Sunucuya "
            "ulaşılamıyor olabilir."));
        m_hata->show();
        return;
    }

    m_satici->setEnabled(true);
    for (const auto &v : saticilar) {
        const QJsonObject o = v.toObject();
        m_satici->addItem(o["name"].toString(), o["id"].toString());
    }

    // LİSTE GELDİ: varsa önceki denemenin "okunamadı" uyarısı kalkıyor.
    // Bu çağrı yalnız sayfa açılırken yapılıyor; kullanıcının kayıt
    // hatasını silme riski yok.
    m_hata->hide();

    // SAYFA KİMLİĞİ KENDİ ÇÖZÜYOR: menüden girilen yolda çağıranın
    // elinde kimlik yok. İlk kayıt alınıyor ve liste o kimlikle
    // isteniyor.
    if (m_sellerId.isEmpty()) {
        m_sellerId = saticilar[0].toObject()["id"].toString();
        yenile();
    }
}

void TransferTemplatePage::sablonlariCiz(const QJsonObject &yanit)
{
    m_sema = yanit["schema"].toArray();

    // ── Form alanları ŞEMADAN üretiliyor ──
    while (QLayoutItem *p = m_alanLay->takeAt(0)) {
        if (QWidget *w = p->widget()) {
            w->hide();
            w->deleteLater();
        }
        delete p;
    }
    m_alanlar.clear();

    if (m_sema.isEmpty()) {
        auto *bos = new QLabel(QString::fromUtf8(
            "Bu kanalın şablon şeması okunamadı. Şema gelmeden hangi "
            "alanların sorulacağı bilinemiyor."));
        bos->setObjectName("bosDurum");
        bos->setWordWrap(true);
        m_alanLay->addWidget(bos);
    }

    for (const auto &fv : m_sema) {
        const QJsonObject f = fv.toObject();
        auto *satir = new QWidget;
        auto *sLay = new QHBoxLayout(satir);
        sLay->setContentsMargins(0, 0, 0, 0);
        sLay->setSpacing(12);

        QString etiket = f["label"].toString();
        if (etiket.isEmpty()) etiket = f["key"].toString();
        if (f["required"].toBool()) etiket += QString::fromUtf8(" *");

        auto *e = new QLabel(etiket);
        e->setObjectName("alanEtiket");
        e->setFixedWidth(260);
        e->setWordWrap(true);
        sLay->addWidget(e, 0, Qt::AlignTop);

        const QString ipucu = f["hint"].toString();
        const QJsonArray secenekler = f["options"].toArray();
        QWidget *alan = nullptr;
        if (!secenekler.isEmpty()) {
            auto *kutu = new QComboBox;
            kutu->setObjectName("formInput");
            kutu->setView(new QListView);
            kutu->addItem(QString::fromUtf8("— seç —"), QString());
            for (const auto &ov : secenekler) {
                const QJsonObject o = ov.toObject();
                kutu->addItem(o["label"].toString(), o["value"].toString());
            }
            alan = kutu;
        } else {
            auto *kutu = new QLineEdit;
            kutu->setObjectName("formInput");
            alan = kutu;
        }
        alan->setToolTip(ipucu);

        // AÇIKLAMA KUTUNUN ALTINDA, GÖRÜNÜR DURUYOR. Yalnız ipucu
        // metni olarak verildiğinde "bu kimlik pazaryeri panelinden
        // alınır" gibi alanın tek açıklaması fareyi üzerinde tutmayan
        // kullanıcıya hiç ulaşmıyordu.
        auto *sutun = new QWidget;
        auto *sutunLay = new QVBoxLayout(sutun);
        sutunLay->setContentsMargins(0, 0, 0, 0);
        sutunLay->setSpacing(4);
        sutunLay->addWidget(alan);
        if (!ipucu.isEmpty()) {
            auto *a = new QLabel(ipucu);
            a->setObjectName("ipucu");
            a->setWordWrap(true);
            a->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
            sutunLay->addWidget(a);
        }
        sLay->addWidget(sutun, 1);

        m_alanlar.insert(f["key"].toString(), alan);
        m_alanLay->addWidget(satir);
    }

    // ── Liste: SATICI · ŞABLON · kanala özel kolonlar · eylemler ──
    //
    // SATICI EN BAŞTA, formdaki sırayla aynı: aynı satıcının şablonları
    // yan yana okunuyor. Kanala özel kolonlar da şemanın sırasını
    // izliyor — kargo firması önce, süre ve desi sonra.
    const QJsonArray sablonlar = yanit["templates"].toArray();

    QStringList basliklar;
    basliklar << QString::fromUtf8("SATICI") << QString::fromUtf8("ŞABLON");
    QStringList anahtarlar;
    for (const auto &fv : m_sema) {
        const QJsonObject f = fv.toObject();
        QString etiket = f["label"].toString();
        if (etiket.isEmpty()) etiket = f["key"].toString();
        basliklar << etiket.toUpper();
        anahtarlar << f["key"].toString();
    }
    basliklar << QString();

    m_tablo->clear();
    m_tablo->setRowCount(0);
    m_tablo->setColumnCount(basliklar.size());
    m_tablo->setHorizontalHeaderLabels(basliklar);
    m_tablo->horizontalHeader()->setSectionResizeMode(QHeaderView::Fixed);

    for (const auto &tv : sablonlar) {
        const QJsonObject t = tv.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        QString saticiAdi = t["target_name"].toString();
        if (saticiAdi.isEmpty()) {
            saticiAdi = QString::fromUtf8("satıcı adı okunamadı");
        }
        m_tablo->setItem(row, 0, new QTableWidgetItem(saticiAdi));
        m_tablo->setItem(row, 1, new QTableWidgetItem(t["name"].toString()));

        const QJsonObject alanlar = t["fields"].toObject();
        for (int k = 0; k < anahtarlar.size(); ++k) {
            QString deger = alanlar[anahtarlar[k]].toString();
            if (deger.isEmpty()) deger = QString::fromUtf8("girilmedi");
            auto *h = new QTableWidgetItem(deger);
            h->setTextAlignment(Qt::AlignCenter);
            m_tablo->setItem(row, 2 + k, h);
        }

        auto *eylem = new QWidget;
        auto *eLay = new QHBoxLayout(eylem);
        eLay->setContentsMargins(6, 4, 6, 4);
        eLay->setSpacing(6);

        auto *guncelle = new QPushButton(QString::fromUtf8("Güncelle"));
        guncelle->setObjectName("kucukBtn");
        guncelle->setCursor(Qt::PointingHandCursor);
        connect(guncelle, &QPushButton::clicked, this, [this, t] {
            // DÜZELTME FORMU AYNI FORM: ikinci bir pencere açmak aynı
            // alanların iki kopyasını doğururdu.
            m_duzeltilenId = t["id"].toString();
            m_ad->setText(t["name"].toString());
            const int si = m_satici->findData(t["target_partner_id"].toString());
            if (si >= 0) m_satici->setCurrentIndex(si);
            const QJsonObject alan = t["fields"].toObject();
            for (auto it = m_alanlar.begin(); it != m_alanlar.end(); ++it) {
                const QString deger = alan[it.key()].toString();
                if (auto *le = qobject_cast<QLineEdit *>(it.value())) {
                    le->setText(deger);
                } else if (auto *cb = qobject_cast<QComboBox *>(it.value())) {
                    const int i = cb->findData(deger);
                    if (i >= 0) cb->setCurrentIndex(i);
                }
            }
            m_kaydetBtn->setText(QString::fromUtf8("Şablonu Güncelle"));
        });
        eLay->addWidget(guncelle);

        auto *sil = new QPushButton(QString::fromUtf8("Sil"));
        sil->setObjectName("tehlikeBtn");
        sil->setCursor(Qt::PointingHandCursor);
        sil->setToolTip(QString::fromUtf8(
            "Şablonu kullanan ürün seçimi silinmiyor, yalnız şablonsuz "
            "kalıyor."));
        connect(sil, &QPushButton::clicked, this, [this, t] {
            m_api->deleteCatalogTransferTemplate(
                t["id"].toString(), m_sellerId,
                [this, kendim = QPointer<TransferTemplatePage>(this)]
                (bool ok, QString hata) {
                if (!kendim) return;
                if (!ok) {
                    m_hata->setText(hata.isEmpty()
                        ? QString::fromUtf8("Şablon silinemedi.") : hata);
                    m_hata->show();
                    return;
                }
                yenile();
            });
        });
        eLay->addWidget(sil);

        m_tablo->setCellWidget(row, basliklar.size() - 1, eylem);
    }

    const bool dolu = m_tablo->rowCount() > 0;
    m_tablo->setVisible(dolu);
    m_bos->setVisible(!dolu);
    kolonlariOlcekle();
}

QWidget *TransferTemplatePage::alan(const QString &anahtar) const
{
    return m_alanlar.value(anahtar, nullptr);
}

void TransferTemplatePage::formuTemizle()
{
    m_duzeltilenId.clear();
    m_ad->clear();
    // SATICI SIFIRLANMIYOR: listedeki ilk satıcı seçili kalıyor. Tek
    // satıcılı kurulumda kullanıcıya her kayıttan sonra aynı satıcıyı
    // yeniden seçtirmenin anlamı yok.
    for (auto it = m_alanlar.begin(); it != m_alanlar.end(); ++it) {
        if (auto *le = qobject_cast<QLineEdit *>(it.value())) le->clear();
        else if (auto *cb = qobject_cast<QComboBox *>(it.value())) {
            cb->setCurrentIndex(0);
        }
    }
    m_hata->hide();
    m_basari->hide();
    m_kaydetBtn->setText(QString::fromUtf8("Şablonu Kaydet"));
}

QJsonObject TransferTemplatePage::alanDegerleri(QString *hata) const
{
    QJsonObject alanlar;
    for (const auto &fv : m_sema) {
        const QJsonObject f = fv.toObject();
        const QString anahtar = f["key"].toString();
        QWidget *w = m_alanlar.value(anahtar, nullptr);
        if (!w) continue;
        QString deger;
        if (auto *le = qobject_cast<QLineEdit *>(w)) {
            deger = le->text().trimmed();
        } else if (auto *cb = qobject_cast<QComboBox *>(w)) {
            deger = cb->currentData().toString();
        }
        if (deger.isEmpty() && f["required"].toBool()) {
            QString etiket = f["label"].toString();
            if (etiket.isEmpty()) etiket = anahtar;
            *hata = QString::fromUtf8("%1 zorunlu: pazaryeri bu alanı "
                                      "istiyor.").arg(etiket);
            return {};
        }
        if (!deger.isEmpty()) alanlar[anahtar] = deger;
    }
    return alanlar;
}

void TransferTemplatePage::kaydet()
{
    m_basari->hide();

    const QString ad = m_ad->text().trimmed();
    if (ad.isEmpty()) {
        m_hata->setText(QString::fromUtf8("Şablon adı zorunlu."));
        m_hata->show();
        return;
    }

    // SATICISIZ ŞABLON REDDEDİLİYOR: hangi depodan çıkacağını
    // söyleyemiyor.
    const QString satici = m_satici->currentData().toString();
    if (satici.isEmpty()) {
        m_hata->setText(QString::fromUtf8(
            "Satıcı seçilmeden şablon kaydedilmiyor: depo adresi ve "
            "kargo anlaşması satıcının kendi kanal panelinden geliyor."));
        m_hata->show();
        return;
    }

    QString alanHatasi;
    QJsonObject alanlar = alanDegerleri(&alanHatasi);
    if (!alanHatasi.isEmpty()) {
        m_hata->setText(alanHatasi);
        m_hata->show();
        return;
    }
    m_hata->hide();

    QJsonObject istek;
    istek["seller_id"] = m_sellerId;
    istek["target_partner_id"] = satici;
    istek["channel"] = m_kanal;
    istek["name"] = ad;
    istek["fields"] = alanlar;

    auto bitti = [this, kendim = QPointer<TransferTemplatePage>(this)]
                 (bool ok, QJsonObject, QString hata) {
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Şablon kaydedilemedi.") : hata);
            m_hata->show();
            return;
        }
        // SIRA ÖNEMLİ: formuTemizle başarı satırını da gizliyor. Önce
        // form temizleniyor, mesaj sonra yazılıyor — tersi hâlinde
        // "kaydedildi" yazısı aynı karede kayboluyordu.
        //
        // YENİ SAYFA AÇILMIYOR: aynı sayfada form boşalıyor ve liste
        // tazeleniyor. Kullanıcı arka arkaya şablon ekleyebiliyor.
        formuTemizle();
        m_basari->setText(QString::fromUtf8(
            "Şablon kaydedildi. Liste tazelendi; yeni şablon için form "
            "boşaltıldı."));
        m_basari->show();
        yenile();
    };

    if (m_duzeltilenId.isEmpty()) {
        m_api->createCatalogTransferTemplate(istek, bitti);
    } else {
        m_api->updateCatalogTransferTemplate(m_duzeltilenId, istek, bitti);
    }
}
