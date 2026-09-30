<script setup lang="ts">
import { cn, inputBase } from "../../lib/ui";

const props = defineProps<{ size?: "sm" | "md"; as?: "input" | "select" }>();

const sizeClass = {
  sm: "px-2 py-1",
  md: "px-3 py-1.5",
};
</script>

<template>
  <component
    :is="props.as ?? 'input'"
    :class="cn(inputBase, 'text-xs', sizeClass[props.size ?? 'sm'])"
  >
    <slot />
  </component>
</template>
