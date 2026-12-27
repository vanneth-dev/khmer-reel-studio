const syncBtn = document.getElementById("syncBtn");
const statusBox = document.getElementById("statusBox");

function showStatus(kind, text) {
  statusBox.className = `status ${kind}`;
  statusBox.textContent = text;
}

syncBtn.addEventListener("click", () => {
  syncBtn.disabled = true;
  syncBtn.textContent = "Syncing...";
  statusBox.className = "status";

  chrome.runtime.sendMessage(
    {
      type: "SYNC_GEMINI_COOKIES",
      accountId: "",
      apiBase: "http://localhost:8788",
    },
    (res) => {
      syncBtn.disabled = false;
      syncBtn.textContent = "Auto-Sync Gemini Session Now";
      if (chrome.runtime.lastError) {
        showStatus("err", chrome.runtime.lastError.message || "Sync failed.");
        return;
      }
      if (res && res.ok) {
        const email = res.account && res.account.email ? ` (${res.account.email})` : "";
        showStatus(
          "ok",
          `Connected cleanly! Synced ${res.count} cookies${email}. Refresh /gemini-auth to see Healthy status.`,
        );
      } else {
        showStatus("err", (res && res.error) || "Could not sync Chrome cookies.");
      }
    },
  );
});
