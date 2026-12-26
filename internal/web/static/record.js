// The days of the run that the page has received: one column per metric, so that charts can draw them.

export class Record {
  // answer is a RunAnswer.
  constructor(answer) {
    this.program = answer.program;
    this.seed = answer.seed;
    this.title = answer.title;
    this.explained = answer.explained;
    this.metrics = answer.metrics;
    this.columns = new Map(answer.metrics.map((m, i) => [m.key, i]));
    this.values = answer.metrics.map(() => []);
    this.nectar = []; // per day, the nectar left on each patch
    this.pollen = [];
    this.add(answer.days);
  }

  // add adds the days of a DaysAnswer.
  add(days) {
    for (const column of this.values) {
      column.length = Math.min(column.length, days.from);
    }
    this.nectar.length = this.pollen.length = Math.min(this.nectar.length, days.from);
    for (const row of days.rows) {
      row.forEach((value, j) => this.values[j].push(value));
    }
    this.nectar.push(...days.nectar);
    this.pollen.push(...days.pollen);
    this.finished = days.finished;
    this.error = days.error ?? "";
  }

  // have is the number of days.
  get have() {
    return this.values[0].length;
  }

  // latest is the most recent day.
  get latest() {
    return this.have - 1;
  }

  // series returns the values of a metric, one per day from day 0.
  series(key) {
    return this.values[this.columns.get(key)];
  }

  value(key, tick) {
    return this.series(key)[tick];
  }

  metric(key) {
    return this.metrics[this.columns.get(key)];
  }

  // patchSeries returns the nectar or pollen left on patch, one value per day.
  patchSeries(kind, patch) {
    return this[kind].map((day) => day[patch] ?? 0);
  }
}
