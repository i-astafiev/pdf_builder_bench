package pdf

import (
	"bytes"
	"context"
	"fmt"
	"github.com/carlos7ags/folio/document"
	foliohtml "github.com/carlos7ags/folio/html"
)

type Folio struct {
	fallbackFontPath string
}

func NewFolio() *Folio {
	return &Folio{
		fallbackFontPath: "internal/fonts/Arial.ttf",
	}
}

func (f *Folio) Name() string {
	return "фолио"
}

func (f *Folio) Generate(ctx context.Context, source []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var options *foliohtml.Options
	if f.fallbackFontPath != "" {
		options = &foliohtml.Options{
			FallbackFontPath: f.fallbackFontPath,
		}
	}

	converted, err := foliohtml.ConvertFull(string(source), options)
	if err != nil {
		return nil, fmt.Errorf("фолио конверт хтмл: %w", err)
	}

	doc := document.NewDocument(document.PageSizeA4)
	if err := doc.AddConvertResult(converted); err != nil {
		return nil, fmt.Errorf("фолио эдд конверт хтмл: %w", err)
	}

	var out bytes.Buffer
	if _, err := doc.WriteTo(&out); err != nil {
		return nil, fmt.Errorf("фолмо записывает в пдф: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

func (f *Folio) Check() error {
	return nil
}
