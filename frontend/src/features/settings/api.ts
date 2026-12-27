import { publicApi } from "../../shared/lib/api/clients";

export interface AutoStartStatus {
  enabled: boolean;
  platform: string;
  targetPath: string;
  binaryPath: string;
  supported: boolean;
}

export interface AppSettingsReadiness {
  browserReady: boolean;
  browserPath: string;
  obscuraReady: boolean;
  obscuraPath: string;
  geminiReady: boolean;
  geminiHealthyCount: number;
  geminiTotalCount: number;
  ffmpegReady: boolean;
  dbEncrypted: boolean;
  encryptionSource: string;
  inDocker: boolean;
}

export interface AppSettingsResponse {
  ok: boolean;
  appVersion?: string;
  values: Record<string, string>;
  secretsSet: Record<string, boolean>;
  maskedSecrets: Record<string, string>;
  autostart?: AutoStartStatus;
  readiness: AppSettingsReadiness;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  updateAvailable: boolean;
  releaseName?: string;
  releaseNotes?: string;
  releaseUrl?: string;
  publishedAt?: string;
  assetName?: string;
  assetUrl?: string;
  assetSize?: number;
  platform: string;
  checkedAt: string;
  error?: string;
}

export interface CheckUpdateResponse {
  ok: boolean;
  update: UpdateInfo;
  error?: string;
}

export interface ApplyUpdateResponse {
  ok: boolean;
  result?: {
    updated: boolean;
    previousVersion: string;
    newVersion: string;
    restartPending: boolean;
    message: string;
  };
  error?: string;
}

export async function getAppSettings(): Promise<AppSettingsResponse> {
  const { data } = await publicApi.get<AppSettingsResponse>("/settings");
  return data;
}

export async function saveAppSettings(payload: {
  values?: Record<string, string>;
  clear?: string[];
}): Promise<AppSettingsResponse> {
  const { data } = await publicApi.put<AppSettingsResponse>("/settings", payload);
  return data;
}

export async function setAppAutoStart(enabled: boolean): Promise<AppSettingsResponse> {
  const { data } = await publicApi.post<AppSettingsResponse>("/settings/autostart", {
    enabled,
  });
  return data;
}

export async function checkAppUpdate(): Promise<CheckUpdateResponse> {
  const { data } = await publicApi.get<CheckUpdateResponse>("/settings/update");
  return data;
}

export async function applyAppUpdate(): Promise<ApplyUpdateResponse> {
  const { data } = await publicApi.post<ApplyUpdateResponse>("/settings/update/apply");
  return data;
}
