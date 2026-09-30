<script setup lang="ts">
import { cn, inputBase } from "../../lib/ui";

const props = defineProps<{
  size?: "sm" | "md";
  as?: "input" | "select";
  surface?: "background" | "card";
}>();

const sizeClass = {
  sm: "px-2 py-1",
  md: "px-3 py-1.5",
};

const surfaceClass = {
  background: "bg-background",
  card: "bg-card",
};
</script>

<template>
  <component
    :is="props.as ?? 'input'"
    :class="
      cn(
        inputBase,
        'text-xs',
        sizeClass[props.size ?? 'sm'],
        surfaceClass[props.surface ?? 'background'],
      )
    "
  >
    <slot />
  </component>
</template>
