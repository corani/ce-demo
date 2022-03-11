package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/corani/ce-demo/internal/cemux"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type example struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}

func main() {
	ctx := context.Background()

	r := mux.NewRouter()

	// example API handler
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	er := cemux.NewRouter(ctx)

	er.HandleFunc("com.cloudevents.sample.sent", handleExample)

	r.Handle("/events", er)

	log.Printf("listening on on :8088")
	if err := http.ListenAndServe(":8088", r); err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
}

func handleExample(ctx context.Context, event cloudevents.Event) (*cloudevents.Event, error) {
	var data example

	if err := event.DataAs(&data); err != nil {
		err = fmt.Errorf("failed to unmarshal data: %w", err)

		log.Printf("%v", err)

		return nil, cloudevents.NewHTTPResult(http.StatusBadRequest, err.Error())
	}

	log.Printf("received:\n%v", event)
	log.Printf("unmarshaled: %+v", data)

	res := cloudevents.NewEvent()
	res.SetType("com.cloudevents.sample.response")
	res.SetSource("https://github.com/corani/ce-demo/cmd/server")
	res.SetID(uuid.NewString())

	err := res.SetData(cloudevents.ApplicationJSON, map[string]interface{}{
		"status": "ok",
	})
	if err != nil {
		log.Fatalf("failed to set data: %v", err)
	}

	return &res, nil
}
