package studio

import (
	"context"
	"errors"
	"time"
)

// MediaPurpose is what a media is for, which decides how the processor renders it.
type MediaPurpose string

const (
	// MediaPurposeArtwork is a colour artwork image. The API defaults an absent purpose to artwork.
	MediaPurposeArtwork MediaPurpose = "artwork"
	// MediaPurposeTestimonial is a monochrome testimonial photograph.
	MediaPurposeTestimonial MediaPurpose = "testimonial"
)

// MediaStatus is the processing state of a media upload. Uploaded is not a state: the S3 event is
// the proof.
type MediaStatus string

const (
	// MediaStatusPending is a media record whose file has not reached S3.
	MediaStatusPending MediaStatus = "pending"
	// MediaStatusProcessing is a media record the processor claimed.
	MediaStatusProcessing MediaStatus = "processing"
	// MediaStatusReady is a media record with its derivatives written.
	MediaStatusReady MediaStatus = "ready"
	// MediaStatusFailed is a media record that will not process; FailureReason says why.
	MediaStatusFailed MediaStatus = "failed"
)

// DerivativeFormat is the image encoding of a media derivative.
type DerivativeFormat string

const (
	// FormatAVIF is an AVIF derivative.
	FormatAVIF DerivativeFormat = "avif"
	// FormatWebP is a WebP derivative.
	FormatWebP DerivativeFormat = "webp"
	// FormatJPEG is a JPEG derivative.
	FormatJPEG DerivativeFormat = "jpeg"
)

// MediaDerivative is one processed rendition of a media original.
type MediaDerivative struct {
	Width  int              `json:"width"`
	Height int              `json:"height"`
	Format DerivativeFormat `json:"format"`
	Key    string           `json:"key"`
}

// MediaUpload is a presigned S3 POST the client submits direct: every signed field first, then the
// file.
type MediaUpload struct {
	URL    string            `json:"url"`
	Fields map[string]string `json:"fields"`
}

// MediaLinks are the links the media resource advertises.
type MediaLinks struct {
	Self Link `json:"self"`
}

// Media is one uploaded file and its processing state, as the API returns it. The optional fields
// are absent until a stage produces them.
type Media struct {
	ID            string            `json:"id"`
	FileHash      string            `json:"fileHash"`
	ContentType   string            `json:"contentType"`
	Purpose       MediaPurpose      `json:"purpose"`
	Status        MediaStatus       `json:"status"`
	Width         *int              `json:"width,omitempty"`
	Height        *int              `json:"height,omitempty"`
	DominantColor *string           `json:"dominantColor,omitempty"`
	Derivatives   []MediaDerivative `json:"derivatives"`
	FailureReason *string           `json:"failureReason,omitempty"`
	Upload        *MediaUpload      `json:"upload,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
	Links         MediaLinks        `json:"links"`
}

// MediaCreate is the file hash, content type, and purpose of the file the client will upload. An
// empty Purpose is omitted and the API defaults it to artwork. The server owns the id, upload id,
// size, and storage keys.
type MediaCreate struct {
	FileHash    string       `json:"fileHash"`
	ContentType string       `json:"contentType"`
	Purpose     MediaPurpose `json:"purpose,omitempty"`
}

// CreateMedia registers the file hash at the create-media link and returns the media record. A new
// media or a failed retry carries an upload; a duplicate carries none. It never retries.
func CreateMedia(ctx context.Context, client *Client, createLink Link, create MediaCreate) (Media, error) {
	return mutate[Media](ctx, client, createLink, create, "")
}

// GetMedia expands the templated media link for id and returns the media record.
func GetMedia(ctx context.Context, client *Client, mediaLink Link, id string) (Media, error) {
	if id == "" {
		return Media{}, errors.New("studio: media id is required")
	}
	return Get[Media](ctx, client, Expand(mediaLink, map[string]string{"id": id}))
}
