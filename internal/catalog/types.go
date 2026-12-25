package catalog

type Root struct {
	ID      int64  `json:"id"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
}

type Track struct {
	ID             int64  `json:"id"`
	RootID         int64  `json:"root_id"`
	Root           string `json:"root,omitempty"`
	RelPath        string `json:"rel_path"`
	Inode          int64  `json:"inode"`
	Size           int64  `json:"size"`
	MtimeNS        int64  `json:"mtime_ns"`
	Format         string `json:"format"`
	DurationMS     int64  `json:"duration_ms"`
	FileSig        string `json:"file_sig"`
	AlbumID        int64  `json:"album_id"`
	CoverState     string `json:"cover_state"`
	LyricsState    string `json:"lyrics_state"`
	CoverEmbedded  bool   `json:"cover_embedded"`
	CoverExternal  bool   `json:"cover_external"`
	LyricsEmbedded bool   `json:"lyrics_embedded"`
	LyricsExternal bool   `json:"lyrics_external"`
	LyricsPlain    bool   `json:"lyrics_plain"`
	State          string `json:"state"`
	StateReason    string `json:"state_reason"`
	AutoSuppressed bool   `json:"auto_suppressed"`
	FirstSeenNS    int64  `json:"first_seen_ns"`
	LastSeenNS     int64  `json:"last_seen_ns"`
}

// ScannedTrack is the scanner's read-only observation handed to the catalog.
type ScannedTrack struct {
	RootID         int64
	RelPath        string
	Inode          int64
	Size           int64
	MtimeNS        int64
	Format         string
	DurationMS     int64
	FileSig        string
	AlbumKey       string
	Album          string
	AlbumArtist    string
	AlbumDir       string
	CoverState     string
	LyricsState    string
	CoverEmbedded  bool
	CoverExternal  bool
	LyricsEmbedded bool
	LyricsExternal bool
	LyricsPlain    bool
	Tags           []Tag
}

type Tag struct {
	Field     string `json:"field"`
	Value     string `json:"value"`
	Source    string `json:"source"`
	UpdatedNS int64  `json:"updated_ns"`
}

type Candidate struct {
	ID           int64   `json:"id"`
	TrackID      int64   `json:"track_id"`
	Kind         string  `json:"kind"`
	Provider     string  `json:"provider"`
	ProviderID   string  `json:"provider_id"`
	Score        float64 `json:"score"`
	DetailJSON   string  `json:"detail_json"`
	ProviderURL  string  `json:"provider_url"`
	RuleSHA      string  `json:"rule_sha"`
	Rejected     bool    `json:"rejected"`
	RejectReason string  `json:"reject_reason"`
	CreatedNS    int64   `json:"created_ns"`
}

type Decision struct {
	ID           int64  `json:"id"`
	TrackID      int64  `json:"track_id"`
	Action       string `json:"action"`
	Field        string `json:"field"`
	OldValue     string `json:"old_value"`
	NewValue     string `json:"new_value"`
	OldSource    string `json:"old_source"`
	Provider     string `json:"provider"`
	CandidateID  int64  `json:"candidate_id"`
	RuleSHA      string `json:"rule_sha"`
	AppliedNS    int64  `json:"applied_ns"`
	VerifyState  string `json:"verify_state"`
	VerifyDetail string `json:"verify_detail"`
	BackupRef    string `json:"backup_ref"`
	UndoState    string `json:"undo_state"`
	RunID        int64  `json:"run_id"`
}

type Job struct {
	ID           int64  `json:"id"`
	Kind         string `json:"kind"`
	State        string `json:"state"`
	PayloadJSON  string `json:"payload_json"`
	Priority     int64  `json:"priority"`
	RequestedBy  string `json:"requested_by"`
	Attempts     int64  `json:"attempts"`
	NextRunNS    int64  `json:"next_run_ns"`
	LeaseUntilNS int64  `json:"lease_until_ns"`
	LastError    string `json:"last_error"`
	ResultJSON   string `json:"result_json"`
	CreatedNS    int64  `json:"created_ns"`
}

type Run struct {
	ID            int64  `json:"id"`
	StartedNS     int64  `json:"started_ns"`
	FinishedNS    int64  `json:"finished_ns"`
	Trigger       string `json:"trigger"`
	DryRun        bool   `json:"dry_run"`
	Budget        int64  `json:"budget"`
	Requests      int64  `json:"requests"`
	Written       int64  `json:"written"`
	Verified      int64  `json:"verified"`
	VerifyFailed  int64  `json:"verify_failed"`
	RolledBack    int64  `json:"rolled_back"`
	RestoreFailed int64  `json:"restore_failed"`
	Errors        int64  `json:"errors"`
	ExitState     string `json:"exit_state"`
	Detail        string `json:"detail"`
}

type ProviderHealth struct {
	Provider            string `json:"provider"`
	Enabled             bool   `json:"enabled"`
	RuleSHA             string `json:"rule_sha"`
	RulePath            string `json:"rule_path"`
	Status              string `json:"status"`
	LastRunNS           int64  `json:"last_run_ns"`
	LastOKNS            int64  `json:"last_ok_ns"`
	LastError           string `json:"last_error"`
	ConsecutiveFailures int64  `json:"consecutive_failures"`
	BreakerUntilNS      int64  `json:"breaker_until_ns"`
	Requests            int64  `json:"requests"`
	Errors              int64  `json:"errors"`
	SchemaErrors        int64  `json:"schema_errors"`
}

type Intent struct {
	ID              int64
	TrackID         int64
	TargetPath      string
	Kind            string
	JobID           int64
	DecisionID      int64
	BackupPath      string
	OriginalAbsent  bool
	AudioHashBefore string
	AudioHashAfter  string
	OldSHA256       string
	NewSHA256       string
	State           string
	CreatedNS       int64
	UpdatedNS       int64
}

type RunProvider struct {
	RunID        int64
	Provider     string
	RuleSHA      string
	Requests     int64
	Errors       int64
	SchemaErrors int64
	LastError    string
}

type Coverage struct {
	Have    int64   `json:"have"`
	Total   int64   `json:"total"`
	Percent float64 `json:"percent"`
}

type CoverStats struct {
	TracksHave     int64   `json:"tracks_have"`
	TracksTotal    int64   `json:"tracks_total"`
	TracksPercent  float64 `json:"tracks_percent"`
	AlbumsHave     int64   `json:"albums_have"`
	AlbumsTotal    int64   `json:"albums_total"`
	AlbumsPercent  float64 `json:"albums_percent"`
	EmbeddedTracks int64   `json:"embedded_tracks"`
	ExternalTracks int64   `json:"external_tracks"`
}

type LyricsStats struct {
	Have      int64   `json:"have"`
	Total     int64   `json:"total"`
	Percent   float64 `json:"percent"`
	Embedded  int64   `json:"embedded"`
	External  int64   `json:"external"`
	PlainOnly int64   `json:"plain_only"`
}

type VerificationStats struct {
	Verified      int64 `json:"verified"`
	RolledBack    int64 `json:"rolled_back"`
	RestoreFailed int64 `json:"restore_failed"`
}

type WriteCounts struct {
	Written      int64 `json:"written"`
	Failed       int64 `json:"failed"`
	VerifyFailed int64 `json:"verify_failed"`
}

type WritesStats struct {
	Today     WriteCounts `json:"today"`
	Last7Days WriteCounts `json:"last_7_days"`
}

type WorkerStats struct {
	Available   bool   `json:"available"`
	Running     bool   `json:"running"`
	RunningJobs int64  `json:"running_jobs"`
	LastError   string `json:"last_error"`
	LastRunNS   int64  `json:"last_run_ns"`
}

type SourceSummary struct {
	Enabled    int64            `json:"enabled"`
	Total      int64            `json:"total"`
	RuleErrors int64            `json:"rule_error"`
	Items      []ProviderHealth `json:"items"`
}

type StatDaily struct {
	Day  string         `json:"day"`
	Data map[string]any `json:"data"`
}

type Stats struct {
	Version      string              `json:"-"`
	GeneratedNS  int64               `json:"generated_ns"`
	Scanned      bool                `json:"scanned"`
	TrackCount   int64               `json:"track_count"`
	AlbumCount   int64               `json:"album_count"`
	TagCoverage  map[string]Coverage `json:"tag_coverage"`
	Cover        CoverStats          `json:"cover"`
	Lyrics       LyricsStats         `json:"lyrics"`
	States       map[string]int64    `json:"states"`
	Verification VerificationStats   `json:"verification"`
	Writes       WritesStats         `json:"writes"`
	Jobs         map[string]int64    `json:"jobs"`
	Worker       WorkerStats         `json:"worker"`
	Sources      SourceSummary       `json:"sources"`
	RecentRuns   []Run               `json:"recent_runs"`
	HasTrends    bool                `json:"has_trends"`
	StatsDaily   []StatDaily         `json:"stats_daily"`
}

// Profile is a presentation-only preference document. It is never consulted
// for authentication, authorization, write policy, roots, or source rules.
type Profile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	DataJSON  string `json:"-"`
	IsDefault bool   `json:"is_default"`
	CreatedNS int64  `json:"created_ns"`
	UpdatedNS int64  `json:"updated_ns"`
}

type ProfileAsset struct {
	ID         int64  `json:"id"`
	ProfileID  int64  `json:"profile_id"`
	Kind       string `json:"kind"`
	Path       string `json:"-"`
	SHA256     string `json:"sha256"`
	Bytes      int64  `json:"bytes"`
	UploadedNS int64  `json:"uploaded_ns"`
}

type CoverDirCount struct {
	RootID int64  `json:"root_id"`
	Dir    string `json:"dir"`
	Count  int64  `json:"count"`
}
