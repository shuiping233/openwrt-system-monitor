<script setup lang="ts">
import {
  FlexRender,
  createColumnHelper,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useVueTable,
  type PaginationState,
  type SortingState,
} from "@tanstack/vue-table";
import dayjs from "dayjs";
import { computed, h, nextTick, onUnmounted, ref, watch } from "vue";
import {
  IP_ADDRESS_TYPES,
  type AggregationTrafficMetric,
  type IpAddressType,
} from "../../api/types";
import { useDnsResolver } from "../../composables/useDnsResolver";
import { useSettings } from "../../composables/useSettings";
import {
  checkboxBase,
  cn,
  metricSubValue,
  metricTableCell,
  throughputToneClass,
} from "../../lib/ui";
import { formatDataBytes, formatIOBytes, formatMetric } from "../../utils/convert";
import PaginationControls from "../PaginationControls.vue";
import AppBadge from "../ui/AppBadge.vue";
import SectionHeader from "../ui/SectionHeader.vue";
import {
  formatIpDisplay,
  summarizeAggregationRows,
  toAggregationRow,
  type AggregationRow,
  type AggregationTotals,
} from "./networkHelpers";

const props = defineProps<{
  aggregationData: AggregationTrafficMetric | null;
}>();

const { settings, setConfig, getAccordion, setAccordion } = useSettings();
const { getCachedHostname, needsLookup, resolveIps, isQuerying } = useDnsResolver();

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];
const TAB_LABELS: Record<IpAddressType, string> = {
  lan: "局域网IP",
  wan: "外网IP",
  unknown: "未知IP",
};

const savedTab = settings.accordions.aggregation_active_tab;
const activeTab = ref<IpAddressType>(
  typeof savedTab === "string" && IP_ADDRESS_TYPES.includes(savedTab as IpAddressType)
    ? (savedTab as IpAddressType)
    : "lan",
);

const globalFilter = ref("");
const sorting = ref<SortingState>([{ id: "totalThroughput", desc: true }]);

const initialSize = settings.aggregation_table_page_size || PAGE_SIZE_OPTIONS[0];
const isCustomPageSize = ref(!PAGE_SIZE_OPTIONS.includes(initialSize));
const customPageSize = ref(isCustomPageSize.value ? String(initialSize) : "");
const pageInputValue = ref("1");

const pagination = ref<PaginationState>({
  pageIndex: 0,
  pageSize: initialSize,
});

const enableDns = computed({
  get: () => settings.enable_dns_query_aggregation,
  set: (value: boolean) => setConfig("enable_dns_query_aggregation", value),
});

const isOpen = computed({
  get: () => getAccordion("network_aggregation", true),
  set: (value: boolean) => setAccordion("network_aggregation", value),
});

const allRows = computed<AggregationRow[]>(() =>
  (props.aggregationData?.details ?? []).map(toAggregationRow),
);

const groupCounts = computed<Record<IpAddressType, number>>(() => {
  const counts: Record<IpAddressType, number> = { lan: 0, wan: 0, unknown: 0 };
  for (const row of allRows.value) {
    counts[row.ipType] = (counts[row.ipType] ?? 0) + 1;
  }
  return counts;
});

const activeGroupRows = computed(() =>
  allRows.value.filter((row) => row.ipType === activeTab.value),
);

const captureStartTime = computed(() => {
  const iso = props.aggregationData?.capture_start_at;
  if (!iso) return "--";
  const parsed = dayjs(iso);
  return parsed.isValid() ? parsed.format("YYYY-MM-DD HH:mm:ss") : iso;
});

const columnHelper = createColumnHelper<AggregationRow>();

const columns = [
  columnHelper.accessor("ip", {
    id: "ip",
    header: "IP 地址",
    cell: (info) => {
      const row = info.row.original;
      const host = getCachedHostname(row.ip);
      const display = formatIpDisplay(row.ip, row.ipFamily, host, true);
      return h(
        "span",
        { class: cn(metricTableCell, "text-secondary-foreground"), title: row.ip },
        display,
      );
    },
  }),
  columnHelper.accessor("totalThroughputBytes", {
    id: "totalThroughput",
    header: "总实时速率",
    cell: (info) => {
      const m = info.row.original.totalThroughput;
      return h(
        "span",
        { class: cn(metricTableCell, "text-card-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("uploadThroughputBytes", {
    id: "uploadThroughput",
    header: "实时上行",
    cell: (info) => {
      const m = info.row.original.uploadThroughput;
      return h(
        "span",
        { class: cn(metricTableCell, "text-up-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("downloadThroughputBytes", {
    id: "downloadThroughput",
    header: "实时下行",
    cell: (info) => {
      const m = info.row.original.downloadThroughput;
      return h(
        "span",
        { class: cn(metricTableCell, "text-down-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("totalTrafficBytes", {
    id: "totalTraffic",
    header: "累计上下行流量",
    cell: (info) => {
      const m = info.row.original.totalTraffic;
      return h(
        "span",
        { class: cn(metricTableCell, "text-card-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("totalUploadBytes", {
    id: "totalUpload",
    header: "累计上行流量",
    cell: (info) => {
      const m = info.row.original.totalUpload;
      return h(
        "span",
        { class: cn(metricTableCell, "text-up-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("totalDownloadBytes", {
    id: "totalDownload",
    header: "累计下行流量",
    cell: (info) => {
      const m = info.row.original.totalDownload;
      return h(
        "span",
        { class: cn(metricTableCell, "text-down-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor((row) => row.uploadPkts.value, {
    id: "uploadPkts",
    header: "每秒上行包数",
    cell: (info) => {
      const m = info.row.original.uploadPkts;
      return h(
        "span",
        { class: cn(metricTableCell, "text-up-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor((row) => row.downloadPkts.value, {
    id: "downloadPkts",
    header: "每秒下行包数",
    cell: (info) => {
      const m = info.row.original.downloadPkts;
      return h(
        "span",
        { class: cn(metricTableCell, "text-down-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor((row) => row.totalPkts.value, {
    id: "totalPkts",
    header: "每秒总数据包数",
    cell: (info) => {
      const m = info.row.original.totalPkts;
      return h(
        "span",
        { class: cn(metricTableCell, "text-card-foreground") },
        formatMetric(m.value, m.unit),
      );
    },
  }),
  columnHelper.accessor("tcpCount", {
    id: "tcp",
    header: "TCP 活跃流数",
    cell: (info) => h("span", { class: cn(metricTableCell, "text-info") }, String(info.getValue())),
  }),
  columnHelper.accessor("udpCount", {
    id: "udp",
    header: "UDP 活跃流数",
    cell: (info) =>
      h(
        "span",
        { class: cn(metricTableCell, "text-chart-accent-violet") },
        String(info.getValue()),
      ),
  }),
  columnHelper.accessor("otherCount", {
    id: "other",
    header: "其他活跃流数",
    cell: (info) =>
      h("span", { class: cn(metricTableCell, "text-card-foreground") }, String(info.getValue())),
  }),
];

const table = useVueTable({
  data: activeGroupRows,
  columns,
  getRowId: (row) => `${row.ipType}:${row.ip}`,
  getCoreRowModel: getCoreRowModel(),
  getSortedRowModel: getSortedRowModel(),
  getFilteredRowModel: getFilteredRowModel(),
  getPaginationRowModel: getPaginationRowModel(),
  enableMultiSort: false,
  autoResetPageIndex: false,
  state: {
    get pagination() {
      return pagination.value;
    },
    get globalFilter() {
      return globalFilter.value;
    },
    get sorting() {
      return sorting.value;
    },
  },
  globalFilterFn: (row, _columnId, value) => {
    const query = String(value).toLowerCase().replace(/\s+/g, "");
    if (!query) return true;
    const item = row.original;
    const host = getCachedHostname(item.ip) ?? "";
    const fields = [
      item.ip,
      host,
      formatMetric(item.totalThroughput.value, item.totalThroughput.unit),
      formatMetric(item.uploadThroughput.value, item.uploadThroughput.unit),
      formatMetric(item.downloadThroughput.value, item.downloadThroughput.unit),
      formatMetric(item.totalTraffic.value, item.totalTraffic.unit),
      String(item.tcpCount),
      String(item.udpCount),
      String(item.otherCount),
    ];
    return fields.join(" ").toLowerCase().replace(/\s+/g, "").includes(query);
  },
  onPaginationChange: (updater) => {
    pagination.value = typeof updater === "function" ? updater(pagination.value) : updater;
  },
  onGlobalFilterChange: (updater) => {
    globalFilter.value = typeof updater === "function" ? updater(globalFilter.value) : updater;
  },
  onSortingChange: (updater) => {
    sorting.value = typeof updater === "function" ? updater(sorting.value) : updater;
  },
});

const filteredTotals = computed<AggregationTotals>(() =>
  summarizeAggregationRows(table.getFilteredRowModel().rows.map((r) => r.original)),
);

const headerSummary = (columnId: string): { text: string; toneClass: string } | null => {
  const t = filteredTotals.value;
  switch (columnId) {
    case "totalThroughput":
      return { text: formatIOBytes(t.totalThroughput), toneClass: "text-card-foreground" };
    case "uploadThroughput":
      return { text: formatIOBytes(t.uploadThroughput), toneClass: "text-up-foreground" };
    case "downloadThroughput":
      return { text: formatIOBytes(t.downloadThroughput), toneClass: "text-down-foreground" };
    case "totalTraffic":
      return { text: formatDataBytes(t.totalTraffic), toneClass: "text-card-foreground" };
    case "totalUpload":
      return { text: formatDataBytes(t.totalUpload), toneClass: "text-up-foreground" };
    case "totalDownload":
      return { text: formatDataBytes(t.totalDownload), toneClass: "text-down-foreground" };
    case "uploadPkts":
      return { text: String(Math.round(t.uploadPkts)), toneClass: "text-up-foreground" };
    case "downloadPkts":
      return { text: String(Math.round(t.downloadPkts)), toneClass: "text-down-foreground" };
    case "totalPkts":
      return { text: String(Math.round(t.totalPkts)), toneClass: "text-card-foreground" };
    case "tcp":
      return { text: String(t.tcp), toneClass: "text-info" };
    case "udp":
      return { text: String(t.udp), toneClass: "text-chart-accent-violet" };
    case "other":
      return { text: String(t.other), toneClass: "text-card-foreground" };
    default:
      return null;
  }
};

const sortIcon = (columnId: string): string => {
  const current = sorting.value[0];
  if (!current || current.id !== columnId) return "";
  return current.desc ? "↓" : "↑";
};

const switchTab = (tab: IpAddressType) => {
  activeTab.value = tab;
  pagination.value = { ...pagination.value, pageIndex: 0 };
  setConfig("accordions", {
    ...settings.accordions,
    aggregation_active_tab: tab as unknown as boolean,
  });
};

const applyPageSize = (size: number, custom: boolean) => {
  isCustomPageSize.value = custom;
  if (!custom) customPageSize.value = "";
  const total = table.getFilteredRowModel().rows.length;
  const totalPages = Math.max(1, Math.ceil(total / size));
  pagination.value = {
    pageSize: size,
    pageIndex: Math.min(pagination.value.pageIndex, totalPages - 1),
  };
  setConfig("aggregation_table_page_size", size);
};

const handleCustomPageSizeChange = () => {
  const parsed = Number.parseInt(customPageSize.value, 10);
  if (Number.isFinite(parsed) && parsed > 0) {
    applyPageSize(parsed, true);
  }
};

const jumpToPage = () => {
  const parsed = Number.parseInt(pageInputValue.value, 10);
  const count = Math.max(1, table.getPageCount());
  if (!Number.isFinite(parsed) || parsed < 1) {
    pageInputValue.value = String(pagination.value.pageIndex + 1);
    return;
  }
  const target = Math.min(parsed, count) - 1;
  table.setPageIndex(target);
};

watch(
  () => pagination.value.pageIndex,
  (idx) => {
    pageInputValue.value = String(idx + 1);
  },
  { immediate: true },
);

watch(
  () => activeGroupRows.value.length,
  () => {
    nextTick(() => {
      const maxIdx = Math.max(0, table.getPageCount() - 1);
      if (pagination.value.pageIndex > maxIdx) {
        table.setPageIndex(maxIdx);
      }
    });
  },
);

const queryMissingDns = async (force = false) => {
  if (!enableDns.value) return;
  const visibleIps = table.getPaginationRowModel().rows.map((r) => r.original.ip);
  const prioritized = force ? visibleIps : visibleIps.filter((ip) => needsLookup(ip));
  if (prioritized.length > 0) {
    await resolveIps(prioritized, force);
  }
};

let dnsTimer: number | null = null;
const restartDnsPolling = () => {
  if (dnsTimer !== null) {
    clearInterval(dnsTimer);
    dnsTimer = null;
  }
  if (!enableDns.value) return;
  dnsTimer = window.setInterval(() => {
    queryMissingDns(false);
  }, settings.dns_poll_interval * 1000);
};

watch(
  [enableDns, () => settings.dns_poll_interval],
  () => {
    restartDnsPolling();
    if (enableDns.value) queryMissingDns(false);
  },
  { immediate: true },
);

watch(
  () => [props.aggregationData, activeTab.value, pagination.value.pageIndex],
  () => {
    if (enableDns.value) {
      nextTick(() => queryMissingDns(false));
    }
  },
);

onUnmounted(() => {
  if (dnsTimer !== null) clearInterval(dnsTimer);
});
</script>

<template>
  <section>
    <SectionHeader v-model="isOpen">
      <span class="flex items-center gap-3">
        <span>聚合统计</span>
        <span class="text-xs font-normal text-subtle-foreground">按 IP 地址聚合统计</span>
        <AppBadge v-if="aggregationData?.capture_interface">
          {{ aggregationData.capture_interface }}
        </AppBadge>
      </span>
    </SectionHeader>

    <div v-show="isOpen" class="bg-card border border-border rounded-xl overflow-hidden">
      <!-- 工具栏 -->
      <div
        class="px-4 py-3 border-b border-border flex flex-col md:flex-row items-start md:items-center justify-between gap-3"
      >
        <label class="flex items-center gap-2 cursor-pointer shrink-0">
          <input v-model="enableDns" type="checkbox" :class="checkboxBase" />
          <span class="text-sm text-secondary-foreground">启用 DNS 查询</span>
          <span v-if="isQuerying && enableDns" class="text-xs text-info animate-pulse">
            查询中...
          </span>
        </label>

        <div class="flex items-center gap-2 text-xs sm:text-sm shrink-0">
          <span class="text-muted-foreground">流量统计起始时间:</span>
          <span class="text-secondary-foreground font-mono">{{ captureStartTime }}</span>
        </div>

        <div class="relative w-full md:w-auto">
          <input
            v-model="globalFilter"
            placeholder="搜索 IP、域名、流量、连接数..."
            class="bg-background border border-input text-foreground text-xs px-3 py-1.5 pr-8 rounded w-full md:w-60 outline-none focus:border-info"
          />
          <button
            v-if="globalFilter"
            type="button"
            class="absolute right-2 top-1/2 -translate-y-1/2 text-subtle-foreground hover:text-secondary-foreground text-xs w-4 h-4 flex items-center justify-center rounded hover:bg-secondary cursor-pointer"
            title="清空搜索"
            @click="globalFilter = ''"
          >
            ×
          </button>
        </div>
      </div>

      <!-- 分组 Tabs -->
      <div class="border-b border-border">
        <nav class="flex" aria-label="IP 分组">
          <button
            v-for="tab in IP_ADDRESS_TYPES"
            :key="tab"
            type="button"
            class="flex-1 px-4 py-3 text-sm font-medium border-b-2 transition-colors whitespace-nowrap cursor-pointer"
            :class="
              activeTab === tab
                ? 'border-primary-soft text-info bg-secondary/30'
                : 'border-transparent text-muted-foreground hover:text-secondary-foreground hover:bg-secondary/20'
            "
            @click="switchTab(tab)"
          >
            <span class="flex items-center justify-center gap-2">
              <span>{{ TAB_LABELS[tab] }}</span>
              <span class="text-xs px-2 py-0.5 rounded-full bg-secondary text-secondary-foreground">
                {{ groupCounts[tab] }}
              </span>
            </span>
          </button>
        </nav>
      </div>

      <!-- 表格 -->
      <div class="overflow-x-auto">
        <table class="w-full text-sm text-center border-collapse">
          <thead class="bg-secondary/50 text-secondary-foreground">
            <tr>
              <th
                v-for="header in table.getHeaderGroups()[0].headers"
                :key="header.id"
                class="px-3 py-3 font-medium text-center whitespace-nowrap cursor-pointer select-none hover:text-foreground hover:bg-secondary/50 transition-colors"
                @click="
                  header.column.toggleSorting(undefined, header.column.getIsSorted() === false)
                "
              >
                <div class="flex flex-col items-center gap-1">
                  <div class="flex items-center justify-center gap-1">
                    <FlexRender
                      :render="header.column.columnDef.header"
                      :props="header.getContext()"
                    />
                    <span class="text-muted-foreground">{{ sortIcon(header.column.id) }}</span>
                  </div>
                  <span
                    v-if="headerSummary(header.column.id)"
                    :class="cn(metricSubValue, headerSummary(header.column.id)?.toneClass)"
                  >
                    {{ headerSummary(header.column.id)?.text }}
                  </span>
                </div>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr
              v-for="row in table.getPaginationRowModel().rows"
              :key="row.id"
              :class="
                cn(
                  'hover:bg-secondary/30 transition-colors',
                  throughputToneClass(row.original.totalThroughput.unit),
                )
              "
            >
              <td
                v-for="cell in row.getVisibleCells()"
                :key="cell.id"
                class="px-3 py-2 text-center"
              >
                <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
              </td>
            </tr>
            <tr v-if="table.getPaginationRowModel().rows.length === 0">
              <td
                :colspan="columns.length"
                class="px-5 py-6 text-center text-subtle-foreground text-xs"
              >
                暂无{{ TAB_LABELS[activeTab] }}数据
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationControls
        v-model:customPageSize="customPageSize"
        v-model:pageInputValue="pageInputValue"
        :pageSize="pagination.pageSize"
        :pageSizeOptions="PAGE_SIZE_OPTIONS"
        :isCustomPageSize="isCustomPageSize"
        :currentPageIndex="pagination.pageIndex"
        :pageCount="table.getPageCount()"
        :totalRows="table.getFilteredRowModel().rows.length"
        :canPreviousPage="table.getCanPreviousPage()"
        :canNextPage="table.getCanNextPage()"
        @switchToPresetSize="applyPageSize($event, false)"
        @handleCustomPageSizeChange="handleCustomPageSizeChange"
        @jumpToPage="jumpToPage"
        @setPageIndex="table.setPageIndex($event)"
        @previousPage="table.previousPage()"
        @nextPage="table.nextPage()"
      />
    </div>
  </section>
</template>
