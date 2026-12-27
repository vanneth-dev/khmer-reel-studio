const GEMINI_APP_URL = "https://gemini.google.com/app";
const AUTH_TIMEOUT_MS = 5 * 60 * 1000;

let activeAuthFlow = null;

async function collectGoogleCookies() {
  const [googleCookies, geminiCookies] = await Promise.all([
    chrome.cookies.getAll({ domain: "google.com" }),
    chrome.cookies.getAll({ url: "https://gemini.google.com" }),
  ]);

  const seen = new Set();
  const merged = [];
  for (const c of [...googleCookies, ...geminiCookies]) {
    const key = `${c.name}|${c.domain}|${c.path}`;
    if (seen.has(key)) continue;
    seen.add(key);
    merged.push({
      name: c.name,
      value: c.value,
      domain: c.domain,
      path: c.path,
      secure: Boolean(c.secure),
      httpOnly: Boolean(c.httpOnly),
      expirationDate: c.expirationDate || 0,
    });
  }
  return merged;
}

async function resolveTargetAccount(apiBase, accountId) {
  if (accountId) return accountId;
  const res = await fetch(`${apiBase}/api/gemini-auth/status`);
  if (!res.ok) {
    throw new Error(`Studio API returned HTTP ${res.status}`);
  }
  const data = await res.json();
  const accounts = Array.isArray(data.accounts) ? data.accounts : [];
  if (accounts.length === 0) {
    const createRes = await fetch(`${apiBase}/api/gemini-auth/accounts`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ label: "Gemini Pro #1", autoKeepAlive: true }),
    });
    if (!createRes.ok) {
      throw new Error("Could not create default Gemini account slot.");
    }
    const created = await createRes.json();
    return created.account?.id || "";
  }
  const primary = accounts.find((a) => a.isActive) || accounts[0];
  return primary.id;
}

async function syncCookiesToStudio(accountId, apiBase) {
  const base = (apiBase || "http://localhost:8788").replace(/\/+$/, "");
  const cookies = await collectGoogleCookies();
  const hasAuth = cookies.some(
    (c) => c.name === "__Secure-1PSID" || c.name === "SID",
  );
  if (!hasAuth) {
    throw new Error(
      "No active Google/Gemini sign-in found in Chrome. Sign in at gemini.google.com/app first.",
    );
  }

  const targetId = await resolveTargetAccount(base, accountId);
  if (!targetId) {
    throw new Error("No target account ID found in Khmer Reel Studio.");
  }

  const res = await fetch(
    `${base}/api/gemini-auth/accounts/${encodeURIComponent(targetId)}/import-cookies`,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ cookies: JSON.stringify(cookies) }),
    },
  );
  const payload = await res.json().catch(() => ({}));
  if (!res.ok || payload.ok === false) {
    throw new Error(payload.error || `Sync failed with HTTP ${res.status}`);
  }
  return {
    ok: true,
    count: cookies.length,
    accountId: targetId,
    account: payload.account || null,
  };
}

function clearAuthFlow() {
  if (activeAuthFlow && activeAuthFlow.timer) {
    clearInterval(activeAuthFlow.timer);
  }
  activeAuthFlow = null;
}

async function notifyStudioTab(studioTabId, result) {
  if (typeof studioTabId === "number") {
    try {
      await chrome.tabs.sendMessage(studioTabId, {
        type: "KRS_SYNC_GEMINI_RESULT",
        ...result,
      });
    } catch {
      // Tab may have reloaded; callback URL will handle it.
    }
  }
}

async function completeAuthFlow(flow) {
  if (!flow || flow.completing) return;
  flow.completing = true;
  clearAuthFlow();

  try {
    const result = await syncCookiesToStudio(flow.accountId, flow.apiBase);
    const callbackUrl = `${flow.apiBase}/gemini-auth?auth=success&account=${encodeURIComponent(result.accountId)}&cookies=${result.count}`;

    await notifyStudioTab(flow.studioTabId, result);

    if (typeof flow.studioTabId === "number") {
      try {
        const studioTab = await chrome.tabs.get(flow.studioTabId);
        if (studioTab && studioTab.id) {
          await chrome.tabs.update(studioTab.id, { active: true });
          if (typeof studioTab.windowId === "number") {
            await chrome.windows.update(studioTab.windowId, { focused: true });
          }
          if (typeof flow.authTabId === "number") {
            await chrome.tabs.remove(flow.authTabId).catch(() => {});
          }
          return;
        }
      } catch {
        // Fallback to redirecting auth tab to callback URL.
      }
    }

    if (typeof flow.authTabId === "number") {
      await chrome.tabs.update(flow.authTabId, { url: callbackUrl, active: true });
    }
  } catch (err) {
    const errMsg = err instanceof Error ? err.message : String(err);
    await notifyStudioTab(flow.studioTabId, {
      accountId: flow.accountId,
      ok: false,
      error: errMsg,
    });
  }
}

async function checkAuthTabReady(flow) {
  if (!flow || flow.completing) return;
  if (Date.now() - flow.startedAt > AUTH_TIMEOUT_MS) {
    const studioTabId = flow.studioTabId;
    const accountId = flow.accountId;
    clearAuthFlow();
    await notifyStudioTab(studioTabId, {
      accountId,
      ok: false,
      error: "Timed out waiting for Gemini sign-in.",
    });
    return;
  }

  let tab;
  try {
    tab = await chrome.tabs.get(flow.authTabId);
  } catch {
    const studioTabId = flow.studioTabId;
    const accountId = flow.accountId;
    clearAuthFlow();
    await notifyStudioTab(studioTabId, {
      accountId,
      ok: false,
      error: "Gemini login tab was closed before sign-in finished.",
    });
    return;
  }

  const url = String(tab.url || "");
  const onGeminiApp =
    url.startsWith("https://gemini.google.com/app") ||
    url.startsWith("https://gemini.google.com/u/");
  if (!onGeminiApp || tab.status !== "complete") {
    return;
  }

  const cookies = await collectGoogleCookies();
  const hasAuth = cookies.some((c) => c.name === "__Secure-1PSID");
  if (hasAuth) {
    await completeAuthFlow(flow);
  }
}

async function startAuthTabFlow(accountId, apiBase, studioTabId) {
  clearAuthFlow();
  const base = (apiBase || "http://localhost:8788").replace(/\/+$/, "");
  const authTab = await chrome.tabs.create({ url: GEMINI_APP_URL, active: true });

  const flow = {
    accountId: accountId || "",
    apiBase: base,
    studioTabId,
    authTabId: authTab.id,
    startedAt: Date.now(),
    completing: false,
    timer: null,
  };
  activeAuthFlow = flow;
  flow.timer = setInterval(() => {
    void checkAuthTabReady(flow);
  }, 1500);

  return { ok: true, authTabId: authTab.id };
}

chrome.tabs.onUpdated.addListener((tabId, changeInfo) => {
  if (!activeAuthFlow || tabId !== activeAuthFlow.authTabId) return;
  if (changeInfo.status === "complete" || changeInfo.url) {
    void checkAuthTabReady(activeAuthFlow);
  }
});

chrome.tabs.onRemoved.addListener((tabId) => {
  if (!activeAuthFlow || tabId !== activeAuthFlow.authTabId) return;
  const studioTabId = activeAuthFlow.studioTabId;
  const accountId = activeAuthFlow.accountId;
  clearAuthFlow();
  void notifyStudioTab(studioTabId, {
    accountId,
    ok: false,
    error: "Gemini login tab was closed before sign-in finished.",
  });
});

chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  if (!msg || typeof msg !== "object") return false;

  if (msg.type === "SYNC_GEMINI_COOKIES") {
    syncCookiesToStudio(msg.accountId || "", msg.apiBase || "")
      .then((result) => sendResponse(result))
      .catch((err) =>
        sendResponse({
          ok: false,
          error: err instanceof Error ? err.message : String(err),
        }),
      );
    return true;
  }

  if (msg.type === "OPEN_AUTH_TAB") {
    const studioTabId = sender.tab ? sender.tab.id : undefined;
    startAuthTabFlow(msg.accountId || "", msg.apiBase || "", studioTabId)
      .then((result) => sendResponse(result))
      .catch((err) =>
        sendResponse({
          ok: false,
          error: err instanceof Error ? err.message : String(err),
        }),
      );
    return true;
  }

  return false;
});
