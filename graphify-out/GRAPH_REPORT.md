# Graph Report - test-function-route  (2026-12-04)

## Corpus Check
- 424 files · ~533,455 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3904 nodes · 11719 edges · 41 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6048 edges (avg confidence: 0.8)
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
1. `NewMessage()` - 260 edges
2. `NewChannel()` - 175 edges
3. `contains()` - 125 edges
4. `is()` - 83 edges
5. `LoadRouteConfig()` - 50 edges
6. `NewInMemoryStore()` - 49 edges
7. `NewExecutor()` - 48 edges
8. `b()` - 47 edges
9. `rv()` - 46 edges
10. `Store` - 45 edges

## Surprising Connections (you probably didn't know these)
- `ParseReplayCmd()` --calls--> `Parse()`  [INFERRED]
  cmd/dimctl/replay.go → internal/policy/grant.go
- `handleStepConfigChange()` --calls--> `Parse()`  [INFERRED]
  web/src/App.tsx → internal/policy/grant.go
- `ParseTrust()` --calls--> `split()`  [INFERRED]
  internal/functions/trust.go → cmd/brokerstub/main.go
- `known()` --calls--> `CanonicalIDs()`  [INFERRED]
  internal/functions/admit_test.go → schemas/schemas.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (480): keys(), _0(), _a(), A0(), a1(), Aa(), ac(), Ad() (+472 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (290): BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig(), SinkConfig (+282 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (197): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck() (+189 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (167): AMQPSource, do(), fileVerdictText(), newAPI(), static(), TestConnectionRefusesLiteralCredentials(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential() (+159 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (186): TestCredentialComesFromTheSecretProvider(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), namedImportResolver, SourceAuthSpec, NewDatabaseSourceWithDomain() (+178 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (212): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+204 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (143): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), TestHTTPCorrelationIDsAreUnique(), collect(), startLocal(), TestPollerNeverEmitsPartialSlowWrite() (+135 more)

### Community 7 - "Community 7"
Cohesion: 0.02
Nodes (139): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+131 more)

### Community 8 - "Community 8"
Cohesion: 0.02
Nodes (66): AMQPSink, DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs(), Options (+58 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (89): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+81 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (106): init(), IntentSignals, MCPOperation, MCPServer, OperationSchema, QueryImpactRequest, rpcError, rpcRequest (+98 more)

### Community 11 - "Community 11"
Cohesion: 0.04
Nodes (74): gv(), split(), Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions (+66 more)

### Community 12 - "Community 12"
Cohesion: 0.06
Nodes (56): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+48 more)

### Community 13 - "Community 13"
Cohesion: 0.04
Nodes (49): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken (+41 more)

### Community 14 - "Community 14"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (45): RouteData, StudioServer, YAMLNodeWrapper, TestDebugListenerServesDebugOnly(), NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult() (+37 more)

### Community 16 - "Community 16"
Cohesion: 0.04
Nodes (44): NewDeadLetterEnvelope(), NewDeadLetterEnvelopeWithRetryAttempt(), TestDeadLetterEnvelopeCreation(), TestDeadLetterEnvelopeCreationFilterFailure(), TestDeadLetterEnvelopeCreationInvalidExpressionError(), TestDeadLetterEnvelopeCreationTranslateFailure(), TestDeadLetterEnvelopeMarshalJSON(), TestDeadLetterEnvelopeUnmarshalJSON() (+36 more)

### Community 17 - "Community 17"
Cohesion: 0.07
Nodes (48): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+40 more)

### Community 18 - "Community 18"
Cohesion: 0.06
Nodes (33): DedupStore, InMemoryDedupStore, LineageBackend, LineageRecord, NoOpLineageBackend, PostgresDedupStore, PostgresLineageBackend, RedisDedupStore (+25 more)

### Community 19 - "Community 19"
Cohesion: 0.07
Nodes (26): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+18 more)

### Community 20 - "Community 20"
Cohesion: 0.11
Nodes (33): FragmentResolver, extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride(), TestConfigMergingSourcesAndSinks(), TestConfigMergingSteps(), TestCycleDetection() (+25 more)

### Community 21 - "Community 21"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 22 - "Community 22"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 23 - "Community 23"
Cohesion: 0.11
Nodes (30): TestFixtureValidationMissingInput(), TestFixtureValidationMissingName(), TestFixtureValidationNoExpectation(), LoadFixturesFromDirectory(), LoadFixturesFromFile(), TestFixtureWithDroppedExpectation(), TestFixtureWithErrorExpectation(), TestLoadFixturesFromDirectory() (+22 more)

### Community 24 - "Community 24"
Cohesion: 0.1
Nodes (18): WithRecords(), channelSink, errString, Record, recordPolicy, recordsKey, RecordWriter, FileSink (+10 more)

### Community 25 - "Community 25"
Cohesion: 0.08
Nodes (25): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, FunctionStepSpec, IdempotentSpec (+17 more)

### Community 26 - "Community 26"
Cohesion: 0.12
Nodes (11): CoordinatedGenerationTracker, GenerationTracker, LocalGenerationTracker, StaggeredGenerationTracker, NewCoordinatedGenerationTracker(), NewLocalGenerationTracker(), NewStaggeredGenerationTracker(), TestCoordinatedGenerationTracker() (+3 more)

### Community 27 - "Community 27"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 28 - "Community 28"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 29 - "Community 29"
Cohesion: 0.44
Nodes (8): ResolveNamedImports(), containsErrorString(), TestResolveNamedImports_CircularImports(), TestResolveNamedImports_DuplicateFragmentNames(), TestResolveNamedImports_MissingFragmentFile(), TestResolveNamedImports_NoImports(), TestResolveNamedImports_SingleImport(), TestResolveNamedImports_UnknownFragment()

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
- **240 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+235 more)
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

- **Why does `is()` connect `Community 7` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 12`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 10`, `Community 11`, `Community 12`, `Community 15`, `Community 16`, `Community 18`, `Community 19`, `Community 21`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 12`, `Community 14`, `Community 16`, `Community 22`, `Community 24`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Are the 258 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 258 INFERRED edges - model-reasoned connections that need verification._
- **Are the 174 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 174 INFERRED edges - model-reasoned connections that need verification._
- **Are the 124 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 124 INFERRED edges - model-reasoned connections that need verification._
- **Are the 79 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 79 INFERRED edges - model-reasoned connections that need verification._