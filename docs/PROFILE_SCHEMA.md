# NOMESS profile data schema (M4, schema_version = 1)

A profile stores **presentation preferences only**. It never stores or changes
auth/session/token state, write policy, source rules, library roots, track data,
or permissions. Unknown fields are rejected at every level. JSON types are
strict (a string is not accepted for a number or boolean).

```json
{
  "schema_version": 1,
  "theme": {
    "preset": "default",
    "mode": "light",
    "primary": "#002FA7",
    "accent": "#4B78F5",
    "background": { "type": "preset", "value": "ikb", "asset": "" },
    "glass": { "strength": 0.55, "targets": ["topbar", "summary", "kpi", "overlays"] },
    "density": "comfortable",
    "font_scale": 100,
    "font_body_px": 14,
    "font_small_px": 12,
    "line_height": 1.5,
    "radius": "card",
    "display_name": "",
    "avatar": ""
  },
  "home": {
    "mode": "design",
    "components": [
      { "id": "kpi", "visible": true, "span": 3, "title": "", "time_range": 0, "top_n": 0, "source": "", "view_id": "" }
    ],
    "refresh_seconds": 0
  },
  "views": [
    {
      "id": "all", "name": "全部曲目", "root": 0, "dir": "",
      "filter": "all", "q": "", "sort": "rel_path", "order": "asc",
      "page_size": 100,
      "columns": ["title", "artist", "album", "duration", "cover", "lyrics", "state"],
      "layout": "list", "cover_size": "sm", "density": "comfortable", "pinned": true
    }
  ],
  "library": { "default_view_id": "all", "remember_last": true },
  "track": {
    "collapsed": [],
    "order": ["tags", "cover", "lyrics", "tag_candidates", "cover_candidates", "lyrics_candidates", "history", "files"],
    "advanced": false,
    "cover_size": "md",
    "lyrics_size": "md",
    "editor_width": "normal"
  }
}
```

The six top-level blocks are fixed: `schema_version`, `theme`, `home`, `views`,
`library`, `track`. `schema_version` must be exactly `1`.

## theme

| field | rule |
|---|---|
| `preset` | `default`, `dark`, `system`, `compact`, `bigscreen`, `custom` |
| `mode` | `light`, `dark`, `system` |
| `primary`, `accent` | `#RGB` or `#RRGGBB`; no named colours, `rgb()`, CSS, or variables |
| `background.type` | `solid`, `gradient`, `preset`, `image` |
| `background.value` | solid: `#RGB`/`#RRGGBB`; gradient: gradient id from the registry; preset: preset id; image: `""` |
| `background.asset` | `"background"` only for `image`, otherwise `""` |
| `glass.strength` | number 0..1 |
| `glass.targets` | unique subset of `topbar`, `summary`, `kpi`, `overlays` |
| `density` | `comfortable`, `compact` |
| `font_scale` | integer 90..120 (percent) |
| `font_body_px` | integer 12..24 |
| `font_small_px` | integer 11..18 and `<= font_body_px` |
| `line_height` | number 1.2..2.0 |
| `radius` | `card` (24px), `dialog` (28px), `pill` (999px) |
| `display_name` | string, <= 80 chars, no control characters |
| `avatar` | `""` or `"avatar"`; the latter requires the uploaded avatar asset |

Colours are validated for contrast. The server owns the text colours:

- light mode: body `#0A1230`, small/body-secondary `#56627C`;
- dark mode: body `#F1F4FF`, small/body-secondary `#AFBBD8`.

Body **and** small text must reach **>= 4.5:1** (WCAG relative luminance) against
the effective background. For `solid`, the chosen colour is checked. For
`gradient`/`preset` registry ids, every stop is checked; `system` uses the
registry's light variant with light text and dark variant with dark text. For
`image`, the image's average decoded colour is checked; `system` mode with
`image` (or `solid`) is rejected because one fixed colour cannot be both a
guaranteed light and dark text background. The error is `400 invalid_profile`
with `details.rule` and `details.field` (for example `contrast`,
`theme.background.value`, actual and required ratios). Uploaded images are
therefore also rejected at upload time when their average colour fails contrast.

`font_*` values below the minimums are rejected with
`details.rule = "font_size_min"`. `font_scale` outside 90..120 is
`font_scale_range`. No raw CSS/JS/SQL/HTML can be stored in any string field.

## home

`mode` is `design` (default; fixed design-mock dashboard with real stats) or
`components` (the 16-component custom layout). Missing `mode` defaults to
`design`, so older profile data keeps working; the component list and
`refresh_seconds` are still validated and retained in both modes. In `design`
mode the UI requests the legacy full `/api/stats` response; in `components` mode
only visible component payloads are requested.

`refresh_seconds` is `0`, `30`, or `60` (big-screen polling; 0 = no polling).
Components are ordered by array order. Each entry has exactly:

`id` (registry id), `visible` (bool), `span` (1..3), `title` (<= 80 chars),
`time_range` (`0`, `7`, `30`, `90`), `top_n` (`0..20`, 0 = default),
`source` (`""` or provider-id-shaped `[a-z0-9_-]{1,64}`), `view_id` (`""` or a
saved view id). Duplicate component ids are rejected. Missing registry components
are appended with their defaults, so API responses always contain all 16 ids.
`view_id` must reference a view in `views`.

The 16 registered ids are fixed by the server registry:
`kpi`, `tag_coverage`, `cover`, `lyrics`, `trend`, `sources`, `verification`,
`writes`, `recent_runs`, `review`, `actions`, `missing_cover_dirs`,
`disk_cache`, `saved_view_counts`, `quick_actions`, `system_status`.
No profile may invent a component id.

`actions` renders the system actions from the registry. `quick_actions` renders
views with `pinned:true`. There is no free-form action name.

## views

Exactly the shape shown above; max 50 views. `id` matches
`[a-z0-9][a-z0-9_-]{0,39}` and is unique. `name` is 1..80 chars. `root` is a
configured root id, `0` = all. `dir` is relative, no leading `/`, no `..`.
`filter` is one of `all`, `missing_cover`, `missing_lyrics`, `missing_title`,
`missing_artist`, `missing_album`, `missing_year`, `missing_genre`,
`needs_review`, `no_match`, `error`. `q` is <= 200 chars.

`sort` is one of `rel_path`, `title`, `artist`, `album`, `year`, `mtime`,
`size`, `duration_ms`, `format`, `state`; `order` is `asc` or `desc`.
`page_size` is 10..200. `layout` is `list`/`grid`. `cover_size` is
`sm`/`md`/`lg`. `density` is `comfortable`/`compact`. `columns` is a unique
subset of `title`, `artist`, `album`, `year`, `format`, `duration`, `size`,
`mtime`, `cover`, `lyrics`, `state`, `rel_path`. `pinned` is bool.

`library.default_view_id` is `""` or a view id. `library.remember_last` is bool.
`track.collapsed` and `track.order` contain unique system section ids from
`tags`, `cover`, `lyrics`, `tag_candidates`, `cover_candidates`, `lyrics_candidates`, `history`, `files` (the legacy `candidates` id is accepted for migration); missing sections
are appended in default order. `track.advanced` is bool; `cover_size` and
`lyrics_size` are `sm`/`md`/`lg`; `editor_width` is `normal`/`wide`.

## Assets and export

Background upload: <= 5 MiB; avatar: <= 1 MiB. Only JPEG, PNG, or WebP, checked
by magic bytes and a real image decode/config. Files live under
`<data_dir>/profiles/<profile_id>/` with generated names; a path never comes
from a request. `profile_assets.path` is relative to `data_dir` and is confined
and symlink-checked on read. Asset responses require an authenticated session
and set `Content-Type` and `X-Content-Type-Options: nosniff`.

`POST /api/profiles/{id}/background` stores the image and sets
`theme.background = {"type":"image","value":"","asset":"background"}`.
`POST /api/profiles/{id}/avatar` stores the image and sets `theme.avatar =
"avatar"`. Both return the updated profile with an authenticated asset URL.

Export yields only `schema_version`, `name`, `data`, and `assets_omitted:true`.
Uploaded binaries are **not** exported: an image background becomes the
`preset`/`ikb` default and `theme.avatar` becomes `""`. Import validates the
same strict schema and creates a new non-default profile. An import with missing
assets cannot reference them.

## Assertions

- Profiles do not change auth, CSRF, write policy, source rules, roots, jobs, or
  any library data.
- `GET /api/session` does not include a full profile.
- Unknown fields and invalid enum/type/reference values are `400` with a
  machine-readable `error` and `details`.
