// ROL:     DRIVING ADAPTER
//          Ana kalem düzeltme sayfası.
//
//          Üstte kategorinin ADI ve TÜRÜ, altta ona bağlı asıl kalemler.
//
//          TÜR kategorinin kendi alanı DEĞİL: tür kalemin alanı. Burada
//          gösterilen "altındakilerin ortak türü" ve değiştirmek hepsini
//          birden değiştirmek demek. Kalemler farklı türlerdeyse kutu
//          "karışık" diyor ve dokunulmadığı sürece kimseye dokunmuyor.
// KALIP:   -

#ifndef ITEMGROUPDETAILPAGE_H
#define ITEMGROUPDETAILPAGE_H

#include <QJsonArray>
#include <QJsonObject>
#include <QWidget>

class ApiClient;
class QComboBox;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;

// ItemGroupDetailPage, bir ana kalemi ve altındaki kalemleri gösterir.
class ItemGroupDetailPage : public QWidget
{
    Q_OBJECT

public:
    explicit ItemGroupDetailPage(ApiClient *api, QWidget *parent = nullptr);

    // ac, sayfayı belirli bir ana kalemle doldurur.
    void ac(const QString &groupId, const QString &sellerId);

    // yenile, açık olan ana kalemi sunucudan yeniden okur.
    void yenile();

signals:
    // kalemAcilsin, alttaki bir asıl kalemin düzeltme sayfası istendiğinde
    // doğar.
    void kalemAcilsin(const QString &itemId, const QString &sellerId);

    // degisti, ana kalem ya da altındaki bir kalem değiştiğinde doğar:
    // listeler kendilerini tazelesin.
    void degisti();

private:
    void araYuzuKur();
    void doldur(const QJsonObject &detay);
    void kaydet();
    void kalemiSil(const QString &itemId, const QString &ad, bool formulVar);

    ApiClient *m_api = nullptr;
    QString    m_groupId;
    QString    m_sellerId;

    QLabel      *m_baslik = nullptr;
    QLineEdit   *m_ad = nullptr;
    QComboBox   *m_tur = nullptr;
    QLabel      *m_toplam = nullptr;
    QLabel      *m_hata = nullptr;
    QTableWidget *m_tablo = nullptr;
    QLabel      *m_bos = nullptr;
    QPushButton *m_kaydetBtn = nullptr;

    // m_yuklenenTur, sunucudan gelen ortak tür. Kullanıcı kutuya
    // dokunmadıysa aynısı geri gönderiliyor; "karışık" durumunda ise BOŞ
    // gidiyor ve kalemlerin türüne hiç dokunulmuyor.
    QString m_yuklenenTur;
};

#endif // ITEMGROUPDETAILPAGE_H
