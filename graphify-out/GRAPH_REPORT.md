# Graph Report - strict-route-keys  (2026-12-05)

## Corpus Check
- 456 files · ~565,011 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4172 nodes · 12788 edges · 43 communities detected
- Extraction: 47% EXTRACTED · 53% INFERRED · 0% AMBIGUOUS · INFERRED: 6714 edges (avg confidence: 0.8)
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
1. `NewMessage()` - 275 edges
2. `NewChannel()` - 193 edges
3. `contains()` - 157 edges
4. `is()` - 92 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 57 edges
7. `NewExecutor()` - 54 edges
8. `NewInMemoryStore()` - 51 edges
9. `New()` - 50 edges
10. `Store` - 49 edges

## Surprising Connections (you probably didn't know these)
- `Parse()` --calls--> `ParseReplayCmd()`  [INFERRED]
  internal/policy/grant.go → cmd/dimctl/replay.go
- `Parse()` --calls--> `handleStepConfigChange()`  [INFERRED]
  internal/policy/grant.go → web/src/App.tsx
- `split()` --calls--> `formatLabel()`  [INFERRED]
  cmd/brokerstub/main.go → web/src/hooks/useSchemaForm.ts
- `ParseTrust()` --calls--> `split()`  [INFERRED]
  internal/functions/trust.go → cmd/brokerstub/main.go
- `TestAdmitRefusesAnOversizeModule()` --calls--> `contains()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimd/e2e_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (482): keys(), _0(), _a(), A0(), a1(), Aa(), ac(), Ad() (+474 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (282): orderMsg(), TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(), TestShutdownDrainsHeldGroups(), TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(), BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic() (+274 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (196): servedTool(), bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner() (+188 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (184): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), DefaultConformanceSuite(), SummarizeResults(), TestConformanceSuiteStructure(), TestConformanceTimeout() (+176 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (222): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+214 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (178): TestCredentialComesFromTheSecretProvider(), TestValidateConnectionAcceptsEveryBuildableKind(), TestAWSProviderLiveLocalStack(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheConfig() (+170 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (101): NewAlternativeRegistry(), AMQPSink, isVersionListResponse(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewAWSProvider(), TestAWSProviderUnreachableIsUnavailable() (+93 more)

### Community 7 - "Community 7"
Cohesion: 0.02
Nodes (131): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+123 more)

### Community 8 - "Community 8"
Cohesion: 0.02
Nodes (155): AuthValidationMode, FragmentResolver, TestShutdownMidProcessingLosesNoAcceptedMessage(), deadlineOr(), writeGuest(), TestExamplesIntroduceNoUnknownRouteKeys(), TestFixtureValidationMissingInput(), TestFixtureValidationMissingName() (+147 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (119): TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), cellText(), NewSink(), NewSource(), readHeader(), sameFields() (+111 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (120): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+112 more)

### Community 11 - "Community 11"
Cohesion: 0.02
Nodes (76): init(), serveAgent(), DefaultConfig(), FromRouteConfig(), attachViewer(), debugExposed(), exitResult, listenerAddrs() (+68 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (83): lineageRuntime, lineageSettings, Export(), exportCSV(), exportNDJSON(), TestExportCSV(), TestExportEmptyRecords(), TestExportInvalidFormat() (+75 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (80): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+72 more)

### Community 14 - "Community 14"
Cohesion: 0.03
Nodes (59): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+51 more)

### Community 15 - "Community 15"
Cohesion: 0.06
Nodes (59): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+51 more)

### Community 16 - "Community 16"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 17 - "Community 17"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 18 - "Community 18"
Cohesion: 0.05
Nodes (45): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+37 more)

### Community 19 - "Community 19"
Cohesion: 0.07
Nodes (37): TestConnectionRefusesLiteralCredentials(), RouteVersion, sortedMap, ValidationError, firstRoute(), TestRecordsBlockAcceptsAWindow(), TestRecordsBlockRequiresRetentionDays(), TestRecordsRetentionChangesTheRouteVersion() (+29 more)

### Community 20 - "Community 20"
Cohesion: 0.08
Nodes (30): WithRecords(), errString, LineageEvent, lineageKey, lineageRoute, LineageWriter, Record, recordPolicy (+22 more)

### Community 21 - "Community 21"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 22 - "Community 22"
Cohesion: 0.06
Nodes (32): AggregateStepSpec, AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec (+24 more)

### Community 23 - "Community 23"
Cohesion: 0.09
Nodes (17): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+9 more)

### Community 24 - "Community 24"
Cohesion: 0.21
Nodes (24): StubPDP, fakeViewer(), getLive(), TestLiveRejectsWrongMethod(), TestLiveReportsRouteNotInViewer(), TestLiveReportsViewerUnreachable(), TestLiveReturnsRouteStateFromViewer(), anyStrings() (+16 more)

### Community 25 - "Community 25"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 26 - "Community 26"
Cohesion: 0.16
Nodes (11): Checker, get(), TestDrainingIsNotReadyButStaysLive(), TestLivenessIgnoresTheDatabase(), TestReadyBoundsAHungDatabaseCheck(), TestReadyFailsWhenDatabaseUnreachableAndHidesTheCause(), TestReadyFollowsTheRealInstanceDatabase(), TestReadyWhenRunningAndDatabaseAnswers() (+3 more)

### Community 27 - "Community 27"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 28 - "Community 28"
Cohesion: 0.29
Nodes (9): loadMigrations(), Migrate(), expectedMigrations(), TestMigrateConcurrentStartsApplyOnce(), TestMigrateCreatesSchemaAndIsIdempotent(), TestMigrationsLoadInOrder(), migration, liveDB() (+1 more)

### Community 29 - "Community 29"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 30 - "Community 30"
Cohesion: 0.24
Nodes (3): DatabaseSource, NewDatabaseSourceWithDomain(), SourceConfig

### Community 31 - "Community 31"
Cohesion: 0.33
Nodes (1): SourceState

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

### Community 37 - "Community 37"
Cohesion: 0.5
Nodes (3): Drainer, EmitFunc, Emitter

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
- **256 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+251 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 31`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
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

- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 19`, `Community 21`, `Community 23`, `Community 24`, `Community 26`?**
  _High betweenness centrality (0.060) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 15`, `Community 16`, `Community 18`, `Community 20`, `Community 30`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 15`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Are the 273 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 273 INFERRED edges - model-reasoned connections that need verification._
- **Are the 192 inferred relationships involving `NewChannel()` (e.g. with `TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate()` and `TestShutdownDrainsHeldGroups()`) actually correct?**
  _`NewChannel()` has 192 INFERRED edges - model-reasoned connections that need verification._
- **Are the 156 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 156 INFERRED edges - model-reasoned connections that need verification._
- **Are the 88 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 88 INFERRED edges - model-reasoned connections that need verification._