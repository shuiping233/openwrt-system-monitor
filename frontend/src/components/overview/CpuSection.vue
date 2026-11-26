<script setup lang="ts">
import type { CpuMetric } from "../../api/types";
import { useSettings } from "../../composables/useSettings";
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
  <section v-if="cpu && cpu.cores.length > 0" class="mt-8">
    <SectionHeader
      :model-value="isOpen()"
      @update:model-value="setAccordion('overview_cpu', $event)"
    >
      CPU 核心详情
    </SectionHeader>
    <div v-show="isOpen()" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5">
      <AppCard v-for="core in cpu.cores" :key="core.name" hover>
        <div class="flex justify-between mb-2">
          <span class="text-base font-bold font-mono">{{ core.name }}</span>
          <span class="text-base font-bold font-mono">{{ formatMetricUnit(core.usage) }}</span>
        </div>
        <ProgressBar
          class="mb-2"
          size="md"
          track="background"
          tone="violet"
          :value="core.usage.value"
        />
        <div v-if="core.temperature" class="text-xs text-subtle-foreground mt-2">
          温度: {{ formatMetricUnit(core.temperature) }}
        </div>
      </AppCard>
    </div>
  </section>
</template>
