// The picture of "How beecs works": the flower patches above the ground and the hive below it as a cross-section with
// its stages, stores and the losses of the day. It shows a step of a day and animates what the step changes.

import { number } from "../format.js";

export const stages = [
  { key: "eggs", name: "Eggs", colour: "var(--egg)" },
  { key: "larvae", name: "Larvae", colour: "var(--larva)" },
  { key: "pupae", name: "Pupae", colour: "var(--pupa)" },
  { key: "inHive", name: "In-hive bees", colour: "var(--inhive)" },
  { key: "foragers", name: "Foragers", colour: "var(--forager)" },
];

const font = (size, weight = 400) => `${weight} ${size}px "Source Sans 3", sans-serif`;
const title = (size) => `600 ${size}px "Oswald", "Arial Narrow", sans-serif`;

// ease goes smoothly from 0 to 1 while t goes from a to b.
export function ease(t, a = 0, b = 1) {
  const x = Math.min(Math.max((t - a) / (b - a), 0), 1);
  return x * x * (3 - 2 * x);
}

const mix = (a, b, t) => a + (b - a) * t;

// hash returns a number from 0 to 1 that depends only on i, for places that look random but stay the same.
const hash = (i) => {
  const x = Math.sin(i * 127.1 + 311.7) * 43758.5453;
  return x - Math.floor(x);
};

export class Scene {
  constructor(pen) {
    this.pen = pen;
    this.ctx = pen.ctx;
  }

  // layout places the parts of the picture in a canvas of width w and height h [px].
  layout(w, h) {
    const ground = Math.round(Math.max(h * 0.27, 130));
    const inside = { x: 14, y: ground + 26, w: w - 28, h: h - ground - 40 };
    const gap = 10;
    const boxW = (inside.w - 24 - 4 * gap) / 5;
    const rowH = Math.max(inside.h * 0.56, 120);
    const boxes = {};
    stages.forEach((s, i) => {
      boxes[s.key] = { x: inside.x + 12 + i * (boxW + gap), y: inside.y + 30, w: boxW, h: rowH };
    });
    const storeTop = inside.y + 30 + rowH + 12;
    const storeH = inside.y + inside.h - 10 - storeTop;
    const storeW = (inside.w - 24 - 4 * gap) / 5;
    ["honey", "pollen", "protein", "aff", "losses"].forEach((key, i) => {
      boxes[key] = { x: inside.x + 12 + i * (storeW + gap), y: storeTop, w: storeW, h: storeH };
    });
    const hive = { x: 26, y: ground - 66, w: 104, h: 66 };
    boxes.hive = hive;
    boxes.waiting = { x: boxes.inHive.x + 8, y: boxes.inHive.y + boxes.inHive.h - 34, w: boxes.inHive.w - 16, h: 26 };
    boxes.queen = { x: boxes.eggs.x + boxes.eggs.w - 46, y: boxes.eggs.y + 4, w: 40, h: 30 };
    boxes.sun = { x: w - 150, y: 14, w: 136, h: 70 };
    this.place = { w, h, ground, inside, boxes, entrance: { x: hive.x + hive.w / 2, y: ground - 10 } };
  }

  // patchX returns the place of a flower patch at distance dist [m] on the ground.
  patchX(dist, farthest) {
    const { w } = this.place;
    return 210 + (dist / Math.max(farthest, 1)) * (w - 300);
  }

  centre(part) {
    const box = this.place.boxes[part];
    return { x: box.x + box.w / 2, y: box.y + box.h / 2 };
  }

  // anchor returns the place where bees or food of a flow start or end.
  anchor(part) {
    if (part.startsWith("patch")) {
      return this.patchPlaces[Number(part.slice(5))] ?? this.place.entrance;
    }
    if (part === "dead" || part === "removed") {
      const box = this.place.boxes.losses;
      return { x: box.x + box.w / 2, y: box.y + (part === "dead" ? box.h * 0.4 : box.h * 0.75) };
    }
    return this.centre(part);
  }

  text(text, x, y, { size = 14, weight = 400, align = "left", colour = "var(--ink)", alpha = 1, face } = {}) {
    const { ctx } = this;
    ctx.globalAlpha = alpha;
    ctx.font = face ?? font(size, weight);
    ctx.textAlign = align;
    ctx.textBaseline = "alphabetic";
    ctx.fillStyle = this.pen.colour(colour);
    ctx.fillText(text, x, y);
    ctx.globalAlpha = 1;
  }

  plate(text, x, y, colour) {
    const { ctx } = this;
    ctx.font = font(14, 600);
    const width = ctx.measureText(text).width + 12;
    ctx.fillStyle = this.pen.colour("var(--surface)");
    ctx.globalAlpha = 0.92;
    ctx.beginPath();
    ctx.roundRect(x - width / 2, y - 11, width, 22, 11);
    ctx.fill();
    ctx.globalAlpha = 1;
    ctx.lineWidth = 2;
    ctx.strokeStyle = this.pen.colour(colour);
    ctx.stroke();
    this.text(text, x, y + 5, { size: 14, weight: 600, align: "center" });
  }

  box({ x, y, w, h }, { focus, dim, fill = "var(--surface)" }) {
    const { ctx } = this;
    ctx.globalAlpha = dim ? 0.45 : 1;
    ctx.fillStyle = this.pen.colour(fill);
    ctx.beginPath();
    ctx.roundRect(x, y, w, h, 8);
    ctx.fill();
    ctx.globalAlpha = 1;
    ctx.lineWidth = focus ? 3 : 1;
    ctx.strokeStyle = this.pen.colour(focus ? "var(--yellow)" : "var(--rule)");
    ctx.stroke();
  }

  bee(x, y, size, colour, alpha = 1) {
    const { ctx } = this;
    ctx.globalAlpha = alpha;
    ctx.fillStyle = this.pen.colour("var(--wing)");
    for (const side of [-1, 1]) {
      ctx.beginPath();
      ctx.ellipse(x + side * size * 0.35, y - size * 0.72, size * 0.6, size * 0.32, side * -0.7, 0, 2 * Math.PI);
      ctx.fill();
    }
    ctx.beginPath();
    ctx.ellipse(x, y, size, size * 0.66, 0, 0, 2 * Math.PI);
    ctx.fillStyle = this.pen.colour(colour);
    ctx.fill();
    ctx.beginPath();
    ctx.arc(x + size * 0.98, y - size * 0.05, size * 0.36, 0, 2 * Math.PI);
    ctx.fillStyle = this.pen.colour("var(--head)");
    ctx.fill();
    ctx.fillStyle = "#22262e";
    ctx.beginPath();
    for (const stripe of [-0.5, 0.08]) {
      ctx.rect(x + stripe * size, y - size * 0.58, size * 0.2, size * 1.16);
    }
    ctx.fill();
    ctx.globalAlpha = 1;
  }

  hex(x, y, r) {
    const { ctx } = this;
    ctx.beginPath();
    for (let i = 0; i < 6; i++) {
      const angle = Math.PI / 6 + (i * Math.PI) / 3;
      ctx.lineTo(x + r * Math.cos(angle), y + r * Math.sin(angle));
    }
    ctx.closePath();
  }

  // comb draws cells in the area, the first filled ones with the brood of the stage.
  comb(area, key, filled, dim) {
    const { ctx } = this;
    const r = 8;
    const dx = r * Math.sqrt(3);
    const dy = r * 1.5;
    const cols = Math.max(Math.floor((area.w - dx / 2) / dx), 1);
    const rows = Math.max(Math.floor((area.h - r / 2) / dy), 1);
    const cells = cols * rows;
    const full = Math.round(cells * filled);
    ctx.globalAlpha = dim ? 0.45 : 1;
    for (let i = 0; i < cells; i++) {
      const row = Math.floor(i / cols);
      const col = i % cols;
      const x = area.x + dx / 2 + col * dx + (row % 2 ? dx / 2 : 0);
      const y = area.y + r + row * dy;
      if (x > area.x + area.w - dx / 2 + 1) {
        continue;
      }
      this.hex(x, y, r - 0.8);
      ctx.fillStyle = this.pen.colour(i < full && key === "pupae" ? "var(--wax)" : "var(--chamber)");
      ctx.fill();
      ctx.lineWidth = 1;
      ctx.strokeStyle = this.pen.colour("var(--wax)");
      ctx.stroke();
      if (i >= full) {
        continue;
      }
      ctx.fillStyle = "#fbf7ef";
      ctx.beginPath();
      if (key === "eggs") {
        ctx.ellipse(x, y, 1.6, 3.6, 0.3, 0, 2 * Math.PI);
        ctx.fill();
      } else if (key === "larvae") {
        ctx.lineWidth = 2.6;
        ctx.strokeStyle = "#fbf7ef";
        ctx.arc(x, y, 3.4, 0.6, 2 * Math.PI - 0.3);
        ctx.stroke();
      } else {
        ctx.fillStyle = this.pen.colour("var(--pupa)");
        ctx.arc(x, y, 2.6, 0, 2 * Math.PI);
        ctx.fill();
      }
    }
    ctx.globalAlpha = 1;
  }

  // swarm draws bees in the area, as many as filled is of the most that fit.
  swarm(area, colour, filled, dim) {
    const size = 6;
    const cols = Math.max(Math.floor(area.w / 22), 1);
    const rows = Math.max(Math.floor(area.h / 20), 1);
    const shown = Math.round(cols * rows * filled);
    for (let i = 0; i < shown; i++) {
      const x = area.x + 11 + (i % cols) * 22 + (hash(i) - 0.5) * 6;
      const y = area.y + 12 + Math.floor(i / cols) * 20 + (hash(i + 99) - 0.5) * 5;
      this.bee(x, y, size, colour, dim ? 0.4 : 1);
    }
  }

  // stage draws the box of a stage with its bees.
  stage(stage, count, scale, look) {
    const box = this.place.boxes[stage.key];
    this.box(box, look);
    const alpha = look.dim ? 0.5 : 1;
    this.text(stage.name, box.x + 10, box.y + 20, { size: 15, weight: 600, alpha });
    const total = count[0] + count[1];
    this.text(number(total), box.x + 10, box.y + 48, { face: title(24), alpha });
    if (count[1] > 0) {
      this.text(`${number(count[1])} drones`, box.x + 10, box.y + 66, { size: 13, colour: "var(--soft)", alpha });
    }
    const area = { x: box.x + 8, y: box.y + 74, w: box.w - 16, h: box.h - 82 };
    const filled = Math.min(total / Math.max(scale, 1), 1);
    if (stage.key === "inHive" || stage.key === "foragers") {
      this.swarm(area, stage.colour, filled, look.dim);
    } else {
      this.comb(area, stage.key, filled, look.dim);
    }
  }

  jar(box, share, colour, label, value, look) {
    this.box(box, look);
    const alpha = look.dim ? 0.5 : 1;
    this.text(label, box.x + 10, box.y + 20, { size: 15, weight: 600, alpha });
    this.text(value, box.x + 10, box.y + 46, { face: title(22), alpha });
    const { ctx } = this;
    const jar = { x: box.x + box.w - 42, y: box.y + 10, w: 30, h: box.h - 20 };
    ctx.globalAlpha = alpha;
    ctx.fillStyle = this.pen.colour("var(--tint)");
    ctx.beginPath();
    ctx.roundRect(jar.x, jar.y, jar.w, jar.h, 6);
    ctx.fill();
    const h = jar.h * Math.min(Math.max(share, 0), 1);
    ctx.fillStyle = this.pen.colour(colour);
    ctx.beginPath();
    ctx.roundRect(jar.x, jar.y + jar.h - h, jar.w, h, 6);
    ctx.fill();
    ctx.globalAlpha = 1;
  }

  // patches draws the flower patches with the nectar (left) and pollen (right) they hold.
  drawPatches(patches, shares, look, labels) {
    const farthest = Math.max(...patches.map((p) => p.dist), 1);
    const { ground } = this.place;
    this.patchPlaces = patches.map((p) => ({ x: this.patchX(p.dist, farthest), y: ground - 34 }));
    patches.forEach((p, i) => {
      const { x } = this.patchPlaces[i];
      const alpha = look.dim ? 0.5 : 1;
      this.pen.fillCircle(x, ground, 30, "var(--stem)", 0.5 * alpha);
      for (let f = 0; f < 5; f++) {
        const fx = x - 22 + f * 11;
        const fy = ground - 6 - hash(f + i * 7) * 12;
        this.pen.line(fx, ground, fx, fy, 1.5, "var(--stem)", alpha);
        this.pen.fillCircle(fx, fy, 4, "var(--flower)", alpha);
      }
      const y = ground - 40;
      const [nectar, pollen] = shares[i];
      this.pen.fillCircle(x, y, 15, "var(--surface)", alpha);
      this.half(x, y, 15 * Math.sqrt(nectar), -1, "var(--nectar)");
      this.half(x, y, 15 * Math.sqrt(pollen), 1, "var(--pollen)");
      this.pen.ring(x, y, 15, look.focus ? 3 : 1.5, look.focus ? "var(--yellow)" : "var(--ink)", 0.8);
      this.text(`P${i} · ${p.dist >= 1000 ? `${number(p.dist / 1000, 1)} km` : `${number(p.dist)} m`}`, x, ground + 22,
        { size: 13, weight: 600, align: "center", alpha });
      if (labels?.[i]) {
        this.text(labels[i], x, y - 24, { size: 13, align: "center", colour: "var(--soft)" });
      }
    });
  }

  half(x, y, radius, side, colour) {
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

  sun(hours, share, look) {
    const box = this.place.boxes.sun;
    const x = box.x + 28;
    const y = box.y + 26;
    const alpha = look.dim ? 0.5 : 1;
    for (let i = 0; i < 8; i++) {
      const a = (i * Math.PI) / 4;
      this.pen.line(x + 20 * Math.cos(a), y + 20 * Math.sin(a), x + 27 * Math.cos(a), y + 27 * Math.sin(a), 2,
        "var(--yellow)", alpha);
    }
    this.pen.fillCircle(x, y, 15, "var(--yellow)", alpha);
    if (look.focus) {
      this.pen.ring(x, y, 31, 3, "var(--yellow)");
    }
    this.text(`${number(hours * share, 1)} h`, x + 40, y + 2, { face: title(20), alpha });
    this.text("flight weather", x + 40, y + 20, { size: 13, colour: "var(--soft)", alpha });
  }

  hive(look, dances) {
    const { x, y, w, h } = this.place.boxes.hive;
    const { ctx } = this;
    ctx.fillStyle = this.pen.colour("var(--wood)");
    ctx.beginPath();
    ctx.roundRect(x, y + 10, w, h - 10, 4);
    ctx.fill();
    ctx.beginPath();
    ctx.moveTo(x - 8, y + 12);
    ctx.lineTo(x + w / 2, y - 6);
    ctx.lineTo(x + w + 8, y + 12);
    ctx.closePath();
    ctx.fillStyle = this.pen.colour("var(--head)");
    ctx.fill();
    ctx.fillStyle = "#16181d";
    ctx.fillRect(x + w / 2 - 16, y + h - 14, 32, 6);
    if (look.focus) {
      ctx.lineWidth = 3;
      ctx.strokeStyle = this.pen.colour("var(--yellow)");
      ctx.strokeRect(x - 4, y - 8, w + 8, h + 10);
    }
    this.text("Hive", x + w / 2, y + 36, { size: 14, weight: 600, align: "center", colour: "#ffffff" });
    if (dances) {
      this.text(dances, x + w + 14, y + 30, { size: 14, weight: 600, colour: "var(--cuckoo)" });
    }
  }

  // curve returns the point at t on a bent line from a to b.
  curve(a, b, t, bend = 0.25) {
    const mx = (a.x + b.x) / 2 - (b.y - a.y) * bend;
    const my = (a.y + b.y) / 2 + (b.x - a.x) * bend;
    const u = 1 - t;
    return { x: u * u * a.x + 2 * u * t * mx + t * t * b.x, y: u * u * a.y + 2 * u * t * my + t * t * b.y };
  }

  // flow draws a line from a part to another with moving dots and a label: n bees or food on their way.
  flow({ from, to, n, label, colour }, progress) {
    if (n <= 0) {
      return;
    }
    const a = this.anchor(from);
    const b = this.anchor(to);
    const { ctx } = this;
    ctx.beginPath();
    for (let i = 0; i <= 24; i++) {
      const p = this.curve(a, b, i / 24);
      ctx.lineTo(p.x, p.y);
    }
    ctx.globalAlpha = 0.5;
    ctx.lineWidth = 3;
    ctx.setLineDash([6, 5]);
    ctx.strokeStyle = this.pen.colour(colour);
    ctx.stroke();
    ctx.setLineDash([]);
    ctx.globalAlpha = 1;
    const dots = Math.min(14, Math.max(2, Math.round(Math.log2(n + 1) * 1.4)));
    for (let i = 0; i < dots; i++) {
      const t = ease(progress, 0.08 + (i * 0.5) / dots, 0.45 + (i * 0.5) / dots);
      if (t > 0 && t < 1) {
        const p = this.curve(a, b, t);
        this.pen.fillCircle(p.x, p.y, 5, colour);
        this.pen.ring(p.x, p.y, 5, 1.5, "var(--surface)");
      }
    }
    const mid = this.curve(a, b, 0.5);
    this.plate(label, mid.x, mid.y, colour);
  }

  // trips draws foragers that fly between the hive and the patches with visits, the more visits, the more bees.
  trips(patches, progress, way = "both") {
    const most = Math.max(...patches.map((p) => p.nectarVisits + p.pollenVisits), 1);
    const start = this.place.entrance;
    patches.forEach((p, i) => {
      const visits = p.nectarVisits + p.pollenVisits;
      if (visits === 0) {
        return;
      }
      const end = this.patchPlaces[i];
      const bees = Math.max(1, Math.round((4 * visits) / most));
      for (let b = 0; b < bees; b++) {
        let t = (progress * 2 + b / bees + i * 0.13) % 1;
        let back = false;
        if (way === "both") {
          back = t > 0.5;
          t = back ? 2 - 2 * t : 2 * t;
        }
        const at = this.curve(start, end, t, -0.18);
        const nectar = p.nectarVisits / visits > hash(b + i * 5);
        this.bee(at.x, at.y, 6, "var(--forager)");
        if (back) {
          this.pen.fillCircle(at.x - 4, at.y + 6, 3, nectar ? "var(--nectar)" : "var(--pollen)");
        }
      }
    });
  }

  // draw draws the picture. show: {day, step, look(part) -> {focus, dim}, counts, scale, honeyTop, pollenTop,
  // protein, losses, patches, shares, flows, trips, dances, labels, hours, sunShare, progress}
  draw(show) {
    if (!this.pen.start("var(--surface)")) {
      return;
    }
    const { clientWidth: w, clientHeight: h } = this.pen.canvas;
    this.layout(w, h);
    const { ground, inside, boxes } = this.place;
    const { ctx } = this;
    ctx.fillStyle = this.pen.colour("var(--sky)");
    ctx.fillRect(0, 0, w, ground);
    ctx.fillStyle = this.pen.colour("var(--soil)");
    ctx.fillRect(0, ground, w, h - ground);
    ctx.fillStyle = this.pen.colour("var(--stem)");
    ctx.fillRect(0, ground - 3, w, 6);
    this.text(show.dayText, 16, 28, { face: title(20) });

    this.sun(show.hours, show.sunShare, show.look("sun"));
    this.drawPatches(show.patches, show.shares, show.look("patches"), show.labels);
    this.hive(show.look("hive"), show.dances);

    ctx.fillStyle = this.pen.colour("var(--chamber)");
    ctx.beginPath();
    ctx.roundRect(inside.x, inside.y, inside.w, inside.h, 16);
    ctx.fill();
    this.text("Inside the hive", inside.x + 14, inside.y + 21, { face: title(16), colour: "var(--soft)" });
    ctx.fillStyle = this.pen.colour("var(--chamber)");
    ctx.fillRect(boxes.hive.x + boxes.hive.w / 2 - 9, ground - 4, 18, inside.y - ground + 8);

    const { counts } = show;
    for (const stage of stages) {
      this.stage(stage, counts[stage.key], show.scale, show.look(stage.key));
    }
    const queen = boxes.queen;
    this.bee(queen.x + 16, queen.y + 16, 10, "var(--queen)", show.look("queen").dim ? 0.5 : 1);
    this.text("queen", queen.x + 18, queen.y + 40, { size: 12, align: "center", colour: "var(--soft)" });
    if (counts.waiting > 0 || show.look("waiting").focus) {
      const box = boxes.waiting;
      this.box(box, show.look("waiting"));
      this.text(`${number(counts.waiting)} emerged, waiting`, box.x + 8, box.y + 18, { size: 13 });
    }

    this.jar(boxes.honey, counts.honey / show.honeyTop, "var(--nectar)", "Honey", `${number(counts.honey, 2)} kg`,
      show.look("honey"));
    this.jar(boxes.pollen, counts.pollen / show.pollenTop, "var(--pollen)", "Pollen", `${number(counts.pollen, 2)} kg`,
      show.look("pollen"));
    this.jar(boxes.protein, show.protein, "var(--larva)", "Nurse protein", `${number(100 * show.protein)} %`,
      show.look("protein"));
    const aff = boxes.aff;
    this.box(aff, show.look("aff"));
    this.text("Age of first foraging", aff.x + 10, aff.y + 20, { size: 15, weight: 600 });
    this.text(`${number(counts.aff)} days`, aff.x + 10, aff.y + 48, { face: title(22) });
    const losses = boxes.losses;
    this.box(losses, show.look("losses"));
    this.text("Losses today", losses.x + 10, losses.y + 20, { size: 15, weight: 600 });
    this.text(`${number(show.losses.dead)} died`, losses.x + 10, losses.y + 46, { face: title(18) });
    this.text(`${number(show.losses.removed)} brood removed`, losses.x + 10, losses.y + 68,
      { size: 14, colour: "var(--soft)" });

    if (show.trips) {
      this.trips(show.patches, show.progress, show.trips);
    }
    for (const f of show.flows) {
      this.flow(f, show.progress);
    }
  }
}
