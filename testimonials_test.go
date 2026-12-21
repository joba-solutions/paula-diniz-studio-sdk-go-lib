package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	testimonialID           = "01JY2M8Q4R6T8V0W2X4Y6Z8A1B"
	testimonialCursor       = "eyJwayI6IlRFU1RJTU9OSUFMIzAxIn0"
	testimonialPhotoID      = "01JY2M8Q4R6T8V0W2X4Y6Z8M01"
	testimonialWorkID       = "01ARZ3NDEKTSV4RRFFQ69G5F02"
	testimonialSecondWorkID = "01ARZ3NDEKTSV4RRFFQ69G5F03"
)

func readTestimonialsFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/testimonials.json")
	if err != nil {
		t.Fatalf("read testdata/testimonials.json: %v", err)
	}
	return data
}

func testimonialJSON(id string, version int, workIDs ...string) string {
	quotedWorkIDs := make([]string, len(workIDs))
	for i, workID := range workIDs {
		quotedWorkIDs[i] = fmt.Sprintf("%q", workID)
	}
	return fmt.Sprintf(`{
		"id": %q,
		"version": %d,
		"published": false,
		"author": "First Author",
		"location": {"ptBR": "São Paulo, Brasil", "en": "São Paulo, Brazil"},
		"quote": {"ptBR": "A obra chegou e transformou o ambiente.", "en": "The work arrived and transformed the room."},
		"workIds": [%s],
		"sortOrder": 0,
		"createdAt": "2026-12-19T10:00:00Z",
		"updatedAt": "2026-12-19T10:00:00Z",
		"createdBy": {"subject": "user_1", "kind": "artist"},
		"updatedBy": {"subject": "user_1", "kind": "artist"},
		"links": {
			"self": {"href": "/testimonials/%s", "rel": "self", "httpMethod": "GET"},
			"update": {"href": "/testimonials/%s", "rel": "update", "httpMethod": "PATCH"}
		}
	}`, id, version, strings.Join(quotedWorkIDs, ","), id, id)
}

func TestTestimonialCollection_GoldenDocument(t *testing.T) {
	t.Parallel()
	var collection TestimonialCollection
	if err := json.Unmarshal(readTestimonialsFixture(t), &collection); err != nil {
		t.Fatalf("decode testdata/testimonials.json: %v", err)
	}
	const secondID = "01JY2M8Q4R6T8V0W2X4Y6Z8A2C"
	want := []Testimonial{
		{
			ID:        testimonialID,
			Version:   3,
			Published: true,
			Author:    ptr("First Author"),
			Location:  &LocalizedText{PTBR: "São Paulo, Brasil", EN: "São Paulo, Brazil"},
			Quote: &LocalizedText{
				PTBR: "A obra chegou e transformou o ambiente.",
				EN:   "The work arrived and transformed the room.",
			},
			PhotoMediaID: ptr(testimonialPhotoID),
			WorkIDs:      []string{testimonialWorkID, testimonialSecondWorkID},
			SortOrder:    0,
			CreatedAt:    time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
			UpdatedAt:    time.Date(2026, 12, 19, 10, 30, 0, 0, time.UTC),
			CreatedBy:    Actor{Subject: "user_1", Kind: KindArtist},
			UpdatedBy:    Actor{Subject: "user_1", Kind: KindArtist},
			Links: TestimonialLinks{
				Self:   Link{Href: "/testimonials/" + testimonialID, Rel: "self", HTTPMethod: http.MethodGet},
				Update: Link{Href: "/testimonials/" + testimonialID, Rel: "update", HTTPMethod: http.MethodPatch},
			},
		},
		{
			ID:        secondID,
			Version:   1,
			Published: false,
			Author:    ptr("Second Author"),
			Location:  &LocalizedText{PTBR: "Curitiba, Brasil", EN: "Curitiba, Brazil"},
			Quote: &LocalizedText{
				PTBR: "Encomenda feita com cuidado do início ao fim.",
				EN:   "A commission made with care from start to finish.",
			},
			WorkIDs:   []string{},
			SortOrder: 1,
			CreatedAt: time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC),
			CreatedBy: Actor{Subject: "user_1", Kind: KindArtist},
			UpdatedBy: Actor{Subject: "user_1", Kind: KindArtist},
			Links: TestimonialLinks{
				Self:   Link{Href: "/testimonials/" + secondID, Rel: "self", HTTPMethod: http.MethodGet},
				Update: Link{Href: "/testimonials/" + secondID, Rel: "update", HTTPMethod: http.MethodPatch},
			},
		},
	}
	if !reflect.DeepEqual(collection.Testimonials, want) {
		t.Errorf("Testimonials = %+v, want %+v", collection.Testimonials, want)
	}
	if got, want := collection.NextCursor, testimonialCursor; got != want {
		t.Errorf("NextCursor = %q, want %q", got, want)
	}
	if got, want := collection.Links.Self.Href, "/testimonials?limit=2"; got != want {
		t.Errorf("Links.Self.Href = %q, want %q", got, want)
	}
	if collection.Links.Next == nil {
		t.Fatal("Links.Next = nil, want a next link")
	}
	if got, want := collection.Links.Next.Href, "/testimonials?cursor="+testimonialCursor+"&limit=2"; got != want {
		t.Errorf("Links.Next.Href = %q, want %q", got, want)
	}
	if got, want := collection.Links.Next.Rel, "next"; got != want {
		t.Errorf("Links.Next.Rel = %q, want %q", got, want)
	}
}

func TestTestimonial_DraftOmitsContentFields(t *testing.T) {
	t.Parallel()
	const source = `{
		"id": "01JY2M8Q4R6T8V0W2X4Y6Z8A2C",
		"version": 1,
		"published": false,
		"workIds": [],
		"sortOrder": 0,
		"createdAt": "2026-12-19T11:00:00Z",
		"updatedAt": "2026-12-19T11:00:00Z",
		"createdBy": {"subject": "user_1", "kind": "artist"},
		"updatedBy": {"subject": "user_1", "kind": "artist"},
		"links": {
			"self": {"href": "/testimonials/01JY2M8Q4R6T8V0W2X4Y6Z8A2C", "rel": "self", "httpMethod": "GET"},
			"update": {"href": "/testimonials/01JY2M8Q4R6T8V0W2X4Y6Z8A2C", "rel": "update", "httpMethod": "PATCH"}
		}
	}`
	var testimonial Testimonial
	if err := json.Unmarshal([]byte(source), &testimonial); err != nil {
		t.Fatalf("Unmarshal() error = %v, want nil", err)
	}
	if testimonial.Author != nil || testimonial.Location != nil || testimonial.Quote != nil {
		t.Errorf("content fields = author %v, location %v, quote %v; want all nil on a draft",
			testimonial.Author, testimonial.Location, testimonial.Quote)
	}
	if testimonial.PhotoMediaID != nil {
		t.Errorf("PhotoMediaID = %v, want nil", testimonial.PhotoMediaID)
	}
	if len(testimonial.WorkIDs) != 0 {
		t.Errorf("WorkIDs = %v, want empty", testimonial.WorkIDs)
	}

	encoded, err := json.Marshal(testimonial)
	if err != nil {
		t.Fatalf("Marshal() error = %v, want nil", err)
	}
	fields := decodeFields(t, encoded)
	for _, name := range []string{"author", "location", "quote", "photoMediaId"} {
		if _, ok := fields[name]; ok {
			t.Errorf("body[%q] is present, want the omitted field absent", name)
		}
	}
	if got, ok := fields["workIds"]; !ok || string(got) != "[]" {
		t.Errorf("body[\"workIds\"] = %s, want []", got)
	}
}

func TestGetTestimonial_ExpandsTemplatedLink(t *testing.T) {
	t.Parallel()
	paths := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		writeJSON(t, w, http.StatusOK, testimonialJSON(testimonialID, 1))
	}))
	t.Cleanup(server.Close)

	client := newTestClient(t, server.URL, staticTokenSource("access-token"))
	testimonial, err := GetTestimonial(context.Background(), client, Link{
		Href:       "/testimonials/{id}",
		Rel:        "testimonial",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, testimonialID)
	if err != nil {
		t.Fatalf("GetTestimonial() error = %v, want nil", err)
	}
	if got, want := <-paths, "/testimonials/"+testimonialID; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if got, want := testimonial.ID, testimonialID; got != want {
		t.Errorf("ID = %q, want %q", got, want)
	}
	if got, want := testimonial.Links.Update.HTTPMethod, http.MethodPatch; got != want {
		t.Errorf("Links.Update.HTTPMethod = %q, want %q", got, want)
	}
	if got, want := testimonial.WorkIDs, []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("WorkIDs = %v, want %v", got, want)
	}
}

func TestGetTestimonial_RejectsEmptyID(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := GetTestimonial(context.Background(), client, Link{
		Href:       "/testimonials/{id}",
		Rel:        "testimonial",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, "")
	if err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Fatalf("GetTestimonial() error = %v, want an error naming the missing id", err)
	}
}

func TestListTestimonials_RejectsNegativeLimit(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := ListTestimonials(context.Background(), client, Link{
		Href:       "/testimonials",
		Rel:        "testimonials",
		HTTPMethod: http.MethodGet,
	}, TestimonialFilter{Limit: -1})
	if err == nil || !strings.Contains(err.Error(), "must not be negative") {
		t.Fatalf("ListTestimonials() error = %v, want an error naming the negative limit", err)
	}
}

func TestListTestimonials_AppliesFilter(t *testing.T) {
	t.Parallel()
	fixture := readTestimonialsFixture(t)
	tests := []struct {
		name   string
		filter TestimonialFilter
		want   map[string]string
	}{
		{
			name:   "sends no query without a filter",
			filter: TestimonialFilter{},
			want:   map[string]string{},
		},
		{
			name:   "sends published false",
			filter: TestimonialFilter{Published: ptr(false)},
			want:   map[string]string{"published": "false"},
		},
		{
			name:   "sends the limit and cursor",
			filter: TestimonialFilter{Published: ptr(true), Limit: 3, Cursor: testimonialCursor},
			want:   map[string]string{"published": "true", "limit": "3", "cursor": testimonialCursor},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			queries := make(chan url.Values, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				queries <- r.URL.Query()
				writeJSON(t, w, http.StatusOK, string(fixture))
			}))
			t.Cleanup(server.Close)

			client := newTestClient(t, server.URL, staticTokenSource("access-token"))
			collection, err := ListTestimonials(context.Background(), client, Link{
				Href:       "/testimonials",
				Rel:        "testimonials",
				HTTPMethod: http.MethodGet,
			}, tt.filter)
			if err != nil {
				t.Fatalf("ListTestimonials() error = %v, want nil", err)
			}

			query := <-queries
			if got, want := len(query), len(tt.want); got != want {
				t.Errorf("len(query) = %d, want %d: %v", got, want, query)
			}
			for name, want := range tt.want {
				if got := query.Get(name); got != want {
					t.Errorf("query[%q] = %q, want %q", name, got, want)
				}
			}
			if len(collection.Testimonials) == 0 {
				t.Fatal("len(Testimonials) = 0, want the fixture's testimonials")
			}
			if got, want := collection.Testimonials[0].ID, testimonialID; got != want {
				t.Errorf("Testimonials[0].ID = %q, want %q", got, want)
			}
			if got, want := collection.NextCursor, testimonialCursor; got != want {
				t.Errorf("NextCursor = %q, want %q", got, want)
			}
		})
	}
}

func TestCreateTestimonial_SendsDraftAndHeaders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		create         TestimonialCreate
		idempotencyKey string
		wantBody       map[string]string
	}{
		{
			name: "sends the draft fields with an idempotency key",
			create: TestimonialCreate{
				Author: "First Author",
				Location: &LocalizedText{
					PTBR: "São Paulo, Brasil",
					EN:   "São Paulo, Brazil",
				},
				Quote: &LocalizedText{
					PTBR: "A obra chegou e transformou o ambiente.",
					EN:   "The work arrived and transformed the room.",
				},
				PhotoMediaID: testimonialPhotoID,
				WorkIDs:      []string{testimonialWorkID, testimonialSecondWorkID},
				SortOrder:    1,
			},
			idempotencyKey: "create-testimonial-1",
			wantBody: map[string]string{
				"author":       `"First Author"`,
				"location":     `{"ptBR":"São Paulo, Brasil","en":"São Paulo, Brazil"}`,
				"quote":        `{"ptBR":"A obra chegou e transformou o ambiente.","en":"The work arrived and transformed the room."}`,
				"photoMediaId": fmt.Sprintf("%q", testimonialPhotoID),
				"workIds":      fmt.Sprintf(`[%q,%q]`, testimonialWorkID, testimonialSecondWorkID),
				"sortOrder":    "1",
			},
		},
		{
			name:     "omits unset fields and an empty idempotency key",
			create:   TestimonialCreate{},
			wantBody: map[string]string{},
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
				writeJSON(t, w, http.StatusCreated, testimonialJSON(testimonialID, 1, testimonialWorkID, testimonialSecondWorkID))
			}))
			t.Cleanup(server.Close)

			client := newTestClient(t, server.URL, staticTokenSource("access-token"))
			testimonial, err := CreateTestimonial(context.Background(), client, Link{
				Href:       "/testimonials",
				Rel:        "create-testimonial",
				HTTPMethod: http.MethodPost,
			}, tt.create, tt.idempotencyKey)
			if err != nil {
				t.Fatalf("CreateTestimonial() error = %v, want nil", err)
			}

			request := <-requests
			if got, want := request.method, http.MethodPost; got != want {
				t.Errorf("method = %q, want %q", got, want)
			}
			if got, want := request.path, "/testimonials"; got != want {
				t.Errorf("path = %q, want %q", got, want)
			}
			if got, want := request.contentType, "application/json"; got != want {
				t.Errorf("Content-Type = %q, want %q", got, want)
			}
			if got, want := request.idempotencyKey, tt.idempotencyKey; got != want {
				t.Errorf("Idempotency-Key = %q, want %q", got, want)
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
				"id", "version", "published", "createdAt", "updatedAt", "createdBy", "updatedBy", "links",
			} {
				if _, ok := request.body[name]; ok {
					t.Errorf("body[%q] is present, want a server-owned field absent", name)
				}
			}
			if got, want := testimonial.ID, testimonialID; got != want {
				t.Errorf("ID = %q, want %q", got, want)
			}
			if got, want := testimonial.Version, 1; got != want {
				t.Errorf("Version = %d, want %d", got, want)
			}
			if got, want := testimonial.WorkIDs, []string{testimonialWorkID, testimonialSecondWorkID}; !reflect.DeepEqual(got, want) {
				t.Errorf("WorkIDs = %v, want %v", got, want)
			}
		})
	}
}

func TestUpdateTestimonial_SendsPatch(t *testing.T) {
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
		writeJSON(t, w, http.StatusOK, testimonialJSON(testimonialID, 4, testimonialWorkID, testimonialSecondWorkID))
	}))
	t.Cleanup(server.Close)

	client := newTestClient(t, server.URL, staticTokenSource("access-token"))
	patch := TestimonialPatch{
		Version:      3,
		Published:    Some(true),
		Author:       Some("First Author"),
		Location:     Some(LocalizedText{PTBR: "São Paulo, Brasil", EN: "São Paulo, Brazil"}),
		Quote:        Some(LocalizedText{PTBR: "A obra chegou.", EN: "The work arrived."}),
		PhotoMediaID: Null[string](),
		WorkIDs:      Some([]string{testimonialWorkID, testimonialSecondWorkID}),
		SortOrder:    Some(0),
	}
	testimonial, err := UpdateTestimonial(context.Background(), client, Link{
		Href:       "/testimonials/" + testimonialID,
		Rel:        "update",
		HTTPMethod: http.MethodPatch,
	}, patch, "update-testimonial-1")
	if err != nil {
		t.Fatalf("UpdateTestimonial() error = %v, want nil", err)
	}

	request := <-requests
	if got, want := request.method, http.MethodPatch; got != want {
		t.Errorf("method = %q, want %q", got, want)
	}
	if got, want := request.path, "/testimonials/"+testimonialID; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if got, want := request.contentType, "application/json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := request.idempotencyKey, "update-testimonial-1"; got != want {
		t.Errorf("Idempotency-Key = %q, want %q", got, want)
	}
	if got, want := request.authorization, "Bearer access-token"; got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}

	wantBody := map[string]string{
		"version":      "3",
		"published":    "true",
		"author":       `"First Author"`,
		"location":     `{"ptBR":"São Paulo, Brasil","en":"São Paulo, Brazil"}`,
		"quote":        `{"ptBR":"A obra chegou.","en":"The work arrived."}`,
		"photoMediaId": "null",
		"workIds":      fmt.Sprintf(`[%q,%q]`, testimonialWorkID, testimonialSecondWorkID),
		"sortOrder":    "0",
	}
	if got, want := len(request.body), len(wantBody); got != want {
		t.Errorf("len(body) = %d, want %d: %v", got, want, request.body)
	}
	for name, want := range wantBody {
		got, ok := request.body[name]
		if !ok {
			t.Errorf("body[%q] is absent, want %s", name, want)
			continue
		}
		if string(got) != want {
			t.Errorf("body[%q] = %s, want %s", name, got, want)
		}
	}
	if got, want := testimonial.Version, 4; got != want {
		t.Errorf("Version = %d, want %d", got, want)
	}
	if got, want := testimonial.WorkIDs, []string{testimonialWorkID, testimonialSecondWorkID}; !reflect.DeepEqual(got, want) {
		t.Errorf("WorkIDs = %v, want %v", got, want)
	}
}

func TestUpdateTestimonial_RejectsNonMutationLink(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := UpdateTestimonial(context.Background(), client, Link{
		Href:       "/testimonials/" + testimonialID,
		Rel:        "update",
		HTTPMethod: http.MethodGet,
	}, TestimonialPatch{Version: 1}, "")
	if err == nil || !strings.Contains(err.Error(), "not a mutation") {
		t.Fatalf("UpdateTestimonial() error = %v, want an error naming a non-mutation link", err)
	}
}

func TestTestimonialPatch_DistinguishesAbsentFromNull(t *testing.T) {
	t.Parallel()
	t.Run("encodes unset fields away and null fields as null", func(t *testing.T) {
		t.Parallel()
		patch := TestimonialPatch{
			Version:      2,
			Published:    Some(false),
			Author:       Some("First Author"),
			PhotoMediaID: Null[string](),
		}
		encoded, err := json.Marshal(patch)
		if err != nil {
			t.Fatalf("Marshal() error = %v, want nil", err)
		}
		fields := decodeFields(t, encoded)

		got, ok := fields["photoMediaId"]
		if !ok {
			t.Error("body[\"photoMediaId\"] is absent, want null")
		} else if string(got) != "null" {
			t.Errorf("body[\"photoMediaId\"] = %s, want null", got)
		}
		want := map[string]string{
			"version":   "2",
			"published": "false",
			"author":    `"First Author"`,
		}
		for name, want := range want {
			got, ok := fields[name]
			if !ok {
				t.Errorf("body[%q] is absent, want %s", name, want)
				continue
			}
			if string(got) != want {
				t.Errorf("body[%q] = %s, want %s", name, got, want)
			}
		}
		for _, name := range []string{"location", "quote", "sortOrder"} {
			if _, ok := fields[name]; ok {
				t.Errorf("body[%q] is present, want the unset field absent", name)
			}
		}
	})

	t.Run("encodes workIds as absent, a replacement list, an empty list, or null", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			workIDs Optional[[]string]
			want    string
			present bool
		}{
			{
				name: "omits unset workIds",
			},
			{
				name:    "replaces with the ordered list",
				workIDs: Some([]string{testimonialSecondWorkID, testimonialWorkID}),
				want:    fmt.Sprintf(`[%q,%q]`, testimonialSecondWorkID, testimonialWorkID),
				present: true,
			},
			{
				name:    "clears with an empty list",
				workIDs: Some([]string{}),
				want:    `[]`,
				present: true,
			},
			{
				name:    "sends null",
				workIDs: Null[[]string](),
				want:    `null`,
				present: true,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				encoded, err := json.Marshal(TestimonialPatch{Version: 2, WorkIDs: tt.workIDs})
				if err != nil {
					t.Fatalf("Marshal() error = %v, want nil", err)
				}
				fields := decodeFields(t, encoded)
				got, ok := fields["workIds"]
				if !tt.present {
					if ok {
						t.Errorf("body[\"workIds\"] = %s, want the absent field omitted", got)
					}
					return
				}
				if !ok {
					t.Errorf("body[\"workIds\"] is absent, want %s", tt.want)
					return
				}
				if string(got) != tt.want {
					t.Errorf("body[\"workIds\"] = %s, want %s", got, tt.want)
				}
			})
		}
	})

	t.Run("decodes absent fields and null fields differently", func(t *testing.T) {
		t.Parallel()
		source := `{"version":2,"photoMediaId":null,"quote":{"ptBR":"A obra chegou.","en":"The work arrived."}}`
		var patch TestimonialPatch
		if err := json.Unmarshal([]byte(source), &patch); err != nil {
			t.Fatalf("Unmarshal() error = %v, want nil", err)
		}
		encoded, err := json.Marshal(patch)
		if err != nil {
			t.Fatalf("Marshal() error = %v, want nil", err)
		}
		fields := decodeFields(t, encoded)

		want := map[string]string{
			"version":      "2",
			"photoMediaId": "null",
			"quote":        `{"ptBR":"A obra chegou.","en":"The work arrived."}`,
		}
		for name, want := range want {
			got, ok := fields[name]
			if !ok {
				t.Errorf("body[%q] is absent, want %s", name, want)
				continue
			}
			if string(got) != want {
				t.Errorf("body[%q] = %s, want %s", name, got, want)
			}
		}
		for _, name := range []string{"published", "author", "location", "workIds", "sortOrder"} {
			if _, ok := fields[name]; ok {
				t.Errorf("body[%q] is present, want the absent field absent", name)
			}
		}
	})

	t.Run("decodes workIds absent, a list, an empty list, and null", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			source  string
			want    string
			present bool
		}{
			{
				name:   "keeps absent workIds absent",
				source: `{"version":2}`,
			},
			{
				name:    "decodes the ordered list",
				source:  fmt.Sprintf(`{"version":2,"workIds":[%q,%q]}`, testimonialSecondWorkID, testimonialWorkID),
				want:    fmt.Sprintf(`[%q,%q]`, testimonialSecondWorkID, testimonialWorkID),
				present: true,
			},
			{
				name:    "decodes an empty list as present",
				source:  `{"version":2,"workIds":[]}`,
				want:    `[]`,
				present: true,
			},
			{
				name:    "decodes null as an explicit null",
				source:  `{"version":2,"workIds":null}`,
				want:    `null`,
				present: true,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				var patch TestimonialPatch
				if err := json.Unmarshal([]byte(tt.source), &patch); err != nil {
					t.Fatalf("Unmarshal() error = %v, want nil", err)
				}
				encoded, err := json.Marshal(patch)
				if err != nil {
					t.Fatalf("Marshal() error = %v, want nil", err)
				}
				fields := decodeFields(t, encoded)
				got, ok := fields["workIds"]
				if !tt.present {
					if ok {
						t.Errorf("body[\"workIds\"] = %s, want the absent field omitted", got)
					}
					return
				}
				if !ok {
					t.Errorf("body[\"workIds\"] is absent, want %s", tt.want)
					return
				}
				if string(got) != tt.want {
					t.Errorf("body[\"workIds\"] = %s, want %s", got, tt.want)
				}
			})
		}
	})
}
