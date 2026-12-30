import type {
  ActivityLogEntry,
  AuditLogEntry,
  FeatureUsageStat,
} from "../../../shared/api/hub";

export type { ActivityLogEntry, AuditLogEntry, FeatureUsageStat };

export type LogsTabId = "usage" | "activity" | "publish" | "report";
export type LogsTimeframeDays = 7 | 14 | 30 | 90 | 0;
export type LogsHealthStatus = "healthy" | "warning" | "critical" | "idle";
export type LogsInsightSeverity = "high" | "medium" | "low";
export type LogsInsightArea = "reliability" | "performance" | "adoption" | "publish";
export type LogsReportScope = "all" | "errors" | "performance" | "usage" | "publish";

export interface ExtendedFeatureUsageStat extends FeatureUsageStat {
  avgLatencyMs?: number;
}

export interface DailyActivityPoint {
  date: string;
  events: number;
  errors: number;
  userEvents: number;
  agentEvents: number;
  avgLatencyMs: number;
}

export interface BreakdownSlice {
  key: string;
  label: string;
  count: number;
  share: number;
}

export interface ActionErrorStat {
  action: string;
  feature: string;
  method: string;
  path: string;
  totalCount: number;
  errorCount: number;
  errorRate: number;
  lastStatusCode: number;
  avgLatencyMs: number;
  lastSeenAt: string;
}

export interface SlowActionStat {
  action: string;
  feature: string;
  method: string;
  path: string;
  calls: number;
  avgLatencyMs: number;
  maxLatencyMs: number;
  errorCount: number;
}

export interface PublishErrorItem {
  id: number;
  platform: string;
  action: string;
  target: string;
  errorMessage: string;
  detail: string;
  createdAt: string;
}

export interface ActivityInsight {
  id: string;
  severity: LogsInsightSeverity;
  area: LogsInsightArea;
  title: string;
  detail: string;
  action: string;
}

export interface ActivityOverviewMetrics {
  totalEvents: number;
  totalErrors: number;
  errorRate: number;
  avgLatencyMs: number;
  userEvents: number;
  agentEvents: number;
  systemEvents: number;
  pageViews: number;
  apiCalls: number;
  uiActions: number;
  publishTotal: number;
  publishOkCount: number;
  publishErrorCount: number;
  highUsageFeatures: number;
  errorHotspotFeatures: number;
  pruneCandidateFeatures: number;
}

export interface ActivityIntelligenceResponse {
  ok: boolean;
  generatedAt: string;
  days: number;
  dbPath: string;
  reliabilityScore: number;
  status: LogsHealthStatus;
  overview: ActivityOverviewMetrics;
  dailyActivity: DailyActivityPoint[];
  actorBreakdown: BreakdownSlice[];
  statusBreakdown: BreakdownSlice[];
  eventTypeBreakdown: BreakdownSlice[];
  features: ExtendedFeatureUsageStat[];
  topFailingActions: ActionErrorStat[];
  slowestActions: SlowActionStat[];
  recentPublishErrors: PublishErrorItem[];
  insights: ActivityInsight[];
  reportFilePath: string;
  reportApiPath: string;
}

export interface LogsReportResponse {
  ok: boolean;
  generatedAt: string;
  scope: LogsReportScope;
  days: number;
  saved: boolean;
  reportPath: string;
  directPromptUrl: string;
  directMarkdownUrl: string;
  markdownReport: string;
  aiPrompt: string;
  reliabilityScore: number;
}
