package studio

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type multipartPart struct {
	name        string
	fileName    string
	contentType string
	value       []byte
}

func uploadFields() map[string]string {
	return map[string]string{
		"Content-Type":     "image/jpeg",
		"key":              "originals/" + mediaID + "/" + mediaUploadID + ".jpg",
		"policy":           "eyJleHBpcmF0aW9uIjoiMjAyNi0xMi0wNlQxMDoxNTowMFoifQ==",
		"x-amz-algorithm":  "AWS4-HMAC-SHA256",
		"x-amz-credential": "test-access-key/20261206/us-east-1/s3/aws4_request",
		"x-amz-date":       "20261206T100000Z",
		"x-amz-signature":  "5d41402abc4b2a76b9719d911017c592",
	}
}

func TestUpload_PostsSignedFieldsThenFile(t *testing.T) {
	t.Parallel()
	fileBytes := []byte("the jpeg bytes")
	fields := uploadFields()
	type uploadRequest struct {
		contentLength    int64
		bodyLength       int
		transferEncoding []string
		authorization    string
		mediaType        string
		parts            []multipartPart
	}
	requests := make(chan uploadRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Errorf("parse Content-Type: %v", err)
		}
		var parts []multipartPart
		if boundary := params["boundary"]; boundary != "" {
			reader := multipart.NewReader(bytes.NewReader(raw), boundary)
			for {
				part, err := reader.NextPart()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Errorf("read multipart part: %v", err)
					break
				}
				value, err := io.ReadAll(part)
				if err != nil {
					t.Errorf("read multipart part body: %v", err)
				}
				parts = append(parts, multipartPart{
					name:        part.FormName(),
					fileName:    part.FileName(),
					contentType: part.Header.Get("Content-Type"),
					value:       value,
				})
			}
		}
		requests <- uploadRequest{
			contentLength:    r.ContentLength,
			bodyLength:       len(raw),
			transferEncoding: r.TransferEncoding,
			authorization:    r.Header.Get("Authorization"),
			mediaType:        mediaType,
			parts:            parts,
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	err := Upload(context.Background(), nil, MediaUpload{URL: server.URL, Fields: fields}, bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		t.Fatalf("Upload() error = %v, want nil", err)
	}

	request := <-requests
	if got, want := request.mediaType, "multipart/form-data"; got != want {
		t.Errorf("media type = %q, want %q", got, want)
	}
	if got, want := request.authorization, ""; got != want {
		t.Errorf("Authorization = %q, want none", got)
	}
	if len(request.transferEncoding) != 0 {
		t.Errorf("Transfer-Encoding = %v, want none", request.transferEncoding)
	}
	if got, want := request.contentLength, int64(request.bodyLength); got != want {
		t.Errorf("Content-Length = %d, want the %d bytes sent", got, want)
	}

	if got, want := len(request.parts), len(fields)+1; got != want {
		t.Fatalf("len(parts) = %d, want %d", got, want)
	}
	gotFields := make(map[string]string, len(fields))
	for index, part := range request.parts {
		if index == len(request.parts)-1 {
			if got, want := part.name, "file"; got != want {
				t.Errorf("last part name = %q, want %q", got, want)
			}
			if got, want := part.fileName, "file"; got != want {
				t.Errorf("last part filename = %q, want %q", got, want)
			}
			if got, want := part.contentType, fields["Content-Type"]; got != want {
				t.Errorf("file part Content-Type = %q, want %q", got, want)
			}
			if !bytes.Equal(part.value, fileBytes) {
				t.Errorf("file bytes = %q, want %q", part.value, fileBytes)
			}
			continue
		}
		if part.name == "file" {
			t.Errorf("file part at %d, want it last", index)
		}
		gotFields[part.name] = string(part.value)
	}
	if !reflect.DeepEqual(gotFields, fields) {
		t.Errorf("fields = %v, want %v", gotFields, fields)
	}
}

func TestUpload_SurfacesS3Failure(t *testing.T) {
	t.Parallel()
	const s3Body = `<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		if _, err := io.WriteString(w, s3Body); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	err := Upload(context.Background(), nil, MediaUpload{
		URL:    server.URL,
		Fields: map[string]string{"key": "originals/" + mediaID + "/" + mediaUploadID + ".jpg", "Content-Type": "image/jpeg"},
	}, bytes.NewReader([]byte("x")), 1)

	var uploadErr *UploadError
	if !errors.As(err, &uploadErr) {
		t.Fatalf("Upload() error = %v, want *UploadError", err)
	}
	if got, want := uploadErr.Status, http.StatusForbidden; got != want {
		t.Errorf("Status = %d, want %d", got, want)
	}
	if !strings.Contains(uploadErr.Body, "AccessDenied") {
		t.Errorf("Body = %q, want it to contain the S3 error code", uploadErr.Body)
	}
	if got := err.Error(); !strings.Contains(got, "403") || !strings.Contains(got, "AccessDenied") {
		t.Errorf("Error() = %q, want it to surface the status and the body", got)
	}
}

func TestUpload_RejectsInvalidArguments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		upload  MediaUpload
		file    io.Reader
		size    int64
		wantErr string
	}{
		{
			name:    "empty URL",
			file:    bytes.NewReader(nil),
			wantErr: "upload URL is required",
		},
		{
			name:    "nil file",
			upload:  MediaUpload{URL: "https://media.example.com"},
			size:    1,
			wantErr: "upload file is required",
		},
		{
			name:    "negative size",
			upload:  MediaUpload{URL: "https://media.example.com"},
			file:    bytes.NewReader(nil),
			size:    -1,
			wantErr: "must not be negative",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := Upload(context.Background(), nil, tt.upload, tt.file, tt.size)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Upload() error = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}
