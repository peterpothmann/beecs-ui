package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"runtime"
	"strings"
	"sync"
	"time"
)

// static holds the files of the page and, in explain/, the page that explains the model.
//
//go:embed static
var static embed.FS

// contentTypes are the media types of the page files by extension. They are fixed here because package mime asks the
// Windows registry, where .js can have a type with which browsers refuse to run a script module.
var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".txt":   "text/plain; charset=utf-8",
	".woff2": "font/woff2",
}

const (
	// closedPageWait is how long the program waits for a page after the last one was closed, e.g. while it reloads.
	closedPageWait = 10 * time.Second
	// shutdownWait is how long the server waits for its last answers at the end.
	shutdownWait = 2 * time.Second
	// maxBody is the largest request body, e.g. a parameter file.
	maxBody = 8 << 20
)

// Config holds the settings of the page.
type Config struct {
	Log io.Writer // gets the address of the page and why the program ended
	// Open opens the address in a web browser: OpenBrowser, or a test.
	Open func(url string) error
	// ClosedPageWait is how long the program waits for a page after the last one was closed. 10 s if not set.
	ClosedPageWait time.Duration
}

// Show shows the run of app as a page in the web browser. It returns when the user ends the program in the page,
// closes the page or presses Ctrl+C.
//
// The server listens on 127.0.0.1 only and answers no page of another origin.
func Show(app *App, cfg Config) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	if cfg.ClosedPageWait == 0 {
		cfg.ClosedPageWait = closedPageWait
	}
	ws := &server{app: app, wait: cfg.ClosedPageWait, ended: make(chan struct{})}
	srv := &http.Server{Handler: ws.handler(), ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()

	interrupt, stopInterrupt := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stopInterrupt()
	stopWaiting := context.AfterFunc(interrupt, func() {
		stopInterrupt()
		ws.end("Ctrl+C")
	})
	defer stopWaiting()

	url := "http://" + listener.Addr().String() + "/"
	fmt.Fprintf(cfg.Log, "beecs-ui is shown at %s (Ctrl+C ends it)\n", url)
	if err := cfg.Open(url); err != nil {
		fmt.Fprintf(cfg.Log, "open this address in a web browser (%v)\n", err)
	}

	select {
	case <-ws.ended:
		fmt.Fprintf(cfg.Log, "ended: %s\n", ws.reason)
	case err = <-failed:
	}
	ctx, cancel := context.WithTimeout(context.Background(), shutdownWait)
	defer cancel()
	if srv.Shutdown(ctx) != nil {
		srv.Close()
	}
	ws.end("server failed") // no effect after a normal end
	return err
}

// OpenBrowser opens url in the web browser of the user.
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return errors.New("no display") // xdg-open could start a text browser in the terminal
		}
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// server serves the page, passes the requests under /api/ to the app and answers
//
//	POST /api/end     ends the program
//	GET  /api/alive   stays open as long as the page, sends the event "end" when the program ends
type server struct {
	app *App

	pageMu sync.Mutex
	pages  int         // open pages (/api/alive)
	timer  *time.Timer // ends the program after the last page was closed, nil before
	wait   time.Duration

	endOnce sync.Once
	ended   chan struct{} // closed at the end
	reason  string        // why the program ended, set before ended is closed
}

// end ends the program. Only the first call counts.
func (ws *server) end(reason string) {
	ws.endOnce.Do(func() {
		ws.reason = reason
		close(ws.ended)
	})
}

func (ws *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/end", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		ws.end("ended in the page")
	})
	mux.HandleFunc("GET /api/alive", ws.alive)
	mux.HandleFunc("GET /api/", ws.answer)
	mux.HandleFunc("POST /api/", ws.answer)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, static, "static"+r.URL.Path)
	})
	return localOnly(http.NewCrossOriginProtection().Handler(mux))
}

// localOnly answers only requests to this computer by name. Another web site can point its own name to 127.0.0.1
// (DNS rebinding) and would otherwise count as the origin of the page. The port is not checked, because a tunnel
// (ssh -L) can change it.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host // without port
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "unknown host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// serveFile serves the file name of files. A name that ends with / stands for the index.html there.
func serveFile(w http.ResponseWriter, r *http.Request, files fs.FS, name string) {
	if strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	data, err := fs.ReadFile(files, name) // refuses names with ..
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentTypes[path.Ext(name)])
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

// answer passes a request to the app and writes its answer as JSON.
func (ws *server) answer(w http.ResponseWriter, r *http.Request) {
	select {
	case <-ws.ended:
		http.Error(w, "beecs-ui has ended", http.StatusConflict)
		return
	default:
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	result, err := ws.app.Answer(r.Method, r.URL.Path, r.URL.Query(), body)
	if err != nil {
		http.Error(w, err.Error(), status(err))
		return
	}
	data, err := json.Marshal(result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// alive counts the open pages: each holds this request open (an EventSource, which connects again after a lost
// connection). When the last page is closed and none opens within ws.wait, the program ends.
func (ws *server) alive(w http.ResponseWriter, r *http.Request) {
	ws.pageMu.Lock()
	ws.pages++
	if ws.timer != nil {
		ws.timer.Stop()
	}
	ws.pageMu.Unlock()
	defer func() {
		ws.pageMu.Lock()
		defer ws.pageMu.Unlock()
		ws.pages--
		if ws.pages == 0 {
			ws.timer = time.AfterFunc(ws.wait, ws.endWithoutPage)
		}
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, "retry: 1000\n\n")
	if err := http.NewResponseController(w).Flush(); err != nil {
		return
	}
	select {
	case <-r.Context().Done(): // the page was closed
	case <-ws.ended:
		fmt.Fprintf(w, "event: end\ndata: %s\n\n", ws.reason)
	}
}

// endWithoutPage ends the program unless a page was opened again.
func (ws *server) endWithoutPage() {
	ws.pageMu.Lock()
	defer ws.pageMu.Unlock()
	if ws.pages == 0 {
		ws.end("the page was closed")
	}
}
