package config

// RouteConfig represents the complete route configuration loaded from YAML
type RouteConfig struct {
	Version       int                   `yaml:"version" json:"version"`
	Imports       []string              `yaml:"imports,omitempty" json:"imports,omitempty"`
	UnusedImports []string              `yaml:"-" json:"-"` // declared imports no route referenced (set by LoadRouteConfig)
	Sources       map[string]SourceSpec `yaml:"sources" json:"sources"`
	Sinks         map[string]SinkSpec   `yaml:"sinks" json:"sinks"`
	Routes        map[string]RouteSpec  `yaml:"routes" json:"routes"`
	Observability *ObservabilityConfig  `yaml:"observability,omitempty" json:"observability,omitempty"`
}

// SourceSpec defines a named message input
type SourceSpec struct {
	Type string `yaml:"type" json:"type"`
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
	// Auth is the source's inbound authentication: the string "none", or an object
	// (see SourceAuthSpec). An HTTP source without it fails config validation.
	Auth  interface{}            `yaml:"auth,omitempty" json:"auth,omitempty"`
	Extra map[string]interface{} `yaml:",inline" json:"extra,omitempty"`
}

// SinkSpec defines a named message output
type SinkSpec struct {
	Type  string                 `yaml:"type" json:"type"`
	Path  string                 `yaml:"path,omitempty" json:"path,omitempty"`
	URL   string                 `yaml:"url,omitempty" json:"url,omitempty"`
	Extra map[string]interface{} `yaml:",inline" json:"extra,omitempty"`
}

// RouteSpec defines a pipeline (from source to sinks via steps)
type RouteSpec struct {
	From      string         `yaml:"from" json:"from"`
	Domain    string         `yaml:"domain,omitempty" json:"domain,omitempty"` // Multi-tenant domain label (M3.4)
	Auth      interface{}    `yaml:"auth" json:"auth"`                         // can be string "none" or object with steps
	ErrorPath *ErrorPathSpec `yaml:"error_path" json:"error_path"`
	Steps     []StepSpec     `yaml:"steps" json:"steps"`
	Retry     *RetryPolicy   `yaml:"retry,omitempty" json:"retry,omitempty"`
	Ordering  string         `yaml:"ordering,omitempty" json:"ordering,omitempty"`   // "required" or "none" (default: "none")
	Contracts []ContractSpec `yaml:"contracts,omitempty" json:"contracts,omitempty"` // Data contracts (M0.3.5)
	// Records, when set, keeps every message delivered to the output sink in the instance database
	// for the retention window it names. Absent, nothing is kept.
	Records *RecordsSpec `yaml:"records,omitempty" json:"records,omitempty"`
	// Sinks, when set, names the sinks this route's output is delivered to, in place of the sink
	// named output. Absent (nil), output goes to output exactly as before. An empty list is refused
	// by the loader.
	Sinks []string `yaml:"sinks,omitempty" json:"sinks,omitempty"`
	// OpenLineage, when set and enabled, publishes the route's delivered messages as OpenLineage run
	// events to a Marquez server. See openlineage.go.
	OpenLineage *OpenLineageSpec `yaml:"openlineage,omitempty" json:"openlineage,omitempty"`

	// Lineage tracking fields (M0.4)
	RetentionPolicy     string `yaml:"retention_policy,omitempty" json:"retention_policy,omitempty"`
	RetentionPolicyExpr string `yaml:"retention_policy_expr,omitempty" json:"retention_policy_expr,omitempty"`
	SubjectIDExpr       string `yaml:"subject_id_expr,omitempty" json:"subject_id_expr,omitempty"`

	// RouteVersion is the deterministic hash of this resolved route configuration (see version.go).
	// Computed automatically during route loading after fragment resolution.
	// Used for lineage tracking to detect when route definitions change.
	// Format: SHA256 hash as lowercase hex string (64 characters).
	RouteVersion string `yaml:"-" json:"-"`
}

// ErrorPathSpec defines error handling (target sink and retry policy)
type ErrorPathSpec struct {
	Target string       `yaml:"target" json:"target"` // sink name
	Retry  *RetryPolicy `yaml:"retry,omitempty" json:"retry,omitempty"`
}

// RetryPolicy defines retry behavior
type RetryPolicy struct {
	MaxAttempts int `yaml:"max_attempts" json:"max_attempts"`
	BackoffMs   int `yaml:"backoff_ms,omitempty" json:"backoff_ms,omitempty"`
	JitterMs    int `yaml:"jitter_ms,omitempty" json:"jitter_ms,omitempty"`
}

// StepSpec represents a single pipeline step
type StepSpec struct {
	// One of these fields is populated based on step type
	Filter       *FilterSpec        `yaml:"filter,omitempty" json:"filter,omitempty"`
	Translate    *TranslateSpec     `yaml:"translate,omitempty" json:"translate,omitempty"`
	Route        *RouteStepSpec     `yaml:"route,omitempty" json:"route,omitempty"`
	Wiretap      *WiretapSpec       `yaml:"wiretap,omitempty" json:"wiretap,omitempty"`
	Idempotent   *IdempotentSpec    `yaml:"idempotent,omitempty" json:"idempotent,omitempty"`
	Authorize    *AuthorizeSpec     `yaml:"authorize,omitempty" json:"authorize,omitempty"`
	Contract     *ContractStepSpec  `yaml:"contract,omitempty" json:"contract,omitempty"`           // Contract validation step (M0.3.5)
	ClaimCheck   *ClaimCheckSpec    `yaml:"claim_check,omitempty" json:"claim_check,omitempty"`     // Claim check step (M3.2)
	ClaimResolve *ClaimResolveSpec  `yaml:"claim_resolve,omitempty" json:"claim_resolve,omitempty"` // Claim resolve step (M3.2)
	Function     *FunctionStepSpec  `yaml:"function,omitempty" json:"function,omitempty"`           // Registry function step (M9.3)
	Split        *SplitStepSpec     `yaml:"split,omitempty" json:"split,omitempty"`
	Aggregate    *AggregateStepSpec `yaml:"aggregate,omitempty" json:"aggregate,omitempty"`

	// Extra fields for extensibility
	Extra map[string]interface{} `yaml:",inline" json:"extra,omitempty"`
}

// SplitStepSpec emits one message per element of the array Expr produces, in array order. Each
// element's output_expr sees the element as body; the parent's fields are reached through $$ in Expr.
// The same fields as steps.SplitSpec, minus on_error, which the step does not use.
type SplitStepSpec struct {
	Expr       string `yaml:"expr" json:"expr"`
	OutputExpr string `yaml:"output_expr,omitempty" json:"output_expr,omitempty"`
	OnNonArray string `yaml:"on_non_array,omitempty" json:"on_non_array,omitempty"`
	Desc       string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// AggregateStepSpec holds messages per correlation key until the group completes, then emits one
// message for the group. A count group must have timeout_ms, so every group has a bound (decision D2.2).
// The same fields as steps.AggregateSpec, minus on_error, which the step does not use.
type AggregateStepSpec struct {
	CorrelationKey     string `yaml:"correlation_key" json:"correlation_key"`
	CompletionStrategy string `yaml:"completion_strategy" json:"completion_strategy"`
	Count              int    `yaml:"count,omitempty" json:"count,omitempty"`
	TimeoutMs          int    `yaml:"timeout_ms,omitempty" json:"timeout_ms,omitempty"`
	WindowMs           int    `yaml:"window_ms,omitempty" json:"window_ms,omitempty"`
	MaxMessages        int    `yaml:"max_messages,omitempty" json:"max_messages,omitempty"`
	OutputExpr         string `yaml:"output_expr,omitempty" json:"output_expr,omitempty"`
	OnNullCorrelation  string `yaml:"on_null_correlation,omitempty" json:"on_null_correlation,omitempty"`
	Desc               string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// FunctionStepSpec runs a registry function on the message. Name is resolved through this route's
// pin. Input, when set, is a JSONata expression giving the function's input; by default the input is
// the whole body. GrantHeader names the message header carrying the run's signed grant.
type FunctionStepSpec struct {
	Name        string `yaml:"name" json:"name"`
	Input       string `yaml:"input,omitempty" json:"input,omitempty"`
	GrantHeader string `yaml:"grant_header,omitempty" json:"grant_header,omitempty"`
	Desc        string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// ContractStepSpec defines a contract validation step
type ContractStepSpec struct {
	ID     string `yaml:"id" json:"id"`                             // contract ID to validate against
	Strict bool   `yaml:"strict,omitempty" json:"strict,omitempty"` // fail pipeline on violation? (default: false)
	Desc   string `yaml:"desc,omitempty" json:"desc,omitempty"`     // a note for people; dim does not read it
}

// ClaimCheckSpec defines a claim-check step (M3.2)
type ClaimCheckSpec struct {
	PayloadField    string `yaml:"payload_field,omitempty" json:"payload_field,omitempty"`         // Field to extract (default: "body")
	RemovePayload   bool   `yaml:"remove_payload,omitempty" json:"remove_payload,omitempty"`       // Remove original (default: true)
	TicketFieldPath string `yaml:"ticket_field_path,omitempty" json:"ticket_field_path,omitempty"` // Where to store ticket (default: "_claim_check")
	ContentType     string `yaml:"content_type,omitempty" json:"content_type,omitempty"`           // MIME type hint
	Desc            string `yaml:"desc,omitempty" json:"desc,omitempty"`                           // a note for people; dim does not read it
}

// ClaimResolveSpec defines a claim-resolve step (M3.2)
type ClaimResolveSpec struct {
	TicketFieldPath  string `yaml:"ticket_field_path,omitempty" json:"ticket_field_path,omitempty"`   // Where ticket is (default: "_claim_check")
	PayloadFieldPath string `yaml:"payload_field_path,omitempty" json:"payload_field_path,omitempty"` // Where to restore payload (default: "body")
	Desc             string `yaml:"desc,omitempty" json:"desc,omitempty"`                             // a note for people; dim does not read it
}

// FilterSpec defines a filter step (boolean predicate)
type FilterSpec struct {
	Expr string `yaml:"expr" json:"expr"`
	Desc string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// TranslateSpec defines a translate step (JSONata transformation)
type TranslateSpec struct {
	Expr string `yaml:"expr" json:"expr"`
	Desc string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// RouteStepSpec defines a content-based router step
type RouteStepSpec struct {
	Expr    string               `yaml:"expr" json:"expr"` // evaluates to route name
	Cases   map[string]RouteCase `yaml:"cases,omitempty" json:"cases,omitempty"`
	Default string               `yaml:"default,omitempty" json:"default,omitempty"` // default route
	Desc    string               `yaml:"desc,omitempty" json:"desc,omitempty"`       // a note for people; dim does not read it
}

// RouteCase represents a single case in a router
type RouteCase struct {
	Target string `yaml:"target" json:"target"`
}

// WiretapSpec defines a wiretap step (duplicate to secondary sink)
type WiretapSpec struct {
	Sink string `yaml:"sink" json:"sink"`                     // sink to duplicate to
	Desc string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// IdempotentSpec defines an idempotent deduplication step
type IdempotentSpec struct {
	KeyExpr string `yaml:"key_expr" json:"key_expr"`             // JSONata to extract dedup key
	Desc    string `yaml:"desc,omitempty" json:"desc,omitempty"` // a note for people; dim does not read it
}

// AuthorizeSpec defines an authorization step
type AuthorizeSpec struct {
	Mode         string     `yaml:"mode" json:"mode"`                                       // "rbac", "abac", or "pbac"
	RequireRoles []string   `yaml:"require_roles,omitempty" json:"require_roles,omitempty"` // for RBAC mode
	Expr         string     `yaml:"expr,omitempty" json:"expr,omitempty"`                   // for ABAC mode
	PDP          *PDPConfig `yaml:"pdp,omitempty" json:"pdp,omitempty"`                     // for PBAC mode (M1.2)
	Desc         string     `yaml:"desc,omitempty" json:"desc,omitempty"`                   // a note for people; dim does not read it
}

// PDPConfig defines the Policy Decision Point configuration for PBAC mode (M1.2)
type PDPConfig struct {
	Endpoint string                 `yaml:"endpoint" json:"endpoint"`                   // PDP service endpoint (e.g., http://localhost:8181)
	Timeout  int                    `yaml:"timeout,omitempty" json:"timeout,omitempty"` // timeout in milliseconds (default: 5000)
	Extra    map[string]interface{} `yaml:",inline" json:"extra,omitempty"`             // extensibility for custom PDP implementations
}

// RegistryRefSpec defines a reference to a schema in a registry (R18.3)
type RegistryRefSpec struct {
	Type    string `yaml:"type" json:"type"`       // "apicurio", "confluent", "aws-glue", "azure", etc.
	URL     string `yaml:"url" json:"url"`         // registry base URL
	Group   string `yaml:"group" json:"group"`     // registry group (e.g., "order-schemas")
	Subject string `yaml:"subject" json:"subject"` // registry subject: a named schema group, NOT a data subject
	Version string `yaml:"version" json:"version"` // "latest" or specific version ID
}

// RecordsSpec opts a route into the record store. The retention window has no default: the
// route owner sets it, because it decides how long message payloads are kept.
type RecordsSpec struct {
	RetentionDays int `yaml:"retention_days" json:"retention_days"`
}

// ContractSpec defines a data contract with JSON Schema validation (M0.3.5-7, R18.3)
type ContractSpec struct {
	ID              string                 `yaml:"id" json:"id"`                             // contract identifier
	Version         string                 `yaml:"version" json:"version"`                   // semver: 1.0.0
	Schema          interface{}            `yaml:"schema" json:"schema"`                     // JSON Schema (can be YAML object or JSON string) — inline contract
	Registry        *RegistryRefSpec       `yaml:"registry" json:"registry,omitempty"`       // registry-backed contract reference (R18.3)
	ContractVersion string                 `yaml:"contract_version" json:"contract_version"` // resolved version tag (R18.3): "sha256:..." for inline, "apicurio:group:subject:version" for registry
	Strict          bool                   `yaml:"strict,omitempty" json:"strict,omitempty"` // fail pipeline on violation? (default: false)
	Extra           map[string]interface{} `yaml:",inline" json:"extra,omitempty"`           // extensibility
}

// ObservabilityConfig defines observability settings for metrics and tracing
type ObservabilityConfig struct {
	Metrics *MetricsConfig `yaml:"metrics,omitempty" json:"metrics,omitempty"`
	Tracing *TracingConfig `yaml:"tracing,omitempty" json:"tracing,omitempty"`
}

// MetricsConfig defines Prometheus metrics settings
type MetricsConfig struct {
	Enabled        bool   `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	PrometheusAddr string `yaml:"prometheus_addr,omitempty" json:"prometheus_addr,omitempty"` // default: ":2112"
}

// TracingConfig defines OpenTelemetry tracing settings
type TracingConfig struct {
	Enabled        bool    `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	OtelExporter   string  `yaml:"otel_exporter,omitempty" json:"otel_exporter,omitempty"`     // stdout, jaeger, datadog
	JaegerEndpoint string  `yaml:"jaeger_endpoint,omitempty" json:"jaeger_endpoint,omitempty"` // for Jaeger exporter
	SampleRate     float64 `yaml:"sample_rate,omitempty" json:"sample_rate,omitempty"`         // default: 0.1 (10%)
}
