package document

import (
	"encoding/base64"
	"fmt"
	"github.com/skip2/go-qrcode"
	"html/template"
	"time"
)

type Document struct {
	Number   string
	Date     time.Time
	Seller   Party
	Buyer    Party
	Items    []Item
	Subtotal int64
	Tax      int64
	Total    int64
	Terms    []string
}

type Party struct {
	Name    string
	INN     string
	KPP     string
	Address string
	Bank    string
	Account string
}

type Item struct {
	Number      int
	Name        string
	Description string
	Quantity    int
	Price       int64
	Total       int64
}

type Invoice struct {
	Number            string
	Date              time.Time
	SellerName        string
	SellerINN         string
	SellerKPP         string
	SellerAddress     string
	SellerBank        string
	SellerAccount     string
	SellerBIK         string
	SellerCorrAccount string
	BuyerName         string
	BuyerINN          string
	BuyerKPP          string
	BuyerAddress      string
	ItemName          string
	Quantity          int
	PriceKopecks      int64
	TaxKopecks        int64
	TotalKopecks      int64
	Purpose           string
	DirectorName      string
	AccountantName    string
	QRPayload         string
	QR                template.URL
	Items             []Item
}

type PaymentOrder struct {
	Number               string
	Date                 time.Time
	AmountKopecks        int64
	AmountWords          string
	Priority             string
	PayerName            string
	PayerINN             string
	PayerKPP             string
	PayerAccount         string
	PayerBank            string
	PayerBIK             string
	PayerCorrAccount     string
	RecipientName        string
	RecipientINN         string
	RecipientKPP         string
	RecipientAccount     string
	RecipientBank        string
	RecipientBIK         string
	RecipientCorrAccount string
	Purpose              string
	PaymentCode          string
}

func SampleInvoice() Invoice {
	qrPNG, _ := generateQRCodeDataURL("ST00012|Name=ООО Исполнитель|PersonalAcc=40702810100000000001|BankName=АО Банк|BIC=044030001|CorrespAcc=30101810100000000001|PayeeINN=7812345678|KPP=781201001|Purpose=Оплата услуг по договору ДГ-2026-00125|Sum=12500000")

	return Invoice{
		Number:            "125",
		Date:              time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
		SellerName:        "ООО «Исполнитель»",
		SellerINN:         "7812345678",
		SellerKPP:         "781201001",
		SellerAddress:     "197000, Санкт-Петербург, Большой проспект, дом 1",
		SellerBank:        "АО «Банк»",
		SellerAccount:     "40702810100000000001",
		SellerBIK:         "044030001",
		SellerCorrAccount: "30101810100000000001",
		BuyerName:         "ООО «Заказчик»",
		BuyerINN:          "7701234567",
		BuyerKPP:          "770101001",
		BuyerAddress:      "101000, Москва, улица Примерная, дом 10",
		ItemName:          "Услуги по договору № ДГ-2026-00125",
		Quantity:          1,
		PriceKopecks:      125_000_00,
		TaxKopecks:        20_833_33,
		TotalKopecks:      125_000_00,
		Purpose:           "Оплата услуг по договору № ДГ-2026-00125. В том числе НДС 20%.",
		DirectorName:      "И. И. Иванов",
		AccountantName:    "А. А. Петрова",
		QRPayload:         "ST00012|Name=ООО Исполнитель|PersonalAcc=40702810100000000001|BankName=АО Банк|BIC=044030001|CorrespAcc=30101810100000000001|PayeeINN=7812345678|KPP=781201001|Purpose=Оплата услуг по договору ДГ-2026-00125|Sum=12500000",
		Items: []Item{{
			Number:      125,
			Name:        fmt.Sprintf("Услуга №%d", 125),
			Description: "Многострочное описание позиции. В нем может быть дополнительная информация, условия оказания услуги и комментарии. Тут еще одна строчка, чтобы понять как выглядит это все.",
			Quantity:    1,
			Price:       125_000_00,
			Total:       125_000_00,
		}},
		QR: qrPNG,
	}
}

func SamplePaymentOrder() PaymentOrder {
	return PaymentOrder{
		Number:               "348",
		Date:                 time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
		AmountKopecks:        125_000_00,
		AmountWords:          "Сто двадцать пять тысяч рублей 00 копеек",
		Priority:             "5",
		PayerName:            "ООО «Заказчик»",
		PayerINN:             "7701234567",
		PayerKPP:             "770101001",
		PayerAccount:         "40702810200000000002",
		PayerBank:            "ПАО «Другой банк»",
		PayerBIK:             "044525002",
		PayerCorrAccount:     "30101810400000000002",
		RecipientName:        "ООО «Исполнитель»",
		RecipientINN:         "7812345678",
		RecipientKPP:         "781201001",
		RecipientAccount:     "40702810100000000001",
		RecipientBank:        "АО «Банк»",
		RecipientBIK:         "044030001",
		RecipientCorrAccount: "30101810100000000001",
		Purpose:              "Оплата услуг по договору № ДГ-2026-00125. В том числе НДС 20%.",
		PaymentCode:          "0",
	}
}

func Sample(rows int) Document {
	items := make([]Item, 0, rows)
	var pretotal int64

	for i := 1; i <= rows; i++ {
		quantity := i%5 + 1
		price := int64(12_500 + i*5)
		total := int64(quantity) * price
		pretotal += total

		items = append(items, Item{
			Number:      i,
			Name:        fmt.Sprintf("Услуга №%d", i),
			Description: "Многострочное описание позиции. В нем может быть дополнительная информация, условия оказания услуги и комментарии. Тут еще одна строчка, чтобы понять как выглядит это все.",
			Quantity:    quantity,
			Price:       price,
			Total:       total,
		})
	}

	tax := pretotal * 20 / 120

	return Document{
		Number: "ДГ-2026-00125",
		Date:   time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC),
		Seller: Party{
			Name:    "ООО «Исполнитель»",
			INN:     "7812345678",
			KPP:     "781201001",
			Address: "197000, Санкт-Петербург, Большой проспект, дом 1",
			Bank:    "АО «Банк»",
			Account: "40702810100000000001",
		},
		Buyer: Party{
			Name:    "ООО «Заказчик»",
			INN:     "7701234567",
			KPP:     "770101001",
			Address: "101000, Москва, улица Примерная, дом 10",
			Bank:    "ПАО «Другой банк»",
			Account: "40702810200000000002",
		},
		Items:    items,
		Subtotal: pretotal,
		Tax:      tax,
		Total:    pretotal,
		Terms: []string{
			"Исполнитель обязуется оказать услуги в необходимом объеме, а Заказчик обязуется принять и оплатить их.",
			"Документ сформирован автоматически на основе данных системы.",
			"Тут еще одна строчка, чтобы понять как выглядит это все.",
		},
	}
}

func generateQRCodeDataURL(payload string) (template.URL, error) {
	png, err := qrcode.Encode(payload, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	return template.URL(dataURL), nil
}
