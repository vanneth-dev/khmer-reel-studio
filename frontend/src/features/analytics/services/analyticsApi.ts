import { publicApi } from "../../../shared/api/clients";
import {
  getCachedAnalytics,
  getHookAudit,
  PLATFORM_META,
  saveWinningHooksRules,
  syncAnalyticsFromAPIs,
  syncHookAuditCsv,
  type AnalyticsResponse,
  type HookAuditResponse,
  type SocialPlatform,
} from "../../../shared/api/hub";
import type {
  AnalyticsReportResponse,
  PlatformFilter,
  ReportScope,
  SystemIntelligenceResponse,
  TimeframeDays,
} from "../types/analytics";

export {
  getCachedAnalytics,
  getHookAudit,
  PLATFORM_META,
  saveWinningHooksRules,
  syncAnalyticsFromAPIs,
  syncHookAuditCsv,
  type AnalyticsResponse,
  type HookAuditResponse,
  type SocialPlatform,
};

export async function getSystemIntelligence(
  days: TimeframeDays,
  platform: PlatformFilter,
): Promise<SystemIntelligenceResponse> {
  const { data } = await publicApi.get<SystemIntelligenceResponse>(
    "/analytics/intelligence",
    {
      params: {
        days,
        platform,
      },
    },
  );
  return data;
}

export async function getAnalyticsReport(params: {
  scope: ReportScope;
  days: TimeframeDays;
  platform: PlatformFilter;
  save?: boolean;
}): Promise<AnalyticsReportResponse> {
  const { data } = await publicApi.get<AnalyticsReportResponse>(
    "/analytics/report",
    {
      params: {
        scope: params.scope,
        format: "json",
        days: params.days,
        platform: params.platform,
        save: params.save ? 1 : 0,
      },
    },
  );
  return data;
}

export async function saveAnalyticsReport(payload: {
  scope: ReportScope;
  days: TimeframeDays;
  platform: PlatformFilter;
}): Promise<AnalyticsReportResponse> {
  const { data } = await publicApi.post<AnalyticsReportResponse>(
    "/analytics/report/save",
    payload,
  );
  return data;
}
