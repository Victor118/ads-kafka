package ports

import "context"

// Transactor makes several writes atomic: they are all kept, or none is.
type Transactor interface {
	// WithinTx runs fn in a transaction: committed when fn returns nil, rolled back otherwise. fn must only use the
	// ports it is given, the only ones bound to the transaction.
	WithinTx(ctx context.Context, fn func(users Users, events EventPublisher) error) error
}
