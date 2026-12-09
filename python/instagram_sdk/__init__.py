"""Unofficial Instagram API client for Python.

Public Instagram profiles and posts as JSON: follower and post counts, latest posts with captions, hashtags, likes, comments, views, images and video, plus a merged feed across creators.

Not affiliated with Instagram. Endpoint reference: https://maviapi.com/apis/instagram
"""

from __future__ import annotations

import json
import os
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, Optional

__version__ = "0.1.0"
__all__ = ["InstagramClient", "ApiError", "DEMO_KEY"]

DEMO_KEY = "mvk_test_playground_5f3c1a8d"


class ApiError(Exception):
    """An error status answered by the API."""

    def __init__(self, status: int, code: str, message: str) -> None:
        super().__init__(f"{status} {code}: {message}")
        self.status = status
        self.code = code
        self.message = message


class InstagramClient:
    """Instagram API client.

    With no api_key it uses the MAVIAPI_API_KEY environment variable, then the
    shared demo key.
    """

    def __init__(
        self,
        api_key: Optional[str] = None,
        *,
        base_url: Optional[str] = None,
        timeout: float = 120.0,
    ) -> None:
        self.api_key = api_key or os.environ.get("MAVIAPI_API_KEY") or DEMO_KEY
        root = base_url or os.environ.get("MAVIAPI_BASE_URL") or "https://api.maviapi.com"
        self.base_url = root.rstrip("/") + "/v1/sites/instagram"
        self.timeout = timeout

    def feed(self, *, usernames: Optional[str] = None, sort: Optional[str] = None, type: Optional[str] = None, limit: Optional[int] = None, offset: Optional[int] = None, fields: Optional[str] = None, cursor: Optional[str] = None, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        One merged feed of the newest posts of up to 5 public Instagram profiles.

        Up to 6 posts per profile, plus one summary line per profile. A profile that cannot
        be found is listed with error "not_found" ("unavailable" when private or not
        loadable) instead of failing the feed.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          usernames (string): comma-separated Instagram usernames, 1 to 5 (e.g.
            natgeo,nasa)
          sort (string): order of the posts: recent (newest first), likes or comments
            (most first). One of: recent, likes, comments
          type (string): only posts of this kind: image, video or carousel (any kind when
            omitted)
          limit (integer): Rows in one page, 1 to 200 (default 50)
          offset (integer): Rows to skip before the page starts (default 0)
          fields (string): Row fields to keep in a list answer, comma separated (at most
            50). A dot reaches into an object, or into each object of an array (venue.city).
            A name no row has is a 400 that lists the fields a row has
          cursor (string): pagination.next_cursor of the previous page, sent with the same
            other params: the next page of the same stored copy of the list, so a walk never
            skips or repeats a row when the cache refreshes or the site reorders. A cursor
            for other params is 400 invalid_cursor; a copy that is gone is 410
            cursor_expired (start again without cursor)
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/feed", {"usernames": usernames, "sort": sort, "type": type, "limit": limit, "offset": offset, "fields": fields, "cursor": cursor, "max_age": max_age})

    def hashtag_posts(self, *, tag: Optional[str] = None, section: Optional[str] = None, limit: Optional[int] = None, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        Public posts and reels of one Instagram hashtag, as visitors who are not signed in
        see them, one page at a time.

        Signed out, Instagram shows a single ranked list of top posts and no recent feed:
        section recent returns the same pages with each page's posts newest first. Also
        returns the hashtag's total post count (rounded by Instagram, null when none is
        shown) and next_cursor (null on the last page). Raises not found for a hashtag
        without public posts.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          tag (string): the hashtag, with or without # (e.g. weihnachtsmarkt); a hashtag
            page URL works too
          section (string): top (Instagram's ranking, best first) or recent (each page
            newest first). One of: top, recent
          limit (integer): posts per page, 1 to 50
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/hashtag-posts", {"tag": tag, "section": section, "limit": limit, "max_age": max_age})

    def location_posts(self, *, location_id: Optional[str] = None, section: Optional[str] = None, limit: Optional[int] = None, query: Optional[str] = None, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        One Instagram location with its public posts and reels as signed-out visitors see
        them, or with query, the locations matching a place name.

        Posts have the fields of GET /posts/{shortcode} plus is_reel. Signed out, Instagram
        shows one page per section (about 18 top posts, 12 recent) and refuses further
        pages; next_cursor pages within that set and is null at its end. The location's
        website is always null (not shown on location pages). With query, the matches are
        the places tagged on public posts for that search, exact name matches first; raises
        not found for a location that does not exist.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          location_id (string): numeric location id, or a full location page URL
          section (string): recent (newest first) or top (Instagram's ranking). One of:
            top, recent
          limit (integer): posts per page, 1 to 50
          query (string): a place name to search for (e.g. "Erciyes Kayak Merkezi"); when
            given, location_id is ignored
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/location-posts", {"location_id": location_id, "section": section, "limit": limit, "query": query, "max_age": max_age})

    def posts_by_shortcode(self, *, shortcode: str, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        One public Instagram post or reel, with caption, likes, comments, media and author.

        The author's follower count is rounded (e.g. 267000000) and given on single-image
        posts. A carousel includes every image and video. Raises not found for a post that
        does not exist or is not public.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          shortcode (string, required): post shortcode, the id in
            instagram.com/p/<shortcode>/ (a full post or reel URL works too)
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/posts/{shortcode}", {"shortcode": shortcode, "max_age": max_age})

    def profiles_by_username(self, *, username: str, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        A public Instagram profile with follower and post counts and its 6 newest posts.

        Raises not found for an account that does not exist.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          username (string, required): Instagram username, with or without @ (a profile
            URL works too)
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/profiles/{username}", {"username": username, "max_age": max_age})

    def profiles_recent_posts_by_username(self, *, username: str, type: Optional[str] = None, sort: Optional[str] = None, limit: Optional[int] = None, offset: Optional[int] = None, fields: Optional[str] = None, cursor: Optional[str] = None, max_age: Optional[int] = None) -> Dict[str, Any]:
        """
        The newest posts of a public Instagram profile, with captions, likes, comments and
        media.

        Instagram shows at most the 6 newest without login. A carousel includes every image
        and video. Also gives the profile's total post count. Raises not found for an
        unknown account.

        Each successful request uses 5 credits.

        An answer is kept up to 6 hours and given again to the same request; `age` (or the
        `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or
        `max_age=0` to read the site now.

        Parameters:
          username (string, required): Instagram username, with or without @
          type (string): only posts of this kind: image, video or carousel (any kind when
            omitted)
          sort (string): order of the posts: recent (newest first), likes or comments
            (most first). One of: recent, likes, comments
          limit (integer): Rows in one page, 1 to 200 (default 50)
          offset (integer): Rows to skip before the page starts (default 0)
          fields (string): Row fields to keep in a list answer, comma separated (at most
            50). A dot reaches into an object, or into each object of an array (venue.city).
            A name no row has is a 400 that lists the fields a row has
          cursor (string): pagination.next_cursor of the previous page, sent with the same
            other params: the next page of the same stored copy of the list, so a walk never
            skips or repeats a row when the cache refreshes or the site reorders. A cursor
            for other params is 400 invalid_cursor; a copy that is gone is 410
            cursor_expired (start again without cursor)
          max_age (integer): Serve a stored answer only when it was read at most this many
            seconds ago (0 to 86400); older, the site is read again. Without it a stored
            answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is
            refresh=true. Any other value is 400 invalid_max_age
        """
        return self._get("/profiles/{username}/recent-posts", {"username": username, "type": type, "sort": sort, "limit": limit, "offset": offset, "fields": fields, "cursor": cursor, "max_age": max_age})

    def _get(self, path: str, params: Dict[str, Any]) -> Dict[str, Any]:
        query = {}
        for name, value in params.items():
            if value is None:
                continue
            text = str(value).lower() if isinstance(value, bool) else str(value)
            token = "{" + name + "}"
            if token in path:
                path = path.replace(token, urllib.parse.quote(text, safe=""))
            else:
                query[name] = text
        url = self.base_url + path + ("?" + urllib.parse.urlencode(query) if query else "")
        request = urllib.request.Request(
            url,
            headers={
                "Authorization": "Bearer " + self.api_key,
                "Accept": "application/json",
                "User-Agent": "instagram-unofficial-sdk/0.1.0 (python)",
            },
        )
        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                return json.loads(response.read())
        except urllib.error.HTTPError as error:
            body = error.read().decode("utf-8", "replace")
            try:
                detail = json.loads(body)
            except ValueError:
                detail = None
            if not isinstance(detail, dict):
                detail = {}
            raise ApiError(
                error.code,
                str(detail.get("error", "http_error")),
                str(detail.get("message", body[:200])),
            ) from None
