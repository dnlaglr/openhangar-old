package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"connectrpc.com/connect"

	hangarv1 "github.com/dnlaglr/openhangar/backend/gen/hangar/v1"
	"github.com/dnlaglr/openhangar/backend/gen/hangar/v1/hangarv1connect"
	"github.com/dnlaglr/openhangar/backend/internal/shared/logging"
)

var version string

type handshake struct {
	Port    int    `json:"port"`
	Token   string `json:"token"`
	Version string `json:"version"`
}

type systemServer struct{}

func (systemServer) Health(context.Context, *connect.Request[hangarv1.HealthRequest]) (*connect.Response[hangarv1.HealthResponse], error) {
	return connect.NewResponse(&hangarv1.HealthResponse{Version: engineVersion()}), nil
}

func main() {
	logger, logFile, err := logging.NewFile("engine")
	if err != nil {
		fmt.Fprintln(os.Stderr, "engine:", err)
		os.Exit(1)
	}
	defer logFile.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		stop()
	}()

	if err := run(ctx, logger, os.Stdout); err != nil {
		logger.Error("engine stopped", "err", err)
		fmt.Fprintln(os.Stderr, "engine:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger, out io.Writer) error {
	token, err := newToken()
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle(hangarv1connect.NewSystemServiceHandler(systemServer{}))
	srv := &http.Server{Handler: requireToken(token, mux), ReadHeaderTimeout: 10 * time.Second}

	hs := handshake{Port: ln.Addr().(*net.TCPAddr).Port, Token: token, Version: engineVersion()}
	if err := json.NewEncoder(out).Encode(hs); err != nil {
		return err
	}
	logger.Info("engine listening", "port", hs.Port, "version", hs.Version)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = srv.Shutdown(shutdownCtx)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("engine shut down")

	return nil
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "hng_" + base64.RawURLEncoding.EncodeToString(b), nil
}

func requireToken(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func engineVersion() string {
	if version != "" {
		return version
	}

	v, dirty := "dev", ""
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				v += "-" + s.Value[:min(7, len(s.Value))]
			case "vcs.modified":
				if s.Value == "true" {
					dirty = "-dirty"
				}
			}
		}
	}

	return v + dirty
}
