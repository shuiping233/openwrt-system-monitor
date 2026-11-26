<script setup lang="ts">
import dayjs from "dayjs";
import { onMounted, onUnmounted, reactive, ref, shallowRef } from "vue";
import {
  fetchAggregationTraffic,
  fetchDynamicMetric,
  fetchNetworkConnections,
  fetchStaticMetric,
} from "./api/client";
import type {
  AggregationTrafficMetric,
  DynamicMetric,
  NetworkConnectionMetric,
  StaticMetric,
} from "./api/types";
import MonitoringCharts from "./components/MonitoringCharts.vue";
import NetworkConnectionTable from "./components/NetworkConnectionTable.vue";
import SettingsModal from "./components/SettingsModal.vue";
import SystemOverview from "./components/SystemOverview.vue";
import Toaster from "./components/Toaster.vue";
import AppInput from "./components/ui/AppInput.vue";
import { useBackgroundStop } from "./composables/useBackgroundStop";
import { useMetricsRingBuffer } from "./composables/useMetricsRingBuffer";
import { useSettings, type TabType } from "./composables/useSettings";
import { useToast } from "./composables/useToast";
import { APP_CONFIG } from "./config/app";
import { statusToneClass } from "./lib/ui";

const STATIC_REFRESH_MS = 60_000;

const { settings, setConfig } = useSettings();
const { registerCallbacks, isStopped } = useBackgroundStop();
const { pushSample } = useMetricsRingBuffer();
const { success, error } = useToast();

const dynamicMetric = shallowRef<DynamicMetric | null>(null);
const staticMetric = shallowRef<StaticMetric | null>(null);
const connectionMetric = shallowRef<NetworkConnectionMetric | null>(null);
const aggregationMetric = shallowRef<AggregationTrafficMetric | null>(null);

const showSettings = ref(false);
const uiState = reactive({
  lastUpdated: "--",
  isLoading: false,
  refreshInterval: settings.refresh_interval,
  status: "初始化",
});

const tabs: ReadonlyArray<{ id: TabType; label: string }> = [
  { id: "system", label: "系统概览" },
  { id: "network", label: "网络连接" },
  { id: "monitoringCharts", label: "监控图表" },
];

let timerId: number | null = null;
let lastStaticFetchAt = 0;
let currentAbort: AbortController | null = null;
let stopUnregister: (() => void) | null = null;

const fetchData = async () => {
  currentAbort?.abort();
  const controller = new AbortController();
  currentAbort = controller;

  uiState.isLoading = true;
  uiState.status = "刷新中";
  const now = Date.now();
  const reqTime = dayjs(now).format("YYYY-MM-DD HH:mm:ss");

  const onCharts = settings.active_tab === "monitoringCharts";
  const needDynamic = onCharts || settings.active_tab === "system";
  const needConnection = onCharts || settings.active_tab === "network";
  const needAggregation = settings.active_tab === "network";
  const needStatic =
    settings.active_tab === "system" &&
    (staticMetric.value === null || now - lastStaticFetchAt >= STATIC_REFRESH_MS);

  try {
    const tasks: Promise<void>[] = [];
    let latestDynamic: DynamicMetric | null = null;
    let latestConnections: NetworkConnectionMetric | null = null;

    if (needDynamic) {
      tasks.push(
        fetchDynamicMetric(controller.signal).then((res) => {
          dynamicMetric.value = res;
          latestDynamic = res;
        }),
      );
    }
    if (needStatic) {
      tasks.push(
        fetchStaticMetric(controller.signal).then((res) => {
          staticMetric.value = res;
          lastStaticFetchAt = Date.now();
        }),
      );
    }
    if (needConnection) {
      tasks.push(
        fetchNetworkConnections(controller.signal).then((res) => {
          connectionMetric.value = res;
          latestConnections = res;
        }),
      );
    }
    if (needAggregation) {
      tasks.push(
        fetchAggregationTraffic(controller.signal).then((res) => {
          aggregationMetric.value = res;
        }),
      );
    }

    const results = await Promise.allSettled(tasks);
    if (controller.signal.aborted) return;

    if (latestDynamic || latestConnections) {
      pushSample(latestDynamic, latestConnections, now);
    }

    const failed = results.find((r): r is PromiseRejectedResult => r.status === "rejected");
    if (failed) {
      throw failed.reason;
    }

    uiState.status = "运行中";
  } catch (e) {
    if (controller.signal.aborted) return;
    uiState.status = "错误";
    const msg = e instanceof Error ? e.message : String(e);
    error(`请求失败: ${msg}`);
  } finally {
    if (currentAbort === controller) {
      uiState.isLoading = false;
      uiState.lastUpdated = reqTime;
    }
  }
};

const startPolling = (notify = false) => {
  if (timerId !== null) clearInterval(timerId);
  timerId = window.setInterval(() => {
    if (!isStopped.value) {
      fetchData();
    }
  }, uiState.refreshInterval);
  if (notify) {
    success(`刷新间隔已调整为 ${uiState.refreshInterval / 1000} 秒`);
  }
};

const stopPolling = () => {
  if (timerId !== null) {
    clearInterval(timerId);
    timerId = null;
  }
  currentAbort?.abort();
};

const handleRefreshIntervalChange = (event: Event) => {
  uiState.refreshInterval = Number((event.target as HTMLSelectElement).value);
  setConfig("refresh_interval", uiState.refreshInterval);
  startPolling(true);
};

const handleTabChange = (tab: TabType) => {
  setConfig("active_tab", tab);
  fetchData();
};

onMounted(() => {
  uiState.refreshInterval = settings.refresh_interval;
  stopUnregister = registerCallbacks(
    () => {
      uiState.status = "已暂停(后台)";
    },
    () => {
      fetchData();
      startPolling();
      uiState.status = "运行中";
    },
  );
  fetchData();
  startPolling();
});

onUnmounted(() => {
  stopUnregister?.();
  stopPolling();
});
</script>

<template>
  <div class="mx-auto p-5 bg-background text-foreground min-h-screen">
    <header
      class="flex flex-wrap justify-between items-center gap-3 mb-8 pb-5 border-b border-border"
    >
      <div class="flex items-center gap-2">
        <svg
          width="24"
          height="24"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M22 12h-4l-3 9L9 3l-3 9H2" />
        </svg>
        <span class="text-xl font-bold">{{ APP_CONFIG.title }}</span>
      </div>

      <div class="flex items-center gap-2 text-sm text-muted-foreground">
        <span
          class="size-2 rounded-full bg-current shadow-dot"
          :class="statusToneClass(uiState.status)"
        ></span>
        <span>{{ uiState.status }}</span>
        <span class="font-mono">{{ uiState.lastUpdated }}</span>

        <AppInput
          as="select"
          surface="card"
          :value="uiState.refreshInterval"
          class="cursor-pointer"
          @change="handleRefreshIntervalChange"
        >
          <option :value="1000">1s</option>
          <option :value="2000">2s</option>
          <option :value="3000">3s</option>
          <option :value="5000">5s</option>
          <option :value="10000">10s</option>
          <option :value="30000">30s</option>
        </AppInput>

        <button
          type="button"
          class="text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
          title="设置"
          @click="showSettings = true"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="22"
            height="22"
            fill="currentColor"
            viewBox="0 0 16 16"
          >
            <path
              d="M8 4.754a3.246 3.246 0 1 0 0 6.492 3.246 3.246 0 0 0 0-6.492M5.754 8a2.246 2.246 0 1 1 4.492 0 2.246 2.246 0 0 1-4.492 0"
            />
            <path
              d="M9.796 1.343c-.527-1.79-3.065-1.79-3.592 0l-.094.319a.873.873 0 0 1-1.255.52l-.292-.16c-1.64-.892-3.433.902-2.54 2.541l.159.292a.873.873 0 0 1-.52 1.255l-.319.094c-1.79.527-1.79 3.065 0 3.592l.319.094a.873.873 0 0 1 .52 1.255l-.16.292c-.892 1.64.901 3.434 2.541 2.54l.292-.159a.873.873 0 0 1 1.255.52l.094.319c.527 1.79 3.065 1.79 3.592 0l.094-.319a.873.873 0 0 1 1.255-.52l.292.16c1.64.893 3.434-.902 2.54-2.541l-.159-.292a.873.873 0 0 1 .52-1.255l.319-.094c1.79-.527 1.79-3.065 0-3.592l-.319-.094a.873.873 0 0 1-.52-1.255l.16-.292c.893-1.64-.902-3.433-2.541-2.54l-.292.159a.873.873 0 0 1-1.255-.52zm-2.633.283c.246-.835 1.428-.835 1.674 0l.094.319a1.873 1.873 0 0 0 2.693 1.115l.291-.16c.764-.415 1.6.42 1.184 1.185l-.159.292a1.873 1.873 0 0 0 1.116 2.692l.318.094c.835.246.835 1.428 0 1.674l-.319.094a1.873 1.873 0 0 0-1.115 2.693l.16.291c.415.764-.42 1.6-1.185 1.184l-.291-.159a1.873 1.873 0 0 0-2.693 1.116l-.094.318c-.246.835-1.428.835-1.674 0l-.094-.319a1.873 1.873 0 0 0-2.692-1.115l-.292.16c-.764.415-1.6-.42-1.184-1.185l.159-.291A1.873 1.873 0 0 0 1.945 8.93l-.319-.094c-.835-.246-.835-1.428 0-1.674l.319-.094A1.873 1.873 0 0 0 3.06 4.377l-.16-.292c-.415-.764.42-1.6 1.185-1.184l.292.159a1.873 1.873 0 0 0 2.692-1.115z"
            />
          </svg>
        </button>
      </div>
    </header>

    <nav class="flex gap-2 mb-5">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        type="button"
        class="px-5 py-2 text-sm font-semibold cursor-pointer border border-border rounded-lg transition-colors"
        :class="
          settings.active_tab === tab.id
            ? 'text-foreground border-b-2 border-primary-soft bg-transparent'
            : 'text-muted-foreground bg-card/50 hover:bg-card'
        "
        @click="handleTabChange(tab.id)"
      >
        {{ tab.label }}
      </button>
    </nav>

    <KeepAlive>
      <SystemOverview
        v-if="settings.active_tab === 'system'"
        :dynamic="dynamicMetric"
        :static-info="staticMetric"
      />
      <NetworkConnectionTable
        v-else-if="settings.active_tab === 'network'"
        :connection-data="connectionMetric"
        :aggregation-data="aggregationMetric"
      />
      <MonitoringCharts v-else />
    </KeepAlive>

    <SettingsModal v-model:isOpen="showSettings" />
    <Toaster />
  </div>
</template>
