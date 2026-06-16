package pdf

import "context"

type Generator interface {
	Name() string
	Check() error
	Generate(ctx context.Context, html []byte) ([]byte, error)
}
