package domain

// OSBB represents the condominium association (Object of Co-owners of Apartment Building).
// It corresponds to the 'osbbs' table in the database.
type OSBB struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	EDRPOU      string `json:"edrpou"` // Tax Identification Number
	Address     string `json:"address"`
	IBAN        string `json:"iban"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`

	// Soft Delete
	DeletedAt *int64 `json:"deleted_at,omitempty"`

	// Timestamps
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// NewOSBB creates a new OSBB instance.
func NewOSBB(name, edrpou, address string) *OSBB {
	return &OSBB{
		Name:     name,
		EDRPOU:   edrpou,
		Address:  address,
		IsActive: true,
	}
}
