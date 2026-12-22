# Akış 4 — Perakende satış

Dükkana gelen müşteriye yapılan satış. Dört kanal içinde en kısa akış bu: arada hiçbir
sistem yok, sipariş, kayıt ve statü diye bir şey oluşmuyor.

---

## A · Satış

| Olay | Kim | Sıklık |
|---|---|---|
| Müşteri dükkana geldi | müşteri | çok sık |
| Ürün vitrinden ya da raftan seçildi | müşteri | çok sık |
| Fiyat sözlü olarak söylendi | biz | çok sık |
| Nakit ödendi | müşteri | çok sık |
| Kartla ödendi | müşteri | çok sık |
| Ürün müşteriye verildi | biz | çok sık |
| Satış hiçbir yere kaydedilmedi | biz | çok sık |

Ürünler vitrinde ve raflarda duruyor. Müşteri seçiyor, fiyat söyleniyor, nakit ya da kartla
ödeniyor, ürün veriliyor. Sipariş numarası, müşteri kaydı, statü ya da herhangi bir kayıt
oluşmuyor.

## B · Stok

| Olay | Kim | Sıklık |
|---|---|---|
| Raftaki ürünün azaldığı fark edildi | biz | nadiren |
| Pazaryeri stoğu elle güncellendi | biz | nadiren |
| Stok düşürmek unutuldu | biz | nadiren |
| Satılan ürünün stok çıkışı hiçbir yere yazılmadı | biz | çok sık |

Perakende satış hiçbir stoğu düşürmüyor. Raftaki ürünün azaldığı gözle fark edildiğinde
pazaryerlerine girilip sayı elle düşürülüyor, ama bu her seferinde yapılmıyor.

---

## Hot spot'lar

1. **Satışın hiçbir kaydı yok.** Dört satış kanalı içinde kaydı olmayan tek kanal bu.
   Ne satıldığı, kaça satıldığı, nakit mi kart mı olduğu hiçbir yerde durmuyor.

2. **Stok düşümü göze ve hatırlamaya bağlı.** Düşürme ancak rafın azaldığı fark edilince
   yapılıyor ve her zaman yapılmıyor. Aradan geçen sürede pazaryerlerindeki sayı gerçekten
   fazla gösteriyor.

Bu ikinci madde diğer akışlarla doğrudan bağlantılı: akış 1'deki *stok elde olmadığı için
sipariş iptal edildi* olayının en yakın sebeplerinden biri burası. Dükkandan çıkan ürünün
pazaryerinde hâlâ satışta görünmesi, pazaryerinde sipariş iptaline ve ceza riskine dönüşüyor.

## Terimler

Bu akışta yeni bir terim çıkmadı.

## Açık sorular

- Yazar kasa ya da fiş var mı? Vergi tarafı nasıl yürüyor?
- Nakit ve kart ayrımı bir yerde tutuluyor mu?
- Dükkandan alan müşteri iade ya da değişim isterse ne oluyor?
- Dükkanda satılan ürünlerin hepsi pazaryerlerinde de listeleniyor mu? Yalnızca dükkanda
  satılan ürün var mı?
- Rafın azaldığı belirli bir zamanda mı kontrol ediliyor, yoksa rastgele mi fark ediliyor?
