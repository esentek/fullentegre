// ROL:     DRIVING ADAPTER
//          Alan kuralını gösteren açıklama balonu. Ekranın bir
//          parçası; ağ, veritabanı ve iş kuralı bilmiyor.
// KALIP:   -

#ifndef INFOPOPUP_H
#define INFOPOPUP_H

#include <QFrame>
#include <QString>

class QLabel;

// InfoPopup, bir ⓘ simgesine tıklanınca açılan açıklama balonu.
//
// QToolTip DEĞİL. Qt'nin ipucu balonu koyu zeminli, genişliği metne
// göre değişen ve fareyle birlikte kaybolan bir kutu: aynı tabloda
// yan yana duran iki ⓘ iki ayrı boyda kutu açıyordu ve kullanıcı
// yazıyı okumaya fırsat bulamadan kutu kapanıyordu.
//
// GENİŞLİK SABİT, YÜKSEKLİK İÇERİĞE GÖRE: metin uzadığında balon
// yalnız AŞAĞI büyüyor. Böylece hangi alana tıklanırsa tıklansın
// balon aynı yerde aynı genişlikte açılıyor.
class InfoPopup : public QFrame
{
    Q_OBJECT

public:
    // kGenislik, balonun sabit genişliği.
    static constexpr int kGenislik = 380;

    explicit InfoPopup(QWidget *parent = nullptr);

    // goster, balonu çapa pencerenin ALTINA açar.
    //
    // baslik hangi alandan söz edildiğini söylüyor; gövde kuralın
    // kendisi. Başlık boşsa yalnız gövde yazılıyor.
    void goster(QWidget *capa, const QString &baslik, const QString &govde);

    // Test kancaları.
    QLabel *baslikYazisi() const { return m_baslik; }
    QLabel *govdeYazisi() const { return m_govde; }

private:
    QLabel *m_baslik = nullptr;
    QLabel *m_govde = nullptr;
};

#endif // INFOPOPUP_H
