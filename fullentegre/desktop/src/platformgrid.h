// ROL:     DRIVING ADAPTER
//          Pazaryeri / web sitesi bağlantı kartları. Platform listesini ve
//          bağlantıları /connections uçlarından okur.
// KALIP:   -

// Üç ekranda ortak kullanılır: Şirket Bilgileri → API Bağlantıları,
// Müşteri Ekle ve Müşteri Detayı. Davranış tek yerde tanımlı olsun diye
// bileşen hâlinde; her sayfa yalnız iş ortağı kimliğini veriyor.
//
// Kart üç durumdan birini gösterir:
//
//   baglanti yok    ->  "API bilgilerini gir"
//   dogrulandi      ->  yesil [Bagli]        + "API bilgilerini guncelle"
//   dogrulanamadi   ->  kirmizi [Bagli degil] + "API bilgilerini guncelle"
//
// Platform listesi ve alan tanımları SUNUCUDAN gelir; burada sabit liste
// yok. Yeni bir pazaryeri eklendiğinde bu dosya değişmez.
//
// Kimlik bilgisi formu bir yığın (QStackedWidget) üzerinden açılıyor:
// kartların yerini tam genişlikte bir sayfa alıyor, Geri ile kartlara
// dönülüyor. Eskiden küçük bir modal penceredeydi; uzun hata metni
// düğmeleri ekrandan itiyordu. Yığın ızgaranın İÇİNDE olduğu için Müşteri
// Ekle formunda yarım dolu alanlar yerinde kalıyor.

#ifndef PLATFORMGRID_H
#define PLATFORMGRID_H

#include <QJsonArray>
#include <QJsonObject>
#include <QMap>
#include <QString>
#include <QStringList>
#include <QWidget>

class ApiClient;
class PlatformCredentialPage;
class QGridLayout;
class QLabel;
class QStackedWidget;

class PlatformGrid : public QWidget
{
    Q_OBJECT
public:
    explicit PlatformGrid(ApiClient *api, QWidget *parent = nullptr);

    // İş ortağı kimliğini verir ve kartları yükler.
    //
    // Boş verilirse ızgara TOPLAMA KİPİNE geçer: kullanıcı API bilgilerini
    // girebilir ama sunucuya gönderilmez, bekletilir. Müşteri kaydedilip
    // kimlik verildiğinde bekleyen bilgiler bağlantıya dönüştürülür ve
    // doğrulanır (spec: müşteri ile bağlantısı birlikte oluşur).
    void setBusinessPartnerId(const QString &id);

    // Platform listesini ve bağlantıları yeniden yükler.
    void reload();

    // Girilmiş ama henüz gönderilmemiş bilgi var mı. Müşteri kaydedilmeden
    // sayfadan çıkılırsa uyarmak için.
    bool hasPending() const { return !m_pending.isEmpty(); }

    // Toplanan bilgileri siler (yeni müşteriye geçerken).
    void clearPending();

    // --- Ekran testinin ölçtükleri ---
    //
    // Kartlar ve form ağ geri çağrımlarının içinde kuruluyor; test ancak
    // çizilen sonuca bakarak "kaydedildi dedi ama kutu boş" hatasını
    // görebiliyor.
    //
    // openPlatformEditor, kartın düğmesiyle AYNI yolu çağırıyor: testin
    // ızgaranın içinde doğru düğmeyi aramasına gerek kalmıyor.
    void openPlatformEditor(const QJsonObject &platform);
    PlatformCredentialPage *editorPage() const { return m_editor; }
    QLabel *hintLabel() const { return m_hint; }

private:
    void loadPlatforms();
    void loadConnections();
    void rebuild();

    QWidget *buildCard(const QJsonObject &platform);

    // Kimlik bilgisi sayfasını açar: yığın kartlardan sayfaya geçer.
    void openEditor(const QJsonObject &platform);
    // Sayfayı kapatır, kartlara döner ve gerekiyorsa kartları tazeler.
    void closeEditor();

    // Bekleyen bilgileri sırayla bağlantıya çevirir ve her birini doğrular.
    void flushPending();
    // Bir bağlantının sonucunu biriktirir; sonuncusu bitince ipucunu yazar.
    void collectFlushResult(const QString &platformKey, const QString &message,
                            bool success);
    // Platformun kullanıcıya gösterilen adı; listede yoksa anahtarın kendisi.
    QString platformLabel(const QString &key) const;

    ApiClient *m_api;
    QString m_businessPartnerId;

    QStackedWidget *m_stack = nullptr;        // 0: kartlar, 1: form sayfası
    PlatformCredentialPage *m_editor = nullptr;
    QGridLayout *m_grid = nullptr;
    QLabel *m_hint = nullptr;

    QJsonArray m_platforms;                   // sunucudan gelen platform listesi
    QMap<QString, QJsonObject> m_connections; // platform anahtarı -> bağlantı
    QMap<QString, QJsonObject> m_pending;     // platform anahtarı -> bekleyen bilgi
    int m_flushRemaining = 0;                 // gönderimi süren kayıt sayısı
    QStringList m_flushMessages;              // platform başına sonuç satırı
};

#endif // PLATFORMGRID_H
