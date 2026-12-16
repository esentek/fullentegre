// ROL:     DRIVING ADAPTER
//          Ana kalem içeriği kutusunun uygulaması.
// KALIP:   Composite (GoF, yapısal)

#include "itemcontentbox.h"
#include "dialogs.h"
#include "apiclient.h"
#include "itempickerdialog.h"
#include "itemrowform.h"

#include <QBrush>
#include <QColor>
#include <QFont>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QLabel>
#include <QLineEdit>
#include <QMessageBox>
#include <QPointer>
#include <QPushButton>
#include <QSet>
#include <QTreeWidget>
#include <QVBoxLayout>

namespace {

// Sabit kolonlar. Tek yerde duruyorlar ki satır kuran üç yol ayrışmasın.
//
// İlk dördü kullanıcının istediği sabit kolonlar. Eldeki ve maliyet onların
// ardından geliyor çünkü TOPLANABİLİR olan her bilgi toplam satırında
// görünmek zorunda ve bir kolonu toplayabilmek için o kolonun satırda
// bulunması gerekiyor.
// MIKTAR kolonu KALKTI. Ana kalem bir kategori, recete degil: "bu
// kalemden su ana kaleme ne kadar giriyor" diye bir soru yok. Satirin
// miktari zaten GUNCEL MIKTAR kolonunda ve o hareketlerden geliyor.
enum Kolon {
    KolonAd        = 0,
    KolonBirim     = 1,
    KolonStokKodu  = 2,
    KolonBarkod    = 3,
    KolonEldeki    = 4,
    KolonMaliyet   = 5,
    KolonSabitSayi = 6,
};

enum Rol {
    RolItemID     = Qt::UserRole + 1,
    RolAcilabilir = Qt::UserRole + 2,
    RolYuklendi   = Qt::UserRole + 3,
    RolUstSeviye  = Qt::UserRole + 4,
    RolIndeks     = Qt::UserRole + 5,  // m_satirlar içindeki yeri
};

// sayiOzellikleri, bir kalemin SAYI türündeki özelliklerini verir.
QList<QPair<QString, QString>> sayiOzellikleri(const QJsonObject &item)
{
    QList<QPair<QString, QString>> out;
    for (const auto &v : item["attributes"].toArray()) {
        const auto o = v.toObject();
        if (o["value_type"].toString() != "number") continue;
        out.append({o["key"].toString(), o["value"].toString()});
    }
    return out;
}

} // namespace

ItemContentBox::ItemContentBox(ApiClient *api, const QString &sellerId,
                               QWidget *parent)
    : QWidget(parent), m_api(api), m_sellerId(sellerId)
{
    // Bütün görünüm kuralları TEK yerde ve kutuya BİR KEZ veriliyor.
    //
    // NEDEN: Qt'de her setStyleSheet çağrısı o pencerenin ve altındaki
    // bütün pencerelerin stilini baştan hesaplatıyor. Kurallar satır
    // içindeki pencerelere tek tek dağıtıldığında her yeniden çizimde
    // satır sayısı kadar bu hesap yapılıyordu — on satırlık bir içerikte
    // otuz hesap. Artık satırdaki pencere yalnız adını söylüyor.
    setStyleSheet(QStringLiteral(R"(
        #icerikAgac { border:1px solid #E2E8F0; border-radius:8px;
                      background:#FFFFFF; outline:none; font-size:13px; }
        #icerikAgac::item { height:46px; padding:0px 6px;
                            border-bottom:1px solid #F1F5F9;
                            color:#111827; }
        #icerikAgac::item:selected { background:#EFF6FF; color:#111827; }
        #icerikAgac QHeaderView::section { background:#F8FAFC;
            color:#64748B; border:none; border-bottom:1px solid #E2E8F0;
            padding:10px 6px; font-size:11px; font-weight:800; }

        #toplamSerit { background:#E2E8F0; border:1px solid #CBD5E1;
                       border-radius:8px; }
        #toplamHucre { color:#0F172A; font-size:13px; font-weight:800;
                       background:transparent; border:none;
                       padding:0px 6px; }

        #formBaslik { color:#1D4ED8; font-size:12px; font-weight:800;
                      letter-spacing:0.4px; }
        #icerikBos  { color:#6B7280; font-size:12px; }

        /* Satır içi kutu ve düğmeler. formInput / secondaryBtn / dangerBtn
           KULLANILMIYOR: onların dolgusu 10-12px ve 46 piksellik satırın
           içinde yazıyı kırpıyor. */
        #satirMiktar { background:#FFFFFF; border:1px solid #D1D5DB;
                       border-radius:6px; padding:2px 8px; font-size:13px;
                       font-weight:600; color:#111827; }
        #satirMiktar:focus { border:1px solid #0EA5E9; }

        #satirGuncelle { background:#F1F5F9; color:#334155;
                         border:1px solid #CBD5E1; border-radius:6px;
                         padding:4px 12px; font-size:12px;
                         font-weight:600; }
        #satirGuncelle:hover { background:#E2E8F0; }

        #satirSil { background:#FEF2F2; color:#B91C1C;
                    border:1px solid #FECACA; border-radius:6px;
                    padding:4px 12px; font-size:12px; font-weight:600; }
        #satirSil:hover { background:#FEE2E2; }
    )"));

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);

    // Düğmeler ağacın ÜSTÜNDE: içerik boşken ekranda tıklanacak tek şey bu
    // ikisi. Altta dursalardı kullanıcı önce boş bir liste görür, eklemeyi
    // nereden yapacağını aşağıda arardı.
    auto *btnRow = new QHBoxLayout;
    btnRow->setSpacing(8);

    m_yeniBtn = new QPushButton(QString::fromUtf8("+ Yeni Kalem"));
    m_yeniBtn->setObjectName("primaryBtn");
    m_yeniBtn->setToolTip(QString::fromUtf8(
        "Tedarikçiden gelen asıl kalemi burada tanımla. Form bu kutunun "
        "içinde açılıyor, sayfa değişmiyor."));
    connect(m_yeniBtn, &QPushButton::clicked, this, [this] { formuAc(-1); });
    btnRow->addWidget(m_yeniBtn);

    // "+ VAR OLAN KALEM" KALDIRILDI.
    //
    // Bu kutu bir KATEGORİNİN kalemlerini listeliyor; var olan bir kalemi
    // buraya eklemek kalemi kategoriye taşımak demekti ve kimse onu
    // kastetmiyordu. Reçeteye bileşen eklemek isteyen kullanıcı asıl
    // kalem formundaki "Bileşen Ekle" düğmesini kullanıyor; iki ayrı
    // düğmenin ikisi de "var olan kalem seç" diyordu ve hangisinin ne
    // yaptığı okunamıyordu.

    btnRow->addStretch();
    lay->addLayout(btnRow);

    m_agac = new QTreeWidget;
    m_agac->setRootIsDecorated(true);
    // uniformRowHeights KAPALI olmak zorunda: satır formu bir satırın
    // içinde açılıyor ve o satır diğerlerinden yüksek oluyor.
    m_agac->setUniformRowHeights(false);
    m_agac->setAlternatingRowColors(false);
    // Yükseklik SATIR SAYISINA göre ayarlanıyor (boyutuAyarla). Sabit büyük
    // bir yükseklik, içerik boşken ekranın yarısını boş bir çerçeveye
    // ayırıyordu.
    m_agac->setMinimumHeight(0);
    m_agac->setExpandsOnDoubleClick(false);

    // Satır yüksekliği ve ince ayraç yukarıdaki kural tablosunda
    // (#icerikAgac): satırlar birbirine yapışınca hangi hücrenin hangi
    // satıra ait olduğu okunmuyordu.
    m_agac->setObjectName("icerikAgac");
    // Kendi kaydırma çubuğu YOK: ağaç bütün satırları gösterecek kadar
    // uzuyor, kaydırmayı sayfa yapıyor.
    m_agac->setVerticalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
    m_agac->setHorizontalScrollBarPolicy(Qt::ScrollBarAsNeeded);

    connect(m_agac, &QTreeWidget::itemClicked, this,
            [this](QTreeWidgetItem *item, int) {
        if (!item->data(KolonAd, RolAcilabilir).toBool()) return;
        item->setExpanded(!item->isExpanded());
    });
    connect(m_agac, &QTreeWidget::itemExpanded,
            this, &ItemContentBox::satirAcildi);
    // Açılıp kapanma ağacın boyunu değiştiriyor: kendi kaydırması
    // olmadığı için yükseklik yeniden hesaplanmak zorunda.
    connect(m_agac, &QTreeWidget::itemExpanded,
            this, [this](QTreeWidgetItem *) { boyutuAyarla(); });
    connect(m_agac, &QTreeWidget::itemCollapsed,
            this, [this](QTreeWidgetItem *) { boyutuAyarla(); });

    // Ağaç DOĞAL yüksekliğinde duruyor ve kendi kaydırmasını açmıyor:
    // sayfanın kendi kaydırma çubuğu var, ikincisi gereksiz.
    lay->addWidget(m_agac);

    // ── Toplam şeridi ──
    //
    // Ağacın ALTINDA ayrı bir şerit. Ağacın içindeki son satır olduğunda
    // kalem satırından ayırt edilemiyordu. Hücre genişlikleri kolonları
    // izliyor: başlık çubuğu her kıpırdadığında yeniden hizalanıyor.
    m_toplamSerit = new QWidget;
    m_toplamSerit->setObjectName("toplamSerit");
    m_toplamSerit->setAttribute(Qt::WA_StyledBackground, true);
    m_toplamLayout = new QHBoxLayout(m_toplamSerit);
    m_toplamLayout->setContentsMargins(0, 0, 0, 0);
    m_toplamLayout->setSpacing(0);
    m_toplamSerit->hide();
    lay->addWidget(m_toplamSerit);

    connect(m_agac->header(), &QHeaderView::sectionResized, this,
            [this](int, int, int) { toplamiHizala(); });

    // ── Satır formunun yeri ──
    //
    // Form ağacın ALTINDA, kutunun kendi yerleşiminde açılıyor. Ağaç
    // satırının içine konduğunda satır yüksekliğine sıkışıyor ve alt yarısı
    // kırpılıyordu.
    m_formKabi = new QWidget;
    auto *fkLay = new QVBoxLayout(m_formKabi);
    fkLay->setContentsMargins(0, 6, 0, 0);
    fkLay->setSpacing(6);

    m_formBaslik = new QLabel;
    m_formBaslik->setObjectName("formBaslik");
    fkLay->addWidget(m_formBaslik);

    m_formLayout = new QVBoxLayout;
    m_formLayout->setContentsMargins(0, 0, 0, 0);
    fkLay->addLayout(m_formLayout);

    m_formKabi->hide();
    lay->addWidget(m_formKabi);

    m_bos = new QLabel(QString::fromUtf8(
        "İçerik eklenmezse bu kalem AL-SAT kalem olur: girişi mal girişi "
        "fişiyle yapılır."));
    m_bos->setWordWrap(true);
    m_bos->setObjectName("icerikBos");
    lay->addWidget(m_bos);

    kolonlariBelirle();
    yenidenCiz();
}

// ───────── Ayarlar ─────────

void ItemContentBox::kalemiAyarla(const QString &itemId)
{
    m_itemId = itemId;
}

void ItemContentBox::anaKalemiAyarla(const QString &ad, const QString &birimAdi)
{
    m_anaKalemAdi    = ad;
    m_anaKalemBirimi = birimAdi;
}

void ItemContentBox::saticiyiAyarla(const QString &sellerId)
{
    if (m_sellerId == sellerId) return;
    m_sellerId = sellerId;
    formuKapat();
    m_satirlar.clear();
    kolonlariBelirle();
    yenidenCiz();
}

// ───────── Normalize ─────────

QJsonObject ItemContentBox::satirdanNormalize(const QJsonObject &line)
{
    // Sunucudan gelen satır düz: bileşenin adı ve birimi satırın üstünde.
    // Form kalemin kendi gövdesini bekliyor, o yüzden ayrıştırılıyor.
    QJsonObject item;
    item["id"]                  = line["component_item_id"];
    item["name"]                = line["component_name"];
    item["stock_code"]          = line["stock_code"];
    item["barcode"]             = line["barcode"];
    item["unit_id"]             = line["unit_id"];
    item["unit_name"]           = line["unit_name"];
    item["unit_locked"]         = line["unit_locked"];
    item["balance"]             = line["balance"];
    item["vat_rate"]            = line["vat_rate"];
    item["low_stock_threshold"] = line["low_stock_threshold"];
    item["brand_id"]            = line["brand_id"];
    item["brand_name"]          = line["brand_name"];
    item["default_supplier_id"]   = line["default_supplier_id"];
    item["default_supplier_name"] = line["default_supplier_name"];
    item["purchase_url"]        = line["purchase_url"];
    item["shelf_location"]      = line["shelf_location"];
    item["description"]         = line["description"];
    item["opening_unit_price"]  = line["unit_cost"];
    item["attributes"]          = line["attributes"];

    QJsonObject out;
    out["component_item_id"] = line["component_item_id"];
    out["quantity"]          = line["quantity"];
    out["note"]              = line["note"];
    out["expandable"]        = line["expandable"];
    out["item"]              = item;
    return out;
}

QJsonObject ItemContentBox::kalemdenNormalize(const QJsonObject &item)
{
    QJsonObject out;
    out["component_item_id"] = item["id"];
    out["quantity"]          = QString();
    out["note"]              = QString();
    out["expandable"]        = item["has_recipe"];
    out["item"]              = item;
    return out;
}

void ItemContentBox::satirlariYukle(const QJsonArray &lines)
{
    formuKapat();
    m_satirlar.clear();
    for (const auto &v : lines) {
        m_satirlar.append(satirdanNormalize(v.toObject()));
    }
    kolonlariBelirle();
    yenidenCiz();
}

void ItemContentBox::kalemiSatiraYerlestir(const QJsonObject &item)
{
    if (item.isEmpty()) return;
    m_satirlar.append(kalemdenNormalize(item));
    kolonlariBelirle();
    yenidenCiz();
    emit degisti();
}

// ───────── Kolonlar ─────────

void ItemContentBox::kolonlariBelirle()
{
    // Sayısal özellikler kolon açıyor; metin özellikler açmıyor. Sebep
    // toplam satırı: bir kolonu toplayabilmek için o kolonun satırda
    // görünmesi gerekiyor ve metin toplanamıyor.
    QStringList yeni;
    QSet<QString> gorulen;
    for (const auto &satir : m_satirlar) {
        for (const auto &p : sayiOzellikleri(satir["item"].toObject())) {
            const QString kucuk = p.first.toLower();
            if (gorulen.contains(kucuk)) continue;
            gorulen.insert(kucuk);
            yeni << p.first;
        }
    }
    m_sayiKolonlari = yeni;

    QStringList basliklar = {
        QString::fromUtf8("Kalem İsmi"),
        QString::fromUtf8("Birim"),
        QString::fromUtf8("Stok Kodu"),
        QString::fromUtf8("Barkod"),
        QString::fromUtf8("Güncel Miktar"),
        QString::fromUtf8("Birim Maliyet"),
    };
    basliklar << m_sayiKolonlari;
    basliklar << QString();   // işlem kolonu

    m_agac->setColumnCount(basliklar.size());
    m_agac->setHeaderLabels(basliklar);

    auto *bas = m_agac->header();
    bas->setSectionResizeMode(KolonAd, QHeaderView::Stretch);
    for (int i = 1; i < basliklar.size(); ++i) {
        bas->setSectionResizeMode(i, QHeaderView::Fixed);
    }
    m_agac->setColumnWidth(KolonBirim, 80);
    m_agac->setColumnWidth(KolonStokKodu, 120);
    m_agac->setColumnWidth(KolonBarkod, 130);
    m_agac->setColumnWidth(KolonEldeki, 90);
    m_agac->setColumnWidth(KolonMaliyet, 100);
    for (int i = 0; i < m_sayiKolonlari.size(); ++i) {
        m_agac->setColumnWidth(KolonSabitSayi + i, 100);
    }
    m_agac->setColumnWidth(basliklar.size() - 1, 150);
}

// ───────── Çizim ─────────

void ItemContentBox::yenidenCiz()
{
    m_agac->clear();
    const int islemKolonu = KolonSabitSayi + m_sayiKolonlari.size();

    for (int i = 0; i < m_satirlar.size(); ++i) {
        const QJsonObject satir = m_satirlar[i];
        const QJsonObject kalem = satir["item"].toObject();

        auto *item = new QTreeWidgetItem(m_agac);
        item->setText(KolonAd, kalem["name"].toString());
        item->setData(KolonAd, RolItemID, satir["component_item_id"].toString());
        item->setData(KolonAd, RolUstSeviye, true);
        item->setData(KolonAd, RolAcilabilir, satir["expandable"].toBool());
        item->setData(KolonAd, RolYuklendi, false);
        item->setData(KolonAd, RolIndeks, i);

        // Kalem adı diğer hücrelerden kalın: satırın kimliği o.
        QFont adYazi = item->font(KolonAd);
        adYazi.setBold(true);
        item->setFont(KolonAd, adYazi);

        item->setText(KolonBirim, kalem["unit_name"].toString());
        item->setToolTip(KolonBirim, QString::fromUtf8(
            "Birim kalemin KENDİ biriminden geliyor ve buradan "
            "değiştirilemiyor."));
        item->setText(KolonStokKodu, kalem["stock_code"].toString());
        item->setText(KolonBarkod, kalem["barcode"].toString());
        item->setText(KolonEldeki, kalem["balance"].toString());
        item->setText(KolonMaliyet, kalem["opening_unit_price"].toString());

        // Sayısal özellikler kendi kolonuna yazılıyor; o özelliği taşımayan
        // satırda hücre BOŞ kalıyor.
        const auto ozellikler = sayiOzellikleri(kalem);
        for (int k = 0; k < m_sayiKolonlari.size(); ++k) {
            for (const auto &p : ozellikler) {
                if (p.first.compare(m_sayiKolonlari[k],
                                    Qt::CaseInsensitive) == 0) {
                    item->setText(KolonSabitSayi + k, p.second);
                    break;
                }
            }
        }

        // Boş hücreye tire konuyor. Bomboş hücre "veri gelmedi mi, yoksa
        // bu kalemde yok mu" sorusunu açık bırakıyordu.
        for (int k = KolonStokKodu; k < islemKolonu; ++k) {
            if (!item->text(k).isEmpty()) continue;
            item->setText(k, QString::fromUtf8("—"));
            item->setForeground(k, QColor("#CBD5E1"));
        }

        // Sayı hücreleri sağa yaslı: rakamlar alt alta hizalanıyor.
        item->setTextAlignment(KolonEldeki, Qt::AlignRight | Qt::AlignVCenter);
        item->setTextAlignment(KolonMaliyet, Qt::AlignRight | Qt::AlignVCenter);
        for (int k = 0; k < m_sayiKolonlari.size(); ++k)
            item->setTextAlignment(KolonSabitSayi + k,
                                   Qt::AlignRight | Qt::AlignVCenter);

        auto *islem = new QWidget;
        auto *iLay = new QHBoxLayout(islem);
        iLay->setContentsMargins(0, 0, 0, 0);
        iLay->setSpacing(6);
        iLay->addStretch();

        auto *guncelle = new QPushButton(QString::fromUtf8("Güncelle"));
        guncelle->setCursor(Qt::PointingHandCursor);
        guncelle->setObjectName("satirGuncelle");
        // İndeks DEĞİL satırın kendisi yakalanıyor olsaydı yeniden çizimde
        // bayatlardı; burada yeniden çizim indeksleri koruyor, o yüzden
        // indeks güvenli.
        connect(guncelle, &QPushButton::clicked, this, [this, i] {
            formuAc(i);
        });
        iLay->addWidget(guncelle);

        auto *sil = new QPushButton(QString::fromUtf8("Sil"));
        sil->setCursor(Qt::PointingHandCursor);
        sil->setObjectName("satirSil");
        connect(sil, &QPushButton::clicked, this, [this, i] {
            if (i < 0 || i >= m_satirlar.size()) return;
            m_satirlar.removeAt(i);
            formuKapat();
            kolonlariBelirle();
            yenidenCiz();
            emit degisti();
        });
        iLay->addWidget(sil);
        m_agac->setItemWidget(item, islemKolonu, islem);

        // Açılabilir satır boş bir çocukla işaretleniyor: Qt oku ancak
        // çocuğu olan satırda gösteriyor. Gerçek çocuklar tıklanınca
        // geliyor.
        if (satir["expandable"].toBool()) {
            auto *yer = new QTreeWidgetItem(item);
            yer->setText(KolonAd, QString::fromUtf8("yükleniyor..."));
            yer->setDisabled(true);
        }
    }

    m_bos->setVisible(m_satirlar.isEmpty() && m_acikForm == -2);
    boyutuAyarla();
    toplamlariCiz();
    // Form ağacın DIŞINDA durduğu için yeniden çizim onu etkilemiyor;
    // yalnız düzeltilen satırın işareti yeniden konuyor.
    isaretiTazele();
}

void ItemContentBox::toplamlariCiz()
{
    while (QLayoutItem *eski = m_toplamLayout->takeAt(0)) {
        if (QWidget *w = eski->widget()) w->deleteLater();
        delete eski;
    }
    m_toplamHucre.clear();

    // TOPLAM ŞERİDİ KALDIRILDI.
    //
    // Şerit yarım kalmıştı: her hücresinde "—" yazıyordu ve hiçbir zaman
    // bir sayı göstermedi. Arkasındaki sunucu hesabı da ("her sayısal
    // özelliği satır miktarıyla çarp ve topla") anlamsız olduğu için
    // kaldırıldı — 30 kg bobin × 35 cm genişlik diye bir toplam yok.
    //
    // Kullanıcının gerçekten istediği toplam zaten var ve kendisi
    // kuruyor: "Ana Kalem Cinsinden Toplam Miktar" formülü. Hangi
    // özelliğin toplanacağına program karar veremiyor.
    m_toplamSerit->hide();
}

// toplamiHizala, şerit hücrelerini ağacın kolon genişliklerine oturtur.
void ItemContentBox::toplamiHizala()
{
    if (m_toplamHucre.isEmpty()) return;
    for (int k = 0; k < m_toplamHucre.size(); ++k) {
        if (k >= m_agac->columnCount()) break;
        m_toplamHucre[k]->setFixedWidth(m_agac->columnWidth(k));
    }
}

// ───────── Satır formu ─────────

void ItemContentBox::formuAc(int indeks)
{
    formuKapat();

    m_form = new ItemRowForm(m_api, m_sellerId, m_anaKalemAdi);

    QString baslik = QString::fromUtf8("Yeni asıl kalem");
    if (indeks >= 0 && indeks < m_satirlar.size()) {
        m_form->doldur(m_satirlar[indeks]);
        baslik = QString::fromUtf8("Satırı düzelt — %1")
            .arg(m_satirlar[indeks]["item"].toObject()["name"].toString());
    }
    m_formBaslik->setText(baslik);

    connect(m_form, &ItemRowForm::vazgecildi, this, [this] {
        formuKapat();
    });
    // Form kaydedilince satır SUNUCUYA yazılıyor. Form, yazma bitene kadar
    // AÇIK kalıyor: sunucu reddederse kullanıcı yazdıklarını kaybetmeden
    // düzeltebilsin.
    connect(m_form, &ItemRowForm::kaydedildi, this,
            [this](const QJsonObject &satir) {
        satiriSunucuyaYaz(m_acikForm, satir);
    });

    // Form AĞACIN İÇİNDE DEĞİL, kutunun kendi yerleşiminde açılıyor.
    //
    // Ağaç satırının içine konduğunda form satır yüksekliğine sıkışıyor ve
    // alt yarısı kırpılıyordu: QTreeWidget satırı widget'ın boyuna göre
    // büyütmüyor. Ağacın hemen altında açılınca form tam genişlikte ve tam
    // boyda duruyor; düzeltilen satır da yukarıda işaretli kalıyor.
    m_formLayout->addWidget(m_form);
    m_formKabi->show();

    // FORMUN KENDİ DÜĞMELERİ YOK. Sayfanın alt şeridiyle üst üste iki
    // kat İptal/Kaydet duruyordu ve kullanıcı hangisine basacağını
    // bilemiyordu. Tek şerit kaldı; o da sayfanın altındaki.
    m_form->kendiDugmeleriniGizle();

    m_acikForm = indeks;
    m_bos->setVisible(false);
    m_yeniBtn->setEnabled(false);
    isaretiTazele();
    emit formDurumu(true);
}

void ItemContentBox::anaKalemAdiSaglayiciAyarla(AnaKalemAdiSaglayici islev)
{
    m_anaKalemAdiVer = std::move(islev);
}

void ItemContentBox::satiriSunucuyaYaz(int hedef, const QJsonObject &satir)
{
    const QJsonObject kalem = satir["item"].toObject();
    const QString     id    = satir["component_item_id"].toString();

    // Gövde satırın kalem nesnesinden kuruluyor. Satıcı ve tür BURADA
    // ekleniyor: ikisini de satır formu sormuyor, ana kalemden geliyorlar.
    QJsonObject body = kalem;
    body["seller_id"] = m_sellerId;
    body["item_type"] = m_anaKalemTuru;
    // ASIL kalem: ana kalem DEGIL. Oneri listesinde gorunmemesinin
    // sebebi bu isaret.
    // ANA KALEM ADI asıl kalemle BİRLİKTE gidiyor: sunucu kategoriyi
    // bul-ya-da-aç yapıyor. Ana kalem ayrı bir kalem olarak açılmıyor.
    if (m_anaKalemAdiVer) body["group_name"] = m_anaKalemAdiVer();

    // Yazma bitene kadar form kilitli: aynı satır iki kez açılmasın.
    if (m_form) m_form->setEnabled(false);

    // Yerlestir, sunucudan dönen kalemi satıra işler ve formu kapatır.
    auto yerlestir = [this, hedef, satir](const QJsonObject &donen) {
        QJsonObject yeni = satir;
        QJsonObject kalem = yeni["item"].toObject();

        // Sunucunun dönüşü kazanıyor: stok kodu boş bırakıldıysa onu
        // sunucu üretti, birim boş bırakıldıysa onu sunucu seçti. Ekranda
        // kullanıcının yazdığı değil KAYDEDİLEN değer durmak zorunda.
        // Eldeki miktar da sunucudan: hareketlerin toplamı ve ekranda
        // hesaplanmıyor (ADR-0041).
        for (const QString &alan : {QStringLiteral("name"),
                                    QStringLiteral("stock_code"),
                                    QStringLiteral("barcode"),
                                    QStringLiteral("unit_id"),
                                    QStringLiteral("unit_name"),
                                    QStringLiteral("balance"),
                                    QStringLiteral("low_stock_threshold")}) {
            if (donen.contains(alan)) kalem[alan] = donen[alan];
        }
        kalem["id"] = donen["id"];
        yeni["item"] = kalem;
        yeni["component_item_id"] = donen["id"];

        const bool guncelleme = (hedef >= 0 && hedef < m_satirlar.size());

        // DÜZELTMEDE FORM AÇIK KALIYOR: kullanıcı bir alanı düzeltip
        // kaydettiğinde aynı kalemi baştan açmak zorunda kalmıyor. Haber
        // de düğmenin üstünde veriliyor.
        //
        // YENİ satırda form KAPANIYOR: eklenen satır listede beliriyor ve
        // açık kalan form aynı kalemi ikinci kez eklemeye davet ederdi.
        if (guncelleme) {
            m_satirlar[hedef] = yeni;
            if (m_form) {
                m_form->setEnabled(true);
                m_form->doldur(yeni);
                m_form->kaydedildiGoster();
            }
        } else {
            formuKapat();
            m_satirlar.append(yeni);
        }
        kolonlariBelirle();
        yenidenCiz();

        emit degisti();
    };

    auto hataGoster = [this](const QString &hata) {
        if (m_form) m_form->setEnabled(true);
        QMessageBox::warning(this, QString::fromUtf8("Asıl kalem kaydedilemedi"),
                             hata.isEmpty()
                                 ? QString::fromUtf8("Kalem kaydedilemedi.")
                                 : hata);
    };

    // REÇETE ayrı uçtan yazılıyor: kalem isteği bileşen almıyor.
    //
    // Reçete kalemin KENDİ tanımı — "bir poşet için 0,25 A4" — ve o
    // yüzden satır formunda soruluyor, bu kutuda değil. Bu kutu bir
    // kategorinin kalemlerini listeliyor; kategori üyeliği zaten
    // group_name ile kayıtlı, ayrıca bileşen satırı yazmıyor.
    auto receteyiYaz = [this, kalem, yerlestir, hataGoster]
                       (const QJsonObject &donen) {
        const QJsonArray bilesenler = kalem["components"].toArray();
        m_api->setCatalogComponents(donen["id"].toString(), m_sellerId,
                                    bilesenler,
            [donen, yerlestir, hataGoster](bool ok, QJsonArray, QString hata) {
            // Çevrim hatası mesajı hangi kalemlerden geçtiğini yazıyor;
            // olduğu gibi gösteriliyor.
            if (!ok) { hataGoster(hata); return; }
            yerlestir(donen);
        });
    };

    // Özellikler ayrı uçtan yazılıyor: güncelleme isteği özellik almıyor.
    auto ozellikleriYaz = [this, kalem, receteyiYaz, hataGoster]
                          (const QJsonObject &donen) {
        const QJsonArray ozellikler = kalem["attributes"].toArray();
        m_api->setCatalogItemAttributes(donen["id"].toString(), m_sellerId,
                                        ozellikler,
            [donen, receteyiYaz, hataGoster](bool ok, QString hata) {
            if (!ok) { hataGoster(hata); return; }
            receteyiYaz(donen);
        });
    };

    if (id.isEmpty()) {
        // Yeni kalemde özellikler gövdeyle birlikte gitti; geriye yalnız
        // reçete kalıyor.
        m_api->createCatalogItem(body,
            [receteyiYaz, hataGoster](bool ok, QJsonObject donen, QString hata) {
            if (!ok) { hataGoster(hata); return; }
            receteyiYaz(donen);
        });
        return;
    }

    m_api->updateCatalogItem(id, body,
        [ozellikleriYaz, hataGoster](bool ok, QJsonObject donen, QString hata) {
        if (!ok) { hataGoster(hata); return; }
        ozellikleriYaz(donen);
    });
}

void ItemContentBox::turuAyarla(const QString &tur)
{
    if (!tur.isEmpty()) m_anaKalemTuru = tur;
}

void ItemContentBox::formuKapat()
{
    if (m_form) {
        m_formLayout->removeWidget(m_form);
        m_form->deleteLater();
        m_form = nullptr;
    }
    if (m_formKabi) m_formKabi->hide();
    m_acikForm = -2;
    if (m_yeniBtn)    m_yeniBtn->setEnabled(true);
    if (m_bos) m_bos->setVisible(m_satirlar.isEmpty());
    isaretiTazele();
    emit formDurumu(false);
}

// acikFormuKaydet, açık satır formunu kaydeder.
//
// Doğrulama geçmezse false dönüyor ve form AÇIK kalıyor: sayfa da
// kaydetmiyor, yoksa kullanıcının yazdığı satır sessizce kaybolurdu.
bool ItemContentBox::acikFormuKaydet()
{
    if (!m_form || m_acikForm == -2) return true;
    if (!m_form->denetle()) return false;
    satiriSunucuyaYaz(m_acikForm, m_form->satir());
    return true;
}

void ItemContentBox::isaretiTazele()
{
    // Düzeltilen satır işaretleniyor: form aşağıda açıldığı için hangi
    // satırın düzeltildiği başka türlü görünmüyor.
    const int kolonSayisi = m_agac->columnCount();
    for (int i = 0; i < m_agac->topLevelItemCount(); ++i) {
        auto *item = m_agac->topLevelItem(i);
        const QVariant v = item->data(KolonAd, RolIndeks);
        if (!v.isValid()) continue;
        const bool secili = (v.toInt() == m_acikForm);
        for (int k = 0; k < kolonSayisi; ++k) {
            item->setBackground(k, secili ? QColor("#DBEAFE")
                                          : QBrush());
        }
    }
}

// ───────── Alt seviye ─────────

void ItemContentBox::satirAcildi(QTreeWidgetItem *item)
{
    if (!item->data(KolonAd, RolAcilabilir).toBool()) return;
    if (item->data(KolonAd, RolYuklendi).toBool()) return;
    altSeviyeYukle(item);
}

void ItemContentBox::altSeviyeYukle(QTreeWidgetItem *item)
{
    const QString id = item->data(KolonAd, RolItemID).toString();
    if (id.isEmpty()) return;

    item->setData(KolonAd, RolYuklendi, true);
    const int islemKolonu = KolonSabitSayi + m_sayiKolonlari.size();

    m_api->listCatalogComponentChildren(id, m_sellerId,
        [this, item, islemKolonu](bool ok, QJsonArray lines, QString hata) {
        if (!m_agac) return;

        while (item->childCount() > 0) delete item->takeChild(0);

        if (!ok) {
            auto *h = new QTreeWidgetItem(item);
            h->setText(KolonAd, hata.isEmpty()
                ? QString::fromUtf8("alt bileşenler alınamadı") : hata);
            h->setDisabled(true);
            return;
        }

        for (const auto &v : lines) {
            const auto o = v.toObject();
            auto *alt = new QTreeWidgetItem(item);
            alt->setText(KolonAd, o["component_name"].toString());
            alt->setText(KolonBirim, o["unit_name"].toString());
            alt->setText(KolonStokKodu, o["stock_code"].toString());
            alt->setData(KolonAd, RolItemID, o["component_item_id"].toString());
            alt->setData(KolonAd, RolUstSeviye, false);
            alt->setData(KolonAd, RolAcilabilir, o["expandable"].toBool());
            alt->setData(KolonAd, RolYuklendi, false);

            // SALT OKUNUR olduğu görünür olmak zorunda: kullanıcı neden
            // düzenleyemediğini bilmeli.
            alt->setForeground(KolonAd, QColor("#6B7B8D"));
            alt->setToolTip(KolonAd, QString::fromUtf8(
                "Bu satır başka bir kalemin içeriğine ait ve buradan "
                "düzenlenemiyor. O kalem başka ürünlerde de kullanılıyor "
                "olabilir; düzeltme kendi ekranından yapılıyor."));

            auto *gec = new QPushButton(QString::fromUtf8("›"));
            gec->setObjectName("secondaryBtn");
            gec->setFixedSize(32, 24);
            gec->setToolTip(QString::fromUtf8(
                "Bu kalemin kendi ekranını açar."));
            const QString altID = o["component_item_id"].toString();
            connect(gec, &QPushButton::clicked, this, [this, altID] {
                emit kalemEkraniIstendi(altID);
            });
            m_agac->setItemWidget(alt, islemKolonu, gec);

            if (alt->data(KolonAd, RolAcilabilir).toBool()) {
                auto *yer = new QTreeWidgetItem(alt);
                yer->setText(KolonAd, QString::fromUtf8("yükleniyor..."));
                yer->setDisabled(true);
            }
        }
        // Alt satırlar geldi: ağaç uzadı, yüksekliği yeniden hesaplanıyor.
        boyutuAyarla();
    });
}

// ───────── Okuma ─────────

QJsonArray ItemContentBox::satirlar() const
{
    // BU KUTU ARTIK REÇETE YAZMIYOR.
    //
    // Reçete kalemin kendi tanımı — "bir poşet için 0,25 A4" — ve asıl
    // kalem formunun "Neyden oluşur" bölümünde soruluyor. Bu kutu bir
    // KATEGORİNİN kalemlerini listeliyor; kategori üyeliği group_name ile
    // zaten kayıtlı.
    //
    // Eskiden buradaki satırlar bileşen satırı olarak yazılıyor ve miktar
    // sorulmadığı için hepsine sabit 1 konuyordu. "Bir poşet için 1 A4"
    // diyen, kimsenin kurmadığı bir reçete çıkıyordu ortaya.
    //
    // Dönen liste yalnız SAYMAK için: kaydedilmiş satır var mı yok mu.
    QJsonArray out;
    for (int i = 0; i < m_satirlar.size(); ++i) {
        const QString id = m_satirlar[i]["component_item_id"].toString();
        if (id.isEmpty()) continue;   // henüz kaydedilmemiş kalem

        QJsonObject line;
        line["component_item_id"] = id;
        out.append(line);
    }
    return out;
}

QJsonArray ItemContentBox::yeniKalemler() const
{
    QJsonArray out;
    for (const auto &satir : m_satirlar) {
        if (!satir["component_item_id"].toString().isEmpty()) continue;
        out.append(satir["item"]);
    }
    return out;
}

// gorunenSatirSayisi, ekranda duran satırları sayar: kapalı bir satırın
// çocukları sayılmıyor.
static int gorunenSatirSayisi(QTreeWidgetItem *ust)
{
    int n = 0;
    for (int i = 0; i < ust->childCount(); ++i) {
        ++n;
        if (ust->child(i)->isExpanded())
            n += gorunenSatirSayisi(ust->child(i));
    }
    return n;
}

void ItemContentBox::boyutuAyarla()
{
    // Ağaç satır sayısına göre büyüyor, sabit bir boyu yok.
    //
    // Hiç satır yokken ağaç TAMAMEN GİZLENİYOR: boş bir çerçeve ekranın
    // yarısını kaplıyor ve kullanıcıya hiçbir şey söylemiyordu. Onun yerine
    // altındaki açıklama ve satır formu görünüyor.
    const bool varMi = !m_satirlar.isEmpty();
    m_agac->setVisible(varMi);
    if (m_toplamSerit) m_toplamSerit->setVisible(varMi);
    if (!varMi) return;

    // Ağaç BÜTÜN satırlarını gösterecek kadar uzuyor; üst sınır yok.
    // Sınır koymak ağacın kendi kaydırma çubuğunu açıyordu ve sayfanın
    // kaydırma çubuğuyla iç içe iki çubuk oluyordu.
    const int satirYuksekligi = 47;   // 46px satır + 1px ayraç
    int satir = 0;
    for (int i = 0; i < m_agac->topLevelItemCount(); ++i) {
        ++satir;
        if (m_agac->topLevelItem(i)->isExpanded())
            satir += gorunenSatirSayisi(m_agac->topLevelItem(i));
    }

    const int baslik  = m_agac->header()->height();
    const int gerekli = baslik + satir * satirYuksekligi + 6;
    m_agac->setFixedHeight(gerekli);
}
