package pdf

import (
	"context"
	"fmt"

	"pdf_builder_bench/internal/document"
	"pdf_builder_bench/internal/htmltemplate"
)

type DocumentGenerator interface {
	Name() string
	Check() error
	GenerateDocument(ctx context.Context, data document.Document) ([]byte, error)
}

type HTMLDocumentGenerator struct {
	renderer  *htmltemplate.Renderer
	generator Generator
}

func NewHTMLDocumentGenerator(
	renderer *htmltemplate.Renderer,
	generator Generator,
) *HTMLDocumentGenerator {
	return &HTMLDocumentGenerator{
		renderer:  renderer,
		generator: generator,
	}
}

func (g *HTMLDocumentGenerator) Name() string {
	return g.generator.Name()
}

func (g *HTMLDocumentGenerator) Check() error {
	return g.generator.Check()
}

func (g *HTMLDocumentGenerator) GenerateDocument(
	ctx context.Context,
	data document.Document,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	html, err := g.renderer.Render(data)
	if err != nil {
		return nil, fmt.Errorf("рендерим хтмл для %s: %w", g.Name(), err)
	}

	return g.generator.Generate(ctx, html)
}
