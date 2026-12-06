package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/lineage"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// Lineage and purge-log settings. Lineage is off unless DIM_LINEAGE_PATH is set. Its metadata rows hold
// the keyed hash of each subject, under the key the named secret holds (decision B). Purge evidence is
// exported to S3 only when DIM_PURGE_LOG_S3_BUCKET is also set (decisions C and Q-S).
const (
	LineagePathEnv      = "DIM_LINEAGE_PATH"
	LineageDomainEnv    = lineage.KeyDomainEnv
	LineageKeySecretEnv = lineage.KeySecretEnv
	LineageRetentionEnv = "DIM_LINEAGE_RETENTION_DAYS"
	// LineageRetentionPoliciesEnv names more retention windows, as name=days pairs separated by commas, for example
	// "pci=365,short=7". A route picks one with retention_policy or retention_policy_expr. The name "default" is
	// DIM_LINEAGE_RETENTION_DAYS.
	LineageRetentionPoliciesEnv = "DIM_LINEAGE_RETENTION_POLICIES"
	PurgeLogBucketEnv           = "DIM_PURGE_LOG_S3_BUCKET"
	PurgeLogSecretEnv           = "DIM_PURGE_LOG_S3_SECRET"
	PurgeLogDomainEnv           = "DIM_PURGE_LOG_DOMAIN"
	PurgeLogRegionEnv           = "DIM_PURGE_LOG_S3_REGION"
	// PurgeLogEndpointEnv points the export at an S3-compatible endpoint, such as LocalStack. Unset means AWS.
	PurgeLogEndpointEnv   = "DIM_PURGE_LOG_S3_ENDPOINT"
	PurgeLogPrefixEnv     = "DIM_PURGE_LOG_S3_PREFIX"
	PurgeLogRetentionEnv  = "DIM_PURGE_LOG_RETENTION_DAYS"
	defaultLineageDays    = 30
	defaultPurgeLogDays   = 365
	defaultPurgeLogRegion = "us-east-1"
	defaultPurgeLogPrefix = "purge-log/"
	purgeWarningLead      = 7 * 24 * time.Hour
	purgeTickerCadence    = time.Hour
	purgeExportBatchSize  = 1000
	purgeExportFlushSecs  = 300
	lineageSweepInterval  = time.Hour
)

// lineageSettings is the environment configuration of lineage and the purge-log export.
type lineageSettings struct {
	path, domain, keySecret                                                        string
	retentionDays                                                                  int
	retentionPolicies                                                              map[string]int // named windows, in days; not "default"
	purgeBucket, purgeSecret, purgeDomain, purgeRegion, purgePrefix, purgeEndpoint string
	purgeRetentionDays                                                             int
}

// lineageSettingsFromEnv reads and checks the settings. A missing secret name or domain is refused, naming
// the setting, so a misconfigured instance does not start with lineage silently off.
func lineageSettingsFromEnv(getenv func(string) string) (lineageSettings, error) {
	s := lineageSettings{
		path:          getenv(LineagePathEnv),
		domain:        getenv(LineageDomainEnv),
		keySecret:     getenv(LineageKeySecretEnv),
		purgeBucket:   getenv(PurgeLogBucketEnv),
		purgeSecret:   getenv(PurgeLogSecretEnv),
		purgeDomain:   getenv(PurgeLogDomainEnv),
		purgeRegion:   getenv(PurgeLogRegionEnv),
		purgeEndpoint: getenv(PurgeLogEndpointEnv),
		purgePrefix:   getenv(PurgeLogPrefixEnv),
	}
	var err error
	if s.retentionDays, err = positiveDays(getenv(LineageRetentionEnv), defaultLineageDays, LineageRetentionEnv); err != nil {
		return s, err
	}
	if s.retentionPolicies, err = parseRetentionPolicies(getenv(LineageRetentionPoliciesEnv)); err != nil {
		return s, err
	}
	if s.purgeRetentionDays, err = positiveDays(getenv(PurgeLogRetentionEnv), defaultPurgeLogDays, PurgeLogRetentionEnv); err != nil {
		return s, err
	}
	if s.purgeRegion == "" {
		s.purgeRegion = defaultPurgeLogRegion
	}
	if s.purgePrefix == "" {
		s.purgePrefix = defaultPurgeLogPrefix
	}
	if s.path == "" {
		if s.purgeBucket != "" {
			return s, fmt.Errorf("%s needs %s: purge evidence comes from the lineage store", PurgeLogBucketEnv, LineagePathEnv)
		}
		return s, nil
	}
	if s.keySecret == "" || s.domain == "" {
		return s, fmt.Errorf("%s needs %s and %s: the subject hash key is a named secret in an instance domain",
			LineagePathEnv, LineageKeySecretEnv, LineageDomainEnv)
	}
	if s.purgeBucket != "" && (s.purgeSecret == "" || s.purgeDomain == "") {
		return s, fmt.Errorf("%s needs %s and %s: the export credentials are a named secret in an instance domain",
			PurgeLogBucketEnv, PurgeLogSecretEnv, PurgeLogDomainEnv)
	}
	return s, nil
}

// policyNameRE is the shape of a retention policy name: lower-case letters, digits, "-" and "_".
var policyNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// parseRetentionPolicies reads DIM_LINEAGE_RETENTION_POLICIES. Empty means none. A name is refused if it is not
// well formed, is "default" (which DIM_LINEAGE_RETENTION_DAYS sets), repeats, or has no positive day count.
func parseRetentionPolicies(raw string) (map[string]int, error) {
	out := map[string]int{}
	if strings.TrimSpace(raw) == "" {
		return out, nil
	}
	for _, pair := range strings.Split(raw, ",") {
		name, days, ok := strings.Cut(strings.TrimSpace(pair), "=")
		name = strings.TrimSpace(name)
		if !ok || !policyNameRE.MatchString(name) {
			return nil, fmt.Errorf("%s: %q is not name=days, with a name of lower-case letters, digits, - or _", LineageRetentionPoliciesEnv, strings.TrimSpace(pair))
		}
		if name == "default" {
			return nil, fmt.Errorf("%s: \"default\" is set by %s, not here", LineageRetentionPoliciesEnv, LineageRetentionEnv)
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("%s: policy %q is named twice", LineageRetentionPoliciesEnv, name)
		}
		n, err := strconv.Atoi(strings.TrimSpace(days))
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("%s: policy %q needs a positive whole number of days, got %q", LineageRetentionPoliciesEnv, name, strings.TrimSpace(days))
		}
		out[name] = n
	}
	return out, nil
}

// retentionTable maps a route's policy name to its window. A name that is not configured keeps its rows under
// "default" and logs once, so a typo shortens nothing silently.
type retentionTable struct {
	defaultWindow time.Duration
	windows       map[string]time.Duration
	mu            sync.Mutex
	warned        map[string]bool
}

func newRetentionTable(defaultDays int, named map[string]int) *retentionTable {
	t := &retentionTable{
		defaultWindow: time.Duration(defaultDays) * 24 * time.Hour,
		windows:       map[string]time.Duration{},
		warned:        map[string]bool{},
	}
	for name, days := range named {
		t.windows[name] = time.Duration(days) * 24 * time.Hour
	}
	return t
}

// resolve gives the policy a row is kept under, and its window. "" and "default" are the default window.
func (t *retentionTable) resolve(name string) (string, time.Duration) {
	if name == "" || name == "default" {
		return "default", t.defaultWindow
	}
	if w, ok := t.windows[name]; ok {
		return name, w
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.warned[name] {
		t.warned[name] = true
		log.Printf("[WARN] retention policy %q is not configured in %s: its lineage rows are kept for the default window", name, LineageRetentionPoliciesEnv)
	}
	return "default", t.defaultWindow
}

// newLineageWriter stores a lineage event: the subject as its keyed hash, and the row's expiry from its policy.
func newLineageWriter(store *lineage.Store, hashKey []byte, policies *retentionTable) factory.LineageWriter {
	return func(ctx context.Context, ev factory.LineageEvent) error {
		hash := ""
		if ev.Subject != "" {
			hash = lineage.SubjectHash(hashKey, ev.Subject)
		}
		policy, window := policies.resolve(ev.RetentionPolicy)
		return store.RecordLineageMetadata(ctx, lineage.MetadataRecord{
			ID: ev.CorrelationID, Route: ev.Route, RouteVersion: ev.RouteVersion, ContractVersion: ev.ContractVersion,
			RetentionPolicy: policy, SubjectHash: hash,
			IngestedAt: ev.IngestedAt, ExpiresAt: ev.IngestedAt.Add(window),
		})
	}
}

func positiveDays(raw string, def int, name string) (int, error) {
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a whole number of days, at least 1, got %q", name, raw)
	}
	return n, nil
}

// lineageRuntime owns the lineage store, the sweep and, when configured, the purge-log reaper.
type lineageRuntime struct {
	ctx    context.Context
	cancel context.CancelFunc
	store  *lineage.Store
	write  factory.LineageWriter
	reaper *lineage.PurgeLogReaper
}

// startLineageFromEnv starts lineage as the environment configures it, and returns a runtime whose ctx
// carries the lineage writer. With no DIM_LINEAGE_PATH it starts nothing and the ctx is returned unchanged.
func startLineageFromEnv(ctx context.Context, resolver func(context.Context) (*secrets.Resolver, error)) (*lineageRuntime, error) {
	s, err := lineageSettingsFromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	if s.path == "" {
		return &lineageRuntime{ctx: ctx}, nil
	}
	r, err := resolver(ctx)
	if err != nil {
		return nil, fmt.Errorf("lineage: %w", err)
	}
	return startLineage(ctx, s, r)
}

func startLineage(ctx context.Context, s lineageSettings, r *secrets.Resolver) (*lineageRuntime, error) {
	hashKey, err := lineage.LoadSubjectKey(r, s.domain, s.keySecret)
	if err != nil {
		return nil, fmt.Errorf("lineage key: %w", err)
	}

	store, err := lineage.NewStore(s.path)
	if err != nil {
		return nil, fmt.Errorf("lineage store: %w", err)
	}
	// Purge events written before subjects were hashed hold raw subject IDs. Hash them now, before any purge
	// or export reads them.
	rehashed, err := store.RehashPurgeSubjects(ctx, hashKey)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("purge evidence rehash: %w", err)
	}
	if rehashed > 0 {
		log.Printf("[INFO] hashed %d purge events that were stored with raw subject IDs", rehashed)
	}
	write := newLineageWriter(store, hashKey, newRetentionTable(s.retentionDays, s.retentionPolicies))

	lctx, cancel := context.WithCancel(ctx)
	rt := &lineageRuntime{ctx: factory.WithLineage(lctx, write), cancel: cancel, store: store, write: write}

	go sweepExpired(lctx, store)

	if s.purgeBucket != "" {
		creds, err := secrets.ResolveScoped(r, s.purgeDomain, "${SECRET:"+s.purgeSecret+"}")
		if err != nil {
			cancel()
			_ = store.Close()
			return nil, fmt.Errorf("purge-log credentials: %w", err)
		}
		parsed, err := lineage.ParseS3Credentials(creds)
		if err != nil {
			cancel()
			_ = store.Close()
			return nil, fmt.Errorf("purge-log credentials: %w", err)
		}
		client, err := lineage.NewS3Client(lctx, s.purgeRegion, parsed, s.purgeEndpoint)
		if err != nil {
			cancel()
			_ = store.Close()
			return nil, fmt.Errorf("purge-log export: %w", err)
		}
		reaper := lineage.NewPurgeLogReaper(store, time.Duration(s.purgeRetentionDays)*24*time.Hour, purgeWarningLead, purgeTickerCadence,
			&lineage.S3ExportConfig{
				Bucket:         s.purgeBucket,
				PathPrefix:     s.purgePrefix,
				BatchSize:      purgeExportBatchSize,
				FlushIntervalS: purgeExportFlushSecs,
				Uploader:       lineage.NewS3Uploader(client, s.purgeBucket),
			})
		if err := reaper.Start(lctx); err != nil {
			cancel()
			_ = store.Close()
			return nil, fmt.Errorf("purge-log reaper: %w", err)
		}
		rt.reaper = reaper
		log.Printf("[INFO] purge-log export on: s3://%s/%s", s.purgeBucket, s.purgePrefix)
	}

	log.Printf("[INFO] lineage on: %s (metadata only, retention %d days)", s.path, s.retentionDays)
	return rt, nil
}

// sweepExpired deletes lineage rows and purge evidence past their expiry, until ctx ends.
func sweepExpired(ctx context.Context, store *lineage.Store) {
	t := time.NewTicker(lineageSweepInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if err := store.DeleteExpiredLineage(ctx, now); err != nil && ctx.Err() == nil {
				log.Printf("[WARN] lineage sweep: %v", err)
			}
			if err := store.DeleteExpiredPurgeEvents(ctx, now); err != nil && ctx.Err() == nil {
				log.Printf("[WARN] purge evidence sweep: %v", err)
			}
		}
	}
}

// close stops the reaper and the sweep, then closes the store. It is safe on a nil runtime.
func (rt *lineageRuntime) close() {
	if rt == nil || rt.store == nil {
		return
	}
	rt.cancel()
	if rt.reaper != nil {
		_ = rt.reaper.Stop()
	}
	if err := rt.store.Close(); err != nil {
		log.Printf("[WARN] closing lineage store: %v", err)
	}
}
