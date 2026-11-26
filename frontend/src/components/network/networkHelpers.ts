import type {
  AggregationTrafficDetails,
  IpAddressType,
  IpFamilyType,
  MetricUnit,
  NetworkConnection,
} from "../../api/types";
import { formatMetric, normalizeToBytes } from "../../utils/convert";

export interface AggregationRow {
  ip: string;
  ipType: IpAddressType;
  ipFamily: IpFamilyType;
  totalThroughput: MetricUnit;
  totalThroughputBytes: number;
  uploadThroughput: MetricUnit;
  uploadThroughputBytes: number;
  downloadThroughput: MetricUnit;
  downloadThroughputBytes: number;
  totalTraffic: MetricUnit;
  totalTrafficBytes: number;
  totalUpload: MetricUnit;
  totalUploadBytes: number;
  totalDownload: MetricUnit;
  totalDownloadBytes: number;
  uploadPkts: MetricUnit;
  downloadPkts: MetricUnit;
  totalPkts: MetricUnit;
  tcpCount: number;
  udpCount: number;
  otherCount: number;
}

export interface AggregationTotals {
  totalThroughput: number;
  uploadThroughput: number;
  downloadThroughput: number;
  totalTraffic: number;
  totalUpload: number;
  totalDownload: number;
  uploadPkts: number;
  downloadPkts: number;
  totalPkts: number;
  tcp: number;
  udp: number;
  other: number;
}

export function formatIpDisplay(
  ip: string | undefined,
  family: string | undefined,
  hostname?: string,
  prefixIpv6Hostname = false,
): string {
  if (!ip) return "-";
  if (hostname) {
    if (family?.toLowerCase() === "ipv6" && prefixIpv6Hostname) {
      return `(IPV6)${hostname}`;
    }
    return hostname;
  }
  return family?.toLowerCase() === "ipv6" ? `[${ip}]` : ip;
}

export function deduplicateConnections(list: readonly NetworkConnection[]): NetworkConnection[] {
  if (list.length === 0) return [];
  const seen = new Set<string>();
  return list.filter((conn) => {
    const a = `${conn.source_ip}:${conn.source_port}`;
    const b = `${conn.destination_ip}:${conn.destination_port}`;
    const [first, second] = a < b ? [a, b] : [b, a];
    const key = `${first}<->${second}-${conn.protocol}`;
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

export function getConnectionRowId(row: NetworkConnection, index: number): string {
  const a = `${row.source_ip}:${row.source_port}`;
  const b = `${row.destination_ip}:${row.destination_port}`;
  const [first, second] = a < b ? [a, b] : [b, a];
  return `${first}<->${second}-${row.protocol}-${index}`;
}

export function formatConnectionCopyText(
  row: NetworkConnection,
  sourceDisplay: string,
  destDisplay: string,
): string {
  const src = row.source_port > 0 ? `${sourceDisplay}:${row.source_port}` : sourceDisplay;
  const dst = row.destination_port > 0 ? `${destDisplay}:${row.destination_port}` : destDisplay;
  return `[${row.ip_family}] ${row.protocol} ${src} -> ${dst} | 状态: ${row.state || "-"} | 流量: ${formatMetric(row.traffic.value, row.traffic.unit)} (${row.packets} Pkts)`;
}

export function toAggregationRow(detail: AggregationTrafficDetails): AggregationRow {
  return {
    ip: detail.ip,
    ipType: detail.ip_type,
    ipFamily: detail.ip_family,
    totalThroughput: detail.total_throughput,
    totalThroughputBytes: normalizeToBytes(
      detail.total_throughput.value,
      detail.total_throughput.unit,
    ),
    uploadThroughput: detail.outgoing,
    uploadThroughputBytes: normalizeToBytes(detail.outgoing.value, detail.outgoing.unit),
    downloadThroughput: detail.incoming,
    downloadThroughputBytes: normalizeToBytes(detail.incoming.value, detail.incoming.unit),
    totalTraffic: detail.total_traffic,
    totalTrafficBytes: normalizeToBytes(detail.total_traffic.value, detail.total_traffic.unit),
    totalUpload: detail.total_outgoing,
    totalUploadBytes: normalizeToBytes(detail.total_outgoing.value, detail.total_outgoing.unit),
    totalDownload: detail.total_incoming,
    totalDownloadBytes: normalizeToBytes(detail.total_incoming.value, detail.total_incoming.unit),
    uploadPkts: detail.upload_pkts,
    downloadPkts: detail.download_pkts,
    totalPkts: detail.total_pkts,
    tcpCount: detail.tcp,
    udpCount: detail.udp,
    otherCount: detail.other,
  };
}

export function summarizeAggregationRows(rows: readonly AggregationRow[]): AggregationTotals {
  const acc: AggregationTotals = {
    totalThroughput: 0,
    uploadThroughput: 0,
    downloadThroughput: 0,
    totalTraffic: 0,
    totalUpload: 0,
    totalDownload: 0,
    uploadPkts: 0,
    downloadPkts: 0,
    totalPkts: 0,
    tcp: 0,
    udp: 0,
    other: 0,
  };

  for (const r of rows) {
    acc.totalThroughput += r.totalThroughputBytes;
    acc.uploadThroughput += r.uploadThroughputBytes;
    acc.downloadThroughput += r.downloadThroughputBytes;
    acc.totalTraffic += r.totalTrafficBytes;
    acc.totalUpload += r.totalUploadBytes;
    acc.totalDownload += r.totalDownloadBytes;
    if (r.uploadPkts.value > 0) acc.uploadPkts += r.uploadPkts.value;
    if (r.downloadPkts.value > 0) acc.downloadPkts += r.downloadPkts.value;
    if (r.totalPkts.value > 0) acc.totalPkts += r.totalPkts.value;
    if (r.tcpCount > 0) acc.tcp += r.tcpCount;
    if (r.udpCount > 0) acc.udp += r.udpCount;
    if (r.otherCount > 0) acc.other += r.otherCount;
  }

  return acc;
}
