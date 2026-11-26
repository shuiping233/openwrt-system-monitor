import type { MetricUnit } from "../api/types";

export const RATE_UNITS = ["B/S", "KB/S", "MB/S", "GB/S", "TB/S", "PB/S"] as const;
type RateUnit = (typeof RATE_UNITS)[number];

export const DATA_UNITS = ["B", "KB", "MB", "GB", "TB", "PB"] as const;
type DataUnit = (typeof DATA_UNITS)[number];

export function trimUnit(unit: string): string {
  const u = unit.trim().toUpperCase().replace(/\/S$/, "/S");
  if ((RATE_UNITS as readonly string[]).includes(u)) return u as RateUnit;
  if ((DATA_UNITS as readonly string[]).includes(u)) return u as DataUnit;
  return unit.trim();
}

export function convertToBytes(value: number, unit: string): number {
  if (!Number.isFinite(value) || value < 0) return 0;
  const u = trimUnit(unit);
  const idx = DATA_UNITS.indexOf(u as DataUnit);
  if (idx === -1) return value;
  return value * Math.pow(1024, idx);
}

export function normalizeToBytes(value: number, unit: string): number {
  if (!Number.isFinite(value) || value < 0) return 0;
  const u = trimUnit(unit);
  const list: readonly string[] = RATE_UNITS.includes(u as RateUnit) ? RATE_UNITS : DATA_UNITS;
  const idx = list.indexOf(u);
  if (idx === -1) return value;
  return value * Math.pow(1024, idx);
}

function getDefaultDecimals(unit: string): number {
  const u = unit.trim().toUpperCase();
  if (u === "°C" || u === "°F" || u === "PKTS.") return 0;
  return 2;
}

export function formatValue(value?: number | null, unit = "", decimals?: number): string {
  if (value === undefined || value === null || !Number.isFinite(value) || value < 0) {
    return "--";
  }
  if (value === 0) return "0";
  const dec = decimals ?? getDefaultDecimals(unit);
  return value.toFixed(dec);
}

export function formatMetric(value?: number | null, unit = "", decimals?: number): string {
  const formatted = formatValue(value, unit, decimals);
  if (formatted === "--") return "--";
  return unit ? `${formatted} ${unit}` : formatted;
}

export function formatMetricUnit(metric?: MetricUnit | null, decimals?: number): string {
  if (!metric) return "--";
  return formatMetric(metric.value, metric.unit, decimals);
}

function formatBytes(bytes: number, units: readonly string[]): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "--";
  if (bytes === 0) return `0 ${units[0]}`;
  let idx = 0;
  let scaled = bytes;
  while (idx < units.length - 1 && scaled >= 1024) {
    scaled /= 1024;
    idx++;
  }
  return `${scaled.toFixed(2)} ${units[idx]}`;
}

export const formatIOBytes = (bytes: number): string => formatBytes(bytes, RATE_UNITS);
export const formatDataBytes = (bytes: number): string => formatBytes(bytes, DATA_UNITS);

export function convertDataBytes(value: number, unit: string, target: string): [number, string] {
  if (!Number.isFinite(value) || value < 0) return [0, target];
  if (value === 0) return [0, target];
  const fromUnit = trimUnit(unit);
  const toUnit = trimUnit(target);
  const idx = DATA_UNITS.indexOf(fromUnit as DataUnit);
  const targetIdx = DATA_UNITS.indexOf(toUnit as DataUnit);
  if (targetIdx === -1 || idx === -1 || fromUnit === toUnit) return [value, unit];
  return [value * Math.pow(1024, idx - targetIdx), DATA_UNITS[targetIdx]];
}

/** @deprecated Use convertDataBytes */
export const covertDataBytes = convertDataBytes;
