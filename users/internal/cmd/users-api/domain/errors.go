package domain

const (
	// ErrUserNotFound is returned when no user matches the requested identifier.
	ErrUserNotFound sentinelError = "user not found"
)

// sentinelError is a constant error: it cannot be reassigned, unlike a variable built with errors.New.
type sentinelError string

// Error implements the error interface.
func (e sentinelError) Error() string { return string(e) }
