package models

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Users struct {
	auth.ModelUsers[User]
}

var ErrPasswordResetEmailChanged = errors.New("the password reset email is no longer current")

type passwordResetEmailCheckKey struct{}

// WithPasswordResetEmailCheck restricts the password write to the email the reset broker validated.
func WithPasswordResetEmailCheck(ctx context.Context) context.Context {
	return context.WithValue(ctx, passwordResetEmailCheckKey{}, true)
}

func (provider Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	if ctx.Value(passwordResetEmailCheckKey{}) == nil {
		return provider.ModelUsers.UpdatePassword(ctx, user, hash)
	}

	updated, err := model.Query[User]().
		WhereEq("id", user.ID).
		WhereEq("email", user.Email).
		Update(ctx, db.Values{"password": hash})
	if err != nil {
		return fmt.Errorf("update password for reset: %w", err)
	}
	if updated == 0 {
		return ErrPasswordResetEmailChanged
	}
	user.Password = hash
	return nil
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
