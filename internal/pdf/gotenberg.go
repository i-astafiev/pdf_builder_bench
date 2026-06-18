package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type Gotenberg struct {
	baseURL string
	client  *http.Client
}

func NewGotenberg(baseURL string) *Gotenberg {
	baseURL = "http://localhost:3000"

	return &Gotenberg{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 2 * time.Minute,
		},
	}
}

func (g *Gotenberg) Name() string { return "готенберг" }

func (g *Gotenberg) Check() error {
	req, err := http.NewRequest(http.MethodGet, g.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("клиенту готенберга не ок  %s: %w", g.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("самому готенбергу не ок %s", resp.Status)
	}
	return nil
}

func (g *Gotenberg) Generate(ctx context.Context, html []byte) ([]byte, error) {
	if len(html) == 0 {
		return nil, errors.New("хтмл пуст")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	form, err := writer.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, fmt.Errorf("создание файла: %w", err)
	}
	if _, err := form.Write(html); err != nil {
		return nil, fmt.Errorf("запись хтмл: %w", err)
	}

	//учитывается ли размер страницы из CSS preferCssPageSize
	if err := writer.WriteField("preferCssPageSize", "true"); err != nil {
		return nil, fmt.Errorf("write multipart option: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("закрыть врайтер: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		g.baseURL+"/forms/chromium/convert/html",
		&body,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка запроса: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка ду клиента: %w", err)
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("готенберг вернул что-то не то %s: %s", resp.Status, result)
	}
	return result, nil
}

func (g *Gotenberg) GenerateOffice(ctx context.Context, docx []byte) ([]byte, error) {
	if len(docx) == 0 {
		return nil, errors.New("содержимое файла пусто")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// Создаём поле files с именем, которое Gotenberg ожидает
	formFile, err := writer.CreateFormFile("files", "index.docx")
	if err != nil {
		return nil, fmt.Errorf("создание form-file: %w", err)
	}
	if _, err := formFile.Write(docx); err != nil {
		return nil, fmt.Errorf("запись содержимого: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("закрытие врайтера: %w", err)
	}

	//LibreOffice в Gotenberg
	url := g.baseURL + "/forms/libreoffice/convert"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return nil, fmt.Errorf("создание запроса: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("выполнение запроса: %w", err)
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("чтение ответа: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("готенберг вернул ошибку %s: %s", resp.Status, result)
	}
	return result, nil
}
