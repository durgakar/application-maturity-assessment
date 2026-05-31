import type { MaturityLevel } from "@/lib/types";

export function levelColor(level: MaturityLevel) {
  switch (level) {
    case "good":
      return "text-emerald-400 border-emerald-500/40 bg-emerald-500/10";
    case "bad":
      return "text-amber-400 border-amber-500/40 bg-amber-500/10";
    case "ugly":
      return "text-red-400 border-red-500/40 bg-red-500/10";
  }
}

export function levelDot(level: MaturityLevel) {
  switch (level) {
    case "good":
      return "bg-emerald-500";
    case "bad":
      return "bg-amber-500";
    case "ugly":
      return "bg-red-500";
  }
}

export function levelLabel(level: MaturityLevel) {
  return level.charAt(0).toUpperCase() + level.slice(1);
}
