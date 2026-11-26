<script setup lang="ts">
import {
  FlexRender,
  createColumnHelper,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useVueTable,
  type ColumnFiltersState,
  type PaginationState,
  type Row,
  type SortingState,
} from "@tanstack/vue-table";
import { computed, h, nextTick, onUnmounted, ref, watch } from "vue";
import type { NetworkConnection } from "../../api/types";
import { useDnsResolver } from "../../composables/useDnsResolver";
import { useSettings } from "../../composables/useSettings";
import { useToast } from "../../composables/useToast";
import { checkboxBase, cn, metricTableCell } from "../../lib/ui";
import { copyText } from "../../utils/clipboard";
import { convertToBytes, formatMetric } from "../../utils/convert";
import PaginationControls from "../PaginationControls.vue";
import AppButton from "../ui/AppButton.vue";
import SectionHeader from "../ui/SectionHeader.vue";
import {
  deduplicateConnections,
  formatConnectionCopyText,
  formatIpDisplay,
  getConnectionRowId,
} from "./networkHelpers";

const props = defineProps<{
  connections: NetworkConnection[];
}>();

const { settings, setConfig, getAccordion, setAccordion } = useSettings();
const { getCachedHostname, needsLookup, resolveIps, isQuerying } = useDnsResolver();
const { success, error } = useToast();

const PAGE_SIZE_OPTIONS = [20, 50, 100, 500, 1000];

const globalFilter = ref("");
const columnFilters = ref<ColumnFiltersState>([]);
const sorting = ref<SortingState>([{ id: "traffic", desc: true }]);

const initialSize = settings.network_table_page_size || PAGE_SIZE_OPTIONS[0];
const isCustomPageSize = ref(!PAGE_SIZE_OPTIONS.includes(initialSize));
const customPageSize = ref(isCustomPageSize.value ? String(initialSize) : "");
const pageInputValue = ref("1");

const pagination = ref<PaginationState>({
  pageIndex: 0,
  pageSize: initialSize,
});

const enableDns = computed({
  get: () => settings.enable_dns_query_connections,
  set: (value: boolean) => setConfig("enable_dns_query_connections", value),
});

const isOpen = computed({
  get: () => getAccordion("network_connections", true),
  set: (value: boolean) => setAccordion("network_connections", value),
});

const dedupedConnections = computed(() => deduplicateConnections(props.connections));

const handleCopy = async (row: NetworkConnection) => {
  const srcHost = getCachedHostname(row.source_ip);
  const dstHost = getCachedHostname(row.destination_ip);
  const text = formatConnectionCopyText(
    row,
    formatIpDisplay(row.source_ip, row.ip_family, srcHost),
    formatIpDisplay(row.destination_ip, row.ip_family, dstHost),
  );
  const ok = await copyText(text);
  if (ok) {
    success("连接信息已复制！");
  } else {
    error("复制失败，请手动复制");
  }
};

const columnHelper = createColumnHelper<NetworkConnection>();

const stringSort =
  (field: keyof NetworkConnection) => (a: Row<NetworkConnection>, b: Row<NetworkConnection>) =>
    String(a.original[field] ?? "").localeCompare(String(b.original[field] ?? ""));

const endpointFilter =
  (ipField: "source_ip" | "destination_ip", portField: "source_port" | "destination_port") =>
  (row: Row<NetworkConnection>, _columnId: string, filterValue: string) => {
    const ip = row.original[ipField];
    const port = row.original[portField];
    const search = String(filterValue).toLowerCase();
    const formatted = `${formatIpDisplay(ip, row.original.ip_family)}:${port}`.toLowerCase();
    if (formatted.includes(search)) return true;
    const host = getCachedHostname(ip);
    return Boolean(host && host.toLowerCase().includes(search));
  };

const endpointSort =
  (ipField: "source_ip" | "destination_ip", portField: "source_port" | "destination_port") =>
  (a: Row<NetworkConnection>, b: Row<NetworkConnection>) => {
    const ipA = formatIpDisplay(a.original[ipField], a.original.ip_family);
    const ipB = formatIpDisplay(b.original[ipField], b.original.ip_family);
    const cmp = ipA.localeCompare(ipB);
    return cmp !== 0 ? cmp : a.original[portField] - b.original[portField];
  };

const columns = [
  columnHelper.accessor("ip_family", {
    header: "地址族",
    cell: (info) =>
      h(
        "span",
        { class: "bg-secondary px-2 py-1 rounded text-xs text-card-foreground" },
        info.getValue()?.toUpperCase(),
      ),
    sortingFn: stringSort("ip_family"),
  }),
  columnHelper.accessor("protocol", {
    header: "协议",
    cell: (info) => {
      const proto = info.getValue()?.toUpperCase();
      const tone =
        proto === "TCP"
          ? "text-info"
          : proto === "UDP"
            ? "text-chart-accent-violet"
            : "text-card-foreground";
      return h("span", { class: `bg-secondary px-2 py-1 rounded text-xs ${tone}` }, proto);
    },
    sortingFn: stringSort("protocol"),
  }),
  columnHelper.accessor("source_ip", {
    header: "源地址",
    cell: (info) => {
      const row = info.row.original;
      const ip = info.getValue();
      const display = formatIpDisplay(ip, row.ip_family, getCachedHostname(ip));
      const fullText = row.source_port > 0 ? `${display}:${row.source_port}` : display;
      return h(
        "span",
        {
          class: cn(metricTableCell, "text-secondary-foreground"),
          title: formatIpDisplay(ip, row.ip_family),
        },
        fullText,
      );
    },
    sortingFn: endpointSort("source_ip", "source_port"),
    filterFn: endpointFilter("source_ip", "source_port"),
  }),
  columnHelper.accessor("destination_ip", {
    header: "目标地址",
    cell: (info) => {
      const row = info.row.original;
      const ip = info.getValue();
      const display = formatIpDisplay(ip, row.ip_family, getCachedHostname(ip));
      const fullText = row.destination_port > 0 ? `${display}:${row.destination_port}` : display;
      return h(
        "span",
        {
          class: cn(metricTableCell, "text-secondary-foreground"),
          title: formatIpDisplay(ip, row.ip_family),
        },
        fullText,
      );
    },
    sortingFn: endpointSort("destination_ip", "destination_port"),
    filterFn: endpointFilter("destination_ip", "destination_port"),
  }),
  columnHelper.accessor("state", {
    header: "状态",
    cell: (info) => h("span", { class: "text-secondary-foreground" }, info.getValue() || "-"),
    sortingFn: stringSort("state"),
  }),
  columnHelper.accessor("traffic", {
    header: "传输情况",
    cell: (info) => {
      const row = info.row.original;
      return h(
        "span",
        { class: cn(metricTableCell, "text-secondary-foreground") },
        `${formatMetric(row.traffic.value, row.traffic.unit)} (${row.packets} Pkts.)`,
      );
    },
    sortingFn: (a, b) => {
      const bytesA = convertToBytes(a.original.traffic.value, a.original.traffic.unit);
      const bytesB = convertToBytes(b.original.traffic.value, b.original.traffic.unit);
      return bytesA - bytesB;
    },
    filterFn: (row, _columnId, filterValue) => {
      const item = row.original;
      const formatted = formatMetric(item.traffic.value, item.traffic.unit);
      const hay = `${formatted} ${item.traffic.value} ${item.traffic.unit} (${item.packets} Pkgs.)`
        .toLowerCase()
        .replace(/\s+/g, "");
      return hay.includes(String(filterValue).toLowerCase().replace(/\s+/g, ""));
    },
  }),
  columnHelper.display({
    id: "actions",
    header: "操作",
    enableSorting: false,
    cell: ({ row }) =>
      h(
        AppButton,
        {
          size: "sm",
          title: "复制连接信息",
          onClick: () => handleCopy(row.original),
        },
        () => "复制",
      ),
  }),
];

const table = useVueTable({
  data: dedupedConnections,
  columns,
  getRowId: getConnectionRowId,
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
    get columnFilters() {
      return columnFilters.value;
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
    const orig = row.original;
    const srcHost = getCachedHostname(orig.source_ip) ?? "";
    const dstHost = getCachedHostname(orig.destination_ip) ?? "";
    const hay = [
      orig.ip_family,
      orig.protocol,
      orig.source_ip,
      orig.source_port,
      orig.destination_ip,
      orig.destination_port,
      orig.state ?? "",
      srcHost,
      dstHost,
      formatMetric(orig.traffic.value, orig.traffic.unit),
      orig.packets,
    ]
      .join(" ")
      .toLowerCase()
      .replace(/\s+/g, "");
    return hay.includes(query);
  },
  onPaginationChange: (updater) => {
    pagination.value = typeof updater === "function" ? updater(pagination.value) : updater;
  },
  onColumnFiltersChange: (updater) => {
    columnFilters.value = typeof updater === "function" ? updater(columnFilters.value) : updater;
  },
  onGlobalFilterChange: (updater) => {
    globalFilter.value = typeof updater === "function" ? updater(globalFilter.value) : updater;
  },
  onSortingChange: (updater) => {
    sorting.value = typeof updater === "function" ? updater(sorting.value) : updater;
  },
});

const sortIcon = (columnId: string): string => {
  const current = sorting.value[0];
  if (!current || current.id !== columnId) return "";
  return current.desc ? "↓" : "↑";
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
  setConfig("network_table_page_size", size);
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
  table.setPageIndex(Math.min(parsed, count) - 1);
};

watch(
  () => pagination.value.pageIndex,
  (idx) => {
    pageInputValue.value = String(idx + 1);
  },
  { immediate: true },
);

watch(
  () => dedupedConnections.value.length,
  () => {
    nextTick(() => {
      const maxIdx = Math.max(0, table.getPageCount() - 1);
      if (pagination.value.pageIndex > maxIdx) {
        table.setPageIndex(maxIdx);
      }
    });
  },
);

const queryVisibleDns = async () => {
  if (!enableDns.value) return;
  const ips: string[] = [];
  for (const row of table.getPaginationRowModel().rows) {
    const src = row.original.source_ip;
    const dst = row.original.destination_ip;
    if (needsLookup(src)) ips.push(src);
    if (needsLookup(dst)) ips.push(dst);
  }
  if (ips.length > 0) {
    await resolveIps(ips);
  }
};

let dnsTimer: number | null = null;
const restartDnsPolling = () => {
  if (dnsTimer !== null) {
    clearInterval(dnsTimer);
    dnsTimer = null;
  }
  if (!enableDns.value) return;
  dnsTimer = window.setInterval(queryVisibleDns, settings.dns_poll_interval * 1000);
};

watch(
  [enableDns, () => settings.dns_poll_interval],
  () => {
    restartDnsPolling();
    if (enableDns.value) queryVisibleDns();
  },
  { immediate: true },
);

watch(
  () => [props.connections, pagination.value.pageIndex],
  () => {
    if (enableDns.value) {
      nextTick(queryVisibleDns);
    }
  },
);

onUnmounted(() => {
  if (dnsTimer !== null) clearInterval(dnsTimer);
});
</script>

<template>
  <section>
    <SectionHeader v-model="isOpen">连接列表</SectionHeader>

    <div v-show="isOpen" class="bg-card border border-border rounded-xl overflow-hidden">
      <div
        class="px-4 py-3 border-b border-border flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3"
      >
        <label class="flex items-center gap-2 cursor-pointer shrink-0">
          <input v-model="enableDns" type="checkbox" :class="checkboxBase" />
          <span class="text-sm text-secondary-foreground">启用 DNS 查询</span>
          <span v-if="isQuerying && enableDns" class="text-xs text-info animate-pulse">
            查询中...
          </span>
        </label>

        <div class="relative w-full sm:w-auto">
          <input
            v-model="globalFilter"
            placeholder="全局搜索..."
            class="bg-background border border-input text-foreground text-xs px-3 py-1.5 pr-8 rounded w-full sm:w-56 outline-none focus:border-info"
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

      <div class="overflow-x-auto">
        <table class="w-full text-sm text-center border-collapse">
          <thead class="bg-secondary/50 text-secondary-foreground">
            <tr>
              <th
                v-for="header in table.getHeaderGroups()[0].headers"
                :key="header.id"
                class="px-3 py-3 font-medium text-center whitespace-nowrap"
                :class="
                  header.column.getCanSort()
                    ? 'cursor-pointer select-none hover:text-foreground hover:bg-secondary/50 transition-colors'
                    : ''
                "
                @click="
                  header.column.getCanSort()
                    ? header.column.toggleSorting(undefined, header.column.getIsSorted() === false)
                    : null
                "
              >
                <div class="flex items-center justify-center gap-1">
                  <FlexRender
                    :render="header.column.columnDef.header"
                    :props="header.getContext()"
                  />
                  <span v-if="header.column.getCanSort()" class="text-muted-foreground">
                    {{ sortIcon(header.column.id) }}
                  </span>
                </div>

                <div v-if="header.column.getCanFilter()" class="mt-1 flex justify-center">
                  <div class="relative min-w-15">
                    <input
                      :value="header.column.getFilterValue() ?? ''"
                      :placeholder="`过滤 ${header.column.columnDef.header as string}...`"
                      class="bg-background border border-input text-xs px-1.5 py-0.5 pr-6 rounded w-full min-w-15 text-card-foreground outline-none focus:border-info"
                      @input="
                        header.column.setFilterValue(($event.target as HTMLInputElement).value)
                      "
                      @click.stop
                    />
                    <button
                      v-if="header.column.getFilterValue()"
                      type="button"
                      class="absolute right-1 top-1/2 -translate-y-1/2 text-xs w-4 h-4 flex items-center justify-center rounded text-subtle-foreground hover:text-secondary-foreground hover:bg-secondary cursor-pointer"
                      title="清空搜索"
                      @click.stop="header.column.setFilterValue('')"
                    >
                      ×
                    </button>
                  </div>
                </div>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr
              v-for="row in table.getPaginationRowModel().rows"
              :key="row.id"
              class="hover:bg-secondary/30 transition-colors"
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
              <td :colspan="columns.length" class="px-5 py-8 text-center text-subtle-foreground">
                暂无匹配数据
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
