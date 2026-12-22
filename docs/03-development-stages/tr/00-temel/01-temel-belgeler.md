# Temel belgeler ve karar kayıtları

- **Tarih:** 2026-11-29
- **Ekran:** —
- **OpenSpec change:** —

## Ne istendi

Kod yazmaya başlamadan önce mimarinin kâğıda dökülmesi. Daha önce aynı iş
plansız yazılmış ve sürdürülemez hale gelmişti; bu sefer her karar gerekçesiyle
birlikte yazılı olsun, kod o kararlara uymak zorunda kalsın.

Ayrıca projenin GitHub'da duracağı için dışarıdan bakan birinin ne yapıldığını
ve niçin öyle yapıldığını okuyabilmesi istendi.

## Ne yapıldı

- Depo kuruldu, `.gitignore` yazıldı, kimlik bilgisi içeren hiçbir dosya
  takibe girmedi.
- `CLAUDE.md` yazıldı: katman kuralları, dosya başlığı biçimi, dil kuralı,
  kütüphane kuralı, belge disiplini.
- **37 mimari karar kaydı** yazıldı. Her biri bağlam → karar → neden diğerleri
  değil → sonuçlar yapısında; her kararın bedeli ve koda bırakılan kısmı ayrı
  yazıldı.
- OpenSpec kurulumu yapıldı, proje bağlamı `openspec/config.yaml` içine girdi.
- Belgeler tek çatı altına alındı: `domain-design/` ve `architecture/` artık
  `docs/` içinde. Karar kayıtları `adr/tr/` ve `adr/en/` olarak dile bölündü;
  Türkçe sürüm asıl kaynak.
- On bounded context'in İngilizce adı tek kaynakta sabitlendi. Belge ile karar
  kaydı arasındaki üç çelişki giderildi: `Inventory`, `Dropshipping`,
  `Business Partners`.
- `docs/README.md` yazıldı: uygulamanın ne yaptığı, on context, mimari,
  alınan kararların konu başlıkları, depo haritası.
- Bu klasör ve onu yazan `development-stage` skill'i kuruldu.

## Context ve kod

| | |
|---|---|
| Context | on context'in sınırları ve İngilizce adları sabitlendi |
| Şema ve tablo | şema adları kararlaştırıldı, tablo yazılmadı |
| Mekanizma | karar olarak belirlendi, kod yazılmadı |

Bu aşamada kod yazılmadı. Çıktı belgedir.

## Uygulanan kararlar

Bu aşamanın çıktısı kararların kendisi. Tamamı
[`architecture/adr/tr/`](../../../02-architecture/adr/tr/README.md) altında.
Sonraki aşamaları doğrudan bağlayanlar:

- [ADR-0001](../../../02-architecture/adr/tr/0001-adr-sablonu.md) — karar kaydı
  biçimi; bundan sonra her karar bu şablonla yazılır
- [ADR-0004](../../../02-architecture/adr/tr/0004-modul-siniri.md) — proje ağacı ve
  modül sınırı; ilk kod bu yerleşime göre yazılır
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) — 28 güvenlik
  kuralı; en kritiği kayıt sahipliği
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) — koda giren
  her şey İngilizce, kodu açıklayan her şey Türkçe

## Sırada ne var

Altyapı kurulumu: `cmd/`, `pkg/`, `modules/` yerleşimi, katman kuralını zorlayan
import testi, Docker ve CI adımları. → [02-altyapi-kurulumu.md](02-altyapi-kurulumu.md)
