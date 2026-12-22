// ROL:     INBOUND PORT
//          Gönderilmiş işlerin sonucunu takip anahtarıyla okur ve
//          ilanlara işler (change 20 · 6.5).
// KALIP:   Command Handler (CQRS) — DURUM DEĞİŞTİRİYOR

package command

import (
	"context"
	"strings"
	"time"

	"fullentegre/modules/listing/internal/application"
	"fullentegre/modules/listing/internal/domain"
)

// ReadDispatchResultsHandler, takip anahtarıyla sonucu okur.
//
// AYRI DÖNGÜ (ADR-0054 §2 · design.md kararı 2): gönderici işi anahtarı
// alıp bırakıyor, bu iş anahtarı soruyor. Tek döngü olsaydı gönderici
// cevabı beklerken kuyruğun geri kalanı dururdu — pazaryerleri işi
// saniyeler değil dakikalar içinde bitiriyor.
type ReadDispatchResultsHandler struct {
	dispatches   application.ProductDispatchRepository
	publications application.ChannelPublicationRepository

	// credentials, HEDEF SATICININ kimliğini veriyor: iş o satıcının
	// hesabından gönderildi, sonucu da o hesaptan soruluyor. Başka bir
	// hesapla sorulsaydı pazaryeri "böyle bir iş yok" derdi.
	credentials application.PartnerMarketplaceCredentials

	readers map[string]application.ChannelDispatchResultReader

	clock Clock
}

func NewReadDispatchResultsHandler(
	dispatches application.ProductDispatchRepository,
	publications application.ChannelPublicationRepository,
	credentials application.PartnerMarketplaceCredentials,
	readers []application.ChannelDispatchResultReader,
	clock Clock,
) *ReadDispatchResultsHandler {

	byChannel := make(map[string]application.ChannelDispatchResultReader,
		len(readers))
	for _, r := range readers {
		if r != nil {
			byChannel[r.Channel()] = r
		}
	}
	return &ReadDispatchResultsHandler{
		dispatches: dispatches, publications: publications,
		credentials: credentials, readers: byChannel, clock: clock,
	}
}

// Handle, bir tur sonuç okur.
func (h *ReadDispatchResultsHandler) Handle(ctx context.Context) error {
	now := h.clock.Now()

	jobs, err := h.dispatches.Claim(ctx, domain.DispatchSent, now,
		dispatchBatchSize)
	if err != nil {
		return err
	}

	for i := range jobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		h.read(ctx, &jobs[i], now)
	}
	return nil
}

// read, tek bir işin sonucunu okur.
func (h *ReadDispatchResultsHandler) read(ctx context.Context,
	job *domain.ProductDispatch, now time.Time) {

	reader, known := h.readers[job.Channel]
	if !known {
		// SONUÇ OKUYUCU YOK: iş kapatılıyor. Beklemeye devam etmek,
		// kullanıcıya hiç bitmeyecek bir "sonuç bekleniyor" satırı
		// göstermek olurdu. Ürünün gerçek durumu mutabakat
		// döngüsünden geliyor.
		_ = job.MarkSettled(nil)
		job.LastError = "Bu kanal için sonuç sorgusu yok; ürünün " +
			"durumu pazaryerinden ayrıca okunuyor."
		_ = h.dispatches.Save(ctx, *job)
		return
	}

	// ANAHTARIN PENCERESİ DOLDUYSA İŞ HATA SAYILMIYOR (ADR-0054 §2).
	//
	// Anahtar ömrü saatler, onay süreci günler sürüyor ve dört
	// pazaryerinde de onay süresi belgelenmemiş. Pencere dolunca iş
	// mutabakat döngüsüne devrediliyor; hata yazılsaydı kullanıcı
	// başarılı bir gönderimi başarısız görürdü.
	if job.TrackingExpired(reader.TrackingWindow(), now) {
		_ = job.MarkSettled(nil)
		job.LastError = "Pazaryerinin takip anahtarı süresi doldu. " +
			"Ürünün durumu pazaryerinden ayrıca okunuyor."
		_ = h.dispatches.Save(ctx, *job)
		return
	}

	// ANAHTAR BOŞSA SORGULANMIYOR: sonucu gönderim cevabında gelmişti.
	if strings.TrimSpace(job.TrackingKey) == "" {
		_ = job.MarkSettled(nil)
		_ = h.dispatches.Save(ctx, *job)
		return
	}

	creds, err := h.credentials.ForPartner(ctx, job.TargetPartnerID,
		job.Channel)
	if err != nil {
		h.retry(ctx, job, err.Error(), now)
		return
	}

	res, err := reader.ReadResult(ctx, creds, job.TrackingKey)
	if err != nil {
		h.retry(ctx, job, err.Error(), now)
		return
	}
	if res == nil || !res.Finished {
		// İŞ SÜRÜYOR: hata değil, bir sonraki turda yine sorulacak.
		// Durum `gonderildi` kalıyor.
		return
	}

	h.applyItems(ctx, job, res)

	// "TAMAMLANDI" BAŞARI DEMEK DEĞİL (ADR-0054 §1): kalemlerin hepsi
	// reddedilmiş olabilir. İş sonuçlanmış sayılıyor, ürün geçmiş
	// sayılmıyor; başarısız kalemlerin sebepleri ham olarak yazılıyor.
	if err := job.MarkSettled(res.Raw); err != nil {
		job.LastError = err.Error()
	} else {
		job.LastError = dispatchErrorText(res)
	}
	_ = h.dispatches.Save(ctx, *job)
}

// retry, geçici hatada işi yeniden denemeye alır.
//
// DURUM `gonderildi`DEN `gonderilemedi`YE GEÇİYOR ama TAKİP ANAHTARI
// KORUNUYOR: anahtar hâlâ geçerli olabilir ve yeniden gönderim yerine
// yeniden SORGU gerekiyor.
func (h *ReadDispatchResultsHandler) retry(ctx context.Context,
	job *domain.ProductDispatch, reason string, now time.Time) {

	if err := job.MarkFailed(reason,
		nextAttemptAfter(job.AttemptCount+1, now)); err != nil {
		job.LastError = reason
	}
	_ = h.dispatches.Save(ctx, *job)
}

// applyItems, kalem sonuçlarını ilan satırlarına işler.
//
// KALEM BAŞINA EŞLEŞTİRME: pazaryeri sonucu barkod ya da satıcı kodu
// üzerinden söylüyor, varyant kimliğimizi tanımıyor. Eşleşmeyen kalem
// atlanıyor — ham gövde zaten saklanıyor ve kayıp sebep oradan
// okunabiliyor.
func (h *ReadDispatchResultsHandler) applyItems(ctx context.Context,
	job *domain.ProductDispatch, res *application.DispatchResult) {

	pubs, err := h.publications.ForProduct(ctx, job.SellerID,
		job.ProductID)
	if err != nil {
		return
	}

	now := h.clock.Now()
	for _, item := range res.Items {
		pub := matchPublication(pubs, job, item)
		if pub == nil {
			continue
		}

		// KABUL EDİLEN KALEMİN HAM STATÜSÜ BURADA YAZILMIYOR.
		//
		// Gönderim sonucu "istek işlendi" diyor, ürünün pazaryerindeki
		// statüsünü söylemiyor — ikisi ayrı eksen (ADR-0054 §1).
		// Statüyü mutabakat döngüsü yazıyor. Buraya yazılsaydı
		// kullanıcı "başarılı" görür ama ürün onay sürecinde beklerdi.
		//
		// BAŞLIK DA BOŞ GEÇİLİYOR: gönderim sonucu başlık döndürmüyor
		// ve boş değer bizdekini silmiyor (MarkExternalState'in
		// kuralı). Başlığı mutabakat döngüsü yazıyor.
		status := pub.ExternalStatus
		// EK STATÜLER DE KORUNUYOR: statü gibi onlar da gönderim sonucuyla
		// değişmiyor, mutabakat döngüsü yazıyor. nil geçilseydi bu yazma
		// yolu bir sonraki mutabakata kadar kova sayılarını eksiltirdi.
		pub.MarkExternalState(item.ExternalID, status, "", item.Reasons,
			pub.ExtraStatuses, nil, now)
		if item.Accepted {
			// KABUL EDİLDİ: eski hata metni siliniyor.
			pub.LastError = ""
		}
		_ = h.publications.SaveState(ctx, job.SellerID, *pub)
	}
}

// matchPublication, kalem sonucunu ilan satırıyla eşleştirir.
//
// ÖNCE BARKOD, SONRA SATICI KODU: pazaryerleri ikisinden birini
// döndürüyor ve hangisini döndüreceği uca göre değişiyor.
func matchPublication(pubs []domain.ChannelPublication,
	job *domain.ProductDispatch,
	item application.DispatchItemResult) *domain.ChannelPublication {

	barcode := strings.TrimSpace(item.Barcode)
	sku := strings.TrimSpace(item.MerchantSKU)

	for i := range pubs {
		p := &pubs[i]
		if p.Channel != job.Channel ||
			p.TargetPartnerID != job.TargetPartnerID {
			continue
		}
		if barcode != "" &&
			strings.EqualFold(strings.TrimSpace(p.Values.Barcode),
				barcode) {
			return p
		}
		if sku != "" &&
			strings.EqualFold(strings.TrimSpace(p.Values.MerchantSKU),
				sku) {
			return p
		}
	}
	return nil
}
