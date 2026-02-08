package user

import (
	"context"
	"fmt"

	"bootstrap/ent"
	"bootstrap/ent/userentity"
)

type Repository interface {
	Create(ctx context.Context, email, firstName, lastName string) (*ent.UserEntity, error)
	GetByEmail(ctx context.Context, email string) (*ent.UserEntity, error)
}

type EntRepository struct {
	client *ent.Client
}

func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

func (r *EntRepository) Create(ctx context.Context, email, firstName, lastName string) (*ent.UserEntity, error) {
	createdUser, err := r.client.UserEntity.
		Create().
		SetEmail(email).
		SetFirstName(firstName).
		SetLastName(lastName).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return createdUser, nil
}

func (r *EntRepository) GetByEmail(ctx context.Context, email string) (*ent.UserEntity, error) {
	userEntity, err := r.client.UserEntity.
		Query().
		Where(userentity.Email(email)).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("querying user by email: %w", err)
	}

	return userEntity, nil
}
