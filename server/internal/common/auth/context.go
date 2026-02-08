package auth

import (
	"context"

	"bootstrap/ent"
)

type currentUserContextKey struct{}

var requestCurrentUserKey currentUserContextKey

func ContextWithCurrentUser(ctx context.Context, currentUser *ent.UserEntity) context.Context {
	return context.WithValue(ctx, requestCurrentUserKey, currentUser)
}

func CurrentUserFromContext(ctx context.Context) *ent.UserEntity {
	currentUser, _ := ctx.Value(requestCurrentUserKey).(*ent.UserEntity)
	return currentUser
}
