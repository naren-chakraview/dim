# Graph Report - adr-0003-unknown-route-keys  (2026-12-05)

## Corpus Check
- 438 files · ~545,485 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 4002 nodes · 12198 edges · 39 communities detected
- Extraction: 48% EXTRACTED · 52% INFERRED · 0% AMBIGUOUS · INFERRED: 6362 edges (avg confidence: 0.8)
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
1. `NewMessage()` - 261 edges
2. `NewChannel()` - 177 edges
3. `contains()` - 144 edges
4. `is()` - 89 edges
5. `writeFile()` - 79 edges
6. `LoadRouteConfig()` - 54 edges
7. `NewInMemoryStore()` - 49 edges
8. `Store` - 49 edges
9. `NewExecutor()` - 48 edges
10. `do()` - 47 edges

## Surprising Connections (you probably didn't know these)
- `Parse()` --calls--> `ParseReplayCmd()`  [INFERRED]
  internal/policy/grant.go → cmd/dimctl/replay.go
- `Parse()` --calls--> `handleStepConfigChange()`  [INFERRED]
  internal/policy/grant.go → web/src/App.tsx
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
Nodes (288): AMQPSource, BenchmarkAMQPMessageConversion(), requireBroker(), TestAMQPSinkMetrics(), TestAMQPSourceBasic(), TestAMQPSourceClose(), NewAMQPSink(), NewAMQPSinkWithConfig() (+280 more)

### Community 2 - "Community 2"
Cohesion: 0.02
Nodes (189): bundleJSON(), known(), newKey(), TestAdmitAcceptsASignedModule(), TestAdmitRefusesAnOversizeModule(), TestAdmitRefusesAnUnsignedModule(), TestAdmitRefusesAnUntrustedSigner(), TestAdmitRefusesATamperedManifest() (+181 more)

### Community 3 - "Community 3"
Cohesion: 0.01
Nodes (192): ImpactQueryRequest, ImpactQueryResponse, marshalPayload(), ResolveClaimCheck(), AuthorizeSpec, ClaimCheckSpec, ClaimResolveSpec, ContractSpec (+184 more)

### Community 4 - "Community 4"
Cohesion: 0.02
Nodes (195): TestAggregatorIntegration(), TestAggregatorMultipleOrdersIntegration(), TestAggregatorTimeoutCompletion(), TestAggregatorWithComplexMessages(), NewAggregateStep(), TestAggregateCountCompletion(), TestAggregateDrain(), TestAggregateMultipleCorrelationKeys() (+187 more)

### Community 5 - "Community 5"
Cohesion: 0.02
Nodes (129): TestCredentialComesFromTheSecretProvider(), namedImportResolver, contains(), findSubstringIndex(), TestScenario_AuditTrailForCrossDomain(), TestScenario_DomainIsolation(), TestScenario_ExplicitCrossDomainSharing(), TestScenario_GlobalFallback() (+121 more)

### Community 6 - "Community 6"
Cohesion: 0.02
Nodes (148): a2aServer(), mustJSON(), sendMessage(), TestA2AAgentCardListsTheReadSkills(), TestA2AGrantedReadReachesTheService(), TestA2AReadIsGatedByTheRole(), TestA2ARequiresTheCredential(), TestA2AUnknownSkillIsRefused() (+140 more)

### Community 7 - "Community 7"
Cohesion: 0.02
Nodes (93): NewAlternativeRegistry(), AMQPSink, TestApicurioDefaultGroup(), TestApicurioHealth(), TestApicurioRegisterAndFetch(), NewAWSProvider(), TestAWSProviderLiveLocalStack(), TestAWSProviderUnreachableIsUnavailable() (+85 more)

### Community 8 - "Community 8"
Cohesion: 0.03
Nodes (104): TestBrokerAndStaticBearerConflict(), TestBrokerTokenIsRefetchedOnRetry(), TestReauthRequiredIsNotRetried(), failStep, passStep, recordingObserver, attemptOutcome, HTTPSink (+96 more)

### Community 9 - "Community 9"
Cohesion: 0.03
Nodes (90): servedTool(), fileVerdictText(), newAPI(), static(), TestCredentialRotationTakesEffectWithoutRestart(), TestEveryEntryPointRequiresTheInstanceCredential(), TestMCPListsTheOperations(), TestRefusalTextIsTheFilePathTextOverRESTAndMCP() (+82 more)

### Community 10 - "Community 10"
Cohesion: 0.02
Nodes (89): TestConnectionRefusesLiteralCredentials(), TestValidateConnectionAcceptsEveryBuildableKind(), brokerRefFrom(), buildBrokerTokens(), TestBrokerMaxCacheConfig(), TestBrokerMaxCacheReachesClient(), DatabaseSource, NewDatabaseSourceWithDomain() (+81 more)

### Community 11 - "Community 11"
Cohesion: 0.03
Nodes (113): QueryImpactRequest, TestAuthValidationAllRoutesHaveAuth(), TestAuthValidationAuthNonePassesValidation(), TestAuthValidationAuthorizeStepPassesValidation(), TestAuthValidationEmptyRoutes(), TestAuthValidationErrorMessageContainsGuidance(), TestAuthValidationMissingAuthStrictMode(), TestAuthValidationMissingAuthWarnMode() (+105 more)

### Community 12 - "Community 12"
Cohesion: 0.03
Nodes (78): CalculateBackoff(), NewManager(), parseTenanConfig(), TestManagerDefaultTenant(), TestManagerMultipleTenants(), TestManagerRegisterTenant(), TestParseTenanConfig(), TestUsageUnlimitedQuota() (+70 more)

### Community 13 - "Community 13"
Cohesion: 0.03
Nodes (85): CritiqueFinding, CritiquePattern, CritiqueRouteRequest, CritiqueRouteResponse, MCPOperation, MCPServer, OperationSchema, rpcError (+77 more)

### Community 14 - "Community 14"
Cohesion: 0.04
Nodes (74): gv(), split(), Principal, Span, SpanEvent, SpanStreamer, stepError, TailOptions (+66 more)

### Community 15 - "Community 15"
Cohesion: 0.06
Nodes (58): waitFor(), TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(), TestRESTRetriesTransientBrokerFailureWithFreshToken(), TestAlreadyEmittedIsPerVersion(), TestCursorRoundTripAndOverwrite(), TestDeletedCheckpointReadsAsNoCursor(), TestSourcesAreIsolated(), fakeState (+50 more)

### Community 16 - "Community 16"
Cohesion: 0.04
Nodes (51): Cluster, ClusterConfig, CoordinatedGenerationTracker, DedupStore, GenerationTracker, InMemoryDedupStore, Instance, LocalGenerationTracker (+43 more)

### Community 17 - "Community 17"
Cohesion: 0.04
Nodes (49): LineageBackend, LineageRecord, NoOpLineageBackend, PostgresLineageBackend, Export(), exportCSV(), exportNDJSON(), TestExportCSV() (+41 more)

### Community 18 - "Community 18"
Cohesion: 0.07
Nodes (57): ContractStore, SchemaDatasetFacet, SchemaField, GetContractViolation(), IsContractViolation(), NewContractStep(), setupContractStoreWithPaymentSchema(), setupContractStoreWithStrictContract() (+49 more)

### Community 19 - "Community 19"
Cohesion: 0.06
Nodes (53): JWTValidator, TestHTTPCorrelationIDsAreUnique(), hmacAuth, HMACConfig, HTTPSource, InboundAuth, jwtAuth, noAuth (+45 more)

### Community 20 - "Community 20"
Cohesion: 0.06
Nodes (44): init(), serveAgent(), DefaultConfig(), FromRouteConfig(), debugExposed(), exitResult, listenerAddrs(), Options (+36 more)

### Community 21 - "Community 21"
Cohesion: 0.07
Nodes (26): fetchRoutes(), handleStepConfigChange(), loadRoute(), cachedToken, Client, Options, ReauthRequiredError, tokenResponse (+18 more)

### Community 22 - "Community 22"
Cohesion: 0.08
Nodes (18): TestToJSONObjectMapsStructFieldsByJSONName(), TestToJSONObjectRejectsNonObjects(), toJSONObject(), DatabaseSink, envelopeLike, SinkConfig, Dataset, Job (+10 more)

### Community 23 - "Community 23"
Cohesion: 0.1
Nodes (26): Message, Metadata, Principal, ReplayEntry, bearerTransport, generateCorrelationID(), jsonEqual(), publishedCases() (+18 more)

### Community 24 - "Community 24"
Cohesion: 0.08
Nodes (22): CapabilitiesRequest, CapabilitiesResponse, Capability, LineageRecord, LineageRequest, LineageResponse, OperationErr, OperationError (+14 more)

### Community 25 - "Community 25"
Cohesion: 0.11
Nodes (14): isTruthy(), redactFields(), redactInNested(), redactPath(), HasAnyRole(), TestHasAnyRoleFailsClosed(), AuthorizeStep, PDPContext (+6 more)

### Community 26 - "Community 26"
Cohesion: 0.15
Nodes (19): RouteVersion, sortedMap, canonicalJSON(), ComputeRouteVersion(), newSortedMap(), routeToSortedMap(), sortKeys(), stepToSortedMap() (+11 more)

### Community 27 - "Community 27"
Cohesion: 0.33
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
- **241 isolated node(s):** `OperationError`, `OperationMetadata`, `ConformanceTest`, `ConformanceResult`, `ConformanceSuite` (+236 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 28`** (6 nodes): `checkpoint.go`, `SourceState`, `.AlreadyEmitted()`, `.Cursor()`, `.MarkEmitted()`, `.SetCursor()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 31`** (5 nodes): `ResizeObserverStub`, `.disconnect()`, `.observe()`, `.unobserve()`, `setup.ts`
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

- **Why does `contains()` connect `Community 6` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 17`, `Community 20`, `Community 22`, `Community 26`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Why does `copy()` connect `Community 1` to `Community 0`, `Community 2`, `Community 3`, `Community 5`, `Community 7`, `Community 8`, `Community 19`, `Community 20`, `Community 26`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Why does `is()` connect `Community 2` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 15`, `Community 20`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Are the 259 inferred relationships involving `NewMessage()` (e.g. with `mapRecord()` and `TestRecordLineage()`) actually correct?**
  _`NewMessage()` has 259 INFERRED edges - model-reasoned connections that need verification._
- **Are the 176 inferred relationships involving `NewChannel()` (e.g. with `TestWiretapMessageCopiedToTapSink()` and `TestWiretapOriginalContinuesDownstream()`) actually correct?**
  _`NewChannel()` has 176 INFERRED edges - model-reasoned connections that need verification._
- **Are the 143 inferred relationships involving `contains()` (e.g. with `TestAdmitRefusesAnOversizeModule()` and `TestManifestRefusals()`) actually correct?**
  _`contains()` has 143 INFERRED edges - model-reasoned connections that need verification._
- **Are the 85 inferred relationships involving `is()` (e.g. with `TestAdmitRefusesATamperedModule()` and `TestAdmitRefusesATamperedManifest()`) actually correct?**
  _`is()` has 85 INFERRED edges - model-reasoned connections that need verification._