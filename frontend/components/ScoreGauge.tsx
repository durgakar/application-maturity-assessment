import type { MaturityLevel } from "@/lib/types";
import { levelColor, levelLabel } from "@/lib/levels";

interface ScoreGaugeProps {
  score: number;
  level: MaturityLevel;
}

export function ScoreGauge({ score, level }: ScoreGaugeProps) {
  const circumference = 2 * Math.PI * 54;
  const offset = circumference - (score / 100) * circumference;

  return (
    <div className="flex flex-col items-center gap-3">
      <div className="relative h-36 w-36">
        <svg className="h-full w-full -rotate-90" viewBox="0 0 120 120">
          <circle cx="60" cy="60" r="54" fill="none" stroke="#1f2937" strokeWidth="10" />
          <circle
            cx="60"
            cy="60"
            r="54"
            fill="none"
            stroke={level === "good" ? "#22c55e" : level === "bad" ? "#f59e0b" : "#ef4444"}
            strokeWidth="10"
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={offset}
            className="transition-all duration-700"
          />
        </svg>
        <div className="absolute inset-0 flex flex-col items-center justify-center">
          <span className="text-3xl font-bold">{score}</span>
          <span className="text-xs text-slate-400">/ 100</span>
        </div>
      </div>
      <span className={`rounded-full border px-4 py-1 text-sm font-semibold ${levelColor(level)}`}>
        {levelLabel(level)}
      </span>
    </div>
  );
}
