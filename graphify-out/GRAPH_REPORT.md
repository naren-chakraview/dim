# Graph Report - m91-lineage-fn  (2026-12-04)

## Corpus Check
- 413 files · ~524,469 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3825 nodes · 11403 edges · 43 communities detected
- Extraction: 49% EXTRACTED · 51% INFERRED · 0% AMBIGUOUS · INFERRED: 5857 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 43|Community 43]]
- [[_COMMUNITY_Community 44|Community 44]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 257 edges
2. `NewChannel()` - 174 edges
3. `contains()` - 119 edges
4. `is()` - 71 edges
5. `NewInMemoryStore()` - 49 edges
6. `LoadRouteConfig()` - 49 edges
7. `NewExecutor()` - 48 edges
8. `b()` - 47 edges
9. `rv()` - 46 edges
10. `Store` - 45 edges

## Surprising Connections (you probably didn't know these)
- `ParseReplayCmd()` --calls--> `Parse()`  [INFERRED]
  cmd/dimctl/replay.go → internal/policy/grant.go
- `handleStepConfigChange()` --calls--> `Parse()`  [INFERRED]
  web/src/App.tsx → internal/policy/grant.go
- `formatLabel()` --calls--> `split()`  [INFERRED]
  web/src/hooks/useSchemaForm.ts → cmd/brokerstub/main.go
- `ParseTrust()` --calls--> `split()`  [INFERRED]
  internal/functions/trust.go → cmd/brokerstub/main.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (479): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (263): BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig (+255 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (187): CritiquePattern, ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec (+179 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (170): TestCredentialComesFromTheSecretProvider(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), namedImportResolver, NewDatabaseSourceWithDomain() (+162 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (194): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+186 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (136): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+128 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (99): likeEscape(), fnVersion(), TestFunctionVersionRoundTrip(), TestPinKeepsItsModuleUntilExplicitlyUpgraded(), TestPinsAreCheckedAgainstTheRegistry(), TestSameVersionIsIdempotentAndImmutable(), TestSearchByTypeFindsLocalAndSharedLatest(), TestUsageCountersAccumulate() (+91 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (107): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), failStep, passStep, recordingObserver, FileSink (+99 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (108): CritiqueFinding, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer, OperationSchema (+100 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (57): ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig, DefaultConfig(), FromRouteConfig(), attachViewer() (+49 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (80): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+72 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (77): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+69 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (58): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+50 more)

### Community 13 - "Community 13"
Cohesion: 0.04
Nodes (68): AMQPSource, do(), fileVerdictText(), newAPI(), static(), TestConnectionRefusesLiteralCredentials(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential() (+60 more)

### Community 14 - "Community 14"
Cohesion: 0.06
Nodes (58): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+50 more)

### Community 15 - "Community 15"
Cohesion: 0.04
Nodes (49): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken (+41 more)

### Community 16 - "Community 16"
Cohesion: 0.04
Nodes (52): Export(), exportCSV(), exportNDJSON(), TestExportCSV(), TestExportEmptyRecords(), TestExportInvalidFormat(), TestExportNDJSON(), ExportRecord (+44 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (62): SourceAuthSpec, contains(), liveRoute, TailOptions, Result, TestResultSummary(), TestResultSummaryLargeNumbers(), TestResultSummaryZeros() (+54 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 20 - "Community 20"
Cohesion: 0.06
Nodes (48): RouteVersion, sortedMap, LoadRouteConfig(), TestLoadConfigFileNotFound(), TestLoadConfigInvalidYAML(), TestLoadConfigMissingAuth(), TestLoadConfigMissingErrorPath(), TestLoadConfigMissingErrorPathTarget() (+40 more)

### Community 21 - "Community 21"
Cohesion: 0.11
Nodes (33): FragmentResolver, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride(), TestConfigMergingSourcesAndSinks(), TestConfigMergingSteps(), TestCycleDetection() (+25 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 23 - "Community 23"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 24 - "Community 24"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 25 - "Community 25"
Cohesion: 0.11
Nodes (30): TestFixtureValidationMissingInput(), TestFixtureValidationMissingName(), TestFixtureValidationNoExpectation(), LoadFixturesFromDirectory(), LoadFixturesFromFile(), TestFixtureWithDroppedExpectation(), TestFixtureWithErrorExpectation(), TestLoadFixturesFromDirectory() (+22 more)

### Community 26 - "Community 26"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 27 - "Community 27"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 28 - "Community 28"
Cohesion: 0.15
Nodes (16): channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, attachRecorder(), recordPolicies() (+8 more)

### Community 29 - "Community 29"
Cohesion: 0.16
Nodes (8): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), DebeziumEvent, LogBasedCDCConfig, LogBasedCDCSource, Source

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 31 - "Community 31"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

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
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 39 - "Community 39"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 40 - "Community 40"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 44 - "Community 44"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **235 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+230 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 32`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 44`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `is()` connect `Community 5` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 9`, `Community 13`, `Community 14`, `Community 17`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 9`, `Community 13`, `Community 14`, `Community 16`, `Community 18`, `Community 24`, `Community 28`, `Community 29`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 17` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 16`, `Community 20`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Are the 255 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 255 INFERRED edges - model-reasoned connections that need verification._
- **Are the 173 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 173 INFERRED edges - model-reasoned connections that need verification._
- **Are the 118 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 118 INFERRED edges - model-reasoned connections that need verification._
- **Are the 67 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 67 INFERRED edges - model-reasoned connections that need verification._