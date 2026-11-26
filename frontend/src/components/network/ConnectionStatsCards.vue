<script setup lang="ts">
import type { NetworkConnectionCounts } from "../../api/types";
import AppCard from "../ui/AppCard.vue";

defineProps<{
  counts?: NetworkConnectionCounts;
}>();
</script>

<template>
  <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
    <AppCard accent="info" class="flex items-center justify-between">
      <div>
        <div class="text-muted-foreground text-sm">TCP 连接</div>
        <div class="text-3xl font-bold font-mono">{{ counts?.tcp ?? 0 }}</div>
      </div>
      <div class="text-info/20 text-4xl font-bold">T</div>
    </AppCard>
    <AppCard accent="violet" class="flex items-center justify-between">
      <div>
        <div class="text-muted-foreground text-sm">UDP 连接</div>
        <div class="text-3xl font-bold font-mono">{{ counts?.udp ?? 0 }}</div>
      </div>
      <div class="text-chart-accent-violet/20 text-4xl font-bold">U</div>
    </AppCard>
    <AppCard accent="foreground" class="flex items-center justify-between">
      <div>
        <div class="text-muted-foreground text-sm">其他连接</div>
        <div class="text-3xl font-bold font-mono">{{ counts?.other ?? 0 }}</div>
      </div>
      <div class="text-foreground/20 text-4xl font-bold">?</div>
    </AppCard>
  </div>
</template>
