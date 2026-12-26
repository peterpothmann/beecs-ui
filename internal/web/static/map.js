// The map: the hive and the flower patches on a canvas. Positions are in metres from the hive, y upwards.

import { number } from "./format.js";
import { Pen } from "./pen.js";

const patchRadius = 15; // [px]
const hiveRadius = 13; // [px]
const font = '14px "Source Sans 3", sans-serif';
const boldFont = `600 ${font}`;

// distanceText writes a distance in metres, e.g. "500 m" or "1.5 km".
export function distanceText(metres) {
  return metres >= 1000 ? `${number(metres / 1000, metres % 1000 ? 1 : 0)} km` : `${number(metres)} m`;
}

// niceStep returns a round length (1, 2 or 5 times a power of ten) of at most target.
function niceStep(target) {
  const power = 10 ** Math.floor(Math.log10(target));
  return power * [5, 2, 1].find((f) => f * power <= target);
}

// LandMap draws the map and reports what the user does with it. handlers:
//   hover(target, event)  the pointer is over target
//   choose(target)        target was clicked
// A target is {patch: index}, {hive: true} or null.
export class LandMap {
  constructor(canvas, handlers) {
    this.canvas = canvas;
    this.pen = new Pen(canvas);
    this.ctx = this.pen.ctx;
    this.handlers = handlers;
    this.camera = null; // {x, y} in the centre of the canvas [m] and scale [px/m]
    this.day = null; // the DayAnswer that is drawn
    this.listen();
  }

  toX(x) {
    return (x - this.camera.x) * this.camera.scale + this.canvas.clientWidth / 2;
  }

  toY(y) {
    return (this.camera.y - y) * this.camera.scale + this.canvas.clientHeight / 2;
  }

  // point returns the place at the position [px].
  point([x, y]) {
    return {
      x: (x - this.canvas.clientWidth / 2) / this.camera.scale + this.camera.x,
      y: this.camera.y - (y - this.canvas.clientHeight / 2) / this.camera.scale,
    };
  }

  // fit shows the hive and all patches.
  fit() {
    const reach = Math.max(500, ...(this.day?.patches ?? []).map((p) => Math.hypot(p.x, p.y)));
    const { clientWidth: width, clientHeight: height } = this.canvas;
    // room for the legend at the left and the foraging box at the lower edge [px]
    const left = width > 800 ? 220 : 0;
    const bottom = Math.min(120, height / 4);
    const scale = Math.min((width - left - 80) / (2 * reach), (height - bottom - 80) / (2 * reach));
    this.camera = { x: -left / 2 / scale, y: -bottom / 2 / scale, scale };
    this.minScale = scale / 4;
    this.fitted = true;
  }

  // resize adapts the map to a new size of the canvas. It keeps the part the user has chosen.
  resize() {
    if (this.fitted) {
      this.fit();
    }
  }

  // zoom changes the scale by factor, the place at position stays where it is.
  zoom(factor, position = [this.canvas.clientWidth / 2, this.canvas.clientHeight / 2]) {
    if (!this.camera) {
      return;
    }
    const before = this.point(position);
    this.camera.scale = Math.max(this.minScale, Math.min(this.camera.scale * factor, 5));
    const after = this.point(position);
    this.camera.x += before.x - after.x;
    this.camera.y += before.y - after.y;
    this.fitted = false;
    this.redraw();
  }

  // plate writes text on a small plate centred at x, y.
  plate(text, x, y, colour = "var(--ink)") {
    const box = this.plateBox(text, x, y);
    this.ctx.globalAlpha = 0.9;
    this.ctx.fillStyle = this.pen.colour("var(--surface)");
    this.ctx.fillRect(box.x0, box.y0, box.x1 - box.x0, box.y1 - box.y0);
    this.ctx.globalAlpha = 1;
    this.ctx.textAlign = "center";
    this.ctx.textBaseline = "middle";
    this.ctx.fillStyle = this.pen.colour(colour);
    this.ctx.fillText(text, x, y);
  }

  plateBox(text, x, y) {
    this.ctx.font = boldFont;
    const half = this.ctx.measureText(text).width / 2 + 4;
    return { x0: x - half, x1: x + half, y0: y - 10, y1: y + 10 };
  }

  // drawRings draws circles around the hive at round distances.
  drawRings(reach) {
    const step = Math.max(niceStep(reach / 3), 100);
    this.ctx.font = font;
    for (let r = step; r <= reach * 1.25; r += step) {
      const radius = r * this.camera.scale;
      this.pen.ring(this.toX(0), this.toY(0), radius, 1, "var(--ink)", 0.15);
      const angle = -Math.PI * 0.75; // upper left, off the axes where patches often lie
      this.ctx.textAlign = "center";
      this.ctx.textBaseline = "middle";
      this.ctx.fillStyle = this.pen.colour("var(--soft)");
      this.ctx.fillText(distanceText(r), this.toX(0) + radius * Math.cos(angle), this.toY(0) + radius * Math.sin(angle));
    }
  }

  // drawFlows draws a line from the hive to each patch whose width shows the visits of the day, nectar and pollen side
  // by side. It returns the strongest lines for drawFlowLabels.
  drawFlows(patches) {
    const lines = patches
      .flatMap((p) => [
        { to: p, visits: p.nectarVisits, side: -1, colour: "var(--nectar)", kind: "nectar" },
        { to: p, visits: p.pollenVisits, side: 1, colour: "var(--pollen)", kind: "pollen" },
      ])
      .filter((l) => l.visits > 0)
      .sort((a, b) => a.visits - b.visits);
    const most = lines.at(-1)?.visits ?? 1;
    for (const { to, visits, side, colour } of lines) {
      const [x0, y0, x1, y1] = [this.toX(0), this.toY(0), this.toX(to.x), this.toY(to.y)];
      const length = Math.hypot(x1 - x0, y1 - y0) || 1;
      const width = 1.5 + (8 * visits) / most;
      const shift = side * (width / 2 + 1);
      const [dx, dy] = [(-(y1 - y0) / length) * shift, ((x1 - x0) / length) * shift];
      this.pen.line(x0 + dx, y0 + dy, x1 + dx, y1 + dy, width, colour, 0.45 + (0.5 * visits) / most);
    }
    return lines.slice(-4).reverse();
  }

  // drawFlowLabels writes the visits on the lines, each where it covers no other label.
  drawFlowLabels(lines, taken) {
    for (const { to, visits, colour, kind } of lines) {
      const text = `${number(visits)} ${kind}`;
      for (const part of [0.5, 0.65, 0.35, 0.75, 0.25]) {
        const x = this.toX(to.x * part);
        const y = this.toY(to.y * part);
        const box = this.plateBox(text, x, y);
        if (!taken.some((t) => t.x0 < box.x1 && box.x0 < t.x1 && t.y0 < box.y1 && box.y0 < t.y1)) {
          taken.push(box);
          this.plate(text, x, y, colour);
          break;
        }
      }
    }
  }

  // drawHalf fills the left (side -1) or right (side 1) half of a disc.
  drawHalf(x, y, radius, side, colour) {
    if (radius <= 0) {
      return;
    }
    const { ctx } = this;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.arc(x, y, radius, side < 0 ? Math.PI / 2 : -Math.PI / 2, side < 0 ? (3 * Math.PI) / 2 : Math.PI / 2);
    ctx.closePath();
    ctx.fillStyle = this.pen.colour(colour);
    ctx.fill();
  }

  // drawPatch draws a disc with the nectar left on the left half and the pollen left on the right half, by area.
  drawPatch(p, index, { marked, dimmed }) {
    const [x, y] = [this.toX(p.x), this.toY(p.y)];
    const share = (left, most) => (most > 0 ? Math.min(Math.max(left / most, 0), 1) : 0);
    this.ctx.globalAlpha = dimmed ? 0.35 : 1;
    this.pen.fillCircle(x, y, patchRadius, "var(--surface)");
    this.drawHalf(x, y, patchRadius * Math.sqrt(share(p.nectar, p.maxNectar)), -1, "var(--nectar)");
    this.drawHalf(x, y, patchRadius * Math.sqrt(share(p.pollen, p.maxPollen)), 1, "var(--pollen)");
    this.pen.line(x, y - patchRadius, x, y + patchRadius, 1, "var(--ink)", 0.4);
    this.ctx.globalAlpha = 1;
    this.pen.ring(x, y, patchRadius, marked ? 4 : 1.5, marked ? "var(--yellow)" : "var(--ink)", dimmed ? 0.35 : 0.8);
    this.ctx.font = boldFont;
    this.ctx.textAlign = "center";
    this.ctx.textBaseline = "top";
    this.ctx.fillStyle = this.pen.colour("var(--ink)");
    this.ctx.fillText(`P${index}`, x, y + patchRadius + 4);
    if (p.dance > 0) {
      const text = number(p.dance);
      this.ctx.font = boldFont;
      const w = this.ctx.measureText(text).width + 10;
      const [bx, by] = [x + patchRadius * 0.6, y - patchRadius - 14];
      this.ctx.fillStyle = this.pen.colour("var(--cuckoo)");
      this.ctx.beginPath();
      this.ctx.roundRect(bx, by, w, 19, 9);
      this.ctx.fill();
      this.ctx.fillStyle = "#ffffff";
      this.ctx.textAlign = "left";
      this.ctx.textBaseline = "middle";
      this.ctx.fillText(text, bx + 5, by + 10);
    }
    return { x0: x - patchRadius - 4, x1: x + patchRadius + 4, y0: y - patchRadius - 16, y1: y + patchRadius + 22 };
  }

  // drawHive draws the hive as a hexagon.
  drawHive(marked) {
    const { ctx } = this;
    const [x, y] = [this.toX(0), this.toY(0)];
    ctx.beginPath();
    for (let i = 0; i < 6; i++) {
      const angle = Math.PI / 6 + (i * Math.PI) / 3;
      ctx.lineTo(x + hiveRadius * Math.cos(angle), y + hiveRadius * Math.sin(angle));
    }
    ctx.closePath();
    ctx.fillStyle = this.pen.colour("var(--yellow)");
    ctx.fill();
    ctx.lineWidth = marked ? 4 : 2;
    ctx.strokeStyle = this.pen.colour(marked ? "var(--ink)" : "#16181d");
    ctx.stroke();
    return { x0: x - hiveRadius - 2, x1: x + hiveRadius + 2, y0: y - hiveRadius - 2, y1: y + hiveRadius + 2 };
  }

  drawScaleBar() {
    const metres = niceStep(120 / this.camera.scale);
    const right = this.canvas.clientWidth - 16;
    const left = right - metres * this.camera.scale;
    const y = this.canvas.clientHeight - 18;
    this.ctx.beginPath();
    this.ctx.moveTo(left, y - 5);
    this.ctx.lineTo(left, y);
    this.ctx.lineTo(right, y);
    this.ctx.lineTo(right, y - 5);
    this.ctx.lineWidth = 2;
    this.ctx.strokeStyle = this.pen.colour("var(--ink)");
    this.ctx.stroke();
    this.ctx.font = font;
    this.ctx.textAlign = "right";
    this.ctx.textBaseline = "alphabetic";
    this.ctx.fillStyle = this.pen.colour("var(--ink)");
    this.ctx.fillText(distanceText(metres), right, y - 9);
  }

  // draw shows day, a DayAnswer, or a message if it is null. focus is the hovered or selected target.
  draw(day, focus, message) {
    if (this.canvas.clientWidth === 0 || this.canvas.clientHeight === 0) {
      return;
    }
    this.day = day ?? this.day;
    this.focus = focus;
    this.message = message;
    if (!this.camera || this.fitted) {
      this.fit();
    }
    this.pen.start("var(--ground)");
    const patches = this.day?.patches ?? [];
    const reach = Math.max(500, ...patches.map((p) => p.dist));
    this.drawRings(reach);
    const marked = focus?.patch;
    const lines = this.drawFlows(marked === undefined ? patches : [patches[marked]].filter(Boolean));
    const taken = [this.drawHive(focus?.hive)];
    patches.forEach((p, i) => {
      taken.push(this.drawPatch(p, i, { marked: i === marked, dimmed: marked !== undefined && i !== marked }));
    });
    this.drawFlowLabels(lines, taken);
    this.drawScaleBar();
    if (message) {
      this.plate(message, this.canvas.clientWidth / 2, 28);
    }
  }

  redraw() {
    this.draw(this.day, this.focus, this.message);
  }

  // find returns the target at the position: a patch, the hive, or null.
  find([x, y]) {
    if (!this.day || !this.camera) {
      return null;
    }
    const index = this.day.patches.findIndex(
      (p) => Math.hypot(this.toX(p.x) - x, this.toY(p.y) - y) <= patchRadius + 3,
    );
    if (index >= 0) {
      return { patch: index };
    }
    return Math.hypot(this.toX(0) - x, this.toY(0) - y) <= hiveRadius + 3 ? { hive: true } : null;
  }

  listen() {
    const { canvas, handlers } = this;
    const pointers = new Map(); // pressed pointers -> position
    let moved = 0; // way since the first one was pressed [px]
    let spread = 0; // distance between two fingers [px]
    const position = (event) => {
      const box = canvas.getBoundingClientRect();
      return [event.clientX - box.left, event.clientY - box.top];
    };
    const release = (event) => {
      pointers.delete(event.pointerId);
      spread = 0;
    };
    canvas.addEventListener("pointerdown", (event) => {
      if (this.camera && event.button === 0) {
        canvas.setPointerCapture(event.pointerId);
        pointers.set(event.pointerId, position(event));
        if (pointers.size === 1) {
          moved = 0;
        }
      }
    });
    canvas.addEventListener("pointermove", (event) => {
      if (!this.camera) {
        return;
      }
      const at = position(event);
      const before = pointers.get(event.pointerId);
      if (!before) {
        const target = this.find(at);
        canvas.classList.toggle("target", target !== null);
        handlers.hover(target, event);
        return;
      }
      pointers.set(event.pointerId, at);
      if (pointers.size > 1) {
        const [a, b] = [...pointers.values()];
        const distance = Math.hypot(a[0] - b[0], a[1] - b[1]);
        if (spread) {
          this.zoom(distance / spread, [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2]);
        }
        spread = distance;
        moved = Infinity;
        return;
      }
      moved += Math.hypot(at[0] - before[0], at[1] - before[1]);
      if (moved > 5) {
        this.camera.x -= (at[0] - before[0]) / this.camera.scale;
        this.camera.y += (at[1] - before[1]) / this.camera.scale;
        this.fitted = false;
        handlers.hover(null, event); // draws the map
      }
    });
    canvas.addEventListener("pointerup", (event) => {
      const clicked = pointers.has(event.pointerId) && moved <= 5;
      release(event);
      if (clicked) {
        handlers.choose(this.find(position(event)));
      }
    });
    canvas.addEventListener("pointercancel", release);
    canvas.addEventListener("pointerleave", (event) => {
      if (this.camera) {
        handlers.hover(null, event);
      }
    });
    canvas.addEventListener(
      "wheel",
      (event) => {
        event.preventDefault();
        this.zoom(Math.exp(-event.deltaY / 500), position(event));
      },
      { passive: false },
    );
  }
}
