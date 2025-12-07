package domain

// User represents a system user.
// It corresponds to the 'users' table in the database.
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"` // Never export password hash
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	RoleID       int64  `json:"role_id"`
	IsActive     bool   `json:"is_active"`

	// Relations
	Role *Role `json:"role,omitempty"`

	// Soft Delete
	DeletedAt *int64 `json:"deleted_at,omitempty"`

	// Timestamps
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// NewUser creates a new User instance.
func NewUser(username, email string, roleID int64) *User {
	return &User{
		Username: username,
		Email:    email,
		RoleID:   roleID,
		IsActive: true,
	}
}
