<script setup lang="ts">
import { computed } from "vue";
import type {
  InterfaceRole,
  NetworkInterfaceIoMetric,
  NetworkMetric,
  StaticNetworkInterfaceMetric,
  StaticNetworkMetric,
} from "../../api/types";
import { useSettings } from "../../composables/useSettings";
import { cn, metricSubValue } from "../../lib/ui";
import { formatMetricUnit } from "../../utils/convert";
import AppBadge from "../ui/AppBadge.vue";
import AppCard from "../ui/AppCard.vue";
import SectionHeader from "../ui/SectionHeader.vue";

const props = defineProps<{
  dynamicNetwork?: NetworkMetric;
  staticNetwork?: StaticNetworkMetric;
}>();

const { getAccordion, setAccordion } = useSettings();
const isOpen = () => getAccordion("overview_network", true);

interface MergedInterfaceCard {
  name: string;
  role: InterfaceRole;
  io?: NetworkInterfaceIoMetric;
  staticInfo?: StaticNetworkInterfaceMetric;
}

const rolePriority: Record<InterfaceRole, number> = {
  wan: 0,
  lan: 1,
  other: 2,
  virtual: 3,
};

const roleLabel: Record<InterfaceRole, string> = {
  wan: "WAN",
  lan: "LAN",
  virtual: "虚拟",
  other: "其他",
};

const mergedInterfaces = computed<MergedInterfaceCard[]>(() => {
  const map = new Map<string, MergedInterfaceCard>();

  for (const io of props.dynamicNetwork?.interfaces ?? []) {
    map.set(io.name, { name: io.name, role: io.role, io });
  }
  for (const st of props.staticNetwork?.interfaces ?? []) {
    const existing = map.get(st.name);
    if (existing) {
      existing.staticInfo = st;
      existing.role = st.role;
    } else {
      map.set(st.name, { name: st.name, role: st.role, staticInfo: st });
    }
  }

  return [...map.values()].sort((a, b) => {
    const diff = rolePriority[a.role] - rolePriority[b.role];
    return diff !== 0 ? diff : a.name.localeCompare(b.name);
  });
});
</script>

<template>
  <section v-if="dynamicNetwork || staticNetwork" class="mt-8">
    <SectionHeader
      :model-value="isOpen()"
      @update:model-value="setAccordion('overview_network', $event)"
    >
      网络接口与配置
    </SectionHeader>
    <div v-show="isOpen()" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      <!-- 全局网络摘要（Gateway / DNS / 角色清单） -->
      <AppCard v-if="staticNetwork?.global" hover>
        <div class="flex justify-between items-center mb-3">
          <h3 class="text-base font-bold">全局网络路由</h3>
          <AppBadge>Global</AppBadge>
        </div>
        <div class="space-y-2 text-sm">
          <div class="flex justify-between gap-2">
            <span class="text-subtle-foreground shrink-0">默认网关:</span>
            <span :class="cn(metricSubValue, 'text-card-foreground')">
              {{ staticNetwork.global.gateway || "--" }}
            </span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-subtle-foreground shrink-0">WAN 接口:</span>
            <span :class="cn(metricSubValue, 'text-up-foreground text-right')">
              {{ staticNetwork.global.wan_interfaces.join(", ") || "--" }}
            </span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-subtle-foreground shrink-0">LAN 接口:</span>
            <span :class="cn(metricSubValue, 'text-down-foreground text-right')">
              {{ staticNetwork.global.lan_interfaces.join(", ") || "--" }}
            </span>
          </div>
          <div v-if="staticNetwork.global.dns.length > 0" class="flex justify-between gap-2">
            <span class="text-subtle-foreground shrink-0">DNS:</span>
            <span :class="cn(metricSubValue, 'text-card-foreground text-right')">
              {{ staticNetwork.global.dns.join(", ") }}
            </span>
          </div>
        </div>
      </AppCard>

      <!-- 单接口整合卡片：IO + IP + 角色 -->
      <AppCard v-for="item in mergedInterfaces" :key="item.name" hover>
        <div class="flex items-center justify-between gap-2 mb-3">
          <h3 class="text-base font-bold font-mono">{{ item.name }}</h3>
          <div class="flex items-center gap-1.5">
            <AppBadge v-if="item.staticInfo?.is_default_route">默认路由</AppBadge>
            <AppBadge v-if="item.staticInfo?.is_bridge">网桥</AppBadge>
            <AppBadge>{{ roleLabel[item.role] }}</AppBadge>
          </div>
        </div>

        <div v-if="item.io" class="flex justify-between items-center mb-3">
          <span :class="cn(metricSubValue, 'text-down')"
            >↓ {{ formatMetricUnit(item.io.incoming) }}</span
          >
          <span :class="cn(metricSubValue, 'text-up')"
            >↑ {{ formatMetricUnit(item.io.outgoing) }}</span
          >
        </div>

        <div
          v-if="
            item.staticInfo && (item.staticInfo.ipv4.length > 0 || item.staticInfo.ipv6.length > 0)
          "
          class="font-mono wrap-break-word space-y-1 pt-2 border-t border-border"
        >
          <div
            v-for="ip in item.staticInfo.ipv4"
            :key="ip"
            class="text-sm tabular-nums text-card-foreground"
          >
            {{ ip }}
          </div>
          <div v-for="ip in item.staticInfo.ipv6" :key="ip" class="text-xs text-muted-foreground">
            {{ ip }}
          </div>
        </div>
      </AppCard>
    </div>
  </section>
</template>
