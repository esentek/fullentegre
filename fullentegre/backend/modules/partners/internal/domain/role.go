// ROL:     DOMAIN
//          BusinessPartnerRole value object. Bir iş ortağının iş ilişkisindeki konumunu belirler.
//          Roller sabit ve kodda tanımlı; dışa bağımlı değil (ADR-0005).
// KALIP:   -

package domain

// BusinessPartnerRole, iş ortağının iş ilişkisindeki rolü. Roller sabit; yeni rol eklemek kod
// değişikliğidir. Owner yalnız bir kez var olabilir (spec: tek sahip kısıtı).
type BusinessPartnerRole string

const (
	RoleOwner             BusinessPartnerRole = "owner"              // kurulumu yapan firma
	RoleCustomer          BusinessPartnerRole = "customer"           // cari müşteri
	RoleSupplier          BusinessPartnerRole = "supplier"           // tedarikçi (ileride)
	RoleSeller            BusinessPartnerRole = "seller"             // satıcı (ileride)
	RoleWholesaleCustomer BusinessPartnerRole = "wholesale_customer" // toptan müşteri (ileride)
)

// Valid, rolün tanımlı rollerden biri olup olmadığını söyler.
func (r BusinessPartnerRole) Valid() bool {
	switch r {
	case RoleOwner, RoleCustomer, RoleSupplier, RoleSeller, RoleWholesaleCustomer:
		return true
	default:
		return false
	}
}

// IsOwner, rolün sahip (firma) olup olmadığını söyler.
func (r BusinessPartnerRole) IsOwner() bool { return r == RoleOwner }
