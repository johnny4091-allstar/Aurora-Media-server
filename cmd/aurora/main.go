// Aurora Media Server: a self-hosted media server for Windows (also runs on Linux/macOS for development).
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

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
	"github.com/johnny4091-allstar/aurora-media-server/internal/db"
	"github.com/johnny4091-allstar/aurora-media-server/internal/dlna"
	"github.com/johnny4091-allstar/aurora-media-server/internal/license"
	"github.com/johnny4091-allstar/aurora-media-server/internal/meta"
	"github.com/johnny4091-allstar/aurora-media-server/internal/remote"
	"github.com/johnny4091-allstar/aurora-media-server/internal/scanner"
	"github.com/johnny4091-allstar/aurora-media-server/internal/server"
	"github.com/johnny4091-allstar/aurora-media-server/internal/transcode"
	"github.com/johnny4091-allstar/aurora-media-server/internal/updater"
	"github.com/johnny4091-allstar/aurora-media-server/internal/version"
)

func main() {
	var (
		dataDir = flag.String("data", config.DefaultDataDir(), "data directory")
		cmd     = flag.String("service", "", "install | uninstall | start | stop | restart | auto | manual (Windows only)")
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
	if runAsService(*dataDir) { // returns true if it ran under the Windows service manager
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *dataDir, restartSelf); err != nil {
		log.Fatal(err)
	}
}

// run starts the server and blocks until ctx is cancelled. restart is invoked after a self-update.
func run(ctx context.Context, dataDir string, restart func()) error {
	ctx, cancel := context.WithCancel(ctx) // also ends the background work when the port cannot be opened
	defer cancel()
	os.MkdirAll(dataDir, 0o755)
	protectFolder(dataDir) // before reading anything in it
	cfg, err := config.Load(dataDir)
	if err != nil {
		return err
	}
	protect(dataDir, cfg.Port)
	if f, err := os.OpenFile(filepath.Join(dataDir, "aurora.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		log.SetOutput(multi(os.Stderr, f))
	}
	d, err := db.Open(dataDir)
	if err != nil {
		return err
	}
	defer d.Close()

	transcode.ExtraDir = filepath.Join(dataDir, "ffmpeg")
	ffprobe := func() string { return transcode.Find(cfg.Text(&cfg.FFprobePath), "ffprobe") }
	tm := meta.New(func() string { // the admin's own key wins over the one built into the release
		if k := strings.TrimSpace(cfg.Text(&cfg.TMDBKey)); k != "" {
			return k
		}
		return meta.BuiltinKey
	})
	if b := os.Getenv("AURORA_TMDB_BASE"); b != "" { // for testing against a stand-in
		tm.Base = strings.TrimRight(b, "/")
	}
	sc := &scanner.Scanner{DB: d, FFprobePath: ffprobe, Enrich: tm.Find}
	tc := transcode.New(filepath.Join(dataDir, "transcode"), func() string { return transcode.Find(cfg.Text(&cfg.FFmpegPath), "ffmpeg") })
	upd := updater.New(cfg.UpdateRepo)
	// The update controller on the Aurora website decides which version this install gets.
	// It only learns the version and an anonymous number made from this server's id.
	upd.Controller = license.ServerURL()
	idSum := sha256.Sum256([]byte("updates:" + cfg.Pass.Server))
	upd.InstallID = hex.EncodeToString(idSum[:16])
	if os.Getenv("AURORA_DOCKER") != "" {
		upd.Manual = "This server runs in Docker, where an update is a new image: run \"docker compose pull\" and then \"docker compose up -d\" (or pull the image and recreate the container)."
	}
	// Without ffmpeg, Dolby/DTS sound stays silent and many files will not play. The installer
	// ships it; a server that only ever updated itself in place gets it here.
	if runtime.GOOS == "windows" {
		go func() {
			for {
				if transcode.Find(cfg.Text(&cfg.FFmpegPath), "ffmpeg") != "" && transcode.Find(cfg.Text(&cfg.FFprobePath), "ffprobe") != "" {
					return
				}
				log.Print("ffmpeg is missing: downloading it")
				if err := upd.FetchFFmpeg(ctx, transcode.ExtraDir); err != nil {
					log.Print("ffmpeg download: ", err)
				} else {
					log.Print("ffmpeg installed in ", transcode.ExtraDir)
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(30 * time.Minute):
				}
			}
		}()
	}
	srv := server.New(cfg, d, sc, tc, upd)
	srv.TMDB = tm
	tc.Encoder = srv.HWEncoder // the graphics card only with Aurora Pass
	srv.DLNA = &dlna.Server{DB: d, Enabled: func() bool { return cfg.DLNAEnabled }, Name: func() string { return cfg.Text(&cfg.DLNAName) }, UUID: cfg.DLNAUUID, Version: version.Current,
		Port: func() int { return cfg.Port }, FFmpeg: func() string { return transcode.Find(cfg.Text(&cfg.FFmpegPath), "ffmpeg") }, VideoArgs: func() []string { return transcode.EncoderArgs(srv.HWEncoder()) }}
	go srv.DLNA.RunSSDP(ctx)
	srv.Remote = &remote.Manager{Enabled: func() bool { return cfg.RemoteAccess && srv.PassOK() }, Port: func() int { return cfg.HTTPSPort }}
	remoteDone := make(chan struct{})
	go func() { srv.Remote.Run(ctx); close(remoteDone) }()
	defer func() { cancel(); <-remoteDone }() // let it close the router port before exiting
	srv.Restart = func() { srv.StopProcesses(); restart() }
	defer srv.StopProcesses() // the server is stopping: end conversions and live streams too
	srv.StartBackground(ctx)

	hs := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: srv.Handler(), ReadHeaderTimeout: 20 * time.Second}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(c)
	}()
	if cfg.HTTPSPort > 0 {
		if tlsCfg, err := server.EnsureCert(dataDir, cfg.TLSCert, cfg.TLSKey); err != nil {
			log.Printf("HTTPS disabled: %v", err)
		} else {
			hts := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HTTPSPort), Handler: srv.Handler(), TLSConfig: tlsCfg, ReadHeaderTimeout: 20 * time.Second}
			go func() {
				if err := hts.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
					log.Printf("HTTPS listener: %v", err)
				}
			}()
			go func() { <-ctx.Done(); hts.Close() }()
			log.Printf("HTTPS (self-signed, needed for Chromecast from other PCs) on https://localhost:%d", cfg.HTTPSPort)
		}
	}
	log.Printf("Aurora Media Server %s listening on http://localhost:%d (data: %s)", version.Current, cfg.Port, dataDir)
	if err := hs.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// restartSelf relaunches the (freshly replaced) executable and exits. Under the Windows
// service manager, exiting non-zero makes the configured recovery action restart us instead.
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
