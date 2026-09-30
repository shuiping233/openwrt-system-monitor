<script setup lang="ts">
import { cardBase, cardHover, cn } from "../../lib/ui";

const props = defineProps<{ hover?: boolean }>();
</script>

<template>
  <div :class="cn(cardBase, props.hover && cardHover)">
    <slot />
  </div>
</template>
