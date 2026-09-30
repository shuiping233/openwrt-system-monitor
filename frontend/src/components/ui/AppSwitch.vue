<script setup lang="ts">
import { cn, switchThumb, switchTrack } from "../../lib/ui";

const props = defineProps<{ modelValue: boolean; tone?: "primary" | "up" }>();
const emit = defineEmits<{ "update:modelValue": [value: boolean] }>();

const toneClass = {
  primary: "bg-primary",
  up: "bg-up-strong",
};
</script>

<template>
  <button
    type="button"
    :class="cn(switchTrack, props.modelValue ? toneClass[props.tone ?? 'primary'] : 'bg-input')"
    @click="emit('update:modelValue', !props.modelValue)"
  >
    <span :class="cn(switchThumb, props.modelValue ? 'translate-x-6' : 'translate-x-1')" />
  </button>
</template>
