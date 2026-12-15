package sigvard

import "context"

// The methods of client.Models and client.Models.FineTuned, the Go form of the TypeScript SDK's
// ModelsResource and FineTunedModelsResource.

// List answers the organization's base models, whole.
func (s *ModelsService) List(ctx context.Context, opts ...RequestOption) ([]ModelView, error) {
	return s.client.Raw.GetLocalModels(ctx, opts...)
}

// Page reads the organization's model catalogue page by page, with a tab, a search, a sort and the page size (params
// may be nil; its Offset is where the reading starts).
func (s *ModelsService) Page(params *GetModelCataloguePageParams, opts ...RequestOption) *Pager[ModelView, int] {
	var p GetModelCataloguePageParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, offset *int) (Page[ModelView, int], error) {
		page := p
		page.Offset = offset
		answer, err := s.client.Raw.GetModelCataloguePage(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[ModelView, int]{}, err
		}
		result := Page[ModelView, int]{Items: answer.Items}
		if answer.Next != nil && *answer.Next > 0 {
			result.Next = answer.Next
		}
		return result, nil
	}, p.Offset)
}

// Search searches the Hub's models page by page, following the cursor for you: the words, the size range in
// parameters, a sort, a task and the page size (params may be nil; its Cursor is where the reading starts).
//
//	for model, err := range client.Models.Search(&sigvard.SearchHubParams{Query: sigvard.Ptr("qwen")}).All(ctx) {
func (s *ModelsService) Search(params *SearchHubParams, opts ...RequestOption) *Pager[HubSearchResultView, string] {
	var p SearchHubParams
	if params != nil {
		p = *params
	}
	return NewPager(func(ctx context.Context, cursor *string) (Page[HubSearchResultView, string], error) {
		page := p
		page.Cursor = cursor
		answer, err := s.client.Raw.SearchHub(ctx, page, opts...)
		if err != nil || answer == nil {
			return Page[HubSearchResultView, string]{}, err
		}
		result := Page[HubSearchResultView, string]{Items: answer.Models}
		if answer.NextCursor != "" {
			next := answer.NextCursor
			result.Next = &next
		}
		return result, nil
	}, p.Cursor)
}

// Find is the unified search over the organization's models.
func (s *ModelsService) Find(ctx context.Context, params SearchModelsParams, opts ...RequestOption) (*ModelsServiceSearchResults, error) {
	return s.client.Raw.SearchModels(ctx, params, opts...)
}

// Get answers one model by its Hub repository, with its Status (importing, parameterized, ready, failed ...).
func (s *ModelsService) Get(ctx context.Context, repoID string, opts ...RequestOption) (*ModelView, error) {
	return s.client.Raw.GetModelByRepo(ctx, GetModelByRepoParams{RepoID: repoID}, opts...)
}

// Import adds a model: its repository is read from the Hub (architecture, size, files); Get follows its Status.
func (s *ModelsService) Import(ctx context.Context, repoID string, opts ...RequestOption) (*ModelView, error) {
	return s.client.Raw.AddModel(ctx, AddModelParams{Body: &AddModelRequest{RepoID: &repoID}}, opts...)
}

// Cancel stops a model's import.
func (s *ModelsService) Cancel(ctx context.Context, repoID string, opts ...RequestOption) error {
	return s.client.Raw.CancelModelImport(ctx, CancelModelImportParams{RepoID: repoID}, opts...)
}

// Delete removes a model from the organization's models.
func (s *ModelsService) Delete(ctx context.Context, repoID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteModel(ctx, DeleteModelParams{RepoID: repoID}, opts...)
}

// ConsentRemoteCode consents, as the organization's owner, to running the code a model ships to build itself, for one revision.
func (s *ModelsService) ConsentRemoteCode(ctx context.Context, repoID, revision string, opts ...RequestOption) (*RemoteCodeConsentView, error) {
	return s.client.Raw.GrantRemoteCodeConsent(ctx, GrantRemoteCodeConsentParams{
		Body: &GrantRemoteCodeConsentRequest{RepoID: &repoID, Revision: &revision}}, opts...)
}

// RevokeRemoteCode withdraws that consent.
func (s *ModelsService) RevokeRemoteCode(ctx context.Context, repoID, revision string, opts ...RequestOption) error {
	return s.client.Raw.RevokeRemoteCodeConsent(ctx, RevokeRemoteCodeConsentParams{RepoID: repoID, Revision: revision}, opts...)
}

// List answers the organization's fine-tuned models.
func (s *FineTunedModelsService) List(ctx context.Context, opts ...RequestOption) ([]FineTunedModelView, error) {
	return s.client.Raw.ListFineTunedModels(ctx, opts...)
}

// Delete removes a fine-tuned model from Models.
func (s *FineTunedModelsService) Delete(ctx context.Context, fineTunedModelID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteFineTunedModel(ctx, DeleteFineTunedModelParams{FineTunedModelID: fineTunedModelID}, opts...)
}
