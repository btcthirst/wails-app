package domain

// Role represents a user role in the system.
// It corresponds to the 'roles' table in the database.
type Role struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
	IsActive    bool   `json:"is_active"`

	// Soft Delete
	DeletedAt *int64 `json:"deleted_at,omitempty"`

	// Timestamps
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// NewRole creates a new Role instance with default values.
func NewRole(name, description string, isSystem bool) *Role {
	return &Role{
		Name:        name,
		Description: description,
		IsSystem:    isSystem,
		IsActive:    true,
	}
}
