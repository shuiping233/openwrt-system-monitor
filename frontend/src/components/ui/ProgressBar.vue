<script setup lang="ts">
import { cn } from "../../lib/ui";

const props = withDefaults(
  defineProps<{
    value: number;
    max?: number;
    track?: "secondary" | "background";
    tone?: "primary" | "violet" | "cyan";
  }>(),
  { max: 100, track: "secondary", tone: "primary" },
);

const trackClass = {
  secondary: "bg-secondary",
  background: "bg-background",
};

const toneClass = {
  primary: "bg-chart-1",
  violet: "bg-chart-3",
  cyan: "bg-chart-4",
};

const percent = `${Math.min(100, Math.max(0, (props.value / props.max) * 100))}%`;
</script>

<template>
  <div :class="cn('h-1 rounded-full overflow-hidden', trackClass[props.track])">
    <div
      :class="cn('h-full w-[var(--progress)] transition-all duration-500', toneClass[props.tone])"
      :style="{ '--progress': percent }"
    />
  </div>
</template>
