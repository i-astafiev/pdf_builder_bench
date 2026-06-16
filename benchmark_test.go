package pdfhtmlbench_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pdf_builder_bench/internal/document"
	"pdf_builder_bench/internal/htmltemplate"
	"pdf_builder_bench/internal/pdf"
)

var resultSink []byte

func BenchmarkRenderHTML(b *testing.B) {
	renderer, err := htmltemplate.New()
	if err != nil {
		b.Fatal(err)
	}

	for _, rows := range []int{10, 100, 500} {
		data := document.Sample(rows)

		b.Run(fmt.Sprintf("rows_%d", rows), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				result, err := renderer.Render(data)
				if err != nil {
					b.Fatal(err)
				}
				resultSink = result
			}

			b.ReportMetric(float64(len(resultSink))/1024, "KiB/html")
		})
	}
}

func BenchmarkDataToPDF(b *testing.B) {
	renderer, err := htmltemplate.New()
	if err != nil {
		b.Fatal(err)
	}

	generators := []pdf.DocumentGenerator{
		pdf.NewMaroto(),
		pdf.NewGxPDF(),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewFolio()),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewBagme()),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewChrome("")),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewGotenberg("")),
		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewLibreOffice("")),
	}

	for _, generator := range generators {
		generator := generator

		b.Run(generator.Name(), func(b *testing.B) {
			if err := generator.Check(); err != nil {
				b.Skip(err)
			}

			for _, rows := range []int{10, 100, 500} {
				data := document.Sample(rows)

				b.Run(fmt.Sprintf("rows_%d", rows), func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
						result, err := generator.GenerateDocument(ctx, data)
						cancel()
						if err != nil {
							b.Fatal(err)
						}
						resultSink = result
					}

					b.ReportMetric(float64(len(resultSink))/1024, "KiB/pdf")
				})
			}
		})
	}
}
