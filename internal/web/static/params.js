// The tab Parameters: edits the parameters and restarts the run with them.

import { html, number } from "./format.js";

// Params edits the parameters in element. handlers:
//   restarted(answer, message)  the run was restarted with new parameters, answer is a RunAnswer
//   message(text, isError)      shows a message
export class Params {
  constructor(element, run, handlers) {
    this.element = element;
    this.run = run;
    this.handlers = handlers;
    this.data = null; // ParamsAnswer: the parameters of the run
    this.pending = null; // RunParams: the parameters after the next Apply
    this.advanced = false;
    this.listen();
  }

  // load reads the parameters of the run and forgets the edits.
  async load() {
    this.data = await this.run.params();
    this.pending = structuredClone(this.data.run);
    this.render();
  }

  // show loads the parameters the first time the tab is shown.
  async show() {
    if (!this.data) {
      try {
        await this.load();
      } catch (error) {
        this.handlers.message(error.message, true);
      }
    }
  }

  changedFields() {
    return this.data.fields.filter((f) => this.pending.values[f.path] !== this.data.run.values[f.path]);
  }

  // changes counts the differences between the pending and the running parameters.
  changes() {
    const [next, now] = [this.pending, this.data.run];
    return (
      this.changedFields().length +
      (next.seed !== now.seed) + (next.weather !== now.weather) + (next.patches !== now.patches)
    );
  }

  render() {
    if (!this.data) {
      this.element.innerHTML = html`<p class="soft">Loading the parameters …</p>`.text;
      return;
    }
    const { fields, groups, weather, patches } = this.data;
    const { pending } = this;
    const options = (names, chosen) => html`${chosen < 0 && html`<option value="-1" selected>from the parameter file</option>`}
      ${names.map((name, i) => html`<option value="${i}" ${i === chosen && html`selected`}>${name}</option>`)}`;
    const byGroup = Map.groupBy(fields.filter((f) => this.advanced || !f.advanced), (f) => f.group);
    this.element.innerHTML = html`
      <div class="actions">
        <button id="apply" type="button" class="primary">Apply</button>
        <button id="reset" type="button">Undo edits</button>
        <span id="changes" class="soft"></span>
      </div>
      <div class="settings">
        <label>Seed <input id="seed" type="number" min="1" step="1" value="${pending.seed}"></label>
        <button id="newSeed" type="button">New seed</button>
        <label>Weather <select id="weather">${options(weather, pending.weather)}</select></label>
        <label>Flower patches <select id="patchPreset">${options(patches, pending.patches)}</select></label>
        <label class="check"><input id="advanced" type="checkbox" ${this.advanced && html`checked`}> Show all parameters</label>
        <div class="files">
          <button id="open" type="button">Load file</button>
          <button id="save" type="button">Save file</button>
          <input id="file" type="file" accept=".json,application/json" hidden>
        </div>
        <p class="soft">The seed draws the random numbers: the same seed and parameters give the same run. Apply
          restarts the run. A parameter file can also be dropped onto the page.</p>
      </div>
      ${[...byGroup].map(([group, list]) => html`<details class="group" open>
        <summary>${group}</summary>
        ${groups[group] && html`<p class="soft">${groups[group]}</p>`}
        ${list.map((f) => this.field(f, pending.values[f.path]))}
      </details>`)}`.text;
    this.mark();
  }

  // field returns the row of a parameter.
  field(f, value) {
    const range = f.hasRange ? ` (${number(f.min, 2)} to ${number(f.max, 2)})` : "";
    const unit = f.unit && f.unit !== "-" ? f.unit : "";
    const input =
      f.kind === "bool"
        ? html`<input type="checkbox" data-path="${f.path}" ${value && html`checked`}>`
        : html`<input type="number" data-path="${f.path}" value="${value}" step="${f.kind === "int" ? 1 : "any"}">`;
    return html`<div class="param" data-row="${f.path}" title="${f.doc}${range}">
      <label><span>${f.name.replace(/([a-z])([A-Z])/g, "$1\u200b$2")}${f.advanced && html` <small>advanced</small>`}</span>${input}<small>${unit}</small></label>
      <button type="button" class="undo" data-undo="${f.path}" aria-label="Undo the edit of ${f.name}">↺</button>
      ${f.doc && html`<p class="doc">${f.doc}${range}</p>`}
    </div>`;
  }

  // mark shows which fields differ from the running parameters, without drawing the fields again.
  mark() {
    const changed = new Set(this.changedFields().map((f) => f.path));
    for (const row of this.element.querySelectorAll("[data-row]")) {
      row.classList.toggle("changed", changed.has(row.dataset.row));
    }
    const n = this.changes();
    this.element.querySelector("#changes").textContent = n === 0 ? "no edits" : `${n} edit${n > 1 ? "s" : ""} to apply`;
    this.element.querySelector("#apply").disabled = n === 0;
    this.element.querySelector("#reset").disabled = n === 0;
  }

  async apply() {
    try {
      const answer = await this.run.apply(this.pending);
      await this.load();
      this.handlers.restarted(answer, "Applied: the run started again.");
    } catch (error) {
      this.handlers.message(error.message, true);
    }
  }

  // loadFile loads a parameter file and restarts the run with it.
  async loadFile(file) {
    try {
      const answer = await this.run.loadFile(file.name, await file.text());
      await this.load();
      this.handlers.restarted(answer, `Loaded ${file.name}: the run started again.`);
    } catch (error) {
      this.handlers.message(error.message, true);
    }
  }

  async save() {
    try {
      const { name, text } = await this.run.exportFile(this.pending);
      const link = document.createElement("a");
      link.href = URL.createObjectURL(new Blob([text], { type: "application/json" }));
      link.download = name;
      link.click();
      URL.revokeObjectURL(link.href);
      this.handlers.message(`Saved ${name} to the downloads.`);
    } catch (error) {
      this.handlers.message(error.message, true);
    }
  }

  listen() {
    const { element } = this;
    element.addEventListener("input", (event) => {
      const input = event.target;
      const { pending } = this;
      if (input.dataset.path) {
        const field = this.data.fields.find((f) => f.path === input.dataset.path);
        if (field.kind === "bool") {
          pending.values[field.path] = input.checked;
        } else if (input.value !== "" && Number.isFinite(Number(input.value))) {
          pending.values[field.path] = Number(input.value);
        }
      } else if (input.id === "seed" && Number(input.value) >= 1) {
        pending.seed = Math.round(Number(input.value));
      } else if (input.id === "weather") {
        pending.weather = Number(input.value);
      } else if (input.id === "patchPreset") {
        pending.patches = Number(input.value);
      }
      this.mark();
    });
    element.addEventListener("change", (event) => {
      const { id } = event.target;
      if (id === "advanced") {
        this.advanced = event.target.checked;
        this.render();
      } else if (id === "file" && event.target.files[0]) {
        this.loadFile(event.target.files[0]);
      }
    });
    element.addEventListener("click", (event) => {
      const button = event.target.closest("button");
      if (!button) {
        return;
      }
      if (button.dataset.undo) {
        const path = button.dataset.undo;
        const value = this.data.run.values[path];
        this.pending.values[path] = value;
        const input = element.querySelector(`[data-path="${path}"]`);
        if (input.type === "checkbox") {
          input.checked = value;
        } else {
          input.value = value;
        }
        this.mark();
      } else {
        const action = {
          apply: () => this.apply(),
          reset: () => {
            this.data = null;
            this.show();
          },
          newSeed: () => {
            this.pending.seed = 1 + Math.floor(Math.random() * 2147483646);
            element.querySelector("#seed").value = this.pending.seed;
            this.mark();
          },
          open: () => element.querySelector("#file").click(),
          save: () => this.save(),
        }[button.id];
        action?.();
      }
    });
  }
}
