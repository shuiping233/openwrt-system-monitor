export interface MetricUnit {
  value: number;
  unit: string;
}

export type InterfaceRole = "wan" | "lan" | "virtual" | "other";
export type IpAddressType = "lan" | "wan" | "unknown";
export type IpFamilyType = "ipv4" | "ipv6";

export interface StorageIoTotal {
  read: MetricUnit;
  write: MetricUnit;
}

export interface StorageDeviceMetric {
  name: string;
  read?: MetricUnit;
  write?: MetricUnit;
  total?: MetricUnit;
  used?: MetricUnit;
  used_percent?: MetricUnit;
}

export interface StorageMetric {
  total: StorageIoTotal;
  devices: StorageDeviceMetric[];
}

export interface CpuUsageMetric {
  usage: MetricUnit;
  temperature?: MetricUnit;
}

export interface CpuCoreMetric {
  name: string;
  usage: MetricUnit;
  temperature?: MetricUnit;
}

export interface CpuMetric {
  total: CpuUsageMetric;
  cores: CpuCoreMetric[];
}

export interface NetworkIoMetric {
  incoming: MetricUnit;
  outgoing: MetricUnit;
}

export interface NetworkInterfaceIoMetric {
  name: string;
  role: InterfaceRole;
  incoming: MetricUnit;
  outgoing: MetricUnit;
}

export interface NetworkMetric {
  total: NetworkIoMetric;
  interfaces: NetworkInterfaceIoMetric[];
}

export interface MemoryMetric {
  total: MetricUnit;
  used: MetricUnit;
  used_percent: MetricUnit;
}

export interface SystemMetric {
  uptime: string;
}

export interface DynamicMetric {
  storage: StorageMetric;
  cpu: CpuMetric;
  network: NetworkMetric;
  memory: MemoryMetric;
  system: SystemMetric;
}

export interface StaticGlobalNetworkMetric {
  gateway?: string;
  dns: string[];
  wan_interfaces: string[];
  lan_interfaces: string[];
}

export interface StaticNetworkInterfaceMetric {
  name: string;
  role: InterfaceRole;
  is_default_route: boolean;
  is_bridge: boolean;
  ipv4: string[];
  ipv6: string[];
}

export interface StaticNetworkMetric {
  global: StaticGlobalNetworkMetric;
  interfaces: StaticNetworkInterfaceMetric[];
}

export interface StaticSystemMetric {
  hostname: string;
  kernel: string;
  os: string;
  device_name: string;
  arch: string;
  timezone: string;
}

export interface StaticMetric {
  network: StaticNetworkMetric;
  system: StaticSystemMetric;
}

export interface NetworkConnectionCounts {
  tcp: number;
  udp: number;
  other: number;
}

export interface NetworkConnection {
  ip_family: string;
  source_ip: string;
  source_port: number;
  destination_ip: string;
  destination_port: number;
  protocol: string;
  state?: string;
  traffic: MetricUnit;
  packets: number;
}

export interface NetworkConnectionMetric {
  counts: NetworkConnectionCounts;
  connections: NetworkConnection[];
}

export interface AggregationTrafficDetails {
  ip: string;
  ip_type: IpAddressType;
  ip_family: IpFamilyType;
  incoming: MetricUnit;
  outgoing: MetricUnit;
  total_throughput: MetricUnit;
  total_incoming: MetricUnit;
  total_outgoing: MetricUnit;
  total_traffic: MetricUnit;
  upload_pkts: MetricUnit;
  download_pkts: MetricUnit;
  total_pkts: MetricUnit;
  tcp: number;
  udp: number;
  other: number;
}

export interface AggregationTrafficMetric {
  capture_start_at: string;
  capture_interface: string;
  details: AggregationTrafficDetails[];
}

export type DnsResult = Record<string, string[]>;

export const IP_ADDRESS_TYPES: readonly IpAddressType[] = ["lan", "wan", "unknown"];

export const CHART_TIME_RANGES = [
  { label: "10 秒", value: 10 * 1000 },
  { label: "30 秒", value: 30 * 1000 },
  { label: "1 分钟", value: 60 * 1000 },
  { label: "5 分钟", value: 5 * 60 * 1000 },
] as const;

export type ChartTimeRangeMs = (typeof CHART_TIME_RANGES)[number]["value"];
