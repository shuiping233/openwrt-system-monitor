import type { EChartsOption } from "echarts";
import type { LineSeriesOption } from "echarts/charts";
import type { TimeSeriesPoint } from "../../composables/useMetricsRingBuffer";
import { chartInk } from "../../config/chart-theme";
import { formatIOBytes, formatMetric } from "../../utils/convert";

interface TooltipItem {
  seriesName: string;
  color?: string;
  value: TimeSeriesPoint;
}

export interface SeriesConfig {
  name: string;
  color: string;
  data: TimeSeriesPoint[];
  area?: boolean;
}

function formatTimestamp(ts: number): string {
  return new Date(ts).toLocaleTimeString();
}

export function buildSingleSeriesOption(params: {
  title: string;
  color: string;
  unit: string;
  data: TimeSeriesPoint[];
  min?: number;
  max?: number;
  isIO?: boolean;
}): EChartsOption {
  const ink = chartInk();
  return {
    animation: false,
    backgroundColor: "transparent",
    color: [params.color],
    tooltip: {
      trigger: "axis",
      axisPointer: { animation: false },
      backgroundColor: ink.tooltip,
      textStyle: { color: "#fff" },
      formatter: (raw) => {
        const items = raw as unknown as TooltipItem[];
        const first = items[0];
        if (!first) return "";
        const formatted = params.isIO
          ? formatIOBytes(first.value[1])
          : formatMetric(first.value[1], params.unit);
        return `${first.seriesName}<br/>${formatTimestamp(first.value[0])}<br/>${formatted}`;
      },
    },
    grid: { left: 48, right: 20, bottom: 30, top: 56, containLabel: false },
    title: { text: params.title, textStyle: { color: ink.title, fontSize: 14 }, left: "center" },
    toolbox: { show: true, feature: { saveAsImage: { show: true, title: "保存图片" } } },
    xAxis: { type: "time", splitLine: { show: false }, axisLabel: { color: ink.axis } },
    yAxis: {
      type: "value",
      min: params.min,
      max: params.max,
      scale: params.isIO,
      splitLine: { lineStyle: { color: ink.grid, type: "dashed" } },
      axisLabel: {
        color: ink.axis,
        formatter: (value: number) =>
          params.isIO ? formatIOBytes(value) : `${value} ${params.unit}`,
      },
    },
    series: [
      {
        type: "line",
        name: params.title,
        showSymbol: false,
        smooth: false,
        data: params.data,
        itemStyle: { color: params.color },
        lineStyle: { width: 2, color: params.color },
        areaStyle: { opacity: 0.1, color: params.color },
        emphasis: {
          lineStyle: { width: 2, color: params.color },
          areaStyle: { opacity: 0.15, color: params.color },
        },
      },
    ],
  };
}

export function buildMultiSeriesOption(params: {
  title: string;
  seriesList: SeriesConfig[];
  isIO?: boolean;
}): EChartsOption {
  const ink = chartInk();
  const series: LineSeriesOption[] = params.seriesList.map((item) => ({
    type: "line",
    name: item.name,
    showSymbol: false,
    smooth: false,
    data: item.data,
    itemStyle: { color: item.color },
    lineStyle: { width: 2, color: item.color },
    areaStyle: item.area ? { opacity: 0.1, color: item.color } : undefined,
    emphasis: {
      lineStyle: { width: 2, color: item.color },
      areaStyle: item.area ? { opacity: 0.15, color: item.color } : undefined,
    },
  }));

  return {
    animation: false,
    backgroundColor: "transparent",
    color: params.seriesList.map((item) => item.color),
    tooltip: {
      trigger: "axis",
      axisPointer: { animation: false },
      backgroundColor: ink.tooltip,
      textStyle: { color: "#fff" },
      formatter: (raw) => {
        const items = raw as unknown as TooltipItem[];
        if (items.length === 0) return "";
        const header = `<div style="font-weight:bold;margin-bottom:4px;">${formatTimestamp(items[0].value[0])}</div>`;
        const rows = items
          .map((item) => {
            const val = params.isIO ? formatIOBytes(item.value[1]) : String(item.value[1]);
            return `<div style="display:flex;align-items:center;gap:6px;margin:2px 0;">
              <span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:${item.color ?? "#fff"};"></span>
              <span>${item.seriesName}: <strong>${val}</strong></span>
            </div>`;
          })
          .join("");
        return header + rows;
      },
    },
    grid: { left: 48, right: 20, bottom: 30, top: 80, containLabel: false },
    title: { text: params.title, textStyle: { color: ink.title, fontSize: 14 }, left: "center" },
    toolbox: { show: true, feature: { saveAsImage: { show: true, title: "保存图片" } } },
    legend: { show: true, top: 30, textStyle: { color: ink.title } },
    xAxis: { type: "time", splitLine: { show: false }, axisLabel: { color: ink.axis } },
    yAxis: {
      type: "value",
      scale: true,
      splitLine: { lineStyle: { color: ink.grid, type: "dashed" } },
      axisLabel: {
        color: ink.axis,
        formatter: (value: number) => (params.isIO ? formatIOBytes(value) : `${value}`),
      },
    },
    series,
  };
}
