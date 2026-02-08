package auth

import (
	"context"
	"fmt"

	"bootstrap/ent"
	appuser "bootstrap/internal/app/user"
	"bootstrap/internal/common/config"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/clerk/clerk-sdk-go/v2/jwt"
	clerkuser "github.com/clerk/clerk-sdk-go/v2/user"
)

type Service struct {
	userService *appuser.Service
}

func NewService(userService *appuser.Service) *Service {
	return &Service{userService: userService}
}

func (s *Service) GetOrCreateCurrentUser(ctx context.Context, sessionToken string) (*ent.UserEntity, error) {
	if sessionToken == "" {
		return nil, fmt.Errorf("session token is required")
	}

	cfg := &clerk.ClientConfig{}
	cfg.Key = clerk.String(config.Settings.Auth.ClerkSecretKey)
	jwksClient := jwks.NewClient(cfg)

	unsafeClaims, err := jwt.Decode(ctx, &jwt.DecodeParams{
		Token: sessionToken,
	})
	if err != nil {
		return nil, fmt.Errorf("decoding token: %w", err)
	}

	jwk, err := jwt.GetJSONWebKey(ctx, &jwt.GetJSONWebKeyParams{
		KeyID:      unsafeClaims.KeyID,
		JWKSClient: jwksClient,
	})
	if err != nil {
		return nil, fmt.Errorf("getting json web key: %w", err)
	}

	claims, err := jwt.Verify(ctx, &jwt.VerifyParams{
		Token: sessionToken,
		JWK:   jwk,
	})
	if err != nil {
		return nil, fmt.Errorf("verifying token: %w", err)
	}

	return s.getOrCreateFromClerk(ctx, claims.Subject)
}

func (s *Service) getOrCreateFromClerk(ctx context.Context, clerkUserID string) (*ent.UserEntity, error) {
	clerkUser, err := clerkuser.Get(ctx, clerkUserID)
	if err != nil {
		return nil, fmt.Errorf("fetching clerk user: %w", err)
	}

	email := ""
	if len(clerkUser.EmailAddresses) > 0 {
		email = clerkUser.EmailAddresses[0].EmailAddress
	}
	if email == "" {
		return nil, fmt.Errorf("clerk user email is required")
	}

	existingUser, err := s.userService.GetByEmail(ctx, email)
	if err == nil {
		return existingUser, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("querying user by email: %w", err)
	}

	firstName := ""
	if clerkUser.FirstName != nil {
		firstName = *clerkUser.FirstName
	}

	lastName := ""
	if clerkUser.LastName != nil {
		lastName = *clerkUser.LastName
	}

	createdUser, err := s.userService.Create(ctx, email, firstName, lastName)
	if err != nil {
		return nil, fmt.Errorf("creating user from clerk profile: %w", err)
	}

	return createdUser, nil
}
