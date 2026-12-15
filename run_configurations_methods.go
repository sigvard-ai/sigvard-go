package sigvard

import "context"

// The methods of client.Runs.Configurations: run settings saved under a name, to start a draft
// from.

// List answers the saved settings.
func (s *RunConfigurationsService) List(ctx context.Context, opts ...RequestOption) ([]SavedConfigurationView, error) {
	return s.client.Raw.ListSavedConfigurations(ctx, opts...)
}

// Save saves settings under a name.
func (s *RunConfigurationsService) Save(ctx context.Context, configuration SaveRunConfigurationRequest, opts ...RequestOption) (*SavedConfigurationView, error) {
	return s.client.Raw.SaveRunConfiguration(ctx, SaveRunConfigurationParams{Body: &configuration}, opts...)
}

// Delete deletes saved settings.
func (s *RunConfigurationsService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.Raw.DeleteSavedConfiguration(ctx, DeleteSavedConfigurationParams{ID: id}, opts...)
}
