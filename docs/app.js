(function () {
  "use strict";

  var STUDIO_ORIGIN = (function () {
    var proto = window.location.protocol;
    var host = window.location.hostname;
    if (
      (proto === "http:" || proto === "https:") &&
      (host === "127.0.0.1" || host === "localhost")
    ) {
      return window.location.origin;
    }
    return "http://" + "127.0.0.1:8787";
  })();

  var REPO_SLUG = document.body.getAttribute("data-repo") || "vanneth-dev/khmer-reel-studio";
  var RELEASE_BASE = ["https:", "", "github.com", REPO_SLUG, "releases", "latest"].join("/");
  var RAW_SCRIPTS_BASE = ["https:", "", "raw." + "githubusercontent.com", REPO_SLUG, "main", "scripts"].join("/");
  var INSTALL_CMDS = {
    mac: "curl -fsSL " + RAW_SCRIPTS_BASE + "/install-mac.sh | bash",
    win: "irm " + RAW_SCRIPTS_BASE + "/install-windows.ps1 | iex",
    linux: "curl -fsSL " + RAW_SCRIPTS_BASE + "/install-linux.sh | bash",
  };
  var DOWNLOADS = {
    macArm64: RELEASE_BASE + "/download/khmer-reel-studio-darwin-arm64.zip",
    macIntel: RELEASE_BASE + "/download/khmer-reel-studio-darwin-amd64.zip",
    win64: RELEASE_BASE + "/download/khmer-reel-studio-windows-amd64.zip",
    linux64: RELEASE_BASE + "/download/khmer-reel-studio-linux-amd64.tar.gz",
    allReleases: RELEASE_BASE,
  };

  var DL_ICON =
    '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>';

  function detectDefaultOS() {
    var p = (
      (navigator.userAgentData && navigator.userAgentData.platform) ||
      navigator.platform ||
      ""
    ).toLowerCase();
    if (p.indexOf("win") !== -1) return "win";
    if (p.indexOf("linux") !== -1) return "linux";
    return "mac";
  }

  function copyCodeRow(cmd, copyLabel) {
    var safe = cmd.replace(/"/g, "&quot;");
    return '<div class="code-row"><div class="code-box">' + cmd + '</div><button type="button" class="copy-btn" data-copy="' + safe + '">' + copyLabel + "</button></div>";
  }

  function downloadButton(href, label, primary) {
    return (
      '<a class="dl-btn' +
      (primary ? " dl-btn-primary" : "") +
      '" href="' +
      href +
      '" target="_blank" rel="noopener">' +
      DL_ICON +
      "<span>" +
      label +
      "</span></a>"
    );
  }

  function overviewDownloadBox(lang) {
    var os = detectDefaultOS();
    var href = DOWNLOADS.macArm64;
    var btnLabel = lang === "km" ? "ទាញយកសម្រាប់ macOS" : "Download for macOS";
    if (os === "win") {
      href = DOWNLOADS.win64;
      btnLabel = lang === "km" ? "ទាញយកសម្រាប់ Windows" : "Download for Windows";
    } else if (os === "linux") {
      href = DOWNLOADS.linux64;
      btnLabel = lang === "km" ? "ទាញយកសម្រាប់ Linux" : "Download for Linux";
    }
    var title =
      lang === "km" ? "កម្មវិធី Desktop Khmer Reel Studio" : "Khmer Reel Studio Desktop App";
    var sub =
      lang === "km"
        ? "macOS (Apple Silicon & Intel), Windows និង Linux • ឥតគិតថ្លៃ"
        : "macOS (Apple Silicon & Intel), Windows, and Linux";
    var allLabel = lang === "km" ? "គ្រប់ប្រព័ន្ធ →" : "All platforms →";
    return (
      '<div class="download-box">' +
      '<div class="download-box-meta"><strong>' +
      title +
      "</strong><span>" +
      sub +
      "</span></div>" +
      '<div class="download-actions">' +
      downloadButton(href, btnLabel, true) +
      '<button type="button" class="dl-btn" data-nav="install">' +
      allLabel +
      "</button>" +
      "</div></div>"
    );
  }

  function studioLink(path, label) {
    return (
      '<a href="' + STUDIO_ORIGIN + path + '" target="_blank" rel="noopener">' + label + "</a>"
    );
  }

  var UI = {
    en: {
      pageTitle: "Khmer Reel Studio — User Guide & Docs",
      skip: "Skip to content",
      badge: "User Guide",
      searchPlaceholder: "Search docs...",
      searchModalPlaceholder: "Search install, setup, FFmpeg, autopilot, updates...",
      searchEmpty: "No matching sections found. Try words like install, FFmpeg, Gemini, or update.",
      searchHint: "Type to search across all guides, troubleshooting steps, and release notes.",
      downloadNav: "Download",
      openStudio: "Open Studio",
      onThisPage: "On this page",
      previous: "Previous",
      next: "Next",
      copy: "Copy",
      copied: "Copied",
      langToggle: "ខ្មែរ",
      groups: {
        start: "Getting Started",
        workflow: "Daily Workflow",
        help: "Maintenance & Help",
      },
    },
    km: {
      pageTitle: "Khmer Reel Studio — សៀវភៅណែនាំអ្នកប្រើប្រាស់",
      skip: "រំលងទៅខ្លឹមសារ",
      badge: "សៀវភៅណែនាំ",
      searchPlaceholder: "ស្វែងរកមគ្គុទ្ទេសក៍...",
      searchModalPlaceholder: "ស្វែងរកការដំឡើង, FFmpeg, Gemini, ស្វ័យប្រវត្តិ, អាប់ដេត...",
      searchEmpty: "រកមិនឃើញលទ្ធផលទេ។ សូមសាកល្បងពាក្យដូចជា ដំឡើង, FFmpeg, Gemini ឬ អាប់ដេត។",
      searchHint: "វាយពាក្យដើម្បីស្វែងរកគ្រប់ជំហាន ដំណោះស្រាយបញ្ហា និងកំណត់ចំណាំកំណែថ្មី។",
      downloadNav: "ទាញយក",
      openStudio: "បើក Studio",
      onThisPage: "នៅលើទំព័រនេះ",
      previous: "ទំព័រមុន",
      next: "ទំព័របន្ទាប់",
      copy: "ចម្លង",
      copied: "បានចម្លង",
      langToggle: "EN",
      groups: {
        start: "ចាប់ផ្តើមប្រើប្រាស់",
        workflow: "ការងារប្រចាំថ្ងៃ",
        help: "ការថែទាំ និងជំនួយ",
      },
    },
  };

  var SECTIONS = [
    {
      id: "overview",
      group: "start",
      en: {
        title: "Overview",
        lead: "Khmer Reel Studio is a local desktop app that turns your ideas into Khmer Reels and YouTube videos, schedules posts, and runs on autopilot — all from your own computer.",
        html: function () {
          return (
            overviewDownloadBox("en") +
            '<div class="flow-strip">' +
            '<button type="button" class="flow-pill" data-nav="install"><span class="flow-step-num">1</span><strong>Install</strong><span>Open the desktop app on Mac, Windows, or Linux.</span></button>' +
            '<button type="button" class="flow-pill" data-nav="setup"><span class="flow-step-num">2</span><strong>Quick Setup</strong><span>Pick language, auto-install FFmpeg, and sign in to Gemini.</span></button>' +
            '<button type="button" class="flow-pill" data-nav="create"><span class="flow-step-num">3</span><strong>Create &amp; Post</strong><span>Make videos in 4 steps, publish, or turn on Autopilot.</span></button>' +
            '<button type="button" class="flow-pill" data-nav="updates"><span class="flow-step-num">4</span><strong>Safe Update</strong><span>1-click backup, update, and automatic rollback protection.</span></button>' +
            "</div>" +
            '<h2 id="what-you-can-do">What you can do</h2>' +
            "<ul>" +
            "<li><strong>Create Khmer Reels &amp; Videos:</strong> Write an idea, generate natural Khmer voiceover, pick a visual style, and export a ready-to-post video.</li>" +
            "<li><strong>Publish &amp; Schedule:</strong> Post or schedule to Facebook Reels, YouTube Shorts, Telegram, and TikTok using Phnom Penh time (ICT).</li>" +
            "<li><strong>Run on Autopilot:</strong> Choose what to create, when to post, and let the studio build and queue daily videos automatically.</li>" +
            "<li><strong>Keep your data private:</strong> Your projects, voices, database, and login sessions stay on your computer — never uploaded to a third-party cloud.</li>" +
            "</ul>" +
            '<h2 id="main-menu-map">Where everything lives in the app</h2>' +
            '<table class="data-table"><thead><tr><th>Sidebar Menu</th><th>What it is for</th></tr></thead><tbody>' +
            "<tr><td><strong>Home</strong></td><td>Quick summary, next scheduled post, and 1-click shortcuts.</td></tr>" +
            "<tr><td><strong>Video</strong></td><td>Guided 4-step Reel creator and Khmer Voice TTS studio.</td></tr>" +
            "<tr><td><strong>Library</strong></td><td>All saved projects, rendered MP4 videos, and audio files.</td></tr>" +
            "<tr><td><strong>Publish &amp; Calendar</strong></td><td>Schedule posts across platforms on a Phnom Penh (ICT) calendar.</td></tr>" +
            "<tr><td><strong>Autopilot</strong></td><td>3-step daily automation with a master ON/OFF switch and live log.</td></tr>" +
            "<tr><td><strong>Settings &amp; Setup</strong></td><td>Pinned at the bottom of the sidebar for language, FFmpeg, Gemini sign-in, channels, and auto-start.</td></tr>" +
            "</tbody></table>" +
            '<div class="callout callout-info"><strong>No coding or API keys needed</strong>You do not need Terminal commands, Docker, or paid API keys to start. Follow the 4 stages above in order.</div>'
          );
        },
      },
      km: {
        title: "ទិដ្ឋភាពទូទៅ",
        lead: "Khmer Reel Studio គឺជាកម្មវិធីលើកុំព្យូទ័រដែលជួយប្រែក្លាយគំនិតរបស់អ្នកទៅជាវីដេអូ Reels និង YouTube ជាភាសាខ្មែរ កំណត់ម៉ោងផុស និងដំណើរការដោយស្វ័យប្រវត្តិ។",
        html: function () {
          return (
            overviewDownloadBox("km") +
            '<div class="flow-strip">' +
            '<button type="button" class="flow-pill" data-nav="install"><span class="flow-step-num">1</span><strong>ដំឡើង</strong><span>បើកកម្មវិធីលើ Mac, Windows ឬ Linux។</span></button>' +
            '<button type="button" class="flow-pill" data-nav="setup"><span class="flow-step-num">2</span><strong>រៀបចំរហ័ស</strong><span>ជ្រើសភាសា ដំឡើង FFmpeg និងភ្ជាប់ Gemini។</span></button>' +
            '<button type="button" class="flow-pill" data-nav="create"><span class="flow-step-num">3</span><strong>បង្កើត និងផុស</strong><span>បង្កើតវីដេអូ ៤ ជំហាន ផុស ឬបើកស្វ័យប្រវត្តិ។</span></button>' +
            '<button type="button" class="flow-pill" data-nav="updates"><span class="flow-step-num">4</span><strong>អាប់ដេតសុវត្ថិភាព</strong><span>បម្រុងទុក និងអាប់ដេតដោយចុចតែម្តង។</span></button>' +
            "</div>" +
            '<h2 id="what-you-can-do">អ្វីដែលអ្នកអាចធ្វើបាន</h2>' +
            "<ul>" +
            "<li><strong>បង្កើតវីដេអូ និង Reels ជាភាសាខ្មែរ៖</strong> វាយគំនិត បង្កើតសំឡេងខ្មែរធម្មជាតិ ជ្រើសរើសរចនាប័ទ្ម និងនាំចេញវីដេអូភ្លាមៗ។</li>" +
            "<li><strong>ផុស និងកំណត់ម៉ោង៖</strong> ផុស ឬកំណត់ម៉ោងទៅកាន់ Facebook Reels, YouTube Shorts, Telegram និង TikTok តាមម៉ោងភ្នំពេញ (ICT)។</li>" +
            "<li><strong>ដំណើរការស្វ័យប្រវត្តិ (Autopilot)៖</strong> កំណត់ប្រធានបទ និងម៉ោងផុស ហើយឱ្យកម្មវិធីផលិតវីដេអូប្រចាំថ្ងៃដោយស្វ័យប្រវត្តិ។</li>" +
            "<li><strong>ទិន្នន័យឯកជនភាពខ្ពស់៖</strong> គម្រោង សំឡេង និងគណនីរបស់អ្នកត្រូវបានរក្សាទុកក្នុងកុំព្យូទ័ររបស់អ្នកផ្ទាល់។</li>" +
            "</ul>" +
            '<h2 id="main-menu-map">ទីតាំងមុខងារនីមួយៗក្នុងកម្មវិធី</h2>' +
            '<table class="data-table"><thead><tr><th>ម៉ឺនុយចំហៀង</th><th>តួនាទី</th></tr></thead><tbody>' +
            "<tr><td><strong>ទំព័រដើម (Home)</strong></td><td>សង្ខេបស្ថានភាព ការផុសបន្ទាប់ និងប៊ូតុងចាប់ផ្តើមរហ័ស។</td></tr>" +
            "<tr><td><strong>វីដេអូ (Video)</strong></td><td>បង្កើតវីដេអូ Reels តាម ៤ ជំហាន និងបង្កើតសំឡេងខ្មែរ TTS។</td></tr>" +
            "<tr><td><strong>បណ្ណាល័យ (Library)</strong></td><td>រក្សាទុកគម្រោង វីដេអូ MP4 និងឯកសារសំឡេងទាំងអស់។</td></tr>" +
            "<tr><td><strong>ផុស និងប្រតិទិន</strong></td><td>កំណត់កាលវិភាគផុសតាមបណ្តាញសង្គម ដោយប្រើម៉ោងភ្នំពេញ (ICT)។</td></tr>" +
            "<tr><td><strong>ស្វ័យប្រវត្តិ (Autopilot)</strong></td><td>កំណត់ប្រព័ន្ធស្វ័យប្រវត្តិ ៣ ជំហាន មានប៊ូតុងបើក/បិទ និងកំណត់ត្រាផ្ទាល់។</td></tr>" +
            "<tr><td><strong>ការកំណត់ និងដំឡើង</strong></td><td>នៅផ្នែកខាងក្រោមនៃម៉ឺនុយចំហៀង សម្រាប់ភាសា FFmpeg គណនី Gemini បណ្តាញសង្គម និងបើកពេលចាប់ផ្តើមម៉ាស៊ីន។</td></tr>" +
            "</tbody></table>" +
            '<div class="callout callout-info"><strong>មិនបាច់ចេះសរសេរកូដ ឬប្រើ API Key ទេ</strong>អ្នកអាចប្រើកម្មវិធីបានភ្លាមៗដោយអនុវត្តតាម ៤ ដំណាក់កាលខាងលើ។</div>'
          );
        },
      },
    },
    {
      id: "install",
      group: "start",
      en: {
        title: "1. Install & Open",
        lead: "Install the native desktop app for your operating system. It opens straight into Khmer Reel Studio automatically — no terminal scripts needed.",
        html: function () {
          return (
            '<h2 id="choose-platform">Install on your computer</h2>' +
            '<div class="os-tabs" role="tablist">' +
            '<button type="button" class="os-tab active" data-os="mac" role="tab" aria-selected="true">macOS</button>' +
            '<button type="button" class="os-tab" data-os="win" role="tab" aria-selected="false">Windows</button>' +
            '<button type="button" class="os-tab" data-os="linux" role="tab" aria-selected="false">Linux</button>' +
            "</div>" +
            '<div class="os-panel active" data-os-panel="mac">' +
            '<div class="download-box"><div class="download-box-meta"><strong>Download for macOS</strong><span>Native .app bundle • SHA-256 verified</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.macArm64, "Apple Silicon (M1–M4)", true) +
            downloadButton(DOWNLOADS.macIntel, "Intel Mac", false) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">All releases</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Download and unzip the macOS release</strong><p>Click a download button above and double-click the zip file to extract <code>Khmer Reel Studio.app</code>.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Move the app to Applications</strong><p>Drag <code>Khmer Reel Studio.app</code> into your <code>/Applications</code> folder so macOS registers the app icon properly.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Open the app</strong><p>Double-click <strong>Khmer Reel Studio</strong> from Applications or Spotlight. If macOS shows <em>"Apple could not verify Khmer Reel Studio is free of malware"</em>, open <strong>System Settings → Privacy &amp; Security → Open Anyway</strong>, or use the 1-line installer below (no warning).</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>1-Line Install, Reinstall, or Refresh the Mac Icon (No Gatekeeper Warning)</strong>Run this command once in Terminal to download the latest release, install cleanly into <code>/Applications</code>, bypass the Apple verification popup, and refresh the Dock icon:</div>' +
            copyCodeRow(INSTALL_CMDS.mac, "Copy") +
            "</div>" +
            '<div class="os-panel" data-os-panel="win">' +
            '<div class="download-box"><div class="download-box-meta"><strong>Download for Windows</strong><span>Windows 10/11 (64-bit) • Portable .zip</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.win64, "Windows (64-bit)", true) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">All releases</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Download and extract the Windows zip</strong><p>Click <strong>Windows (64-bit)</strong> above, right-click the zip file, and choose <strong>Extract All...</strong> into a folder such as <code>C:\\KhmerReelStudio</code>.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Double-click Khmer Reel Studio.exe</strong><p>If Windows Defender SmartScreen appears on first run, click <strong>More info</strong> and then <strong>Run anyway</strong>.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Wait 2 seconds for auto-open</strong><p>The startup splash checks the local studio engine and opens the dashboard automatically.</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>1-Line Install (PowerShell)</strong>Run this in PowerShell to download the latest release, install to <code>%LOCALAPPDATA%\Programs\Khmer Reel Studio</code>, and create Start Menu &amp; Desktop shortcuts:</div>' +
            copyCodeRow(INSTALL_CMDS.win, "Copy") +
            "</div>" +
            '<div class="os-panel" data-os-panel="linux">' +
            '<div class="download-box"><div class="download-box-meta"><strong>Download for Linux</strong><span>Ubuntu / Debian / Arch (x64 .tar.gz)</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.linux64, "Linux (x64 .tar.gz)", true) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">All releases</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Download and extract the Linux archive</strong><p>Click <strong>Linux (x64 .tar.gz)</strong> above and extract the release bundle into your home directory.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Launch Khmer Reel Studio</strong><p>Double-click the desktop app binary or run it from your app launcher. The studio starts automatically on local port <code>8787</code>.</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>1-Line Install (Terminal)</strong>Run this in Terminal to download the latest release, install to <code>~/.local/bin/khmer-reel-studio</code>, and register the desktop menu icon:</div>' +
            copyCodeRow(INSTALL_CMDS.linux, "Copy") +
            "</div>" +
            '<h2 id="single-instance">Single window &amp; automatic startup</h2>' +
            "<p>Khmer Reel Studio uses single-instance protection. If the app is already running and you click its icon again, macOS or Windows brings your existing window to the front instead of opening a duplicate copy.</p>" +
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>App Window Preview</span><span>Auto-Open Splash</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>Khmer Reel Studio</strong><span class="ui-chip ui-chip-green">Ready • Opening Studio automatically</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">The local studio engine starts quietly in the background and opens your dashboard in 1–2 seconds.</p>' +
            "</div></div>" +
            '<h2 id="your-data-location">Where your data is stored</h2>' +
            "<p>Updating or reinstalling the app never deletes your projects. Your data is kept safely in these local files and folders:</p>" +
            "<ul>" +
            "<li><code>studio/studio.db</code> — Your settings, schedule, and encrypted channel tokens.</li>" +
            "<li><code>studio/projects/</code> &amp; <code>studio/audio/</code> — Your created videos, drafts, and Khmer voiceovers.</li>" +
            "<li><code>studio/gemini-auth/</code> — Your saved Gemini browser session.</li>" +
            "<li><code>studio/backups/</code> — Automatic backup zips created before every update.</li>" +
            "</ul>"
          );
        },
      },
      km: {
        title: "១. ការដំឡើង និងបើកកម្មវិធី",
        lead: "ដំឡើងកម្មវិធីលើកុំព្យូទ័ររបស់អ្នក។ កម្មវិធីនឹងបើកចូលទៅកាន់ផ្ទាំងការងារដោយស្វ័យប្រវត្តិ ដោយមិនចាំបាច់ប្រើ Terminal ទេ។",
        html: function () {
          return (
            '<h2 id="choose-platform">ជ្រើសរើសប្រព័ន្ធប្រតិបត្តិការ</h2>' +
            '<div class="os-tabs" role="tablist">' +
            '<button type="button" class="os-tab active" data-os="mac" role="tab" aria-selected="true">macOS</button>' +
            '<button type="button" class="os-tab" data-os="win" role="tab" aria-selected="false">Windows</button>' +
            '<button type="button" class="os-tab" data-os="linux" role="tab" aria-selected="false">Linux</button>' +
            "</div>" +
            '<div class="os-panel active" data-os-panel="mac">' +
            '<div class="download-box"><div class="download-box-meta"><strong>ទាញយកសម្រាប់ macOS</strong><span>កម្មវិធី .app • ផ្ទៀងផ្ទាត់ SHA-256</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.macArm64, "Apple Silicon (M1–M4)", true) +
            downloadButton(DOWNLOADS.macIntel, "Intel Mac", false) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">គ្រប់កំណែ</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ទាញយក និងពន្លាឯកសារ macOS</strong><p>ចុចប៊ូតុងទាញយកខាងលើ រួចចុចពីរដងលើឯកសារ zip ដើម្បីទទួលបាន <code>Khmer Reel Studio.app</code>។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ទាញចូលទៅកាន់ថត Applications</strong><p>ទាញ <code>Khmer Reel Studio.app</code> ដាក់ក្នុងថត <code>/Applications</code> ដើម្បីឱ្យរូបតំណាង (Icon) បង្ហាញបានត្រឹមត្រូវ។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>បើកកម្មវិធី</strong><p>ចុចពីរដងលើ <strong>Khmer Reel Studio</strong>។ បើ macOS បង្ហាញសារ <em>"Apple could not verify Khmer Reel Studio is free of malware"</em> សូមចូល <strong>System Settings → Privacy &amp; Security → Open Anyway</strong> ឬប្រើពាក្យបញ្ជាដំឡើង ១ បន្ទាត់ខាងក្រោម (គ្មានផ្ទាំងព្រមាន)។</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>ដំឡើង ១ បន្ទាត់ ដំឡើងឡើងវិញ ឬធ្វើឱ្យរូបតំណាង Dock ថ្មី (គ្មានផ្ទាំងព្រមាន Apple)</strong>រត់ពាក្យបញ្ជានេះក្នុង Terminal ដើម្បីទាញយក ដំឡើងចូល <code>/Applications</code> ដោយស្អាត និងធ្វើឱ្យរូបតំណាង Dock ថ្មី៖</div>' +
            copyCodeRow(INSTALL_CMDS.mac, "ចម្លង") +
            "</div>" +
            '<div class="os-panel" data-os-panel="win">' +
            '<div class="download-box"><div class="download-box-meta"><strong>ទាញយកសម្រាប់ Windows</strong><span>Windows 10/11 (64-bit) • ឯកសារ .zip</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.win64, "Windows (64-bit)", true) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">គ្រប់កំណែ</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ទាញយក និងពន្លាឯកសារ Windows</strong><p>ចុច <strong>Windows (64-bit)</strong> ខាងលើ រួចចុចកណ្ដុរស្ដាំលើឯកសារ zip ហើយជ្រើស <strong>Extract All...</strong> ទៅក្នុងថតដូចជា <code>C:\\KhmerReelStudio</code>។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>បើក Khmer Reel Studio.exe</strong><p>បើ Windows SmartScreen បង្ហាញការព្រមាន សូមចុច <strong>More info</strong> រួចចុច <strong>Run anyway</strong>។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>រង់ចាំ ២ វិនាទី</strong><p>កម្មវិធីនឹងចាប់ផ្តើមម៉ាស៊ីនខាងក្នុង ហើយបើកផ្ទាំង Studio ដោយស្វ័យប្រវត្តិ។</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>ដំឡើង ១ បន្ទាត់ (PowerShell)</strong>រត់ពាក្យបញ្ជានេះក្នុង PowerShell ដើម្បីទាញយក និងដំឡើងចូល <code>%LOCALAPPDATA%\Programs\Khmer Reel Studio</code> ព្រមទាំងបង្កើត Shortcut លើ Start Menu និង Desktop៖</div>' +
            copyCodeRow(INSTALL_CMDS.win, "ចម្លង") +
            "</div>" +
            '<div class="os-panel" data-os-panel="linux">' +
            '<div class="download-box"><div class="download-box-meta"><strong>ទាញយកសម្រាប់ Linux</strong><span>Ubuntu / Debian / Arch (x64 .tar.gz)</span></div><div class="download-actions">' +
            downloadButton(DOWNLOADS.linux64, "Linux (x64 .tar.gz)", true) +
            '<a class="dl-link-muted" href="' +
            DOWNLOADS.allReleases +
            '" target="_blank" rel="noopener">គ្រប់កំណែ</a>' +
            "</div></div>" +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ទាញយក និងពន្លាឯកសារ Linux</strong><p>ចុច <strong>Linux (x64 .tar.gz)</strong> ខាងលើ រួចពន្លាកញ្ចប់កម្មវិធីទៅក្នុងថតផ្ទាល់ខ្លួនរបស់អ្នក។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ចាប់ផ្តើមកម្មវិធី</strong><p>ចុចពីរដងលើកម្មវិធី Khmer Reel Studio។ កម្មវិធីនឹងដំណើរការលើច្រកក្នុងម៉ាស៊ីន <code>8787</code>។</p></div></li>' +
            "</ol>" +
            '<div class="callout callout-info"><strong>ដំឡើង ១ បន្ទាត់ (Terminal)</strong>រត់ពាក្យបញ្ជានេះក្នុង Terminal ដើម្បីទាញយក និងដំឡើងចូល <code>~/.local/bin/khmer-reel-studio</code> ដោយស្វ័យប្រវត្តិ៖</div>' +
            copyCodeRow(INSTALL_CMDS.linux, "ចម្លង") +
            "</div>" +
            '<h2 id="single-instance">បើកតែផ្ទាំងមួយ និងបើកដោយស្វ័យប្រវត្តិ</h2>' +
            "<p>បើកម្មវិធីកំពុងដំណើរការរួចហើយ ការចុចលើរូបតំណាងម្តងទៀតនឹងនាំផ្ទាំងដែលមានស្រាប់មកខាងមុខ មិនបើកកម្មវិធីត្រួតគ្នាទេ។</p>" +
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>គំរូផ្ទាំងចាប់ផ្តើម</span><span>បើកដោយស្វ័យប្រវត្តិ</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>Khmer Reel Studio</strong><span class="ui-chip ui-chip-green">រួចរាល់ • កំពុងបើក Studio ដោយស្វ័យប្រវត្តិ</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">កម្មវិធីដំណើរការស្ងាត់ៗនៅផ្ទៃខាងក្រោយ ហើយបើកផ្ទាំងការងារក្នុងរយៈពេល ១–២ វិនាទី។</p>' +
            "</div></div>" +
            '<h2 id="your-data-location">ទីតាំងរក្សាទុកទិន្នន័យរបស់អ្នក</h2>' +
            "<p>ការអាប់ដេត ឬដំឡើងឡើងវិញមិនលុបគម្រោងរបស់អ្នកឡើយ។ ទិន្នន័យត្រូវបានរក្សាទុកក្នុង៖</p>" +
            "<ul>" +
            "<li><code>studio/studio.db</code> — ការកំណត់ កាលវិភាគ និងសោភ្ជាប់បណ្តាញសង្គមដែលបានអ៊ិនគ្រីប។</li>" +
            "<li><code>studio/projects/</code> និង <code>studio/audio/</code> — វីដេអូ និងសំឡេងខ្មែរដែលអ្នកបានបង្កើត។</li>" +
            "<li><code>studio/gemini-auth/</code> — ការចូលគណនី Gemini ដែលបានរក្សាទុក។</li>" +
            "<li><code>studio/backups/</code> — ឯកសារបម្រុងទុកស្វ័យប្រវត្តិមុនពេលអាប់ដេតម្តងៗ។</li>" +
            "</ul>"
          );
        },
      },
    },
    {
      id: "setup",
      group: "start",
      en: {
        title: "2. Quick Setup (4 Steps)",
        lead: "The first time you open Khmer Reel Studio, the Quick Setup wizard guides you through 4 short steps. It takes about 2 minutes.",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>Quick Setup Wizard Preview</span><span>4 Guided Steps</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row">' +
            '<span class="ui-chip">1. Language</span>' +
            '<span class="ui-chip">2. System &amp; FFmpeg</span>' +
            '<span class="ui-chip">3. Gemini Sign-In</span>' +
            '<span class="ui-chip ui-chip-green">4. Channels (Optional)</span>' +
            "</div></div></div>" +
            '<h2 id="setup-steps">Complete the 4 setup steps</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Choose your language (ខ្មែរ or English)</strong><p>Pick Khmer or English for all menus, buttons, and helper text. You can switch languages anytime from the top bar.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Run the System Check &amp; Install FFmpeg</strong><p>FFmpeg is the video engine that combines voice, visuals, and subtitles. If it is missing, click <strong>Install FFmpeg Automatically</strong> — the app downloads and installs it into <code>studio/bin/</code> for you.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Connect Gemini with 1-Click Sign In</strong><p>Click <strong>Sign In to Gemini</strong> to open a secure browser window and log into your Google account. Once signed in, the app saves your session locally so you do not need any API key.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">4</span><div class="step-body"><strong>Connect social channels (Optional)</strong><p>Add your Facebook Page or YouTube channel if you want direct posting, then click <strong>Test Connection</strong> to confirm it works. You can skip this step and connect channels later.</p></div></li>' +
            "</ol>" +
            '<h2 id="reopen-setup">How to re-run setup later</h2>' +
            "<p>Open " +
            studioLink("/settings", "Settings &amp; Setup") +
            " at the bottom of the left sidebar anytime to re-check FFmpeg, reconnect Gemini, or launch the Quick Setup wizard again.</p>" +
            '<div class="callout callout-success"><strong>Quiet background keep-alive</strong>Your Gemini session refreshes quietly in the background without popping up macOS security notifications.</div>'
          );
        },
      },
      km: {
        title: "២. ការរៀបចំរហ័ស (៤ ជំហាន)",
        lead: "ពេលបើកកម្មវិធីលើកដំបូង ផ្ទាំងរៀបចំរហ័ស (Quick Setup) នឹងនាំអ្នកឆ្លងកាត់ ៤ ជំហានខ្លីៗ ដោយចំណាយពេលប្រហែល ២ នាទី។",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>គំរូផ្ទាំងរៀបចំរហ័ស</span><span>៤ ជំហានងាយស្រួល</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row">' +
            '<span class="ui-chip">១. ភាសា</span>' +
            '<span class="ui-chip">២. ពិនិត្យ FFmpeg</span>' +
            '<span class="ui-chip">៣. ភ្ជាប់ Gemini</span>' +
            '<span class="ui-chip ui-chip-green">៤. បណ្តាញសង្គម (ស្រេចចិត្ត)</span>' +
            "</div></div></div>" +
            '<h2 id="setup-steps">អនុវត្តតាម ៤ ជំហាន</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ជ្រើសរើសភាសា (ខ្មែរ ឬ English)</strong><p>ជ្រើសភាសាសម្រាប់ម៉ឺនុយ និងពាក្យណែនាំទាំងអស់។ អ្នកអាចប្តូរភាសាវិញបានគ្រប់ពេលនៅរបារខាងលើ។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ពិនិត្យប្រព័ន្ធ និងដំឡើង FFmpeg ដោយស្វ័យប្រវត្តិ</strong><p>FFmpeg ជួយផ្គុំសំឡេង រូបភាព និងអក្សររត់។ បើមិនទាន់មាន សូមចុច <strong>Install FFmpeg Automatically</strong> កម្មវិធីនឹងដំឡើងចូលក្នុង <code>studio/bin/</code> ដោយខ្លួនឯង។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>ភ្ជាប់គណនី Gemini ដោយចុចតែម្តង</strong><p>ចុច <strong>Sign In to Gemini</strong> ដើម្បីចូលគណនី Google របស់អ្នក។ កម្មវិធីនឹងរក្សាទុកការចូលគណនីក្នុងម៉ាស៊ីន ដោយមិនចាំបាច់មាន API Key ទេ។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">4</span><div class="step-body"><strong>ភ្ជាប់បណ្តាញសង្គម (ស្រេចចិត្ត)</strong><p>បន្ថែម Facebook Page ឬ YouTube Channel ហើយចុច <strong>Test Connection</strong> ដើម្បីផ្ទៀងផ្ទាត់។ អ្នកអាចរំលងជំហាននេះ ហើយភ្ជាប់ពេលក្រោយក៏បាន។</p></div></li>' +
            "</ol>" +
            '<h2 id="reopen-setup">វិធីបើកការរៀបចំឡើងវិញ</h2>' +
            "<p>អ្នកអាចចូលទៅកាន់ " +
            studioLink("/settings", "ការកំណត់ និងដំឡើង (Settings &amp; Setup)") +
            " នៅផ្នែកខាងក្រោមនៃម៉ឺនុយចំហៀងគ្រប់ពេល ដើម្បីពិនិត្យ FFmpeg ភ្ជាប់ Gemini ឡើងវិញ ឬបើកផ្ទាំងរៀបចំរហ័សម្តងទៀត។</p>" +
            '<div class="callout callout-success"><strong>រក្សាការភ្ជាប់ស្ងាត់ៗនៅផ្ទៃខាងក្រោយ</strong>គណនី Gemini របស់អ្នកបន្តភ្ជាប់ដោយស្ងាត់ៗ ដោយមិនរំខានដោយផ្ទាំងសារសុវត្ថិភាព macOS ឡើយ។</div>'
          );
        },
      },
    },
    {
      id: "create",
      group: "workflow",
      en: {
        title: "3. Create a Video (4 Steps)",
        lead: "Go to Video in the left sidebar to turn a topic into a finished Khmer Reel or YouTube video in 4 guided steps.",
        html: function () {
          return (
            '<h2 id="guided-reel-flow">The 4-Step Create Reel flow</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Idea &amp; Script</strong><p>Type your topic or choose a preset niche. The studio drafts a natural Khmer script ready for narration, and you can edit any sentence before generating audio.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Voice &amp; Preview</strong><p>Generate natural Khmer speech and listen right inside the page. Gemini Desktop App TTS is used by default, with free Khmer neural voices (<strong>Piseth</strong> &amp; <strong>Sreymom</strong>) available as an instant backup.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Style &amp; Format</strong><p>Pick your aspect ratio (<code>9:16</code> for Reels/Shorts or <code>16:9</code> for YouTube), visual style, Khmer subtitles, and background music level.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">4</span><div class="step-body"><strong>Render &amp; Export</strong><p>Click <strong>Render Video</strong>. Watch the live progress bar, preview your finished MP4, and send it straight to <strong>Publish</strong> or save it in your <strong>Library</strong>.</p></div></li>' +
            "</ol>" +
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>Studio Screen Preview</span><span>' +
            studioLink("/video", "Open /video") +
            "</span></div>" +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>Step 2 of 4 — Voice &amp; Preview</strong><span class="ui-chip">Gemini Khmer Voice • Ready</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">Preview your Khmer voiceover, adjust pacing, or switch to Piseth / Sreymom backup voice with one click.</p>' +
            "</div></div>" +
            '<h2 id="voice-and-library">Voice TTS &amp; Library</h2>' +
            "<ul>" +
            "<li><strong>Voice TTS (" +
            studioLink("/voice", "/voice") +
            "):</strong> Need audio only? Generate standalone Khmer voiceovers and download WAV/MP3 files directly.</li>" +
            "<li><strong>Library (" +
            studioLink("/projects", "/projects") +
            "):</strong> Browse every saved project, replay rendered videos, copy captions, or open the folder on your computer.</li>" +
            "</ul>"
          );
        },
      },
      km: {
        title: "៣. ការបង្កើតវីដេអូ (៤ ជំហាន)",
        lead: "ចូលទៅកាន់ វីដេអូ (Video) នៅម៉ឺនុយខាងឆ្វេង ដើម្បីប្រែក្លាយគំនិតទៅជាវីដេអូ Reels ឬ YouTube ជាភាសាខ្មែរតាម ៤ ជំហាន។",
        html: function () {
          return (
            '<h2 id="guided-reel-flow">ជំហានទាំង ៤ នៃការបង្កើតវីដេអូ</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>គំនិត និងអត្ថបទ (Idea &amp; Script)</strong><p>វាយប្រធានបទ ឬជ្រើសគំរូដែលមានស្រាប់។ កម្មវិធីនឹងសរសេរអត្ថបទខ្មែរធម្មជាតិ ហើយអ្នកអាចកែសម្រួលមុនបង្កើតសំឡេង។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>សំឡេង និងស្តាប់សាកល្បង (Voice &amp; Preview)</strong><p>បង្កើតសំឡេងខ្មែរ ហើយស្តាប់ភ្លាមៗ។ កម្មវិធីប្រើសំឡេង Gemini TTS ជាលំនាំដើម និងមានសំឡេងខ្មែរឥតគិតថ្លៃ (<strong>Piseth</strong> និង <strong>Sreymom</strong>) ជាជម្រើសបម្រុង។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>រចនាប័ទ្ម និងទំហំវីដេអូ (Style &amp; Format)</strong><p>ជ្រើសទំហំ <code>9:16</code> សម្រាប់ Reels/Shorts ឬ <code>16:9</code> សម្រាប់ YouTube រួមជាមួយអក្សររត់ខ្មែរ និងភ្លេងផ្ទៃខាងក្រោយ។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">4</span><div class="step-body"><strong>ផលិត និងនាំចេញ (Render &amp; Export)</strong><p>ចុច <strong>Render Video</strong> រួចមើលវីដេអូ MP4 ដែលផលិតរួច ហើយផ្ញើទៅផុស ឬរក្សាទុកក្នុងបណ្ណាល័យ។</p></div></li>' +
            "</ol>" +
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>គំរូផ្ទាំងបង្កើតវីដេអូ</span><span>' +
            studioLink("/video", "បើក /video") +
            "</span></div>" +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>ជំហានទី ២ នៃ ៤ — សំឡេង និងស្តាប់សាកល្បង</strong><span class="ui-chip">សំឡេងខ្មែរ Gemini • រួចរាល់</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">ស្តាប់សំឡេងខ្មែរ កែសម្រួលល្បឿន ឬប្តូរទៅសំឡេង Piseth / Sreymom ដោយចុចតែម្តង។</p>' +
            "</div></div>" +
            '<h2 id="voice-and-library">សំឡេង TTS និងបណ្ណាល័យ</h2>' +
            "<ul>" +
            "<li><strong>សំឡេង TTS (" +
            studioLink("/voice", "/voice") +
            ")៖</strong> ត្រូវការតែសំឡេង? បង្កើតសំឡេងអានភាសាខ្មែរ ហើយទាញយកជាឯកសារ WAV/MP3 ភ្លាមៗ។</li>" +
            "<li><strong>បណ្ណាល័យ (" +
            studioLink("/projects", "/projects") +
            ")៖</strong> មើលគម្រោងទាំងអស់ ចាក់វីដេអូឡើងវិញ ចម្លងចំណងជើង ឬបើកថតឯកសារលើកុំព្យូទ័រ។</li>" +
            "</ul>"
          );
        },
      },
    },
    {
      id: "publish",
      group: "workflow",
      en: {
        title: "4. Publish & Calendar",
        lead: "Schedule or publish your videos to Facebook Reels, YouTube Shorts, Telegram, and TikTok using Phnom Penh time (ICT).",
        html: function () {
          return (
            '<h2 id="publish-video">Publish or schedule a video</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Open Publish (' +
            studioLink("/publish", "/publish") +
            ")</strong><p>Pick a rendered video from your Library or upload an existing MP4 from your computer.</p></div></li>" +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Review your title, caption &amp; hashtags</strong><p>Check the Khmer title and description so nothing is cut off, and choose your target channels.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Choose Post Now or Schedule (ICT)</strong><p>Pick a date and time in <code>Asia/Phnom_Penh</code> (ICT) to schedule automatically, or publish immediately.</p></div></li>' +
            "</ol>" +
            '<h2 id="calendar-view">Track everything on the Calendar</h2>' +
            "<p>Open " +
            studioLink("/calendar", "Calendar") +
            " to see every scheduled, pending, and published post for the week or month. Click any item to edit the time, check its status, or cancel before it posts.</p>" +
            '<div class="callout callout-warning"><strong>Keep your computer awake for scheduled posts</strong>Because Khmer Reel Studio runs locally on your machine, scheduled posts publish when your computer is on and the app is running. Turn on <strong>Auto-Start on Login</strong> in Settings &amp; Setup so you never miss a slot.</div>'
          );
        },
      },
      km: {
        title: "៤. ការផុស និងប្រតិទិន",
        lead: "ផុសភ្លាមៗ ឬកំណត់ម៉ោងផុសទៅកាន់ Facebook Reels, YouTube Shorts, Telegram និង TikTok តាមម៉ោងភ្នំពេញ (ICT)។",
        html: function () {
          return (
            '<h2 id="publish-video">ផុស ឬកំណត់ម៉ោងផុសវីដេអូ</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>បើកទំព័រផុស (' +
            studioLink("/publish", "/publish") +
            ")</strong><p>ជ្រើសវីដេអូពីបណ្ណាល័យ ឬបញ្ចូលឯកសារ MP4 ពីកុំព្យូទ័ររបស់អ្នក។</p></div></li>" +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ពិនិត្យចំណងជើង និង Hashtag</strong><p>ពិនិត្យអក្សរខ្មែរឱ្យបានពេញលេញ រួចជ្រើសបណ្តាញសង្គមដែលចង់ផុស។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>ជ្រើសផុសភ្លាម ឬកំណត់ម៉ោង (ICT)</strong><p>ជ្រើសថ្ងៃ និងម៉ោងតាមម៉ោងភ្នំពេញ (<code>Asia/Phnom_Penh</code>) ឬចុចផុសភ្លាមៗ។</p></div></li>' +
            "</ol>" +
            '<h2 id="calendar-view">តាមដានកាលវិភាគលើប្រតិទិន</h2>' +
            "<p>បើក " +
            studioLink("/calendar", "ប្រតិទិន (Calendar)") +
            " ដើម្បីមើលវីដេអូដែលបានកំណត់ម៉ោង កំពុងរង់ចាំ និងបានផុសរួច។ អ្នកអាចចុចលើធាតុណាមួយដើម្បីកែម៉ោង ឬបោះបង់មុនម៉ោងផុស។</p>" +
            '<div class="callout callout-warning"><strong>បើកកុំព្យូទ័រទុកពេលដល់ម៉ោងផុស</strong>ដោយសារកម្មវិធីដំណើរការលើកុំព្យូទ័ររបស់អ្នកផ្ទាល់ សូមបើកមុខងារ <strong>Auto-Start on Login</strong> ក្នុងការកំណត់ ដើម្បីកុំឱ្យខកខានម៉ោងផុស។</div>'
          );
        },
      },
    },
    {
      id: "autopilot",
      group: "workflow",
      en: {
        title: "5. Autopilot (3 Steps)",
        lead: "Set up daily hands-free video creation and posting in under 60 seconds using the redesigned 3-step Autopilot page.",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>Autopilot Hero Card Preview</span><span>' +
            studioLink("/automation", "Open /automation") +
            "</span></div>" +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>Autopilot: ON — Next run at 7:30 PM ICT</strong><span class="ui-chip ui-chip-green">Run Once Now</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">Turn Autopilot ON or OFF anytime with one master switch, or click <strong>Run Once Now</strong> to test your setup immediately.</p>' +
            "</div></div>" +
            '<h2 id="autopilot-steps">Set up Autopilot in 3 steps</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Step 1 — What to Create</strong><p>Pick your topic preset, visual style, and how many videos to create per day.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Step 2 — When &amp; Where to Post</strong><p>Select your Phnom Penh (ICT) posting times and connected YouTube/Facebook channels. If no channel is connected yet, click <strong>Connect Channel</strong> right from the card. Turn on <strong>Ask me to approve before posting</strong> if you want to review every video first.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Step 3 — Summary &amp; Save</strong><p>Read the plain-language preview sentence (for example: <em>"Creates 1 Khmer Reel daily at 7:30 PM ICT and schedules to YouTube &amp; Facebook"</em>) and click <strong>Save Changes</strong>.</p></div></li>' +
            "</ol>" +
            '<h2 id="autopilot-advanced">Advanced Options &amp; Live Run Log</h2>' +
            "<p>Technical settings and execution logs stay tucked inside two collapsible drawers at the bottom of the page so your main screen stays calm:</p>" +
            "<ul>" +
            "<li><strong>Advanced Options &amp; Emergency Stop:</strong> Fine-tune retries, limits, or immediately halt all running automation jobs.</li>" +
            "<li><strong>Live Run Log:</strong> Expand to watch each step of an active or recent Autopilot run in real time.</li>" +
            "</ul>"
          );
        },
      },
      km: {
        title: "៥. ប្រព័ន្ធស្វ័យប្រវត្តិ (៣ ជំហាន)",
        lead: "កំណត់ឱ្យកម្មវិធីបង្កើត និងផុសវីដេអូប្រចាំថ្ងៃដោយស្វ័យប្រវត្តិ ក្នុងរយៈពេលតិចជាង ៦០ វិនាទី តាមរយៈទំព័រ Autopilot ថ្មី។",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>គំរូកាតស្ថានភាព Autopilot</span><span>' +
            studioLink("/automation", "បើក /automation") +
            "</span></div>" +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>ស្វ័យប្រវត្តិ៖ បើក — ដំណើរការបន្ទាប់ម៉ោង 7:30 PM ICT</strong><span class="ui-chip ui-chip-green">សាកល្បងម្តងឥឡូវនេះ</span></div>' +
            '<p style="margin:8px 0 0;font-size:12.5px">បើក ឬបិទប្រព័ន្ធស្វ័យប្រវត្តិដោយប៊ូតុងតែមួយ ឬចុច <strong>Run Once Now</strong> ដើម្បីសាកល្បងភ្លាមៗ។</p>' +
            "</div></div>" +
            '<h2 id="autopilot-steps">កំណត់ Autopilot តាម ៣ ជំហាន</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ជំហានទី ១ — អ្វីដែលត្រូវបង្កើត</strong><p>ជ្រើសប្រធានបទ រចនាប័ទ្មរូបភាព និងចំនួនវីដេអូក្នុងមួយថ្ងៃ។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ជំហានទី ២ — ពេលណា និងផុសទៅណា</strong><p>ជ្រើសម៉ោងផុសតាមម៉ោងភ្នំពេញ (ICT) និងជ្រើសឆានែល YouTube/Facebook។ អ្នកក៏អាចបើក <strong>សួរខ្ញុំដើម្បីអនុម័តមុនពេលផុស</strong> ដើម្បីពិនិត្យវីដេអូជាមុន។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>ជំហានទី ៣ — សង្ខេប និងរក្សាទុក</strong><p>អានប្រយោគសង្ខេបផែនការរបស់អ្នកឱ្យច្បាស់ រួចចុច <strong>Save Changes</strong>។</p></div></li>' +
            "</ol>" +
            '<h2 id="autopilot-advanced">ជម្រើសកម្រិតខ្ពស់ និងកំណត់ត្រាផ្ទាល់</h2>' +
            "<p>ការកំណត់បច្ចេកទេស និងកំណត់ត្រាដំណើរការត្រូវបានរៀបចំទុកក្នុងប្រអប់បើក/បិទពីរនៅខាងក្រោម ដើម្បីឱ្យទំព័រមេមើលទៅស្អាត និងងាយស្រួលប្រើ៖</p>" +
            "<ul>" +
            "<li><strong>ជម្រើសកម្រិតខ្ពស់ និងបញ្ឈប់បន្ទាន់៖</strong> កែសម្រួលលក្ខខណ្ឌលម្អិត ឬបញ្ឈប់ការងារស្វ័យប្រវត្តិទាំងអស់ភ្លាមៗ។</li>" +
            "<li><strong>កំណត់ត្រាដំណើរការផ្ទាល់ (Live Run Log)៖</strong> បើកមើលជំហាននីមួយៗនៃការផលិតវីដេអូផ្ទាល់។</li>" +
            "</ul>"
          );
        },
      },
    },
    {
      id: "settings",
      group: "workflow",
      en: {
        title: "6. Settings & Auto-Start",
        lead: "Find Settings & Setup pinned at the bottom of the left sidebar to manage auto-start, channels, language, and local security.",
        html: function () {
          return (
            '<h2 id="auto-start-login">1-Click Auto-Start on Login</h2>' +
            "<p>If you use scheduled posts or Autopilot, enable <strong>Start automatically when I log in</strong> inside " +
            studioLink("/settings", "Settings &amp; Setup") +
            ". Khmer Reel Studio configures your operating system automatically:</p>" +
            "<ul>" +
            "<li><strong>macOS:</strong> Creates a standard user LaunchAgent.</li>" +
            "<li><strong>Windows:</strong> Adds a clean Startup shortcut for your user account.</li>" +
            "<li><strong>Linux:</strong> Creates an XDG autostart desktop entry.</li>" +
            "</ul>" +
            "<p>Toggle it off anytime to remove the startup entry cleanly.</p>" +
            '<h2 id="security-privacy">Local encryption &amp; privacy</h2>' +
            "<p>All saved channel credentials (Facebook Page tokens, YouTube OAuth tokens, Telegram bot tokens) are encrypted with <strong>AES-256-GCM</strong> inside your local <code>studio/studio.db</code> database before being written to disk.</p>" +
            '<div class="callout callout-info"><strong>Need to move to a new computer?</strong>Copy your <code>studio/</code> folder to the new computer and install Khmer Reel Studio there to keep your projects and settings.</div>'
          );
        },
      },
      km: {
        title: "៦. ការកំណត់ និងបើកពេលចាប់ផ្តើមម៉ាស៊ីន",
        lead: "ម៉ឺនុយ ការកំណត់ និងដំឡើង (Settings &amp; Setup) ស្ថិតនៅផ្នែកខាងក្រោមនៃរបារចំហៀងខាងឆ្វេង សម្រាប់គ្រប់គ្រងភាសា បណ្តាញសង្គម និងការបើកស្វ័យប្រវត្តិ។",
        html: function () {
          return (
            '<h2 id="auto-start-login">បើកកម្មវិធីស្វ័យប្រវត្តិពេលបើកកុំព្យូទ័រ</h2>' +
            "<p>បើអ្នកប្រើកាលវិភាគផុស ឬ Autopilot សូមបើក <strong>Start automatically when I log in</strong> នៅក្នុង " +
            studioLink("/settings", "ការកំណត់ និងដំឡើង") +
            "។ កម្មវិធីនឹងរៀបចំដោយស្វ័យប្រវត្តិ៖</p>" +
            "<ul>" +
            "<li><strong>macOS៖</strong> បង្កើត LaunchAgent ស្តង់ដារសម្រាប់អ្នកប្រើប្រាស់។</li>" +
            "<li><strong>Windows៖</strong> បន្ថែម Startup shortcut ក្នុងគណនីរបស់អ្នក។</li>" +
            "<li><strong>Linux៖</strong> បង្កើត XDG autostart desktop entry។</li>" +
            "</ul>" +
            "<p>អ្នកអាចបិទមុខងារនេះវិញបានគ្រប់ពេល ដើម្បីលុបការចាប់ផ្តើមស្វ័យប្រវត្តិ។</p>" +
            '<h2 id="security-privacy">ការអ៊ិនគ្រីប និងសុវត្ថិភាពទិន្នន័យ</h2>' +
            "<p>ព័ត៌មានភ្ជាប់បណ្តាញសង្គមទាំងអស់ (Facebook, YouTube, Telegram) ត្រូវបានអ៊ិនគ្រីបដោយ <strong>AES-256-GCM</strong> នៅក្នុងមូលដ្ឋានទិន្នន័យ <code>studio/studio.db</code> លើម៉ាស៊ីនរបស់អ្នកផ្ទាល់។</p>" +
            '<div class="callout callout-info"><strong>ចង់ប្តូរទៅកុំព្យូទ័រថ្មី?</strong>គ្រាន់តែចម្លងថត <code>studio/</code> ទៅកាន់កុំព្យូទ័រថ្មី ហើយដំឡើង Khmer Reel Studio ដើម្បីរក្សាគម្រោង និងការកំណត់របស់អ្នក។</div>'
          );
        },
      },
    },
    {
      id: "updates",
      group: "help",
      en: {
        title: "7. Safe Updates & Backups",
        lead: "Stay up to date with 1 click. Every update automatically backs up your database, verifies the download, and rolls back if anything goes wrong.",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>Top Bar Banner Preview</span><span>1-Click Safe Update</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>Update Available: v1.0.1 is ready</strong><span class="ui-chip ui-chip-green">Backup &amp; Update Now</span></div>' +
            "</div></div>" +
            '<h2 id="how-updates-work">How 1-Click Safe Update works</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>Click the Update Available banner</strong><p>When a new version is released, a calm banner appears at the top of the studio. Click it to read the plain-language release notes.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>Click Backup &amp; Update Now</strong><p>Before changing anything, the app creates a dated backup zip inside <code>studio/backups/</code> containing your <code>studio.db</code>, <code>memory.json</code>, and <code>gemini-auth/</code>.</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>Automatic SHA-256 verification &amp; relaunch</strong><p>The app checks the download integrity using SHA-256, installs the new version, and relaunches automatically.</p></div></li>' +
            "</ol>" +
            '<h2 id="rollback-protection">Automatic rollback protection</h2>' +
            "<p>If a new version ever fails to start cleanly after updating, Khmer Reel Studio automatically restores the previous working version and keeps your backup zip untouched in <code>studio/backups/</code>.</p>"
          );
        },
      },
      km: {
        title: "៧. ការអាប់ដេតសុវត្ថិភាព និងបម្រុងទុក",
        lead: "អាប់ដេតកម្មវិធីដោយចុចតែម្តង។ រាល់ការអាប់ដេតតែងតែបម្រុងទុកទិន្នន័យ ផ្ទៀងផ្ទាត់សុវត្ថិភាព និងត្រឡប់ក្រោយដោយស្វ័យប្រវត្តិបើមានបញ្ហា។",
        html: function () {
          return (
            '<div class="ui-preview">' +
            '<div class="ui-preview-head"><span>គំរូរបារជូនដំណឹងអាប់ដេត</span><span>អាប់ដេតដោយចុចតែម្តង</span></div>' +
            '<div class="ui-preview-frame">' +
            '<div class="ui-preview-row"><strong>មានកំណែថ្មី៖ v1.0.1 រួចរាល់ហើយ</strong><span class="ui-chip ui-chip-green">បម្រុងទុក និងអាប់ដេតឥឡូវនេះ</span></div>' +
            "</div></div>" +
            '<h2 id="how-updates-work">របៀបដំណើរការអាប់ដេតសុវត្ថិភាព</h2>' +
            '<ol class="steps-list">' +
            '<li class="step-row"><span class="step-badge">1</span><div class="step-body"><strong>ចុចលើរបារ Update Available</strong><p>ពេលមានកំណែថ្មី របារជូនដំណឹងនឹងបង្ហាញនៅផ្នែកខាងលើ។ ចុចដើម្បីអានអ្វីដែលថ្មី។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">2</span><div class="step-body"><strong>ចុច Backup &amp; Update Now</strong><p>មុនពេលអាប់ដេត កម្មវិធីនឹងបង្កើតឯកសារបម្រុងទុក zip ក្នុងថត <code>studio/backups/</code> រក្សាទុក <code>studio.db</code>, <code>memory.json</code> និង <code>gemini-auth/</code>។</p></div></li>' +
            '<li class="step-row"><span class="step-badge">3</span><div class="step-body"><strong>ផ្ទៀងផ្ទាត់ SHA-256 និងបើកឡើងវិញដោយស្វ័យប្រវត្តិ</strong><p>កម្មវិធីផ្ទៀងផ្ទាត់ភាពត្រឹមត្រូវនៃឯកសារទាញយក ដំឡើងកំណែថ្មី ហើយបើកឡើងវិញដោយស្វ័យប្រវត្តិ។</p></div></li>' +
            "</ol>" +
            '<h2 id="rollback-protection">ការការពារត្រឡប់ក្រោយដោយស្វ័យប្រវត្តិ</h2>' +
            "<p>បើកំណែថ្មីមានបញ្ហាមិនអាចចាប់ផ្តើមបាន កម្មវិធីនឹងត្រឡប់ទៅប្រើកំណែចាស់ដែលដំណើរការល្អដោយស្វ័យប្រវត្តិ ហើយទិន្នន័យបម្រុងទុកក្នុង <code>studio/backups/</code> នៅរក្សាសុវត្ថិភាពដដែល។</p>"
          );
        },
      },
    },
    {
      id: "troubleshooting",
      group: "help",
      en: {
        title: "Troubleshooting",
        lead: "Quick, plain-language solutions for the most common issues. Whenever an error appears inside the app, check the Friendly Error Card for a 1-click fix.",
        html: function () {
          return (
            '<h2 id="common-fixes">Common fixes</h2>' +
            '<details class="faq-item" open><summary>Video render says FFmpeg is missing</summary><div class="faq-body">Open <strong>Settings &amp; Setup</strong> at the bottom of the sidebar and click <strong>Install FFmpeg Automatically</strong>. Wait about 20 seconds for the green checkmark, then try rendering again.</div></details>' +
            '<details class="faq-item"><summary>Gemini voice or script says session expired</summary><div class="faq-body">Open <strong>Settings &amp; Setup → Gemini Sign-In</strong> and click <strong>Sign In to Gemini</strong> again. Log in once in the browser window and close it when the studio shows <em>Connected</em>.</div></details>' +
            '<details class="faq-item"><summary>Facebook or YouTube post fails to publish</summary><div class="faq-body">Open <strong>Settings &amp; Setup → Channels</strong> and click <strong>Test Connection</strong> next to your channel. If the token expired, reconnect the channel and save.</div></details>' +
            '<details class="faq-item"><summary>macOS says "Apple could not verify Khmer Reel Studio is free of malware"</summary><div class="faq-body">Browser-downloaded zips get a macOS quarantine flag on ad-hoc signed builds. Either install via the 1-line Terminal command (<code>' + INSTALL_CMDS.mac + '</code>), or clear quarantine on an existing copy with <code>xattr -cr "/Applications/Khmer Reel Studio.app" &amp;&amp; open "/Applications/Khmer Reel Studio.app"</code> (or click <strong>Done → System Settings → Privacy &amp; Security → Open Anyway</strong>).</div></details>' +
            '<details class="faq-item"><summary>macOS Dock shows a blank/white icon when the app is closed</summary><div class="faq-body">macOS caches old app icons when an app is replaced manually. Run <code>' + INSTALL_CMDS.mac + '</code> once to reinstall cleanly and refresh the Dock icon cache.</div></details>' +
            '<details class="faq-item"><summary>Nothing happens when I double-click the app icon</summary><div class="faq-body">Khmer Reel Studio may already be running in the background or on another desktop space. Check your Dock or system tray, or open ' +
            studioLink("/", "the local Studio link") +
            " in your browser.</div></details>" +
            '<h2 id="error-details">Reading Friendly Error Cards</h2>' +
            "<p>When something needs attention, Khmer Reel Studio shows a short plain-language message with a direct button to fix it. If you want to report a bug, click <strong>Show details</strong> inside the error card to copy the technical details.</p>"
          );
        },
      },
      km: {
        title: "ដំណោះស្រាយបញ្ហា",
        lead: "វិធីដោះស្រាយងាយៗសម្រាប់បញ្ហាដែលជួបប្រទះញឹកញាប់។ រាល់ពេលមានកំហុសក្នុងកម្មវិធី សូមមើលកាតបង្ហាញកំហុសដែលមានប៊ូតុងជួសជុលភ្លាមៗ។",
        html: function () {
          return (
            '<h2 id="common-fixes">បញ្ហាទូទៅ និងវិធីដោះស្រាយ</h2>' +
            '<details class="faq-item" open><summary>ផលិតវីដេអូប្រាប់ថាខ្វះ FFmpeg</summary><div class="faq-body">ចូលទៅ <strong>ការកំណត់ និងដំឡើង</strong> នៅខាងក្រោមម៉ឺនុយចំហៀង ហើយចុច <strong>Install FFmpeg Automatically</strong>។ រង់ចាំប្រហែល ២០ វិនាទី រួចសាកល្បងផលិតវីដេអូម្តងទៀត។</div></details>' +
            '<details class="faq-item"><summary>សំឡេង ឬអត្ថបទ Gemini ប្រាប់ថាផុតកំណត់ការចូលគណនី</summary><div class="faq-body">ចូលទៅ <strong>ការកំណត់ និងដំឡើង → Gemini Sign-In</strong> រួចចុច <strong>Sign In to Gemini</strong> ម្តងទៀតដើម្បីភ្ជាប់គណនីឡើងវិញ។</div></details>' +
            '<details class="faq-item"><summary>ផុសទៅ Facebook ឬ YouTube មិនជោគជ័យ</summary><div class="faq-body">ចូលទៅ <strong>ការកំណត់ និងដំឡើង → បណ្តាញសង្គម</strong> ហើយចុច <strong>Test Connection</strong>។ បើ Token ផុតកំណត់ សូមភ្ជាប់ឆានែលឡើងវិញ រួចរក្សាទុក។</div></details>' +
            '<details class="faq-item"><summary>macOS បង្ហាញសារ "Apple could not verify Khmer Reel Studio is free of malware"</summary><div class="faq-body">ឯកសារ zip ដែលទាញតាម Browser មានសញ្ញា Quarantine របស់ macOS។ សូមដំឡើងដោយពាក្យបញ្ជា ១ បន្ទាត់ (<code>' + INSTALL_CMDS.mac + '</code>) ឬរត់ <code>xattr -cr "/Applications/Khmer Reel Studio.app" &amp;&amp; open "/Applications/Khmer Reel Studio.app"</code> (ឬចូល <strong>System Settings → Privacy &amp; Security → Open Anyway</strong>)។</div></details>' +
            '<details class="faq-item"><summary>រូបតំណាងលើ macOS Dock បង្ហាញពណ៌សពេលបិទកម្មវិធី</summary><div class="faq-body">macOS អាចរក្សាទុករូបតំណាងចាស់ក្នុង Cache។ សូមរត់ <code>' + INSTALL_CMDS.mac + '</code> ម្តង ដើម្បីដំឡើងឡើងវិញ និងធ្វើឱ្យរូបតំណាង Dock ថ្មី។</div></details>' +
            '<details class="faq-item"><summary>ចុចបើកកម្មវិធីតែមិនឃើញផ្ទាំងថ្មីលោតឡើង</summary><div class="faq-body">កម្មវិធីអាចកំពុងដំណើរការរួចហើយនៅផ្ទៃខាងក្រោយ។ សូមពិនិត្យ Dock ឬចុចបើក ' +
            studioLink("/", "តំណ Studio ក្នុងម៉ាស៊ីន") +
            " នៅក្នុងកម្មវិធីរុករក។</div></details>" +
            '<h2 id="error-details">ការមើលព័ត៌មានលម្អិតនៃកំហុស</h2>' +
            "<p>ពេលមានបញ្ហា កម្មវិធីនឹងបង្ហាញពាក្យពន្យល់ងាយយល់ជាមួយប៊ូតុងដោះស្រាយ។ បើអ្នកចង់រាយការណ៍បញ្ហា សូមចុច <strong>Show details</strong> ក្នុងកាតកំហុសដើម្បីចម្លងព័ត៌មានបច្ចេកទេស។</p>"
          );
        },
      },
    },
    {
      id: "releases",
      group: "help",
      en: {
        title: "Release Notes",
        lead: "See what changed in recent versions of Khmer Reel Studio.",
        html: function () {
          return (
            '<h2 id="v1-0-1">Latest release</h2>' +
            '<div class="release-card">' +
            '<div class="release-head"><span class="release-ver">v1.0.1 <span class="ui-chip ui-chip-green">Current</span></span><span class="release-date">Desktop &amp; UX Polish</span></div>' +
            "<ul>" +
            "<li><strong>Redesigned 3-Step Autopilot:</strong> Clear Hero ON/OFF switch, Step 1 (What to Create), Step 2 (When &amp; Where to Post), Step 3 (Summary &amp; Save), plus collapsible Advanced Options and Live Run Log.</li>" +
            "<li><strong>Instant Auto-Open Splash:</strong> Desktop app opens straight into Khmer Reel Studio automatically without needing to click a button.</li>" +
            "<li><strong>Quiet Background Keep-Alive:</strong> Fixed background Gemini session checks so macOS Privacy &amp; Security popups no longer interrupt your work.</li>" +
            "<li><strong>Fixed macOS Closed-State Dock Icon:</strong> Validated app bundle metadata and added <code>scripts/install-mac.sh</code> for clean icon refreshes.</li>" +
            "<li><strong>Cleaner Sidebar Navigation:</strong> Renamed Settings to <strong>Settings &amp; Setup</strong> and pinned it neatly to the bottom of the sidebar.</li>" +
            "<li><strong>Redesigned Bilingual Docs:</strong> New searchable, mobile-friendly documentation with Light/Dark mode and Khmer/English support.</li>" +
            "</ul></div>" +
            '<h2 id="v1-0-0">Previous releases</h2>' +
            '<div class="release-card">' +
            '<div class="release-head"><span class="release-ver">v1.0.0</span><span class="release-date">Initial Desktop Release</span></div>' +
            "<ul>" +
            "<li><strong>Native Desktop App:</strong> Packaged for macOS, Windows, and Linux with single-instance window focus and 1-click Auto-Start on Login.</li>" +
            "<li><strong>Bilingual Khmer &amp; English UI:</strong> Full Khmer-safe typography with instant language switching.</li>" +
            "<li><strong>4-Step Quick Setup Wizard:</strong> Automatic FFmpeg installer, 1-click Gemini sign-in, and channel Test Connection.</li>" +
            "<li><strong>4-Step Create Video Flow:</strong> Guided Idea → Voice → Style → Render &amp; Export workflow with Gemini TTS and free Khmer neural backup voices.</li>" +
            "<li><strong>1-Click Safe Updates:</strong> Automatic backup zips in <code>studio/backups/</code>, SHA-256 verification, and rollback protection.</li>" +
            "</ul></div>"
          );
        },
      },
      km: {
        title: "កំណត់ចំណាំកំណែថ្មី",
        lead: "ពិនិត្យមើលមុខងារថ្មីៗ និងការកែលម្អក្នុងកំណែចុងក្រោយនៃ Khmer Reel Studio។",
        html: function () {
          return (
            '<h2 id="v1-0-1">កំណែចុងក្រោយបំផុត</h2>' +
            '<div class="release-card">' +
            '<div class="release-head"><span class="release-ver">v1.0.1 <span class="ui-chip ui-chip-green">បច្ចុប្បន្ន</span></span><span class="release-date">កែលម្អ UX និងកម្មវិធី Desktop</span></div>' +
            "<ul>" +
            "<li><strong>ទំព័រ Autopilot ៣ ជំហានថ្មី៖</strong> មានប៊ូតុងបើក/បិទច្បាស់លាស់ ជំហានទាំង ៣ ងាយយល់ និងប្រអប់បើក/បិទសម្រាប់ការកំណត់កម្រិតខ្ពស់ និងកំណត់ត្រាផ្ទាល់។</li>" +
            "<li><strong>បើកចូល Studio ដោយស្វ័យប្រវត្តិ៖</strong> កម្មវិធីបើកចូលផ្ទាំងការងារភ្លាមៗដោយមិនចាំបាច់ចុចប៊ូតុងបន្ថែម។</li>" +
            "<li><strong>បញ្ឈប់ការរំខានពីផ្ទាំងសារ macOS៖</strong> កែលម្អការពិនិត្យគណនី Gemini នៅផ្ទៃខាងក្រោយឱ្យស្ងាត់ល្អ។</li>" +
            "<li><strong>ជួសជុលរូបតំណាង macOS Dock ពេលបិទកម្មវិធី៖</strong> កែសម្រួល Info.plist និងបន្ថែម <code>scripts/install-mac.sh</code>។</li>" +
            "<li><strong>រៀបចំម៉ឺនុយចំហៀងស្អាតជាងមុន៖</strong> ប្តូរឈ្មោះទៅ <strong>ការកំណត់ និងដំឡើង</strong> ហើយដាក់នៅខាងក្រោមរបារចំហៀង។</li>" +
            "<li><strong>ទំព័រឯកសារណែនាំថ្មីពីរភាសា៖</strong> មានប្រអប់ស្វែងរក របៀបភ្លឺ/ងងឹត និងគាំទ្រភាសាខ្មែរ និងអង់គ្លេសពេញលេញ។</li>" +
            "</ul></div>" +
            '<h2 id="v1-0-0">កំណែមុនៗ</h2>' +
            '<div class="release-card">' +
            '<div class="release-head"><span class="release-ver">v1.0.0</span><span class="release-date">កំណែ Desktop ដំបូង</span></div>' +
            "<ul>" +
            "<li><strong>កម្មវិធី Desktop ពេញលេញ៖</strong> គាំទ្រ macOS, Windows និង Linux ជាមួយការបើកស្វ័យប្រវត្តិពេលចូលម៉ាស៊ីន។</li>" +
            "<li><strong>ចំណុចប្រទាក់ពីរភាសា ខ្មែរ និងអង់គ្លេស៖</strong> ពុម្ពអក្សរខ្មែរស្អាត មិនកាត់ជើងអក្សរ។</li>" +
            "<li><strong>ផ្ទាំងរៀបចំរហ័ស ៤ ជំហាន៖</strong> ដំឡើង FFmpeg ដោយស្វ័យប្រវត្តិ ភ្ជាប់ Gemini ដោយចុចតែម្តង និងសាកល្បងការភ្ជាប់បណ្តាញសង្គម។</li>" +
            "<li><strong>បង្កើតវីដេអូ ៤ ជំហាន៖</strong> គំនិត → សំឡេង → រចនាប័ទ្ម → ផលិត និងនាំចេញ ដោយប្រើ Gemini TTS និងសំឡេងខ្មែរឥតគិតថ្លៃ។</li>" +
            "<li><strong>អាប់ដេតសុវត្ថិភាពដោយចុចតែម្តង៖</strong> បម្រុងទុកស្វ័យប្រវត្តិក្នុង <code>studio/backups/</code> ផ្ទៀងផ្ទាត់ SHA-256 និងត្រឡប់ក្រោយពេលមានបញ្ហា។</li>" +
            "</ul></div>"
          );
        },
      },
    },
  ];

  var GROUP_ORDER = ["start", "workflow", "help"];

  var state = {
    lang: localStorage.getItem("krs-docs-lang") === "km" ? "km" : "en",
    theme: document.documentElement.getAttribute("data-theme") || "light",
    sectionId: "overview",
    os: detectDefaultOS(),
  };

  var tocObserver = null;

  function $(id) {
    return document.getElementById(id);
  }

  function findSection(id) {
    for (var i = 0; i < SECTIONS.length; i++) {
      if (SECTIONS[i].id === id) return SECTIONS[i];
    }
    return SECTIONS[0];
  }

  function stripHtml(html) {
    var div = document.createElement("div");
    div.innerHTML = html;
    return (div.textContent || div.innerText || "").replace(/\s+/g, " ").trim();
  }

  function applyTheme(theme) {
    state.theme = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", state.theme);
    localStorage.setItem("krs-docs-theme", state.theme);
    var icon = $("theme-icon");
    if (icon) icon.textContent = state.theme === "dark" ? "☀" : "☾";
  }

  function applyLang(lang) {
    state.lang = lang === "km" ? "km" : "en";
    localStorage.setItem("krs-docs-lang", state.lang);
    document.documentElement.setAttribute("data-lang", state.lang);
    document.documentElement.setAttribute("lang", state.lang);
    document.body.setAttribute("data-lang", state.lang);

    var t = UI[state.lang];
    document.title = t.pageTitle;
    $("skip-link").textContent = t.skip;
    $("brand-badge").textContent = t.badge;
    $("search-trigger-label").textContent = t.searchPlaceholder;
    $("search-input").placeholder = t.searchModalPlaceholder;
    if ($("download-nav-btn")) $("download-nav-btn").textContent = t.downloadNav;
    $("open-studio-btn").textContent = t.openStudio;
    $("open-studio-btn").href = STUDIO_ORIGIN + "/";
    $("toc-title").textContent = t.onThisPage;
    $("mobile-toc-label").textContent = t.onThisPage;
    $("lang-toggle").textContent = t.langToggle;

    renderSidebar();
    renderSection(state.sectionId, false);
  }

  function renderSidebar() {
    var nav = $("sidebar-nav");
    var t = UI[state.lang];
    var html = "";
    for (var g = 0; g < GROUP_ORDER.length; g++) {
      var groupKey = GROUP_ORDER[g];
      html += '<div class="nav-group">';
      html += '<div class="nav-group-title">' + t.groups[groupKey] + "</div>";
      html += '<ul class="nav-list">';
      for (var i = 0; i < SECTIONS.length; i++) {
        var sec = SECTIONS[i];
        if (sec.group !== groupKey) continue;
        var current = sec.id === state.sectionId ? ' aria-current="page"' : "";
        html +=
          '<li><button type="button" class="nav-item" data-nav="' +
          sec.id +
          '"' +
          current +
          ">" +
          sec[state.lang].title +
          "</button></li>";
      }
      html += "</ul></div>";
    }
    nav.innerHTML = html;
  }

  function buildToc() {
    var content = $("doc-content");
    var headings = content.querySelectorAll("h2[id]");
    var tocList = $("toc-list");
    var mobileTocList = $("mobile-toc-list");
    var mobileToc = $("mobile-toc");

    if (tocObserver) {
      tocObserver.disconnect();
      tocObserver = null;
    }

    if (!headings.length) {
      tocList.innerHTML = "";
      mobileTocList.innerHTML = "";
      mobileToc.style.display = "none";
      return;
    }

    mobileToc.style.display = "";
    var desktopHtml = "";
    var mobileHtml = "";
    for (var i = 0; i < headings.length; i++) {
      var h = headings[i];
      var cls = i === 0 ? "toc-link active" : "toc-link";
      desktopHtml +=
        '<li><a class="' +
        cls +
        '" href="#' +
        h.id +
        '" data-toc="' +
        h.id +
        '">' +
        h.textContent +
        "</a></li>";
      mobileHtml +=
        '<li><a href="#' + h.id + '" data-toc-mobile="' + h.id + '">' + h.textContent + "</a></li>";
    }
    tocList.innerHTML = desktopHtml;
    mobileTocList.innerHTML = mobileHtml;

    if ("IntersectionObserver" in window) {
      tocObserver = new IntersectionObserver(
        function (entries) {
          for (var j = 0; j < entries.length; j++) {
            if (entries[j].isIntersecting) {
              var activeId = entries[j].target.id;
              var links = tocList.querySelectorAll(".toc-link");
              for (var k = 0; k < links.length; k++) {
                links[k].classList.toggle("active", links[k].getAttribute("data-toc") === activeId);
              }
            }
          }
        },
        { rootMargin: "-72px 0px -65% 0px", threshold: 0.1 }
      );
      for (var m = 0; m < headings.length; m++) {
        tocObserver.observe(headings[m]);
      }
    }
  }

  function renderPager() {
    var pager = $("pager");
    var t = UI[state.lang];
    var idx = -1;
    for (var i = 0; i < SECTIONS.length; i++) {
      if (SECTIONS[i].id === state.sectionId) {
        idx = i;
        break;
      }
    }
    var prev = idx > 0 ? SECTIONS[idx - 1] : null;
    var next = idx >= 0 && idx < SECTIONS.length - 1 ? SECTIONS[idx + 1] : null;
    var html = "";

    if (prev) {
      html +=
        '<button type="button" class="pager-btn" data-nav="' +
        prev.id +
        '"><span class="pager-label">&larr; ' +
        t.previous +
        '</span><span class="pager-title">' +
        prev[state.lang].title +
        "</span></button>";
    } else {
      html += "<div></div>";
    }

    if (next) {
      html +=
        '<button type="button" class="pager-btn next" data-nav="' +
        next.id +
        '"><span class="pager-label">' +
        t.next +
        ' &rarr;</span><span class="pager-title">' +
        next[state.lang].title +
        "</span></button>";
    } else {
      html += "<div></div>";
    }

    pager.innerHTML = html;
  }

  function applyOsTab(os) {
    state.os = os;
    var tabs = document.querySelectorAll(".os-tab");
    var panels = document.querySelectorAll(".os-panel");
    for (var i = 0; i < tabs.length; i++) {
      var active = tabs[i].getAttribute("data-os") === os;
      tabs[i].classList.toggle("active", active);
      tabs[i].setAttribute("aria-selected", active ? "true" : "false");
    }
    for (var j = 0; j < panels.length; j++) {
      panels[j].classList.toggle("active", panels[j].getAttribute("data-os-panel") === os);
    }
  }

  function renderSection(id, updateHash) {
    var sec = findSection(id);
    state.sectionId = sec.id;
    var t = UI[state.lang];
    var data = sec[state.lang];

    var html =
      '<div class="breadcrumb">' +
      t.groups[sec.group] +
      "</div>" +
      "<h1>" +
      data.title +
      "</h1>" +
      '<p class="lead">' +
      data.lead +
      "</p>" +
      data.html();

    $("doc-content").innerHTML = html;

    var navBtns = document.querySelectorAll(".nav-item[data-nav]");
    for (var i = 0; i < navBtns.length; i++) {
      if (navBtns[i].getAttribute("data-nav") === sec.id) {
        navBtns[i].setAttribute("aria-current", "page");
      } else {
        navBtns[i].removeAttribute("aria-current");
      }
    }

    if (document.querySelector(".os-tab")) {
      applyOsTab(state.os);
    }

    buildToc();
    renderPager();

    if (updateHash) {
      if (window.location.hash !== "#" + sec.id) {
        window.history.pushState(null, "", "#" + sec.id);
      }
      window.scrollTo({ top: 0, behavior: "auto" });
    }
  }

  function closeDrawer() {
    $("sidebar").classList.remove("open");
    $("drawer-backdrop").classList.remove("open");
    $("menu-btn").setAttribute("aria-expanded", "false");
  }

  function openDrawer() {
    $("sidebar").classList.add("open");
    $("drawer-backdrop").classList.add("open");
    $("menu-btn").setAttribute("aria-expanded", "true");
  }

  function renderSearchResults(query) {
    var box = $("search-results");
    var t = UI[state.lang];
    var q = (query || "").trim().toLowerCase();

    if (!q) {
      box.innerHTML = '<div class="search-empty">' + t.searchHint + "</div>";
      return;
    }

    var hits = [];
    for (var i = 0; i < SECTIONS.length; i++) {
      var sec = SECTIONS[i];
      var data = sec[state.lang];
      var plain = stripHtml(data.html());
      var haystack = (data.title + " " + data.lead + " " + plain).toLowerCase();
      var idx = haystack.indexOf(q);
      if (idx !== -1) {
        var snippet = data.lead;
        var plainIdx = plain.toLowerCase().indexOf(q);
        if (plainIdx !== -1) {
          var start = Math.max(0, plainIdx - 42);
          var end = Math.min(plain.length, plainIdx + 96);
          snippet =
            (start > 0 ? "..." : "") + plain.slice(start, end) + (end < plain.length ? "..." : "");
        }
        hits.push({
          id: sec.id,
          cat: t.groups[sec.group],
          title: data.title,
          snippet: snippet,
        });
      }
    }

    if (!hits.length) {
      box.innerHTML = '<div class="search-empty">' + t.searchEmpty + "</div>";
      return;
    }

    var html = "";
    for (var j = 0; j < hits.length; j++) {
      html +=
        '<button type="button" class="search-hit" data-search-nav="' +
        hits[j].id +
        '"><div class="search-hit-cat">' +
        hits[j].cat +
        '</div><div class="search-hit-title">' +
        hits[j].title +
        '</div><div class="search-hit-snippet">' +
        hits[j].snippet +
        "</div></button>";
    }
    box.innerHTML = html;
  }

  function openSearch() {
    var modal = $("search-modal");
    modal.classList.add("open");
    var input = $("search-input");
    input.value = "";
    renderSearchResults("");
    setTimeout(function () {
      input.focus();
    }, 10);
  }

  function closeSearch() {
    $("search-modal").classList.remove("open");
  }

  function syncFromHash() {
    var raw = (window.location.hash || "").replace(/^#/, "");
    if (!raw) {
      renderSection("overview", false);
      return;
    }
    for (var i = 0; i < SECTIONS.length; i++) {
      if (SECTIONS[i].id === raw) {
        renderSection(raw, false);
        window.scrollTo({ top: 0, behavior: "auto" });
        return;
      }
    }
    var targetEl = document.getElementById(raw);
    if (targetEl) {
      targetEl.scrollIntoView({ behavior: "smooth" });
    }
  }

  function bindEvents() {
    document.addEventListener("click", function (e) {
      var navBtn = e.target.closest("[data-nav]");
      if (navBtn) {
        var targetId = navBtn.getAttribute("data-nav");
        renderSection(targetId, true);
        closeDrawer();
        return;
      }

      var searchHit = e.target.closest("[data-search-nav]");
      if (searchHit) {
        var hitId = searchHit.getAttribute("data-search-nav");
        closeSearch();
        renderSection(hitId, true);
        return;
      }

      var osTab = e.target.closest(".os-tab");
      if (osTab) {
        applyOsTab(osTab.getAttribute("data-os"));
        return;
      }

      var copyBtn = e.target.closest(".copy-btn");
      if (copyBtn) {
        var text = copyBtn.getAttribute("data-copy") || "";
        var t = UI[state.lang];
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text);
        }
        copyBtn.textContent = t.copied;
        setTimeout(function () {
          copyBtn.textContent = t.copy;
        }, 1600);
        return;
      }

      var mobileTocLink = e.target.closest("[data-toc-mobile]");
      if (mobileTocLink) {
        $("mobile-toc").removeAttribute("open");
      }
    });

    $("brand-link").addEventListener("click", function (e) {
      e.preventDefault();
      renderSection("overview", true);
      closeDrawer();
    });

    $("menu-btn").addEventListener("click", function () {
      if ($("sidebar").classList.contains("open")) {
        closeDrawer();
      } else {
        openDrawer();
      }
    });

    $("drawer-backdrop").addEventListener("click", closeDrawer);

    $("theme-toggle").addEventListener("click", function () {
      applyTheme(state.theme === "dark" ? "light" : "dark");
    });

    $("lang-toggle").addEventListener("click", function () {
      applyLang(state.lang === "km" ? "en" : "km");
    });

    $("search-open-btn").addEventListener("click", openSearch);

    $("search-modal").addEventListener("click", function (e) {
      if (e.target === $("search-modal")) {
        closeSearch();
      }
    });

    $("search-input").addEventListener("input", function (e) {
      renderSearchResults(e.target.value);
    });

    document.addEventListener("keydown", function (e) {
      var tag = (e.target && e.target.tagName) || "";
      var typing = tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT";

      if (e.key === "Escape") {
        closeSearch();
        closeDrawer();
        return;
      }

      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        openSearch();
        return;
      }

      if (e.key === "/" && !typing) {
        e.preventDefault();
        openSearch();
      }
    });

    window.addEventListener("hashchange", syncFromHash);
  }

  applyTheme(state.theme);
  bindEvents();

  var initialHash = (window.location.hash || "").replace(/^#/, "");
  if (initialHash) {
    for (var i = 0; i < SECTIONS.length; i++) {
      if (SECTIONS[i].id === initialHash) {
        state.sectionId = initialHash;
        break;
      }
    }
  }
  applyLang(state.lang);
})();
