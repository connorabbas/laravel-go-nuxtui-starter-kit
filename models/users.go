package models

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Users struct {
	auth.ModelUsers[User]
}

type verificationWriteKey struct{}

// ObserveEmailVerification distinguishes a new verification from an idempotent
// success, because auth.VerifyEmail returns the verified user in either case.
func ObserveEmailVerification(ctx context.Context) (context.Context, func() bool) {
	var written bool
	return context.WithValue(ctx, verificationWriteKey{}, &written), func() bool { return written }
}

func (provider Users) MarkEmailAsVerified(ctx context.Context, user *User) error {
	now := date.Now(ctx)
	updated, err := model.Query[User]().
		WhereEq("id", user.ID).
		WhereEq("email", user.Email).
		WhereNull("email_verified_at").
		Update(ctx, db.Values{"email_verified_at": now})
	if err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}
	if updated != 0 {
		if written, ok := ctx.Value(verificationWriteKey{}).(*bool); ok {
			*written = true
		}
		return nil
	}

	current, err := provider.Find(ctx, user.AuthIdentifier())
	if err != nil {
		return fmt.Errorf("check current email verification: %w", err)
	}
	if current == nil || current.Email != user.Email || !current.HasVerifiedEmail() {
		return auth.ErrInvalidVerificationLink
	}
	return nil
}
