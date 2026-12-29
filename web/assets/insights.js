// Extra recap cards, shared by report.html and report-story.html.
function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text != null) node.textContent = text;
  return node;
}

const num = (n) => new Intl.NumberFormat("en-US").format(n ?? 0);
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

function change(cur, prev) {
  if (!prev) return cur ? "new" : "—";
  const pct = Math.round((cur - prev) / prev * 100);
  return `${pct > 0 ? "+" : ""}${pct}%`;
}

export function fillHeader(recap) {
  const { user, year } = recap.meta;
  document.title = `GitHub Recap ${year} — ${user}`;
  document.querySelectorAll(".recap-year").forEach((n) => { n.textContent = year; });
}

export function renderInsights(recap, { story }) {
  const ins = recap.insights;
  if (!ins) return;
  const container = document.querySelector(story ? ".story-container" : ".grid");
  let index = container.querySelectorAll(story ? ".story-card" : ".card").length;

  const card = (title, rows, hero) => {
    if (!rows.length) return;
    index += 1;
    const n = String(index).padStart(2, "0");
    const section = el("section", story ? "story-card" : "card card-square");
    if (story) section.id = `card-${n}`;
    const head = el("div", story ? "story-header" : "");
    head.appendChild(el("h2", "", `${n} / ${title}`));
    const list = el("div", story ? "story-list insight" : "list");
    for (const [name, value] of rows) {
      const row = el("div", "row");
      row.append(el("div", "name", name), el("div", "meta", value));
      list.appendChild(row);
    }
    section.append(head);
    if (hero) {
      const box = el("div", story ? "story-stat-large hero" : "kpi");
      box.append(el("div", "value", hero[0]), el("div", "label", hero[1]));
      section.appendChild(box);
    }
    section.appendChild(list);
    if (story) section.appendChild(el("div", "story-badges"));
    container.appendChild(section);
  };

  const p = ins.personality;
  card("Your developer personality", [
    ["Time zone", p.time_zone],
    ["Weekend share", `${Math.round(p.weekend_share * 100)}%`],
  ], [p.name, p.reason]);

  card("Month by month", (ins.monthly || []).map((m, i) => [MONTHS[i], num(m.count)]));

  const ms = ins.milestones;
  card("Moments", [
    ["Active days", num(ms.active_days)],
    ["First contribution", ms.first_day || "—"],
    ["Latest contribution", ms.last_day || "—"],
    ...(ms.first_pr ? [["First PR of the year", `${ms.first_pr.repo}#${ms.first_pr.number}`]] : []),
    ["Releases published", num(ins.releases)],
    ["Discussions started", num(ins.discussions)],
    ["New repositories joined", num(ins.new_repos)],
  ]);

  card("Versus the same period last year", (ins.year_over_year || []).map((c) =>
    [c.label, `${num(c.previous)} → ${num(c.current)} (${change(c.current, c.previous)})`]));

  card("Organizations", (ins.organizations || []).map((o) => [o.name, `${num(o.count)} ${o.count === 1 ? "contribution" : "contributions"}`]));
  card("Who reviewed your PRs", (ins.collaborators || []).map((c) => [`@${c.name}`, `${num(c.count)} ${c.count === 1 ? "PR" : "PRs"}`]));
  card("Badges", (ins.badges || []).map((b) => [`${b.name} · ${b.tier}`, b.detail]));
}
