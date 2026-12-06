# Graph Report - purge-log-wiring  (2026-12-05)

## Corpus Check
- 449 files · ~556,121 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4104 nodes · 12530 edges · 42 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6545 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 42|Community 42]]
- [[_COMMUNITY_Community 43|Community 43]]

## God Nodes (most connected - your core abstractions)
1. `NewMessage()` - 265 edges
2. `NewChannel()` - 181 edges
3. `contains()` - 150 edges
4. `is()` - 91 edges
5. `writeFile()` - 84 edges
6. `LoadRouteConfig()` - 56 edges
7. `NewInMemoryStore()` - 51 edges
8. `Store` - 49 edges
9. `NewExecutor()` - 48 edges
10. `New()` - 48 edges

## Surprising Connections (you probably didn't know these)
- `ParseReplayCmd()` --calls--> `Parse()`  [INFERRED]
  cmd/dimctl/replay.go → internal/policy/grant.go
- `handleStepConfigChange()` --calls--> `Parse()`  [INFERRED]
  web/src/App.tsx → internal/policy/grant.go
- `formatLabel()` --calls--> `split()`  [INFERRED]
  web/src/hooks/useSchemaForm.ts → cmd/brokerstub/main.go
- `known()` --calls--> `CanonicalIDs()`  [INFERRED]
  internal/functions/admit_test.go → schemas/schemas.go
- `TestAdmitRefusesATamperedModule()` --calls--> `is()`  [INFERRED]
  internal/functions/admit_test.go → cmd/dimctl/web_dist/assets/index-6cbf12e1.js

## Communities

### Community 0 - "Community 0"
Cohesion: 0.01
Nodes (478): keys(), _0(), _a(), A0(), a1(), Aa(), ac(), Ad() (+470 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (264): AMQPSource, BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig() (+256 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (207): ImpactQueryRequest, ImpactQueryResponse, CalculateBackoff(), TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), marshalPayload(), ResolveClaimCheck() (+199 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (256): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+248 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (153): TestCredentialComesFromTheSecretProvider(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), TestBrokerSinkTokenEndToEnd() (+145 more)

### Community 5 - "Community 5"
Cohesion: 0.03
Nodes (157): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+149 more)

### Community 6 - "Community 6"
Cohesion: 0.03
Nodes (100): servedTool(), fakeBroker, NewClient(), newTestClient(), TestFreshBypassesCache(), TestMaxCacheIsConfigurable(), TestReauthRequiredIsTypedAndNamesTheConnection(), TestRejectedInstanceCredentialIsNotTransient() (+92 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (102): TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), attemptOutcome, HTTPSink, HTTPSinkConfig, OBOConfig, recorder (+94 more)

### Community 8 - "Community 8"
Cohesion: 0.02
Nodes (79): NewAlternativeRegistry(), AMQPSink, TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable() (+71 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (84): TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful(), TestAMQPInFlightTracking(), TestAMQPNoDuplicatesOnReload(), TestAMQPReliabilityAtLeastOnce(), LineageBackend, LineageRecord, NoOpLineageBackend (+76 more)

### Community 10 - "Community 10"
Cohesion: 0.03
Nodes (104): NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota(), TestUsageUtilization() (+96 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (111): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+103 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (92): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+84 more)

### Community 13 - "Community 13"
Cohesion: 0.04
Nodes (98): FragmentResolver, TestFixtureValidationMissingInput(), TestFixtureValidationMissingName(), TestFixtureValidationNoExpectation(), extractParams(), hasImport(), NewFragmentResolver(), TestConfigMergingOverride() (+90 more)

### Community 14 - "Community 14"
Cohesion: 0.03
Nodes (51): init(), serveAgent(), ClaimCheckMetadata, ClaimCheckStore, InMemoryClaimCheckStore, S3ClaimCheckStore, S3StoreConfig, DefaultConfig() (+43 more)

### Community 15 - "Community 15"
Cohesion: 0.05
Nodes (67): TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode(), TestAuthValidationMultipleRoutesMixed() (+59 more)

### Community 16 - "Community 16"
Cohesion: 0.06
Nodes (57): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+49 more)

### Community 17 - "Community 17"
Cohesion: 0.03
Nodes (48): isTruthy(), redactFields(), redactInNested(), redactPath(), Evaluator, FunctionDef, FunctionImpl, FunctionType (+40 more)

### Community 18 - "Community 18"
Cohesion: 0.04
Nodes (50): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+42 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 20 - "Community 20"
Cohesion: 0.05
Nodes (43): cellText(), NewSink(), NewSource(), readHeader(), sameFields(), Sink, Source, msg() (+35 more)

### Community 21 - "Community 21"
Cohesion: 0.06
Nodes (37): NewLogBasedCDCSource(), TestDebeziumEventParsing(), TestDebeziumOperationMapping(), TestMaxwellEventParsing(), DebeziumEvent, LogBasedCDCConfig, LogBasedCDCSource, Source (+29 more)

### Community 22 - "Community 22"
Cohesion: 0.08
Nodes (23): ErrorType, ClassifyError(), functionFailure(), NewFunctionStep(), permanentFunctionError(), fnMessage(), newFakeFunctions(), TestFunctionErrorClasses() (+15 more)

### Community 23 - "Community 23"
Cohesion: 0.07
Nodes (26): fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken, Client, Options, ReauthRequiredError, tokenResponse (+18 more)

### Community 24 - "Community 24"
Cohesion: 0.13
Nodes (27): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+19 more)

### Community 25 - "Community 25"
Cohesion: 0.09
Nodes (27): TestConnectionRefusesLiteralCredentials(), TestValidateConnectionAcceptsEveryBuildableKind(), ValidationError, main(), runsToday(), sorted(), TestRunsTodayMatchesTheFactoryAndTheAgent(), firstRoute() (+19 more)

### Community 26 - "Community 26"
Cohesion: 0.06
Nodes (31): AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec, ContractStepSpec, ErrorPathSpec, FilterSpec, FunctionStepSpec (+23 more)

### Community 27 - "Community 27"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 28 - "Community 28"
Cohesion: 0.33
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 29 - "Community 29"
Cohesion: 0.23
Nodes (6): extractStepSchemaFromFull(), fetchRouteSchema(), formatLabel(), getDefaultStepSchema(), getStepSchema(), getStepSchemaSync()

### Community 30 - "Community 30"
Cohesion: 0.33
Nodes (3): stateValue(), TriggerBasedCDCSource, TriggerCDCConfig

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
Cohesion: 0.67
Nodes (2): PluginLoader, Registry

### Community 38 - "Community 38"
Cohesion: 0.67
Nodes (1): DeniedError

### Community 39 - "Community 39"
Cohesion: 0.67
Nodes (2): Connection, RouteRecord

### Community 42 - "Community 42"
Cohesion: 1.0
Nodes (1): RecordRow

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): Principal

## Knowledge Gaps
- **249 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+244 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 31`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (3 nodes): `registry.go`, `PluginLoader`, `Registry`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (3 nodes): `policy.go`, `DeniedError`, `.Error()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (3 nodes): `management.go`, `Connection`, `RouteRecord`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (2 nodes): `records.go`, `RecordRow`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `Principal`, `principal.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewMessage()` connect `Community 3` to `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 14`, `Community 16`, `Community 17`, `Community 20`, `Community 21`, `Community 30`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 18`, `Community 20`, `Community 22`, `Community 24`, `Community 25`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 6` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 12`, `Community 14`, `Community 16`, `Community 20`, `Community 22`, `Community 25`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Are the 263 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 263 INFERRED edges - model-reasoned connections that need verification._
- **Are the 180 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 180 INFERRED edges - model-reasoned connections that need verification._
- **Are the 149 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 149 INFERRED edges - model-reasoned connections that need verification._
- **Are the 87 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 87 INFERRED edges - model-reasoned connections that need verification._