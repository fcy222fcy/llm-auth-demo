package moderation

import (
	"context"
	"errors"
)

var ErrRejected = errors.New("moderation rejected")
var ErrInvalidResponse = errors.New("invalid moderation response")

type Decision struct {
	Allowed          bool
	Category, Reason string
}
type Moderator interface {
	Moderate(context.Context, string) (Decision, error)
}
type Fake struct{}

func (Fake) Moderate(_ context.Context, name string) (Decision, error) {
	return Decision{Allowed: name != "bad-user", Category: "none", Reason: "fake provider"}, nil
}
