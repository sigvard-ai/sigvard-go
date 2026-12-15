package sigvard

import (
	"encoding/json"
	"reflect"
	"slices"
	"sort"
)

// liveTopics is the topic catalogue, filled by the Topic variables below as the package starts.
var liveTopics = map[TopicPattern]TopicEntry{}

// topic adds a topic to the catalogue and answers it typed by its payload.
func topic[T any](pattern TopicPattern, entry TopicEntry) Topic[T] {
	entry.Pattern = pattern
	entry.Payload = reflect.TypeFor[T]()
	liveTopics[pattern] = entry
	return Topic[T]{Pattern: pattern}
}

// LiveTopics answers the topic catalogue: every topic the hubs publish, as the guide's Monitor page lists them, with
// its hub, the scopes it takes, the read its payload mirrors and the payload's Go type. The answer is a copy.
func LiveTopics() map[TopicPattern]TopicEntry {
	copied := make(map[TopicPattern]TopicEntry, len(liveTopics))
	for pattern, entry := range liveTopics {
		entry.Scopes = slices.Clone(entry.Scopes)
		copied[pattern] = entry
	}
	return copied
}

// LiveTopicPatterns answers the catalogue's patterns, sorted.
func LiveTopicPatterns() []TopicPattern {
	patterns := make([]TopicPattern, 0, len(liveTopics))
	for pattern := range liveTopics {
		patterns = append(patterns, pattern)
	}
	sort.Slice(patterns, func(i, j int) bool { return patterns[i] < patterns[j] })
	return patterns
}

// The scopes most topics take.
var (
	scopesRuns      = []string{"runs:read"}
	scopesDatasets  = []string{"datasets:read"}
	scopesBilling   = []string{"billing:read"}
	scopesInference = []string{"inference:read"}
)

// The published topics, typed by their payloads: the data of the matching read, except the streams (metrics, console)
// and the frames the hubs build themselves. A json.RawMessage payload is one no published schema describes yet.
var (
	// Runs hub.
	TopicRunStatus         = topic[RunStatusFrame]("run:{id}:status", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRun", OrganizationFeed: true})
	TopicRunMetrics        = topic[MetricsFrame]("run:{id}:metrics", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunMetrics", Stream: true, OrganizationFeed: true})
	TopicRunEvents         = topic[ConsoleFrame]("run:{id}:events", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunEvents", Stream: true})
	TopicRunCheckpoints    = topic[json.RawMessage]("run:{id}:checkpoints", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicRunVRAM           = topic[json.RawMessage]("run:{id}:vram", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Stream: true})
	TopicRunGPU            = topic[json.RawMessage]("run:{id}:gpu", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Stream: true})
	TopicRunBilling        = topic[json.RawMessage]("run:{id}:billing", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicRunNotifications  = topic[json.RawMessage]("run:{id}:notifications", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicRunPreparation    = topic[RunPreparationView]("run:{id}:preparation", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunPreparation"})
	TopicRunAcquisition    = topic[json.RawMessage]("run:{id}:acquisition", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicRunProvisioning   = topic[json.RawMessage]("run:{id}:provisioning", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicRunIntelligence   = topic[RunIntelligenceView]("run:{id}:intelligence", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunIntelligence", OrganizationFeed: true})
	TopicRunCost           = topic[RunCostView]("run:{id}:cost", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunCost"})
	TopicRunLifecycle      = topic[RunLifecycleView]("run:{id}:lifecycle", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetRunLifecycle"})
	TopicRunHubPushes      = topic[[]HubPushView]("run:{id}:hub-pushes", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "ListHubPushes", OrganizationFeed: true})
	TopicRunExportTracking = topic[[]TrackingExportView]("run:{id}:export-tracking", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "ListTrackingExports", OrganizationFeed: true})
	TopicRunExports        = topic[CheckpointExportsView]("run:{id}:exports:{save}", TopicEntry{Hub: HubRuns, Scopes: []string{"exports:write"}, Read: "ListCheckpointExports"})
	TopicRunsList          = topic[json.RawMessage]("runs:list:{org}", TopicEntry{Hub: HubRuns, Scopes: scopesRuns})
	TopicOrgNotices        = topic[RunNoticesView]("org:{org}:notices", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetOrganizationRunNotices", OrganizationFeed: true})
	TopicOrgSweeps         = topic[[]SweepView]("org:{org}:sweeps", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "ListSweeps", OrganizationFeed: true})
	TopicSweepDetail       = topic[SweepView]("sweep:{id}:detail", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetSweep"})
	TopicOrgFlows          = topic[[]FlowView]("org:{org}:flows", TopicEntry{Hub: HubRuns, Scopes: []string{"runs:read", "flows:read"}, Read: "ListFlows", OrganizationFeed: true})
	TopicFlowRuns          = topic[[]FlowRunView]("flow:{id}:runs", TopicEntry{Hub: HubRuns, Scopes: []string{"runs:read", "flows:read"}, Read: "ListFlowRuns"})
	TopicFlowTimeline      = topic[[]FlowTimelineEntryView]("flow:{id}:timeline", TopicEntry{Hub: HubRuns, Scopes: []string{"runs:read", "flows:read"}, Read: "GetFlowTimeline"})
	TopicComparisonDetail  = topic[SavedComparisonView]("comparison:{id}:detail", TopicEntry{Hub: HubRuns, Scopes: scopesRuns, Read: "GetSavedComparison"})
	TopicOrgEvents         = topic[OrganizationEventsFrame]("org:{org}:events", TopicEntry{Hub: HubRuns, Scopes: []string{"events:read", "runs:read"}, OrganizationFeed: true})

	// Datasets hub.
	TopicDatasetDetail      = topic[DatasetView]("dataset:{id}:detail", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets, Read: "GetDataset"})
	TopicDatasetRevisions   = topic[[]DatasetRevisionEntryView]("dataset:{id}:revisions", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets, Read: "ListDatasetRevisions"})
	TopicDatasetMeasurement = topic[json.RawMessage]("dataset:{id}:measurement", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets})
	TopicDatasetStages      = topic[json.RawMessage]("dataset:{id}:stages", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets})
	TopicDatasetProgress    = topic[json.RawMessage]("dataset:{id}:progress", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets})
	TopicOrgDatasets        = topic[[]DatasetView]("org:{org}:datasets", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets, Read: "ListDatasets"})
	TopicOrgDatasetImports  = topic[[]DatasetImportView]("org:{org}:dataset-imports", TopicEntry{Hub: HubDatasets, Scopes: scopesDatasets, Read: "ListDatasetImports"})

	// Requirements hub.
	TopicRequirements = topic[RequirementViewModel]("requirements:{org}:{dataset}:{model}:{inputSha256}", TopicEntry{Hub: HubRequirements, Scopes: scopesRuns, Read: "GetDatasetRequirements"})

	// Models hub.
	TopicOrgModelsLocal     = topic[[]ModelView]("org:{org}:models-local", TopicEntry{Hub: HubModels, Scopes: []string{"models:read"}, Read: "GetLocalModels"})
	TopicOrgModelsFineTuned = topic[[]FineTunedModelView]("org:{org}:models-fine-tuned", TopicEntry{Hub: HubModels, Scopes: []string{"models:read"}, Read: "ListFineTunedModels"})

	// Functions hub.
	TopicOrgFunctions   = topic[[]FunctionSummaryView]("org:{org}:functions", TopicEntry{Hub: HubFunctions, Scopes: []string{"functions:read"}, Read: "ListFunctions"})
	TopicFunctionDetail = topic[FunctionView]("function:{id}:detail", TopicEntry{Hub: HubFunctions, Scopes: []string{"functions:read"}, Read: "GetFunction"})

	// Machines hub.
	TopicUserOffers = topic[json.RawMessage]("user:{user}:offers", TopicEntry{Hub: HubMachines, Scopes: []string{"runs:draft"}})

	// Billing hub.
	TopicOrgAccount        = topic[json.RawMessage]("org:{org}:account", TopicEntry{Hub: HubBilling, Scopes: scopesBilling})
	TopicOrgPlan           = topic[CurrentPlanView]("org:{org}:plan", TopicEntry{Hub: HubBilling, Scopes: scopesBilling, Read: "GetOrganizationPlan"})
	TopicOrgUsage          = topic[OrganizationUsageView]("org:{org}:usage", TopicEntry{Hub: HubBilling, Scopes: scopesBilling, Read: "GetOrganizationUsage"})
	TopicOrgStorage        = topic[StorageUsageView]("org:{org}:storage", TopicEntry{Hub: HubBilling, Scopes: scopesBilling, Read: "GetOrganizationStorage"})
	TopicOrgNoticesBilling = topic[BillingNoticesView]("org:{org}:notices#billing", TopicEntry{Hub: HubBilling, Scopes: scopesBilling, Read: "GetOrganizationBillingNotices"})
	TopicOrgAutoTopUp      = topic[AutoTopUpView]("org:{org}:auto-top-up", TopicEntry{Hub: HubBilling, Scopes: scopesBilling, Read: "GetOrganizationAutoTopUp"})
	TopicOrgTopUp          = topic[TopUpView]("org:{org}:top-up:{id}", TopicEntry{Hub: HubBilling, Scopes: scopesBilling})

	// Inference hub.
	TopicOrgDeploys         = topic[[]DeployView]("org:{org}:deploys", TopicEntry{Hub: HubInference, Scopes: scopesInference, Read: "ListDeploys", OrganizationFeed: true})
	TopicOrgPulse           = topic[[]DeployPulseView]("org:{org}:pulse", TopicEntry{Hub: HubInference, Scopes: scopesInference, Read: "ListDeployPulses", OrganizationFeed: true})
	TopicDeployProvisioning = topic[json.RawMessage]("deploy:{id}:provisioning", TopicEntry{Hub: HubInference, Scopes: scopesInference})
	TopicDeployEvents       = topic[json.RawMessage]("deploy:{id}:events", TopicEntry{Hub: HubInference, Scopes: scopesInference, Stream: true})
	TopicDeployTraffic      = topic[json.RawMessage]("deploy:{id}:traffic", TopicEntry{Hub: HubInference, Scopes: scopesInference, Stream: true})
	TopicDeployConfig       = topic[DeployConfigFrame]("deploy:{id}:config", TopicEntry{Hub: HubInference, Scopes: scopesInference})
	TopicDeployTelemetry    = topic[DeployTelemetryView]("deploy:{id}:telemetry", TopicEntry{Hub: HubInference, Scopes: scopesInference, Read: "GetDeployTelemetry"})
	TopicDeploySamples      = topic[[]DeploySampleView]("deploy:{id}:samples", TopicEntry{Hub: HubInference, Scopes: scopesInference, Read: "GetDeploySamples"})
	TopicDeployBenchmark    = topic[ServingBenchmarkView]("deploy:{id}:benchmark", TopicEntry{Hub: HubInference, Scopes: scopesInference, Read: "GetLatestServingBenchmark"})
	TopicDeployKeys         = topic[[]DeployKeyView]("deploy:{id}:keys", TopicEntry{Hub: HubInference, Scopes: []string{"inference:keys"}, Read: "ListDeployKeys"})
	TopicOrgEventsInference = topic[OrganizationEventsFrame]("org:{org}:events#inference", TopicEntry{Hub: HubInference, Scopes: []string{"events:read", "inference:read"}, OrganizationFeed: true})

	// Organization hub.
	TopicPlatformStatus = topic[PlatformStatusView]("platform:status", TopicEntry{Hub: HubOrganization, Scopes: []string{}, Read: "GetOrganizationPlatformStatus"})
	TopicOrgHostPolicy  = topic[OrganizationHostPolicyView]("org:{org}:host-policy", TopicEntry{Hub: HubOrganization, Scopes: scopesRuns, Read: "GetOrganizationSettingsHostPolicy"})
	TopicOrgHubToken    = topic[OrganizationHubTokenView]("org:{org}:hub-token", TopicEntry{Hub: HubOrganization, Scopes: []string{"models:read"}, Read: "GetOrganizationSettingsHubToken"})
)
