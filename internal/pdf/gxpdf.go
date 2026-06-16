package pdf

import (
	"context"
	"fmt"
	"strconv"

	"pdf_builder_bench/internal/document"

	"github.com/coregx/gxpdf/builder"
)

type GxPDF struct {
	fontPath string
}

func NewGxPDF() *GxPDF {
	return &GxPDF{fontPath: "internal/fonts/Arial.ttf"}
}

func (g *GxPDF) Name() string {
	return "гхпдф"
}

func (g *GxPDF) Check() error {
	return nil
}

func (g *GxPDF) GenerateDocument(
	ctx context.Context,
	data document.Document,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := g.Check(); err != nil {
		return nil, err
	}

	doc := builder.NewBuilder(
		builder.WithPageSize(builder.A4),
		builder.WithMargins(
			builder.Mm(14),
			builder.Mm(14),
			builder.Mm(16),
			builder.Mm(14),
		),
		builder.WithTitle("Договор № "+data.Number),
		builder.WithAuthor("PDF document benchmark"),
		builder.WithFontFile("BenchmarkUnicode", g.fontPath),
		builder.WithDefaultFontFamily("BenchmarkUnicode"),
		builder.WithDefaultFontSize(9),
		builder.WithDefaultLineHeight(1.25),
	)

	var buildErr error

	doc.Page(func(page *builder.PageBuilder) {
		page.Content(func(content *builder.Container) {
			content.Text(
				"Договор № "+data.Number,
				builder.Bold(),
				builder.FontSize(16),
				builder.AlignCenter(),
			)
			content.Spacer(builder.Mm(3))

			content.Row(func(row *builder.RowBuilder) {
				row.Col(6, func(col *builder.ColBuilder) {
					col.Text("Дата: " + data.Date.Format("02.01.2006"))
				})
				row.Col(6, func(col *builder.ColBuilder) {
					col.Text("Санкт-Петербург", builder.AlignRight())
				})
			})
			content.Spacer(builder.Mm(3))

			content.Table(func(table *builder.TableBuilder) {
				table.Columns(builder.Fr(1), builder.Fr(1))
				table.Row(func(row *builder.TableRowBuilder) {
					row.Cell(func(cell *builder.CellBuilder) {
						addGxPDFParty(cell, "Исполнитель", data.Seller)
					}, gxPDFCellOptions()...)
					row.Cell(func(cell *builder.CellBuilder) {
						addGxPDFParty(cell, "Заказчик", data.Buyer)
					}, gxPDFCellOptions()...)
				})
			})

			content.Spacer(builder.Mm(5))
			content.Text("1. Предмет договора", builder.Bold(), builder.FontSize(12))
			content.Spacer(builder.Mm(1.5))
			content.Text(
				"Исполнитель оказывает услуги по перечню ниже. Количество строк зависит от данных, переданных генератору.",
			)
			content.Spacer(builder.Mm(3))

			content.Table(func(table *builder.TableBuilder) {
				table.Columns(
					builder.Fr(0.6),
					builder.Fr(2.2),
					builder.Fr(3.8),
					builder.Fr(0.8),
					builder.Fr(1.3),
					builder.Fr(1.3),
				)

				table.Header(func(row *builder.TableRowBuilder) {
					gxPDFHeaderCell(row, "№", builder.AlignCenter())
					gxPDFHeaderCell(row, "Наименование", builder.AlignLeft())
					gxPDFHeaderCell(row, "Описание", builder.AlignLeft())
					gxPDFHeaderCell(row, "Кол-во", builder.AlignRight())
					gxPDFHeaderCell(row, "Цена", builder.AlignRight())
					gxPDFHeaderCell(row, "Сумма", builder.AlignRight())
				}, builder.TableRowBg(builder.LightGray))

				for i, item := range data.Items {
					if i%50 == 0 {
						if err := ctx.Err(); err != nil {
							buildErr = err
							return
						}
					}

					item := item
					table.Row(func(row *builder.TableRowBuilder) {
						gxPDFBodyCell(row, strconv.Itoa(item.Number), builder.AlignCenter())
						gxPDFBodyCell(row, item.Name, builder.AlignLeft())
						gxPDFBodyCell(row, item.Description, builder.AlignLeft())
						gxPDFBodyCell(row, strconv.Itoa(item.Quantity), builder.AlignRight())
						gxPDFBodyCell(row, formatMoney(item.Price), builder.AlignRight())
						gxPDFBodyCell(row, formatMoney(item.Total), builder.AlignRight())
					})
				}
			})

			if buildErr != nil {
				return
			}

			content.Spacer(builder.Mm(3))
			addGxPDFTotal(content, "Сумма", formatMoney(data.Subtotal), false)
			addGxPDFTotal(content, "НДС 20%", formatMoney(data.Tax), false)
			addGxPDFTotal(content, "Итого", formatMoney(data.Total), true)

			content.Spacer(builder.Mm(4))
			content.Text("2. Условия", builder.Bold(), builder.FontSize(12))
			content.Spacer(builder.Mm(1.5))
			for i, term := range data.Terms {
				content.Text(fmt.Sprintf("%d. %s", i+1, term), builder.LineHeight(1.35))
				content.Spacer(builder.Mm(1))
			}

			content.Spacer(builder.Mm(6))
			content.KeepTogether(func(signatures *builder.Container) {
				signatures.Row(func(row *builder.RowBuilder) {
					row.Col(6, func(col *builder.ColBuilder) {
						col.Text("Исполнитель", builder.Bold())
						col.Spacer(builder.Mm(8))
						col.Text("____________________ / ____________")
					})
					row.Col(6, func(col *builder.ColBuilder) {
						col.Text("Заказчик", builder.Bold())
						col.Spacer(builder.Mm(8))
						col.Text("____________________ / ____________")
					})
				})
			})
		})

		page.Footer(func(footer *builder.Container) {
			footer.PageNumber(
				builder.PageNum+" / "+builder.TotalPages,
				builder.AlignCenter(),
				builder.FontSize(8),
				builder.TextColor(builder.Gray),
			)
		})
	})

	if buildErr != nil {
		return nil, buildErr
	}

	result, err := doc.Build()
	if err != nil {
		return nil, fmt.Errorf("build GxPDF document: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func addGxPDFParty(cell *builder.CellBuilder, title string, party document.Party) {
	cell.Text(title, builder.Bold())
	cell.Text(party.Name)
	cell.Text("ИНН " + party.INN + ", КПП " + party.KPP)
	cell.Text(party.Address)
	cell.Text(party.Bank)
	cell.Text("р/с " + party.Account)
}

func gxPDFHeaderCell(
	row *builder.TableRowBuilder,
	value string,
	alignment builder.TextOption,
) {
	row.Cell(func(cell *builder.CellBuilder) {
		cell.Text(value, builder.Bold(), builder.FontSize(7.5), alignment)
	}, gxPDFCellOptions()...)
}

func gxPDFBodyCell(
	row *builder.TableRowBuilder,
	value string,
	alignment builder.TextOption,
) {
	row.Cell(func(cell *builder.CellBuilder) {
		cell.Text(value, builder.FontSize(7.2), builder.LineHeight(1.2), alignment)
	}, gxPDFCellOptions()...)
}

func gxPDFCellOptions() []builder.CellOption {
	return []builder.CellOption{
		builder.CellPadding(builder.Pt(3)),
		builder.CellBorder(builder.Gray, 0.35),
		builder.CellVAlignTop(),
	}
}

func addGxPDFTotal(
	content *builder.Container,
	label string,
	value string,
	bold bool,
) {
	content.Row(func(row *builder.RowBuilder) {
		row.Col(8, func(_ *builder.ColBuilder) {})
		row.Col(2, func(col *builder.ColBuilder) {
			opts := []builder.TextOption{builder.AlignRight(), builder.FontSize(8.5)}
			if bold {
				opts = append(opts, builder.Bold())
			}
			col.Text(label, opts...)
		})
		row.Col(2, func(col *builder.ColBuilder) {
			opts := []builder.TextOption{builder.AlignRight(), builder.FontSize(8.5)}
			if bold {
				opts = append(opts, builder.Bold())
			}
			col.Text(value, opts...)
		})
	})
}
