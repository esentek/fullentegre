# Ambalaj çarpanı

## Neden

Kalemin birimi **harcarken ölçtüğün** birim (ADR-0041 §4): A4 kağıdının birimi
`Adet`, kumaşın `Metre`, granülün `Kilogram`. Satın alma ise ambalajla
yapılıyor — 1 top, 1 çuval, 1 koli.

Bugün mal girişinde yalnız stok birimi soruluyor. Kullanıcı "1 top aldım,
içinde 100 var" diye düşünüyor ama ekrana `100` yazmak zorunda. İki şey
kayboluyor:

- Çarpma kullanıcının kafasında yapılıyor; yanlış yazılan sayıyı hiçbir şey
  yakalamıyor.
- "Bu 100 adet kaç toptu" sorusunun cevabı hiçbir yerde durmuyor.

Fiyat da aynı: topa 180 TL ödeyen kullanıcı yaprak başına 1,80'i kendisi
hesaplıyor.

ADR-0041 §7 çarpanın yerini zaten söylemiş — "Top ve bobin ayrı kalem değil,
**giriş satırındaki çarpan**." Eksik olan ekranın bunu sorması.

## Ne değişiyor

Mal girişi satırına üç alan: **ambalaj adı**, **kaç ambalaj**, **içindeki**.
Stok miktarı bunlardan hesaplanıyor:

```
  Kalem       Ambalaj  Adet       Icindeki      Miktar
  A4 Kagidi   Top       1     x     100     =   100 Adet
```

Deftere yazılan miktar yine stok biriminde (`100 Adet`). Ambalaj bilgisi
hareketin üstünde duruyor, kalemin üstünde değil — çünkü değişiyor: aynı
kalem bir gün 100'lük, bir gün 250'lik top olarak gelebiliyor.

Fiyat ambalaj başına girilebiliyor; birim fiyat bölünerek bulunuyor.

Kalemin **son girişindeki** ambalaj bir sonraki girişte öneri olarak geliyor.
Öneri kalemde saklanmıyor, geçmişten okunuyor; bu yüzden farklı ambalaj
geldiğinde üstüne yazmak hiçbir şeyi bozmuyor.

## Ne değişmiyor

- Kalemin birimi tek ve harcama birimi (ADR-0041 §4). İkinci stok birimi yok.
- Bakiye tek birimde. Ambalaj bir bakiye tutmuyor.
- Reçete satırı stok biriminde yazılıyor: `0,25 Adet A4`.
- Ambalaj kalemin alanı değil. Özelliklere sayı konup reçetede ona bölünmüyor;
  reçete satırında formül yok.
- Çıkış, fire ve sayım fişleri değişmiyor. Ambalaj yalnız **mal girişinde**
  soruluyor: çıkışta harcanan şey stok biriminde ölçülüyor.

## Kapsam dışı

- Ambalaj tanımlarının kalemde ya da ayrı tabloda saklanması.
- Birim çevrim tablosu (1 kg = 1000 g gibi genel çevrim).
- Reçete satırında ambalaj kullanımı.
