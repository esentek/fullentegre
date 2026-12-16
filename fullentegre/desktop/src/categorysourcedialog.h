// ROL:     DRIVING ADAPTER
//          "Kategori Ayarları" penceresi: ürün kategorilerinin HANGİ
//          KAYNAKTAN geldiğini seçtirir (ADR-0044).
//
//          Neden ayrı pencere: bu bir süzgeç değil, kurulum ayarı. Sayfanın
//          üstüne bir açılır kutu olarak konsa kazara değiştirilir, oysa
//          değişince bütün kategori ağacı başkalaşıyor.
//
//          Seçenekler ve açıklama cümleleri SUNUCUDAN geliyor; bu pencere
//          kendi metin listesini tutmuyor.
// KALIP:   -

#ifndef CATEGORYSOURCEDIALOG_H
#define CATEGORYSOURCEDIALOG_H

#include <QDialog>
#include <QJsonObject>
#include <QList>

class QRadioButton;

// CategorySourceDialog, kategori kaynağını seçtirir.
class CategorySourceDialog : public QDialog
{
    Q_OBJECT

public:
    // ayar, sunucunun /catalog/category-source yanıtı: mode + options.
    CategorySourceDialog(const QJsonObject &ayar, QWidget *parent = nullptr);

    // secilenMod, işaretli seçeneğin kodunu verir ("system" / "smart").
    QString secilenMod() const;

    // acilistakiMod, pencere açıldığında işaretli olan mod.
    QString acilistakiMod() const { return m_acilistaki; }

    // degistiMi, kullanıcının seçimi açılıştakinden farklı mı.
    bool degistiMi() const { return secilenMod() != m_acilistaki; }

private:
    void araYuzuKur(const QJsonObject &ayar);

    QString m_acilistaki;

    // m_secenekler, her seçeneğin düğmesi. Mod kodu düğmenin
    // property'sinde duruyor.
    QList<QRadioButton *> m_secenekler;
};

#endif // CATEGORYSOURCEDIALOG_H
