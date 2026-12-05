# Graph Report - adr-0003-unknown-route-keys  (2026-12-05)

## Corpus Check
- 438 files · ~544,743 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 3999 nodes · 12176 edges · 37 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6351 edges (avg confidence: 0.8)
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
1. `NewMessage()` - 261 edges
2. `NewChannel()` - 177 edges
3. `contains()` - 143 edges
4. `is()` - 89 edges
5. `writeFile()` - 79 edges
6. `LoadRouteConfig()` - 54 edges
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
Nodes (479): keys(), _0(), _a(), A0(), a1(), Aa(), ac(), Ad() (+471 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (287): AMQPSource, BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), TestAMQPDrainTimeout(), TestAMQPHotReloadGraceful() (+279 more)

### Community 2 - "Community 2"
Cohesion: 0.01
Nodes (216): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+208 more)

### Community 3 - "Community 3"
Cohesion: 0.02
Nodes (220): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+212 more)

### Community 4 - "Community 4"
Cohesion: 0.01
Nodes (174): ImpactQueryRequest, ImpactQueryResponse, TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), marshalPayload(), ResolveClaimCheck(), AuthorizeSpec (+166 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (179): TestConnectionRefusesLiteralCredentials(), TestCredentialComesFromTheSecretProvider(), TestValidateConnectionAcceptsEveryBuildableKind(), brokerRefFrom(), buildBrokerTokens(), TestBrokerAuthConfigRules(), TestBrokerCredentialFromWrongDomainNeverReachesBroker(), TestBrokerMaxCacheConfig() (+171 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (162): QueryImpactRequest, TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode() (+154 more)

### Community 7 - "Community 7"
Cohesion: 0.03
Nodes (104): servedTool(), a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential() (+96 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (105): fakeBroker, TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), attemptOutcome, HTTPSink, HTTPSinkConfig, OBOConfig (+97 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (79): init(), serveAgent(), CalculateBackoff(), DefaultConfig(), FromRouteConfig(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant() (+71 more)

### Community 10 - "Community 10"
Cohesion: 0.04
Nodes (93): startMetricsServer(), freeAddr(), TestMetricsListenerBoundWhenStartReturns(), TestMetricsPortInUseIsReturned(), getPercentile(), NewMetricsCollector(), BenchmarkMetricsCollector_GetMetrics(), BenchmarkMetricsCollector_RecordMessageSuccess() (+85 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (103): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, IntentSignals, MCPOperation, MCPServer, OperationSchema (+95 more)

### Community 12 - "Community 12"
Cohesion: 0.04
Nodes (78): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), DeadLetterEnvelope (+70 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (61): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LineageBackend (+53 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (80): WithRecords(), channelSink, errString, functionsKey, HTTPSourceAdapter, Record, recordPolicy, recordsKey (+72 more)

### Community 15 - "Community 15"
Cohesion: 0.04
Nodes (46): Evaluator, FunctionDef, FunctionImpl, FunctionType, PluginInterface, PluginRuntime, Registry, TestCustomFunctionWithMessage() (+38 more)

### Community 16 - "Community 16"
Cohesion: 0.05
Nodes (61): RouteData, StudioServer, YAMLNodeWrapper, TestDebugListenerServesDebugOnly(), makeDecisionRequest(), mockHandlerForAlice(), TestPBACContractConsistency_StubVsMock(), PBACFixture (+53 more)

### Community 17 - "Community 17"
Cohesion: 0.04
Nodes (49): NewAlternativeRegistry(), TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken (+41 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 20 - "Community 20"
Cohesion: 0.05
Nodes (30): NewDeadLetterEnvelope(), NewDeadLetterEnvelopeWithRetryAttempt(), TestDeadLetterEnvelopeCreation(), TestDeadLetterEnvelopeCreationFilterFailure(), TestDeadLetterEnvelopeCreationInvalidExpressionError(), TestDeadLetterEnvelopeCreationTranslateFailure(), TestDeadLetterEnvelopeMarshalJSON(), TestDeadLetterEnvelopeUnmarshalJSON() (+22 more)

### Community 21 - "Community 21"
Cohesion: 0.1
Nodes (25): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+17 more)

### Community 22 - "Community 22"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 23 - "Community 23"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 24 - "Community 24"
Cohesion: 0.31
Nodes (7): NewOPAAdapter(), TestOPAAdapterAllow(), TestOPAAdapterDeny(), TestOPAAdapterMissingResult(), TestOPAAdapterObligations(), TestOPAAdapterRequestTranslation(), OPAAdapter

### Community 25 - "Community 25"
Cohesion: 0.25
Nodes (3): S3Sink, NewS3Sink(), SinkConfig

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

- **Why does `contains()` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 16`, `Community 20`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 12`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Why does `NewMessage()` connect `Community 1` to `Community 2`, `Community 3`, `Community 4`, `Community 7`, `Community 8`, `Community 12`, `Community 14`, `Community 15`, `Community 18`, `Community 20`, `Community 21`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Are the 259 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 259 INFERRED edges - model-reasoned connections that need verification._
- **Are the 176 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 176 INFERRED edges - model-reasoned connections that need verification._
- **Are the 142 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 142 INFERRED edges - model-reasoned connections that need verification._
- **Are the 85 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 85 INFERRED edges - model-reasoned connections that need verification._