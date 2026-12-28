import { publicApi } from "./clients";
import type { SocialDestination, SocialPlatform } from "./hub";

export interface DiscoveredChannel {
  id: string;
  platform: SocialPlatform;
  name: string;
  handle?: string;
  avatarUrl?: string;
  followers?: number;
  category?: string;
  alreadyConnected: boolean;
  destinationId?: string;
}

export interface ChannelConnectSession {
  sessionId: string;
  platform: SocialPlatform;
  mode: "oauth" | "browser" | "token" | string;
  stage: "launching" | "waiting_signin" | "discovering" | "selecting" | "connected" | "error" | string;
  status: "pending" | "selecting" | "connected" | "error" | string;
  message: string;
  error?: string;
  authUrl?: string;
  discovered?: DiscoveredChannel[];
  savedIds?: string[];
  startedAt: string;
  endedAt?: string;
}

export interface ChannelAccountSummary {
  id: string;
  platform: SocialPlatform;
  name: string;
  handle: string;
  avatarUrl?: string;
  status: "connected" | "needs_reconnect" | "not_connected" | string;
  friendlyStatus: string;
  permissionsSummary?: string;
  lastCheckedAt?: string;
  lastError?: string;
  enabled: boolean;
}

export interface ChannelPlatformOverview {
  platform: SocialPlatform;
  status: "connected" | "needs_reconnect" | "not_connected" | string;
  connectedCount: number;
  needsReconnectCount: number;
  hasOneClickReady: boolean;
  accounts: ChannelAccountSummary[];
}

export interface ChannelsOverviewResponse {
  ok: boolean;
  encryptionSource: string;
  browserInstalled: boolean;
  oauthBrokerConfigured?: boolean;
  platforms: ChannelPlatformOverview[];
}

export async function getChannelsOverview(): Promise<ChannelsOverviewResponse> {
  const res = await publicApi.get<ChannelsOverviewResponse>("/channels/overview");
  return res.data;
}

export async function refreshAllChannels(): Promise<{
  ok: boolean;
  checked: number;
  connected: number;
  needsReconnect: number;
}> {
  const res = await publicApi.post<{
    ok: boolean;
    checked: number;
    connected: number;
    needsReconnect: number;
  }>("/channels/refresh-all");
  return res.data;
}

export async function getChannelConnectStatus(
  sessionId: string,
): Promise<ChannelConnectSession> {
  const res = await publicApi.get<{ ok: boolean; session: ChannelConnectSession }>(
    `/channels/connect/${encodeURIComponent(sessionId)}/status`,
  );
  return res.data.session;
}

export async function cancelChannelConnect(sessionId: string): Promise<void> {
  await publicApi.post(`/channels/connect/${encodeURIComponent(sessionId)}/cancel`);
}

export async function startYouTubeConnect(payload?: {
  clientId?: string;
  clientSecret?: string;
  refreshToken?: string;
}): Promise<ChannelConnectSession> {
  const res = await publicApi.post<{ ok: boolean; session: ChannelConnectSession }>(
    "/channels/connect/youtube/start",
    payload ?? {},
  );
  return res.data.session;
}

export async function startMetaConnect(payload?: {
  appId?: string;
  appSecret?: string;
  userAccessToken?: string;
}): Promise<ChannelConnectSession> {
  const res = await publicApi.post<{ ok: boolean; session: ChannelConnectSession }>(
    "/channels/connect/meta/start",
    payload ?? {},
  );
  return res.data.session;
}

export async function startTikTokConnect(payload?: {
  clientKey?: string;
  clientSecret?: string;
  mode?: "auto" | "oauth" | "browser";
}): Promise<ChannelConnectSession> {
  const res = await publicApi.post<{ ok: boolean; session: ChannelConnectSession }>(
    "/channels/connect/tiktok/start",
    payload ?? {},
  );
  return res.data.session;
}

export async function saveDiscoveredChannels(
  platform: "youtube" | "meta" | "tiktok",
  sessionId: string,
  selectedIds: string[],
): Promise<{ ok: boolean; count: number; destinations: SocialDestination[] }> {
  const res = await publicApi.post<{
    ok: boolean;
    count: number;
    destinations: SocialDestination[];
  }>(`/channels/connect/${platform}/save`, { sessionId, selectedIds });
  return res.data;
}

export async function verifyAndSaveTelegram(payload: {
  botToken: string;
  chatId: string;
  name?: string;
}): Promise<{
  ok: boolean;
  destination: SocialDestination;
  botUsername: string;
  channelName: string;
  handle: string;
}> {
  const res = await publicApi.post<{
    ok: boolean;
    destination: SocialDestination;
    botUsername: string;
    channelName: string;
    handle: string;
  }>("/channels/connect/telegram/verify-save", payload);
  return res.data;
}
