import { publicApi } from "../../shared/api/clients";
import type { LocalAgentOption } from "../../shared/types/studio";

export interface AutoStartStatus {
  enabled: boolean;
  platform: string;
  targetPath: string;
  binaryPath: string;
  supported: boolean;
}

export interface BackgroundRunningStatus {
  enabled: boolean;
  autoStartEnabled: boolean;
  autopilotEnabled: boolean;
  platform: string;
  supported: boolean;
}

export interface SkillDependencyStatus {
  id: string;
  name: string;
  nameKm: string;
  category: "required" | "recommended";
  purpose: string;
  purposeKm: string;
  ready: boolean;
  canInstall: boolean;
  path?: string;
  version?: string;
  installHint?: string;
}

export interface InstallDepResult {
  id: string;
  name: string;
  ok: boolean;
  skipped?: boolean;
  message?: string;
  error?: string;
  path?: string;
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
  ffmpegPath?: string;
  dbEncrypted: boolean;
  encryptionSource: string;
  inDocker: boolean;
  skillDeps?: SkillDependencyStatus[];
  skillRequiredReady?: boolean;
  skillMissingRequiredCount?: number;
  skillMissingRecommendedCount?: number;
  localAgents?: LocalAgentOption[];
  localAgentsInstalledCount?: number;
}

export interface AppSettingsResponse {
  ok: boolean;
  appVersion?: string;
  values: Record<string, string>;
  secretsSet: Record<string, boolean>;
  maskedSecrets: Record<string, string>;
  autostart?: AutoStartStatus;
  backgroundRunning?: BackgroundRunningStatus;
  readiness: AppSettingsReadiness;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  updateAvailable: boolean;
  mode?: "git" | "release";
  behindCount?: number;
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

export async function setBackgroundRunning(
  enabled: boolean,
  syncAutoStart = true,
): Promise<AppSettingsResponse> {
  const { data } = await publicApi.post<AppSettingsResponse>("/settings/background", {
    enabled,
    syncAutoStart,
  });
  return data;
}

export async function checkAppUpdate(): Promise<CheckUpdateResponse> {
  const { data } = await publicApi.get<CheckUpdateResponse>("/settings/update");
  return data;
}

export async function applyAppUpdate(options?: {
  forceRebuild?: boolean;
}): Promise<ApplyUpdateResponse> {
  const { data } = await publicApi.post<ApplyUpdateResponse>(
    "/settings/update/apply",
    {
      forceRebuild: Boolean(options?.forceRebuild),
    },
    { timeout: 0 }
  );
  return data;
}

export interface TestConnectionResponse {
  ok: boolean;
  message: string;
  detail?: string;
}

export async function testSettingsConnection(
  target: "gemini_web" | "gemini_api_key" | "facebook" | "youtube",
  overrides?: Record<string, string>
): Promise<TestConnectionResponse> {
  const { data } = await publicApi.post<TestConnectionResponse>("/settings/test-connection", {
    target,
    values: overrides ?? {},
  });
  return data;
}

export interface InstallFFmpegResponse {
  ok: boolean;
  path?: string;
  message?: string;
  error?: string;
  settings?: AppSettingsResponse;
}

export async function installFfmpegAuto(): Promise<InstallFFmpegResponse> {
  const { data } = await publicApi.post<InstallFFmpegResponse>("/settings/install-ffmpeg", undefined, {
    timeout: 0,
  });
  return data;
}

export interface InstallJobSnapshot {
  id: string;
  status: "idle" | "running" | "done" | "error" | "cancelled";
  mode?: string;
  currentDepId?: string;
  currentDepName?: string;
  stage?: string;
  detail?: string;
  logs?: string[];
  elapsedSec?: number;
  stepIndex: number;
  totalSteps: number;
  percent: number;
  results?: InstallDepResult[];
  error?: string;
  startedAt?: string;
  finishedAt?: string;
}

export interface InstallDepResponse {
  ok: boolean;
  job?: InstallJobSnapshot;
  result?: InstallDepResult;
  message?: string;
  error?: string;
  settings?: AppSettingsResponse;
}

export interface InstallAllDepsResponse {
  ok: boolean;
  job?: InstallJobSnapshot;
  results?: InstallDepResult[];
  message?: string;
  error?: string;
  settings?: AppSettingsResponse;
}

export interface InstallStatusResponse {
  ok: boolean;
  job: InstallJobSnapshot;
  settings?: AppSettingsResponse;
}

export async function installSkillDep(id: string): Promise<InstallDepResponse> {
  const { data } = await publicApi.post<InstallDepResponse>(
    "/settings/install-dep",
    { id },
    { timeout: 0 }
  );
  return data;
}

export async function installAllSkillDeps(includeRecommended = false): Promise<InstallAllDepsResponse> {
  const { data } = await publicApi.post<InstallAllDepsResponse>(
    "/settings/install-all-deps",
    { includeRecommended },
    { timeout: 0 }
  );
  return data;
}

export async function getInstallStatus(): Promise<InstallStatusResponse> {
  const { data } = await publicApi.get<InstallStatusResponse>("/settings/install-status");
  return data;
}

export async function cancelInstallJob(): Promise<InstallStatusResponse> {
  const { data } = await publicApi.post<InstallStatusResponse>("/settings/install-cancel");
  return data;
}

export interface RawEnvResponse {
  ok: boolean;
  path: string;
  exists: boolean;
  content: string;
  example?: string;
  error?: string;
}

export interface SaveRawEnvResponse {
  ok: boolean;
  path: string;
  exists: boolean;
  content: string;
  appliedCount: number;
  settings?: AppSettingsResponse;
  error?: string;
}

export async function getRawEnvFile(): Promise<RawEnvResponse> {
  const { data } = await publicApi.get<RawEnvResponse>("/settings/env");
  return data;
}

export async function saveRawEnvFile(content: string): Promise<SaveRawEnvResponse> {
  const { data } = await publicApi.put<SaveRawEnvResponse>("/settings/env", { content });
  return data;
}

export interface LocalAgentsScanResponse {
  ok: boolean;
  agents: LocalAgentOption[];
  installed: LocalAgentOption[] | null;
  installedCount: number;
  videoCapableCount: number;
  defaultAgent: string;
  platform: string;
}

export async function scanLocalAgents(): Promise<LocalAgentsScanResponse> {
  const { data } = await publicApi.get<LocalAgentsScanResponse>("/settings/local-agents");
  return data;
}

export interface LocalAgentModelItem {
  id: string;
  label: string;
  badge?: string;
  description?: string;
}

export interface LocalAgentModelsResponse {
  ok: boolean;
  agentId: string;
  agentLabel: string;
  models: LocalAgentModelItem[];
}

export async function listLocalAgentModels(
  agent: string,
): Promise<LocalAgentModelsResponse> {
  const { data } = await publicApi.get<LocalAgentModelsResponse>(
    "/settings/local-agents/models",
    { params: { agent }, timeout: 15000 },
  );
  return data;
}

export interface RestartAppResponse {
  ok: boolean;
  restarting: boolean;
  message?: string;
  error?: string;
}

export async function restartApp(): Promise<RestartAppResponse> {
  const { data } = await publicApi.post<RestartAppResponse>("/settings/restart");
  return data;
}

export function waitForServerAndReload(): void {
  window.setTimeout(() => {
    let attempts = 0;
    const poll = window.setInterval(async () => {
      attempts += 1;
      try {
        await getAppSettings();
        window.clearInterval(poll);
        window.location.reload();
      } catch {
        if (attempts >= 25) {
          window.clearInterval(poll);
        }
      }
    }, 1000);
  }, 1800);
}
