# Graph Report - dim  (2026-12-06)

## Corpus Check
- 463 files · ~570,398 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4286 nodes · 13431 edges · 103 communities detected
- Extraction: 46% EXTRACTED · 54% INFERRED · 0% AMBIGUOUS · INFERRED: 7277 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- [[_COMMUNITY_Community 0|Community 0]]
- [[_COMMUNITY_Community 1|Community 1]]
- [[_COMMUNITY_Community 2|Community 2]]
- [[_COMMUNITY_Community 3|Community 3]]
- [[_COMMUNITY_Community 4|Community 4]]
- [[_COMMUNITY_Community 5|Community 5]]
- [[_COMMUNITY_Community 6|Community 6]]
- [[_COMMUNITY_Community 7|Community 7]]
- [[_COMMUNITY_Community 8|Community 8]]
- [[_COMMUNITY_Community 9|Community 9]]
- [[_COMMUNITY_Community 10|Community 10]]
- [[_COMMUNITY_Community 11|Community 11]]
- [[_COMMUNITY_Community 12|Community 12]]
- [[_COMMUNITY_Community 13|Community 13]]
- [[_COMMUNITY_Community 14|Community 14]]
- [[_COMMUNITY_Community 15|Community 15]]
- [[_COMMUNITY_Community 16|Community 16]]
- [[_COMMUNITY_Community 17|Community 17]]
- [[_COMMUNITY_Community 18|Community 18]]
- [[_COMMUNITY_Community 19|Community 19]]
- [[_COMMUNITY_Community 20|Community 20]]
- [[_COMMUNITY_Community 21|Community 21]]
- [[_COMMUNITY_Community 22|Community 22]]
- [[_COMMUNITY_Community 23|Community 23]]
- [[_COMMUNITY_Community 24|Community 24]]
- [[_COMMUNITY_Community 25|Community 25]]
- [[_COMMUNITY_Community 26|Community 26]]
- [[_COMMUNITY_Community 27|Community 27]]
- [[_COMMUNITY_Community 28|Community 28]]
- [[_COMMUNITY_Community 29|Community 29]]
- [[_COMMUNITY_Community 30|Community 30]]
- [[_COMMUNITY_Community 31|Community 31]]
- [[_COMMUNITY_Community 32|Community 32]]
- [[_COMMUNITY_Community 33|Community 33]]
- [[_COMMUNITY_Community 34|Community 34]]
- [[_COMMUNITY_Community 35|Community 35]]
- [[_COMMUNITY_Community 36|Community 36]]
- [[_COMMUNITY_Community 37|Community 37]]
- [[_COMMUNITY_Community 38|Community 38]]
- [[_COMMUNITY_Community 39|Community 39]]
- [[_COMMUNITY_Community 40|Community 40]]
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 44|Community 44]]
- [[_COMMUNITY_Community 45|Community 45]]
- [[_COMMUNITY_Community 52|Community 52]]
- [[_COMMUNITY_Community 53|Community 53]]
- [[_COMMUNITY_Community 54|Community 54]]
- [[_COMMUNITY_Community 85|Community 85]]
- [[_COMMUNITY_Community 86|Community 86]]
- [[_COMMUNITY_Community 87|Community 87]]
- [[_COMMUNITY_Community 88|Community 88]]
- [[_COMMUNITY_Community 89|Community 89]]
- [[_COMMUNITY_Community 90|Community 90]]
- [[_COMMUNITY_Community 91|Community 91]]
- [[_COMMUNITY_Community 92|Community 92]]
- [[_COMMUNITY_Community 93|Community 93]]
- [[_COMMUNITY_Community 94|Community 94]]
- [[_COMMUNITY_Community 95|Community 95]]
- [[_COMMUNITY_Community 96|Community 96]]
- [[_COMMUNITY_Community 97|Community 97]]
- [[_COMMUNITY_Community 98|Community 98]]
- [[_COMMUNITY_Community 99|Community 99]]
- [[_COMMUNITY_Community 100|Community 100]]
- [[_COMMUNITY_Community 101|Community 101]]
- [[_COMMUNITY_Community 102|Community 102]]
- [[_COMMUNITY_Community 103|Community 103]]
- [[_COMMUNITY_Community 104|Community 104]]
- [[_COMMUNITY_Community 105|Community 105]]
- [[_COMMUNITY_Community 106|Community 106]]
- [[_COMMUNITY_Community 107|Community 107]]
- [[_COMMUNITY_Community 108|Community 108]]
- [[_COMMUNITY_Community 109|Community 109]]
- [[_COMMUNITY_Community 110|Community 110]]
- [[_COMMUNITY_Community 111|Community 111]]
- [[_COMMUNITY_Community 112|Community 112]]
- [[_COMMUNITY_Community 113|Community 113]]
- [[_COMMUNITY_Community 114|Community 114]]
- [[_COMMUNITY_Community 115|Community 115]]
- [[_COMMUNITY_Community 116|Community 116]]
- [[_COMMUNITY_Community 117|Community 117]]
- [[_COMMUNITY_Community 118|Community 118]]
- [[_COMMUNITY_Community 119|Community 119]]
- [[_COMMUNITY_Community 120|Community 120]]
- [[_COMMUNITY_Community 121|Community 121]]
- [[_COMMUNITY_Community 122|Community 122]]
- [[_COMMUNITY_Community 123|Community 123]]
- [[_COMMUNITY_Community 124|Community 124]]
- [[_COMMUNITY_Community 125|Community 125]]
- [[_COMMUNITY_Community 126|Community 126]]
- [[_COMMUNITY_Community 127|Community 127]]
- [[_COMMUNITY_Community 128|Community 128]]
- [[_COMMUNITY_Community 129|Community 129]]
- [[_COMMUNITY_Community 130|Community 130]]
- [[_COMMUNITY_Community 131|Community 131]]
- [[_COMMUNITY_Community 132|Community 132]]
- [[_COMMUNITY_Community 133|Community 133]]
- [[_COMMUNITY_Community 134|Community 134]]
- [[_COMMUNITY_Community 135|Community 135]]
- [[_COMMUNITY_Community 136|Community 136]]
- [[_COMMUNITY_Community 137|Community 137]]
- [[_COMMUNITY_Community 138|Community 138]]
- [[_COMMUNITY_Community 139|Community 139]]
- [[_COMMUNITY_Community 140|Community 140]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 277 edges
2. `NewChannel()` - 197 edges
3. `contains()` - 162 edges
4. `is()` - 92 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 60 edges
7. `NewExecutor()` - 54 edges
8. `NewInMemoryStore()` - 53 edges
9. `New()` - 50 edges
10. `Store` - 49 edges

## Surprising Connections (you probably didn't know these)
- `ParseReplayCmd()` --calls--> `Parse()`  [INFERRED]
  cmd/dimctl/replay.go → internal/policy/grant.go
- `handleStepConfigChange()` --calls--> `Parse()`  [INFERRED]
  web/src/App.tsx → internal/policy/grant.go
- `formatLabel()` --calls--> `split()`  [INFERRED]
  web/src/hooks/useSchemaForm.ts → cmd/brokerstub/main.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go
- `TestManifestRefusals()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (477): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+469 more)

### Community 1 - "Community 1"
Cohesion: 0.01
Nodes (312): servedTool(), a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential() (+304 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (282): orderMsg(), TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(), TestShutdownDrainsHeldGroups(), TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(), BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic() (+274 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (268): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+260 more)

### Community 4 - "Community 4"
Cohesion: 0.01
Nodes (190): ImpactQueryRequest, ImpactQueryResponse, TestReplayAuditTrail_MultipleReplays(), LineageBackend, LineageRecord, NoOpLineageBackend, PostgresLineageBackend, DefaultConformanceSuite() (+182 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (193): TestCredentialComesFromTheSecretProvider(), TestValidateConnectionAcceptsEveryBuildableKind(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient() (+185 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (148): QueryImpactRequest, TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode() (+140 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (112): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), FileSink, collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite() (+104 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (115): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+107 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (102): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+94 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (67): init(), serveAgent(), DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs() (+59 more)

### Community 11 - "Community 11"
Cohesion: 0.05
Nodes (64): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+56 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (67): WithRecords(), Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry (+59 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (57): cellText(), NewSink(), NewSource(), readHeader(), sameFields(), Sink, Source, msg() (+49 more)

### Community 14 - "Community 14"
Cohesion: 0.05
Nodes (59): NewAlternativeRegistry(), NewApicurioClient(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewApicurioClient(), ContractStore, SchemaDatasetFacet (+51 more)

### Community 15 - "Community 15"
Cohesion: 0.04
Nodes (72): AuthValidationMode, RouteVersion, sortedMap, deadlineOr(), writeGuest(), TestExamplesIntroduceNoUnknownRouteKeys(), computeRouteVersions(), getSchemaDir() (+64 more)

### Community 16 - "Community 16"
Cohesion: 0.06
Nodes (62): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FilterSpansByRoute() (+54 more)

### Community 17 - "Community 17"
Cohesion: 0.04
Nodes (49): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+41 more)

### Community 18 - "Community 18"
Cohesion: 0.06
Nodes (51): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+43 more)

### Community 19 - "Community 19"
Cohesion: 0.07
Nodes (25): fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken, Client, Options, ReauthRequiredError, tokenResponse (+17 more)

### Community 20 - "Community 20"
Cohesion: 0.09
Nodes (30): Message, Metadata, Principal, ReplayEntry, bearerTransport, a2a_check(), main(), mcp_check() (+22 more)

### Community 21 - "Community 21"
Cohesion: 0.06
Nodes (32): AggregateStepSpec, AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec (+24 more)

### Community 22 - "Community 22"
Cohesion: 0.1
Nodes (17): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+9 more)

### Community 23 - "Community 23"
Cohesion: 0.21
Nodes (24): StubPDP, fakeViewer(), getLive(), TestLiveRejectsWrongMethod(), TestLiveReportsRouteNotInViewer(), TestLiveReportsViewerUnreachable(), TestLiveReturnsRouteStateFromViewer(), anyStrings() (+16 more)

### Community 24 - "Community 24"
Cohesion: 0.1
Nodes (7): AMQPSink, OTelAdapter, extractSpanID(), extractTraceID(), S3Sink, NewS3Sink(), SinkConfig

### Community 25 - "Community 25"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 26 - "Community 26"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 27 - "Community 27"
Cohesion: 0.16
Nodes (8): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), DebeziumEvent, LogBasedCDCConfig, LogBasedCDCSource, Source

### Community 28 - "Community 28"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 29 - "Community 29"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 30 - "Community 30"
Cohesion: 0.33
Nodes (1): AMQPSource

### Community 31 - "Community 31"
Cohesion: 0.36
Nodes (1): DatabaseSource

### Community 32 - "Community 32"
Cohesion: 0.33
Nodes (1): SourceState

### Community 33 - "Community 33"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 34 - "Community 34"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 35 - "Community 35"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 36 - "Community 36"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 37 - "Community 37"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 38 - "Community 38"
Cohesion: 0.5
Nodes (3): Drainer, EmitFunc, Emitter

### Community 39 - "Community 39"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 40 - "Community 40"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 41 - "Community 41"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 44 - "Community 44"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 45 - "Community 45"
Cohesion: 1.0
Nodes (1): Principal

### Community 52 - "Community 52"
Cohesion: 1.0
Nodes (2): M2.3.1 Polling Query Source, Database Adapters Design

### Community 53 - "Community 53"
Cohesion: 1.0
Nodes (2): M2.1 Aggregator Step, Phase 2 Track B (M2.1-M2.7)

### Community 54 - "Community 54"
Cohesion: 1.0
Nodes (2): Authorization & Redaction Pattern, M2.5 Obligations Example

### Community 85 - "Community 85"
Cohesion: 1.0
Nodes (1): Client for calling the Agent Interface operations

### Community 86 - "Community 86"
Cohesion: 1.0
Nodes (1): Initialize MCP client.          Args:             endpoint: Base URL of the agen

### Community 87 - "Community 87"
Cohesion: 1.0
Nodes (1): Call an operation via the MCP interface.          In a real implementation, this

### Community 88 - "Community 88"
Cohesion: 1.0
Nodes (1): Simulate validate_route operation

### Community 89 - "Community 89"
Cohesion: 1.0
Nodes (1): Simulate test_route operation

### Community 90 - "Community 90"
Cohesion: 1.0
Nodes (1): Simulate scaffold_domain operation

### Community 91 - "Community 91"
Cohesion: 1.0
Nodes (1): Parse MCP response into ResponseEnvelope

### Community 92 - "Community 92"
Cohesion: 1.0
Nodes (1): Agent for validating and testing routes

### Community 93 - "Community 93"
Cohesion: 1.0
Nodes (1): Validate a route configuration.          Returns True if valid, False otherwise.

### Community 94 - "Community 94"
Cohesion: 1.0
Nodes (1): Test a route with fixtures.          Returns True if all tests pass, False other

### Community 95 - "Community 95"
Cohesion: 1.0
Nodes (1): Scaffold a new domain.          Returns True if successful.

### Community 96 - "Community 96"
Cohesion: 1.0
Nodes (1): Fragment Parameterization

### Community 97 - "Community 97"
Cohesion: 1.0
Nodes (1): Parameter Syntax ${PARAM:name}

### Community 98 - "Community 98"
Cohesion: 1.0
Nodes (1): Fragment Defaults and Overrides

### Community 99 - "Community 99"
Cohesion: 1.0
Nodes (1): Composition Semantics - Late Binding

### Community 100 - "Community 100"
Cohesion: 1.0
Nodes (1): M2.3.2 Upsert/Insert Sink

### Community 101 - "Community 101"
Cohesion: 1.0
Nodes (1): M2.3.3 CDC Spike Evaluation

### Community 102 - "Community 102"
Cohesion: 1.0
Nodes (1): M2.3.4 CDC Implementation

### Community 103 - "Community 103"
Cohesion: 1.0
Nodes (1): M2.3.4a Trigger-Based CDC Source

### Community 104 - "Community 104"
Cohesion: 1.0
Nodes (1): M2.3.4b Log-Based CDC via Kafka

### Community 105 - "Community 105"
Cohesion: 1.0
Nodes (1): Watermark-Based Incremental Pull Pattern

### Community 106 - "Community 106"
Cohesion: 1.0
Nodes (1): Static Contract Conformance Checking

### Community 107 - "Community 107"
Cohesion: 1.0
Nodes (1): Analyzable Transform Subset

### Community 108 - "Community 108"
Cohesion: 1.0
Nodes (1): Runtime Enforcement enforce:true

### Community 109 - "Community 109"
Cohesion: 1.0
Nodes (1): Purge-Log Auto-Export on Expiry Warning

### Community 110 - "Community 110"
Cohesion: 1.0
Nodes (1): PurgeEvent with Retention Tracking

### Community 111 - "Community 111"
Cohesion: 1.0
Nodes (1): Expiry Warning Lead Days Mechanism

### Community 112 - "Community 112"
Cohesion: 1.0
Nodes (1): Secrets vs Parameters Distinction

### Community 113 - "Community 113"
Cohesion: 1.0
Nodes (1): Log-Based CDC Architecture Decision

### Community 114 - "Community 114"
Cohesion: 1.0
Nodes (1): Trigger-Based CDC Architecture Decision

### Community 115 - "Community 115"
Cohesion: 1.0
Nodes (1): M2.2 Splitter Step

### Community 116 - "Community 116"
Cohesion: 1.0
Nodes (1): M2.3 Database Adapters (JDBC, CDC)

### Community 117 - "Community 117"
Cohesion: 1.0
Nodes (1): M2.5 Authorization Obligations & Redaction

### Community 118 - "Community 118"
Cohesion: 1.0
Nodes (1): M2.6 Purge-Log Auto-Export to S3

### Community 119 - "Community 119"
Cohesion: 1.0
Nodes (1): M2.7 Static Contract Conformance Checking

### Community 120 - "Community 120"
Cohesion: 1.0
Nodes (1): Phase 0 Production Ready (v0.5.0)

### Community 121 - "Community 121"
Cohesion: 1.0
Nodes (1): Phase 1 Track A (R1-R21)

### Community 122 - "Community 122"
Cohesion: 1.0
Nodes (1): Phase 1 Track B (M1.2-M1.8)

### Community 123 - "Community 123"
Cohesion: 1.0
Nodes (1): dim — Object Knowledge Framework

### Community 124 - "Community 124"
Cohesion: 1.0
Nodes (1): Architectural Decision: Language — Go

### Community 125 - "Community 125"
Cohesion: 1.0
Nodes (1): Architectural Decision: Hot Reload with Generation Takeover

### Community 126 - "Community 126"
Cohesion: 1.0
Nodes (1): Architectural Decision: Per-Instance Embedded Lineage Store

### Community 127 - "Community 127"
Cohesion: 1.0
Nodes (1): Architectural Decision: Structural Authorization Declaration

### Community 128 - "Community 128"
Cohesion: 1.0
Nodes (1): Concurrency Pattern: Channels and Backpressure

### Community 129 - "Community 129"
Cohesion: 1.0
Nodes (1): Concurrency Pattern: Executor Worker Pool

### Community 130 - "Community 130"
Cohesion: 1.0
Nodes (1): Concurrency Pattern: Hot Reload State Machine

### Community 131 - "Community 131"
Cohesion: 1.0
Nodes (1): Obligation Type: Redaction (redact_fields)

### Community 132 - "Community 132"
Cohesion: 1.0
Nodes (1): Obligation Feature: Field-Path Resolution

### Community 133 - "Community 133"
Cohesion: 1.0
Nodes (1): Obligation Feature: Lineage Tracking (Obligation Facets)

### Community 134 - "Community 134"
Cohesion: 1.0
Nodes (1): Community: Authorization & Obligations

### Community 135 - "Community 135"
Cohesion: 1.0
Nodes (1): Community: Aggregator Step

### Community 136 - "Community 136"
Cohesion: 1.0
Nodes (1): Community: Database Adapters

### Community 137 - "Community 137"
Cohesion: 1.0
Nodes (1): CDC Pattern (Log-Based & Trigger-Based)

### Community 138 - "Community 138"
Cohesion: 1.0
Nodes (1): Graph Structure Analysis & Insights

### Community 139 - "Community 139"
Cohesion: 1.0
Nodes (1): Analysis: False Positive Isolated Nodes

### Community 140 - "Community 140"
Cohesion: 1.0
Nodes (1): Phase 2 Completion & Exit Criteria

## Knowledge Gaps
- **319 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+314 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 30`** (10 nodes): `AMQPSource`, `.amqpDeliveryToDimMessage()`, `.Checkpoint()`, `.Close()`, `.connect()`, `.connectWithRetry()`, `.finish()`, `.GetMessageCount()`, `.HealthCheck()`, `.Start()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 31`** (8 nodes): `DatabaseSource`, `.Close()`, `.GetLastPollTime()`, `.GetWatermark()`, `.HealthCheck()`, `.poll()`, `.SetWatermark()`, `.Start()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 44`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 45`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 52`** (2 nodes): `M2.3.1 Polling Query Source`, `Database Adapters Design`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 53`** (2 nodes): `M2.1 Aggregator Step`, `Phase 2 Track B (M2.1-M2.7)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 54`** (2 nodes): `Authorization & Redaction Pattern`, `M2.5 Obligations Example`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 85`** (1 nodes): `Client for calling the Agent Interface operations`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 86`** (1 nodes): `Initialize MCP client.          Args:             endpoint: Base URL of the agen`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 87`** (1 nodes): `Call an operation via the MCP interface.          In a real implementation, this`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 88`** (1 nodes): `Simulate validate_route operation`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 89`** (1 nodes): `Simulate test_route operation`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 90`** (1 nodes): `Simulate scaffold_domain operation`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 91`** (1 nodes): `Parse MCP response into ResponseEnvelope`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 92`** (1 nodes): `Agent for validating and testing routes`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 93`** (1 nodes): `Validate a route configuration.          Returns True if valid, False otherwise.`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 94`** (1 nodes): `Test a route with fixtures.          Returns True if all tests pass, False other`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 95`** (1 nodes): `Scaffold a new domain.          Returns True if successful.`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 96`** (1 nodes): `Fragment Parameterization`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 97`** (1 nodes): `Parameter Syntax ${PARAM:name}`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 98`** (1 nodes): `Fragment Defaults and Overrides`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 99`** (1 nodes): `Composition Semantics - Late Binding`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 100`** (1 nodes): `M2.3.2 Upsert/Insert Sink`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 101`** (1 nodes): `M2.3.3 CDC Spike Evaluation`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 102`** (1 nodes): `M2.3.4 CDC Implementation`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 103`** (1 nodes): `M2.3.4a Trigger-Based CDC Source`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 104`** (1 nodes): `M2.3.4b Log-Based CDC via Kafka`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 105`** (1 nodes): `Watermark-Based Incremental Pull Pattern`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 106`** (1 nodes): `Static Contract Conformance Checking`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 107`** (1 nodes): `Analyzable Transform Subset`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 108`** (1 nodes): `Runtime Enforcement enforce:true`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 109`** (1 nodes): `Purge-Log Auto-Export on Expiry Warning`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 110`** (1 nodes): `PurgeEvent with Retention Tracking`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 111`** (1 nodes): `Expiry Warning Lead Days Mechanism`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 112`** (1 nodes): `Secrets vs Parameters Distinction`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 113`** (1 nodes): `Log-Based CDC Architecture Decision`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 114`** (1 nodes): `Trigger-Based CDC Architecture Decision`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 115`** (1 nodes): `M2.2 Splitter Step`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 116`** (1 nodes): `M2.3 Database Adapters (JDBC, CDC)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 117`** (1 nodes): `M2.5 Authorization Obligations & Redaction`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 118`** (1 nodes): `M2.6 Purge-Log Auto-Export to S3`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 119`** (1 nodes): `M2.7 Static Contract Conformance Checking`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 120`** (1 nodes): `Phase 0 Production Ready (v0.5.0)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 121`** (1 nodes): `Phase 1 Track A (R1-R21)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 122`** (1 nodes): `Phase 1 Track B (M1.2-M1.8)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 123`** (1 nodes): `dim — Object Knowledge Framework`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 124`** (1 nodes): `Architectural Decision: Language — Go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 125`** (1 nodes): `Architectural Decision: Hot Reload with Generation Takeover`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 126`** (1 nodes): `Architectural Decision: Per-Instance Embedded Lineage Store`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 127`** (1 nodes): `Architectural Decision: Structural Authorization Declaration`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 128`** (1 nodes): `Concurrency Pattern: Channels and Backpressure`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 129`** (1 nodes): `Concurrency Pattern: Executor Worker Pool`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 130`** (1 nodes): `Concurrency Pattern: Hot Reload State Machine`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 131`** (1 nodes): `Obligation Type: Redaction (redact_fields)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 132`** (1 nodes): `Obligation Feature: Field-Path Resolution`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 133`** (1 nodes): `Obligation Feature: Lineage Tracking (Obligation Facets)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 134`** (1 nodes): `Community: Authorization & Obligations`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 135`** (1 nodes): `Community: Aggregator Step`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 136`** (1 nodes): `Community: Database Adapters`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 137`** (1 nodes): `CDC Pattern (Log-Based & Trigger-Based)`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 138`** (1 nodes): `Graph Structure Analysis & Insights`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 139`** (1 nodes): `Analysis: False Positive Isolated Nodes`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 140`** (1 nodes): `Phase 2 Completion & Exit Criteria`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 13`, `Community 15`, `Community 16`, `Community 17`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 1` to `Community 0`, `Community 2`, `Community 3`, `Community 5`, `Community 7`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 15`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Why does `NewCluster()` connect `Community 17` to `Community 1`, `Community 10`, `Community 3`, `Community 4`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Are the 275 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 275 INFERRED edges - model-reasoned connections that need verification._
- **Are the 196 inferred relationships involving `NewChannel()` (e.g. with `TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate()` and `TestShutdownDrainsHeldGroups()`) actually correct?**
  _`NewChannel()` has 196 INFERRED edges - model-reasoned connections that need verification._
- **Are the 161 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 161 INFERRED edges - model-reasoned connections that need verification._
- **Are the 88 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 88 INFERRED edges - model-reasoned connections that need verification._