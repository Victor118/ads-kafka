package domain

const (
	// ErrUserNotFound is returned when no user matches the requested identifier.
	ErrUserNotFound sentinelError = "user not found"
	// ErrInvalidUser is returned when a user breaks a business rule. The wrapping error names the faulty field.
	ErrInvalidUser sentinelError = "invalid user"
)

// sentinelError is a constant error: it cannot be reassigned, unlike a variable built with errors.New.
type sentinelError string

// Error implements the error interface.
func (e sentinelError) Error() string { return string(e) }
