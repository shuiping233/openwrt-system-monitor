import type {
  AggregationTrafficMetric,
  DnsResult,
  DynamicMetric,
  NetworkConnectionMetric,
  StaticMetric,
} from "./types";

export class ApiError extends Error {
  readonly status: number;
  readonly statusText: string;
  readonly endpoint: string;

  constructor(endpoint: string, status: number, statusText: string, detail?: string) {
    super(detail ? `${endpoint}: ${status} ${detail}` : `${endpoint}: ${status} ${statusText}`);
    this.name = "ApiError";
    this.endpoint = endpoint;
    this.status = status;
    this.statusText = statusText;
  }
}

async function fetchJson<T>(url: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(url, { signal });
  if (!response.ok) {
    let detail: string | undefined;
    try {
      const body = (await response.json()) as { detail?: string; title?: string };
      detail = body.detail || body.title;
    } catch {
      // 忽略非 JSON 错误响应体
    }
    throw new ApiError(url, response.status, response.statusText, detail);
  }
  return (await response.json()) as T;
}

export function fetchDynamicMetric(signal?: AbortSignal): Promise<DynamicMetric> {
  return fetchJson<DynamicMetric>("/metric/dynamic", signal);
}

export function fetchStaticMetric(signal?: AbortSignal): Promise<StaticMetric> {
  return fetchJson<StaticMetric>("/metric/static", signal);
}

export function fetchNetworkConnections(signal?: AbortSignal): Promise<NetworkConnectionMetric> {
  return fetchJson<NetworkConnectionMetric>("/metric/network_connection", signal);
}

export function fetchAggregationTraffic(signal?: AbortSignal): Promise<AggregationTrafficMetric> {
  return fetchJson<AggregationTrafficMetric>("/metric/aggregation_traffic", signal);
}

export function queryDnsPtr(ips: string[], signal?: AbortSignal): Promise<DnsResult> {
  if (ips.length === 0) return Promise.resolve({});
  const params = new URLSearchParams();
  for (const ip of ips) {
    params.append("ip", ip);
  }
  return fetchJson<DnsResult>(`/dns/query?${params.toString()}`, signal);
}
