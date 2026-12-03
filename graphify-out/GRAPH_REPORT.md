# Graph Report - ops-listeners  (2026-12-03)

## Corpus Check
- 372 files · ~494,293 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3522 nodes · 9933 edges · 44 communities detected
- Extraction: 51% EXTRACTED · 49% INFERRED · 0% AMBIGUOUS · INFERRED: 4838 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 42|Community 42]]
- [[_COMMUNITY_Community 43|Community 43]]
- [[_COMMUNITY_Community 46|Community 46]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 254 edges
2. `NewChannel()` - 167 edges
3. `contains()` - 102 edges
4. `NewInMemoryStore()` - 49 edges
5. `LoadRouteConfig()` - 48 edges
6. `NewExecutor()` - 48 edges
7. `b()` - 47 edges
8. `rv()` - 46 edges
9. `is()` - 44 edges
10. `NewResolver()` - 39 edges

## Surprising Connections (you probably didn't know these)
- `formatLabel()` --calls--> `split()`  [INFERRED]
  web/src/hooks/useSchemaForm.ts → cmd/brokerstub/main.go
- `TestExportNDJSON()` --calls--> `split()`  [INFERRED]
  internal/lineage/export_test.go → cmd/brokerstub/main.go
- `TestExportInvalidFormat()` --calls--> `contains()`  [INFERRED]
  internal/lineage/export_test.go → cmd/dimd/e2e_test.go
- `BenchmarkMessageThroughput()` --calls--> `NewTranslateStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/translate.go
- `BenchmarkMessageThroughput()` --calls--> `NewFilterStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/filter.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (479): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (226): TestAMQPSourceBasic(), TestAMQPSourceClose(), do(), fileVerdictText(), newAPI(), static(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential() (+218 more)

### Community 2 - "Community 2"
Cohesion: 0.03
Nodes (217): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+209 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (154): AMQPSink, BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, fetchRoutes(), loadRoute() (+146 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (149): TestCredentialComesFromTheSecretProvider(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), buildBrokerTokens(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheReachesClient(), TestBrokerSinkTokenEndToEnd() (+141 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (105): SourceAuthSpec, DatabaseSource, NewDatabaseSink(), NewDatabaseSource(), NewDatabaseSourceWithDomain(), SourceConfig, TestDatabaseSinkInsert(), TestDatabaseSinkUpsert() (+97 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (129): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+121 more)

### Community 7 - "Community 7"
Cohesion: 0.04
Nodes (68): TestConnectionRefusesLiteralCredentials(), Handler(), readBody(), readJSON(), requireToken(), routeJSON(), writeErr(), writeFailure() (+60 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (95): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+87 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (60): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), PostgresLineageBackend, Export(), exportCSV() (+52 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (75): JWTValidator, marshalPayload(), ResolveClaimCheck(), ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig (+67 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (74): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewApicurioClient(), ContractStore, SchemaDatasetFacet, SchemaField (+66 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (60): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+52 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (56): Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry, WASMRuntime (+48 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (59): DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs(), Options, recordAll() (+51 more)

### Community 15 - "Community 15"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 16 - "Community 16"
Cohesion: 0.07
Nodes (68): recorder, msgWithCorrelation(), newRecorder(), sinkFor(), status(), TestHTTPSinkConfiguredMethodHeadersAndBearer(), TestHTTPSinkDoesNotRetryPermanentStatus(), TestHTTPSinkGivesUpAfterMaxAttempts() (+60 more)

### Community 17 - "Community 17"
Cohesion: 0.05
Nodes (44): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+36 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (43): TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState, newMemState() (+35 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 20 - "Community 20"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 21 - "Community 21"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (18): cachedToken, fakeBroker, Options, ReauthRequiredError, tokenResponse, NewClient(), newTestClient(), TestFreshBypassesCache() (+10 more)

### Community 23 - "Community 23"
Cohesion: 0.12
Nodes (19): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+11 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.15
Nodes (12): isTruthy(), redactFields(), redactInNested(), redactPath(), AuthorizeStep, PDPContext, PDPDecisionRequest, PDPDecisionResponse (+4 more)

### Community 26 - "Community 26"
Cohesion: 0.21
Nodes (11): collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite(), TestPollerSkipsEmptyFile(), luhn_check(), malloc(), read_string(), transform_phone() (+3 more)

### Community 27 - "Community 27"
Cohesion: 0.16
Nodes (8): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), DebeziumEvent, LogBasedCDCConfig, LogBasedCDCSource, Source

### Community 28 - "Community 28"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 29 - "Community 29"
Cohesion: 0.24
Nodes (5): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 31 - "Community 31"
Cohesion: 0.22
Nodes (8): Message, Metadata, Principal, ReplayEntry, a2a_check(), main(), mcp_check(), generateCorrelationID()

### Community 32 - "Community 32"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 33 - "Community 33"
Cohesion: 0.32
Nodes (1): KafkaSink

### Community 34 - "Community 34"
Cohesion: 0.29
Nodes (5): rpcError, rpcRequest, rpcResponse, tool, toolCall

### Community 35 - "Community 35"
Cohesion: 0.33
Nodes (1): SourceState

### Community 36 - "Community 36"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 37 - "Community 37"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 38 - "Community 38"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 39 - "Community 39"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 40 - "Community 40"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 42 - "Community 42"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 43 - "Community 43"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 46 - "Community 46"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **209 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+204 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 33`** (8 nodes): `KafkaSink`, `.Close()`, `.dimMessageToKafkaMessage()`, `.GetMetrics()`, `.HealthCheck()`, `.recordError()`, `.Start()`, `.Write()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 46`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 2` to `Community 1`, `Community 3`, `Community 5`, `Community 6`, `Community 9`, `Community 13`, `Community 17`, `Community 18`, `Community 27`, `Community 29`, `Community 31`?**
  _High betweenness centrality (0.069) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 14`, `Community 15`, `Community 16`, `Community 20`, `Community 26`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 14`, `Community 18`, `Community 22`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Are the 252 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 252 INFERRED edges - model-reasoned connections that need verification._
- **Are the 166 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 166 INFERRED edges - model-reasoned connections that need verification._
- **Are the 101 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 101 INFERRED edges - model-reasoned connections that need verification._
- **Are the 48 inferred relationships involving `NewInMemoryStore()` (e.g. with `TestResolveInRouteNotFoundReturnsError()` and `TestResolveInRouteDenialIsDistinguishableFromNotFound()`) actually correct?**
  _`NewInMemoryStore()` has 48 INFERRED edges - model-reasoned connections that need verification._