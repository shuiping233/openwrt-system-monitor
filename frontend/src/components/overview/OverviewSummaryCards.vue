<script setup lang="ts">
import { computed } from "vue";
import type { DynamicMetric, StaticMetric } from "../../api/types";
import { formatMetricUnit, formatValue } from "../../utils/convert";
import AppBadge from "../ui/AppBadge.vue";
import AppCard from "../ui/AppCard.vue";
import ProgressBar from "../ui/ProgressBar.vue";

const props = defineProps<{
  dynamic: DynamicMetric | null;
  staticInfo: StaticMetric | null;
}>();

const wanInterfaces = computed(() => {
  const ifaces = props.dynamic?.network?.interfaces ?? [];
  return ifaces.filter((item) => item.role === "wan");
});

const tempToneClass = computed(() => {
  const temp = props.dynamic?.cpu?.total?.temperature?.value;
  if (temp === undefined || temp < 0) return "text-muted-foreground";
  if (temp >= 80) return "text-destructive-soft";
  if (temp >= 65) return "text-up-foreground";
  return "text-foreground";
});
</script>

<template>
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5 mb-8">
    <!-- CPU -->
    <AppCard v-if="dynamic?.cpu?.total" hover>
      <div class="text-muted-foreground text-sm flex justify-between">
        <span>CPU 总使用率</span>
        <span>CPU 温度</span>
      </div>
      <div class="flex justify-between items-baseline mt-1">
        <div class="text-xl font-bold font-mono">
          {{ formatMetricUnit(dynamic.cpu.total.usage) }}
        </div>
        <div class="text-xl font-bold font-mono">
          <span :class="tempToneClass">
            {{
              formatValue(dynamic.cpu.total.temperature?.value, dynamic.cpu.total.temperature?.unit)
            }}
          </span>
          <span v-if="dynamic.cpu.total.temperature" class="text-muted-foreground text-sm ml-1">
            {{ dynamic.cpu.total.temperature.unit }}
          </span>
        </div>
      </div>
      <ProgressBar class="mt-3" tone="violet" :value="dynamic.cpu.total.usage.value" />
    </AppCard>

    <!-- Memory -->
    <AppCard v-if="dynamic?.memory" hover>
      <div class="text-muted-foreground text-sm mb-1">内存使用率</div>
      <div class="flex justify-between items-baseline mt-1">
        <div class="text-xl font-bold font-mono">
          {{ formatMetricUnit(dynamic.memory.used_percent) }}
        </div>
        <div class="text-right text-sm font-mono">
          <span class="font-bold">{{ formatMetricUnit(dynamic.memory.used) }}</span>
          <span class="text-muted-foreground mx-1">/</span>
          <span class="font-bold">{{ formatMetricUnit(dynamic.memory.total) }}</span>
        </div>
      </div>
      <ProgressBar class="mt-3" :value="dynamic.memory.used_percent.value" />
    </AppCard>

    <!-- WAN Traffic (支持单/多 WAN 自动识别) -->
    <AppCard v-for="wan in wanInterfaces" :key="wan.name" hover>
      <div class="flex items-center justify-between mb-2">
        <span class="text-muted-foreground text-sm">WAN 流量 ({{ wan.name }})</span>
        <AppBadge>WAN</AppBadge>
      </div>
      <div class="flex items-center justify-between">
        <span class="text-up text-sm">↑ 上行</span>
        <span class="text-xl font-bold font-mono text-up">
          {{ formatMetricUnit(wan.outgoing) }}
        </span>
      </div>
      <div class="flex items-center justify-between mt-1">
        <span class="text-down text-sm">↓ 下行</span>
        <span class="text-xl font-bold font-mono text-down">
          {{ formatMetricUnit(wan.incoming) }}
        </span>
      </div>
    </AppCard>

    <!-- Total Network Traffic -->
    <AppCard v-if="dynamic?.network?.total" hover>
      <div class="text-muted-foreground text-sm mb-2">总网卡流量</div>
      <div class="flex items-center justify-between">
        <span class="text-up text-sm">↑ 上行</span>
        <span class="text-xl font-bold font-mono text-up">
          {{ formatMetricUnit(dynamic.network.total.outgoing) }}
        </span>
      </div>
      <div class="flex items-center justify-between mt-1">
        <span class="text-down text-sm">↓ 下行</span>
        <span class="text-xl font-bold font-mono text-down">
          {{ formatMetricUnit(dynamic.network.total.incoming) }}
        </span>
      </div>
    </AppCard>

    <!-- Uptime & Hostname -->
    <AppCard v-if="dynamic?.system?.uptime || staticInfo?.system?.hostname" hover>
      <div class="flex flex-col justify-between h-full gap-2">
        <div class="flex items-center justify-between">
          <span class="text-muted-foreground text-sm">运行时间</span>
          <span class="text-base font-bold font-mono">{{ dynamic?.system?.uptime || "--" }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-muted-foreground text-sm">主机名</span>
          <span class="text-base font-bold font-mono">
            {{ staticInfo?.system?.hostname || "--" }}
          </span>
        </div>
      </div>
    </AppCard>
  </div>
</template>
