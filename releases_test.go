package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	releaseID            = "01JX8Z5K4M6Q2R7T9V1W3Y5A7R"
	failedReleaseID      = "01JX8Z5K4M6Q2R7T9V1W3Y5A7S"
	unavailableReleaseID = "01JX8Z5K4M6Q2R7T9V1W3Y5A7T"
	releaseCursor        = "eyJnc2kxc2siOiJSRUxFQVNFIzIwMjYtMTEtMTFUMDk6MzA6MDBaIzAxSlg4WjVLNE02UTJSN1Q5VjFXM1k1QTdTIn0"
	releaseSnapshotKey   = "releases/01JX8Z5K4M6Q2R7T9V1W3Y5A7R/content.json"
)

func readReleaseFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/release.json")
	if err != nil {
		t.Fatalf("read testdata/release.json: %v", err)
	}
	return data
}

func readReleasesFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/releases.json")
	if err != nil {
		t.Fatalf("read testdata/releases.json: %v", err)
	}
	return data
}

func readUnavailableReleaseFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/release-github-unavailable.json")
	if err != nil {
		t.Fatalf("read testdata/release-github-unavailable.json: %v", err)
	}
	return data
}

func releaseWire(status, failureReason string) string {
	reason := ""
	if failureReason != "" {
		reason = fmt.Sprintf("\n\t\t\"failureReason\": %q,", failureReason)
	}
	snapshotKey := fmt.Sprintf("\n\t\t\"snapshotKey\": %q,", releaseSnapshotKey)
	if status == string(ReleaseStatusFailed) {
		snapshotKey = ""
	}
	return fmt.Sprintf(`{
		"id": %q,
		"schemaVersion": 2,%s
		"status": %q,%s
		"createdAt": "2026-11-12T10:00:00Z",
		"links": {"self": {"href": "/releases/%s", "rel": "self", "httpMethod": "GET"}}
	}`, releaseID, snapshotKey, status, reason, releaseID)
}

func TestRelease_GoldenDocument(t *testing.T) {
	t.Parallel()
	var release Release
	if err := json.Unmarshal(readReleaseFixture(t), &release); err != nil {
		t.Fatalf("decode testdata/release.json: %v", err)
	}
	want := Release{
		ID:            releaseID,
		SchemaVersion: 2,
		SnapshotKey:   releaseSnapshotKey,
		Status:        ReleaseStatusQueued,
		CreatedAt:     time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC),
		Links: ReleaseLinks{
			Self: Link{Href: "/releases/" + releaseID, Rel: "self", HTTPMethod: http.MethodGet},
		},
	}
	if !reflect.DeepEqual(release, want) {
		t.Errorf("Release = %+v, want %+v", release, want)
	}
}

func TestRelease_GitHubUnavailableGoldenDocument(t *testing.T) {
	t.Parallel()
	var release Release
	if err := json.Unmarshal(readUnavailableReleaseFixture(t), &release); err != nil {
		t.Fatalf("decode testdata/release-github-unavailable.json: %v", err)
	}
	checkedAt := time.Date(2026, 11, 12, 10, 5, 0, 0, time.UTC)
	deployedAt := time.Date(2026, 11, 12, 10, 4, 0, 0, time.UTC)
	want := Release{
		ID:                unavailableReleaseID,
		SchemaVersion:     2,
		SnapshotKey:       "releases/" + unavailableReleaseID + "/content.json",
		Status:            ReleaseStatusDeployed,
		GitHubUnavailable: true,
		GitHubRunID:       ptr("123456789"),
		LastKnownStatus:   ptr("completed"),
		LastCheckedAt:     &checkedAt,
		CreatedAt:         time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC),
		DeployedAt:        &deployedAt,
		Links: ReleaseLinks{
			Self: Link{Href: "/releases/" + unavailableReleaseID, Rel: "self", HTTPMethod: http.MethodGet},
		},
	}
	if !reflect.DeepEqual(release, want) {
		t.Errorf("Release = %+v, want %+v", release, want)
	}
}

func TestRelease_MarshalsGitHubUnavailableOnlyWhenTrue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		unavailable bool
		wantField   bool
	}{
		{name: "omitted when false", unavailable: false, wantField: false},
		{name: "included when true", unavailable: true, wantField: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			release := Release{
				ID:                releaseID,
				SchemaVersion:     2,
				SnapshotKey:       releaseSnapshotKey,
				Status:            ReleaseStatusDeployed,
				GitHubUnavailable: tt.unavailable,
				CreatedAt:         time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC),
				Links: ReleaseLinks{
					Self: Link{Href: "/releases/" + releaseID, Rel: "self", HTTPMethod: http.MethodGet},
				},
			}
			encoded, err := json.Marshal(release)
			if err != nil {
				t.Fatalf("Marshal() error = %v, want nil", err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatalf("Unmarshal() error = %v, want nil", err)
			}
			value, ok := fields["githubUnavailable"]
			if ok != tt.wantField {
				t.Fatalf("marshaled githubUnavailable present = %v, want %v: %s", ok, tt.wantField, encoded)
			}
			if tt.wantField && string(value) != "true" {
				t.Errorf("marshaled githubUnavailable = %s, want true", value)
			}
		})
	}
}

func TestRelease_FailedOmitsSnapshotKey(t *testing.T) {
	t.Parallel()
	release := Release{
		ID:            failedReleaseID,
		SchemaVersion: 2,
		Status:        ReleaseStatusFailed,
		CreatedAt:     time.Date(2026, 11, 11, 9, 30, 0, 0, time.UTC),
		Links: ReleaseLinks{
			Self: Link{Href: "/releases/" + failedReleaseID, Rel: "self", HTTPMethod: http.MethodGet},
		},
	}
	encoded, err := json.Marshal(release)
	if err != nil {
		t.Fatalf("Marshal() error = %v, want nil", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("Unmarshal() error = %v, want nil", err)
	}
	if _, ok := fields["snapshotKey"]; ok {
		t.Errorf("marshaled failed release has snapshotKey = %s, want the field omitted", fields["snapshotKey"])
	}

	var decoded Release
	if err := json.Unmarshal([]byte(releaseWire(string(ReleaseStatusFailed), "The snapshot write failed.")), &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v, want nil", err)
	}
	if decoded.SnapshotKey != "" {
		t.Errorf("SnapshotKey = %q, want empty", decoded.SnapshotKey)
	}
}

func TestReleaseCollection_GoldenDocument(t *testing.T) {
	t.Parallel()
	var collection ReleaseCollection
	if err := json.Unmarshal(readReleasesFixture(t), &collection); err != nil {
		t.Fatalf("decode testdata/releases.json: %v", err)
	}
	want := []Release{
		{
			ID:            releaseID,
			SchemaVersion: 2,
			SnapshotKey:   releaseSnapshotKey,
			Status:        ReleaseStatusQueued,
			CreatedAt:     time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC),
			Links: ReleaseLinks{
				Self: Link{Href: "/releases/" + releaseID, Rel: "self", HTTPMethod: http.MethodGet},
			},
		},
		{
			ID:            failedReleaseID,
			SchemaVersion: 2,
			Status:        ReleaseStatusFailed,
			FailureReason: ptr("The snapshot write failed."),
			CreatedAt:     time.Date(2026, 11, 11, 9, 30, 0, 0, time.UTC),
			Links: ReleaseLinks{
				Self: Link{Href: "/releases/" + failedReleaseID, Rel: "self", HTTPMethod: http.MethodGet},
			},
		},
	}
	if !reflect.DeepEqual(collection.Releases, want) {
		t.Errorf("Releases = %+v, want %+v", collection.Releases, want)
	}
	if got, want := collection.NextCursor, releaseCursor; got != want {
		t.Errorf("NextCursor = %q, want %q", got, want)
	}
	if got, want := collection.Links.Self.Href, "/releases?limit=2"; got != want {
		t.Errorf("Links.Self.Href = %q, want %q", got, want)
	}
	if collection.Links.Next == nil {
		t.Fatal("Links.Next = nil, want a next link")
	}
	if got, want := collection.Links.Next.Href, "/releases?cursor="+releaseCursor+"&limit=2"; got != want {
		t.Errorf("Links.Next.Href = %q, want %q", got, want)
	}
	if got, want := collection.Links.Next.Rel, "next"; got != want {
		t.Errorf("Links.Next.Rel = %q, want %q", got, want)
	}
}

func TestRelease_DecodesStatusAndFailureReason(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		wireStatus    string
		failureReason string
		wantStatus    ReleaseStatus
		wantReason    *string
	}{
		{
			name:       "queued",
			wireStatus: "queued",
			wantStatus: ReleaseStatusQueued,
		},
		{
			name:       "building",
			wireStatus: "building",
			wantStatus: ReleaseStatusBuilding,
		},
		{
			name:       "deployed",
			wireStatus: "deployed",
			wantStatus: ReleaseStatusDeployed,
		},
		{
			name:          "failed with a reason",
			wireStatus:    "failed",
			failureReason: "The snapshot write failed.",
			wantStatus:    ReleaseStatusFailed,
			wantReason:    ptr("The snapshot write failed."),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var release Release
			if err := json.Unmarshal([]byte(releaseWire(tt.wireStatus, tt.failureReason)), &release); err != nil {
				t.Fatalf("Unmarshal() error = %v, want nil", err)
			}
			if got := release.Status; got != tt.wantStatus {
				t.Errorf("Status = %q, want %q", got, tt.wantStatus)
			}
			if !reflect.DeepEqual(release.FailureReason, tt.wantReason) {
				t.Errorf("FailureReason = %v, want %v", release.FailureReason, tt.wantReason)
			}
			if release.GitHubRunID != nil || release.LastKnownStatus != nil || release.LastCheckedAt != nil || release.DeployedAt != nil {
				t.Errorf("optional fields = githubRunId %v, lastKnownStatus %v, lastCheckedAt %v, deployedAt %v; want all nil",
					release.GitHubRunID, release.LastKnownStatus, release.LastCheckedAt, release.DeployedAt)
			}
		})
	}
}

func TestRelease_DecodesRunFieldsAndTimestamps(t *testing.T) {
	t.Parallel()
	source := `{
		"id": "` + releaseID + `",
		"schemaVersion": 2,
		"snapshotKey": "` + releaseSnapshotKey + `",
		"status": "deployed",
		"githubRunId": "123456789",
		"lastKnownStatus": "completed",
		"lastCheckedAt": "2026-11-12T10:05:00Z",
		"createdAt": "2026-11-12T10:00:00Z",
		"deployedAt": "2026-11-12T10:04:00Z",
		"links": {"self": {"href": "/releases/` + releaseID + `", "rel": "self", "httpMethod": "GET"}}
	}`
	var release Release
	if err := json.Unmarshal([]byte(source), &release); err != nil {
		t.Fatalf("Unmarshal() error = %v, want nil", err)
	}
	if got, want := release.GitHubRunID, ptr("123456789"); !reflect.DeepEqual(got, want) {
		t.Errorf("GitHubRunID = %v, want %v", got, want)
	}
	if got, want := release.LastKnownStatus, ptr("completed"); !reflect.DeepEqual(got, want) {
		t.Errorf("LastKnownStatus = %v, want %v", got, want)
	}
	wantCheckedAt := time.Date(2026, 11, 12, 10, 5, 0, 0, time.UTC)
	if release.LastCheckedAt == nil || !release.LastCheckedAt.Equal(wantCheckedAt) {
		t.Errorf("LastCheckedAt = %v, want %v", release.LastCheckedAt, wantCheckedAt)
	}
	wantDeployedAt := time.Date(2026, 11, 12, 10, 4, 0, 0, time.UTC)
	if release.DeployedAt == nil || !release.DeployedAt.Equal(wantDeployedAt) {
		t.Errorf("DeployedAt = %v, want %v", release.DeployedAt, wantDeployedAt)
	}
	wantCreatedAt := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	if !release.CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", release.CreatedAt, wantCreatedAt)
	}
}

func TestGetRelease_ExpandsTemplatedLink(t *testing.T) {
	t.Parallel()
	paths := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		writeJSON(t, w, http.StatusOK, releaseWire("queued", ""))
	}))
	t.Cleanup(server.Close)

	client := newTestClient(t, server.URL, staticTokenSource("access-token"))
	release, err := GetRelease(context.Background(), client, Link{
		Href:       "/releases/{id}",
		Rel:        "release",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, releaseID)
	if err != nil {
		t.Fatalf("GetRelease() error = %v, want nil", err)
	}
	if got, want := <-paths, "/releases/"+releaseID; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
	if got, want := release.ID, releaseID; got != want {
		t.Errorf("ID = %q, want %q", got, want)
	}
	if got, want := release.Status, ReleaseStatusQueued; got != want {
		t.Errorf("Status = %q, want %q", got, want)
	}
}

func TestGetRelease_RejectsEmptyID(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := GetRelease(context.Background(), client, Link{
		Href:       "/releases/{id}",
		Rel:        "release",
		HTTPMethod: http.MethodGet,
		Templated:  true,
	}, "")
	if err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Fatalf("GetRelease() error = %v, want an error naming the missing id", err)
	}
}

func TestListReleases_RejectsNegativeLimit(t *testing.T) {
	t.Parallel()
	client := newTestClient(t, "https://api.example.com", staticTokenSource("access-token"))
	_, err := ListReleases(context.Background(), client, Link{
		Href:       "/releases",
		Rel:        "releases",
		HTTPMethod: http.MethodGet,
	}, -1, "")
	if err == nil || !strings.Contains(err.Error(), "must not be negative") {
		t.Fatalf("ListReleases() error = %v, want an error naming the negative limit", err)
	}
}

func TestListReleases_AppliesLimitAndCursor(t *testing.T) {
	t.Parallel()
	fixture := readReleasesFixture(t)
	tests := []struct {
		name   string
		limit  int
		cursor string
		want   map[string]string
	}{
		{
			name: "sends no query without a limit or cursor",
			want: map[string]string{},
		},
		{
			name:  "sends the limit",
			limit: 2,
			want:  map[string]string{"limit": "2"},
		},
		{
			name:   "sends the cursor",
			cursor: releaseCursor,
			want:   map[string]string{"cursor": releaseCursor},
		},
		{
			name:   "sends the limit and cursor",
			limit:  2,
			cursor: releaseCursor,
			want:   map[string]string{"limit": "2", "cursor": releaseCursor},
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
			collection, err := ListReleases(context.Background(), client, Link{
				Href:       "/releases",
				Rel:        "releases",
				HTTPMethod: http.MethodGet,
			}, tt.limit, tt.cursor)
			if err != nil {
				t.Fatalf("ListReleases() error = %v, want nil", err)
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
			if len(collection.Releases) == 0 {
				t.Fatal("len(Releases) = 0, want the fixture's releases")
			}
			if got, want := collection.Releases[0].ID, releaseID; got != want {
				t.Errorf("Releases[0].ID = %q, want %q", got, want)
			}
			if got, want := collection.NextCursor, releaseCursor; got != want {
				t.Errorf("NextCursor = %q, want %q", got, want)
			}
		})
	}
}

type observedReleaseRequest struct {
	method         string
	path           string
	contentType    string
	idempotencyKey string
	authorization  string
	body           string
}

func TestCreateRelease_SendsEmptyObjectAndHeaders(t *testing.T) {
	t.Parallel()
	fixture := readReleaseFixture(t)
	tests := []struct {
		name           string
		idempotencyKey string
	}{
		{name: "with an idempotency key", idempotencyKey: "create-release-1"},
		{name: "without an idempotency key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requests := make(chan observedReleaseRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read request body: %v", err)
				}
				requests <- observedReleaseRequest{
					method:         r.Method,
					path:           r.URL.Path,
					contentType:    r.Header.Get("Content-Type"),
					idempotencyKey: r.Header.Get("Idempotency-Key"),
					authorization:  r.Header.Get("Authorization"),
					body:           string(body),
				}
				writeJSON(t, w, http.StatusAccepted, string(fixture))
			}))
			t.Cleanup(server.Close)

			client := newTestClient(t, server.URL, staticTokenSource("access-token"))
			release, err := CreateRelease(context.Background(), client, Link{
				Href:       "/releases",
				Rel:        "create-release",
				HTTPMethod: http.MethodPost,
			}, tt.idempotencyKey)
			if err != nil {
				t.Fatalf("CreateRelease() error = %v, want nil", err)
			}

			request := <-requests
			if got, want := request.method, http.MethodPost; got != want {
				t.Errorf("method = %q, want %q", got, want)
			}
			if got, want := request.path, "/releases"; got != want {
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
			if got, want := request.body, "{}"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			if got, want := release.ID, releaseID; got != want {
				t.Errorf("ID = %q, want %q", got, want)
			}
			if got, want := release.Status, ReleaseStatusQueued; got != want {
				t.Errorf("Status = %q, want %q", got, want)
			}
		})
	}
}
