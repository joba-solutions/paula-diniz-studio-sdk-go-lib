# paula-diniz-studio-sdk-go-lib

Go client for the Paula Diniz Studio API.

Module `github.com/joba-solutions/paula-diniz-studio-sdk-go-lib`, package `studio`.

## Install

```bash
go get github.com/joba-solutions/paula-diniz-studio-sdk-go-lib
```

## Release

Merging to `main` computes the next version from the last tag and the commit messages, then pushes the tag. `#major` and `#minor` in the commit message select the increment; otherwise the patch increases. The tag is the published module, and a tag is never moved.

Consumers pin the tag:

```bash
go get github.com/joba-solutions/paula-diniz-studio-sdk-go-lib@v0.1.0
```

## Use

```go
import (
	"context"

	"github.com/joba-solutions/paula-diniz-studio-sdk-go-lib"
)

// tokenSource supplies a Clerk access token for each request.
type tokenSource struct{}

func (tokenSource) Token(ctx context.Context) (string, error) {
	return "access-token", nil
}

func readMe(ctx context.Context) (studio.Me, error) {
	client, err := studio.NewClient(studio.ClientOptions{
		Base:        "https://api.example.com",
		TokenSource: tokenSource{},
	})
	if err != nil {
		return studio.Me{}, err
	}

	document, err := studio.Get[studio.Home](ctx, client, studio.HomeLink)
	if err != nil {
		return studio.Me{}, err
	}
	links, err := studio.ResolveHome(document)
	if err != nil {
		return studio.Me{}, err
	}
	return studio.Get[studio.Me](ctx, client, links.Me)
}
```

`ResolveHome` requires all thirteen links the home promises: `me`, `categories`, `artworks`,
`artwork` (templated), `create-artwork`, `media` (templated), `create-media`, `releases`,
`release` (templated), `create-release`, `testimonials`, `testimonial` (templated), and
`create-testimonial`. It fails when the home drops one.

`studio.Categories` is the fixed category list:

```go
categories, err := studio.Get[studio.Categories](ctx, client, links.Categories)
```

Each `studio.Category` carries an `id`, a `slug`, and a `name`. `slug` and `name` are each a
`studio.LocalizedText` with `PTBR` and `EN` values. The six categories come in the API's fixed
order. The collection has a `self` link and no per-item links.

## Artworks

`studio.Artwork` is one work: its localized `slug`, `title`, `medium`, `description`, and `note`,
its `year`, `dimensions`, `categoryId`, `images`, `sortOrder`, `tags`, and `exhibition`, its
`version` and `published` state, its timestamps and actors, and its `self` and `update` links. The
optional fields are pointers and are nil when the API omits them.

`GetArtwork` expands the templated `artwork` link for an id:

```go
artwork, err := studio.GetArtwork(ctx, client, links.Artwork, "01ARZ3NDEKTSV4RRFFQ69G5F02")
```

`ListArtworks` follows the `artworks` link with a filter and returns one page. `Published` is a
pointer so `false` is sent; an empty `CategoryID`, `Cursor`, or zero `Limit` is not sent. Follow
`Links.Next` for the next page.

```go
collection, err := studio.ListArtworks(ctx, client, links.Artworks, studio.ArtworkFilter{
	Published:  &published,
	CategoryID: "animals",
	Limit:      20,
})
// collection.Artworks, collection.NextCursor, collection.Links.Next
```

`CreateArtwork` posts a draft to the `create-artwork` link. `UpdateArtwork` patches the artwork at
the resource's `update` link. Both decode the returned resource and never retry. When the key is
not empty, they send it as `Idempotency-Key`.

```go
created, err := studio.CreateArtwork(ctx, client, links.CreateArtwork, studio.ArtworkCreate{
	Title: &studio.LocalizedText{PTBR: "O Caminho", EN: "The Path"},
}, idempotencyKey)

updated, err := studio.UpdateArtwork(ctx, client, created.Links.Update, studio.ArtworkPatch{
	Version: created.Version,
	Year:    studio.Null[int](),
	Title:   studio.Some(studio.LocalizedText{PTBR: "O Caminho", EN: "The Path"}),
}, idempotencyKey)
```

`studio.ArtworkPatch` is partial: a field left unset is absent from the request,
`studio.Some(value)` sets it, and `studio.Null[T]()` sends an explicit `null`. The API clears
`year`, `dimensions`, `categoryId`, `exhibition`, `note`, and `slug` with `null`. `version` is
always required.

## Media

`studio.Media` is one uploaded file: its `id`, `fileHash`, `contentType`, `purpose`, `status`,
`width`, `height`, `dominantColor`, `derivatives`, `failureReason`, `upload`, timestamps, and `self`
link. `width`, `height`, and `dominantColor` arrive once the processor finishes; `derivatives` is
empty until then. `failureReason` is present only when the media is `failed`, and `upload` only when
the client may upload.

`studio.MediaStatus` is `pending`, `processing`, `ready`, or `failed`. `studio.MediaPurpose` is
`artwork` or `testimonial`; the processor renders a `testimonial` photo in black and white.

`CreateMedia` registers the file hash, content type, and purpose at the `create-media` link and
returns the media record. An empty `Purpose` is omitted and the API defaults it to `artwork`:

```go
media, err := studio.CreateMedia(ctx, client, links.CreateMedia, studio.MediaCreate{
	FileHash:    fileHash,
	ContentType: "image/jpeg",
	Purpose:     studio.MediaPurposeTestimonial,
})
```

A new media or a failed retry carries `media.Upload`; a duplicate carries none. The call never
retries and sends no `Idempotency-Key`.

`GetMedia` expands the templated `media` link for an id:

```go
media, err := studio.GetMedia(ctx, client, links.Media, mediaID)
```

`Upload` posts the presigned form directly to S3, without the API client and without a bearer token:

```go
err := studio.Upload(ctx, httpClient, *media.Upload, file, fileSize)
```

It writes every signed field first and the file last, computes the exact `Content-Length` from the
field preamble, the file size, and the closing boundary, and streams the body so it is never
chunked. It applies a five-minute timeout. A non-2xx response returns `*studio.UploadError` with the
status and the body S3 sent.

## Releases

`studio.Release` is one release record: its `id`, `schemaVersion`, `snapshotKey` (absent on a failed release), `status`,
`githubRunId`, `lastKnownStatus`, `lastCheckedAt`, `failureReason`, `createdAt`, `deployedAt`, and
`self` link. `studio.ReleaseStatus` is `queued`, `building`, `deployed`, or `failed`.

`CreateRelease` posts the empty object to the `create-release` link and returns the release with
status `queued`; it sends `Idempotency-Key` when one is given and never retries:

```go
release, err := studio.CreateRelease(ctx, client, links.CreateRelease, idempotencyKey)
```

`ListReleases` follows the `releases` link with an optional limit and cursor; `GetRelease` expands
the templated `release` link:

```go
page, err := studio.ListReleases(ctx, client, links.Releases, 20, "")
seen, err := studio.GetRelease(ctx, client, links.Release, release.ID)
```

## Testimonials

`studio.Testimonial` is one client's quote: its `id`, `version`, `published`, `author`, `location`,
`quote`, `photoMediaId`, `workIds`, `sortOrder`, timestamps, actors, and `self` and `update` links.
`workIds` is the ordered list of referenced works and is empty when the testimonial references none.
`author`, `location`, `quote`, and `photoMediaId` are pointers and are nil when the API omits them;
a draft omits `author`, `location`, and `quote` until they are set.

`GetTestimonial` expands the templated `testimonial` link for an id:

```go
testimonial, err := studio.GetTestimonial(ctx, client, links.Testimonial, id)
```

`ListTestimonials` follows the `testimonials` link with a filter and returns one page. `Published`
is a pointer so `false` is sent; an empty `Cursor` and zero `Limit` are not sent. Follow `Links.Next`
for the next page.

```go
collection, err := studio.ListTestimonials(ctx, client, links.Testimonials, studio.TestimonialFilter{
	Published: &published,
	Limit:     20,
})
// collection.Testimonials, collection.NextCursor, collection.Links.Next
```

`CreateTestimonial` posts a draft to the `create-testimonial` link. `UpdateTestimonial` patches the
testimonial at the resource's `update` link. Both decode the returned resource and never retry. When
the key is not empty, they send it as `Idempotency-Key`.

```go
created, err := studio.CreateTestimonial(ctx, client, links.CreateTestimonial, studio.TestimonialCreate{
	Author:   "Author Name",
	Location: &studio.LocalizedText{PTBR: "São Paulo, Brasil", EN: "São Paulo, Brazil"},
	Quote:    &studio.LocalizedText{PTBR: "Texto do depoimento.", EN: "Testimonial text."},
}, idempotencyKey)

updated, err := studio.UpdateTestimonial(ctx, client, created.Links.Update, studio.TestimonialPatch{
	Version:   created.Version,
	Published: studio.Some(true),
	WorkIDs:   studio.Some([]string{"01ARZ3NDEKTSV4RRFFQ69G5F02"}),
}, idempotencyKey)
```

`studio.TestimonialPatch` is partial: a field left unset is absent from the request,
`studio.Some(value)` sets it, and `studio.Null[T]()` sends an explicit `null`. The API clears
`photoMediaId` with `null` and rejects `null` for `workIds` with `400`. `WorkIDs` is absent when
unset, replaced by `Some` with a non-nil slice, and cleared by `Some` with an empty slice;
`studio.Null[[]string]()` sends `null`. `version` is always required.

## Client

`Expand` replaces a templated link's placeholders and `WithQuery` appends query parameters,
skipping empty values. `GetArtwork`, `ListArtworks`, `GetRelease`, `ListReleases`, `GetTestimonial`,
and `ListTestimonials` use them.

`Base` is the API origin. Links carry only paths, and the client joins them to `Base`.

`Client.Follow` returns the response for the caller to read and close. `Get[T]` follows the link
and decodes its JSON body into `T`. A mutation sends a JSON body with the `application/json`
content type.

GET requests retry `429`, `500`, `502`, `503` and `504` up to three attempts with exponential
backoff. Mutations never retry.

A non-2xx response returns `*studio.APIError` with the status, the parsed `{message, errors}` body,
and the edge's `www-authenticate` reason. The token is read from `TokenSource` for every request and
is never logged.
