// The panel beside the map: the colony over time, the hive on the shown day, and the flower patches.

import { Charts } from "./charts.js";
import { date, html, number, year } from "./format.js";
import { distanceText } from "./map.js";
import { timelineLength } from "./timeline.js";

// the charts of the tab Colony: [title, unit, lines [label, metric key, digits, colour]]
const colonyCharts = [
  ["Adult bees", "bees", [
    ["In-hive workers", "Workers.InHive", 0, "var(--inhive)"],
    ["Foragers", "Workers.Foragers", 0, "var(--forager)"],
    ["Drones", "Drones.InHive", 0, "var(--drone)"],
  ]],
  ["Worker brood", "bees", [
    ["Eggs", "Workers.Eggs", 0, "var(--egg)"],
    ["Larvae", "Workers.Larvae", 0, "var(--larva)"],
    ["Pupae", "Workers.Pupae", 0, "var(--pupa)"],
  ]],
  ["Honey store", "kg", [
    ["Honey", "Stores.Honey", 2, "var(--nectar)"],
    ["Decent", "Stores.DecentHoney", 2, "var(--soft)"],
  ]],
  ["Pollen store", "kg", [
    ["Pollen", "Stores.Pollen", 2, "var(--pollen)"],
    ["Ideal", "Stores.IdealPollen", 2, "var(--soft)"],
  ]],
  ["Per day", "bees", [
    ["Eggs laid", "Flows.EggsLaid", 0, "var(--egg)"],
    ["Brood removed", "Flows.BroodKilled", 0, "var(--error)"],
    ["Foragers died", "Flows.ForagerDeaths", 0, "var(--soft)"],
  ]],
  ["Foraging period", "h", [["Hours", "Foraging.Period", 1, "var(--yellow-ink)"]]],
  ["Age of first foraging", "days", [["AFF", "Colony.AFF", 0, "var(--forager)"]]],
  ["Protein of the nurses", "share of the maximum", [["Protein", "Stores.ProteinFactor", 2, "var(--larva)"]]],
];

// Panel draws the panel. handlers: choose(target), jump(tick).
export class Panel {
  constructor(element, handlers) {
    this.element = element;
    this.charts = new Charts();
    this.handlers = handlers;
    element.addEventListener("click", (event) => {
      const row = event.target.closest("[data-patch]");
      if (row) {
        handlers.choose({ patch: Number(row.dataset.patch) });
        return;
      }
      const at = this.charts.at(event.target, event.clientX);
      if (at) {
        handlers.jump(at.tick);
      }
    });
  }

  // draw shows the tab of screen. day is the DayAnswer of the shown day, or null while it loads.
  draw(record, screen, day) {
    this.charts.clear();
    let content;
    if (screen.selected?.patch !== undefined) {
      content = this.patch(record, screen, day);
    } else if (screen.tab === "hive") {
      content = this.hive(day);
    } else if (screen.tab === "patches") {
      content = this.patches(day);
    } else {
      content = this.colony(record, screen);
    }
    const { text } = content;
    if (this.element.dataset.shown !== text) {
      this.element.dataset.shown = text;
      this.element.innerHTML = text;
    }
    this.charts.draw(this.element, screen.tick);
  }

  colony(record, screen) {
    const { tick } = screen;
    const to = timelineLength(record);
    const big = (label, key, digits) => {
      const value = record.value(key, tick);
      return html`<div><dt>${label}</dt><dd>${value === undefined ? "–" : number(value, digits)}</dd></div>`;
    };
    return html`<dl class="big">
        ${big("adult bees", "Colony.Adults", 0)}${big("brood", "Colony.Brood", 0)}${big("kg honey", "Stores.Honey", 1)}
      </dl>
      <p class="row soft"><span>Click a chart to go to a day.</span></p>
      ${colonyCharts.map(([title, unit, lines]) =>
        this.charts.place({
          title,
          unit,
          to,
          lines: lines.map(([name, key, digits, colour]) => ({ name, values: record.series(key), digits, colour })),
        }),
      )}`;
  }

  hive(day) {
    if (!day) {
      return html`<p class="soft">Loading the day …</p>`;
    }
    const p = day.population;
    const f = day.flows;
    const sum = (pair) => pair[0] + pair[1];
    // stages from egg to forager: [name, workers, drones, colour, losses, flow to the next stage]
    const stages = [
      ["Eggs", p.workerEggs, p.droneEggs, "var(--egg)", [[sum(f.diedEggs), "died"], [sum(f.killedEggs), "removed"]],
        [sum(f.hatched), "hatched"]],
      ["Larvae", p.workerLarvae, p.droneLarvae, "var(--larva)",
        [[sum(f.diedLarvae), "died"], [sum(f.killedLarvae), "removed"]], [sum(f.pupated), "pupated"]],
      ["Pupae", p.workerPupae, p.dronePupae, "var(--pupa)", [[sum(f.diedPupae), "died"], [sum(f.killedPupae), "removed"]],
        [sum(f.emerged), "emerged"]],
      ["In-hive bees", p.workersInHive, p.dronesInHive, "var(--inhive)",
        [[sum(f.diedInHive), "died"], [f.agedOut[1], "drones too old"]], [f.toForagers, "became foragers"]],
      ["Foragers", p.foragers, 0, "var(--forager)",
        [[f.foragersDiedForaging, "died on trips"], [f.foragersDiedOther, "died of age or wear"]], null],
    ];
    const most = Math.max(...stages.map(([, w, d]) => w + d), 1);
    const s = day.stores;
    const bar = (value, top, colour, mark) => html`<div class="bar"><i style="width:${Math.min(value / top, 1) * 100}%;
      background:${colour}"></i>${mark !== undefined && html`<u style="left:${Math.min(mark / top, 1) * 100}%"></u>`}</div>`;
    return html`<h3>Bees on ${date(day.day)}, year ${year(day.day)}</h3>
      <div class="flow">
        <p class="arrow"><b>${number(sum(f.laid))}</b> eggs laid${f.laid[1] > 0 && html`, ${number(f.laid[1])} of them drone eggs`}</p>
        ${stages.map(([name, workers, drones, colour, losses, next]) => html`<div class="stage">
            <p class="row"><span><i class="dot" style="background:${colour}"></i><b>${name}</b></span>
              <span><b>${number(workers + drones)}</b>${drones > 0 && html` <small>${number(drones)} drones</small>`}</span></p>
            <div class="bar"><i style="width:${((workers + drones) / most) * 100}%;background:${colour}"></i></div>
            ${losses.some(([n]) => n > 0)
              ? html`<p class="loss">${losses.filter(([n]) => n > 0).map(([n, what], i) =>
                html`${i > 0 && " · "}−${number(n)} ${what}`)}</p>`
              : html`<p class="loss none">no losses</p>`}
          </div>
          ${next && html`<p class="arrow"><b>${number(next[0])}</b> ${next[1]}</p>`}`)}
      </div>
      <h3>Stores</h3>
      <div class="rows">
        <span>Honey</span>${bar(s.honey, s.maxHoney, "var(--nectar)", s.decentHoney)}<b>${number(s.honey, 1)} kg</b>
        <span>Pollen</span>${bar(s.pollen, Math.max(2 * s.idealPollen, s.pollen, 0.001), "var(--pollen)", s.idealPollen)}
          <b>${number(s.pollen, 2)} kg</b>
        <span>Nurse protein</span>${bar(s.protein, 1, "var(--larva)")}<b>${number(100 * s.protein)} %</b>
      </div>
      <p class="soft">Marks: decent honey store, ideal pollen store. Honey bar up to the largest store of
        ${number(s.maxHoney)} kg.</p>
      <h3>What limits the colony</h3>
      <ul class="limits">${day.limits.map((l) => html`<li class="${l.level}"><i></i><b>${l.name}</b> ${l.text}</li>`)}</ul>
      ${day.hasDetail && html`<h3>Workers by age</h3>${ageChart(day)}`}`;
  }

  patches(day) {
    if (!day) {
      return html`<p class="soft">Loading the day …</p>`;
    }
    if (!day.hasDetail) {
      return html`<p class="soft">The details of this day are no longer kept.</p>`;
    }
    const share = (left, most) => (most > 0 ? Math.min(left / most, 1) : 0);
    return html`<p class="soft">Nectar and pollen left at the end of the day, and the visits of the day. Click a patch
        for its details.</p>
      <table class="patches">
        <thead><tr><th>Patch</th><th>Nectar left</th><th>Pollen left</th><th class="number">Visits</th></tr></thead>
        <tbody>${day.patches.map((p, i) => html`<tr class="link" data-patch="${i}">
          <td><b>P${i}</b><small>${distanceText(p.dist)}</small></td>
          <td><div class="bar"><i style="width:${share(p.nectar, p.maxNectar) * 100}%;background:var(--nectar)"></i></div>
            <small>${number(p.nectar, 1)} of ${number(p.maxNectar, 1)} L</small></td>
          <td><div class="bar"><i style="width:${share(p.pollen, p.maxPollen) * 100}%;background:var(--pollen)"></i></div>
            <small>${number(p.pollen)} of ${number(p.maxPollen)} g</small></td>
          <td class="number">${number(p.nectarVisits + p.pollenVisits)}</td></tr>`)}
        </tbody>
      </table>`;
  }

  patch(record, screen, day) {
    const index = screen.selected.patch;
    const p = day?.patches[index];
    const to = timelineLength(record);
    const row = (name, value) => html`<tr><th>${name}</th><td>${value}</td></tr>`;
    const both = (name, nectar, pollen) => html`<tr><th>${name}</th><td>${nectar}</td><td>${pollen}</td></tr>`;
    return html`<h2>Patch P${index}</h2>
      ${p && html`<p class="soft">${distanceText(p.dist)} from the hive. Resources at the end of the day, trips and dances of
        the last foraging round.</p>
      <table class="facts both">
        <thead><tr><td></td><th>Nectar</th><th>Pollen</th></tr></thead>
        ${both("Left", `${number(p.nectar, 2)} L`, `${number(p.pollen)} g`)}
        ${both("At most", `${number(p.maxNectar, 2)} L`, `${number(p.maxPollen)} g`)}
        ${both("Visits", number(p.nectarVisits), number(p.pollenVisits))}
        ${both("Handling time", `${number(p.handlingNectar)} s`, `${number(p.handlingPollen)} s`)}
        ${both("Trip", `${number(p.tripNectar)} s`, `${number(p.tripPollen)} s`)}
        ${both("Energy per trip", `${number(p.costNectar, 2)} kJ`, `${number(p.costPollen, 2)} kJ`)}
        ${both("Death per trip", `${number(100 * p.mortalityNectar, 2)} %`, `${number(100 * p.mortalityPollen, 2)} %`)}
      </table>
      <table class="facts">
        ${row("Sugar in the nectar", `${number(p.concentration, 2)} mol/L`)}
        ${row("Chance to be found", `${number(100 * p.detection, 1)} %`)}
        ${row("Energy efficiency", number(p.efficiency, 2))}
        ${row("Dance circuits", number(p.dance))}
      </table>`}
      ${this.charts.place({ title: "Nectar left", unit: "L", to,
        lines: [{ name: "Nectar", digits: 2, colour: "var(--nectar)", values: record.patchSeries("nectar", index) }] })}
      ${this.charts.place({ title: "Pollen left", unit: "g", to,
        lines: [{ name: "Pollen", digits: 0, colour: "var(--pollen)", values: record.patchSeries("pollen", index) }] })}`;
  }
}

// ageChart draws the workers by age as bars, coloured by stage. Foragers are counted by age since they emerged.
function ageChart(day) {
  const { eggs, larvae, pupae, inHive, foragers } = day.cohorts;
  const brood = eggs.length + larvae.length + pupae.length;
  const lastAge = (list) => list.findLastIndex((n) => n > 0) + 1;
  const adultAges = Math.max(lastAge(inHive), lastAge(foragers), 1);
  const ages = brood + adultAges;
  const bars = []; // [age, count, colour], stacked where in-hive bees and foragers have the same age
  const add = (list, offset, colour) => list.forEach((n, i) => n > 0 && bars.push([offset + i, n, colour]));
  add(eggs, 0, "var(--egg)");
  add(larvae, eggs.length, "var(--larva)");
  add(pupae, eggs.length + larvae.length, "var(--pupa)");
  add(inHive, brood, "var(--inhive)");
  add(foragers, brood, "var(--forager)");
  const totals = new Map();
  for (const [age, n] of bars) {
    totals.set(age, (totals.get(age) ?? 0) + n);
  }
  const top = Math.max(...totals.values(), 1);
  const [width, height, bottom] = [360, 110, 18];
  const step = width / ages;
  const base = new Map();
  const rects = bars.map(([age, n, colour]) => {
    const below = base.get(age) ?? 0;
    base.set(age, below + n);
    const h = (n / top) * (height - bottom - 6);
    const y = height - bottom - (below / top) * (height - bottom - 6) - h;
    return html`<rect x="${age * step}" y="${y}" width="${Math.max(step - 0.5, 0.5)}" height="${h}" fill="${colour}"/>`;
  });
  const every = adultAges > 60 ? 20 : 10;
  const ticks = [];
  for (let a = every; a < adultAges - every / 3; a += every) {
    ticks.push([brood + a, `${a} d`]);
  }
  return html`<svg class="ages" viewBox="0 0 ${width} ${height}" role="img" aria-label="Workers by age">
      ${rects}
      <line class="grid" x1="0" x2="${width}" y1="${height - bottom}" y2="${height - bottom}"/>
      <text x="0" y="${height - 4}">egg</text>
      <text x="${brood * step}" y="${height - 4}">adult</text>
      ${ticks.map(([a, text]) => html`<text x="${a * step}" y="${height - 4}" text-anchor="middle">${text}</text>`)}
    </svg>
    <p class="soft">Workers by age in days, adults by the days since they emerged.</p>
    <p class="legend-row"><span><i class="dot" style="background:var(--egg)"></i>eggs</span>
      <span><i class="dot" style="background:var(--larva)"></i>larvae</span>
      <span><i class="dot" style="background:var(--pupa)"></i>pupae</span>
      <span><i class="dot" style="background:var(--inhive)"></i>in-hive</span>
      <span><i class="dot" style="background:var(--forager)"></i>foragers</span></p>`;
}

// chartTip returns the tooltip of a chart at a day: the date and the values.
export function chartTip(at) {
  const { chart, tick } = at;
  const index = tick - chart.from;
  return html`<b>${date(tick)}, year ${year(tick)}</b>${chart.lines.map(
    ({ name, values, digits }) => html`<span>${name} <em>${values[index] === undefined ? "–" : number(values[index], digits)}</em></span>`,
  )}`;
}

// patchTip returns the tooltip of a patch.
export function patchTip(day, index) {
  const p = day?.patches[index];
  if (!p) {
    return null;
  }
  return html`<b>Patch P${index}, ${distanceText(p.dist)}</b>
    <span>Nectar left <em>${number(p.nectar, 2)} of ${number(p.maxNectar, 2)} L</em></span>
    <span>Pollen left <em>${number(p.pollen)} of ${number(p.maxPollen)} g</em></span>
    <span>Visits <em>${number(p.nectarVisits)} nectar, ${number(p.pollenVisits)} pollen</em></span>
    <span>Dance circuits <em>${number(p.dance)}</em></span>`;
}

// hiveTip returns the tooltip of the hive.
export function hiveTip(day) {
  if (!day) {
    return null;
  }
  const p = day.population;
  return html`<b>Hive</b>
    <span>Adults <em>${number(p.totalAdults)}</em></span>
    <span>In-hive workers <em>${number(p.workersInHive)}</em></span>
    <span>Foragers <em>${number(p.foragers)}</em></span>
    <span>Drones <em>${number(p.dronesInHive)}</em></span>
    <span>Brood <em>${number(p.totalBrood)}</em></span>
    <span>Honey <em>${number(day.stores.honey, 2)} kg</em></span>
    <span>Pollen <em>${number(day.stores.pollen, 2)} kg</em></span>
    <span>Age of first foraging <em>${day.aff} days</em></span>`;
}
