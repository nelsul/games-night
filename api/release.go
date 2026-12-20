package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
)

// The newest build of each phone app (mobile/) people can install, as in Albums and Cotinha:
// release.json, changed with every release once the APK is at its address and the TestFlight build
// is processed. An app whose build is older shows a notice on the home page
// (web/src/lib/components/UpdateCard.svelte) that sends people there: the APK on Android,
// TestFlight on iOS.
//
//go:embed release.json
var releaseJSON []byte

// AppRelease is one app's newest build. Build is what the apps compare with their own (Android's
// versionCode, iOS's CFBundleVersion); Version is what people read.
type AppRelease struct {
	Version string `json:"version"`
	Build   int    `json:"build"`
	// URL is where to get it: the APK itself on Android, the app's page in TestFlight on iOS.
	URL string `json:"url"`
}

// Releases is what GET /api/app/release answers.
type Releases struct {
	Android AppRelease `json:"android"`
	IOS     AppRelease `json:"ios"`
}

// loadReleases reads release.json, or APP_RELEASE (the same JSON) when it's set: a way to see the
// notice on the local stack without a release.
func loadReleases() (Releases, error) {
	raw := releaseJSON
	if s := os.Getenv("APP_RELEASE"); s != "" {
		raw = []byte(s)
	}
	var r Releases
	if err := json.Unmarshal(raw, &r); err != nil {
		return r, fmt.Errorf("release.json: %w", err)
	}
	for name, a := range map[string]AppRelease{"android": r.Android, "ios": r.IOS} {
		if a.Version == "" || a.Build < 1 || !strings.HasPrefix(a.URL, "https://") {
			return r, fmt.Errorf("release.json: %s needs a version, a build and an https url", name)
		}
	}
	return r, nil
}

// handleAppRelease is GET /api/app/release. No session: nothing in it is anyone's.
func (a *App) handleAppRelease(w http.ResponseWriter, r *http.Request) {
	rel, err := loadReleases()
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, 200, rel)
}

// The Android app isn't in a store, and Games Night has no bucket: its APK lives in APPS_DIR, a
// Docker volume (docker-compose.yml) that deploys leave alone, by the name it was built with.
// Nothing else is served from there.
var appFile = regexp.MustCompile(`^GamesNight-[0-9]+\.[0-9]+\.[0-9]+-android\.apk$`)

// handleAppFile is GET /api/app/android/{file}: the APK, as a download. No session: the notice
// hands this address to the browser, which has none, and the APK is the same for everyone.
func (a *App) handleAppFile(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	if a.cfg.AppsDir == "" || !appFile.MatchString(name) {
		writeError(w, 404, "Arquivo não encontrado.")
		return
	}
	f, err := os.Open(filepath.Join(a.cfg.AppsDir, name))
	if err != nil {
		writeError(w, 404, "Arquivo não encontrado.")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		writeError(w, 404, "Arquivo não encontrado.")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "public, max-age=300")
	http.ServeContent(w, r, name, info.ModTime(), f)
}

// runPutApp is `games-night put-app <GamesNight-x.y.z-android.apk>`: it copies an APK into
// APPS_DIR, where GET /api/app/android/<its name> finds it. It runs on the server, in the app's
// container with the volume (mobile/android/README.md), before release.json names that version.
func runPutApp(log *slog.Logger, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: games-night put-app <GamesNight-x.y.z-android.apk>")
	}
	src := args[0]
	name := filepath.Base(src)
	if !appFile.MatchString(name) {
		return fmt.Errorf("put-app: %q isn't named GamesNight-x.y.z-android.apk", name)
	}
	dir := os.Getenv("APPS_DIR")
	if dir == "" {
		return fmt.Errorf("put-app: APPS_DIR is not set")
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("put-app: %w", err)
	}
	defer in.Close()
	// Written aside, then renamed: a download never gets half a file.
	tmp, err := os.CreateTemp(dir, ".put-*")
	if err != nil {
		return fmt.Errorf("put-app: %w", err)
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, in)
	if err == nil {
		err = tmp.Close()
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o644)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, name))
	}
	if err != nil {
		return fmt.Errorf("put-app: %w", err)
	}
	log.Info("app stored", "file", filepath.Join(dir, name), "bytes", n)
	return nil
}
