// ROL:     DRIVING ADAPTER
//          Ana kalem düzeltme sayfasının uygulaması.
// KALIP:   -

#include "itemgroupdetailpage.h"
#include "apiclient.h"
#include "dialogs.h"

#include <QComboBox>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QPointer>
#include <QPushButton>
#include <QTableWidget>
#include <QVBoxLayout>

namespace {

const int kSatirYuksekligi = 48;
const int kSatirDugmeYuksekligi = 28;

enum Kolon {
    KolonAd     = 0,
    KolonStok   = 1,
    KolonBarkod = 2,
    KolonBirim  = 3,
    KolonStokMiktar = 4,
    KolonToplam = 5,
    KolonIslem  = 6,
    KolonSayisi = 7,
};

// sayfaStili, bu sayfanın BÜTÜN görünüm kuralları, tek çağrıda.
//
// Her setStyleSheet çağrısı o pencerenin ve altındaki bütün pencerelerin
// stilini baştan hesaplatıyor; satır başına çağrı yapılsaydı liste görünür
// şekilde kasardı.
QString sayfaStili()
{
    return QStringLiteral(R"(
        #anaKalemDetay { background: transparent; }

        #ustKart {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #alanEtiket { color:#64748B; font-size:11px; font-weight:800;
                      letter-spacing:0.5px; }
        #toplamYazi { color:#065F46; background:#ECFDF5;
                      border:1px solid #A7F3D0; border-radius:10px;
                      padding:9px 16px; font-size:15px; font-weight:800; }
        #toplamYazi[bos="true"] { color:#94A3B8; background:#F8FAFC;
                                  border:1px solid #E2E8F0;
                                  font-weight:600; font-size:13px; }
        #bolumBaslik { color:#0F172A; font-size:15px; font-weight:800; }
        #bolumNot    { color:#64748B; font-size:12px; }
        #listeBos    { color:#94A3B8; font-size:13px; padding:40px; }
        #hataSatiri  { color:#B91C1C; background:#FEF2F2;
                       border:1px solid #FECACA; border-radius:8px;
                       padding:9px 12px; font-size:12px; font-weight:600; }

        QLineEdit#alanKutu, QComboBox#alanKutu {
            background:#F8FAFC; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:10px;
            padding:9px 12px; font-size:14px; min-height:20px;
        }
        QLineEdit#alanKutu:hover, QComboBox#alanKutu:hover {
            border:1px solid #CBD5E1; background:#FFFFFF; }
        QLineEdit#alanKutu:focus, QComboBox#alanKutu:focus {
            border:1px solid #0EA5E9; background:#FFFFFF; }
        QComboBox#alanKutu::drop-down { border:none; width:26px; }
        QComboBox#alanKutu QAbstractItemView {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:10px; padding:4px; outline:none;
            selection-background-color:transparent;
        }
        QComboBox#alanKutu QAbstractItemView::item {
            min-height:32px; padding:4px 10px; border-radius:7px;
            color:#0F172A; font-size:13px; font-weight:600;
        }
        QComboBox#alanKutu QAbstractItemView::item:hover    { background:#F1F5F9; }
        QComboBox#alanKutu QAbstractItemView::item:selected { background:#E0F2FE;
                                                              color:#0369A1; }

        QTableWidget#kalemTablosu {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:12px; gridline-color:transparent;
            font-size:13px; outline:none;
            selection-background-color:#E0F2FE; selection-color:#0F172A;
        }
        QTableWidget#kalemTablosu::item {
            padding:0px 14px; border:none;
            border-bottom:1px solid #F1F5F9; color:#0F172A;
        }
        QHeaderView::section {
            background:#F8FAFC; border:none;
            border-bottom:1px solid #E2E8F0;
            padding:12px 14px; font-size:11px; font-weight:800;
            letter-spacing:0.5px; color:#64748B;
        }

        QPushButton#satirGuncelle {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:7px;
            padding:0px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirGuncelle:hover { background:#E0F2FE;
                                          border:1px solid #7DD3FC; }
        QPushButton#satirSil {
            background:#FFFFFF; color:#B91C1C;
            border:1px solid #FECACA; border-radius:7px;
            padding:0px 14px; font-size:12px; font-weight:700;
        }
        QPushButton#satirSil:hover { background:#FEF2F2;
                                     border:1px solid #F87171; }

        QScrollBar:vertical { background:transparent; width:10px; margin:0px; }
        QScrollBar::handle:vertical { background:#CBD5E1; border-radius:5px;
                                      min-height:48px; }
        QScrollBar::handle:vertical:hover { background:#94A3B8; }
        QScrollBar::add-line:vertical, QScrollBar::sub-line:vertical {
            height:0px; }
        QScrollBar::add-page:vertical, QScrollBar::sub-page:vertical {
            background:transparent; }
    )");
}

} // namespace

ItemGroupDetailPage::ItemGroupDetailPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

void ItemGroupDetailPage::araYuzuKur()
{
    setObjectName("anaKalemDetay");
    setStyleSheet(sayfaStili());

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(32, 24, 32, 28);
    lay->setSpacing(0);

    m_baslik = new QLabel(QString::fromUtf8("Ana Kalem"));
    m_baslik->setObjectName("pageTitle");
    m_baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(m_baslik);

    auto *alt = new QLabel(QString::fromUtf8(
        "Ana kalem bir kategori: stok kodu, birimi ve hareketi yok. "
        "Burada adını ve altındaki kalemlerin türünü değiştirebilirsin."));
    alt->setObjectName("pageSubtitle");
    alt->setWordWrap(true);
    alt->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(alt);
    lay->addSpacing(18);

    // ── Üst kart: ad, tür, toplam ──
    {
        auto *kart = new QWidget;
        kart->setObjectName("ustKart");
        kart->setAttribute(Qt::WA_StyledBackground, true);
        auto *kLay = new QHBoxLayout(kart);
        kLay->setContentsMargins(18, 14, 18, 16);
        kLay->setSpacing(16);

        auto *adKol = new QVBoxLayout;
        adKol->setSpacing(5);
        auto *adEt = new QLabel(QString::fromUtf8("ANA KALEM ADI"));
        adEt->setObjectName("alanEtiket");
        adKol->addWidget(adEt);
        m_ad = new QLineEdit;
        m_ad->setObjectName("alanKutu");
        m_ad->setPlaceholderText(QString::fromUtf8("A4 Kağıt"));
        adKol->addWidget(m_ad);
        kLay->addLayout(adKol, 2);

        auto *turKol = new QVBoxLayout;
        turKol->setSpacing(5);
        auto *turEt = new QLabel(QString::fromUtf8("ÜRETİM TÜRÜ"));
        turEt->setObjectName("alanEtiket");
        turKol->addWidget(turEt);
        m_tur = new QComboBox;
        m_tur->setObjectName("alanKutu");
        m_tur->setView(new QListView);
        m_tur->setCursor(Qt::PointingHandCursor);
        // İlk satır "karışık": kalemlerin türü aynı değilse seçili olan bu
        // oluyor ve dokunulmadığı sürece kimseye dokunulmuyor.
        m_tur->addItem(QString::fromUtf8("— karışık (dokunma) —"), QString());
        // SIRA VE ADLAR SUNUCUDAKİYLE AYNI: domain.AllItemTypes sırası,
        // metinler ItemTypeText (ADR-0042). Eskiden "Sarf Malzemesi" ve
        // "İşletme Malzemesi" yazıyordu; sunucu "Sarf Bileşeni" dönüyor ve
        // aynı tür iki ekranda iki adla görünüyordu.
        m_tur->addItem(QString::fromUtf8("Üretim Bileşeni"),
                       "production_component");
        m_tur->addItem(QString::fromUtf8("Al-sat Bileşeni"),
                       "resale_good");
        m_tur->addItem(QString::fromUtf8("Sarf Bileşeni"),
                       "fulfillment_consumable");
        m_tur->addItem(QString::fromUtf8("İşletme Bileşeni"),
                       "operating_supply");
        m_tur->setToolTip(QString::fromUtf8(
            "Ana kalemin kendi türü yok: tür kalemin alanı.\n\n"
            "Burada bir tür seçmek ALTINDAKİ BÜTÜN kalemlerin türünü "
            "birden değiştirir.\n\n"
            "\"karışık\" seçili kalırsa kalemlerin türüne dokunulmaz."));
        turKol->addWidget(m_tur);
        kLay->addLayout(turKol, 1);

        auto *tpKol = new QVBoxLayout;
        tpKol->setSpacing(5);
        auto *tpEt = new QLabel(QString::fromUtf8("TOPLAM"));
        tpEt->setObjectName("alanEtiket");
        tpKol->addWidget(tpEt);
        m_toplam = new QLabel(QString::fromUtf8("—"));
        m_toplam->setObjectName("toplamYazi");
        m_toplam->setAlignment(Qt::AlignCenter);
        m_toplam->setAttribute(Qt::WA_StyledBackground, true);
        m_toplam->setToolTip(QString::fromUtf8(
            "Altındaki kalemlerin \"Ana Kalem Cinsinden Toplam Miktar\" "
            "sonuçlarının toplamı."));
        tpKol->addWidget(m_toplam);
        kLay->addLayout(tpKol);

        auto *btnKol = new QVBoxLayout;
        btnKol->setSpacing(5);
        auto *bos = new QLabel(" ");
        bos->setObjectName("alanEtiket");
        btnKol->addWidget(bos);
        m_kaydetBtn = new QPushButton(QString::fromUtf8("Kaydet"));
        m_kaydetBtn->setObjectName("primaryBtn");
        m_kaydetBtn->setCursor(Qt::PointingHandCursor);
        connect(m_kaydetBtn, &QPushButton::clicked,
                this, &ItemGroupDetailPage::kaydet);
        btnKol->addWidget(m_kaydetBtn);
        kLay->addLayout(btnKol);

        lay->addWidget(kart);
    }

    m_hata = new QLabel;
    m_hata->setObjectName("hataSatiri");
    m_hata->setWordWrap(true);
    m_hata->hide();
    m_hata->setContentsMargins(0, 10, 0, 0);
    lay->addWidget(m_hata);

    lay->addSpacing(22);

    auto *bolum = new QLabel(QString::fromUtf8("Bu ana kaleme bağlı kalemler"));
    bolum->setObjectName("bolumBaslik");
    bolum->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(bolum);

    auto *bolumNot = new QLabel(QString::fromUtf8(
        "Stok bu kalemlerde tutuluyor, ana kalemde değil."));
    bolumNot->setObjectName("bolumNot");
    bolumNot->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    lay->addWidget(bolumNot);
    lay->addSpacing(12);

    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setObjectName("kalemTablosu");
    m_tablo->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_tablo->setSelectionMode(QAbstractItemView::SingleSelection);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_tablo->setFocusPolicy(Qt::NoFocus);
    m_tablo->verticalHeader()->setVisible(false);
    m_tablo->verticalHeader()->setDefaultSectionSize(kSatirYuksekligi);
    m_tablo->setShowGrid(false);
    m_tablo->setWordWrap(false);
    m_tablo->horizontalHeader()->setHighlightSections(false);
    m_tablo->horizontalHeader()->setFixedHeight(42);
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("ASIL KALEM"), QString::fromUtf8("STOK KODU"),
        QString::fromUtf8("BARKOD"), QString::fromUtf8("BİRİM"),
        QString::fromUtf8("MEVCUT STOK"), QString::fromUtf8("ANA KALEM CİNSİNDEN"),
        QString(),
    });
    lay->addWidget(m_tablo, 1);

    m_bos = new QLabel;
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->hide();
    lay->addWidget(m_bos, 1);
}

void ItemGroupDetailPage::ac(const QString &groupId, const QString &sellerId)
{
    m_groupId  = groupId;
    m_sellerId = sellerId;
    yenile();
}

void ItemGroupDetailPage::yenile()
{
    if (m_groupId.isEmpty() || m_sellerId.isEmpty()) return;

    m_api->getCatalogItemGroup(m_groupId, m_sellerId,
        [this, kendim = QPointer<ItemGroupDetailPage>(this)](
            bool ok, QJsonObject detay) {
        // Sayfa kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            m_hata->setText(QString::fromUtf8(
                "Ana kalem okunamadı. Sunucu bağlantısını kontrol edin."));
            m_hata->show();
            return;
        }
        m_hata->hide();
        doldur(detay);
    });
}

void ItemGroupDetailPage::doldur(const QJsonObject &detay)
{
    const QString ad = detay["name"].toString();
    m_baslik->setText(ad.isEmpty() ? QString::fromUtf8("Ana Kalem") : ad);
    m_ad->setText(ad);

    m_yuklenenTur = detay["item_type"].toString();
    const int ti = m_tur->findData(m_yuklenenTur);
    m_tur->setCurrentIndex(ti < 0 ? 0 : ti);

    const QString toplam = detay["total"].toString();
    m_toplam->setText(toplam.isEmpty()
        ? QString::fromUtf8("formül yok") : toplam);
    const QString bos = toplam.isEmpty() ? "true" : "false";
    if (m_toplam->property("bos").toString() != bos) {
        m_toplam->setProperty("bos", bos);
        m_toplam->style()->unpolish(m_toplam);
        m_toplam->style()->polish(m_toplam);
    }

    const QJsonArray kalemler = detay["items"].toArray();
    m_tablo->setRowCount(0);

    if (kalemler.isEmpty()) {
        m_tablo->hide();
        m_bos->setText(QString::fromUtf8(
            "Bu ana kalemin altında kalem yok."));
        m_bos->show();
        return;
    }
    m_bos->hide();
    m_tablo->show();

    auto *bas = m_tablo->horizontalHeader();
    bas->setStretchLastSection(false);
    bas->setSectionResizeMode(KolonAd, QHeaderView::Stretch);
    for (int i = 1; i < KolonIslem; ++i)
        bas->setSectionResizeMode(i, QHeaderView::ResizeToContents);
    bas->setSectionResizeMode(KolonIslem, QHeaderView::Fixed);
    m_tablo->setColumnWidth(KolonIslem, 190);

    for (const auto &v : kalemler) {
        const auto k = v.toObject();
        const int row = m_tablo->rowCount();
        m_tablo->insertRow(row);

        const QString itemId = k["id"].toString();
        const QString kalemAd = k["name"].toString();
        const bool formulVar = k["has_formula"].toBool();

        auto hucre = [&](int kolon, const QString &metin, bool saga = false) {
            auto *it = new QTableWidgetItem(
                metin.isEmpty() ? QString::fromUtf8("—") : metin);
            it->setTextAlignment(saga ? (Qt::AlignRight | Qt::AlignVCenter)
                                      : (Qt::AlignLeft | Qt::AlignVCenter));
            if (metin.isEmpty()) it->setForeground(QColor("#CBD5E1"));
            m_tablo->setItem(row, kolon, it);
            return it;
        };

        auto *ad = hucre(KolonAd, kalemAd);
        QFont f = ad->font();
        f.setWeight(QFont::DemiBold);
        ad->setFont(f);
        ad->setData(Qt::UserRole, itemId);
        ad->setToolTip(k["item_type_text"].toString());

        hucre(KolonStok, k["stock_code"].toString());
        hucre(KolonBarkod, k["barcode"].toString());
        hucre(KolonBirim, k["unit_name"].toString());
        hucre(KolonStokMiktar, k["balance"].toString(), true);
        hucre(KolonToplam, k["total"].toString(), true);

        auto *islemKabi = new QWidget;
        auto *islemLay = new QHBoxLayout(islemKabi);
        islemLay->setContentsMargins(8, 0, 10, 0);
        islemLay->setSpacing(8);
        islemLay->addStretch();

        auto *guncelle = new QPushButton(QString::fromUtf8("Güncelle"));
        guncelle->setObjectName("satirGuncelle");
        guncelle->setCursor(Qt::PointingHandCursor);
        guncelle->setFixedHeight(kSatirDugmeYuksekligi);
        connect(guncelle, &QPushButton::clicked, this, [this, itemId] {
            emit kalemAcilsin(itemId, m_sellerId);
        });
        islemLay->addWidget(guncelle);

        auto *sil = new QPushButton(QString::fromUtf8("Sil"));
        sil->setObjectName("satirSil");
        sil->setCursor(Qt::PointingHandCursor);
        sil->setFixedHeight(kSatirDugmeYuksekligi);
        connect(sil, &QPushButton::clicked, this,
                [this, itemId, kalemAd, formulVar] {
            kalemiSil(itemId, kalemAd, formulVar);
        });
        islemLay->addWidget(sil);

        m_tablo->setCellWidget(row, KolonIslem, islemKabi);
    }
}

void ItemGroupDetailPage::kaydet()
{
    const QString ad = m_ad->text().trimmed();
    if (ad.isEmpty()) {
        m_hata->setText(QString::fromUtf8("Ana kalem adı boş olamaz."));
        m_hata->show();
        return;
    }

    // Tür BOŞ gidiyorsa kalemlerin türüne dokunulmuyor. "karışık" seçili
    // kaldıysa kullanıcı türe karar vermemiş demektir ve karar vermediği
    // bir şeyi uygulamak doğru olmazdı.
    const QString tur = m_tur->currentData().toString();

    m_hata->hide();
    m_kaydetBtn->setEnabled(false);

    m_api->updateCatalogItemGroup(m_groupId, m_sellerId, ad, tur,
        [this, ad, kendim = QPointer<ItemGroupDetailPage>(this)](
            bool ok, QString hata) {
        if (!kendim) return;
        m_kaydetBtn->setEnabled(true);
        if (!ok) {
            m_hata->setText(hata.isEmpty()
                ? QString::fromUtf8("Ana kalem kaydedilemedi.") : hata);
            m_hata->show();
            return;
        }
        // HABER BASILAN DÜĞMENİN ÜSTÜNDE: kullanıcı bastığı yere bakıyor.
        dugmeBasariGoster(m_kaydetBtn, this);
        emit degisti();
        yenile();
    });
}

void ItemGroupDetailPage::kalemiSil(const QString &itemId, const QString &ad,
                                    bool formulVar)
{
    // UYARI NE OLACAĞINI SÖYLÜYOR. Formüllü bir kalemi silmek yalnız o
    // kalemi değil, onu çağıran başka formülleri de çözülemez hâle
    // getiriyor — kullanıcının bunu basmadan önce bilmesi gerekiyor.
    QString aciklama = QString::fromUtf8(
        "Kalemin hareket geçmişi, özellikleri ve reçetesi birlikte "
        "silinecek. Bu geri alınamaz.");
    if (formulVar) {
        aciklama = QString::fromUtf8(
            "BU ASIL KALEMİN İÇİNDE FORMÜLLER VAR. Kalem silinince o "
            "formüller de silinecek ve bu kalemi çağıran başka formüller "
            "varsa onlar da çözülemez hâle gelecek.\n\n") + aciklama;
    }

    if (!onayKutusu(this, QString::fromUtf8("Kalemi sil"),
                    QString::fromUtf8("\"%1\" silinsin mi?").arg(ad),
                    aciklama, QString::fromUtf8("Evet, sil"))) {
        return;
    }

    // force: kalemin hareketi varsa sunucu ikinci kez soruyor. Kullanıcı
    // zaten onayladı; aynı soruyu iki kez sormak onayı anlamsızlaştırırdı.
    m_api->deleteCatalogItem(itemId, m_sellerId, true,
        [this, ad, kendim = QPointer<ItemGroupDetailPage>(this)](
            bool ok, QString, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Kalem silinemedi"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Kalem silinemedi.") : hata);
            return;
        }
        // Silmede haber verilecek bir düğme kalmıyor: satır listeden
        // kayboluyor ve asıl haber o.
        emit degisti();
        yenile();
    });
}
