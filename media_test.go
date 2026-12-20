package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	mediaID       = "01ARZ3NDEKTSV4RRFFQ69G5M01"
	mediaUploadID = "01ARZ3NDEKTSV4RRFFQ69G5U01"
	mediaFileHash = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
)

func mediaWire(status string, purpose MediaPurpose, failureReason string) string {
	reason := ""
	if failureReason != "" {
		reason = fmt.Sprintf("\n\t\t\"failureReason\": %q,", failureReason)
	}
	return fmt.Sprintf(`{
		"id": %q,
		"fileHash": %q,
		"contentType": "image/jpeg",
		"purpose": %q,
		"status": %q,
		"derivatives": [],%s
		"createdAt": "2026-12-06T10:00:00Z",
		"updatedAt": "2026-12-06T10:00:00Z",
		"links": {"self": {"href": "/media/%s", "rel": "self", "httpMethod": "GET"}}
	}`, mediaID, mediaFileHash, purpose, status, reason, mediaID)
}

func mediaWithUploadJSON(purpose MediaPurpose) string {
	return fmt.Sprintf(`{
		"id": %q,
		"fileHash": %q,
		"contentType": "image/jpeg",
		"purpose": %q,
		"status": "pending",
		"derivatives": [],
		"upload": {
			"url": "https://media.example.com/originals/%s/%s.jpg",
			"fields": {
				"key": "originals/%s/%s.jpg",
				"Content-Type": "image/jpeg",
				"policy": "policy",
				"x-amz-signature": "signature"
			}
		},
		"createdAt": "2026-12-06T10:00:00Z",
		"updatedAt": "2026-12-06T10:00:00Z",
		"links": {"self": {"href": "/media/%s", "rel": "self", "httpMethod": "GET"}}
	}`, mediaID, mediaFileHash, purpose, mediaID, mediaUploadID, mediaID, mediaUploadID, mediaID)
}

type derivativeSize struct {
	width  int
	height int
}

func derivativeSet(sizes ...derivativeSize) []MediaDerivative {
	var derivatives []MediaDerivative
	for _, size := range sizes {
		for _, format := range []DerivativeFormat{FormatAVIF, FormatWebP, FormatJPEG} {
			derivatives = append(derivatives, MediaDerivative{
				Width:  size.width,
				Height: size.height,
				Format: format,
				Key:    fmt.Sprintf("derivatives/%s/%s/%d.%s", mediaID, mediaUploadID, size.width, format),
			})
		}
	}
	return derivatives
}

func goldenMedia(width, height int, derivatives []MediaDerivative) Media {
	return Media{
		ID:            mediaID,
		FileHash:      mediaFileHash,
		ContentType:   "image/jpeg",
		Purpose:       MediaPurposeArtwork,
		Status:        MediaStatusReady,
		Width:         ptr(width),
		Height:        ptr(height),
		DominantColor: ptr("#2b3a4a"),
		Derivatives:   derivatives,
		CreatedAt:     time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2026, 12, 6, 10, 0, 20, 0, time.UTC),
		Links: MediaLinks{
			Self: Link{Href: "/media/" + mediaID, Rel: "self", HTTPMethod: http.MethodGet},
		},
	}
}

func TestMedia_GoldenDocuments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		file string
		want Media
	}{
		{
			name: "wide master renders every standard width",
			file: "testdata/media.json",
			want: goldenMedia(4000, 3000, derivativeSet(
				derivativeSize{400, 300},
				derivativeSize{800, 600},
				derivativeSize{1600, 1200},
				derivativeSize{2400, 1800},
			)),
		},
		{
			name: "narrow master stops at its own width",
			file: "testdata/media-narrow.json",
			want: goldenMedia(1000, 750, derivativeSet(
				derivativeSize{400, 300},
				derivativeSize{800, 600},
				derivativeSize{1000, 750},
			)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatalf("read %s: %v", tt.file, err)
			}
			var media Media
			if err := json.Unmarshal(data, &media); err != nil {
				t.Fatalf("decode %s: %v", tt.file, err)
			}
			if !reflect.DeepEqual(media, tt.want) {
				t.Errorf("Media = %+v, want %+v", media, tt.want)
			}
		})
	}
}

func TestMedia_DecodesStatusAndFailureReason(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		wireStatus    string
		failureReason string
		wantStatus    MediaStatus
		wantReason    *string
	}{
		{
			name:       "pending",
			wireStatus: "pending",
			wantStatus: MediaStatusPending,
		},
		{
			name:       "processing",
			wireStatus: "processing",
			wantStatus: MediaStatusProcessing,
		},
		{
			name:       "ready",
			wireStatus: "ready",
			wantStatus: MediaStatusReady,
		},
		{
			name:          "failed with a reason",
			wireStatus:    "failed",
			failureReason: "The file is not a supported image.",
			wantStatus:    MediaStatusFailed,
			wantReason:    ptr("The file is not a supported image."),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var media Media
			if err := json.Unmarshal([]byte(mediaWire(tt.wireStatus, MediaPurposeArtwork, tt.failureReason)), &media); err != nil {
				t.Fatalf("Unmarshal() error = %v, want nil", err)
			}
			if got := media.Status; got != tt.wantStatus {
				t.Errorf("Status = %q, want %q", got, tt.wantStatus)
			}
			if got := media.Purpose; got != MediaPurposeArtwork {
				t.Errorf("Purpose = %q, want %q", got, MediaPurposeArtwork)
			}
			if !reflect.DeepEqual(media.FailureReason, tt.wantReason) {
				t.Errorf("FailureReason = %v, want %v", media.FailureReason, tt.wantReason)
			}
			if media.Width != nil || media.Height != nil || media.DominantColor != nil || media.Upload != nil {
				t.Errorf("optional fields = width %v, height %v, dominantColor %v, upload %v; want all nil",
					media.Width, media.Height, media.DominantColor, media.Upload)
			}
		})
	}
}

func TestMedia_DecodesPurpose(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		purpose MediaPurpose
	}{
		{name: "artwork", purpose: MediaPurposeArtwork},
		{name: "testimonial", purpose: MediaPurposeTestimonial},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var media Media
			if err := json.Unmarshal([]byte(mediaWire("ready", tt.purpose, "")), &media); err != nil {
				t.Fatalf("Unmarshal() error = %v, want nil", err)
			}
			if got := media.Purpose; got != tt.purpose {
				t.Errorf("Purpose = %q, want %q", got, tt.purpose)
			}
		})
	}
}

func TestCreateMedia_SendsHashContentTypeAndPurpose(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		create      MediaCreate
		wantPurpose MediaPurpose
		wantBody    map[string]string
	}{
		{
			name: "omits an empty purpose for the artwork default",
			create: MediaCreate{
				FileHash:    mediaFileHash,
				ContentType: "image/jpeg",
			},
			wantPurpose: MediaPurposeArtwork,
			wantBody: map[string]string{
				"fileHash":    fmt.Sprintf("%q", mediaFileHash),
				"contentType": `"image/jpeg"`,
			},
		},
		{
			name: "sends the testimonial purpose",
			create: MediaCreate{
				FileHash:    mediaFileHash,
				ContentType: "image/jpeg",
				Purpose:     MediaPurposeTestimonial,
			},
			wantPurpose: MediaPurposeTestimonial,
			wantBody: map[string]string{
				"fileHash":    fmt.Sprintf("%q", mediaFileHash),
				"contentType": `"image/jpeg"`,
				"purpose":     `"testimonial"`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requests := make(chan observedRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode request body: %v", err)
				}
				requests <- observedRequest{
					method:         r.Method,
					path:           r.URL.Path,
					contentType:    r.Header.Get("Content-Type"),
					idempotencyKey: r.Header.Get("Idempotency-Key"),
					authorization:  r.Header.Get("Authorization"),
					body:           body,
				}
				writeJSON(t, w, http.StatusCreated, mediaWithUploadJSON(tt.wantPurpose))
			}))
			t.Cleanup(server.Close)

			client := newTestClient(t, server.URL, staticTokenSource("access-token"))
			media, err := CreateMedia(context.Background(), client, Link{
				Href:       "/media",
				Rel:        "create-media",
				HTTPMethod: http.MethodPost,
			}, tt.create)
			if err != nil {
				t.Fatalf("CreateMedia() error = %v, want nil", err)
			}

			request := <-requests
			if got, want := request.method, http.MethodPost; got != want {
				t.Errorf("method = %q, want %q", got, want)
			}
			if got, want := request.path, "/media"; got != want {
				t.Errorf("path = %q, want %q", got, want)
			}
			if got, want := request.contentType, "application/json"; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}
			if got, want := request.idempotencyKey, ""; got != want {
				t.Errorf("Idempotency-Key = %q, want none", got)
			}
			if got, want := request.authorization, "Bearer access-token"; got != want {
				t.Errorf("Authorization = %q, want %q", got, want)
			}

			if got, want := len(request.body), len(tt.wantBody); got != want {
				t.Errorf("len(body) = %d, want %d: %v", got, want, request.body)
			}
			for name, want := range tt.wantBody {
				got, ok := request.body[name]
				if !ok {
					t.Errorf("body[%q] is absent, want %s", name, want)
					continue
				}
				if string(got) != want {
					t.Errorf("body[%q] = %s, want %s", name, got, want)
				}
			}
			for _, name := range []string{
				"id", "uploadId", "status", "byteSize", "originalKey", "masterKey", "derivatives",
				"upload", "createdAt", "updatedAt",
			} {
				if _, ok := request.body[name]; ok {
					t.Errorf("body[%q] is present, want a server-owned field absent", name)
				}
			}

			if got, want := media.ID, mediaID; got != want {
				t.Errorf("ID = %q, want %q", got, want)
			}
			if got, want := media.Purpose, tt.wantPurpose; got != want {
				t.Errorf("Purpose = %q, want %q", got, want)
			}
			if got, want := media.Status, MediaStatusPending; got != want {
				t.Errorf("Status = %q, want %q", got, want)
			}
			if media.Upload == nil {
				t.Fatal("Upload = nil, want the presigned upload")
			}
			wantUpload := MediaUpload{
				URL: "https://media.example.com/originals/" + mediaID + "/" + mediaUploadID + ".jpg",
				Fields: map[string]string{
					"key":             "originals/" + mediaID + "/" + mediaUploadID + ".jpg",
					"Content-Type":    "image/jpeg",
					"policy":          "policy",
					"x-amz-signature": "signature",
				},
			}
			if !reflect.DeepEqual(*media.Upload, wantUpload) {
				t.Errorf("Upload = %+v, want %+v", *media.Upload, wantUpload)
			}
		})
	}
}

func TestGetMedia_ExpandsTemplatedLink(t *testing.T) {
	t.Parallel()
	paths := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		writeJSON(t, w, http.StatusOK, mediaWire("ready", MediaPurposeArtwork, ""))
	}))
	t.Cleanup(server.Close)

	client := newTestClient(t, server.URL, staticTokenSource("access-token"))
	media, err := GetMedia(context.Background(), client, Link{
		Href:       "/media/{id}",
		Rel:        "media",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, mediaID)
	if err != nil {
		t.Fatalf("GetMedia() error = %v, want nil", err)
	}
	if got, want := <-paths, "/media/"+mediaID; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if got, want := media.ID, mediaID; got != want {
		t.Errorf("ID = %q, want %q", got, want)
	}
	if got, want := media.Status, MediaStatusReady; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}

func TestGetMedia_RejectsEmptyID(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := GetMedia(context.Background(), client, Link{
		Href:       "/media/{id}",
		Rel:        "media",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, "")
	if err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Fatalf("GetMedia() error = %v, want an error naming the missing id", err)
	}
}
