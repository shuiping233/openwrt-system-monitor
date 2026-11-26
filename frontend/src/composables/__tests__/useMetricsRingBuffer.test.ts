import { describe, expect, it } from "vite-plus/test";
import type { DynamicMetric, NetworkConnectionMetric } from "../../api/types";
import { MetricRingStore } from "../useMetricsRingBuffer";

function createSampleDynamic(cpuUsage: number): DynamicMetric {
  return {
    cpu: {
      total: { usage: { value: cpuUsage, unit: "%" }, temperature: { value: 45, unit: "°C" } },
      cores: [{ name: "cpu0", usage: { value: cpuUsage, unit: "%" } }],
    },
    memory: {
      total: { value: 1024, unit: "MB" },
      used: { value: 512, unit: "MB" },
      used_percent: { value: 50, unit: "%" },
    },
    network: {
      total: {
        incoming: { value: 10, unit: "KB/S" },
        outgoing: { value: 5, unit: "KB/S" },
      },
      interfaces: [
        {
          name: "pppoe-wan",
          role: "wan",
          incoming: { value: 10, unit: "KB/S" },
          outgoing: { value: 5, unit: "KB/S" },
        },
      ],
    },
    storage: {
      total: { read: { value: 1, unit: "KB/S" }, write: { value: 2, unit: "KB/S" } },
      devices: [
        {
          name: "mmcblk0p2",
          read: { value: 1, unit: "KB/S" },
          write: { value: 2, unit: "KB/S" },
          total: { value: 10, unit: "GB" },
          used: { value: 2, unit: "GB" },
          used_percent: { value: 20, unit: "%" },
        },
      ],
    },
    system: { uptime: "1d 2h" },
  };
}

describe("MetricRingStore", () => {
  it("retains samples within 5m max window and slices requested ranges", () => {
    const store = new MetricRingStore(5 * 60 * 1000);
    const conns: NetworkConnectionMetric = {
      counts: { tcp: 10, udp: 5, other: 1 },
      connections: [],
    };

    const t0 = 1_000_000;
    store.pushSample(createSampleDynamic(20), conns, t0);
    store.pushSample(createSampleDynamic(40), conns, t0 + 250_000);
    // 超出 5 分钟窗口的点应被自动淘汰
    store.pushSample(createSampleDynamic(60), conns, t0 + 350_000);

    const fiveMin = store.getRange("cpu_total", 5 * 60 * 1000, t0 + 350_000);
    expect(fiveMin).toEqual([
      [t0 + 250_000, 40],
      [t0 + 350_000, 60],
    ]);

    const tenSec = store.getRange("cpu_total", 10 * 1000, t0 + 350_000);
    expect(tenSec).toEqual([[t0 + 350_000, 60]]);
    expect(store.wanInterfaces).toEqual(["pppoe-wan"]);
    expect(store.getRange("net_iface_pppoe-wan_down", 5 * 60 * 1000, t0 + 350_000)[0][1]).toBe(
      10 * 1024,
    );
  });
});
