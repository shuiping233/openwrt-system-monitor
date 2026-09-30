<script setup lang="ts">
import type { EChartsOption } from "echarts";
import VChart from "vue-echarts";
import { TimeRanges } from "../../model";
import AppCard from "./AppCard.vue";

const props = defineProps<{
  option: EChartsOption;
  range: number;
  wide?: boolean;
}>();

const emit = defineEmits<{ "update:range": [value: number] }>();
</script>

<template>
  <AppCard padding="sm" class="relative group" :class="props.wide && 'lg:col-span-2'">
    <select
      :value="props.range"
      class="absolute top-6 right-16 z-10 bg-background border border-input text-xs text-secondary-foreground px-2 py-1 rounded outline-none opacity-100 transition-opacity"
      @change="emit('update:range', Number(($event.target as HTMLSelectElement).value))"
    >
      <option v-for="r in TimeRanges" :key="r.value" :value="r.value">{{ r.label }}</option>
    </select>
    <v-chart :option="props.option" :autoresize="true" class="h-80" />
  </AppCard>
</template>
