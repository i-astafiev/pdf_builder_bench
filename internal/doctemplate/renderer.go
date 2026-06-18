package doctemplate

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"github.com/lukasjarosch/go-docx"
	"github.com/skip2/go-qrcode"
	"pdf_builder_bench/internal/document"
	"strconv"
	"strings"
)

const invoiceQRMediaPath = "word/media/image1.png"

var (
	//go:embed invoice-template.docx
	invoiceTemplateDOCX []byte

	//go:embed document-template.docx
	docTemplateDOCX []byte

	//go:embed payment-order-template.docx
	paymentOrderTemplateDOCX []byte
)

func InvoiceTemplateDOCX() []byte {
	d := make([]byte, len(invoiceTemplateDOCX))
	copy(d, invoiceTemplateDOCX)
	return d
}

func DocumentTemplateDOCX() []byte {
	d := make([]byte, len(invoiceTemplateDOCX))
	copy(d, invoiceTemplateDOCX)
	return d
}

type Generator struct {
	template []byte
}

func NewInvoiceGenerator() *Generator {
	return &Generator{
		template: InvoiceTemplateDOCX(),
	}
}

func (g *Generator) GenerateInvoiceDOCX(ctx context.Context, data document.Invoice) ([]byte, error) {
	if len(data.QRPayload) == 0 {
		return nil, errors.New("invoice QR payload is empty")
	}

	qrPNG, err := qrcode.Encode(data.QRPayload, qrcode.Medium, 512)
	if err != nil {
		return nil, fmt.Errorf("generate invoice QR code: %w", err)
	}

	m := docx.PlaceholderMap{
		"number":              data.Number,
		"date":                data.Date.Format("02.01.2006"),
		"seller_name":         data.SellerName,
		"seller_inn":          data.SellerINN,
		"seller_kpp":          data.SellerKPP,
		"seller_address":      data.SellerAddress,
		"seller_bank":         data.SellerBank,
		"seller_account":      data.SellerAccount,
		"seller_bik":          data.SellerBIK,
		"seller_corr_account": data.SellerCorrAccount,
		"buyer_name":          data.BuyerName,
		"buyer_inn":           data.BuyerINN,
		"buyer_kpp":           data.BuyerKPP,
		"buyer_address":       data.BuyerAddress,
		"item_name":           data.ItemName,
		"quantity":            data.Quantity,
		"price":               formatMoney(data.PriceKopecks),
		"tax":                 formatMoney(data.TaxKopecks),
		"total":               formatMoney(data.TotalKopecks),
		"purpose":             data.Purpose,
		"director_name":       data.DirectorName,
		"accountant_name":     data.AccountantName,
	}
	images := map[string][]byte{
		invoiceQRMediaPath: qrPNG,
	}

	if len(g.template) == 0 {
		return nil, errors.New("DOCX template is empty")
	}

	d, err := docx.OpenBytes(g.template)
	if err != nil {
		return nil, fmt.Errorf("open DOCX template: %w", err)
	}
	defer d.Close()

	if err := d.ReplaceAll(m); err != nil {
		return nil, fmt.Errorf("replace DOCX placeholders: %w", err)
	}

	for path, image := range images {
		if len(image) == 0 {
			return nil, fmt.Errorf("replacement image %q is empty", path)
		}
		if err := d.SetFile(path, image); err != nil {
			return nil, fmt.Errorf("replace DOCX image %q: %w", path, err)
		}
	}

	var result bytes.Buffer
	if err := d.Write(&result); err != nil {
		return nil, fmt.Errorf("write generated DOCX: %w", err)
	}
	return result.Bytes(), nil
}

func formatMoney(k int64) string {
	rubles := k / 100
	fraction := k % 100
	if fraction < 0 {
		fraction = -fraction
	}

	raw := strconv.FormatInt(rubles, 10)
	negative := strings.HasPrefix(raw, "-")
	if negative {
		raw = strings.TrimPrefix(raw, "-")
	}

	for i := len(raw) - 3; i > 0; i -= 3 {
		raw = raw[:i] + " " + raw[i:]
	}
	if negative {
		raw = "-" + raw
	}

	return fmt.Sprintf("%s,%02d ₽", raw, fraction)
}
