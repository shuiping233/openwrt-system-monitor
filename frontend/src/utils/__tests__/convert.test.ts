import { describe, expect, it } from "vite-plus/test";
import {
  convertDataBytes,
  convertToBytes,
  formatDataBytes,
  formatIOBytes,
  formatMetric,
  formatMetricUnit,
  formatValue,
  normalizeToBytes,
} from "../convert";

describe("convert utils", () => {
  it("formats values and handles negative sentinels safely", () => {
    expect(formatValue(undefined, "%")).toBe("--");
    expect(formatValue(null, "%")).toBe("--");
    expect(formatValue(-1, "°C")).toBe("--");
    expect(formatValue(0, "MB/S")).toBe("0");
    expect(formatValue(42.346, "%")).toBe("42.35");
    expect(formatValue(48.7, "°C")).toBe("49");
    expect(formatMetric(12.345, "KB/S")).toBe("12.35 KB/S");
    expect(formatMetric(-1, "MB")).toBe("--");
    expect(formatMetricUnit({ value: 55.5, unit: "%" })).toBe("55.50 %");
    expect(formatMetricUnit(undefined)).toBe("--");
  });

  it("normalizes and formats rate/data units on 1024 base", () => {
    expect(convertToBytes(2, "KB")).toBe(2048);
    expect(normalizeToBytes(1.5, "MB/S")).toBe(1.5 * 1024 * 1024);
    expect(normalizeToBytes(-5, "B/S")).toBe(0);
    expect(formatIOBytes(1024 * 1024)).toBe("1.00 MB/S");
    expect(formatDataBytes(2048)).toBe("2.00 KB");
    expect(convertDataBytes(1024, "MB", "GB")).toEqual([1, "GB"]);
  });
});
