// ROL:     DRIVING ADAPTER
//          Kategori seçme açılır paneli: arama kutusu, seviye seviye
//          gezinme ve geri tuşu (change 19).
// KALIP:   -

#ifndef CATEGORYDROPDOWN_H
#define CATEGORYDROPDOWN_H

#include <QFrame>
#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QString>

class ApiClient;
class QLabel;
class QLineEdit;
class QListWidget;
class QPushButton;
class QTimer;

// CategoryDropdown, kategori kutusunun altında açılan panel.
//
// AÇILIR KUTU DEĞİL, PANEL: yirmi binden fazla kategori var ve hepsi
// tek listeye sığmıyor. Panel ağacın BİR SEVİYESİNİ gösteriyor; alt
// kategorisi olan satırın sağında ok duruyor, tıklanınca içine
// iniliyor ve üstte geri tuşu çıkıyor.
class CategoryDropdown : public QFrame
{
    Q_OBJECT

public:
    explicit CategoryDropdown(ApiClient *api, QWidget *parent = nullptr);

    // ac, paneli verilen kutunun altında açar.
    //
    // marketplace BOŞSA satıcının açık kaynağı geziliyor. Dolu
    // olduğunda O PAZARYERİNİN kendi ağacı: ürün formunda her
    // pazaryerinin kategori kutusu kendi ağacını açıyor.
    void ac(QWidget *çapa, const QString &sellerId, const QString &baslik,
            const QString &marketplace = QString());

    // Test kancaları: sunucusuz testte seviye elle veriliyor.
    void seviyeyiCiz(const QJsonArray &kategoriler);
    QLineEdit   *aramaKutusu() const { return m_arama; }
    QListWidget *liste() const { return m_liste; }
    QPushButton *geriDugmesi() const { return m_geri; }
    QLabel      *baslikYazisi() const { return m_baslik; }
    int          derinlik() const { return m_yol.size(); }

signals:
    // secildi, kullanıcı bir kategoriyi seçtiğinde doğuyor.
    void secildi(const QJsonObject &kategori);

private slots:
    void satiraTiklandi(int satir);
    void geriGit();
    void aramayiCalistir();

private:
    void seviyeyiYukle(const QString &ustKimlik);
    void aramaSonucunuCiz(const QJsonArray &kategoriler);
    void basligiTazele();

    ApiClient *m_api = nullptr;
    QString    m_sellerId;
    QString    m_kaynakAdi;
    QString    m_pazaryeri;

    QLineEdit   *m_arama = nullptr;
    QPushButton *m_geri = nullptr;
    QLabel      *m_baslik = nullptr;
    QListWidget *m_liste = nullptr;
    QTimer      *m_aramaZaman = nullptr;

    // m_yol, içine inilen kategoriler. Geri tuşu buradan çıkarıyor.
    QList<QJsonObject> m_yol;

    // m_satirlar, listedeki satırların kategori kayıtları.
    QList<QJsonObject> m_satirlar;

    bool m_aramaKipi = false;
};

#endif // CATEGORYDROPDOWN_H
