package main

import (
	"context"
	"log"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/cloudevents/sdk-go/v2/protocol"
)

func newClient() cloudevents.Client {
	p, err := cloudevents.NewHTTP(cloudevents.WithTarget("http://localhost:8088/events"))
	if err != nil {
		log.Fatalf("failed to create protocol: %v", err)
	}

	c, err := cloudevents.NewClient(p, cloudevents.WithTimeNow(), cloudevents.WithUUIDs())
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	return c
}

func main() {
	ctx := context.Background()

	c := newClient()

	for i := 0; i < 10; i++ {
		res, err := send(ctx, c, i)
		if cloudevents.IsUndelivered(err) {
			log.Printf("Failed to send %d: %v", i, res)
		} else {
			receive(i, *res)
		}
	}
}

func send(ctx context.Context, c cloudevents.Client, i int) (*cloudevents.Event, protocol.Result) {
	e := cloudevents.NewEvent()
	e.SetType("com.cloudevents.sample.sent")
	e.SetSource("https://github.com/corani/ce-demo/cmd/client")

	err := e.SetData(cloudevents.ApplicationJSON, map[string]interface{}{
		"id":      i,
		"message": "Hello, world!",
	})
	if err != nil {
		log.Fatalf("failed to set data: %v", err)
	}

	return c.Request(ctx, e)
}

func receive(i int, e cloudevents.Event) {
	log.Printf("Send %d, received:\n%v", i, e)
}
