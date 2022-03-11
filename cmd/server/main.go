package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/gorilla/mux"
)

type example struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}

func main() {
	ctx := context.Background()

	er := NewEventRouter(ctx)

	er.HandleFunc("com.cloudevents.sample.sent", func(ctx context.Context, event cloudevents.Event) {
		var data example

		if err := event.DataAs(&data); err != nil {
			log.Printf("failed to unmarshal data: %v", err)
		}

		log.Printf("received:\n%v", event)
		log.Printf("unmarshaled: %+v", data)
	})

	r := mux.NewRouter()

	// example API handler
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	r.Handle("/events", er)

	log.Printf("listening on on :8088")
	if err := http.ListenAndServe(":8088", r); err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
}
