<script setup lang="ts">
import type { StorageMetric } from "../../api/types";
import { useSettings } from "../../composables/useSettings";
import { cn, metricSubValue, metricValue } from "../../lib/ui";
import { formatMetricUnit } from "../../utils/convert";
import AppBadge from "../ui/AppBadge.vue";
import AppCard from "../ui/AppCard.vue";
import ProgressBar from "../ui/ProgressBar.vue";
import SectionHeader from "../ui/SectionHeader.vue";

defineProps<{
  storage?: StorageMetric;
}>();

const { getAccordion, setAccordion } = useSettings();
const isOpen = () => getAccordion("overview_storage", true);
</script>

<template>
  <section v-if="storage && ((storage.devices?.length ?? 0) > 0 || storage.total)">
    <SectionHeader
      :model-value="isOpen()"
      @update:model-value="setAccordion('overview_storage', $event)"
    >
      存储详情
    </SectionHeader>
    <div v-show="isOpen()" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      <AppCard hover>
        <div class="flex justify-between items-center mb-4">
          <span class="text-lg font-bold">总磁盘 I/O</span>
          <AppBadge>汇总</AppBadge>
        </div>
        <div class="flex justify-between items-center text-sm">
          <div>
            <span class="text-subtle-foreground mr-1">读:</span>
            <span :class="cn(metricSubValue, 'text-down')">
              {{ formatMetricUnit(storage.total.read) }}
            </span>
          </div>
          <div>
            <span class="text-subtle-foreground mr-1">写:</span>
            <span :class="cn(metricSubValue, 'text-up')">
              {{ formatMetricUnit(storage.total.write) }}
            </span>
          </div>
        </div>
      </AppCard>

      <AppCard v-for="dev in storage.devices" :key="dev.name" hover>
        <div class="flex justify-between items-center mb-4">
          <span class="text-lg font-bold font-mono">{{ dev.name }}</span>
          <AppBadge>{{ formatMetricUnit(dev.used_percent) }}</AppBadge>
        </div>

        <div class="grid grid-cols-2 gap-x-4 gap-y-2 mb-3">
          <div class="flex items-baseline gap-1.5 flex-wrap">
            <span class="text-xs text-subtle-foreground">读:</span>
            <span :class="cn(metricValue, 'text-card-foreground')">
              {{ formatMetricUnit(dev.read) }}
            </span>
          </div>
          <div class="flex items-baseline gap-1.5 flex-wrap">
            <span class="text-xs text-subtle-foreground">写:</span>
            <span :class="cn(metricValue, 'text-card-foreground')">
              {{ formatMetricUnit(dev.write) }}
            </span>
          </div>
          <div class="flex items-baseline gap-1.5 flex-wrap">
            <span class="text-xs text-subtle-foreground">已用:</span>
            <span :class="cn(metricValue, 'text-card-foreground')">
              {{ formatMetricUnit(dev.used) }}
            </span>
          </div>
          <div class="flex items-baseline gap-1.5 flex-wrap">
            <span class="text-xs text-subtle-foreground">总容量:</span>
            <span :class="cn(metricValue, 'text-card-foreground')">
              {{ formatMetricUnit(dev.total) }}
            </span>
          </div>
        </div>

        <ProgressBar
          v-if="dev.used_percent"
          size="md"
          track="background"
          tone="cyan"
          :value="dev.used_percent.value"
        />
      </AppCard>
    </div>
  </section>
</template>
