package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	sigvard "github.com/sigvard-ai/sigvard-go"
)

// The Go form of the TypeScript SDK's test/webhooksVerify.test.ts (roadmap item F50.9).

// serverOf signs as the server does (Runs, Clients.Implementation/WebhookSignature.cs): "v1=" + lowercase hex of
// HMAC-SHA256(key = UTF-8(secret), data = UTF-8("<timestamp>.<body>")).
func serverOf(secret string, timestamp int64, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "." + body))
	return "v1=" + hex.EncodeToString(mac.Sum(nil))
}

// serverCombined is the combined header "t=<timestamp>,v1=<hex>".
func serverCombined(secret string, timestamp int64, body string) string {
	return "t=" + strconv.FormatInt(timestamp, 10) + "," + serverOf(secret, timestamp, body)
}

const (
	testSecret = "whsec-test-0123456789abcdef0123456789abcdef" // gitleaks:allow (a fake secret: the webhook test vector shared with the TypeScript and .NET tests)
	signedAt   = int64(1_765_700_000)
	// testBody is a body as WebhookPayloads.Of writes it (System.Text.Json, web defaults, nulls kept), with a non-ASCII
	// run name; byte for byte the TypeScript test's JSON.stringify of the same object.
	testBody = `{"id":"6f1c2a8e-0000-4000-8000-000000000001","type":"run.checkpoint_saved","createdAt":"2025-12-14T08:13:20+00:00",` +
		`"organizationId":"0b6d9a52-0000-4000-8000-000000000002","run":{"id":"7d2e1f30-0000-4000-8000-000000000003",` +
		`"name":"support-v3 été — run","status":"running","outcome":"A checkpoint was saved.","details":[],"costUsd":1.234,` +
		`"startedAt":"2025-12-14T08:00:00+00:00","endedAt":null,"durationSeconds":null,"stepsDone":500,"totalSteps":1000,` +
		`"lowestValLoss":0.91,"baselineValLoss":1.4,"link":"https://tuning.sigvard.ai/app/runs/7d2e1f30","problem":null,` +
		`"checkpoint":{"name":"checkpoint-500","step":500}}}`
)

var testNow = time.Unix(signedAt, 0).Add(42 * time.Second)

// headerOf answers a header written as a framework may hand it over: names as given, not canonical.
func headerOf(pairs ...string) http.Header {
	header := http.Header{}
	for i := 0; i+1 < len(pairs); i += 2 {
		header[pairs[i]] = append(header[pairs[i]], pairs[i+1])
	}
	return header
}

func refusal(t *testing.T, err error) *SignatureError {
	t.Helper()
	var refused *SignatureError
	if !errors.As(err, &refused) {
		t.Fatalf("got %T %v, want *SignatureError", err, err)
	}
	var failure sigvard.Error
	if !errors.As(err, &failure) {
		t.Fatal("a SignatureError is a sigvard.Error")
	}
	return refused
}

func TestVerifySignsAsTheServerDoesTheFixedVector(t *testing.T) {
	// python: hmac.new(SECRET.encode(), b"1765700000." + BODY.encode("utf-8"), hashlib.sha256).hexdigest()
	const vector = "v1=16b83ec310a03220459b41ce6c9b1f1efcecf55139116238380d8a38e22c3390"
	if got := serverOf(testSecret, signedAt, testBody); got != vector {
		t.Fatalf("signature %s", got)
	}
	event, err := Verify([]byte(testBody), headerOf("sigvard-signature", "t=1765700000,"+vector), testSecret, WithNow(testNow))
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != EventRunCheckpointSaved {
		t.Fatalf("type %s", event.Type)
	}
}

func TestVerifyAnswersTheTypedEvent(t *testing.T) {
	header := headerOf("sigvard-signature", serverCombined(testSecret, signedAt, testBody), "x-sigvard-event", "run.checkpoint_saved")
	event, err := Verify([]byte(testBody), header, testSecret, WithNow(testNow))
	if err != nil {
		t.Fatal(err)
	}
	if !event.Type.IsRun() || event.Run == nil || event.Flow != nil || event.Billing != nil || event.Endpoint != nil {
		t.Fatalf("event %+v", event)
	}
	if event.Run.Checkpoint == nil || event.Run.Checkpoint.Name != "checkpoint-500" || *event.Run.Checkpoint.Step != 500 {
		t.Fatalf("checkpoint %+v", event.Run.Checkpoint)
	}
	if event.Run.Name != "support-v3 été — run" || event.Run.EndedAt != nil || *event.Run.CostUsd != 1.234 {
		t.Fatalf("run %+v", event.Run)
	}
	if event.ID != "6f1c2a8e-0000-4000-8000-000000000001" || string(event.Raw) != testBody {
		t.Fatalf("id %s, raw %s", event.ID, event.Raw)
	}
}

func TestVerifyReadsACanonicalHeader(t *testing.T) {
	header := http.Header{}
	header.Set("Sigvard-Signature", serverCombined(testSecret, signedAt, testBody))
	if _, err := Verify([]byte(testBody), header, testSecret, WithNow(testNow)); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyReadsTheOlderSignatureWithItsTimestamp(t *testing.T) {
	header := headerOf("X-Sigvard-Signature", serverOf(testSecret, signedAt, testBody), "X-Sigvard-Timestamp", strconv.FormatInt(signedAt, 10))
	event, err := Verify([]byte(testBody), header, testSecret, WithNow(testNow))
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != EventRunCheckpointSaved {
		t.Fatalf("type %s", event.Type)
	}
}

func TestVerifyAcceptsTheOldOrTheNewSecretWhileOneRotates(t *testing.T) {
	header := headerOf("sigvard-signature", serverCombined(testSecret, signedAt, testBody))
	if _, err := Verify([]byte(testBody), header, "another-secret-0123456789abcdef0123", WithOtherSecrets(testSecret), WithNow(testNow)); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRefusesAWrongSecret(t *testing.T) {
	header := headerOf("sigvard-signature", serverCombined(testSecret, signedAt, testBody))
	_, err := Verify([]byte(testBody), header, testSecret+"x", WithNow(testNow))
	refused := refusal(t, err)
	if refused.Reason != FailureMismatch || refused.Code != "WEBHOOK_SIGNATURE_MISMATCH" {
		t.Fatalf("reason %s, code %s", refused.Reason, refused.Code)
	}
}

func TestVerifyRefusesATamperedBody(t *testing.T) {
	header := headerOf("sigvard-signature", serverCombined(testSecret, signedAt, testBody))
	_, err := Verify([]byte(strings.Replace(testBody, "1.234", "0.234", 1)), header, testSecret, WithNow(testNow))
	if refusal(t, err).Reason != FailureMismatch {
		t.Fatal(err)
	}
}

func TestVerifyRefusesASignedTimeMovedForwardWithTheOldSignature(t *testing.T) {
	forged := strings.Replace(serverCombined(testSecret, signedAt, testBody), "t=1765700000", "t=1765700010", 1)
	_, err := Verify([]byte(testBody), headerOf("sigvard-signature", forged), testSecret, WithNow(testNow))
	if refusal(t, err).Reason != FailureMismatch {
		t.Fatal(err)
	}
}

func TestVerifyRefusesAnOldPostAsAReplayAndOneFromTheFuture(t *testing.T) {
	now := WithNow(time.Unix(signedAt, 0))
	old := headerOf("sigvard-signature", serverCombined(testSecret, signedAt-301, testBody))
	if _, err := Verify([]byte(testBody), old, testSecret, now); refusal(t, err).Reason != FailureExpired {
		t.Fatal(err)
	}
	ahead := headerOf("sigvard-signature", serverCombined(testSecret, signedAt+301, testBody))
	if _, err := Verify([]byte(testBody), ahead, testSecret, now); refusal(t, err).Reason != FailureExpired {
		t.Fatal(err)
	}
	edge := headerOf("sigvard-signature", serverCombined(testSecret, signedAt-300, testBody))
	if _, err := Verify([]byte(testBody), edge, testSecret, now); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify([]byte(testBody), old, testSecret, now, WithTolerance(600*time.Second)); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRefusesAPostWithNoSignatureOrOnlyHalfOfTheOlderPair(t *testing.T) {
	for _, header := range []http.Header{
		{},
		headerOf("x-sigvard-signature", serverOf(testSecret, signedAt, testBody)),
		headerOf("x-sigvard-timestamp", strconv.FormatInt(signedAt, 10)),
	} {
		if _, err := Verify([]byte(testBody), header, testSecret, WithNow(testNow)); refusal(t, err).Reason != FailureMissing {
			t.Fatalf("%v: %v", header, err)
		}
	}
}

func TestVerifyRefusesAHeaderItCannotRead(t *testing.T) {
	for _, value := range []string{"v1=abc", "t=1765700000", "t=soon," + serverOf(testSecret, signedAt, testBody)} {
		_, err := Verify([]byte(testBody), headerOf("sigvard-signature", value), testSecret, WithNow(testNow))
		if refusal(t, err).Reason != FailureMalformed {
			t.Fatalf("%s: %v", value, err)
		}
	}
	short := "t=1765700000,v1=" + strings.Repeat("0", 10)
	if _, err := Verify([]byte(testBody), headerOf("sigvard-signature", short), testSecret, WithNow(testNow)); refusal(t, err).Reason != FailureMismatch {
		t.Fatal(err)
	}
}

func TestVerifyRefusesASignedBodyThatIsNotAJSONEvent(t *testing.T) {
	slack := `{"text":"Run *support-v3* completed."}`
	_, err := Verify([]byte(slack), headerOf("sigvard-signature", serverCombined(testSecret, signedAt, slack)), testSecret, WithNow(testNow))
	if refusal(t, err).Reason != FailureBody {
		t.Fatal(err)
	}
}

func TestVerifyAnswersAnEventOfAShapeItDoesNotKnowAsItCame(t *testing.T) {
	later := `{"id":"e9","type":"run.something_new","createdAt":"2027-01-01T00:00:00+00:00","organizationId":"o1","run":"a text"}`
	event, err := Verify([]byte(later), headerOf("sigvard-signature", serverCombined(testSecret, signedAt, later)), testSecret, WithNow(testNow))
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != "run.something_new" || event.ID != "e9" || event.Run != nil || string(event.Raw) != later {
		t.Fatalf("event %+v", event)
	}
}

func TestVerifyAsksForASecret(t *testing.T) {
	header := headerOf("sigvard-signature", serverCombined(testSecret, signedAt, testBody))
	var invalid *sigvard.InvalidRequestError
	if _, err := Verify([]byte(testBody), header, "", WithNow(testNow)); !errors.As(err, &invalid) {
		t.Fatalf("got %T %v", err, err)
	}
	if _, err := Verify([]byte(testBody), header, testSecret, WithOtherSecrets(" "), WithNow(testNow)); !errors.As(err, &invalid) {
		t.Fatalf("got %T %v", err, err)
	}
	if _, err := Verify([]byte(testBody), header, testSecret, WithTolerance(-time.Second)); !errors.As(err, &invalid) {
		t.Fatalf("got %T %v", err, err)
	}
}
