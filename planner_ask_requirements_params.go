package sigvard

// AskRequirementsParams is what Planner.Requirements.Request asks the requirements for: the API's request
// (AskRequirementsRequest), with the settings and the choices taken as the planner and the draft answer them
// (TrainingConfigurationResult.Configuration and ParameterChoices, RunDraftView.Config and Choices). The API reads both
// as JSON objects; to send other JSON objects, use client.Raw.AskDatasetRequirements.
type AskRequirementsParams struct {
	// Config holds the settings.
	Config *RunConfig `json:"config,omitzero"`
	// EditedFields names the settings the person chose, which the planner keeps.
	EditedFields []string `json:"editedFields,omitzero"`
	// Choices holds the explicit choices the dependent settings are resolved from.
	Choices *TrainingParameterChoices `json:"choices,omitzero"`
	// Retry asks again for requirements that failed.
	Retry *bool `json:"retry,omitzero"`
	// Columns maps the dataset's columns to their roles.
	Columns map[string]JsonNode `json:"columns,omitzero"`
	// Mix holds the datasets mixed into the training, when there are several.
	Mix []RequirementsDatasetMixChoice `json:"mix,omitzero"`
}
