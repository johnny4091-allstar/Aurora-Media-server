// Aurora Requests: a separate server where people discover movies and series and ask for the
// ones that are not on Aurora Media Server yet. It runs on its own port (2028 by default) and
// signs people in with their Aurora accounts.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/license"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/requests"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

var isService bool

func main() {
	var (
		dataDir = flag.String("data", requests.DefaultDataDir(), "data directory")
		port    = flag.Int("port", 0, "port to listen on (saved; default 2028)")
		cmd     = flag.String("service", "", "install | uninstall | start | stop | restart (Windows only)")
		ver     = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()
	if *ver {
		fmt.Println(version.Current)
		return
	}
	if *cmd != "" {
		if err := serviceControl(*cmd, *dataDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	updater.CleanupOld()
	if runAsService(*dataDir) {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *dataDir, *port, restartSelf); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, dataDir string, port int, restart func()) error {
	os.MkdirAll(dataDir, 0o700)
	protect(dataDir) // before reading anything in it
	cfg, err := requests.LoadConfig(dataDir)
	if err != nil {
		return err
	}
	if port > 0 && port != cfg.Port {
		cfg.Port = port
		cfg.Save()
	}
	if f, err := os.OpenFile(filepath.Join(dataDir, "requests.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		log.SetOutput(io2(os.Stderr, f))
	}
	db, err := requests.OpenDB(dataDir)
	if err != nil {
		return err
	}
	defer db.Close()
	var srv *requests.Server
	tm := meta.New(func() string { // the admin's own key, else the release's, else the one Aurora uses
		cfg.Lock()
		k := strings.TrimSpace(cfg.TMDBKey)
		cfg.Unlock()
		if k != "" {
			return k
		}
		if meta.BuiltinKey != "" {
			return meta.BuiltinKey
		}
		return srv.AuroraTMDBKey()
	})
	if b := os.Getenv("AURORA_TMDB_BASE"); b != "" { // for testing against a stand-in
		tm.Base = strings.TrimRight(b, "/")
	}
	srv = requests.New(cfg, db, tm)
	upd := updater.New(cfg.UpdateRepo)
	upd.App, upd.Asset = "requests", assetName()
	if os.Getenv("AURORA_DOCKER") != "" {
		upd.Manual = "This server runs in Docker, where an update is a new image: run \"docker compose pull\" and then \"docker compose up -d\" (or pull the image and recreate the container)."
	}
	upd.Controller = license.ServerURL()
	sum := sha256.Sum256([]byte("updates:requests:" + cfg.APIKey))
	upd.InstallID = hex.EncodeToString(sum[:16])
	srv.Upd, srv.Restart = upd, restart
	srv.StartBackground(ctx)
	hs := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: srv.Handler(), ReadHeaderTimeout: 20 * time.Second}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(c)
	}()
	log.Printf("Aurora Requests %s listening on http://localhost:%d (data: %s)", version.Current, cfg.Port, dataDir)
	if err := hs.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func assetName() string {
	n := "aurora-requests-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}

// restartSelf starts the freshly replaced program and exits. As a Windows service, exiting
// with an error makes the service manager start it again.
func restartSelf() {
	if isService {
		os.Exit(1)
	}
	exe, err := updater.Executable() // where the update put the new version
	if err == nil {
		c := exec.Command(exe, os.Args[1:]...)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		err = c.Start()
	}
	if err != nil {
		log.Printf("restart failed: %v", err)
		return
	}
	os.Exit(0)
}
