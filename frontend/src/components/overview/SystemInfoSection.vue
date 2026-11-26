<script setup lang="ts">
import type { StaticSystemMetric } from "../../api/types";
import { useSettings } from "../../composables/useSettings";
import AppCard from "../ui/AppCard.vue";
import SectionHeader from "../ui/SectionHeader.vue";

defineProps<{
  system?: StaticSystemMetric;
}>();

const { getAccordion, setAccordion } = useSettings();
const isOpen = () => getAccordion("overview_sysinfo", true);
</script>

<template>
  <section v-if="system" class="mt-8">
    <SectionHeader
      :model-value="isOpen()"
      @update:model-value="setAccordion('overview_sysinfo', $event)"
    >
      系统信息详情
    </SectionHeader>
    <AppCard v-show="isOpen()" padding="lg">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-6 gap-6 text-sm">
        <div>
          <span class="text-subtle-foreground block mb-1">OS</span>
          <span class="font-medium">{{ system.os || "--" }}</span>
        </div>
        <div>
          <span class="text-subtle-foreground block mb-1">Hostname</span>
          <span class="font-medium font-mono">{{ system.hostname || "--" }}</span>
        </div>
        <div>
          <span class="text-subtle-foreground block mb-1">Kernel</span>
          <span class="font-medium font-mono">{{ system.kernel || "--" }}</span>
        </div>
        <div>
          <span class="text-subtle-foreground block mb-1">Device</span>
          <span class="font-medium">{{ system.device_name || "--" }}</span>
        </div>
        <div>
          <span class="text-subtle-foreground block mb-1">Arch</span>
          <span class="font-medium font-mono">{{ system.arch || "--" }}</span>
        </div>
        <div>
          <span class="text-subtle-foreground block mb-1">Timezone</span>
          <span class="font-medium font-mono">{{ system.timezone || "--" }}</span>
        </div>
      </div>
    </AppCard>
  </section>
</template>
