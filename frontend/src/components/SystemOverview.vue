<script setup lang="ts">
import type { DynamicMetric, StaticMetric } from "../api/types";
import CpuSection from "./overview/CpuSection.vue";
import NetworkSection from "./overview/NetworkSection.vue";
import OverviewSummaryCards from "./overview/OverviewSummaryCards.vue";
import StorageSection from "./overview/StorageSection.vue";
import SystemInfoSection from "./overview/SystemInfoSection.vue";

defineProps<{
  dynamic: DynamicMetric | null;
  staticInfo: StaticMetric | null;
}>();
</script>

<template>
  <div>
    <OverviewSummaryCards :dynamic="dynamic" :static-info="staticInfo" />
    <StorageSection :storage="dynamic?.storage" />
    <CpuSection :cpu="dynamic?.cpu" />
    <NetworkSection :dynamic-network="dynamic?.network" :static-network="staticInfo?.network" />
    <SystemInfoSection :system="staticInfo?.system" />
  </div>
</template>
