<script setup lang="ts">
import { ref } from "vue";
import { SETTING_BOUNDS, useSettings, type Settings } from "../composables/useSettings";
import { useToast } from "../composables/useToast";
import AppButton from "./ui/AppButton.vue";
import AppDialog from "./ui/AppDialog.vue";
import AppInput from "./ui/AppInput.vue";
import AppSwitch from "./ui/AppSwitch.vue";

defineProps<{
  isOpen: boolean;
}>();

const emit = defineEmits<{
  (e: "update:isOpen", value: boolean): void;
}>();

const { success, error } = useToast();
const { settings, setConfig, resetSettings } = useSettings();

const resetConfirmOpen = ref(false);

const saveNumberSetting = <K extends keyof typeof SETTING_BOUNDS & keyof Settings>(
  key: K,
  label: string,
  event: Event,
) => {
  const input = event.target as HTMLInputElement;
  const parsed = Number.parseInt(input.value, 10);
  const { min, max } = SETTING_BOUNDS[key];

  if (!Number.isFinite(parsed) || parsed < min || parsed > max) {
    error(`${label} 需在 ${min} 到 ${max} 之间`);
    input.value = String(settings[key]);
    return;
  }

  setConfig(key, parsed as Settings[K]);
  success(`${label}已更新为 ${parsed}`);
};

const toggleSetting = (key: "enable_background_stop", label: string, value: boolean) => {
  setConfig(key, value);
  success(`${label}已${value ? "开启" : "关闭"}`);
};

const handleReset = () => {
  resetConfirmOpen.value = false;
  resetSettings();
  success("已恢复默认设置");
};
</script>

<template>
  <AppDialog
    :model-value="isOpen"
    title="系统设置"
    @update:model-value="emit('update:isOpen', $event)"
  >
    <!-- DNS 查询设置 -->
    <div>
      <h3 class="text-lg font-bold text-success-foreground mb-1 pb-2 border-b border-border">
        DNS 查询设置
      </h3>

      <div class="mt-4 space-y-4">
        <div class="flex justify-between items-center">
          <label class="text-secondary-foreground text-sm">DNS 缓存过期时间</label>
          <div class="flex items-center gap-2">
            <AppInput
              size="md"
              type="number"
              :min="SETTING_BOUNDS.dns_cache_ttl.min"
              :max="SETTING_BOUNDS.dns_cache_ttl.max"
              :value="settings.dns_cache_ttl"
              class="w-20"
              @change="saveNumberSetting('dns_cache_ttl', 'DNS 缓存过期时间', $event)"
            />
            <span class="text-muted-foreground text-sm">分钟</span>
          </div>
        </div>
        <p class="text-xs text-subtle-foreground">DNS 查询结果的缓存时间，过期后将重新查询。</p>

        <div class="flex justify-between items-center">
          <label class="text-secondary-foreground text-sm">每批查询 IP 数量</label>
          <AppInput
            size="md"
            type="number"
            :min="SETTING_BOUNDS.dns_batch_size.min"
            :max="SETTING_BOUNDS.dns_batch_size.max"
            :value="settings.dns_batch_size"
            class="w-24"
            @change="saveNumberSetting('dns_batch_size', '每批查询 IP 数量', $event)"
          />
        </div>
        <p class="text-xs text-subtle-foreground">每次 DNS 查询请求携带的最大 IP 地址数量。</p>

        <div class="flex justify-between items-center">
          <label class="text-secondary-foreground text-sm">DNS 轮询间隔</label>
          <div class="flex items-center gap-2">
            <AppInput
              size="md"
              type="number"
              :min="SETTING_BOUNDS.dns_poll_interval.min"
              :max="SETTING_BOUNDS.dns_poll_interval.max"
              :value="settings.dns_poll_interval"
              class="w-20"
              @change="saveNumberSetting('dns_poll_interval', 'DNS 轮询间隔', $event)"
            />
            <span class="text-muted-foreground text-sm">秒</span>
          </div>
        </div>
        <p class="text-xs text-subtle-foreground">
          开启 DNS 查询后，每隔此时间批量查询一次未缓存 IP 的主机名。
        </p>
      </div>
    </div>

    <!-- 后台运行设置 -->
    <div>
      <h3 class="text-lg font-bold text-up-foreground mb-1 pb-2 border-b border-border">
        后台运行设置
      </h3>

      <div class="mt-4 space-y-4">
        <div class="flex justify-between items-center">
          <label class="text-secondary-foreground text-sm">后台自动停止刷新</label>
          <AppSwitch
            tone="up"
            :model-value="settings.enable_background_stop"
            @update:model-value="
              toggleSetting('enable_background_stop', '后台自动停止刷新', $event)
            "
          />
        </div>
        <p class="text-xs text-subtle-foreground">
          当浏览器标签页切换到后台或最小化时，自动停止数据刷新以节省路由器资源。
        </p>

        <div class="flex justify-between items-center">
          <label
            class="text-sm"
            :class="
              settings.enable_background_stop
                ? 'text-secondary-foreground'
                : 'text-subtle-foreground'
            "
          >
            后台停止延迟
          </label>
          <div class="flex items-center gap-2">
            <AppInput
              size="md"
              type="number"
              :min="SETTING_BOUNDS.background_stop_delay.min"
              :max="SETTING_BOUNDS.background_stop_delay.max"
              :value="settings.background_stop_delay"
              :disabled="!settings.enable_background_stop"
              class="w-20"
              @change="saveNumberSetting('background_stop_delay', '后台停止延迟', $event)"
            />
            <span class="text-muted-foreground text-sm">秒</span>
          </div>
        </div>
        <p class="text-xs text-subtle-foreground">
          页面进入后台后等待多久才停止刷新，避免短暂切换标签页频繁启停。
        </p>
      </div>
    </div>

    <template #footer>
      <div class="flex w-full justify-between items-center">
        <AppButton variant="danger" size="md" @click="resetConfirmOpen = true">
          恢复默认设置
        </AppButton>
        <AppButton size="md" @click="emit('update:isOpen', false)">关闭</AppButton>
      </div>
    </template>
  </AppDialog>

  <AppDialog v-model="resetConfirmOpen" title="恢复默认设置">
    <p class="text-sm text-muted-foreground">确定将所有本地配置重置为默认值吗？</p>
    <template #footer>
      <AppButton size="md" @click="resetConfirmOpen = false">取消</AppButton>
      <AppButton variant="danger" size="md" @click="handleReset">确认重置</AppButton>
    </template>
  </AppDialog>
</template>
