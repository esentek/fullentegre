-- İade talebine cevap verilmesi gereken son an.
--
-- Niçin paket satırında: bu aşamada iade GÖRÜNÜR kılınıyor, yönetilmiyor.
-- Onaylama ve ret ayrı bir işe kaldığında talep geçmişi gerekirse kendi
-- tablosuna taşınır. Bugün tek bir tarihten fazlası tutulmuyor.
--
-- NULL = süre yok. Her pazaryeri süre bildirmiyor; bildirmeyende panelde
-- alan boş kalıyor ve satır "süresi geçmiş" sayılmıyor.

ALTER TABLE orders.packages
    ADD COLUMN claim_deadline TIMESTAMPTZ;

-- Süresi dolmak üzere olan iadeler bu indeksten bulunuyor.
CREATE INDEX ix_packages_claim_deadline
    ON orders.packages (claim_deadline)
 WHERE claim_deadline IS NOT NULL;
