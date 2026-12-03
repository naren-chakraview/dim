# Graph Report - phase7-m7.4  (2026-12-02)

## Corpus Check
- 331 files · ~473,699 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3260 nodes · 9147 edges · 36 communities detected
- Extraction: 52% EXTRACTED · 48% INFERRED · 0% AMBIGUOUS · INFERRED: 4419 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 35|Community 35]]
- [[_COMMUNITY_Community 38|Community 38]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 252 edges
2. `NewChannel()` - 163 edges
3. `contains()` - 91 edges
4. `NewExecutor()` - 48 edges
5. `NewInMemoryStore()` - 47 edges
6. `b()` - 47 edges
7. `LoadRouteConfig()` - 46 edges
8. `rv()` - 46 edges
9. `NewTracingProvider()` - 39 edges
10. `is()` - 38 edges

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
Nodes (472): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+464 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (251): BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), isVersionListResponse(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerSinkTokenEndToEnd() (+243 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (154): brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), namedImportResolver, SourceAuthSpec, NewDatabaseSourceWithDomain(), SourceConfig (+146 more)

### Community 3 - "Community 3"
Cohesion: 0.03
Nodes (176): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+168 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (112): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), NewClient() (+104 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (90): AMQPSink, NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing() (+82 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (111): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+103 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (90): NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota(), TestUsageUtilization() (+82 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (61): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+53 more)

### Community 9 - "Community 9"
Cohesion: 0.04
Nodes (56): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+48 more)

### Community 10 - "Community 10"
Cohesion: 0.06
Nodes (71): failStep, passStep, recordingObserver, recorder, msgWithCorrelation(), newRecorder(), sinkFor(), status() (+63 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (78): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+70 more)

### Community 12 - "Community 12"
Cohesion: 0.05
Nodes (74): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+66 more)

### Community 13 - "Community 13"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 14 - "Community 14"
Cohesion: 0.03
Nodes (50): isTruthy(), redactFields(), redactInNested(), redactPath(), Evaluator, FunctionDef, FunctionImpl, FunctionType (+42 more)

### Community 15 - "Community 15"
Cohesion: 0.04
Nodes (48): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), loadRoute(), cachedToken, Client (+40 more)

### Community 16 - "Community 16"
Cohesion: 0.05
Nodes (52): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+44 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (41): TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), marshalPayload(), ResolveClaimCheck(), DefaultConfig(), FromRouteConfig(), Config, Config (+33 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (49): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+41 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 20 - "Community 20"
Cohesion: 0.09
Nodes (31): TestHTTPCorrelationIDsAreUnique(), Serve(), startMetricsServer(), truncateVersion(), HTTPSource, convertAttributesToClaims(), generateHTTPCorrelationID(), NewHTTPSourceWithInboundAuth() (+23 more)

### Community 21 - "Community 21"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 22 - "Community 22"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 23 - "Community 23"
Cohesion: 0.11
Nodes (20): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+12 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.21
Nodes (4): KafkaSink, NewKafkaSink(), NewKafkaSinkWithConfig(), SinkConfig

### Community 26 - "Community 26"
Cohesion: 0.24
Nodes (5): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig

### Community 27 - "Community 27"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 28 - "Community 28"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 29 - "Community 29"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 30 - "Community 30"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 31 - "Community 31"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 32 - "Community 32"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 33 - "Community 33"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 35 - "Community 35"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 38 - "Community 38"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **196 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+191 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 31`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 8`, `Community 12`, `Community 17`, `Community 26`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Why does `LoadRouteConfig()` connect `Community 11` to `Community 1`, `Community 2`, `Community 5`, `Community 6`, `Community 9`, `Community 16`, `Community 19`, `Community 23`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 17`, `Community 20`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Are the 250 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 250 INFERRED edges - model-reasoned connections that need verification._
- **Are the 162 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 162 INFERRED edges - model-reasoned connections that need verification._
- **Are the 90 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 90 INFERRED edges - model-reasoned connections that need verification._
- **Are the 46 inferred relationships involving `NewExecutor()` (e.g. with `TestWiretapIntegrationWithExecutor()` and `TestFileSinkIntegrationEndToEnd()`) actually correct?**
  _`NewExecutor()` has 46 INFERRED edges - model-reasoned connections that need verification._