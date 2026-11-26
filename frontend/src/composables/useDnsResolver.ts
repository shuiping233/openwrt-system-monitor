import { computed, ref, shallowRef } from "vue";
import { queryDnsPtr } from "../api/client";
import { useSettings } from "./useSettings";

export interface DnsCacheEntry {
  status: "resolved" | "miss";
  hostname?: string;
  expiresAt: number;
}

export class DnsLruCache {
  private entries = new Map<string, DnsCacheEntry>();
  private maxSize: number;

  constructor(maxSize = 1000) {
    this.maxSize = maxSize;
  }

  getEntry(ip: string, now = Date.now()): DnsCacheEntry | undefined {
    const entry = this.entries.get(ip);
    if (!entry) return undefined;
    if (now >= entry.expiresAt) {
      this.entries.delete(ip);
      return undefined;
    }
    this.entries.delete(ip);
    this.entries.set(ip, entry);
    return entry;
  }

  getHostname(ip: string, now = Date.now()): string | undefined {
    const entry = this.getEntry(ip, now);
    return entry?.status === "resolved" ? entry.hostname : undefined;
  }

  hasFreshEntry(ip: string, now = Date.now()): boolean {
    return this.getEntry(ip, now) !== undefined;
  }

  setResolved(ip: string, hostname: string, ttlMs: number, now = Date.now()): void {
    this.insert(ip, { status: "resolved", hostname, expiresAt: now + ttlMs });
  }

  setMiss(ip: string, ttlMs: number, now = Date.now()): void {
    this.insert(ip, { status: "miss", expiresAt: now + ttlMs });
  }

  clear(): void {
    this.entries.clear();
  }

  private insert(ip: string, entry: DnsCacheEntry): void {
    if (this.entries.has(ip)) {
      this.entries.delete(ip);
    } else if (this.entries.size >= this.maxSize) {
      const oldestKey = this.entries.keys().next().value;
      if (oldestKey !== undefined) {
        this.entries.delete(oldestKey);
      }
    }
    this.entries.set(ip, entry);
  }
}

const cache = new DnsLruCache(1000);
// 用版本号 shallowRef 触发依赖方（如表格 cell/filter）重渲染，避免整张 Map 深度代理
const cacheVersion = shallowRef(0);
const activeRequests = ref(0);
const pendingIps = new Set<string>();
const lastError = ref<string | null>(null);

export function useDnsResolver() {
  const { settings } = useSettings();

  const getCachedHostname = (ip: string): string | undefined => {
    void cacheVersion.value;
    return cache.getHostname(ip);
  };

  const needsLookup = (ip: string): boolean => {
    if (!ip || pendingIps.has(ip)) return false;
    return !cache.hasFreshEntry(ip);
  };

  const resolveIps = async (ips: string[], forceRefresh = false): Promise<void> => {
    const ttlMs = settings.dns_cache_ttl * 60 * 1000;
    const uniqueIps = [...new Set(ips)].filter((ip) => ip && !pendingIps.has(ip));
    const targets = forceRefresh ? uniqueIps : uniqueIps.filter((ip) => !cache.hasFreshEntry(ip));

    if (targets.length === 0) return;

    const batchSize = Math.max(1, settings.dns_batch_size);
    for (const ip of targets) pendingIps.add(ip);
    activeRequests.value++;
    lastError.value = null;

    try {
      let updated = false;
      for (let i = 0; i < targets.length; i += batchSize) {
        const batch = targets.slice(i, i + batchSize);
        const data = await queryDnsPtr(batch);
        const now = Date.now();
        for (const ip of batch) {
          const hostnames = data[ip];
          if (hostnames && hostnames.length > 0 && hostnames[0]) {
            cache.setResolved(ip, hostnames[0], ttlMs, now);
          } else {
            cache.setMiss(ip, ttlMs, now);
          }
          updated = true;
        }
      }
      if (updated) {
        cacheVersion.value++;
      }
    } catch (err) {
      lastError.value = err instanceof Error ? err.message : "DNS query failed";
    } finally {
      for (const ip of targets) pendingIps.delete(ip);
      activeRequests.value--;
    }
  };

  const clearCache = (): void => {
    cache.clear();
    cacheVersion.value++;
  };

  return {
    getCachedHostname,
    needsLookup,
    resolveIps,
    clearCache,
    isQuerying: computed(() => activeRequests.value > 0),
    error: computed(() => lastError.value),
  };
}
