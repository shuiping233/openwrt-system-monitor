const FALLBACK_SERIES = [
  "#10b981",
  "#3b82f6",
  "#f59e0b",
  "#ef4444",
  "#8b5cf6",
  "#ec4899",
  "#06b6d4",
  "#f97316",
  "#84cc16",
  "#14b8a6",
  "#6366f1",
  "#f43f5e",
  "#0ea5e9",
  "#d946ef",
  "#22c55e",
  "#e11d48",
];

const FALLBACK_INK = {
  grid: "#334155",
  axis: "#64748b",
  title: "#94a3b8",
  tooltip: "rgba(30, 41, 59, 0.9)",
};

export interface ChartInk {
  grid: string;
  axis: string;
  title: string;
  tooltip: string;
}

let context: CanvasRenderingContext2D | null | undefined;

function canvasContext(): CanvasRenderingContext2D | null {
  if (context === undefined) context = document.createElement("canvas").getContext("2d");
  return context;
}

// canvas / zrender 都不认 oklch，靠一次赋值让浏览器把 CSS 变量解析成 rgb；
// 浏览器不支持时返回 fallback（与 theme.css 里的 --chart-* 同色）
function resolve(name: string, fallback: string): string {
  const raw = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const ctx = raw ? canvasContext() : null;
  if (!ctx) return fallback;
  ctx.fillStyle = "#000000";
  ctx.fillStyle = raw;
  return ctx.fillStyle === "#000000" ? fallback : ctx.fillStyle;
}

let seriesCache: string[] | null = null;

export function chartSeries(): string[] {
  if (!seriesCache) {
    seriesCache = FALLBACK_SERIES.map((fallback, index) =>
      resolve(`--chart-${index + 1}`, fallback),
    );
  }
  return seriesCache;
}

export interface ChartColors {
  cpu: string;
  temp: string;
  memory: string;
  netDown: string;
  netUp: string;
  storage: string;
  space: string;
  idle: string;
}

export function chartColors(): ChartColors {
  const series = chartSeries();
  return {
    cpu: series[1],
    temp: series[2],
    memory: series[4],
    netDown: series[0],
    netUp: series[7],
    storage: series[5],
    space: series[6],
    idle: resolve("--subtle-foreground", "#64748b"),
  };
}

let inkCache: ChartInk | null = null;

export function chartInk(): ChartInk {
  if (!inkCache) {
    inkCache = {
      grid: resolve("--border", FALLBACK_INK.grid),
      axis: resolve("--subtle-foreground", FALLBACK_INK.axis),
      title: resolve("--muted-foreground", FALLBACK_INK.title),
      tooltip: resolve("--chart-tooltip", FALLBACK_INK.tooltip),
    };
  }
  return inkCache;
}
