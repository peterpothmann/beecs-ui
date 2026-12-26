// The timeline: the adult bees of the run over all days so far and the shown day.

import { html, daysPerYear, date, dayOfYear, year } from "./format.js";
import { linePath, timeLabels } from "./charts.js";

const margin = 8;
const axis = 18;

export const timelineKey = "Colony.Adults";

// timelineLength is the end of the time axis: the end of the year of the latest day.
export function timelineLength(record) {
  return Math.max(Math.ceil(Math.max(record.latest, 1) / daysPerYear), 1) * daysPerYear;
}

// drawTimeline draws the timeline in the SVG element svg with the day tick.
export function drawTimeline(svg, record, tick) {
  const width = svg.clientWidth || 600;
  const height = svg.clientHeight || 84;
  const floor = height - axis;
  const { latest } = record;
  const length = timelineLength(record);
  const toX = (t) => margin + (t * (width - 2 * margin)) / length;
  const bees = record.series(timelineKey);
  const top = bees.reduce((a, b) => Math.max(a, b), 1) * 1.05;
  const toY = (v) => floor - (v * (floor - 12)) / top;

  let free = 0;
  const labels = timeLabels(0, length).map(({ tick: t, text }) => {
    const x = toX(t);
    const room = x >= free && x < width - 24;
    if (room) {
      free = x + 44;
    }
    return html`<line class="axis" x1="${x}" x2="${x}" y1="${floor}" y2="${floor + 5}"/>
      ${room && html`<text x="${x + 3}" y="${height - 3}">${text}</text>`}`;
  });

  const path = linePath(bees, toX, toY, width);
  const y = bees[tick] ?? 0;
  svg.innerHTML = html`
    <rect class="ahead" x="${toX(latest)}" y="0" width="${Math.max(toX(length) - toX(latest), 0)}" height="${floor}"/>
    <line class="axis" x1="${margin}" x2="${width - margin}" y1="${floor}" y2="${floor}"/>
    ${labels}
    <path class="area" d="${path}L${toX(bees.length - 1)},${floor}L${toX(0)},${floor}Z"/>
    <path class="bees" d="${path}"/>
    <line class="now" x1="${toX(tick)}" x2="${toX(tick)}" y1="2" y2="${floor}"/>
    <circle class="now" cx="${toX(tick)}" cy="${toY(y)}" r="7"/>`.text;
  svg.setAttribute("aria-valuemin", 0);
  svg.setAttribute("aria-valuemax", latest);
  svg.setAttribute("aria-valuenow", tick);
  svg.setAttribute("aria-valuetext", `${date(tick)}, day ${dayOfYear(tick)} of year ${year(tick)}`);
}

// timelineTick returns the tick at clientX.
export function timelineTick(svg, record, clientX) {
  const box = svg.getBoundingClientRect();
  return Math.round(((clientX - box.left - margin) * timelineLength(record)) / (box.width - 2 * margin));
}
