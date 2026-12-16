// ROL:     -
//          categorymatchsummary.h'deki özetleme kuralının gövdesi.
// KALIP:   -

#include "categorymatchsummary.h"

#include <QJsonArray>

CategoryMatchSummary summarizeCategoryMatches(const QJsonObject &category)
{
    CategoryMatchSummary summary;

    const QJsonArray matches = category["matches"].toArray();
    if (matches.isEmpty()) {
        summary.text = QString::fromUtf8("—");
        return summary;
    }
    summary.hasAnyMatch = true;

    QStringList detail;

    for (const auto &v : matches) {
        const QJsonObject m = v.toObject();
        const QString marketplace = m["marketplace"].toString();

        const QString status = m["status"].toString(
            m["matched"].toBool() ? QStringLiteral("resolved")
                                  : QStringLiteral("manual"));

        // Uyarı uç kategoriye ait, hedefe değil; hangi satırdan okunduğu
        // fark etmiyor, ilk dolu olan alınıyor.
        if (summary.note.isEmpty())
            summary.note = m["note"].toString();

        if (status == QLatin1String("resolved")) {
            summary.resolved << marketplace;
            detail << QString::fromUtf8("%1: %2")
                          .arg(marketplace, m["name"].toString());
        } else if (status == QLatin1String("default")) {
            summary.awaiting << marketplace;
            if (summary.requiredAttribute.isEmpty())
                summary.requiredAttribute = m["required_attribute"].toString();
            detail << QString::fromUtf8("%1: %2 (varsayılan)")
                          .arg(marketplace, m["name"].toString());
        } else if (status == QLatin1String("unavailable")) {
            summary.unavailable << marketplace;
            detail << QString::fromUtf8("%1: karşılığı yok")
                          .arg(marketplace);
        } else if (status == QLatin1String("broken")) {
            summary.broken << marketplace;
            detail << QString::fromUtf8("%1: kategori silinmiş")
                          .arg(marketplace);
        } else if (status == QLatin1String("unmapped")) {
            summary.unmapped << marketplace;
            detail << QString::fromUtf8("%1: eşleşmesi yok")
                          .arg(marketplace);
        } else {
            summary.manual << marketplace;
            detail << QString::fromUtf8("%1: elle seçilecek")
                          .arg(marketplace);
        }
    }

    // EN AĞIR DURUM ÖZETE YAZILIYOR. Sıra kullanıcının yapması gereken işe
    // göre: elle seçim bir iş, karşılığı yok bir karar, varsayılan bir
    // uyarı, kesin ise hiçbir şey.
    // KIRIK EN AĞIR DURUM: kurulmuş bir eşleştirme bozulmuş demek ve
    // o kategorideki ürün artık ilana çıkamıyor (ADR-0047 §4).
    if (!summary.broken.isEmpty()) {
        summary.text = QString::fromUtf8("kategori silinmiş: %1")
                           .arg(summary.broken.join(", "));
        summary.color = QColor("#B91C1C");
    } else if (!summary.manual.isEmpty()) {
        summary.text = QString::fromUtf8("elle seçilecek: %1")
                           .arg(summary.manual.join(", "));
        summary.color = QColor("#B91C1C");
    } else if (!summary.unavailable.isEmpty()) {
        summary.text = QString::fromUtf8("karşılığı yok: %1")
                           .arg(summary.unavailable.join(", "));
        summary.color = QColor("#B45309");
    } else if (!summary.unmapped.isEmpty()) {
        // EŞLEŞMESİ HİÇ OLMAYAN pazaryeri. "Karşılığı yok"tan ayrı yazı:
        // orada cevabın olmadığı biliniyor, burada veri hiç yüklenmemiş.
        summary.text = QString::fromUtf8("eşleşmesi yok: %1")
                           .arg(summary.unmapped.join(", "));
        summary.color = QColor("#78716C");
    } else if (!summary.awaiting.isEmpty()) {
        summary.text = summary.requiredAttribute.isEmpty()
            ? QString::fromUtf8("öznitelik bekleniyor")
            : QString::fromUtf8("%1 bekleniyor").arg(summary.requiredAttribute);
        summary.color = QColor("#B45309");
    } else {
        summary.text = QString::fromUtf8("%1/%2 eşleşti")
                           .arg(summary.resolved.size()).arg(matches.size());
    }

    // UYARI ÖZETTE DE GÖRÜNÜYOR, yalnız ipucunda değil: ipucu ancak fare
    // üstüne gelince açılıyor ve kullanıcı uyarının varlığını hiç
    // öğrenemeden kategoriyi seçebilir.
    if (!summary.note.isEmpty()) {
        summary.text += QString::fromUtf8(" · uyarı");
        if (!summary.color.isValid()) summary.color = QColor("#B45309");
    }

    QString tooltip = detail.join(QString::fromUtf8("\n"));
    if (!summary.note.isEmpty())
        tooltip += QString::fromUtf8("\n\nUyarı: %1").arg(summary.note);
    summary.tooltip = tooltip;

    return summary;
}
