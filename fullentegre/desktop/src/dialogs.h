// ROL:     DRIVING ADAPTER
//          Onay ve uyarı kutuları.
//
//          Qt'nin hazır QMessageBox'ı işletim sisteminin kendi görünümünü
//          kullanıyor ve uygulamanın geri kalanından kopuk duruyor. Bu iki
//          işlev aynı soruyu uygulamanın kendi diliyle soruyor.
// KALIP:   -

#ifndef DIALOGS_H
#define DIALOGS_H

#include <QString>
#include <QStringList>

class QWidget;
class QPushButton;

// onayKutusu, iki seçenekli onay sorar. Onaylandıysa true döner.
//
// baslik   — pencere başlığı
// soru     — kalın, tek satırlık asıl soru
// aciklama — sonucun ne olacağı; boş geçilebilir
// onayYazi — onay düğmesinin yazısı ("Sil", "Evet, sil"). Düğme TEHLİKE
//            rengindedir: onaylanan şey geri alınamaz.
bool onayKutusu(QWidget *ebeveyn, const QString &baslik, const QString &soru,
                const QString &aciklama, const QString &onayYazi);

// miktarModuKutusu, eldeki miktar değiştirildiğinde NE YAPILACAĞINI sorar.
//
// İki yol var ve ikisi de meşru:
//
//	"correct"  Bir önceki girişi DÜZELT — yanlış yazılmış sayının
//	           düzeltilmesi. Defterde yeni satır doğmuyor.
//	"count"    Yeni SAYIM gir — "saydım, şu kadar çıktı". Fark bir
//	           sayım farkı hareketi olarak deftere yazılıyor.
//
// Vazgeçilirse boş dize döner ve kayıt yapılmaz.
QString miktarModuKutusu(QWidget *ebeveyn, const QString &eski,
                         const QString &yeni, const QString &birim);

// metinKutusu, tek satırlık bir ad sorar ve onaylanırsa o adı döner.
//
// QInputDialog'in yerine: o kutu işletim sisteminin kendi görünümünü
// kullanıyor ve uygulamanın geri kalanından kopuk duruyor. Boş adla
// onaylanamıyor; Enter da onaylıyor.
//
// Vazgeçilirse boş dize döner.
QString metinKutusu(QWidget *ebeveyn, const QString &baslik,
                    const QString &aciklama, const QString &etiket,
                    const QString &yerTutucu, const QString &onayYazi);

// uyariKutusu, tek düğmeli bilgi verir.
void uyariKutusu(QWidget *ebeveyn, const QString &baslik,
                 const QString &mesaj);

// listeSecimKutusu, verilen adlardan birini seçtirir.
//
// Açılır liste yalnız ilk birkaç adı gösteriyor; tamamı bu pencerede
// görünüyor. Kendi arama kutusu var: yüz adlık listede kaydırmak yerine
// yazarak daraltılıyor.
//
// Seçilen adı döndürür; vazgeçilirse boş dize.
QString listeSecimKutusu(QWidget *ebeveyn, const QString &baslik,
                         const QStringList &adlar);

// dugmeBasariGoster, düğmenin ÜSTÜNDE "oldu" der.
//
// NEDEN DÜĞMENİN ÜSTÜNDE: kullanıcı bastığı yere bakıyor. Ekranın başka
// bir köşesinde beliren bildirim, gözün o an bulunmadığı yerde duruyor ve
// çoğu zaman hiç görülmüyor.
//
// Yazı yeşile dönüyor ve "Güncellendi" diyor; kullanıcı formda bir şeye
// dokunduğu ANDA eski hâline dönüyor, çünkü artık kaydedilmemiş bir
// değişiklik var. Düğme bu sırada BASILABİLİR kalıyor: aynı formu arka
// arkaya kaydetmek engellenmiyor.
//
// izlenen, "dokunma" sayılacak alan — genellikle formun kendisi.
void dugmeBasariGoster(QPushButton *dugme, const QString &basariYazi,
                       QWidget *izlenen);

// dugmeBasariGoster, başarı yazısını DÜĞMENİN KENDİ YAZISINDAN çıkarır.
//
//	"Kaydet"          -> "Kaydedildi"
//	"Kalemi Güncelle" -> "Güncellendi"
//	"Kalemi Ekle"     -> "Eklendi"
//	"Sil"             -> "Silindi"
//
// Kullanıcı hangi işi yaptıysa onun olduğunu okumak zorunda: "Kaydet"e
// basıp "Güncellendi" görmek, yapılan işin ne olduğunu bulanıklaştırıyor.
void dugmeBasariGoster(QPushButton *dugme, QWidget *izlenen);

// miktarDuzeltKutusu, bir hareketin miktarını düzelttiriyor.
//
// Qt'nin hazır QInputDialog'u işletim sisteminin kendi görünümünü kullanıyor
// ve uygulamanın geri kalanından kopuk duruyor; ayrıca tek satırlık bir soru
// soruyor, oysa burada anlatılması gereken bir KURAL var: eski satır
// silinmiyor, tersi yazılıyor ve yanına doğrusu geliyor.
//
// Onaylanırsa yeni miktarı, vazgeçilirse boş dize döner.
QString miktarDuzeltKutusu(QWidget *ebeveyn, const QString &islemAdi,
                           const QString &eskiMiktar, const QString &birim);

#endif // DIALOGS_H
