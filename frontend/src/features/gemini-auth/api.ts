import { publicApi } from "../../shared/api/clients";

export interface GeminiAuthAccount {
  id: string;
  label: string;
  email: string;
  profileDir: string;
  isActive: boolean;
  autoKeepAlive: boolean;
  status: "healthy" | "expiring" | "expired" | "needs_login" | "error" | string;
  activeModel?: string;
  hasRefreshToken: boolean;
  expiresAt: string;
  lastCheckedAt: string;
  lastRefreshedAt: string;
  lastError: string;
  createdAt: string;
  updatedAt: string;
}

export interface ChromeProfileOption {
  id: string;
  browser: string;
  userDataDir: string;
  profileDir: string;
  displayName: string;
  email?: string;
}

export interface GeminiAuthStatus {
  ok: boolean;
  platform?: string;
  inDocker?: boolean;
  browserInstalled: boolean;
  browserName?: string;
  browserPath: string;
  liveChromeConnected?: boolean;
  liveChromePermissionDenied?: boolean;
  liveChromeBrowser?: string;
  liveChromePort?: number;
  liveChromeHintUrl?: string;
  desktopAppInstalled?: boolean;
  desktopAppRunning?: boolean;
  desktopAppPath?: string;
  obscuraInstalled: boolean;
  obscuraPath: string;
  savedBrowserPath?: string;
  savedObscuraPath?: string;
  fastEngine: "obscura" | "chrome-headless" | string;
  keepAliveRunning: boolean;
  keepAliveIntervalMin: number;
  lastSweepAt: string;
  healthyCount: number;
  totalCount: number;
  accounts: GeminiAuthAccount[];
  chromeProfiles?: ChromeProfileOption[];
}

export interface GeminiLoginSession {
  accountId: string;
  mode?: "chrome" | "desktop" | string;
  stage?: "launching" | "waiting_signin" | "capturing" | "verifying" | "authenticated" | "error" | string;
  status: "waiting_browser" | "authenticated" | "error" | string;
  currentUrl?: string;
  output: string;
  error?: string;
  errorCode?: string;
  startedAt: string;
  endedAt?: string;
}

export async function getGeminiAuthStatus(): Promise<GeminiAuthStatus> {
  const res = await publicApi.get<GeminiAuthStatus>("/gemini-auth/status");
  return res.data;
}

export async function createGeminiAccount(
  label: string,
  autoKeepAlive = true,
): Promise<GeminiAuthAccount> {
  const res = await publicApi.post<{ ok: boolean; account: GeminiAuthAccount }>(
    "/gemini-auth/accounts",
    { label, autoKeepAlive },
  );
  return res.data.account;
}

export async function updateGeminiAccount(
  id: string,
  payload: { label?: string; autoKeepAlive?: boolean },
): Promise<GeminiAuthAccount> {
  const res = await publicApi.patch<{ ok: boolean; account: GeminiAuthAccount }>(
    `/gemini-auth/accounts/${encodeURIComponent(id)}`,
    payload,
  );
  return res.data.account;
}

export async function deleteGeminiAccount(id: string): Promise<void> {
  await publicApi.delete(`/gemini-auth/accounts/${encodeURIComponent(id)}`);
}

export async function activateGeminiAccount(id: string): Promise<void> {
  await publicApi.post(`/gemini-auth/accounts/${encodeURIComponent(id)}/activate`);
}

export async function startGeminiLogin(
  id: string,
  options?: string | { chromeProfile?: string; mode?: "chrome" | "desktop" },
): Promise<GeminiLoginSession> {
  const payload =
    typeof options === "string"
      ? options
        ? { chromeProfile: options }
        : {}
      : options ?? {};
  const res = await publicApi.post<{ ok: boolean; session: GeminiLoginSession }>(
    `/gemini-auth/accounts/${encodeURIComponent(id)}/login`,
    payload,
  );
  return res.data.session;
}

export async function cancelGeminiLogin(id: string): Promise<void> {
  await publicApi.post(`/gemini-auth/accounts/${encodeURIComponent(id)}/login-cancel`);
}

export async function getGeminiLoginStatus(id: string): Promise<{
  session: GeminiLoginSession | null;
  account: GeminiAuthAccount | null;
}> {
  const res = await publicApi.get<{
    ok: boolean;
    session: GeminiLoginSession | null;
    account: GeminiAuthAccount | null;
  }>(`/gemini-auth/accounts/${encodeURIComponent(id)}/login-status`);
  return { session: res.data.session, account: res.data.account };
}

export async function checkGeminiAccount(id: string): Promise<GeminiAuthAccount> {
  const res = await publicApi.post<{ ok: boolean; account: GeminiAuthAccount }>(
    `/gemini-auth/accounts/${encodeURIComponent(id)}/check`,
  );
  return res.data.account;
}

export async function refreshGeminiAccount(id: string): Promise<{
  ok: boolean;
  error?: string;
  account: GeminiAuthAccount;
}> {
  const res = await publicApi.post<{
    ok: boolean;
    error?: string;
    account: GeminiAuthAccount;
  }>(`/gemini-auth/accounts/${encodeURIComponent(id)}/refresh`);
  return res.data;
}

export async function checkAllGeminiAccounts(): Promise<GeminiAuthAccount[]> {
  const res = await publicApi.post<{ ok: boolean; accounts: GeminiAuthAccount[] }>(
    "/gemini-auth/check-all",
  );
  return res.data.accounts ?? [];
}

export async function askGeminiWeb(
  prompt: string,
  accountId = "",
): Promise<{ reply: string; account: GeminiAuthAccount }> {
  const res = await publicApi.post<{
    ok: boolean;
    reply: string;
    account: GeminiAuthAccount;
  }>("/gemini-auth/ask", { prompt, accountId });
  return { reply: res.data.reply, account: res.data.account };
}

export async function saveGeminiEngineConfig(payload: {
  browserPath: string;
  obscuraPath: string;
}): Promise<GeminiAuthStatus> {
  const res = await publicApi.post<GeminiAuthStatus>(
    "/gemini-auth/engine",
    payload,
  );
  return res.data;
}

export async function importGeminiCookies(
  id: string,
  cookies: string,
): Promise<GeminiAuthAccount> {
  const res = await publicApi.post<{ ok: boolean; account: GeminiAuthAccount }>(
    `/gemini-auth/accounts/${encodeURIComponent(id)}/import-cookies`,
    { cookies },
  );
  return res.data.account;
}

export async function openGeminiDesktopApp(id: string): Promise<void> {
  await publicApi.post(
    `/gemini-auth/accounts/${encodeURIComponent(id)}/open-desktop`,
  );
}

export async function openGeminiDefaultBrowser(): Promise<void> {
  await publicApi.post("/gemini-auth/open-browser");
}

export async function openMacPrivacySettings(): Promise<void> {
  await publicApi.post("/gemini-auth/open-privacy-settings");
}
