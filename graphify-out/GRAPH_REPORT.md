# Graph Report - wire-split-aggregate  (2026-12-05)

## Corpus Check
- 455 files · ~563,480 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4158 nodes · 12733 edges · 40 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6679 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 40|Community 40]]
- [[_COMMUNITY_Community 41|Community 41]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 275 edges
2. `NewChannel()` - 193 edges
3. `contains()` - 152 edges
4. `is()` - 91 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 57 edges
7. `NewExecutor()` - 54 edges
8. `NewInMemoryStore()` - 51 edges
9. `New()` - 50 edges
10. `Store` - 49 edges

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
Nodes (474): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+466 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (288): orderMsg(), TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(), TestShutdownDrainsHeldGroups(), TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(), BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic() (+280 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (216): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), AggregateStepSpec, AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec (+208 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (238): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+230 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (174): TestCredentialComesFromTheSecretProvider(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient() (+166 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (162): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+154 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (129): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+121 more)

### Community 7 - "Community 7"
Cohesion: 0.02
Nodes (115): AMQPSink, isVersionListResponse(), BenchmarkInstantiatePerCall(), TestInstantiateWithinBudget(), ConfigFromEnv(), positiveInt(), NewDeadLetterEnvelope(), NewDeadLetterEnvelopeWithRetryAttempt() (+107 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (121): TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), cellText(), NewSink(), NewSource(), readHeader(), sameFields() (+113 more)

### Community 9 - "Community 9"
Cohesion: 0.02
Nodes (102): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), lineageRuntime, lineageSettings, Export() (+94 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (112): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+104 more)

### Community 11 - "Community 11"
Cohesion: 0.02
Nodes (62): ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig, DefaultConfig(), FromRouteConfig(), attachViewer() (+54 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (107): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+99 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (66): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+58 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (58): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+50 more)

### Community 15 - "Community 15"
Cohesion: 0.03
Nodes (57): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+49 more)

### Community 16 - "Community 16"
Cohesion: 0.05
Nodes (75): isJSONNull(), runExampleStep(), TestCSVRouteCopiesEachInputRowToTheOutputCSV(), TestCSVRowThatDoesNotMatchTheColumnsGoesToTheErrorPath(), TestDatabaseCDCNeedsAModeAndBuildsEachMode(), TestDebeziumExampleWritesSCD2ChangeRows(), TestMaxwellExampleReadsSecondsNotMilliseconds(), TestRewrittenExamplesLoadAndValidate() (+67 more)

### Community 17 - "Community 17"
Cohesion: 0.05
Nodes (61): RouteData, StudioServer, YAMLNodeWrapper, TestDebugListenerServesDebugOnly(), makeDecisionRequest(), mockHandlerForAlice(), TestPBACContractConsistency_StubVsMock(), PBACFixture (+53 more)

### Community 18 - "Community 18"
Cohesion: 0.05
Nodes (45): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), Client (+37 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 20 - "Community 20"
Cohesion: 0.06
Nodes (34): servedTool(), cachedToken, fakeBroker, Options, ReauthRequiredError, tokenResponse, NewClient(), newTestClient() (+26 more)

### Community 21 - "Community 21"
Cohesion: 0.08
Nodes (30): WithRecords(), errString, LineageEvent, lineageKey, lineageRoute, LineageWriter, Record, recordPolicy (+22 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 23 - "Community 23"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 24 - "Community 24"
Cohesion: 0.11
Nodes (20): Dataset, Job, OpenLineageEmitter, OpenLineageEvent, Run, SchemaDatasetFacet, SchemaField, TestOpenLineageDeadLetterBufferFull() (+12 more)

### Community 25 - "Community 25"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 26 - "Community 26"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 27 - "Community 27"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 28 - "Community 28"
Cohesion: 0.33
Nodes (1): SourceState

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

### Community 34 - "Community 34"
Cohesion: 0.5
Nodes (3): Drainer, EmitFunc, Emitter

### Community 35 - "Community 35"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 36 - "Community 36"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 37 - "Community 37"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 40 - "Community 40"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **256 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+251 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 28`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 31`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 13`, `Community 16`, `Community 21`, `Community 23`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 15`, `Community 16`, `Community 17`, `Community 22`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 6` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 13`, `Community 20`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Are the 273 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 273 INFERRED edges - model-reasoned connections that need verification._
- **Are the 192 inferred relationships involving `NewChannel()` (e.g. with `TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate()` and `TestShutdownDrainsHeldGroups()`) actually correct?**
  _`NewChannel()` has 192 INFERRED edges - model-reasoned connections that need verification._
- **Are the 151 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 151 INFERRED edges - model-reasoned connections that need verification._
- **Are the 87 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 87 INFERRED edges - model-reasoned connections that need verification._