package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"pdf_builder_bench/internal/document"
	"pdf_builder_bench/internal/htmltemplate"
	"pdf_builder_bench/internal/pdf"
)

func main() {
	//rows := 10
	outDir := "output"

	renderer, err := htmltemplate.NewInvoice()
	if err != nil {
		log.Fatalf("create HTML renderer: %v", err)
	}

	data := document.SampleInvoice()
	html, err := renderer.RenderInvoice(data)
	if err != nil {
		log.Fatalf("render HTML: %v", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}

	htmlPath := filepath.Join(outDir, fmt.Sprintf("invoice-%d-rows.html", "1"))
	if err := os.WriteFile(htmlPath, html, 0o644); err != nil {
		log.Fatalf("write HTML preview: %v", err)
	}
	log.Printf("HTML: %s", htmlPath)

	generators := []pdf.DocumentGenerator{
		pdf.NewMaroto(),
		//pdf.NewGxPDF(),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewFolio()),
		//pdf.NewHTMLDocumentGenerator(renderer, pdf.NewBagme()),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewChrome("")),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewGotenberg("")),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewLibreOffice("")),
	}

	generated := 0

	for _, generator := range generators {
		if err := generator.Check(); err != nil {
			log.Printf("пропустили %s: %v", generator.Name(), err)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		filename := filepath.Join(
			outDir,
			fmt.Sprintf("document-%d-rows-%s.pdf", "1", generator.Name()),
		)

		err := pdf.GenerateInvoiceToFile(ctx, generator, data, filename)
		cancel()
		if err != nil {
			log.Printf("ошибка %s: %v", generator.Name(), err)
			continue
		}

		generated++
		log.Printf("пдф:  %s", filename)
	}

	if generated == 0 {
		log.Fatal("не сгенерировались пдфы")
	}
}
