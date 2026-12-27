document.documentElement.dataset.krsChromeBridge = "1";

window.postMessage(
  { type: "KRS_BRIDGE_READY", version: "1.1.0" },
  window.location.origin,
);

chrome.runtime.onMessage.addListener((msg) => {
  if (msg && msg.type === "KRS_SYNC_GEMINI_RESULT") {
    window.postMessage(msg, window.location.origin);
  }
});

window.addEventListener("message", (event) => {
  if (event.source !== window || !event.data || typeof event.data !== "object") {
    return;
  }

  if (event.data.type === "KRS_BRIDGE_PING") {
    window.postMessage(
      { type: "KRS_BRIDGE_READY", version: "1.1.0" },
      window.location.origin,
    );
    return;
  }

  if (event.data.type === "KRS_OPEN_AUTH_TAB") {
    const accountId = String(event.data.accountId || "");
    const apiBase = String(event.data.apiBase || window.location.origin);
    chrome.runtime.sendMessage(
      {
        type: "OPEN_AUTH_TAB",
        accountId,
        apiBase,
      },
      (response) => {
        const lastErr = chrome.runtime.lastError;
        if (lastErr || (response && response.ok === false)) {
          window.postMessage(
            {
              type: "KRS_SYNC_GEMINI_RESULT",
              accountId,
              ok: false,
              error:
                (lastErr && lastErr.message) ||
                (response && response.error) ||
                "Could not open Gemini auth tab.",
            },
            window.location.origin,
          );
        }
      },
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
