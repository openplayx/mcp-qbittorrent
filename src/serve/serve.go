// Package serve runs the OpenPlayX BitTorrent API. It is the only package
// meant to be imported by other modules.
package serve

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/openplayx/bittorrent-server/src/internal/api"
	"github.com/openplayx/bittorrent-server/src/internal/config"
	"github.com/openplayx/bittorrent-server/src/internal/files"
	"github.com/openplayx/bittorrent-server/src/internal/qbittorrent"
	"github.com/openplayx/bittorrent-server/src/internal/torrents"
)

// Run serves the API described by the configuration file until ctx ends. The
// OpenPlayX Connector embeds this package to run the service itself.
func Run(ctx context.Context, configPath, version string, log *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	secrets, err := config.LoadSecrets(cfg.SecretsFile)
	if err != nil {
		return err
	}
	engine, err := qbittorrent.New(cfg.Engine.URL, secrets.Engine.Username, secrets.Engine.Password,
		time.Duration(cfg.Engine.TimeoutSeconds)*time.Second)
	if err != nil {
		return err
	}
	svc := torrents.New(&cfg, engine, log, files.FreeBytes)

	ctx, stop := context.WithCancel(ctx)
	defer stop()

	fatal := make(chan error, 1)
	go func() {
		// Bind to the pinned engine version before reconciling anything.
		for {
			v, w, err := engine.Check(ctx, cfg.Engine.SupportedVersions, cfg.Engine.MinWebAPIVersion)
			if err == nil {
				log.Info("engine bound", "version", v, "webapi", w)
				break
			}
			if qbittorrent.IsCode(err, qbittorrent.CodeVersion) {
				fatal <- fmt.Errorf("engine version %s (webapi %s) is not in supported_versions", v, w)
				return
			}
			if qbittorrent.IsCode(err, qbittorrent.CodeAuth) {
				log.Error("engine login failed; check secrets.json engine credentials")
			} else {
				log.Warn("engine not reachable yet", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
		svc.Run(ctx)
	}()

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           api.New(svc, &cfg, secrets.APITokens, log, version),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		// No WriteTimeout: file content responses may stream for a long time.
	}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Listen, "tls", cfg.TLSCertFile != "", "version", version)
		if cfg.TLSCertFile != "" {
			errc <- srv.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			errc <- srv.ListenAndServe()
		}
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case err := <-fatal:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// HashToken is the token_sha256 value of an API token in secrets.json.
func HashToken(token string) string { return config.HashToken(token) }

// EnginePasswordHash is the WebUI\Password_PBKDF2 value qBittorrent expects:
// PBKDF2-HMAC-SHA512, 100000 iterations, 16-byte salt, 64-byte key.
func EnginePasswordHash(password string) (string, error) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	key, err := pbkdf2.Key(sha512.New, password, salt, 100000, 64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("@ByteArray(%s:%s)", base64.StdEncoding.EncodeToString(salt), base64.StdEncoding.EncodeToString(key)), nil
}
