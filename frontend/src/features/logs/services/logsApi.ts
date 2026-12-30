import { publicApi } from "../../../shared/api/clients";
import {
  clearActivityLogs,
  getActivitySummary,
  listActivityLogs,
  searchAuditLogs,
  type ActivityLogEntry,
  type AuditLogEntry,
  type FeatureUsageStat,
} from "../../../shared/api/hub";
import type {
  ActivityIntelligenceResponse,
  LogsReportResponse,
  LogsReportScope,
  LogsTimeframeDays,
} from "../types/logs";

export {
  clearActivityLogs,
  getActivitySummary,
  listActivityLogs,
  searchAuditLogs,
  type ActivityLogEntry,
  type AuditLogEntry,
  type FeatureUsageStat,
};

export async function getActivityIntelligence(
  days: LogsTimeframeDays,
): Promise<ActivityIntelligenceResponse> {
  const { data } = await publicApi.get<ActivityIntelligenceResponse>(
    "/activity/intelligence",
    {
      params: { days },
    },
  );
  return data;
}

export async function getLogsReport(params: {
  scope: LogsReportScope;
  days: LogsTimeframeDays;
  save?: boolean;
}): Promise<LogsReportResponse> {
  const { data } = await publicApi.get<LogsReportResponse>("/activity/report", {
    params: {
      scope: params.scope,
      format: "json",
      days: params.days,
      save: params.save ? 1 : 0,
    },
  });
  return data;
}

export async function saveLogsReport(payload: {
  scope: LogsReportScope;
  days: LogsTimeframeDays;
}): Promise<LogsReportResponse> {
  const { data } = await publicApi.post<LogsReportResponse>(
    "/activity/report/save",
    payload,
  );
  return data;
}
