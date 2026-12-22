# 01 · Domain design

FullEntegre'nin tasarım çalışması. Burada kod yok; işin ne olduğu, nasıl yürüdüğü ve nerede
tıkandığı var.

Klasörler okuma sırasına göre numaralı. Her adımın içeriği, klasörle aynı adı taşıyan dosyada
durur; `README.md` adı yalnızca bu dosya gibi gezinme dosyalarına ayrıldı. Sırası gelmeyen
adım için klasör önceden açılmaz.

## Ne nerede

| Adım | Ne anlatır | Durum |
|---|---|---|
| [00-domain-vision/](00-domain-vision/00-domain-vision.md) | İşin ne olduğu, firma ve iş modeli, darboğazlar, kapsam, ilkeler. Problem uzayı. | Yazıldı |
| [01-event-storming/](01-event-storming/01-event-storming.md) | İşin bugünkü hâlinin olay dökümü, olayların tek zaman çizgisinde birleştirilmesi ve aday subdomain'lerin çıkarılması. | Üç aşama da bitti |
| [02-subdomain-siniflandirma/](02-subdomain-siniflandirma/02-subdomain-siniflandirma.md) | On subdomain ve her birinin core, destekleyici ya da genel olarak işaretlenmesi. | Yazıldı |
| [03-bounded-contexts/](03-bounded-contexts/03-bounded-contexts.md) | On bounded context ve sınırların beş kriterle nasıl çıkarıldığı; üç ayrımın olay gruplarına dayanan gerekçesi, subdomain listesiyle karşılaştırma. | Yazıldı |
| [04-context-map/](04-context-map/04-context-map.md) | On context arasındaki bağlar, bağların yönü ve tipi, dış sistemlerle temas yüzeyi. | Yazıldı |
| [05-sozluk/](05-sozluk/05-sozluk.md) | Terimlerin tek tanımı, hangi context'te geçerli oldukları ve koddaki adları. | Yazıldı |

## Nereden başlanır

1. **[00-domain-vision.md](00-domain-vision/00-domain-vision.md)** — işin ne olduğunu anlatır.
   Problem uzayına aittir: bounded context, aggregate, tablo ya da ekran içermez.
2. **[01-event-storming.md](01-event-storming/01-event-storming.md)** — dökümün yöntemini, aktör
   listesini ve akış dosyalarının nasıl okunacağını anlatır. Akış dosyalarına girmeden önce
   okunması gerekir, çünkü oradaki kurallar (akışın sınır olmaması, olay satırlarında pazaryeri
   adı geçmemesi gibi) dosyaların nasıl yorumlanacağını belirler.
3. **[01-event-storming/01-akislar/](01-event-storming/01-akislar/)** — dokuz akış dosyası.
   İşin bugünkü hâli burada; vision ile akış dosyası çeliştiğinde **akış dosyası geçerlidir**,
   çünkü döküm vision'dan sonra yapıldı.

## İki belgenin işi farklı

Vision *"ne çözülmeli"* sorusunu cevaplar ve ileriye bakar; içinde hedefler ve kapsam kararları
vardır. Akış dosyaları *"bugün ne oluyor"* sorusunu cevaplar ve yalnızca gözlemi anlatır, çözüm
içermez.

Bu yüzden vision'da hedef olarak geçen bir şey (tek stok havuzu gibi) akış dosyalarında
yoktur — bugün öyle çalışmadığı için.

## Belgelerin yaşam döngüsü

Konuşma dosyada yapılmaz. Oturum biter, karar belgeye yazılır. Bir karar değişirse belge
yeniden yazılır; altına ekleme yapılmaz. Böylece hiçbir belge kendi geçmişiyle çelişmez.
