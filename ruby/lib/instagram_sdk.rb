# frozen_string_literal: true

# Unofficial Instagram API client for Ruby.
# Not affiliated with Instagram. Endpoint reference: https://maviapi.com/apis/instagram

require "json"
require "net/http"
require "uri"

module InstagramSdk
  VERSION = "0.1.0"
  DEMO_KEY = "mvk_test_playground_5f3c1a8d"

  # An error status answered by the API.
  class ApiError < StandardError
    attr_reader :status, :code

    def initialize(status, code, message)
      super("#{status} #{code}: #{message}")
      @status = status
      @code = code
    end
  end

  class Client
    # With no api_key it uses the MAVIAPI_API_KEY environment variable, then the
    # shared demo key.
    def initialize(api_key: nil, base_url: nil, timeout: 120)
      given = ->(*values) { values.find { |value| value && !value.empty? } }
      @api_key = given.call(api_key, ENV["MAVIAPI_API_KEY"], DEMO_KEY)
      root = given.call(base_url, ENV["MAVIAPI_BASE_URL"], "https://api.maviapi.com")
      @base_url = root.sub(%r{/+\z}, "") + "/v1/sites/instagram"
      @timeout = timeout
    end

    # One merged feed of the newest posts of up to 5 public Instagram profiles.
    #
    # Up to 6 posts per profile, plus one summary line per profile. A profile that cannot
    # be found is listed with error "not_found" ("unavailable" when private or not
    # loadable) instead of failing the feed.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   usernames (string): comma-separated Instagram usernames, 1 to 5 (e.g.
    #     natgeo,nasa)
    #   sort (string): order of the posts: recent (newest first), likes or comments
    #     (most first). One of: recent, likes, comments
    #   type (string): only posts of this kind: image, video or carousel (any kind when
    #     omitted)
    #   limit (integer): Rows in one page, 1 to 200 (default 50)
    #   offset (integer): Rows to skip before the page starts (default 0)
    #   fields (string): Row fields to keep in a list answer, comma separated (at most
    #     50). A dot reaches into an object, or into each object of an array (venue.city).
    #     A name no row has is a 400 that lists the fields a row has
    #   cursor (string): pagination.next_cursor of the previous page, sent with the same
    #     other params: the next page of the same stored copy of the list, so a walk never
    #     skips or repeats a row when the cache refreshes or the site reorders. A cursor
    #     for other params is 400 invalid_cursor; a copy that is gone is 410
    #     cursor_expired (start again without cursor)
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def feed(**params)
      get("/feed", params, %w[])
    end

    # Public posts and reels of one Instagram hashtag, as visitors who are not signed in
    # see them, one page at a time.
    #
    # Signed out, Instagram shows a single ranked list of top posts and no recent feed:
    # section recent returns the same pages with each page's posts newest first. Also
    # returns the hashtag's total post count (rounded by Instagram, null when none is
    # shown) and next_cursor (null on the last page). Raises not found for a hashtag
    # without public posts.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   tag (string): the hashtag, with or without # (e.g. weihnachtsmarkt); a hashtag
    #     page URL works too
    #   section (string): top (Instagram's ranking, best first) or recent (each page
    #     newest first). One of: top, recent
    #   limit (integer): posts per page, 1 to 50
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def hashtag_posts(**params)
      get("/hashtag-posts", params, %w[])
    end

    # One Instagram location with its public posts and reels as signed-out visitors see
    # them, or with query, the locations matching a place name.
    #
    # Posts have the fields of GET /posts/{shortcode} plus is_reel. Signed out, Instagram
    # shows one page per section (about 18 top posts, 12 recent) and refuses further
    # pages; next_cursor pages within that set and is null at its end. The location's
    # website is always null (not shown on location pages). With query, the matches are
    # the places tagged on public posts for that search, exact name matches first; raises
    # not found for a location that does not exist.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   location_id (string): numeric location id, or a full location page URL
    #   section (string): recent (newest first) or top (Instagram's ranking). One of:
    #     top, recent
    #   limit (integer): posts per page, 1 to 50
    #   query (string): a place name to search for (e.g. "Erciyes Kayak Merkezi"); when
    #     given, location_id is ignored
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def location_posts(**params)
      get("/location-posts", params, %w[])
    end

    # One public Instagram post or reel, with caption, likes, comments, media and author.
    #
    # The author's follower count is rounded (e.g. 267000000) and given on single-image
    # posts. A carousel includes every image and video. Raises not found for a post that
    # does not exist or is not public.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   shortcode (string, required): post shortcode, the id in
    #     instagram.com/p/<shortcode>/ (a full post or reel URL works too)
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def posts_by_shortcode(**params)
      get("/posts/{shortcode}", params, %w[shortcode])
    end

    # A public Instagram profile with follower and post counts and its 6 newest posts.
    #
    # Raises not found for an account that does not exist.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   username (string, required): Instagram username, with or without @ (a profile
    #     URL works too)
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def profiles_by_username(**params)
      get("/profiles/{username}", params, %w[username])
    end

    # The newest posts of a public Instagram profile, with captions, likes, comments and
    # media.
    #
    # Instagram shows at most the 6 newest without login. A carousel includes every image
    # and video. Also gives the profile's total post count. Raises not found for an
    # unknown account.
    #
    # Each successful request uses 5 credits.
    #
    # An answer is kept up to 6 hours and given again to the same request; `age` (or the
    # `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
    # `max_age=0` to read the site now.
    #
    # Parameters:
    #   username (string, required): Instagram username, with or without @
    #   type (string): only posts of this kind: image, video or carousel (any kind when
    #     omitted)
    #   sort (string): order of the posts: recent (newest first), likes or comments
    #     (most first). One of: recent, likes, comments
    #   limit (integer): Rows in one page, 1 to 200 (default 50)
    #   offset (integer): Rows to skip before the page starts (default 0)
    #   fields (string): Row fields to keep in a list answer, comma separated (at most
    #     50). A dot reaches into an object, or into each object of an array (venue.city).
    #     A name no row has is a 400 that lists the fields a row has
    #   cursor (string): pagination.next_cursor of the previous page, sent with the same
    #     other params: the next page of the same stored copy of the list, so a walk never
    #     skips or repeats a row when the cache refreshes or the site reorders. A cursor
    #     for other params is 400 invalid_cursor; a copy that is gone is 410
    #     cursor_expired (start again without cursor)
    #   max_age (integer): Serve a stored answer only when it was read at most this many
    #     seconds ago (0 to 86400); older, the site is read again. Without it a stored
    #     answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
    #     refresh=true. Any other value is 400 invalid_max_age
    def profiles_recent_posts_by_username(**params)
      get("/profiles/{username}/recent-posts", params, %w[username])
    end

    private

    def get(path, params, required)
      params = params.transform_keys(&:to_s)
      missing = required.find { |name| params[name].nil? }
      raise ArgumentError, "missing required parameter: #{missing}" if missing

      query = {}
      params.each do |name, value|
        next if value.nil?

        token = "{#{name}}"
        if path.include?(token)
          path = path.sub(token, URI.encode_www_form_component(value.to_s).gsub("+", "%20"))
        else
          query[name] = value.to_s
        end
      end
      uri = URI(@base_url + path)
      uri.query = URI.encode_www_form(query) unless query.empty?
      request = Net::HTTP::Get.new(uri)
      request["Authorization"] = "Bearer #{@api_key}"
      request["Accept"] = "application/json"
      request["User-Agent"] = "instagram-unofficial-sdk/0.1.0 (ruby)"
      response = Net::HTTP.start(uri.hostname, uri.port, use_ssl: uri.scheme == "https", read_timeout: @timeout) do |http|
        http.request(request)
      end
      data = begin
        JSON.parse(response.body.to_s)
      rescue JSON::ParserError
        nil
      end
      return data if response.is_a?(Net::HTTPSuccess)

      detail = data.is_a?(Hash) ? data : {}
      raise ApiError.new(response.code.to_i, detail["error"] || "http_error", detail["message"] || response.body.to_s[0, 200])
    end
  end
end
