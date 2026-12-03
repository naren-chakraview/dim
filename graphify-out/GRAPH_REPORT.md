# Graph Report - m71-review  (2026-12-02)

## Corpus Check
- 316 files · ~461,853 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3120 nodes · 8660 edges · 38 communities detected
- Extraction: 52% EXTRACTED · 48% INFERRED · 0% AMBIGUOUS · INFERRED: 4170 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 37|Community 37]]
- [[_COMMUNITY_Community 40|Community 40]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 250 edges
2. `NewChannel()` - 156 edges
3. `contains()` - 84 edges
4. `NewExecutor()` - 48 edges
5. `b()` - 47 edges
6. `LoadRouteConfig()` - 46 edges
7. `rv()` - 46 edges
8. `NewInMemoryStore()` - 43 edges
9. `NewTracingProvider()` - 39 edges
10. `t()` - 38 edges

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
Nodes (471): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+463 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (226): BenchmarkAMQPMessageConversion(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig, isVersionListResponse() (+218 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (136): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), mockRegistries(), TestApicurioMalformedResponseIsError(), TestApicurioResultsCarryGroupAndUpdated(), TestOpenLineageMalformedResponseIsError(), TestSearchDomainFilterAppliesToProducts() (+128 more)

### Community 3 - "Community 3"
Cohesion: 0.03
Nodes (170): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+162 more)

### Community 4 - "Community 4"
Cohesion: 0.03
Nodes (129): namedImportResolver, SourceAuthSpec, newDeadLetters(), failingEndpoint(), startBridgedSink(), TestDeadLetterWithoutErrorPathIsReported(), TestDeliveredOutputDoesNotReachErrorPath(), TestFailedOutputDeliveryGoesToErrorPath() (+121 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (91): NewAlternativeRegistry(), AMQPSink, TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), loadRoute(), NewApicurioClient(), NewLogBasedCDCSource() (+83 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (111): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+103 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (69): TestClaimCheckCleanup(), TestClaimCheckMultipleAttachments(), TestClaimCheckOrderWithAttachmentWorkflow(), TestClaimCheckVerificationFailure(), marshalPayload(), NewClaimCheckStep(), ResolveClaimCheck(), TestClaimCheckCorrelationIDPreserved() (+61 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (63): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+55 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (60): DatabaseSource, NewDatabaseSource(), NewDatabaseSourceWithDomain(), SourceConfig, NewDeadLetterEnvelopeWithRetryAttempt(), DeadLetterEnvelope, boundSource, channelSink (+52 more)

### Community 10 - "Community 10"
Cohesion: 0.04
Nodes (87): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+79 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (60): NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota(), TestUsageUtilization() (+52 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (56): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+48 more)

### Community 13 - "Community 13"
Cohesion: 0.06
Nodes (65): Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions, TracingProvider, FindChildSpans() (+57 more)

### Community 14 - "Community 14"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 15 - "Community 15"
Cohesion: 0.06
Nodes (50): RouteData, StudioServer, YAMLNodeWrapper, StubPDP, TestRoundTripPreservesOrderAndComments(), fakeViewer(), getLive(), TestLiveRejectsWrongMethod() (+42 more)

### Community 16 - "Community 16"
Cohesion: 0.07
Nodes (48): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+40 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (46): DefaultConformanceSuite(), TestConformanceSuiteStructure(), TestConformanceTimeout(), TestDeterminismCheck(), TestErrorHandling(), TestMultipleArguments(), TestPluginConformance(), TestSummarizeResults() (+38 more)

### Community 18 - "Community 18"
Cohesion: 0.09
Nodes (31): TestHTTPCorrelationIDsAreUnique(), Serve(), startMetricsServer(), truncateVersion(), HTTPSource, convertAttributesToClaims(), generateHTTPCorrelationID(), NewHTTPSourceWithInboundAuth() (+23 more)

### Community 19 - "Community 19"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 20 - "Community 20"
Cohesion: 0.07
Nodes (28): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+20 more)

### Community 21 - "Community 21"
Cohesion: 0.14
Nodes (24): BuildExecutorForRoute(), GetOrderingMode(), GetWorkerCount(), IsOrderingRequired(), OrderingMode, ParseOrdering(), slowMockStep, BenchmarkOrdering() (+16 more)

### Community 22 - "Community 22"
Cohesion: 0.12
Nodes (19): ImpactQueryRequest, ImpactQueryResponse, BuildImpactIndex(), containsDynamicReferences(), ExtractAllReferences(), TestAddReference(), TestContainsDynamicReferences(), buildImpactSummary() (+11 more)

### Community 23 - "Community 23"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 24 - "Community 24"
Cohesion: 0.13
Nodes (8): DefaultConfig(), FromRouteConfig(), KafkaSource, NewKafkaSource(), NewKafkaSourceWithConfig(), NewKafkaSourceWithDomain(), SourceConfig, Config

### Community 25 - "Community 25"
Cohesion: 0.15
Nodes (12): isTruthy(), redactFields(), redactInNested(), redactPath(), AuthorizeStep, PDPContext, PDPDecisionRequest, PDPDecisionResponse (+4 more)

### Community 26 - "Community 26"
Cohesion: 0.21
Nodes (11): collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite(), TestPollerSkipsEmptyFile(), luhn_check(), malloc(), read_string(), transform_phone() (+3 more)

### Community 27 - "Community 27"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 28 - "Community 28"
Cohesion: 0.24
Nodes (5): AMQPSource, NewAMQPSource(), NewAMQPSourceWithConfig(), NewAMQPSourceWithDomain(), SourceConfig

### Community 29 - "Community 29"
Cohesion: 0.2
Nodes (8): Message, Metadata, Principal, ReplayEntry, a2a_check(), main(), mcp_check(), generateCorrelationID()

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (5): extractStepSchemaFromFull(), fetchRouteSchema(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 31 - "Community 31"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 32 - "Community 32"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 33 - "Community 33"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 34 - "Community 34"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 35 - "Community 35"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 37 - "Community 37"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 40 - "Community 40"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **187 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+182 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 33`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 14`, `Community 24`, `Community 28`, `Community 29`?**
  _High betweenness centrality (0.092) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 13`, `Community 15`, `Community 18`, `Community 19`, `Community 26`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Why does `NewChannel()` connect `Community 1` to `Community 3`, `Community 4`, `Community 5`, `Community 9`, `Community 11`, `Community 16`, `Community 21`, `Community 26`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Are the 248 inferred relationships involving `NewMessage()` (e.g. with `TestRecordLineage()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 248 INFERRED edges - model-reasoned connections that need verification._
- **Are the 155 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 155 INFERRED edges - model-reasoned connections that need verification._
- **Are the 83 inferred relationships involving `contains()` (e.g. with `TestExportInvalidFormat()` and `TestAuthorizeStepNewAuthorizeStepInvalidMode()`) actually correct?**
  _`contains()` has 83 INFERRED edges - model-reasoned connections that need verification._
- **Are the 46 inferred relationships involving `NewExecutor()` (e.g. with `TestWiretapIntegrationWithExecutor()` and `TestFileSinkIntegrationEndToEnd()`) actually correct?**
  _`NewExecutor()` has 46 INFERRED edges - model-reasoned connections that need verification._