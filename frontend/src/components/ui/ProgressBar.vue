<script setup lang="ts">
import { computed } from "vue";
import { cn } from "../../lib/ui";

const props = withDefaults(
  defineProps<{
    value: number;
    max?: number;
    size?: "sm" | "md";
    track?: "secondary" | "background";
    tone?: "primary" | "violet" | "cyan";
  }>(),
  { max: 100, size: "sm", track: "secondary", tone: "primary" },
);

const sizeClass = {
  sm: "h-1",
  md: "h-1.5",
};

const trackClass = {
  secondary: "bg-secondary",
  background: "bg-background",
};

const toneClass = {
  primary: "bg-chart-2",
  violet: "bg-chart-5",
  cyan: "bg-chart-7",
};

const percent = computed(() => {
  if (!Number.isFinite(props.value) || !Number.isFinite(props.max) || props.max <= 0) {
    return "0%";
  }
  const ratio = Math.min(100, Math.max(0, (props.value / props.max) * 100));
  return `${ratio}%`;
});
</script>

<template>
  <div :class="cn(sizeClass[props.size], 'rounded-full overflow-hidden', trackClass[props.track])">
    <div
      :class="cn('h-full w-[var(--progress)] transition-all duration-500', toneClass[props.tone])"
      :style="{ '--progress': percent }"
    />
  </div>
</template>
