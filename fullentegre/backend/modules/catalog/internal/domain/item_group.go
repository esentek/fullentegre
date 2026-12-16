// ROL:     DOMAIN
//          Ana kalem: asıl kalemlerin üst kategorisi.
// KALIP:   -

package domain

import "strings"

// ItemGroup, ANA KALEM.
//
// Kalem DEĞİL ve bilerek değil: stok kodu, birimi, bakiyesi, hareketi yok.
// Sayılabilen bir şeye işaret etmiyor; asıl kalemlerin hangi başlık altında
// durduğunu söyleyen bir ad.
//
// "A4 Kağıdı" bir ana kalem; "Navigator 1 Top 100 Adet A4 Kağıdı" ve
// "Lügaz A4 80gr" onun altındaki asıl kalemler. Stok o iki asıl kalemde
// tutuluyor, ana kalemde değil.
type ItemGroup struct {
	ID       string
	SellerID string
	Name     string
}

// NewItemGroup, ana kalem kurar.
func NewItemGroup(id, sellerID, name string) (*ItemGroup, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(sellerID) == "" {
		return nil, ErrOwnerRequired()
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, ErrItemGroupNameRequired()
	}
	return &ItemGroup{ID: id, SellerID: sellerID, Name: trimmed}, nil
}
