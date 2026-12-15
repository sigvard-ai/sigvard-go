package sigvard

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The Go form of the TypeScript SDK's test/WebhooksResource.test.ts (roadmap item F50.9).

const hooksPath = "/api/runs/organization/webhooks"

var hexSecret = regexp.MustCompile(`^[0-9a-f]{64}$`)

func webhookView() map[string]any {
	return map[string]any{"id": "w1", "url": "https://example.com/hook", "kinds": []string{"run.completed"},
		"createdAt": "2026-12-14T10:00:00Z", "format": "json", "secretSet": true, "enabled": true}
}

func webhookDelivery() map[string]any {
	return map[string]any{"id": "d1", "webhookId": "w1", "host": "example.com", "event": "webhook.test", "runId": nil,
		"runName": nil, "status": "delivered", "attempts": 1, "maxAttempts": 6, "lastStatusCode": 200, "lastError": nil,
		"createdAt": "2026-12-14T10:00:00Z", "lastAttemptAt": nil, "nextAttemptAt": nil, "deliveredAt": "2026-12-14T10:00:01Z"}
}

func webhooksClient(t *testing.T, routes map[string][]fakeAnswer) (*Client, *fakeAPI) {
	t.Helper()
	routes["POST /api/auth/pat/exchange"] = []fakeAnswer{exchangeAnswer("org-1", 60)}
	api := newFakeAPI(t, routes)
	return newTestClient(t, api), api
}

func TestWebhooksListsTheWebhooksAndTheDeliveries(t *testing.T) {
	list := map[string]any{"changeable": true, "text": nil, "webhooks": []any{webhookView()}, "kinds": []any{}, "maxWebhooks": 10}
	client, api := webhooksClient(t, map[string][]fakeAnswer{
		"GET " + hooksPath:                 {okAnswer(list)},
		"GET " + hooksPath + "/deliveries": {okAnswer([]any{webhookDelivery()})},
	})
	ctx := context.Background()
	got, err := client.Webhooks.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Webhooks) != 1 || got.Webhooks[0].ID != "w1" || got.MaxWebhooks != 10 {
		t.Fatalf("list %+v", got)
	}
	mustEqual(t, lastCall(api).path, hooksPath, "list path")
	deliveries, err := client.Webhooks.Deliveries(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 1 || deliveries[0].ID != "d1" || deliveries[0].Status != "delivered" {
		t.Fatalf("deliveries %+v", deliveries)
	}
	mustEqual(t, lastCall(api).path, hooksPath+"/deliveries", "deliveries path")
}

func TestWebhooksCreatesWithTheCallersSecretAndAnswersIt(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{"POST " + hooksPath: {okAnswer(webhookView())}})
	secret := strings.Repeat("a", 40)
	created, err := client.Webhooks.Create(context.Background(), CreateWebhookInput{URL: "https://example.com/hook",
		Kinds: []string{"run.completed", "endpoint.ready"}, Secret: "  " + secret + " "})
	if err != nil {
		t.Fatal(err)
	}
	call := lastCall(api)
	mustEqual(t, call.method, "POST", "method")
	mustJSONBody(t, call, `{"url":"https://example.com/hook","kinds":["run.completed","endpoint.ready"],"format":"json","secret":"`+secret+`"}`)
	mustEqual(t, created.Secret, secret, "secret answered")
	mustEqual(t, created.ID, "w1", "webhook answered")
}

func TestWebhooksGeneratesASecretWhenNoneIsGiven(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{"POST " + hooksPath: {okAnswer(webhookView())}})
	ctx := context.Background()
	created, err := client.Webhooks.Create(ctx, CreateWebhookInput{URL: "https://example.com/hook", Kinds: []string{"run.failed"}, Format: WebhookFormatSlack})
	if err != nil {
		t.Fatal(err)
	}
	if !hexSecret.MatchString(created.Secret) {
		t.Fatalf("secret %q", created.Secret)
	}
	mustJSONBody(t, lastCall(api), `{"url":"https://example.com/hook","kinds":["run.failed"],"format":"slack","secret":"`+created.Secret+`"}`)
	again, err := client.Webhooks.Create(ctx, CreateWebhookInput{URL: "https://example.com/hook", Kinds: []string{"run.failed"}})
	if err != nil {
		t.Fatal(err)
	}
	if again.Secret == created.Secret {
		t.Fatal("the same secret twice")
	}
}

func TestWebhooksRefusesAShortOrSpacedSecretBeforeCalling(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{})
	ctx := context.Background()
	var invalid *InvalidRequestError
	if _, err := client.Webhooks.Create(ctx, CreateWebhookInput{URL: "https://example.com/hook", Secret: "short"}); !errors.As(err, &invalid) {
		t.Fatalf("short secret: %T %v", err, err)
	}
	if _, err := client.Webhooks.RotateSecret(ctx, "w1", strings.Repeat("a", 20)+" "+strings.Repeat("b", 20)); !errors.As(err, &invalid) {
		t.Fatalf("spaced secret: %T %v", err, err)
	}
	if _, err := client.Webhooks.RotateSecret(ctx, "w1", strings.Repeat("a", 513)); !errors.As(err, &invalid) {
		t.Fatalf("long secret: %T %v", err, err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestWebhooksTurnsAWebhookOnAndOff(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{"PUT " + hooksPath + "/w1/enabled": {okAnswer(nil)}})
	ctx := context.Background()
	if err := client.Webhooks.Disable(ctx, "w1"); err != nil {
		t.Fatal(err)
	}
	call := lastCall(api)
	mustEqual(t, call.method, "PUT", "method")
	mustEqual(t, call.path, hooksPath+"/w1/enabled", "path")
	mustJSONBody(t, call, `{"enabled":false}`)
	if err := client.Webhooks.Enable(ctx, "w1"); err != nil {
		t.Fatal(err)
	}
	mustJSONBody(t, lastCall(api), `{"enabled":true}`)
}

func TestWebhooksRotatesTheSecretGivenOrGenerated(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{"PUT " + hooksPath + "/w1/secret": {okAnswer(nil)}})
	ctx := context.Background()
	given := strings.Repeat("z", 32)
	rotated, err := client.Webhooks.RotateSecret(ctx, "w1", given)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rotated, &RotatedWebhookSecret{Secret: given}) {
		t.Fatalf("rotated %+v", rotated)
	}
	call := lastCall(api)
	mustEqual(t, call.method, "PUT", "method")
	mustEqual(t, call.path, hooksPath+"/w1/secret", "path")
	mustJSONBody(t, call, `{"secret":"`+given+`"}`)
	generated, err := client.Webhooks.RotateSecret(ctx, "w1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !hexSecret.MatchString(generated.Secret) {
		t.Fatalf("secret %q", generated.Secret)
	}
	mustJSONBody(t, lastCall(api), `{"secret":"`+generated.Secret+`"}`)
}

func TestWebhooksDeletesAndTestsAWebhook(t *testing.T) {
	client, api := webhooksClient(t, map[string][]fakeAnswer{
		"DELETE " + hooksPath + "/w1":    {okAnswer(nil)},
		"POST " + hooksPath + "/w1/test": {okAnswer(webhookDelivery())},
	})
	ctx := context.Background()
	if err := client.Webhooks.Delete(ctx, "w1"); err != nil {
		t.Fatal(err)
	}
	mustEqual(t, lastCall(api).method+" "+lastCall(api).path, "DELETE "+hooksPath+"/w1", "delete")
	delivery, err := client.Webhooks.Test(ctx, "w1")
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, delivery.Event, "webhook.test", "delivery")
	mustEqual(t, lastCall(api).method+" "+lastCall(api).path, "POST "+hooksPath+"/w1/test", "test")
}
