package pdf

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"pdf_builder_bench/internal/document"
)

func GenerateToFile(
	ctx context.Context,
	generator Generator,
	html []byte,
	filename string,
) error {
	result, err := generator.Generate(ctx, html)
	if err != nil {
		return fmt.Errorf("generate PDF with %s: %w", generator.Name(), err)
	}

	return savePDF(generator.Name(), result, filename)
}

func GenerateDocumentToFile(
	ctx context.Context,
	generator DocumentGenerator,
	data document.Document,
	filename string,
) error {
	result, err := generator.GenerateDocument(ctx, data)
	if err != nil {
		return fmt.Errorf("generate PDF with %s: %w", generator.Name(), err)
	}

	return savePDF(generator.Name(), result, filename)
}

func GenerateInvoiceToFile(
	ctx context.Context,
	generator DocumentGenerator,
	data document.Invoice,
	filename string,
) error {
	result, err := generator.GenerateInvoice(ctx, data)
	if err != nil {
		return fmt.Errorf("generate PDF with %s: %w", generator.Name(), err)
	}

	return savePDF(generator.Name(), result, filename)
}

func savePDF(generatorName string, result []byte, filename string) error {
	if !bytes.HasPrefix(result, []byte("%PDF-")) {
		return fmt.Errorf("%s returned invalid PDF data", generatorName)
	}

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".pdf-preview-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary PDF: %w", err)
	}
	tmpName := tmp.Name()

	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	if err := tmp.Chmod(0o644); err != nil {
		return fmt.Errorf("set PDF permissions: %w", err)
	}
	if _, err := tmp.Write(result); err != nil {
		return fmt.Errorf("write PDF: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync PDF: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close PDF: %w", err)
	}
	if err := os.Rename(tmpName, filename); err != nil {
		return fmt.Errorf("save PDF as %s: %w", filename, err)
	}

	return nil
}
