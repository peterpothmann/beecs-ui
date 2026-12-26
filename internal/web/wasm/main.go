//go:build js && wasm

// Command wasm runs beecs in the web browser, for the page on the web site: beecs-ui compiled to WebAssembly. worker.js
// runs it in a Web Worker, run.js connects the page to the worker. On the web site, this run.js takes the place of
// static/run.js, which connects the page to the program. The workflow .github/workflows/publish.yml builds it:
//
//	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -o model.wasm ./internal/web/wasm
//
// It answers the requests of the page like the server of the program (web.App). The worker calls
// goRequest(id, method, path, query, body), and the model calls goAnswer(id, json, error) of the worker with the
// answer: the JSON as text, or the error and null.
package main

import (
	"encoding/json"
	"net/url"
	"syscall/js"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"github.com/peterpothmann/beecs-ui/internal/web"
)

func main() {
	global := js.Global()
	app, err := open()
	if err != nil {
		global.Call("goFailed", err.Error())
		return
	}
	answer := global.Get("goAnswer")
	global.Set("goRequest", js.FuncOf(func(_ js.Value, args []js.Value) any {
		id, method, path := args[0].Int(), args[1].String(), args[2].String()
		rawQuery, body := args[3].String(), args[4].String()
		// A function called from JavaScript must not wait: the model answers in a goroutine of its own.
		go func() {
			data, err := request(app, method, path, rawQuery, body)
			if err != nil {
				answer.Invoke(id, js.Null(), err.Error())
				return
			}
			answer.Invoke(id, string(data), js.Null())
		}()
		return nil
	}))
	global.Call("goReady")
	select {} // goRequest stays callable until the page is closed
}

// open starts one run with the default parameters and a drawn seed, as the program does without arguments.
func open() (*web.App, error) {
	run, err := sim.NewRun(params.CustomParams{Parameters: params.Default()}, sim.DrawSeed())
	if err != nil {
		return nil, err
	}
	return web.NewApp(run, web.DefaultTitle)
}

// request answers a request of the page with its JSON.
func request(app *web.App, method, path, rawQuery, body string) ([]byte, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nil, err
	}
	value, err := app.Answer(method, path, query, []byte(body))
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}
