// Behaviour for server-rendered pages. Everything is wired with htmx.onLoad or event delegation, so it also works on
// content htmx swaps in. Component behaviour (menus, dialogs, toasts) comes from shadcn-templ's bundle, not here.
(() => {
  "use strict";

  // Theme: the inline head script applied the stored choice before paint; this switches and stores it.
  document.addEventListener("click", (e) => {
    if (!e.target.closest("[data-theme-toggle]")) return;
    const dark = document.documentElement.classList.toggle("dark");
    try { localStorage.setItem("theme", dark ? "dark" : "light"); } catch {}
    redrawCharts();
  });

  // Copy buttons: <button data-copy="text">.
  document.addEventListener("click", async (e) => {
    const button = e.target.closest("[data-copy]");
    if (!button) return;
    await navigator.clipboard.writeText(button.dataset.copy);
    button.dataset.copied = "";
    setTimeout(() => delete button.dataset.copied, 1500);
  });

  // Charts: <div data-chart> holding a <script type="application/json"> ECharts option (ui.Chart). Colours and
  // fonts come from the design tokens, converted to rgb because ECharts cannot parse oklch().
  const charts = new Map();

  function tokenColor(name) {
    const probe = document.createElement("canvas").getContext("2d");
    probe.fillStyle = getComputedStyle(document.documentElement).getPropertyValue(name).trim() || "#888";
    probe.fillRect(0, 0, 1, 1);
    const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data;
    return `rgba(${r}, ${g}, ${b}, ${(a / 255).toFixed(3)})`;
  }

  function theme() {
    const text = tokenColor("--muted-foreground");
    const line = tokenColor("--border");
    const axis = { axisLine: { lineStyle: { color: line } }, axisTick: { lineStyle: { color: line } }, axisLabel: { color: text }, splitLine: { lineStyle: { color: line } } };
    return {
      color: [1, 2, 3, 4, 5].map((i) => tokenColor(`--chart-${i}`)),
      backgroundColor: "transparent",
      textStyle: { color: text, fontFamily: getComputedStyle(document.body).fontFamily },
      legend: { textStyle: { color: text } },
      tooltip: { backgroundColor: tokenColor("--popover"), borderColor: line, textStyle: { color: tokenColor("--popover-foreground") } },
      categoryAxis: axis,
      valueAxis: axis,
      timeAxis: axis,
    };
  }

  function initChart(el) {
    if (charts.has(el) || typeof echarts === "undefined") return;
    const option = JSON.parse(el.querySelector('script[type="application/json"]').textContent);
    echarts.registerTheme("app", theme());
    const chart = echarts.init(el, "app", { renderer: "svg" });
    chart.setOption(option);
    charts.set(el, { chart, option });
  }

  function redrawCharts() {
    echarts.registerTheme("app", theme());
    for (const [el, entry] of [...charts]) {
      entry.chart.dispose();
      entry.chart = echarts.init(el, "app", { renderer: "svg" });
      entry.chart.setOption(entry.option);
    }
  }

  function pruneCharts() {
    for (const [el, { chart }] of charts) {
      if (!el.isConnected) {
        chart.dispose();
        charts.delete(el);
      }
    }
  }

  function initCharts(root) {
    pruneCharts();
    if (root.matches?.("[data-chart]")) initChart(root);
    root.querySelectorAll?.("[data-chart]").forEach(initChart);
  }

  // htmx may have processed the page before this deferred script ran, so set up the page once directly; onLoad
  // covers content swapped in later. initChart skips charts that already exist.
  initCharts(document.body);
  htmx.onLoad(initCharts);

  window.addEventListener("resize", () => charts.forEach(({ chart }) => chart.resize()));
  window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", (e) => {
    let stored = null;
    try { stored = localStorage.getItem("theme"); } catch {}
    if (stored) return;
    document.documentElement.classList.toggle("dark", e.matches);
    redrawCharts();
  });
})();
