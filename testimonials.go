package studio

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// TestimonialLinks are the links the testimonial resource advertises.
type TestimonialLinks struct {
	Self   Link `json:"self"`
	Update Link `json:"update"`
}

// Testimonial is one client's quote with its optional author, location, quote, photo, and referenced
// works, and its publish state.
type Testimonial struct {
	ID           string           `json:"id"`
	Version      int              `json:"version"`
	Published    bool             `json:"published"`
	Author       *string          `json:"author,omitempty"`
	Location     *LocalizedText   `json:"location,omitempty"`
	Quote        *LocalizedText   `json:"quote,omitempty"`
	PhotoMediaID *string          `json:"photoMediaId,omitempty"`
	WorkIDs      []string         `json:"workIds"`
	SortOrder    int              `json:"sortOrder"`
	CreatedAt    time.Time        `json:"createdAt"`
	UpdatedAt    time.Time        `json:"updatedAt"`
	CreatedBy    Actor            `json:"createdBy"`
	UpdatedBy    Actor            `json:"updatedBy"`
	Links        TestimonialLinks `json:"links"`
}

// TestimonialCreate is the optional content of a new draft. The server owns the id, version,
// timestamps, actor, publish state, and links.
type TestimonialCreate struct {
	Author       string         `json:"author,omitempty"`
	Location     *LocalizedText `json:"location,omitempty"`
	Quote        *LocalizedText `json:"quote,omitempty"`
	PhotoMediaID string         `json:"photoMediaId,omitempty"`
	WorkIDs      []string       `json:"workIds,omitempty"`
	SortOrder    int            `json:"sortOrder,omitempty"`
}

// TestimonialPatch is a partial update. A field left unset is absent from the request, Some sets it,
// and Null sends an explicit null. The API clears photoMediaId with null and rejects null for
// workIds; Some replaces the list and an empty slice clears it. Version is required.
type TestimonialPatch struct {
	Version      int                     `json:"version"`
	Published    Optional[bool]          `json:"published,omitzero"`
	Author       Optional[string]        `json:"author,omitzero"`
	Location     Optional[LocalizedText] `json:"location,omitzero"`
	Quote        Optional[LocalizedText] `json:"quote,omitzero"`
	PhotoMediaID Optional[string]        `json:"photoMediaId,omitzero"`
	WorkIDs      Optional[[]string]      `json:"workIds,omitzero"`
	SortOrder    Optional[int]           `json:"sortOrder,omitzero"`
}

// TestimonialFilter narrows the testimonial list. A nil Published, an empty Cursor, and a zero Limit
// are not sent.
type TestimonialFilter struct {
	Published *bool
	Limit     int
	Cursor    string
}

// TestimonialCollectionLinks are the links on one testimonial page.
type TestimonialCollectionLinks struct {
	Self Link  `json:"self"`
	Next *Link `json:"next,omitempty"`
}

// TestimonialCollection is one page of testimonials in display order.
type TestimonialCollection struct {
	Testimonials []Testimonial              `json:"testimonials"`
	NextCursor   string                     `json:"nextCursor,omitempty"`
	Links        TestimonialCollectionLinks `json:"links"`
}

// GetTestimonial expands the templated testimonial link for id and returns the testimonial.
func GetTestimonial(ctx context.Context, client *Client, testimonialLink Link, id string) (Testimonial, error) {
	if id == "" {
		return Testimonial{}, errors.New("studio: testimonial id is required")
	}
	return Get[Testimonial](ctx, client, Expand(testimonialLink, map[string]string{"id": id}))
}

// ListTestimonials follows the testimonials link with the filter and returns one page. The caller
// follows collection.Links.Next for the next page.
func ListTestimonials(ctx context.Context, client *Client, testimonialsLink Link, filter TestimonialFilter) (TestimonialCollection, error) {
	if filter.Limit < 0 {
		return TestimonialCollection{}, fmt.Errorf("studio: testimonial limit must not be negative, got %d", filter.Limit)
	}
	query := map[string]string{"cursor": filter.Cursor}
	if filter.Published != nil {
		query["published"] = strconv.FormatBool(*filter.Published)
	}
	if filter.Limit > 0 {
		query["limit"] = strconv.Itoa(filter.Limit)
	}
	return Get[TestimonialCollection](ctx, client, WithQuery(testimonialsLink, query))
}

// CreateTestimonial posts the draft to the create link and returns the created testimonial. The
// Idempotency-Key header is sent when idempotencyKey is not empty.
func CreateTestimonial(ctx context.Context, client *Client, createLink Link, create TestimonialCreate, idempotencyKey string) (Testimonial, error) {
	return mutate[Testimonial](ctx, client, createLink, create, idempotencyKey)
}

// UpdateTestimonial patches the testimonial at the update link and returns the updated testimonial.
// The Idempotency-Key header is sent when idempotencyKey is not empty.
func UpdateTestimonial(ctx context.Context, client *Client, updateLink Link, patch TestimonialPatch, idempotencyKey string) (Testimonial, error) {
	return mutate[Testimonial](ctx, client, updateLink, patch, idempotencyKey)
}
