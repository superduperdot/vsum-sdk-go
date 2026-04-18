package vsumsdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBase      = "https://api.v-sum.com"
	userAgent        = "vsum-sdk-go/0.1.0 (+https://v-sum.com/developers)"
	defaultTimeoutMS = 30000
)

// Client is the V-Sum public Data API client.
//
// Zero value is not usable — construct with NewClient.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}

// NewClient returns a Client with sensible defaults. Pass a custom *http.Client
// to control timeouts or transport. Nil uses a 30s-timeout client.
//
// Base URL resolution order:
//  1. VSUM_BASE_URL environment variable
//  2. https://api.v-sum.com (default)
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: time.Duration(defaultTimeoutMS) * time.Millisecond}
	}
	base := defaultBase
	if b := strings.TrimSpace(os.Getenv("VSUM_BASE_URL")); b != "" {
		base = strings.TrimRight(b, "/")
	}
	return &Client{BaseURL: base, HTTPClient: httpClient, UserAgent: userAgent}
}

// APIError is returned for non-2xx responses from the V-Sum API.
type APIError struct {
	StatusCode int
	Status     string
	URL        string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("vsum api: %s %s: %s", e.Status, e.URL, e.Body)
}

// Link is a hypermedia link entry from the API's _links object.
type Link struct {
	Href string `json:"href"`
}

// Links is the hypermedia container. The API exposes arbitrary relation names;
// the common ones are typed here for ergonomics. Use RawLinks to access any key.
type Links map[string]Link

// Ref is a named hypermedia reference (e.g. `company: { name, href }`).
type Ref struct {
	Name string `json:"name"`
	Href string `json:"href"`
}

// HealthResponse matches GET /health.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service,omitempty"`
	Version string `json:"version,omitempty"`
	Links   Links  `json:"_links,omitempty"`
}

// Briefing is a single technical briefing summary.
type Briefing struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Company     Ref      `json:"company"`
	Presenter   *string  `json:"presenter,omitempty"`
	Event       *Ref     `json:"event,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	YouTubeID   *string  `json:"youtube_id,omitempty"`
	YouTubeURL  *string  `json:"youtube_url,omitempty"`
	BriefingURL string   `json:"briefing_url,omitempty"`
	Links       Links    `json:"_links,omitempty"`
}

// Chapter is a timestamped section inside a briefing detail.
type Chapter struct {
	TimeSeconds     int     `json:"time_seconds"`
	Label           string  `json:"label"`
	Description     string  `json:"description,omitempty"`
	YouTubeDeeplink *string `json:"youtube_deeplink,omitempty"`
}

// BriefingDetail extends Briefing with chapters (from GET /briefings/{slug}).
type BriefingDetail struct {
	Briefing
	Chapters []Chapter `json:"chapters,omitempty"`
}

// Event is a V-Sum convening.
type Event struct {
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Date          string `json:"date,omitempty"`
	BriefingCount int    `json:"briefing_count"`
	Links         Links  `json:"_links,omitempty"`
}

// EventSponsor is an event-level sponsor link.
type EventSponsor struct {
	Name    string `json:"name"`
	Website string `json:"website"`
}

// EventDetail extends Event with description and sponsors.
type EventDetail struct {
	Event
	Description string         `json:"description,omitempty"`
	Sponsors    []EventSponsor `json:"sponsors,omitempty"`
}

// Company list entry.
type Company struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	Website       *string  `json:"website,omitempty"`
	BriefingCount int      `json:"briefing_count"`
	Tags          []string `json:"tags,omitempty"`
	Links         Links    `json:"_links,omitempty"`
}

// CompanyBriefing is a nested briefing entry on CompanyDetail.
type CompanyBriefing struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Event       string `json:"event"`
	Presenter   string `json:"presenter,omitempty"`
	Description string `json:"description,omitempty"`
	Links       Links  `json:"_links,omitempty"`
}

// CompanyDetail extends Company with summary and briefings list.
type CompanyDetail struct {
	Company
	Summary   string            `json:"summary,omitempty"`
	Briefings []CompanyBriefing `json:"briefings,omitempty"`
}

// Person list entry.
type Person struct {
	Slug          string  `json:"slug"`
	Name          string  `json:"name"`
	LinkedInURL   *string `json:"linkedin_url,omitempty"`
	BriefingCount int     `json:"briefing_count"`
	Links         Links   `json:"_links,omitempty"`
}

// PersonAppearance is a nested briefing appearance on PersonDetail.
type PersonAppearance struct {
	BriefingSlug string `json:"briefing_slug"`
	Title        string `json:"title"`
	Company      string `json:"company"`
	Event        string `json:"event"`
	Links        Links  `json:"_links,omitempty"`
}

// PersonDetail extends Person with appearance list.
type PersonDetail struct {
	Person
	Appearances []PersonAppearance `json:"appearances,omitempty"`
}

// Interview list entry.
type Interview struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Summary string   `json:"summary,omitempty"`
	Guests  []string `json:"guests,omitempty"`
	Links   Links    `json:"_links,omitempty"`
}

// ListBriefingsOpts configures GET /briefings.
type ListBriefingsOpts struct {
	Q      string // free-text search
	Event  string // filter by event name
	Tag    string // filter by tag slug
	Limit  int
	Offset int
}

// PaginatedList is a paginated collection response. `Total` may be zero for
// non-paginated collections (events, companies, people, interviews); check
// `Count` for the number returned in `Results`.
type PaginatedList[T any] struct {
	Total   int   `json:"total,omitempty"`
	Count   int   `json:"count"`
	Limit   int   `json:"limit,omitempty"`
	Offset  int   `json:"offset,omitempty"`
	Results []T   `json:"results"`
	Links   Links `json:"_links,omitempty"`
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return &APIError{
			StatusCode: res.StatusCode,
			Status:     res.Status,
			URL:        u,
			Body:       string(body),
		}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

// Health calls GET /health.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	if err := c.do(ctx, http.MethodGet, "/health", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListBriefings calls GET /briefings with optional filters.
func (c *Client) ListBriefings(ctx context.Context, opts *ListBriefingsOpts) (*PaginatedList[Briefing], error) {
	q := url.Values{}
	if opts != nil {
		if opts.Q != "" {
			q.Set("q", opts.Q)
		}
		if opts.Event != "" {
			q.Set("event", opts.Event)
		}
		if opts.Tag != "" {
			q.Set("tag", opts.Tag)
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			q.Set("offset", strconv.Itoa(opts.Offset))
		}
	}
	var out PaginatedList[Briefing]
	if err := c.do(ctx, http.MethodGet, "/briefings", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBriefing calls GET /briefings/{slug}.
func (c *Client) GetBriefing(ctx context.Context, slug string) (*BriefingDetail, error) {
	if slug == "" {
		return nil, fmt.Errorf("vsum: GetBriefing: slug is required")
	}
	var out BriefingDetail
	if err := c.do(ctx, http.MethodGet, "/briefings/"+url.PathEscape(slug), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListEvents calls GET /events.
func (c *Client) ListEvents(ctx context.Context) (*PaginatedList[Event], error) {
	var out PaginatedList[Event]
	if err := c.do(ctx, http.MethodGet, "/events", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEvent calls GET /events/{slug}.
func (c *Client) GetEvent(ctx context.Context, slug string) (*EventDetail, error) {
	if slug == "" {
		return nil, fmt.Errorf("vsum: GetEvent: slug is required")
	}
	var out EventDetail
	if err := c.do(ctx, http.MethodGet, "/events/"+url.PathEscape(slug), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCompanies calls GET /companies.
func (c *Client) ListCompanies(ctx context.Context) (*PaginatedList[Company], error) {
	var out PaginatedList[Company]
	if err := c.do(ctx, http.MethodGet, "/companies", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCompany calls GET /companies/{slug}.
func (c *Client) GetCompany(ctx context.Context, slug string) (*CompanyDetail, error) {
	if slug == "" {
		return nil, fmt.Errorf("vsum: GetCompany: slug is required")
	}
	var out CompanyDetail
	if err := c.do(ctx, http.MethodGet, "/companies/"+url.PathEscape(slug), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPeople calls GET /people.
func (c *Client) ListPeople(ctx context.Context) (*PaginatedList[Person], error) {
	var out PaginatedList[Person]
	if err := c.do(ctx, http.MethodGet, "/people", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPerson calls GET /people/{slug}.
func (c *Client) GetPerson(ctx context.Context, slug string) (*PersonDetail, error) {
	if slug == "" {
		return nil, fmt.Errorf("vsum: GetPerson: slug is required")
	}
	var out PersonDetail
	if err := c.do(ctx, http.MethodGet, "/people/"+url.PathEscape(slug), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListInterviews calls GET /interviews.
func (c *Client) ListInterviews(ctx context.Context) (*PaginatedList[Interview], error) {
	var out PaginatedList[Interview]
	if err := c.do(ctx, http.MethodGet, "/interviews", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
