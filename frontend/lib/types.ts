export type MaturityLevel = "ugly" | "bad" | "good";

export interface Finding {
  id: string;
  category: string;
  title: string;
  description: string;
  level: MaturityLevel;
  impact: string;
  evidence?: string;
}

export interface PipelineStage {
  level: MaturityLevel;
  label: string;
  status: "current" | "completed" | "upcoming";
  requirements: string[];
  actionsToReach?: string[];
}

export interface CategoryScore {
  category: string;
  score: number;
  level: MaturityLevel;
  maxScore: number;
  pipeline: PipelineStage[];
  findings: Finding[];
}

export interface Recommendation {
  priority: number;
  title: string;
  description: string;
  category: string;
  effort: string;
  impact: string;
  fromLevel: MaturityLevel;
  toLevel: MaturityLevel;
}

export interface AnalysisResult {
  url: string;
  finalUrl: string;
  analyzedAt: string;
  overallScore: number;
  overallLevel: MaturityLevel;
  responseTimeMs: number;
  statusCode: number;
  categories: CategoryScore[];
  good: Finding[];
  bad: Finding[];
  ugly: Finding[];
  recommendations: Recommendation[];
  summary: string;
}
