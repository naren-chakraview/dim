# Graph Report - m86-read-tools  (2026-12-03)

## Corpus Check
- 390 files · ~505,432 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3637 nodes · 10290 edges · 44 communities detected
- Extraction: 51% EXTRACTED · 49% INFERRED · 0% AMBIGUOUS · INFERRED: 5021 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 42|Community 42]]
- [[_COMMUNITY_Community 45|Community 45]]
- [[_COMMUNITY_Community 46|Community 46]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 257 edges
2. `NewChannel()` - 174 edges
3. `contains()` - 106 edges
4. `NewInMemoryStore()` - 49 edges
5. `LoadRouteConfig()` - 49 edges
6. `NewExecutor()` - 48 edges
7. `b()` - 47 edges
8. `rv()` - 46 edges
9. `is()` - 44 edges
10. `do()` - 42 edges

## Surprising Connections (you probably didn't know these)
- `TestExportNDJSON()` --calls--> `split()`  [INFERRED]
  internal/lineage/export_test.go → cmd/brokerstub/main.go
- `TestExportInvalidFormat()` --calls--> `contains()`  [INFERRED]
  internal/lineage/export_test.go → cmd/dimd/e2e_test.go
- `NewIdempotentStep()` --calls--> `BenchmarkStepExecution()`  [INFERRED]
  internal/steps/idempotent.go → examples/bench/throughput_test.go
- `NewTranslateStep()` --calls--> `BenchmarkMessageThroughput()`  [INFERRED]
  internal/steps/translate.go → examples/bench/throughput_test.go
- `NewTranslateStep()` --calls--> `BenchmarkStepExecution()`  [INFERRED]
  internal/steps/translate.go → examples/bench/throughput_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (479): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (248): BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig (+240 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (226): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+218 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (193): TestCredentialComesFromTheSecretProvider(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker() (+185 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (109): AMQPSource, do(), fileVerdictText(), newAPI(), static(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential(), TestMCPListsTheOperations() (+101 more)

### Community 5 - "Community 5"
Cohesion: 0.03
Nodes (108): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), FileSink, collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite() (+100 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (93): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+85 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (106): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+98 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (66): NewAlternativeRegistry(), AMQPSink, TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewApicurioClient(), TestLoadRegistryBackedContract(), liveRoute (+58 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (64): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+56 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (93): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+85 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (66): TestConnectionRefusesLiteralCredentials(), Handler(), readBody(), readJSON(), requireToken(), routeJSON(), writeErr(), writeFailure() (+58 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (73): gv(), split(), Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions (+65 more)

### Community 13 - "Community 13"
Cohesion: 0.04
Nodes (57): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+49 more)

### Community 14 - "Community 14"
Cohesion: 0.06
Nodes (56): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+48 more)

### Community 15 - "Community 15"
Cohesion: 0.03
Nodes (55): Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry, WASMRuntime (+47 more)

### Community 16 - "Community 16"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 18 - "Community 18"
Cohesion: 0.06
Nodes (29): DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs(), Options, purgeRecordsLoop() (+21 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 20 - "Community 20"
Cohesion: 0.09
Nodes (34): failStep, passStep, recordingObserver, TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp(), Message (+26 more)

### Community 21 - "Community 21"
Cohesion: 0.07
Nodes (25): fetchRoutes(), loadRoute(), cachedToken, Client, Options, ReauthRequiredError, tokenResponse, mockRegistries() (+17 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 23 - "Community 23"
Cohesion: 0.09
Nodes (29): Message, Metadata, Principal, ReplayEntry, bearerTransport, a2a_check(), main(), mcp_check() (+21 more)

### Community 24 - "Community 24"
Cohesion: 0.07
Nodes (29): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+21 more)

### Community 25 - "Community 25"
Cohesion: 0.12
Nodes (19): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+11 more)

### Community 26 - "Community 26"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 27 - "Community 27"
Cohesion: 0.13
Nodes (11): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, TestOpenLineageDeadLetterBufferFull(), TestOpenLineageDeadLetterNilChannel() (+3 more)

### Community 28 - "Community 28"
Cohesion: 0.15
Nodes (16): channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, attachRecorder(), recordPolicies() (+8 more)

### Community 29 - "Community 29"
Cohesion: 0.15
Nodes (12): isTruthy(), redactFields(), redactInNested(), redactPath(), AuthorizeStep, PDPContext, PDPDecisionRequest, PDPDecisionResponse (+4 more)

### Community 30 - "Community 30"
Cohesion: 0.17
Nodes (11): Checker, get(), TestDrainingIsNotReadyButStaysLive(), TestLivenessIgnoresTheDatabase(), TestReadyBoundsAHungDatabaseCheck(), TestReadyFailsWhenDatabaseUnreachableAndHidesTheCause(), TestReadyFollowsTheRealInstanceDatabase(), TestReadyWhenRunningAndDatabaseAnswers() (+3 more)

### Community 31 - "Community 31"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 32 - "Community 32"
Cohesion: 0.21
Nodes (4): KafkaSink, NewKafkaSink(), NewKafkaSinkWithConfig(), SinkConfig

### Community 33 - "Community 33"
Cohesion: 0.24
Nodes (3): DatabaseSource, NewDatabaseSourceWithDomain(), SourceConfig

### Community 34 - "Community 34"
Cohesion: 0.33
Nodes (1): SourceState

### Community 35 - "Community 35"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 36 - "Community 36"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 37 - "Community 37"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 38 - "Community 38"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 39 - "Community 39"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 41 - "Community 41"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 42 - "Community 42"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 45 - "Community 45"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 46 - "Community 46"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **217 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+212 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 34`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 45`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 46`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 33`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 8`, `Community 9`, `Community 14`, `Community 15`, `Community 16`, `Community 23`, `Community 28`?**
  _High betweenness centrality (0.082) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 18`, `Community 22`, `Community 27`, `Community 30`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Why does `NewChannel()` connect `Community 1` to `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 14`, `Community 17`, `Community 28`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Are the 255 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 255 INFERRED edges - model-reasoned connections that need verification._
- **Are the 173 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 173 INFERRED edges - model-reasoned connections that need verification._
- **Are the 105 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 105 INFERRED edges - model-reasoned connections that need verification._
- **Are the 48 inferred relationships involving `NewInMemoryStore()` (e.g. with `TestResolveInRouteNotFoundReturnsError()` and `TestResolveInRouteDenialIsDistinguishableFromNotFound()`) actually correct?**
  _`NewInMemoryStore()` has 48 INFERRED edges - model-reasoned connections that need verification._