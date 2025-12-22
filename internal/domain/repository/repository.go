package repository

// OSBBRepository defines the interface for OSBB data access.
type OSBBRepository interface {
	Count() (int64, error)
}

// ApartmentRepository defines the interface for Apartment data access.
type ApartmentRepository interface {
	Count() (int64, error)
}

// OwnerRepository defines the interface for Owner data access.
type OwnerRepository interface {
	Count() (int64, error)
}

// UserRepository defines the interface for User data access.
type UserRepository interface {
	Count() (int64, error)
}
