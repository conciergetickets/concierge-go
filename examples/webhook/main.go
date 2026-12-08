// Receive Concierge webhooks on :8080/webhooks. Needs CONCIERGE_WEBHOOK_SECRET.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/conciergetickets/concierge-go/webhook"
)

func main() {
	h := webhook.Middleware(os.Getenv("CONCIERGE_WEBHOOK_SECRET"))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, _ := webhook.FromContext(r.Context())
		log.Printf("%s at %s: %s", ev.Event, ev.Timestamp, ev.Data)
	}))
	http.Handle("/webhooks", h)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
