<script setup lang="ts">
import { cardBase, cardHover, cn } from "../../lib/ui";

const props = withDefaults(
  defineProps<{
    hover?: boolean;
    padding?: "sm" | "md" | "lg";
    accent?: "info" | "violet" | "foreground";
  }>(),
  {
    hover: false,
    padding: "md",
  },
);

const paddingClass = {
  sm: "p-4",
  md: "p-5",
  lg: "p-6",
};

const accentClass = {
  info: "border-t-4 border-t-info",
  violet: "border-t-4 border-t-chart-accent-violet",
  foreground: "border-t-4 border-t-foreground",
};
</script>

<template>
  <div
    :class="
      cn(
        cardBase,
        paddingClass[props.padding],
        props.accent && accentClass[props.accent],
        props.hover && cardHover,
      )
    "
  >
    <slot />
  </div>
</template>
