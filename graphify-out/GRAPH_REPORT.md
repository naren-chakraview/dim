# Graph Report - phase6-m6.0  (2026-12-02)

## Corpus Check
- 307 files · ~457,074 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3057 nodes · 8438 edges · 39 communities detected
- Extraction: 52% EXTRACTED · 48% INFERRED · 0% AMBIGUOUS · INFERRED: 4050 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 38|Community 38]]
- [[_COMMUNITY_Community 41|Community 41]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 249 edges
2. `NewChannel()` - 150 edges
3. `contains()` - 80 edges
4. `NewExecutor()` - 47 edges
5. `b()` - 47 edges
6. `LoadRouteConfig()` - 46 edges
7. `rv()` - 46 edges
8. `NewInMemoryStore()` - 40 edges
9. `NewTracingProvider()` - 39 edges
10. `t()` - 38 edges

## Surprising Connections (you probably didn't know these)
- `TestExportInvalidFormat()` --calls--> `contains()`  [INFERRED]
  internal/lineage/export_test.go → cmd/dimd/e2e_test.go
- `NewIdempotentStep()` --calls--> `BenchmarkStepExecution()`  [INFERRED]
  internal/steps/idempotent.go → examples/bench/throughput_test.go
- `NewTranslateStep()` --calls--> `BenchmarkMessageThroughput()`  [INFERRED]
  internal/steps/translate.go → examples/bench/throughput_test.go
- `NewTranslateStep()` --calls--> `BenchmarkStepExecution()`  [INFERRED]
  internal/steps/translate.go → examples/bench/throughput_test.go
- `NewFilterStep()` --calls--> `BenchmarkMessageThroughput()`  [INFERRED]
  internal/steps/filter.go → examples/bench/throughput_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (472): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+464 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (220): BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), isVersionListResponse(), CalculateBackoff(), TestLogBasedCDCConfigValidation(), TestTriggerBasedCDCSourceCreation() (+212 more)

### Community 2 - "Community 2"
Cohesion: 0.03
Nodes (177): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+169 more)

### Community 3 - "Community 3"
Cohesion: 0.03
Nodes (114): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), namedImportResolver, SourceAuthSpec, NewDatabaseSourceWithDomain(), contains(), findSubstringIndex() (+106 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (80): AMQPSink, NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, loadRoute(), TestClaimCheckCleanup(), TestClaimCheckVerificationFailure(), marshalPayload() (+72 more)

### Community 5 - "Community 5"
Cohesion: 0.03
Nodes (110): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+102 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (93): NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota(), TestUsageUtilization() (+85 more)

### Community 7 - "Community 7"
Cohesion: 0.04
Nodes (60): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), PostgresLineageBackend, Export(), exportCSV() (+52 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (61): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+53 more)

### Community 9 - "Community 9"
Cohesion: 0.04
Nodes (87): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+79 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (65): mockRegistries(), TestApicurioMalformedResponseIsError(), TestApicurioResultsCarryGroupAndUpdated(), TestOpenLineageMalformedResponseIsError(), TestSearchDomainFilterAppliesToProducts(), TestSearchDomainFilterExcludesOtherDomains(), TestSearchDomainFilterReturnsContractsInDomain(), TestSearchNoFiltersReturnsBothKinds() (+57 more)

### Community 11 - "Community 11"
Cohesion: 0.05
Nodes (76): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+68 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (53): TestCatalogCommand(), Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry (+45 more)

### Community 13 - "Community 13"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 14 - "Community 14"
Cohesion: 0.06
Nodes (49): RouteData, StudioServer, YAMLNodeWrapper, TestRoundTripPreservesOrderAndComments(), fakeViewer(), getLive(), TestLiveRejectsWrongMethod(), TestLiveReportsRouteNotInViewer() (+41 more)

### Community 15 - "Community 15"
Cohesion: 0.07
Nodes (48): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+40 more)

### Community 16 - "Community 16"
Cohesion: 0.08
Nodes (33): DefaultConfig(), FromRouteConfig(), Serve(), startMetricsServer(), truncateVersion(), HTTPSource, convertAttributesToClaims(), generateHTTPCorrelationID() (+25 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 18 - "Community 18"
Cohesion: 0.09
Nodes (34): failStep, passStep, recordingObserver, TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp(), Message (+26 more)

### Community 19 - "Community 19"
Cohesion: 0.07
Nodes (33): collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite(), TestPollerSkipsEmptyFile(), luhn_check(), malloc(), read_string(), transform_phone() (+25 more)

### Community 20 - "Community 20"
Cohesion: 0.1
Nodes (23): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewApicurioClient(), TestLoadRegistryBackedContract(), NewMockRegistry(), TestMockRegistryDefaultGroup() (+15 more)

### Community 21 - "Community 21"
Cohesion: 0.07
Nodes (26): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+18 more)

### Community 22 - "Community 22"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 23 - "Community 23"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 24 - "Community 24"
Cohesion: 0.11
Nodes (20): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+12 more)

### Community 25 - "Community 25"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 26 - "Community 26"
Cohesion: 0.16
Nodes (8): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), DebeziumEvent, LogBasedCDCConfig, LogBasedCDCSource, Source

### Community 27 - "Community 27"
Cohesion: 0.24
Nodes (5): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig

### Community 28 - "Community 28"
Cohesion: 0.33
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 29 - "Community 29"
Cohesion: 0.23
Nodes (5): extractStepSchemaFromFull(), fetchRouteSchema(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 30 - "Community 30"
Cohesion: 0.27
Nodes (2): DatabaseSource, SourceConfig

### Community 31 - "Community 31"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 32 - "Community 32"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 33 - "Community 33"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 34 - "Community 34"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 35 - "Community 35"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 36 - "Community 36"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 38 - "Community 38"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **184 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+179 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 30`** (10 nodes): `DatabaseSource`, `.Close()`, `.GetLastPollTime()`, `.GetWatermark()`, `.HealthCheck()`, `.poll()`, `.SetWatermark()`, `.Start()`, `SourceConfig`, `database_source.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 4`, `Community 7`, `Community 10`, `Community 11`, `Community 12`, `Community 21`, `Community 26`, `Community 27`, `Community 30`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 13`, `Community 14`, `Community 16`, `Community 19`, `Community 22`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Why does `NewChannel()` connect `Community 1` to `Community 2`, `Community 3`, `Community 6`, `Community 11`, `Community 15`, `Community 19`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Are the 247 inferred relationships involving `NewMessage()` (e.g. with `TestRecordLineage()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 247 INFERRED edges - model-reasoned connections that need verification._
- **Are the 149 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 149 INFERRED edges - model-reasoned connections that need verification._
- **Are the 79 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 79 INFERRED edges - model-reasoned connections that need verification._
- **Are the 45 inferred relationships involving `NewExecutor()` (e.g. with `TestWiretapIntegrationWithExecutor()` and `TestFileSinkIntegrationEndToEnd()`) actually correct?**
  _`NewExecutor()` has 45 INFERRED edges - model-reasoned connections that need verification._