// tottoku は、録画サーバーの録画を取り込み、ファイルとして手元に残すライブラリのサーバー。
// 仕様: docs/spec/overview.md
// 仕様: docs/spec/deploy.md
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/yuki-untitled/kittoku/core"
	"github.com/yuki-untitled/tottoku/internal/storage"
)

// config は、環境変数で決める置き場所。
// 仕様: docs/spec/deploy.md#置き場所と設定
type config struct {
	Addr    string
	Library string
	Config  string
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() config {
	return config{
		Addr:    env("TOTTOKU_ADDR", ":8080"),
		Library: env("TOTTOKU_LIBRARY", "/library"),
		Config:  env("TOTTOKU_CONFIG", "/config"),
	}
}

func main() {
	log.SetFlags(log.LstdFlags)
	cfg := loadConfig()
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck(cfg.Addr))
	}
	if err := run(cfg); err != nil {
		log.Printf("tottoku を起動できません: %v", err)
		os.Exit(1)
	}
}

// run は、保存先・設定のフォルダ・ffmpeg を確かめてから、サーバーを動かす。
// 仕様: docs/spec/deploy.md#起動したとき
func run(cfg config) error {
	if err := ensureWritable("設定のフォルダ", cfg.Config); err != nil {
		return err
	}
	if err := ensureWritable("保存先", cfg.Library); err != nil {
		return err
	}
	store, err := storage.Open(cfg.Library, storage.Location())
	if err != nil {
		return fmt.Errorf("保存先を開けません（%s）: %w", cfg.Library, err)
	}
	ffmpeg := core.FindFFmpeg()
	if ffmpeg == "" {
		return errors.New("ffmpeg が見つかりません（PATH に置いてください）")
	}
	progs, err := store.Scan()
	if err != nil {
		return fmt.Errorf("保存先を読めません（%s）: %w", cfg.Library, err)
	}
	log.Printf("保存先 %s（番組 %d 件）、設定 %s、ffmpeg %s、時間帯 %s", cfg.Library, len(progs), cfg.Config, ffmpeg, store.Loc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})
	srv := &http.Server{Addr: cfg.Addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("%s で待ち受けています", cfg.Addr)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		log.Print("止めています")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

// ensureWritable は、フォルダが無ければ作り、書き込めるかを確かめる。
// 仕様: docs/spec/deploy.md#起動したとき
func ensureWritable(label, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("%sを作れません（%s）: %w", label, dir, err)
	}
	f, err := os.CreateTemp(dir, ".tottoku-write-test-*")
	if err != nil {
		return fmt.Errorf("%sに書き込めません（%s）: %w", label, dir, err)
	}
	name := f.Name()
	f.Close()
	return os.Remove(filepath.Clean(name))
}

// healthcheck は、動いているサーバーの /healthz を確かめる（Docker の healthcheck 用）。
// 仕様: docs/spec/deploy.md#起動したとき
func healthcheck(addr string) int {
	host := addr
	if len(host) > 0 && host[0] == ':' {
		host = "127.0.0.1" + host
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + host + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, resp.Status)
		return 1
	}
	return 0
}
