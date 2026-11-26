<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, shallowRef } from "vue";
import dayjs from "dayjs";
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
import { useBackgroundStop } from "./composables/useBackgroundStop";
import { useSettings, type TabType } from "./composables/useSettings";
import { useToast } from "./composables/useToast";
import { APP_CONFIG } from "./config/app";
import { statusToneClass } from "./lib/ui";
import type {
  AggregationTrafficResponse,
  ConnectionApiResponse,
  DynamicApiResponse,
  StaticApiResponse,
} from "./model";
import MonitoringCharts from "./components/MonitoringCharts.vue";
import NetworkConnectionTable from "./components/NetworkConnectionTable.vue";
import SettingsModal from "./components/SettingsModal.vue";
import SystemOverview from "./components/SystemOverview.vue";
import Toaster from "./components/Toaster.vue";
import AppInput from "./components/ui/AppInput.vue";

const { settings, setConfig } = useSettings();
const { registerCallbacks, isStopped } = useBackgroundStop();
const { success, error } = useToast();

const dynamicMetric = shallowRef<DynamicMetric | null>(null);
const staticMetric = shallowRef<StaticMetric | null>(null);
const connectionMetric = shallowRef<NetworkConnectionMetric | null>(null);
const aggregationMetric = shallowRef<AggregationTrafficMetric | null>(null);

// 临时兼容层：在 Commit 5/6 重写图表和表格前保持旧子组件可编译
const legacyData = computed(() => {
  const dyn = dynamicMetric.value;
  const legacyCpu: DynamicApiResponse["cpu"] = {};
  if (dyn?.cpu) {
    legacyCpu.total = {
      usage: dyn.cpu.total.usage,
      temperature: dyn.cpu.total.temperature ?? { value: -1, unit: "°C" },
    };
    for (const c of dyn.cpu.cores) {
      legacyCpu[c.name] = {
        usage: c.usage,
        temperature: c.temperature ?? { value: -1, unit: "°C" },
      };
    }
  }
  const legacyNet: DynamicApiResponse["network"] = dyn?.network
    ? { total: dyn.network.total }
    : undefined;
  if (dyn?.network && legacyNet) {
    for (const iface of dyn.network.interfaces) {
      legacyNet[iface.name] = { incoming: iface.incoming, outgoing: iface.outgoing };
    }
  }
  const legacyStorage: DynamicApiResponse["storage"] = {};
  if (dyn?.storage) {
    for (const dev of dyn.storage.devices) {
      legacyStorage[dev.name] = {
        read: dev.read ?? { value: -1, unit: "B/S" },
        write: dev.write ?? { value: -1, unit: "B/S" },
        total: dev.total ?? { value: -1, unit: "B" },
        used: dev.used ?? { value: -1, unit: "B" },
        used_percent: dev.used_percent ?? { value: -1, unit: "%" },
      };
    }
  }
  return {
    dynamic: (dyn
      ? {
          cpu: legacyCpu,
          network: legacyNet,
          storage: legacyStorage,
          memory: dyn.memory,
          system: dyn.system,
        }
      : {}) as DynamicApiResponse,
    static: {} as StaticApiResponse,
    connection: (connectionMetric.value ?? {}) as ConnectionApiResponse,
    aggregation: (aggregationMetric.value ?? {}) as AggregationTrafficResponse,
  };
});

const showSettings = ref(false);

const uiState = reactive({
  lastUpdated: "--",
  isLoading: false,
  refreshInterval: settings.refresh_interval,
  status: "初始化",
});

let timerId: number | null = null;
let currentAbort: AbortController | null = null;
let stopUnregister: (() => void) | null = null;

const formatTime = (): string => dayjs().format("YYYY-MM-DD HH:mm:ss");

const fetchData = async () => {
  currentAbort?.abort();
  const controller = new AbortController();
  currentAbort = controller;

  uiState.isLoading = true;
  uiState.status = "刷新中";
  const reqTime = formatTime();

  const onCharts = settings.active_tab === "monitoringCharts";
  const needDynamic = onCharts || settings.active_tab === "system";
  const needStatic = settings.active_tab === "system" && staticMetric.value === null;
  const needConnection = onCharts || settings.active_tab === "network";
  const needAggregation = settings.active_tab === "network";

  try {
    const tasks: Promise<void>[] = [];
    if (needDynamic) {
      tasks.push(
        fetchDynamicMetric(controller.signal).then((res) => {
          dynamicMetric.value = res;
        }),
      );
    }
    if (needStatic) {
      tasks.push(
        fetchStaticMetric(controller.signal).then((res) => {
          staticMetric.value = res;
        }),
      );
    }
    if (needConnection) {
      tasks.push(
        fetchNetworkConnections(controller.signal).then((res) => {
          connectionMetric.value = res;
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

const startPolling = (showToast = false) => {
  if (timerId !== null) clearInterval(timerId);
  timerId = window.setInterval(() => {
    if (!isStopped.value) {
      fetchData();
    }
  }, uiState.refreshInterval);
  if (showToast) {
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
  <!-- 整个应用容器 -->
  <div class="mx-auto p-5 bg-background text-foreground min-h-screen">
    <!-- Header -->
    <header class="flex justify-between items-center mb-8 pb-5 border-b border-border">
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

        <!-- Select -->
        <AppInput
          as="select"
          surface="card"
          :value="uiState.refreshInterval"
          @change="handleRefreshIntervalChange"
          class="cursor-pointer"
        >
          <option :value="1000">1s</option>
          <option :value="2000">2s</option>
          <option :value="3000">3s</option>
          <option :value="5000">5s</option>
          <option :value="10000">10s</option>
          <option :value="30000">30s</option>
        </AppInput>

        <!-- 设置齿轮按钮 -->
        <button
          @click="showSettings = true"
          class="text-muted-foreground hover:text-white transition-colors"
          title="设置"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="24"
            height="24"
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

    <!-- Tabs -->
    <nav class="flex gap-2 mb-5">
      <button
        @click="handleTabChange('system')"
        class="px-5 py-2 text-sm font-semibold cursor-pointer border border-border rounded-lg transition-colors"
        :class="[
          settings.active_tab === 'system'
            ? 'text-white border-b-2 border-primary-soft bg-transparent'
            : 'text-muted-foreground bg-card/50 hover:bg-card',
        ]"
      >
        系统概览
      </button>
      <button
        @click="handleTabChange('network')"
        class="px-5 py-2 text-sm font-semibold cursor-pointer border border-border rounded-lg transition-colors"
        :class="[
          settings.active_tab === 'network'
            ? 'text-white border-b-2 border-primary-soft bg-transparent'
            : 'text-muted-foreground bg-card/50 hover:bg-card',
        ]"
      >
        网络连接
      </button>
      <button
        @click="handleTabChange('monitoringCharts')"
        class="px-5 py-2 text-sm font-semibold cursor-pointer border border-border rounded-lg transition-colors"
        :class="[
          settings.active_tab === 'monitoringCharts'
            ? 'text-white border-b-2 border-primary-soft bg-transparent'
            : 'text-muted-foreground bg-card/50 hover:bg-card',
        ]"
      >
        监控图表
      </button>
    </nav>

    <!-- Tab: System Overview -->
    <div v-if="settings.active_tab === 'system'">
      <SystemOverview :dynamic="dynamicMetric" :static-info="staticMetric" />
    </div>

    <!-- Tab: Network Connections -->
    <div v-if="settings.active_tab === 'network'" class="p-0">
      <NetworkConnectionTable
        :connection-data="legacyData.connection"
        :aggregation-data="legacyData.aggregation"
      />
    </div>
    <!-- Tab: Analytics -->
    <div v-if="settings.active_tab === 'monitoringCharts'">
      <MonitoringCharts :data="legacyData" />
    </div>

    <SettingsModal v-model:isOpen="showSettings" />

    <Toaster />
  </div>
</template>

<style></style>
