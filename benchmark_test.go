package pdfhtmlbench_test

import (
	"context"
	"fmt"
	"pdf_builder_bench/internal/doctemplate"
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

func BenchmarkDocToPDF(b *testing.B) {
	renderer, err := htmltemplate.New()
	if err != nil {
		b.Fatal(err)
	}

	generators := []pdf.DocumentGenerator{
		pdf.NewMaroto(),
		//pdf.NewGxPDF(),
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

//func BenchmarkInvoiceToPDF(b *testing.B) {
//	renderer, err := htmltemplate.NewInvoice()
//	if err != nil {
//		b.Fatal(err)
//	}
//
//	generators := []pdf.DocumentGenerator{
//		pdf.NewMaroto(),
//		pdf.NewGxPDF(),
//		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewFolio()),
//		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewBagme()),
//		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewChrome("")),
//		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewGotenberg("")),
//		pdf.NewHTMLDocumentGenerator(renderer, pdf.NewLibreOffice("")),
//	}
//
//	for _, generator := range generators {
//		generator := generator
//
//		b.Run(generator.Name(), func(b *testing.B) {
//			if err := generator.Check(); err != nil {
//				b.Skip(err)
//			}
//
//			for _, rows := range []int{10, 100, 500} {
//				data := document.SampleInvoice()
//
//				b.Run(fmt.Sprintf("rows_%d", rows), func(b *testing.B) {
//					b.ReportAllocs()
//					b.ResetTimer()
//
//					for i := 0; i < b.N; i++ {
//						ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
//						result, err := generator.GenerateInvoice(ctx, data)
//						cancel()
//						if err != nil {
//							b.Fatal(err)
//						}
//						resultSink = result
//					}
//
//					b.ReportMetric(float64(len(resultSink))/1024, "KiB/pdf")
//				})
//			}
//		})
//	}
//}

func BenchmarkInvoiceToPDF(b *testing.B) {
	renderer, err := htmltemplate.NewInvoice()
	if err != nil {
		b.Fatal(err)
	}

	generators := []pdf.DocumentGenerator{
		pdf.NewMaroto(),
		//pdf.NewGxPDF(),
		//pdf.NewHTMLDocumentGenerator(renderer, pdf.NewFolio()),
		//pdf.NewHTMLDocumentGenerator(renderer, pdf.NewBagme()),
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

			for _, docs := range []int{1, 5, 10, 50} {
				b.Run(fmt.Sprintf("docs_%d", docs), func(b *testing.B) {
					b.ReportAllocs()

					var totalSize int64
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						for j := 0; j < docs; j++ {
							data := document.SampleInvoice()
							ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
							result, err := generator.GenerateInvoice(ctx, data)
							cancel()
							if err != nil {
								b.Fatal(err)
							}
							totalSize += int64(len(result))
							resultSink = result
						}
					}

					avgSize := float64(totalSize) / float64(b.N*docs) / 1024.0
					b.ReportMetric(avgSize, "KiB/pdf")
				})
			}
		})
	}
}

func BenchmarkDocXToPDF(b *testing.B) {
	renderer := doctemplate.NewInvoiceGenerator()

	generators := []pdf.DocumentGenerator{
		pdf.NewMaroto(),
		//pdf.NewGxPDF(),
		pdf.NewDocumentGenerator(renderer, pdf.NewGotenberg("")),
		pdf.NewDocumentGenerator(renderer, pdf.NewLibreOffice("")),
	}

	for _, generator := range generators {
		generator := generator

		b.Run(generator.Name(), func(b *testing.B) {
			if err := generator.Check(); err != nil {
				b.Skip(err)
			}

			for _, docs := range []int{1, 5, 10, 50} {
				b.Run(fmt.Sprintf("docs_%d", docs), func(b *testing.B) {
					b.ReportAllocs()

					var totalSize int64
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						for j := 0; j < docs; j++ {
							data := document.SampleInvoice()
							ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
							result, err := generator.GenerateInvoiceOffice(ctx, data)
							cancel()
							if err != nil {
								b.Fatal(err)
							}
							totalSize += int64(len(result))
							resultSink = result
						}
					}

					avgSize := float64(totalSize) / float64(b.N*docs) / 1024.0
					b.ReportMetric(avgSize, "KiB/pdf")
				})
			}
		})
	}
}
