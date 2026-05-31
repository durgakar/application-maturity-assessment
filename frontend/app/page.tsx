"use client";

import { useState } from "react";
import { analyzeApplication } from "@/lib/api";
import type { AnalysisResult } from "@/lib/types";
import { ScoreGauge } from "@/components/ScoreGauge";
import { PipelineView } from "@/components/PipelineView";
import { FindingsPanel } from "@/components/FindingsPanel";
import { RecommendationsList } from "@/components/RecommendationsList";

export default function HomePage() {
  const [url, setUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<AnalysisResult | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setResult(null);
    try {
      const data = await analyzeApplication(url);
      setResult(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="mx-auto max-w-6xl px-4 py-10">
      <header className="mb-10 text-center">
        <p className="mb-2 text-sm font-medium uppercase tracking-widest text-indigo-400">
          Application Maturity Agent
        </p>
        <h1 className="mb-3 text-4xl font-bold tracking-tight text-white md:text-5xl">
          The Good, The Bad &amp; The Ugly
        </h1>
        <p className="mx-auto max-w-2xl text-slate-400">
          Enter any web application URL. Get a maturity score, pipeline view, and actionable
          recommendations to move from Ugly → Bad → Good.
        </p>
      </header>

      <form
        onSubmit={handleSubmit}
        className="mx-auto mb-10 flex max-w-3xl flex-col gap-3 sm:flex-row"
      >
        <input
          type="text"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://example.com"
          required
          className="flex-1 rounded-xl border border-slate-700 bg-slate-900/80 px-4 py-3 text-slate-100 outline-none ring-indigo-500 placeholder:text-slate-600 focus:ring-2"
        />
        <button
          type="submit"
          disabled={loading}
          className="rounded-xl bg-indigo-600 px-6 py-3 font-semibold text-white transition hover:bg-indigo-500 disabled:opacity-50"
        >
          {loading ? "Analyzing…" : "Analyze"}
        </button>
      </form>

      {error && (
        <div className="mx-auto mb-8 max-w-3xl rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-red-300">
          {error}
        </div>
      )}

      {result && (
        <div className="space-y-8 animate-in fade-in">
          <section className="grid gap-6 rounded-2xl border border-slate-800 bg-slate-900/40 p-6 md:grid-cols-[auto_1fr]">
            <ScoreGauge score={result.overallScore} level={result.overallLevel} />
            <div>
              <h2 className="mb-2 text-xl font-semibold">Executive Summary</h2>
              <p className="mb-4 text-slate-300">{result.summary}</p>
              <div className="flex flex-wrap gap-4 text-sm text-slate-400">
                <span>URL: {result.finalUrl}</span>
                <span>Status: {result.statusCode}</span>
                <span>Response: {result.responseTimeMs}ms</span>
                <span>Analyzed: {new Date(result.analyzedAt).toLocaleString()}</span>
              </div>
            </div>
          </section>

          <section>
            <h2 className="mb-4 text-xl font-semibold">Maturity Pipeline by Category</h2>
            <p className="mb-6 text-sm text-slate-400">
              Each category shows where you stand on the Ugly → Bad → Good journey and what to fix
              next.
            </p>
            <div className="space-y-6">
              {result.categories.map((cat) => (
                <PipelineView key={cat.category} category={cat.category} pipeline={cat.pipeline} />
              ))}
            </div>
          </section>

          <section className="grid gap-6 lg:grid-cols-3">
            <FindingsPanel title="The Good" findings={result.good} accent="border-t-2 border-t-emerald-500/50" />
            <FindingsPanel title="The Bad" findings={result.bad} accent="border-t-2 border-t-amber-500/50" />
            <FindingsPanel title="The Ugly" findings={result.ugly} accent="border-t-2 border-t-red-500/50" />
          </section>

          <RecommendationsList recommendations={result.recommendations} />
        </div>
      )}
    </main>
  );
}
