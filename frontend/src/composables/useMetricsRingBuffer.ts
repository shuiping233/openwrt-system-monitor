import { shallowRef } from "vue";
import type { DynamicMetric, NetworkConnectionMetric } from "../api/types";
import { convertDataBytes, normalizeToBytes } from "../utils/convert";

export type TimeSeriesPoint = [number, number];

const MAX_WINDOW_MS = 5 * 60 * 1000;

export interface StorageMeta {
  name: string;
  totalValue: number;
  totalUnit: string;
}

export class MetricRingStore {
  private series = new Map<string, TimeSeriesPoint[]>();
  private maxWindowMs: number;
  cpuCoreNames: string[] = [];
  wanInterfaces: string[] = [];
  networkInterfaces: string[] = [];
  storageDevices: StorageMeta[] = [];
  memoryTotal = { value: 0, unit: "MB" };

  constructor(maxWindowMs = MAX_WINDOW_MS) {
    this.maxWindowMs = maxWindowMs;
  }

  pushSample(
    dynamic: DynamicMetric | null,
    connections: NetworkConnectionMetric | null,
    now = Date.now(),
  ): void {
    const cutoff = now - this.maxWindowMs;

    if (dynamic) {
      this.append("cpu_total", now, dynamic.cpu.total.usage.value, cutoff);

      if (dynamic.cpu.total.temperature && dynamic.cpu.total.temperature.value >= 0) {
        this.append("cpu_temp", now, dynamic.cpu.total.temperature.value, cutoff);
      }

      const coreNames: string[] = [];
      for (const core of dynamic.cpu?.cores ?? []) {
        coreNames.push(core.name);
        this.append(`cpu_core_${core.name}`, now, core.usage.value, cutoff);
      }
      this.cpuCoreNames = coreNames;

      this.memoryTotal = {
        value: dynamic.memory.total.value,
        unit: dynamic.memory.total.unit,
      };
      this.append("memory_used_percent", now, dynamic.memory.used_percent.value, cutoff);
      const [memUsed] = convertDataBytes(
        dynamic.memory.used.value,
        dynamic.memory.used.unit,
        dynamic.memory.total.unit,
      );
      this.append("memory_used", now, memUsed, cutoff);

      this.append(
        "net_total_down",
        now,
        normalizeToBytes(dynamic.network.total.incoming.value, dynamic.network.total.incoming.unit),
        cutoff,
      );
      this.append(
        "net_total_up",
        now,
        normalizeToBytes(dynamic.network.total.outgoing.value, dynamic.network.total.outgoing.unit),
        cutoff,
      );

      const wanNames: string[] = [];
      const allIfaces: string[] = [];
      for (const iface of dynamic.network?.interfaces ?? []) {
        allIfaces.push(iface.name);
        if (iface.role === "wan") wanNames.push(iface.name);
        this.append(
          `net_iface_${iface.name}_down`,
          now,
          normalizeToBytes(iface.incoming.value, iface.incoming.unit),
          cutoff,
        );
        this.append(
          `net_iface_${iface.name}_up`,
          now,
          normalizeToBytes(iface.outgoing.value, iface.outgoing.unit),
          cutoff,
        );
      }
      this.wanInterfaces = wanNames;
      this.networkInterfaces = allIfaces;

      this.append(
        "storage_total_read",
        now,
        normalizeToBytes(dynamic.storage.total.read.value, dynamic.storage.total.read.unit),
        cutoff,
      );
      this.append(
        "storage_total_write",
        now,
        normalizeToBytes(dynamic.storage.total.write.value, dynamic.storage.total.write.unit),
        cutoff,
      );

      const storageMeta: StorageMeta[] = [];
      for (const dev of dynamic.storage?.devices ?? []) {
        if (dev.read) {
          this.append(
            `storage_io_${dev.name}_read`,
            now,
            normalizeToBytes(dev.read.value, dev.read.unit),
            cutoff,
          );
        }
        if (dev.write) {
          this.append(
            `storage_io_${dev.name}_write`,
            now,
            normalizeToBytes(dev.write.value, dev.write.unit),
            cutoff,
          );
        }
        if (dev.used && dev.total) {
          storageMeta.push({
            name: dev.name,
            totalValue: dev.total.value,
            totalUnit: dev.total.unit,
          });
          const [usedInTotalUnit] = convertDataBytes(dev.used.value, dev.used.unit, dev.total.unit);
          this.append(`storage_space_${dev.name}`, now, usedInTotalUnit, cutoff);
        }
      }
      this.storageDevices = storageMeta;
    }

    if (connections?.counts) {
      const { tcp, udp, other } = connections.counts;
      this.append("conn_tcp", now, tcp, cutoff);
      this.append("conn_udp", now, udp, cutoff);
      this.append("conn_other", now, other, cutoff);
      this.append("conn_total", now, tcp + udp + other, cutoff);
    }
  }

  getRange(key: string, rangeMs: number, now = Date.now()): TimeSeriesPoint[] {
    const arr = this.series.get(key);
    if (!arr || arr.length === 0) return [];
    const cutoff = now - rangeMs;
    const startIdx = arr.findIndex(([ts]) => ts >= cutoff);
    if (startIdx === -1) return [];
    return arr.slice(startIdx);
  }

  clear(): void {
    this.series.clear();
    this.cpuCoreNames = [];
    this.wanInterfaces = [];
    this.networkInterfaces = [];
    this.storageDevices = [];
  }

  private append(key: string, ts: number, value: number, cutoff: number): void {
    let arr = this.series.get(key);
    if (!arr) {
      arr = [];
      this.series.set(key, arr);
    }
    arr.push([ts, value]);
    while (arr.length > 0 && arr[0][0] < cutoff) {
      arr.shift();
    }
  }
}

const store = new MetricRingStore();
const ringVersion = shallowRef(0);

export function useMetricsRingBuffer() {
  const pushSample = (
    dynamic: DynamicMetric | null,
    connections: NetworkConnectionMetric | null,
    now = Date.now(),
  ) => {
    if (!dynamic && !connections) return;
    store.pushSample(dynamic, connections, now);
    ringVersion.value++;
  };

  const clear = () => {
    store.clear();
    ringVersion.value++;
  };

  return {
    store,
    ringVersion,
    pushSample,
    clear,
  };
}
