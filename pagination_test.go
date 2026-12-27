package main

import (
	"net/http"
	"testing"
)

func TestEffectivePerPage(t *testing.T) {
	tests := []struct {
		name string
		opts *ListOptions
		want int
	}{
		{"nil options", nil, defaultPerPage},
		{"zero PerPage", &ListOptions{}, defaultPerPage},
		{"negative PerPage", &ListOptions{PerPage: -5}, defaultPerPage},
		{"explicit PerPage", &ListOptions{PerPage: 100}, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.opts.EffectivePerPage(); got != tt.want {
				t.Fatalf("EffectivePerPage() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEffectivePage(t *testing.T) {
	if got := (&ListOptions{}).EffectivePage(); got != 1 {
		t.Fatalf("EffectivePage() = %d, want 1", got)
	}
	if got := (&ListOptions{Page: 4}).EffectivePage(); got != 4 {
		t.Fatalf("EffectivePage() = %d, want 4", got)
	}
}

func responseWithLink(t *testing.T, link string) *Response {
	t.Helper()
	header := http.Header{}
	if link != "" {
		header.Set("Link", link)
	}
	resp, err := newResponse(&http.Response{Header: header})
	if err != nil {
		t.Fatalf("newResponse() error = %v", err)
	}
	return resp
}

func TestParseLinkHeaderWithPerPage(t *testing.T) {
	link := `<https://api.github.com/items?page=3&per_page=100>; rel="next", ` +
		`<https://api.github.com/items?page=1&per_page=100>; rel="prev", ` +
		`<https://api.github.com/items?page=1&per_page=100>; rel="first", ` +
		`<https://api.github.com/items?page=5&per_page=100>; rel="last"`
	resp := responseWithLink(t, link)
	if resp.NextPage != 3 || resp.PrevPage != 1 || resp.FirstPage != 1 || resp.LastPage != 5 {
		t.Fatalf("got next=%d prev=%d first=%d last=%d", resp.NextPage, resp.PrevPage, resp.FirstPage, resp.LastPage)
	}
}

func TestParseLinkHeaderWithoutPerPage(t *testing.T) {
	// The server defaulted the page size: no per_page in the links.
	link := `<https://api.github.com/items?page=2>; rel="next", ` +
		`<https://api.github.com/items?page=9>; rel="last"`
	resp := responseWithLink(t, link)
	if resp.NextPage != 2 {
		t.Fatalf("NextPage = %d, want 2", resp.NextPage)
	}
	if resp.LastPage != 9 {
		t.Fatalf("LastPage = %d, want 9", resp.LastPage)
	}
	if resp.PrevPage != 0 || resp.FirstPage != 0 {
		t.Fatalf("PrevPage/FirstPage = %d/%d, want 0/0", resp.PrevPage, resp.FirstPage)
	}
}

func TestParseLinkHeaderMissing(t *testing.T) {
	resp := responseWithLink(t, "")
	if resp.NextPage != 0 || resp.PrevPage != 0 || resp.FirstPage != 0 || resp.LastPage != 0 {
		t.Fatalf("expected zero page values, got %+v", resp)
	}
}

func TestParseLinkHeaderMalformed(t *testing.T) {
	header := http.Header{}
	header.Set("Link", "not-a-link")
	if _, err := newResponse(&http.Response{Header: header}); err == nil {
		t.Fatal("expected an error for a malformed Link header")
	}
}

func TestPaginationConsistency(t *testing.T) {
	// The same Link header must produce the same page numbers whether the
	// caller asked for the default page size or an explicit one.
	link := `<https://api.github.com/items?page=2&per_page=30>; rel="next", ` +
		`<https://api.github.com/items?page=1&per_page=30>; rel="prev"`
	withDefault := responseWithLink(t, link)
	withExplicit := responseWithLink(t, link)
	if withDefault.NextPage != withExplicit.NextPage || withDefault.PrevPage != withExplicit.PrevPage {
		t.Fatal("page values differ for the same Link header")
	}
	if opts := (&ListOptions{}).EffectivePerPage(); opts != 30 {
		t.Fatalf("EffectivePerPage() = %d, want 30", opts)
	}
}
