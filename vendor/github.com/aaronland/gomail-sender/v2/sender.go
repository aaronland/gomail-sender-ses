package sender

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/aaronland/gomail/v2"
)

var registry = roster.NewRegistry[gomail.Sender]()

type SenderInitializationFunc = roster.Factory[gomail.Sender]

func MustRegisterSender(ctx context.Context, scheme string, fn SenderInitializationFunc) {

	err := RegisterSender(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

func RegisterSender(ctx context.Context, scheme string, fn SenderInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

func NewSender(ctx context.Context, uri string) (gomail.Sender, error) {
	return registry.New(ctx, uri)
}

func Schemes() []string {
	return registry.Schemes(context.Background())
}
