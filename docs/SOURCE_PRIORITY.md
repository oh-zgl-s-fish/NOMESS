# Source priority and independent tags/cover/lyrics chains

These are **presentation/search preferences only**: they do not change login,
CSRF, notice, write policy, matching thresholds, library roots, or profile
permissions.

## Effective truth

1. `<server.data_dir>/source_priority.json` (mode 0600, atomic replace) wins
   when it exists and validates.
2. Otherwise `config.toml [source_priority]` is the initial value/fallback.
3. `routing` is part of the override. `cjk_first` is read from config and is
   read-only in the API.
4. The worker loads this file at the start of **each scrape job**. A save takes
   effect on the next worker run/job; an already-running job keeps the order it
   loaded. `serve` writes only the file; it never scrapes.
5. A corrupt/unreadable override falls back to config and is reported in
   `warnings`; the next PUT can repair it.
6. Unknown/not-installed source ids in a chain are skipped with a warning.
   Installed but unlisted capable sources are appended to the chain in
   `available` order, never dropped. A source installed later is appended on
   the next read.
7. `available` includes all installed rule files, including disabled and
   invalid (`status=rule_error`) ones, plus the optional AcoustID entry. Only
   `selectable` entries with the chain capability appear in effective chains.
   Disabled entries can stay in a chain; the worker skips them.

## API

All routes require a session. `PUT` additionally requires `X-CSRF-Token`.

### `GET /api/source-priority`

```json
{
  "schema_version": 1,
  "routing": "cjk_first",
  "tags": ["musicbrainz","netease","qq","kugou","migu"],
  "cover": ["coverartarchive","netease","qq","kugou","migu"],
  "lyrics": ["lrclib","netease","qq","kugou","migu"],
  "cjk_first": ["netease","qq","kugou","migu"],
  "available": [
    {"id":"musicbrainz","name":"MusicBrainz","enabled":true,"capabilities":["tags"],"status":"ok","implemented":true,"selectable":true,"configured":true,"rule_sha":"…"},
    {"id":"coverartarchive","name":"Cover Art Archive","enabled":true,"capabilities":["cover"],"status":"ok","implemented":true,"selectable":true,"configured":true,"rule_sha":"…"},
    {"id":"lrclib","name":"LRCLIB","enabled":true,"capabilities":["lyrics"],"status":"ok","implemented":true,"selectable":true,"configured":true,"rule_sha":"…"},
    {"id":"acoustid","name":"AcoustID","enabled":false,"capabilities":["tags"],"status":"disabled","implemented":true,"selectable":false,"configured":false}
  ],
  "source": "config",
  "saved_ns": 0,
  "warnings": []
}
```

- `source` is `override` or `config`.
- `status` for rules is `ok`, `disabled`, or `rule_error`; AcoustID is
  `disabled`, `ok`, `missing_api_key`, or `missing_fpcalc`. `rule_status` is
  the rule file's own quality marker (`draft`/`live`), not a live-verification
  claim; `GET /api/sources` remains the operational health.
- AcoustID is a config-gated **fingerprint pre-stage**, not a chain source:
  `selectable` is always false, and it never enters PUT. When enabled and
  configured, it fills only missing local title/artist evidence from
  `fpcalc → AcoustID → MusicBrainz metadata`; the normal tags chain still
  applies its gates and is the only writer. Without an API key or fpcalc it is
  reported as missing and makes no network call. `enabled` reflects
  `[acoustid] enabled`; `implemented` is true in this build.
- AcoustID lookups require a **user key for requests from 2027-01-01**.
  `[acoustid] user_key_file` is optional before then and surfaced as a warning
  when missing; the app key alone is enough on 2026-12-26.
- `available[].capabilities` uses `tags`, `cover`, `lyrics`. Rules can declare
  `capabilities`; older rules without the field are inferred. A rule with
  `search` is inferred cover-capable for legacy `cover_url` results; new
  tag-only rules must declare their capabilities.
- `cjk_first` is the configured set used only when `routing=cjk_first`.

### `PUT /api/source-priority`

```json
{"routing":"fixed","tags":["…"],"cover":["…"],"lyrics":["…"]}
```

- Strict JSON, unknown fields are 400. `cjk_first` is not accepted.
- `routing` must be `fixed` or `cjk_first`.
- Each chain must be duplicate-free; every id must exist in `available`,
  be selectable, and provide that chain's capability. Uninstalled/unknown,
  wrong-chain, duplicate, and AcoustID references are 400
  `invalid_source_priority`.
- Omitted installed-capable sources are appended and returned. The response is
  the same shape as GET with `source:"override"`.
- This is not a profile; it does not change auth, write policy, thresholds,
  roots, or profiles.

## Chain semantics

- **tags**: still decides whether an automatic write happens. The first
  confident, gate-passing tags candidate triggers the write. Tags for a field
  come from that candidate.
- **cover**: independent of the tags candidate. If the effective cover is
  missing, the cover chain searches, applies the same hard gates/score/margin,
  runs the source's optional `cover` section, then downloads/validates the
  image. The directory-mixed-album guard still applies. Existing embedded or
  sidecar cover is never overwritten.
- **lyrics**: independent of the tags candidate. If effective lyrics are
  missing and sidecars are enabled, the lyrics chain searches/matches, runs the
  source's `lyrics` section, and accepts only a timed LRC. Existing embedded,
  external, or plain lyrics count as present and are not rewritten.
- All chains share the run budget, per-source/global rate limits, cache,
  circuit breaker, blacklist, and matching thresholds. `routing=cjk_first`
  temporarily moves the configured `cjk_first` sources to the front of each
  chain (only ids actually in that chain); `fixed` follows the chain exactly.
  `--provider` restricts all chains to that provider.
- If tags are not confident, cover/lyrics are not auto-written.

## Source ledger

Automatic writes may mix sources. `writer.Request` now has independent
`Provider/CandidateID/RuleSHA` for tags plus
`CoverProvider/CoverCandidateID/CoverRuleSHA` and
`LyricsProvider/LyricsCandidateID/LyricsRuleSHA`. Decisions record:

- tag field decisions: tags provider/candidate/rule;
- `action=cover`: cover provider/candidate/rule;
- `action=lyrics`: lyrics provider/candidate/rule.

Candidates are stored with `kind=tags|cover|lyrics`. `provider_ids` records
`entity=track|cover|lyrics`. The public track history therefore shows the
actual source of each field, not the tags source for all fields.

## Rules and network details

- `musicbrainz` id: tags only (`capabilities: [tags]`), MusicBrainz recording
  search, Artist/Release/Year/Duration mapping, provider_id = recording MBID.
- `coverartarchive` id: cover only. Search resolves a release-group via
  MusicBrainz; the `cover` section emits the CAA
  `/release-group/{id}/front-500` URL. Image requests may redirect to
  `archive.org` or `*.archive.org`; those hosts are in the rule's
  `allowed_hosts` and every redirect hop is checked. `allowed_hosts` supports
  exact hosts and one leading `*.` suffix wildcard; a bare `*`, path, port, or
  scheme is rejected.
- `lrclib` id: lyrics only. `/api/search` candidates with seconds converted to
  ms by `sec_to_ms`; selected candidate uses `/api/get/{id}` and only
  `syncedLyrics` is accepted as timed LRC.
- `config [sources] user_agent` supplies the contact UA. Rule headers written
  as `{{ sources.user_agent }}` are substituted by the worker. MusicBrainz
  requires a meaningful User-Agent/contact.
- The demo rules live only in `/root/services/lyra-demo/rules`; they are not in
  Git. `rules check` and fixture tests use demo-local fixtures. Live network
  tests are reported separately; a 503/rate-limit is reported as a failure, not
  as “no result”.
- AcoustID configuration: `[acoustid] enabled=false, api_key_file,
  user_key_file, fpcalc_path, min_score`. The optional pre-stage is implemented
  and unit-tested with a fake fpcalc/HTTP doer, but not live-verified on this
  machine: there is no AcoustID app/user key and no fpcalc binary. It is
  disabled by default and never writes directly; it only fills missing local
  identity evidence before the normal tags chain. The lookup currently uses
  AcoustID's MusicBrainz-derived recording metadata, without a separate
  MusicBrainz-by-MBID HTTP call.

## Verification notes (2026-12-26, this host)

- `rules check` on the seven demo-local rules: **all valid**.
- Declared fixture tests: MusicBrainz search 1, Cover Art Archive search 1 +
  cover-section mapping (release-group URL), LRCLIB search 20 + timed lyrics:
  **all passed** using demo-local fixtures.
- Live `doctor --live --provider …` results:
  - LRCLIB: **passed** (real `/api/search`).
  - MusicBrainz: **failed** — the search endpoint returned HTTP 503
    `The MusicBrainz web server is currently busy` from this host.
  - Cover Art Archive: **failed** — its search delegates to the same
    MusicBrainz search (503); a direct CAA image probe reached the
    `coverartarchive.org → archive.org` redirect (host allowed) but the final
    `archive.org` TLS connection failed from this host.  The redirect-host
    whitelist is unit-tested, but the end-to-end image download is **not**
    live-verified here.
- The MusicBrainz/CAA fixtures are response-shape fixtures (not captured live);
  the LRCLIB fixtures are real API captures.  Live failures are reported as
  failures, not as "no result".
- AcoustID: optional pre-stage implemented with fpcalc and AcoustID lookup;
  unit-tested with fakes, **not live-verified** here because there is no
  AcoustID API key and no fpcalc binary. It is disabled by default. The lookup
  uses AcoustID's MusicBrainz-derived metadata, not a second MusicBrainz API
  call by MBID.
