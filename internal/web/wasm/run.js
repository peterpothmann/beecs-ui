// The run in the web browser: the model, compiled to WebAssembly (main.go), runs in a Web Worker (worker.js). It is the
// only file of the page that knows where the model runs. On the web site it takes the place of static/run.js, which
// connects the page to the program, and offers the same methods. Each page has a model of its own. The part of the address
// after # describes the run (hash), so that the page "How beecs works" starts the same run again and simulates it up to
// the day it shows.

export class Run {
  #worker;
  #ready; // resolved when the model has started
  #waiting = new Map(); // the open requests by id: {resolve, reject}
  #next = 0; // id of the next request
  #opened; // resolved when the run of the address has started
  #defaults; // the default parameters by group and name
  #link = ""; // the seed and the changed parameters of the run, for hash

  // canEnd: the run can be ended from the page. Here it ends with the page.
  canEnd = false;

  // lost is called with a message when the model stops working. base is the way from the page to the folder of the
  // model, e.g. "../" for a page in a folder.
  constructor({ lost, base = "" }) {
    this.#worker = new Worker(`${base}worker.js`);
    this.#ready = new Promise((resolve, reject) => {
      this.#worker.onmessage = ({ data }) => {
        if (data.ready) {
          resolve();
        } else if (data.failed !== undefined) {
          reject(new Error(data.failed));
        } else {
          this.#answer(data);
        }
      };
    });
    this.#worker.onerror = () => {
      this.#stop(new Error("The model in the web browser has stopped."));
      lost("The model in the web browser has stopped. Reload the page to start again.");
    };
  }

  async load() {
    await this.#open();
    return this.#request("GET", "/api/run");
  }

  // hash returns the part of the address after # for a day: with the seed and the parameters that differ from the
  // default ones, as the page that opens the address starts the run again.
  hash(day) {
    return `#day=${day}&${this.#link}`;
  }

  step(days, have) {
    return this.#request("POST", "/api/step", `days=${days}&have=${have}`);
  }

  day(day) {
    return this.#request("GET", "/api/day", `day=${day}`);
  }

  // explain simulates up to day first, as this page has a model of its own.
  async explain(day) {
    await this.#open();
    for (;;) {
      try {
        return await this.#request("GET", "/api/explain", `day=${day}`);
      } catch (error) {
        const { finished } = await this.step(365, Number.MAX_SAFE_INTEGER);
        if (finished) {
          throw error;
        }
      }
    }
  }

  params() {
    return this.#request("GET", "/api/params");
  }

  async apply(parameters) {
    const answer = await this.#request("POST", "/api/apply", "", JSON.stringify(parameters));
    await this.#describe();
    return answer;
  }

  // loadFile loads a parameter file. Files that it names (weather, patches) cannot be read in the web browser.
  async loadFile(name, text) {
    const answer = await this.#request("POST", "/api/load", `name=${encodeURIComponent(name)}`, text);
    await this.#describe();
    return answer;
  }

  exportFile(parameters) {
    return this.#request("POST", "/api/export", "", JSON.stringify(parameters));
  }

  // open starts the run that the address describes, the first time it is called. Without a seed in the address, the run
  // with the default parameters goes on, with which the model has started.
  #open() {
    this.#opened ??= (async () => {
      this.#defaults = await this.#parameters();
      const link = new URLSearchParams(location.hash.slice(1));
      const seed = Number(link.get("seed"));
      if (seed >= 1) {
        const changed = JSON.parse(link.get("changed") ?? "{}");
        const file = { Parameters: { ...changed, RandomSeed: { Seed: seed } } };
        await this.#request("POST", "/api/load", "name=link", JSON.stringify(file));
      }
      await this.#describe();
    })();
    return this.#opened;
  }

  // describe keeps the seed and the changed parameters of the run for hash.
  async #describe() {
    const groups = await this.#parameters();
    const changed = {};
    for (const [group, values] of Object.entries(groups)) {
      const differ = Object.entries(values).filter(
        ([name, value]) => JSON.stringify(value) !== JSON.stringify(this.#defaults[group][name]),
      );
      if (group !== "RandomSeed" && differ.length > 0) {
        changed[group] = Object.fromEntries(differ);
      }
    }
    const link = new URLSearchParams({ seed: groups.RandomSeed.Seed });
    if (Object.keys(changed).length > 0) {
      link.set("changed", JSON.stringify(changed));
    }
    this.#link = link.toString();
  }

  // parameters returns the parameters of the run as in a parameter file, by group and name.
  async #parameters() {
    const { run } = await this.params();
    return JSON.parse((await this.exportFile(run)).text).Parameters;
  }

  async #request(method, path, query = "", body = "") {
    await this.#ready;
    const id = this.#next++;
    const answer = new Promise((resolve, reject) => this.#waiting.set(id, { resolve, reject }));
    this.#worker.postMessage({ id, method, path, query, body });
    return answer;
  }

  #answer({ id, json, error }) {
    const { resolve, reject } = this.#waiting.get(id);
    this.#waiting.delete(id);
    if (error === null) {
      resolve(JSON.parse(json));
    } else {
      reject(new Error(error));
    }
  }

  // stop stops the worker and refuses the open requests with error.
  #stop(error) {
    this.#worker.terminate();
    for (const { reject } of this.#waiting.values()) {
      reject(error);
    }
    this.#waiting.clear();
    this.#ready = Promise.reject(error);
    this.#ready.catch(() => {}); // refused when a request waits for it
  }
}
