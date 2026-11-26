import { describe, expect, it, vi, beforeEach } from "vite-plus/test";
import { defaultSettings, useSettings } from "../useSettings";

function createMemoryStorage() {
  const store = new Map<string, string>();
  return {
    getItem: (key: string) => store.get(key) ?? null,
    setItem: (key: string, value: string) => {
      store.set(key, value);
    },
    removeItem: (key: string) => {
      store.delete(key);
    },
    clear: () => store.clear(),
  };
}

describe("useSettings", () => {
  beforeEach(() => {
    vi.stubGlobal("localStorage", createMemoryStorage());
    useSettings().resetSettings();
  });

  it("persists settings and accordion state to localStorage", () => {
    const { settings, setConfig, getAccordion, setAccordion, reloadSettings } = useSettings();

    setConfig("dns_poll_interval", 15);
    setAccordion("overview_cpu", false);

    reloadSettings();
    expect(settings.dns_poll_interval).toBe(15);
    expect(getAccordion("overview_cpu")).toBe(false);
    expect(getAccordion("nonexistent")).toBe(true);
  });

  it("clamps invalid stored values on reload", () => {
    localStorage.setItem(
      "openwrt_monitor_settings_v1",
      JSON.stringify({
        dns_cache_ttl: 9999,
        active_tab: "invalid_tab",
        chart_time_range: 99999999,
      }),
    );

    const { settings, reloadSettings } = useSettings();
    reloadSettings();

    expect(settings.dns_cache_ttl).toBe(60);
    expect(settings.active_tab).toBe(defaultSettings.active_tab);
    expect(settings.chart_time_range).toBe(5 * 60 * 1000);
  });
});
