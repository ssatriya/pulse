package identity

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// An organization is a tenant: one customer account, and the owner of everything in it.
type Organization struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	CreatedAt time.Time
}

// What a Store can say went wrong
var (
	ErrNotFound  = errors.New("organization not found")
	ErrSlugTaken = errors.New("slug is already taken")
)

// A Store keeps organization. The handler doesn't know where
type Store interface {
	Create(ctx context.Context, org Organization) error
	Get(ctx context.Context, id uuid.UUID) (Organization, error)
}
