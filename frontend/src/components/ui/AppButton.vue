<script setup lang="ts">
import {
  buttonBase,
  buttonSizes,
  buttonVariants,
  cn,
  type ButtonSize,
  type ButtonVariant,
} from "../../lib/ui";

const props = defineProps<{
  variant?: ButtonVariant;
  size?: ButtonSize;
  disabled?: boolean;
}>();
</script>

<template>
  <button
    type="button"
    :disabled="props.disabled"
    :class="
      cn(buttonBase, buttonVariants[props.variant ?? 'default'], buttonSizes[props.size ?? 'sm'])
    "
  >
    <slot />
  </button>
</template>
