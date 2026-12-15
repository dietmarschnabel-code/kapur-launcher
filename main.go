// Kapur Launcher - starts the embedded Kapur Markdown editor on localhost
// and opens it in its own browser window. Single static binary, no install.
//
// Copyright (c) 2026 Dietmar Schnabel
// dietmar.schnabel<at>gmail.com
// Licensed under the MIT License, see the file LICENSE.
//
// The embedded Kapur editor (folder app/) is based on Kapur by Rio Astamal,
// Copyright (c) 2019, MIT License, https://github.com/rioastamal/kapur
// (CodeMirror and Showdown are inlined in app/index.html, see the header
// comment there).

package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed all:app
var appFiles embed.FS

// Injected into index.html so the program quits when the window is closed.
const heartbeat = `<script>
(function () {
  function ping(p) { try { navigator.sendBeacon(p); } catch (e) {} }
  ping('/__hello');
  setInterval(function () { ping('/__hello'); }, 5000);
  window.addEventListener('pagehide', function () { ping('/__bye'); });
})();
</script>`

type watcher struct {
	mu       sync.Mutex
	seen     bool
	last     time.Time
	byeTimer *time.Timer
}

func (w *watcher) hello() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.seen = true
	w.last = time.Now()
	if w.byeTimer != nil {
		w.byeTimer.Stop()
		w.byeTimer = nil
	}
}

// bye waits a few seconds so that a page reload (hello again) does not quit.
func (w *watcher) bye() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.byeTimer == nil {
		w.byeTimer = time.AfterFunc(3*time.Second, func() { os.Exit(0) })
	}
}

// watch is the safety net if the browser was killed without a goodbye.
func (w *watcher) watch(start time.Time) {
	for range time.Tick(5 * time.Second) {
		w.mu.Lock()
		seen, last := w.seen, w.last
		w.mu.Unlock()
		if !seen && time.Since(start) > time.Minute {
			os.Exit(0)
		}
		if seen && time.Since(last) > 3*time.Minute {
			os.Exit(0)
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "kapur:", err)
	os.Exit(1)
}

func main() {
	noApp := flag.Bool("no-app", false, "open in the default browser instead of an app-style window")
	noOpen := flag.Bool("no-open", false, "do not open a window, only print the URL")
	port := flag.Int("port", 0, "port on 127.0.0.1 (0 = random free port)")
	flag.Parse()

	// Some Windows setups map .js/.css to wrong types; force the right ones.
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".css", "text/css; charset=utf-8")

	sub, err := fs.Sub(appFiles, "app")
	if err != nil {
		fatal(err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		fatal(err)
	}
	// Inject before the LAST </body>: the inlined libraries contain the text
	// "</body>" inside JavaScript strings, which must not be touched.
	page := string(index)
	if i := strings.LastIndex(page, "</body>"); i >= 0 {
		page = page[:i] + heartbeat + page[i:]
	} else {
		page += heartbeat
	}

	w := &watcher{}
	files := http.FileServer(http.FS(sub))
	mux := http.NewServeMux()
	mux.HandleFunc("/__hello", func(rw http.ResponseWriter, r *http.Request) {
		w.hello()
		rw.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/favicon.ico", func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/__bye", func(rw http.ResponseWriter, r *http.Request) {
		w.bye()
		rw.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			rw.Header().Set("Content-Type", "text/html; charset=utf-8")
			rw.Header().Set("Cache-Control", "no-store")
			fmt.Fprint(rw, page)
			return
		}
		files.ServeHTTP(rw, r)
	})

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fatal(err)
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println("Kapur running at", url)

	go w.watch(time.Now())
	if !*noOpen {
		go openUI(url, !*noApp)
	}
	if err := http.Serve(ln, mux); err != nil {
		fatal(err)
	}
}

// openUI prefers a Chromium-based browser in app mode (own window, no tabs),
// and falls back to the system default browser.
func openUI(url string, appMode bool) {
	if appMode {
		if b := findChromium(); b != "" {
			if exec.Command(b, "--app="+url, "--window-size=1100,750").Start() == nil {
				return
			}
		}
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func findChromium() string {
	names := []string{
		"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
		"microsoft-edge", "microsoft-edge-stable", "brave-browser", "chrome", "msedge",
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	var paths []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			if base == "" {
				continue
			}
			paths = append(paths,
				base+`\Microsoft\Edge\Application\msedge.exe`,
				base+`\Google\Chrome\Application\chrome.exe`,
				base+`\BraveSoftware\Brave-Browser\Application\brave.exe`)
		}
	case "darwin":
		paths = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
