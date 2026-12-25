package catalog

// schemaVersion is bumped whenever the DDL changes. Migration is deliberately
// forward-only: the library is the source of truth and rebuilding the catalog
// (a full scan) is always possible, while silently discarding user history is
// not. Each migration runs in its own transaction.
const schemaVersion = 4

var migrations = []string{
	// v1: the v2.4 section 8.1 schema plus small, additive bookkeeping columns
	// that M1 needs (state_reason for no_match/needs_review reasons).
	`
CREATE TABLE IF NOT EXISTS roots (
  id INTEGER PRIMARY KEY,
  path TEXT NOT NULL UNIQUE,
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS albums (
  id INTEGER PRIMARY KEY,
  album_key TEXT NOT NULL UNIQUE,
  album TEXT NOT NULL DEFAULT '',
  album_artist TEXT NOT NULL DEFAULT '',
  dir TEXT NOT NULL DEFAULT '',
  track_count INTEGER NOT NULL DEFAULT 0,
  cover_state TEXT NOT NULL DEFAULT 'missing',
  updated_ns INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tracks (
  id INTEGER PRIMARY KEY,
  root_id INTEGER NOT NULL REFERENCES roots(id) ON DELETE CASCADE,
  rel_path TEXT NOT NULL,
  inode INTEGER NOT NULL DEFAULT 0,
  size INTEGER NOT NULL DEFAULT 0,
  mtime_ns INTEGER NOT NULL DEFAULT 0,
  format TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0,
  file_sig TEXT NOT NULL DEFAULT '',
  album_id INTEGER REFERENCES albums(id) ON DELETE SET NULL,
  cover_state TEXT NOT NULL DEFAULT 'missing',
  lyrics_state TEXT NOT NULL DEFAULT 'missing',
  cover_embedded INTEGER NOT NULL DEFAULT 0,
  cover_external INTEGER NOT NULL DEFAULT 0,
  lyrics_embedded INTEGER NOT NULL DEFAULT 0,
  lyrics_external INTEGER NOT NULL DEFAULT 0,
  lyrics_plain INTEGER NOT NULL DEFAULT 0,
  state TEXT NOT NULL DEFAULT 'new',
  state_reason TEXT NOT NULL DEFAULT '',
  first_seen_ns INTEGER NOT NULL,
  last_seen_ns INTEGER NOT NULL,
  UNIQUE(root_id, rel_path)
);
CREATE INDEX IF NOT EXISTS idx_tracks_state ON tracks(state);
CREATE INDEX IF NOT EXISTS idx_tracks_album ON tracks(album_id);
CREATE INDEX IF NOT EXISTS idx_tracks_relpath ON tracks(rel_path);
CREATE TABLE IF NOT EXISTS track_tags (
  id INTEGER PRIMARY KEY,
  track_id INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
  field TEXT NOT NULL,
  value TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT 'embedded',
  updated_ns INTEGER NOT NULL,
  UNIQUE(track_id, field, value, source)
);
CREATE INDEX IF NOT EXISTS idx_track_tags_field ON track_tags(track_id, field);
CREATE TABLE IF NOT EXISTS provider_ids (
  track_id INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  entity TEXT NOT NULL,
  provider_id TEXT NOT NULL,
  matched_ns INTEGER NOT NULL,
  rule_sha TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(track_id, provider, entity)
);
CREATE TABLE IF NOT EXISTS jobs (
  id INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'queued',
  payload_json TEXT NOT NULL DEFAULT '{}',
  priority INTEGER NOT NULL DEFAULT 0,
  requested_by TEXT NOT NULL DEFAULT '',
  attempts INTEGER NOT NULL DEFAULT 0,
  next_run_ns INTEGER NOT NULL DEFAULT 0,
  lease_until_ns INTEGER NOT NULL DEFAULT 0,
  last_error TEXT NOT NULL DEFAULT '',
  result_json TEXT NOT NULL DEFAULT '{}',
  created_ns INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_state ON jobs(state, priority DESC, created_ns);
CREATE TABLE IF NOT EXISTS candidates (
  id INTEGER PRIMARY KEY,
  track_id INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
  kind TEXT NOT NULL DEFAULT 'tags',
  provider TEXT NOT NULL,
  provider_id TEXT NOT NULL,
  score REAL NOT NULL DEFAULT 0,
  detail_json TEXT NOT NULL DEFAULT '{}',
  provider_url TEXT NOT NULL DEFAULT '',
  rule_sha TEXT NOT NULL DEFAULT '',
  rejected INTEGER NOT NULL DEFAULT 0,
  reject_reason TEXT NOT NULL DEFAULT '',
  created_ns INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_candidates_track ON candidates(track_id, created_ns);
CREATE TABLE IF NOT EXISTS decisions (
  id INTEGER PRIMARY KEY,
  track_id INTEGER REFERENCES tracks(id) ON DELETE SET NULL,
  action TEXT NOT NULL,
  field TEXT NOT NULL DEFAULT '',
  old_value TEXT NOT NULL DEFAULT '',
  new_value TEXT NOT NULL DEFAULT '',
  provider TEXT NOT NULL DEFAULT '',
  candidate_id INTEGER,
  rule_sha TEXT NOT NULL DEFAULT '',
  applied_ns INTEGER NOT NULL,
  verify_state TEXT NOT NULL DEFAULT '',
  verify_detail TEXT NOT NULL DEFAULT '',
  backup_ref TEXT NOT NULL DEFAULT '',
  undo_state TEXT NOT NULL DEFAULT '',
  run_id INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_decisions_track ON decisions(track_id, applied_ns DESC);
CREATE TABLE IF NOT EXISTS write_intents (
  id INTEGER PRIMARY KEY,
  track_id INTEGER REFERENCES tracks(id) ON DELETE SET NULL,
  target_path TEXT NOT NULL,
  kind TEXT NOT NULL,
  job_id INTEGER NOT NULL DEFAULT 0,
  decision_id INTEGER NOT NULL DEFAULT 0,
  backup_path TEXT NOT NULL DEFAULT '',
  original_absent INTEGER NOT NULL DEFAULT 0,
  audio_hash_before TEXT NOT NULL DEFAULT '',
  audio_hash_after TEXT NOT NULL DEFAULT '',
  old_sha256 TEXT NOT NULL DEFAULT '',
  new_sha256 TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL DEFAULT 'prepared',
  created_ns INTEGER NOT NULL,
  updated_ns INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_intents_state ON write_intents(state);
CREATE TABLE IF NOT EXISTS assets (
  id INTEGER PRIMARY KEY,
  track_id INTEGER REFERENCES tracks(id) ON DELETE SET NULL,
  kind TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT '',
  path TEXT NOT NULL DEFAULT '',
  sha256 TEXT NOT NULL DEFAULT '',
  bytes INTEGER NOT NULL DEFAULT 0,
  fetched_ns INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS provider_cache (
  url_key TEXT PRIMARY KEY,
  provider TEXT NOT NULL,
  etag TEXT NOT NULL DEFAULT '',
  body_path TEXT NOT NULL DEFAULT '',
  fetched_ns INTEGER NOT NULL,
  expires_ns INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS provider_health (
  provider TEXT PRIMARY KEY,
  enabled INTEGER NOT NULL DEFAULT 0,
  rule_sha TEXT NOT NULL DEFAULT '',
  rule_path TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT '',
  last_run_ns INTEGER NOT NULL DEFAULT 0,
  last_ok_ns INTEGER NOT NULL DEFAULT 0,
  last_error TEXT NOT NULL DEFAULT '',
  consecutive_failures INTEGER NOT NULL DEFAULT 0,
  breaker_until_ns INTEGER NOT NULL DEFAULT 0,
  requests INTEGER NOT NULL DEFAULT 0,
  errors INTEGER NOT NULL DEFAULT 0,
  schema_errors INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS runs (
  id INTEGER PRIMARY KEY,
  started_ns INTEGER NOT NULL,
  finished_ns INTEGER NOT NULL DEFAULT 0,
  trigger TEXT NOT NULL DEFAULT '',
  dry_run INTEGER NOT NULL DEFAULT 0,
  budget INTEGER NOT NULL DEFAULT 0,
  requests INTEGER NOT NULL DEFAULT 0,
  written INTEGER NOT NULL DEFAULT 0,
  verified INTEGER NOT NULL DEFAULT 0,
  verify_failed INTEGER NOT NULL DEFAULT 0,
  rolled_back INTEGER NOT NULL DEFAULT 0,
  restore_failed INTEGER NOT NULL DEFAULT 0,
  errors INTEGER NOT NULL DEFAULT 0,
  exit_state TEXT NOT NULL DEFAULT '',
  detail TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS run_providers (
  run_id INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  rule_sha TEXT NOT NULL DEFAULT '',
  requests INTEGER NOT NULL DEFAULT 0,
  errors INTEGER NOT NULL DEFAULT 0,
  schema_errors INTEGER NOT NULL DEFAULT 0,
  last_error TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(run_id, provider)
);
CREATE TABLE IF NOT EXISTS stats_daily (
  day TEXT PRIMARY KEY,
  payload_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS notice_ack (
  id INTEGER PRIMARY KEY CHECK(id = 1),
  version TEXT NOT NULL,
  accepted_ns INTEGER NOT NULL,
  accepted_via TEXT NOT NULL,
  remote TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS profiles (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  data_json TEXT NOT NULL DEFAULT '{}',
  is_default INTEGER NOT NULL DEFAULT 0,
  created_ns INTEGER NOT NULL,
  updated_ns INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS profile_assets (
  id INTEGER PRIMARY KEY,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  path TEXT NOT NULL,
  sha256 TEXT NOT NULL,
  bytes INTEGER NOT NULL,
  uploaded_ns INTEGER NOT NULL
);
`,
	`ALTER TABLE decisions ADD COLUMN old_source TEXT NOT NULL DEFAULT '';`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_profiles_one_default ON profiles(is_default) WHERE is_default=1;
CREATE UNIQUE INDEX IF NOT EXISTS idx_profile_assets_kind ON profile_assets(profile_id,kind);`,
	`ALTER TABLE tracks ADD COLUMN auto_suppressed INTEGER NOT NULL DEFAULT 0;`,
}
