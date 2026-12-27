package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// defaultPerPage is the page size the GitHub API applies when the request
// does not send a per_page parameter.
const defaultPerPage = 30

// ListOptions specifies the optional parameters to various List methods that
// support pagination.
type ListOptions struct {
	// For paginated result sets, page of results to retrieve.
	Page int `url:"page,omitempty"`

	// For paginated result sets, the number of results to include per page.
	PerPage int `url:"per_page,omitempty"`
}

// EffectivePerPage returns the page size that the request will actually use:
// the caller's PerPage when it is positive, otherwise the API default.
//
// Callers that build follow-up requests or that compute page counts should use
// this value instead of ListOptions.PerPage, which is zero when unset.
func (l *ListOptions) EffectivePerPage() int {
	if l == nil || l.PerPage <= 0 {
		return defaultPerPage
	}
	return l.PerPage
}

// EffectivePage returns the page number the request will actually use: the
// caller's Page when it is positive, otherwise the first page.
func (l *ListOptions) EffectivePage() int {
	if l == nil || l.Page <= 0 {
		return 1
	}
	return l.Page
}

// Response is a GitHub API response. It wraps the standard http.Response and
// provides convenient access to pagination.
type Response struct {
	*http.Response

	NextPage  int
	PrevPage  int
	FirstPage int
	LastPage  int
}

// newResponse builds a Response from an http.Response, reading the pagination
// links out of the Link header. A missing Link header leaves the page fields at
// zero; a malformed one returns an error and no Response.
func newResponse(r *http.Response) (*Response, error) {
	response := &Response{Response: r}
	if err := response.populatePageValues(); err != nil {
		return nil, err
	}
	return response, nil
}

// populatePageValues parses the Link header and fills the page fields.
func (r *Response) populatePageValues() error {
	if r == nil || r.Response == nil {
		return nil
	}
	return r.parseLinkHeader(r.Header.Get("Link"))
}

// parseLinkHeader reads the page numbers out of a Link header. It does not
// depend on per_page being present: the page number is taken from each link's
// query string, so a server that defaulted the page size is handled the same
// way as one that was given an explicit per_page.
func (r *Response) parseLinkHeader(header string) error {
	if len(header) == 0 {
		return nil
	}
	for _, link := range strings.Split(header, ",") {
		link = strings.TrimSpace(link)
		if link == "" {
			continue
		}
		segments := strings.Split(link, ";")
		if len(segments) < 2 {
			return fmt.Errorf("github: malformed Link header segment: %q", link)
		}
		target := strings.TrimSpace(segments[0])
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			return fmt.Errorf("github: malformed Link header target: %q", target)
		}
		u, err := url.Parse(strings.TrimSuffix(strings.TrimPrefix(target, "<"), ">"))
		if err != nil {
			return fmt.Errorf("github: malformed Link header URL: %w", err)
		}
		page, err := strconv.Atoi(u.Query().Get("page"))
		if err != nil {
			// A link without a usable page number is not an error: some servers
			// emit links for other purposes in the same header.
			continue
		}
		for _, param := range segments[1:] {
			param = strings.TrimSpace(param)
			if !strings.HasPrefix(param, "rel=") {
				continue
			}
			rel := strings.Trim(strings.TrimPrefix(param, "rel="), `"`)
			switch rel {
			case "next":
				r.NextPage = page
			case "prev":
				r.PrevPage = page
			case "first":
				r.FirstPage = page
			case "last":
				r.LastPage = page
			}
		}
	}
	return nil
}
