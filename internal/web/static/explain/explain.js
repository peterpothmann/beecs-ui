// The page "How beecs works": goes through the processes of one simulated day, step by step, in the order of the beecs
// model, with the numbers of that day. The probes before and after each process give the bees per stage and the stores,
// so the picture shows what each process changed on that day.

import { date, html, number, year } from "../format.js";
import { Pen } from "../pen.js";
import { Run } from "../run.js";
import { Scene, ease, stages } from "./scene.js";

const speeds = [0.25, 0.5, 1, 2, 4];
const stepSeconds = 5; // how long a step plays at speed 1 [s]

const sum = (pair) => pair[0] + pair[1];
const died = (from, n) => ({ from, to: "dead", n, label: `${number(n)} died`, colour: "var(--soft)" });
const removed = (from, n) => ({ from, to: "removed", n, label: `${number(n)} removed`, colour: "var(--error)" });

// specs says what each step shows, by beecs system or, within foraging, by title:
//   focus   the parts that are pointed out
//   flows   (flows of the day) -> bees or food that move: [{from, to, n, label, colour}]
//   trips   foragers fly to the patches
//   losses  the flows to "dead" and "removed" count as losses of the day
const specs = {
  InitStore: { focus: ["honey", "pollen", "protein"] },
  InitCohorts: { focus: ["eggs", "larvae", "pupae", "inHive"] },
  InitPopulation: { focus: ["foragers"] },
  InitPatchesList: { focus: ["patches"] },
  InitForagingPeriod: { focus: ["sun"] },
  CalcAff: { focus: ["aff", "inHive", "foragers", "honey", "pollen", "protein"] },
  CalcForagingPeriod: { focus: ["sun"] },
  ReplenishPatches: { focus: ["patches"] },
  MortalityCohorts: {
    focus: ["eggs", "larvae", "pupae", "inHive", "losses"],
    losses: true,
    flows: (f) => [
      died("eggs", sum(f.diedEggs)),
      died("larvae", sum(f.diedLarvae)),
      died("pupae", sum(f.diedPupae)),
      died("inHive", sum(f.diedInHive)),
    ],
  },
  AgeCohorts: {
    focus: ["eggs", "larvae", "pupae", "waiting", "losses"],
    losses: true,
    flows: (f) => [
      { from: "eggs", to: "larvae", n: sum(f.hatched), label: `${number(sum(f.hatched))} hatch`, colour: "var(--larva)" },
      { from: "larvae", to: "pupae", n: sum(f.pupated), label: `${number(sum(f.pupated))} pupate`, colour: "var(--pupa)" },
      { from: "pupae", to: "waiting", n: sum(f.emerged), label: `${number(sum(f.emerged))} emerge`, colour: "var(--inhive)" },
      died("inHive", f.agedOut[1]),
    ],
  },
  EggLaying: {
    focus: ["queen", "eggs"],
    flows: (f) => [{ from: "queen", to: "eggs", n: sum(f.laid), label: `${number(sum(f.laid))} eggs`, colour: "var(--egg)" }],
  },
  TransitionForagers: {
    focus: ["inHive", "foragers", "aff"],
    flows: (f) => [
      { from: "inHive", to: "foragers", n: f.toForagers, label: `${number(f.toForagers)} start foraging`, colour: "var(--forager)" },
    ],
  },
  CountPopulation: { focus: ["eggs", "larvae", "pupae", "inHive", "foragers"] },
  BroodCare: {
    focus: ["eggs", "larvae", "pupae", "inHive", "foragers", "protein", "losses"],
    losses: true,
    flows: (f) => [removed("eggs", sum(f.killedEggs)), removed("larvae", sum(f.killedLarvae)), removed("pupae", sum(f.killedPupae))],
  },
  NewCohorts: {
    focus: ["waiting", "inHive"],
    flows: (f) => [
      { from: "waiting", to: "inHive", n: sum(f.emerged), label: `${number(sum(f.emerged))} join`, colour: "var(--inhive)" },
    ],
  },
  Foraging: { focus: ["foragers", "patches", "hive", "sun", "honey", "pollen"], trips: "both" },
  "Update the patches": { focus: ["patches"] },
  Decisions: { focus: ["foragers", "honey", "pollen"] },
  Searching: { focus: ["foragers", "patches"], trips: "both" },
  Collecting: { focus: ["patches", "foragers"], trips: "both" },
  "Flight cost": { focus: ["honey", "foragers"] },
  "Mortality on trips": {
    focus: ["foragers", "losses"],
    losses: true,
    flows: (f) => [died("foragers", f.foragersDiedForaging)],
  },
  Dancing: { focus: ["hive", "foragers", "patches"] },
  Unloading: {
    focus: ["honey", "pollen", "hive"],
    flows: (f) => [
      { from: "hive", to: "honey", n: Math.round(f.honeyForaging * 1000), label: `${number(f.honeyForaging, 2)} kg net`, colour: "var(--nectar)" },
      { from: "hive", to: "pollen", n: Math.round(f.pollenForaging), label: `${number(f.pollenForaging)} g`, colour: "var(--pollen)" },
    ],
  },
  MortalityForagers: { focus: ["foragers", "losses"], losses: true, flows: (f) => [died("foragers", f.foragersDiedOther)] },
  HoneyConsumption: {
    focus: ["honey", "inHive", "larvae"],
    flows: (f) => [{ from: "honey", to: "inHive", n: Math.round(f.honeyConsumed * 1000), label: `${number(f.honeyConsumed, 2)} kg eaten`, colour: "var(--nectar)" }],
  },
  PollenConsumption: {
    focus: ["pollen", "protein", "larvae"],
    flows: (f) => [{ from: "pollen", to: "larvae", n: Math.round(f.pollenConsumed), label: `${number(f.pollenConsumed)} g eaten`, colour: "var(--pollen)" }],
  },
  FixedTermination: { focus: [] },
};

const element = (id) => document.getElementById(id);
const run = new Run({
  ended: (reason) => showMessage(`beecs-ui has ended: ${reason}.`),
  lost: (message) => showMessage(message),
  base: "../",
});
const scene = new Scene(new Pen(element("scene")));

let data = null; // ExplainAnswer of the shown day
let prepared = []; // per step: {spec, before, after, lossesBefore, lossesAfter}
let index = 0; // the shown step
let progress = 0; // within the step, 0 to 1
let playing = false;
let speed = 2; // index in speeds
let last = performance.now();
const shown = {};

function showMessage(text) {
  element("message").textContent = text;
  element("message").hidden = text === "";
}

function setHtml(id, { text }) {
  if (shown[id] !== text) {
    shown[id] = text;
    element(id).innerHTML = text;
  }
}

// counts returns the bees per stage and the stores of a probe state, or those at the end of the day without one.
function counts(state) {
  if (!state) {
    const { population: p, stores: s, aff } = data.numbers;
    return {
      eggs: [p.workerEggs, p.droneEggs], larvae: [p.workerLarvae, p.droneLarvae], pupae: [p.workerPupae, p.dronePupae],
      inHive: [p.workersInHive, p.dronesInHive], foragers: [p.foragers, 0], waiting: 0, honey: s.honey,
      pollen: s.pollen, aff,
    };
  }
  return {
    eggs: state.eggs, larvae: state.larvae, pupae: state.pupae, inHive: state.inHive, foragers: [state.foragers, 0],
    waiting: sum(state.newInHive), honey: state.honey * data.honeyKgPerKJ, pollen: state.pollen / 1000, aff: state.aff,
  };
}

function lerp(a, b, t) {
  const out = {};
  for (const key of Object.keys(a)) {
    out[key] = Array.isArray(a[key])
      ? a[key].map((v, i) => Math.round(v + (b[key][i] - v) * t))
      : a[key] + (b[key] - a[key]) * t;
  }
  return out;
}

// prepare works out for each step of the day what it shows before and after. The steps within foraging share the
// probes of Foraging: they show the state before foraging, until the deaths on trips and the unloading.
function prepare() {
  const flows = data.numbers.flows;
  let losses = { dead: 0, removed: 0 };
  let foraging = null; // {before, after} of the system Foraging
  let current = null; // the state shown within foraging
  prepared = data.steps.map((step) => {
    const spec = specs[step.system || step.title] ?? { focus: [] };
    let before = counts(step.before);
    let after = counts(step.after);
    if (step.system === "Foraging") {
      foraging = { before, after };
      current = before;
      after = before;
    } else if (!step.system && foraging) {
      before = current;
      after = current;
      if (step.title === "Mortality on trips") {
        after = { ...current, foragers: foraging.after.foragers };
      } else if (step.title === "Unloading") {
        after = foraging.after;
      }
      current = after;
    }
    if (step.setup || !step.before) {
      before = after = counts(null);
    }
    const moves = step.setup || !step.before ? [] : (spec.flows?.(flows) ?? []);
    const lossesBefore = losses;
    if (spec.losses) {
      losses = { ...losses };
      for (const m of moves) {
        if (m.to === "dead" || m.to === "removed") {
          losses[m.to] += m.n;
        }
      }
    }
    return { step, spec, before, after, moves, lossesBefore, lossesAfter: losses };
  });
}

function firstDaily() {
  return Math.max(data.steps.findIndex((s) => !s.setup), 0);
}

// look returns how a part of the picture is drawn in the shown step.
function lookOf(spec) {
  return (part) => {
    const focus = spec.focus.includes(part);
    return { focus, dim: spec.focus.length > 0 && !focus };
  };
}

// patchState returns the share of nectar and pollen on each patch, labels and dances for the shown step.
function patchState(t) {
  const { patches } = data.numbers;
  const at = (name) => data.steps.findIndex((s) => (s.system || s.title) === name);
  const left = patches.map((p) => [p.maxNectar > 0 ? p.nectar / p.maxNectar : 0, p.maxPollen > 0 ? p.pollen / p.maxPollen : 0]);
  const full = patches.map(() => [1, 1]);
  const collecting = at("Collecting");
  let shares = full;
  if (index === at("ReplenishPatches")) {
    const e = ease(t, 0.15, 0.8);
    shares = patches.map(() => [0.15 + 0.85 * e, 0.15 + 0.85 * e]);
  } else if (index === collecting) {
    const e = ease(t, 0.2, 0.9);
    shares = left.map(([n, p]) => [1 + (n - 1) * e, 1 + (p - 1) * e]);
  } else if (collecting >= 0 && index > collecting) {
    shares = left;
  }
  const showVisits = collecting >= 0 && index >= collecting && index <= at("Unloading");
  const labels = showVisits
    ? patches.map((p) => `${number(p.nectarVisits)} nectar · ${number(p.pollenVisits)} pollen visits`)
    : null;
  const dances =
    index === at("Dancing")
      ? `dances: ${patches.map((p, i) => `P${i} ${number(p.dance)}`).join(", ")} circuits`
      : null;
  return { shares, labels, dances };
}

function drawScene() {
  if (!data) {
    return;
  }
  const item = prepared[index];
  const t = ease(progress, 0.2, 0.85);
  const { shares, labels, dances } = patchState(progress);
  const all = prepared.flatMap((p) => [p.before, p.after]);
  const scale = Math.max(...all.flatMap((c) => stages.map((s) => sum(c[s.key]))), 1);
  const pollenTop = Math.max(2 * data.numbers.stores.idealPollen, ...all.map((c) => c.pollen), 0.001);
  const isAt = (name) => (item.step.system || item.step.title) === name;
  scene.draw({
    dayText: `${date(data.day)} · year ${year(data.day)}`,
    look: lookOf(item.spec),
    counts: lerp(item.before, item.after, t),
    scale,
    honeyTop: data.numbers.stores.maxHoney,
    pollenTop,
    protein: data.numbers.stores.protein,
    losses: lerp(item.lossesBefore, item.lossesAfter, t),
    patches: data.numbers.patches,
    shares,
    labels,
    dances,
    hours: data.numbers.foragingHours,
    sunShare: isAt("CalcForagingPeriod") ? ease(progress, 0.15, 0.8) : 1,
    flows: item.moves,
    trips: item.spec.trips && data.numbers.patches.length > 0 ? item.spec.trips : null,
    progress,
  });
}

// change returns a table of the numbers that the step changed.
function change(item) {
  const rows = [
    ...stages.map((s) => [s.name, sum(item.before[s.key]), sum(item.after[s.key]), 0]),
    ["Emerged, waiting", item.before.waiting, item.after.waiting, 0],
    ["Honey [kg]", item.before.honey, item.after.honey, 2],
    ["Pollen [kg]", item.before.pollen, item.after.pollen, 2],
    ["Age of first foraging [d]", item.before.aff, item.after.aff, 0],
  ].filter(([, a, b, d]) => number(a, d) !== number(b, d));
  if (rows.length === 0) {
    return html``;
  }
  return html`<table>
    <thead><tr><th>Changed by this step</th><th class="number">before</th><th class="number">after</th><th class="number">change</th></tr></thead>
    <tbody>${rows.map(([name, a, b, d]) => html`<tr><td>${name}</td><td class="number">${number(a, d)}</td>
      <td class="number moved">${number(b, d)}</td>
      <td class="number ${b > a ? "up" : "down"}">${b > a ? "+" : "−"}${number(Math.abs(b - a), d)}</td></tr>`)}</tbody>
  </table>`;
}

function drawTimeline() {
  const svg = element("timeline");
  const width = svg.clientWidth || 600;
  const height = svg.clientHeight || 64;
  const room = width / data.steps.length - 3;
  svg.innerHTML = html`${data.steps.map((step, i) => {
    const x = i * (room + 3);
    const sub = !step.system;
    return html`<g class="step ${sub ? "sub" : ""} ${step.setup ? "setup" : ""}" data-step="${i}">
      <rect x="${x}" y="${sub ? 12 : 4}" width="${room}" height="${height - (sub ? 16 : 8)}" rx="4"/>
      <rect class="done" x="${x}" y="${sub ? 12 : 4}" width="0" height="${height - (sub ? 16 : 8)}" rx="4"/>
      ${room > 14 && html`<text class="count" x="${x + room / 2}" y="${sub ? 32 : 26}" text-anchor="middle">${i + 1}</text>`}</g>`;
  })}`.text;
  svg.setAttribute("aria-valuemin", 1);
  svg.setAttribute("aria-valuemax", data.steps.length);
}

function show() {
  if (!data) {
    return;
  }
  const item = prepared[index];
  const { step } = item;
  const svg = element("timeline");
  const room = (svg.clientWidth || 600) / data.steps.length - 3;
  [...svg.children].forEach((group, i) => {
    group.classList.toggle("active", i === index);
    group.querySelector(".done").setAttribute("width", i < index ? room : i === index ? room * progress : 0);
  });
  svg.setAttribute("aria-valuenow", index + 1);
  svg.setAttribute("aria-valuetext", step.title);
  const parent = data.steps.findLast((s, i) => i < index && s.system === "Foraging");
  const sub = !step.system && parent;
  const subIndex = sub ? index - data.steps.indexOf(parent) : 0;
  const subCount = data.steps.filter((s) => !s.system).length;
  element("when").textContent = `Step ${index + 1} of ${data.steps.length} · ${step.title}`;
  setHtml(
    "step",
    html`<p class="soft">Step ${index + 1} of ${data.steps.length}${sub && html` · foraging, part ${subIndex} of ${subCount}`}${step.setup && " · only at the start of a run"}</p>
      <h2>${step.title}</h2>
      <p class="text">${step.text}</p>`,
  );
  setHtml(
    "lines",
    step.lines.length > 0
      ? html`<h3>Numbers of ${date(data.day)}, year ${year(data.day)}</h3>
          <ul>${step.lines.map((line) => html`<li>${line}</li>`)}</ul>`
      : html``,
  );
  setHtml("change", step.setup ? html`` : change(item));
  setHtml(
    "system",
    step.system ? html`beecs system: ${step.system}` : html`A part of the beecs system Foraging, which runs in rounds.`,
  );
  setHtml("play", html`${playing ? "Pause" : "Play"}`);
  setHtml("speed", html`${speeds[speed]}×`);
  element("slower").disabled = speed === 0;
  element("faster").disabled = speed === speeds.length - 1;
  element("dayBack").disabled = data.day <= 1;
  element("dayNext").disabled = data.day >= data.days;
  element("day").textContent = `${date(data.day)}, year ${year(data.day)}`;
  drawScene();
}

function goTo(i) {
  const first = firstDaily();
  const n = data.steps.length;
  index = i < 0 ? n - 1 : i >= n ? first : i;
  progress = playing ? 0 : 0.999;
  element("panel").scrollTop = 0;
  show();
}

async function load(day) {
  try {
    const keep = data ? index : -1;
    data = await run.explain(day);
    if (data.day === 0 && data.days > 0) {
      data = await run.explain(1);
    }
    showMessage(data.day === 0 ? "The run has not simulated a day yet. Start it on the other page." : "");
    history.replaceState(null, "", run.hash(data.day));
    prepare();
    drawTimeline();
    index = keep >= 0 ? keep : firstDaily();
    progress = playing ? 0 : 0.999;
    show();
  } catch (error) {
    showMessage(error.message);
  }
}

function frame(now) {
  requestAnimationFrame(frame);
  const seconds = Math.min(Math.max((now - last) / 1000, 0), 0.1);
  last = now;
  if (playing && data) {
    progress += (seconds * speeds[speed]) / stepSeconds;
    if (progress >= 1) {
      progress = 0;
      index = index + 1 >= data.steps.length ? firstDaily() : index + 1;
    }
    show();
  }
}

function togglePlay() {
  playing = !playing;
  if (playing && progress >= 0.99) {
    progress = 0;
  }
  show();
}

function changeSpeed(by) {
  speed = Math.max(0, Math.min(speed + by, speeds.length - 1));
  show();
}

function listen() {
  const actions = {
    play: togglePlay,
    previous: () => goTo(index - 1),
    next: () => goTo(index + 1),
    slower: () => changeSpeed(-1),
    faster: () => changeSpeed(1),
    dayBack: () => load(data.day - 1),
    dayNext: () => load(data.day + 1),
  };
  for (const [id, action] of Object.entries(actions)) {
    element(id).addEventListener("click", () => data && action());
  }
  document.addEventListener("click", (event) => {
    if (event.detail > 0 && event.target.closest("button")) {
      document.activeElement.blur(); // clicked with the mouse: the space bar then plays and does not click again
    }
  });
  element("timeline").addEventListener("click", (event) => {
    const group = event.target.closest("[data-step]");
    if (group) {
      goTo(Number(group.dataset.step));
    }
  });
  document.addEventListener("keydown", (event) => {
    if (event.ctrlKey || event.metaKey || event.altKey || (event.key === " " && event.target.closest("button"))) {
      return;
    }
    const action = {
      " ": actions.play, ArrowUp: actions.faster, ArrowDown: actions.slower, ArrowRight: actions.next,
      ArrowLeft: actions.previous, PageUp: actions.dayBack, PageDown: actions.dayNext, Home: () => goTo(firstDaily()),
    }[event.key];
    if (action && data) {
      event.preventDefault();
      action();
    }
  });
  new ResizeObserver(() => {
    if (data) {
      drawTimeline();
      show();
    }
  }).observe(element("stage"));
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
    scene.pen.recolour();
    show();
  });
}

const params = new URLSearchParams(location.hash.slice(1));
listen();
await load(Number(params.get("day")) || 1);
requestAnimationFrame(frame);
await document.fonts.ready;
show();
