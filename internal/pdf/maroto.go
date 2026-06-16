package pdf

import (
	"context"
	"errors"
	"fmt"
	"github.com/johnfercher/maroto/v2"
	"pdf_builder_bench/internal/document"
	"strconv"

	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/border"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"github.com/johnfercher/maroto/v2/pkg/repository"
)

type Maroto struct {
	fontPath string
}

func NewMaroto() *Maroto {
	return &Maroto{fontPath: "internal/fonts/Arial.ttf"}
}

func (m *Maroto) Name() string {
	return "марото"
}

func (m *Maroto) Check() error {
	if m.fontPath == "" {
		return errors.New("не найден путь до файла")
	}

	return nil
}

func (m *Maroto) GenerateDocument(
	ctx context.Context,
	data document.Document,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := m.Check(); err != nil {
		return nil, err
	}

	fonts, err := repository.New().
		AddUTF8Font("BenchmarkUnicode", fontstyle.Normal, m.fontPath).
		Load()
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки шрифта: %w", err)
	}

	cfg := config.NewBuilder().
		WithLeftMargin(14).
		WithTopMargin(14).
		WithRightMargin(14).
		WithBottomMargin(16).
		WithCustomFonts(fonts).
		WithDefaultFont(&props.Font{
			Family: "BenchmarkUnicode",
			Style:  fontstyle.Normal,
			Size:   9,
		}).
		Build()

	mrt := maroto.New(cfg)

	mrt.AddRows(
		text.NewRow(13, "Договор № "+data.Number, props.Text{
			Size:  16,
			Align: align.Center,
			Top:   3,
		}),
	)

	mrt.AddRow(7,
		text.NewCol(6, "Дата: "+data.Date.Format("02.01.2006"), props.Text{Size: 9, Top: 2}),
		text.NewCol(6, "Санкт-Петербург", props.Text{Size: 9, Top: 2, Align: align.Right}),
	)

	partyStyle := &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.15,
	}

	mrt.AddRows(
		row.New(35).Add(
			text.NewCol(6, formatParty("Исполнитель", data.Seller), props.Text{
				Size:            8.5,
				Top:             2,
				Left:            2,
				Right:           2,
				VerticalPadding: 0.4,
			}).WithStyle(partyStyle),
			text.NewCol(6, formatParty("Заказчик", data.Buyer), props.Text{
				Size:            8.5,
				Top:             2,
				Left:            2,
				Right:           2,
				VerticalPadding: 0.4,
			}).WithStyle(partyStyle),
		),
	)

	mrt.AddRows(
		text.NewRow(10, "1. Предмет договора", props.Text{Size: 12, Top: 4}),
		text.NewAutoRow(
			"Исполнитель оказывает услуги по перечню ниже. Количество строк зависит от данных, переданных генератору.",
			props.Text{Size: 9, Top: 1, Bottom: 2},
		),
	)

	addMarotoTableHeader(mrt)

	for i, item := range data.Items {
		if i%50 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		mrt.AddAutoRow(
			tableCol(1, strconv.Itoa(item.Number), align.Center),
			tableCol(2, item.Name, align.Left),
			tableCol(4, item.Description, align.Left),
			tableCol(1, strconv.Itoa(item.Quantity), align.Right),
			tableCol(2, formatMoney(item.Price), align.Right),
			tableCol(2, formatMoney(item.Total), align.Right),
		)
	}

	mrt.AddRows(
		row.New(7).Add(
			text.NewCol(8, ""),
			text.NewCol(2, "Сумма", props.Text{Size: 8, Top: 2, Align: align.Right}),
			text.NewCol(2, formatMoney(data.Subtotal), props.Text{Size: 8, Top: 2, Align: align.Right}),
		),
		row.New(7).Add(
			text.NewCol(8, ""),
			text.NewCol(2, "НДС 20%", props.Text{Size: 8, Top: 2, Align: align.Right}),
			text.NewCol(2, formatMoney(data.Tax), props.Text{Size: 8, Top: 2, Align: align.Right}),
		),
		row.New(8).Add(
			text.NewCol(8, ""),
			text.NewCol(2, "Итого", props.Text{Size: 10, Top: 2, Align: align.Right}),
			text.NewCol(2, formatMoney(data.Total), props.Text{Size: 10, Top: 2, Align: align.Right}),
		),
		text.NewRow(10, "2. Условия", props.Text{Size: 12, Top: 4}),
	)

	for i, term := range data.Terms {
		mrt.AddRows(text.NewAutoRow(
			fmt.Sprintf("%d. %s", i+1, term),
			props.Text{Size: 9, Left: 2, Right: 2, Top: 1, Bottom: 1},
		))
	}

	mrt.AddRows(
		row.New(25).Add(
			text.NewCol(6, "Исполнитель\n\n____________________ / ____________", props.Text{
				Size: 9,
				Top:  5,
			}),
			text.NewCol(6, "Заказчик\n\n____________________ / ____________", props.Text{
				Size: 9,
				Top:  5,
			}),
		),
	)

	generated, err := mrt.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate Maroto PDF: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return generated.GetBytes(), nil
}

func addMarotoTableHeader(m core.Maroto) {
	headerStyle := &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.2,
		BackgroundColor: &props.Color{Red: 235, Green: 235, Blue: 235},
	}

	m.AddRow(10,
		text.NewCol(1, "№", props.Text{Size: 8, Top: 3, Align: align.Center}).WithStyle(headerStyle),
		text.NewCol(2, "Наименование", props.Text{Size: 8, Top: 3}).WithStyle(headerStyle),
		text.NewCol(4, "Описание", props.Text{Size: 8, Top: 3}).WithStyle(headerStyle),
		text.NewCol(1, "Кол-во", props.Text{Size: 8, Top: 3, Align: align.Right}).WithStyle(headerStyle),
		text.NewCol(2, "Цена", props.Text{Size: 8, Top: 3, Align: align.Right}).WithStyle(headerStyle),
		text.NewCol(2, "Сумма", props.Text{Size: 8, Top: 3, Align: align.Right}).WithStyle(headerStyle),
	)
}

func tableCol(size int, value string, alignment align.Type) core.Col {
	style := &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.1,
	}

	return text.NewCol(size, value, props.Text{
		Size:            7.5,
		Align:           alignment,
		Top:             1.5,
		Bottom:          1.5,
		Left:            1,
		Right:           1,
		VerticalPadding: 0.3,
	}).WithStyle(style)
}
