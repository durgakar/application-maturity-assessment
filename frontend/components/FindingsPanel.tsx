import type { Finding } from "@/lib/types";
import { levelColor } from "@/lib/levels";

interface FindingsPanelProps {
  title: string;
  findings: Finding[];
  accent: string;
}

export function FindingsPanel({ title, findings, accent }: FindingsPanelProps) {
  if (findings.length === 0) {
    return (
      <div className={`rounded-2xl border border-slate-800 bg-slate-900/30 p-5 ${accent}`}>
        <h3 className="mb-2 font-semibold">{title}</h3>
        <p className="text-sm text-slate-500">None detected.</p>
      </div>
    );
  }

  return (
    <div className={`rounded-2xl border border-slate-800 bg-slate-900/30 p-5 ${accent}`}>
      <h3 className="mb-4 font-semibold">
        {title} <span className="text-slate-500">({findings.length})</span>
      </h3>
      <div className="space-y-3">
        {findings.map((f) => (
          <div key={f.id} className="rounded-xl border border-slate-800/80 bg-slate-950/50 p-3">
            <div className="mb-1 flex flex-wrap items-center gap-2">
              <span className="text-sm font-medium text-slate-100">{f.title}</span>
              <span className={`rounded border px-2 py-0.5 text-xs ${levelColor(f.level)}`}>
                {f.category}
              </span>
            </div>
            <p className="text-sm text-slate-400">{f.description}</p>
            {f.evidence && (
              <p className="mt-1 text-xs text-slate-500">Evidence: {f.evidence}</p>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
