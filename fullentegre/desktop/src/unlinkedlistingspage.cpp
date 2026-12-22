// ROL:     DRIVING ADAPTER
//          unlinkedlistingspage.h'deki ekranın çizimi: sol kenar,
//          satıcı sekmeleri, sunucudan gelen kova rozetleri, satışa
//          durdurulma nedeni süzgeci ve ilan tablosu.
// KALIP:   -

#include "unlinkedlistingspage.h"

#include "amblem.h"
#include "apiclient.h"
#include "dialogs.h"
#include "gorselkutusu.h"
#include "infopopup.h"
#include "tikkutusu.h"

#include <QApplication>
#include <QButtonGroup>
#include <QCheckBox>
#include <QClipboard>
#include <QComboBox>
#include <QDialog>
#include <QDialogButtonBox>
#include <QFont>
#include <QFormLayout>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QScrollArea>
#include <QScrollBar>
#include <QIcon>
#include <QJsonArray>
#include <QJsonDocument>
#include <QLabel>
#include <QLayoutItem>
#include <QLinearGradient>
#include <QLineEdit>
#include <QListView>
#include <QMenu>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QPainter>
#include <QPointer>
#include <QPushButton>
#include <QResizeEvent>
#include <QSharedPointer>
#include <QTableWidget>
#include <QTableWidgetItem>
#include <QTextLayout>
#include <QTextOption>
#include <QTimer>
#include <QVBoxLayout>
#include <QWidgetAction>

namespace {

// Kolon sırası: görsel solda, pazaryerinin kendi işlemleri en sağda.
//
// SATIŞA DURDURULMA NEDENİ KOLON DEĞİL: metin pazaryerinin serbest
// yazısı ve uzun (ADR-0054 §4). Kolon yapıldığında tablonun geri kalanı
// okunmaz kadar daralıyordu; sebep ilan başlığının altında soluk ikinci
// satır olarak duruyor, süzgeci de kova şeridindeki tek düğmede.
enum Kolon {
    KolonGorsel = 0,
    KolonBaslik,
    KolonBarkod,
    KolonStokKodu,
    KolonStok,
    KolonFiyat,
    KolonAnaUrun,
    KolonDurum,
    KolonIslem,
    KolonPazaryeriIslem,
    KolonSayisi,
};

// HÜCRE YAN PAYI: Qt hücre penceresini hücrenin TAMAMINA değil, item'ın
// METİN dikdörtgenine oturtuyor ve iki yanda biçimden gelen iç boşluk
// kalıyor. Kolon genişliği o payı da kapsamalı, yoksa pencere
// içeriğinden dar kalıyor ve rozet sağdan kesiliyor — "Ana Ürüne
// Bağlanmadı" yerine "ıa Ürüne Bağlanma" görünüyordu.
//
// Biçimdeki `QTableWidget::item` iç boşluğuyla birlikte değişir: ikisi
// aynı dosyada duruyor ki biri değişince öteki unutulmasın.
constexpr int HucreYanPayi = 22;

constexpr int SatirYuksekligi = 76;
constexpr int GorselKenar     = 48;
constexpr int KutuYukseklik   = 30;
constexpr int BilgiSimgeBoyut = 16;

// ─────────────────────────────────────────────────────────────────────
// AkisDuzeni, sığmayan pencereleri ALT SATIRA indiren yerleşim.
//
// QHBoxLayout YETMİYOR: n11'de sekiz, Pazarama'da altı kova var ve
// rozetler tek satıra sığmıyor. Yatay yerleşim taşanı ya kesiyor ya da
// kartı pencerenin dışına itiyor. Bu yerleşim satırı doldurup bir
// sonrakine geçiyor; rozet sayısı kaç olursa olsun hiçbiri kaybolmuyor.
//
// GİZLİ PENCERE YER KAPLAMIYOR: alt rozetler üst rozet seçilene kadar
// gizli duruyor ve satırda boşluk bırakmıyor.
// ─────────────────────────────────────────────────────────────────────
class AkisDuzeni : public QLayout
{
public:
    explicit AkisDuzeni(int bosluk = 6, QWidget *ebeveyn = nullptr)
        : QLayout(ebeveyn), m_bosluk(bosluk)
    {
        setContentsMargins(0, 0, 0, 0);
    }

    ~AkisDuzeni() override
    {
        while (QLayoutItem *o = takeAt(0)) delete o;
    }

    void addItem(QLayoutItem *o) override { m_ogeler.append(o); }
    int count() const override { return int(m_ogeler.size()); }
    QLayoutItem *itemAt(int i) const override { return m_ogeler.value(i); }
    QLayoutItem *takeAt(int i) override
    {
        return (i >= 0 && i < m_ogeler.size()) ? m_ogeler.takeAt(i) : nullptr;
    }

    Qt::Orientations expandingDirections() const override { return {}; }
    bool hasHeightForWidth() const override { return true; }
    int heightForWidth(int en) const override
    {
        return yerlestir(QRect(0, 0, en, 0), true);
    }

    void setGeometry(const QRect &alan) override
    {
        QLayout::setGeometry(alan);
        yerlestir(alan, false);
    }

    // sizeHint, BÜTÜN ÖĞELER TEK SATIRDA dururken gereken ölçü.
    //
    // En küçük ölçü döndürülürse kabı taşıyan yerleşim ona bir rozetlik
    // yer veriyor ve rozetler yer varken bile alt alta iniyor
    // (etiketli grup kutusunda tam olarak bu oluyordu). Yer yetmezse
    // setGeometry zaten alt satıra indiriyor.
    QSize sizeHint() const override
    {
        int en = 0;
        int boy = 0;
        int sayi = 0;
        for (QLayoutItem *o : m_ogeler) {
            if (o->isEmpty()) continue;
            const QSize b = o->sizeHint();
            en += b.width();
            boy = qMax(boy, b.height());
            ++sayi;
        }
        if (sayi > 1) en += m_bosluk * (sayi - 1);
        return QSize(en, boy);
    }

    QSize minimumSize() const override
    {
        // EN DAR ÖLÇÜ TEK BİR ROZET KADAR: toplam genişlik istenseydi
        // kart pencereden taşardı, oysa yerleşimin işi tam tersi.
        QSize en;
        for (QLayoutItem *o : m_ogeler) {
            if (o->isEmpty()) continue;
            en = en.expandedTo(o->minimumSize());
        }
        return en;
    }

private:
    // yerlestir, satır satır yerleştirir. yalnizOlc açıkken pencereler
    // taşınmıyor, yalnız gereken yükseklik hesaplanıyor.
    int yerlestir(const QRect &alan, bool yalnizOlc) const
    {
        int x = alan.x();
        int y = alan.y();
        int satirBoyu = 0;

        for (QLayoutItem *o : m_ogeler) {
            if (o->isEmpty()) continue;
            const QSize boy = o->sizeHint();
            int sonrakiX = x + boy.width();
            if (sonrakiX - alan.x() > alan.width() && satirBoyu > 0) {
                x = alan.x();
                y += satirBoyu + m_bosluk;
                satirBoyu = 0;
                sonrakiX = x + boy.width();
            }
            if (!yalnizOlc) o->setGeometry(QRect(QPoint(x, y), boy));
            x = sonrakiX + m_bosluk;
            satirBoyu = qMax(satirBoyu, boy.height());
        }
        return y + satirBoyu - alan.y();
    }

    QList<QLayoutItem *> m_ogeler;
    int m_bosluk;
};

// akisKabi, bir akış yerleşimi taşıyan pencere.
//
// YÜKSEKLİK GENİŞLİĞE BAĞLI: rozetler alt satıra indiğinde kabın da
// uzaması gerekiyor. Boyut politikasına bu bildirilmezse kap tek satır
// boyunda kalıyor ve ikinci satır kesiliyor.
QWidget *akisKabi(AkisDuzeni **duzen)
{
    auto *kap = new QWidget;
    *duzen = new AkisDuzeni(6, kap);
    QSizePolicy politika(QSizePolicy::Preferred, QSizePolicy::Minimum);
    politika.setHeightForWidth(true);
    kap->setSizePolicy(politika);
    return kap;
}

// ─────────────────────────────────────────────────────────────────────
// KirpilanEtiket, sığmayan yazıyı üç nokta ile kısaltan etiket.
//
// QLabel YAZIYI KISALTMIYOR: uzun bir ilan başlığı etiketin istediği
// genişliği yazının tamamı kadar yapıyor, o da tablo kolonunu şişirip
// sağdaki sütunları ekranın dışına itiyordu. Kelime kaydırma açılınca da
// satır yüksekliği şişiyor ve ad kelime kelime alt alta iniyordu.
//
// EN ÇOK İKİ SATIR: başlık iki satıra sığmıyorsa kalanı üç noktaya
// iniyor, tamamı ipucunda duruyor.
// ─────────────────────────────────────────────────────────────────────
class KirpilanEtiket : public QLabel
{
public:
    explicit KirpilanEtiket(const QString &metin, int enCokSatir = 1,
                            QWidget *ebeveyn = nullptr)
        : QLabel(ebeveyn), m_metin(metin), m_enCokSatir(qMax(1, enCokSatir))
    {
        // YATAYDA "Ignored": etiketin kendi istediği genişlik yerleşime
        // hiç sorulmuyor, kolonun genişliğini öteki sütunlar belirliyor.
        setSizePolicy(QSizePolicy::Ignored, QSizePolicy::Preferred);
        setMinimumWidth(80);
    }

    QString tamMetin() const { return m_metin; }

protected:
    void paintEvent(QPaintEvent *) override
    {
        QPainter p(this);
        p.setPen(palette().color(foregroundRole()));
        p.setFont(font());
        const QFontMetrics olcu(font());

        if (m_enCokSatir == 1) {
            p.drawText(rect(), Qt::AlignLeft | Qt::AlignVCenter,
                       olcu.elidedText(m_metin, Qt::ElideRight, width()));
            return;
        }

        // SATIRLARI QTextLayout BÖLÜYOR: kelime sınırını o biliyor.
        // Son satıra sığmayan kısım ELLE kırpılıyor, çünkü yerleşim
        // kendiliğinden üç nokta koymuyor, metni sessizce kesiyor.
        QTextLayout yerlesim(m_metin, font());
        QTextOption secenek;
        secenek.setWrapMode(QTextOption::WrapAtWordBoundaryOrAnywhere);
        yerlesim.setTextOption(secenek);

        QStringList parcalar;
        yerlesim.beginLayout();
        for (;;) {
            QTextLine satir = yerlesim.createLine();
            if (!satir.isValid()) break;
            satir.setLineWidth(width());
            if (parcalar.size() == m_enCokSatir - 1) {
                parcalar << olcu.elidedText(m_metin.mid(satir.textStart()),
                                            Qt::ElideRight, width());
                break;
            }
            parcalar << m_metin.mid(satir.textStart(), satir.textLength());
        }
        yerlesim.endLayout();

        const int adim = olcu.lineSpacing();
        int y = (height() - adim * int(parcalar.size())) / 2;
        for (const QString &s : parcalar) {
            p.drawText(QRect(0, y, width(), adim),
                       Qt::AlignLeft | Qt::AlignVCenter, s);
            y += adim;
        }
    }

private:
    QString m_metin;
    int     m_enCokSatir;
};

// bilgiSimgesi, ⓘ işaretini ÇİZER.
//
// "ⓘ" KARAKTERİ KULLANILMIYOR: o karakter her fontta yok; yüklü
// değilse Qt yerine boş kare koyuyor, varsa da halkanın kalınlığı
// fonttan fonta değişiyor. Çizim her kurulumda aynı duruyor.
QPixmap bilgiSimgesi()
{
    const qreal oran = qApp ? qApp->devicePixelRatio() : 1.0;
    QPixmap resim(QSize(BilgiSimgeBoyut, BilgiSimgeBoyut) * oran);
    resim.setDevicePixelRatio(oran);
    resim.fill(Qt::transparent);

    QPainter boya(&resim);
    boya.setRenderHint(QPainter::Antialiasing, true);

    const QRectF daire(0, 0, BilgiSimgeBoyut, BilgiSimgeBoyut);
    QLinearGradient gecis(daire.topLeft(), daire.bottomLeft());
    gecis.setColorAt(0.0, QColor("#60A5FA"));
    gecis.setColorAt(1.0, QColor("#2563EB"));
    boya.setPen(Qt::NoPen);
    boya.setBrush(gecis);
    boya.drawEllipse(daire);

    // "i" ÇİZGİYLE: nokta ayrı, gövde ayrı.
    const qreal orta = BilgiSimgeBoyut / 2.0;
    boya.setBrush(Qt::white);
    boya.drawEllipse(QPointF(orta, BilgiSimgeBoyut * 0.29), 1.05, 1.05);
    boya.setPen(QPen(Qt::white, 1.9, Qt::SolidLine, Qt::RoundCap));
    boya.drawLine(QPointF(orta, BilgiSimgeBoyut * 0.45),
                  QPointF(orta, BilgiSimgeBoyut * 0.76));
    boya.end();
    return resim;
}

// tonBicimi, sunucunun verdiği tonun biçim adı.
//
// RENGE EKRAN KARAR VERMİYOR (ADR-0054 §3): hangi kovanın hangi renk
// olacağını sunucu `tone` ile söylüyor. Ekranda "satışta ise yeşil"
// gibi bir koşul yok.
//
// TANINMAYAN TON NÖTRE DÜŞÜYOR: bilinmeyen değer hata değil, güvenli
// tarafa düşüyor (ADR-0054 §5).
QString tonBicimi(const QString &ton)
{
    if (ton == QLatin1String("aktif")) return QStringLiteral("rozetAktif");
    if (ton == QLatin1String("uyari")) return QStringLiteral("rozetUyari");
    if (ton == QLatin1String("engel")) return QStringLiteral("rozetEngel");
    return QStringLiteral("rozetNotr");
}

// islemEtiketi, BİZİM ürettiğimiz iş kodunun kullanıcıya görünen adı.
//
// PAZARYERİNİN HAM STATÜSÜ, SEBEP METNİ VE HATASI ÇEVRİLMİYOR
// (ADR-0054 §1, §4): onlar pazaryerinin kendi kelimeleri ve kullanıcı
// panelinde onları görüyor. Çevrilen yalnız iş adları.
QString islemEtiketi(const QString &kod)
{
    if (kod == "stok")         return QString::fromUtf8("Stok");
    if (kod == "fiyat")        return QString::fromUtf8("Fiyat");
    if (kod == "icerik")       return QString::fromUtf8("İçerik");
    if (kod == "satisa_ac")    return QString::fromUtf8("Satışa Aç");
    if (kod == "satistan_cek") return QString::fromUtf8("Satıştan Çek");
    if (kod == "arsivle")      return QString::fromUtf8("Arşivle");
    if (kod == "arsivden_cik") return QString::fromUtf8("Arşivden Çıkar");
    if (kod == "revize")       return QString::fromUtf8("Revize Gönder");
    if (kod == "kilit_ac")     return QString::fromUtf8("Kilidi Aç");
    if (kod == "sil")          return QString::fromUtf8("Sil");
    // TANINMAYAN KOD OLDUĞU GİBİ: sunucu yeni bir iş eklediğinde ekran
    // onu gizlemiyor.
    return kod;
}

// hataOzeti, pazaryerinin hata metninden kullanıcıya gösterilecek
// cümleyi ayıklar.
//
// HAM JSON EKRANA ÇIKMIYOR: pazaryeri hatayı gövdesiyle döndürüyor ve
// metnin içine bir JSON nesnesi gömülü geliyor. İçinde kullanıcıya
// yazılmış bir cümle varsa o öne çıkıyor, tamamı ipucunda duruyor.
//
// METİN ÇEVRİLMİYOR (ADR-0054 §4): pazaryerinin kendi cümlesi.
QString hataOzeti(const QString &ham)
{
    const int bas = ham.indexOf(QLatin1Char('{'));
    const int son = ham.lastIndexOf(QLatin1Char('}'));
    if (bas >= 0 && son > bas) {
        const QJsonObject o = QJsonDocument::fromJson(
            ham.mid(bas, son - bas + 1).toUtf8()).object();
        const QString kullanici = o.value("userMessage").toString();
        if (!kullanici.trimmed().isEmpty()) return kullanici;
        const QString mesaj = o.value("message").toString();
        if (!mesaj.trimmed().isEmpty()) return mesaj;
    }
    return ham;
}

// metinHucresi, düz yazı hücresi. Boş alanda çizgi görünüyor: eksik
// alan satırı çizmemek için sebep değil.
QTableWidgetItem *metinHucresi(const QString &metin,
                               Qt::Alignment hiza = Qt::AlignLeft
                                                  | Qt::AlignVCenter)
{
    auto *h = new QTableWidgetItem(
        metin.trimmed().isEmpty() ? QString::fromUtf8("—") : metin);
    h->setFlags(h->flags() & ~Qt::ItemIsEditable);
    h->setTextAlignment(int(hiza));
    return h;
}

// kodHucresi, barkod ve satıcı stok kodu hücresi.
//
// KISALTILMIŞ GÖSTERİLİYOR, TAMAMI TIKLAYINCA AÇILIYOR: barkod on üç
// hane, satıcı stok kodu daha da uzun olabiliyor ve tam hâli bu iki
// kolonu şişirip ilan başlığını eziyordu. İlk dört karakter yetiyor;
// satır zaten ilan adından tanınıyor, kolonlar da daralıyor. Kırpılmış
// bir kodun kendisi hiçbir işe yaramaz ama kopyalanabilmesi gerekiyor:
// hücreye tıklanınca tam hâli kopyalanabilir kutuda açılıyor.
//
// Tam değer Qt::UserRole'da; tabloya bağlı tıklama işleyicisi oradan
// okuyor. Boş değer tıklanabilir değil — düz çizgi görünüyor.
QTableWidgetItem *kodHucresi(const QString &deger)
{
    const QString kod = deger.trimmed();
    if (kod.isEmpty()) return metinHucresi(QString());

    const QString kisa = kod.size() > 4
                             ? kod.left(4) + QString::fromUtf8("…")
                             : kod;
    auto *h = new QTableWidgetItem(kisa);
    h->setFlags(h->flags() & ~Qt::ItemIsEditable);
    h->setTextAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    h->setData(Qt::UserRole, kod);
    h->setToolTip(kod + QString::fromUtf8("\n(tıkla: tam hâli ve kopyala)"));
    // TIKLANABİLİR GÖRÜNÜYOR: bağ rengi ve altı çizili yazı. Dört
    // karaktere tıklanabileceğini kullanıcı başka türlü anlamıyor.
    h->setForeground(QColor("#2F6FED"));
    QFont f = h->font();
    f.setUnderline(true);
    h->setFont(f);
    return h;
}

// hucreKabi, tablo hücresine konan pencerelerin ortak kabı.
QWidget *hucreKabi(QLayout *ic)
{
    auto *kap = new QWidget;
    kap->setObjectName(QStringLiteral("hucreKap"));
    kap->setLayout(ic);
    return kap;
}

// kucukDugme, satır içindeki düğmelerin ortak ölçüsü.
QPushButton *kucukDugme(const QString &yazi, const QString &bicim)
{
    auto *b = new QPushButton(yazi);
    b->setObjectName(bicim);
    b->setCursor(Qt::PointingHandCursor);
    b->setFocusPolicy(Qt::NoFocus);
    // SABİT GENİŞLİK YOK: düğmenin yazısı ekranın ölçekleme oranına
    // göre değişiyor ve sabit verilen genişlikte sağdan kesiliyordu.
    b->setFixedHeight(KutuYukseklik);
    b->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
    return b;
}

// rozetEtiketi, satır içindeki durum rozetini kurar.
QLabel *rozetEtiketi(const QString &metin, const QString &bicim,
                     const QString &ipucu = QString())
{
    auto *e = new QLabel(metin.trimmed().isEmpty() ? QString::fromUtf8("—")
                                                   : metin);
    e->setObjectName(bicim);
    e->setAlignment(Qt::AlignCenter);
    // ROZET HÜCREYİ DOLDURMUYOR, KENDİ BOYUNDA DURUYOR: yerleşime
    // bırakıldığında hücrenin tamamına yayılıyor ve yuvarlak köşeli
    // küçük bir rozet yerine kocaman bir blok gibi duruyordu.
    e->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
    if (!ipucu.isEmpty()) e->setToolTip(ipucu);
    return e;
}

} // namespace

UnlinkedListingsPage::UnlinkedListingsPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    araYuzuKur();
}

// ─────────────────────────────────────────────────────────────────────
// Kuruluş
// ─────────────────────────────────────────────────────────────────────

void UnlinkedListingsPage::araYuzuKur()
{
    // BİÇİM YEREL: bu ekranın kendi etiketleri. Genel temaya
    // yazılsaydı yalnız burada kullanılan adlar bütün uygulamaya
    // girerdi.
    //
    // MSVC'DE TEK DİZE SABİTİ 16380 BAYTI AŞAMIYOR; biçim üç parçada.
    setStyleSheet(QString::fromUtf8(R"(
        /* SAYFA ZEMİNİ: düz gri yerine çok hafif dikey gradyan. Üstte
           neredeyse beyaz, altta sistemin mavisine çalan soğuk bir ton;
           beyaz kartlar bu zeminin üstünde hafifçe kabarık duruyor. */
        UnlinkedListingsPage {
            background:qlineargradient(x1:0, y1:0, x2:0, y2:1,
                                       stop:0 #FBFCFE, stop:1 #EEF2F9);
        }
        #hucreKap { background:transparent; }

        /* SOL KENAR: listenin kendisinden ayrı bir yüzey. */
        #kenar {
            background:#FFFFFF; border:none;
            border-right:1px solid #E6EAEF;
        }
        #kenarBaslik {
            color:#8494A8; font-size:10px; font-weight:800;
            letter-spacing:1.1px; padding:0 8px;
        }
        /* KENAR DÜĞMELERİ: dördü de aynı boyda kutular. Referans
           ekranda da böyle — liste gibi duruyor, dağınık değil. */
        #kanalBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #E4EAF2; border-radius:11px;
            padding:10px 14px; font-size:13px; font-weight:600;
            text-align:left;
        }
        #kanalBtn:hover { background:#F3F6FA; }
        #kanalBtn:checked {
            background:#EEF4FD; color:#17365C;
            border:1px solid #DCE8FA; font-weight:800;
        }
        #kenarBos { color:#A8B4C2; font-size:12px; padding:8px; }

        /* SATICI SEKMELERİ: "Satıcılar" diye bir etiket yok; sekmenin
           kendisi zaten satıcının adı. */
        #sekmeSerit { background:#FFFFFF;
                      border-bottom:1px solid #E6EAEF; }
        #saticiSekme {
            background:transparent; color:#64748B;
            border:none; border-bottom:2px solid transparent;
            padding:10px 16px; font-size:13px; font-weight:700;
        }
        #saticiSekme:hover { color:#334155; }
        #saticiSekme:checked {
            color:#1D4ED8; border-bottom:2px solid #2F7CF6;
        }

        #pageTitle { color:#0F172A; font-size:20px; font-weight:800; }
        #sayfaNotu { color:#7A8798; font-size:12px; }

        #suzgecKarti {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px;
        }
        #toplamYazi  { color:#0F172A; font-size:14px; font-weight:800; }
        /* GÜNCELLENİYOR GÖSTERGESİ: başlık yanında soluk, eğik yazı. */
        #guncelleniyorYazi {
            color:#2F7CF6; font-size:12px; font-weight:600;
            font-style:italic;
        }
        /* MENŞE SEGMENTLERİ: Toplam / Firma / Dropshipping. Seçili
           olan dolgulu, ötekiler çerçeveli. */
        #menseSeg {
            background:#F4F6F9; color:#475569;
            border:1px solid #E4EAF2; border-radius:10px;
            padding:7px 16px; font-size:13px; font-weight:700;
        }
        #menseSeg:hover { background:#EDF1F7; color:#334155; }
        #menseSeg:checked {
            background:#17365C; color:#FFFFFF;
            border:1px solid #17365C;
        }
        #varyantYazi { color:#64748B; font-size:12px; font-weight:600; }
        #bagYazi     { color:#64748B; font-size:12px; font-weight:600; }

        /* ETİKETLİ GRUP KENDİ ÇERÇEVESİNDE: Hepsiburada'nın "API
           STATÜSÜ" kutusu gibi. Etiketsiz grup çerçevesiz, sayaçların
           yanında duruyor. */
        #grupKutu {
            background:#FBFCFE; border:1px solid #E9EEF4;
            border-radius:12px;
        }
        #grupBaslik {
            color:#8494A8; font-size:10px; font-weight:800;
            letter-spacing:0.9px;
        }
        #bilgiBtn {
            background:transparent; border:none; padding:0;
        }
    )") + QString::fromUtf8(R"(
        /* KOVA ROZETLERİ: rengi sunucunun verdiği `tone` belirliyor.
           Alt rozet aynı renkte ama daha küçük — property seçicisiyle,
           çünkü nesne adı tonu taşıyor. */
        #rozetAktif, #rozetUyari, #rozetEngel, #rozetNotr {
            border-radius:11px; padding:7px 13px;
            font-size:12px; font-weight:700;
        }
        #rozetAktif { background:#ECFDF3; color:#13784B;
                      border:1px solid #D7F0E3; }
        #rozetAktif:checked { background:#13784B; color:#FFFFFF;
                              border-color:#13784B; }
        #rozetUyari { background:#FFF8EB; color:#92610A;
                      border:1px solid #F7E6C6; }
        #rozetUyari:checked { background:#B45309; color:#FFFFFF;
                              border-color:#B45309; }
        #rozetEngel { background:#FEF2F2; color:#B3261E;
                      border:1px solid #F5D2CE; }
        #rozetEngel:checked { background:#B3261E; color:#FFFFFF;
                              border-color:#B3261E; }
        #rozetNotr  { background:#F4F6F9; color:#475569;
                      border:1px solid #E4EAF1; }
        #rozetNotr:checked { background:#475569; color:#FFFFFF;
                             border-color:#475569; }
        #rozetAktif[alt="true"], #rozetUyari[alt="true"],
        #rozetEngel[alt="true"], #rozetNotr[alt="true"] {
            border-radius:10px; padding:4px 11px; font-size:11px;
        }

        #sebepBtn {
            background:#FFF8EB; color:#92610A;
            border:1px solid #F7E6C6; border-radius:10px;
            padding:6px 26px 6px 12px; font-size:11px; font-weight:700;
        }
        #sebepBtn:hover { background:#FDF0D8; }
        #sebepBtn::menu-indicator { subcontrol-position:right center;
                                    subcontrol-origin:padding;
                                    right:8px; }
        #sebepAdi    { color:#334155; font-size:12px; }
        #sebepSayisi { color:#94A3B8; font-size:11px; font-weight:700; }

        QLineEdit#filtreKutu {
            background:#F8FAFC; color:#0F172A;
            border:1px solid #D8DEE6; border-radius:10px;
            padding:8px 12px; font-size:13px;
        }
        QLineEdit#filtreKutu:focus { border:1px solid #2F6FED;
                                     background:#FBFDFF; }
    )") + QString::fromUtf8(R"(
        QTableWidget {
            background:#FFFFFF; border:1px solid #E6EAEF;
            border-radius:14px; font-size:13px; color:#1A2332;
            gridline-color:transparent; outline:none;
        }
        /* HÜCRE İÇ BOŞLUĞU BURADA SABİTLENİYOR: genel temadaki değer
           hücre penceresine kalan yeri 24 piksel daraltıyordu ve
           rozetler sağdan kesiliyordu. HucreYanPayi sabiti bu satırla
           birlikte değişir. */
        QTableWidget::item { padding:0px 8px; border:none; }
        QHeaderView::section {
            background:#F8FAFC; color:#8494A8; border:none;
            border-bottom:1px solid #E6EAEF;
            padding:11px 10px; font-size:10px; font-weight:800;
            letter-spacing:0.6px;
        }

        #ilanBasligi { color:#0F172A; font-size:13px; font-weight:700; }
        #sebepSatiri { color:#B45309; font-size:11px; }
        #anaUrunAdi  { color:#334155; font-size:12px; font-weight:600; }
        #solukYazi   { color:#9AA8B8; font-size:12px; }

        /* HAM STATÜ ROZETİ NÖTR RENKTE: pazaryerinin kelimesini
           yorumlamıyoruz, yalnız gösteriyoruz (ADR-0054 §1). */
        #hamDurum {
            background:#F6F8FB; color:#475569;
            border:1px solid #E4EAF1; border-radius:10px;
            padding:4px 10px; font-size:11px; font-weight:700;
        }
        #bagliRozet {
            background:#ECFDF3; color:#13784B;
            border:1px solid #D7F0E3; border-radius:10px;
            padding:4px 10px; font-size:11px; font-weight:700;
        }
        #bagsizRozet {
            background:#FFF8EB; color:#92610A;
            border:1px solid #F7E6C6; border-radius:10px;
            padding:4px 10px; font-size:11px; font-weight:700;
        }

        #baglaBtn {
            background:#2F7CF6; color:#FFFFFF; border:none;
            border-radius:9px; padding:0 14px;
            font-size:12px; font-weight:700;
        }
        #baglaBtn:hover { background:#2563EB; }
        #ikincilBtn {
            background:#FFFFFF; color:#334155;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:0 12px; font-size:12px; font-weight:600;
        }
        #ikincilBtn:hover { background:#F8FAFC; border-color:#2F7CF6;
                            color:#2F7CF6; }
        #ikincilBtn:disabled { background:#F1F5F9; color:#A8B4C2;
                               border-color:#E6EAEF; }
        #pzIslemBtn {
            background:#FFFFFF; color:#475569;
            border:1px solid #DFE5ED; border-radius:9px;
            padding:0 24px 0 12px; font-size:12px; font-weight:600;
        }
        #pzIslemBtn:hover { background:#F8FAFC; }
        #pzIslemBtn::menu-indicator { subcontrol-position:right center;
                                      subcontrol-origin:padding;
                                      right:8px; }

        QMenu {
            background:#FFFFFF; border:1px solid #E4EAF2;
            border-radius:12px; padding:6px;
        }
        QMenu::item { padding:8px 16px; border-radius:8px;
                      color:#334155; font-size:12px; font-weight:600; }
        QMenu::item:selected { background:#EEF4FD; color:#1D4ED8; }
        QMenu::item:disabled { color:#AFBACB; }
        QMenu::separator { height:1px; background:#EDF1F6;
                           margin:5px 8px; }

        #listeBos  { color:#94A3B8; font-size:13px; padding:34px; }
        #listeHata { color:#B3261E; font-size:13px; padding:30px; }
        #sayac     { color:#64748B; font-size:12px; }
    )"));

    auto *kok = new QHBoxLayout(this);
    kok->setContentsMargins(0, 0, 0, 0);
    kok->setSpacing(0);
    kok->addWidget(kenarKur(), 0);

    auto *sag = new QWidget;
    auto *sagLay = new QVBoxLayout(sag);
    sagLay->setContentsMargins(0, 0, 0, 0);
    sagLay->setSpacing(0);

    // ── Satıcı sekmeleri ──
    {
        auto *serit = new QWidget;
        serit->setObjectName("sekmeSerit");
        serit->setAttribute(Qt::WA_StyledBackground, true);
        serit->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        m_sekmeSerit = new QHBoxLayout(serit);
        m_sekmeSerit->setContentsMargins(20, 0, 20, 0);
        m_sekmeSerit->setSpacing(4);
        m_sekmeSerit->addStretch(1);
        sagLay->addWidget(serit);
    }

    auto *govde = new QWidget;
    auto *gLay = new QVBoxLayout(govde);
    gLay->setContentsMargins(24, 18, 24, 16);
    gLay->setSpacing(12);

    m_baslik = new QLabel;
    m_baslik->setObjectName("pageTitle");
    // SABİT YÜKSEKLİK: etiket varsayılan olarak büyüyebiliyor ve tablo
    // gizlendiğinde artan yeri paylaşıp başlığı ekranın ortasına
    // itiyordu.
    m_baslik->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    {
        auto *bSerit = new QHBoxLayout;
        bSerit->setSpacing(10);
        bSerit->addWidget(m_baslik, 0, Qt::AlignVCenter);
        // GÜNCELLENİYOR GÖSTERGESİ: sayfa açılınca DB'deki son veri
        // anında görünüyor, arka planda canlı çekme koşarken bu yazı
        // beliriyor; çekme bitince kayboluyor. Her satıcı × pazaryeri
        // için.
        m_guncelleniyorYazi = new QLabel;
        m_guncelleniyorYazi->setObjectName("guncelleniyorYazi");
        m_guncelleniyorYazi->hide();
        bSerit->addWidget(m_guncelleniyorYazi, 0, Qt::AlignVCenter);
        bSerit->addStretch(1);
        gLay->addLayout(bSerit);
    }

    gLay->addLayout(menseSeritKur());
    gLay->addWidget(suzgecKartiKur());

    tabloKur();
    gLay->addWidget(m_tablo);

    m_bos = new QLabel;
    m_bos->setObjectName("listeBos");
    m_bos->setAlignment(Qt::AlignCenter);
    m_bos->setWordWrap(true);
    m_bos->hide();
    // BOŞ DURUM ARTAN YERİ ALIYOR: tablo gizlenince artan yer üstteki
    // etiketlere dağılıyor ve başlık ekranın ortasına kayıyordu.
    m_bos->setMinimumHeight(220);
    gLay->addWidget(m_bos);

    // HATA LİSTE ALANINDA DURUYOR, kovaların yerine geçmiyor: süzgeçler
    // ve satıcı seçimi hata varken de çalışmaya devam ediyor.
    m_hata = new QLabel;
    m_hata->setObjectName("listeHata");
    m_hata->setAlignment(Qt::AlignCenter);
    m_hata->setWordWrap(true);
    m_hata->hide();
    m_hata->setMinimumHeight(220);
    gLay->addWidget(m_hata);

    // ── Sayfanın altındaki not ──
    //
    // BOŞ LİSTE "HİÇ İLANIM YOK" DİYE OKUNUYOR; oysa ilanlar
    // pazaryerinde duruyor ve buraya satıcının kendi API'sinden
    // geliyor. Notun işi bunu söylemek.
    auto *notYazisi = new QLabel(QString::fromUtf8(
        "İlanlar her satıcının pazaryeri API'sinden çekilir. Satıcının "
        "bizden bağımsız eklediği ürünler \"Ana Ürüne Bağlanmadı\" "
        "görünür; buradan bir ana ürüne bağlayabilirsin."));
    notYazisi->setObjectName("sayfaNotu");
    notYazisi->setWordWrap(true);
    notYazisi->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
    gLay->addWidget(notYazisi);

    // ── Sayfalama ──
    {
        auto *serit = new QHBoxLayout;
        serit->setSpacing(8);

        m_sayac = new QLabel;
        m_sayac->setObjectName("sayac");
        serit->addWidget(m_sayac);
        serit->addStretch(1);

        m_oncekiBtn = kucukDugme(QString::fromUtf8("Önceki"), "ikincilBtn");
        connect(m_oncekiBtn, &QPushButton::clicked, this, [this] {
            m_offset = qMax(0, m_offset - m_sayfaBoyu);
            ilanlariYukle();
        });
        serit->addWidget(m_oncekiBtn);

        m_sonrakiBtn = kucukDugme(QString::fromUtf8("Sonraki"), "ikincilBtn");
        connect(m_sonrakiBtn, &QPushButton::clicked, this, [this] {
            m_offset += m_sayfaBoyu;
            ilanlariYukle();
        });
        serit->addWidget(m_sonrakiBtn);

        m_oncekiBtn->setEnabled(false);
        m_sonrakiBtn->setEnabled(false);
        gLay->addLayout(serit);
    }

    // KISA İÇERİK ÜSTTE KALIYOR: liste azsa gövde görünen alandan
    // kısa, alttaki esnek boşluk onu yukarı yaslıyor.
    gLay->addStretch(1);

    // SAYFANIN KENDİSİ KAYIYOR: gövde bir QScrollArea'nın içinde.
    // Sekme şeridi (üstte) ve kenar (solda) sabit kalıyor; yalnız
    // içerik kayıyor.
    auto *kaydir = new QScrollArea;
    kaydir->setObjectName("sayfaKaydir");
    kaydir->setWidget(govde);
    kaydir->setWidgetResizable(true);
    kaydir->setFrameShape(QFrame::NoFrame);
    kaydir->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
    sagLay->addWidget(kaydir, 1);
    kok->addWidget(sag, 1);

    // YENİDEN YÜKLEME GECİKMEYLE: rozet ve onay kutusu kendi sinyalinin
    // içinden yeniliyor; gelen yanıt o rozeti yeniden kurarsa tıklanan
    // pencere kendi sinyalinin içinde silinirdi.
    m_yukleGecikme = new QTimer(this);
    m_yukleGecikme->setSingleShot(true);
    m_yukleGecikme->setInterval(0);
    connect(m_yukleGecikme, &QTimer::timeout,
            this, &UnlinkedListingsPage::ilanlariYukle);

    baslikTazele();
}

QWidget *UnlinkedListingsPage::kenarKur()
{
    m_kenar = new QWidget;
    m_kenar->setObjectName("kenar");
    m_kenar->setAttribute(Qt::WA_StyledBackground, true);
    // SABİT GENİŞLİK YOK: dar pencerede kenar daralabiliyor. Sabit
    // verildiğinde sağdaki tablo ekrandan taşıyordu.
    m_kenar->setMinimumWidth(168);
    m_kenar->setMaximumWidth(228);
    m_kenar->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Expanding);

    // ÜSTTEN BOŞLUK: kenar, sağdaki başlık ve sekme şeridiyle aynı
    // hizadan başlıyor. Tepeye yapışık başladığında pencerenin sol üst
    // köşesine sıkışmış duruyordu.
    auto *lay = new QVBoxLayout(m_kenar);
    lay->setContentsMargins(12, 40, 12, 18);
    lay->setSpacing(10);

    // BAŞLIK "SATICILAR": kenarda satıcı mağazaları duruyor,
    // pazaryerleri üst sekmelerde.
    auto *baslik = new QLabel(QString::fromUtf8("SATICILAR"));
    baslik->setObjectName("kenarBaslik");
    lay->addWidget(baslik);

    m_kenarGovde = new QVBoxLayout;
    m_kenarGovde->setSpacing(4);
    lay->addLayout(m_kenarGovde);
    lay->addStretch(1);

    return m_kenar;
}

// menseSeritKur, beyaz kutunun ÜSTÜNDEKİ menşe segmentlerini kurar:
// Toplam İlanlar / Firma Ürünleri / Dropshipping. Kovalar (Aktif/Onay/
// Pasif) kutunun içinde kalıyor; menşe seçimi onları daraltıyor.
QLayout *UnlinkedListingsPage::menseSeritKur()
{
    auto *serit = new QHBoxLayout;
    serit->setContentsMargins(2, 0, 2, 0);
    serit->setSpacing(8);

    m_menseGrubu = new QButtonGroup(this);
    m_menseGrubu->setExclusive(true);
    m_segTumu = menseSegKur(QString::fromUtf8("Toplam İlanlar"), "");
    m_segFirma = menseSegKur(QString::fromUtf8("Firma Ürünleri"), "firma");
    m_segDrop = menseSegKur(QString::fromUtf8("Dropshipping"),
                            "dropshipping");
    // SIRA: FİRMA · DROPSHIPPING · TOPLAM. Firmanın kendi ürünleri asıl
    // iş; dropshipping ikinci; "Toplam" en sonda, çünkü amaç her girişte
    // bütün mağazayı değil önce firma ürünlerini görmek. Varsayılan
    // seçim FİRMA — sayfa firma ürünleriyle açılıyor.
    m_segFirma->setChecked(true);
    serit->addWidget(m_segFirma);
    serit->addWidget(m_segDrop);
    serit->addWidget(m_segTumu);
    serit->addStretch(1);

    // VARYANT SAYACI BOŞSA HİÇ YAZILMIYOR: her pazaryeri bu sayıyı
    // vermiyor ve "0 varyantlı" yazmak yanlış bilgi olurdu.
    m_varyantYazi = new QLabel;
    m_varyantYazi->setObjectName("varyantYazi");
    m_varyantYazi->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
    m_varyantYazi->hide();
    serit->addWidget(m_varyantYazi, 0, Qt::AlignVCenter);

    return serit;
}

QWidget *UnlinkedListingsPage::suzgecKartiKur()
{
    auto *kart = new QWidget;
    kart->setObjectName("suzgecKarti");
    kart->setAttribute(Qt::WA_StyledBackground, true);
    kart->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Minimum);

    // DAHA İNCE KUTU: iç boşluk azaltıldı, kutu artık ince bir süzgeç
    // şeridi gibi duruyor, kalın bir panel gibi değil.
    auto *lay = new QVBoxLayout(kart);
    lay->setContentsMargins(14, 9, 14, 9);
    lay->setSpacing(8);

    // GÖRÜNMEYEN TOPLAM: toplam sayı "Toplam İlanlar" segmentinde
    // yazıyor; bu etiket yalnız sayfa toplamını (ekran testi için)
    // tutuyor, yerleşime eklenmiyor.
    m_toplamYazi = new QLabel(QString::fromUtf8("0 ilan"), kart);
    m_toplamYazi->setObjectName("toplamYazi");
    m_toplamYazi->hide();

    // ── KOVA ROZETLERİ + ARAMA (bu kutunun içinde) ──
    //
    // Aktif / Onay Sürecindeki / Pasif ve alt kırılımları solda, arama
    // sağda. Menşe segmentleri (Toplam/Firma/Dropshipping) bu kutunun
    // ÜSTÜNDE duruyor — menseSeritKur.
    {
        auto *ust = new QHBoxLayout;
        ust->setSpacing(8);

        m_ustSerit = new QHBoxLayout;
        m_ustSerit->setSpacing(8);
        ust->addLayout(m_ustSerit, 1);

        m_arama = new QLineEdit;
        m_arama->setObjectName("filtreKutu");
        m_arama->setPlaceholderText(QString::fromUtf8(
            "İlan adı / barkod / stok kodu ara..."));
        m_arama->setToolTip(QString::fromUtf8(
            "İlan başlığı, barkod ya da stok kodu ile ara."));
        m_arama->setClearButtonEnabled(true);
        m_arama->setMinimumWidth(190);
        m_arama->setMaximumWidth(300);
        ust->addWidget(m_arama, 0, Qt::AlignVCenter);

        // Her harfte istek atılmıyor: yazma durduktan 350 ms sonra tek
        // istek.
        m_aramaGecikme = new QTimer(this);
        m_aramaGecikme->setSingleShot(true);
        m_aramaGecikme->setInterval(350);
        connect(m_arama, &QLineEdit::textChanged, this, [this] {
            m_offset = 0;
            m_aramaGecikme->start();
        });
        connect(m_aramaGecikme, &QTimer::timeout,
                this, &UnlinkedListingsPage::ilanlariYukle);

        lay->addLayout(ust);
    }

    // ── Etiketli grupların kutuları ──
    m_kutuSerit = new QHBoxLayout;
    m_kutuSerit->setSpacing(10);
    lay->addLayout(m_kutuSerit);

    // ── Alt sıra: sebep süzgeci, bağ sayıları ──
    {
        auto *alt = new QHBoxLayout;
        alt->setSpacing(8);

        // SEKME DEĞİL TEK DÜĞME: bir pazaryerinde yirmiye yakın sebep
        // olabiliyor ve her biri rozet olsaydı şerit ekranı yerdi.
        // Düğme açılınca onay kutulu liste iniyor; birkaç sebep
        // birlikte işaretlenebiliyor.
        // SEBEP DÜĞMESİ BU ŞERİTTE DEĞİL, ALT ROZETLERİN YANINDA.
        //
        // Sayfanın çocuğu olarak kuruluyor ve kova rozetleri her
        // çizildiğinde, sebep süzgeci anlamlı olan grubun alt rozet
        // şeridine takılıyor. Ayrı bir satırda durduğunda kullanıcı
        // onu hangi kovaya ait olduğunu anlamadan görüyordu.
        m_sebepBtn = new QPushButton(this);
        m_sebepBtn->setObjectName("sebepBtn");
        m_sebepBtn->setCursor(Qt::PointingHandCursor);
        m_sebepBtn->setFocusPolicy(Qt::NoFocus);
        m_sebepBtn->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
        // MENÜ İŞARETİ BİÇİMDEN GELİYOR, YAZI TİPİNDEN DEĞİL: "▾" her
        // kurulumda aynı çıkmıyor, kimi kurulumda boş kare görünüyor.
        m_sebepMenu = new QMenu(m_sebepBtn);
        m_sebepBtn->setMenu(m_sebepMenu);
        m_sebepBtn->hide();

        alt->addStretch(1);

        m_bagYazi = new QLabel;
        m_bagYazi->setObjectName("bagYazi");
        alt->addWidget(m_bagYazi);

        lay->addLayout(alt);
    }

    return kart;
}

void UnlinkedListingsPage::tabloKur()
{
    m_tablo = new QTableWidget(0, KolonSayisi);
    m_tablo->setHorizontalHeaderLabels({
        QString::fromUtf8("GÖRSEL"),
        QString::fromUtf8("ÜRÜN İSMİ (İLAN BAŞLIĞI)"),
        QString::fromUtf8("BARKOD"),
        QString::fromUtf8("SATICI STOK KODU"),
        QString::fromUtf8("STOK"),
        QString::fromUtf8("FİYAT"),
        QString::fromUtf8("ANA ÜRÜN"),
        QString::fromUtf8("DURUM"),
        QString::fromUtf8("İŞLEMLER"),
        QString::fromUtf8("PAZARYERİ İŞLEMLERİ"),
    });
    m_tablo->verticalHeader()->setVisible(false);
    // TABLO KENDİ İÇİNDE DİKEY KAYMIYOR: sayfanın tamamı kayıyor
    // (aşağıdaki QScrollArea). Tablo içeriği kadar uzuyor; yüksekliği
    // tabloYuksekligiOturt() satırların toplamından hesaplıyor. Tablo
    // içinde ayrı bir kaydırma çubuğu olması "sayfa içinde sayfa" gibi
    // duruyordu ve kullanıcı uzun listeyi küçük bir pencereden
    // kaydırmak zorunda kalıyordu.
    m_tablo->setVerticalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
    m_tablo->setSizePolicy(QSizePolicy::Expanding, QSizePolicy::Fixed);
    m_tablo->setEditTriggers(QAbstractItemView::NoEditTriggers);
    // SATIR SEÇİMİ YOK: satırda düğme var ve seçim rengi düğmeyi
    // okunmaz yapıyor.
    m_tablo->setSelectionMode(QAbstractItemView::NoSelection);
    m_tablo->setFocusPolicy(Qt::NoFocus);
    // BARKOD / STOK KODU HÜCRESİ TIKLANINCA TAM HÂLİNİ AÇIYOR.
    // Hücreler kırpılmış gösteriliyor; tıklama tam değeri kopyalanabilir
    // kutuda açar (öteki kolonlar pencere taşıyor, tıklamayı kendileri
    // yutuyor, bu yüzden yalnız bu iki kolon için iş yapıyor).
    connect(m_tablo, &QTableWidget::cellClicked, this,
            &UnlinkedListingsPage::kodHucresineTiklandi);
    m_tablo->setShowGrid(false);
    m_tablo->setAlternatingRowColors(false);
    // SATIR BOYU SABİT: ilan başlığı ve ana ürün adı en çok iki satır
    // yazıyor, taşanı üç noktaya iniyor. Kelime kaydırmaya bırakılsaydı
    // uzun adlı satırlar şişip listeyi okunmaz yapardı.
    m_tablo->verticalHeader()->setDefaultSectionSize(SatirYuksekligi);

    if (auto *h = m_tablo->horizontalHeader()) {
        h->setStretchLastSection(false);
        // BAŞLIKLAR SARMALANIYOR: "PAZARYERİ DURUMU" ve "ÜRÜN İSMİ
        // (İLAN BAŞLIĞI)" tek satıra sığmıyor ve sığdırmaya
        // çalışıldığında kolonlar pencereyi taşırıyor. Referans ekranda
        // da başlıklar iki üç satıra iniyor.
        h->setDefaultAlignment(
            Qt::Alignment(Qt::AlignCenter | Qt::TextWordWrap));
        h->setMinimumHeight(46);
        // ARTAN YERİ YALNIZ İLAN BAŞLIĞI ALIYOR: kullanıcı satırı
        // adından tanıyor. Geri kalan kolonlar içeriklerine göre
        // ölçülüyor; sabit genişlik verilseydi ölçekleme oranı değişen
        // ekranda yazılar kenardan kesilirdi.
        h->setSectionResizeMode(KolonBaslik, QHeaderView::Stretch);
        for (int k = 0; k < KolonSayisi; ++k) {
            if (k == KolonBaslik) continue;
            h->setSectionResizeMode(k, QHeaderView::ResizeToContents);
        }
        h->setMinimumSectionSize(62);
    }
}

// ─────────────────────────────────────────────────────────────────────
// Kaynaklar: pazaryerleri ve satıcılar
// ─────────────────────────────────────────────────────────────────────

void UnlinkedListingsPage::yenile()
{
    kaynaklariYukle();
}

// kaynaklariYukle, sol kenarı ve sekmeleri dolduran iki adımı yürütür.
//
// İKİ ADIM: önce pazaryeri etiketleri (kenarda yazan ad), sonra ilan
// çekilebilen pazaryerleri ve her birindeki mağazalar.
//
// SATICI BAŞINA BAĞLANTI SORULMUYOR: ekran bunu önce satıcı listesi +
// satıcı başına bir `/connections` çağrısıyla kuruyordu. On satıcıda on
// bir istek ediyordu ve kenar hepsi dönene kadar boş duruyordu. Üstelik
// `/connections` "bu pazaryerinin ilan okuma adaptörü var mı" sorusunu
// cevaplayamıyor; o bilgi Listeleme modülünde.
void UnlinkedListingsPage::kaynaklariYukle()
{
    if (!m_api) return;

    m_api->listPlatforms([this, kendim = QPointer<UnlinkedListingsPage>(this)]
                         (bool ok, QJsonArray platformlar) {
        if (!kendim) return;
        const QJsonArray liste = ok ? platformlar : QJsonArray();

        m_api->listChannelStores([this, kendim, liste]
                                 (bool kOk, QJsonObject veri) {
            if (!kendim) return;
            if (!kOk) {
                kurulumuCiz(liste, {});
                return;
            }

            QHash<QString, QJsonArray> harita;
            const QJsonArray kanallar = veri["channels"].toArray();
            for (const auto &v : kanallar) {
                const QJsonObject k = v.toObject();
                const QString kod = k["channel"].toString();
                if (kod.isEmpty()) continue;
                harita.insert(kod, k["stores"].toArray());
            }
            // FİRMA KİMLİĞİ SUNUCUDAN: isteğe `seller_id` olarak giden
            // kimlik bu, mağaza listesindekiler değil. Ekranın rolü
            // kendi başına bilmesi beklenemez.
            kurulumuCiz(liste, harita, veri["owner_partner_id"].toString());
        });
    });
}

void UnlinkedListingsPage::kurulumuCiz(
    const QJsonArray &platformlar,
    const QHash<QString, QJsonArray> &kanalSaticilari,
    const QString &firmaId)
{
    m_platformAdlari.clear();
    m_kanalSirasi.clear();
    m_magazaSirasi.clear();
    m_magazaAdlari.clear();
    m_magazaKanallari.clear();
    m_firmaId = firmaId;

    // KANAL SIRASI PLATFORM LİSTESİNDEN: QHash sırasızdır ve sekmeler
    // her açılışta başka sırada diziliyordu. Sunucunun verdiği sıra
    // korunuyor.
    for (const auto &v : platformlar) {
        const QJsonObject p = v.toObject();
        const QString kod = p["key"].toString();
        if (kod.isEmpty()) continue;
        m_platformAdlari.insert(kod, p["label"].toString());
        if (kanalSaticilari.contains(kod) && !m_kanalSirasi.contains(kod)) {
            m_kanalSirasi.append(kod);
        }
    }
    // PLATFORM LİSTESİNDE OLMAYAN KANAL DA ÇİZİLİYOR: sunucu yeni bir
    // pazaryeri tanıdığında etiketi gelmese bile mağaza görünüyor.
    // Ekran kanal adına bakmıyor (ADR-0054 §3).
    QStringList artanlar = kanalSaticilari.keys();
    artanlar.sort();
    for (const QString &kod : artanlar) {
        if (!m_kanalSirasi.contains(kod)) m_kanalSirasi.append(kod);
    }

    // TABLO TERS ÇEVRİLİYOR: sunucu "kanal -> mağazalar" veriyor, ekran
    // "mağaza -> kanallar" istiyor.
    //
    // KENAR MAĞAZA, SEKME PAZARYERİ. Önce tersiydi ve yanlıştı:
    // kullanıcının sabit olan şeyi satıcıları, değişen şey o satıcının
    // hangi pazaryerlerinde hesabı olduğu. Pazaryeri kenarda sabit
    // durunca, hesabı olmayan satıcı o kenarın altında boş bir sekme
    // olarak görünüyordu.
    for (const QString &kod : m_kanalSirasi) {
        for (const auto &v : kanalSaticilari.value(kod)) {
            const QJsonObject m = v.toObject();
            const QString id = m["id"].toString();
            if (id.isEmpty()) continue;
            if (!m_magazaKanallari.contains(id)) {
                m_magazaSirasi.append(id);
                m_magazaAdlari.insert(id, m["name"].toString());
            }
            if (!m_magazaKanallari[id].contains(kod)) {
                m_magazaKanallari[id].append(kod);
            }
        }
    }

    // KENAR ADA GÖRE SIRALI: kanal sırasından gelen diziliş, bir
    // mağazanın hangi pazaryerinde önce göründüğüne bağlı olurdu ve
    // yeni bir bağlantı kurulduğunda kenar kendiliğinden karışırdı.
    std::sort(m_magazaSirasi.begin(), m_magazaSirasi.end(),
              [this](const QString &a, const QString &b) {
        const QString adA = m_magazaAdlari.value(a);
        const QString adB = m_magazaAdlari.value(b);
        if (adA != adB) return adA.localeAwareCompare(adB) < 0;
        return a < b;
    });

    if (!m_magazaKanallari.contains(m_magazaId)) {
        m_magazaId = m_magazaSirasi.isEmpty() ? QString()
                                              : m_magazaSirasi.first();
    }
    m_magazaAdi = m_magazaAdlari.value(m_magazaId);

    saticilariCiz();
    kanallariCiz();
}

// saticilariCiz, SOL KENARI çizer: satıcı mağazaları.
void UnlinkedListingsPage::saticilariCiz()
{
    m_saticiDugmeleri.clear();
    delete m_saticiGrubu;
    m_saticiGrubu = new QButtonGroup(this);
    m_saticiGrubu->setExclusive(true);
    while (QLayoutItem *oge = m_kenarGovde->takeAt(0)) {
        if (QWidget *w = oge->widget()) w->deleteLater();
        delete oge;
    }

    if (m_magazaSirasi.isEmpty()) {
        auto *bos = new QLabel(QString::fromUtf8(
            "Doğrulanmış pazaryeri bağlantısı olan satıcı yok."));
        bos->setObjectName("kenarBos");
        bos->setWordWrap(true);
        m_kenarGovde->addWidget(bos);
        return;
    }

    for (const QString &id : m_magazaSirasi) {
        const QString ad = m_magazaAdlari.value(id, id);

        auto *b = new QPushButton(ad);
        b->setObjectName("kanalBtn");
        b->setCheckable(true);
        b->setChecked(id == m_magazaId);
        b->setCursor(Qt::PointingHandCursor);
        b->setFocusPolicy(Qt::NoFocus);
        b->setMinimumHeight(38);
        b->setSizePolicy(QSizePolicy::Preferred, QSizePolicy::Fixed);
        b->setAccessibleName(ad);
        b->setToolTip(ad);

        connect(b, &QPushButton::clicked, this,
                [this, id] { saticiSec(id); });

        m_saticiGrubu->addButton(b);
        m_saticiDugmeleri.append(b);
        m_kenarGovde->addWidget(b);
    }
}

// kanallariCiz, ÜST SEKMELERİ çizer: seçili satıcının pazaryerleri.
void UnlinkedListingsPage::kanallariCiz()
{
    for (QAbstractButton *b : m_kanalSekmeleri) {
        m_sekmeSerit->removeWidget(b);
        b->deleteLater();
    }
    m_kanalSekmeleri.clear();
    delete m_kanalGrubu;
    m_kanalGrubu = new QButtonGroup(this);
    m_kanalGrubu->setExclusive(true);

    const QStringList kanallar = m_magazaKanallari.value(m_magazaId);

    // SEÇİLİ PAZARYERİ KORUNUYOR: satıcı değiştirildiğinde aynı
    // pazaryerinde onun da hesabı varsa sekme kaymıyor ve kullanıcı
    // "aynı pazaryerinde öteki satıcı ne satıyor" sorusunu tek
    // tıklamayla soruyor.
    if (!kanallar.contains(m_kanal)) {
        m_kanal = kanallar.isEmpty() ? QString() : kanallar.first();

        // PAZARYERİ DEĞİŞTİ, KOVA SEÇİMİ DÜŞÜYOR: her pazaryerinin
        // kendi kovaları var ve öncekinin kodu ötekinde yok.
        m_secim.clear();
        gruplariTemizle();
        sebepleriTemizle();
    }

    int sira = 0;
    for (const QString &kod : kanallar) {
        const QString ad = m_platformAdlari.value(kod, kod);

        auto *b = new QPushButton(ad);
        b->setObjectName("saticiSekme");
        b->setCheckable(true);
        b->setChecked(kod == m_kanal);
        b->setCursor(Qt::PointingHandCursor);
        b->setFocusPolicy(Qt::NoFocus);
        b->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
        b->setAccessibleName(ad);
        connect(b, &QPushButton::clicked, this,
                [this, kod] { pazaryeriSec(kod); });

        m_kanalGrubu->addButton(b);
        m_kanalSekmeleri.append(b);
        // ESNEK BOŞLUK EN SONDA DURUYOR: sekmeler onun ÖNÜNE
        // ekleniyor, yoksa sekmeler sağa yapışıyordu.
        m_sekmeSerit->insertWidget(sira++, b);
    }

    baslikTazele();
    // MENŞE FİRMAYA DÖNÜYOR: pazaryeri/satıcı değişince segment "Firma
    // Ürünleri"ne dönüyor; sayfa her girişte önce firma ürünleriyle
    // açılıyor.
    m_origin = QStringLiteral("firma");
    if (m_segFirma) m_segFirma->setChecked(true);
    yuklemeDurumunuGoster();
    m_offset = 0;
    ilanlariYukle();
    canliTazele();
}

// saticiSec, kenardan bir satıcı seçer.
void UnlinkedListingsPage::saticiSec(const QString &sellerId)
{
    if (sellerId.isEmpty() || sellerId == m_magazaId) return;
    if (!m_magazaKanallari.contains(sellerId)) return;

    m_magazaId = sellerId;
    m_magazaAdi = m_magazaAdlari.value(sellerId, sellerId);

    for (int i = 0; i < m_saticiDugmeleri.size()
                 && i < m_magazaSirasi.size(); ++i) {
        m_saticiDugmeleri[i]->setChecked(m_magazaSirasi[i] == sellerId);
    }

    // SEKMELER YENİDEN ÇİZİLİYOR: her satıcının pazaryeri kümesi
    // başka. kanallariCiz listeyi de yeniliyor.
    kanallariCiz();
}

// pazaryeriSec, üst sekmeden bir pazaryeri seçer.
void UnlinkedListingsPage::pazaryeriSec(const QString &kanal)
{
    if (kanal.isEmpty() || kanal == m_kanal) return;
    const QStringList kanallar = m_magazaKanallari.value(m_magazaId);
    if (!kanallar.contains(kanal)) return;

    m_kanal = kanal;

    // KOVA SEÇİMİ PAZARYERİ DEĞİŞİNCE SIFIRLANIYOR: her pazaryerinin
    // kendi kovaları var ve öncekinin kodu ötekinde yok.
    m_secim.clear();
    gruplariTemizle();
    sebepleriTemizle();

    for (int i = 0; i < m_kanalSekmeleri.size() && i < kanallar.size(); ++i) {
        m_kanalSekmeleri[i]->setChecked(kanallar[i] == kanal);
    }

    baslikTazele();
    // MENŞE FİRMAYA DÖNÜYOR: pazaryeri/satıcı değişince segment "Firma
    // Ürünleri"ne dönüyor; sayfa her girişte önce firma ürünleriyle
    // açılıyor.
    m_origin = QStringLiteral("firma");
    if (m_segFirma) m_segFirma->setChecked(true);
    yuklemeDurumunuGoster();
    m_offset = 0;
    ilanlariYukle();
    canliTazele();
}

void UnlinkedListingsPage::baslikTazele()
{
    if (!m_baslik) return;
    const QString kanalAd = m_platformAdlari.value(m_kanal, m_kanal);
    if (m_magazaAdi.isEmpty() || kanalAd.isEmpty()) {
        m_baslik->setText(QString::fromUtf8("Satıcı / Pazaryeri Ürünleri"));
        return;
    }
    m_baslik->setText(QString::fromUtf8("%1 · %2").arg(m_magazaAdi, kanalAd));
}

// ─────────────────────────────────────────────────────────────────────
// Kova rozetleri — tamamı sunucudan
// ─────────────────────────────────────────────────────────────────────

void UnlinkedListingsPage::gruplariTemizle()
{
    // SEBEP DÜĞMESİ ÖNCE KURTARILIYOR: alt rozet şeridinin içinde
    // duruyor ve şerit silinirken onunla birlikte silinirdi. Menüsünü
    // ve işaretli sebepleri taşıyan tek pencere o.
    if (m_sebepBtn && m_sebepBtn->parentWidget() != this) {
        m_sebepBtn->setParent(this);
        m_sebepBtn->hide();
    }

    m_rozetler.clear();
    m_filtreImzasi.clear();
    for (const GrupKabi &g : m_gruplar) {
        if (g.kap) g.kap->deleteLater();
    }
    m_gruplar.clear();

    for (QHBoxLayout *serit : {m_ustSerit, m_kutuSerit}) {
        if (!serit) continue;
        while (QLayoutItem *oge = serit->takeAt(0)) {
            if (QWidget *w = oge->widget()) w->deleteLater();
            delete oge;
        }
    }
}

void UnlinkedListingsPage::gruplariCiz(const QJsonArray &gruplar)
{
    // YAPI AYNIYSA ROZETLER YENİDEN KURULMUYOR, yalnız sayılar
    // tazeleniyor. İki sebebi bir arada:
    //   1. tıklanan rozet kendi sinyalinin içinde silinmiyor;
    //   2. süzme sırasında şerit yerinden oynamıyor.
    QString imza;
    for (const auto &gv : gruplar) {
        const QJsonObject g = gv.toObject();
        imza += g["key"].toString() + '|' + g["label"].toString() + '|'
              + g["hint"].toString() + '{';
        for (const auto &iv : g["items"].toArray()) {
            const QJsonObject i = iv.toObject();
            imza += i["code"].toString() + ':' + i["label"].toString()
                  + ':' + i["tone"].toString() + '(';
            for (const auto &cv : i["children"].toArray()) {
                const QJsonObject c = cv.toObject();
                imza += c["code"].toString() + ':' + c["label"].toString()
                      + ':' + c["tone"].toString() + ',';
            }
            imza += ')';
        }
        imza += '}';
    }

    if (imza == m_filtreImzasi) {
        // YALNIZ SAYILAR TAZELENİYOR.
        //
        // ROZET SIRAYLA DEĞİL GRUP + KOD İLE BULUNUYOR.
        //
        // Yaşanmış hata: iki döngünün sırası birbirini tutmuyordu.
        // Kurulum önce BÜTÜN üst rozetleri, sonra BÜTÜN alt rozetleri
        // ekliyor (alt rozetler ayrı bir şeride iniyor); tazeleme ise
        // her üst rozetin hemen ardından onun çocuklarını dolaşıyordu.
        // Trendyol'da kurulum [Aktif, Onay Sürecindeki, Pasif, Onay
        // Bekleyenler, …] diziyor, tazeleme [Aktif, Onay Sürecindeki,
        // Onay Bekleyenler, …] okuyordu: üçüncü sıradaki PASİF
        // ÜRÜNLER düğmesinin üstüne "Onay Bekleyenler 2" yazılıyordu.
        // Pasif kovası ekrandan siliniyor, yerine çocuğu geçiyordu.
        //
        // İlk çizimde yapı sıfırdan kurulduğu için doğru görünüyor,
        // bozulma ancak ikinci yüklemede — satıcı sekmesi
        // değiştirildiğinde ya da liste yenilendiğinde — çıkıyordu.
        // Sırayı iki yerde ayrı ayrı doğru tutmak yerine eşleme
        // anahtar üzerinden yapılıyor; sıra artık kimseyi ilgilendirmiyor.
        QHash<QString, QAbstractButton *> dugmeler;
        for (const FiltreRozeti &r : m_rozetler) {
            if (!r.dugme) continue;
            dugmeler.insert(r.grup + '\n' + r.kod, r.dugme);
        }

        auto yaz = [&dugmeler](const QString &grup, const QJsonObject &oge) {
            QAbstractButton *b = dugmeler.value(
                grup + '\n' + oge["code"].toString());
            if (!b) return;
            b->setText(QString::fromUtf8("%1  %2")
                           .arg(oge["label"].toString())
                           .arg(oge["count"].toInt()));
        };

        for (const auto &gv : gruplar) {
            const QJsonObject g = gv.toObject();
            const QString grup = g["key"].toString();
            for (const auto &iv : g["items"].toArray()) {
                const QJsonObject i = iv.toObject();
                yaz(grup, i);
                for (const auto &cv : i["children"].toArray()) {
                    yaz(grup, cv.toObject());
                }
            }
        }
        rozetDurumunuTazele();
        return;
    }

    gruplariTemizle();
    m_filtreImzasi = imza;

    // rozetKur, bir kova rozetini kurar. Ton SUNUCUDAN: ekranda renge
    // karar veren bir koşul yok (ADR-0054 §3).
    auto rozetKur = [this](const QJsonObject &oge, const QString &grup,
                           const QString &ebeveyn) {
        auto *b = new QPushButton(QString::fromUtf8("%1  %2")
                                      .arg(oge["label"].toString())
                                      .arg(oge["count"].toInt()));
        b->setObjectName(tonBicimi(oge["tone"].toString()));
        b->setProperty("alt", !ebeveyn.isEmpty());
        b->setCheckable(true);
        b->setCursor(Qt::PointingHandCursor);
        b->setFocusPolicy(Qt::NoFocus);
        b->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
        b->setToolTip(oge["label"].toString());

        const QString kod = oge["code"].toString();
        connect(b, &QPushButton::clicked, this,
                [this, grup, kod] { filtreSec(grup, kod); });

        FiltreRozeti kayit;
        kayit.dugme = b;
        kayit.grup = grup;
        kayit.kod = kod;
        kayit.ebeveyn = ebeveyn;
        kayit.sebepli = oge["has_reasons"].toBool();
        m_rozetler.append(kayit);
        return b;
    };

    for (const auto &gv : gruplar) {
        const QJsonObject g = gv.toObject();
        const QString anahtar = g["key"].toString();
        if (anahtar.isEmpty()) continue;
        const QString etiket = g["label"].toString();
        const QString ipucu = g["hint"].toString();

        auto *kap = new QWidget;
        auto *kapLay = new QVBoxLayout(kap);
        kapLay->setSpacing(8);

        GrupKabi kayit;
        kayit.anahtar = anahtar;
        kayit.kap = kap;

        // ETİKET BOŞSA ÇERÇEVE YOK: Hepsiburada'nın üst sırası böyle,
        // rozetler doğrudan sayaçların yanında duruyor.
        if (etiket.trimmed().isEmpty()) {
            kapLay->setContentsMargins(0, 0, 0, 0);
        } else {
            kap->setObjectName("grupKutu");
            kap->setAttribute(Qt::WA_StyledBackground, true);
            kapLay->setContentsMargins(12, 9, 12, 10);

            auto *basSerit = new QHBoxLayout;
            basSerit->setSpacing(6);
            auto *bas = new QLabel(etiket);
            bas->setObjectName("grupBaslik");
            basSerit->addWidget(bas);

            // ⓘ YALNIZ AÇIKLAMA VARSA: boş bir balon açan simge
            // kullanıcıyı boşa tıklatıyor.
            if (!ipucu.trimmed().isEmpty()) {
                auto *bilgi = new QPushButton;
                bilgi->setObjectName("bilgiBtn");
                bilgi->setIcon(QIcon(bilgiSimgesi()));
                bilgi->setIconSize(QSize(BilgiSimgeBoyut, BilgiSimgeBoyut));
                bilgi->setFixedSize(20, 20);
                bilgi->setCursor(Qt::PointingHandCursor);
                bilgi->setFocusPolicy(Qt::NoFocus);
                bilgi->setToolTip(ipucu);
                connect(bilgi, &QPushButton::clicked, this,
                        [this, bilgi, etiket, ipucu] {
                    bilgiyiAc(bilgi, etiket, ipucu);
                });
                basSerit->addWidget(bilgi);
                kayit.bilgi = bilgi;
            }
            basSerit->addStretch(1);
            kapLay->addLayout(basSerit);
        }

        // ── Üst seviye rozetler ──
        AkisDuzeni *ustAkis = nullptr;
        QWidget *ustKap = akisKabi(&ustAkis);
        for (const auto &iv : g["items"].toArray()) {
            const QJsonObject oge = iv.toObject();
            if (oge["code"].toString().isEmpty()) continue;
            ustAkis->addWidget(rozetKur(oge, anahtar, QString()));
            // Alt rozetler aşağıdaki şeride iniyor; sıra korunuyor ki
            // sayıları tazelemek aynı sırayı dolaşabilsin.
        }
        kapLay->addWidget(ustKap);

        // ── Alt rozetler ──
        //
        // ALT ROZET ÜST ROZET SEÇİLMEDEN GÖRÜNMÜYOR: sekiz kovanın
        // altındaki bütün kırılımlar birden açılsaydı şerit ekranı
        // yerdi.
        AkisDuzeni *altAkis = nullptr;
        QWidget *altKap = akisKabi(&altAkis);
        bool altVar = false;
        for (const auto &iv : g["items"].toArray()) {
            const QJsonObject oge = iv.toObject();
            const QString ustKod = oge["code"].toString();
            if (ustKod.isEmpty()) continue;
            for (const auto &cv : oge["children"].toArray()) {
                const QJsonObject cocuk = cv.toObject();
                if (cocuk["code"].toString().isEmpty()) continue;
                QPushButton *b = rozetKur(cocuk, anahtar, ustKod);
                b->hide();
                altAkis->addWidget(b);
                altVar = true;
            }
        }
        // SEBEP SÜZGECİ ALT ROZETLERİN YANINDA.
        //
        // Hangi kovaya ait olduğu ancak böyle anlaşılıyor: kullanıcı
        // "Kilitliler"e tıklıyor ve nedeni onun hemen yanında
        // buluyor. Ayrı bir satırda dururken hangi kovayı süzdüğü
        // belli değildi.
        //
        // GRUBU SUNUCU SEÇİYOR: `has_reasons` işaretli kovası olan
        // grup hangisiyse düğme oraya takılıyor. Ekranda kova adına
        // bakan koşul yok (ADR-0054 §3).
        //
        // HANGİ ŞERİT: işaretli kova alt kovaysa alt şerit, üst
        // kovaysa üst şerit. Hepsiburada, n11 ve Pazarama'da alt kova
        // yok; işaretli kova üst sırada duruyor ve düğme de onun
        // yanına geliyor.
        //
        // Yaşanmış hata: düğme yalnız alt şeride takılıyordu.
        // Hepsiburada'da alt şerit hiç kurulmadığı için düğme hiçbir
        // düzene girmedi, sayfanın çocuğu olarak (0, 0) noktasında
        // kaldı ve pencerenin sol üst köşesinde, sekmelerin üstünde
        // göründü.
        bool ustteSebepli = false;
        bool altdaSebepli = false;
        for (const auto &iv : g["items"].toArray()) {
            const QJsonObject oge = iv.toObject();
            if (oge["has_reasons"].toBool()) ustteSebepli = true;
            for (const auto &cv : oge["children"].toArray()) {
                if (cv.toObject()["has_reasons"].toBool()) {
                    altdaSebepli = true;
                }
            }
        }
        if (m_sebepBtn && m_sebepBtn->parentWidget() == this) {
            if (altdaSebepli && altVar) {
                altAkis->addWidget(m_sebepBtn);
            } else if (ustteSebepli) {
                ustAkis->addWidget(m_sebepBtn);
            }
        }

        if (altVar) {
            kapLay->addWidget(altKap);
            kayit.altSerit = altKap;
        } else {
            altKap->deleteLater();
        }

        m_gruplar.append(kayit);
        if (etiket.trimmed().isEmpty()) m_ustSerit->addWidget(kap);
        else                            m_kutuSerit->addWidget(kap);
    }

    if (m_kutuSerit->count() > 0) m_kutuSerit->addStretch(1);
    rozetDurumunuTazele();
}

void UnlinkedListingsPage::rozetDurumunuTazele()
{
    for (const FiltreRozeti &r : m_rozetler) {
        if (!r.dugme) continue;
        const QString secili = m_secim.value(r.grup);

        if (r.ebeveyn.isEmpty()) {
            // ÜST ROZET, ÇOCUĞU SEÇİLİYKEN DE İŞARETLİ: yoksa alt
            // rozetler kapanır ve kullanıcı seçtiği kırılımı kaybeder.
            bool cocuguSecili = false;
            for (const FiltreRozeti &c : m_rozetler) {
                if (c.grup == r.grup && c.ebeveyn == r.kod
                    && c.kod == secili) {
                    cocuguSecili = true;
                }
            }
            r.dugme->setChecked(secili == r.kod || cocuguSecili);
        } else {
            bool ebeveynAcik = false;
            for (const FiltreRozeti &u : m_rozetler) {
                if (u.grup == r.grup && u.ebeveyn.isEmpty()
                    && u.kod == r.ebeveyn && u.dugme) {
                    ebeveynAcik = u.dugme->isChecked();
                }
            }
            r.dugme->setVisible(ebeveynAcik);
            r.dugme->setChecked(secili == r.kod);
        }
    }
}

void UnlinkedListingsPage::filtreSec(const QString &grup, const QString &kod)
{
    if (grup.isEmpty()) return;

    // AYNI ROZETE İKİNCİ KEZ BASMAK SEÇİMİ KALDIRIYOR: kullanıcı
    // "hepsi"ne dönmek için ayrı bir rozet aramak zorunda kalmıyor.
    if (m_secim.value(grup) == kod) m_secim.remove(grup);
    else                            m_secim.insert(grup, kod);

    // SEBEP SEÇİMİ KOVA DEĞİŞİNCE SIFIRLANIYOR: bir kovanın sebebi
    // ötekinde yok ve kalan süzgeç listeyi sessizce boşaltırdı.
    sebepleriTemizle();

    m_offset = 0;
    rozetDurumunuTazele();
    yuklemeyiPlanla();
}

QVector<QAbstractButton *> UnlinkedListingsPage::rozetler(
    const QString &grup) const
{
    QVector<QAbstractButton *> liste;
    for (const FiltreRozeti &r : m_rozetler) {
        if (!r.ebeveyn.isEmpty()) continue;
        if (!grup.isEmpty() && r.grup != grup) continue;
        liste.append(r.dugme);
    }
    return liste;
}

QVector<QAbstractButton *> UnlinkedListingsPage::altRozetler(
    const QString &grup) const
{
    QVector<QAbstractButton *> liste;
    for (const FiltreRozeti &r : m_rozetler) {
        if (r.ebeveyn.isEmpty()) continue;
        if (!grup.isEmpty() && r.grup != grup) continue;
        if (r.dugme && !r.dugme->isHidden()) liste.append(r.dugme);
    }
    return liste;
}

QWidget *UnlinkedListingsPage::grupKutusu(const QString &grup) const
{
    for (const GrupKabi &g : m_gruplar) {
        if (g.anahtar == grup) return g.kap;
    }
    return nullptr;
}

QPushButton *UnlinkedListingsPage::grupBilgiDugmesi(const QString &grup) const
{
    for (const GrupKabi &g : m_gruplar) {
        if (g.anahtar == grup) return g.bilgi;
    }
    return nullptr;
}

QList<QPair<QString, QString>> UnlinkedListingsPage::secimListesi() const
{
    // SIRA GRUPLARIN SIRASI: istek dizesi her çağrıda aynı çıksın diye.
    QList<QPair<QString, QString>> liste;
    for (const GrupKabi &g : m_gruplar) {
        const QString kod = m_secim.value(g.anahtar);
        if (!kod.isEmpty()) liste.append({g.anahtar, kod});
    }
    return liste;
}

void UnlinkedListingsPage::yuklemeyiPlanla()
{
    if (m_yukleGecikme) m_yukleGecikme->start();
}

void UnlinkedListingsPage::bilgiyiAc(QWidget *capa, const QString &baslik,
                                     const QString &govde)
{
    if (!capa || govde.trimmed().isEmpty()) return;
    // BALON TEK: her simgeye ayrı pencere açılsaydı ekranda üst üste
    // yığılırlardı.
    if (!m_balon) m_balon = new InfoPopup(this);
    m_balon->goster(capa, baslik, govde);
}

// ─────────────────────────────────────────────────────────────────────
// Liste
// ─────────────────────────────────────────────────────────────────────

// canliTazele, açık mağazanın ilanlarını pazaryerinden CANLI çekmeyi
// başlatır ve çekme bitene kadar durumu izler.
//
// HİBRİT: liste DB'deki son veriyle zaten çizildi (anında); bu
// fonksiyon aynı mağazayı arka planda canlı çekiyor, bitince ekranı
// tazeliyor. Böylece sayılar pazaryeri paneliyle aynı oluyor ama
// açılış kasmıyor.
void UnlinkedListingsPage::canliTazele()
{
    if (!m_api || m_firmaId.isEmpty() || m_magazaId.isEmpty()
        || m_kanal.isEmpty()) {
        return;
    }

    // ÖNCEKİ İZLEME DURUYOR: başka mağazaya geçildiyse eski poll iptal.
    if (m_pollZaman) m_pollZaman->stop();

    m_refreshMagaza = m_magazaId;
    m_refreshKanal = m_kanal;
    m_refreshOncekiZaman = m_sonCekimZaman;
    if (m_guncelleniyorYazi) {
        m_guncelleniyorYazi->setText(QString::fromUtf8("güncelleniyor…"));
        m_guncelleniyorYazi->show();
    }

    m_api->refreshSellerListings(m_firmaId, m_magazaId, m_kanal,
        [this, kendim = QPointer<UnlinkedListingsPage>(this),
         mag = m_magazaId, kan = m_kanal]
        (bool ok, QString status, QString lastRunAt) {
        if (!kendim) return;
        // BAĞLAM DEĞİŞTİYSE YOK SAY: kullanıcı başka mağazaya geçti.
        if (mag != m_magazaId || kan != m_kanal) return;
        if (!ok) { guncellemeyiDurdur(); return; }

        if (status == QLatin1String("skipped")) {
            // SON ÇEKİM TAZE: yeni veri yok, gösterge kapanıyor.
            Q_UNUSED(lastRunAt);
            guncellemeyiDurdur();
            return;
        }
        // started / running → durum sorgusuyla izlemeye başla.
        m_pollSayac = 0;
        if (!m_pollZaman) {
            m_pollZaman = new QTimer(this);
            m_pollZaman->setInterval(3000);
            connect(m_pollZaman, &QTimer::timeout,
                    this, &UnlinkedListingsPage::pollTazele);
        }
        m_pollZaman->start();
    });
}

// pollTazele, canlı çekmenin bitip bitmediğini sorgular.
void UnlinkedListingsPage::pollTazele()
{
    // ZAMAN AŞIMI: ~60 sn (20 tur × 3 sn) sonra vazgeç, göstergeyi kapat.
    if (++m_pollSayac > 20) { guncellemeyiDurdur(); return; }

    // BAĞLAM DEĞİŞTİYSE DUR.
    if (m_refreshMagaza != m_magazaId || m_refreshKanal != m_kanal) {
        guncellemeyiDurdur();
        return;
    }

    m_api->sellerListingsRefreshStatus(m_firmaId, m_magazaId, m_kanal,
        [this, kendim = QPointer<UnlinkedListingsPage>(this),
         mag = m_magazaId, kan = m_kanal]
        (bool ok, bool refreshing, QString lastRunAt) {
        if (!kendim) return;
        if (mag != m_magazaId || kan != m_kanal) return;
        if (!ok) return;   // geçici hata; sonraki turda yine denenir
        if (refreshing) return;   // hâlâ çekiliyor, bekle

        // ÇEKME BİTTİ: yeni veriyi oku, göstergeyi kapat.
        guncellemeyiDurdur();
        if (lastRunAt != m_refreshOncekiZaman) {
            ilanlariYukle();   // DB artık taze
        }
    });
}

// guncellemeyiDurdur, göstergeyi kapatır ve izlemeyi durdurur.
void UnlinkedListingsPage::guncellemeyiDurdur()
{
    if (m_pollZaman) m_pollZaman->stop();
    if (m_guncelleniyorYazi) m_guncelleniyorYazi->hide();
}

// menseSegmentleri, üç segment düğmesini verir (ekran testi için).
QVector<QAbstractButton *> UnlinkedListingsPage::menseSegmentleri() const
{
    QVector<QAbstractButton *> v;
    v << m_segTumu << m_segFirma << m_segDrop;
    return v;
}

// menseSegKur, bir menşe segment düğmesi kurar.
QPushButton *UnlinkedListingsPage::menseSegKur(const QString &etiket,
                                               const QString &kod)
{
    auto *b = new QPushButton(etiket);
    b->setObjectName("menseSeg");
    b->setCheckable(true);
    b->setCursor(Qt::PointingHandCursor);
    b->setFocusPolicy(Qt::NoFocus);
    b->setSizePolicy(QSizePolicy::Maximum, QSizePolicy::Fixed);
    // ETİKET PROPERTY'DE: sayı güncellenince "Firma Ürünleri" adını
    // yeniden kurmak için saklanıyor.
    b->setProperty("etiket", etiket);
    m_menseGrubu->addButton(b);
    connect(b, &QPushButton::clicked, this, [this, kod] { menseSec(kod); });
    return b;
}

// menseSec, bir menşe segmenti seçer ve listeyi o menşeye göre yükler.
void UnlinkedListingsPage::menseSec(const QString &kod)
{
    if (kod == m_origin) return;
    m_origin = kod;
    m_offset = 0;
    ilanlariYukle();
}

// menseSayilariniYaz, üç segmentin yanındaki sayıları yazar.
void UnlinkedListingsPage::menseSayilariniYaz(int tumu, int firma,
                                              int dropshipping)
{
    auto yaz = [](QPushButton *b, int n) {
        if (!b) return;
        b->setText(QString::fromUtf8("%1  %2")
                       .arg(b->property("etiket").toString())
                       .arg(n));
    };
    yaz(m_segTumu, tumu);
    yaz(m_segFirma, firma);
    yaz(m_segDrop, dropshipping);
}

// yuklemeDurumunuGoster, pazaryeri/satıcı değişince eski veriyi anında
// temizler. Yeni sayılar gelene kadar segmentler sayısız ad gösteriyor,
// tablo boş; böylece eski pazaryerinin "7709" sayısı ekranda asılı
// kalmıyor (kullanıcının gördüğü kasma buydu).
void UnlinkedListingsPage::yuklemeDurumunuGoster()
{
    auto sade = [](QPushButton *b) {
        if (b) b->setText(b->property("etiket").toString());
    };
    sade(m_segTumu);
    sade(m_segFirma);
    sade(m_segDrop);
    if (m_tablo) {
        m_tablo->setRowCount(0);
        tabloYuksekligiOturt();
    }
}

void UnlinkedListingsPage::ilanlariYukle()
{
    if (!m_api) return;
    if (m_magazaId.isEmpty() || m_kanal.isEmpty()) {
        m_tablo->setRowCount(0);
        m_tablo->hide();
        m_hata->hide();
        m_bos->setText(QString::fromUtf8(
            "Soldan bir satıcı, üstten bir pazaryeri seçin. Burada yalnız "
            "API bağlantısı doğrulanmış pazaryerleri listeleniyor."));
        m_bos->show();
        return;
    }

    // SELLER_ID FİRMA, TARGET_PARTNER_ID MAĞAZA. İkisi ayrı soru:
    //
    //   seller_id        — kayıt KİMİN DEFTERİNDE (ADR-0036). Gelen
    //                      kutusuna yazılan ilanın bizde karşılığı yok,
    //                      yani "kimin ürünü" sorusunun cevabı da yok;
    //                      satır kurulumun sahibi firmanın defterine
    //                      yazılıyor (ADR-0048 §4).
    //   target_partner_id— ilan HANGİ MAĞAZADA duruyor. Kenardan
    //                      seçilen satıcı bu.
    //
    // Yaşanmış hata: ekran kenardan seçilen satıcıyı `seller_id` olarak
    // gönderiyor, `target_partner_id`'yi boş bırakıyordu. Firmanın
    // kendi sekmesi bütün mağazaların ilanlarını bir arada gösteriyor,
    // öteki satıcıların sekmesi ise bomboş görünüyordu — çünkü hiçbir
    // satır o satıcının defterinde değil.
    //
    // FİRMA KİMLİĞİ GELMEDİYSE İSTEK ATILMIYOR: `seller_id` boş giden
    // sorgu sunucuda sahiplik hatası alıyor (ADR-0036) ve kullanıcı
    // ekranda anlamsız bir hata görüyor.
    if (m_firmaId.isEmpty()) {
        m_tablo->setRowCount(0);
        m_tablo->hide();
        m_hata->hide();
        m_bos->setText(QString::fromUtf8(
            "Firma kaydı bulunamadı. Pazaryerinden çekilen ilanların kimin "
            "defterine yazılacağı bilinmeden liste gösterilemiyor."));
        m_bos->show();
        return;
    }

    // SON İSTEĞİN YANITI KAZANIYOR.
    //
    // Yaşanmış hata: on bin ilanlı bir satıcıdan boş bir satıcıya
    // geçildiğinde, ikinci istek önce dönüyor, birincinin kocaman
    // yanıtı arkadan gelip tabloyu yeniden dolduruyordu. Kullanıcı
    // başka bir satıcıya tıklamış oluyor ama ekranda önceki satıcının
    // ürünlerini görüyordu.
    const int istek = ++m_istekNo;

    m_api->listSellerListings(
        m_firmaId, m_magazaId, m_kanal, secimListesi(), secilenSebepler(),
        m_arama ? m_arama->text().trimmed() : QString(), m_origin,
        m_sayfaBoyu, m_offset,
        [this, istek, kendim = QPointer<UnlinkedListingsPage>(this)]
        (bool ok, QJsonObject veri) {
        if (!kendim) return;
        if (istek != m_istekNo) return;   // geç kalmış yanıt
        if (!ok && veri.isEmpty()) {
            // UÇ YOKSA EKRAN ÇÖKMÜYOR: liste alanı hatayı gösteriyor,
            // kovalar ve seçim yerinde duruyor.
            QJsonObject bos;
            bos["error"] = QString::fromUtf8(
                "İlanlar alınamadı. Pazaryeri bağlantısını kontrol edip "
                "tekrar deneyin.");
            ilanlariCiz(bos);
            return;
        }
        ilanlariCiz(veri);
    });
}

void UnlinkedListingsPage::ilanlariCiz(const QJsonObject &yanit)
{
    // KOVALAR HATA VARKEN DE ÇİZİLİYOR: süzgeç ve satıcı seçimi
    // çalışmaya devam etsin diye. Yalnız liste alanı hatayı gösteriyor.
    gruplariCiz(yanit["filters"].toArray());
    sebepleriCiz(yanit["reasons"].toArray());

    const int bagli = yanit["linked"].toInt();
    const int bagsiz = yanit["unlinked"].toInt();
    m_bagYazi->setText(QString::fromUtf8("%1 bağlı · %2 bağlanmamış")
                           .arg(bagli).arg(bagsiz));

    const QJsonObject sayfa = yanit["page"].toObject();
    m_toplam = sayfa["total"].toInt();
    if (sayfa["limit"].toInt() > 0) m_sayfaBoyu = sayfa["limit"].toInt();
    m_toplamYazi->setText(QString::fromUtf8("%1 ilan").arg(m_toplam));

    // MENŞE SEGMENT SAYILARI SUNUCUDAN: all / firma / dropshipping.
    // Segment seçimi bu üç sayıyı DEĞİŞTİRMİYOR (sunucu süzgeçten önce
    // sayıyor), kullanıcı segmentler arası serbest geçebiliyor. Yanıtta
    // yoksa (hata) Toplam segmentine sayfa toplamı yazılıyor.
    m_sonCekimZaman = yanit["last_run_at"].toString();

    const QJsonObject oc = yanit["origin_counts"].toObject();
    if (!oc.isEmpty()) {
        menseSayilariniYaz(oc["all"].toInt(), oc["firma"].toInt(),
                           oc["dropshipping"].toInt());
    } else {
        menseSayilariniYaz(m_toplam, 0, 0);
    }

    // VARYANT SAYACI YALNIZ GELİRSE: her pazaryeri bu sayıyı vermiyor
    // ve "0 varyantlı" yazmak yanlış bilgi olurdu.
    const QJsonValue varyant = yanit["variant_count"];
    const bool varyantVar = !varyant.isUndefined() && !varyant.isNull()
                            && varyant.toInt() > 0;
    m_varyantYazi->setVisible(varyantVar);
    if (varyantVar) {
        m_varyantYazi->setText(QString::fromUtf8("· %1 varyantlı")
                                   .arg(varyant.toInt()));
    }

    // ── Hata ──
    const QString hata = yanit["error"].toString();
    if (!hata.trimmed().isEmpty()) {
        m_tablo->setRowCount(0);
        m_tablo->hide();
        m_bos->hide();
        // ÖZET ÖNDE, TAMAMI İPUCUNDA: ham JSON kullanıcıya böyle
        // çıkmamalı. Metin ÇEVRİLMİYOR (ADR-0054 §4).
        m_hata->setText(QString::fromUtf8("İlanlar alınamadı: %1")
                            .arg(hataOzeti(hata)));
        m_hata->setToolTip(hata);
        m_hata->show();
        m_sayac->clear();
        m_oncekiBtn->setEnabled(false);
        m_sonrakiBtn->setEnabled(false);
        return;
    }
    m_hata->hide();

    // ── Satırlar ──
    const QJsonArray ilanlar = yanit["listings"].toArray();
    m_tablo->setRowCount(0);

    for (const auto &v : ilanlar) {
        const QJsonObject i = v.toObject();
        const int satir = m_tablo->rowCount();
        m_tablo->insertRow(satir);

        {
            auto *kutu = new GorselKutusu(GorselKenar);
            auto *lay = new QHBoxLayout;
            lay->setContentsMargins(8, 4, 4, 4);
            lay->addWidget(kutu);
            m_tablo->setCellWidget(satir, KolonGorsel, hucreKabi(lay));
            const QString adres = i["image_url"].toString();
            if (!adres.trimmed().isEmpty()) gorseliYukle(adres, kutu);
        }

        m_tablo->setCellWidget(satir, KolonBaslik, baslikHucresi(i));

        m_tablo->setItem(satir, KolonBarkod,
                         kodHucresi(i["barcode"].toString()));
        m_tablo->setItem(satir, KolonStokKodu,
                         kodHucresi(i["stock_code"].toString()));

        // STOK: alan hiç gelmediyse çizgi, sıfır geldiyse sıfır. İkisi
        // aynı şey değil.
        const QJsonValue stok = i["stock"];
        m_tablo->setItem(satir, KolonStok,
            metinHucresi(stok.isUndefined() || stok.isNull()
                             ? QString()
                             : QString::number(stok.toInt()),
                         Qt::AlignRight | Qt::AlignVCenter));

        // FİYAT PARA BİRİMİYLE: sayı tek başına stok sütunundan
        // ayırt edilemiyordu.
        const QString fiyat = i["sale_price"].toString();
        m_tablo->setItem(satir, KolonFiyat,
            metinHucresi(fiyat.trimmed().isEmpty()
                             ? QString()
                             : fiyat + QString::fromUtf8(" ₺"),
                         Qt::AlignRight | Qt::AlignVCenter));

        m_tablo->setCellWidget(satir, KolonAnaUrun, anaUrunHucresi(i));
        m_tablo->setCellWidget(satir, KolonDurum, durumHucresi(i));
        m_tablo->setCellWidget(satir, KolonIslem, islemHucresi(i));
        m_tablo->setCellWidget(satir, KolonPazaryeriIslem,
                               pazaryeriIslemHucresi(i));
    }

    const bool bosMu = ilanlar.isEmpty();
    m_tablo->setVisible(!bosMu);
    m_bos->setVisible(bosMu);
    if (bosMu) {
        m_bos->setText(m_secim.isEmpty()
            ? QString::fromUtf8(
                  "Bu satıcının bu pazaryerinde ilanı görünmüyor.")
            : QString::fromUtf8("Seçili kovada ilan yok."));
    }

    kolonlariOlc();
    // İKİNCİ ÖLÇÜM SIRADAKİ OLAY TURUNDA.
    //
    // Tablo bu çağrının içinde görünür oluyor ve henüz yerleşmemiş
    // durumda; o anda hücrelerin dikdörtgeni sorulamıyor. Yerleşim
    // oturduktan sonra bir kez daha ölçülüyor.
    QTimer::singleShot(0, this, &UnlinkedListingsPage::kolonlariOlc);

    m_sayac->setText(QString::fromUtf8("%1 ilanın %2–%3 arası")
                         .arg(m_toplam)
                         .arg(m_toplam == 0 ? 0 : m_offset + 1)
                         .arg(qMin(m_offset + int(ilanlar.size()), m_toplam)));
    m_oncekiBtn->setEnabled(m_offset > 0);
    m_sonrakiBtn->setEnabled(m_offset + m_sayfaBoyu < m_toplam);
}

void UnlinkedListingsPage::resizeEvent(QResizeEvent *olay)
{
    QWidget::resizeEvent(olay);
    kolonlariOlc();
}

void UnlinkedListingsPage::kolonlariOlc()
{
    if (!m_tablo) return;
    auto *h = m_tablo->horizontalHeader();
    if (!h) return;

    // Yalnız hücre penceresi taşıyan kolonlar; yazı taşıyanları Qt'nin
    // kendi ölçümü doğru yapıyor.
    const int pencereKolonlari[] = {
        KolonGorsel, KolonAnaUrun, KolonDurum,
        KolonIslem, KolonPazaryeriIslem};

    for (int k : pencereKolonlari) {
        int gerek = 0;
        for (int s = 0; s < m_tablo->rowCount(); ++s) {
            QWidget *kap = m_tablo->cellWidget(s, k);
            if (!kap || !kap->layout()) continue;
            // İSTENEN ÖLÇÜ ALINIYOR, EN KÜÇÜK ÖLÇÜ DEĞİL.
            //
            // QLabel ve QPushButton en küçük ölçü olarak yazının
            // KIRPILMIŞ hâline yetecek genişliği veriyor. Ona göre
            // ayarlanan kolonda rozetin yazısı "Ana Ürüne Bağlanmadı"
            // yerine "ıa Ürüne Bağlanma" çıkıyordu.
            gerek = qMax(gerek,
                         qMax(kap->layout()->sizeHint().width(),
                              kap->layout()->minimumSize().width()));
        }
        if (gerek <= 0) continue;

        // BAŞLIK YAZISI DA SIĞMAK ZORUNDA, ama TAMAMI DEĞİL: başlıklar
        // sarmalanıyor ("PAZARYERİ DURUMU" iki satıra iniyor), o yüzden
        // kolonun yalnız EN UZUN KELİMEYİ alması yetiyor.
        //
        // Tamamı ölçülseydi "PAZARYERİ İŞLEMLERİ" gibi bir başlık
        // kolonu yüz altmış piksel şişiriyor ve altı kolon birlikte
        // tabloyu pencereden taşırıyordu.
        int basGerek = 0;
        if (QTableWidgetItem *bas = m_tablo->horizontalHeaderItem(k)) {
            for (const QString &kelime : bas->text().split(' ')) {
                basGerek = qMax(basGerek,
                                h->fontMetrics().horizontalAdvance(kelime));
            }
            basGerek += 26;
        }

        h->setSectionResizeMode(k, QHeaderView::Fixed);
        m_tablo->setColumnWidth(k, qMax(gerek + HucreYanPayi, basGerek));
    }

    tabloyuSigdir();
    tabloYuksekligiOturt();
}

// tabloYuksekligiOturt, tabloyu satırlarının toplamı kadar uzatır.
//
// TABLO DİKEY KAYMIYOR; onun yerine sayfa kayıyor (QScrollArea). Bunun
// için tablonun yüksekliği başlık + görünen satırların toplamı +
// çerçeve olarak sabitleniyor. Hesaplanmazsa tablo varsayılan kısa
// boyunda kalıp kendi iç kaydırma çubuğunu geri getiriyordu.
void UnlinkedListingsPage::tabloYuksekligiOturt()
{
    if (!m_tablo) return;

    int y = 2 * m_tablo->frameWidth();
    if (auto *h = m_tablo->horizontalHeader()) {
        y += h->height();
    }
    for (int s = 0; s < m_tablo->rowCount(); ++s) {
        y += m_tablo->rowHeight(s);
    }
    // YATAY KAYDIRMA ÇUBUĞU GÖRÜNÜRSE payı da ekleniyor; yoksa son
    // satır onun altında yarım kalıyordu.
    if (auto *yk = m_tablo->horizontalScrollBar();
        yk && yk->isVisible()) {
        y += yk->height();
    }
    m_tablo->setFixedHeight(y);
}

// tabloyuSigdir, kolonların toplamını görünen alana oturtur.
//
// KOLONLAR GÖRÜNEN ALANA SIĞMAK ZORUNDA. Sığmadığında tablo yana
// kayıyor ve sağdaki her şey — DURUM, İŞLEMLER, PAZARYERİ İŞLEMLERİ —
// pencerenin dışında kalıyor. Kullanıcı o sütunların var olduğunu bile
// görmüyor; yana kaydırma çubuğu da kolay fark edilmiyor.
//
// DARALMA SIRASI: önce ilan başlığı (en geniş ve kırpılabilir olan),
// yetmezse barkod ve satıcı stok kodu. Hücre penceresi taşıyan
// kolonlar daralmıyor: içlerindeki rozet ve düğmeler sabit ölçülü,
// daraltmak onları kırpmak demek.
// BaslikTabani, ilan başlığı kolonunun inebileceği en dar ölçü.
// Altında ürün adı okunmuyor.
static constexpr int BaslikTabani = 230;

// BaslikEnDar, başlığın SON ÇARE olarak inebileceği ölçü.
//
// Öteki kolonlar tabana dayandığında kalan birkaç pikseli başlıktan
// alıyoruz, çünkü kırpılan tek sütun o: başlık "…" ile bitiyor ve ne
// yazdığı yine anlaşılıyor; kırpılan bir SKU ya da barkod hiçbir işe
// yaramıyor. Bu ölçünün de altına inilmiyor — o noktada pencere
// gerçekten dar ve yana kaydırma kabul ediliyor.
static constexpr int BaslikEnDar = 180;

void UnlinkedListingsPage::tabloyuSigdir()
{
    if (!m_tablo) return;
    auto *h = m_tablo->horizontalHeader();
    if (!h) return;

    const int gorunen = m_tablo->viewport()->width();
    if (gorunen <= 0) return;

    // BÜTÜN KOLONLAR SABİTLENİYOR.
    //
    // İçeriğe göre ölçülen kolon (QHeaderView::ResizeToContents)
    // bizim hesabımızdan SONRA kendini yeniden ölçüyor ve toplamı
    // yeniden taşırıyor. Ölçtüğü genişlik alınıp kolon sabitleniyor;
    // bundan sonra genişlikleri yalnız biz değiştiriyoruz.
    for (int k = 0; k < m_tablo->columnCount(); ++k) {
        if (h->sectionResizeMode(k) == QHeaderView::Fixed) continue;
        const int olculen = m_tablo->columnWidth(k);
        h->setSectionResizeMode(k, QHeaderView::Fixed);
        m_tablo->setColumnWidth(k, olculen);
    }

    // Daralabilen kolonlar ve tabanları.
    // TABANLAR OKUNABİLİRLİK SINIRI.
    //
    // Barkod ve satıcı stok kodu artık yalnız ilk dört karakteri
    // gösteriyor (tam hâli hücreye tıklanınca açılıyor), bu yüzden
    // tabanları eskisinin yarısı: başlığın en uzun kelimesi ("BARKOD",
    // "SATICI") ile dört karakter + "…" sığacak kadar. Altına inildiğinde
    // başlık ortadan kesiliyor. Fiyat tabanının altında iki satıra
    // düşüyor ("150… ₺").
    struct Daralan { int kolon; int taban; };
    const Daralan daralanlar[] = {
        {KolonStokKodu, 92},
        {KolonBarkod, 92},
    };

    // TABAN AYNI ZAMANDA ALT SINIR.
    //
    // İçeriğe göre ölçüm kolonu tabanın ALTINDA bırakabiliyor: kısa
    // bir başlık kelimesi ve dört karakter gördüğünde çok dar bir ölçü
    // yetiyor sanıyor ve başlık "BARKO…" diye kesiliyor. Önce taban
    // zorlanıyor, daraltma ondan sonra.
    for (const Daralan &d : daralanlar) {
        if (m_tablo->columnWidth(d.kolon) < d.taban) {
            m_tablo->setColumnWidth(d.kolon, d.taban);
        }
    }
    // Fiyat ve stok daralmıyor ama ölçüm onları da eziyor.
    if (m_tablo->columnWidth(KolonFiyat) < 96) {
        m_tablo->setColumnWidth(KolonFiyat, 96);
    }
    if (m_tablo->columnWidth(KolonStok) < 70) {
        m_tablo->setColumnWidth(KolonStok, 70);
    }

    // BAŞLIK KOLONU ÖNCE TABANA ÇEKİLİYOR, sonra artan yer ona
    // veriliyor. Esnemeye (QHeaderView::Stretch) bırakılırsa, ölçüm
    // anında öteki kolonlar geniş olduğu için kendisi altmış piksele
    // düşüyor ve bir daha büyümüyordu — ürün adı "360 D Dönet" diye
    // kesiliyordu.
    h->setSectionResizeMode(KolonBaslik, QHeaderView::Fixed);
    m_tablo->setColumnWidth(KolonBaslik, BaslikTabani);

    int otekiler = 0;
    for (int k = 0; k < m_tablo->columnCount(); ++k) {
        if (k == KolonBaslik) continue;
        otekiler += m_tablo->columnWidth(k);
    }

    int baslik = gorunen - otekiler;
    if (baslik >= BaslikTabani) {
        m_tablo->setColumnWidth(KolonBaslik, baslik);
        return;
    }

    // BAŞLIK TABANA DAYANDI: eksiği daralabilen öteki kolonlardan
    // alıyoruz. Hücre penceresi taşıyan kolonlar daralmıyor —
    // içlerindeki rozet ve düğmeler sabit ölçülü, daraltmak onları
    // kırpmak demek.
    int fazla = BaslikTabani - baslik;
    for (const Daralan &d : daralanlar) {
        if (fazla <= 0) break;
        const int simdi = m_tablo->columnWidth(d.kolon);
        const int verilebilir = qMax(0, simdi - d.taban);
        if (verilebilir <= 0) continue;
        const int alinan = qMin(verilebilir, fazla);
        m_tablo->setColumnWidth(d.kolon, simdi - alinan);
        fazla -= alinan;
    }

    otekiler = 0;
    for (int k = 0; k < m_tablo->columnCount(); ++k) {
        if (k == KolonBaslik) continue;
        otekiler += m_tablo->columnWidth(k);
    }
    // Hepsi tabana indiği hâlde sığmıyorsa kalan eksik başlıktan
    // alınıyor; BaslikEnDar'ın da altına inilmiyor ve orada taşmayı
    // kabul ediyoruz. Adsız bir liste işe yaramaz.
    m_tablo->setColumnWidth(KolonBaslik,
                            qMax(BaslikEnDar, gorunen - otekiler));

}

// baslikHucresi, ilan başlığı ve altındaki satışa durdurulma nedeni.
//
// SEBEP AYRI SÜTUN DEĞİL: metin pazaryerinin serbest yazısı ve uzun
// (ADR-0054 §4). Sütun yapıldığında tablonun geri kalanı daralıyordu.
// Başlığın altındaki soluk ikinci satır hem yer kaplamıyor hem de hangi
// ilanın nedeni olduğu belli oluyor.
QWidget *UnlinkedListingsPage::baslikHucresi(const QJsonObject &ilan)
{
    auto *lay = new QVBoxLayout;
    lay->setContentsMargins(10, 6, 10, 6);
    lay->setSpacing(1);

    const QString baslik = ilan["listing_title"].toString();
    const QString sebep = ilan["status_reason"].toString();
    const bool sebepVar = !sebep.trimmed().isEmpty();

    // SEBEP VARSA BAŞLIK TEK SATIR: ikisi birden iki satır alsaydı
    // hücre taşardı ve sebep kesilirdi.
    auto *ad = new KirpilanEtiket(
        baslik.trimmed().isEmpty() ? QString::fromUtf8("—") : baslik,
        sebepVar ? 1 : 2);
    ad->setObjectName("ilanBasligi");
    ad->setToolTip(baslik.trimmed().isEmpty()
        ? QString::fromUtf8("Pazaryerinin kendi başlığı henüz okunmadı.")
        : QString::fromUtf8("Pazaryerinin kendi başlığı:\n%1").arg(baslik));
    lay->addWidget(ad);

    // SEBEP METNİ ÇEVRİLMİYOR: pazaryerinin kendi cümlesi ve kullanıcı
    // panelinde onu görüyor (ADR-0054 §1, §4).
    if (sebepVar) {
        auto *alt = new KirpilanEtiket(sebep, 1);
        alt->setObjectName("sebepSatiri");
        alt->setToolTip(QString::fromUtf8("Satışa durdurulma nedeni:\n%1")
                            .arg(sebep));
        lay->addWidget(alt);
    }

    return hucreKabi(lay);
}

// anaUrunHucresi, ilanın bizdeki ürün karşılığı.
//
// BAĞLANMAMIŞLIK BURADA DEĞİL DURUM SÜTUNUNDA SÖYLENİYOR: bu sütun
// ürünün adını taşıyor, yoksa çizgi.
QWidget *UnlinkedListingsPage::anaUrunHucresi(const QJsonObject &ilan)
{
    auto *lay = new QHBoxLayout;
    lay->setContentsMargins(10, 6, 10, 6);
    lay->setSpacing(8);

    const QString urunId = ilan["product_id"].toString();
    if (urunId.trimmed().isEmpty()) {
        auto *yazi = new QLabel(QString::fromUtf8("—"));
        yazi->setObjectName("solukYazi");
        lay->addWidget(yazi);
    } else {
        const QString ad = ilan["product_title"].toString();
        auto *yazi = new KirpilanEtiket(
            ad.trimmed().isEmpty() ? QString::fromUtf8("—") : ad, 2);
        yazi->setObjectName("anaUrunAdi");
        yazi->setMinimumWidth(140);
        yazi->setMaximumWidth(240);
        yazi->setToolTip(ad);
        lay->addWidget(yazi);
    }

    return hucreKabi(lay);
}

// durumHucresi, BİZİM durumumuz: ilan bir ana ürüne bağlı mı.
//
// PAZARYERİNİN STATÜSÜ SOLDAKİ SÜTUNDA: bu sütun bizim kaydımızın
// durumunu söylüyor ve ikisi bağımsız (ADR-0054 §1).
QWidget *UnlinkedListingsPage::durumHucresi(const QJsonObject &ilan)
{
    auto *lay = new QHBoxLayout;
    lay->setContentsMargins(8, 4, 8, 4);

    const bool bagli = !ilan["product_id"].toString().trimmed().isEmpty();
    lay->addWidget(rozetEtiketi(
        bagli ? QString::fromUtf8("Ana Ürüne Bağlandı")
              : QString::fromUtf8("Ana Ürüne Bağlanmadı"),
        bagli ? "bagliRozet" : "bagsizRozet",
        bagli ? QString::fromUtf8(
                    "Bu ilana stok ve fiyat güncellemesi gidiyor.")
              : QString::fromUtf8(
                    "Bu ilanın bizde karşılığı yok. Bağ kurulana kadar "
                    "ilana stok ve fiyat güncellemesi gitmiyor.")),
                   0, Qt::AlignCenter);

    return hucreKabi(lay);
}

// islemHucresi, BİZİM işimiz: bağlılık durumuna göre tek düğme.
QWidget *UnlinkedListingsPage::islemHucresi(const QJsonObject &ilan)
{
    auto *lay = new QHBoxLayout;
    lay->setContentsMargins(10, 4, 10, 4);
    lay->setSpacing(6);

    const QString pubId = ilan["id"].toString();
    const QString urunAdi = ilan["product_title"].toString();

    if (ilan["product_id"].toString().trimmed().isEmpty()) {
        const QString kanal = m_kanal;
        const QString barkod = ilan["barcode"].toString();
        auto *btn = kucukDugme(QString::fromUtf8("Bağla"), "baglaBtn");
        connect(btn, &QPushButton::clicked, this,
                [this, pubId, kanal, barkod] { bagla(pubId, kanal, barkod); });
        lay->addWidget(btn);
    } else {
        // BAĞLANTIYI KALDIR İLANI SİLMİYOR: pazaryerindeki ilan yerinde
        // duruyor, yalnız yanlış ürüne kurulmuş bağ kalkıyor.
        auto *btn = kucukDugme(QString::fromUtf8("Bağlantıyı Kaldır"),
                               "ikincilBtn");
        connect(btn, &QPushButton::clicked, this, [this, pubId, urunAdi] {
            bagiKaldir(pubId, urunAdi);
        });
        lay->addWidget(btn);
    }

    return hucreKabi(lay);
}

// pazaryeriIslemHucresi, izin matrisinden çizilen İşlemler menüsü.
//
// EKRANDA PAZARYERİ ADINA BAKAN KOŞUL YOK (ADR-0054 §3): hangi işin
// açık olduğunu sunucu söylüyor. Beşinci pazaryeri eklendiğinde bu
// fonksiyon değişmiyor.
//
// MENÜ SATIR KURULURKEN DOLDURULUYOR, tıklanınca değil: tıklamada
// kurulsaydı satırın ne sunduğu ancak tıklandıktan sonra bilinirdi.
QWidget *UnlinkedListingsPage::pazaryeriIslemHucresi(const QJsonObject &ilan)
{
    auto *lay = new QHBoxLayout;
    lay->setContentsMargins(10, 4, 10, 4);

    auto *btn = kucukDugme(QString::fromUtf8("İşlemler"), "pzIslemBtn");
    auto *menu = new QMenu(btn);
    // MENÜ PENCERESİ SAYDAM VE ÇERÇEVESİZ: biçimdeki yuvarlak köşe
    // yalnız menünün ÇİZİMİNİ yuvarlatıyor; pencere kare kaldığı için
    // köşelerde gri üçgenler görünüyordu.
    menu->setWindowFlag(Qt::FramelessWindowHint, true);
    menu->setWindowFlag(Qt::NoDropShadowWindowHint, true);
    menu->setAttribute(Qt::WA_TranslucentBackground, true);

    const QString pubId = ilan["id"].toString();

    for (const auto &a : ilan["allowed_actions"].toArray()) {
        const QString is = a.toString();
        if (is.trimmed().isEmpty()) continue;
        QAction *eylem = menu->addAction(islemEtiketi(is));
        connect(eylem, &QAction::triggered, this, [this, pubId, is] {
            emit ilanIslemiIstendi(pubId, is);
        });
    }

    // KAPALI İŞ DE GÖRÜNÜYOR, pasif ve SEBEBİYLE. Gizlenirse kullanıcı
    // o işin var olduğunu hiç bilmiyor ve neden yapamadığını soramıyor.
    for (const auto &b : ilan["blocked_actions"].toArray()) {
        const QJsonObject o = b.toObject();
        const QString is = o["action"].toString();
        if (is.trimmed().isEmpty()) continue;
        QAction *eylem = menu->addAction(islemEtiketi(is));
        eylem->setEnabled(false);
        const QString sebep = o["reason"].toString();
        eylem->setToolTip(sebep.trimmed().isEmpty()
            ? QString::fromUtf8("Pazaryeri bu durumda bu işi kabul etmiyor.")
            : sebep);
    }

    // ── MENŞE: FİRMA / DROPSHIPPING ELLE TANIMLAMA ──
    //
    // HER ZAMAN VAR — bütün satıcılar, bütün pazaryerleri, bütün
    // statüler. Menşe normalde satıcı kodu ve barkoddaki önek/sonek
    // kuralından türüyor ama o kural her ilanı doğru ayıramıyor
    // (YCP-YT gibi). Kullanıcı buradan elle düzeltiyor. Pazaryeri
    // işlemlerinden AYRI ve en altta: bu bizim defterimize yazılan bir
    // karar, pazaryerine hiçbir istek gitmiyor.
    if (!menu->isEmpty()) menu->addSeparator();

    const QString mevcutMense = ilan["origin"].toString();
    const QString barkod = ilan["barcode"].toString();
    const QString stokKodu = ilan["merchant_sku"].toString();

    const struct {
        QString etiket;
        QString kod;
    } menseler[] = {
        {QString::fromUtf8("Firma Ürünü Olarak Tanımla"), "firma"},
        {QString::fromUtf8("Dropshipping Ürünü Olarak Tanımla"),
         "dropshipping"},
    };
    for (const auto &m : menseler) {
        QAction *eylem = menu->addAction(m.etiket);
        eylem->setCheckable(true);
        if (mevcutMense == m.kod) {
            // ZATEN O MENŞE: işaretli ve pasif. Tekrar tıklamanın anlamı
            // yok ama kullanıcı mevcut durumu menüde görüyor.
            eylem->setChecked(true);
            eylem->setEnabled(false);
            continue;
        }
        const QString kod = m.kod;
        connect(eylem, &QAction::triggered, this,
                [this, barkod, stokKodu, kod] {
            menseAta(barkod, stokKodu, kod);
        });
    }

    btn->setMenu(menu);
    lay->addWidget(btn);
    return hucreKabi(lay);
}

// menseAta, bir ilanın menşesini elle tanımlar ve listeyi tazeler.
//
// KODLARLA GİDİYOR: satır kimliği değil (kanal, barkod, stok kodu).
// Başarınca liste yeniden yükleniyor — segment sayıları ve kovalar yeni
// menşeye göre güncelleniyor.
void UnlinkedListingsPage::menseAta(const QString &barkod,
                                    const QString &stokKodu,
                                    const QString &kod)
{
    if (!m_api || m_firmaId.isEmpty() || m_kanal.isEmpty()) return;

    m_api->setSellerListingOrigin(
        m_firmaId, m_kanal, barkod, stokKodu, kod,
        [this, kendim = QPointer<UnlinkedListingsPage>(this)]
        (bool ok, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Menşe tanımlanamadı"),
                        hata.isEmpty()
                            ? QString::fromUtf8(
                                  "İşlem tamamlanamadı. Tekrar deneyin.")
                            : hata);
            return;
        }
        // LİSTE TAZELENİYOR: kovalar ve segment sayıları yeni menşeyi
        // yansıtsın.
        ilanlariYukle();
    });
}

// kodHucresineTiklandi, barkod / stok kodu hücresine tıklamayı karşılar.
//
// Yalnız bu iki kolon için iş yapıyor; değer boşsa (düz çizgi) sessizce
// dönüyor. Tam değer hücrenin Qt::UserRole'unda duruyor.
void UnlinkedListingsPage::kodHucresineTiklandi(int satir, int kolon)
{
    if (kolon != KolonBarkod && kolon != KolonStokKodu) return;
    QTableWidgetItem *h = m_tablo ? m_tablo->item(satir, kolon) : nullptr;
    if (!h) return;
    const QString deger = h->data(Qt::UserRole).toString();
    if (deger.trimmed().isEmpty()) return;
    kodKutusuGoster(kolon == KolonBarkod
                        ? QString::fromUtf8("Barkod")
                        : QString::fromUtf8("Satıcı Stok Kodu"),
                    deger);
}

// kodKutusuGoster, bir kodun tam hâlini kopyalanabilir kutuda açar.
//
// SİSTEMİN KENDİ TASARIMI, QT'NİN HAZIR GÖRÜNÜMÜ DEĞİL: beyaz kutu,
// yuvarlatılmış köşeler, mavi birincil düğme — uygulamanın öteki
// kutularıyla (metinKutusu, miktarDuzeltKutusu) aynı dil. Kod tek
// aralıklı yazıyla okunuyor; baştan seçili geliyor, kullanıcı elle de
// seçebiliyor. "Kopyala" panoya alıp yeşil onaya dönüyor
// (dugmeBasariGoster). Kutu KALICI DEĞİL — tıklanınca açılıyor, kapanınca
// siliniyor (WA_DeleteOnClose).
void UnlinkedListingsPage::kodKutusuGoster(const QString &baslik,
                                           const QString &deger)
{
    auto *pencere = new QDialog(this);
    pencere->setWindowTitle(baslik);
    pencere->setMinimumWidth(440);
    pencere->setAttribute(Qt::WA_DeleteOnClose);
    pencere->setStyleSheet(QStringLiteral(R"(
        QDialog { background:#FFFFFF; }
        #kodBaslik { color:#1A2332; font-size:17px; font-weight:800; }
        #kodAlt    { color:#64748B; font-size:12px; }
        QLineEdit#kodKutu {
            background:#F6F8FA; border:1px solid #D8DEE6;
            border-radius:9px; padding:11px 13px;
            color:#1A2332; font-size:15px; font-weight:700;
            letter-spacing:0.5px;
            font-family:'Consolas','Courier New',monospace;
        }
        QLineEdit#kodKutu:focus { border:1px solid #2F6FED; }
        QPushButton#kodKopyala {
            background:#2F6FED; color:#FFFFFF; border:none;
            border-radius:9px; padding:9px 22px;
            font-size:13px; font-weight:700;
        }
        QPushButton#kodKopyala:hover { background:#2a63d4; }
        QPushButton#kodKapat {
            background:#FFFFFF; color:#475569;
            border:1px solid #D8DEE6; border-radius:9px;
            padding:9px 20px; font-size:13px; font-weight:700;
        }
        QPushButton#kodKapat:hover { background:#F3F6FA; }
    )"));

    auto *lay = new QVBoxLayout(pencere);
    lay->setContentsMargins(26, 22, 26, 20);
    lay->setSpacing(12);

    auto *bas = new QLabel(baslik);
    bas->setObjectName("kodBaslik");
    lay->addWidget(bas);

    auto *alt = new QLabel(QString::fromUtf8(
        "Tam kodu seçip kopyalayabilirsin."));
    alt->setObjectName("kodAlt");
    lay->addWidget(alt);

    auto *kutu = new QLineEdit(deger);
    kutu->setObjectName("kodKutu");
    kutu->setReadOnly(true);
    kutu->setCursorPosition(0);
    kutu->selectAll();
    lay->addWidget(kutu);

    auto *bar = new QHBoxLayout;
    bar->addStretch();

    auto *kapat = new QPushButton(QString::fromUtf8("Kapat"));
    kapat->setObjectName("kodKapat");
    kapat->setCursor(Qt::PointingHandCursor);
    connect(kapat, &QPushButton::clicked, pencere, &QDialog::reject);
    bar->addWidget(kapat);

    auto *kopyala = new QPushButton(QString::fromUtf8("Kopyala"));
    kopyala->setObjectName("kodKopyala");
    kopyala->setCursor(Qt::PointingHandCursor);
    kopyala->setDefault(true);
    connect(kopyala, &QPushButton::clicked, pencere, [deger, kopyala, pencere] {
        QApplication::clipboard()->setText(deger);
        // YEŞİL ONAY: uygulamanın öteki düğmelerindeki "Kaydedildi"
        // geri bildirimiyle aynı. Sonraki dokunuşta eski hâline dönüyor.
        dugmeBasariGoster(kopyala, QString::fromUtf8("Kopyalandı"), pencere);
    });
    bar->addWidget(kopyala);

    lay->addLayout(bar);

    kutu->setFocus();
    pencere->show();
}

// ─────────────────────────────────────────────────────────────────────
// Satışa durdurulma nedeni süzgeci
// ─────────────────────────────────────────────────────────────────────

QVector<QCheckBox *> UnlinkedListingsPage::sebepSecenekleri() const
{
    QVector<QCheckBox *> kutular;
    for (const SebepSatiri &s : m_sebepKutulari) kutular.append(s.tik);
    return kutular;
}

QStringList UnlinkedListingsPage::secilenSebepler() const
{
    QStringList secili;
    for (const SebepSatiri &s : m_sebepKutulari) {
        if (s.tik && s.tik->isChecked()) secili << s.deger;
    }
    return secili;
}

void UnlinkedListingsPage::sebepleriTemizle()
{
    if (m_sebepMenu) m_sebepMenu->clear();
    m_sebepKutulari.clear();
    sebepBasliginiTazele();
}

void UnlinkedListingsPage::sebepleriCiz(const QJsonArray &sebepler)
{
    if (!m_sebepMenu) return;

    QStringList gelenDegerler;
    QVector<QJsonObject> gelen;
    for (const auto &v : sebepler) {
        const QJsonObject s = v.toObject();
        const QString kod = s["code"].toString();
        const QString metin = s["label"].toString();
        // SÜZGECE GİDEN DEĞER KOD VARSA KOD: kod kararlı, metin
        // pazaryerinin elinde ve haber verilmeden değişiyor
        // (ADR-0054 §4). Kod yalnız bir pazaryerinde dolu.
        const QString deger = kod.isEmpty() ? metin : kod;
        if (deger.trimmed().isEmpty()) continue;
        gelenDegerler << deger;
        gelen.append(s);
    }

    QStringList mevcut;
    for (const SebepSatiri &s : m_sebepKutulari) mevcut << s.deger;

    // DEĞER LİSTESİ AYNIYSA MENÜ YENİDEN KURULMUYOR, yalnız sayılar
    // tazeleniyor: kullanıcının işareti silinmesin ve menü açıkken
    // tıklamanın altındaki satır yok olmasın.
    if (!mevcut.isEmpty() && mevcut == gelenDegerler) {
        for (int i = 0; i < m_sebepKutulari.size() && i < gelen.size(); ++i) {
            if (m_sebepKutulari[i].sayi) {
                m_sebepKutulari[i].sayi->setText(
                    QString::number(gelen[i]["count"].toInt()));
            }
        }
        sebepBasliginiTazele();
        return;
    }

    const QStringList secili = secilenSebepler();
    m_sebepMenu->clear();
    m_sebepKutulari.clear();

    for (const QJsonObject &s : gelen) {
        const QString kod = s["code"].toString();
        const QString metin = s["label"].toString();
        const QString deger = kod.isEmpty() ? metin : kod;

        QString ipucu = metin.trimmed().isEmpty() ? deger : metin;
        if (!kod.trimmed().isEmpty()) {
            ipucu += QString::fromUtf8("\nPazaryerinin kodu: %1").arg(kod);
        }

        auto *satir = new QWidget;
        auto *lay = new QHBoxLayout(satir);
        lay->setContentsMargins(10, 3, 12, 3);
        lay->setSpacing(10);

        // ONAY KUTUSU KENDİ ÇİZDİĞİ KUTU: Qt'nin kutusu işaretini bir
        // görsel dosyasından alıyor ve dosya verilmeyince içi dolu mavi
        // bir kare çıkıyor (tikkutusu.h).
        auto *tik = new TikKutusu(20);
        tik->setChecked(secili.contains(deger));
        tik->setToolTip(ipucu);
        lay->addWidget(tik);

        // UZUN SEBEP KIRPILIYOR: pazaryerinin cümlesi bir satıra
        // sığmıyor ve menüyü ekranın dışına taşırıyordu.
        auto *ad = new KirpilanEtiket(
            metin.trimmed().isEmpty() ? deger : metin, 1);
        ad->setObjectName("sebepAdi");
        ad->setMinimumWidth(220);
        ad->setMaximumWidth(380);
        ad->setToolTip(ipucu);
        lay->addWidget(ad, 1);

        auto *sayi = new QLabel(QString::number(s["count"].toInt()));
        sayi->setObjectName("sebepSayisi");
        sayi->setToolTip(ipucu);
        lay->addWidget(sayi);

        // QWidgetAction KULLANILIYOR, SIRADAN QAction DEĞİL: sıradan
        // bir eylem tıklanınca menü kapanıyor ve ikinci sebep
        // işaretlenemiyordu. Gerçek bir onay kutusu tıklandığında menü
        // açık kalıyor.
        auto *eylem = new QWidgetAction(m_sebepMenu);
        eylem->setDefaultWidget(satir);
        m_sebepMenu->addAction(eylem);

        connect(tik, &QCheckBox::toggled, this, [this] {
            m_offset = 0;
            sebepBasliginiTazele();
            yuklemeyiPlanla();
        });

        SebepSatiri kayit;
        kayit.tik = tik;
        kayit.sayi = sayi;
        kayit.deger = deger;
        m_sebepKutulari.append(kayit);
    }

    if (!m_sebepKutulari.isEmpty()) {
        m_sebepMenu->addSeparator();
        QAction *temizle = m_sebepMenu->addAction(
            QString::fromUtf8("Hepsini temizle"));
        connect(temizle, &QAction::triggered, this, [this] {
            for (const SebepSatiri &s : m_sebepKutulari) {
                if (s.tik) s.tik->setChecked(false);
            }
        });
    }

    sebepBasliginiTazele();
}

void UnlinkedListingsPage::sebepBasliginiTazele()
{
    if (!m_sebepBtn) return;

    // ÜÇ KOŞUL: düğme bir şeride takılmış olacak, sunucu sebep
    // bildirecek ve seçili kova sebep süzgecinin anlamlı olduğu
    // kovalardan olacak.
    //
    // EKRANDA KOVA ADI YAZILI DEĞİL (ADR-0054 §3): "kilitli kovası
    // seçiliyse" diye bir koşul yok; hangi kovanın sebebi olduğunu
    // sunucu `has_reasons` ile söylüyor. Kova kodları pazaryerine göre
    // değişiyor ve ekranın onları tanıması yasak.
    //
    // ŞERİDE TAKILMAMIŞ DÜĞME HİÇ GÖRÜNMÜYOR. Düğme yalnız sebepli
    // kovanın şeridine takılıyor; takılmadıysa hâlâ sayfanın doğrudan
    // çocuğu ve bir düzenin içinde değil. Gösterilseydi (0, 0)
    // noktasında, pencerenin sol üst köşesinde sekmelerin üstüne
    // binerek çizilirdi — Hepsiburada'da tam olarak bu oldu.
    const bool yerinde = m_sebepBtn->parentWidget() != this;

    bool seciliKovaSebepli = false;
    for (const FiltreRozeti &r : m_rozetler) {
        if (r.sebepli && m_secim.value(r.grup) == r.kod) {
            seciliKovaSebepli = true;
        }
    }

    const bool gorunsun = yerinde && seciliKovaSebepli
                          && !m_sebepKutulari.isEmpty();
    m_sebepBtn->setVisible(gorunsun);
    if (!gorunsun) return;

    const int sayi = secilenSebepler().size();
    m_sebepBtn->setText(sayi == 0
        ? QString::fromUtf8("Satışa Durdurulma Nedeni")
        : QString::fromUtf8("%1 neden seçili").arg(sayi));

    // YAZI DEĞİŞİNCE ÖLÇÜ YENİDEN ALINIYOR.
    //
    // Düğme akış düzeninin içinde ve o düzen öğeleri `sizeHint` ile
    // yerleştiriyor. Düğme gizliyken eklendiği için ilk ölçüsü
    // kuruluş ölçüsünde kalıyordu: görünür olduğunda 100 px'lik
    // varsayılan kutusuyla çiziliyor, 134 px'lik yazı içine
    // sığmıyordu.
    m_sebepBtn->adjustSize();
    if (QWidget *kap = m_sebepBtn->parentWidget()) {
        if (QLayout *duzen = kap->layout()) {
            duzen->invalidate();
            duzen->activate();
        }
        kap->updateGeometry();
    }
    m_sebepBtn->setToolTip(QString::fromUtf8(
        "Pazaryerinin bildirdiği nedenler. Birkaçı birden "
        "işaretlenebilir."));
}

// gorseliYukle, ilan görselini indirip kutuya koyar.
//
// LİSTE ÇİZİMİNİ BEKLETMİYOR: görsel gelince kutu güncelleniyor. Satır
// o arada silinmiş olabilir, o yüzden QPointer ile bakılıyor.
void UnlinkedListingsPage::gorseliYukle(const QString &adres,
                                        GorselKutusu *hedef)
{
    if (!m_gorselAgi) m_gorselAgi = new QNetworkAccessManager(this);

    QNetworkReply *cevap = m_gorselAgi->get(QNetworkRequest(QUrl(adres)));
    connect(cevap, &QNetworkReply::finished, this,
            [cevap, hedef = QPointer<GorselKutusu>(hedef)] {
        cevap->deleteLater();
        if (!hedef) return;
        if (cevap->error() != QNetworkReply::NoError) return;
        QPixmap p;
        if (!p.loadFromData(cevap->readAll())) return;
        // YUVARLATMA PENCERENİN İŞİ: burada yalnız ham görsel
        // veriliyor, köşeleri o çiziyor.
        hedef->gorseliKoy(p);
    });
}

// ─────────────────────────────────────────────────────────────────────
// Bağlama ve bağı kaldırma
// ─────────────────────────────────────────────────────────────────────

void UnlinkedListingsPage::bagiKaldir(const QString &publicationId,
                                      const QString &urunAdi)
{
    if (m_firmaId.isEmpty() || !m_api) return;

    // ONAY SORULUYOR: bağ kalkınca ilana stok ve fiyat güncellemesi
    // gitmiyor ve kullanıcı bunu yanlışlıkla yapabiliyor.
    const bool onay = onayKutusu(
        this, QString::fromUtf8("Bağlantıyı kaldır"),
        QString::fromUtf8("\"%1\" ürünüyle bağ kaldırılsın mı?")
            .arg(urunAdi.trimmed().isEmpty() ? QString::fromUtf8("(adsız)")
                                             : urunAdi),
        QString::fromUtf8(
            "İlan pazaryerinde duruyor, silinmiyor. Bağ kalkınca ilana "
            "stok ve fiyat güncellemesi gitmiyor."),
        QString::fromUtf8("Bağlantıyı kaldır"));
    if (!onay) return;

    m_api->unlinkSellerListing(publicationId, m_firmaId,
        [this, kendim = QPointer<UnlinkedListingsPage>(this)]
        (bool ok, QString hata) {
        if (!kendim) return;
        if (!ok) {
            uyariKutusu(this, QString::fromUtf8("Bağlantı kaldırılamadı"),
                        hata.isEmpty()
                            ? QString::fromUtf8("Bağlantı kaldırılamadı.")
                            : hata);
            return;
        }
        ilanlariYukle();
    });
}

// bagla, ilanı bir ana ürünün varyantına bağlar.
//
// İKİ SEÇİM GEREKİYOR: hangi ürün ve o üründeki hangi varyant. Hedef
// mağaza sorulmuyor — ilan hangi hesabın anahtarıyla çekildiyse o
// mağazada duruyor (ADR-0048) ve sunucu onu gelen kutusu satırından
// okuyor.
void UnlinkedListingsPage::bagla(const QString &publicationId,
                                 const QString &kanal,
                                 const QString &barkod)
{
    if (m_firmaId.isEmpty() || !m_api) return;

    auto *pencere = new QDialog(this);
    pencere->setWindowTitle(QString::fromUtf8("İlanı Ana Ürüne Bağla"));
    pencere->setMinimumWidth(520);
    pencere->setAttribute(Qt::WA_DeleteOnClose);

    auto *lay = new QVBoxLayout(pencere);
    lay->setContentsMargins(22, 20, 22, 18);
    lay->setSpacing(14);

    auto *anlat = new QLabel(QString::fromUtf8(
        "%1 pazaryerindeki %2 barkodlu ilan, seçtiğiniz ürünün "
        "varyantına bağlanacak.\n\nBağ kurulduktan sonra bu ilana stok "
        "ve fiyat güncellemesi gidiyor; pazaryerinde ikinci bir ilan "
        "açılmıyor.")
            .arg(m_platformAdlari.value(kanal, kanal),
                 barkod.isEmpty() ? QString::fromUtf8("(barkodsuz)")
                                  : barkod));
    anlat->setWordWrap(true);
    lay->addWidget(anlat);

    auto *form = new QFormLayout;
    form->setSpacing(10);

    auto *urunKutu = new QComboBox;
    urunKutu->setMinimumWidth(320);
    urunKutu->setView(new QListView);
    form->addRow(QString::fromUtf8("Ana ürün"), urunKutu);

    auto *varyantKutu = new QComboBox;
    varyantKutu->setMinimumWidth(320);
    varyantKutu->setView(new QListView);
    form->addRow(QString::fromUtf8("Varyant"), varyantKutu);

    // SATICI MAĞAZASI SORULMUYOR.
    //
    // İlanın hangi mağazada durduğu gelen kutusu satırında yazılı: ilan
    // hangi hesabın anahtarıyla çekildiyse o mağazada duruyor
    // (ADR-0048) ve istemci bunu sunucudan iyi bilemez. Açılır kutu
    // kullanıcıya başka bir mağaza seçtirebiliyordu ve o seçim sunucuda
    // "satırdakiyle aynı değil" diye geri çevriliyordu — kullanıcıya
    // hiçbir işe yaramayan bir soru sorup sonra hata gösteriyorduk.

    lay->addLayout(form);

    auto *dugmeler = new QDialogButtonBox(
        QDialogButtonBox::Ok | QDialogButtonBox::Cancel, pencere);
    dugmeler->button(QDialogButtonBox::Ok)
        ->setText(QString::fromUtf8("Bağla"));
    dugmeler->button(QDialogButtonBox::Cancel)
        ->setText(QString::fromUtf8("Vazgeç"));
    // VARYANT GELENE KADAR KAPALI: boş seçimle bağlamak sunucudan hata
    // döndürürdü.
    dugmeler->button(QDialogButtonBox::Ok)->setEnabled(false);
    lay->addWidget(dugmeler);

    // ÜRÜN SEÇİLİNCE VARYANTLARI GELİYOR: varyant listesi ürünün
    // kendisinden okunuyor, ayrı bir uç yok.
    connect(urunKutu, &QComboBox::currentIndexChanged, pencere,
            [this, urunKutu, varyantKutu, dugmeler](int) {
        const QString urunID = urunKutu->currentData().toString();
        varyantKutu->clear();
        dugmeler->button(QDialogButtonBox::Ok)->setEnabled(false);
        if (urunID.isEmpty()) return;

        m_api->getCatalogProduct(urunID, m_firmaId,
            [dugmeler, kutu = QPointer<QComboBox>(varyantKutu)]
            (bool ok, QJsonObject urun) {
            if (!kutu || !ok) return;
            for (const auto &v : urun["variants"].toArray()) {
                const QJsonObject o = v.toObject();
                QString ad = o["label"].toString();
                if (ad.trimmed().isEmpty()) {
                    ad = QString::fromUtf8("Varyant %1")
                             .arg(o["position"].toInt());
                }
                if (!o["barcode"].toString().isEmpty()) {
                    ad += QString::fromUtf8("  ·  ") + o["barcode"].toString();
                }
                kutu->addItem(ad, o["id"].toString());
            }
            dugmeler->button(QDialogButtonBox::Ok)
                ->setEnabled(kutu->count() > 0);
        });
    });

    connect(dugmeler, &QDialogButtonBox::rejected, pencere, &QDialog::reject);
    connect(dugmeler, &QDialogButtonBox::accepted, pencere,
            [this, pencere, publicationId, urunKutu, varyantKutu] {
        QJsonObject govde;
        govde["seller_id"] = m_firmaId;
        // ÜRÜN KİMLİĞİ DE GİDİYOR: ilan satırı ürün atfını kendi
        // taşıyor. Sunucu bu kimlikle hem ürünün firmaya ait olduğunu
        // hem varyantın o ürünün varyantı olduğunu doğruluyor
        // (ADR-0055 §2).
        govde["product_id"] = urunKutu->currentData().toString();
        govde["variant_id"] = varyantKutu->currentData().toString();
        // TARGET_PARTNER_ID GÖNDERİLMİYOR: sunucu onu gelen kutusu
        // satırından okuyor. Dolu gönderilseydi satırdakiyle aynı
        // olmak zorundaydı ve farklı bir değer isteği geri çevirirdi.

        m_api->linkCatalogListing(publicationId, govde,
            [this, pencere, kendim = QPointer<UnlinkedListingsPage>(this)]
            (bool ok, QString hata) {
            if (!kendim) return;
            if (!ok) {
                uyariKutusu(pencere, QString::fromUtf8("İlan bağlanamadı"),
                            hata.isEmpty()
                                ? QString::fromUtf8("İlan bağlanamadı.")
                                : hata);
                return;
            }
            pencere->accept();
            // BAĞLANAN SATIR ARTIK BAĞLI GÖRÜNÜYOR: liste yeniden
            // yükleniyor ki kullanıcı işin olduğunu görsün.
            ilanlariYukle();
        });
    });

    // ÜRÜN LİSTESİ AÇILIRKEN ÇEKİLİYOR.
    m_api->listCatalogProducts("?seller_id=" + m_firmaId + "&limit=200",
        [kutu = QPointer<QComboBox>(urunKutu)]
        (bool ok, QJsonObject data) {
        if (!kutu || !ok) return;
        for (const auto &v : data["products"].toArray()) {
            const QJsonObject p = v.toObject();
            kutu->addItem(p["title"].toString(), p["id"].toString());
        }
        // İLK ÜRÜN SEÇİLİ GELİYOR ki varyant listesi dolsun.
        if (kutu->count() > 0) {
            kutu->setCurrentIndex(0);
            emit kutu->currentIndexChanged(0);
        }
    });

    pencere->open();
}
