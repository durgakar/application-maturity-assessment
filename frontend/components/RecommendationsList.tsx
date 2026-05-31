import type { Recommendation } from "@/lib/types";
import { levelColor, levelLabel } from "@/lib/levels";

interface RecommendationsListProps {
  recommendations: Recommendation[];
}

export function RecommendationsList({ recommendations }: RecommendationsListProps) {
  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/40 p-5">
      <h3 className="mb-4 text-lg font-semibold">Priority Recommendations</h3>
      <div className="space-y-3">
        {recommendations.map((rec) => (
          <div
            key={`${rec.priority}-${rec.title}`}
            className="flex gap-4 rounded-xl border border-slate-800 bg-slate-950/50 p-4"
          >
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-indigo-500/20 text-sm font-bold text-indigo-300">
              {rec.priority}
            </div>
            <div className="min-w-0 flex-1">
              <div className="mb-1 flex flex-wrap items-center gap-2">
                <span className="font-medium text-slate-100">{rec.title}</span>
                <span className="text-xs text-slate-500">{rec.category}</span>
              </div>
              <p className="mb-2 text-sm text-slate-400">{rec.description}</p>
              <div className="flex flex-wrap gap-2 text-xs">
                <span className={`rounded border px-2 py-0.5 ${levelColor(rec.fromLevel)}`}>
                  {levelLabel(rec.fromLevel)}
                </span>
                <span className="text-slate-600">→</span>
                <span className={`rounded border px-2 py-0.5 ${levelColor(rec.toLevel)}`}>
                  {levelLabel(rec.toLevel)}
                </span>
                <span className="rounded bg-slate-800 px-2 py-0.5 text-slate-400">
                  Impact: {rec.impact}
                </span>
                <span className="rounded bg-slate-800 px-2 py-0.5 text-slate-400">
                  Effort: {rec.effort}
                </span>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
