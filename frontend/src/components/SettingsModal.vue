<script setup lang="ts">
import { useDatabase } from "../useDatabase";
import { useToast } from "../useToast";
import { ref } from "vue";
import { useSettings, type Settings } from "../useSettings";
import AppSwitch from "./ui/AppSwitch.vue";
import AppInput from "./ui/AppInput.vue";
import AppDialog from "./ui/AppDialog.vue";

// 定义 Props (支持 v-model)
defineProps<{
  isOpen: boolean;
}>();

const emit = defineEmits<{
  (e: "update:isOpen", value: boolean): void;
}>();

// 逻辑
const { clearHistory } = useDatabase();
const { success } = useToast();
const { settings, setConfig } = useSettings();

// 保存配置 (即时生效)
const handleSave = async <K extends keyof Settings>(key: K, value: Settings[K]) => {
  await setConfig(key, value);
  success(`设置已更新，"${key}" 已设置为 "${value}"`);
};

const toggleMetricRecord = async () => {
  const newValue = !settings.enable_metric_record;
  await handleSave("enable_metric_record", newValue);
};

const updateRetentionDays = async (event: Event) => {
  const target = event.target as HTMLInputElement;
  const value = parseInt(target.value, 10);
  if (!isNaN(value) && value >= 1 && value <= 365) {
    await handleSave("retention_days", value);
  }
};

const clearConfirmOpen = ref(false);

const handleClear = async () => {
  clearConfirmOpen.value = false;
  await clearHistory();
  success("历史数据已清空");
};

</script>

<template>
  <AppDialog
    :model-value="isOpen"
    title="系统设置"
    @update:model-value="emit('update:isOpen', $event)"
  >
          <!-- 分类 1: 历史数据监控 -->
          <div>
            <h3 class="text-lg font-bold text-info mb-1 pb-2 border-b border-border">
              历史数据监控
            </h3>

            <div class="mt-4 space-y-4">
              <!-- 配置 : 启用数据保存功能 -->
              <div class="flex justify-between items-center">
                <label class="text-secondary-foreground text-sm">启用历史图表数据记录</label>
                <AppSwitch
                  :model-value="settings.enable_metric_record"
                  @update:model-value="toggleMetricRecord"
                />
              </div>
              <!-- 配置 : 数据保存天数 -->
              <div class="flex justify-between items-center">
                <label
                  class="text-sm"
                  :class="settings.enable_metric_record ? 'text-secondary-foreground' : 'text-subtle-foreground'"
                >
                  数据保留天数
                </label>
                <input
                  type="number"
                  min="1"
                  max="365"
                  :value="settings.retention_days"
                  @change="updateRetentionDays"
                  :disabled="!settings.enable_metric_record"
                  class="border rounded px-3 py-1.5 w-24 outline-none transition-colors"
                  :class="
                    settings.enable_metric_record
                      ? 'bg-background border-input text-white focus:border-primary-soft'
                      : 'bg-card border-border text-subtle-foreground cursor-not-allowed'
                  "
                />
              </div>
              <p class="text-xs text-subtle-foreground">超过此天数的历史图表数据将被自动清理。</p>

              <!-- 配置 : 清空所有数据 -->
              <div>
                <button
                  @click="handleClear"
                  class="w-full mt-2 bg-destructive hover:bg-destructive-soft text-white py-2 rounded transition-colors text-sm font-semibold flex items-center justify-center gap-2"
                >
                  <svg
                    xmlns="http://www.w3.org/2000/svg"
                    width="20"
                    height="20"
                    fill="currentColor"
                            viewBox="0 0 16 16"
                  >
                    <path
                      d="M5.5 5.5A.5.5 0 0 1 6 6v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5m2.5 0a.5.5 0 0 1 .5.5v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5m3 .5a.5.5 0 0 0-1 0v6a.5.5 0 0 0 1 0z"
                    />
                    <path
                      d="M14.5 3a1 1 0 0 1-1 1H13v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4h-.5a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1H6a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1h3.5a1 1 0 0 1 1 1zM4.118 4 4 4.059V13a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4.059L11.882 4zM2.5 3h11V2h-11z"
                    />
                  </svg>
                  清空所有数据
                </button>
              </div>
            </div>
          </div>

          <!-- DNS 查询设置 -->
          <div>
            <h3 class="text-lg font-bold text-success-foreground mb-1 pb-2 border-b border-border">
              DNS 查询设置
            </h3>

            <div class="mt-4 space-y-4">
              <!-- 配置 : DNS 缓存过期时间 -->
              <div class="flex justify-between items-center">
                <label class="text-secondary-foreground text-sm">DNS 缓存过期时间</label>
                <div class="flex items-center gap-2">
                  <AppInput
                    size="md"
                    type="number"
                    min="1"
                    max="60"
                    :value="settings.dns_cache_ttl"
                    class="w-20"
                    @change="
                      (e: Event) =>
                        handleSave(
                          'dns_cache_ttl',
                          parseInt((e.target as HTMLInputElement).value, 10),
                        )
                    "
                  />
                  <span class="text-muted-foreground text-sm">分钟</span>
                </div>
              </div>
              <p class="text-xs text-subtle-foreground">DNS 查询结果的缓存时间，过期后将重新查询。</p>

              <!-- 配置 : DNS 批量查询大小 -->
              <div class="flex justify-between items-center">
                <label class="text-secondary-foreground text-sm">每批查询 IP 数量</label>
                <AppInput
                  size="md"
                  type="number"
                  min="10"
                  max="100"
                  :value="settings.dns_batch_size"
                  class="w-24"
                  @change="
                    (e: Event) =>
                      handleSave(
                        'dns_batch_size',
                        parseInt((e.target as HTMLInputElement).value, 10),
                      )
                  "
                />
              </div>
              <p class="text-xs text-subtle-foreground">每次 DNS 查询请求携带的最大 IP 地址数量。</p>

              <!-- 配置 : DNS 轮询间隔 -->
              <div class="flex justify-between items-center">
                <label class="text-secondary-foreground text-sm">DNS 轮询间隔</label>
                <div class="flex items-center gap-2">
                  <AppInput
                    size="md"
                    type="number"
                    min="5"
                    max="300"
                    :value="settings.dns_poll_interval"
                    class="w-20"
                    @change="
                      (e: Event) =>
                        handleSave(
                          'dns_poll_interval',
                          parseInt((e.target as HTMLInputElement).value, 10),
                        )
                    "
                  />
                  <span class="text-muted-foreground text-sm">秒</span>
                </div>
              </div>
              <p class="text-xs text-subtle-foreground">
                DNS 查询的轮询间隔时间，开启 DNS 查询后每隔此时间会批量查询一次 IP 对应的主机名。
              </p>
            </div>
          </div>

          <!-- 后台运行设置 -->
          <div>
            <h3 class="text-lg font-bold text-up-foreground mb-1 pb-2 border-b border-border">
              后台运行设置
            </h3>

            <div class="mt-4 space-y-4">
              <!-- 配置 : 启用后台停止 -->
              <div class="flex justify-between items-center">
                <label class="text-secondary-foreground text-sm">后台自动停止刷新</label>
                <AppSwitch
                  tone="up"
                  :model-value="settings.enable_background_stop"
                  @update:model-value="
                    handleSave('enable_background_stop', !settings.enable_background_stop)
                  "
                />
              </div>
              <p class="text-xs text-subtle-foreground">
                当浏览器标签页切换到后台或最小化时，自动停止数据刷新以节省路由器资源。
              </p>

              <!-- 配置 : 后台停止延迟 -->
              <div class="flex justify-between items-center">
                <label
                  class="text-sm"
                  :class="settings.enable_background_stop ? 'text-secondary-foreground' : 'text-subtle-foreground'"
                >
                  后台停止延迟
                </label>
                <div class="flex items-center gap-2">
                  <input
                    type="number"
                    min="10"
                    max="600"
                    :value="settings.background_stop_delay"
                    @change="
                      (e: Event) =>
                        handleSave(
                          'background_stop_delay',
                          parseInt((e.target as HTMLInputElement).value, 10),
                        )
                    "
                    :disabled="!settings.enable_background_stop"
                    class="border rounded px-3 py-1.5 w-20 outline-none transition-colors"
                    :class="
                      settings.enable_background_stop
                        ? 'bg-background border-input text-white focus:border-primary-soft'
                        : 'bg-card border-border text-subtle-foreground cursor-not-allowed'
                    "
                  />
                  <span class="text-muted-foreground text-sm">秒</span>
                </div>
              </div>
              <p class="text-xs text-subtle-foreground">
                页面进入后台后等待多久才停止刷新，避免用户短暂切换时频繁启停。
              </p>
            </div>
          </div>

    <template #footer>
      <button
        @click="emit('update:isOpen', false)"
        class="px-6 py-2 bg-secondary hover:bg-input text-white rounded transition-colors text-sm font-medium"
      >
        退出
      </button>
    </template>
  </AppDialog>

  <AppDialog v-model="clearConfirmOpen" title="清空所有数据">
    <p class="text-sm text-muted-foreground">
      警告：确定清空所有历史图表数据吗？此操作不可恢复。
    </p>
    <template #footer>
      <button
        @click="clearConfirmOpen = false"
        class="px-4 py-2 bg-secondary hover:bg-input text-white rounded transition-colors text-sm font-medium"
      >
        取消
      </button>
      <button
        @click="handleClear"
        class="px-4 py-2 bg-destructive hover:bg-destructive-soft text-white rounded transition-colors text-sm font-medium"
      >
        清空
      </button>
    </template>
  </AppDialog>
</template>
