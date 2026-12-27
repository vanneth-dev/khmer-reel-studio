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
      "No active Google/Gemini sign-in found in Chrome. Open gemini.google.com/app and sign in first.",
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

chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (!msg || msg.type !== "SYNC_GEMINI_COOKIES") {
    return false;
  }
  syncCookiesToStudio(msg.accountId || "", msg.apiBase || "")
    .then((result) => sendResponse(result))
    .catch((err) =>
      sendResponse({
        ok: false,
        error: err instanceof Error ? err.message : String(err),
      }),
    );
  return true;
});
