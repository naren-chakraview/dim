# Graph Report - phase8-m8.1  (2026-12-02)

## Corpus Check
- 343 files · ~478,840 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3326 nodes · 9353 edges · 41 communities detected
- Extraction: 52% EXTRACTED · 48% INFERRED · 0% AMBIGUOUS · INFERRED: 4534 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 40|Community 40]]
- [[_COMMUNITY_Community 43|Community 43]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 252 edges
2. `NewChannel()` - 164 edges
3. `contains()` - 94 edges
4. `NewInMemoryStore()` - 48 edges
5. `NewExecutor()` - 48 edges
6. `LoadRouteConfig()` - 47 edges
7. `b()` - 47 edges
8. `rv()` - 46 edges
9. `NewTracingProvider()` - 39 edges
10. `NewResolver()` - 38 edges

## Surprising Connections (you probably didn't know these)
- `formatLabel()` --calls--> `split()`  [INFERRED]
  web/src/hooks/useSchemaForm.ts → cmd/brokerstub/main.go
- `TestExportNDJSON()` --calls--> `split()`  [INFERRED]
  internal/lineage/export_test.go → cmd/brokerstub/main.go
- `TestExportInvalidFormat()` --calls--> `contains()`  [INFERRED]
  internal/lineage/export_test.go → cmd/dimd/e2e_test.go
- `BenchmarkStepExecution()` --calls--> `NewIdempotentStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/idempotent.go
- `BenchmarkMessageThroughput()` --calls--> `NewTranslateStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/translate.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (480): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+472 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (226): BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), isVersionListResponse(), TestLogBasedCDCConfigValidation(), TestTriggerCDCConfigValidation(), NewChannel() (+218 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (187): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+179 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (165): brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), TestBrokerSinkTokenEndToEnd(), namedImportResolver (+157 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (115): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), NewClient() (+107 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (134): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+126 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (102): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+94 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (65): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+57 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (55): TestCatalogCommand(), Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry (+47 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (88): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+80 more)

### Community 10 - "Community 10"
Cohesion: 0.04
Nodes (56): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+48 more)

### Community 11 - "Community 11"
Cohesion: 0.05
Nodes (75): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+67 more)

### Community 12 - "Community 12"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (46): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), loadRoute(), cachedToken, Client (+38 more)

### Community 14 - "Community 14"
Cohesion: 0.07
Nodes (58): failStep, passStep, recordingObserver, newRecorder(), TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp() (+50 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (43): RouteData, StudioServer, YAMLNodeWrapper, NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations() (+35 more)

### Community 16 - "Community 16"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (35): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), TestTriggerBasedCDCSourceCreation(), TestTriggerCDCWatermarkTracking(), NewTriggerBasedCDCSource(), DatabaseSource (+27 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (36): TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState, loadMigrations(), Migrate(), TestMigrateConcurrentStartsApplyOnce() (+28 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 20 - "Community 20"
Cohesion: 0.14
Nodes (27): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), newMemState(), Config, TestPostgresCheckpointRowDeletedRereadsWithoutSkipping(), fakeTokens, memState (+19 more)

### Community 21 - "Community 21"
Cohesion: 0.11
Nodes (28): DefaultConfig(), FromRouteConfig(), Serve(), startMetricsServer(), truncateVersion(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics() (+20 more)

### Community 22 - "Community 22"
Cohesion: 0.07
Nodes (26): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+18 more)

### Community 23 - "Community 23"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 24 - "Community 24"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 25 - "Community 25"
Cohesion: 0.11
Nodes (20): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+12 more)

### Community 26 - "Community 26"
Cohesion: 0.1
Nodes (10): AMQPSink, NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, OTelAdapter, OTelProvider, extractSpanID(), extractTraceID() (+2 more)

### Community 27 - "Community 27"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 28 - "Community 28"
Cohesion: 0.21
Nodes (4): KafkaSink, NewKafkaSink(), NewKafkaSinkWithConfig(), SinkConfig

### Community 29 - "Community 29"
Cohesion: 0.24
Nodes (5): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 31 - "Community 31"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 32 - "Community 32"
Cohesion: 0.25
Nodes (3): S3Sink, NewS3Sink(), SinkConfig

### Community 33 - "Community 33"
Cohesion: 0.33
Nodes (1): SourceState

### Community 34 - "Community 34"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 35 - "Community 35"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 36 - "Community 36"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 37 - "Community 37"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 38 - "Community 38"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 40 - "Community 40"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **199 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+194 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 33`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 11`, `Community 15`, `Community 17`, `Community 18`, `Community 22`, `Community 29`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 18`, `Community 20`, `Community 21`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 10`, `Community 12`, `Community 14`, `Community 15`, `Community 17`, `Community 18`, `Community 21`, `Community 23`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Are the 250 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 250 INFERRED edges - model-reasoned connections that need verification._
- **Are the 163 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 163 INFERRED edges - model-reasoned connections that need verification._
- **Are the 93 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 93 INFERRED edges - model-reasoned connections that need verification._
- **Are the 47 inferred relationships involving `NewInMemoryStore()` (e.g. with `TestResolveInRouteNotFoundReturnsError()` and `TestResolveInRouteDenialIsDistinguishableFromNotFound()`) actually correct?**
  _`NewInMemoryStore()` has 47 INFERRED edges - model-reasoned connections that need verification._