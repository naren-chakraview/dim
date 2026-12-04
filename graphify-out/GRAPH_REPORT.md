# Graph Report - record-store  (2026-12-03)

## Corpus Check
- 385 files · ~502,955 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3605 nodes · 10182 edges · 43 communities detected
- Extraction: 51% EXTRACTED · 49% INFERRED · 0% AMBIGUOUS · INFERRED: 4959 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 44|Community 44]]
- [[_COMMUNITY_Community 45|Community 45]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 257 edges
2. `NewChannel()` - 174 edges
3. `contains()` - 103 edges
4. `NewInMemoryStore()` - 49 edges
5. `LoadRouteConfig()` - 49 edges
6. `NewExecutor()` - 48 edges
7. `b()` - 47 edges
8. `rv()` - 46 edges
9. `is()` - 44 edges
10. `do()` - 41 edges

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
Nodes (481): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+473 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (257): BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig (+249 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (185): TestCredentialComesFromTheSecretProvider(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerMaxCacheConfig() (+177 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (209): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+201 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (130): IntentSignals, TestConnectionRefusesLiteralCredentials(), SourceAuthSpec, applyIntentToTemplate(), buildReasoning(), contractEnforcedTemplate(), extractIntentSignals(), getTemplateByShape() (+122 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (110): fetchRoutes(), loadRoute(), cachedToken, Client, fakeBroker, Options, ReauthRequiredError, TestBrokerAndStaticBearerConflict() (+102 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (122): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+114 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (67): NewAlternativeRegistry(), AMQPSink, AMQPSource, do(), fileVerdictText(), newAPI(), static(), TestCredentialRotationTakesEffectWithoutRestart() (+59 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (91): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), MCPOperation, MCPServer, OperationSchema (+83 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (61): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+53 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (55): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), PostgresLineageBackend, Export(), exportCSV() (+47 more)

### Community 11 - "Community 11"
Cohesion: 0.06
Nodes (59): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), DefaultConfig() (+51 more)

### Community 12 - "Community 12"
Cohesion: 0.06
Nodes (71): failStep, passStep, recordingObserver, recorder, msgWithCorrelation(), newRecorder(), sinkFor(), status() (+63 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (56): NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota(), TestUsageUtilization() (+48 more)

### Community 14 - "Community 14"
Cohesion: 0.03
Nodes (46): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), TestTriggerCDCWatermarkTracking() (+38 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (58): TestClaimCheckCleanup(), TestClaimCheckMultipleAttachments(), TestClaimCheckOrderWithAttachmentWorkflow(), TestClaimCheckVerificationFailure(), marshalPayload(), NewClaimCheckStep(), ResolveClaimCheck(), TestClaimCheckCorrelationIDPreserved() (+50 more)

### Community 16 - "Community 16"
Cohesion: 0.05
Nodes (38): attachViewer(), debugExposed(), exitResult, listenerAddrs(), Options, purgeRecordsLoop(), recordAll(), reloadState (+30 more)

### Community 17 - "Community 17"
Cohesion: 0.05
Nodes (44): RouteData, StudioServer, YAMLNodeWrapper, TestDebugListenerServesDebugOnly(), NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult() (+36 more)

### Community 18 - "Community 18"
Cohesion: 0.08
Nodes (47): Principal, Span, SpanEvent, SpanStreamer, stepError, TracingProvider, contains(), TestIntegration_FullTraceTailWorkflow() (+39 more)

### Community 19 - "Community 19"
Cohesion: 0.04
Nodes (36): isTruthy(), redactFields(), redactInNested(), redactPath(), deepEqual(), TestJSONataLibrarySpike(), RetentionPolicy, RetentionResolver (+28 more)

### Community 20 - "Community 20"
Cohesion: 0.06
Nodes (51): JWTValidator, TestHTTPCorrelationIDsAreUnique(), HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth, convertAttributesToClaims() (+43 more)

### Community 21 - "Community 21"
Cohesion: 0.08
Nodes (43): TestDisableMissingRouteIsNotFound(), TestFileLoadDoesNotReenableDisabledRoute(), TestPutRouteVersionsAndReenables(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess(), TestMetricsCollector_Disable() (+35 more)

### Community 22 - "Community 22"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 23 - "Community 23"
Cohesion: 0.07
Nodes (29): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+21 more)

### Community 24 - "Community 24"
Cohesion: 0.11
Nodes (20): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+12 more)

### Community 25 - "Community 25"
Cohesion: 0.14
Nodes (23): GetOrderingMode(), GetWorkerCount(), IsOrderingRequired(), OrderingMode, ParseOrdering(), slowMockStep, BenchmarkOrdering(), TestBackwardCompatibility() (+15 more)

### Community 26 - "Community 26"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 27 - "Community 27"
Cohesion: 0.15
Nodes (16): channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, attachRecorder(), recordPolicies() (+8 more)

### Community 28 - "Community 28"
Cohesion: 0.23
Nodes (10): WASMRuntime, fromWasmInt64(), NewWASMRuntime(), readWasmBinary(), TestWASMCallingConvention(), TestWASMFunctionInRegistry(), TestWASMRuntimeInit(), TestWASMRuntimeModuleLoading() (+2 more)

### Community 29 - "Community 29"
Cohesion: 0.21
Nodes (4): KafkaSink, NewKafkaSink(), NewKafkaSinkWithConfig(), SinkConfig

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 31 - "Community 31"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 32 - "Community 32"
Cohesion: 0.29
Nodes (5): rpcError, rpcRequest, rpcResponse, tool, toolCall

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

### Community 41 - "Community 41"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 44 - "Community 44"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 45 - "Community 45"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **216 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+211 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 33`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 44`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 45`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 10`, `Community 11`, `Community 14`, `Community 15`, `Community 16`, `Community 19`, `Community 27`?**
  _High betweenness centrality (0.071) - this node is a cross-community bridge._
- **Why does `NewChannel()` connect `Community 1` to `Community 2`, `Community 5`, `Community 11`, `Community 13`, `Community 14`, `Community 16`, `Community 20`, `Community 27`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 11`, `Community 16`, `Community 21`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Are the 255 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 255 INFERRED edges - model-reasoned connections that need verification._
- **Are the 173 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 173 INFERRED edges - model-reasoned connections that need verification._
- **Are the 102 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 102 INFERRED edges - model-reasoned connections that need verification._
- **Are the 48 inferred relationships involving `NewInMemoryStore()` (e.g. with `TestResolveInRouteNotFoundReturnsError()` and `TestResolveInRouteDenialIsDistinguishableFromNotFound()`) actually correct?**
  _`NewInMemoryStore()` has 48 INFERRED edges - model-reasoned connections that need verification._