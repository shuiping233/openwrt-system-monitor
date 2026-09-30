<script setup lang="ts">
import { collapseIcon, cn, sectionHeaderBase, sectionTitle } from "../../lib/ui";

const props = defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ "update:modelValue": [value: boolean] }>();
</script>

<template>
  <div :class="sectionHeaderBase" @click="emit('update:modelValue', !props.modelValue)">
    <h3 :class="sectionTitle">
      <slot />
    </h3>
    <span :class="cn(collapseIcon, props.modelValue && 'rotate-180')">▼</span>
  </div>
</template>
