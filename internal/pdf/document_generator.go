package pdf

import (
	"context"
	"fmt"
	"pdf_builder_bench/internal/doctemplate"

	"pdf_builder_bench/internal/document"
	"pdf_builder_bench/internal/htmltemplate"
)

type DocumentGenerator interface {
	Name() string
	Check() error
	GenerateDocument(ctx context.Context, data document.Document) ([]byte, error)
	GenerateInvoice(ctx context.Context, data document.Invoice) ([]byte, error)
	//GenerateInvoice(ctx context.Context, data document.Invoice) ([]byte, error)
	GenerateInvoiceOffice(
		ctx context.Context,
		data document.Invoice,
	) ([]byte, error)
}

type HTMLDocumentGenerator struct {
	rendererHTML    *htmltemplate.Renderer
	rendererInvoice *doctemplate.Generator
	generator       Generator
	generatorOf     GeneratorOffice
}

func NewHTMLDocumentGenerator(
	renderer *htmltemplate.Renderer,
	generator Generator,
) *HTMLDocumentGenerator {
	return &HTMLDocumentGenerator{
		rendererHTML: renderer,
		generator:    generator,
	}
}

func NewDocumentGenerator(
	rendererInvoice *doctemplate.Generator,
	generator GeneratorOffice,
) *HTMLDocumentGenerator {
	return &HTMLDocumentGenerator{
		rendererInvoice: rendererInvoice,
		generatorOf:     generator,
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

	html, err := g.rendererHTML.Render(data)
	if err != nil {
		return nil, fmt.Errorf("рендерим хтмл для %s: %w", g.Name(), err)
	}

	return g.generator.Generate(ctx, html)
}

func (g *HTMLDocumentGenerator) GenerateInvoice(
	ctx context.Context,
	data document.Invoice,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	html, err := g.rendererHTML.RenderInvoice(data)
	if err != nil {
		return nil, fmt.Errorf("рендерим хтмл для %s: %w", g.Name(), err)
	}

	return g.generator.Generate(ctx, html)
}

func (g *HTMLDocumentGenerator) GenerateInvoiceOffice(
	ctx context.Context,
	data document.Invoice,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	docx, err := g.rendererInvoice.GenerateInvoiceDOCX(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("рендерим хтмл для %s: %w", g.Name(), err)
	}

	return g.generatorOf.GenerateOffice(ctx, docx)
}
