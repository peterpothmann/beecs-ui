// The page: runs the model at the chosen speed, goes back through the days that have been, and passes clicks and keys on
// to the map, the panel and the timeline.

import { date, dayOfYear, html, number, year } from "./format.js";
import { LandMap } from "./map.js";
import { Panel, chartTip, hiveTip, patchTip } from "./panel.js";
import { Params } from "./params.js";
import { Record } from "./record.js";
import { Run } from "./run.js";
import { drawTimeline, timelineTick } from "./timeline.js";

const speeds = [0.5, 1, 2, 5, 10, 20, 50, 100, 365]; // days per second
const maxStepDays = 365; // days of one step request
const keptDetails = 80; // days with all details that the page keeps

const element = (id) => document.getElementById(id);

let over = false; // the program has ended
const run = new Run({
  ended: (reason) => {
    over = true;
    stop();
    showMessage(`beecs-ui has ended: ${reason}. You can still go through the days.`);
    show();
  },
  lost: (message) => {
    if (!over) {
      stop();
      showMessage(message, true);
      show();
    }
  },
});

let record = null;
const screen = {
  tick: 0, // the shown day, the latest one or an earlier one
  tab: "colony", // or "hive", "patches", "parameters"
  selected: null, // {patch: index} or null
  hover: null, // {patch: index}, {hive: true} or null
};
let playing = false;
let held = 0; // 1 or -1 while → or ← is held down
let busy = false; // a step request is open
let speed = 3; // index in speeds
let pending = 0; // days to go, with the fraction of the next day
let last = performance.now();
let tip = null; // the tooltip {clientX, clientY, content}, see showTip

// details holds the DayAnswer of recently shown days by day. generation counts the restarts: an answer for an
// older generation is dropped.
const details = new Map();
const loading = new Set();
let generation = 0;
let latestDetail = null; // the last DayAnswer received, shown while the shown day loads

const canSimulate = () => !record.finished && !over;
const canGoOn = () => screen.tick < record.latest || canSimulate();

function stop() {
  playing = false;
  held = 0;
  pending = 0;
}

let messageTimer = 0;

// showMessage shows a message in the header. Other messages than errors disappear after a while.
function showMessage(text, isError = false) {
  const message = element("message");
  message.textContent = text;
  message.classList.toggle("error", isError);
  message.hidden = text === "";
  clearTimeout(messageTimer);
  if (text && !isError && !over) {
    messageTimer = setTimeout(() => showMessage(""), 6000);
  }
}

function showTip({ clientX, clientY }, content) {
  tip = { clientX, clientY, content };
  drawTip();
}

function hideTip() {
  tip = null;
  drawTip();
}

function drawTip() {
  const box = element("tip");
  const content = tip?.content();
  box.hidden = !content;
  if (!content) {
    return;
  }
  box.innerHTML = content.text;
  const below = tip.clientY + 16;
  box.style.left = `${Math.max(Math.min(tip.clientX + 14, window.innerWidth - box.offsetWidth - 8), 4)}px`;
  box.style.top = `${below + box.offsetHeight > window.innerHeight ? tip.clientY - box.offsetHeight - 10 : below}px`;
}

// detail returns the DayAnswer of the day tick, or the last one received while it loads.
function detail(tick) {
  if (details.has(tick)) {
    return details.get(tick);
  }
  if (tick < record.have && !loading.has(tick)) {
    loading.add(tick);
    const asked = generation;
    run
      .day(tick)
      .then((answer) => {
        if (asked !== generation) {
          return;
        }
        details.set(tick, answer);
        latestDetail = answer;
        if (details.size > keptDetails) {
          details.delete(details.keys().next().value);
        }
        show();
      })
      .catch(() => {})
      .finally(() => loading.delete(tick));
  }
  return latestDetail?.day <= record.latest ? latestDetail : null;
}

function forget() {
  generation++;
  details.clear();
  loading.clear();
  latestDetail = null;
}

const map = new LandMap(element("map"), {
  hover: (target, event) => {
    screen.hover = target;
    showMap();
    if (target === null) {
      hideTip();
    } else if (target.hive) {
      showTip(event, () => hiveTip(detail(screen.tick)));
    } else {
      showTip(event, () => patchTip(detail(screen.tick), target.patch));
    }
  },
  choose,
});

const panel = new Panel(element("panel"), { choose, jump });

const params = new Params(element("params"), run, {
  restarted: (answer, message) => {
    restart(answer);
    showMessage(message);
  },
  message: showMessage,
});

function setText(id, text) {
  if (element(id).textContent !== text) {
    element(id).textContent = text;
  }
}

function setHtml(id, { text }) {
  const target = element(id);
  if (target.dataset.shown !== text) {
    target.dataset.shown = text;
    target.innerHTML = text;
  }
}

function showMap() {
  const day = detail(screen.tick);
  const message = day && !day.hasDetail ? "The details of this day are no longer kept" : null;
  map.draw(day?.hasDetail ? day : null, screen.hover ?? screen.selected, message);
}

// showForaging shows the foraging of the day: its hours and what the foragers did in each round. The box keeps its size
// on days without foraging, so that it does not jump while the run goes on.
function showForaging(day) {
  if (!day?.hasDetail) {
    setHtml("foraging", html``);
    element("foraging").hidden = true;
    return;
  }
  element("foraging").hidden = false;
  const { rounds } = day;
  const kinds = [
    ["resting", "var(--soft)"],
    ["searching", "var(--forager)"],
    ["recruited", "var(--cuckoo)"],
    ["nectar", "var(--nectar)"],
    ["pollen", "var(--pollen)"],
  ];
  const [width, height] = [260, 54];
  const step = Math.min(width / Math.max(rounds.length, 1), 9);
  const columns = rounds.map((r, i) => {
    const total = kinds.reduce((sum, [kind]) => sum + r[kind], 0) || 1;
    let y = height;
    return kinds.map(([kind, colour]) => {
      const h = (r[kind] / total) * height;
      y -= h;
      return html`<rect x="${i * step}" y="${y}" width="${Math.max(step - 1, 1)}" height="${h}" fill="${colour}"/>`;
    });
  });
  setHtml(
    "foraging",
    html`<h2>Foraging on ${date(day.day)}</h2>
      <div class="hours"><i style="width:${(day.foragingHours / 24) * 100}%"></i></div>
      <p>${number(day.foragingHours, 1)} h of 24 h with flight weather, ${number(rounds.length)} rounds</p>
      <svg width="${width}" height="${height}" role="img" aria-label="Foragers in each round">
        <line class="axis" x1="0" x2="${width}" y1="${height - 0.5}" y2="${height - 0.5}"/>${columns}</svg>
      <p class="legend-row">${kinds.map(([kind, colour]) => html`<span><i class="dot" style="background:${colour}"></i>${kind}</span>`)}</p>`,
  );
}

// show draws the shown day and the controls.
function show() {
  if (record === null) {
    return;
  }
  const { tick, selected, tab } = screen;
  let when = tick > 0 ? `${date(tick)} · year ${year(tick)}, day ${dayOfYear(tick)}` : "Before the first day";
  let hint = "Drag to go back in time.";
  if (tick < record.latest) {
    hint = `Latest day: ${date(record.latest)}, year ${year(record.latest)}.`;
  } else if (record.finished) {
    when += " · finished";
  }
  setText("when", when);
  setText("hint", record.error || `Adult bees. ${hint}`);
  setText("play", playing ? "Pause" : "Play");
  setText("speed", `${speeds[speed]} days/s`);
  element("play").disabled = element("next").disabled = !canGoOn();
  element("previous").disabled = tick <= 0;
  element("slower").disabled = speed === 0;
  element("faster").disabled = speed === speeds.length - 1;
  element("end").hidden = over || !run.canEnd;
  element("explain").hidden = !record.explained;
  element("explain").href = `explain/${run.hash(tick)}`;
  setHtml("title", html`Honeybee colony · seed <b>${record.seed}</b> · ${record.title}`);

  element("tabs").hidden = selected !== null;
  element("back").hidden = selected === null;
  for (const name of ["colony", "hive", "patches", "parameters"]) {
    element(name).setAttribute("aria-selected", tab === name);
  }
  const editing = tab === "parameters" && selected === null;
  element("panel").hidden = editing;
  element("params").hidden = !editing;

  showMap();
  showForaging(detail(tick));
  if (!editing) {
    panel.draw(record, screen, detail(tick));
  }
  drawTimeline(element("timeline"), record, tick);
  drawTip();
}

// goTo shows the day tick, or the nearest one that is kept.
function goTo(tick) {
  screen.tick = Math.max(0, Math.min(tick, record.latest));
  show();
}

// jump stops the run and shows the day tick.
function jump(tick) {
  stop();
  goTo(tick);
}

// choose shows the details of a patch, null closes them.
function choose(target) {
  screen.selected = target?.patch !== undefined ? target : null;
  if (target?.hive) {
    screen.tab = "hive";
  }
  screen.hover = null;
  hideTip();
  element("panel").scrollTop = 0;
  show();
}

// restart replaces the record after the run was restarted.
function restart(answer) {
  forget();
  record = new Record(answer);
  screen.tick = Math.min(screen.tick, record.latest);
  show();
}

async function simulate(days) {
  busy = true;
  const from = record.latest;
  try {
    record.add(await run.step(days, record.have));
    // the page follows the run unless another day was chosen in the meantime
    goTo(screen.tick === from ? record.latest : screen.tick);
  } catch (error) {
    stop();
    if (!over) {
      showMessage(error.message, true);
    }
    show();
  } finally {
    busy = false;
  }
}

// frame goes on by the days that are due at the selected speed: first through the days that have been, then with the
// model. The browser does not call it for a page in the background.
function frame(now) {
  requestAnimationFrame(frame);
  const seconds = Math.min((now - last) / 1000, 0.25); // after a break, the run goes on and does not catch up
  last = now;
  if (busy || record === null) {
    return;
  }
  if (playing || held) {
    // a model slower than the selected speed does not pile up days
    pending = Math.min(pending + speeds[speed] * seconds, 1 + speeds[speed] * 0.25);
  }
  const days = Math.min(Math.floor(pending), maxStepDays);
  if (days < 1) {
    return;
  }
  if (held < 0) {
    pending -= days;
    goTo(screen.tick - days);
  } else if (screen.tick < record.latest) {
    pending -= days;
    goTo(screen.tick + days);
  } else if (canSimulate()) {
    pending -= days;
    simulate(days);
  } else {
    stop();
    show();
  }
}

function togglePlay() {
  if (canGoOn()) {
    playing = !playing;
    pending = 0;
    show();
  }
}

// stepOnce goes on by one day.
function stepOnce() {
  if (canGoOn()) {
    playing = false;
    pending = Math.floor(pending) + 1;
    show();
  }
}

function changeSpeed(by) {
  speed = Math.max(0, Math.min(speed + by, speeds.length - 1));
  show();
}

function chooseTab(tab) {
  screen.tab = tab;
  screen.selected = null;
  element("panel").scrollTop = 0;
  if (tab === "parameters") {
    params.show();
  }
  show();
}

async function end() {
  stop();
  try {
    await run.end();
  } catch (error) {
    if (!over) {
      showMessage(error.message, true);
    }
  }
}

function listen() {
  for (const [id, action] of [
    ["play", togglePlay],
    ["previous", () => jump(screen.tick - 1)],
    ["next", stepOnce],
    ["slower", () => changeSpeed(-1)],
    ["faster", () => changeSpeed(1)],
    ["zoomIn", () => map.zoom(1.4)],
    ["zoomOut", () => map.zoom(1 / 1.4)],
    ["fit", () => {
      map.fit();
      map.redraw();
    }],
    ["colony", () => chooseTab("colony")],
    ["hive", () => chooseTab("hive")],
    ["patches", () => chooseTab("patches")],
    ["parameters", () => chooseTab("parameters")],
    ["back", () => choose(null)],
    ["end", end],
  ]) {
    element(id).addEventListener("click", (event) => {
      if (event.detail > 0) {
        document.activeElement.blur(); // clicked with the mouse: the space bar then plays and does not click again
      }
      action();
    });
  }
  for (const summary of document.querySelectorAll(".legend summary")) {
    summary.addEventListener("click", (event) => {
      if (event.detail > 0) {
        summary.blur();
      }
    });
  }

  element("panel").addEventListener("pointermove", (event) => {
    const { clientX, clientY } = event;
    showTip(event, () => {
      const at = panel.charts.at(document.elementFromPoint(clientX, clientY) ?? element("panel"), clientX);
      return at && at.tick >= at.chart.from && at.tick <= Math.min(at.chart.to, record.latest) ? chartTip(at) : null;
    });
  });
  element("panel").addEventListener("pointerleave", hideTip);

  const timeline = element("timeline");
  const drag = (event) => {
    if (timeline.hasPointerCapture(event.pointerId)) {
      jump(timelineTick(timeline, record, event.clientX));
    }
  };
  timeline.addEventListener("pointerdown", (event) => {
    timeline.setPointerCapture(event.pointerId);
    drag(event);
  });
  timeline.addEventListener("pointermove", drag);
  timeline.addEventListener("keydown", (event) => {
    if (event.key === "Home" || event.key === "End") {
      event.preventDefault();
      jump(event.key === "Home" ? 0 : record.latest);
    }
  });

  // a parameter file dropped onto the page restarts the run
  const drop = element("drop");
  let dragging = 0;
  window.addEventListener("dragenter", (event) => {
    if (event.dataTransfer.types.includes("Files")) {
      dragging++;
      drop.hidden = false;
    }
  });
  window.addEventListener("dragleave", () => {
    dragging = Math.max(dragging - 1, 0);
    drop.hidden = dragging === 0;
  });
  window.addEventListener("dragover", (event) => event.preventDefault());
  window.addEventListener("drop", (event) => {
    event.preventDefault();
    dragging = 0;
    drop.hidden = true;
    const file = [...event.dataTransfer.files].find((f) => f.name.toLowerCase().endsWith(".json"));
    if (file) {
      params.loadFile(file);
    } else {
      showMessage("Drop a parameter file (.json) to load it.", true);
    }
  });

  document.addEventListener("keydown", pressKey);
  document.addEventListener("keyup", (event) => {
    if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
      release();
    }
  });
  window.addEventListener("blur", release); // the page gets no keyup without the focus

  new ResizeObserver(() => {
    map.resize();
    show();
  }).observe(element("stage"));
  window.addEventListener("resize", show);
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
    map.pen.recolour();
    show();
  });
}

function pressKey(event) {
  if (event.ctrlKey || event.metaKey || event.altKey) {
    return;
  }
  if (event.target.closest("input, select, textarea")) {
    return; // typing into the parameters
  }
  if (event.key === " " && event.target.closest("button, summary")) {
    return; // the space bar presses the focused button
  }
  switch (event.key) {
    case " ":
      if (!event.repeat) {
        togglePlay();
      }
      break;
    case "ArrowRight":
      if (!event.repeat) {
        stepOnce();
      } else if (canGoOn()) {
        hold(1);
      }
      break;
    case "ArrowLeft":
      if (!event.repeat) {
        jump(screen.tick - 1);
      } else {
        hold(-1);
      }
      break;
    case "ArrowUp":
      changeSpeed(1);
      break;
    case "ArrowDown":
      changeSpeed(-1);
      break;
    case "Escape":
      choose(null);
      break;
    default:
      return;
  }
  event.preventDefault();
}

// hold goes on (1) or back (-1) until release.
function hold(direction) {
  if (held !== direction) {
    held = direction;
    playing = false;
  }
}

function release() {
  if (held) {
    stop();
    show();
  }
}

async function start() {
  const answer = await run.load();
  record = new Record(answer);
  screen.tick = record.latest;
  document.title = `${record.program} · beecs`;
  show();
  listen();
  requestAnimationFrame(frame);
  await document.fonts.ready;
  show(); // the map draws its text again with the loaded font
}

try {
  await start();
} catch (error) {
  showMessage(error.message, true);
}
