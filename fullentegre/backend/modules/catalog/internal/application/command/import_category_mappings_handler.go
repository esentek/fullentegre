// ROL:     INBOUND PORT
//          "Kategori eşleşme verisini yükle" komutu ve handler'ı.
//          Kurulumda ve veri tazelenince çalışıyor.
// KALIP:   Command Handler (CQRS)

package command

import (
	"context"

	"fullentegre/modules/catalog/internal/application"
	"fullentegre/modules/catalog/internal/domain"
)

// ImportCategoryMappingsRequest, yükleme isteği.
type ImportCategoryMappingsRequest struct {
	// Mappings, dosyadan okunmuş eşleşmeler.
	//
	// DOSYA OKUMA BURADA DEĞİL: biçim çözümlemesi infrastructure'ın işi,
	// bu katman üçüncü parti ve dosya sistemi görmüyor (ADR-0005).
	Mappings []domain.CategoryMapping

	// Notes, dosyadan okunmuş uç kategori uyarıları. Boş bırakılabilir:
	// uyarı dosyası zorunlu değil (ADR-0046 §6).
	Notes []domain.CategoryMappingNote
}

// ImportCategoryMappingsHandler, eşleşmeleri tabloya yazar.
type ImportCategoryMappingsHandler struct {
	mappings application.CategoryMappingRepository
}

func NewImportCategoryMappingsHandler(
	m application.CategoryMappingRepository) *ImportCategoryMappingsHandler {
	return &ImportCategoryMappingsHandler{mappings: m}
}

// Handle, eşleşmeleri yazar ve sonucu döner.
//
// YENİDEN YÜKLEME ÇOĞALTMIYOR (ADR-0044 §7). Depo aynı kaynak-hedef
// çiftini güncelliyor; ikinci yüklemede tablodaki toplam artmıyor.
func (h *ImportCategoryMappingsHandler) Handle(ctx context.Context,
	req *ImportCategoryMappingsRequest) (
	*application.CategoryMappingImportResponse, error) {

	if len(req.Mappings) == 0 {
		return nil, domain.ErrCategoryMappingDataEmpty()
	}

	// EŞLEŞME VE UYARI TEK ÇAĞRIDA: depo ikisini tek işlemde yazıyor.
	// Ayrı çağrılsaydı biri yazılıp diğeri düşebilir ve tablo kendi içinde
	// çelişirdi (ADR-0046 §6).
	if err := h.mappings.Upsert(ctx, req.Mappings, req.Notes); err != nil {
		return nil, err
	}

	total, err := h.mappings.Count(ctx)
	if err != nil {
		return nil, err
	}
	noteTotal, err := h.mappings.NoteCount(ctx)
	if err != nil {
		return nil, err
	}

	return &application.CategoryMappingImportResponse{
		Written:      len(req.Mappings),
		Total:        total,
		NotesWritten: len(req.Notes),
		NotesTotal:   noteTotal,
	}, nil
}
