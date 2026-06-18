package pdf

import "context"

type Generator interface {
	Name() string
	Check() error
	Generate(ctx context.Context, html []byte) ([]byte, error)
	//GenerateOffice(ctx context.Context, docx []byte) ([]byte, error)
}

type GeneratorOffice interface {
	Name() string
	Check() error
	//Generate(ctx context.Context, html []byte) ([]byte, error)
	GenerateOffice(ctx context.Context, docx []byte) ([]byte, error)
}
