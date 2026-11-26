import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { DnsLruCache, useDnsResolver } from "../useDnsResolver";

describe("DnsLruCache", () => {
  it("distinguishes resolved hostnames from misses and respects TTL", () => {
    const cache = new DnsLruCache(2);
    cache.setResolved("192.168.1.10", "nas.lan", 1000, 100);
    cache.setMiss("1.1.1.1", 1000, 100);

    expect(cache.getHostname("192.168.1.10", 500)).toBe("nas.lan");
    expect(cache.getHostname("1.1.1.1", 500)).toBeUndefined();
    expect(cache.hasFreshEntry("1.1.1.1", 500)).toBe(true);

    // TTL expired
    expect(cache.hasFreshEntry("1.1.1.1", 1200)).toBe(false);
    expect(cache.getHostname("192.168.1.10", 1200)).toBeUndefined();
  });

  it("evicts least recently used entry when full", () => {
    const cache = new DnsLruCache(2);
    cache.setResolved("10.0.0.1", "a", 10_000, 0);
    cache.setResolved("10.0.0.2", "b", 10_000, 0);
    // touch 10.0.0.1 so 10.0.0.2 becomes LRU
    expect(cache.getHostname("10.0.0.1", 1)).toBe("a");
    cache.setResolved("10.0.0.3", "c", 10_000, 2);

    expect(cache.getHostname("10.0.0.2", 3)).toBeUndefined();
    expect(cache.getHostname("10.0.0.1", 3)).toBe("a");
    expect(cache.getHostname("10.0.0.3", 3)).toBe("c");
  });
});

describe("useDnsResolver", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    useDnsResolver().clearCache();
  });

  it("batches queries and avoids re-querying missed IPs until TTL expires", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        "192.168.0.10": ["desktop.lan."],
      }),
    });
    vi.stubGlobal("fetch", fetchMock);

    const resolver = useDnsResolver();
    await resolver.resolveIps(["192.168.0.10", "8.8.8.8", "192.168.0.10"]);

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(resolver.getCachedHostname("192.168.0.10")).toBe("desktop.lan.");
    expect(resolver.getCachedHostname("8.8.8.8")).toBeUndefined();
    expect(resolver.needsLookup("8.8.8.8")).toBe(false);

    // Second call skips both cached resolved and cached miss
    await resolver.resolveIps(["192.168.0.10", "8.8.8.8"]);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
