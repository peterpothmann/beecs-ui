// The Web Worker in which the model runs (main.go), so that the page stays responsive while the model simulates. It
// passes the requests of the page (run.js) to the model and the answers back: in {id, method, path, query, body}, out
// {id, json, error}. Before that it sends {ready: true}, or {failed: message} if the model cannot start.

importScripts("wasm_exec.js"); // the JavaScript part of Go's WebAssembly, from GOROOT/lib/wasm

self.goReady = () => postMessage({ ready: true });
self.goFailed = (message) => postMessage({ failed: message });
self.goAnswer = (id, json, error) => postMessage({ id, json, error });

onmessage = ({ data: { id, method, path, query, body } }) => self.goRequest(id, method, path, query, body);

const go = new Go();
WebAssembly.instantiateStreaming(fetch("model.wasm"), go.importObject)
  .then(({ instance }) => go.run(instance))
  .catch((error) => postMessage({ failed: `The model could not be loaded: ${error.message}` }));
