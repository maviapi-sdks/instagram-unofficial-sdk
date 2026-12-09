// Unofficial Instagram API client for JavaScript and TypeScript.
// Not affiliated with Instagram. Endpoint reference: https://maviapi.com/apis/instagram

export const DEMO_KEY = "mvk_test_playground_5f3c1a8d";

/** An error status answered by the API. */
export class ApiError extends Error {
  constructor(status, code, message) {
    super(`${status} ${code}: ${message}`);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export class InstagramClient {
  /**
   * With no apiKey it uses the MAVIAPI_API_KEY environment variable, then the
   * shared demo key.
   */
  constructor({ apiKey, baseUrl, timeout = 120_000, fetch: fetcher } = {}) {
    const env = globalThis.process?.env ?? {};
    this.apiKey = apiKey || env.MAVIAPI_API_KEY || DEMO_KEY;
    let root = baseUrl || env.MAVIAPI_BASE_URL || "https://api.maviapi.com";
    while (root.endsWith("/")) root = root.slice(0, -1);
    this.baseUrl = root + "/v1/sites/instagram";
    this.timeout = timeout;
    this.fetch = fetcher ?? ((...args) => globalThis.fetch(...args));
  }

  /**
   * One merged feed of the newest posts of up to 5 public Instagram profiles.
   *
   * Up to 6 posts per profile, plus one summary line per profile. A profile that cannot
   * be found is listed with error "not_found" ("unavailable" when private or not
   * loadable) instead of failing the feed.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  feed(params = {}) {
    return this.request("/feed", params, []);
  }

  /**
   * Public posts and reels of one Instagram hashtag, as visitors who are not signed in
   * see them, one page at a time.
   *
   * Signed out, Instagram shows a single ranked list of top posts and no recent feed:
   * section recent returns the same pages with each page's posts newest first. Also
   * returns the hashtag's total post count (rounded by Instagram, null when none is
   * shown) and next_cursor (null on the last page). Raises not found for a hashtag
   * without public posts.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  hashtagPosts(params = {}) {
    return this.request("/hashtag-posts", params, []);
  }

  /**
   * One Instagram location with its public posts and reels as signed-out visitors see
   * them, or with query, the locations matching a place name.
   *
   * Posts have the fields of GET /posts/{shortcode} plus is_reel. Signed out, Instagram
   * shows one page per section (about 18 top posts, 12 recent) and refuses further
   * pages; next_cursor pages within that set and is null at its end. The location's
   * website is always null (not shown on location pages). With query, the matches are
   * the places tagged on public posts for that search, exact name matches first; raises
   * not found for a location that does not exist.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  locationPosts(params = {}) {
    return this.request("/location-posts", params, []);
  }

  /**
   * One public Instagram post or reel, with caption, likes, comments, media and author.
   *
   * The author's follower count is rounded (e.g. 267000000) and given on single-image
   * posts. A carousel includes every image and video. Raises not found for a post that
   * does not exist or is not public.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  postsByShortcode(params) {
    return this.request("/posts/{shortcode}", params, ["shortcode"]);
  }

  /**
   * A public Instagram profile with follower and post counts and its 6 newest posts.
   *
   * Raises not found for an account that does not exist.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  profilesByUsername(params) {
    return this.request("/profiles/{username}", params, ["username"]);
  }

  /**
   * The newest posts of a public Instagram profile, with captions, likes, comments and
   * media.
   *
   * Instagram shows at most the 6 newest without login. A carousel includes every image
   * and video. Also gives the profile's total post count. Raises not found for an
   * unknown account.
   *
   * Each successful request uses 5 credits.
   *
   * An answer is kept up to 6 hours and given again to the same request; `age` (or the
   * `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
   * `max_age=0` to read the site now.
   */
  profilesRecentPostsByUsername(params) {
    return this.request("/profiles/{username}/recent-posts", params, ["username"]);
  }

  /** GET one endpoint path. Parameters named in the path go there, the rest in the query. */
  async request(path, params = {}, required = []) {
    for (const name of required) {
      if (params[name] == null) throw new TypeError(`Missing required parameter: ${name}`);
    }
    const query = new URLSearchParams();
    for (const [name, value] of Object.entries(params)) {
      if (value == null) continue;
      const token = `{${name}}`;
      if (path.includes(token)) path = path.replace(token, encodeURIComponent(String(value)));
      else query.set(name, String(value));
    }
    const search = query.toString();
    const response = await this.fetch(this.baseUrl + path + (search ? `?${search}` : ""), {
      headers: {
        Authorization: `Bearer ${this.apiKey}`,
        Accept: "application/json",
        "User-Agent": "instagram-unofficial-sdk/0.1.0 (javascript)",
      },
      signal: AbortSignal.timeout(this.timeout),
    });
    const text = await response.text();
    let body = null;
    try {
      body = JSON.parse(text);
    } catch {}
    if (!response.ok) {
      throw new ApiError(response.status, body?.error ?? "http_error", body?.message ?? text.slice(0, 200));
    }
    return body;
  }
}
