<script setup lang="ts">
import { cardBase, cardHover, cn } from "../../lib/ui";

const props = withDefaults(defineProps<{ hover?: boolean; padding?: "sm" | "md" | "lg" }>(), {
  hover: false,
  padding: "md",
});

const paddingClass = {
  sm: "p-4",
  md: "p-5",
  lg: "p-6",
};
</script>

<template>
  <div :class="cn(cardBase, paddingClass[props.padding], props.hover && cardHover)">
    <slot />
  </div>
</template>
