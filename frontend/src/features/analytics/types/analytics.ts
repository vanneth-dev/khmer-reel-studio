import type { SocialPlatform } from "../../../shared/api/hub";

export type HealthStatus = "healthy" | "warning" | "critical" | "idle";
export type InsightSeverity = "high" | "medium" | "low";
export type InsightArea = "system" | "skill" | "pipeline" | "content";
export type ReportScope = "all" | "system" | "skills" | "content";
export type AnalyticsTabId = "overview" | "system" | "skills" | "content" | "report";
export type TimeframeDays = 7 | 14 | 30 | 90;
export type PlatformFilter = SocialPlatform | "all";

export interface DailyActivityPoint {
  date: string;
  events: number;
  errors: number;
  userEvents: number;
  agentEvents: number;
  avgLatencyMs: number;
}

export interface PlatformPerfStat {
  platform: string;
  posts: number;
  views: number;
  likes: number;
  comments: number;
  shares: number;
  reach: number;
  engagementRate: number;
}

export interface FeatureUsageStat {
  feature: string;
  label: string;
  route: string;
  category: string;
  totalEvents: number;
  pageViews: number;
  apiCalls: number;
  uiActions: number;
  userEvents: number;
  agentEvents: number;
  errorCount: number;
  avgLatencyMs: number;
  lastUsedAt: string;
  recommendation: string;
  reason: string;
}

export interface PipelineNodeStat {
  id: string;
  label: string;
  stage: number;
  status: HealthStatus;
  metricLabel: string;
  metricValue: string;
  subMetric: string;
  errorCount: number;
  healthScore: number;
}

export interface SkillHealthItem {
  id: string;
  name: string;
  description: string;
  relativePath: string;
  moduleCount: number;
  lineCount: number;
  sizeKb: number;
  updatedAt: string;
  healthScore: number;
  status: HealthStatus;
  signals: string[];
  improvements: string[];
}

export interface SkillDepItem {
  id: string;
  name: string;
  nameKm: string;
  category: string;
  purpose: string;
  purposeKm: string;
  ready: boolean;
  version?: string;
}

export interface MemoryHealthStat {
  autoApply: boolean;
  preferredVoice: string;
  enabledRules: number;
  totalRules: number;
  pronunciationFixes: number;
  totalRuns: number;
  goodRuns: number;
  badRuns: number;
  goodRate: number;
}

export interface RecentErrorItem {
  source: string;
  target: string;
  message: string;
  at: string;
}

export interface AutomationHealthStat {
  enabled: boolean;
  autoGenEnabled: boolean;
  preset: string;
  recentRuns: number;
  okRuns: number;
  failedRuns: number;
  recentErrors: RecentErrorItem[];
}

export interface SmartInsight {
  id: string;
  severity: InsightSeverity;
  area: InsightArea;
  title: string;
  detail: string;
  action: string;
}

export interface SystemIntelligenceSummary {
  totalViews: number;
  totalLikes: number;
  totalComments: number;
  totalShares: number;
  totalReach: number;
  engagementRate: number;
  trackedPosts: number;
  totalActivityEvents: number;
  apiErrorCount: number;
  apiErrorRate: number;
  avgLatencyMs: number;
  userEvents: number;
  agentEvents: number;
  connectedChannels: number;
  healthyChannels: number;
  totalProjects: number;
  renderedProjects: number;
  publishedJobs: number;
  failedJobs: number;
  queuedJobs: number;
  publishSuccessRate: number;
  skillsCount: number;
  skillDepsReady: number;
  skillDepsTotal: number;
  skillRequiredMissing: number;
  memoryRulesEnabled: number;
  memoryVoiceRuns: number;
  memoryGoodRate: number;
  hooksTracked: number;
}

export interface SystemIntelligenceResponse {
  ok: boolean;
  generatedAt: string;
  days: number;
  platform: string;
  overallHealthScore: number;
  healthScores: {
    system: number;
    skills: number;
    pipeline: number;
    content: number;
  };
  summary: SystemIntelligenceSummary;
  dailyActivity: DailyActivityPoint[];
  platformBreakdown: PlatformPerfStat[];
  featureUsage: FeatureUsageStat[];
  pipelineNodes: PipelineNodeStat[];
  skills: SkillHealthItem[];
  skillDependencies: SkillDepItem[];
  memoryHealth: MemoryHealthStat;
  automation: AutomationHealthStat;
  insights: SmartInsight[];
  reportFilePath: string;
  reportApiPath: string;
}

export interface AnalyticsReportResponse {
  ok: boolean;
  generatedAt: string;
  scope: ReportScope;
  days: number;
  platform: string;
  saved: boolean;
  reportPath: string;
  directPromptUrl: string;
  directMarkdownUrl: string;
  markdownReport: string;
  aiPrompt: string;
  overallHealthScore: number;
}
