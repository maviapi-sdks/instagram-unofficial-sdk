# Instagram Unofficial SDK

Unofficial **Instagram API** client for Python, JavaScript/TypeScript, Go, PHP, Ruby, Java and C#. Public Instagram profiles and posts as JSON: follower and post counts, latest posts with captions, hashtags, likes, comments, views, images and video, plus a merged feed across creators.

- **6 endpoints**, each returning JSON, with one method per endpoint in every language.
- **Works with no setup.** With no key, a client uses a shared demo key (30 requests a minute and 300 a day per network).
- **Your own key lifts the limit.** [Create a free key](https://maviapi.com/sign-up?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram): a 7-day trial with 5,000 credits, no card.
- **Kept working.** The API is hosted by [maviapi](https://maviapi.com/apis/instagram?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram), which monitors it and repairs it when the website changes.

> This project is not affiliated with, endorsed by or sponsored by Instagram (instagram.com). All trademarks belong to their owners.

## Quick start

### Python

```bash
pip install "git+https://github.com/maviapi-sdks/instagram-unofficial-sdk#subdirectory=python"
```

```python
from instagram_sdk import InstagramClient

client = InstagramClient()  # or InstagramClient("mvk_live_...")
result = client.feed(usernames="natgeo,nasa")
print(result)
```

### JavaScript / TypeScript

```bash
npm install github:maviapi-sdks/instagram-unofficial-sdk
```

```javascript
import { InstagramClient } from "instagram-unofficial-sdk";

const client = new InstagramClient(); // or new InstagramClient({ apiKey: "mvk_live_..." })
const result = await client.feed({ usernames: "natgeo,nasa" });
console.log(result);
```

### Go

```bash
go get github.com/maviapi-sdks/instagram-unofficial-sdk
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	instagram "github.com/maviapi-sdks/instagram-unofficial-sdk"
)

func main() {
	client := instagram.New("") // or instagram.New("mvk_live_...")
	result, err := client.Feed(context.Background(), instagram.Params{"usernames": "natgeo,nasa"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(result))
}
```

### PHP

```bash
composer config repositories.instagram-unofficial-sdk vcs https://github.com/maviapi-sdks/instagram-unofficial-sdk
composer require maviapi-sdks/instagram-unofficial-sdk:dev-main
```

```php
<?php

require 'vendor/autoload.php';

use InstagramSdk\InstagramClient;

$client = new InstagramClient(); // or new InstagramClient('mvk_live_...')
$result = $client->feed(usernames: 'natgeo,nasa');
print_r($result);
```

### Ruby

```ruby
# Gemfile
gem "instagram_sdk", git: "https://github.com/maviapi-sdks/instagram-unofficial-sdk", branch: "main"
```

```ruby
require "instagram_sdk"

client = InstagramSdk::Client.new # or InstagramSdk::Client.new(api_key: "mvk_live_...")
result = client.feed(usernames: "natgeo,nasa")
puts result
```

### Java

```xml
<!-- pom.xml: the JitPack repository, then the dependency -->
<repository>
  <id>jitpack.io</id>
  <url>https://jitpack.io</url>
</repository>

<dependency>
  <groupId>com.github.maviapi-sdks</groupId>
  <artifactId>instagram-unofficial-sdk</artifactId>
  <version>main-SNAPSHOT</version>
</dependency>
```

The client is one file with no dependencies, so you can also copy [`InstagramClient.java`](java/src/main/java/com/maviapi/instagram/InstagramClient.java) into your project.

```java
import com.maviapi.instagram.InstagramClient;
import java.util.Map;

public class Example {
    public static void main(String[] args) {
        InstagramClient client = new InstagramClient(); // or new InstagramClient("mvk_live_...")
        String json = client.feed(Map.of("usernames", "natgeo,nasa"));
        System.out.println(json);
    }
}
```

### C#

```bash
git clone https://github.com/maviapi-sdks/instagram-unofficial-sdk
dotnet add reference instagram-unofficial-sdk/csharp/InstagramSdk.csproj
```

The client is one file with no dependencies, so you can also copy [`InstagramClient.cs`](csharp/InstagramClient.cs) into your project.

```csharp
using InstagramSdk;

var client = new InstagramClient(); // or new InstagramClient("mvk_live_...")
var result = await client.FeedAsync(new Dictionary<string, object?> { ["usernames"] = "natgeo,nasa" });
Console.WriteLine(result);
```

## Endpoints

| Endpoint | What it returns | Credits per call |
|---|---|---|
| [`GET /feed`](#get-feed) | One merged feed of the newest posts of up to 5 public Instagram profiles. | 5 |
| [`GET /hashtag-posts`](#get-hashtag-posts) | Public posts and reels of one Instagram hashtag, as visitors who are not signed in see them, one page at a time. | 5 |
| [`GET /location-posts`](#get-location-posts) | One Instagram location with its public posts and reels as signed-out visitors see them, or with query, the locations matching a place name. | 5 |
| [`GET /posts/{shortcode}`](#get-postsshortcode) | One public Instagram post or reel, with caption, likes, comments, media and author. | 5 |
| [`GET /profiles/{username}`](#get-profilesusername) | A public Instagram profile with follower and post counts and its 6 newest posts. | 5 |
| [`GET /profiles/{username}/recent-posts`](#get-profilesusernamerecent-posts) | The newest posts of a public Instagram profile, with captions, likes, comments and media. | 5 |

Try each one in the browser on the [Instagram API page](https://maviapi.com/apis/instagram?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram).

## Authentication

A client takes the key you give it. With none, it reads the `MAVIAPI_API_KEY` environment variable, and then uses the shared demo key (30 requests a minute and 300 a day per network). To get your own, [sign up](https://maviapi.com/sign-up?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram) and create a key on the [keys page](https://maviapi.com/dashboard/keys). A successful request uses the credits its endpoint lists; a failed request is free. Plans are on the [pricing page](https://maviapi.com/pricing?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram).

## Errors

A request the API answers with an error status raises an `ApiError` (in Go, returns an `*Error`) with the HTTP status, a machine-readable code and a message. In Java it carries the status and the response body.

| Status | Code | Meaning |
|---|---|---|
| 400 | `bad_request` | A parameter is missing or cannot be used (`bad_request`), or, with the `x-maviapi-strict: 1` request header, a query param the operation does not take was sent (`unknown_param`, with the names in `params`). |
| 401 | `missing_api_key` | No API key was sent, or the key is invalid or revoked (`missing_api_key`, `invalid_api_key`). |
| 402 | `credit_limit_reached` | The plan's credits for this period are used up. |
| 403 | `account_banned` | The account that owns the key is suspended. |
| 410 | `cursor_expired` | The stored copy of the list this cursor walks is gone. Start the list again without cursor. |
| 429 | `rate_limited` | Too many requests for this key (`rate_limited`), or too many at once for its plan (`concurrency_limited`). Wait the number of seconds in `Retry-After`. |
| 502 | `scrape_failed` | The source site could not be read this time. Retrying later usually works. |

## Endpoint reference

Base URL: `https://api.maviapi.com/v1/sites/instagram`. API version 2026-12-02. The same contract is in [`openapi.json`](openapi.json).

### `GET /feed`

One merged feed of the newest posts of up to 5 public Instagram profiles.

Up to 6 posts per profile, plus one summary line per profile. A profile that cannot be found is listed with error "not_found" ("unavailable" when private or not loadable) instead of failing the feed.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `feed` (Python, JavaScript/TypeScript, PHP, Ruby, Java) · `Feed` (Go) · `FeedAsync` (C#)

Parameters:

- `usernames` (string, optional): comma-separated Instagram usernames, 1 to 5 (e.g. natgeo,nasa). Example: `natgeo,nasa`.
- `sort` (string, optional): order of the posts: recent (newest first), likes or comments (most first). One of: `recent`, `likes`, `comments`. Example: `recent`.
- `type` (string, optional): only posts of this kind: image, video or carousel (any kind when omitted).
- `limit` (integer, optional): Rows in one page, 1 to 200 (default 50).
- `offset` (integer, optional): Rows to skip before the page starts (default 0).
- `fields` (string, optional): Row fields to keep in a list answer, comma separated (at most 50). A dot reaches into an object, or into each object of an array (venue.city). A name no row has is a 400 that lists the fields a row has.
- `cursor` (string, optional): pagination.next_cursor of the previous page, sent with the same other params: the next page of the same stored copy of the list, so a walk never skips or repeats a row when the cache refreshes or the site reorders. A cursor for other params is 400 invalid_cursor; a copy that is gone is 410 cursor_expired (start again without cursor).
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "sort": "recent",
    "type": null,
    "profiles": [
      {
        "username": "natgeo",
        "full_name": "National Geographic",
        "followers_count": 267196027,
        "is_verified": true,
        "posts": 6,
        "error": null
      }
    ],
    "count": 12,
    "posts": [
      {
        "id": "4039253819871911016",
        "shortcode": "DgOT_LDGtxo",
        "url": "https://www.instagram.com/p/DgOT_LDGtxo/",
        "type": "carousel",
        "product_type": null,
        "caption": "Eel reproduction was first photographed in the wild by National Geographic photographer @tonywu98, and he and his team have continued to document this secretive event by spending hundreds of hours submerged in the waters of Kagoshima. National Geographic’s Pictures of the Year 2026 includes these moray eels in the act of ejecting their gametes, a process that occurs in less than two seconds.\n\nNational Geographic photographers ventured to places far and wide to capture the year’s most fascinating images. Out of millions of photos, just 25 were selected as our Pictures of the Year. See them all at the link in bio.",
        "hashtags": [
          null
        ],
        "mentions": [
          "tonywu98"
        ],
        "like_count": 84983,
        "comment_count": 275,
        "view_count": null,
        "taken_at": "2026-11-26T23:43:19.000Z",
        "display_url": "https://scontent.cdninstagram.com/v/t51.82787-15/930382505_18723120067019133_7440139847351550069_n.jpg?stp=dst-jpg_e35_p1080x1080_sh2.08_tt6&_nc_cat=1&ig_cache_key=NDAzOTI1MjQ4NjY1MTkxOTQ4Mw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMjA0OC5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=VogRwE_nH_4Q7kNvwEePunG&_nc_oc=Adp4QIYDL-KB5Jn5_rbWN0Ct0RhHqEmBHD_sZi88genX1GK9-jDUqGETvWiSm-ouPZw&_nc_zt=23&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWqzC7PmJ5Fb9s2sKGvVw05nv5H01HQb-zRwwcj1_8DTA&oe=6B0F421D",
        "video_url": null,
        "video_duration": null,
        "width": 1080,
        "height": 1350,
        "accessibility_caption": null,
        "is_paid_partnership": false,
        "location": null,
        "owner": {
          "id": "787132",
          "username": "natgeo",
          "is_verified": true,
          "profile_pic_url": "https://scontent.cdninstagram.com/v/t51.82787-19/683576066_18653628823019133_9051036240972105113_n.jpg?stp=dst-jpg_s150x150_tt6&_nc_cat=1&ig_cache_key=GAKLvih9nsRnYEVCAJlFVLiBvZt9bmNDAQAB1501500j-ccb7-5&ccb=7-5&_nc_sid=669407&efg=eyJ2ZW5jb2RlX3RhZyI6InByb2ZpbGVfcGljLnd3dy40MDAuQzMifQ%3D%3D&_nc_ohc=Fzq-SLmj7IoQ7kNvwGpGgyW&_nc_oc=AdoSMy3X79OMsDhxuGaGueLvYRgHskmAnnMjOhIp964NrFIS5KIhjVsiNvzJcx_on5M&_nc_zt=24&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUCFQIAAAA&oh=00_AQWjvhxastkp47DrsN6I5eZUvvrxnymxJhyvmUrshCO-HQ&oe=6B0F1CEB",
          "followers_count": 267196027
        },
        "media": [
          {
            "id": "4039252486651919483",
            "shortcode": "DgOTrxZADx7",
            "type": "image",
            "display_url": "https://scontent.cdninstagram.com/v/t51.82787-15/930382505_18723120067019133_7440139847351550069_n.jpg?stp=dst-jpg_e35_p1080x1080_sh2.08_tt6&_nc_cat=1&ig_cache_key=NDAzOTI1MjQ4NjY1MTkxOTQ4Mw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMjA0OC5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=VogRwE_nH_4Q7kNvwEePunG&_nc_oc=Adp4QIYDL-KB5Jn5_rbWN0Ct0RhHqEmBHD_sZi88genX1GK9-jDUqGETvWiSm-ouPZw&_nc_zt=23&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWqzC7PmJ5Fb9s2sKGvVw05nv5H01HQb-zRwwcj1_8DTA&oe=6B0F421D",
            "video_url": null,
            "width": 1080,
            "height": 1350,
            "accessibility_caption": null
          }
        ]
      }
    ],
    "fetched_at": "2026-11-27T10:16:51.378Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "pagination": {
    "total": null,
    "limit": null,
    "offset": null,
    "count": null,
    "has_more": null,
    "next_cursor": null
  },
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

### `GET /hashtag-posts`

Public posts and reels of one Instagram hashtag, as visitors who are not signed in see them, one page at a time.

Signed out, Instagram shows a single ranked list of top posts and no recent feed: section recent returns the same pages with each page's posts newest first. Also returns the hashtag's total post count (rounded by Instagram, null when none is shown) and next_cursor (null on the last page). Raises not found for a hashtag without public posts.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `hashtag_posts` (Python, Ruby) · `hashtagPosts` (JavaScript/TypeScript, PHP, Java) · `HashtagPosts` (Go) · `HashtagPostsAsync` (C#)

Parameters:

- `tag` (string, optional): the hashtag, with or without # (e.g. weihnachtsmarkt); a hashtag page URL works too. Example: `weihnachtsmarkt`.
- `section` (string, optional): top (Instagram's ranking, best first) or recent (each page newest first). One of: `top`, `recent`. Example: `top`.
- `limit` (integer, optional): posts per page, 1 to 50. Example: `12`.
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "tag": "weihnachtsmarkt",
    "url": "https://www.instagram.com/explore/tags/weihnachtsmarkt/",
    "section": "top",
    "posts_count": 10000000,
    "posts_count_text": "10M",
    "count": 12,
    "posts": [
      {
        "id": "4036960391315211283",
        "shortcode": "DgGKhZQqkQT",
        "url": "https://www.instagram.com/p/DgGKhZQqkQT/",
        "type": "video",
        "product_type": "clips",
        "caption": "Endlich wieder Weihnachtsmarkt 🎄\n#düsseldorf #weihnachtsmarkt 🎄#blogger",
        "hashtags": [
          "düsseldorf"
        ],
        "mentions": [
          null
        ],
        "like_count": 465,
        "comment_count": 8,
        "view_count": 24332,
        "taken_at": "2026-11-23T19:46:41.914Z",
        "display_url": "https://scontent-lga3-3.cdninstagram.com/v/t51.82787-15/926265570_29852331331122367_989291877237357101_n.jpg?stp=dst-jpg_e15_tt6&_nc_cat=101&_nc_map=urlgen_bucketless&ig_cache_key=NDAzNjk2MDM5MTMxNTIxMTI4MzI5ODUyMzMxMzA3Nzg5MDM2.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNMSVBTLnhwaWRzLjEyMTUuc2RyLnZpZGVvX3VzZXJfdXBsb2FkZWRfdGh1bWJuYWlsLkMzIn0%3D&_nc_ohc=Cz4jesgBeV8Q7kNvwF0IZQn&_nc_oc=AdopPWscO2eZ_4wJA7FzxogolC9buXj-SjF9-tFatSJDjwAZbPpgBm1XT-pcABQiYsY&_nc_zt=23&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_gid=hhDVCe-vSCsA4k9Q_B-eRg&_nc_ss=79789&_nc_ct=RQosPBUIFQwlBAAAAA&oh=00_AQV7zud4wDQJUlwkfNCMUwP7G4tgHVtMsFrGab08Wj-mWw&oe=6B127971",
        "video_url": "https://scontent-lga3-3.cdninstagram.com/o1/v/t2/f2/m86/AQP_IoB31rFYCTwmmzw_V2I9PkTkRDSfxQuA8d2nhGkgzFJCe9Bx0_gZdLGv81UQ4nNUwARoziN-HNfrMwKAjqFsCOm_jbEwKrSfEo0.mp4?_nc_cat=105&_nc_sid=5e9851&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_ohc=h_fvQnuqDzgQ7kNvwFjYobM&efg=eyJ2ZW5jb2RlX3RhZyI6Inhwdl9wcm9ncmVzc2l2ZS5JTlNUQUdSQU0uQ0xJUFMuQzMuNzIwLmRhc2hfYmFzZWxpbmVfMV92MSIsInhwdl9hc3NldF9pZCI6Mjk4NTIzMzA1Njc3ODkxMTAsImFzc2V0X2FnZV9kYXlzIjo2LCJ2aV91c2VjYXNlX2lkIjoxMDA5OSwiZHVyYXRpb25fcyI6NiwidXJsZ2VuX3NvdXJjZSI6Ind3dyJ9&ccb=17-1&vs=c45f5599503b73f5&_nc_vs=HBksFQIYUmlnX3hwdl9yZWVsc19wZXJtYW5lbnRfc3JfcHJvZC9CM0ZGRjNBM0UzRDY0QjQ4QTY2QzBEMzIzQkM2NjNGQV92aWRlb19kYXNoaW5pdC5tcDQVAALIARIAFQIYUWlnX3hwdl9wbGFjZW1lbnRfcGVybWFuZW50X3YyLzBFMDQyNjY5OTAzMzRCMEI5QzJFNkZDQjQxMTBGRTdFX2F1ZGlvX2Rhc2hpbml0Lm1wNBUCAsgBEgAoABgAGwOIB3VzZV9vaWwBMRJwcm9ncmVzc2l2ZV9yZWNpcGUBMRJjb3B5X3NhbXBsZV9ncm91cHMBMRUAACbsqK_zqqKHahUCKAJDMywXQBohysCDEm8YEmRhc2hfYmFzZWxpbmVfMV92MREAdf4HZeadAQA&_nc_gid=hhDVCe-vSCsA4k9Q_B-eRg&_nc_ss=79789&_nc_map=urlgen_bucketless&_nc_zt=28&oh=00_AQX2ItywgHPam1ieIzxbKU4nitERBa_DmjgUk80kl_uNMw&oe=6B0EA56E",
        "video_duration": 6.533,
        "width": 1215,
        "height": 2160,
        "accessibility_caption": null,
        "is_paid_partnership": null,
        "location": null,
        "owner": {
          "id": "56893789887",
          "username": "nazaninlately",
          "is_verified": false,
          "profile_pic_url": "https://scontent-lga3-2.cdninstagram.com/v/t51.82787-19/866334068_17984249462901888_8508042365937299687_n.jpg?stp=dst-jpg_s150x150_tt6&_nc_cat=103&_nc_map=urlgen_bucketless&ig_cache_key=GHQ1ozOAzMlglOQ-AOewqkt0oxJ2bmNDAQAB1501500j-ccb7-5&ccb=7-5&_nc_sid=669407&efg=eyJ2ZW5jb2RlX3RhZyI6InByb2ZpbGVfcGljLnd3dy4xMDgwLkMzIn0%3D&_nc_ohc=W2GFD_8jGGsQ7kNvwGOoFQ1&_nc_oc=AdoKa7cyJzNEZ-O4wGn78cnRb-gmbAhwHOSDeBUbbU-mIGjz8dAgOqCbzqRg4AbTdow&_nc_zt=24&_nc_ht=scontent-lga3-2.cdninstagram.com&_nc_gid=hhDVCe-vSCsA4k9Q_B-eRg&_nc_ss=79789&_nc_ct=RQosPBUCFQIAAAA&oh=00_AQVQynzMsourvjAAjhtjSO0kA_llrs38aNIhpwtiH5JomA&oe=6B129182",
          "followers_count": 57
        },
        "media": [
          {
            "id": "4036960391315211283",
            "shortcode": "DgGKhZQqkQT",
            "type": "video",
            "display_url": "https://scontent-lga3-3.cdninstagram.com/v/t51.82787-15/926265570_29852331331122367_989291877237357101_n.jpg?stp=dst-jpg_e15_tt6&_nc_cat=101&_nc_map=urlgen_bucketless&ig_cache_key=NDAzNjk2MDM5MTMxNTIxMTI4MzI5ODUyMzMxMzA3Nzg5MDM2.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNMSVBTLnhwaWRzLjEyMTUuc2RyLnZpZGVvX3VzZXJfdXBsb2FkZWRfdGh1bWJuYWlsLkMzIn0%3D&_nc_ohc=Cz4jesgBeV8Q7kNvwF0IZQn&_nc_oc=AdopPWscO2eZ_4wJA7FzxogolC9buXj-SjF9-tFatSJDjwAZbPpgBm1XT-pcABQiYsY&_nc_zt=23&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_gid=hhDVCe-vSCsA4k9Q_B-eRg&_nc_ss=79789&_nc_ct=RQosPBUIFQwlBAAAAA&oh=00_AQV7zud4wDQJUlwkfNCMUwP7G4tgHVtMsFrGab08Wj-mWw&oe=6B127971",
            "video_url": "https://scontent-lga3-3.cdninstagram.com/o1/v/t2/f2/m86/AQP_IoB31rFYCTwmmzw_V2I9PkTkRDSfxQuA8d2nhGkgzFJCe9Bx0_gZdLGv81UQ4nNUwARoziN-HNfrMwKAjqFsCOm_jbEwKrSfEo0.mp4?_nc_cat=105&_nc_sid=5e9851&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_ohc=h_fvQnuqDzgQ7kNvwFjYobM&efg=eyJ2ZW5jb2RlX3RhZyI6Inhwdl9wcm9ncmVzc2l2ZS5JTlNUQUdSQU0uQ0xJUFMuQzMuNzIwLmRhc2hfYmFzZWxpbmVfMV92MSIsInhwdl9hc3NldF9pZCI6Mjk4NTIzMzA1Njc3ODkxMTAsImFzc2V0X2FnZV9kYXlzIjo2LCJ2aV91c2VjYXNlX2lkIjoxMDA5OSwiZHVyYXRpb25fcyI6NiwidXJsZ2VuX3NvdXJjZSI6Ind3dyJ9&ccb=17-1&vs=c45f5599503b73f5&_nc_vs=HBksFQIYUmlnX3hwdl9yZWVsc19wZXJtYW5lbnRfc3JfcHJvZC9CM0ZGRjNBM0UzRDY0QjQ4QTY2QzBEMzIzQkM2NjNGQV92aWRlb19kYXNoaW5pdC5tcDQVAALIARIAFQIYUWlnX3hwdl9wbGFjZW1lbnRfcGVybWFuZW50X3YyLzBFMDQyNjY5OTAzMzRCMEI5QzJFNkZDQjQxMTBGRTdFX2F1ZGlvX2Rhc2hpbml0Lm1wNBUCAsgBEgAoABgAGwOIB3VzZV9vaWwBMRJwcm9ncmVzc2l2ZV9yZWNpcGUBMRJjb3B5X3NhbXBsZV9ncm91cHMBMRUAACbsqK_zqqKHahUCKAJDMywXQBohysCDEm8YEmRhc2hfYmFzZWxpbmVfMV92MREAdf4HZeadAQA&_nc_gid=hhDVCe-vSCsA4k9Q_B-eRg&_nc_ss=79789&_nc_map=urlgen_bucketless&_nc_zt=28&oh=00_AQX2ItywgHPam1ieIzxbKU4nitERBa_DmjgUk80kl_uNMw&oe=6B0EA56E",
            "width": 1215,
            "height": 2160
          }
        ],
        "is_reel": true
      }
    ],
    "next_cursor": "AQHTtZj9MC-5KlwbnEQ0UMJjmuDoCUENVyb_kUIuY1T8GGf4M3TZm8CVGO47V6foXOvs",
    "fetched_at": "2026-11-29T23:38:05.194Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

### `GET /location-posts`

One Instagram location with its public posts and reels as signed-out visitors see them, or with query, the locations matching a place name.

Posts have the fields of GET /posts/{shortcode} plus is_reel. Signed out, Instagram shows one page per section (about 18 top posts, 12 recent) and refuses further pages; next_cursor pages within that set and is null at its end. The location's website is always null (not shown on location pages). With query, the matches are the places tagged on public posts for that search, exact name matches first; raises not found for a location that does not exist.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `location_posts` (Python, Ruby) · `locationPosts` (JavaScript/TypeScript, PHP, Java) · `LocationPosts` (Go) · `LocationPostsAsync` (C#)

Parameters:

- `location_id` (string, optional): numeric location id, or a full location page URL. Example: `216370423`.
- `section` (string, optional): recent (newest first) or top (Instagram's ranking). One of: `top`, `recent`. Example: `recent`.
- `limit` (integer, optional): posts per page, 1 to 50. Example: `12`.
- `query` (string, optional): a place name to search for (e.g. "Erciyes Kayak Merkezi"); when given, location_id is ignored.
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "location": {
      "id": "216370423",
      "name": "Erciyes Kayak  Merkezi",
      "slug": "erciyes-kayak-merkezi",
      "url": "https://www.instagram.com/explore/locations/216370423/erciyes-kayak-merkezi/",
      "address": "Hisarcık Mahallesi Mehmet Özhaseki Bulvarı No/1255",
      "city": null,
      "zip": "38030",
      "latitude": 38.53991066743,
      "longitude": 35.526047043599,
      "category": "Ski Resort",
      "phone": null,
      "website": null,
      "price_range": 4,
      "hours_status": "Closed until 9:00 AM",
      "posts_count": 424008,
      "business_account": {
        "id": "1362241515",
        "username": "erciyeskykmrkz"
      }
    },
    "section": "recent",
    "count": 12,
    "posts": [
      {
        "id": "4041433583838589657",
        "shortcode": "DgWDm6cCHLZ",
        "url": "https://www.instagram.com/p/DgWDm6cCHLZ/",
        "type": "carousel",
        "product_type": null,
        "caption": null,
        "hashtags": [
          null
        ],
        "mentions": [
          null
        ],
        "like_count": 0,
        "comment_count": 0,
        "view_count": null,
        "taken_at": "2026-11-29T23:54:08.017Z",
        "display_url": "https://scontent-lga3-3.cdninstagram.com/v/t51.82787-15/934743596_18068341295629937_7846708498280609283_n.jpg?stp=dst-jpegr_e35_tt6&_nc_cat=107&_nc_map=urlgen_bucketless&ig_cache_key=NDA0MTQzMzI2NTQwMDQxODg1Nw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMzAyNC5oZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=1a8dE6Ry11sQ7kNvwF9WikP&_nc_oc=AdrjILz9VNzDdPoWnZQKDLcVOaIV0o-_iimehoHTBAoDcsy-SblyDJOBsPxuv-LbOTI&_nc_zt=23&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_gid=-yq0NFAtKb1meHoNoV47TA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlAgAAAA&oh=00_AQUcSBuRJ0VTL8SrXWwe4elUNzNsrFq8mUQCeAHXqfj2Vw&oe=6B127B94",
        "video_url": null,
        "video_duration": null,
        "width": 3024,
        "height": 4032,
        "accessibility_caption": null,
        "is_paid_partnership": null,
        "location": {
          "id": "216370423",
          "name": "Erciyes Kayak  Merkezi",
          "slug": null,
          "latitude": 38.53991066743,
          "longitude": 35.526047043599
        },
        "owner": {
          "id": "48928141936",
          "username": "fotograftahayatm",
          "is_verified": false,
          "profile_pic_url": "https://scontent-lga3-1.xx.fbcdn.net/v/t1.30497-1/115870214_694925034696967_1870022665148339563_n.jpg?stp=dst-jpg_s100x100_tt6&_nc_cat=1&ccb=1-7&_nc_sid=7565cd&_nc_ohc=EgpBW5GUZj0Q7kNvwFurD1C&_nc_oc=AdqlBa5kf6JeCu5Ho-8Tonbx7lxoMq1klDa8btH802l4vCyx0Zoo6nTbB7zmEA5sxu0&_nc_zt=24&_nc_ht=scontent-lga3-1.xx&_nc_ss=79789&oh=00_AQXjOyi1hwIk_zfwTj-nHuRaIx8mzNR7f3Q33C4L20A69w&oe=6B3443E2",
          "followers_count": 0
        },
        "media": [
          {
            "id": "4041433265400418857",
            "shortcode": "DgWDiR3o5Ip",
            "type": "image",
            "display_url": "https://scontent-lga3-3.cdninstagram.com/v/t51.82787-15/934743596_18068341295629937_7846708498280609283_n.jpg?stp=dst-jpegr_e35_tt6&_nc_cat=107&_nc_map=urlgen_bucketless&ig_cache_key=NDA0MTQzMzI2NTQwMDQxODg1Nw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMzAyNC5oZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=1a8dE6Ry11sQ7kNvwF9WikP&_nc_oc=AdrjILz9VNzDdPoWnZQKDLcVOaIV0o-_iimehoHTBAoDcsy-SblyDJOBsPxuv-LbOTI&_nc_zt=23&_nc_ht=scontent-lga3-3.cdninstagram.com&_nc_gid=-yq0NFAtKb1meHoNoV47TA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlAgAAAA&oh=00_AQUcSBuRJ0VTL8SrXWwe4elUNzNsrFq8mUQCeAHXqfj2Vw&oe=6B127B94",
            "video_url": null,
            "width": 3024,
            "height": 4032
          }
        ],
        "is_reel": false
      }
    ],
    "next_cursor": null,
    "fetched_at": "2026-11-29T23:55:43.213Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

### `GET /posts/{shortcode}`

One public Instagram post or reel, with caption, likes, comments, media and author.

The author's follower count is rounded (e.g. 267000000) and given on single-image posts. A carousel includes every image and video. Raises not found for a post that does not exist or is not public.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `posts_by_shortcode` (Python, Ruby) · `postsByShortcode` (JavaScript/TypeScript, PHP, Java) · `PostsByShortcode` (Go) · `PostsByShortcodeAsync` (C#)

Parameters:

- `shortcode` (string, required, in the path): post shortcode, the id in instagram.com/p/<shortcode>/ (a full post or reel URL works too). Example: `DfvE3QoDBvd`.
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "id": "4030461581128899549",
    "shortcode": "DfvE3QoDBvd",
    "url": "https://www.instagram.com/p/DfvE3QoDBvd/",
    "type": "image",
    "product_type": null,
    "caption": "Photo by @joelsartore | This brightly colored serpent is an ornate palm pit viper that I photographed @sanantoniozoo. In the wild, the species can be found in the cloud forests of Mexico and northern Guatemala. Unfortunately, this snake’s habitat is used frequently for agricultural purposes—growing coffee plants and ornamental ferns—which has decreased suitable habitat. You can do your part to protect the snake by purchasing wildlife-friendly coffee and growing plants native to your region in your outdoor spaces. To see more species featured in the Photo Ark, follow me, @joelsartore. #PhotoArk",
    "hashtags": [
      "PhotoArk"
    ],
    "mentions": [
      "joelsartore"
    ],
    "like_count": 26231,
    "comment_count": 78,
    "view_count": null,
    "taken_at": "2026-11-14T20:34:43.369Z",
    "display_url": "https://scontent-sjc6-1.cdninstagram.com/v/t51.82787-15/904674515_18719283778019133_3850278475097255874_n.jpg?stp=dst-jpg_e35_tt6&_nc_cat=103&_nc_map=urlgen_bucketless&ig_cache_key=NDAzMDQ2MTU4MTEyODg5OTU0OQ%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkZFRUQueHBpZHMuMTQzOS5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=ae2T9n5sr4EQ7kNvwGbEz3N&_nc_oc=Ados5WaB3Ct17RhmGcuaLXj4ggn90D-1lGqHN6TekxrC49Vi6Q-zSEirSyIf50KK4kg&_nc_zt=23&_nc_ht=scontent-sjc6-1.cdninstagram.com&_nc_gid=eedcEWBjFr0GAGnosuU2VA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWZ2Vix3TKCwd7VMzWavnCSsyzGdZpq0whh7MKagDCwHA&oe=6B0F234D",
    "video_url": null,
    "video_duration": null,
    "width": 1439,
    "height": 957,
    "accessibility_caption": "Photo by National Geographic on November 15, 2026. May be an image of snake and text.",
    "is_paid_partnership": null,
    "location": null,
    "owner": {
      "id": "787132",
      "username": "natgeo",
      "is_verified": true,
      "profile_pic_url": "https://scontent-sjc6-1.cdninstagram.com/v/t51.82787-19/683576066_18653628823019133_9051036240972105113_n.jpg?stp=dst-jpg_s150x150_tt6&_nc_cat=1&ig_cache_key=GAKLvih9nsRnYEVCAJlFVLiBvZt9bmNDAQAB1501500j-ccb7-5&ccb=7-5&_nc_sid=669407&efg=eyJ2ZW5jb2RlX3RhZyI6InByb2ZpbGVfcGljLnd3dy40MDAuQzMifQ%3D%3D&_nc_ohc=Fzq-SLmj7IoQ7kNvwG9RvTm&_nc_oc=AdpMuHY_cUZEjZXNOgfttLqQzcU1cpNWkzJUOqKaujKhGTvFPPEfzm0lYsL1ExhSeJo&_nc_zt=24&_nc_ht=scontent-sjc6-1.cdninstagram.com&_nc_gid=eedcEWBjFr0GAGnosuU2VA&_nc_ss=79789&_nc_ct=RQosPBUCFQIAAAA&oh=00_AQXxHZWqAMFpUIZgndXs9s9L6c--1y9kN-u-JyqH1Jelxw&oe=6B0F1CEB",
      "followers_count": 267000000
    },
    "media": [
      {
        "id": "4030461581128899549",
        "shortcode": "DfvE3QoDBvd",
        "type": "image",
        "display_url": "https://scontent-sjc6-1.cdninstagram.com/v/t51.82787-15/904674515_18719283778019133_3850278475097255874_n.jpg?stp=dst-jpg_e35_tt6&_nc_cat=103&_nc_map=urlgen_bucketless&ig_cache_key=NDAzMDQ2MTU4MTEyODg5OTU0OQ%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkZFRUQueHBpZHMuMTQzOS5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=ae2T9n5sr4EQ7kNvwGbEz3N&_nc_oc=Ados5WaB3Ct17RhmGcuaLXj4ggn90D-1lGqHN6TekxrC49Vi6Q-zSEirSyIf50KK4kg&_nc_zt=23&_nc_ht=scontent-sjc6-1.cdninstagram.com&_nc_gid=eedcEWBjFr0GAGnosuU2VA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWZ2Vix3TKCwd7VMzWavnCSsyzGdZpq0whh7MKagDCwHA&oe=6B0F234D",
        "video_url": null,
        "width": 1439,
        "height": 957
      }
    ],
    "pagination": {
      "count": 1,
      "has_more": false,
      "next_cursor": null
    },
    "fetched_at": "2026-11-27T10:17:12.806Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

### `GET /profiles/{username}`

A public Instagram profile with follower and post counts and its 6 newest posts.

Raises not found for an account that does not exist.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `profiles_by_username` (Python, Ruby) · `profilesByUsername` (JavaScript/TypeScript, PHP, Java) · `ProfilesByUsername` (Go) · `ProfilesByUsernameAsync` (C#)

Parameters:

- `username` (string, required, in the path): Instagram username, with or without @ (a profile URL works too). Example: `natgeo`.
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "id": "787132",
    "username": "natgeo",
    "full_name": "National Geographic",
    "is_verified": true,
    "profile_pic_url": "https://scontent.cdninstagram.com/v/t51.82787-19/683576066_18653628823019133_9051036240972105113_n.jpg?stp=dst-jpg_s150x150_tt6&_nc_cat=1&ig_cache_key=GAKLvih9nsRnYEVCAJlFVLiBvZt9bmNDAQAB1501500j-ccb7-5&ccb=7-5&_nc_sid=669407&efg=eyJ2ZW5jb2RlX3RhZyI6InByb2ZpbGVfcGljLnd3dy40MDAuQzMifQ%3D%3D&_nc_ohc=Fzq-SLmj7IoQ7kNvwGpGgyW&_nc_oc=AdoSMy3X79OMsDhxuGaGueLvYRgHskmAnnMjOhIp964NrFIS5KIhjVsiNvzJcx_on5M&_nc_zt=24&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUCFQIAAAA&oh=00_AQWjvhxastkp47DrsN6I5eZUvvrxnymxJhyvmUrshCO-HQ&oe=6B0F1CEB",
    "followers_count": 267196027,
    "posts_count": 32218,
    "has_public_story": true,
    "pronouns": [
      null
    ],
    "url": "https://www.instagram.com/natgeo/",
    "recent_posts": [
      {
        "shortcode": "DgOT_LDGtxo",
        "url": "https://www.instagram.com/p/DgOT_LDGtxo/",
        "type": "carousel",
        "like_count": 84983,
        "comment_count": 275,
        "taken_at": "2026-11-26T23:43:19.000Z",
        "display_url": "https://scontent.cdninstagram.com/v/t51.82787-15/930382505_18723120067019133_7440139847351550069_n.jpg?stp=dst-jpg_e35_p1080x1080_sh2.08_tt6&_nc_cat=1&ig_cache_key=NDAzOTI1MjQ4NjY1MTkxOTQ4Mw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMjA0OC5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=VogRwE_nH_4Q7kNvwEePunG&_nc_oc=Adp4QIYDL-KB5Jn5_rbWN0Ct0RhHqEmBHD_sZi88genX1GK9-jDUqGETvWiSm-ouPZw&_nc_zt=23&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWqzC7PmJ5Fb9s2sKGvVw05nv5H01HQb-zRwwcj1_8DTA&oe=6B0F421D"
      }
    ],
    "pagination": {
      "count": 6,
      "has_more": false,
      "next_cursor": null
    },
    "fetched_at": "2026-11-27T10:16:52.001Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

### `GET /profiles/{username}/recent-posts`

The newest posts of a public Instagram profile, with captions, likes, comments and media.

Instagram shows at most the 6 newest without login. A carousel includes every image and video. Also gives the profile's total post count. Raises not found for an unknown account.

Each successful request uses 5 credits.

An answer is kept up to 6 hours and given again to the same request; `age` (or the `Age` header) says how old it is. Send `max_age` in seconds for a younger one, or `max_age=0` to read the site now.

Methods: `profiles_recent_posts_by_username` (Python, Ruby) · `profilesRecentPostsByUsername` (JavaScript/TypeScript, PHP, Java) · `ProfilesRecentPostsByUsername` (Go) · `ProfilesRecentPostsByUsernameAsync` (C#)

Parameters:

- `username` (string, required, in the path): Instagram username, with or without @. Example: `natgeo`.
- `type` (string, optional): only posts of this kind: image, video or carousel (any kind when omitted).
- `sort` (string, optional): order of the posts: recent (newest first), likes or comments (most first). One of: `recent`, `likes`, `comments`. Example: `recent`.
- `limit` (integer, optional): Rows in one page, 1 to 200 (default 50).
- `offset` (integer, optional): Rows to skip before the page starts (default 0).
- `fields` (string, optional): Row fields to keep in a list answer, comma separated (at most 50). A dot reaches into an object, or into each object of an array (venue.city). A name no row has is a 400 that lists the fields a row has.
- `cursor` (string, optional): pagination.next_cursor of the previous page, sent with the same other params: the next page of the same stored copy of the list, so a walk never skips or repeats a row when the cache refreshes or the site reorders. A cursor for other params is 400 invalid_cursor; a copy that is gone is 410 cursor_expired (start again without cursor).
- `max_age` (integer, optional): Serve a stored answer only when it was read at most this many seconds ago (0 to 86400); older, the site is read again. Without it a stored answer is served up to the operation's x-maviapi-stored-for seconds old. 0 is refresh=true. Any other value is 400 invalid_max_age.

<details>
<summary>Example response</summary>

```json
{
  "data": {
    "username": "natgeo",
    "posts_count": 32218,
    "count": 6,
    "posts": [
      {
        "id": "4039253819871911016",
        "shortcode": "DgOT_LDGtxo",
        "url": "https://www.instagram.com/p/DgOT_LDGtxo/",
        "type": "carousel",
        "product_type": null,
        "caption": "Eel reproduction was first photographed in the wild by National Geographic photographer @tonywu98, and he and his team have continued to document this secretive event by spending hundreds of hours submerged in the waters of Kagoshima. National Geographic’s Pictures of the Year 2026 includes these moray eels in the act of ejecting their gametes, a process that occurs in less than two seconds.\n\nNational Geographic photographers ventured to places far and wide to capture the year’s most fascinating images. Out of millions of photos, just 25 were selected as our Pictures of the Year. See them all at the link in bio.",
        "hashtags": [
          null
        ],
        "mentions": [
          "tonywu98"
        ],
        "like_count": 84983,
        "comment_count": 275,
        "view_count": null,
        "taken_at": "2026-11-26T23:43:19.000Z",
        "display_url": "https://scontent.cdninstagram.com/v/t51.82787-15/930382505_18723120067019133_7440139847351550069_n.jpg?stp=dst-jpg_e35_p1080x1080_sh2.08_tt6&_nc_cat=1&ig_cache_key=NDAzOTI1MjQ4NjY1MTkxOTQ4Mw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMjA0OC5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=VogRwE_nH_4Q7kNvwEePunG&_nc_oc=Adp4QIYDL-KB5Jn5_rbWN0Ct0RhHqEmBHD_sZi88genX1GK9-jDUqGETvWiSm-ouPZw&_nc_zt=23&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWqzC7PmJ5Fb9s2sKGvVw05nv5H01HQb-zRwwcj1_8DTA&oe=6B0F421D",
        "video_url": null,
        "video_duration": null,
        "width": 1080,
        "height": 1350,
        "accessibility_caption": null,
        "is_paid_partnership": false,
        "location": null,
        "owner": {
          "id": "787132",
          "username": "natgeo",
          "is_verified": true,
          "profile_pic_url": "https://scontent.cdninstagram.com/v/t51.82787-19/683576066_18653628823019133_9051036240972105113_n.jpg?stp=dst-jpg_s150x150_tt6&_nc_cat=1&ig_cache_key=GAKLvih9nsRnYEVCAJlFVLiBvZt9bmNDAQAB1501500j-ccb7-5&ccb=7-5&_nc_sid=669407&efg=eyJ2ZW5jb2RlX3RhZyI6InByb2ZpbGVfcGljLnd3dy40MDAuQzMifQ%3D%3D&_nc_ohc=Fzq-SLmj7IoQ7kNvwGpGgyW&_nc_oc=AdoSMy3X79OMsDhxuGaGueLvYRgHskmAnnMjOhIp964NrFIS5KIhjVsiNvzJcx_on5M&_nc_zt=24&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUCFQIAAAA&oh=00_AQWjvhxastkp47DrsN6I5eZUvvrxnymxJhyvmUrshCO-HQ&oe=6B0F1CEB",
          "followers_count": 267196027
        },
        "media": [
          {
            "id": "4039252486651919483",
            "shortcode": "DgOTrxZADx7",
            "type": "image",
            "display_url": "https://scontent.cdninstagram.com/v/t51.82787-15/930382505_18723120067019133_7440139847351550069_n.jpg?stp=dst-jpg_e35_p1080x1080_sh2.08_tt6&_nc_cat=1&ig_cache_key=NDAzOTI1MjQ4NjY1MTkxOTQ4Mw%3D%3D.3-ccb7-5&ccb=7-5&_nc_sid=58cdad&efg=eyJ2ZW5jb2RlX3RhZyI6IkNBUk9VU0VMX0lURU0ueHBpZHMuMjA0OC5zZHIucmVndWxhcl9waG90by5DMyJ9&_nc_ohc=VogRwE_nH_4Q7kNvwEePunG&_nc_oc=Adp4QIYDL-KB5Jn5_rbWN0Ct0RhHqEmBHD_sZi88genX1GK9-jDUqGETvWiSm-ouPZw&_nc_zt=23&_nc_ht=scontent.cdninstagram.com&_nc_gid=Fdw29QrZDQfRLbdDQBmEPA&_nc_ss=79789&_nc_ct=RQosPBUIFQIlBAAAAA&oh=00_AQWqzC7PmJ5Fb9s2sKGvVw05nv5H01HQb-zRwwcj1_8DTA&oe=6B0F421D",
            "video_url": null,
            "width": 1080,
            "height": 1350,
            "accessibility_caption": null
          }
        ]
      }
    ],
    "pagination": {
      "count": 6,
      "has_more": false,
      "next_cursor": null
    },
    "fetched_at": "2026-11-27T10:16:52.010Z",
    "age": 0
  },
  "cached": null,
  "source": null,
  "pagination": {
    "total": null,
    "limit": null,
    "offset": null,
    "count": null,
    "has_more": null,
    "next_cursor": null
  },
  "fetched_at": "2026-11-25T09:30:00.000Z",
  "age": 0
}
```

</details>

## More

- [Instagram API page](https://maviapi.com/apis/instagram?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram): live examples and the changelog.
- [OpenAPI document](https://api.maviapi.com/v1/apis/instagram/openapi.json) and [Postman collection](https://api.maviapi.com/v1/apis/instagram/postman.json).
- [maviapi MCP server](https://maviapi.com/docs#mcp): the same API as tools for Claude, Cursor and other AI agents.
- [All maviapi APIs](https://maviapi.com/apis?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram). Need a website that is not there? [Ask for it](https://maviapi.com/?utm_source=github&utm_medium=readme&utm_campaign=sdk-instagram) and get an API for it.

Other unofficial SDKs: [A101](https://github.com/maviapi-sdks/a101-unofficial-sdk) · [Airbnb](https://github.com/maviapi-sdks/airbnb-unofficial-sdk) · [Amazon Türkiye](https://github.com/maviapi-sdks/amazon-tr-unofficial-sdk) · [Booking.com](https://github.com/maviapi-sdks/booking-unofficial-sdk) · [Brave Search](https://github.com/maviapi-sdks/search-brave-unofficial-sdk) · [Bubilet](https://github.com/maviapi-sdks/bubilet-unofficial-sdk) · [FlightList](https://github.com/maviapi-sdks/flightlist-unofficial-sdk) · [GetYourGuide](https://github.com/maviapi-sdks/getyourguide-unofficial-sdk) · [Google Maps](https://github.com/maviapi-sdks/google-maps-unofficial-sdk) · [Google Search](https://github.com/maviapi-sdks/google-search-unofficial-sdk) · [Hepsiburada](https://github.com/maviapi-sdks/hepsiburada-unofficial-sdk) · [Kiwi.com](https://github.com/maviapi-sdks/kiwi-unofficial-sdk) · [Madrid Cultural Agenda](https://github.com/maviapi-sdks/madrid-cultural-agenda-unofficial-sdk) · [MarineTraffic](https://github.com/maviapi-sdks/marinetraffic-unofficial-sdk) · [Speedtest](https://github.com/maviapi-sdks/speedtest-unofficial-sdk) · [Trainline](https://github.com/maviapi-sdks/trainline-unofficial-sdk) · [Trendyol](https://github.com/maviapi-sdks/trendyol-unofficial-sdk) · [Tripadvisor](https://github.com/maviapi-sdks/tripadvisor-unofficial-sdk) · [Yemeksepeti](https://github.com/maviapi-sdks/yemeksepeti-unofficial-sdk) · [YouTube](https://github.com/maviapi-sdks/youtube-unofficial-sdk)

## License

MIT. See [LICENSE](LICENSE).
