package pdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type LibreOffice struct {
	bin string
}

func NewLibreOffice(bin string) *LibreOffice {
	if bin == "" {
		bin = "/Applications/LibreOffice.app/Contents/MacOS/soffice"
	}
	return &LibreOffice{bin: bin}
}

func (g *LibreOffice) Name() string { return "либреоффис" }

func (g *LibreOffice) Check() error {
	if g.bin == "" {
		return errors.New("либре оффис не найден")
	}
	return nil
}

func (g *LibreOffice) Generate(ctx context.Context, html []byte) ([]byte, error) {
	if err := g.Check(); err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "pdf-bench-libreoffice-*")
	if err != nil {
		return nil, fmt.Errorf("временная директория: %w", err)
	}
	defer os.RemoveAll(dir)

	inputPath := filepath.Join(dir, "document.html")
	outputPath := filepath.Join(dir, "document.pdf")
	profilePath := filepath.Join(dir, "profile")

	if err := os.WriteFile(inputPath, html, 0o600); err != nil {
		return nil, fmt.Errorf("запись хтмл: %w", err)
	}

	cmd := exec.CommandContext(ctx, g.bin,
		"-env:UserInstallation=file://"+profilePath,
		"--headless",
		"--convert-to", "pdf",
		"--outdir", dir,
		inputPath,
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("запуск либреоффис: %w: %s", err, output)
	}

	result, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("читаем пдф: %w", err)
	}

	return result, nil
}

func (g *LibreOffice) GenerateOffice(ctx context.Context, docx []byte) ([]byte, error) {
	if err := g.Check(); err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "pdf-bench-libreoffice-*")
	if err != nil {
		return nil, fmt.Errorf("временная директория: %w", err)
	}
	defer os.RemoveAll(dir)

	inputPath := filepath.Join(dir, "document.docx")
	outputPath := filepath.Join(dir, "document.pdf")
	profilePath := filepath.Join(dir, "profile")

	if err := os.WriteFile(inputPath, docx, 0o600); err != nil {
		return nil, fmt.Errorf("запись docx: %w", err)
	}

	cmd := exec.CommandContext(ctx, g.bin,
		"-env:UserInstallation=file://"+profilePath,
		"--headless",
		"--convert-to", "pdf",
		"--outdir", dir,
		inputPath,
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("запуск либреоффис: %w: %s", err, output)
	}

	result, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("читаем пдф: %w", err)
	}

	return result, nil
}
