package user

import (
	"context"
	"fmt"

	"bootstrap/ent"
)

type Service struct {
	repository Repository
	poet       Poet
}

type Poet interface {
	Generate(ctx context.Context, promptName string, input map[string]any) (string, error)
}

func NewService(repository Repository, poet Poet) *Service {
	return &Service{
		repository: repository,
		poet:       poet,
	}
}

func (s *Service) Create(ctx context.Context, email, firstName, lastName string) (*ent.UserEntity, error) {
	return s.repository.Create(ctx, email, firstName, lastName)
}

func (s *Service) GetByEmail(ctx context.Context, email string) (*ent.UserEntity, error) {
	return s.repository.GetByEmail(ctx, email)
}

func (s *Service) Poem(ctx context.Context, currentUser *ent.UserEntity) (string, error) {
	if s.poet == nil {
		return "", fmt.Errorf("poem generator is not configured")
	}

	if currentUser == nil {
		return "", fmt.Errorf("current user is required")
	}

	poem, err := s.poet.Generate(ctx, "llm/user_poem", map[string]any{
		"firstName": currentUser.FirstName,
		"email":     currentUser.Email,
		"createdAt": currentUser.CreatedAt.Format("2006-01-02"),
	})
	if err != nil {
		return "", fmt.Errorf("generating user poem: %w", err)
	}

	return poem, nil
}
