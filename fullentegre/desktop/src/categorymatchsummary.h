// ROL:     -
//          Pazaryeri eşleşmelerinin dört çözüm durumunu (ADR-0046 §3) tek
//          bir özete indirger. Adapter değil: ne ağ ne pencere biliyor,
//          yalnız gelen JSON'u okuyor.
//
//          İKİ EKRAN AYNI KURALI KULLANIYOR: kategoriler sayfasındaki
//          tablo kolonu ve ürün formundaki kategori alanı. Kural iki yere
//          ayrı yazılsaydı biri değiştiğinde diğeri sessizce eski kalırdı.
// KALIP:   -

#ifndef CATEGORYMATCHSUMMARY_H
#define CATEGORYMATCHSUMMARY_H

#include <QColor>
#include <QJsonObject>
#include <QString>
#include <QStringList>

// CategoryMatchSummary, bir uç kategorinin bütün eşleşmelerinin özeti.
struct CategoryMatchSummary {
    // Tabloda hücreye yazılan tek satırlık özet.
    QString text;

    // Geçersizse satır varsayılan renginde kalıyor. Yalnız kesin
    // eşleşmede geçersiz.
    QColor color;

    // Pazaryeri pazaryeri ayrıntı, varsa uyarı metni de sonunda.
    QString tooltip;

    // Uç kategorinin uyarı metni; boş olabilir.
    QString note;

    // Varsayılan durumda doldurulması beklenen kaynak özniteliğinin adı.
    QString requiredAttribute;

    // Durumlara göre ayrılmış pazaryeri adları.
    QStringList resolved;
    QStringList awaiting;     // status = default
    QStringList unavailable;
    QStringList manual;

    // unmapped, o pazaryeri için HİÇ eşleşme satırı olmayanlar.
    //
    // unavailable'DAN AYRI: unavailable "cevabın olmadığı biliniyor",
    // unmapped "cevap bilinmiyor" demek (ADR-0046 §5). İkisi aynı
    // gösterilirse kullanıcı elle seçmesi gerektiğini anlamıyor.
    QStringList unmapped;

    // broken, hedefi hedef pazaryerinin ağacından SİLİNMİŞ olanlar.
    //
    // unavailable'DAN AYRI: unavailable "bu değerin karşılığı hiç
    // olmadı", broken "vardı ve kayboldu" demek (ADR-0047 §4). İkincisi
    // kurulmuş bir eşleştirmenin bozulması, yani düzeltilmesi gereken bir
    // şey.
    QStringList broken;

    // hasAnyMatch, kategorinin hiç eşleşme satırı olup olmadığını söyler.
    //
    // HİÇ SATIR OLMAMASI ile HEDEFİ BOŞ SATIR AYRI ŞEYLER (ADR-0046 §5):
    // birincisi "cevap bilinmiyor", ikincisi "cevabın olmadığı biliniyor".
    bool hasAnyMatch = false;
};

// summarizeCategoryMatches, kategori düğümünün matches dizisini özetler.
//
// STATUS ALANI YOKSA matched alanına düşülüyor: arka ucun eski sürümü
// status göndermiyor ve ekranın o yanıtta kırılmaması gerekiyor.
CategoryMatchSummary summarizeCategoryMatches(const QJsonObject &category);

#endif // CATEGORYMATCHSUMMARY_H
