// ROL:     DOMAIN
//          Fiş tarihinin biçimi ve doğrulaması.
// KALIP:   -

package domain

import "time"

// DocumentDateLayout, fiş tarihinin biçimi: YYYY-AA-GG.
//
// Tarih METİN olarak taşınıyor çünkü fişin saati yok, günü var: mal fiziken
// geldiği gün ile kaydın girildiği gün aynı olmak zorunda değil ve saat
// dilimi bu soruya hiçbir şey katmıyor.
const DocumentDateLayout = "2006-01-02"

// ValidateDocumentDate, fiş tarihini doğrular.
//
// BOŞ TARİH BURADA YAKALANIYOR, veritabanında değil. Önceden boş dize
// doğrudan SQL'e gidiyor ve "invalid input syntax for type date" ile 500
// dönüyordu; kullanıcı ekranda "beklenmeyen bir hata oluştu" görüyordu.
// Boş tarih beklenmeyen bir hata değil, eksik bir alan.
func ValidateDocumentDate(date string) error {
	if date == "" {
		return ErrDocumentDateRequired()
	}
	if _, err := time.Parse(DocumentDateLayout, date); err != nil {
		return ErrDocumentDateInvalid(date)
	}
	return nil
}

// Today, fiş tarihi verilmediğinde kullanılan gün.
func Today(now time.Time) string {
	return now.UTC().Format(DocumentDateLayout)
}
