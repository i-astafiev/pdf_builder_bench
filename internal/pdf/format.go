package pdf

import (
	"fmt"
	"pdf_builder_bench/internal/document"
	"strconv"
	"strings"
)

func formatParty(title string, party document.Party) string {
	return strings.Join([]string{
		title,
		party.Name,
		"ИНН " + party.INN + ", КПП " + party.KPP,
		party.Address,
		party.Bank,
		"р/с " + party.Account,
	}, "\n")
}

func formatMoney(kopecks int64) string {
	rubles := kopecks / 100
	fraction := kopecks % 100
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
