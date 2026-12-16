// ROL:     DRIVING ADAPTER
//          Kategori ağacındaki DEĞİŞİKLİK ŞERİDİ (ADR-0044 §9).
//
//          Neden şerit: akıllı kaynakta ağaç bizim elimizde değil.
//          Pazaryeri bir kategoriyi silerse ya da adını değiştirirse
//          kullanıcı bunu kendi ürünlerinden öğrenmek zorunda kalmamalı.
//          Şerit "senin şu kadar ürünün oradaydı" diyor; haber tek
//          başına bilgi, etkilenen sayı eyleme çağrı.
//
//          Okunmamış değişiklik yokken şerit HİÇ ÇİZİLMİYOR.
// KALIP:   -

#ifndef CATEGORYCHANGEBANNER_H
#define CATEGORYCHANGEBANNER_H

#include <QJsonObject>
#include <QWidget>

class QLabel;
class QPushButton;
class QVBoxLayout;

// CategoryChangeBanner, görülmemiş ağaç değişikliklerini gösterir.
class CategoryChangeBanner : public QWidget
{
    Q_OBJECT

public:
    explicit CategoryChangeBanner(QWidget *parent = nullptr);

    // degisiklikleriCiz, sunucudan gelen değişiklik listesini çizer.
    //
    // Liste boşsa şerit gizleniyor. AĞ ÇAĞRISINDAN AYRI ve public: ekran
    // testi gerçek yanıtı verip şeridi denetleyebiliyor.
    void degisiklikleriCiz(const QJsonObject &liste);

    // Ekran testinin ölçtüğü parçalar.
    QPushButton *okudumDugmesi() const { return m_okudum; }

signals:
    // okundu, kullanıcı şeridi kapattı. sequence sunucuya gidiyor.
    void okundu(qint64 sequence);

private:
    void araYuzuKur();

    // satirYazisi, bir değişikliği tek satıra çevirir.
    QString satirYazisi(const QJsonObject &degisiklik) const;

    QLabel      *m_baslik = nullptr;
    QWidget     *m_satirKabi = nullptr;
    QVBoxLayout *m_satirLay = nullptr;
    QPushButton *m_okudum = nullptr;

    // m_sonSira, şeritte gösterilen en büyük sıra numarası.
    //
    // KULLANICI GÖRDÜĞÜ KADARINI OKUMUŞ SAYILIYOR: şerit açıkken gelen
    // yeni kayıt okunmuş sayılmıyor.
    qint64 m_sonSira = 0;
};

#endif // CATEGORYCHANGEBANNER_H
