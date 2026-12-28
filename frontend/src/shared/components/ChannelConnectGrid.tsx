import React, { useCallback, useEffect, useState } from "react";
import {
  AlertCircle,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  ExternalLink,
  Loader2,
  RefreshCw,
  Send,
  Trash2,
  X,
} from "lucide-react";
import { useI18n } from "../i18n/I18nContext";
import { extractErrorMessage } from "../types/studio";
import { deleteDestination, type SocialPlatform } from "../api/hub";
import { PlatformIcon } from "./PlatformIcon";
import {
  cancelChannelConnect,
  getChannelConnectStatus,
  getChannelsOverview,
  refreshAllChannels,
  saveDiscoveredChannels,
  startMetaConnect,
  startTikTokConnect,
  startYouTubeConnect,
  verifyAndSaveTelegram,
  type ChannelAccountSummary,
  type ChannelConnectSession,
  type ChannelPlatformOverview,
} from "../api/channels";

interface ChannelConnectGridProps {
  compact?: boolean;
  onChanged?: () => void;
}

type CardKey = "youtube" | "meta" | "tiktok" | "telegram";

function StatusBadge({
  status,
  t,
}: {
  status: string;
  t: (key: string) => string;
}) {
  if (status === "connected") {
    return (
      <span className="inline-flex items-center gap-1.5 rounded-[2px] border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 khmer-safe">
        <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
        {t("channels.statusConnected")}
      </span>
    );
  }
  if (status === "needs_reconnect") {
    return (
      <span className="inline-flex items-center gap-1.5 rounded-[2px] border border-amber-200 bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-800 khmer-safe">
        <span className="h-1.5 w-1.5 rounded-full bg-amber-500" />
        {t("channels.statusNeedsReconnect")}
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1.5 rounded-[2px] border border-slate-200 bg-slate-50 px-2 py-0.5 text-[11px] font-medium text-slate-600 khmer-safe">
      <span className="h-1.5 w-1.5 rounded-full bg-slate-400" />
      {t("channels.statusNotConnected")}
    </span>
  );
}

function AccountAvatar({
  url,
  name,
  platform,
}: {
  url?: string;
  name: string;
  platform: SocialPlatform | string;
  badgeBg?: string;
}) {
  const [imgFailed, setImgFailed] = useState(false);

  useEffect(() => {
    setImgFailed(false);
  }, [url]);

  if (url && !imgFailed) {
    return (
      <img
        src={url}
        alt={name}
        referrerPolicy="no-referrer"
        onError={() => setImgFailed(true)}
        className="h-7 w-7 rounded-full object-cover border border-slate-200 shrink-0"
      />
    );
  }
  return (
    <span
      className="h-7 w-7 rounded-full bg-slate-100 border border-slate-200 inline-flex items-center justify-center shrink-0"
      title={name}
    >
      <PlatformIcon platform={platform} size={15} />
    </span>
  );
}

export const ChannelConnectGrid: React.FC<ChannelConnectGridProps> = ({
  compact = false,
  onChanged,
}) => {
  const { t } = useI18n();
  const [overviews, setOverviews] = useState<Record<string, ChannelPlatformOverview>>({});
  const [oauthBrokerConfigured, setOauthBrokerConfigured] = useState(false);
  const [loading, setLoading] = useState(true);
  const [refreshingAll, setRefreshingAll] = useState(false);
  const [busyCard, setBusyCard] = useState<CardKey | null>(null);
  const [disconnectingId, setDisconnectingId] = useState<string | null>(null);
  const [activeSession, setActiveSession] = useState<ChannelConnectSession | null>(null);
  const [activeCard, setActiveCard] = useState<CardKey | null>(null);
  const [selectedIds, setSelectedIds] = useState<Record<string, boolean>>({});
  const [savingSelected, setSavingSelected] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Telegram 2-step guided panel
  const [telegramOpen, setTelegramOpen] = useState(false);
  const [tgBotToken, setTgBotToken] = useState("");
  const [tgChatId, setTgChatId] = useState("");
  const [tgBusy, setTgBusy] = useState(false);

  // Collapsible Advanced / Manual Setup per card (hidden by default)
  const [advancedOpen, setAdvancedOpen] = useState<Record<CardKey, boolean>>({
    youtube: false,
    meta: false,
    tiktok: false,
    telegram: false,
  });
  const [ytClientId, setYtClientId] = useState("");
  const [ytClientSecret, setYtClientSecret] = useState("");
  const [ytRefreshToken, setYtRefreshToken] = useState("");
  const [metaAppId, setMetaAppId] = useState("");
  const [metaAppSecret, setMetaAppSecret] = useState("");
  const [metaUserToken, setMetaUserToken] = useState("");
  const [ttClientKey, setTtClientKey] = useState("");
  const [ttClientSecret, setTtClientSecret] = useState("");

  const loadOverview = useCallback(async () => {
    try {
      const res = await getChannelsOverview();
      setOauthBrokerConfigured(Boolean(res.oauthBrokerConfigured));
      const map: Record<string, ChannelPlatformOverview> = {};
      for (const p of res.platforms || []) {
        map[p.platform] = p;
      }
      setOverviews(map);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadOverview();
  }, [loadOverview]);

  // Live poll active OAuth / browser connect session
  useEffect(() => {
    if (!activeSession || activeSession.status !== "pending") return;
    const timer = window.setInterval(async () => {
      try {
        const next = await getChannelConnectStatus(activeSession.sessionId);
        setActiveSession(next);
        if (next.status !== "pending") {
          window.clearInterval(timer);
          if (next.status === "selecting" && next.discovered) {
            const initial: Record<string, boolean> = {};
            for (const ch of next.discovered) {
              initial[ch.id] = true;
            }
            setSelectedIds(initial);
          } else if (next.status === "connected") {
            setNotice(next.message || t("channels.statusConnected"));
            await loadOverview();
            onChanged?.();
          }
        }
      } catch {
        window.clearInterval(timer);
      }
    }, 1200);
    return () => window.clearInterval(timer);
  }, [activeSession, loadOverview, onChanged, t]);

  const handleRefreshAll = async () => {
    setRefreshingAll(true);
    setError(null);
    setNotice(null);
    try {
      const res = await refreshAllChannels();
      await loadOverview();
      onChanged?.();
      setNotice(`${res.connected}/${res.checked} ${t("channels.statusConnected")}`);
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setRefreshingAll(false);
    }
  };

  const handleStartConnect = async (card: CardKey) => {
    if (card === "telegram") {
      setTelegramOpen((v) => !v);
      setError(null);
      setNotice(null);
      return;
    }
    setBusyCard(card);
    setActiveCard(card);
    setError(null);
    setNotice(null);
    setActiveSession(null);
    try {
      let sess: ChannelConnectSession;
      if (card === "youtube") {
        sess = await startYouTubeConnect({
          clientId: ytClientId.trim() || undefined,
          clientSecret: ytClientSecret.trim() || undefined,
          refreshToken: ytRefreshToken.trim() || undefined,
        });
      } else if (card === "meta") {
        sess = await startMetaConnect({
          appId: metaAppId.trim() || undefined,
          appSecret: metaAppSecret.trim() || undefined,
          userAccessToken: metaUserToken.trim() || undefined,
        });
      } else {
        sess = await startTikTokConnect({
          clientKey: ttClientKey.trim() || undefined,
          clientSecret: ttClientSecret.trim() || undefined,
        });
      }
      setActiveSession(sess);
      if (sess.status === "selecting" && sess.discovered) {
        const initial: Record<string, boolean> = {};
        for (const ch of sess.discovered) {
          initial[ch.id] = true;
        }
        setSelectedIds(initial);
      } else if (sess.status === "connected") {
        setNotice(sess.message);
        await loadOverview();
        onChanged?.();
      } else if (sess.status === "error" && (card === "youtube" || card === "meta") && !oauthBrokerConfigured) {
        setAdvancedOpen((prev) => ({ ...prev, [card]: true }));
      }
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setBusyCard(null);
    }
  };

  const handleCancelSession = async () => {
    if (!activeSession) return;
    await cancelChannelConnect(activeSession.sessionId).catch(() => {});
    setActiveSession(null);
    setActiveCard(null);
  };

  const handleSaveSelected = async () => {
    if (!activeSession || !activeCard || activeCard === "telegram") return;
    const ids = Object.entries(selectedIds)
      .filter(([, checked]) => checked)
      .map(([id]) => id);
    if (ids.length === 0) return;

    setSavingSelected(true);
    setError(null);
    try {
      const res = await saveDiscoveredChannels(activeCard, activeSession.sessionId, ids);
      setNotice(`${res.count} ${t("channels.statusConnected")}`);
      setActiveSession(null);
      setActiveCard(null);
      await loadOverview();
      onChanged?.();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setSavingSelected(false);
    }
  };

  const handleDisconnect = async (acc: ChannelAccountSummary) => {
    setDisconnectingId(acc.id);
    setError(null);
    try {
      await deleteDestination(acc.id);
      await loadOverview();
      onChanged?.();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setDisconnectingId(null);
    }
  };

  const handleTelegramSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!tgBotToken.trim() || !tgChatId.trim()) return;
    setTgBusy(true);
    setError(null);
    setNotice(null);
    try {
      const res = await verifyAndSaveTelegram({
        botToken: tgBotToken.trim(),
        chatId: tgChatId.trim(),
      });
      setNotice(`${res.channelName} (${res.handle}) — ${t("channels.statusConnected")}`);
      setTgBotToken("");
      setTgChatId("");
      setTelegramOpen(false);
      await loadOverview();
      onChanged?.();
    } catch (err) {
      setError(extractErrorMessage(err));
    } finally {
      setTgBusy(false);
    }
  };

  const ytOverview = overviews["youtube"];
  const fbOverview = overviews["facebook"];
  const igOverview = overviews["instagram"];
  const ttOverview = overviews["tiktok"];
  const tgOverview = overviews["telegram"];

  const metaAccounts = [
    ...(fbOverview?.accounts ?? []),
    ...(igOverview?.accounts ?? []),
  ];
  const metaStatus =
    (fbOverview?.connectedCount ?? 0) + (igOverview?.connectedCount ?? 0) > 0
      ? "connected"
      : (fbOverview?.needsReconnectCount ?? 0) + (igOverview?.needsReconnectCount ?? 0) > 0
        ? "needs_reconnect"
        : "not_connected";

  const cards: Array<{
    key: CardKey;
    title: string;
    desc: string;
    accent: string;
    status: string;
    accounts: ChannelAccountSummary[];
    ctaConnect: string;
  }> = [
    {
      key: "youtube",
      title: "YouTube",
      desc: t("channels.youtubeDesc"),
      accent: "#DC2626",
      status: ytOverview?.status ?? "not_connected",
      accounts: ytOverview?.accounts ?? [],
      ctaConnect: t("channels.connectYouTube"),
    },
    {
      key: "meta",
      title: "Facebook & Instagram",
      desc: t("channels.metaDesc"),
      accent: "#1877F2",
      status: metaStatus,
      accounts: metaAccounts,
      ctaConnect: t("channels.connectMeta"),
    },
    {
      key: "tiktok",
      title: "TikTok",
      desc: t("channels.tiktokDesc"),
      accent: "#111827",
      status: ttOverview?.status ?? "not_connected",
      accounts: ttOverview?.accounts ?? [],
      ctaConnect: t("channels.connectTikTok"),
    },
    {
      key: "telegram",
      title: "Telegram",
      desc: t("channels.telegramDesc"),
      accent: "#0088CC",
      status: tgOverview?.status ?? "not_connected",
      accounts: tgOverview?.accounts ?? [],
      ctaConnect: t("channels.connectTelegram"),
    },
  ];

  const platformBadgeLabel = (p: SocialPlatform) => {
    switch (p) {
      case "facebook":
        return "FB";
      case "instagram":
        return "IG";
      case "youtube":
        return "YT";
      case "tiktok":
        return "TT";
      case "telegram":
        return "TG";
    }
  };

  return (
    <div className="space-y-3">
      {!compact && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-[14px] font-semibold text-slate-900 khmer-safe">
              {t("channels.title")}
            </h3>
            <p className="text-[12px] text-slate-500 khmer-safe">
              {t("channels.subtitle")}
            </p>
            <p className="text-[11px] text-slate-400 mt-0.5 khmer-safe">
              {t("channels.trustNote")}
            </p>
          </div>
          <button
            type="button"
            onClick={() => void handleRefreshAll()}
            disabled={refreshingAll || loading}
            className="h-8 inline-flex items-center gap-1.5 rounded-[3px] border border-slate-200 bg-white px-3 text-[12px] font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${refreshingAll ? "animate-spin" : ""}`} />
            <span className="khmer-safe">
              {refreshingAll ? t("channels.checking") : t("channels.refreshAll")}
            </span>
          </button>
        </div>
      )}

      {error && (
        <div className="flex items-start gap-2 rounded-[3px] border border-amber-200 bg-amber-50 px-3 py-2 text-[12px] text-amber-900">
          <AlertCircle className="h-4 w-4 shrink-0 mt-0.5 text-amber-700" />
          <span className="flex-1 khmer-safe">{error}</span>
          <button
            type="button"
            onClick={() => setError(null)}
            className="text-amber-700 hover:text-amber-950"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      {notice && (
        <div className="flex items-center gap-2 rounded-[3px] border border-emerald-200 bg-emerald-50 px-3 py-2 text-[12px] text-emerald-800">
          <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
          <span className="flex-1 khmer-safe">{notice}</span>
        </div>
      )}

      <div className={`grid gap-3 ${compact ? "grid-cols-1" : "grid-cols-1 lg:grid-cols-2"}`}>
        {cards.map((card) => {
          const isBusy = busyCard === card.key;
          const isCardSession = activeCard === card.key && activeSession !== null;
          const primaryLabel =
            card.status === "needs_reconnect"
              ? t("channels.reconnect")
              : card.ctaConnect;

          return (
            <div
              key={card.key}
              className="rounded-[3px] border border-slate-200 bg-white p-3.5 space-y-3"
            >
              <div className="flex items-start justify-between gap-2.5">
                <div className="flex items-start gap-2.5 min-w-0">
                  <span className="h-8 w-8 rounded-[3px] border border-slate-200 bg-slate-50 inline-flex items-center justify-center shrink-0 mt-0.5">
                    <PlatformIcon
                      platform={card.key === "meta" ? "facebook" : card.key}
                      size={18}
                    />
                  </span>
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-[13px] font-semibold text-slate-900">
                        {card.title}
                      </span>
                      <StatusBadge status={card.status} t={t} />
                    </div>
                    <p className="text-[11px] text-slate-500 mt-0.5 khmer-safe">
                      {card.desc}
                    </p>
                  </div>
                </div>

                <button
                  type="button"
                  onClick={() => void handleStartConnect(card.key)}
                  disabled={isBusy}
                  className={`h-8 shrink-0 inline-flex items-center gap-1.5 rounded-[3px] px-3 text-[12px] font-medium transition-colors disabled:opacity-60 ${
                    card.status === "needs_reconnect"
                      ? "bg-amber-600 text-white hover:bg-amber-700"
                      : "bg-[#4F46E5] text-white hover:bg-indigo-700"
                  }`}
                >
                  {isBusy ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <ExternalLink className="h-3.5 w-3.5" />
                  )}
                  <span className="khmer-safe">{primaryLabel}</span>
                </button>
              </div>

              {/* Connected Accounts */}
              {card.accounts.length > 0 && (
                <div className="space-y-1.5 border-t border-slate-100 pt-2.5">
                  {card.accounts.map((acc) => (
                    <div
                      key={acc.id}
                      className="flex items-center justify-between gap-2 rounded-[2px] bg-slate-50/80 px-2.5 py-1.5"
                    >
                      <div className="flex items-center gap-2 min-w-0">
                        <AccountAvatar
                          url={acc.avatarUrl}
                          name={acc.name}
                          platform={acc.platform}
                          badgeBg={card.accent}
                        />
                        <div className="min-w-0">
                          <div className="flex items-center gap-1.5">
                            <span className="text-[12px] font-medium text-slate-900 truncate">
                              {acc.name}
                            </span>
                            {card.key === "meta" && (
                              <span className="rounded-[2px] bg-slate-200/80 px-1 py-0.2 text-[9px] font-semibold text-slate-700">
                                {platformBadgeLabel(acc.platform)}
                              </span>
                            )}
                          </div>
                          <p className="text-[11px] text-slate-500 truncate">
                            {acc.status === "needs_reconnect"
                              ? acc.friendlyStatus
                              : acc.handle || acc.friendlyStatus}
                          </p>
                        </div>
                      </div>
                      <div className="flex items-center gap-1.5 shrink-0">
                        {acc.status === "needs_reconnect" && (
                          <button
                            type="button"
                            onClick={() => void handleStartConnect(card.key)}
                            disabled={isBusy}
                            className="h-7 inline-flex items-center gap-1 rounded-[2px] bg-amber-600 px-2 text-[11px] font-medium text-white hover:bg-amber-700 disabled:opacity-50"
                          >
                            <RefreshCw className="h-3 w-3" />
                            <span className="khmer-safe">{t("channels.reconnect")}</span>
                          </button>
                        )}
                        <button
                          type="button"
                          onClick={() => void handleDisconnect(acc)}
                          disabled={disconnectingId === acc.id}
                          className="h-7 inline-flex items-center gap-1 rounded-[2px] border border-slate-200 bg-white px-2 text-[11px] text-slate-600 hover:border-red-200 hover:bg-red-50 hover:text-red-700"
                          title={t("channels.disconnect")}
                        >
                          {disconnectingId === acc.id ? (
                            <Loader2 className="h-3 w-3 animate-spin" />
                          ) : (
                            <Trash2 className="h-3 w-3" />
                          )}
                          {!compact && <span className="khmer-safe">{t("channels.disconnect")}</span>}
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}

              {/* Active Session Progress or Account Picker */}
              {isCardSession && activeSession && (
                <div className="rounded-[3px] border border-indigo-200 bg-indigo-50/70 p-3 space-y-2.5">
                  {activeSession.status === "pending" && (
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-2 text-[12px] text-indigo-900 khmer-safe">
                        <Loader2 className="h-3.5 w-3.5 animate-spin text-[#4F46E5]" />
                        <span>{activeSession.message}</span>
                      </div>
                      <div className="flex items-center gap-1.5">
                        {activeSession.authUrl && (
                          <a
                            href={activeSession.authUrl}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex items-center gap-1 rounded-[2px] border border-indigo-200 bg-white px-2 py-1 text-[11px] font-medium text-indigo-700 hover:bg-indigo-50 khmer-safe"
                          >
                            <ExternalLink className="h-3 w-3" />
                            {t("channels.reopenBrowser")}
                          </a>
                        )}
                        <button
                          type="button"
                          onClick={() => void handleCancelSession()}
                          className="rounded-[2px] border border-slate-200 bg-white px-2 py-1 text-[11px] text-slate-600 hover:bg-slate-50 khmer-safe"
                        >
                          {t("channels.cancel")}
                        </button>
                      </div>
                    </div>
                  )}

                  {activeSession.status === "error" && (
                    <div className="text-[12px] text-amber-900 khmer-safe">
                      {activeSession.error || activeSession.message}
                    </div>
                  )}

                  {activeSession.status === "selecting" &&
                    activeSession.discovered &&
                    activeSession.discovered.length > 0 && (
                      <div className="space-y-2">
                        <div className="text-[12px] font-semibold text-indigo-950 khmer-safe">
                          {t("channels.selectToSave")}
                        </div>
                        <div className="space-y-1.5 max-h-48 overflow-y-auto">
                          {activeSession.discovered.map((ch) => {
                            const checked = Boolean(selectedIds[ch.id]);
                            return (
                              <label
                                key={ch.id}
                                className="flex items-center justify-between gap-2 rounded-[2px] border border-indigo-200/80 bg-white px-2.5 py-2 cursor-pointer"
                              >
                                <div className="flex items-center gap-2 min-w-0">
                                  <input
                                    type="checkbox"
                                    checked={checked}
                                    onChange={(e) =>
                                      setSelectedIds((prev) => ({
                                        ...prev,
                                        [ch.id]: e.target.checked,
                                      }))
                                    }
                                    className="rounded-[2px]"
                                  />
                                  <AccountAvatar
                                    url={ch.avatarUrl}
                                    name={ch.name}
                                    platform={ch.platform}
                                    badgeBg={card.accent}
                                  />
                                  <div className="min-w-0">
                                    <div className="text-[12px] font-medium text-slate-900 truncate">
                                      {ch.name}
                                    </div>
                                    <div className="text-[11px] text-slate-500 truncate">
                                      {platformBadgeLabel(ch.platform)} · {ch.handle || ch.id}
                                    </div>
                                  </div>
                                </div>
                                {ch.alreadyConnected && (
                                  <span className="text-[10px] font-medium text-emerald-700">
                                    <Check className="h-3 w-3 inline mr-0.5" />
                                    {t("channels.statusConnected")}
                                  </span>
                                )}
                              </label>
                            );
                          })}
                        </div>
                        <div className="flex items-center justify-end gap-2">
                          <button
                            type="button"
                            onClick={() => void handleCancelSession()}
                            className="h-7 rounded-[2px] border border-slate-200 bg-white px-2.5 text-[11px] text-slate-600"
                          >
                            {t("channels.cancel")}
                          </button>
                          <button
                            type="button"
                            onClick={() => void handleSaveSelected()}
                            disabled={savingSelected}
                            className="h-7 inline-flex items-center gap-1 rounded-[2px] bg-[#4F46E5] px-3 text-[11px] font-medium text-white hover:bg-indigo-700 disabled:opacity-50"
                          >
                            {savingSelected ? (
                              <Loader2 className="h-3 w-3 animate-spin" />
                            ) : (
                              <Check className="h-3 w-3" />
                            )}
                            <span className="khmer-safe">
                              {savingSelected ? t("channels.saving") : t("channels.saveSelected")}
                            </span>
                          </button>
                        </div>
                      </div>
                    )}
                </div>
              )}

              {/* Telegram Guided 2-Step Card */}
              {card.key === "telegram" && telegramOpen && (
                <form
                  onSubmit={handleTelegramSubmit}
                  className="rounded-[3px] border border-sky-200 bg-sky-50/50 p-3 space-y-2.5"
                >
                  <div className="space-y-1 text-[11px] text-slate-700 khmer-safe">
                    <p>{t("channels.telegramStep1")}</p>
                    <p>{t("channels.telegramStep2")}</p>
                  </div>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                    <input
                      type="password"
                      value={tgBotToken}
                      onChange={(e) => setTgBotToken(e.target.value)}
                      placeholder={t("channels.telegramBotPlaceholder")}
                      className="h-8 rounded-[2px] border border-slate-300 bg-white px-2.5 text-[12px] focus:border-[#4F46E5] focus:outline-none"
                    />
                    <input
                      type="text"
                      value={tgChatId}
                      onChange={(e) => setTgChatId(e.target.value)}
                      placeholder={t("channels.telegramChannelPlaceholder")}
                      className="h-8 rounded-[2px] border border-slate-300 bg-white px-2.5 text-[12px] focus:border-[#4F46E5] focus:outline-none"
                    />
                  </div>
                  <div className="flex items-center justify-end gap-2">
                    <button
                      type="button"
                      onClick={() => setTelegramOpen(false)}
                      className="h-7 rounded-[2px] border border-slate-200 bg-white px-2.5 text-[11px] text-slate-600"
                    >
                      {t("channels.cancel")}
                    </button>
                    <button
                      type="submit"
                      disabled={tgBusy || !tgBotToken.trim() || !tgChatId.trim()}
                      className="h-7 inline-flex items-center gap-1.5 rounded-[2px] bg-[#0088CC] px-3 text-[11px] font-medium text-white hover:bg-sky-700 disabled:opacity-50"
                    >
                      {tgBusy ? (
                        <Loader2 className="h-3 w-3 animate-spin" />
                      ) : (
                        <Send className="h-3 w-3" />
                      )}
                      <span className="khmer-safe">
                        {tgBusy ? t("channels.telegramVerifying") : t("channels.telegramVerifyBtn")}
                      </span>
                    </button>
                  </div>
                </form>
              )}

              {/* Collapsible Advanced / Manual Setup (hidden by default) */}
              {card.key !== "telegram" && (
                <div className="pt-0.5">
                  <button
                    type="button"
                    onClick={() =>
                      setAdvancedOpen((prev) => ({ ...prev, [card.key]: !prev[card.key] }))
                    }
                    className="inline-flex items-center gap-1 text-[11px] font-medium text-slate-500 hover:text-slate-800 khmer-safe"
                  >
                    {advancedOpen[card.key] ? (
                      <ChevronDown className="h-3 w-3" />
                    ) : (
                      <ChevronRight className="h-3 w-3" />
                    )}
                    {advancedOpen[card.key]
                      ? t("channels.hideAdvanced")
                      : t("channels.advancedManual")}
                  </button>

                  {advancedOpen[card.key] && (
                    <div className="mt-2 rounded-[2px] border border-slate-200 bg-slate-50/70 p-2.5 space-y-2">
                      {card.key === "youtube" && (
                        <>
                          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                            <input
                              type="text"
                              value={ytClientId}
                              onChange={(e) => setYtClientId(e.target.value)}
                              placeholder="Client ID"
                              className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                            />
                            <input
                              type="password"
                              value={ytClientSecret}
                              onChange={(e) => setYtClientSecret(e.target.value)}
                              placeholder="Client Secret"
                              className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                            />
                          </div>
                          <input
                            type="password"
                            value={ytRefreshToken}
                            onChange={(e) => setYtRefreshToken(e.target.value)}
                            placeholder="Refresh Token (optional — auto-fills channels)"
                            className="h-7 w-full rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                          />
                        </>
                      )}

                      {card.key === "meta" && (
                        <>
                          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                            <input
                              type="text"
                              value={metaAppId}
                              onChange={(e) => setMetaAppId(e.target.value)}
                              placeholder="Meta App ID"
                              className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                            />
                            <input
                              type="password"
                              value={metaAppSecret}
                              onChange={(e) => setMetaAppSecret(e.target.value)}
                              placeholder="Meta App Secret"
                              className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                            />
                          </div>
                          <input
                            type="password"
                            value={metaUserToken}
                            onChange={(e) => setMetaUserToken(e.target.value)}
                            placeholder="User Token (optional — fetches all Pages & Instagram)"
                            className="h-7 w-full rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                          />
                        </>
                      )}

                      {card.key === "tiktok" && (
                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                          <input
                            type="text"
                            value={ttClientKey}
                            onChange={(e) => setTtClientKey(e.target.value)}
                            placeholder="TikTok Client Key (optional)"
                            className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                          />
                          <input
                            type="password"
                            value={ttClientSecret}
                            onChange={(e) => setTtClientSecret(e.target.value)}
                            placeholder="TikTok Client Secret (optional)"
                            className="h-7 rounded-[2px] border border-slate-300 bg-white px-2 text-[11px]"
                          />
                        </div>
                      )}
                    </div>
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
};
