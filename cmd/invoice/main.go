package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	//invoice := document.SampleInvoice()
	//renderer := doctemplate.NewInvoiceGenerator()
	//
	//ctx := context.Background()
	//
	//docx, err := renderer.GenerateInvoiceDOCX(ctx, invoice)
	//if err != nil {
	//	log.Fatal("ошибочка", err)
	//}
	//
	//g := pdf.NewGotenberg("")
	//
	//pdfX, err := g.GenerateOffice(ctx, docx)
	//if err != nil {
	//	log.Fatal("ошибочка при генеринге", err)
	//}
	//
	//err = savePDF("docx-1", pdfX, "docx-1.pdf")
	//if err != nil {
	//	log.Fatal("ошибочка при сохранении", err)
	//}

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
