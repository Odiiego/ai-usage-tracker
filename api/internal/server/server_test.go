package server

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestRunWaitsForInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	runErr := make(chan error, 1)
	go func() { runErr <- Run(ctx, srv, listener, time.Second) }()

	status := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		res.Body.Close()
		status <- res.StatusCode
	}()

	<-started
	cancel() // pede o desligamento com a requisição no meio

	if got := <-status; got != http.StatusCreated {
		t.Errorf("requisição em andamento deveria terminar com 201, recebeu %d", got)
	}
	if err := <-runErr; err != nil {
		t.Errorf("desligamento deveria ser limpo: %v", err)
	}
}
