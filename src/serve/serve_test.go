package serve

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The service answers before the engine is up and ends with its context.
func TestRunStopsWithContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("config.json", `{"listen":"`+address+`","secrets_file":"secrets.json","engine":{"url":"http://127.0.0.1:1","supported_versions":["v5.1.4"],"min_webapi_version":"2.11.0","timeout_seconds":1},"download_root":"`+filepath.ToSlash(dir)+`"}`)
	write("secrets.json", `{"api_tokens":[{"caller":"test","token_sha256":"`+HashToken("token")+`"}],"engine":{"username":"u","password":"p"}}`)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, filepath.Join(dir, "config.json"), "test", slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	ok := false
	for i := 0; i < 50 && !ok; i++ {
		time.Sleep(20 * time.Millisecond)
		if response, err := http.Get("http://" + address + "/api/healthz"); err == nil {
			ok = response.StatusCode == 200
			response.Body.Close()
		}
	}
	cancel()
	if err := <-done; err != nil || !ok {
		t.Fatalf("answered=%v err=%v", ok, err)
	}
}

func TestEnginePasswordHash(t *testing.T) {
	hash, err := EnginePasswordHash("secret")
	if err != nil || !strings.HasPrefix(hash, "@ByteArray(") || !strings.Contains(hash, ":") || strings.Contains(hash, "secret") {
		t.Fatal(hash, err)
	}
}
