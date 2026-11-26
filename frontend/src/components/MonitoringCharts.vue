<script setup lang="ts">
import type { EChartsOption } from "echarts";
import { LineChart } from "echarts/charts";
import {
  GridComponent,
  LegendComponent,
  TitleComponent,
  ToolboxComponent,
  TooltipComponent,
} from "echarts/components";
import { use } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { computed, reactive } from "vue";
import { CHART_TIME_RANGES } from "../api/types";
import { useMetricsRingBuffer } from "../composables/useMetricsRingBuffer";
import { useSettings } from "../composables/useSettings";
import { chartColors, chartSeries } from "../config/chart-theme";
import { buildMultiSeriesOption, buildSingleSeriesOption } from "./charts/chartOptions";
import AppInput from "./ui/AppInput.vue";
import ChartCard from "./ui/ChartCard.vue";
import SectionHeader from "./ui/SectionHeader.vue";

use([
  CanvasRenderer,
  LineChart,
  TitleComponent,
  TooltipComponent,
  GridComponent,
  ToolboxComponent,
  LegendComponent,
]);

interface ChartEntry {
  key: string;
  range: number;
  option: EChartsOption;
}

const { store, ringVersion } = useMetricsRingBuffer();
const { settings, setConfig, getAccordion, setAccordion } = useSettings();

const colors = chartSeries();
const c = chartColors();

const chartRanges = reactive<Record<string, number>>({});

const rangeFor = (key: string): number => chartRanges[key] ?? settings.chart_time_range;

const setChartRange = (key: string, value: number) => {
  chartRanges[key] = value;
};

const handleGlobalRangeChange = (event: Event) => {
  const newRange = Number((event.target as HTMLSelectElement).value);
  setConfig("chart_time_range", newRange);
  for (const key of Object.keys(chartRanges)) {
    delete chartRanges[key];
  }
};

const isSectionOpen = (key: string) => getAccordion(`charts_${key}`, true);
const toggleSection = (key: string, open: boolean) => setAccordion(`charts_${key}`, open);

const basicCharts = computed<ChartEntry[]>(() => {
  void ringVersion.value;
  const now = Date.now();

  const items: ChartEntry[] = [
    {
      key: "cpu_total",
      range: rangeFor("cpu_total"),
      option: buildSingleSeriesOption({
        title: "CPU 总占用",
        color: c.cpu,
        unit: "%",
        min: 0,
        max: 100,
        data: store.getRange("cpu_total", rangeFor("cpu_total"), now),
      }),
    },
    {
      key: "cpu_temp",
      range: rangeFor("cpu_temp"),
      option: buildSingleSeriesOption({
        title: "CPU 温度",
        color: c.temp,
        unit: "°C",
        min: 0,
        max: 120,
        data: store.getRange("cpu_temp", rangeFor("cpu_temp"), now),
      }),
    },
    {
      key: "memory_used_percent",
      range: rangeFor("memory_used_percent"),
      option: buildSingleSeriesOption({
        title: "内存占用比例",
        color: c.memory,
        unit: "%",
        min: 0,
        max: 100,
        data: store.getRange("memory_used_percent", rangeFor("memory_used_percent"), now),
      }),
    },
    {
      key: "connections",
      range: rangeFor("connections"),
      option: buildMultiSeriesOption({
        title: "网络连接数",
        seriesList: [
          {
            name: "TCP",
            color: c.netDown,
            data: store.getRange("conn_tcp", rangeFor("connections"), now),
          },
          {
            name: "UDP",
            color: c.temp,
            data: store.getRange("conn_udp", rangeFor("connections"), now),
          },
          {
            name: "Other",
            color: c.idle,
            data: store.getRange("conn_other", rangeFor("connections"), now),
          },
          {
            name: "Total",
            color: c.cpu,
            data: store.getRange("conn_total", rangeFor("connections"), now),
          },
        ],
      }),
    },
    {
      key: "network_total",
      range: rangeFor("network_total"),
      option: buildMultiSeriesOption({
        title: "总网卡 IO",
        isIO: true,
        seriesList: [
          {
            name: "下行",
            color: c.netDown,
            area: true,
            data: store.getRange("net_total_down", rangeFor("network_total"), now),
          },
          {
            name: "上行",
            color: c.netUp,
            area: true,
            data: store.getRange("net_total_up", rangeFor("network_total"), now),
          },
        ],
      }),
    },
    {
      key: "storage_total_io",
      range: rangeFor("storage_total_io"),
      option: buildMultiSeriesOption({
        title: "总磁盘 IO",
        isIO: true,
        seriesList: [
          {
            name: "读",
            color: c.netDown,
            area: true,
            data: store.getRange("storage_total_read", rangeFor("storage_total_io"), now),
          },
          {
            name: "写",
            color: c.netUp,
            area: true,
            data: store.getRange("storage_total_write", rangeFor("storage_total_io"), now),
          },
        ],
      }),
    },
  ];

  for (const wanName of store.wanInterfaces) {
    const key = `network_wan_${wanName}`;
    const r = rangeFor(key);
    items.push({
      key,
      range: r,
      option: buildMultiSeriesOption({
        title: `${wanName} IO`,
        isIO: true,
        seriesList: [
          {
            name: "下行",
            color: c.netDown,
            area: true,
            data: store.getRange(`net_iface_${wanName}_down`, r, now),
          },
          {
            name: "上行",
            color: c.netUp,
            area: true,
            data: store.getRange(`net_iface_${wanName}_up`, r, now),
          },
        ],
      }),
    });
  }

  return items;
});

const cpuCoreCharts = computed<ChartEntry[]>(() => {
  void ringVersion.value;
  const now = Date.now();
  return store.cpuCoreNames.map((name) => {
    const key = `cpu_core_${name}`;
    const r = rangeFor(key);
    return {
      key,
      range: r,
      option: buildSingleSeriesOption({
        title: name,
        color: c.cpu,
        unit: "%",
        min: 0,
        max: 100,
        data: store.getRange(key, r, now),
      }),
    };
  });
});

const memoryCharts = computed<ChartEntry[]>(() => {
  void ringVersion.value;
  const now = Date.now();
  const rUsed = rangeFor("memory_used");
  const rPct = rangeFor("memory_used_percent");
  return [
    {
      key: "memory_used",
      range: rUsed,
      option: buildSingleSeriesOption({
        title: "内存使用量",
        color: c.memory,
        unit: store.memoryTotal.unit,
        min: 0,
        max: store.memoryTotal.value || undefined,
        data: store.getRange("memory_used", rUsed, now),
      }),
    },
    {
      key: "memory_used_percent",
      range: rPct,
      option: buildSingleSeriesOption({
        title: "内存占用比例",
        color: c.memory,
        unit: "%",
        min: 0,
        max: 100,
        data: store.getRange("memory_used_percent", rPct, now),
      }),
    },
  ];
});

const networkAllChart = computed<ChartEntry | null>(() => {
  void ringVersion.value;
  if (store.networkInterfaces.length === 0) return null;
  const now = Date.now();
  const key = "network_iface_all";
  const r = rangeFor(key);

  const seriesList = store.networkInterfaces.flatMap((iface, idx) => {
    const colorIdx = idx * 2;
    return [
      {
        name: `${iface}-下行`,
        color: colors[colorIdx % colors.length],
        data: store.getRange(`net_iface_${iface}_down`, r, now),
      },
      {
        name: `${iface}-上行`,
        color: colors[(colorIdx + 1) % colors.length],
        data: store.getRange(`net_iface_${iface}_up`, r, now),
      },
    ];
  });

  return {
    key,
    range: r,
    option: buildMultiSeriesOption({
      title: "各网卡 IO",
      isIO: true,
      seriesList,
    }),
  };
});

const storageCharts = computed<ChartEntry[]>(() => {
  void ringVersion.value;
  const now = Date.now();
  const result: ChartEntry[] = [];
  for (const dev of store.storageDevices) {
    const ioKey = `storage_io_${dev.name}`;
    const rIo = rangeFor(ioKey);
    result.push({
      key: ioKey,
      range: rIo,
      option: buildMultiSeriesOption({
        title: `${dev.name} IO`,
        isIO: true,
        seriesList: [
          {
            name: `${dev.name}-读`,
            color: c.netDown,
            data: store.getRange(`storage_io_${dev.name}_read`, rIo, now),
          },
          {
            name: `${dev.name}-写`,
            color: c.netUp,
            data: store.getRange(`storage_io_${dev.name}_write`, rIo, now),
          },
        ],
      }),
    });

    const spaceKey = `storage_space_${dev.name}`;
    const rSpace = rangeFor(spaceKey);
    result.push({
      key: spaceKey,
      range: rSpace,
      option: buildSingleSeriesOption({
        title: `${dev.name} 存储空间`,
        color: c.space,
        unit: dev.totalUnit,
        min: 0,
        max: dev.totalValue || undefined,
        data: store.getRange(spaceKey, rSpace, now),
      }),
    });
  }
  return result;
});
</script>

<template>
  <div class="w-full h-full flex flex-col gap-6">
    <div class="py-2.5 border-b border-border flex flex-wrap justify-between items-center gap-3">
      <div class="flex items-center gap-3">
        <h3 class="text-lg font-semibold text-card-foreground">实时监控图表</h3>
        <span class="text-xs text-subtle-foreground">仅内存缓存最近 5 分钟会话数据</span>
      </div>

      <div class="flex items-center gap-2">
        <span class="text-muted-foreground text-sm">全局时间范围:</span>
        <AppInput
          as="select"
          :value="settings.chart_time_range"
          class="cursor-pointer"
          @change="handleGlobalRangeChange"
        >
          <option v-for="r in CHART_TIME_RANGES" :key="r.value" :value="r.value">
            {{ r.label }}
          </option>
        </AppInput>
      </div>
    </div>

    <div>
      <SectionHeader
        :model-value="isSectionOpen('basic')"
        @update:model-value="toggleSection('basic', $event)"
      >
        基本指标
      </SectionHeader>
      <div v-show="isSectionOpen('basic')" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard
          v-for="item in basicCharts"
          :key="item.key"
          :option="item.option"
          :range="item.range"
          @update:range="setChartRange(item.key, $event)"
        />
      </div>
    </div>

    <div v-if="cpuCoreCharts.length > 0">
      <SectionHeader
        :model-value="isSectionOpen('cpu')"
        @update:model-value="toggleSection('cpu', $event)"
      >
        CPU
      </SectionHeader>
      <div v-show="isSectionOpen('cpu')" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard
          v-for="item in cpuCoreCharts"
          :key="item.key"
          :option="item.option"
          :range="item.range"
          @update:range="setChartRange(item.key, $event)"
        />
      </div>
    </div>

    <div>
      <SectionHeader
        :model-value="isSectionOpen('memory')"
        @update:model-value="toggleSection('memory', $event)"
      >
        内存
      </SectionHeader>
      <div v-show="isSectionOpen('memory')" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard
          v-for="item in memoryCharts"
          :key="item.key"
          :option="item.option"
          :range="item.range"
          @update:range="setChartRange(item.key, $event)"
        />
      </div>
    </div>

    <div v-if="networkAllChart">
      <SectionHeader
        :model-value="isSectionOpen('network')"
        @update:model-value="toggleSection('network', $event)"
      >
        网络
      </SectionHeader>
      <div v-show="isSectionOpen('network')" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard
          :option="networkAllChart.option"
          :range="networkAllChart.range"
          wide
          @update:range="setChartRange(networkAllChart.key, $event)"
        />
      </div>
    </div>

    <div v-if="storageCharts.length > 0">
      <SectionHeader
        :model-value="isSectionOpen('storage')"
        @update:model-value="toggleSection('storage', $event)"
      >
        存储
      </SectionHeader>
      <div v-show="isSectionOpen('storage')" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard
          v-for="item in storageCharts"
          :key="item.key"
          :option="item.option"
          :range="item.range"
          @update:range="setChartRange(item.key, $event)"
        />
      </div>
    </div>
  </div>
</template>
