package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	run, err := sim.NewRun(params.CustomParams{Parameters: params.Default()}, 7)
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewApp(run, DefaultTitle)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// ask answers a request and encodes the answer as JSON, as the server does.
func ask(t *testing.T, a *App, method, path, query string, body any) []byte {
	t.Helper()
	q, _ := url.ParseQuery(query)
	var data []byte
	switch b := body.(type) {
	case nil:
	case []byte:
		data = b
	default:
		data, _ = json.Marshal(b)
	}
	result, err := a.Answer(method, path, q, data)
	if err != nil {
		t.Fatalf("%s %s?%s: %v", method, path, query, err)
	}
	out, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("%s %s?%s: %v", method, path, query, err)
	}
	return out
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// The page receives each day once: a step returns the days after those the page has.
func TestStepReturnsNewDays(t *testing.T) {
	a := newTestApp(t)
	run := decode[RunAnswer](t, ask(t, a, "GET", "/api/run", "", nil))
	if len(run.Days.Rows) != 1 || len(run.Days.Rows[0]) != len(run.Metrics) {
		t.Fatalf("run answer %+v", run.Days)
	}
	d := decode[DaysAnswer](t, ask(t, a, "POST", "/api/step", "days=30&have=1", nil))
	if d.From != 1 || len(d.Rows) != 30 || len(d.Nectar) != 30 || len(d.Pollen) != 30 {
		t.Fatalf("step from %d with %d rows", d.From, len(d.Rows))
	}
	d = decode[DaysAnswer](t, ask(t, a, "POST", "/api/step", "days=0&have=31", nil))
	if len(d.Rows) != 0 {
		t.Fatalf("no new days expected, got %d", len(d.Rows))
	}
}

// Every day of a long run must encode as JSON: no NaN or infinity in any answer.
func TestAnswersEncodeEveryDay(t *testing.T) {
	a := newTestApp(t)
	ask(t, a, "POST", "/api/step", "days=365&have=1", nil)
	ask(t, a, "POST", "/api/step", "days=365&have=366", nil)
	for _, day := range []string{"0", "1", "100", "400", "730"} {
		answer := decode[DayAnswer](t, ask(t, a, "GET", "/api/day", "day="+day, nil))
		if !answer.HasDetail || len(answer.Patches) == 0 || len(answer.Limits) == 0 {
			t.Fatalf("day %s: %+v", day, answer)
		}
		explained := decode[ExplainAnswer](t, ask(t, a, "GET", "/api/explain", "day="+day, nil))
		if len(explained.Steps) == 0 || explained.HoneyKgPerKJ <= 0 {
			t.Fatalf("day %s: explain answer %+v", day, explained)
		}
	}
}

func TestBadRequests(t *testing.T) {
	a := newTestApp(t)
	for _, c := range []struct {
		method, path, query string
		status              int
	}{
		{"POST", "/api/step", "days=366&have=1", http.StatusBadRequest},
		{"POST", "/api/step", "days=1&have=x", http.StatusBadRequest},
		{"GET", "/api/day", "day=5", http.StatusNotFound},
		{"GET", "/api/day", "day=x", http.StatusBadRequest},
		{"GET", "/api/nothing", "", http.StatusNotFound},
	} {
		q, _ := url.ParseQuery(c.query)
		_, err := a.Answer(c.method, c.path, q, nil)
		if status(err) != c.status {
			t.Errorf("%s %s?%s: %v, want status %d", c.method, c.path, c.query, err, c.status)
		}
	}
}

// Apply restarts the run with the changed parameters. A refused request keeps the run.
func TestApply(t *testing.T) {
	a := newTestApp(t)
	ask(t, a, "POST", "/api/step", "days=50&have=1", nil)
	ps := decode[ParamsAnswer](t, ask(t, a, "GET", "/api/params", "", nil))
	if len(ps.Fields) == 0 || len(ps.Weather) == 0 || len(ps.Patches) == 0 || ps.Run.Weather < 0 || ps.Run.Seed != 7 {
		t.Fatalf("params answer: %d fields, weather %v, patches %v, seed %d", len(ps.Fields), ps.Weather, ps.Patches,
			ps.Run.Seed)
	}
	if _, err := a.Answer("POST", "/api/apply", nil, []byte(`{"seed": 0}`)); status(err) != http.StatusBadRequest {
		t.Fatalf("seed 0 must be refused, got %v", err)
	}
	if a.run.History().Latest() != 50 {
		t.Fatal("a refused request must keep the run")
	}
	ps.Run.Seed = 8
	ps.Run.Values["Nursing.MaxEggsPerDay"] = 800
	run := decode[RunAnswer](t, ask(t, a, "POST", "/api/apply", "", ps.Run))
	if run.Seed != 8 || len(run.Days.Rows) != 1 || run.Title != DefaultTitle {
		t.Fatalf("after apply: seed %d, %d days, title %q", run.Seed, len(run.Days.Rows), run.Title)
	}
	if got := a.run.Params.Parameters.Nursing.MaxEggsPerDay; got != 800 {
		t.Fatalf("MaxEggsPerDay %d", got)
	}
}

func TestLoadAndExport(t *testing.T) {
	a := newTestApp(t)
	ps := decode[ParamsAnswer](t, ask(t, a, "GET", "/api/params", "", nil))
	ps.Run.Seed = 42
	ps.Run.Values["Nursing.MaxEggsPerDay"] = 1234
	file := decode[ExportAnswer](t, ask(t, a, "POST", "/api/export", "", ps.Run))
	if file.Name != "beecs-params-42.json" || !strings.Contains(file.Text, "1234") {
		t.Fatalf("export %s: %.200s", file.Name, file.Text)
	}
	run := decode[RunAnswer](t, ask(t, a, "POST", "/api/load", "name=mine.json", []byte(file.Text)))
	if run.Seed != 42 || run.Title != "mine.json" {
		t.Fatalf("after load: seed %d, title %q", run.Seed, run.Title)
	}
	if got := a.run.Params.Parameters.Nursing.MaxEggsPerDay; got != 1234 {
		t.Fatalf("loaded MaxEggsPerDay %d", got)
	}
	q, _ := url.ParseQuery("name=bad.json")
	if _, err := a.Answer("POST", "/api/load", q, []byte(`{"Nursing": {"NoSuchField": 1}}`)); status(err) != http.StatusBadRequest {
		t.Fatalf("a bad file must be refused, got %v", err)
	}
}

// The server serves the page and the explain page, answers only by local names, and passes /api/ to the app.
func TestServer(t *testing.T) {
	ws := &server{app: newTestApp(t), ended: make(chan struct{})}
	h := ws.handler()
	get := func(host, path string) *http.Response {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Result()
	}
	for path, kind := range map[string]string{
		"/": "text/html", "/app.js": "text/javascript", "/style.css": "text/css", "/explain/": "text/html",
		"/explain/explain.js": "text/javascript", "/fonts/oswald.woff2": "font/woff2", "/api/run": "application/json",
	} {
		res := get("127.0.0.1:8080", path)
		if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), kind) {
			body, _ := io.ReadAll(res.Body)
			t.Errorf("%s: %d %s %.100s", path, res.StatusCode, res.Header.Get("Content-Type"), body)
		}
	}
	if res := get("evil.example:8080", "/api/run"); res.StatusCode != http.StatusForbidden {
		t.Errorf("another host name: %d", res.StatusCode)
	}
	if res := get("localhost", "/../go.mod"); res.StatusCode == http.StatusOK {
		t.Error("files outside the page must not be served")
	}
}

// The page "How beecs works" on the web site starts the run again from its exported parameters (wasm/run.js): it must
// show the same day.
func TestLoadedExportGivesTheSameRun(t *testing.T) {
	a := newTestApp(t)
	ps := decode[ParamsAnswer](t, ask(t, a, "GET", "/api/params", "", nil))
	ps.Run.Seed = 42
	ps.Run.Values["Nursing.MaxEggsPerDay"] = 1234
	ps.Run.Weather, ps.Run.Patches = 3, len(ps.Patches)-1
	ask(t, a, "POST", "/api/apply", "", ps.Run)

	again := newTestApp(t)
	file := decode[ExportAnswer](t, ask(t, a, "POST", "/api/export", "", ps.Run))
	ask(t, again, "POST", "/api/load", "name=link", []byte(file.Text))
	a.run.StepDays(150, 0)
	again.run.StepDays(150, 0)
	x, y := ask(t, a, "GET", "/api/explain", "day=150", nil), ask(t, again, "GET", "/api/explain", "day=150", nil)
	if string(x) != string(y) {
		t.Errorf("the run differs after loading its export:\n%.300s\n%.300s", x, y)
	}
}
