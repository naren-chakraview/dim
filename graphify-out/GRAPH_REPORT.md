# Graph Report - examples-current-spec  (2026-12-05)

## Corpus Check
- 441 files · ~551,054 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4040 nodes · 12351 edges · 37 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6450 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 37|Community 37]]
- [[_COMMUNITY_Community 38|Community 38]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 263 edges
2. `NewChannel()` - 180 edges
3. `contains()` - 146 edges
4. `is()` - 91 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 56 edges
7. `NewInMemoryStore()` - 49 edges
8. `Store` - 49 edges
9. `NewExecutor()` - 48 edges
10. `do()` - 47 edges

## Surprising Connections (you probably didn't know these)
- `ParseReplayCmd()` --calls--> `Parse()`  [INFERRED]
  cmd/dimctl/replay.go → internal/policy/grant.go
- `handleStepConfigChange()` --calls--> `Parse()`  [INFERRED]
  web/src/App.tsx → internal/policy/grant.go
- `ParseTrust()` --calls--> `split()`  [INFERRED]
  internal/functions/trust.go → cmd/brokerstub/main.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go
- `TestManifestRefusals()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (478): keys(), _0(), _a(), A0(), a1(), Aa(), ac(), Ad() (+470 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (270): AMQPSource, BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig() (+262 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (233): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, AuthorizeSpec (+225 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (249): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+241 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (184): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+176 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (174): TestCredentialComesFromTheSecretProvider(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheReachesClient(), namedImportResolver (+166 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (122): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+114 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (127): IntentSignals, TestConnectionRefusesLiteralCredentials(), TestValidateConnectionAcceptsEveryBuildableKind(), TestBrokerMaxCacheConfig(), AuthValidationMode, SourceAuthSpec, applyIntentToTemplate(), buildReasoning() (+119 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (103): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), attemptOutcome, HTTPSink, HTTPSinkConfig, OBOConfig (+95 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (90): servedTool(), fileVerdictText(), newAPI(), static(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential(), TestMCPListsTheOperations(), TestRefusalTextIsTheFilePathTextOverRESTAndMCP() (+82 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (74): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+66 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (100): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, MCPOperation, MCPServer, OperationSchema, QueryImpactRequest (+92 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (97): FragmentResolver, TestFixtureValidationMissingInput(), TestFixtureValidationMissingName(), TestFixtureValidationNoExpectation(), extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+89 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (65): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+57 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (77): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+69 more)

### Community 15 - "Community 15"
Cohesion: 0.03
Nodes (45): init(), serveAgent(), DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs() (+37 more)

### Community 16 - "Community 16"
Cohesion: 0.04
Nodes (53): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+45 more)

### Community 17 - "Community 17"
Cohesion: 0.04
Nodes (49): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken (+41 more)

### Community 18 - "Community 18"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 19 - "Community 19"
Cohesion: 0.05
Nodes (44): cellText(), NewSink(), NewSource(), readHeader(), sameFields(), Sink, Source, msg() (+36 more)

### Community 20 - "Community 20"
Cohesion: 0.07
Nodes (26): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+18 more)

### Community 21 - "Community 21"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 22 - "Community 22"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 23 - "Community 23"
Cohesion: 0.1
Nodes (18): WithRecords(), channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, FileSink (+10 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 26 - "Community 26"
Cohesion: 0.33
Nodes (1): SourceState

### Community 27 - "Community 27"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 28 - "Community 28"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 29 - "Community 29"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 30 - "Community 30"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 31 - "Community 31"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 32 - "Community 32"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 33 - "Community 33"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 34 - "Community 34"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 37 - "Community 37"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 38 - "Community 38"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **241 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+236 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 26`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 29`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 33`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `contains()` connect `Community 7` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 19`, `Community 20`, `Community 21`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Why does `copy()` connect `Community 1` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 8`, `Community 15`, `Community 18`, `Community 21`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 4` to `Community 0`, `Community 1`, `Community 3`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 13`, `Community 15`, `Community 19`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Are the 261 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 261 INFERRED edges - model-reasoned connections that need verification._
- **Are the 179 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 179 INFERRED edges - model-reasoned connections that need verification._
- **Are the 145 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 145 INFERRED edges - model-reasoned connections that need verification._
- **Are the 87 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 87 INFERRED edges - model-reasoned connections that need verification._