package pdf

import (
	"context"
	"errors"
	"fmt"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	marotoimage "github.com/johnfercher/maroto/v2/pkg/components/image"
	"github.com/johnfercher/maroto/v2/pkg/consts/extension"
	"github.com/skip2/go-qrcode"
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

func (m *Maroto) GenerateInvoiceOffice(
	ctx context.Context,
	data document.Invoice,
) ([]byte, error) {
	return m.GenerateInvoice(ctx, data)
}

func (m *Maroto) GenerateInvoice(
	ctx context.Context,
	data document.Invoice,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if data.Number == "" {
		return nil, errors.New("не указан номер счета")
	}

	if len(data.Items) == 0 {
		return nil, errors.New("в счете отсутствуют позиции")
	}

	if data.QRPayload == "" {
		return nil, errors.New("invoice QR payload is empty")
	}

	qrPNG, err := qrcode.Encode(
		data.QRPayload,
		qrcode.Medium,
		512,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"генерация QR-кода: %w",
			err,
		)
	}

	mrt, err := m.newDocument()
	if err != nil {
		return nil, err
	}

	addInvoiceTitle(mrt, data)
	addInvoiceParties(mrt, data)
	addInvoiceBankDetails(mrt, data)
	addInvoiceTableHeader(mrt)

	var subtotal int64

	for index, item := range data.Items {
		if index%50 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		subtotal += item.Total

		addInvoiceItem(
			mrt,
			index,
			item,
		)
	}

	total := data.TotalKopecks
	if total == 0 {
		total = subtotal
	}

	addInvoiceTotals(
		mrt,
		subtotal,
		data.TaxKopecks,
		total,
	)

	addInvoicePurpose(mrt, data.Purpose)
	addInvoiceQR(mrt, qrPNG)
	addInvoiceSignatures(mrt, data)

	generated, err := mrt.Generate()
	if err != nil {
		return nil, fmt.Errorf(
			"генерация счета через Maroto: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := generated.GetBytes()

	if len(result) < 5 || string(result[:5]) != "%PDF-" {
		return nil, errors.New(
			"Maroto вернул некорректный PDF",
		)
	}

	return result, nil
}

func (m *Maroto) newDocument() (core.Maroto, error) {
	if err := m.Check(); err != nil {
		return nil, err
	}

	fonts, err := repository.New().
		AddUTF8Font(
			"BenchmarkUnicode",
			fontstyle.Normal,
			m.fontPath,
		).
		Load()
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка загрузки шрифта: %w",
			err,
		)
	}

	cfg := config.NewBuilder().
		WithLeftMargin(15).
		WithTopMargin(12).
		WithRightMargin(15).
		WithBottomMargin(12).
		WithCustomFonts(fonts).
		WithDefaultFont(&props.Font{
			Family: "BenchmarkUnicode",
			Style:  fontstyle.Normal,
			Size:   9,
		}).
		WithCompression(true).
		Build()

	return maroto.New(cfg), nil
}

func addInvoiceTitle(
	m core.Maroto,
	data document.Invoice,
) {
	m.AddRows(
		text.NewRow(
			14,
			fmt.Sprintf(
				"СЧЕТ НА ОПЛАТУ № %s от %s",
				data.Number,
				data.Date.Format("02.01.2006"),
			),
			props.Text{
				Size:  16,
				Align: align.Center,
				Top:   3,
			},
		),
		row.New(4),
	)
}

func addInvoiceParties(
	m core.Maroto,
	data document.Invoice,
) {
	m.AddRows(
		text.NewAutoRow(
			fmt.Sprintf(
				"Поставщик: %s, ИНН %s, КПП %s",
				data.SellerName,
				data.SellerINN,
				data.SellerKPP,
			),
			invoiceBodyText(),
		),
		text.NewAutoRow(
			data.SellerAddress,
			invoiceBodyText(),
		),
		row.New(2),

		text.NewAutoRow(
			fmt.Sprintf(
				"Покупатель: %s, ИНН %s, КПП %s",
				data.BuyerName,
				data.BuyerINN,
				data.BuyerKPP,
			),
			invoiceBodyText(),
		),
		text.NewAutoRow(
			data.BuyerAddress,
			invoiceBodyText(),
		),
		row.New(3),
	)
}

func addInvoiceBankDetails(
	m core.Maroto,
	data document.Invoice,
) {
	addInvoiceBankRow(
		m,
		"Банк получателя",
		data.SellerBank,
	)

	addInvoiceBankRow(
		m,
		"Расчетный счет",
		data.SellerAccount,
	)

	addInvoiceBankRow(
		m,
		"БИК",
		data.SellerBIK,
	)

	addInvoiceBankRow(
		m,
		"Корр. счет",
		data.SellerCorrAccount,
	)

	m.AddRows(row.New(4))
}

func addInvoiceBankRow(
	m core.Maroto,
	label string,
	value string,
) {
	m.AddAutoRow(
		text.NewCol(
			4,
			label,
			props.Text{
				Size:  8.5,
				Top:   2,
				Left:  2,
				Right: 2,
			},
		).WithStyle(invoiceLabelCell()),

		text.NewCol(
			8,
			value,
			props.Text{
				Size:  8.5,
				Top:   2,
				Left:  2,
				Right: 2,
			},
		).WithStyle(invoiceBorderedCell()),
	)
}

func addInvoiceTableHeader(m core.Maroto) {
	style := invoiceHeaderCell()

	m.AddRow(
		10,
		text.NewCol(
			1,
			"№",
			invoiceHeaderText(align.Center),
		).WithStyle(style),

		text.NewCol(
			5,
			"Наименование",
			invoiceHeaderText(align.Center),
		).WithStyle(invoiceHeaderCell()),

		text.NewCol(
			1,
			"Кол-во",
			invoiceHeaderText(align.Center),
		).WithStyle(invoiceHeaderCell()),

		text.NewCol(
			1,
			"Ед.",
			invoiceHeaderText(align.Center),
		).WithStyle(invoiceHeaderCell()),

		text.NewCol(
			2,
			"Цена",
			invoiceHeaderText(align.Right),
		).WithStyle(invoiceHeaderCell()),

		text.NewCol(
			2,
			"Сумма",
			invoiceHeaderText(align.Right),
		).WithStyle(invoiceHeaderCell()),
	)
}

func addInvoiceItem(
	m core.Maroto,
	index int,
	item document.Item,
) {
	number := item.Number
	if number <= 0 {
		number = index + 1
	}

	name := item.Name

	if item.Description != "" {
		name += "\n" + item.Description
	}

	m.AddAutoRow(
		invoiceTableCol(
			1,
			strconv.Itoa(number),
			align.Center,
		),
		invoiceTableCol(
			5,
			name,
			align.Left,
		),
		invoiceTableCol(
			1,
			strconv.Itoa(item.Quantity),
			align.Center,
		),
		invoiceTableCol(
			1,
			"шт.",
			align.Center,
		),
		invoiceTableCol(
			2,
			formatMoney(item.Price),
			align.Right,
		),
		invoiceTableCol(
			2,
			formatMoney(item.Total),
			align.Right,
		),
	)
}

func addInvoiceTotals(
	m core.Maroto,
	subtotal int64,
	tax int64,
	total int64,
) {
	m.AddRows(
		invoiceTotalRow(
			"Итого:",
			formatMoney(subtotal),
		),
		invoiceTotalRow(
			"В том числе НДС:",
			formatMoney(tax),
		),
		invoiceTotalRow(
			"Всего к оплате:",
			formatMoney(total),
		),
		row.New(4),
	)
}

func invoiceTotalRow(
	label string,
	value string,
) core.Row {
	return row.New(8).Add(
		text.NewCol(
			10,
			label,
			props.Text{
				Size:  9,
				Top:   2,
				Right: 2,
				Align: align.Right,
			},
		).WithStyle(invoiceBorderedCell()),

		text.NewCol(
			2,
			value,
			props.Text{
				Size:  9,
				Top:   2,
				Right: 2,
				Align: align.Right,
			},
		).WithStyle(invoiceBorderedCell()),
	)
}

func addInvoicePurpose(
	m core.Maroto,
	purpose string,
) {
	m.AddRows(
		text.NewAutoRow(
			"Назначение платежа: "+purpose,
			props.Text{
				Size:   9,
				Top:    1,
				Bottom: 2,
				Left:   1,
				Right:  1,
			},
		),
		row.New(3),
	)
}

func addInvoiceQR(
	m core.Maroto,
	qrPNG []byte,
) {
	qrImage := marotoimage.NewFromBytes(
		qrPNG,
		extension.Png,
		props.Rect{
			Percent: 80,
			Center:  true,
		},
	)

	m.AddRows(
		row.New(45).Add(
			text.NewCol(
				8,
				"Оплата по QR-коду\n\n"+
					"QR содержит платежные реквизиты "+
					"и назначение платежа.",
				props.Text{
					Size:  10,
					Top:   10,
					Left:  2,
					Right: 2,
				},
			),

			col.New(4).Add(qrImage),
		),
		row.New(5),
	)
}

func addInvoiceSignatures(
	m core.Maroto,
	data document.Invoice,
) {
	m.AddRows(
		text.NewAutoRow(
			fmt.Sprintf(
				"Руководитель ____________________ / %s /",
				data.DirectorName,
			),
			invoiceBodyText(),
		),
		text.NewAutoRow(
			fmt.Sprintf(
				"Бухгалтер     ____________________ / %s /",
				data.AccountantName,
			),
			invoiceBodyText(),
		),
	)
}
func invoiceBodyText() props.Text {
	return props.Text{
		Size:            9,
		Top:             1,
		Bottom:          1,
		Left:            1,
		Right:           1,
		VerticalPadding: 0.4,
	}
}

func invoiceHeaderText(
	alignment align.Type,
) props.Text {
	return props.Text{
		Size:  8,
		Top:   3,
		Left:  1,
		Right: 1,
		Align: alignment,
	}
}

func invoiceTableCol(
	size int,
	value string,
	alignment align.Type,
) core.Col {
	return text.NewCol(
		size,
		value,
		props.Text{
			Size:            7.5,
			Align:           alignment,
			Top:             1.5,
			Bottom:          1.5,
			Left:            1,
			Right:           1,
			VerticalPadding: 0.3,
		},
	).WithStyle(invoiceBorderedCell())
}

func invoiceBorderedCell() *props.Cell {
	return &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.1,
	}
}

func invoiceLabelCell() *props.Cell {
	return &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.15,
		BackgroundColor: &props.Color{
			Red:   231,
			Green: 230,
			Blue:  230,
		},
	}
}

func invoiceHeaderCell() *props.Cell {
	return &props.Cell{
		BorderType:      border.Full,
		BorderColor:     &props.BlackColor,
		BorderThickness: 0.2,
		BackgroundColor: &props.Color{
			Red:   217,
			Green: 234,
			Blue:  247,
		},
	}
}
