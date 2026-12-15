package webhooks_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/sigvard-ai/sigvard-go/webhooks"
)

func onCompleted(run *webhooks.Run) { fmt.Println(run.Name) }

// A net/http receiver: read the raw body, verify it, act on the event, answer 2xx.
func ExampleVerify() {
	http.HandleFunc("POST /sigvard/events", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "unreadable body", http.StatusBadRequest)
			return
		}
		event, err := webhooks.Verify(body, r.Header, os.Getenv("SIGVARD_WEBHOOK_SECRET"))
		var refused *webhooks.SignatureError
		if errors.As(err, &refused) {
			http.Error(w, "signature refused", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "receiver misconfigured", http.StatusInternalServerError)
			return
		}
		if event.Type == webhooks.EventRunCompleted {
			onCompleted(event.Run)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
