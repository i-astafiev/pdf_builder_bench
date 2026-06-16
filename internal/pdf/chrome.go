package pdf

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
)

type Chrome struct {
	bin string
}

func NewChrome(bin string) *Chrome {
	if bin == "" {
		bin = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	}
	return &Chrome{bin: bin}
}

func (g *Chrome) Name() string { return "хром" }

func (g *Chrome) Check() error {
	if g.bin == "" {
		return errors.New("хром не нашелся")
	}
	return nil
}

func (g *Chrome) Generate(ctx context.Context, html []byte) ([]byte, error) {
	if err := g.Check(); err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "pdf-bench-chrome-*")
	if err != nil {
		return nil, fmt.Errorf("временная директория: %w", err)
	}
	defer os.RemoveAll(dir)

	inputPath := filepath.Join(dir, "document.html")
	outputPath := filepath.Join(dir, "document.pdf")

	if err := os.WriteFile(inputPath, html, 0o600); err != nil {
		return nil, fmt.Errorf("write HTML: %w", err)
	}

	inputURL := (&url.URL{Scheme: "file", Path: inputPath}).String()
	cmd := exec.CommandContext(ctx, g.bin,
		//без GUI
		"--headless",
		//без гпу
		"--disable-gpu",
		//вкл в контейнере
		"--no-sandbox",

		"--disable-dev-shm-usage",
		//принудительно завершает все этапы до рендеринга
		"--run-all-compositor-stages-before-draw",
		//убирает стандартные колонтитулы
		"--no-pdf-header-footer",
		"--print-to-pdf="+outputPath,
		inputURL,
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("запуск хрома: %w: %s", err, output)
	}

	result, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("чтение пдф: %w", err)
	}
	return result, nil
}
