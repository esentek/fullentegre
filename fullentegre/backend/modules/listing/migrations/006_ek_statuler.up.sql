-- ROL:     DRIVEN ADAPTER
--          Bağlanmamış ilanın AYNI ANDA taşıdığı öteki ham statüler.
-- KALIP:   -

-- ══════════════════════════════════════════════════════════════════════
-- NEDEN AYRI KOLON: BAYRAKLAR BİRBİRİNİ DIŞLAMIYOR
-- ══════════════════════════════════════════════════════════════════════
--
-- Trendyol tek bir statü alanı döndürmüyor. `archived`, `blacklisted`,
-- `locked`, `onSale` ayrı ayrı bayraklar ve bir ilan birkaçını birden
-- taşıyabiliyor. `external_status` kolonuna BASKIN olanın adı yazılıyor
-- — izin matrisi tek anahtarla çalışıyor ve iki adı birden anahtar
-- yapmanın karşılığı yok.
--
-- Ama KOVA SAYILARI baskın ada göre sayılınca pazaryerinin kendi
-- paneliyle tutmuyordu. Canlı ölçüm (Yazan Teknoloji · Trendyol):
--
--   bayrak          ham sayı   baskın ada göre   panelde yazan
--   archived           6812         6234             6801
--   blacklisted         633          633              629
--   locked                9            8                9
--
-- 578 ilan hem arşivde hem kara listede. Baskın ad kara listeyi seçtiği
-- için arşiv kovasından düşüyorlardı. Trendyol'un paneli onları İKİ
-- KOVADA BİRDEN sayıyor ve kullanıcı ikisinde de görüyor.
--
-- DİZİ, AYRI TABLO DEĞİL: değerler satırın kendi özelliği, bağımsız bir
-- varlık değil. Ayrı tabloya alınsaydı her sayım bir JOIN daha ederdi ve
-- satır silindiğinde temizlenmesi gereken ikinci bir yer doğardı.
--
-- BOŞ DİZİ VARSAYILAN: tek statü alanı döndüren pazaryerlerinde (n11,
-- Pazarama) hiç dolmuyor. NULL bırakılsaydı okuyan her yer iki hâli
-- ayırmak zorunda kalırdı.

ALTER TABLE listing.unlinked_listings
    ADD COLUMN IF NOT EXISTS extra_statuses text[] NOT NULL DEFAULT '{}';
