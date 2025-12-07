package domain

// Owner represents an apartment owner.
// It corresponds to the 'owners' table in the database.
type Owner struct {
	ID         int64  `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Address    string `json:"address"` // Contact address if different from apartment
	IsActive   bool   `json:"is_active"`

	// Soft Delete
	DeletedAt *int64 `json:"deleted_at,omitempty"`

	// Timestamps
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// FullName returns the full name of the owner.
func (o *Owner) FullName() string {
	return o.LastName + " " + o.FirstName + " " + o.MiddleName
}

// NewOwner creates a new Owner instance.
func NewOwner(firstName, lastName, phone string) *Owner {
	return &Owner{
		FirstName: firstName,
		LastName:  lastName,
		Phone:     phone,
		IsActive:  true,
	}
}
