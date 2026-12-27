// Command bittorrent-server runs the OpenPlayX BitTorrent API.
//
//	bittorrent-server -config config.json          serve
//	bittorrent-server new-token <caller>           print a token and its secrets.json entry
//	bittorrent-server engine-password-hash         read a password on stdin, print qBittorrent's PBKDF2 value
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/openplayx/bittorrent-server/src/internal/config"
	"github.com/openplayx/bittorrent-server/src/serve"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "new-token":
			newToken(os.Args[2:])
			return
		case "engine-password-hash":
			enginePasswordHash()
			return
		case "version":
			fmt.Println(version)
			return
		}
	}
	configPath := flag.String("config", "config.json", "path to config.json")
	flag.Parse()
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := serve.Run(ctx, *configPath, version, log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func newToken(args []string) {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(os.Stderr, "usage: bittorrent-server new-token <caller>")
		os.Exit(2)
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := "obt_" + base64.RawURLEncoding.EncodeToString(b)
	entry, _ := json.Marshal(config.APIToken{Caller: args[0], TokenSHA256: serve.HashToken(token)})
	fmt.Printf("token: %s\nsecrets.json api_tokens entry: %s\n", token, entry)
}

// enginePasswordHash prints the password in the form qBittorrent expects.
func enginePasswordHash() {
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		fmt.Fprintln(os.Stderr, "read password from stdin")
		os.Exit(2)
	}
	password := strings.TrimRight(line, "\r\n")
	hash, err := serve.EnginePasswordHash(password)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(hash)
}
