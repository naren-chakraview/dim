# Graph Report - purge-log-wiring  (2026-12-05)

## Corpus Check
- 452 files · ~561,263 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4137 nodes · 12673 edges · 41 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6645 edges (avg confidence: 0.8)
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
1. `NewMessage()` - 272 edges
2. `NewChannel()` - 189 edges
3. `contains()` - 150 edges
4. `is()` - 91 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 56 edges
7. `NewExecutor()` - 52 edges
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
- `TestAdmitRefusesATamperedModule()` --calls--> `is()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimctl/web_dist/assets/index-6cbf12e1.js

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (479): _0(), _a(), A0(), a1(), Aa(), ac(), Ad(), Ae() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (277): orderMsg(), TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(), TestShutdownDrainsHeldGroups(), TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(), AMQPSource, BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics() (+269 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (195): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec (+187 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (202): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+194 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (181): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, SourceAuthSpec, checkUnusedImports(), TestCheckUnusedImports(), contains() (+173 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (143): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+135 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (93): AMQPSink, isVersionListResponse(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), BenchmarkInstantiatePerCall(), TestInstantiateWithinBudget(), NewClient() (+85 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (102): TestCredentialComesFromTheSecretProvider(), namedImportResolver, contains(), findSubstringIndex(), TestScenario_AuditTrailForCrossDomain(), TestScenario_DomainIsolation(), TestScenario_ExplicitCrossDomainSharing(), TestScenario_GlobalFallback() (+94 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (83): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+75 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (117): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, init(), IntentSignals, MCPOperation, MCPServer (+109 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (89): servedTool(), a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential() (+81 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (96): TestConnectionRefusesLiteralCredentials(), TestValidateConnectionAcceptsEveryBuildableKind(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), DatabaseSource, NewDatabaseSourceWithDomain() (+88 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (86): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), cellText(), NewSink(), NewSource(), readHeader() (+78 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (83): JWTValidator, TestHTTPCorrelationIDsAreUnique(), NewDeadLetterEnvelope(), TestDeadLetterEnvelopeCreation(), TestDeadLetterEnvelopeCreationFilterFailure(), TestDeadLetterEnvelopeCreationInvalidExpressionError(), TestDeadLetterEnvelopeCreationTranslateFailure(), TestDeadLetterEnvelopeMarshalJSON() (+75 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (56): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+48 more)

### Community 15 - "Community 15"
Cohesion: 0.03
Nodes (52): ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig, DefaultConfig(), FromRouteConfig(), attachViewer() (+44 more)

### Community 16 - "Community 16"
Cohesion: 0.06
Nodes (57): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+49 more)

### Community 17 - "Community 17"
Cohesion: 0.04
Nodes (52): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+44 more)

### Community 18 - "Community 18"
Cohesion: 0.05
Nodes (75): isJSONNull(), runExampleStep(), TestCSVRouteCopiesEachInputRowToTheOutputCSV(), TestCSVRowThatDoesNotMatchTheColumnsGoesToTheErrorPath(), TestDatabaseCDCNeedsAModeAndBuildsEachMode(), TestDebeziumExampleWritesSCD2ChangeRows(), TestMaxwellExampleReadsSecondsNotMilliseconds(), TestRewrittenExamplesLoadAndValidate() (+67 more)

### Community 19 - "Community 19"
Cohesion: 0.04
Nodes (49): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken (+41 more)

### Community 20 - "Community 20"
Cohesion: 0.04
Nodes (45): WithRecords(), channelSink, errString, LineageEvent, lineageKey, lineageRoute, LineageWriter, Record (+37 more)

### Community 21 - "Community 21"
Cohesion: 0.08
Nodes (56): newRecorder(), TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp(), StubPDP, fakeViewer(), getLive() (+48 more)

### Community 22 - "Community 22"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 23 - "Community 23"
Cohesion: 0.05
Nodes (46): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+38 more)

### Community 24 - "Community 24"
Cohesion: 0.06
Nodes (36): RouteData, StudioServer, YAMLNodeWrapper, NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations() (+28 more)

### Community 25 - "Community 25"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 26 - "Community 26"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 27 - "Community 27"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 28 - "Community 28"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 29 - "Community 29"
Cohesion: 0.33
Nodes (1): SourceState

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

### Community 35 - "Community 35"
Cohesion: 0.5
Nodes (3): Drainer, EmitFunc, Emitter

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
- **254 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+249 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 29`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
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

- **Why does `is()` connect `Community 6` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 10`, `Community 11`, `Community 12`, `Community 15`, `Community 16`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 11`, `Community 12`, `Community 13`, `Community 16`, `Community 18`, `Community 20`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 15`, `Community 16`, `Community 17`, `Community 18`, `Community 21`, `Community 24`, `Community 25`, `Community 26`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Are the 270 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 270 INFERRED edges - model-reasoned connections that need verification._
- **Are the 188 inferred relationships involving `NewChannel()` (e.g. with `TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate()` and `TestShutdownDrainsHeldGroups()`) actually correct?**
  _`NewChannel()` has 188 INFERRED edges - model-reasoned connections that need verification._
- **Are the 149 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 149 INFERRED edges - model-reasoned connections that need verification._
- **Are the 87 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 87 INFERRED edges - model-reasoned connections that need verification._