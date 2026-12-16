// ROL:     DRIVING ADAPTER
//          Ana Kalemler ekranı: kategoriler ve altlarındaki toplamlar.
//
//          ANA KALEM BİR KALEM DEĞİL, kategori: stok kodu, birimi,
//          bakiyesi, hareketi yok. Bu sayfa "bu kategoride toplam ne kadar
//          var" sorusuna cevap veriyor; "elimde hangi kalemler var"
//          sorusunun yeri Asıl Kalemler sayfası.
// KALIP:   -

#ifndef ITEMGROUPPAGE_H
#define ITEMGROUPPAGE_H

#include <QJsonArray>
#include <QStringList>
#include <QWidget>

#include "apiclient.h"

class QComboBox;
class QLabel;
class QLineEdit;
class QPushButton;
class QTableWidget;
class QTimer;

// ItemGroupPage, ana kalem listesi sayfası.
class ItemGroupPage : public QWidget
{
    Q_OBJECT

public:
    explicit ItemGroupPage(ApiClient *api, QWidget *parent = nullptr);

public slots:
    void yenile();

signals:
    // yeniAnaKalemIstendi, "+ Yeni Ana Kalem" düğmesine basıldığında doğar.
    //
    // Ana kalem TEK BAŞINA kaydedilmiyor: kategori adı, sayılan bir şey
    // değil. Düğme kalem formunu açıyor ve kategori ilk asıl kalemle
    // birlikte doğuyor.
    void yeniAnaKalemIstendi(const QString &sellerId);

    // anaKalemAcilsin, bir ana kalemin düzeltme sayfası istendiğinde
    // doğar: satırdaki "Güncelle" ya da çift tıklama.
    void anaKalemAcilsin(const QString &groupId, const QString &sellerId);

private slots:
    void gruplariYukle();

private:
    void araYuzuKur();
    void tabloyuDoldur(const QJsonArray &groups);

    // silmeyiSor, silme onayını alıp isteği gönderir.
    void silmeyiSor(const QString &grupID, const QString &ad, int kalemSayisi);

    ApiClient *m_api = nullptr;

    QJsonArray m_saticilar;
    QString    m_sellerId;

    QComboBox *m_satici = nullptr;
    // m_tur, BİLEŞEN TÜRÜ süzgeci. Ana kalemin kendi türü yok; süzgeç
    // altında o türden en az bir kalem bulunanları getiriyor (ADR-0042).
    QComboBox *m_tur = nullptr;
    QLineEdit *m_arama = nullptr;
    QTimer    *m_aramaGecikme = nullptr;

    QTableWidget *m_tablo = nullptr;
    QLabel       *m_bos = nullptr;
    QLabel       *m_sayac = nullptr;
};

#endif // ITEMGROUPPAGE_H
