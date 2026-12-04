# Graph Report - m91-functions  (2026-12-03)

## Corpus Check
- 404 files · ~514,532 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3734 nodes · 11034 edges · 41 communities detected
- Extraction: 49% EXTRACTED · 51% INFERRED · 0% AMBIGUOUS · INFERRED: 5627 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 42|Community 42]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 257 edges
2. `NewChannel()` - 174 edges
3. `contains()` - 113 edges
4. `is()` - 59 edges
5. `NewInMemoryStore()` - 49 edges
6. `LoadRouteConfig()` - 49 edges
7. `NewExecutor()` - 48 edges
8. `b()` - 47 edges
9. `rv()` - 46 edges
10. `do()` - 43 edges

## Surprising Connections (you probably didn't know these)
- `ParseTrust()` --calls--> `split()`  [INFERRED]
  internal/functions/trust.go → cmd/brokerstub/main.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go
- `TestManifestRefusals()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go
- `TestSchemaReferencesMustBeCanonical()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go
- `ParseVersion()` --calls--> `split()`  [INFERRED]
  internal/functions/manifest.go → cmd/brokerstub/main.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (479): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (275): BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig (+267 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (161): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), DefaultConformanceSuite(), SummarizeResults(), TestConformanceSuiteStructure(), TestConformanceTimeout() (+153 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (167): TestCredentialComesFromTheSecretProvider(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), namedImportResolver, SourceAuthSpec, contains() (+159 more)

### Community 4 - "Community 4"
Cohesion: 0.03
Nodes (175): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+167 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (128): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+120 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (120): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+112 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (74): NewAlternativeRegistry(), AMQPSink, TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewApicurioClient(), NewLogBasedCDCSource(), TestDebeziumEventParsing() (+66 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (90): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+82 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (81): NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), envOr(), ResolverFromEnv() (+73 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (93): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+85 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (60): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+52 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (54): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), DatabaseSource, NewDatabaseSourceWithDomain(), SourceConfig (+46 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (56): init(), serveAgent(), ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig, DefaultConfig() (+48 more)

### Community 14 - "Community 14"
Cohesion: 0.05
Nodes (63): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+55 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (58): AMQPSource, do(), fileVerdictText(), newAPI(), static(), TestConnectionRefusesLiteralCredentials(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential() (+50 more)

### Community 16 - "Community 16"
Cohesion: 0.04
Nodes (54): RouteData, StudioServer, YAMLNodeWrapper, TestDebugListenerServesDebugOnly(), NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult() (+46 more)

### Community 17 - "Community 17"
Cohesion: 0.07
Nodes (58): failStep, passStep, recordingObserver, newRecorder(), TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp() (+50 more)

### Community 18 - "Community 18"
Cohesion: 0.04
Nodes (42): TestCatalogCommand(), Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry (+34 more)

### Community 19 - "Community 19"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 20 - "Community 20"
Cohesion: 0.07
Nodes (48): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+40 more)

### Community 21 - "Community 21"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 22 - "Community 22"
Cohesion: 0.08
Nodes (24): fetchRoutes(), loadRoute(), cachedToken, Client, Options, ReauthRequiredError, tokenResponse, mockRegistries() (+16 more)

### Community 23 - "Community 23"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 24 - "Community 24"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 25 - "Community 25"
Cohesion: 0.07
Nodes (30): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, IdempotentSpec (+22 more)

### Community 26 - "Community 26"
Cohesion: 0.11
Nodes (30): TestFixtureValidationMissingInput(), TestFixtureValidationMissingName(), TestFixtureValidationNoExpectation(), LoadFixturesFromDirectory(), LoadFixturesFromFile(), TestFixtureWithDroppedExpectation(), TestFixtureWithErrorExpectation(), TestLoadFixturesFromDirectory() (+22 more)

### Community 27 - "Community 27"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 28 - "Community 28"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 29 - "Community 29"
Cohesion: 0.15
Nodes (16): channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, attachRecorder(), recordPolicies() (+8 more)

### Community 30 - "Community 30"
Cohesion: 0.33
Nodes (1): SourceState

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

### Community 36 - "Community 36"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 37 - "Community 37"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 38 - "Community 38"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 42 - "Community 42"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **226 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+221 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 30`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 33`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `contains()` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 17`, `Community 21`, `Community 23`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 3`, `Community 4`, `Community 7`, `Community 8`, `Community 9`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 18`, `Community 19`, `Community 24`, `Community 29`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 5` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 9`, `Community 13`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Are the 255 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 255 INFERRED edges - model-reasoned connections that need verification._
- **Are the 173 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 173 INFERRED edges - model-reasoned connections that need verification._
- **Are the 112 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 112 INFERRED edges - model-reasoned connections that need verification._
- **Are the 55 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 55 INFERRED edges - model-reasoned connections that need verification._