# Graph Report - phase6-m6.0  (2026-12-02)

## Corpus Check
- 301 files · ~451,641 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3002 nodes · 8258 edges · 37 communities detected
- Extraction: 52% EXTRACTED · 48% INFERRED · 0% AMBIGUOUS · INFERRED: 3955 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 36|Community 36]]
- [[_COMMUNITY_Community 39|Community 39]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 249 edges
2. `NewChannel()` - 146 edges
3. `contains()` - 73 edges
4. `NewExecutor()` - 47 edges
5. `b()` - 47 edges
6. `rv()` - 46 edges
7. `LoadRouteConfig()` - 44 edges
8. `NewTracingProvider()` - 39 edges
9. `t()` - 38 edges
10. `NewInMemoryStore()` - 37 edges

## Surprising Connections (you probably didn't know these)
- `TestExportInvalidFormat()` --calls--> `contains()`  [INFERRED]
  internal/lineage/export_test.go → cmd/dimd/e2e_test.go
- `BenchmarkStepExecution()` --calls--> `NewIdempotentStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/idempotent.go
- `BenchmarkMessageThroughput()` --calls--> `NewTranslateStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/translate.go
- `BenchmarkStepExecution()` --calls--> `NewTranslateStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/translate.go
- `BenchmarkMessageThroughput()` --calls--> `NewFilterStep()`  [INFERRED]
  examples/bench/throughput_test.go → internal/steps/filter.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (470): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+462 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (221): BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, isVersionListResponse() (+213 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (134): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), namedImportResolver, contains(), findSubstringIndex(), TestScenario_AuditTrailForCrossDomain(), TestScenario_DomainIsolation() (+126 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (115): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+107 more)

### Community 4 - "Community 4"
Cohesion: 0.03
Nodes (147): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+139 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (72): AMQPSink, loadRoute(), NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), TestClaimCheckCleanup(), TestClaimCheckMultipleAttachments() (+64 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (92): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), MCPOperation, MCPServer, OperationSchema (+84 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (60): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+52 more)

### Community 8 - "Community 8"
Cohesion: 0.04
Nodes (87): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+79 more)

### Community 9 - "Community 9"
Cohesion: 0.04
Nodes (59): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), PostgresLineageBackend, Export(), exportCSV() (+51 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (58): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig, DatabaseSource, NewDatabaseSourceWithDomain(), SourceConfig (+50 more)

### Community 11 - "Community 11"
Cohesion: 0.05
Nodes (75): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+67 more)

### Community 12 - "Community 12"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 13 - "Community 13"
Cohesion: 0.06
Nodes (74): IntentSignals, applyIntentToTemplate(), buildReasoning(), contractEnforcedTemplate(), extractIntentSignals(), getTemplateByShape(), identifyPlaceholders(), inferTemplateShape() (+66 more)

### Community 14 - "Community 14"
Cohesion: 0.06
Nodes (41): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), mockRegistries(), TestApicurioMalformedResponseIsError(), TestApicurioResultsCarryGroupAndUpdated(), TestOpenLineageMalformedResponseIsError() (+33 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (38): collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite(), TestPollerSkipsEmptyFile(), HTTPSource, convertAttributesToClaims(), generateHTTPCorrelationID(), luhn_check() (+30 more)

### Community 16 - "Community 16"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 17 - "Community 17"
Cohesion: 0.09
Nodes (35): failStep, passStep, recordingObserver, Ga(), TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp() (+27 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (26): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+18 more)

### Community 19 - "Community 19"
Cohesion: 0.08
Nodes (26): RouteData, StudioServer, YAMLNodeWrapper, TestRoundTripPreservesOrderAndComments(), singleRouteName(), StartServer(), TestStudioEndToEnd(), TestYAMLRoundTripIntegration() (+18 more)

### Community 20 - "Community 20"
Cohesion: 0.07
Nodes (26): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+18 more)

### Community 21 - "Community 21"
Cohesion: 0.16
Nodes (23): getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess(), TestMetricsCollector_Disable(), TestMetricsCollector_GetMetrics_PrometheusFormat(), TestMetricsCollector_LatencyAverage(), TestMetricsCollector_LatencyPercentiles() (+15 more)

### Community 22 - "Community 22"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 23 - "Community 23"
Cohesion: 0.12
Nodes (19): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+11 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.18
Nodes (20): JWTValidator, CreateTestToken(), ExtractBearerToken(), ExtractPrincipalFromHeader(), NewJWTValidator(), parseRSAPublicKey(), TestCreateTestToken(), TestExtractBearerToken() (+12 more)

### Community 26 - "Community 26"
Cohesion: 0.13
Nodes (8): DefaultConfig(), FromRouteConfig(), KafkaSource, NewKafkaSource(), NewKafkaSourceWithConfig(), NewKafkaSourceWithDomain(), SourceConfig, Config

### Community 27 - "Community 27"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 28 - "Community 28"
Cohesion: 0.23
Nodes (5): extractStepSchemaFromFull(), fetchRouteSchema(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 29 - "Community 29"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

### Community 30 - "Community 30"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 31 - "Community 31"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 32 - "Community 32"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 33 - "Community 33"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 34 - "Community 34"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 36 - "Community 36"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 39 - "Community 39"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **182 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+177 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 32`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 9`, `Community 10`, `Community 11`, `Community 20`, `Community 26`?**
  _High betweenness centrality (0.105) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 13` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 15`, `Community 18`, `Community 19`, `Community 21`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Why does `copy()` connect `Community 1` to `Community 0`, `Community 2`, `Community 5`, `Community 8`, `Community 17`, `Community 21`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Are the 247 inferred relationships involving `NewMessage()` (e.g. with `TestRecordLineage()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 247 INFERRED edges - model-reasoned connections that need verification._
- **Are the 145 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 145 INFERRED edges - model-reasoned connections that need verification._
- **Are the 72 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 72 INFERRED edges - model-reasoned connections that need verification._
- **Are the 45 inferred relationships involving `NewExecutor()` (e.g. with `TestWiretapIntegrationWithExecutor()` and `TestFileSinkIntegrationEndToEnd()`) actually correct?**
  _`NewExecutor()` has 45 INFERRED edges - model-reasoned connections that need verification._