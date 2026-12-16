// ROL:     COMPOSITION
//          Kimlik üreticisinin üçüncü parti tarafı.
// KALIP:   -

package listing

import "github.com/google/uuid"

// newUUID, yeni kayıt kimliği üretir.
//
// AYRI DOSYADA: application katmanı üçüncü parti görmüyor (ADR-0005) ve
// composition root bu bağımlılığı tek bir yerde taşıyor.
func newUUID() string { return uuid.NewString() }
