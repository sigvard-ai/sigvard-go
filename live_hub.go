package sigvard

import "strings"

// LiveHub names a hub of the live channel: each carries the topics of one area.
type LiveHub string

// The hubs of the live channel.
const (
	HubRuns         LiveHub = "runs"
	HubDatasets     LiveHub = "datasets"
	HubRequirements LiveHub = "requirements"
	HubModels       LiveHub = "models"
	HubFunctions    LiveHub = "functions"
	HubMachines     LiveHub = "machines"
	HubBilling      LiveHub = "billing"
	HubInference    LiveHub = "inference"
	HubOrganization LiveHub = "organization"
)

// hubPaths is where each hub lives under the host: the portals' hubs under /app, the Organization hub under /api.
var hubPaths = map[LiveHub]string{
	HubRuns:         "/app/runs/hub",
	HubDatasets:     "/app/datasets/hub",
	HubRequirements: "/app/dataset-requirements/hub",
	HubModels:       "/app/models/hub",
	HubFunctions:    "/app/functions/hub",
	HubMachines:     "/app/leases/hub",
	HubBilling:      "/app/billing/hub",
	HubInference:    "/app/inference/hub",
	HubOrganization: "/api/organization/hub",
}

// hubURL answers the address of a hub: the one WithHubURLs gave, else the API's base address without its /api followed
// by the hub's path (https://tuning.sigvard.ai/api gives https://tuning.sigvard.ai/app/runs/hub).
func hubURL(baseURL string, hub LiveHub, overrides map[string]string) string {
	if given := overrides[string(hub)]; given != "" {
		return strings.TrimRight(given, "/")
	}
	root := strings.TrimSuffix(strings.TrimRight(baseURL, "/"), "/api")
	return root + hubPaths[hub]
}
