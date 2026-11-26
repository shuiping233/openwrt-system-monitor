import { reactive, readonly } from "vue";

export type TabType = "system" | "network" | "monitoringCharts";

export interface Settings {
  refresh_interval: number;
  active_tab: TabType;
  chart_time_range: number;
  network_table_page_size: number;
  aggregation_table_page_size: number;
  enable_dns_query_aggregation: boolean;
  enable_dns_query_connections: boolean;
  dns_cache_ttl: number;
  dns_batch_size: number;
  dns_poll_interval: number;
  enable_background_stop: boolean;
  background_stop_delay: number;
  accordions: Record<string, boolean>;
}

const STORAGE_KEY = "openwrt_monitor_settings_v1";

export const SETTING_BOUNDS = {
  dns_cache_ttl: { min: 1, max: 60 },
  dns_batch_size: { min: 10, max: 100 },
  dns_poll_interval: { min: 1, max: 300 },
  background_stop_delay: { min: 10, max: 600 },
  page_size: { min: 1, max: 5000 },
} as const;

export const defaultSettings: Settings = {
  refresh_interval: 2000,
  active_tab: "system",
  chart_time_range: 60 * 1000,
  network_table_page_size: 20,
  aggregation_table_page_size: 10,
  enable_dns_query_aggregation: false,
  enable_dns_query_connections: false,
  dns_cache_ttl: 5,
  dns_batch_size: 50,
  dns_poll_interval: 3,
  enable_background_stop: true,
  background_stop_delay: 60,
  accordions: {},
};

function clampInt(raw: unknown, min: number, max: number, fallback: number): number {
  const num = typeof raw === "number" ? raw : Number(raw);
  if (!Number.isFinite(num)) return fallback;
  return Math.min(max, Math.max(min, Math.trunc(num)));
}

function isTabType(v: unknown): v is TabType {
  return v === "system" || v === "network" || v === "monitoringCharts";
}

function loadFromStorage(): Settings {
  if (typeof localStorage === "undefined") {
    return { ...defaultSettings, accordions: {} };
  }
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return { ...defaultSettings, accordions: {} };
    const parsed = JSON.parse(raw) as Partial<Settings>;
    return {
      refresh_interval: clampInt(
        parsed.refresh_interval,
        500,
        60000,
        defaultSettings.refresh_interval,
      ),
      active_tab: isTabType(parsed.active_tab) ? parsed.active_tab : defaultSettings.active_tab,
      chart_time_range: clampInt(
        parsed.chart_time_range,
        10 * 1000,
        5 * 60 * 1000,
        defaultSettings.chart_time_range,
      ),
      network_table_page_size: clampInt(
        parsed.network_table_page_size,
        SETTING_BOUNDS.page_size.min,
        SETTING_BOUNDS.page_size.max,
        defaultSettings.network_table_page_size,
      ),
      aggregation_table_page_size: clampInt(
        parsed.aggregation_table_page_size,
        SETTING_BOUNDS.page_size.min,
        SETTING_BOUNDS.page_size.max,
        defaultSettings.aggregation_table_page_size,
      ),
      enable_dns_query_aggregation:
        typeof parsed.enable_dns_query_aggregation === "boolean"
          ? parsed.enable_dns_query_aggregation
          : defaultSettings.enable_dns_query_aggregation,
      enable_dns_query_connections:
        typeof parsed.enable_dns_query_connections === "boolean"
          ? parsed.enable_dns_query_connections
          : defaultSettings.enable_dns_query_connections,
      dns_cache_ttl: clampInt(
        parsed.dns_cache_ttl,
        SETTING_BOUNDS.dns_cache_ttl.min,
        SETTING_BOUNDS.dns_cache_ttl.max,
        defaultSettings.dns_cache_ttl,
      ),
      dns_batch_size: clampInt(
        parsed.dns_batch_size,
        SETTING_BOUNDS.dns_batch_size.min,
        SETTING_BOUNDS.dns_batch_size.max,
        defaultSettings.dns_batch_size,
      ),
      dns_poll_interval: clampInt(
        parsed.dns_poll_interval,
        SETTING_BOUNDS.dns_poll_interval.min,
        SETTING_BOUNDS.dns_poll_interval.max,
        defaultSettings.dns_poll_interval,
      ),
      enable_background_stop:
        typeof parsed.enable_background_stop === "boolean"
          ? parsed.enable_background_stop
          : defaultSettings.enable_background_stop,
      background_stop_delay: clampInt(
        parsed.background_stop_delay,
        SETTING_BOUNDS.background_stop_delay.min,
        SETTING_BOUNDS.background_stop_delay.max,
        defaultSettings.background_stop_delay,
      ),
      accordions:
        parsed.accordions && typeof parsed.accordions === "object" ? { ...parsed.accordions } : {},
    };
  } catch {
    return { ...defaultSettings, accordions: {} };
  }
}

function persist(state: Settings): void {
  if (typeof localStorage === "undefined") return;
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  } catch {
    // 忽略隐私模式或存储配额异常
  }
}

const settings = reactive<Settings>(loadFromStorage());

export function useSettings() {
  const setConfig = <K extends keyof Settings>(key: K, value: Settings[K]): void => {
    settings[key] = value;
    persist(settings);
  };

  const getAccordion = (key: string, defaultOpen = true): boolean => {
    const val = settings.accordions[key];
    return typeof val === "boolean" ? val : defaultOpen;
  };

  const setAccordion = (key: string, isOpen: boolean): void => {
    settings.accordions[key] = isOpen;
    persist(settings);
  };

  const resetSettings = (): void => {
    Object.assign(settings, { ...defaultSettings, accordions: {} });
    persist(settings);
  };

  const reloadSettings = (): void => {
    Object.assign(settings, loadFromStorage());
  };

  return {
    settings: readonly(settings),
    setConfig,
    getAccordion,
    setAccordion,
    resetSettings,
    reloadSettings,
  };
}
