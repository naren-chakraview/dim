package factory

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
	"github.com/naren-chakraview/dim/schemas"
)

func shippedSchema(t *testing.T, id string) map[string]interface{} {
	t.Helper()
	raw, ok := schemas.CanonicalSchema(id)
	if !ok {
		t.Fatalf("no canonical schema %s", id)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

var (
	checkStep     = config.StepSpec{Contract: &config.ContractStepSpec{ID: "bill.v1"}}
	translateStep = config.StepSpec{Translate: &config.TranslateSpec{Expr: "body"}}
)

// keptBills is a route that keeps bills the way it must: translate, then a strict check.
func keptBills(t *testing.T) config.RouteSpec {
	return config.RouteSpec{
		From:      "in",
		Records:   &config.RecordsSpec{RetentionDays: 30},
		Contracts: []config.ContractSpec{{ID: "bill.v1", Version: "1.0.0", Strict: true, Schema: shippedSchema(t, "bill.v1")}},
		Steps:     []config.StepSpec{translateStep, checkStep},
	}
}

// refusals gives what each place that accepts a route says about it: the load-time check, and the build
// that startup, a reload and the database use.
func refusals(spec config.RouteSpec) map[string]error {
	cfg := &config.RouteConfig{Routes: map[string]config.RouteSpec{"bills": spec}}
	_, _, build := buildRouteSteps(context.Background(), "bills", spec, stubFunctions{})
	return map[string]error{"load": ValidateRouteConfig(cfg), "build": build}
}

// stubFunctions pins every function. Building a route needs no more than that.
type stubFunctions struct{ steps.FunctionRuntime }

func (stubFunctions) Pin(context.Context, string, string) (string, error) { return "sha256:x", nil }

func TestCanonicalRecordsMustBeCheckedStrictly(t *testing.T) {
	for name, c := range map[string]struct {
		change func(s *config.RouteSpec)
		want   string // "" when the route is accepted
	}{
		"translate, then the strict check": {func(*config.RouteSpec) {}, ""},
		"steps that cannot change the record may follow": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps,
				config.StepSpec{Filter: &config.FilterSpec{Expr: "true"}},
				config.StepSpec{Idempotent: &config.IdempotentSpec{KeyExpr: "body.source.id"}},
				config.StepSpec{Wiretap: &config.WiretapSpec{Sink: "tap"}},
				config.StepSpec{Authorize: &config.AuthorizeSpec{Mode: "rbac", RequireRoles: []string{"x"}}},
				config.StepSpec{Authorize: &config.AuthorizeSpec{Mode: "abac", Expr: "true"}},
				config.StepSpec{Route: &config.RouteStepSpec{Expr: "'a'", Cases: map[string]config.RouteCase{"a": {Target: "bills"}}}})
		}, ""},
		"checked again after a change": {func(s *config.RouteSpec) { s.Steps = append(s.Steps, translateStep, checkStep) }, ""},
		"descriptions may differ": {func(s *config.RouteSpec) {
			for _, note := range []string{"title", "description", "$comment", "x-ours"} {
				s.Contracts[0].Schema.(map[string]interface{})[note] = "ours"
			}
			props := s.Contracts[0].Schema.(map[string]interface{})["properties"].(map[string]interface{})
			delete(props["status"].(map[string]interface{}), "description")
			delete(props["number"].(map[string]interface{}), "x-en16931")
		}, ""},
		"the schema as text": {func(s *config.RouteSpec) {
			raw, _ := schemas.CanonicalSchema("bill.v1")
			s.Contracts[0].Schema = string(raw)
		}, ""},
		"another name, unchecked": {func(s *config.RouteSpec) {
			s.Contracts[0].ID, s.Contracts[0].Strict, s.Steps = "our-bill", false, s.Steps[:1]
		}, ""},
		"no contract":   {func(s *config.RouteSpec) { s.Contracts, s.Steps = nil, s.Steps[:1] }, ""},
		"keeps nothing": {func(s *config.RouteSpec) { s.Records, s.Contracts[0].Strict = nil, false }, ""},
		"not strict":    {func(s *config.RouteSpec) { s.Contracts[0].Strict = false }, "strict: true"},
		"strict only on the step": {func(s *config.RouteSpec) {
			s.Contracts[0].Strict = false
			s.Steps[1].Contract = &config.ContractStepSpec{ID: "bill.v1", Strict: true}
		}, "strict: true"},
		"no contract step": {func(s *config.RouteSpec) { s.Steps = s.Steps[:1] }, "no contract step"},
		"a step for another contract": {func(s *config.RouteSpec) {
			s.Contracts = append(s.Contracts, config.ContractSpec{ID: "other", Version: "1", Schema: map[string]interface{}{}})
			s.Steps[1].Contract = &config.ContractStepSpec{ID: "other"}
		}, "no contract step"},
		"listed twice": {func(s *config.RouteSpec) {
			s.Contracts = append(s.Contracts, config.ContractSpec{ID: "bill.v1", Version: "1", Schema: map[string]interface{}{}})
		}, "more than once"},
		"translate after the check": {func(s *config.RouteSpec) { s.Steps = append(s.Steps, translateStep) }, "step 2 (translate)"},
		"function after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{Function: &config.FunctionStepSpec{Name: "f"}})
		}, "step 2 (function)"},
		"split after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{Split: &config.SplitStepSpec{Expr: "body.lines"}})
		}, "step 2 (split)"},
		"aggregate after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{Aggregate: &config.AggregateStepSpec{CorrelationKey: "body.x", CompletionStrategy: "count", Count: 2, TimeoutMs: 10}})
		}, "step 2 (aggregate)"},
		"claim check after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{ClaimCheck: &config.ClaimCheckSpec{}})
		}, "step 2 (claim_check)"},
		"claim resolve after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{ClaimResolve: &config.ClaimResolveSpec{}})
		}, "step 2 (claim_resolve)"},
		"redaction after the check": {func(s *config.RouteSpec) {
			s.Steps = append(s.Steps, config.StepSpec{Authorize: &config.AuthorizeSpec{Mode: "pbac", PDP: &config.PDPConfig{Endpoint: "http://localhost:1"}}})
		}, "step 2 (authorize)"},
		"a looser schema": {func(s *config.RouteSpec) { s.Contracts[0].Schema = map[string]interface{}{"type": "object"} }, "not the one dim ships"},
		"a field no longer required": {func(s *config.RouteSpec) {
			m := s.Contracts[0].Schema.(map[string]interface{})
			m["required"] = m["required"].([]interface{})[1:]
		}, "not the one dim ships"},
		// A field may be called description. It is a field, not a description.
		"a field named description left out": {func(s *config.RouteSpec) {
			m := s.Contracts[0].Schema.(map[string]interface{})
			lines := m["properties"].(map[string]interface{})["lines"].(map[string]interface{})
			delete(lines["items"].(map[string]interface{})["properties"].(map[string]interface{}), "description")
		}, "not the one dim ships"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := keptBills(t)
			c.change(&spec)
			for where, err := range refusals(spec) {
				if c.want == "" {
					if err != nil {
						t.Errorf("%s refused it: %v", where, err)
					}
					continue
				}
				if err == nil {
					t.Errorf("%s accepted it, want a refusal with %q", where, c.want)
				} else if !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), `"bills"`) || !strings.Contains(err.Error(), "bill.v1") {
					t.Errorf("%s: %q does not name the route, the contract and %q", where, err, c.want)
				}
			}
		})
	}
}

// A schema in a registry is compared once it is fetched, when the route is built.
func TestRegistrySchemaUnderACanonicalNameIsCompared(t *testing.T) {
	raw, _ := schemas.CanonicalSchema("bill.v1")
	for name, c := range map[string]struct{ body, want string }{
		"the shipped one": {string(raw), ""},
		"another":         {`{"type":"object"}`, "not the one dim ships"},
	} {
		t.Run(name, func(t *testing.T) {
			reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"content": c.body, "version": 1})
			}))
			defer reg.Close()
			spec := keptBills(t)
			spec.Contracts[0].Schema = nil
			spec.Contracts[0].Registry = &config.RegistryRefSpec{Type: "apicurio", URL: reg.URL, Group: "g", Subject: "bill", Version: "1"}
			_, _, err := buildRouteSteps(context.Background(), "bills", spec, nil)
			if c.want == "" && err != nil {
				t.Fatalf("refused: %v", err)
			}
			if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}

// Lineage settings that cannot work are refused when the route is loaded, on an instance with lineage or
// without it.
func TestLineageSettingsAreCheckedAtLoad(t *testing.T) {
	for name, s := range map[string]config.RouteSpec{
		"both":        {RetentionPolicy: "pci", RetentionPolicyExpr: `"pci"`},
		"bad policy":  {RetentionPolicyExpr: "body.("},
		"bad subject": {SubjectIDExpr: "body.("},
	} {
		s.Steps = []config.StepSpec{translateStep}
		if err := refusals(s)["load"]; err == nil || !strings.Contains(err.Error(), `"bills"`) {
			t.Errorf("%s: err = %v, want a refusal that names the route", name, err)
		}
	}
}

// kept is what a test's record and lineage writers were given.
type kept struct {
	records []Record
	lineage []LineageEvent
}

func keepingContext(k *kept) context.Context {
	ctx := WithRecords(context.Background(), func(_ context.Context, r Record) error { k.records = append(k.records, r); return nil })
	return WithLineage(ctx, func(_ context.Context, ev LineageEvent) error { k.lineage = append(k.lineage, ev); return nil })
}

func memorySink() *channelSink {
	return &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
}

// The records and lineage belong to the route that processed the message. A route step renames the
// message's route to its target, which may be no route at all, or one that keeps something else.
func TestRecordsBelongToTheRouteThatProcessedTheMessage(t *testing.T) {
	var k kept
	ctx := keepingContext(&k)
	cfg := &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"bills":   {Records: &config.RecordsSpec{RetentionDays: 1}, Contracts: []config.ContractSpec{{ID: "bill.v1"}}, RetentionPolicy: "pci"},
		"payouts": {},
	}}
	cs := memorySink()
	if err := attachDelivery(ctx, cs, cfg, "output"); err != nil {
		t.Fatal(err)
	}
	send := func(by, target string) {
		msg := engine.NewMessage(map[string]interface{}{}, target, "rv")
		msg.Metadata.ExecutedBy = by
		cs.deliver(ctx, msg)
	}
	send("payouts", "bills")
	if len(k.records) != 0 {
		t.Errorf("a route with no records block kept %+v under another route's", k.records)
	}
	k.lineage = nil
	send("bills", "vip-queue")
	if len(k.records) != 1 || k.records[0].Route != "bills" {
		t.Errorf("records = %+v, want one of route bills", k.records)
	}
	if len(k.lineage) != 1 || k.lineage[0].Route != "bills" || k.lineage[0].RetentionPolicy != "pci" {
		t.Errorf("lineage = %+v, want one row of route bills under pci", k.lineage)
	}
}

// An error path may target a sink that the route also delivers to. What arrives there is a failed message,
// not a record.
func TestAFailedMessageIsNotKeptAsARecord(t *testing.T) {
	var k kept
	ctx := keepingContext(&k)
	cs := memorySink()
	cfg := &config.RouteConfig{Routes: map[string]config.RouteSpec{"bills": keptBills(t)}}
	if err := attachDelivery(ctx, cs, cfg, "output"); err != nil {
		t.Fatal(err)
	}
	failed := engine.NewMessage(map[string]interface{}{"bad": true}, "bills", "rv")
	msg := engine.NewMessage(engine.NewDeadLetterEnvelope(failed, errTest, 1, "contract"), "bills", "rv")
	msg.Metadata.Stage = errorPathStage
	cs.deliver(ctx, msg)
	if len(k.records) != 0 {
		t.Fatalf("a dead letter was kept as a record: %+v", k.records)
	}
}

// Each message is kept under the settings of the route version that processed it, also when it is written
// after the route changed or stopped.
func TestMessagesKeepTheSettingsOfTheirRouteVersion(t *testing.T) {
	var k kept
	ctx, cancel := context.WithCancel(keepingContext(&k))
	defer cancel()
	base := config.RouteSpec{From: "in", Steps: []config.StepSpec{translateStep}}
	pipe, err := BuildRuntimePipeline(ctx, &config.RouteConfig{
		Sources: map[string]config.SourceSpec{"in": {Type: "http", Auth: "none"}},
		Sinks:   map[string]config.SinkSpec{"output": {Type: "csv", Path: t.TempDir() + "/out.csv"}},
		Routes:  map[string]config.RouteSpec{"file": base},
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sink := pipe.Sinks[0].(*channelSink)
	sink.write = func(context.Context, *engine.Message) error { return nil }
	deliver := func(version string) (int, string, string) {
		k = kept{}
		msg := engine.NewMessage(map[string]interface{}{"who": "alice"}, "added", version)
		msg.Metadata.ExecutedBy = "added"
		sink.deliver(ctx, msg)
		if len(k.lineage) != 1 {
			t.Fatalf("version %s: %d lineage rows, want 1", version, len(k.lineage))
		}
		days := 0
		if len(k.records) == 1 {
			days = int(k.records[0].ExpiresAt.Sub(k.records[0].IngestedAt).Hours() / 24)
		}
		return days, k.lineage[0].RetentionPolicy, k.lineage[0].Subject
	}
	check := func(version string, days int, policy, subject string) {
		t.Helper()
		if d, p, s := deliver(version); d != days || p != policy || s != subject {
			t.Errorf("version %s: kept %d days, policy %q, subject %q; want %d, %q, %q", version, d, p, s, days, policy, subject)
		}
	}
	v1, v2, v3 := base, base, base
	v1.RouteVersion, v1.Records, v1.RetentionPolicy, v1.SubjectIDExpr = "v1", &config.RecordsSpec{RetentionDays: 10}, "pci", "body.who"
	v2.RouteVersion, v2.Records, v2.RetentionPolicyExpr = "v2", &config.RecordsSpec{RetentionDays: 20}, `"short"`
	v3.RouteVersion = "v3"

	if _, err := pipe.AddRoute(ctx, "added", v1); err != nil {
		t.Fatal(err)
	}
	check("v1", 10, "pci", "alice")
	out := pipe.outputCh
	for _, spec := range []config.RouteSpec{v2, v3} {
		if _, err := pipe.BuildExecutor(ctx, "added", spec, out, nil); err != nil {
			t.Fatal(err)
		}
	}
	check("v1", 10, "pci", "alice")
	check("v2", 20, "short", "")
	check("v3", 0, "", "")
	if _, err := pipe.RemoveRoute("added"); err != nil {
		t.Fatal(err)
	}
	check("v2", 20, "short", "")

	bad := base
	bad.RouteVersion, bad.SubjectIDExpr = "v4", "body.("
	if _, err := pipe.BuildExecutor(ctx, "added", bad, out, nil); err == nil {
		t.Error("a change to a subject_id_expr that does not compile was applied")
	}
	if _, err := pipe.AddRoute(ctx, "other", bad); err == nil {
		t.Error("a route with a subject_id_expr that does not compile was added")
	}
}

// A kind of step that the check does not know, such as one added later, counts as one that changes the record.
func TestAnUnknownStepKindMayChangeTheRecord(t *testing.T) {
	if got := mayChangeRecord(config.StepSpec{}); got != "unknown" {
		t.Errorf("got %q, want it to count as a change", got)
	}
}

// A route is refused when it is built with lineage settings that cannot work, whether it is new or changed,
// and whether the instance has the stores or not.
func TestABuildRefusesLineageSettingsThatCannotWork(t *testing.T) {
	for name, ctx := range map[string]context.Context{"stores": keepingContext(&kept{}), "no stores": context.Background()} {
		free, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("DIM_HTTP_PORT", strconv.Itoa(free.Addr().(*net.TCPAddr).Port))
		free.Close()
		cfg := &config.RouteConfig{
			Sources: map[string]config.SourceSpec{"in": {Type: "http", Auth: "none"}},
			Sinks:   map[string]config.SinkSpec{"output": {Type: "file", Path: t.TempDir() + "/out.jsonl"}},
			Routes:  map[string]config.RouteSpec{"base": {From: "in", Auth: "none"}},
		}
		p, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		bad := config.RouteSpec{From: "in", Auth: "none", SubjectIDExpr: "body.("}
		if _, err := p.AddRoute(ctx, "new", bad); err == nil || !strings.Contains(err.Error(), "subject_id_expr") {
			t.Errorf("%s: a new route: %v, want a refusal", name, err)
		}
		if _, err := p.BuildExecutor(ctx, "base", bad, engine.NewChannel("out", 1), nil); err == nil || !strings.Contains(err.Error(), "subject_id_expr") {
			t.Errorf("%s: a changed route: %v, want a refusal", name, err)
		}
	}
}
