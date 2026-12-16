package studio

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// ReleaseStatus is the build state of a release.
type ReleaseStatus string

const (
	// ReleaseStatusQueued is a release whose snapshot is written and whose workflow has not started.
	ReleaseStatusQueued ReleaseStatus = "queued"
	// ReleaseStatusBuilding is a release whose workflow is running.
	ReleaseStatusBuilding ReleaseStatus = "building"
	// ReleaseStatusDeployed is a release whose workflow deployed the site.
	ReleaseStatusDeployed ReleaseStatus = "deployed"
	// ReleaseStatusFailed is a release whose snapshot, workflow, or deploy failed.
	ReleaseStatusFailed ReleaseStatus = "failed"
)

// ReleaseLinks are the links the release resource advertises.
type ReleaseLinks struct {
	Self Link `json:"self"`
}

// Release is one immutable snapshot and its build state, as the API returns it. The optional fields
// are absent until the release advances. GitHubUnavailable is a response-only field set by
// GET /releases/{id} when the status refresh from GitHub failed; the stored status is still one of
// the four ReleaseStatus values.
type Release struct {
	ID                string        `json:"id"`
	SchemaVersion     int           `json:"schemaVersion"`
	SnapshotKey       string        `json:"snapshotKey,omitempty"`
	Status            ReleaseStatus `json:"status"`
	GitHubUnavailable bool          `json:"githubUnavailable,omitempty"`
	GitHubRunID       *string       `json:"githubRunId,omitempty"`
	LastKnownStatus   *string       `json:"lastKnownStatus,omitempty"`
	LastCheckedAt     *time.Time    `json:"lastCheckedAt,omitempty"`
	FailureReason     *string       `json:"failureReason,omitempty"`
	CreatedAt         time.Time     `json:"createdAt"`
	DeployedAt        *time.Time    `json:"deployedAt,omitempty"`
	Links             ReleaseLinks  `json:"links"`
}

// ReleaseCollectionLinks are the links on one release page.
type ReleaseCollectionLinks struct {
	Self Link  `json:"self"`
	Next *Link `json:"next,omitempty"`
}

// ReleaseCollection is one page of releases, newest first.
type ReleaseCollection struct {
	Releases   []Release              `json:"releases"`
	NextCursor string                 `json:"nextCursor,omitempty"`
	Links      ReleaseCollectionLinks `json:"links"`
}

// GetRelease expands the templated release link for id and returns the release.
func GetRelease(ctx context.Context, client *Client, releaseLink Link, id string) (Release, error) {
	if id == "" {
		return Release{}, errors.New("studio: release id is required")
	}
	return Get[Release](ctx, client, Expand(releaseLink, map[string]string{"id": id}))
}

// ListReleases follows the releases link with limit and cursor and returns one page. The caller
// follows collection.Links.Next for the next page.
func ListReleases(ctx context.Context, client *Client, releasesLink Link, limit int, cursor string) (ReleaseCollection, error) {
	if limit < 0 {
		return ReleaseCollection{}, fmt.Errorf("studio: release limit must not be negative, got %d", limit)
	}
	query := map[string]string{"cursor": cursor}
	if limit > 0 {
		query["limit"] = strconv.Itoa(limit)
	}
	return Get[ReleaseCollection](ctx, client, WithQuery(releasesLink, query))
}

// CreateRelease posts the empty object to the create link and returns the queued release. The
// Idempotency-Key header is sent when idempotencyKey is not empty.
func CreateRelease(ctx context.Context, client *Client, createLink Link, idempotencyKey string) (Release, error) {
	return mutate[Release](ctx, client, createLink, struct{}{}, idempotencyKey)
}
