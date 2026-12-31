import type { UILang } from "../../shared/i18n/translations";
import { studioSwal } from "../../shared/utils/swal";

export type NewsVideoStyleId =
  | "AUTO"
  | "N1"
  | "N2"
  | "N3"
  | "N4"
  | "N5"
  | "N6";

export interface NewsVideoStyleOption {
  id: NewsVideoStyleId;
  code: string;
  labelEn: string;
  labelKm: string;
  descEn: string;
  descKm: string;
  badgeEn: string;
  badgeKm: string;
  blenderMode: "primary" | "hybrid";
}

export const NEWS_VIDEO_STYLE_OPTIONS: ReadonlyArray<NewsVideoStyleOption> = [
  {
    id: "AUTO",
    code: "Auto",
    labelEn: "Auto · Pick Best Style",
    labelKm: "ស្វ័យប្រវត្តិ · រើស Style សមនឹងព័ត៌មាន",
    descEn:
      "Picks N1–N6 automatically based on each news topic (Tech, Economy, Map, Breaking).",
    descKm:
      "រើសរចនាប័ទ្ម N1–N6 ដោយស្វ័យប្រវត្តិ តាមប្រភេទព័ត៌មាន (បច្ចេកវិទ្យា សេដ្ឋកិច្ច ផែនទី ទាន់ហេតុការណ៍)។",
    badgeEn: "Recommended",
    badgeKm: "ណែនាំ",
    blenderMode: "hybrid",
  },
  {
    id: "N1",
    code: "N1",
    labelEn: "N1 · 3D News Desk",
    labelKm: "N1 · ស្ទូឌីយោព័ត៌មាន 3D",
    descEn: "Studio anchor desk with clean lower-third banner.",
    descKm: "តុព័ត៌មាន 3D មានរបារចំណងជើងស្អាតសម្រាប់ព័ត៌មានប្រចាំថ្ងៃ។",
    badgeEn: "Daily News",
    badgeKm: "ប្រចាំថ្ងៃ",
    blenderMode: "primary",
  },
  {
    id: "N2",
    code: "N2",
    labelEn: "N2 · Breaking Flash",
    labelKm: "N2 · ព័ត៌មានទាន់ហេតុការណ៍",
    descEn: "Bold breaking banner and fast headline cards.",
    descKm: "បដាព័ត៌មានទាន់ហេតុការណ៍ច្បាស់លេចធ្លោ សម្រាប់ព័ត៌មានក្ដៅៗ។",
    badgeEn: "Breaking",
    badgeKm: "ក្ដៅៗ",
    blenderMode: "hybrid",
  },
  {
    id: "N3",
    code: "N3",
    labelEn: "N3 · Tech & AI Digest",
    labelKm: "N3 · ព័ត៌មានបច្ចេកវិទ្យា & AI",
    descEn: "Dark UI cards and spec badges for AI and software news.",
    descKm: "កាត UI ងងឹតស្អាត សម្រាប់ព័ត៌មាន AI និងបច្ចេកវិទ្យា។",
    badgeEn: "Tech & AI",
    badgeKm: "បច្ចេកវិទ្យា",
    blenderMode: "hybrid",
  },
  {
    id: "N4",
    code: "N4",
    labelEn: "N4 · Article Highlighter",
    labelKm: "N4 · ហាយឡាយអត្ថបទកាសែត",
    descEn: "Article cutout with marker highlight sweep for reports.",
    descKm: "កាត់អត្ថបទកាសែត និងគូសហាយឡាយចំណុចសំខាន់ៗ។",
    badgeEn: "Report",
    badgeKm: "អត្ថបទ",
    blenderMode: "hybrid",
  },
  {
    id: "N5",
    code: "N5",
    labelEn: "N5 · Geo-Map / ASEAN",
    labelKm: "N5 · ផែនទី កម្ពុជា-អាស៊ាន",
    descEn: "Animated map zoom and location pins for regional news.",
    descKm: "ផែនទីពង្រីក និងចំណុចទីតាំង សម្រាប់ព័ត៌មានក្នុងតំបន់ និងពិភពលោក។",
    badgeEn: "Map & Region",
    badgeKm: "ផែនទី",
    blenderMode: "primary",
  },
  {
    id: "N6",
    code: "N6",
    labelEn: "N6 · Economy & Market",
    labelKm: "N6 · សេដ្ឋកិច្ច & ទីផ្សារ",
    descEn: "Charts and price cards for gold, KHR/USD, and business.",
    descKm: "ក្រាហ្វ និងកាតតម្លៃ សម្រាប់ព័ត៌មានមាស ដុល្លារ និងសេដ្ឋកិច្ច។",
    badgeEn: "Market",
    badgeKm: "សេដ្ឋកិច្ច",
    blenderMode: "hybrid",
  },
];

function isValidStyleId(value: string): value is NewsVideoStyleId {
  return (
    value === "AUTO" ||
    value === "N1" ||
    value === "N2" ||
    value === "N3" ||
    value === "N4" ||
    value === "N5" ||
    value === "N6"
  );
}

export function getNewsVideoStyleOption(id?: string): NewsVideoStyleOption {
  const normalized = (id ?? "").trim().toUpperCase();
  for (const option of NEWS_VIDEO_STYLE_OPTIONS) {
    if (option.id === normalized) {
      return option;
    }
  }
  return NEWS_VIDEO_STYLE_OPTIONS[0];
}

export function formatNewsStyleBadge(id?: string): string {
  const option = getNewsVideoStyleOption(id);
  return option.code;
}

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function buildStyleCardsHtml(activeId: NewsVideoStyleId, lang: UILang): string {
  const cards: string[] = [];
  for (const option of NEWS_VIDEO_STYLE_OPTIONS) {
    const isSelected = option.id === activeId;
    const isAuto = option.id === "AUTO";
    const label = lang === "km" ? option.labelKm : option.labelEn;
    const desc = lang === "km" ? option.descKm : option.descEn;
    const badge = lang === "km" ? option.badgeKm : option.badgeEn;

    let borderStyle = "border:1px solid #D8DDEF;background:#FFFFFF;";
    if (isSelected) {
      borderStyle = "border:2px solid #4F46E5;background:#EEF2FF;";
    }

    let codeStyle =
      "background:#F1F5F9;color:#334155;border:1px solid #CBD5E1;";
    if (isSelected || isAuto) {
      codeStyle =
        "background:#4F46E5;color:#FFFFFF;border:1px solid #4F46E5;";
    }

    let badgeStyle =
      "background:#F6F7FC;color:#526071;border:1px solid #D8DDEF;";
    if (isAuto) {
      badgeStyle =
        "background:#ECFDF5;color:#047857;border:1px solid #A7F3D0;";
    }

    const activeLabel = lang === "km" ? "កំពុងប្រើ" : "Active";
    let activePill = "";
    if (isSelected) {
      activePill = `<span style="padding:1px 6px;border-radius:2px;font-size:10px;font-weight:600;background:#4F46E5;color:#FFFFFF;">${escapeHtml(activeLabel)}</span>`;
    }

    const blenderLabel =
      option.blenderMode === "primary" ? "Blender 3D" : "Blender + UI";
    let blenderPillStyle =
      "background:#F0F9FF;color:#075985;border:1px solid #BAE6FD;";
    if (option.blenderMode === "primary") {
      blenderPillStyle =
        "background:#FFFBEB;color:#92400E;border:1px solid #FDE68A;";
    }

    cards.push(
      `<button type="button" data-news-style="${escapeHtml(option.id)}" class="khmer-safe" style="width:100%;text-align:left;padding:10px 12px;border-radius:3px;cursor:pointer;display:flex;align-items:flex-start;gap:10px;transition:background-color 120ms ease;${borderStyle}">` +
        `<span style="min-width:44px;height:24px;padding:0 6px;border-radius:2px;display:inline-flex;align-items:center;justify-content:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:11px;font-weight:700;flex-shrink:0;margin-top:1px;${codeStyle}">${escapeHtml(option.code)}</span>` +
        `<span style="flex:1;min-width:0;display:block;">` +
        `<span style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;">` +
        `<span style="font-size:13px;font-weight:600;color:#14171F;line-height:1.4;">${escapeHtml(label)}</span>` +
        `<span style="display:inline-flex;align-items:center;gap:4px;">` +
        `<span style="padding:1px 6px;border-radius:2px;font-size:10px;font-weight:600;${blenderPillStyle}">${escapeHtml(blenderLabel)}</span>` +
        `<span style="padding:1px 6px;border-radius:2px;font-size:10px;font-weight:600;${badgeStyle}">${escapeHtml(badge)}</span>` +
        activePill +
        `</span>` +
        `</span>` +
        `<span style="display:block;margin-top:3px;font-size:12px;color:#526071;line-height:1.45;">${escapeHtml(desc)}</span>` +
        `</span>` +
        `</button>`,
    );
  }
  return `<div style="display:flex;flex-direction:column;gap:8px;text-align:left;max-height:62vh;overflow-y:auto;padding:2px 2px 4px 2px;">${cards.join("")}</div>`;
}

export async function openNewsStylePickerSwal(
  currentId: string,
  lang: UILang,
): Promise<NewsVideoStyleId | null> {
  const activeOption = getNewsVideoStyleOption(currentId);
  let chosenStyle: NewsVideoStyleId | null = null;

  const titleText =
    lang === "km" ? "ជ្រើសរើសរចនាប័ទ្មវីដេអូព័ត៌មាន" : "Choose News Video Style";
  const subtitleText =
    lang === "km"
      ? "រើស Auto ដើម្បីឱ្យកម្មវិធីរើស Style សមនឹងព័ត៌មានដោយស្វ័យប្រវត្តិ ឬរើស N1–N6 ដោយផ្ទាល់។"
      : "Pick Auto to choose the best style for each news topic, or pick N1–N6 manually.";
  const cancelText = lang === "km" ? "បិទ" : "Close";

  await studioSwal.fire({
    title: titleText,
    width: "560px",
    html:
      `<p class="khmer-safe" style="margin:0 0 10px 0;font-size:12px;color:#526071;text-align:left;line-height:1.5;">${escapeHtml(subtitleText)}</p>` +
      buildStyleCardsHtml(activeOption.id, lang),
    showConfirmButton: false,
    showCancelButton: true,
    cancelButtonText: cancelText,
    didOpen: (popup) => {
      const buttons = popup.querySelectorAll<HTMLButtonElement>(
        "[data-news-style]",
      );
      buttons.forEach((btn) => {
        btn.addEventListener("click", () => {
          const val = btn.getAttribute("data-news-style") ?? "";
          if (isValidStyleId(val)) {
            chosenStyle = val;
            studioSwal.close();
          }
        });
      });
    },
  });

  return chosenStyle;
}
