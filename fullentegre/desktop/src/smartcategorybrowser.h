// ROL:     DRIVING ADAPTER
//          Akıllı kategori kaynağının ağacını SEVİYE SEVİYE gezdiren
//          görünüm (ADR-0044 §5).
//
//          Neden ağaç görünümü değil tablo: akıllı kaynakta yirmi binden
//          fazla kategori var. Ağaç görünümü bütün dalları açılabilir
//          sanıp hepsini istemeye çalışıyor; burada her seferinde tek
//          seviye isteniyor ve nerede olduğun yol şeridinden okunuyor.
//
//          Ekle/düzelt/sil YOK: ağaç pazaryerinden geliyor, bizde
//          değiştirilemiyor.
// KALIP:   -

#ifndef SMARTCATEGORYBROWSER_H
#define SMARTCATEGORYBROWSER_H

#include <QJsonObject>
#include <QString>
#include <QStringList>
#include <QWidget>

class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QHBoxLayout;

// SmartCategoryBrowser, akıllı kaynağın bir seviyesini gösterir.
class SmartCategoryBrowser : public QWidget
{
    Q_OBJECT

public:
    explicit SmartCategoryBrowser(QWidget *parent = nullptr);

    // seviyeyiCiz, sunucudan gelen seviye yanıtını çizer.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi gerçek yanıtı verip
    // tabloyu ve yol şeridini denetleyebiliyor.
    void seviyeyiCiz(const QJsonObject &seviye);

    // aramaSonucuCiz, arama yanıtını çizer. Sonuç yoksa YAZI gösteriliyor,
    // boş tablo gösterilmiyor.
    void aramaSonucuCiz(const QJsonObject &sonuc);

    // hataGoster, kaynağa ulaşılamadığını yazıyla söyler.
    //
    // BOŞ TABLO GÖSTERİLMİYOR: "kategori yok" ile "kategoriler alınamadı"
    // bambaşka iki durum ve ikisi aynı görünürse kullanıcı veri
    // kaybettiğini sanıyor.
    void hataGoster(const QString &mesaj);

    // secilenSatir, tabloda işaretli kategorinin TAM KAYDINI verir;
    // işaretli satır yoksa boş.
    //
    // Satırın kendi JSON'u saklanıyor: kategori seçme penceresi "uç mu,
    // kimliği ne, yolu ne" sorularının hepsini aynı yerden okuyor ve
    // tablo hücrelerinin metnini geri çözmek zorunda kalmıyor.
    QJsonObject secilenSatir() const;

    // Ekran testinin ölçtüğü parçalar.
    QTableWidget *tablo() const { return m_tablo; }
    QLineEdit    *aramaKutusu() const { return m_arama; }
    QPushButton  *araDugmesi() const { return m_araBtn; }
    QPushButton  *geriDugmesi() const { return m_geriBtn; }
    QLabel       *durumYazisi() const { return m_durum; }
    QWidget      *yolSeridi() const { return m_yol; }

signals:
    // seviyeIstendi, başka bir seviyeye geçilmesi istendi.
    // parentExternalID boşsa kök seviye isteniyor.
    void seviyeIstendi(const QString &parentExternalID);

    // aramaIstendi, arama kutusuna yazılan metin kaynağa gidecek.
    // Metin boşsa bulunulan seviyeye dönülüyor.
    void aramaIstendi(const QString &metin);

    // ucSecildi, bir UÇ kategoriye çift tıklandı.
    //
    // Kategoriler sayfası bunu kullanmıyor (orada seçmek diye bir şey
    // yok); kategori seçme penceresi bununla kapanıyor.
    void ucSecildi(const QJsonObject &kategori);

private:
    void araYuzuKur();

    // kolonlariKur, uç seviyede PAZARYERİ EŞLEŞMESİ kolonunu ekler.
    //
    // Kolon ÜST SEVİYELERDE YOK: eşleşme yalnız uç kategoride var
    // (ADR-0044 §6) ve üst seviyede boş bir kolon "eşleşme bulunamadı"
    // izlenimi veriyor.
    void kolonlariKur(bool ucSeviye);

    // satirYaz, bir kategori satırını tabloya yazar.
    void satirYaz(int satir, const QJsonObject &kategori, bool ucSeviye,
                  bool yolGoster);

    // hucreyeOrtala, bir widget'ı hücrenin ortasına yerleştiren kap üretir.
    //
    // DOĞRUDAN setCellWidget YETMİYOR: widget hücreyi baştan sona
    // dolduruyor ve düğme hücre kadar genişliyor. Kap, düğmeyi kendi
    // boyunda tutup ortalıyor.
    static QWidget *hucreyeOrtala(QWidget *ic);

    // eslesmeHucresi, pazaryeri çiplerini yan yana dizen hücreyi kurar.
    static QWidget *eslesmeHucresi(const QJsonObject &kategori);

    // pazaryeriAdi, pazaryeri kodunu ekranda görünen adına çevirir.
    static QString pazaryeriAdi(const QString &kod);

    void yolSeridiniCiz(const QJsonObject &seviye);

    QLabel       *m_altYazi = nullptr;
    QWidget      *m_yol = nullptr;
    QHBoxLayout  *m_yolLay = nullptr;
    QLineEdit    *m_arama = nullptr;
    QPushButton  *m_araBtn = nullptr;
    QPushButton  *m_geriBtn = nullptr;
    QTableWidget *m_tablo = nullptr;
    QLabel       *m_durum = nullptr;

    // m_ustKimlik, geri düğmesinin gideceği seviye. Boşsa köke dönülüyor
    // ve kökteyken düğme pasif.
    QString m_ustKimlik;
};

#endif // SMARTCATEGORYBROWSER_H
