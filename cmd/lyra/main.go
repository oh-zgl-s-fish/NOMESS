package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/httpapi"
	"lyra/internal/notice"
	"lyra/internal/rules"
	"lyra/internal/worker"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	cfgPath, explicit, rest, err := extractConfig(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	cmd := ""
	if len(rest) > 0 {
		cmd, rest = rest[0], rest[1:]
	}
	cfg, err := config.LoadAllowMissing(cfgPath, !explicit && cfgPath == config.DefaultConfigPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		return 2
	}
	ctx := context.Background()
	switch cmd {
	case "", "status":
		return cmdStatus(ctx, cfg, cfgPath)
	case "scan":
		return cmdScan(ctx, cfg, rest)
	case "scrape":
		return cmdScrape(ctx, cfg, rest)
	case "work":
		return cmdWork(ctx, cfg, rest)
	case "review":
		return cmdReview(ctx, cfg, rest)
	case "apply":
		return cmdApply(ctx, cfg, rest)
	case "undo":
		return cmdUndo(ctx, cfg, rest)
	case "rules":
		return cmdRules(ctx, cfg, rest)
	case "doctor":
		return cmdDoctor(ctx, cfg, rest)
	case "notice":
		return cmdNotice(ctx, cfg, rest)
	case "serve":
		return cmdServe(ctx, cfg, cfgPath, rest)
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		usage()
		return 2
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `NOMESS — Not Only a Metadata Extraction and Scrubbing Service
Usage (global --config PATH before or after the command):
Usage (global --config PATH before or after the command):
  nomess [status] | scan [--incremental] | scrape [--budget N] [--provider ID] [--track ID] [--jitter DUR]
  work [--once] | serve [--listen 127.0.0.1:61280]
  review [--state S] | apply ID [--fields a,b] | undo DECISION
  rules check [ID] | rules test ID [--fixture PATH] [--section S]
  doctor [--live] [--provider ID] | notice show | notice accept --yes
No arguments only prints status. Writes are executed by worker, never serve.`)
}

func extractConfig(args []string) (string, bool, []string, error) {
	path := os.Getenv("LYRA_CONFIG")
	explicit := path != ""
	if path == "" {
		path = config.DefaultConfigPath
	}
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--config" {
			if i+1 >= len(args) {
				return "", false, nil, errors.New("--config requires a path")
			}
			path, explicit = args[i+1], true
			i++
		} else if strings.HasPrefix(args[i], "--config=") {
			path, explicit = strings.TrimPrefix(args[i], "--config="), true
		} else {
			rest = append(rest, args[i])
		}
	}
	return path, explicit, rest, nil
}

func openStore(cfg config.Config) (*catalog.Store, error) { return catalog.Open(cfg.DBPath()) }

func workerAvailable() bool {
	exe, err := os.Executable()
	return err == nil && !strings.Contains(strings.ToLower(filepath.Base(exe)), ".test")
}

func cmdStatus(ctx context.Context, cfg config.Config, cfgPath string) int {
	fmt.Printf("NOMESS %s\n", config.Version)
	fmt.Printf("config: %s\n", cfgPath)
	if _, err := os.Stat(cfg.DBPath()); errors.Is(err, os.ErrNotExist) {
		fmt.Println("database: not initialized")
		fmt.Printf("library roots: %v\n", cfg.Library.Roots)
		fmt.Printf("worker: available=%v auto=%v\n", workerAvailable(), cfg.Server.AutoWorker)
		return 0
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	defer st.Close()
	stats, err := st.Stats(ctx, catalog.StatsOptions{WorkerAvailable: workerAvailable()})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	_, accepted, via, _, ack, _ := st.NoticeAck(ctx)
	fmt.Printf("database: %s\n", cfg.DBPath())
	fmt.Printf("tracks: %d  albums: %d  scanned: %v\n", stats.TrackCount, stats.AlbumCount, stats.Scanned)
	fmt.Printf("states: new=%d needs_review=%d no_match=%d error=%d matched_auto=%d\n",
		stats.States["new"], stats.States["needs_review"], stats.States["no_match"], stats.States["error"], stats.States["matched_auto"])
	fmt.Printf("notice_ack: %v", ack)
	if ack {
		fmt.Printf(" (via=%s at=%s)", via, time.Unix(0, accepted).Format(time.RFC3339))
	}
	fmt.Printf("\njobs: queued=%d running=%d failed=%d done=%d\n", stats.Jobs["queued"], stats.Jobs["running"], stats.Jobs["failed"], stats.Jobs["done"])
	fmt.Printf("worker: available=%v auto=%v\n", workerAvailable(), cfg.Server.AutoWorker)
	return 0
}

func cmdScan(ctx context.Context, cfg config.Config, args []string) int {
	inc := false
	for _, a := range args {
		if a == "--incremental" {
			inc = true
		} else {
			fmt.Fprintln(os.Stderr, "scan: unknown argument", a)
			return 2
		}
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	p, _ := json.Marshal(map[string]any{"incremental": inc})
	j, err := st.EnqueueJob(ctx, "scan", string(p), 0, "cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	fmt.Printf("queued scan job %d\n", j.ID)
	return runWorker(ctx, cfg, st, false)
}

func cmdScrape(ctx context.Context, cfg config.Config, args []string) int {
	budget, provider, trackID := cfg.Limits.RequestsPerRun, "", int64(0)
	var jitter time.Duration
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--budget":
			if i+1 >= len(args) {
				return 2
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				return 2
			}
			budget, i = n, i+1
		case args[i] == "--provider":
			if i+1 >= len(args) {
				return 2
			}
			provider, i = args[i+1], i+1
		case args[i] == "--track":
			if i+1 >= len(args) {
				return 2
			}
			n, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || n < 1 {
				return 2
			}
			trackID, i = n, i+1
		case args[i] == "--jitter":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "scrape: --jitter requires a duration")
				return 2
			}
			d, err := parseJitter(args[i+1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "scrape: --jitter:", err)
				return 2
			}
			jitter, i = d, i+1
		case strings.HasPrefix(args[i], "--jitter="):
			d, err := parseJitter(strings.TrimPrefix(args[i], "--jitter="))
			if err != nil {
				fmt.Fprintln(os.Stderr, "scrape: --jitter:", err)
				return 2
			}
			jitter = d
		default:
			fmt.Fprintln(os.Stderr, "scrape: unknown argument", args[i])
			return 2
		}
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	if _, _, _, _, ok, _ := st.NoticeAck(ctx); !ok {
		fmt.Fprintln(os.Stderr, "notice_required: run `nomess notice show` then `nomess notice accept --yes` (or confirm in the web UI)")
		return 5
	}
	if jitter > 0 {
		fmt.Fprintf(os.Stderr, "scrape: random jitter 0..%s\n", jitter)
		if err := waitJitter(ctx, jitter); err != nil {
			fmt.Fprintln(os.Stderr, "scrape: jitter canceled:", err)
			return 130
		}
	}
	p, _ := json.Marshal(map[string]any{"budget": budget, "provider": provider, "track_id": trackID})
	j, err := st.EnqueueJob(ctx, "scrape", string(p), 0, "cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	fmt.Printf("queued scrape job %d\n", j.ID)
	return runWorker(ctx, cfg, st, false)
}

func cmdWork(ctx context.Context, cfg config.Config, args []string) int {
	once := false
	for _, a := range args {
		if a == "--once" {
			once = true
		} else {
			fmt.Fprintln(os.Stderr, "work: unknown argument", a)
			return 2
		}
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	return runWorker(ctx, cfg, st, once)
}

func runWorker(ctx context.Context, cfg config.Config, st *catalog.Store, once bool) int {
	w := worker.New(cfg, st)
	sum, err := w.Run(ctx, once)
	if err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		if strings.Contains(err.Error(), "another nomess worker") {
			return 1
		}
		return 3
	}
	fmt.Printf("worker: jobs=%d ok=%d failed=%d recovered=%d\n", sum.Jobs, sum.Succeeded, sum.Failed, sum.Recovered)
	for _, w := range sum.Warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	if sum.NoticeRequired > 0 {
		fmt.Fprintln(os.Stderr, "notice_required")
		return 5
	}
	if sum.Failed == 0 {
		return 0
	}
	fmt.Fprintln(os.Stderr, "last_error:", sum.LastError)
	low := strings.ToLower(sum.LastError)
	if strings.Contains(low, "verify") || strings.Contains(low, "rolled_back") || strings.Contains(low, "restore") ||
		strings.Contains(low, "backup") || strings.Contains(low, "read_only") || strings.Contains(low, "nlink") {
		return 4
	}
	if sum.Succeeded == 0 {
		return 3
	}
	return 1
}

func cmdReview(ctx context.Context, cfg config.Config, args []string) int {
	state, limit := "needs_review", 50
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--state":
			if i+1 >= len(args) {
				return 2
			}
			state, i = args[i+1], i+1
		case "--limit":
			if i+1 >= len(args) {
				return 2
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 || n > 200 {
				return 2
			}
			limit, i = n, i+1
		default:
			return 2
		}
	}
	switch state {
	case "needs_review", "no_match", "error", "new", "queued", "matched_auto", "blacklisted":
	default:
		return 2
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	items, total, err := st.ListTracks(ctx, catalog.TrackFilter{Filter: state, Page: 1, PageSize: 200})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	if len(items) > limit {
		items = items[:limit]
	}
	fmt.Printf("%d tracks in %s (showing %d)\n", total, state, len(items))
	for _, it := range items {
		fmt.Printf("%-6d %-12s %-8s %s — %s\n", it.ID, it.State, it.Format, it.Title, it.RelPath)
	}
	return 0
}

func cmdApply(ctx context.Context, cfg config.Config, args []string) int {
	if len(args) == 0 {
		return 2
	}
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id < 1 {
		return 2
	}
	fieldsArg := ""
	for i := 1; i < len(args); i++ {
		if args[i] == "--fields" && i+1 < len(args) {
			fieldsArg, i = args[i+1], i+1
		} else {
			return 2
		}
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	if _, _, _, _, ok, _ := st.NoticeAck(ctx); !ok {
		fmt.Fprintln(os.Stderr, "notice_required")
		return 5
	}
	c, err := st.GetCandidate(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "candidate not found")
		return 3
	}
	var detail struct {
		Fields map[string]any `json:"fields"`
	}
	if err := json.Unmarshal([]byte(c.DetailJSON), &detail); err != nil || len(detail.Fields) == 0 {
		fmt.Fprintln(os.Stderr, "candidate has no mapped fields")
		return 3
	}
	allowed := map[string]bool{"title": true, "artists": true, "album": true, "album_artist": true, "year": true, "genre": true, "track_number": true, "disc_number": true}
	var accept []string
	if fieldsArg != "" {
		for _, f := range strings.Split(fieldsArg, ",") {
			f = strings.TrimSpace(f)
			if !allowed[f] {
				fmt.Fprintln(os.Stderr, "unknown field", f)
				return 2
			}
			if _, ok := detail.Fields[f]; !ok {
				return 2
			}
			accept = append(accept, f)
		}
	} else {
		for f := range allowed {
			if _, ok := detail.Fields[f]; ok {
				accept = append(accept, f)
			}
		}
	}
	p, _ := json.Marshal(map[string]any{"track_id": c.TrackID, "candidate_id": c.ID, "decision": "accept", "accept": accept})
	j, err := st.EnqueueJob(ctx, "decision", string(p), 20, "cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	fmt.Printf("queued decision job %d\n", j.ID)
	return runWorker(ctx, cfg, st, false)
}

func cmdUndo(ctx context.Context, cfg config.Config, args []string) int {
	if len(args) == 0 {
		return 2
	}
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id < 1 {
		return 2
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	if _, _, _, _, ok, _ := st.NoticeAck(ctx); !ok {
		fmt.Fprintln(os.Stderr, "notice_required")
		return 5
	}
	d, err := st.GetDecision(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "decision not found")
		return 3
	}
	p, _ := json.Marshal(map[string]any{"track_id": d.TrackID, "decision_id": id})
	j, err := st.EnqueueJob(ctx, "undo", string(p), 30, "cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	fmt.Printf("queued undo job %d\n", j.ID)
	return runWorker(ctx, cfg, st, false)
}

func cmdRules(ctx context.Context, cfg config.Config, args []string) int {
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "check":
		id := ""
		if len(args) > 1 {
			id = args[1]
		}
		rs, errs := rules.LoadAll(cfg.Rules.Dir, cfg.Rules.SecretsFile)
		for _, r := range rs {
			if id == "" || r.ID == id {
				fmt.Printf("ok   %-16s sha=%s  %s (enabled=%v)\n", r.ID, r.SHA[:12], r.Path, r.Enabled)
			}
		}
		for _, e := range errs {
			if id == "" || e.ID == id {
				fmt.Printf("FAIL %-16s %s: %v\n", e.ID, e.Path, e.Err)
			}
		}
		if len(errs) > 0 {
			return 2
		}
		if id != "" {
			for _, r := range rs {
				if r.ID == id {
					return 0
				}
			}
			for _, e := range errs {
				if e.ID == id {
					return 2
				}
			}
			return 2
		}
		return 0
	case "test":
		if len(args) < 2 {
			return 2
		}
		id := args[1]
		fixture, section := "", ""
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--fixture":
				if i+1 < len(args) {
					fixture, i = args[i+1], i+1
				}
			case "--section":
				if i+1 < len(args) {
					section, i = args[i+1], i+1
				}
			default:
				return 2
			}
		}
		rs, _ := rules.LoadAll(cfg.Rules.Dir, cfg.Rules.SecretsFile)
		var r *rules.Rule
		for _, x := range rs {
			if x.ID == id {
				r = x
				break
			}
		}
		if r == nil {
			fmt.Fprintln(os.Stderr, "rule not found or invalid:", id)
			return 2
		}
		var results []rules.TestResult
		if fixture != "" {
			if !filepath.IsAbs(fixture) {
				a, err := filepath.Abs(fixture)
				if err != nil {
					return 2
				}
				fixture = a
			}
			results = append(results, r.RunTestWithFixture(ctx, section, fixture))
		} else {
			if len(r.Tests) == 0 {
				fmt.Fprintln(os.Stderr, "no tests declared; use --fixture")
				return 2
			}
			for _, t := range r.Tests {
				results = append(results, r.RunTest(ctx, t))
			}
		}
		failed := 0
		for _, res := range results {
			status := "FAIL"
			if res.Passed {
				status = "ok"
			} else {
				failed++
			}
			fmt.Printf("%-4s %-20s section=%-8s candidates=%d lyrics=%v class=%s err=%s\n",
				status, res.Name, res.Section, res.Candidates, res.Lyrics, res.ErrorClass, res.Error)
		}
		if failed > 0 {
			return 1
		}
		return 0
	default:
		return 2
	}
}

func cmdDoctor(ctx context.Context, cfg config.Config, args []string) int {
	live, provider := false, ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--live":
			live = true
		case "--provider":
			if i+1 < len(args) {
				provider, i = args[i+1], i+1
			}
		default:
			return 2
		}
	}
	ok := true
	fmt.Printf("config: %s\ndata_dir: %s\nroots: %v\n", os.Getenv("LYRA_CONFIG"), cfg.Server.DataDir, cfg.Library.Roots)
	fmt.Println("worker available:", workerAvailable())
	for _, root := range cfg.Library.Roots {
		if st, err := os.Stat(root); err != nil || !st.IsDir() {
			fmt.Printf("root FAIL %s\n", root)
			ok = false
		} else if syscall.Access(root, 2) != nil {
			fmt.Printf("root READ-ONLY %s\n", root)
		} else {
			fmt.Printf("root ok %s\n", root)
		}
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Println("database FAIL:", err)
		return 2
	}
	defer st.Close()
	var check string
	if err := st.DB().QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil || check != "ok" {
		fmt.Println("database quick_check FAIL")
		ok = false
	} else {
		fmt.Println("database quick_check: ok")
	}
	rs, errs := rules.LoadAll(cfg.Rules.Dir, cfg.Rules.SecretsFile)
	fmt.Printf("rules: %d valid, %d invalid\n", len(rs), len(errs))
	for _, e := range errs {
		fmt.Printf("rule FAIL %s: %v\n", e.Path, e.Err)
		ok = false
	}
	if tok, err := httpapi.EnsureTokenFile(cfg.Server.TokenFile); err != nil {
		fmt.Println("token FAIL:", err)
		ok = false
	} else {
		fmt.Printf("token: %d chars, %s, mode 0600\n", len(tok), cfg.Server.TokenFile)
	}
	if !live {
		return boolCode(ok)
	}
	var jobs []int64
	for _, r := range rs {
		if provider != "" && r.ID != provider {
			continue
		}
		has := false
		for _, t := range r.Tests {
			if t.Section == "search" && len(t.Input) > 0 {
				has = true
			}
		}
		if !has {
			fmt.Printf("live %s skipped: no tests[].input sample\n", r.ID)
			continue
		}
		p, _ := json.Marshal(map[string]any{"provider": r.ID, "mode": "live"})
		j, err := st.EnqueueJob(ctx, "provider_test", string(p), 0, "doctor")
		if err != nil {
			ok = false
			continue
		}
		jobs = append(jobs, j.ID)
	}
	if len(jobs) > 0 && runWorker(ctx, cfg, st, false) != 0 {
		ok = false
	}
	return boolCode(ok)
}

func boolCode(ok bool) int {
	if ok {
		return 0
	}
	return 1
}

func cmdNotice(ctx context.Context, cfg config.Config, args []string) int {
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "show":
		writable := len(cfg.Library.Roots) > 0
		for _, r := range cfg.Library.Roots {
			if syscall.Access(r, 2) != nil {
				writable = false
			}
		}
		fmt.Print(notice.Text(cfg, writable))
		return 0
	case "accept":
		yes := false
		for _, a := range args[1:] {
			if a == "--yes" {
				yes = true
			}
		}
		if !yes {
			fmt.Fprintln(os.Stderr, "notice accept requires --yes")
			return 2
		}
		st, err := openStore(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		defer st.Close()
		if err := st.AcceptNotice(ctx, notice.Version, "cli", "local"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		fmt.Println("notice acknowledged; library writes may proceed through worker")
		return 0
	default:
		return 2
	}
}

func cmdServe(ctx context.Context, cfg config.Config, cfgPath string, args []string) int {
	for i := 0; i < len(args); i++ {
		if args[i] == "--listen" && i+1 < len(args) {
			cfg.Server.Listen, i = args[i+1], i+1
		} else {
			fmt.Fprintln(os.Stderr, "serve: unknown argument", args[i])
			return 2
		}
	}
	host, port, err := net.SplitHostPort(cfg.Server.Listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid listen address:", err)
		return 2
	}
	if host != "localhost" && !cfg.Server.AllowNonLoopback {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			fmt.Fprintf(os.Stderr, "serve: refusing non-loopback host %q (set server.allow_non_loopback=true to override)\n", host)
			return 2
		}
	}
	if n, _ := strconv.Atoi(port); n < 0 || n > 65535 {
		return 2
	}
	st, err := openStore(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer st.Close()
	workerCfgPath := cfgPath
	if workerCfgPath != "" {
		if _, statErr := os.Stat(workerCfgPath); statErr != nil {
			workerCfgPath = ""
		}
	}
	api, err := httpapi.New(cfg, st, workerCfgPath, config.Version)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	ln, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		return 3
	}
	srv := &http.Server{Handler: api, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	fmt.Printf("NOMESS serve listening on http://%s\n", ln.Addr().String())
	fmt.Printf("login token file: %s (mode 0600, no default password)\n", cfg.Server.TokenFile)
	fmt.Printf("worker available=%v auto_worker=%v; serve never writes the library\n", api.WorkerAvailable(), cfg.Server.AutoWorker)
	fmt.Printf("static web_dir: %s (served at runtime if present)\n", cfg.Server.WebDir)
	sigc, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	select {
	case <-sigc.Done():
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
		return 0
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "serve:", err)
			return 3
		}
		return 0
	}
}

// jitterRand and jitterSleep are seams for deterministic unit tests. Production
// uses math/rand/v2 for the delay selection (jitter is scheduling noise, not a
// security boundary).
var (
	jitterRand  = rand.Int64N
	jitterSleep = func(ctx context.Context, d time.Duration) error {
		if d <= 0 {
			return nil
		}
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			return nil
		}
	}
)

func parseJitter(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q", s)
	}
	if d < 0 {
		return 0, fmt.Errorf("duration must not be negative")
	}
	return d, nil
}

func jitterDuration(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	n := jitterRand(int64(max) + 1)
	if n < 0 {
		n = 0
	}
	if n > int64(max) {
		n = int64(max)
	}
	return time.Duration(n)
}

func waitJitter(ctx context.Context, max time.Duration) error {
	d := jitterDuration(max)
	if d <= 0 {
		return nil
	}
	return jitterSleep(ctx, d)
}
