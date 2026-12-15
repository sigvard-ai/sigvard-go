package inference

import (
	"testing"
	"time"
)

func TestErrorFromAnswerTakesTheStatusOfTheTypeInsideAStreamAndTheTypeForAMissingCode(t *testing.T) {
	failure := errorFromAnswer(0, []byte(`{"error":{"message":"Slow down.","type":"rate_limit_error"}}`), time.Second, "r", "Completions")
	if failure.Kind != KindRateLimit || failure.Status != 429 || failure.Code != "rate_limit_error" || failure.RetryAfter != time.Second {
		t.Fatalf("%#v", failure)
	}
	failure = errorFromAnswer(0, []byte(`{"error":{"message":"x","type":"odd","code":42}}`), 0, "", "")
	if failure.Kind != KindServer || failure.Status != 500 || failure.Code != "42" {
		t.Fatalf("%#v", failure)
	}
	failure = errorFromAnswer(502, []byte(`{"error":"The model is gone."}`), time.Second, "", "")
	if failure.Kind != KindServer || failure.Message != "The model is gone." || failure.RetryAfter != 0 {
		t.Fatalf("%#v", failure)
	}
	failure = errorFromAnswer(422, []byte(`not json`), 0, "", "")
	if failure.Kind != KindInvalidRequest || failure.Message != "The endpoint answered 422." {
		t.Fatalf("%#v", failure)
	}
}
