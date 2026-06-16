package pdf

import (
	"context"
	"fmt"
	"github.com/boxesandglue/boxesandglue/frontend"
	"os"
	"path/filepath"

	bagmedocument "github.com/boxesandglue/bagme/document"
)

type Bagme struct{}

func NewBagme() *Bagme {
	return &Bagme{}
}

func (b *Bagme) Name() string {
	return "bagme"
}

func (b *Bagme) Check() error {
	return nil
}

func (b *Bagme) Generate(ctx context.Context, source []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tempDir, err := os.MkdirTemp("", "pdf-bagme-*")
	if err != nil {
		return nil, fmt.Errorf("create Bagme temporary directory: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tempDir)
	}()

	outputPath := filepath.Join(tempDir, "document.pdf")
	doc, err := bagmedocument.New(outputPath)
	if err != nil {
		return nil, fmt.Errorf("create Bagme document: %w", err)
	}
	family := doc.Frontend.NewFontFamily("BenchmarkUnicode")

	err = family.AddMember(
		&frontend.FontSource{
			Location: "/System/Library/Fonts/Supplemental/Arial.ttf",
		},
		frontend.FontWeight400,
		frontend.FontStyleNormal,
	)
	if err != nil {
		return nil, fmt.Errorf("err add member: %w", err)
	}

	err = doc.AddCSS(`
	body {
		font-family: BenchmarkUnicode;
 		font-size: 11pt;
	}`)
	if err != nil {
		return nil, fmt.Errorf("err add css: %w", err)
	}
	doc.Title = "PDF document benchmark"
	doc.Author = "PDF document benchmark"
	doc.Language = "ru"

	if err := doc.RenderPages(string(source)); err != nil {
		_ = doc.Finish()
		return nil, fmt.Errorf("render HTML with Bagme: %w", err)
	}
	if err := doc.Finish(); err != nil {
		return nil, fmt.Errorf("finish Bagme document: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("read Bagme PDF: %w", err)
	}

	return result, nil
}
