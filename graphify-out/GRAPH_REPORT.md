# Graph Report - remove-on-violation  (2026-12-06)

## Corpus Check
- 456 files · ~565,132 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4171 nodes · 12787 edges · 39 communities detected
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
- [[_COMMUNITY_Community 39|Community 39]]
- [[_COMMUNITY_Community 40|Community 40]]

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
Nodes (283): orderMsg(), TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(), TestShutdownDrainsHeldGroups(), TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(), BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic() (+275 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (256): servedTool(), bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner() (+248 more)

### Community 3 - "Community 3"
Cohesion: 0.01
Nodes (207): ImpactQueryRequest, ImpactQueryResponse, AggregateStepSpec, AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec (+199 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (191): TestCredentialComesFromTheSecretProvider(), TestValidateConnectionAcceptsEveryBuildableKind(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig() (+183 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (204): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+196 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (124): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+116 more)

### Community 7 - "Community 7"
Cohesion: 0.02
Nodes (171): AuthValidationMode, FragmentResolver, RouteVersion, sortedMap, TestShutdownMidProcessingLosesNoAcceptedMessage(), TestExamplesIntroduceNoUnknownRouteKeys(), TestFixtureValidationMissingInput(), TestFixtureValidationMissingName() (+163 more)

### Community 8 - "Community 8"
Cohesion: 0.02
Nodes (126): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+118 more)

### Community 9 - "Community 9"
Cohesion: 0.02
Nodes (119): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+111 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (81): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+73 more)

### Community 11 - "Community 11"
Cohesion: 0.02
Nodes (70): init(), serveAgent(), DefaultConfig(), FromRouteConfig(), TestHTTPCorrelationIDsAreUnique(), attachViewer(), debugExposed(), exitResult (+62 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (84): TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), cellText(), NewSink(), NewSource(), readHeader(), sameFields() (+76 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (65): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+57 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (51): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+43 more)

### Community 15 - "Community 15"
Cohesion: 0.04
Nodes (44): NewDeadLetterEnvelope(), NewDeadLetterEnvelopeWithRetryAttempt(), TestDeadLetterEnvelopeCreation(), TestDeadLetterEnvelopeCreationFilterFailure(), TestDeadLetterEnvelopeCreationInvalidExpressionError(), TestDeadLetterEnvelopeCreationTranslateFailure(), TestDeadLetterEnvelopeMarshalJSON(), DeadLetterEnvelope (+36 more)

### Community 16 - "Community 16"
Cohesion: 0.08
Nodes (56): newRecorder(), Ga(), TestViewerIntegrationFullFlow(), TestViewerIntegrationHighLoad(), TestViewerIntegrationMultipleRoutes(), TestViewerIntegrationTimestamp(), fakeViewer(), getLive() (+48 more)

### Community 17 - "Community 17"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 18 - "Community 18"
Cohesion: 0.05
Nodes (47): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+39 more)

### Community 19 - "Community 19"
Cohesion: 0.05
Nodes (46): applyObligations(), applyRedactionObligation(), isTruthy(), redactFields(), redactInNested(), redactPath(), TestDefaultReplacement(), TestMultipleObligations() (+38 more)

### Community 20 - "Community 20"
Cohesion: 0.07
Nodes (48): JWTValidator, hmacAuth, HMACConfig, InboundAuth, jwtAuth, noAuth, staticTokenAuth, decodeSig() (+40 more)

### Community 21 - "Community 21"
Cohesion: 0.08
Nodes (30): WithRecords(), errString, LineageEvent, lineageKey, lineageRoute, LineageWriter, Record, recordPolicy (+22 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 23 - "Community 23"
Cohesion: 0.09
Nodes (17): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+9 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.24
Nodes (3): DatabaseSource, NewDatabaseSourceWithDomain(), SourceConfig

### Community 26 - "Community 26"
Cohesion: 0.33
Nodes (4): sourceKind, splitFanOut, SplitSpec, SplitterFacet

### Community 27 - "Community 27"
Cohesion: 0.33
Nodes (1): SourceState

### Community 28 - "Community 28"
Cohesion: 0.33
Nodes (5): ApicurioArtifact, ApicurioResponse, CatalogResult, OpenLineageDataset, SearchResults

### Community 29 - "Community 29"
Cohesion: 0.4
Nodes (4): CallResult, Function, FunctionDef, FunctionType

### Community 30 - "Community 30"
Cohesion: 0.4
Nodes (1): ResizeObserverStub

### Community 31 - "Community 31"
Cohesion: 0.5
Nodes (3): Result, Sink, Source

### Community 32 - "Community 32"
Cohesion: 0.5
Nodes (3): Placeholder, ScaffoldFromIntentRequest, ScaffoldFromIntentResponse

### Community 33 - "Community 33"
Cohesion: 0.5
Nodes (3): Drainer, EmitFunc, Emitter

### Community 34 - "Community 34"
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 35 - "Community 35"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 36 - "Community 36"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 39 - "Community 39"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 40 - "Community 40"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **256 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+251 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 27`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 30`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `contains()` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 18`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 8`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 15`, `Community 17`, `Community 19`, `Community 21`, `Community 25`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 11`, `Community 12`, `Community 13`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Are the 273 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestConcurrentWrites()`) actually correct?**
  _`NewMessage()` has 273 INFERRED edges - model-reasoned connections that need verification._
- **Are the 192 inferred relationships involving `NewChannel()` (e.g. with `TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate()` and `TestShutdownDrainsHeldGroups()`) actually correct?**
  _`NewChannel()` has 192 INFERRED edges - model-reasoned connections that need verification._
- **Are the 156 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 156 INFERRED edges - model-reasoned connections that need verification._
- **Are the 88 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 88 INFERRED edges - model-reasoned connections that need verification._