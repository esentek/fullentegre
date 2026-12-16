// ROL:     DRIVING ADAPTER
//          Formül kurucu penceresi.
//
//          Formül YAZILMIYOR, kuruluyor: kullanıcı değişkeni listeden
//          seçiyor, işlemi düğmeden seçiyor, parantezi düğmeden açıp
//          kapatıyor. Bu yüzden sözdizimi hatası, yanlış yazılmış değişken
//          adı ve öğrenilecek bir mini dil yok.
// KALIP:   Builder (GoF, yaratımsal)

#ifndef FORMULABUILDER_H
#define FORMULABUILDER_H

#include <QHash>
#include <QJsonArray>
#include <QJsonObject>
#include <QList>
#include <QString>
#include <QStringList>

class QWidget;

// FormulaVariable, kurucuda seçilebilen bir değişken.
struct FormulaVariable {
    // Tur: "field" (form alanı) ya da "attr" (kalemin sayısal özelliği).
    QString tur;
    // Anahtar sunucuya gidiyor; Etiket ekranda görünüyor.
    QString anahtar;
    QString etiket;
};

// ── Dış kaynaklar ─────────────────────────────────────────────────────────
//
// Bir kalemin özelliği BAŞKA bir kalemin değerinden hesaplanabiliyor:
// "bu poşete bir A4 kağıdının çeyreği giriyor". O değeri seçebilmek için
// kullanıcının bütün kalemleri ve değerlerini görmesi gerekiyor.

// FormulaSourceValue, başka bir kalemde seçilebilen TEK değer.
struct FormulaSourceValue {
    // Tur: "field" (kalemin alanı) ya da "attr" (kalemin özelliği).
    QString tur;
    QString anahtar;
    QString etiket;
    // Miktar O ANKİ değer, yalnız ekranda göstermek için: kullanıcı
    // hangi değeri seçtiğini görmek zorunda. Formül bu sayıyı saklamıyor.
    QString miktar;
};

// FormulaSourceItem, seçicide bir ASIL KALEM.
struct FormulaSourceItem {
    QString id;
    QString ad;
    QList<FormulaSourceValue> degerler;
};

// FormulaSourceGroup, seçicide bir ANA KALEM.
struct FormulaSourceGroup {
    QString id;
    QString ad;
    // Toplam, kategorinin o anki toplamı. Boşsa kurulmamış.
    QString toplam;
    QList<FormulaSourceItem> kalemler;
};

// kaynaklariCoz, sunucudan gelen ağacı okur.
QList<FormulaSourceGroup> kaynaklariCoz(const QJsonObject &yanit);

// disDegerler, kaynak ağacından hesap haritası kurar.
//
// Anahtar sunucudaki domain.Reference.MapKey() ile AYNI biçimde:
// "<tur>|<kimlik>|<anahtar>". İki taraf aynı anahtarı kurmak zorunda, yoksa
// ekranda çıkan sonuç sunucunun hesapladığından farklı olurdu.
QHash<QString, QString> disDegerler(const QList<FormulaSourceGroup> &kaynaklar);

// formulKur, formül kurucu penceresini açar.
//
// baslangic, düzeltilen formülün belirteçleri; boş verilirse boş başlıyor.
// Dönen dizi belirteç listesi; vazgeçilirse boş.
//
// kaynaklar BOŞ verilirse pencere yalnız bu kalemin kendi değerlerini
// gösteriyor. Ana kalem cinsinden toplam formülü böyle açılıyor: o toplam
// kalemin KENDİ miktarından çıkmak zorunda, başka kalemden değil.
QJsonArray formulKur(QWidget *ebeveyn,
                     const QString &ozellikAdi,
                     const QList<FormulaVariable> &degiskenler,
                     const QJsonArray &baslangic,
                     const QList<FormulaSourceGroup> &kaynaklar = {});

// formulMetni, belirteç listesini okunur bir satıra çevirir.
//
// Ekranda formülü göstermek için: "Başlangıç Miktarı × A4 Adedi".
QString formulMetni(const QJsonArray &tokens,
                    const QList<FormulaVariable> &degiskenler);

// formulMetni, dış başvuruların GÜNCEL adıyla yazar.
//
// Belirteçte saklı etiket yedek: çağrılan kayıt yeniden adlandırıldıysa o
// ad bayatlıyor. Ağaç elde olduğunda bu sürüm kullanılıyor.
QString formulMetni(const QJsonArray &tokens,
                    const QList<FormulaVariable> &degiskenler,
                    const QList<FormulaSourceGroup> &kaynaklar);

// formulSonucu, belirteç listesini EKRANDAKİ değerlerle hesaplar.
//
// NEDEN EKRANDA: kullanıcı formülü kurduğu anda sonucu görmek zorunda.
// Sunucuya sorulsaydı sonuç ancak kaydettikten sonra görünürdü ve kullanıcı
// yanlış formülü kaydetmeden fark edemezdi.
//
// alanlar form alanlarının ("opening_quantity" -> "5"), ozellikler de bu
// kalemin özelliklerinin ("A4 Adedi" -> "100") o anki değerleri.
//
// Sunucudaki motorun aynı kurallarını uyguluyor: çarpma ve bölme toplamadan
// önce bağlıyor, parantez sırayı değiştiriyor, aynı öncelikte soldan sağa.
//
// BOŞ DÖNERSE sonuç yok: çağrılan bir değer henüz girilmemiş ya da formül
// bozuk. Sıfır dönmüyor — "sıfır tane" ile "bilinmiyor" aynı şey değil.
// dis, BAŞKA kayıtların değerleri; disDegerler() ile kuruluyor. Eksik
// kalan başvuru bilinmeyen sayılıyor.
QString formulSonucu(const QJsonArray &tokens,
                     const QHash<QString, QString> &alanlar,
                     const QHash<QString, QString> &ozellikler,
                     const QHash<QString, QString> &dis = {});

#endif // FORMULABUILDER_H
