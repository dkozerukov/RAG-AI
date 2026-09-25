package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	app "ktg-ai-analytics/internal/app"
)

func main() {
	mode := flag.String("mode", "server", "server|worker|cli")
	cli := flag.String("cli", "", "cli command")
	username := flag.String("username", "", "username")
	flag.Parse()
	root := app.RootDir()
	if err := migrate(root); err != nil {
		fatal(err)
	}
	switch *mode {
	case "server":
		runServer(root)
	case "worker":
		runWorker(root)
	case "cli":
		runCLI(root, *cli, *username)
	default:
		fatal(fmt.Errorf("unknown mode %q", *mode))
	}
}

func migrate(root string) error {
	dirs := []string{"app", "web", "data", "data/files", "data/index", "data/jobs", "data/secrets", "data/traces", "data/cache", "data/semantic", "logs", "backups", "config"}
	for _, d := range dirs {
		if e := os.MkdirAll(filepath.Join(root, d), 0700); e != nil {
			return e
		}
	}
	s := app.NewStore(root)
	_ = s
	cfgPath := filepath.Join(root, "config", "settings.json")
	if _, e := os.Stat(cfgPath); os.IsNotExist(e) {
		if e = app.SaveConfig(root, app.DefaultConfig()); e != nil {
			return e
		}
	}
	meta := filepath.Join(root, "data", "metadata.json")
	if _, e := os.Stat(meta); os.IsNotExist(e) {
		if e = app.WriteJSONAtomic(meta, app.Metadata{Version: 1}); e != nil {
			return e
		}
	}
	return nil
}

func runServer(root string) {
	cfg, e := app.LoadConfig(root)
	if e != nil {
		fatal(e)
	}
	lf, _ := os.OpenFile(filepath.Join(root, "logs", "backend.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	logger := log.New(io.MultiWriter(os.Stdout, lf), "", log.LstdFlags|log.LUTC)
	tr := &app.Tracer{Root: root}
	s := &app.Server{Root: root, Store: app.NewStore(root), Config: cfg, Tracer: tr, Logger: logger}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if e = s.Start(ctx); e != nil {
		fatal(e)
	}
}

func runWorker(root string) {
	lf, _ := os.OpenFile(filepath.Join(root, "logs", "worker.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	logger := log.New(io.MultiWriter(os.Stdout, lf), "", log.LstdFlags|log.LUTC)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Println("worker started")
	if e := app.RunWorker(root, ctx.Done()); e != nil {
		fatal(e)
	}
}

func runCLI(root, cmd, user string) {
	switch cmd {
	case "migrate":
		fmt.Println("PASS migrate")
	case "init-admin":
		b, _ := io.ReadAll(io.LimitReader(os.Stdin, 4096))
		pw := strings.TrimSpace(string(b))
		if user == "" {
			fatal(fmt.Errorf("--username is required"))
		}
		salt, h, it, e := app.HashPassword(pw)
		for i := range b {
			b[i] = 0
		}
		pw = ""
		if e != nil {
			fatal(e)
		}
		s := app.NewStore(root)
		if s.HasAdmin() {
			fmt.Println("Admin already exists; no changes made")
			return
		}
		u := app.User{ID: app.NewID("user"), Username: user, Role: "admin", Salt: salt, PasswordHash: h, Iterations: it, CreatedAt: app.NowUTC()}
		if e = s.AddUser(u); e != nil {
			fatal(e)
		}
		w := app.Workspace{ID: app.NewID("ws"), UserID: u.ID, Name: "Основное пространство", CreatedAt: app.NowUTC()}
		_ = s.AddWorkspace(w)
		_, _ = app.LoadSemantic(root, u.ID, w.ID)
		fmt.Println("PASS admin initialized")
	case "eval":
		r := app.RunOfflineEvaluation(root)
		b, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(b))
		if r.Status != "PASS" {
			os.Exit(2)
		}
	case "doctor-static":
		for _, p := range []string{"web/index.html", "web/app.js", "web/styles.css"} {
			if _, e := os.Stat(filepath.Join(root, p)); e != nil {
				fatal(e)
			}
		}
		fmt.Println("PASS static assets")
	case "sales-eval":
		if e := app.RunSalesGoldenEval(context.Background(), root, os.Stdout); e != nil {
			fatal(e)
		}
	case "pos-eval":
		if e := app.RunPOSGoldenEval(context.Background(), root, os.Stdout); e != nil {
			fatal(e)
		}
	case "test-sql":
		cfg, e := app.LoadConfig(root)
		if e != nil {
			fatal(e)
		}
		if !cfg.SQL.Enabled {
			fmt.Println("BLOCKED SQL Server is disabled")
			return
		}
		ex := app.SQLExecutor{Root: root, Config: cfg.SQL}
		r, e := ex.Execute(context.Background(), "SELECT TOP (1) 1 AS [ok]")
		if e != nil {
			fatal(e)
		}
		fmt.Printf("PASS SQL connection (%d row)\n", r.RowCount)
	default:
		fatal(fmt.Errorf("unknown cli command %q", cmd))
	}
}

func fatal(e error) {
	fmt.Fprintln(os.Stderr, "ERROR:", e)
	os.Exit(1)
}
