package document

import (
	"fmt"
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
