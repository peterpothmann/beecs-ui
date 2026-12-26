// The connection to beecs-ui, which serves this page (app.go describes the requests, types.go the data). It is the only
// file of the page that knows where the model runs.

async function request(method, path, body) {
  let answer;
  try {
    answer = await fetch(path, { method, body });
  } catch {
    throw new Error("beecs-ui does not answer. Was it stopped?");
  }
  if (!answer.ok) {
    throw new Error((await answer.text()).trim());
  }
  return answer.status === 204 ? null : answer.json();
}

export class Run {
  // canEnd: the run can be ended from the page.
  canEnd = true;

  // ended is called with the reason when the program has ended, lost with a message when the connection breaks. base
  // is the way from the page to the page of the run, e.g. "../" for a page in a folder.
  constructor({ ended, lost, base = "" }) {
    this.base = base;
    // The program counts the open pages by this connection and ends when the last page is closed.
    const alive = new EventSource(`${base}api/alive`);
    alive.addEventListener("end", (event) => {
      alive.close();
      ended(event.data);
    });
    alive.addEventListener("error", () => lost("The connection to beecs-ui is lost."));
  }

  // load returns the run so far (RunAnswer).
  load() {
    return request("GET", `${this.base}api/run`);
  }

  // hash returns the part of the address after # for a day, for the page "How beecs works".
  hash(day) {
    return `#day=${day}`;
  }

  // step simulates up to days days (0 to 365) and returns the days after the first have (DaysAnswer).
  step(days, have) {
    return request("POST", `${this.base}api/step?days=${days}&have=${have}`);
  }

  // day returns a day with all details (DayAnswer).
  day(day) {
    return request("GET", `${this.base}api/day?day=${day}`);
  }

  // explain returns the processes of the day with its numbers (ExplainAnswer).
  explain(day) {
    return request("GET", `${this.base}api/explain?day=${day}`);
  }

  // params returns the parameters of the run with their documentation (ParamsAnswer).
  params() {
    return request("GET", `${this.base}api/params`);
  }

  // apply restarts the run with parameters (RunParams) and returns the run as load does.
  apply(parameters) {
    return request("POST", `${this.base}api/apply`, JSON.stringify(parameters));
  }

  // loadFile restarts the run with the text of a parameter file and returns the run as load does.
  loadFile(name, text) {
    return request("POST", `${this.base}api/load?name=${encodeURIComponent(name)}`, text);
  }

  // exportFile returns parameters (RunParams) as a file {name, text}.
  exportFile(parameters) {
    return request("POST", `${this.base}api/export`, JSON.stringify(parameters));
  }

  end() {
    return request("POST", `${this.base}api/end`);
  }
}
