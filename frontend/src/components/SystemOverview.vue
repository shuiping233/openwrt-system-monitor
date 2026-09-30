<script setup lang="ts">
import { reactive } from "vue";
import type { DynamicApiResponse, StaticApiResponse } from "../model";
import { formatMetric, formatValue } from "../utils/convert";
import SectionHeader from "./ui/SectionHeader.vue";
import ProgressBar from "./ui/ProgressBar.vue";
import AppCard from "./ui/AppCard.vue";

// 定义组件接收的 props
interface Props {
  data: {
    dynamic: DynamicApiResponse;
    static: StaticApiResponse;
  };
}

const props = defineProps<Props>();

// 定义折叠面板状态
const uiState = reactive({
  accordions: {
    storage: true,
    cpu: true,
    network: true,
    sysinfo: true,
  },
});
</script>

<template>
  <div>
    <!-- 1. Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5 mb-10">
      <AppCard hover
        v-if="data.dynamic.cpu?.total?.usage"
        class="p-5"
      >
        <div class="text-muted-foreground text-sm flex justify-between">
          CPU 总使用率
          <span class="text-muted-foreground text-sm text-right">CPU 温度</span>
        </div>
        <div class="flex justify-between items-baseline mt-1">
          <!-- 左侧：CPU使用率百分比 -->
          <div class="text-xl font-bold">
            {{
              formatMetric(data.dynamic.cpu.total.usage.value, data.dynamic.cpu.total.usage.unit)
            }}
          </div>

          <!-- 右侧：CPU温度 -->
          <div v-if="data.dynamic.cpu?.total?.temperature" class="text-right">
            <div class="text-xl font-bold">
              <span
                :class="{
                  'text-white': data.dynamic.cpu.total.temperature.value < 65,
                  'text-up-foreground':
                    data.dynamic.cpu.total.temperature.value >= 65 &&
                    data.dynamic.cpu.total.temperature.value < 80,
                  'text-destructive-soft': data.dynamic.cpu.total.temperature.value >= 80,
                }"
              >
                {{
                  formatValue(
                    data.dynamic.cpu.total.temperature.value,
                    data.dynamic.cpu.total.temperature.unit,
                  )
                }}
              </span>
              <span class="text-muted-foreground text-sm ml-1">{{
                data.dynamic.cpu.total.temperature.unit
              }}</span>
            </div>
          </div>
        </div>

        <!-- CPU 使用率进度条 -->
        <ProgressBar class="mt-3" tone="violet" :value="data.dynamic.cpu.total.usage.value" />
      </AppCard>

      <!-- Memory -->
      <AppCard hover
        v-if="data.dynamic.memory?.used_percent"
        class="p-5"
      >
        <div class="text-muted-foreground text-sm mb-1">内存使用率</div>

        <div class="flex justify-between items-baseline mt-1">
          <!-- 左侧：百分比 -->
          <div class="text-xl font-bold">
            {{
              formatMetric(
                data.dynamic.memory.used_percent.value,
                data.dynamic.memory.used_percent.unit,
              )
            }}
          </div>

          <!-- 右侧：具体使用量 -->
          <div class="text-right">
            <span class="font-bold">{{
              formatMetric(data.dynamic.memory.used.value, data.dynamic.memory.used.unit)
            }}</span>
            <span class="text-muted-foreground mx-1">/</span>
            <span class="font-bold">{{
              formatMetric(data.dynamic.memory.total.value, data.dynamic.memory.total.unit)
            }}</span>
          </div>
        </div>

        <ProgressBar class="mt-3" :value="data.dynamic.memory.used_percent.value" />
      </AppCard>

      <!-- Network In -->
      <AppCard
        v-if="
          data.dynamic.network?.['pppoe-wan']?.incoming ||
          data.dynamic.network?.['pppoe-wan']?.outgoing
        "
        class="p-5"
      >
        <div class="flex flex-col">
          <div class="text-muted-foreground text-sm mb-2">网络流量 (pppoe-wan)</div>

          <div
            v-if="data.dynamic.network?.['pppoe-wan']?.outgoing"
            class="flex items-center justify-between"
          >
            <div class="text-up">↑ 上行</div>
            <div class="text-xl font-bold font-mono text-up">
              {{
                formatMetric(
                  data.dynamic.network["pppoe-wan"].outgoing.value,
                  data.dynamic.network["pppoe-wan"].outgoing.unit,
                )
              }}
            </div>
          </div>

          <div
            v-if="data.dynamic.network?.['pppoe-wan']?.incoming"
            class="flex items-center justify-between mb-1"
          >
            <div class="text-down">↓ 下行</div>
            <div class="text-xl font-bold font-mono text-down">
              {{
                formatMetric(
                  data.dynamic.network["pppoe-wan"].incoming.value,
                  data.dynamic.network["pppoe-wan"].incoming.unit,
                )
              }}
            </div>
          </div>
        </div>
      </AppCard>

      <AppCard
        v-if="
          data.dynamic.network?.['pppoe-wan']?.incoming ||
          data.dynamic.network?.['pppoe-wan']?.outgoing
        "
        class="p-5"
      >
        <div class="text-muted-foreground text-sm mb-2">总网卡流量</div>
        <div
          v-if="data.dynamic.network?.['pppoe-wan']?.outgoing"
          class="flex items-center justify-between"
        >
          <div class="text-up">↑ 上行</div>
          <div class="text-xl font-bold font-mono text-up">
            {{
              formatMetric(
                data.dynamic.network.total.incoming.value,
                data.dynamic.network.total.incoming.unit,
              )
            }}
          </div>
        </div>

        <div
          v-if="data.dynamic.network?.['pppoe-wan']?.incoming"
          class="flex items-center justify-between mb-1"
        >
          <div class="text-down">↓ 下行</div>
          <div class="text-xl font-bold font-mono text-down">
            {{
              formatMetric(
                data.dynamic.network.total.outgoing.value,
                data.dynamic.network.total.outgoing.unit,
              )
            }}
          </div>
        </div>
      </AppCard>

      <!-- System Info (Smaller cards) -->
      <AppCard
        v-if="data.dynamic.system?.uptime"
        class="p-5 flex items-center justify-between"
      >
        <div class="text-muted-foreground text-sm">运行时间</div>
        <div class="text-lg font-bold">{{ data.dynamic.system.uptime }}</div>
      </AppCard>
      <AppCard
        v-if="data.static.system?.hostname"
        class="p-5 flex items-center justify-between"
      >
        <div class="text-muted-foreground text-sm">主机名</div>
        <div class="text-lg font-bold font-mono">{{ data.static.system.hostname }}</div>
      </AppCard>
    </div>

    <!-- 2. Detailed Sections (Accordions with Cards) -->

    <!-- Storage -->
    <div v-if="data.dynamic.storage">
      <SectionHeader v-model="uiState.accordions.storage">存储详情</SectionHeader>
      <div
        v-show="uiState.accordions.storage"
        class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5"
      >
        <AppCard hover
          v-for="(dev, name) in data.dynamic.storage"
          :key="name"
          class="p-5"
        >
          <div class="flex justify-between items-center mb-4">
            <span class="text-xl font-bold">{{ name }}</span>
            <span class="bg-secondary px-2 py-0.5 rounded text-xs font-mono text-secondary-foreground"
              >{{ formatValue(dev.used_percent.value, dev.used_percent.unit) }}%</span
            >
          </div>
          <div class="grid grid-cols-3 gap-2 text-sm mb-3">
            <div>
              <span class="text-subtle-foreground">读:</span>
              {{ formatValue(dev.read.value, dev.read.unit) }}
              <span class="font-mono text-card-foreground"> {{ dev.read.unit }}</span>
            </div>
            <div>
              <span class="text-subtle-foreground">写:</span>
              {{ formatValue(dev.write.value, dev.write.unit) }}
              <span class="font-mono text-card-foreground"> {{ dev.write.unit }}</span>
            </div>
            <div><span class="text-subtle-foreground"></span></div>
            <div>
              <span class="text-subtle-foreground">使用量:</span>
              <span class="font-mono">{{
                formatMetric(dev.used_percent.value, dev.used_percent.unit)
              }}</span>
            </div>
            <div>
              <span class="text-subtle-foreground">总容量:</span>
              <span class="font-mono">{{ formatMetric(dev.total.value, dev.total.unit) }}</span>
            </div>
            <div>
              <span class="text-subtle-foreground">已用:</span>
              <span class="font-mono">{{ formatMetric(dev.used.value, dev.used.unit) }}</span>
            </div>
          </div>
          <ProgressBar
            class="mt-2"
            size="md"
            track="background"
            tone="cyan"
            :value="dev.used_percent.value"
          />
        </AppCard>
      </div>
    </div>

    <!-- CPU -->
    <div v-if="data.dynamic.cpu" class="mt-8">
      <SectionHeader v-model="uiState.accordions.cpu">CPU 核心详情</SectionHeader>
      <div
        v-show="uiState.accordions.cpu"
        class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5"
      >
        <AppCard hover
          v-for="(core, name) in data.dynamic.cpu"
          :key="name"
          class="p-5"
        >
          <div class="flex justify-between mb-2">
            <span class="text-lg font-bold">{{ name }}</span>
            <span class="text-lg font-bold"
              >{{ formatValue(core.usage.value, core.usage.unit) }}%</span
            >
          </div>
          <ProgressBar
            class="mb-2"
            size="md"
            track="background"
            tone="violet"
            :value="core.usage.value"
          />
          <div v-if="core.temperature.value > 0" class="text-xs text-subtle-foreground mt-2">
            温度: {{ formatValue(core.temperature.value, core.temperature.unit) }}°C
          </div>
        </AppCard>
      </div>
    </div>

    <!-- Network Interfaces -->
    <div v-if="data.dynamic.network || data.static.network" class="mt-8">
      <SectionHeader v-model="uiState.accordions.network">网络配置详情</SectionHeader>
      <div
        v-show="uiState.accordions.network"
        class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5"
      >
        <!-- total netowrk device io -->
        <AppCard hover
          v-if="data.dynamic.network?.total"
          class="p-5"
        >
          <h3 class="text-lg font-bold mb-4">总网卡流量</h3>
          <div class="flex justify-between items-center">
            <div class="text-xl font-bold font-mono text-down">
              ↓
              {{
                formatMetric(
                  data.dynamic.network.total.incoming.value,
                  data.dynamic.network.total.incoming.unit,
                )
              }}
            </div>
            <div class="text-xl font-bold font-mono text-up">
              ↑
              {{
                formatMetric(
                  data.dynamic.network.total.outgoing.value,
                  data.dynamic.network.total.outgoing.unit,
                )
              }}
            </div>
          </div>
        </AppCard>

        <!-- IO Cards -->
        <template v-for="(net, iface) in data.dynamic.network" :key="'io-' + iface">
          <AppCard hover
            v-if="iface !== 'total'"
            class="p-5"
          >
            <h3 class="text-lg font-bold mb-4">
              {{ iface }} <span class="text-subtle-foreground text-sm font-normal">IO</span>
            </h3>
            <div class="flex justify-between items-center">
              <div class="text-xl font-bold font-mono text-down">
                ↓ {{ formatMetric(net.incoming.value, net.incoming.unit) }}
              </div>
              <div class="text-xl font-bold font-mono text-up">
                ↑ {{ formatMetric(net.outgoing.value, net.outgoing.unit) }}
              </div>
            </div>
          </AppCard>
        </template>
        <!-- IP Cards -->
        <template v-for="(info, iface) in data.static.network" :key="'ip-' + iface">
          <AppCard hover
            v-if="iface !== 'global' && iface !== 'lo'"
            class="p-5"
          >
            <h3 class="text-lg font-bold mb-3">
              {{ iface }} <span class="text-subtle-foreground text-sm font-normal">IP</span>
            </h3>
            <div class="text-sm font-mono wrap-break-word space-y-1">
              <div v-for="ip in info.ipv4" :key="ip" class="text-card-foreground">{{ ip }}</div>
              <div v-for="ip in info.ipv6" :key="ip" class="text-card-foreground text-xs">{{ ip }}</div>
            </div>
          </AppCard>
        </template>
        <!-- Gateway -->
        <AppCard
          v-if="
            data.static.network?.global?.gateway && data.static.network.global.gateway !== 'unknown'
          "
          class="p-5 flex flex-col justify-center"
        >
          <h3 class="text-muted-foreground text-sm mb-2">网关</h3>
          <div class="text-2xl font-bold font-mono">{{ data.static.network.global.gateway }}</div>
        </AppCard>
        <!-- DNS -->
        <AppCard
          v-if="data.static.network?.global?.dns && data.static.network.global.dns.length > 0"
          class="p-5 flex flex-col justify-center"
        >
          <h3 class="text-muted-foreground text-sm mb-2">DNS</h3>
          <template v-for="dns in data.static.network.global.dns" :key="dns">
            <div class="text-2xl font-bold font-mono">{{ dns }}</div>
          </template>
        </AppCard>
      </div>
    </div>

    <!-- System Info -->
    <div v-if="data.static.system" class="mt-8">
      <SectionHeader v-model="uiState.accordions.sysinfo">系统信息详情</SectionHeader>
      <AppCard
        v-show="uiState.accordions.sysinfo"
        class="p-6"
      >
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-6 gap-6">
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">OS:</span>
            <span class="font-medium">{{ data.static.system.os }}</span>
          </div>
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">Hostname:</span>
            <span class="font-medium">{{ data.static.system.hostname }}</span>
          </div>
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">Kernel:</span>
            <span class="font-medium">{{ data.static.system.kernel }}</span>
          </div>
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">Device:</span>
            <span class="font-medium">{{ data.static.system.device_name }}</span>
          </div>
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">Arch:</span>
            <span class="font-medium">{{ data.static.system.arch }}</span>
          </div>
          <div>
            <span class="text-subtle-foreground block text-sm mb-1">Timezone:</span>
            <span class="font-medium">{{ data.static.system.timezone }}</span>
          </div>
        </div>
      </AppCard>
    </div>
  </div>
</template>

<style></style>
