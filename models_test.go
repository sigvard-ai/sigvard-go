package sigvard

import "testing"

func TestModelsMapEveryMethodToItsRouteAndArguments(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/models":                         {okAnswer([]any{map[string]any{"repoId": "org/base"}})},
		"GET /api/models/by-repo":                 {okAnswer(map[string]any{"repoId": "org/base", "status": "ready"})},
		"POST /api/models":                        {okAnswer(map[string]any{"repoId": "org/new", "status": "importing"})},
		"POST /api/models/import/cancel":          {okAnswer(nil)},
		"DELETE /api/models":                      {okAnswer(nil)},
		"POST /api/models/remote-code-consents":   {okAnswer(map[string]any{"repoId": "org/new"})},
		"DELETE /api/models/remote-code-consents": {okAnswer(nil)},
		"GET /api/models/unified-search":          {okAnswer(map[string]any{"items": []any{}})},
		"GET /api/models/fine-tuned":              {okAnswer([]any{map[string]any{"id": "f1"}})},
		"DELETE /api/models/fine-tuned/f1":        {okAnswer(nil)},
	})
	ctx := testContext(t)
	m := client.Models
	list, err := m.List(ctx)
	mustNoError(t, err)
	mustLen(t, list, 1, "models")
	mustEqual(t, list[0].RepoID, "org/base", "the listed model")
	model, err := m.Get(ctx, "org/base")
	mustNoError(t, err)
	mustEqual(t, string(model.Status), "ready", "the status")
	_, err = m.Import(ctx, "org/new")
	mustNoError(t, err)
	mustNoError(t, m.Cancel(ctx, "org/new"))
	mustNoError(t, m.Delete(ctx, "org/new"))
	_, err = m.ConsentRemoteCode(ctx, "org/new", "abc")
	mustNoError(t, err)
	mustNoError(t, m.RevokeRemoteCode(ctx, "org/new", "abc"))
	_, err = m.Find(ctx, SearchModelsParams{Q: Ptr("llama")})
	mustNoError(t, err)
	tuned, err := m.FineTuned.List(ctx)
	mustNoError(t, err)
	mustLen(t, tuned, 1, "fine-tuned models")
	mustNoError(t, m.FineTuned.Delete(ctx, "f1"))

	calls := api.allCalls()
	mustRoutes(t, routesOf(calls), []string{
		"GET /models",
		"GET /models/by-repo?repoId=org%2Fbase",
		"POST /models",
		"POST /models/import/cancel?repoId=org%2Fnew",
		"DELETE /models?repoId=org%2Fnew",
		"POST /models/remote-code-consents",
		"DELETE /models/remote-code-consents?repoId=org%2Fnew&revision=abc",
		"GET /models/unified-search?q=llama",
		"GET /models/fine-tuned",
		"DELETE /models/fine-tuned/f1",
	})
	mustJSON(t, calls[2].body, `{"repoId":"org/new"}`)
	mustJSON(t, calls[5].body, `{"repoId":"org/new","revision":"abc"}`)
}

func TestModelsFollowTheHubSearchCursorAndPageTheCatalogueByOffset(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"GET /api/models/search": {
			okAnswer(map[string]any{"models": []any{map[string]any{"repoId": "a"}}, "nextCursor": "c2"}),
			okAnswer(map[string]any{"models": []any{map[string]any{"repoId": "b"}}, "nextCursor": nil}),
		},
		"GET /api/models/page": {
			okAnswer(map[string]any{"items": []any{map[string]any{"repoId": "x"}}, "total": 2, "next": 1}),
			okAnswer(map[string]any{"items": []any{map[string]any{"repoId": "y"}}, "total": 2, "next": nil}),
		},
	})
	ctx := testContext(t)
	found, err := Collect(client.Models.Search(&SearchHubParams{Query: Ptr("qwen"), Limit: Ptr(1), MinParams: Ptr(int64(1)),
		Task: Ptr("text-generation")}).All(ctx), 0)
	mustNoError(t, err)
	mustLen(t, found, 2, "Hub models")
	mustEqual(t, found[0].RepoID+found[1].RepoID, "ab", "the Hub models")
	catalogue, err := Collect(client.Models.Page(&GetModelCataloguePageParams{Limit: Ptr(1)}).All(ctx), 0)
	mustNoError(t, err)
	mustLen(t, catalogue, 2, "catalogue models")
	mustEqual(t, catalogue[0].RepoID+catalogue[1].RepoID, "xy", "the catalogue")
	mustRoutes(t, routesOf(api.allCalls()), []string{
		"GET /models/search?Limit=1&Query=qwen&Task=text-generation&min_params=1",
		"GET /models/search?Cursor=c2&Limit=1&Query=qwen&Task=text-generation&min_params=1",
		"GET /models/page?limit=1",
		"GET /models/page?limit=1&offset=1",
	})
}
