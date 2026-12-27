document.documentElement.dataset.krsChromeBridge = "1";

window.postMessage(
  { type: "KRS_BRIDGE_READY", version: "1.0.0" },
  window.location.origin,
);

window.addEventListener("message", (event) => {
  if (event.source !== window || !event.data || typeof event.data !== "object") {
    return;
  }

  if (event.data.type === "KRS_BRIDGE_PING") {
    window.postMessage(
      { type: "KRS_BRIDGE_READY", version: "1.0.0" },
      window.location.origin,
    );
    return;
  }

  if (event.data.type === "KRS_SYNC_GEMINI_COOKIES") {
    const accountId = String(event.data.accountId || "");
    const apiBase = String(event.data.apiBase || window.location.origin);
    chrome.runtime.sendMessage(
      {
        type: "SYNC_GEMINI_COOKIES",
        accountId,
        apiBase,
      },
      (response) => {
        const lastErr = chrome.runtime.lastError;
        if (lastErr) {
          window.postMessage(
            {
              type: "KRS_SYNC_GEMINI_RESULT",
              accountId,
              ok: false,
              error: lastErr.message || "Extension communication failed.",
            },
            window.location.origin,
          );
          return;
        }
        window.postMessage(
          {
            type: "KRS_SYNC_GEMINI_RESULT",
            accountId,
            ...(response || { ok: false, error: "Empty response from bridge." }),
          },
          window.location.origin,
        );
      },
    );
  }
});
