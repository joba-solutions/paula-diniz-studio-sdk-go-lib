package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func completeHomeLinks() map[string]Link {
	return map[string]Link{
		"me":                 {Href: "/me", Rel: "me", HTTPMethod: "GET"},
		"categories":         {Href: "/categories", Rel: "categories", HTTPMethod: "GET"},
		"artworks":           {Href: "/artworks", Rel: "artworks", HTTPMethod: "GET"},
		"artwork":            {Href: "/artworks/{id}", Rel: "artwork", HTTPMethod: "GET", Templated: true},
		"create-artwork":     {Href: "/artworks", Rel: "create-artwork", HTTPMethod: "POST"},
		"media":              {Href: "/media/{id}", Rel: "media", HTTPMethod: "GET", Templated: true},
		"create-media":       {Href: "/media", Rel: "create-media", HTTPMethod: "POST"},
		"releases":           {Href: "/releases", Rel: "releases", HTTPMethod: "GET"},
		"release":            {Href: "/releases/{id}", Rel: "release", HTTPMethod: "GET", Templated: true},
		"create-release":     {Href: "/releases", Rel: "create-release", HTTPMethod: "POST"},
		"testimonials":       {Href: "/testimonials", Rel: "testimonials", HTTPMethod: "GET"},
		"testimonial":        {Href: "/testimonials/{id}", Rel: "testimonial", HTTPMethod: "GET", Templated: true},
		"create-testimonial": {Href: "/testimonials", Rel: "create-testimonial", HTTPMethod: "POST"},
	}
}

func homeWithout(rels ...string) map[string]Link {
	links := completeHomeLinks()
	for _, rel := range rels {
		delete(links, rel)
	}
	return links
}

func TestResolveHome(t *testing.T) {
	t.Parallel()
	want := HomeLinks{
		Me:                Link{Href: "/me", Rel: "me", HTTPMethod: "GET"},
		Categories:        Link{Href: "/categories", Rel: "categories", HTTPMethod: "GET"},
		Artworks:          Link{Href: "/artworks", Rel: "artworks", HTTPMethod: "GET"},
		Artwork:           Link{Href: "/artworks/{id}", Rel: "artwork", HTTPMethod: "GET", Templated: true},
		CreateArtwork:     Link{Href: "/artworks", Rel: "create-artwork", HTTPMethod: "POST"},
		Media:             Link{Href: "/media/{id}", Rel: "media", HTTPMethod: "GET", Templated: true},
		CreateMedia:       Link{Href: "/media", Rel: "create-media", HTTPMethod: "POST"},
		Releases:          Link{Href: "/releases", Rel: "releases", HTTPMethod: "GET"},
		Release:           Link{Href: "/releases/{id}", Rel: "release", HTTPMethod: "GET", Templated: true},
		CreateRelease:     Link{Href: "/releases", Rel: "create-release", HTTPMethod: "POST"},
		Testimonials:      Link{Href: "/testimonials", Rel: "testimonials", HTTPMethod: "GET"},
		Testimonial:       Link{Href: "/testimonials/{id}", Rel: "testimonial", HTTPMethod: "GET", Templated: true},
		CreateTestimonial: Link{Href: "/testimonials", Rel: "create-testimonial", HTTPMethod: "POST"},
	}
	tests := []struct {
		name    string
		home    Home
		want    HomeLinks
		wantErr string
	}{
		{
			name: "returns every link the home promises",
			home: Home{Links: completeHomeLinks()},
			want: want,
		},
		{
			name:    "fails when the me link is missing",
			home:    Home{Links: homeWithout("me")},
			wantErr: `home document missing link "me"`,
		},
		{
			name:    "fails when the categories link is missing",
			home:    Home{Links: homeWithout("categories")},
			wantErr: `home document missing link "categories"`,
		},
		{
			name:    "fails when the artworks link is missing",
			home:    Home{Links: homeWithout("artworks")},
			wantErr: `home document missing link "artworks"`,
		},
		{
			name:    "fails when the artwork link is missing",
			home:    Home{Links: homeWithout("artwork")},
			wantErr: `home document missing link "artwork"`,
		},
		{
			name:    "fails when the create-artwork link is missing",
			home:    Home{Links: homeWithout("create-artwork")},
			wantErr: `home document missing link "create-artwork"`,
		},
		{
			name:    "fails when the media link is missing",
			home:    Home{Links: homeWithout("media")},
			wantErr: `home document missing link "media"`,
		},
		{
			name:    "fails when the create-media link is missing",
			home:    Home{Links: homeWithout("create-media")},
			wantErr: `home document missing link "create-media"`,
		},
		{
			name:    "fails when the releases link is missing",
			home:    Home{Links: homeWithout("releases")},
			wantErr: `home document missing link "releases"`,
		},
		{
			name:    "fails when the release link is missing",
			home:    Home{Links: homeWithout("release")},
			wantErr: `home document missing link "release"`,
		},
		{
			name:    "fails when the create-release link is missing",
			home:    Home{Links: homeWithout("create-release")},
			wantErr: `home document missing link "create-release"`,
		},
		{
			name:    "fails when the testimonials link is missing",
			home:    Home{Links: homeWithout("testimonials")},
			wantErr: `home document missing link "testimonials"`,
		},
		{
			name:    "fails when the testimonial link is missing",
			home:    Home{Links: homeWithout("testimonial")},
			wantErr: `home document missing link "testimonial"`,
		},
		{
			name:    "fails when the create-testimonial link is missing",
			home:    Home{Links: homeWithout("create-testimonial")},
			wantErr: `home document missing link "create-testimonial"`,
		},
		{
			name:    "reports the first missing link in home order",
			home:    Home{Links: homeWithout("artworks", "artwork", "create-artwork")},
			wantErr: `home document missing link "artworks"`,
		},
		{
			name:    "reports an earlier media link before a missing release link",
			home:    Home{Links: homeWithout("media", "releases")},
			wantErr: `home document missing link "media"`,
		},
		{
			name:    "reports the releases link before its item and create links",
			home:    Home{Links: homeWithout("releases", "release", "create-release")},
			wantErr: `home document missing link "releases"`,
		},
		{
			name:    "reports the release link before the create-release link",
			home:    Home{Links: homeWithout("release", "create-release")},
			wantErr: `home document missing link "release"`,
		},
		{
			name:    "reports the testimonials link before its item and create links",
			home:    Home{Links: homeWithout("testimonials", "testimonial", "create-testimonial")},
			wantErr: `home document missing link "testimonials"`,
		},
		{
			name:    "reports the testimonial link before the create-testimonial link",
			home:    Home{Links: homeWithout("testimonial", "create-testimonial")},
			wantErr: `home document missing link "testimonial"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			links, err := ResolveHome(tt.home)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ResolveHome() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveHome() error = %v, want nil", err)
			}
			if links != tt.want {
				t.Errorf("HomeLinks = %+v, want %+v", links, tt.want)
			}
		})
	}
}

func TestResolveHome_GoldenDocument(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/home.json")
	if err != nil {
		t.Fatalf("read testdata/home.json: %v", err)
	}
	var home Home
	if err := json.Unmarshal(data, &home); err != nil {
		t.Fatalf("decode testdata/home.json: %v", err)
	}
	if got, want := len(home.Links), 13; got != want {
		t.Errorf("len(Links) = %d, want %d", got, want)
	}
	links, err := ResolveHome(home)
	if err != nil {
		t.Fatalf("ResolveHome() error = %v, want nil", err)
	}
	want := HomeLinks{
		Me:                Link{Href: "/me", Rel: "me", HTTPMethod: "GET"},
		Categories:        Link{Href: "/categories", Rel: "categories", HTTPMethod: "GET"},
		Artworks:          Link{Href: "/artworks", Rel: "artworks", HTTPMethod: "GET"},
		Artwork:           Link{Href: "/artworks/{id}", Rel: "artwork", HTTPMethod: "GET", Templated: true},
		CreateArtwork:     Link{Href: "/artworks", Rel: "create-artwork", HTTPMethod: "POST"},
		Media:             Link{Href: "/media/{id}", Rel: "media", HTTPMethod: "GET", Templated: true},
		CreateMedia:       Link{Href: "/media", Rel: "create-media", HTTPMethod: "POST"},
		Releases:          Link{Href: "/releases", Rel: "releases", HTTPMethod: "GET"},
		Release:           Link{Href: "/releases/{id}", Rel: "release", HTTPMethod: "GET", Templated: true},
		CreateRelease:     Link{Href: "/releases", Rel: "create-release", HTTPMethod: "POST"},
		Testimonials:      Link{Href: "/testimonials", Rel: "testimonials", HTTPMethod: "GET"},
		Testimonial:       Link{Href: "/testimonials/{id}", Rel: "testimonial", HTTPMethod: "GET", Templated: true},
		CreateTestimonial: Link{Href: "/testimonials", Rel: "create-testimonial", HTTPMethod: "POST"},
	}
	if links != want {
		t.Errorf("HomeLinks = %+v, want %+v", links, want)
	}
	if !links.Artwork.Templated {
		t.Error("Artwork link is not templated, want a templated link")
	}
	if !links.Release.Templated {
		t.Error("Release link is not templated, want a templated link")
	}
	if !links.Testimonial.Templated {
		t.Error("Testimonial link is not templated, want a templated link")
	}
	if _, ok := home.Links["self"]; ok {
		t.Error(`home has a "self" link, want none`)
	}
}
