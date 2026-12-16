# Spec Delta

## REMOVED Requirements

### Requirement: İçerik listesi ağırlıklı toplam satırı taşır

Kural 12-ana-kalem-icerigi ile konmuştu; bu change ile düşüyor.

NEDEN DÜŞTÜ: kural "sayı türündeki özellikleri eldeki miktarla çarpıp
topla" diyordu. Sayılabilen bir özellik için anlamlı —

    2 top × (A4 Adedi 100) = 200 yaprak

ölçü bildiren bir özellik için anlamsız:

    30 kg × (Genişlik 35 cm) = 1050 "cm"

Genişlik, gramaj ve kalınlık miktarla ölçeklenmiyor. Hangi özelliğin
toplanacağına program karar veremiyor; o kararı kullanıcı veriyor ve
kullanıcının aracı da var: "Ana Kalem Cinsinden Toplam Miktar" formülü.
Kategori toplamı artık yalnız o formülün sonuçlarından çıkıyor.

Kural ayrıca ekranda hiç görünmüyordu: toplam şeridinin her hücresi "—"
yazıyordu. Tek etkisi, çarpımın altı ondalık haneyi aştığı durumda
kalemin okunmasını engellemekti — numeric(18,6) × numeric(18,6) on iki
haneli bir sayı veriyor.
