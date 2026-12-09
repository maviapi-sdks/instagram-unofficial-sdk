// Package instagram is an unofficial Instagram API client.
//
// Public Instagram profiles and posts as JSON: follower and post counts, latest posts
// with captions, hashtags, likes, comments, views, images and video, plus a merged
// feed across creators.
//
// Not affiliated with Instagram. Endpoint reference: https://maviapi.com/apis/instagram
package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	Version = "0.1.0"
	// DemoKey is the shared demo key a client uses when it is given no key.
	DemoKey = "mvk_test_playground_5f3c1a8d"
)

// Params are an endpoint's parameters by name. Those named in the endpoint's
// path go there, the rest in the query string.
type Params map[string]any

// Error is an error status answered by the API.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message) }

// Client calls the Instagram API. Its fields may be changed after New.
type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// New returns a client. With an empty apiKey it uses the MAVIAPI_API_KEY
// environment variable, then the shared demo key.
func New(apiKey string) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("MAVIAPI_API_KEY")
	}
	if apiKey == "" {
		apiKey = DemoKey
	}
	root := os.Getenv("MAVIAPI_BASE_URL")
	if root == "" {
		root = "https://api.maviapi.com"
	}
	return &Client{
		APIKey:     apiKey,
		BaseURL:    strings.TrimRight(root, "/") + "/v1/sites/instagram",
		HTTPClient: &http.Client{Timeout: 120 * time.Second},
	}
}

// Feed: One merged feed of the newest posts of up to 5 public Instagram profiles.
//
// Up to 6 posts per profile, plus one summary line per profile. A profile that cannot
// be found is listed with error "not_found" ("unavailable" when private or not
// loadable) instead of failing the feed.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - usernames (string): comma-separated Instagram usernames, 1 to 5 (e.g.
//     natgeo,nasa)
//   - sort (string): order of the posts: recent (newest first), likes or comments
//     (most first). One of: recent, likes, comments
//   - type (string): only posts of this kind: image, video or carousel (any kind when
//     omitted)
//   - limit (integer): Rows in one page, 1 to 200 (default 50)
//   - offset (integer): Rows to skip before the page starts (default 0)
//   - fields (string): Row fields to keep in a list answer, comma separated (at most
//     50). A dot reaches into an object, or into each object of an array (venue.city).
//     A name no row has is a 400 that lists the fields a row has
//   - cursor (string): pagination.next_cursor of the previous page, sent with the same
//     other params: the next page of the same stored copy of the list, so a walk never
//     skips or repeats a row when the cache refreshes or the site reorders. A cursor
//     for other params is 400 invalid_cursor; a copy that is gone is 410
//     cursor_expired (start again without cursor)
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) Feed(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/feed", params)
}

// HashtagPosts: Public posts and reels of one Instagram hashtag, as visitors who are not signed in
// see them, one page at a time.
//
// Signed out, Instagram shows a single ranked list of top posts and no recent feed:
// section recent returns the same pages with each page's posts newest first. Also
// returns the hashtag's total post count (rounded by Instagram, null when none is
// shown) and next_cursor (null on the last page). Raises not found for a hashtag
// without public posts.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - tag (string): the hashtag, with or without # (e.g. weihnachtsmarkt); a hashtag
//     page URL works too
//   - section (string): top (Instagram's ranking, best first) or recent (each page
//     newest first). One of: top, recent
//   - limit (integer): posts per page, 1 to 50
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) HashtagPosts(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/hashtag-posts", params)
}

// LocationPosts: One Instagram location with its public posts and reels as signed-out visitors see
// them, or with query, the locations matching a place name.
//
// Posts have the fields of GET /posts/{shortcode} plus is_reel. Signed out, Instagram
// shows one page per section (about 18 top posts, 12 recent) and refuses further
// pages; next_cursor pages within that set and is null at its end. The location's
// website is always null (not shown on location pages). With query, the matches are
// the places tagged on public posts for that search, exact name matches first; raises
// not found for a location that does not exist.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - location_id (string): numeric location id, or a full location page URL
//   - section (string): recent (newest first) or top (Instagram's ranking). One of:
//     top, recent
//   - limit (integer): posts per page, 1 to 50
//   - query (string): a place name to search for (e.g. "Erciyes Kayak Merkezi"); when
//     given, location_id is ignored
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) LocationPosts(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/location-posts", params)
}

// PostsByShortcode: One public Instagram post or reel, with caption, likes, comments, media and author.
//
// The author's follower count is rounded (e.g. 267000000) and given on single-image
// posts. A carousel includes every image and video. Raises not found for a post that
// does not exist or is not public.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - shortcode (string, required): post shortcode, the id in
//     instagram.com/p/<shortcode>/ (a full post or reel URL works too)
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) PostsByShortcode(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/posts/{shortcode}", params, "shortcode")
}

// ProfilesByUsername: A public Instagram profile with follower and post counts and its 6 newest posts.
//
// Raises not found for an account that does not exist.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - username (string, required): Instagram username, with or without @ (a profile
//     URL works too)
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) ProfilesByUsername(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/profiles/{username}", params, "username")
}

// ProfilesRecentPostsByUsername: The newest posts of a public Instagram profile, with captions, likes, comments and
// media.
//
// Instagram shows at most the 6 newest without login. A carousel includes every image
// and video. Also gives the profile's total post count. Raises not found for an
// unknown account.
//
// Each successful request uses 5 credits.
//
// An answer is kept up to 6 hours and given again to the same request; `age` (or the
// `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
// `max_age=0` to read the site now.
//
// Parameters:
//
//   - username (string, required): Instagram username, with or without @
//   - type (string): only posts of this kind: image, video or carousel (any kind when
//     omitted)
//   - sort (string): order of the posts: recent (newest first), likes or comments
//     (most first). One of: recent, likes, comments
//   - limit (integer): Rows in one page, 1 to 200 (default 50)
//   - offset (integer): Rows to skip before the page starts (default 0)
//   - fields (string): Row fields to keep in a list answer, comma separated (at most
//     50). A dot reaches into an object, or into each object of an array (venue.city).
//     A name no row has is a 400 that lists the fields a row has
//   - cursor (string): pagination.next_cursor of the previous page, sent with the same
//     other params: the next page of the same stored copy of the list, so a walk never
//     skips or repeats a row when the cache refreshes or the site reorders. A cursor
//     for other params is 400 invalid_cursor; a copy that is gone is 410
//     cursor_expired (start again without cursor)
//   - max_age (integer): Serve a stored answer only when it was read at most this many
//     seconds ago (0 to 86400); older, the site is read again. Without it a stored
//     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
//     refresh=true. Any other value is 400 invalid_max_age
func (c *Client) ProfilesRecentPostsByUsername(ctx context.Context, params Params) (json.RawMessage, error) {
	return c.get(ctx, "/profiles/{username}/recent-posts", params, "username")
}

func (c *Client) get(ctx context.Context, path string, params Params, required ...string) (json.RawMessage, error) {
	for _, name := range required {
		if params[name] == nil {
			return nil, fmt.Errorf("missing required parameter: %s", name)
		}
	}
	query := url.Values{}
	for name, value := range params {
		if value == nil {
			continue
		}
		text := fmt.Sprint(value)
		if token := "{" + name + "}"; strings.Contains(path, token) {
			path = strings.ReplaceAll(path, token, url.PathEscape(text))
		} else {
			query.Set(name, text)
		}
	}
	target := c.BaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "instagram-unofficial-sdk/0.1.0 (go)")
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		failure := &Error{Status: res.StatusCode, Code: "http_error", Message: string(body)}
		var detail struct{ Error, Message string }
		if json.Unmarshal(body, &detail) == nil && detail.Error != "" {
			failure.Code, failure.Message = detail.Error, detail.Message
		}
		return nil, failure
	}
	return body, nil
}
