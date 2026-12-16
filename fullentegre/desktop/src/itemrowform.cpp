// ROL:     DRIVING ADAPTER
//          Asıl kalem formunun uygulaması.
// KALIP:   -

#include "itemrowform.h"
#include "dialogs.h"
#include "representativeusedialog.h"
#include "formulabuilder.h"
#include "componentpickerdialog.h"
#include "apiclient.h"

#include <QPointer>
#include <QComboBox>
#include <QDialog>
#include <QDialogButtonBox>
#include <QFormLayout>
#include <QFrame>
#include <QGridLayout>
#include <QHBoxLayout>
#include <QInputDialog>
#include <QLabel>
#include <QLineEdit>
#include <QListView>
#include <QClipboard>
#include <QGuiApplication>
#include <QMessageBox>
#include <QPushButton>
#include <QRadioButton>
#include <QStyle>
#include <QTextEdit>
#include <QTimer>
#include <QVBoxLayout>

namespace {

// kToplamOzelligi, "Ana kalem cinsinden toplam" formulunun SABIT adi.
//
// Ayri bir alan acilmadi: Ana Kalemler sayfasi sayisal ozellikleri zaten
// toplayip kolon aciyor ve bu da onlardan biri. Sabit ad, o kolonun her
// kalemde ayni basligi tasimasini sagliyor.
const char *const kToplamOzelligi = "Ana Kalem Cinsinden Toplam";

// Liste yükleme yinelemesi.
//
// Sunucu bir an için erişilemez olabiliyor: yeniden başlatma, ağ kesintisi.
// Tek deneme yapılsaydı o ana denk gelen kutu BOŞ kalır ve kullanıcı
// zorunlu bir alanı dolduramazdı. Üç deneme, aralarında birer saniye,
// böyle bir kesintiyi sessizce yutuyor.
const int kAzamiListeDenemesi  = 3;
const int kListeTekrarGecikmesi = 900;


// Önerilen özellik anahtarları. Öneri, KISIT DEĞİL.
const QStringList kOnerilenAnahtarlar = {
    QString::fromUtf8("renk"), QString::fromUtf8("gramaj"),
    QString::fromUtf8("en"), QString::fromUtf8("boy"),
    QString::fromUtf8("mikron"), QString::fromUtf8("lot"),
    QString::fromUtf8("son kullanma"), QString::fromUtf8("beden"),
};

// Özellik değer kutusunun görünümü artık burada DEĞİL: araYuzuKur
// içindeki kural tablosunda, #ozellikDeger ve #ozellikDeger[hatali="true"]
// olarak duruyor.

// sayiOlurMu, "sayı" türündeki bir değerin gerçekten sayı olup olmadığını
// söyler. Metin türü her zaman geçerli.
bool sayiOlurMu(const QString &tur, const QString &metin)
{
    if (tur != QString("number")) return true;
    QString ham = metin.trimmed();
    ham.replace(',', '.');
    if (ham.isEmpty()) return false;
    bool ok = false;
    ham.toDouble(&ok);
    return ok;
}

// ipucuEtiketi, bir alanın yanına (i) ikonu koyar.
QWidget *ipucuEtiketi(const QString &metin)
{
    auto *l = new QLabel(QString::fromUtf8("ⓘ"));
    l->setToolTip(metin);
    l->setCursor(Qt::WhatsThisCursor);
    l->setObjectName("ipucuSimge");
    l->setFixedWidth(20);
    l->setAlignment(Qt::AlignCenter);
    return l;
}

} // namespace

ItemRowForm::ItemRowForm(ApiClient *api, const QString &sellerId,
                         const QString &anaKalemAdi, QWidget *parent)
    : QWidget(parent), m_api(api), m_sellerId(sellerId),
      m_anaKalemAdi(anaKalemAdi)
{
    araYuzuKur();
    listeleriYukle();
}

// ───────── Kurulum ─────────

void ItemRowForm::araYuzuKur()
{
    setObjectName("satirFormu");
    setAttribute(Qt::WA_StyledBackground, true);

    // Bütün görünüm kuralları TEK yerde ve forma BİR KEZ veriliyor.
    //
    // NEDEN: Qt'de her setStyleSheet çağrısı o pencerenin ve altındaki
    // bütün pencerelerin stilini baştan hesaplatıyor. Özellik kutuları
    // her eklemede baştan çiziliyor ve kutu başına beş çağrı yapılıyordu;
    // on özellikli bir kalemde elli hesap. Artık değişen şeyler ÖZELLİK
    // olarak tutuluyor ([yeni], [sayi], [hatali]) ve kural tablosu sabit
    // kalıyor.
    //
    // Form satırın İÇİNDE açıldığı için kendi sınırı olmak zorunda: yoksa
    // kullanıcı nereye kadar formun, nereden sonra tablonun olduğunu
    // görmüyor.
    setStyleSheet(QStringLiteral(R"(
        #satirFormu  { background:#F9FAFB; border:1px solid #D1D5DB;
                       border-radius:10px; }
        #satirBaslik { color:#111827; font-size:13px; font-weight:800; }
        #ayrac       { color:#E5E7EB; }
        #altBaslik   { color:#374151; font-size:12px; font-weight:800;
                       letter-spacing:0.4px; }
        #ozellikBos  { color:#9CA3AF; font-size:11px; }
        #ipucuSimge  { color:#9CA3AF; font-size:14px; font-weight:700;
                       padding:0 2px; }
        QComboBox#receteOlcu {
                       background:#FFFFFF; border:1px solid #D8DEE6;
                       border-radius:7px; padding:4px 8px;
                       color:#1A2332; font-size:12px; min-height:20px; }
        QComboBox#receteOlcu:focus { border:1px solid #2F6FED; }
        QComboBox#receteOlcu:disabled { color:#9CA3AF; background:#F6F8FA; }
        QPushButton#temsiliBtn {
                       background:#EFF6FF; color:#1E40AF;
                       border:1px solid #BFDBFE; border-radius:7px;
                       padding:6px 12px; font-size:12px; font-weight:700;
                       text-align:left; }
        QPushButton#temsiliBtn:hover { background:#DCEAFE; }
        #miktarNotu  { color:#1E40AF; background:#EFF6FF;
                       border:1px solid #BFDBFE; border-radius:6px;
                       padding:6px 8px; font-size:11px; }
        #hataSatiri  { color:#B91C1C; background:#FEF2F2;
                       border:1px solid #FECACA; border-radius:6px;
                       padding:8px 10px; font-size:12px; font-weight:600; }

        /* Özellik kutusu. [yeni="true"] bu oturumda eklenen kutu: amber
           çerçeve, hangisinin yeni olduğu tek bakışta görünüyor. */
        #ozellikKutu { background:#FFFFFF; border:1px solid #E5E7EB;
                       border-radius:8px; }
        #ozellikKutu[yeni="true"] { background:#FFFBEB;
                                    border:1px solid #F59E0B; }

        #ozellikAd  { color:#111827; font-size:12px; font-weight:700;
                      border:none; background:transparent; }
        #ozellikTur { color:#374151; background:#F3F4F6; border:none;
                      border-radius:5px; padding:0px 5px; font-size:9px;
                      font-weight:800; }
        #ozellikTur[sayi="true"] { color:#065F46; background:#D1FAE5; }

        #ozellikKaldir { background:transparent; color:#B91C1C;
                         border:none; padding:0px 2px; font-size:11px;
                         font-weight:700; }
        #ozellikKaldir:hover { color:#7F1D1D; text-decoration:underline; }

        /* [hatali="true"]: sayı türüne sayı olmayan bir değer yazılmış. */
        #ozellikDeger { background:#FFFFFF; border:1px solid #D1D5DB;
                        border-radius:6px; padding:3px 8px; font-size:13px;
                        font-weight:600; color:#111827; }
        #ozellikDeger:focus { border:1px solid #0EA5E9; }
        #ozellikDeger[hatali="true"] { background:#FEF2F2;
                                       border:1px solid #EF4444;
                                       color:#B91C1C; }

        /* Reçete satırı. Taslak satır amber çerçeveli: henüz eklenmedi. */
        #receteKutu { background:#FFFFFF; border:1px solid #E5E7EB;
                      border-radius:8px; }
        #receteKutu[taslak="true"] { background:#FFFBEB;
                                     border:1px solid #F59E0B; }
        #receteAd   { color:#111827; font-size:13px; font-weight:700;
                      border:none; background:transparent; }
        #receteRozet { color:#0369A1; background:#E0F2FE; border:none;
                       border-radius:5px; padding:1px 6px; font-size:10px;
                       font-weight:800; }
        #receteCumle { color:#065F46; font-size:12px; font-weight:600; }
        /* "1 Kilogram" — işlemin neyin üstünde çalıştığını gösteriyor. */
        #receteBirim { color:#475569; background:#F1F5F9; border:none;
                       border-radius:6px; padding:3px 9px; font-size:12px;
                       font-weight:700; }

        /* Birim çevirici: üst şeritteki küçük hesap makinesi. */
        #cevirici { background:#FFFFFF; border:1px solid #E2E8F0;
                    border-radius:9px; }
        #ceviriciEtiket { color:#64748B; font-size:11px; font-weight:800;
                          letter-spacing:0.3px; }
        #ceviriciSonuc  { color:#94A3B8; font-size:13px; font-weight:700; }
        #ceviriciSonuc[hazir="true"] { color:#065F46; }

        /* Çeviricinin kutuları KENDİ kurallarını taşıyor.
           Önceden #formCombo ve #secondaryBtn kullanılıyordu; o kuralların
           dikey iç boşluğu (7-10 piksel) 26 piksellik sabit yüksekliğe
           sığmıyor ve yazıyı üstten alttan kırpıyordu. Burada dikey boşluk
           SIFIR: yazı kutunun ortasında duruyor. */
        #ceviriciDeger, #ceviriciCombo {
            background:#FFFFFF; color:#0F172A;
            border:1px solid #CBD5E1; border-radius:7px;
            padding:0px 9px; font-size:12px; font-weight:600;
        }
        #ceviriciDeger:focus, #ceviriciCombo:hover {
            border:1px solid #0EA5E9; }
        #ceviriciCombo::drop-down { border:none; width:22px; }
        #ceviriciCombo QAbstractItemView {
            background:#FFFFFF; border:1px solid #E2E8F0;
            border-radius:8px; padding:4px; outline:none;
            selection-background-color:transparent;
        }
        #ceviriciCombo QAbstractItemView::item {
            min-height:28px; padding:2px 8px; border-radius:6px;
            color:#0F172A; font-size:12px; font-weight:600;
        }
        #ceviriciCombo QAbstractItemView::item:hover    { background:#F1F5F9; }
        #ceviriciCombo QAbstractItemView::item:selected { background:#E0F2FE;
                                                          color:#0369A1; }
        #ceviriciKopya {
            background:#F1F5F9; color:#0F172A;
            border:1px solid #E2E8F0; border-radius:7px;
            padding:0px 14px; font-size:12px; font-weight:700;
        }
        #ceviriciKopya:hover    { background:#E0F2FE;
                                  border:1px solid #7DD3FC; }
        #ceviriciKopya:disabled { background:#F8FAFC; color:#CBD5E1;
                                  border:1px solid #E2E8F0; }
        #receteCumle[bos="true"] { color:#94A3B8; font-weight:500; }
        #receteEkle { background:#0EA5E9; color:#FFFFFF; border:none;
                      border-radius:6px; padding:4px 14px; font-size:12px;
                      font-weight:800; }
        #receteEkle:hover { background:#0284C7; }
        #receteEkle:disabled { background:#CBD5E1; }
        #receteKaldir { background:transparent; color:#B91C1C;
                        border:none; padding:0px 6px; font-size:12px;
                        font-weight:700; }
        #receteKaldir:hover { color:#7F1D1D; text-decoration:underline; }
        #receteIslem { min-width:132px; }

        /* Ana kalem cinsinden toplam: formun EN ÖNEMLİ satırı.
           Kategorinin toplamı buradan çıkıyor, o yüzden diğer alt
           başlıklardan büyük ve kendi zemini var. */
        #toplamKutu   { background:#FFFFFF; border:1px solid #CBD5E1;
                        border-radius:10px; }
        #toplamBaslik { color:#0F172A; font-size:15px; font-weight:800;
                        letter-spacing:0.2px; }
        #toplamIpucu  { color:#64748B; font-size:11px; }
        #toplamEsittir { color:#64748B; font-size:17px; font-weight:800; }

        #toplamFormul { background:#F8FAFC; border:1px solid #E2E8F0;
                        border-radius:8px; padding:9px 12px;
                        color:#0F172A; font-size:14px; font-weight:700; }
        #toplamFormul[bos="true"] { color:#94A3B8; font-weight:600; }

        #toplamSonuc  { background:#ECFDF5; border:1px solid #A7F3D0;
                        border-radius:8px; padding:9px 16px;
                        color:#065F46; font-size:17px; font-weight:800; }
        #toplamSonuc[bos="true"] { background:#F8FAFC;
                                   border:1px solid #E2E8F0;
                                   color:#94A3B8; }
    )"));

    auto *kok = new QVBoxLayout(this);
    kok->setContentsMargins(16, 14, 16, 14);
    kok->setSpacing(10);

    // ── Üst şerit: bu kalem neyin içinde + özellik ekleme düğmesi ──
    auto *ust = new QHBoxLayout;
    ust->setSpacing(10);

    auto *baslik = new QLabel(m_anaKalemAdi.trimmed().isEmpty()
        ? QString::fromUtf8("Asıl kalem")
        : QString::fromUtf8("Asıl kalem — %1 içinde").arg(m_anaKalemAdi.trimmed()));
    baslik->setObjectName("satirBaslik");
    ust->addWidget(baslik);
    ust->addStretch();

    // ── Birim çevirici ──
    //
    // Reçete miktarı bileşenin KENDİ biriminde yazılıyor ve kullanıcı
    // çoğu zaman başka bir birimde düşünüyor: "poşet 30 gram" ama bobin
    // kilogram. Çevrimi elle yapmak, her seferinde sıfır saymak demek ve
    // orada yapılan bir hata doğrudan stoğa yazılıyor.
    //
    // Yalnız AYNI ÖLÇÜNÜN birimleri arasında çeviriyor: gram↔kilogram
    // oranı sabit, kilogram↔metre diye bir oran yok. Kullanıcının kendi
    // açtığı birimler (Top, Balya, Fıs) da burada yok — programın onların
    // kaç gram geldiğini bilmesinin yolu yok.
    ust->addWidget(birimCeviriciKutusu());

    auto *ozellikBtn = new QPushButton(
        QString::fromUtf8("+ Kalem Özellik Değeri Ekle"));
    ozellikBtn->setObjectName("secondaryBtn");
    connect(ozellikBtn, &QPushButton::clicked,
            this, &ItemRowForm::ozellikKutusunuAc);
    ust->addWidget(ozellikBtn);
    kok->addLayout(ust);

    auto *cizgi = new QFrame;
    cizgi->setFrameShape(QFrame::HLine);
    cizgi->setObjectName("ayrac");
    kok->addWidget(cizgi);

    // ── Alanlar: iki kolon ──
    //
    // Sol kolon kalemin KİMLİĞİ, sağ kolon SATIN ALMA bilgisi. İkisi tek
    // kolonda alt alta dizilse form uzayıp satırın altına sığmıyor.
    auto *kolonlar = new QHBoxLayout;
    kolonlar->setSpacing(28);

    auto *sol = new QFormLayout;
    sol->setSpacing(8);
    sol->setLabelAlignment(Qt::AlignLeft | Qt::AlignVCenter);

    m_ad = new QLineEdit;
    m_ad->setObjectName("formInput");
    m_ad->setPlaceholderText(QString::fromUtf8("Navigator A4 80 gr Top"));
    satirEkle(sol, QString::fromUtf8("Asıl kalem adı"), QString::fromUtf8(
        "Tedarikçiden geldiği hâliyle adı. Ana kalem \"A4 kağıt\" olsa bile "
        "bu satır elinde duran asıl şeyi anlatıyor."), m_ad, true);

    // Eksik alan doldurulunca uyarı KENDİLİĞİNDEN kalkıyor.
    //
    // m_adHatali olmadan yazılmıştı ve her TUŞ VURUŞUNDA setStyleSheet
    // çağırıyordu; Qt o çağrıda formun stilini baştan hesaplıyor. Artık
    // yalnız gerçekten işaretliyken bir kez temizliyor.
    connect(m_ad, &QLineEdit::textChanged, this, [this](const QString &metin) {
        if (!m_adHatali || metin.trimmed().isEmpty()) return;
        m_adHatali = false;
        m_ad->setStyleSheet({});
        if (m_hata) m_hata->hide();
    });

    m_stokKodu = new QLineEdit;
    m_stokKodu->setObjectName("formInput");
    m_stokKodu->setPlaceholderText("STK-A4-80");
    satirEkle(sol, QString::fromUtf8("Stok kodu"), QString::fromUtf8(
        "Kalemin tekil kimliği. Boş bırakılırsa otomatik üretiliyor; "
        "iki kalem aynı kodu alamıyor."), m_stokKodu);

    m_barkod = new QLineEdit;
    m_barkod->setObjectName("formInput");
    m_barkod->setPlaceholderText("8680000000001");
    satirEkle(sol, QString::fromUtf8("Barkod"), QString::fromUtf8(
        "Varsa yaz, zorunlu değil. Fiş ve reçete araması barkoddan da "
        "arıyor."), m_barkod);

    auto *birimSatir = new QWidget;
    auto *birimLay = new QHBoxLayout(birimSatir);
    birimLay->setContentsMargins(0, 0, 0, 0);
    birimLay->setSpacing(8);
    m_birim = new QComboBox;
    m_birim->setObjectName("formCombo");
    // Yer tutucu KURULUŞTA ekleniyor, listenin gelmesi beklenmiyor.
    //
    // Liste sunucudan geliyor ve gelmezse kutu TAMAMEN boş kalıyordu: ne
    // yazı, ne ok, ne bir ipucu. Kullanıcı bozuk bir kutuya bakıyordu.
    // Yer tutucuyla kutu hep bir şey gösteriyor; liste gelince üstüne
    // yazılıyor.
    m_birim->addItem(QString::fromUtf8("(seçilmedi)"), QString());
    birimLay->addWidget(m_birim, 1);
    m_yeniBirim = new QPushButton(QString::fromUtf8("+ Ekle"));
    m_yeniBirim->setObjectName("secondaryBtn");
    m_yeniBirim->setMinimumWidth(78);
    m_yeniBirim->setToolTip(QString::fromUtf8("Yeni birim ekle"));
    connect(m_yeniBirim, &QPushButton::clicked,
            this, &ItemRowForm::yeniBirimEkle);
    birimLay->addWidget(m_yeniBirim);
    birimLay->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Her çıkışta TAM ÖLÇEBİLDİĞİN birim.\n\n"
        "Sonradan değiştirilemiyor: eldeki miktar bu birimde ölçülüyor.")));
    sol->addRow(QString::fromUtf8("Birim *"), birimSatir);

    m_baslangicMiktar = new QLineEdit;
    m_baslangicMiktar->setObjectName("formInput");
    m_baslangicMiktar->setPlaceholderText("5");
    m_baslangicEtiket = new QLabel(QString::fromUtf8("Başlangıç miktarı"));
    satirEkle(sol, m_baslangicEtiket, QString::fromUtf8(
        "Şu anda elinde olan miktar.\n\n"
        "YENİ kalemde: kaydedince bu miktarda bir AÇILIŞ HAREKETİ yazılıyor.\n\n"
        "VAR OLAN kalemde: kutu ELDEKİ miktarı gösteriyor. Eldeki miktar "
        "hareketlerin toplamı — her girişte artıyor, her çıkışta azalıyor. "
        "Kalemin üstünde ayrıca saklanan bir sayı yok.\n\n"
        "Düzeltilebilmesi için kalemin açılış dışında hiç hareketi olmaması "
        "gerekiyor; üzerine giriş çıkış bindiyse sunucu düzeltmeyi "
        "reddediyor ve sebebini söylüyor."),
        m_baslangicMiktar);

    // TEMSİLÎ MİKTAR DÜĞMESİ eldeki miktarın hemen altında.
    //
    // Kullanıcı üretim yaptıktan sonra bu kutuya bakıp "bileşenim neden
    // düşmedi" diye soruyor. Cevap ipucu simgesinin arkasında değil,
    // bakılan yerin altında duruyor.
    m_temsiliMiktar = new QPushButton(QString::fromUtf8(
        "Üretim sonucu temsilî miktarı gör"));
    m_temsiliMiktar->setObjectName("temsiliBtn");
    m_temsiliMiktar->setCursor(Qt::PointingHandCursor);
    m_temsiliMiktar->setToolTip(QString::fromUtf8(
        "Kalemlerin stoğu SİPARİŞ GELDİKÇE düşer.\n\n"
        "Bu kalem başka bir kalemin üretim reçetesindeyse, o kalemden "
        "üretim yapıldığında bu kalemin stoğu DÜŞMEZ — çünkü üretim her "
        "zaman olmuyor; mal çoğu zaman sipariş geldikçe hazırlanıyor.\n\n"
        "Pencere, ürettiklerin de sayılsaydı elinde ne kalacağını "
        "gösteriyor ve hiçbir şey yazmıyor."));
    connect(m_temsiliMiktar, &QPushButton::clicked,
            this, &ItemRowForm::temsiliMiktariAc);
    sol->addRow(QString(), m_temsiliMiktar);

    kolonlar->addLayout(sol, 1);

    auto *sag = new QFormLayout;
    sag->setSpacing(8);
    sag->setLabelAlignment(Qt::AlignLeft | Qt::AlignVCenter);

    auto *tedSatir = new QWidget;
    auto *tedLay = new QHBoxLayout(tedSatir);
    tedLay->setContentsMargins(0, 0, 0, 0);
    tedLay->setSpacing(8);
    m_tedarikci = new QComboBox;
    m_tedarikci->setObjectName("formCombo");
    m_tedarikci->addItem(QString::fromUtf8("(yok)"), QString());
    tedLay->addWidget(m_tedarikci, 1);
    m_yeniTedarikci = new QPushButton(QString::fromUtf8("+ Ekle"));
    m_yeniTedarikci->setObjectName("secondaryBtn");
    m_yeniTedarikci->setMinimumWidth(78);
    m_yeniTedarikci->setToolTip(QString::fromUtf8("Yeni tedarikçi ekle"));
    connect(m_yeniTedarikci, &QPushButton::clicked,
            this, &ItemRowForm::yeniTedarikciEkle);
    tedLay->addWidget(m_yeniTedarikci);
    tedLay->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Bu kalemi genelde kimden aldığın. Fiş açarken hazır geliyor.\n\n"
        "Kalemin SABİT tedarikçisi değil: aynı kalemi başka yerden de "
        "alırsan fişte başkasını seçiyorsun.")));
    sag->addRow(QString::fromUtf8("Tedarikçi ismi"), tedSatir);

    auto *markaSatir = new QWidget;
    auto *markaLay = new QHBoxLayout(markaSatir);
    markaLay->setContentsMargins(0, 0, 0, 0);
    markaLay->setSpacing(8);
    m_marka = new QComboBox;
    m_marka->setObjectName("formCombo");
    m_marka->addItem(QString::fromUtf8("(yok)"), QString());
    markaLay->addWidget(m_marka, 1);
    m_yeniMarka = new QPushButton(QString::fromUtf8("+ Ekle"));
    m_yeniMarka->setObjectName("secondaryBtn");
    m_yeniMarka->setMinimumWidth(78);
    m_yeniMarka->setToolTip(QString::fromUtf8("Yeni marka ekle"));
    connect(m_yeniMarka, &QPushButton::clicked,
            this, &ItemRowForm::yeniMarkaEkle);
    markaLay->addWidget(m_yeniMarka);
    markaLay->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Tedarikçinin bu kalemi hangi marka adıyla sattığı.")));
    sag->addRow(QString::fromUtf8("Tedarikçi markası"), markaSatir);

    m_tedarikciBarkod = new QLineEdit;
    m_tedarikciBarkod->setObjectName("formInput");
    m_tedarikciBarkod->setPlaceholderText("4015110000000");
    satirEkle(sag, QString::fromUtf8("Tedarikçi barkodu"), QString::fromUtf8(
        "Malın geldiği kutuda yazan, TEDARİKÇİNİN verdiği kod.\n\n"
        "Yukarıdaki Stok kodu ve Barkod bizim ürettiğimiz kodlar; bu onların "
        "yerine geçmiyor. Aynı kalemi iki tedarikçiden alırsan ikisinin "
        "barkodu farklı olabiliyor — burada SON girilen duruyor, her girişin "
        "kendi barkodu hareket geçmişinde kalıyor."), m_tedarikciBarkod);

    m_birimMaliyet = new QLineEdit;
    m_birimMaliyet->setObjectName("formInput");
    m_birimMaliyet->setPlaceholderText("180,00");
    satirEkle(sag, QString::fromUtf8("Birim maliyeti"), QString::fromUtf8(
        "Açılış hareketinin birim fiyatı. Sonraki alımların fiyatı "
        "fişlerden geliyor; buraya bir daha dokunulmuyor."), m_birimMaliyet);

    m_uretimMaliyet = new QLineEdit;
    m_uretimMaliyet->setObjectName("formInput");
    m_uretimMaliyet->setPlaceholderText("2,50");
    satirEkle(sag, QString::fromUtf8("Üretim maliyeti"), QString::fromUtf8(
        "Bu kalemi ÜRETTİRİRKEN ödediğin birim fiyat.\n\n"
        "Birim maliyetinden ayrı: o satın alırken ödediğin fiyat. Aynı "
        "kalemi bir gün hazır alıyor, bir gün ürettiriyor olabilirsin.\n\n"
        "Buradaki değer VARSAYILAN: stok girişinde üretim seçtiğinde hazır "
        "geliyor ve üstüne yazılabiliyor — fiyat ürettiren kişiye göre "
        "değişiyor."), m_uretimMaliyet);

    m_satinAlmaLinki = new QLineEdit;
    m_satinAlmaLinki->setObjectName("formInput");
    m_satinAlmaLinki->setPlaceholderText("https://...");
    satirEkle(sag, QString::fromUtf8("Satın alma linki"), QString::fromUtf8(
        "Kalemin tedarikçideki ya da üreticideki sayfasının adresi."),
        m_satinAlmaLinki);

    m_kdv = new QComboBox;
    m_kdv->setObjectName("formCombo");
    m_kdv->addItem(QString::fromUtf8("(boş)"), QString());
    for (const QString &oran : {"0", "1", "8", "10", "18", "20"}) {
        m_kdv->addItem(oran + " %", oran);
    }
    satirEkle(sag, QString::fromUtf8("KDV oranı"), QString::fromUtf8(
        "Faturaya ve fiyat hesabına giren oran.\n\n"
        "Özellik değil gerçek alan: özellik serbest metin ve hesap yapan "
        "kod serbest metne güvenemiyor."), m_kdv);

    m_kritikStok = new QLineEdit;
    m_kritikStok->setObjectName("formInput");
    m_kritikStok->setPlaceholderText("500");
    satirEkle(sag, QString::fromUtf8("Kritik stok"), QString::fromUtf8(
        "Eldeki bu sayının altına inince uyarı veriliyor. Boş "
        "bırakılabiliyor.\n\n"
        "Toplam satırında TOPLANMIYOR: iki kalemin kritik eşiğini "
        "toplamak anlamsız."), m_kritikStok);

    kolonlar->addLayout(sag, 1);
    kok->addLayout(kolonlar);
    // ── Özellikler ──
    //
    // Formun HEMEN ALTINDA: eklenen özellik, eklendiği alanların dibinde
    // görünüyor. Açıklama onun da altına iniyor çünkü serbest not, kalemin
    // ölçülebilir bilgilerinden sonra okunan şey.
    auto *ozCizgi = new QFrame;
    ozCizgi->setFrameShape(QFrame::HLine);
    ozCizgi->setObjectName("ayrac");
    kok->addWidget(ozCizgi);

    auto *ozBaslik = new QLabel(QString::fromUtf8("Kalem özellikleri"));
    ozBaslik->setObjectName("altBaslik");
    kok->addWidget(ozBaslik);

    // Izgara, dikey liste değil: özellik kutusu form alanı boyunda ve
    // satırın tamamını kaplamasına gerek yok. İki kutu yan yana giriyor,
    // formun iki kolonuyla aynı hizada.
    m_ozellikLayout = new QGridLayout;
    m_ozellikLayout->setHorizontalSpacing(12);
    m_ozellikLayout->setVerticalSpacing(6);
    m_ozellikLayout->setContentsMargins(0, 0, 0, 0);
    kok->addLayout(m_ozellikLayout);

    m_ozellikBos = new QLabel(QString::fromUtf8(
        "Henüz özellik yok. Sağ üstteki düğmeyle ekleyebilirsin — "
        "örnek: \"A4 Adedi : 100\"."));
    m_ozellikBos->setObjectName("ozellikBos");
    m_ozellikBos->setWordWrap(true);
    kok->addWidget(m_ozellikBos);

    // ── Reçete: neyden oluşuyor ──
    //
    // Kalem özelliklerinden HEMEN SONRA, çünkü en sık karıştırılan ikili
    // bunlar. Özellik bir sayı söylüyor ve hiçbir şey tüketmiyor; reçete
    // tüketiyor. "Bir topta 100 yaprak" özellik, "bir poşet için 0,25 A4"
    // reçete — ikincisinde poşet üretilince A4 defterden düşüyor.
    auto *rcCizgi = new QFrame;
    rcCizgi->setFrameShape(QFrame::HLine);
    rcCizgi->setObjectName("ayrac");
    kok->addWidget(rcCizgi);

    auto *rcUst = new QHBoxLayout;
    rcUst->setSpacing(8);
    auto *rcBaslik = new QLabel(QString::fromUtf8("Kalem reçetesi"));
    rcBaslik->setObjectName("toplamBaslik");
    rcUst->addWidget(rcBaslik);
    rcUst->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Bu kalemden BİR ADET için hangi kalemden ne kadar gittiği.\n\n"
        "SATIR ŞÖYLE OKUNUYOR: \"1 <birim> <işlem> <sayı>\". İşlem "
        "bileşenin kendisini değil, onun BİR BİRİMİNİ işleme sokuyor:\n"
        "  1 Kilogram × 0,03  =  0,03 Kilogram\n"
        "  1 Adet     ÷ 4     =  0,25 Adet\n"
        "Çıkan sayı, bu kalemden BİR ADET üretirken o bileşenden ne "
        "kadar gideceğidir. Miktarı doğrudan biliyorsan \"×\" seçip onu "
        "yaz; bölme yalnız bir kolaylık.\n\n"
        "MİKTAR, BİLEŞENİN KENDİ BİRİMİNDE YAZILIR. Bileşenin birimi "
        "neyse yazdığın sayı da o birimdedir — çevrimi sen yaparsın:\n"
        "  • bileşen KİLOGRAM ise, 30 gram için 0,03 yazılır\n"
        "  • bileşen METRE ise, 25 santim için 0,25 yazılır\n"
        "  • bileşen ADET ise, bir A4'ün çeyreği için 0,25 yazılır\n\n"
        "Çevrim için üst şeritteki BİRİM ÇEVİRİCİYİ kullanabilirsin: "
        "30 gram → 0,03 kilogram.\n\n"
        "Program kendiliğinden çevirmiyor: gram ile kilogram arasındaki "
        "oran sabit ama senin açtığın birimlerin (Top, Balya, Fıs) kaç "
        "gram ya da kaç metre geldiğini bilemiyor.\n\n"
        "ANA KALEM seçersen tüketim o kategorinin havuzundan düşüyor: ilk "
        "alınan marka önce tükeniyor, bitince sıradakine geçiliyor. ASIL "
        "KALEM seçersen yalnız o markadan.\n\n"
        "ÖZELLİKTEN FARKI: özellik yalnız bir sayı söylüyor, hiçbir şey "
        "tüketmiyor. Reçete tüketiyor — eldeki miktarı değiştiren tek "
        "şey bu.")));
    rcUst->addStretch();

    auto *rcBtn = new QPushButton(QString::fromUtf8("+ Bileşen Ekle"));
    rcBtn->setObjectName("secondaryBtn");
    rcBtn->setCursor(Qt::PointingHandCursor);
    connect(rcBtn, &QPushButton::clicked, this, &ItemRowForm::bilesenEkle);
    rcUst->addWidget(rcBtn);
    kok->addLayout(rcUst);

    m_receteLayout = new QGridLayout;
    m_receteLayout->setHorizontalSpacing(10);
    m_receteLayout->setVerticalSpacing(6);
    m_receteLayout->setContentsMargins(0, 0, 0, 0);
    kok->addLayout(m_receteLayout);

    m_receteBos = new QLabel(QString::fromUtf8(
        "Bu kalem hangi alt kalemlerden kaçar adet oluşuyorsa sağ üstteki "
        "düğmeyle ekleyin — örnek: \"A4 Kağıt × 0,25\" bir adet bu "
        "kalemde bir A4'ün çeyreğinin kullanıldığını söyler.\n"
        "Miktar BİLEŞENİN KENDİ BİRİMİNDE yazılır: bileşen kilogramsa "
        "30 gram için 0,03 yazılır. Boş bırakılırsa kalem al-sat kalem "
        "sayılır."));
    m_receteBos->setObjectName("ozellikBos");
    m_receteBos->setWordWrap(true);
    kok->addWidget(m_receteBos);

    // ── Ana kalem cinsinden toplam ──
    //
    // Kalem özellikleri ile Açıklama ARASINDA: özelliklerin ne işe
    // yaradığının cevabı bu satır. "5 top" ile "A4 Adedi : 100" ayrı ayrı
    // bir şey söylemiyor; ikisinin çarpımı "500 yaprak" diyor.
    //
    // Bu da bir FORMÜL özelliği — ayrı bir mekanizma değil. Kullanıcı
    // buraya kurduğu formülü "Ana Kalem Cinsinden Toplam" adıyla
    // kaydediyor ve Ana Kalemler sayfasında o ad kolon açıyor.
    auto *tpCizgi = new QFrame;
    tpCizgi->setFrameShape(QFrame::HLine);
    tpCizgi->setObjectName("ayrac");
    kok->addWidget(tpCizgi);

    auto *tpKutu = new QWidget;
    tpKutu->setObjectName("toplamKutu");
    tpKutu->setAttribute(Qt::WA_StyledBackground, true);
    auto *tpKok = new QVBoxLayout(tpKutu);
    tpKok->setContentsMargins(14, 12, 14, 13);
    tpKok->setSpacing(10);

    auto *tpUst = new QHBoxLayout;
    tpUst->setSpacing(8);
    auto *tpBaslik = new QLabel(
        QString::fromUtf8("Ana Kalem Cinsinden Toplam Miktar"));
    tpBaslik->setObjectName("toplamBaslik");
    tpUst->addWidget(tpBaslik);
    tpUst->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Bu kalemin ana kalem biriminden kaç tane ettiği.\n\n"
        "Örnek: 5 top aldın ve bir topta 100 yaprak var.\n"
        "Formül \"Başlangıç Miktarı × A4 Adedi\" olunca 500 yaprak çıkıyor.\n\n"
        "ANA KALEMLER sayfasındaki TOPLAM kolonu bu sonuçları topluyor; "
        "kalemin diğer özellikleri oraya girmiyor.\n\n"
        "Hesap her okumada yenileniyor: miktar değişince toplam da "
        "değişiyor.")));
    tpUst->addStretch();

    auto *tpBtn = new QPushButton(QString::fromUtf8("Formül Gir"));
    tpBtn->setObjectName("secondaryBtn");
    tpBtn->setCursor(Qt::PointingHandCursor);
    tpUst->addWidget(tpBtn);
    tpKok->addLayout(tpUst);

    // Okunuşu bir denklem: ADI = FORMÜL = SONUÇ.
    //
    // Sonuç EKRANDA hesaplanıyor, sunucudan beklenmiyor: kullanıcı formülü
    // kurduğu anda doğru kurup kurmadığını görmek zorunda. Kaydettikten
    // sonra görünse yanlış formül kaydedilmiş olurdu.
    auto *tpSatir = new QHBoxLayout;
    tpSatir->setSpacing(10);

    auto *esit1 = new QLabel(QString::fromUtf8("="));
    esit1->setObjectName("toplamEsittir");
    tpSatir->addWidget(esit1);

    m_toplamOzet = new QLabel;
    m_toplamOzet->setObjectName("toplamFormul");
    m_toplamOzet->setWordWrap(true);
    m_toplamOzet->setAttribute(Qt::WA_StyledBackground, true);
    tpSatir->addWidget(m_toplamOzet, 1);

    auto *esit2 = new QLabel(QString::fromUtf8("="));
    esit2->setObjectName("toplamEsittir");
    tpSatir->addWidget(esit2);

    m_toplamSonuc = new QLabel;
    m_toplamSonuc->setObjectName("toplamSonuc");
    m_toplamSonuc->setAlignment(Qt::AlignCenter);
    m_toplamSonuc->setMinimumWidth(110);
    m_toplamSonuc->setAttribute(Qt::WA_StyledBackground, true);
    tpSatir->addWidget(m_toplamSonuc);

    tpKok->addLayout(tpSatir);
    kok->addWidget(tpKutu);

    connect(tpBtn, &QPushButton::clicked, this, [this] {
        // Toplam formülünde YALNIZ miktar değişkenleri var: KDV oranını ya
        // da birim maliyetini toplama katmak, çıkan sayıyı miktar olmaktan
        // çıkarırdı. "3000 yaprak" bir miktar, "3000 yaprak + %20" değil.
        const auto degiskenler = formulDegiskenleri(true);
        const QJsonArray yeni = formulKur(
            this, QString::fromUtf8("Ana Kalem Cinsinden Toplam Miktar"),
            degiskenler, m_toplamFormulu);
        if (yeni.isEmpty()) return;
        m_toplamFormulu = yeni;
        toplamiTazele();
    });

    // ── Açıklama ──
    //
    // Tek kolona sığmıyor ve iki kolondan birine konsa o kolonu uzatıp
    // formu dengesiz bırakıyor; o yüzden en altta, tam genişlikte duruyor.
    auto *acCizgi = new QFrame;
    acCizgi->setFrameShape(QFrame::HLine);
    acCizgi->setObjectName("ayrac");
    kok->addWidget(acCizgi);

    auto *acUst = new QHBoxLayout;
    acUst->setSpacing(8);
    auto *acBaslik = new QLabel(QString::fromUtf8("Açıklama"));
    acBaslik->setObjectName("altBaslik");
    acUst->addWidget(acBaslik);
    acUst->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Bu kalem hakkında serbest not: nereden alındığı, neye dikkat "
        "edilmesi gerektiği, hangi işte kullanıldığı.\n\n"
        "Hiçbir hesaba girmiyor; ölçülebilir bir bilgi yazacaksan onu "
        "özellik olarak sayı türünde eklemek daha iyi.")));
    acUst->addStretch();
    kok->addLayout(acUst);

    m_aciklama = new QTextEdit;
    m_aciklama->setObjectName("formInput");
    m_aciklama->setMaximumHeight(72);
    m_aciklama->setPlaceholderText(QString::fromUtf8(
        "Yazan Kağıt'tan alınıyor, 500'lü topları kalmadığında 100'lü "
        "geliyor."));
    kok->addWidget(m_aciklama);

    m_hata = new QLabel;
    m_hata->setWordWrap(true);
    m_hata->setObjectName("hataSatiri");
    m_hata->hide();
    kok->addWidget(m_hata);

    auto *alt = new QHBoxLayout;
    alt->addStretch();
    auto *iptal = new QPushButton(QString::fromUtf8("İptal"));
    iptal->setObjectName("secondaryBtn");
    connect(iptal, &QPushButton::clicked, this,
            [this] { emit vazgecildi(); });
    alt->addWidget(iptal);

    // Düğme yazısı duruma göre: yeni satırda "Kalemi Ekle", var olan bir
    // satır düzeltilirken "Kalemi Güncelle". Aynı yazı iki iş için
    // kullanılınca kullanıcı neyin olacağını düğmeden okuyamıyor.
    m_ekleBtn = new QPushButton(QString::fromUtf8("Kalemi Ekle"));
    auto *ekle = m_ekleBtn;
    ekle->setObjectName("primaryBtn");
    connect(ekle, &QPushButton::clicked, this, [this] {
        if (!denetle()) return;
        emit kaydedildi(satir());
    });
    alt->addWidget(ekle);
    kok->addLayout(alt);
    m_dugmeSeridi = alt;
    m_iptalBtn = iptal;

    // ── Toplamın canlı kalması ──
    //
    // Formül bu alanları çağırıyor; biri değişince toplam da değişiyor.
    // Kullanıcı miktarı 5'ten 10'a çıkardığı anda toplamın 500'den 1000'e
    // gittiğini görmek zorunda — kaydedip geri gelmek zorunda değil.
    connect(m_baslangicMiktar, &QLineEdit::textChanged, this,
            [this] { toplamiTazele(); });
    connect(m_kritikStok, &QLineEdit::textChanged, this,
            [this] { toplamiTazele(); });
    connect(m_kdv, &QComboBox::currentIndexChanged, this,
            [this](int) { toplamiTazele(); });

    toplamiTazele();
}

// satirEkle, etiketi KENDİ QLabel'ıyla koyar.
//
// Metin veren sürümde Qt etiketi kendi kuruyor ve ona sonradan erişmek
// labelForField ile dolaylı oluyor. Yazısı değişecek olan tek satır için
// etiketi çağıran kuruyor.
void ItemRowForm::satirEkle(QFormLayout *form, QLabel *etiket,
                            const QString &aciklama, QWidget *alan)
{
    auto *kap = new QWidget;
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);
    lay->addWidget(alan, 1);
    lay->addWidget(ipucuEtiketi(aciklama));
    form->addRow(etiket, kap);
}

void ItemRowForm::satirEkle(QFormLayout *form, const QString &etiket,
                            const QString &aciklama, QWidget *alan,
                            bool zorunlu)
{
    auto *kap = new QWidget;
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(0, 0, 0, 0);
    lay->setSpacing(8);
    lay->addWidget(alan, 1);
    lay->addWidget(ipucuEtiketi(aciklama));
    form->addRow(zorunlu ? etiket + " *" : etiket, kap);
}

// ───────── Listeler ─────────

void ItemRowForm::listeleriTekrarDene(int deneme)
{
    // Üç liste aynı anda başarısız olabiliyor; yineleme bir kez kuruluyor.
    if (m_listeTekrari) return;

    if (deneme >= kAzamiListeDenemesi) {
        // Pes edildi ve bu EKRANA yazılıyor. Sessiz kalınsaydı kullanıcı
        // boş bir birim kutusuna bakıp "bu niye boş" diye sorardı —
        // nitekim sordu.
        if (m_hata) {
            m_hata->setText(QString::fromUtf8(
                "Birim, marka ve tedarikçi listeleri alınamadı. Sunucuya "
                "ulaşılamıyor; bağlantı gelince formu kapatıp yeniden açın."));
            m_hata->show();
        }
        return;
    }

    m_listeTekrari = true;
    QTimer::singleShot(kListeTekrarGecikmesi, this,
                       [this, deneme, kendim = QPointer<ItemRowForm>(this)] {
        // Form kapandıysa yineleme HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        m_listeTekrari = false;
        listeleriYukle(deneme + 1);
    });
}

void ItemRowForm::listeleriYukle(int deneme)
{
    kaynaklariYukle();
    // Birim kurulumu BURADA YAPILMIYOR: varsayılan birimleri kurmak bir
    // yazma işi ve oturumda bir kez ana formda yapılıyor. Satır formu her
    // açıldığında yazmaya gitmek gereksiz.
    m_api->listCatalogUnits(m_sellerId, [this, deneme, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonArray units) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) { listeleriTekrarDene(deneme); return; }
        const QString onceki = m_birim->currentData().toString();
        m_birim->blockSignals(true);
        m_birim->clear();
        m_birim->addItem(QString::fromUtf8("(seçilmedi)"), QString());
        for (const auto &v : units) {
            const auto o = v.toObject();
            m_birim->addItem(o["name"].toString(), o["id"].toString());
        }
        if (!onceki.isEmpty()) {
            const int i = m_birim->findData(onceki);
            if (i >= 0) m_birim->setCurrentIndex(i);
        }
        m_birim->blockSignals(false);
    });

    m_api->listCatalogBrands(m_sellerId, [this, deneme, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonArray brands) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) { listeleriTekrarDene(deneme); return; }
        const QString onceki = m_marka->currentData().toString();
        m_marka->clear();
        m_marka->addItem(QString::fromUtf8("(yok)"), QString());
        for (const auto &v : brands) {
            const auto o = v.toObject();
            m_marka->addItem(o["name"].toString(), o["id"].toString());
        }
        if (!onceki.isEmpty()) {
            const int i = m_marka->findData(onceki);
            if (i >= 0) m_marka->setCurrentIndex(i);
        }
    });

    m_api->listCatalogSuppliers(m_sellerId, [this, deneme, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonArray sup) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) { listeleriTekrarDene(deneme); return; }
        const QString onceki = m_tedarikci->currentData().toString();
        m_tedarikci->clear();
        m_tedarikci->addItem(QString::fromUtf8("(yok)"), QString());
        for (const auto &v : sup) {
            const auto o = v.toObject();
            m_tedarikci->addItem(o["name"].toString(), o["id"].toString());
        }
        if (!onceki.isEmpty()) {
            const int i = m_tedarikci->findData(onceki);
            if (i >= 0) m_tedarikci->setCurrentIndex(i);
        }
    });
}

void ItemRowForm::kaynaklariYukle()
{
    if (m_sellerId.isEmpty()) return;

    m_api->listCatalogFormulaSources(m_sellerId,
        [this, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonObject yanit) {
        // Form kapandıysa geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) return;
        m_kaynaklar   = kaynaklariCoz(yanit);
        m_disDegerler = disDegerler(m_kaynaklar);
        // Kayıtlı bir formül başka kalemi çağırıyor olabilir: değerleri
        // ancak şimdi bilinir oldu ve satırların yeniden yazılması gerek.
        ozellikleriCiz();
    });
}

void ItemRowForm::yeniBirimEkle()
{
    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni birim"),
        QString::fromUtf8("Stoğun tutulacağı ölçü. Kalem başına tek tane "
                          "ve hareketi olan kalemde değiştirilemiyor."),
        QString::fromUtf8("Birim adı"),
        QString::fromUtf8("örnek: fıs"),
        QString::fromUtf8("Birimi Ekle"));
    if (ad.isEmpty()) return;

    m_api->createCatalogUnit(m_sellerId, ad,
        [this, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonObject unit, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            QMessageBox::warning(this, QString::fromUtf8("Yeni birim"), hata);
            return;
        }
        m_birim->addItem(unit["name"].toString(), unit["id"].toString());
        m_birim->setCurrentIndex(m_birim->count() - 1);
    });
}

void ItemRowForm::yeniMarkaEkle()
{
    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni marka"),
        QString::fromUtf8("Tedarikçinin bu mala verdiği marka adı."),
        QString::fromUtf8("Marka adı"),
        QString::fromUtf8("örnek: CopyMaster"),
        QString::fromUtf8("Markayı Ekle"));
    if (ad.isEmpty()) return;

    m_api->createCatalogBrand(m_sellerId, ad,
        [this, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonObject brand, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            QMessageBox::warning(this, QString::fromUtf8("Yeni marka"), hata);
            return;
        }
        m_marka->addItem(brand["name"].toString(), brand["id"].toString());
        m_marka->setCurrentIndex(m_marka->count() - 1);
    });
}

void ItemRowForm::yeniTedarikciEkle()
{
    const QString ad = metinKutusu(
        this, QString::fromUtf8("Yeni tedarikçi"),
        QString::fromUtf8("Tedarikçiyi şimdi açıyorsun; yalnız unvanı "
                          "soruluyor. Vergi dairesi, adres ve iletişim "
                          "Müşteri ve Tedarikçi ekranından tamamlanıyor."),
        QString::fromUtf8("Tedarikçi unvanı"),
        QString::fromUtf8("örnek: Yazan Kağıt Ltd. Şti."),
        QString::fromUtf8("Tedarikçiyi Ekle"));
    if (ad.isEmpty()) return;

    QJsonObject body;
    body["role"]  = "supplier";
    body["title"] = ad;
    m_api->createBusinessPartner(body,
        [this, kendim = QPointer<ItemRowForm>(this)](bool ok, QJsonObject partner, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor: `this` sarkıyor.
        if (!kendim) return;
        if (!ok) {
            QMessageBox::warning(this, QString::fromUtf8("Yeni tedarikçi"), hata);
            return;
        }
        m_tedarikci->addItem(partner["title"].toString(),
                             partner["id"].toString());
        m_tedarikci->setCurrentIndex(m_tedarikci->count() - 1);
    });
}

// ───────── Özellikler ─────────

void ItemRowForm::ozellikKutusunuAc()
{
    QDialog kutu(this);
    kutu.setWindowTitle(QString::fromUtf8("Kalem Özellik Değeri"));
    kutu.setMinimumWidth(420);
    kutu.setStyleSheet("QDialog { background:#FFFFFF; }");

    auto *kok = new QVBoxLayout(&kutu);
    kok->setContentsMargins(20, 18, 20, 16);
    kok->setSpacing(12);

    auto *form = new QFormLayout;
    form->setSpacing(10);

    auto *anahtar = new QComboBox;
    anahtar->setObjectName("formCombo");
    anahtar->setEditable(true);
    anahtar->addItem(QString());
    anahtar->addItems(kOnerilenAnahtarlar);
    anahtar->setCurrentText(QString());
    form->addRow(QString::fromUtf8("Özellik adı"), anahtar);

    // Değer türü İKİ YUVARLAK DÜĞME, checkbox değil: checkbox'ta "ikisi de
    // işaretsiz" diye bir hâl doğuyor ve o hâlde değerin ne tip olduğu
    // belirsiz kalıyor.
    auto *turKap = new QWidget;
    auto *turLay = new QHBoxLayout(turKap);
    turLay->setContentsMargins(0, 0, 0, 0);
    turLay->setSpacing(16);
    auto *metin = new QRadioButton(QString::fromUtf8("Metin"));
    auto *sayi  = new QRadioButton(QString::fromUtf8("Sayı"));
    // UCUNCU TUR: degeri baska degerlerden HESAPLANAN ozellik.
    auto *formul = new QRadioButton(QString::fromUtf8("Sistem değişkeni"));
    metin->setChecked(true);
    turLay->addWidget(metin);
    turLay->addWidget(sayi);
    turLay->addWidget(formul);
    turLay->addWidget(ipucuEtiketi(QString::fromUtf8(
        "Sayı seçilen özellik TOPLANABİLİYOR ve hesaba girebiliyor: "
        "\"A4 Adedi : 100\" gibi.\n\n"
        "Metin özellik hiçbir hesaba girmiyor: \"Renk : mavi\" gibi.\n\n"
        "Sistem değişkeni, değeri BAŞKA DEĞERLERDEN hesaplanan özellik: "
        "\"Başlangıç Miktarı × A4 Adedi\" gibi. Hesap her okumada "
        "yenileniyor; miktar değişince sonuç da değişiyor.")));
    turLay->addStretch();
    form->addRow(QString::fromUtf8("Değer türü"), turKap);

    auto *deger = new QLineEdit;
    deger->setObjectName("formInput");
    deger->setPlaceholderText("100");
    form->addRow(QString::fromUtf8("Değer"), deger);
    const int degerSatiri = form->rowCount() - 1;

    // FORMUL satiri: sistem degiskeni secilince acilan kurucu ve kurulan
    // formulun okunur hali. Deger kutusu o turde kapaniyor; degeri
    // kullanici yazmiyor, hesap uretiyor.
    QJsonArray formulTokens;
    auto *formulKap = new QWidget;
    auto *fLay = new QHBoxLayout(formulKap);
    fLay->setContentsMargins(0, 0, 0, 0);
    fLay->setSpacing(8);
    auto *formulOzet = new QLabel(QString::fromUtf8("Sistem formülü girin"));
    formulOzet->setWordWrap(true);
    formulOzet->setStyleSheet("color:#64748B; font-size:12px;");
    auto *formulBtn = new QPushButton(QString::fromUtf8("Formül Gir"));
    formulBtn->setObjectName("secondaryBtn");
    formulBtn->setCursor(Qt::PointingHandCursor);
    fLay->addWidget(formulOzet, 1);
    fLay->addWidget(formulBtn);
    form->addRow(QString::fromUtf8("Formül"), formulKap);
    const int formulSatiri = form->rowCount() - 1;
    kok->addLayout(form);

    // Tür değişince satırın biri EKRANDAN KALKIYOR, kilitlenmiyor.
    //
    // Kilitli kutu "burada bir şey olacak ama olmuyor" diyor ve kullanıcı
    // neden yazamadığını arıyor. Metin ve sayıda değer kutusu var, formül
    // kutusu yok; sistem değişkeninde tersi — değeri kullanıcı yazmıyor,
    // hesap üretiyor.
    auto turuTazele = [form, deger, sayi, formul, degerSatiri, formulSatiri] {
        const bool formulMu = formul->isChecked();
        form->setRowVisible(degerSatiri, !formulMu);
        form->setRowVisible(formulSatiri, formulMu);
        deger->setPlaceholderText(sayi->isChecked() ? "100"
                                                    : QString::fromUtf8("mavi"));
    };
    connect(metin,  &QRadioButton::toggled, &kutu, [turuTazele](bool) { turuTazele(); });
    connect(sayi,   &QRadioButton::toggled, &kutu, [turuTazele](bool) { turuTazele(); });
    connect(formul, &QRadioButton::toggled, &kutu, [turuTazele](bool) { turuTazele(); });
    turuTazele();

    connect(formulBtn, &QPushButton::clicked, &kutu,
            [this, &kutu, anahtar, &formulTokens, formulOzet] {
        // KAYNAK AĞACI veriliyor: kalem özelliği BAŞKA kalemlerin
        // değerlerinden hesaplanabiliyor. "Bu poşete bir A4 kağıdının
        // çeyreği giriyor" demek için A4 kaleminin miktarını okumak
        // gerekiyor ve o sayıyı elle kopyalamak miktar değiştiğinde
        // yanlışa dönerdi.
        //
        // Ana kalem cinsinden toplam formülünde ağaç VERİLMİYOR: o toplam
        // kalemin kendi miktarından çıkmak zorunda.
        const auto degiskenler = formulDegiskenleri();
        const QJsonArray yeni = formulKur(&kutu, anahtar->currentText().trimmed(),
                                          degiskenler, formulTokens, m_kaynaklar);
        if (yeni.isEmpty()) return;
        formulTokens = yeni;
        formulOzet->setText(formulMetni(formulTokens, degiskenler, m_kaynaklar));
    });

    auto *uyari = new QLabel;
    uyari->setWordWrap(true);
    uyari->setStyleSheet("color:#B91C1C; font-size:12px; font-weight:600;");
    uyari->hide();
    kok->addWidget(uyari);

    auto *dugmeler = new QDialogButtonBox(
        QDialogButtonBox::Ok | QDialogButtonBox::Cancel);
    dugmeler->button(QDialogButtonBox::Ok)->setText(
        QString::fromUtf8("Ekle"));
    dugmeler->button(QDialogButtonBox::Cancel)->setText(
        QString::fromUtf8("İptal"));
    kok->addWidget(dugmeler);

    connect(dugmeler, &QDialogButtonBox::rejected, &kutu, &QDialog::reject);
    connect(dugmeler, &QDialogButtonBox::accepted, &kutu, [&] {
        const QString ad = anahtar->currentText().trimmed();
        if (ad.isEmpty()) {
            uyari->setText(QString::fromUtf8("Özellik adı boş olamaz."));
            uyari->show();
            return;
        }
        for (const auto &o : m_ozellikler) {
            if (o.anahtar.compare(ad, Qt::CaseInsensitive) == 0) {
                uyari->setText(QString::fromUtf8(
                    "\"%1\" bu kalemde zaten var; değerini tek satırda "
                    "topla.").arg(ad));
                uyari->show();
                return;
            }
        }
        // Sayı türünün değeri EKRANDA kesiliyor. Sunucu da kesiyor ama
        // oraya gitmek gereksiz bir tur: kullanıcı yazdığı anda görmeli.
        if (sayi->isChecked()) {
            QString ham = deger->text().trimmed();
            ham.replace(',', '.');
            bool sayiMi = false;
            ham.toDouble(&sayiMi);
            if (ham.isEmpty() || !sayiMi) {
                uyari->setText(QString::fromUtf8(
                    "Değer türü Sayı seçildi; değer sayı olmak zorunda."));
                uyari->show();
                return;
            }
        }
        if (formul->isChecked() && formulTokens.isEmpty()) {
            uyari->setText(QString::fromUtf8(
                "Sistem değişkeni seçildi; önce formülü kurun."));
            uyari->show();
            return;
        }
        kutu.accept();
    });

    if (kutu.exec() != QDialog::Accepted) return;

    QString tur = "text";
    if (sayi->isChecked())   tur = "number";
    if (formul->isChecked()) tur = "formula";
    ozellikEkle(anahtar->currentText().trimmed(), deger->text().trimmed(),
                tur, formulTokens);
}

// formulDegiskenleri, formul kurucusunda secilebilen degiskenler.
//
// Iki kaynak: bu formun ALANLARI ve bu kalemin SAYI turundeki ozellikleri.
// Metin ozellik listede yok — "mavi x 5" diye bir hesap olmadigi icin.
QList<FormulaVariable> ItemRowForm::formulDegiskenleri(bool yalnizMiktar) const
{
    QList<FormulaVariable> out;

    // Anahtarlar INGILIZCE ve kalici: ekrandaki Turkce ad degisse bile
    // kayitli formuller bozulmuyor.
    out << FormulaVariable{"field", "opening_quantity",
                           QString::fromUtf8("Başlangıç Miktarı")};
    out << FormulaVariable{"field", "balance",
                           QString::fromUtf8("Güncel Miktar")};
    if (!yalnizMiktar) {
        out << FormulaVariable{"field", "vat_rate",
                               QString::fromUtf8("KDV Oranı")};
        out << FormulaVariable{"field", "low_stock_threshold",
                               QString::fromUtf8("Kritik Stok")};
    }

    // BİRİM MALİYETİ listede YOK, bilerek: açılış fiyatı kalemin bir alanı
    // değil, açılış hareketinin alanı ve kalem okunurken geri gelmiyor.
    // Listede dursa kullanıcı seçer, formül kaydedilir ve sonuç hiçbir
    // zaman çıkmazdı. Eski kayıtlar bozulmasın diye sunucu o alanı hâlâ
    // TANIYOR; yalnız yeni formülde seçilemiyor.

    for (const auto &o : m_ozellikler) {
        if (o.tur == QLatin1String("text")) continue;
        out << FormulaVariable{"attr", o.anahtar, o.anahtar};
    }
    return out;
}

QHash<QString, QString> ItemRowForm::alanDegerleri() const
{
    QHash<QString, QString> out;

    // Başlangıç miktarı ile güncel miktar AYNI kutudan okunuyor ve bu
    // doğru: yeni kalemde açılış miktarı zaten eldeki miktar, var olan
    // kalemde de o kutu eldeki miktarı gösteriyor (doldur() öyle
    // yazıyor). Sunucu da aynı eşlemeyi yapıyor.
    const QString miktar = m_baslangicMiktar->text().trimmed();
    out.insert("opening_quantity", miktar);
    out.insert("balance", miktar);

    out.insert("vat_rate", m_kdv->currentData().toString());
    out.insert("low_stock_threshold", m_kritikStok->text().trimmed());
    return out;
}

QHash<QString, QString> ItemRowForm::ozellikDegerleri() const
{
    QHash<QString, QString> out;
    const QHash<QString, QString> alanlar = alanDegerleri();

    // SAYI türündekilerin değeri kullanıcının yazdığı metin.
    for (const auto &o : m_ozellikler) {
        if (o.tur == QLatin1String("number")) out.insert(o.anahtar, o.deger);
    }

    // FORMÜL türündekiler birbirini çağırabiliyor: her tur, o tura kadar
    // çözülenlerle yeni formüllerin önünü açıyor. Tur sayısı özellik
    // sayısıyla sınırlı — birbirini çağıran iki formül varsa hiçbir tur
    // ilerlemiyor ve döngü kendiliğinden duruyor.
    for (int tur = 0; tur < m_ozellikler.size(); ++tur) {
        bool ilerledi = false;
        for (const auto &o : m_ozellikler) {
            if (o.tur != QLatin1String("formula")) continue;
            if (out.contains(o.anahtar)) continue;
            const QString s = formulSonucu(o.formul, alanlar, out, m_disDegerler);
            if (s.isEmpty()) continue;
            out.insert(o.anahtar, s);
            ilerledi = true;
        }
        if (!ilerledi) break;
    }
    return out;
}

void ItemRowForm::toplamiTazele()
{
    if (!m_toplamOzet || !m_toplamSonuc) return;

    // Durum ÖZELLİK olarak taşınıyor, stil tek tabloda duruyor: her
    // tazelemede setStyleSheet çağrılsa Qt bütün formun stilini baştan
    // hesaplardı ve miktar kutusuna yazarken takılma hissedilirdi.
    auto boyaDurumu = [](QLabel *l, bool bos) {
        const QString yeni = bos ? "true" : "false";
        if (l->property("bos").toString() == yeni) return;
        l->setProperty("bos", yeni);
        l->style()->unpolish(l);
        l->style()->polish(l);
    };

    if (m_toplamFormulu.isEmpty()) {
        m_toplamOzet->setText(QString::fromUtf8(
            "Formül kurulmadı — bu kalem kategorinin toplamına girmiyor"));
        m_toplamSonuc->setText(QString::fromUtf8("—"));
        boyaDurumu(m_toplamOzet, true);
        boyaDurumu(m_toplamSonuc, true);
        return;
    }

    m_toplamOzet->setText(formulMetni(m_toplamFormulu, formulDegiskenleri(true)));
    boyaDurumu(m_toplamOzet, false);

    const QString sonuc =
        formulSonucu(m_toplamFormulu, alanDegerleri(), ozellikDegerleri(),
                     m_disDegerler);
    if (sonuc.isEmpty()) {
        // Sonuç yok: formülün çağırdığı bir değer henüz girilmemiş. Sıfır
        // yazılsaydı "hiç yok" derdi ve o yalan olurdu.
        m_toplamSonuc->setText(QString::fromUtf8("—"));
        m_toplamSonuc->setToolTip(QString::fromUtf8(
            "Formülün çağırdığı bir değer henüz girilmemiş."));
        boyaDurumu(m_toplamSonuc, true);
        return;
    }
    m_toplamSonuc->setText(sonuc);
    m_toplamSonuc->setToolTip(QString::fromUtf8(
        "Ekranda hesaplandı. Kaydedince Ana Kalemler sayfasındaki TOPLAM "
        "kolonuna bu sayı giriyor."));
    boyaDurumu(m_toplamSonuc, false);
}

void ItemRowForm::ozellikEkle(const QString &anahtar, const QString &deger,
                              const QString &tur, const QJsonArray &formul)
{
    // yeni = true: bu oturumda eklenen satır amber çerçeveyle işaretleniyor.
    // Sunucudan yüklenen satırlar doldur() içinde doğrudan ekleniyor ve
    // yeni kalmıyor.
    m_ozellikler.append({anahtar, deger, tur, formul, true});
    ozellikleriCiz();
}

QString ItemRowForm::bilesenMiktari(const QString &islem, const QString &sayi)
{
    QString ham = sayi.trimmed();
    ham.replace(',', '.');
    bool ok = false;
    const double n = ham.toDouble(&ok);
    if (!ok) return {};

    // Hesap BİR ADET üstünde: reçete miktarı üst kalemin bir birimi için
    // yazılıyor.
    double sonuc = 0;
    if (islem == "*")       sonuc = 1.0 * n;
    else if (islem == "/")  { if (n == 0) return {}; sonuc = 1.0 / n; }
    else if (islem == "+")  sonuc = 1.0 + n;
    else if (islem == "-")  sonuc = 1.0 - n;
    else if (islem == "%")  sonuc = n / 100.0;
    else return {};

    // Sıfır ve eksi miktar anlamsız: tüketmeyen bir satır satır değildir.
    if (sonuc <= 0) return {};

    // Altı ondalık hane, sondaki sıfırlar atılmış: sunucunun Quantity
    // ölçeği de altı hane.
    QString s = QString::number(sonuc, 'f', 6);
    while (s.endsWith('0')) s.chop(1);
    if (s.endsWith('.')) s.chop(1);
    return s;
}

void ItemRowForm::bilesenEkle()
{
    // Bileşen serbest metin olarak YAZILMIYOR, var olan kayıtlar arasından
    // seçiliyor: yazılsaydı hangi kalemin kastedildiği belirsiz kalır ve
    // stok düşülecek kayıt bulunamazdı.
    //
    // Seçici İKİ KADEMELİ: ana kalem de asıl kalem de seçilebiliyor.
    // Kullanıcı "A4 Kağıt" demek istediğinde üç markayı ayrı ayrı
    // seçmek zorunda kalmıyor.
    const QString kendiId = m_kaynak["component_item_id"].toString();
    const QJsonObject secilen =
        ComponentPickerDialog::sec(m_api, m_sellerId, kendiId, this);
    if (secilen.isEmpty()) return;

    const bool kategoriMi = secilen["kind"].toString() == QLatin1String("group");
    const QString id = secilen["id"].toString();

    for (const auto &b : m_bilesenler) {
        if ((kategoriMi && b.groupId == id) || (!kategoriMi && b.itemId == id)) {
            uyariKutusu(this, QString::fromUtf8("Bileşen"),
                        QString::fromUtf8(
                            "Bu kayıt reçetede zaten var. Miktarını "
                            "satırdan değiştirebilirsin."));
            return;
        }
    }

    Bilesen b;
    if (kategoriMi) b.groupId = id;
    else            b.itemId  = id;
    b.ad       = secilen["name"].toString();
    b.birimAdi = secilen["unit_name"].toString();
    // İşlem ve sayı BOŞ başlıyor. Çarpma seçili gelseydi kullanıcı
    // seçtiğini sanıp geçerdi; "İşlem seçiniz" yazısı ne yapması
    // gerektiğini söylüyor. Sayı da 1 değil boş: "bir adet gidiyor"
    // varsayımı sessizce yanlış bir reçete kurardı.
    m_bilesenler.append(b);
    receteyiCiz();
    olculeriYukle(b.itemId, b.groupId);
}

// olculeriYukle, bir bileşenin ölçü seçeneklerini sunucudan ister.
//
// Seçenekler ekranda YAZILI DEĞİL: her kalemin kendi özellikleri farklı
// ve bir firmada "A4 Kağıdı Adedi" olan ölçü başka firmada "Kutudaki
// Çift" oluyor. Liste kalemin kendi verisinden geliyor.
void ItemRowForm::olculeriYukle(const QString &itemId, const QString &groupId)
{
    const QString anahtar = groupId.isEmpty() ? ("i:" + itemId)
                                              : ("g:" + groupId);
    m_api->listCatalogComponentBases(m_sellerId, itemId, groupId,
        [this, kendim = QPointer<ItemRowForm>(this), anahtar]
        (bool ok, QJsonArray liste) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        for (int i = 0; i < m_bilesenler.size(); ++i) {
            Bilesen &b = m_bilesenler[i];
            const QString k = b.groupId.isEmpty() ? ("i:" + b.itemId)
                                                  : ("g:" + b.groupId);
            if (k != anahtar) continue;
            b.olculerGeldi = true;
            if (ok) b.olculer = liste;
            // Tek seçenek varsa kendiliğinden seçiliyor: kullanıcıya
            // tek şıklı bir liste sormak boş bir adım.
            if (ok && liste.size() == 1 && b.olcuKind.isEmpty()) {
                b.olcuKind = liste.at(0).toObject()["kind"].toString();
                b.olcuKey  = liste.at(0).toObject()["key"].toString();
            }
        }
        receteyiCiz();
    });
}

void ItemRowForm::receteyiCiz()
{
    // Liste baştan çiziliyor; özellik listesiyle aynı gerekçe: tek tek
    // widget takip etmek silme sırasında indeks kaymasına açık.
    //
    // DİKKAT: sayı kutusuna her harf yazıldığında burası ÇAĞRILMIYOR.
    // Çağrılsaydı kutu silinip yeniden kurulur ve imleç kaybolurdu.
    while (QLayoutItem *eski = m_receteLayout->takeAt(0)) {
        if (QWidget *w = eski->widget()) w->deleteLater();
        delete eski;
    }

    for (int i = 0; i < m_bilesenler.size(); ++i) {
        const Bilesen &b = m_bilesenler[i];
        const bool kategoriMi = !b.groupId.isEmpty();
        // Birim satırın HER YERİNDE geçiyor: "1 <birim>" etiketinde,
        // cümlede ve onay penceresinde. Kategoride kalemin kendi birimi
        // yok, ana kalem birimi geçerli.
        const QString birim = kategoriMi
            ? QString::fromUtf8("ana kalem birimi") : b.birimAdi;

        auto *kap = new QWidget;
        kap->setObjectName("receteKutu");
        kap->setAttribute(Qt::WA_StyledBackground, true);
        kap->setProperty("taslak", !b.eklendi);
        auto *kapLay = new QVBoxLayout(kap);
        kapLay->setContentsMargins(10, 7, 10, 8);
        kapLay->setSpacing(6);

        // ── Üst satır: rozet · ad · işlem · sayı · düğme ──
        auto *ust = new QHBoxLayout;
        ust->setSpacing(8);

        // ROZET ADIN SOLUNDA: satırın ilk okunan şeyi "bu bir ana kalem
        // mi" olmak zorunda, çünkü tüketimin nereden düşeceğini o
        // belirliyor.
        if (kategoriMi) {
            auto *rozet = new QLabel(QString::fromUtf8("ANA KALEM"));
            rozet->setObjectName("receteRozet");
            rozet->setToolTip(QString::fromUtf8(
                "Tüketim bu kategorinin TOPLAMINDAN düşüyor: ilk alınan "
                "marka önce tükeniyor, bitince sıradakine geçiliyor."));
            ust->addWidget(rozet, 0, Qt::AlignVCenter);
        }

        auto *ad = new QLabel(b.ad);
        ad->setObjectName("receteAd");
        ust->addWidget(ad, 0, Qt::AlignVCenter);

        // İŞLEM VE SAYI ADIN HEMEN YANINDA: üçü birlikte tek bir cümle
        // kuruyor. Araya boşluk konsaydı hangi sayının hangi kaleme ait
        // olduğu uzun listede okunmazdı.
        // "1 <birim>" GÖRÜNÜR OLMAK ZORUNDA.
        //
        // İşlem kutusu bileşenin KENDİSİNİ değil, onun BİR BİRİMİNİ
        // işleme sokuyor: "1 Kilogram × 0,03 = 0,03 Kilogram". Ekranda
        // yalnız "Bobin × 0,03" yazdığında kullanıcı neyin neyle
        // çarpıldığını göremiyor ve haklı olarak "ne çarpıyorum?" diye
        // soruyor. Satır artık hesabı olduğu gibi yazıyor.
        auto *birEtiket = new QLabel(QString::fromUtf8("1"));
        birEtiket->setObjectName("receteBirim");
        ust->addWidget(birEtiket, 0, Qt::AlignVCenter);

        // DÜŞÜLECEK ÖLÇÜ: "0,25" sayısının neyin çeyreği olduğunu bu
        // kutu söylüyor. Seçenekler bileşenin KENDİ verisinden geliyor;
        // hiçbir ölçü adı burada yazılı değil.
        auto *olcu = new QComboBox;
        olcu->setObjectName("receteOlcu");
        olcu->setView(new QListView);
        olcu->setMinimumWidth(190);
        if (!b.olculerGeldi) {
            olcu->addItem(QString::fromUtf8("ölçüler yükleniyor…"), QString());
            olcu->setEnabled(false);
        } else if (b.olculer.isEmpty()) {
            olcu->addItem(QString::fromUtf8("ölçü bulunamadı"), QString());
            olcu->setEnabled(false);
        } else {
            olcu->addItem(QString::fromUtf8("Düşülecek ölçüyü seçiniz"),
                          QString());
            for (const auto &ov : b.olculer) {
                const auto o = ov.toObject();
                QString yazi = o["label"].toString();
                const QString ornek = o["sample_value"].toString();
                // Örnek değer yazıda: kullanıcı "150" i görünce hangi
                // ölçüyü seçtiğini anlıyor.
                if (!ornek.isEmpty()) yazi += "  (" + ornek + ")";
                olcu->addItem(yazi, o["kind"].toString() + "|" +
                                        o["key"].toString());
            }
            const int k = olcu->findData(b.olcuKind + "|" + b.olcuKey);
            olcu->setCurrentIndex(k < 0 ? 0 : k);
        }
        olcu->setToolTip(QString::fromUtf8(
            "Yazdığın sayı HANGİ ÖLÇÜDE?\n\n"
            "Kalemin kendi birimi seçilirse çevrim yok: 0,25 çeyrek "
            "birim demek.\n\n"
            "Bir özellik seçilirse sayı o ölçüde okunuyor ve deftere "
            "yazılırken kalemin kendi birimine çevriliyor."));
        ust->addWidget(olcu, 0, Qt::AlignVCenter);

        auto *islem = new QComboBox;
        islem->setObjectName("receteIslem");
        islem->setView(new QListView);
        islem->addItem(QString::fromUtf8("İşlem seçiniz"), QString());
        islem->addItem(QString::fromUtf8("× çarpı"), "*");
        islem->addItem(QString::fromUtf8("÷ bölü"), "/");
        islem->addItem(QString::fromUtf8("+ artı"), "+");
        islem->addItem(QString::fromUtf8("− eksi"), "-");
        islem->addItem(QString::fromUtf8("% yüzde"), "%");
        {
            const int k = islem->findData(b.islem);
            islem->setCurrentIndex(k < 0 ? 0 : k);
        }
        ust->addWidget(islem, 0, Qt::AlignVCenter);

        auto *sayi = new QLineEdit(b.sayi);
        sayi->setObjectName("ozellikDeger");
        sayi->setFixedWidth(92);
        sayi->setFixedHeight(28);
        sayi->setPlaceholderText(QString::fromUtf8("0,25"));
        ust->addWidget(sayi, 0, Qt::AlignVCenter);

        ust->addStretch();

        auto *eklebtn = new QPushButton(QString::fromUtf8("Ekle"));
        eklebtn->setObjectName("receteEkle");
        eklebtn->setCursor(Qt::PointingHandCursor);
        ust->addWidget(eklebtn, 0, Qt::AlignVCenter);

        auto *kaldir = new QPushButton(QString::fromUtf8("Kaldır"));
        kaldir->setObjectName("receteKaldir");
        kaldir->setCursor(Qt::PointingHandCursor);
        ust->addWidget(kaldir, 0, Qt::AlignVCenter);

        kapLay->addLayout(ust);

        // ── Alt satır: ne olduğunu DÜZ TÜRKÇE söyleyen cümle ──
        //
        // "= 0,25" kimseye bir şey anlatmıyordu. Burada yazan şey
        // kaydedilince olacak şeyin kendisi.
        auto *cumle = new QLabel;
        cumle->setObjectName("receteCumle");
        cumle->setWordWrap(true);
        kapLay->addWidget(cumle);

        // İndeks DEĞİL kopyalanan kimlik aranıyor: liste baştan
        // çizilirken yakalanan indeks bayatlıyor.
        const QString anahtar = kategoriMi ? ("g:" + b.groupId)
                                           : ("i:" + b.itemId);
        const QString bilesenAdi = b.ad;

        auto bul = [this, anahtar]() -> int {
            for (int j = 0; j < m_bilesenler.size(); ++j) {
                const QString a = m_bilesenler[j].groupId.isEmpty()
                    ? ("i:" + m_bilesenler[j].itemId)
                    : ("g:" + m_bilesenler[j].groupId);
                if (a == anahtar) return j;
            }
            return -1;
        };

        // satiriTazele, hesabı yapıp cümleyi ve düğmeleri yazar.
        auto satiriTazele = [this, bul, islem, sayi, olcu, cumle, eklebtn,
                             kaldir, kap, bilesenAdi] {
            const int j = bul();
            if (j < 0) return;

            const QString op = islem->currentData().toString();
            const QString hesap = op.isEmpty()
                ? QString() : bilesenMiktari(op, sayi->text());

            // Ölçü seçimi de satıra yazılıyor: miktar ile ölçü birlikte
            // anlam taşıyor, biri olmadan öteki okunmuyor.
            //
            // AMA LİSTE HENÜZ GELMEDİYSE KUTUYA BAKILMIYOR. Kutu o anda
            // "ölçüler yükleniyor…" gösteriyor ve verisi boş; okunsaydı
            // kayıtlı seçim silinir, satır da taslağa düşerdi — kaydedip
            // geri geldiğinde reçete boş görünmesinin sebebi buydu.
            const bool olcuHazir = m_bilesenler[j].olculerGeldi &&
                                   !m_bilesenler[j].olculer.isEmpty();
            QString olcuKind = m_bilesenler[j].olcuKind;
            QString olcuKey  = m_bilesenler[j].olcuKey;
            if (olcuHazir) {
                const QStringList parcalar =
                    olcu->currentData().toString().split("|");
                olcuKind = parcalar.value(0);
                olcuKey  = parcalar.value(1);
                m_bilesenler[j].olcuKind = olcuKind;
                m_bilesenler[j].olcuKey  = olcuKey;
            }

            // Ölçünün ADI cümlede geçiyor: "0,25 nesi" sorusunun cevabı.
            QString birim = m_bilesenler[j].birimAdi;
            if (birim.isEmpty()) birim = QString::fromUtf8("birim");
            for (const auto &ov : m_bilesenler[j].olculer) {
                const auto o = ov.toObject();
                if (o["kind"].toString() == olcuKind &&
                    o["key"].toString() == olcuKey) {
                    birim = o["label"].toString();
                }
            }

            m_bilesenler[j].islem  = op;
            m_bilesenler[j].sayi   = sayi->text().trimmed();
            m_bilesenler[j].miktar = hesap;
            if (hesap.isEmpty() || (olcuHazir && olcuKind.isEmpty())) {
                m_bilesenler[j].eklendi = false;
            }

            const bool yazilmis = !sayi->text().trimmed().isEmpty();
            const bool hatali = hesap.isEmpty() && yazilmis && !op.isEmpty();
            if (sayi->property("hatali").toBool() != hatali) {
                sayi->setProperty("hatali", hatali);
                sayi->style()->unpolish(sayi);
                sayi->style()->polish(sayi);
            }

            QString metin;
            bool bos = true;
            if (olcuHazir && olcuKind.isEmpty()) {
                metin = QString::fromUtf8(
                    "Önce düşülecek ölçüyü seçin: yazacağın sayı neyin "
                    "kaçta kaçı?");
            } else if (op.isEmpty()) {
                metin = QString::fromUtf8("Önce bir işlem seçin.");
            } else if (!yazilmis) {
                metin = QString::fromUtf8(
                    "Şimdi bir sayı yazın: bir adet bu kalemde kaç ") +
                    birim + QString::fromUtf8(" kullanılıyorsa o.");
            } else if (hesap.isEmpty()) {
                metin = QString::fromUtf8(
                    "Bu sayı bir miktar vermiyor; sonuç sıfırdan büyük "
                    "olmak zorunda.");
            } else {
                bos = false;
                // BİLEŞEN ADI TIRNAK İÇİNDE. Adın kendisi de bir miktarla
                // başlayabiliyor ("1 Adet 35cm Poşet Bobini") ve iki
                // miktar yan yana gelince cümle okunmaz oluyordu:
                // "0,03 Kilogram 1 Adet 35cm Poşet Bobini".
                metin = QString::fromUtf8("Bu kalemden 1 adet üretildiğinde "
                                          "\"%1\" bileşeninden %2 %3 "
                                          "düşecek.  (miktar %3 cinsinden)")
                            .arg(bilesenAdi, hesap, birim);
            }
            cumle->setText(metin);
            if (cumle->property("bos").toString() != (bos ? "true" : "false")) {
                cumle->setProperty("bos", bos ? "true" : "false");
                cumle->style()->unpolish(cumle);
                cumle->style()->polish(cumle);
            }

            // Eklenmiş satırda "Ekle" kayboluyor: iş bitti.
            const bool eklendi = m_bilesenler[j].eklendi;
            eklebtn->setVisible(!eklendi);
            eklebtn->setEnabled(!hesap.isEmpty() && !olcuKind.isEmpty() &&
                                olcuHazir);
            kaldir->setVisible(true);

            const QString taslak = eklendi ? "false" : "true";
            if (kap->property("taslak").toString() != taslak) {
                kap->setProperty("taslak", taslak);
                kap->style()->unpolish(kap);
                kap->style()->polish(kap);
            }
            toplamiTazele();
        };

        connect(islem, &QComboBox::currentIndexChanged, this,
                [satiriTazele](int) { satiriTazele(); });
        connect(olcu, &QComboBox::currentIndexChanged, this,
                [satiriTazele](int) { satiriTazele(); });
        connect(sayi, &QLineEdit::textEdited, this,
                [satiriTazele](const QString &) { satiriTazele(); });

        connect(eklebtn, &QPushButton::clicked, this,
                [this, bul, birim, bilesenAdi] {
            const int j = bul();
            if (j < 0 || m_bilesenler[j].miktar.isEmpty()) return;

            // BİRİM ONAYI. Program birim çevirmiyor ve çeviremez: iki
            // birim arasında sabit bir oran yok (bir metre bobin kaç kilo
            // gelir?). Yazılan sayı bileşenin KENDİ biriminde okunuyor ve
            // bu, kullanıcının en kolay atladığı yer — bobin kilogramken
            // "30 gram" diye 30 yazmak 30 KİLOGRAM demek oluyor.
            //
            // Onay satırın tam olarak ne yapacağını yazıyor; soyut bir
            // "emin misiniz" sormuyor.
            const QString miktar = m_bilesenler[j].miktar;
            if (!onayKutusu(this,
                    QString::fromUtf8("Bileşeni reçeteye ekle"),
                    QString::fromUtf8("Bu kalemden 1 adet üretildiğinde "
                                      "\"%1\" bileşeninden %2 %3 düşecek.")
                        .arg(bilesenAdi, miktar, birim),
                    QString::fromUtf8(
                        "Yazdığın miktar, reçeteyi oluşturan BİLEŞENİN "
                        "KENDİ biriminde yazılır. Burada birim "
                        "\"%1\".\n\n"
                        "Başka bir birimde düşünüyorsan çevirmen "
                        "gerekiyor. Üst şeritteki birim çeviriciyi "
                        "kullanabilirsin: 30 gram → 0,03 kilogram.\n\n"
                        "Program kendiliğinden çevirmiyor, çünkü senin "
                        "açtığın birimlerin (Top, Balya, Fıs) kaç gram "
                        "ya da kaç metre geldiğini bilemiyor.")
                        .arg(birim),
                    QString::fromUtf8("Evet, ekle"))) {
                return;
            }

            // Satır artık reçetede: çerçeve griye dönüyor ve "Ekle"
            // kayboluyor.
            m_bilesenler[j].eklendi = true;
            receteyiCiz();
        });

        connect(kaldir, &QPushButton::clicked, this, [this, bul] {
            const int j = bul();
            if (j < 0) return;
            m_bilesenler.removeAt(j);
            receteyiCiz();
        });

        satiriTazele();
        m_receteLayout->addWidget(kap, i, 0);
    }

    if (m_receteBos) m_receteBos->setVisible(m_bilesenler.isEmpty());
}

void ItemRowForm::ozellikleriCiz()
{
    // Liste baştan çiziliyor. Tek tek widget takip etmek, silme sırasında
    // indeks kaymasına açık; baştan çizmek bu hatayı imkansız kılıyor ve
    // listede en çok birkaç kutu oluyor.
    //
    // DİKKAT: değer kutusuna her harf yazıldığında burası ÇAĞRILMIYOR.
    // Çağrılsaydı kutu silinip yeniden kurulurdu ve imleç kaybolurdu;
    // yazarken yalnız m_ozellikler güncelleniyor.
    while (QLayoutItem *eski = m_ozellikLayout->takeAt(0)) {
        if (QWidget *w = eski->widget()) w->deleteLater();
        delete eski;
    }

    // Izgarada iki sütun: form alanlarıyla aynı genişlik.
    const int kolonSayisi = 2;

    for (int i = 0; i < m_ozellikler.size(); ++i) {
        const Ozellik &o = m_ozellikler[i];

        // Özellik KUTU: değeri sonradan düzeltmek için. Bu oturumda eklenen
        // kutunun çerçevesi amber, kayıtlı olanınki gri — hangisinin yeni
        // olduğu tek bakışta görünüyor.
        auto *kap = new QWidget;
        kap->setObjectName("ozellikKutu");
        kap->setAttribute(Qt::WA_StyledBackground, true);
        kap->setProperty("yeni", o.yeni);

        auto *kapLay = new QVBoxLayout(kap);
        kapLay->setContentsMargins(10, 6, 8, 7);
        kapLay->setSpacing(3);

        // ── Üst satır: ad, tür etiketi, kaldır ──
        auto *ust = new QHBoxLayout;
        ust->setSpacing(6);

        auto *ad = new QLabel(o.anahtar);
        ad->setObjectName("ozellikAd");
        ust->addWidget(ad);

        QString turYazi = QString::fromUtf8("metin");
        if (o.tur == QLatin1String("number"))       turYazi = QString::fromUtf8("sayı");
        else if (o.tur == QLatin1String("formula")) turYazi = QString::fromUtf8("formül");
        auto *etiket = new QLabel(turYazi);
        etiket->setObjectName("ozellikTur");
        // Yeşil işaret HESABA GİREN tür demek: sayı da formül de toplanıyor,
        // metin toplanmıyor.
        etiket->setProperty("sayi", o.tur != QLatin1String("text"));
        ust->addWidget(etiket, 0, Qt::AlignVCenter);
        ust->addStretch();

        // dangerBtn DEĞİL: o düğmenin dolgusu 10px ve bu kutuda yazıyı
        // kırpıyordu. Kutu içi düğmenin kendi ölçüsü var.
        auto *sil = new QPushButton(QString::fromUtf8("Kaldır"));
        sil->setCursor(Qt::PointingHandCursor);
        sil->setObjectName("ozellikKaldir");
        ust->addWidget(sil, 0, Qt::AlignVCenter);
        kapLay->addLayout(ust);

        // FORMUL turunde deger KULLANICININ DEGIL: sunucu her okumada
        // hesapliyor. Kutu kapali ve altinda formulun kendisi yaziyor.
        if (o.tur == QLatin1String("formula")) {
            // Değer EKRANDA hesaplanıyor; sunucudan gelen eski sonuç
            // yalnız yedek. Kullanıcı miktarı değiştirdiği anda bu kutu
            // da doğru sayıyı göstermek zorunda.
            QString hesaplanan = ozellikDegerleri().value(o.anahtar);
            if (hesaplanan.isEmpty()) hesaplanan = o.deger;
            auto *hesap = new QLineEdit(hesaplanan.isEmpty()
                ? QString::fromUtf8("—") : hesaplanan);
            hesap->setFixedHeight(26);
            hesap->setReadOnly(true);
            hesap->setObjectName("ozellikDeger");
            hesap->setToolTip(QString::fromUtf8(
                "Hesaplanan değer. Boşsa formülün çağırdığı bir değer henüz yok."));
            kapLay->addWidget(hesap);

            auto *fml = new QLabel(
                formulMetni(o.formul, formulDegiskenleri(), m_kaynaklar));
            fml->setWordWrap(true);
            fml->setStyleSheet("color:#64748B; font-size:11px;");
            kapLay->addWidget(fml);

            const QString anahtarF = o.anahtar;
            connect(sil, &QPushButton::clicked, this, [this, anahtarF] {
                for (int j = 0; j < m_ozellikler.size(); ++j) {
                    if (m_ozellikler[j].anahtar == anahtarF) {
                        m_ozellikler.removeAt(j);
                        break;
                    }
                }
                ozellikleriCiz();
            });
            m_ozellikLayout->addWidget(kap, i / kolonSayisi, i % kolonSayisi);
            continue;
        }

        // ── Alt satır: değer, DÜZENLENEBİLİR ──
        auto *deger = new QLineEdit(o.deger);
        deger->setFixedHeight(26);
        deger->setPlaceholderText(o.tur == "number"
            ? QString::fromUtf8("100") : QString::fromUtf8("mavi"));
        deger->setObjectName("ozellikDeger");
        deger->setProperty("hatali", !sayiOlurMu(o.tur, o.deger));
        kapLay->addWidget(deger);

        // İndeks DEĞİL kopyalanan anahtar aranıyor: liste baştan çizilirken
        // yakalanan indeks bayatlıyor.
        const QString anahtar = o.anahtar;
        const QString tur     = o.tur;

        connect(deger, &QLineEdit::textEdited, this,
                [this, anahtar, tur, deger](const QString &metin) {
            for (int j = 0; j < m_ozellikler.size(); ++j) {
                if (m_ozellikler[j].anahtar == anahtar) {
                    m_ozellikler[j].deger = metin.trimmed();
                    break;
                }
            }
            // Sayı türü yazarken sınanıyor: kırmızı çerçeve kaydetmeyi
            // beklemeden çıkıyor.
            //
            // Stil yalnız DURUM DEĞİŞİNCE yenileniyor. Her tuş vuruşunda
            // yenilense Qt bütün formun stilini baştan hesaplardı ve
            // yazarken takılma hissedilirdi.
            const bool hatali = !sayiOlurMu(tur, metin);
            if (deger->property("hatali").toBool() != hatali) {
                deger->setProperty("hatali", hatali);
                deger->style()->unpolish(deger);
                deger->style()->polish(deger);
            }
            // Toplam bu özelliği çağırıyor olabilir: yazdıkça yeniden
            // hesaplanıyor. Kutular baştan çizilmiyor, yalnız toplam
            // satırı yazılıyor — imleç yerinde kalıyor.
            toplamiTazele();
        });

        connect(sil, &QPushButton::clicked, this, [this, anahtar] {
            for (int j = 0; j < m_ozellikler.size(); ++j) {
                if (m_ozellikler[j].anahtar == anahtar) {
                    m_ozellikler.removeAt(j);
                    break;
                }
            }
            ozellikleriCiz();
        });

        m_ozellikLayout->addWidget(kap, i / kolonSayisi, i % kolonSayisi);
    }

    // Boş sütun esnemesin: tek özellik varken kutu sayfanın yarısında
    // kalıyor, tamamına yayılmıyor.
    for (int s = 0; s < kolonSayisi; ++s)
        m_ozellikLayout->setColumnStretch(s, 1);

    if (m_ozellikBos) m_ozellikBos->setVisible(m_ozellikler.isEmpty());

    // Özellik listesi değişti: toplam o özellikleri çağırıyor olabilir.
    toplamiTazele();
}

// ───────── Doldurma ve okuma ─────────

void ItemRowForm::doldur(const QJsonObject &satir)
{
    m_kaynak = satir;

    // Var olan bir kalem dolduruluyorsa düğme EKLEME değil GÜNCELLEME
    // yapıyor; yazısı da onu söylüyor.
    const bool varOlanKalem = !satir["component_item_id"].toString().isEmpty();
    if (m_ekleBtn && varOlanKalem) {
        m_ekleBtn->setText(QString::fromUtf8("Kalemi Güncelle"));
    }

    // VAR OLAN kalemde kutu BAŞLANGIÇ miktarını değil ELDEKİ miktarı
    // gösteriyor: değer bakiyeden geliyor ve bakiye hareketlerin toplamı.
    // Her çıkışta azalıyor, her girişte artıyor. "Başlangıç" yazısı burada
    // yanlış okunuyordu.
    if (m_baslangicEtiket) {
        m_baslangicEtiket->setText(varOlanKalem
            ? QString::fromUtf8("Eldeki miktar")
            : QString::fromUtf8("Başlangıç miktarı"));
    }

    const QJsonObject item = satir["item"].toObject();

    // KUTU YAZILABİLİR. Kilitli olan şey açılış SATIRI, kutu değil.
    //
    // Hareketi olan kalemde yazılan sayı açılış satırının üstüne gitmiyor
    // — öyle gidince bakiye ikiye katlanıyordu. Girilen sayı ile defterdeki
    // bakiye arasındaki fark bir SAYIM FARKI hareketi olarak yazılıyor:
    // geçmiş satırların hiçbiri değişmiyor, eldeki miktar isteneni
    // gösteriyor ve defter neden değiştiğini de söylüyor.
    if (m_baslangicMiktar) {
        m_baslangicMiktar->setReadOnly(false);
        m_baslangicMiktar->setProperty("saltOkunur", false);
        m_baslangicMiktar->style()->unpolish(m_baslangicMiktar);
        m_baslangicMiktar->style()->polish(m_baslangicMiktar);
        m_baslangicMiktar->setToolTip(item["opening_locked"].toBool()
            ? QString::fromUtf8(
                "Şu anda defterde görünen miktar.\n\n"
                "Değiştirirsen geçmiş satırlara DOKUNULMUYOR: aradaki fark "
                "bir SAYIM FARKI hareketi olarak deftere yazılıyor. "
                "\"Saydım, şu kadar çıktı\" demenin doğru yolu bu.\n\n"
                "Yanlış girilmiş tek bir hareketi onarmak istiyorsan hareket "
                "geçmişindeki Düzelt düğmesini kullan.")
            : QString::fromUtf8(
                "Şu anda elinde olan miktar. Kaydedince bu miktarda bir "
                "AÇILIŞ HAREKETİ yazılıyor."));
    }

    m_ad->setText(item["name"].toString());
    m_stokKodu->setText(item["stock_code"].toString());
    m_barkod->setText(item["barcode"].toString());
    m_tedarikciBarkod->setText(item["supplier_barcode"].toString());
    m_baslangicMiktar->setText(item["opening_quantity"].toString());
    // YÜKLENEN MİKTAR SAKLANIYOR: kaydederken değişip değişmediği
    // buradan anlaşılıyor ve soru yalnız değiştiyse soruluyor.
    m_yuklenenMiktar = item["opening_quantity"].toString().trimmed();
    m_birimMaliyet->setText(item["opening_unit_price"].toString());
    m_uretimMaliyet->setText(item["production_cost"].toString());
    m_satinAlmaLinki->setText(item["purchase_url"].toString());
    m_kritikStok->setText(item["low_stock_threshold"].toString());
    m_aciklama->setPlainText(item["description"].toString());
    m_kdv->setCurrentIndex(
        qMax(0, m_kdv->findData(item["vat_rate"].toString())));

    // Listeler asenkron geliyor; seçim listede yoksa adıyla ekleniyor ve
    // seçiliyor. Yoksa var olan kaydın birimi forma yazılmadan kalıyor.
    auto sec = [](QComboBox *kutu, const QString &id, const QString &ad) {
        if (id.isEmpty()) return;
        int i = kutu->findData(id);
        if (i < 0) {
            kutu->addItem(ad.isEmpty() ? id : ad, id);
            i = kutu->count() - 1;
        }
        kutu->setCurrentIndex(i);
    };
    sec(m_birim, item["unit_id"].toString(), item["unit_name"].toString());
    sec(m_marka, item["brand_id"].toString(), item["brand_name"].toString());
    sec(m_tedarikci, item["default_supplier_id"].toString(),
        item["default_supplier_name"].toString());

    // HAREKET KİLİTLERİ KALDIRILDI.
    //
    // Önceden hareketi olan kalemin birimi ve başlangıç miktarı kapalıydı:
    // eldeki miktar o birimde ölçülmüş ve açılışı sonradan oynatmak
    // toplamı bozuyor. Kurallar doğruydu ama hareket geçmişi henüz
    // tasarlanmadı ve kilitler kalemin düzeltilmesini de engelliyordu —
    // kullanıcı yeni açtığı kalemi güncelleyemiyordu.
    //
    // Geçmiş kurulduğunda kilitler geri gelecek. Sunucu tarafında da aynı
    // şekilde kaldırıldı; ikisi birlikte dönmek zorunda.
    //
    // Başlangıç miktarı kutusu var olan kalemde ELDEKİ miktarı gösteriyor:
    // kalemin tek hareketi açılışsa ikisi aynı sayı ve düzeltilebilen de o.
    if (!satir["component_item_id"].toString().isEmpty()) {
        m_baslangicMiktar->setText(item["balance"].toString());
    }

    // Reçete: bu kalemden bir adet için neyin ne kadar gittiği.
    m_bilesenler.clear();
    for (const auto &v : item["components"].toArray()) {
        const auto o = v.toObject();
        Bilesen b;
        b.itemId   = o["component_item_id"].toString();
        b.groupId  = o["component_group_id"].toString();
        b.ad       = o["component_name"].toString();
        b.miktar   = o["quantity"].toString();
        b.birimAdi = o["unit_name"].toString();
        b.not_     = o["note"].toString();
        b.olcuKind = o["basis"].toString();
        b.olcuKey  = o["basis_key"].toString();
        // Kayıtlı satırda yalnız SONUÇ saklanıyor; nasıl yazıldığı
        // (× 0,25 mi ÷ 4 mü) saklanmıyor. Geri gelirken çarpma olarak
        // gösteriliyor: aynı sonucu veren en düz okunuş o.
        b.islem   = "*";
        b.sayi    = b.miktar;
        // Sunucudan gelen satır zaten reçetede: taslak değil.
        b.eklendi = !b.miktar.isEmpty();
        m_bilesenler.append(b);
    }
    receteyiCiz();
    // Kayıtlı satırların ölçü listesi de isteniyor: kullanıcı satırı
    // açtığında seçimi kutuda görmek zorunda.
    for (const auto &b : m_bilesenler) olculeriYukle(b.itemId, b.groupId);

    m_ozellikler.clear();
    m_toplamFormulu = QJsonArray();
    for (const auto &v : item["attributes"].toArray()) {
        const auto o = v.toObject();
        const QString tur = o["value_type"].toString();
        // Toplam ozelligi listede DEGIL kendi bolumunde gosteriliyor.
        if (o["key"].toString() == kToplamOzelligi) {
            m_toplamFormulu = o["formula"].toArray();
            // Satır burada YAZILMIYOR: özellikler henüz yüklenmedi ve
            // toplam onları çağırıyor olabilir. ozellikleriCiz() en sonda
            // toplamiTazele()'yi çağırıyor.
            continue;
        }
        // Formul turunde "value" HESAPLANMIS deger: kullanici onu
        // yazmiyor, ekranda okunsun diye duruyor. Belirtecler ayri.
        m_ozellikler.append({o["key"].toString(), o["value"].toString(),
                             tur.isEmpty() ? QString("text") : tur,
                             o["formula"].toArray()});
    }
    ozellikleriCiz();
}

QJsonObject ItemRowForm::satir() const
{
    // Kaynak nesneden başlanıyor: formda SORULMAYAN alanlar (raf, açıklama)
    // olduğu gibi korunuyor.
    QJsonObject item = m_kaynak["item"].toObject();

    item["name"]                  = m_ad->text().trimmed();
    item["stock_code"]            = m_stokKodu->text().trimmed();
    item["barcode"]               = m_barkod->text().trimmed();
    item["supplier_barcode"]       = m_tedarikciBarkod->text().trimmed();
    item["unit_id"]               = m_birim->currentData().toString();
    item["unit_name"]             = m_birim->currentText();
    item["opening_quantity"]      = m_baslangicMiktar->text().trimmed();
    item["quantity_mode"]         = m_miktarModu;
    item["opening_unit_price"]    = m_birimMaliyet->text().trimmed();
    item["production_cost"]       = m_uretimMaliyet->text().trimmed();
    item["default_supplier_id"]   = m_tedarikci->currentData().toString();
    item["default_supplier_name"] = m_tedarikci->currentData().toString()
        .isEmpty() ? QString() : m_tedarikci->currentText();
    item["brand_id"]              = m_marka->currentData().toString();
    item["brand_name"]            = m_marka->currentData().toString()
        .isEmpty() ? QString() : m_marka->currentText();
    item["purchase_url"]          = m_satinAlmaLinki->text().trimmed();
    item["vat_rate"]              = m_kdv->currentData().toString();
    item["low_stock_threshold"]   = m_kritikStok->text().trimmed();
    item["description"]           = m_aciklama->toPlainText().trimmed();

    QJsonArray ozellikler;
    for (const auto &o : m_ozellikler) {
        QJsonObject j;
        j["key"]        = o.anahtar;
        j["value"]      = o.deger;
                j["value_type"] = o.tur;
        // Formul belirtecleri de gidiyor: sunucu degeri onlardan
        // hesapliyor ve sonucu saklamiyor.
        if (o.tur == QLatin1String("formula")) j["formula"] = o.formul;
        ozellikler.append(j);
    }
    // Ana kalem cinsinden toplam, SABIT ADLI bir formul ozelligi olarak
    // gidiyor. Ayri bir alan acilmadi: Ana Kalemler sayfasi zaten sayisal
    // ozellikleri toplayip kolon aciyor ve bu da onlardan biri.
    if (!m_toplamFormulu.isEmpty()) {
        QJsonObject t;
        t["key"]        = kToplamOzelligi;
        t["value_type"] = QStringLiteral("formula");
        t["formula"]    = m_toplamFormulu;
        ozellikler.append(t);
    }
    item["attributes"] = ozellikler;

    // Reçete AYRI uçtan yazılıyor (kalem isteği bileşen almıyor), ama
    // satır nesnesinde taşınıyor: kaydeden taraf onu oradan okuyup
    // yazıyor.
    QJsonArray bilesenler;
    for (const auto &b : m_bilesenler) {
        // Miktarı henüz geçerli olmayan satır GÖNDERİLMİYOR: sunucu
        // sıfır ve eksi miktarı zaten reddediyor ve yarım kalmış bir
        // satır yüzünden bütün kaydın düşmesi kullanıcıya hiçbir şey
        // kazandırmıyor. Denetim de onu ayrıca söylüyor.
        // ONAYLANMAMIŞ satır gönderilmiyor: kullanıcı bileşeni seçmiş
        // ama "Ekle"ye basmamışsa o satır henüz reçetenin parçası değil.
        if (!b.eklendi || b.miktar.isEmpty()) continue;

        QJsonObject j;
        j["component_item_id"]  = b.itemId;
        j["component_group_id"] = b.groupId;
        j["component_name"]     = b.ad;
        j["quantity"]           = b.miktar;
        j["unit_name"]          = b.birimAdi;
        j["note"]               = b.not_;
        // Ölçü olmadan miktar okunmuyor: sunucu da adsız özellik
        // ölçüsünü reddediyor.
        j["basis"]              = b.olcuKind;
        j["basis_key"]          = b.olcuKey;
        bilesenler.append(j);
    }
    item["components"] = bilesenler;

    QJsonObject out = m_kaynak;
    out["item"] = item;
    // Reçete miktarı BU FORMDA SORULMUYOR ve bu yüzden burada da
    // değiştirilmiyor: satırın kendi kolonunda duruyor, olduğu gibi
    // geçiyor.
    if (!out.contains("quantity")) out["quantity"] = QString();
    if (!out.contains("note"))     out["note"]     = QString();
    return out;
}

bool ItemRowForm::denetle()
{
    const QString vurgu = "border:1px solid #EF5350;";
    if (m_adHatali) {
        m_adHatali = false;
        m_ad->setStyleSheet({});
    }
    m_birim->setStyleSheet({});

    QStringList eksik;
    if (m_ad->text().trimmed().isEmpty()) {
        eksik << QString::fromUtf8("asıl kalem adı");
        m_adHatali = true;
        m_ad->setStyleSheet(vurgu);
    }
    if (m_birim->currentData().toString().isEmpty()) {
        eksik << QString::fromUtf8("birim");
        m_birim->setStyleSheet(vurgu);
    }
    if (!eksik.isEmpty()) {
        m_hata->setText(QString::fromUtf8("Zorunlu alan eksik: ") +
                        eksik.join(", "));
        m_hata->show();
        return false;
    }

    // Satır içinde düzeltilen sayı değeri bozulmuş olabilir: kaydetmeden
    // önce bir daha sınanıyor.
    QStringList bozuk;
    for (const auto &o : m_ozellikler)
        if (!sayiOlurMu(o.tur, o.deger)) bozuk << o.anahtar;
    if (!bozuk.isEmpty()) {
        m_hata->setText(QString::fromUtf8(
            "Sayı türündeki özelliğin değeri sayı olmak zorunda: ") +
            bozuk.join(QString::fromUtf8(", ")));
        m_hata->show();
        return false;
    }

    // Reçete miktarı BOŞ BIRAKILAMIYOR: miktarsız bir bileşen satırı
    // "bundan gidiyor ama ne kadar bilinmiyor" demek ve o satırla stok
    // düşülemez. Sunucu da reddediyor; burada söylemek kullanıcıyı hata
    // mesajına düşürmekten iyi.
    QStringList yarim;
    for (const auto &b : m_bilesenler)
        if (!b.eklendi) yarim << b.ad;
    if (!yarim.isEmpty()) {
        m_hata->setText(QString::fromUtf8(
            "Reçetede tamamlanmamış satır var: ") +
            yarim.join(QString::fromUtf8(", ")) +
            QString::fromUtf8(". İşlemi ve sayıyı girip \"Ekle\"ye basın, "
                              "ya da satırı kaldırın."));
        m_hata->show();
        return false;
    }
    m_hata->hide();
    return true;
}

void ItemRowForm::kaydedildiGoster()
{
    if (!m_ekleBtn) return;
    // Yazı düğmenin KENDİ durumuna göre: yeni satırda "Eklendi",
    // düzeltmede "Güncellendi".
    // Yazı düğmenin KENDİ yazısından çıkıyor: "Kalemi Ekle" ise
    // "Eklendi", "Kalemi Güncelle" ise "Güncellendi".
    dugmeBasariGoster(m_ekleBtn, this);
}

QWidget *ItemRowForm::birimCeviriciKutusu()
{
    // Çevrimler AYNI ÖLÇÜNÜN birimleri arasında. Oran sabit ve bilinir:
    // gram ile kilogram arasında 1000 var. Farklı ölçüler arasında
    // (kilogram ↔ metre) böyle bir oran yok ve listede de yok.
    //
    // Kullanıcının kendi açtığı birimler (Top, Balya, Fıs) de yok:
    // bir topun kaç gram geldiğini programın bilmesinin yolu yok.
    struct Cevrim { const char *ad; double carpan; };
    static const Cevrim cevrimler[] = {
        {"gram → kilogram",       0.001},
        {"kilogram → gram",    1000.0},
        {"miligram → gram",       0.001},
        {"gram → miligram",    1000.0},
        {"santimetre → metre",    0.01},
        {"metre → santimetre",  100.0},
        {"milimetre → metre",     0.001},
        {"metre → milimetre",  1000.0},
        {"milimetre → santimetre", 0.1},
        {"metre → kilometre",     0.001},
        {"kilometre → metre",  1000.0},
        {"mililitre → litre",     0.001},
        {"litre → mililitre",  1000.0},
    };

    auto *kap = new QWidget;
    kap->setObjectName("cevirici");
    kap->setAttribute(Qt::WA_StyledBackground, true);
    auto *lay = new QHBoxLayout(kap);
    lay->setContentsMargins(10, 5, 8, 5);
    lay->setSpacing(7);

    auto *et = new QLabel(QString::fromUtf8("Birim çevirici"));
    et->setObjectName("ceviriciEtiket");
    lay->addWidget(et);

    // Yükseklik üç kutuda da AYNI ve kuralların iç boşluğuna uygun:
    // 26 pikselde yazı kırpılıyordu.
    const int kutuYuksekligi = 30;

    auto *deger = new QLineEdit;
    deger->setObjectName("ceviriciDeger");
    deger->setFixedWidth(76);
    deger->setFixedHeight(kutuYuksekligi);
    deger->setAlignment(Qt::AlignCenter);
    deger->setPlaceholderText(QString::fromUtf8("30"));
    lay->addWidget(deger);

    auto *tur = new QComboBox;
    tur->setObjectName("ceviriciCombo");
    tur->setView(new QListView);
    tur->setFixedHeight(kutuYuksekligi);
    tur->setCursor(Qt::PointingHandCursor);
    for (const auto &c : cevrimler) {
        tur->addItem(QString::fromUtf8(c.ad), c.carpan);
    }
    // Açılır listenin en uzun satırı kutuya SIĞMAK zorunda: kutu
    // içeriğine göre genişliyor, sabit bir genişliğe sıkışmıyor.
    tur->setSizeAdjustPolicy(QComboBox::AdjustToContents);
    tur->setMinimumWidth(176);
    lay->addWidget(tur);

    auto *sonuc = new QLabel(QString::fromUtf8("= —"));
    sonuc->setObjectName("ceviriciSonuc");
    sonuc->setMinimumWidth(96);
    lay->addWidget(sonuc);

    auto *kopyala = new QPushButton(QString::fromUtf8("Kopyala"));
    kopyala->setObjectName("ceviriciKopya");
    kopyala->setCursor(Qt::PointingHandCursor);
    kopyala->setFixedHeight(kutuYuksekligi);
    kopyala->setToolTip(QString::fromUtf8(
        "Sonucu panoya kopyalar; reçete ya da miktar kutusuna "
        "yapıştırabilirsin."));
    kopyala->setEnabled(false);
    lay->addWidget(kopyala);

    // Sonuç yazarken hesaplanıyor: kullanıcı ayrı bir düğmeye basmak
    // zorunda değil.
    auto hesapla = [deger, tur, sonuc, kopyala] {
        QString ham = deger->text().trimmed();
        ham.replace(',', '.');
        bool ok = false;
        const double d = ham.toDouble(&ok);
        if (!ok) {
            sonuc->setText(QString::fromUtf8("= —"));
            sonuc->setProperty("hazir", "false");
            kopyala->setEnabled(false);
        } else {
            // Altı ondalık hane, sondaki sıfırlar atılmış: defterin
            // ölçeği de altı hane.
            QString s = QString::number(d * tur->currentData().toDouble(),
                                        'f', 6);
            while (s.contains('.') && s.endsWith('0')) s.chop(1);
            if (s.endsWith('.')) s.chop(1);
            sonuc->setText("= " + s);
            sonuc->setProperty("hazir", "true");
            kopyala->setEnabled(true);
        }
        sonuc->style()->unpolish(sonuc);
        sonuc->style()->polish(sonuc);
    };
    connect(deger, &QLineEdit::textChanged, this,
            [hesapla](const QString &) { hesapla(); });
    connect(tur, &QComboBox::currentIndexChanged, this,
            [hesapla](int) { hesapla(); });

    connect(kopyala, &QPushButton::clicked, this, [sonuc] {
        QString s = sonuc->text();
        s.remove(0, 2);                       // başındaki "= "
        if (QGuiApplication::clipboard()) {
            QGuiApplication::clipboard()->setText(s.trimmed());
        }
    });

    hesapla();
    return kap;
}

// temsiliMiktariAc, "üretim sonucu temsilî miktar" penceresini açar.
//
// YENİ KALEMDE ANLAMSIZ: henüz kaydedilmemiş kalemin üretimi olamaz.
// Kullanıcıya sebebi söyleniyor, pencere boş açılmıyor.
void ItemRowForm::temsiliMiktariAc()
{
    const QString kalemId = m_kaynak["component_item_id"].toString();
    if (kalemId.isEmpty()) {
        uyariKutusu(this, QString::fromUtf8("Temsilî miktar"),
                    QString::fromUtf8(
                        "Bu kalem henüz kaydedilmedi. Kaydettikten sonra "
                        "üretimlerde ne kadar tükendiğini buradan "
                        "görebilirsin."));
        return;
    }
    const QString ad = m_ad ? m_ad->text() : QString();
    m_api->getCatalogRepresentativeUse(kalemId, m_sellerId,
        [this, kendim = QPointer<ItemRowForm>(this), ad]
        (bool ok, QJsonObject veri, QString hata) {
        // Sahip silindiyse geri çağrım HİÇ çalışmıyor.
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Temsilî miktar"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Bilgi okunamadı.") : hata);
            return;
        }
        temsiliMiktariGoster(this, ad, veri);
    });
}

// miktarSorusuGerekli, eldeki miktarın değişip değişmediğini söyler.
//
// Boş yüklenen miktar YENİ kalem demek: orada sorulacak bir şey yok,
// girilen sayı başlangıç miktarının kendisi.
bool ItemRowForm::miktarSorusuGerekli() const
{
    if (m_yuklenenMiktar.isEmpty()) return false;
    return m_baslangicMiktar->text().trimmed() != m_yuklenenMiktar;
}

// miktarModunuAyarla, kullanıcının verdiği cevabı saklar.
void ItemRowForm::miktarModunuAyarla(const QString &mod)
{
    m_miktarModu = mod;
}

// kendiDugmeleriniGizle, formun KENDİ İptal/Kaydet şeridini kaldırır.
void ItemRowForm::kendiDugmeleriniGizle()
{
    if (m_ekleBtn)  m_ekleBtn->hide();
    if (m_iptalBtn) m_iptalBtn->hide();
}
