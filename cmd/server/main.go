package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/gorilla/mux"
)

func main() {
	ctx := context.Background()

	p, err := cloudevents.NewHTTP()
	if err != nil {
		log.Fatalf("failed to create protocol: %v", err)
	}

	h, err := cloudevents.NewHTTPReceiveHandler(ctx, p, receive)
	if err != nil {
		log.Fatalf("failed to create handler: %v", err)
	}

	r := mux.NewRouter()

	// example API handler
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	r.Handle("/events", h)

	log.Printf("listening on on :8088")
	if err := http.ListenAndServe(":8088", r); err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
}

func receive(ctx context.Context, event cloudevents.Event) {
	switch event.Type() {
	case "com.cloudevents.sample.sent":
		log.Printf("received:\n%v", event)

		type example struct {
			ID      int    `json:"id"`
			Message string `json:"message"`
		}

		var data example

		if err := event.DataAs(&data); err != nil {
			log.Printf("failed to unmarshal data: %v", err)
		}

		log.Printf("unmarshaled: %+v", data)
	default:
		log.Printf("received:\n%v", event)
	}
}
