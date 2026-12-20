package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseJSON(t *testing.T) {
	// The file that ships: every release edits it, and a broken one would break the endpoint.
	r, err := loadReleases()
	if err != nil {
		t.Fatal(err)
	}
	if !appFile.MatchString(r.Android.URL[strings.LastIndex(r.Android.URL, "/")+1:]) ||
		!strings.HasPrefix(r.Android.URL, "https://gamesnight.nelsul.com/api/app/android/") {
		t.Fatalf("android url %q isn't an APK this API serves", r.Android.URL)
	}
	if !strings.HasPrefix(r.IOS.URL, "https://beta.itunes.apple.com/v1/app/") {
		t.Fatalf("ios url %q isn't a TestFlight page", r.IOS.URL)
	}
	// APP_RELEASE replaces it on a local stack; a broken one is refused.
	t.Setenv("APP_RELEASE", `{"android":{"version":"0.2.0","build":2,"url":"https://x.test/a.apk"},"ios":{"version":"0.2.0","build":3,"url":"https://x.test/i"}}`)
	if r, err := loadReleases(); err != nil || r.IOS.Build != 3 {
		t.Fatalf("APP_RELEASE: %+v %v", r, err)
	}
	t.Setenv("APP_RELEASE", `{"android":{"version":"0.2.0","build":0,"url":"http://x.test/a.apk"}}`)
	if _, err := loadReleases(); err == nil {
		t.Fatal("a release without a build or an https url should fail")
	}
}

func TestAppReleaseAndAPK(t *testing.T) {
	dir := t.TempDir()
	a := &App{cfg: Config{AppsDir: dir}, hub: NewHub(), log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		a.routes().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	rec := get("/api/app/release")
	var r Releases
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &r) != nil || r.Android.Build < 1 || r.IOS.Build < 1 {
		t.Fatalf("release: %d %s", rec.Code, rec.Body)
	}

	// put-app copies the APK in; the API then serves it as a download, and nothing else.
	src := filepath.Join(t.TempDir(), "GamesNight-0.1.0-android.apk")
	if err := os.WriteFile(src, []byte("PK fake apk"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPS_DIR", dir)
	if err := runPutApp(a.log, []string{src}); err != nil {
		t.Fatal(err)
	}
	if err := runPutApp(a.log, []string{filepath.Join(dir, "notes.txt")}); err == nil {
		t.Fatal("put-app should refuse a file not named like an APK")
	}
	rec = get("/api/app/android/GamesNight-0.1.0-android.apk")
	if rec.Code != 200 || rec.Body.String() != "PK fake apk" ||
		rec.Header().Get("Content-Type") != "application/vnd.android.package-archive" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), `filename="GamesNight-0.1.0-android.apk"`) {
		t.Fatalf("apk: %d %v %q", rec.Code, rec.Header(), rec.Body)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"GamesNight-0.2.0-android.apk", "secret.txt", "..%2Fsecret.txt", "Cotinha-0.1.0-android.apk"} {
		if rec := get("/api/app/android/" + name); rec.Code != 404 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	// Without APPS_DIR nothing is served.
	a.cfg.AppsDir = ""
	if rec := get("/api/app/android/GamesNight-0.1.0-android.apk"); rec.Code != 404 {
		t.Fatalf("no apps dir: %d", rec.Code)
	}
}
