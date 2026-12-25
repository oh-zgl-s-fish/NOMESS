# NOMESS HTTP API contract (v1.1.1)

This is the contract the Go backend implements for the static SPA in `web/`.
It is intentionally JSON-only for `/api/*`. All API responses are JSON unless
noted; the public static SPA shell is described at the end. Every
`POST`/`PUT`/`DELETE` except `/api/login` requires a valid session cookie **and**
the `X-CSRF-Token` header. Unauthenticated requests return `401` with
`{"error":"unauthorized","message":"..."}`. Errors always use:

```json
{ "error": "machine_code", "message": "human readable", "details": {} }
```

`details` is optional. A missing/invalid CSRF token returns `403`
`csrf_invalid`. A write attempt before `notice_ack` exists returns `409`
`notice_required`. `404` is a normal unknown resource; unknown `/api/*` paths
are never swallowed by the SPA fallback.

## Session / auth

### `GET /api/session`

Always `200`, including when signed out. Exact fields:

```json
{
  "authenticated": false,
  "csrf": "",
  "notice_ack": false,
  "writable": false,
  "version": "1.1.1"
}
```

When authenticated, `csrf` is a random token carried inside the signed login
cookie. The cookie name is `lyra_session_<listen-port>` so two NOMESS instances on
the same host/port-less cookie scope do not overwrite each other's login.
It is `HttpOnly`, `SameSite=Strict`, persistent (`Max-Age` = configured session
lifetime; default one year), and signed with a key derived from the access
token. Login state is entirely in the cookie; there is no in-memory or
database session table, so a `serve` restart does not log the browser out.
Actively used sessions are renewed before half their lifetime remains.
Replacing the token file invalidates every issued cookie. `Secure` follows
`server.cookie_secure`. There is no default password. The initial token is a
random value in the configured token file (mode `0600`).

### `POST /api/login`

Request: `{"token":"<contents of token file>"}`. On success sets the cookie and
returns the same shape as `GET /api/session` with `authenticated:true`.
Failures use `401 invalid_token`; too many failures use `429 login_backoff`
with `retry_after_seconds`. Login is exempt from `X-CSRF-Token` because no
authenticated session exists yet; the backend also checks `Origin` when a
browser sends it.

`POST /api/logout` (authenticated + CSRF) clears the browser cookie and
returns `{"ok":true}`. Because the session is a signed cookie, an already
copied cookie remains valid until its expiry or token rotation; rotate the
token file to revoke all outstanding login states.

## Notice

### `GET /api/notice`

```json
{
  "version": "m1-notice-v1",
  "ack": false,
  "accepted_ns": 0,
  "accepted_via": "",
  "accepted_remote": "",
  "text": "使用须知……",
  "roots": ["/srv/music"],
  "writable": true,
  "backup": {
    "retain_backups": true,
    "backup_keep_days": 7,
    "backup_max_gb": 20
  }
}
```

`text` is computed from the current config (roots and backup policy), not a
hard-coded snapshot. `ack` is true iff the single global notice record exists.
`writable` is the backend's read-only capability check (worker executable and
at least one writable configured root); it does not replace the notice gate.

### `POST /api/notice/accept`

Empty body or `{"accept":true}`. Records the one allowed global acknowledgement
and returns the same shape as `GET /api/notice` with `ack:true`. Calling it
again is idempotent (it does not replace the first record).

## Stats

### `GET /api/stats`

One response for the dashboard. Every number is a SQL aggregation over
`tracks`, `albums`, `track_tags`, `decisions`, `jobs`, `provider_health`,
`runs`, or `stats_daily`; no file is read to answer it. When the catalog has no
tracks, `scanned` is false and the metric groups are still present with real
zeroes (never invented data). `scanned` is a global state (any tracks exist);
it never follows the filtered result of a list request.

```json
{
  "version": "1.1.1",
  "generated_ns": 1790000000000000000,
  "scanned": true,
  "track_count": 2522,
  "album_count": 1820,
  "tag_coverage": {
    "title":  { "have": 2522, "total": 2522, "percent": 100.0 },
    "artist": { "have": 2522, "total": 2522, "percent": 100.0 },
    "album":  { "have": 2522, "total": 2522, "percent": 100.0 },
    "year":   { "have": 2516, "total": 2522, "percent": 99.76 },
    "genre":  { "have": 0,    "total": 2522, "percent": 0.0 },
    "album_artist": { "have": 0, "total": 2522, "percent": 0.0 },
    "track_number": { "have": 2485, "total": 2522, "percent": 98.53 },
    "disc_number":  { "have": 669,  "total": 2522, "percent": 26.53 }
  },
  "cover": {
    "tracks_have": 2521, "tracks_total": 2522, "tracks_percent": 99.96,
    "albums_have": 1820, "albums_total": 1820, "albums_percent": 100.0,
    "embedded_tracks": 1820, "external_tracks": 3
  },
  "lyrics": {
    "have": 2500, "total": 2522, "percent": 99.13,
    "embedded": 2500, "external": 10
  },
  "states": {
    "new": 0, "queued": 0, "matched_auto": 0, "needs_review": 2522,
    "no_match": 0, "error": 0, "blacklisted": 0
  },
  "verification": {
    "verified": 0, "rolled_back": 0, "restore_failed": 0
  },
  "writes": {
    "today": { "written": 0, "failed": 0, "verify_failed": 0 },
    "last_7_days": { "written": 0, "failed": 0, "verify_failed": 0 }
  },
  "jobs": { "queued": 0, "running": 0, "failed": 0, "done": 0 },
  "worker": {
    "available": true, "running": false, "running_jobs": 0,
    "last_error": "", "last_run_ns": 0
  },
  "sources": {
    "enabled": 0, "total": 0, "rule_error": 0,
    "items": [
      {
        "provider": "example", "enabled": false, "status": "disabled",
        "rule_sha": "", "rule_path": "", "last_ok_ns": 0,
        "last_error": "", "consecutive_failures": 0,
        "breaker_until_ns": 0, "requests": 0, "errors": 0,
        "schema_errors": 0
      }
    ]
  },
  "recent_runs": [
    {
      "id": 1, "started_ns": 0, "finished_ns": 0, "trigger": "scan",
      "dry_run": false, "budget": 0, "requests": 0, "written": 0,
      "verified": 0, "verify_failed": 0, "rolled_back": 0,
      "restore_failed": 0, "errors": 0, "exit_state": "ok"
    }
  ],
  "has_trends": false,
  "stats_daily": [],
  "trend_svg": ""
}
```

`stats_daily` shape (newest last, only real snapshots; missing days are not
fabricated):

```json
[
  {
    "day": "2026-12-25",
    "data": {
      "tracks": 2522,
      "cover_percent": 99.96,
      "lyrics_percent": 99.13,
      "tag_percent": { "title": 100.0, "artist": 100.0 },
      "scraped_tracks": 0,
      "written": 0
    }
  }
]
```

`trend_svg` is a server-rendered SVG string (`""` when `has_trends` is false).
It uses class names `lyra-trend-*` and `currentColor` (no hard-coded light
background), with a 0–100% left axis, daily-scrape bars on a right axis, and a
four-item legend. The frontend must not draw a substitute curve when it is empty,
but may theme the classes via CSS.
`tag_coverage` includes title, artist, album, year, genre, album_artist,
track_number, disc_number. Percent is rounded to 2 decimals for display.
`states` keys are always present and are the source for "待处理" counts
(`needs_review`, `no_match`, `error`); there is no duplicate pending object.
Backup policy is exposed by `GET /api/notice` (`notice.backup`), not repeated
in stats. `verification` counts decisions by `verify_state`; `writes` counts
verified/failed decisions by `applied_ns`.
`worker.running` is derived from queued/running jobs and worker availability;
it never implies a library write.

### `GET /api/stats?components=...`

The full response above is the legacy/default shape when `components` is absent.
When `components` is present (comma-separated and/or repeated), the server returns
only the requested component payloads:

```json
{
  "version": "1.1.1",
  "generated_ns": 1790000000000000000,
  "scanned": true,
  "requested_components": ["kpi", "trend", "sources"],
  "components": {
    "kpi": { "track_count": 2522, "album_count": 1820, "scanned": true },
    "trend": { "range_days": 30, "has_trends": true, "stats_daily": [], "trend_svg": "" },
    "sources": { "enabled": 4, "total": 4, "rule_error": 0, "items": [] }
  }
}
```

Registered component ids (the same list as the registry): `kpi`,
`tag_coverage`, `cover`, `lyrics`, `trend`, `sources`, `verification`, `writes`,
`recent_runs`, `review`, `actions`, `missing_cover_dirs`, `disk_cache`,
`saved_view_counts`, `quick_actions`, `system_status`.

Payloads:

- `kpi`: `{track_count, album_count, scanned}`
- `tag_coverage`, `cover`, `lyrics`: the same shapes as the corresponding
  full-response groups.
- `verification`, `writes`: the full-response shapes; with `range_days`, they
  additionally/only carry the rolling-window counts (`verification` fields plus
  `range_days`; `writes` keeps `today`/`last_7_days` and adds `range` and
  `range_days`).
- `trend`: `{range_days, has_trends, stats_daily, trend_svg}`.
- `sources`: the full `sources` group (optionally filtered by `source`).
- `recent_runs`: a list of the full-response run objects (optionally filtered by
  `range_days` and truncated by `top_n`).
- `review`: `{states, items}` where `items` are the first `top_n` (default 5)
  `needs_review` tracks with `{id, rel_path, title, artist, state}`.
- `actions`: `{items:[{id,label,url}]}` — the server system-action registry.
- `missing_cover_dirs`: `[{root_id, dir, count}]` (top `top_n`, default 5).
- `disk_cache`: `{cache_bytes, database_bytes, disk_free_bytes, disk_total_bytes}`.
- `saved_view_counts`: `{total, pinned, items:[{id,name,pinned}], view_id}`
  from the active profile's `views` (the optional `view_id` limits items).
- `quick_actions`: `{items:[{id,name,url}]}` — pinned saved views of the active
  profile; `url` is the frontend route `/library?view=<id>` (the route is a
  presentation hint; the API never reads library data for it).
- `system_status`: `{version, worker, scanned, track_count, album_count,
  sources_enabled, sources_total, last_run_ns}`.

`components` absent means the legacy full response (not an error). An empty
`components` value (`?components=`) or any unknown id is `400
invalid_components` with `details.unknown`. Duplicate ids are de-duplicated.
Optional query controls accepted for the component payloads: `range_days=7|30|90`
(affects `trend`, `verification`, `writes`, `recent_runs`), `top_n=1..50` (affects `recent_runs`, `review`,
`missing_cover_dirs`), `source=<provider id>` (filters `sources.items`), and
`view_id=<saved view id>` (filters `saved_view_counts.items`). Invalid control
values are `400 invalid_stats_query`. Hidden components are not requested by the
frontend and their payloads are never included in this response. A component id
whose data cannot be produced truthfully is omitted from the registry, not
filled with fabricated numbers.

## Tracks

### `GET /api/tracks`

Query parameters:

- `root` = root id (integer). Absent = all enabled roots.
- `dir` = path **relative to the selected root**, no leading `/`, no `..`.
  Absent = all directories. This is a path prefix, not an absolute path.
- `filter` = `all` (default), `missing_cover`, `missing_lyrics`,
  `missing_title`, `missing_artist`, `missing_album`, `missing_year`,
  `missing_genre`, `needs_review`, `no_match`, `error`.
  Missing means `cover_state`/`lyrics_state` is missing, or no non-empty tag
  value exists for that field.
- `q` = text search over `rel_path` and title/artist/album tag values.
- `page` = 1-based, default 1. `page_size` = default 100, max 200.
- `sort` = one of `rel_path` (default), `title`, `artist`, `album`, `year`,
  `mtime`, `size`, `duration_ms`, `format`, `state`. `order` = `asc` (default)
  or `desc`. Both are whitelisted; invalid values are `400 invalid_sort`.

Response:

```json
{
  "items": [
    {
      "id": 1, "root_id": 1, "rel_path": "Artist/Album/01.flac",
      "format": "flac", "duration_ms": 267946, "size": 12345678,
      "mtime_ns": 0, "file_sig": "…", "state": "needs_review",
      "state_reason": "", "cover_state": "embedded",
      "lyrics_state": "embedded", "album_id": 1,
      "title": "江南", "artists": ["林俊杰"], "album": "第二天堂",
      "year": "2004", "genre": ""
    }
  ],
  "total": 2522, "page": 1, "page_size": 100, "total_pages": 26,
  "roots": [{ "id": 1, "path": "/tmp/library", "enabled": true }],
  "dirs": ["Artist", "Artist/Album"],
  "filter": "all", "q": "", "sort": "rel_path", "order": "asc",
  "scanned": true
}
```

`roots` is the configured root list. `dirs` contains immediate/descendant
relative directories (sorted, capped at 500) for the current root/filter,
useful for a directory picker. Unknown `filter` is `400 invalid_filter`.
A directory traversal attempt is `400 invalid_path`.

### `GET /api/tracks/{id}`

```json
{
  "track": {
    "id": 1, "root_id": 1, "root": "/tmp/library",
    "rel_path": "Artist/Album/01.flac", "format": "flac",
    "duration_ms": 267946, "size": 12345678, "mtime_ns": 0,
    "inode": 0, "file_sig": "…", "album_id": 1,
    "cover_state": "embedded", "lyrics_state": "embedded",
    "state": "needs_review", "state_reason": "",
    "first_seen_ns": 0, "last_seen_ns": 0
  },
  "tags": [
    { "field": "title", "value": "江南", "source": "embedded", "updated_ns": 0 }
  ],
  "cover": {
    "state": "external", "embedded": true, "external": true,
    "effective": "external",
    "url": "/api/tracks/1/cover?kind=external",
    "note": "外部 cover.* 优先于内嵌封面"
  },
  "lyrics": {
    "state": "external", "embedded": true, "external": true,
    "has_timeline": true, "effective": "external",
    "url": "/api/tracks/1/lyrics",
    "text": "[00:00.00]…",
    "note": "当前配置下外部 .lrc 优先"
  },
  "candidates": [
    {
      "id": 10, "kind": "tags", "provider": "example",
      "provider_id": "abc", "score": 0.94, "hard_gates": true,
      "details": { "score_parts": {}, "reasons": [] },
      "provider_url": "", "rule_sha": "…", "created_ns": 0,
      "fields": { "title": "江南", "artists": ["林俊杰"] }
    }
  ],
  "history": [
    {
      "id": 3, "action": "tag", "field": "title", "old_value": "",
      "new_value": "江南", "old_source": "embedded", "provider": "example", "candidate_id": 10,
      "rule_sha": "…", "applied_ns": 0, "verify_state": "verified",
      "verify_detail": "", "backup_ref": "…", "undo_state": "",
      "run_id": 0
    }
  ],
  "provider_ids": [{ "provider": "example", "entity": "track", "provider_id": "abc" }]
}
```

`tags` is sorted by field then value. Artist field name is `artist` (not
`artists`) and a multi-artist track has **one row per artist**; the track list
item's `artists` array is the aggregated, ordered view. `history` is
`decisions`. `undo_state` is one of `""` (not undone), `undone`, or `failed`.
`/undo` is accepted only for a decision with `verify_state:"verified"` and
`undo_state:""`; otherwise the API returns `409 undo_not_allowed`. The worker
may still fail an accepted undo with `undo_unavailable` if the retained backup
is gone and the action cannot be value-restored. `lyrics.text` is the effective text and is read only after
authentication; missing text is `""`. When the effective source is ambiguous,
`effective` is `external` if an external sidecar exists per the configured
priority, otherwise `embedded`/`missing`. The `cover` URL is not a public
media mount and requires the session.

A missing track id returns `404 track_not_found`.

### `POST /api/tracks/{id}/candidates`

Enqueue a candidate-only search for one field on this track. Body:

```json
{"field": "cover"}
```

`field` must be `tags`, `cover`, `lyrics`, or `missing`. The worker searches
every enabled source for that field and persists review candidates, but does not
download cover/lyrics bytes and does not write the audio file or existing
fields. `missing` selects only fields that are absent and have no candidates:
missing title/artist/album for tags, missing cover, and missing lyrics; fields
that already have values are not searched. The track page calls `missing`
automatically once per browser session when a missing field has no candidates.
Does not require notice acknowledgement. Returns `202` with `job_id`, `state`,
and `worker_started`; unknown field returns `400 invalid_field`.

### `GET /api/tracks/{id}/cover`

Authenticated image response (`Content-Type` from magic: jpeg/png/webp).
Optional `kind=external|embedded`; default effective. There is no unauthenticated
media route and no absolute-path parameter. `404 cover_not_found` if absent.
Conditional caching may be added later; this M1 returns the bytes.

### `GET /api/tracks/{id}/lyrics`

Authenticated JSON: `{"text":"…","state":"external|embedded|missing","has_timeline":true,"effective":"external|embedded|missing"}`.
The text is returned as a JSON string (never HTML). `404` only for unknown
track; a missing lyric is `200` with `text:""`, `state:"missing"`.

## Edits, candidates, undo (all enqueue jobs)

These endpoints validate types, the current DB `file_sig`, and the notice gate.
They only insert a job and may start a worker when `server.auto_worker` is true;
they never write the library in the request handler. Success is `202`:

```json
{ "job_id": 34, "state": "queued", "worker_started": true }
```

If the worker cannot be started, `worker_started:false`; the job stays queued
and must be run by `nomess work` (the status API reports availability honestly).

### `POST /api/tracks/{id}/edit`

```json
{ "file_sig": "…", "fields": { "title": "江南", "artists": ["林俊杰"], "album": "第二天堂", "year": "2004" } }
```

Accepted field keys: `title`, `artists` (string or array), `album`,
`album_artist`, `year`, `genre`, `track_number`, `disc_number`. Unknown keys or
invalid types are `400 invalid_fields`. `file_sig` mismatch is `409
file_changed` (a real disk change is reported before queueing); after the UI's
second confirmation, retry with `allow_external_change:true` to proceed from the
current file. `notice_required` is `409`. Sidecar/tag field validation is also
repeated by the worker immediately before writing.

### `POST /api/tracks/{id}/lyrics`

```json
{ "file_sig": "…", "lrc": "[00:00.00]…", "target": "embedded" }
```

UTF-8 only, non-empty and with at least one timestamp line before replacement;
plain text is rejected (`400 lyrics_no_timeline`) rather than saved as a fake
LRC. `file_sig` mismatch is `409 file_changed`. Send `allow_external_change:true`
after the UI's second confirmation to continue from the current external file.
`target` defaults to `embedded` (write into the audio tag) and also accepts
`sidecar` (write the same-name `.lrc`); the web form's `保存` uses `embedded`
and `另存` uses `sidecar`.

### `POST /api/tracks/{id}/cover`

`multipart/form-data`, one file field named `cover`, optional `file_sig` and
`target` (`embedded` default for `保存`, `sidecar` for `另存`); after a real
external file change, resend with `allow_external_change=true` only after the
second confirmation.
JPEG/PNG/WebP only, max 10 MB, magic is checked before the job is queued; SVG
and HTML are rejected (`415 unsupported_image`). The raw upload is stored in
the data directory (`uploads/`, mode 0600) until the worker consumes it; it is
not written into the library by `serve`. Returns `202` like the edit endpoint.

### `POST /api/tracks/{id}/decision`

Accept:

```json
{ "candidate_id": 10, "accept": ["title", "artists", "album"] }
```

Reject:

```json
{ "candidate_id": 10, "reject": true, "reason": "Live version" }
```

The two forms are exclusive. For `tags` candidates `accept` is a non-empty
subset of tag fields present in the candidate. For `cover` candidates send
`["cover"]`; for `lyrics` candidates send `["lyrics"]`; optional `target` is
`embedded` (`保存`, default) or `sidecar` (`另存`); the worker reloads the
provider rule, asks the source for the cover/lyrics and writes through the
existing backup/verify/rollback path (no tag fields are written). Unknown
fields are `400 invalid_fields`. Explicit manual accept is not blocked by
failed automatic hard gates; the worker still checks candidate/track ownership,
asset/lyric fetch, file conflicts, backup and verify. An accept enqueues an apply
job and the worker writes the selected fields (or selected cover/lyrics asset)
through the backup/verify path. A reject records a candidate rejection in the
worker, parks the track at `blacklisted`/`candidate_rejected`, and does not
touch audio. The track is then skipped by scheduled/global automatic scraping;
manual per-field candidate search and acceptance remain available. Returns
`202` with the job shape. Both forms require the notice acknowledgement because
accept can write; reject returns `409 notice_required` as well to keep the gate
uniform.

### `POST /api/tracks/{id}/reject`

Track-level review rejection, used by the red `驳回` button left of the tag
save action. Body:

```json
{ "reason": "auto match is wrong" }
```

It enqueues `track_reject`, parks the track at `blacklisted` with reason
`track_rejected`, marks remaining candidates rejected, and permanently sets
`tracks.auto_suppressed=1`. It never touches audio. Already-written fields are
not undone; use the history/undo path. The suppression survives rescans and
file-signature changes, and scheduled/global automatic scraping skips the
track. Manual per-field candidate search and acceptance remain available.

### `POST /api/tracks/reject`

Batch track-level review rejection from the library selection toolbar. Body:

```json
{ "track_ids": [1, 2, 3], "reason": "wrong auto match" }
```

At most 500 de-duplicated ids per request. It enqueues one
`track_reject_batch` job; the worker applies the same transition as the
per-track reject (`blacklisted`/`track_rejected`, candidates rejected,
`auto_suppressed=1`, no audio writes). The response is the normal `202` job
shape.

### `POST /api/tracks/{id}/undo`

Body `{"decision_id": 3}`. Queues an undo job. The worker restores the retained
backup byte-for-byte when available; without a retained backup, tag-value
restoration is attempted and the result says so. After a byte-level audio undo
the worker also resynchronizes `track_tags` from the verified ledger batch
(including all multi-value artists, fields that were previously empty, their
original `old_source`, and a fresh `updated_ns`), so `GET /api/tracks/{id}`
returns the old values and later writes do not start from stale tags.
`decisions[].old_source` records the pre-write provenance; older ledgers without
it fall back to `embedded` for restored bytes. `404 decision_not_found` for a
decision of another track. Returns `202`.

## Sources

### `GET /api/sources`

```json
{
  "items": [
    {
      "provider": "example", "enabled": false, "status": "disabled",
      "rule_sha": "", "rule_path": "/etc/lyra/sources/example.yaml",
      "last_ok_ns": 0, "last_run_ns": 0, "last_error": "",
      "consecutive_failures": 0, "breaker_until_ns": 0,
      "requests": 0, "errors": 0, "schema_errors": 0
    }
  ]
}
```

This endpoint reads the DB health table only. It never executes source rules in
`serve`. Rule files are loaded by the worker; `rule_error` rows identify the
file and field error.

`status` is one of exactly: `disabled` (YAML `enabled:false` or not loaded),
`ok`, `degraded` (recent transport/API failures or an active breaker),
`schema_error` (response shape failed assertions; source is paused), or
`rule_error` (YAML/validation failure; source is disabled).

### `POST /api/sources/{id}/test`

Body optional: `{"mode":"fixture"}` (default) or `{"mode":"live"}`. Optional
`{"fixture":"path"}` for fixture mode, where the path is resolved by the
worker inside the configured rules/fixtures directories, never by the browser.
Invalid mode is `400 invalid_mode`; an unknown provider is `404
source_not_found` (from the DB health table or known rule files). Returns `202`
with the job shape. The request only enqueues; `serve` does not execute rules.
Live requests use the rule's explicit `tests[].input` sample, if present; a
rule without such a sample fails visibly with `no_live_test_input` rather than
inventing a search term.

## Source priority and field chains

`GET/PUT /api/source-priority` is the editable priority for the independent
tags/cover/lyrics source chains. Full contract, storage, validation, chain
semantics, per-field ledger behavior, CAA redirect hosts, MusicBrainz
User-Agent, and AcoustID status are in
[`SOURCE_PRIORITY.md`](SOURCE_PRIORITY.md).

- `GET` and `PUT` both require a session; `PUT` also requires CSRF.
- Override file: `<server.data_dir>/source_priority.json`; config
  `[source_priority]` is fallback/initial. A save takes effect on the next
  worker run/job, not in an already-running job.
- `PUT` accepts only `{routing,tags,cover,lyrics}`. It does not accept
  `cjk_first`, cannot add unknown/incapable/AcoustID sources, and appends
  unlisted installed capable sources.
- An automatic write is triggered by the tags chain; cover and lyrics are then
  selected independently, each with its own source/candidate/rule in decisions.
- `provider_ids` has `track`, `cover`, and `lyrics` entities; candidates have
  `kind=tags|cover|lyrics`.
- `available[].capabilities` is `tags|cover|lyrics`. AcoustID is a
  config-gated fingerprint pre-stage: `selectable:false`, `implemented:true`,
  and never in a PUT chain; it can be `ok`, `disabled`, `missing_api_key`, or
  `missing_fpcalc`. `rule_status` is the rule YAML's quality marker, not a
  live-network verification guarantee.

## Jobs and runs

`GET /api/jobs?state=&kind=&limit=` returns:

```json
{ "items": [ { "id": 34, "kind": "scan", "state": "queued",
  "priority": 0, "requested_by": "web", "attempts": 0,
  "next_run_ns": 0, "lease_until_ns": 0, "last_error": "",
  "created_ns": 0, "payload": {}, "result": {},
  "payload_json": "{}", "result_json": "{}" } ], "total": 1 }
```

`GET /api/jobs/{id}` returns the same job object, plus `payload` (decoded) and
`result` (the worker's compact result object; `{}` until done). `payload_json`
and `result_json` are also returned raw for compatibility.

Job states: `queued`, `running`, `verifying`, `done`, `failed`, `canceled`.
`verifying` is used by write jobs while the temp/final read-back is in
progress, before any success is reported.

Job `payload` shapes (all include `track_id` where applicable):

| kind | payload |
|---|---|
| `scan` | `{"incremental":false}` (scan is read-only; no notice required) |
| `scrape` | `{"budget":200,"provider":"","track_id":0}` (`provider` empty = all enabled; `track_id` 0 = all eligible) |
| `provider_test` | `{"provider":"example","mode":"fixture","fixture":""}` |
| `edit` | `{"track_id":1,"file_sig":"…","fields":{"title":"…","artists":["…"]}}` |
| `lyrics` | `{"track_id":1,"file_sig":"…","action":"lyrics","lrc":"[00:00.00]…"}` |
| `cover` | `{"track_id":1,"file_sig":"…","action":"cover","upload_id":"<opaque>","filename":"…","content_type":"…"}` |
| `decision` (accept) | `{"track_id":1,"candidate_id":10,"accept":["title","artists"],"decision":"accept"}` |
| `decision` (reject) | `{"track_id":1,"candidate_id":10,"decision":"reject","reason":"…"}` |
| `track_reject` | `{"track_id":1,"reason":"auto match is wrong"}` |
| `track_reject_batch` | `{"track_ids":[1,2],"reason":"wrong auto match"}` |
| `undo` | `{"track_id":1,"decision_id":3}` |

The cover upload bytes are stored by `serve` under `server.data_dir/uploads/`
with an opaque `upload_id`; the worker resolves that id, never a browser path.
Successful write-job `result` shapes are:

```json
{ "track_id": 1, "decision_ids": [12, 13], "verify_state": "verified", "verify_detail": "" }
{ "track_id": 1, "candidate_id": 10, "decision_ids": [14], "verify_state": "verified" }
{ "track_id": 1, "decision_id": 3, "verify_state": "restored", "byte_exact": true }
{ "track_id": 1, "candidate_id": 10, "decision": "rejected" }
{ "track_id": 1, "decision": "rejected", "result": { "scope": "track", "auto_suppressed": true } }
{ "decision": "rejected", "result": { "scope": "track_batch", "requested": 2, "rejected": 2, "missing": [] } }
```

A failed write job sets `state:"failed"`, `last_error` to a classification
(`verify_failed`, `rolled_back`, `restore_failed`, `file_changed`,
`notice_required`, `write_failed`, `undo_unavailable`, …) and, when a decision
row exists, that decision's `verify_state` is `rolled_back` or
`restore_failed`. The track page learns the authoritative result by polling the
job and then `GET /api/tracks/{id}`; `history[].verify_state` is the source of
truth, never the mere presence of a job.
`POST /api/jobs`:

```json
{ "kind": "scan", "dry_run": false, "provider": "", "track_id": 0, "budget": 0 }
```

Kinds accepted: `scan`, `scrape`, `provider_test`. `dry_run:true` is rejected
(`400 dry_run_unsupported`) because the plan has no dry-run mode. `scrape`
writes only through the worker's matching and backup path. `budget` defaults to
`limits.requests_per_run`. Returns `202` with the job shape and
`worker_started`.

`GET /api/runs?limit=50` returns:

```json
{ "items": [ {
  "id": 1, "started_ns": 0, "finished_ns": 0, "trigger": "scan",
  "dry_run": false, "budget": 0, "requests": 0, "written": 0,
  "verified": 0, "verify_failed": 0, "rolled_back": 0,
  "restore_failed": 0, "errors": 0, "exit_state": "ok", "detail": ""
} ], "total": 1 }
```

`GET /api/runs/{id}` returns one run. Runs are execution records of
scan/scrape/provider tests; jobs are the queue items that requested them. One
scrape run may cover many tracks and several providers.

## Profiles / preferences

Profiles store presentation preferences only (schema in
[`PROFILE_SCHEMA.md`](PROFILE_SCHEMA.md)). They never change auth, CSRF,
permissions, write policy, source rules, roots, jobs, or library data. All
profile endpoints require a logged-in session; every mutation additionally
requires `X-CSRF-Token`. `lyra_profile` is a presentation cookie only and is
never an authentication credential.

`data` is validated strictly: exact top-level blocks `schema_version`, `theme`,
`home`, `views`, `library`, `track`; unknown fields at any depth, wrong JSON
types, unknown enums, invalid references, raw CSS/JS/SQL/HTML, invalid colours,
contrast failures, and font sizes below the minimum are `400 invalid_profile`
with `details`. The six blocks are described in `PROFILE_SCHEMA.md`. Added in
M4: `home.mode` is `design` (default, fixed design-mock dashboard) or
`components` (16-component custom layout); missing mode defaults to `design`.

A profile view is:

```json
{
  "id": 1, "name": "默认", "is_default": true, "is_active": true,
  "schema_version": 1,
  "data": { "schema_version": 1, "theme": {}, "home": {}, "views": [], "library": {}, "track": {} },
  "assets": {
    "background": { "url": "/api/profiles/1/background?v=<sha>", "sha256": "…", "bytes": 12345, "content_type": "image/png" },
    "avatar": null
  },
  "created_ns": 0, "updated_ns": 0
}
```

`assets` entries are `null` when absent. Asset URLs always require a session.
`is_active` is computed for this request: a valid `lyra_profile` cookie id,
otherwise the default profile. The cookie is set only by activate; it is
HttpOnly, SameSite=Strict, Path=/, long-lived, and `Secure` when the server has
`cookie_secure=true`. Multiple browsers may use different active profiles; the
server's default is global. A restart keeps profiles (SQLite) and each browser's
cookie; stale/unknown cookie ids fall back to the default.

### `GET /api/profiles`

Requires session. Returns:

```json
{
  "items": [ /* profile views */ ],
  "active_id": 1,
  "default_id": 1,
  "registry": { "schema_version": 1, "components": [], "backgrounds": {}, "limits": {}, "system_actions": [] }
}
```

`registry` is the same read-only payload as `GET /api/home/registry`. The list
is ordered by id. There is always at least one default profile.

### `GET /api/profiles/current`, `GET /api/profiles/{id}`

Return one profile view for the active/default profile or the specified id.
`404 profile_not_found` when absent. `GET /api/profiles/current` never trusts a
missing or unknown cookie as a selector.

### `POST /api/profiles`

Body exactly one of:

```json
{ "name": "工作台", "data": { ... } }
{ "name": "工作台", "clone_of": 1 }
```

`name` is required, 1..80 chars, no control characters. `data` and `clone_of`
are mutually exclusive; neither means the default profile data. `clone_of`
copies presentation data and uploaded assets. New profiles are never default
and are not active. Returns `201` with the profile view. Unknown fields and
asset/reference/contrast failures are `400 invalid_profile`; a missing clone is
`404 profile_not_found`.

### `PUT /api/profiles/{id}`

Body may contain `name`, `data`, and/or `is_default`; at least one is required.
`data` is the full strict profile data object. `is_default:true` atomically
makes this profile the sole default; `is_default:false` on the current default
is `409 default_required`. The last/default profile cannot be deleted. Returns
the updated profile view. `is_default` changes presentation defaults only.

### `DELETE /api/profiles/{id}`

Deletes a non-default profile and its assets. A default profile is
`409 default_profile_undeletable`; a sole profile is
`409 last_profile_undeletable`. If the deleted profile was active for this
request, the response clears/repoints the presentation cookie to the default.
Returns `{ok:true, active_id, default_id}`.

### `POST /api/profiles/{id}/activate`

Sets the presentation cookie to this profile and returns its profile view with
`is_active:true`. It does not change sessions, permissions, or the global
default. This is the only endpoint that changes active selection.

### `POST /api/profiles/{id}/reset`

Resets `data` to schema defaults, removes that profile's background/avatar
assets, keeps the name/default flag, and returns the profile. Accepts an empty
body. It is a presentation reset only.

### `POST /api/profiles/{id}/clone`

Body optionally `{"name":"..."}`; empty name becomes `<old name> 副本` (shortened
to 80 chars). Clones presentation data and assets, returns `201`. New profile is
not default and not active. The same operation is available via `POST
/api/profiles` with `clone_of`.

### `GET /api/profiles/{id}/export`

Returns a strict portable JSON document:

```json
{ "schema_version": 1, "name": "工作台", "data": { ... }, "assets_omitted": true }
```

Uploaded binaries are not exported. Image background is reset to the portable
`preset`/`ikb` default and `theme.avatar` is reset to `""`; all other
presentation preferences are included. No token, session, secret, source rule,
root path, library path, track data, job, candidate, or decision is present.
`404 profile_not_found` when absent.

### `POST /api/profiles/import`

Accepts the export document above (JSON body). `schema_version` must be `1`,
`name` required, `data` strict; unknown fields are rejected. It creates a new
non-default profile and never activates it or applies any data/rule. Returns
`201` profile view. Missing assets referenced by imported data are
`400 invalid_profile`; imports are presentation-only and cannot import secrets
or library paths.

### Background / avatar

- `POST /api/profiles/{id}/background` and `POST /api/profiles/{id}/avatar`
  accept `multipart/form-data` field `file` (also `background`/`avatar` as
  aliases). Background <= 5 MiB; avatar <= 1 MiB. Only JPEG/PNG/WebP by magic
  bytes and real image decode. Bad size/type/magic is `400` with a clear
  `details.rule`; path traversal is impossible because paths are generated under
  `<data_dir>/profiles/<id>/`. On success the profile data is updated
  (`theme.background` image/asset or `theme.avatar="avatar"`) and the profile
  view (with authenticated asset URL) is returned.
- `GET /api/profiles/{id}/background` and `GET /api/profiles/{id}/avatar` require
  a session; unknown/missing assets are `404 profile_asset_not_found`. Files are
  confined under `data_dir` and symlink-checked. No profile asset is ever served
  publicly.
- Background uploads are contrast-checked against the image's average decoded
  colour; failing images are rejected and not attached. `system` mode with a
  custom `solid`/`image` background is rejected because it cannot guarantee both
  text modes; use a registry background for `system`.

### Registry

`GET /api/home/registry` and `GET /api/profiles/registry` (session required)
return the read-only registry:

```json
{
  "schema_version": 1,
  "components": [
    { "id": "kpi", "title": "关键指标", "kind": "kpi", "default_visible": true, "default_span": 3, "supports": [] }
  ],
  "backgrounds": { "gradients": [], "presets": [], "solid": true, "image": true },
  "limits": { "background_bytes": 5242880, "avatar_bytes": 1048576, "font_scale": [90, 120], "font_body_px": [12, 24], "font_small_px": [11, 18] },
  "system_actions": [ { "id": "scan", "label": "扫描", "url": "/runs" } ]
}
```

The 16 component ids and allowed settings are the server-owned list. Components
not in the registry cannot be referenced by a profile. The registry also lists
the allowed gradient/preset background ids, glass targets, section ids, view
sort/column keys, and system actions; the exact values are in
`PROFILE_SCHEMA.md`. No registry entry contains library data or a library path.

## Static SPA

`serve` serves `server.web_dir` (default `web/`) from disk at runtime; it is
not embedded at compile time. `/assets/...` is served from `web/assets/...`.
The **static shell is public**: `/`, `/login`, SPA deep links (`/library`,
`/track/{id}`, `/sources`, `/runs`, `/preferences`, `/notice`, etc.) and
`/assets/*` are served without a session, because the SPA must be able to
render its login screen. These routes fall back to `web/index.html` when the
requested file does not exist. The SPA fallback explicitly excludes `/api/` and
`/assets/`; unknown API paths are JSON 404s and unknown assets are 404s. All
library data is still read exclusively from authenticated `/api/*` endpoints;
the static shell exposes no media, no library path, no rule text, and no
tokens. No library media is served statically.

The HTML shell (`/`, `/index.html`, and SPA deep-link fallback) is **dynamic
per session and per presentation cookie**. It is sent with
`Cache-Control: no-store, max-age=0`, `Pragma: no-cache`, `Vary: Cookie`, and no
`Last-Modified` or `ETag`; conditional requests (`If-Modified-Since` /
`If-None-Match`) are ignored and always return `200` with a freshly injected
profile, never `304`. Static `/assets/*` responses keep their normal static
caching and conditional behavior. This prevents a hard refresh after activating
another profile from reusing an old `html[data-profile-id]`.

### Theme injection contract (M4)

For `GET /` (and `/index.html`/SPA deep links whose shell is `index.html`), the
server may inject a small, strictly validated presentation bootstrap into
`<head>`:

```html
<style id="lyra-theme-vars" nonce="<per-response-nonce>">
:root { --lyra-theme-primary: #002FA7; --lyra-theme-accent: #4B78F5; /* fixed names only */ }
</style>
<script id="lyra-boot-profile" type="application/json" nonce="<per-response-nonce>">
{"profile_id":1,"schema_version":1,"theme":{ /* the validated theme block */ }}
</script>
```

The opening `<html>` tag additionally carries only server-validated values:
`data-theme` (`light`/`dark`; for `system` the resolved initial value),
`data-theme-mode` (`light`/`dark`/`system`), `data-density`, `data-radius`,
`data-profile-id`, `data-bigscreen` (`true` for the bigscreen preset),
`data-bg-kind`, `data-bg-mode`, and `data-glass-targets` (space-separated
validated targets). The boot JSON is `json.Marshal`-escaped (Go's HTML escaping
turns `<`, `>`, `&` into `\u003c`, `\u003e`, `\u0026`; `</script>` cannot
occur). No profile string is inserted as HTML/CSS raw text: CSS values come only
from validated colours/numbers/enums or the server background registry. This is
the stable early-paint contract; the full profile is fetched from `/api/*`
after load.

Injection selection: unauthenticated shell requests use the default profile;
authenticated requests with a valid `lyra_profile` cookie use that profile;
without a valid cookie they use the default. The static shell remains public and
contains no library data. The page response sets a CSP nonce and header (one
nonce per response):

```text
Content-Security-Policy: default-src 'self'; base-uri 'self'; object-src 'none';
frame-ancestors 'none'; img-src 'self' data: blob:; font-src 'self';
connect-src 'self'; script-src 'self' 'nonce-<nonce>'; style-src 'self'
'nonce-<nonce>'; style-src-attr 'unsafe-inline'; form-action 'self'
```

The injected boot script is non-executable JSON; the nonce is required by the
policy. CSS variables exposed for the SPA are:
`--lyra-theme-primary`, `--lyra-theme-accent`, `--lyra-theme-ink`,
`--lyra-theme-muted`, `--lyra-theme-background`, `--lyra-theme-font-scale`,
`--lyra-theme-font-body-px`, `--lyra-theme-font-small-px`,
`--lyra-theme-line-height`, `--lyra-theme-radius-card`,
`--lyra-theme-radius-dialog`, `--lyra-theme-radius-pill`,
`--lyra-theme-glass-strength`. Server-provided background CSS is generated from
validated colours/registry only. `prefers-reduced-motion` is handled by the
frontend; it is not a profile field. Inline SVG/style attributes already present
in the SPA are allowed by `style-src-attr`; inline `<script>` elements are not.
