type ClassValue = string | false | null | undefined;

export function cn(...classes: ClassValue[]): string {
  return classes.filter(Boolean).join(" ");
}

export const cardBase = "bg-card border border-border rounded-xl";

export const cardHover =
  "transition-all hover:-translate-y-0.5 hover:shadow-xl hover:border-subtle-foreground";

export const sectionHeaderBase =
  "py-2.5 border-b border-border mb-5 cursor-pointer select-none flex justify-between items-center group";

export const sectionTitle =
  "text-lg font-semibold text-card-foreground group-hover:text-foreground";

export const collapseIcon = "text-subtle-foreground transition-transform duration-300";

export const buttonBase = "cursor-pointer transition-colors disabled:opacity-50";

export const buttonVariants = {
  default: "bg-secondary text-secondary-foreground border border-input hover:bg-input",
  primary: "bg-primary border border-primary text-white",
  ghost: "text-muted-foreground hover:bg-secondary hover:text-foreground border border-transparent",
  danger: "bg-destructive text-white hover:bg-destructive-soft border border-transparent",
} as const;

export const buttonSizes = {
  sm: "rounded px-2 py-1 text-xs",
  md: "rounded px-2.5 py-1.5 text-xs",
} as const;

export type ButtonVariant = keyof typeof buttonVariants;
export type ButtonSize = keyof typeof buttonSizes;

export const inputBase =
  "rounded border border-input text-white outline-none transition-colors focus:border-primary-soft disabled:bg-card disabled:border-border disabled:text-subtle-foreground disabled:cursor-not-allowed";

export const badgeBase = "bg-secondary text-card-foreground rounded px-2 py-1 text-xs";

export const switchTrack =
  "relative inline-flex h-6 w-11 items-center rounded-full transition-colors";

export const switchThumb =
  "inline-block h-4 w-4 transform rounded-full bg-white transition-transform";

export const offscreenTextarea = "fixed top-0 left-0 w-px h-px opacity-0 pointer-events-none";

export const checkboxBase =
  "w-4 h-4 rounded border-input text-primary-soft focus:ring-ring bg-secondary";

export const metricHeroValue = "text-xl font-bold font-mono tabular-nums";

export const metricValue = "text-base font-bold font-mono tabular-nums";

export const metricSubValue = "text-sm font-bold font-mono tabular-nums";

export const metricTableCell = "font-mono tabular-nums";

export const throughputTone: Record<string, string> = {
  "B/S": "",
  "KB/S": "bg-secondary/40",
  "MB/S": "bg-info/10 text-info-foreground border border-info/20",
  "GB/S": "bg-warning/10 text-warning-foreground border border-warning/20",
};

const throughputToneFallback =
  "bg-destructive-subtle/15 text-destructive-subtle-foreground border border-destructive-subtle/25";

export function throughputToneClass(unit: string): string {
  return throughputTone[unit.toUpperCase()] ?? throughputToneFallback;
}

export const statusTone: Record<string, string> = {
  运行中: "text-success",
  刷新中: "text-primary-soft",
  错误: "text-destructive-soft",
};

export function statusToneClass(status: string): string {
  return statusTone[status] ?? "text-muted-foreground";
}
