package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"connectrpc.com/connect"
	hangarv1 "github.com/dnlaglr/openhangar/backend/gen/hangar/v1"
	"github.com/dnlaglr/openhangar/backend/gen/hangar/v1/hangarv1connect"
)

func TestHandshakeAndAuth(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	stdout, stdoutWriter := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- run(ctx, slog.New(slog.DiscardHandler), stdoutWriter, t.TempDir()) }()

	var hs handshake
	if err := json.NewDecoder(stdout).Decode(&hs); err != nil {
		t.Fatalf("decode handshake: %v", err)
	}
	client := hangarv1connect.NewSystemServiceClient(http.DefaultClient, fmt.Sprintf("http://127.0.0.1:%d", hs.Port))

	_, err := client.Health(ctx, connect.NewRequest(&hangarv1.HealthRequest{}))
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("request without token: got %v, want unauthenticated", err)
	}

	req := connect.NewRequest(&hangarv1.HealthRequest{})
	req.Header().Set("Authorization", "Bearer "+hs.Token)
	res, err := client.Health(ctx, req)
	if err != nil {
		t.Fatalf("request with token: %v", err)
	}
	if res.Msg.Version != hs.Version {
		t.Errorf("health version %q, handshake version %q", res.Msg.Version, hs.Version)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("run: %v", err)
	}
}
