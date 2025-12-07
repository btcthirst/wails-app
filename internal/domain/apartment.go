package domain

// Apartment represents a living unit in the building.
// It corresponds to the 'apartments' table in the database.
type Apartment struct {
	ID         int64   `json:"id"`
	Number     string  `json:"number"`
	Floor      int     `json:"floor"`
	Entrance   int     `json:"entrance"` // Porch/Entryway number
	TotalArea  float64 `json:"total_area"`
	LivingArea float64 `json:"living_area"`
	RoomsCount int     `json:"rooms_count"`

	// Foreign Keys
	OSBBID  int64  `json:"osbb_id"`
	OwnerID *int64 `json:"owner_id,omitempty"` // Can be null if not owned yet

	// Relations
	OSBB  *OSBB  `json:"osbb,omitempty"`
	Owner *Owner `json:"owner,omitempty"`

	// Soft Delete
	DeletedAt *int64 `json:"deleted_at,omitempty"`

	// Timestamps
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// NewApartment creates a new Apartment instance.
func NewApartment(number string, totalArea float64, osbbID int64) *Apartment {
	return &Apartment{
		Number:    number,
		TotalArea: totalArea,
		OSBBID:    osbbID,
	}
}
