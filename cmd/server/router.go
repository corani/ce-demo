package main

import (
	"context"
	"log"
	"net/http"

	cloudevents "github.com/cloudevents/sdk-go/v2"
)

type handlerFunc func(context.Context, cloudevents.Event) (*cloudevents.Event, error)

type Router struct {
	http.Handler
	routes map[string]handlerFunc
}

func (m Router) HandleFunc(kind string, fn handlerFunc) {
	m.routes[kind] = fn
}

func (m Router) Dispatch(ctx context.Context, event cloudevents.Event) (*cloudevents.Event, error) {
	if handler, ok := m.routes[event.Type()]; ok {
		return handler(ctx, event)
	}

	return nil, nil
}

func NewEventRouter(ctx context.Context) Router {
	er := Router{
		routes: make(map[string]handlerFunc),
	}

	p, err := cloudevents.NewHTTP()
	if err != nil {
		log.Fatalf("failed to create protocol: %v", err)
	}

	er.Handler, err = cloudevents.NewHTTPReceiveHandler(ctx, p, er.Dispatch)
	if err != nil {
		log.Fatalf("failed to create handler: %v", err)
	}

	return er
}
