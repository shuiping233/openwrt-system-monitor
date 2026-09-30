<script setup lang="ts">
import { badgeBase } from "../../lib/ui";
</script>

<template>
  <span :class="badgeBase">
    <slot />
  </span>
</template>
