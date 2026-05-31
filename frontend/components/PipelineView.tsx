import type { PipelineStage } from "@/lib/types";
import { levelColor, levelDot, levelLabel } from "@/lib/levels";

interface PipelineViewProps {
  category: string;
  pipeline: PipelineStage[];
}

function stageRing(status: PipelineStage["status"]) {
  switch (status) {
    case "completed":
      return "ring-emerald-500/60 bg-emerald-500/5";
    case "current":
      return "ring-indigo-500 bg-indigo-500/10 shadow-lg shadow-indigo-500/20";
    default:
      return "ring-slate-700 bg-slate-900/50 opacity-70";
  }
}

export function PipelineView({ category, pipeline }: PipelineViewProps) {
  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/40 p-5">
      <h3 className="mb-4 text-lg font-semibold text-slate-100">{category}</h3>
      <div className="flex flex-col gap-4 md:flex-row md:items-stretch">
        {pipeline.map((stage, idx) => (
          <div key={stage.level} className="flex flex-1 flex-col md:flex-row md:items-stretch">
            <div
              className={`flex flex-1 flex-col rounded-xl border border-slate-800 p-4 ring-2 ${stageRing(stage.status)}`}
            >
              <div className="mb-2 flex items-center gap-2">
                <span className={`h-2.5 w-2.5 rounded-full ${levelDot(stage.level)}`} />
                <span className={`text-sm font-bold ${levelColor(stage.level).split(" ")[0]}`}>
                  {levelLabel(stage.level)}
                </span>
                {stage.status === "current" && (
                  <span className="ml-auto rounded bg-indigo-500/20 px-2 py-0.5 text-xs text-indigo-300">
                    You are here
                  </span>
                )}
                {stage.status === "completed" && (
                  <span className="ml-auto text-xs text-emerald-400">Done</span>
                )}
              </div>
              <ul className="mb-3 space-y-1 text-xs text-slate-400">
                {stage.requirements.map((req) => (
                  <li key={req} className="flex gap-1.5">
                    <span className="text-slate-600">•</span>
                    {req}
                  </li>
                ))}
              </ul>
              {stage.actionsToReach && stage.actionsToReach.length > 0 && (
                <div className="mt-auto rounded-lg border border-slate-700/80 bg-slate-950/60 p-3">
                  <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-indigo-300">
                    To improve
                  </p>
                  <ul className="max-h-32 space-y-1 overflow-y-auto text-xs text-slate-300">
                    {stage.actionsToReach.slice(0, 4).map((action) => (
                      <li key={action} className="leading-relaxed">
                        → {action}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
            {idx < pipeline.length - 1 && (
              <div className="hidden items-center px-2 text-slate-600 md:flex">→</div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
