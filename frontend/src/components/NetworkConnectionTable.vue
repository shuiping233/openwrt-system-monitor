<script setup lang="ts">
import type { AggregationTrafficMetric, NetworkConnectionMetric } from "../api/types";
import AggregationTrafficTable from "./network/AggregationTrafficTable.vue";
import ConnectionListTable from "./network/ConnectionListTable.vue";
import ConnectionStatsCards from "./network/ConnectionStatsCards.vue";

defineProps<{
  connectionData: NetworkConnectionMetric | null;
  aggregationData: AggregationTrafficMetric | null;
}>();
</script>

<template>
  <div class="flex flex-col h-full space-y-6">
    <ConnectionStatsCards :counts="connectionData?.counts" />
    <AggregationTrafficTable :aggregation-data="aggregationData" />
    <ConnectionListTable :connections="connectionData?.connections ?? []" />
  </div>
</template>
