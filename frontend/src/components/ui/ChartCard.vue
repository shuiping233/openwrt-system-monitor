<script setup lang="ts">
import { init, type ECharts, type EChartsOption } from "echarts/core";
import { onActivated, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { CHART_TIME_RANGES } from "../../api/types";
import AppCard from "../ui/AppCard.vue";

const props = defineProps<{
  option: EChartsOption;
  range: number;
  wide?: boolean;
}>();

const emit = defineEmits<{ "update:range": [value: number] }>();

const chartHost = ref<HTMLElement | null>(null);
let chartInstance: ECharts | null = null;
let resizeObserver: ResizeObserver | null = null;

const syncOption = () => {
  if (!chartInstance) return;
  chartInstance.setOption(props.option, { notMerge: true, lazyUpdate: true });
};

const resizeIfVisible = () => {
  if (!chartInstance || !chartHost.value) return;
  if (chartHost.value.clientWidth > 0 && chartHost.value.clientHeight > 0) {
    chartInstance.resize();
  }
};

onMounted(() => {
  if (!chartHost.value) return;
  chartInstance = init(chartHost.value);
  syncOption();

  resizeObserver = new ResizeObserver(() => {
    resizeIfVisible();
  });
  resizeObserver.observe(chartHost.value);
});

onActivated(() => {
  resizeIfVisible();
});

watch(() => props.option, syncOption);

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  resizeObserver = null;
  chartInstance?.dispose();
  chartInstance = null;
});
</script>

<template>
  <AppCard padding="sm" class="relative group" :class="props.wide && 'lg:col-span-2'">
    <select
      :value="props.range"
      class="absolute top-6 right-16 z-10 bg-background border border-input text-xs text-secondary-foreground px-2 py-1 rounded outline-none"
      @change="emit('update:range', Number(($event.target as HTMLSelectElement).value))"
    >
      <option v-for="r in CHART_TIME_RANGES" :key="r.value" :value="r.value">{{ r.label }}</option>
    </select>
    <div ref="chartHost" class="h-80 w-full" />
  </AppCard>
</template>
