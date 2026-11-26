import { describe, expect, it } from "vite-plus/test";
import type { AggregationTrafficDetails, NetworkConnection } from "../../../api/types";
import {
  deduplicateConnections,
  formatIpDisplay,
  getConnectionRowId,
  summarizeAggregationRows,
  toAggregationRow,
} from "../networkHelpers";

describe("networkHelpers", () => {
  it("deduplicates bidirectional connections and builds stable row IDs", () => {
    const c1: NetworkConnection = {
      ip_family: "ipv4",
      source_ip: "192.168.0.10",
      source_port: 51000,
      destination_ip: "1.1.1.1",
      destination_port: 443,
      protocol: "tcp",
      state: "ESTABLISHED",
      traffic: { value: 120, unit: "KB" },
      packets: 50,
    };
    const c2: NetworkConnection = {
      ...c1,
      source_ip: "1.1.1.1",
      source_port: 443,
      destination_ip: "192.168.0.10",
      destination_port: 51000,
      traffic: { value: 999, unit: "KB" },
      packets: 800,
    };

    const deduped = deduplicateConnections([c1, c2]);
    expect(deduped).toHaveLength(1);
    expect(getConnectionRowId(c1, 0)).toBe(getConnectionRowId(c2, 0));
  });

  it("formats IPv4/IPv6 with optional hostname", () => {
    expect(formatIpDisplay("192.168.0.1", "ipv4")).toBe("192.168.0.1");
    expect(formatIpDisplay("fe80::1", "ipv6")).toBe("[fe80::1]");
    expect(formatIpDisplay("fe80::1", "ipv6", "router.lan", true)).toBe("(IPV6)router.lan");
  });

  it("maps and summarizes aggregation traffic rows accurately", () => {
    const detail: AggregationTrafficDetails = {
      ip: "192.168.0.20",
      ip_type: "lan",
      ip_family: "ipv4",
      incoming: { value: 2, unit: "KB/S" },
      outgoing: { value: 1, unit: "KB/S" },
      total_throughput: { value: 3, unit: "KB/S" },
      total_incoming: { value: 10, unit: "MB" },
      total_outgoing: { value: 5, unit: "MB" },
      total_traffic: { value: 15, unit: "MB" },
      upload_pkts: { value: 4, unit: "pkts." },
      download_pkts: { value: 6, unit: "pkts." },
      total_pkts: { value: 10, unit: "pkts." },
      tcp: 3,
      udp: 2,
      other: 1,
    };

    const row = toAggregationRow(detail);
    const totals = summarizeAggregationRows([row]);

    expect(row.uploadThroughputBytes).toBe(1024);
    expect(row.downloadThroughputBytes).toBe(2048);
    expect(totals.totalThroughput).toBe(3072);
    expect(totals.totalTraffic).toBe(15 * 1024 * 1024);
    expect(totals.tcp).toBe(3);
    expect(totals.udp).toBe(2);
    expect(totals.other).toBe(1);
  });
});
