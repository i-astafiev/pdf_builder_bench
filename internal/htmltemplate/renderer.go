package htmltemplate

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"
)

//go:embed document.html
var files embed.FS

//go:embed invoice.html
var filesInvoice embed.FS

type Renderer struct {
	template *template.Template
}

func New() (*Renderer, error) {
	funcs := template.FuncMap{
		"formatDate": func(value time.Time) string {
			return value.Format("02.01.2006")
		},
		"money": formatMoney,
	}

	tpl, err := template.New("document.html").Funcs(funcs).ParseFS(files, "document.html")
	if err != nil {
		return nil, fmt.Errorf("parse HTML template: %w", err)
	}

	return &Renderer{template: tpl}, nil
}

func NewInvoice() (*Renderer, error) {
	funcs := template.FuncMap{
		"formatDate": func(value time.Time) string {
			return value.Format("02.01.2006")
		},
		"money": formatMoney,
	}

	tpl, err := template.New("invoice.html").Funcs(funcs).ParseFS(filesInvoice, "invoice.html")
	if err != nil {
		return nil, fmt.Errorf("parse HTML template: %w", err)
	}

	return &Renderer{template: tpl}, nil
}

func (r *Renderer) RenderInvoice(data any) ([]byte, error) {
	var out bytes.Buffer
	if err := r.template.ExecuteTemplate(&out, "invoice.html", data); err != nil {
		return nil, fmt.Errorf("execute HTML template: %w", err)
	}

	return out.Bytes(), nil
}

func (r *Renderer) Render(data any) ([]byte, error) {
	var out bytes.Buffer
	if err := r.template.ExecuteTemplate(&out, "document.html", data); err != nil {
		return nil, fmt.Errorf("execute HTML template: %w", err)
	}

	return out.Bytes(), nil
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
