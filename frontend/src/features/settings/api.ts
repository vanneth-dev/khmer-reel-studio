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
  values: Record<string, string>;
  secretsSet: Record<string, boolean>;
  maskedSecrets: Record<string, string>;
  autostart?: AutoStartStatus;
  readiness: AppSettingsReadiness;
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
