// ROL:     DRIVING ADAPTER
//          "Kategori seç" penceresi: ürün formunun kategori alanını
//          AKILLI KAYNAKTA doldurur.
//
//          Neden açılır kutu değil: akıllı kaynakta yirmi binden fazla
//          kategori var. Açılır kutu bunların tamamını istemek zorunda
//          kalıyor ve kaydırılamaz hâle geliyor. Burada aynı seviye
//          seviye gezinen görünüm kullanılıyor ve arama kaynağa gidiyor.
//
//          ÜST KATEGORİ SEÇİLEMİYOR (ADR-0044 §6): ürün yalnız uç
//          kategoriye bağlanıyor. Seçtirip sonra sunucuda reddetmek
//          yerine pencere baştan söylüyor.
// KALIP:   -

#ifndef CATEGORYPICKERDIALOG_H
#define CATEGORYPICKERDIALOG_H

#include <QDialog>
#include <QJsonObject>

class ApiClient;
class SmartCategoryBrowser;
class QLabel;
class QPushButton;

// CategoryPickerDialog, akıllı kaynaktan uç kategori seçtirir.
class CategoryPickerDialog : public QDialog
{
    Q_OBJECT

public:
    CategoryPickerDialog(ApiClient *api, const QString &sellerId,
                         QWidget *parent = nullptr);

    // Seçilen kategorinin kaydı. Vazgeçildiyse boş.
    QJsonObject secilen() const { return m_secilen; }

    // secimiDene, tabloda işaretli satırı seçmeye çalışır.
    //
    // AĞ ÇAĞRISINDAN AYRI ve public: ekran testi üst kategori işaretleyip
    // uyarının geldiğini ölçebiliyor. Seçim tamamlandıysa true.
    bool secimiDene();

    // Ekran testinin ölçtüğü parçalar.
    SmartCategoryBrowser *gorunum() const { return m_gorunum; }
    QLabel               *uyari() const { return m_uyari; }
    QPushButton          *secDugmesi() const { return m_secBtn; }

private:
    void araYuzuKur();
    void seviyeyiYukle(const QString &ustKimlik);
    void ara(const QString &metin);

    ApiClient *m_api = nullptr;
    QString    m_sellerId;

    // m_bulunulanUst, gezinilen seviyenin üst kimliği. Arama kutusu
    // boşalınca buraya dönülüyor.
    QString m_bulunulanUst;

    QJsonObject m_secilen;

    SmartCategoryBrowser *m_gorunum = nullptr;
    QLabel               *m_uyari = nullptr;
    QPushButton          *m_secBtn = nullptr;
};

#endif // CATEGORYPICKERDIALOG_H
