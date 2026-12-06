package studio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"
	"strings"
	"time"
)

const uploadTimeout = 5 * time.Minute

// UploadError is a failed upload to S3: the status and the body S3 returned.
type UploadError struct {
	Status int
	Body   string
}

// Error reports the status and the body S3 sent.
func (e *UploadError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("studio: upload failed: HTTP %d", e.Status)
	}
	return fmt.Sprintf("studio: upload failed: HTTP %d: %s", e.Status, e.Body)
}

// Upload posts the signed fields and the file to the presigned URL. It sends no bearer token, sets
// the exact Content-Length so the body is not chunked, and applies a five-minute timeout. A non-2xx
// response returns an *UploadError.
func Upload(ctx context.Context, httpClient *http.Client, upload MediaUpload, file io.Reader, fileSize int64) (err error) {
	if upload.URL == "" {
		return errors.New("studio: upload URL is required")
	}
	if file == nil {
		return errors.New("studio: upload file is required")
	}
	if fileSize < 0 {
		return fmt.Errorf("studio: upload size must not be negative, got %d", fileSize)
	}

	preamble, boundary, err := multipartPreamble(upload.Fields)
	if err != nil {
		return err
	}
	closing := "\r\n--" + boundary + "--\r\n"
	body := io.MultiReader(preamble, file, strings.NewReader(closing))

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, upload.URL, body)
	if err != nil {
		return fmt.Errorf("studio: build upload request: %w", err)
	}
	request.ContentLength = int64(preamble.Len()) + fileSize + int64(len(closing))
	request.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)

	if httpClient == nil {
		httpClient = &http.Client{}
	}
	client := *httpClient
	client.Timeout = uploadTimeout
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("studio: upload: %w", err)
	}
	defer func() {
		closeErr := response.Body.Close()
		if closeErr != nil {
			err = errors.Join(err, fmt.Errorf("studio: close upload response: %w", closeErr))
		}
	}()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, maxErrorBytes))
		if readErr != nil {
			return errors.Join(&UploadError{Status: response.StatusCode}, fmt.Errorf("studio: read upload response: %w", readErr))
		}
		return &UploadError{Status: response.StatusCode, Body: strings.TrimSpace(string(responseBody))}
	}
	return nil
}

func multipartPreamble(fields map[string]string) (*bytes.Buffer, string, error) {
	var preamble bytes.Buffer
	writer := multipart.NewWriter(&preamble)
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if err := writer.WriteField(name, fields[name]); err != nil {
			return nil, "", fmt.Errorf("studio: write upload field %q: %w", name, err)
		}
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="file"`)
	if contentType := fields["Content-Type"]; contentType != "" {
		header.Set("Content-Type", contentType)
	}
	if _, err := writer.CreatePart(header); err != nil {
		return nil, "", fmt.Errorf("studio: write upload file header: %w", err)
	}
	return &preamble, writer.Boundary(), nil
}
