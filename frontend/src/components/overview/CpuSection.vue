<script setup lang="ts">
import type { CpuMetric } from "../../api/types";
import { useSettings } from "../../composables/useSettings";
import { cn, metricSubValue, metricValue } from "../../lib/ui";
import { formatMetricUnit } from "../../utils/convert";
import AppCard from "../ui/AppCard.vue";
import ProgressBar from "../ui/ProgressBar.vue";
import SectionHeader from "../ui/SectionHeader.vue";

defineProps<{
  cpu?: CpuMetric;
}>();

const { getAccordion, setAccordion } = useSettings();
const isOpen = () => getAccordion("overview_cpu", true);
</script>

<template>
  <section v-if="cpu && (cpu.cores?.length ?? 0) > 0" class="mt-8">
    <SectionHeader
      :model-value="isOpen()"
      @update:model-value="setAccordion('overview_cpu', $event)"
    >
      CPU 核心详情
    </SectionHeader>
    <div v-show="isOpen()" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5">
      <AppCard v-for="core in cpu.cores" :key="core.name" hover>
        <div class="flex justify-between mb-2">
          <span :class="metricValue">{{ core.name }}</span>
          <span :class="metricValue">{{ formatMetricUnit(core.usage) }}</span>
        </div>
        <ProgressBar
          class="mb-2"
          size="md"
          track="background"
          tone="violet"
          :value="core.usage.value"
        />
        <div v-if="core.temperature" class="flex items-baseline gap-1.5 mt-2">
          <span class="text-xs text-subtle-foreground">温度:</span>
          <span :class="cn(metricSubValue, 'text-card-foreground')">
            {{ formatMetricUnit(core.temperature) }}
          </span>
        </div>
      </AppCard>
    </div>
  </section>
</template>
