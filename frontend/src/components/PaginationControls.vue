<script setup lang="ts">
import { computed } from "vue";
import AppButton from "./ui/AppButton.vue";

interface Props {
  pageSize: number;
  pageSizeOptions?: number[];
  isCustomPageSize: boolean;
  customPageSize: string;
  pageInputValue: string;
  currentPageIndex: number;
  pageCount: number;
  totalRows: number;
  canPreviousPage: boolean;
  canNextPage: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  "update:pageSize": [value: number];
  "update:isCustomPageSize": [value: boolean];
  "update:customPageSize": [value: string];
  "update:pageInputValue": [value: string];
  switchToPresetSize: [size: number];
  handleCustomPageSizeChange: [];
  jumpToPage: [];
  setPageIndex: [index: number];
  previousPage: [];
  nextPage: [];
}>();

const effectivePageSizeOptions = computed(() => props.pageSizeOptions ?? [20, 50, 100, 500, 1000]);
const safePageCount = computed(() => Math.max(1, props.pageCount));

const onCustomInput = (event: Event) => {
  emit("update:customPageSize", (event.target as HTMLInputElement).value);
};

const onPageInput = (event: Event) => {
  emit("update:pageInputValue", (event.target as HTMLInputElement).value);
};
</script>

<template>
  <div
    class="border-t border-border bg-card/50 px-4 py-3 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3"
  >
    <!-- 每页显示条数 -->
    <div class="flex flex-wrap items-center gap-2">
      <span class="text-xs text-muted-foreground">每页显示：</span>
      <AppButton
        v-for="size in effectivePageSizeOptions"
        :key="size"
        :variant="!isCustomPageSize && pageSize === size ? 'primary' : 'default'"
        size="sm"
        @click="emit('switchToPresetSize', size)"
      >
        {{ size }}
      </AppButton>
      <div class="flex items-center gap-1 ml-1">
        <input
          :value="customPageSize"
          type="number"
          min="1"
          placeholder="自定义"
          class="w-16 text-xs px-2 py-1 rounded bg-background border border-input text-foreground outline-none focus:border-info"
          @input="onCustomInput"
          @change="emit('handleCustomPageSizeChange')"
        />
        <span class="text-xs text-muted-foreground">条</span>
      </div>
    </div>

    <!-- 页码导航 -->
    <div class="flex flex-wrap items-center justify-between lg:justify-end gap-3">
      <span class="text-xs text-subtle-foreground whitespace-nowrap">
        共 {{ totalRows }} 条记录
      </span>
      <div class="flex flex-wrap items-center gap-1.5">
        <AppButton size="sm" :disabled="!canPreviousPage" @click="emit('setPageIndex', 0)">
          首页
        </AppButton>
        <AppButton size="sm" :disabled="!canPreviousPage" @click="emit('previousPage')">
          上一页
        </AppButton>

        <div class="flex items-center gap-1 px-1.5">
          <input
            :value="pageInputValue"
            type="number"
            min="1"
            :max="safePageCount"
            class="w-12 text-xs px-1 py-1 rounded bg-background border border-input text-foreground text-center outline-none focus:border-info"
            @input="onPageInput"
            @change="emit('jumpToPage')"
          />
          <span class="text-xs text-muted-foreground whitespace-nowrap">
            / {{ safePageCount }}
          </span>
        </div>

        <AppButton size="sm" :disabled="!canNextPage" @click="emit('nextPage')"> 下一页 </AppButton>
        <AppButton
          size="sm"
          :disabled="!canNextPage"
          @click="emit('setPageIndex', safePageCount - 1)"
        >
          末页
        </AppButton>
      </div>
    </div>
  </div>
</template>
