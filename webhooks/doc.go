// Package webhooks receives the organization's webhooks: Verify checks a post's signature and answers its typed
// Event. Managing the webhooks is client.Webhooks of package sigvard.
//
// Verify needs the raw body exactly as received: a body parsed to JSON and written again does not verify. Answer 2xx
// once the event is stored: a post without a 2xx is tried again for about seven hours with the same event ID, so treat
// an ID you have seen as a repeat. While a secret rotates, pass the new one and the old one with WithOtherSecrets.
//
//	http.HandleFunc("POST /sigvard/events", func(w http.ResponseWriter, r *http.Request) {
//		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
//		if err != nil {
//			http.Error(w, "unreadable body", http.StatusBadRequest)
//			return
//		}
//		event, err := webhooks.Verify(body, r.Header, os.Getenv("SIGVARD_WEBHOOK_SECRET"))
//		var refused *webhooks.SignatureError
//		if errors.As(err, &refused) {
//			http.Error(w, "signature refused", http.StatusBadRequest)
//			return
//		}
//		if err != nil {
//			http.Error(w, "receiver misconfigured", http.StatusInternalServerError)
//			return
//		}
//		if event.Type == webhooks.EventRunCompleted {
//			onCompleted(event.Run)
//		}
//		w.WriteHeader(http.StatusNoContent)
//	})
package webhooks
