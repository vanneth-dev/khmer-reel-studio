import Swal from "sweetalert2";

export const studioSwal = Swal.mixin({
  buttonsStyling: false,
  customClass: {
    popup: "studio-swal-popup khmer-safe",
    title: "studio-swal-title khmer-safe",
    htmlContainer: "studio-swal-html khmer-safe",
    actions: "studio-swal-actions",
    confirmButton: "studio-swal-btn studio-swal-btn-primary khmer-safe",
    cancelButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
  },
});

export interface ConfirmDangerOptions {
  title: string;
  text: string;
  confirmText?: string;
  cancelText?: string;
}

export async function confirmDangerAction(
  opts: ConfirmDangerOptions,
): Promise<boolean> {
  const result = await studioSwal.fire({
    icon: "warning",
    title: opts.title,
    text: opts.text,
    showCancelButton: true,
    confirmButtonText: opts.confirmText ?? "Delete",
    cancelButtonText: opts.cancelText ?? "Cancel",
    reverseButtons: true,
    focusCancel: true,
    customClass: {
      popup: "studio-swal-popup khmer-safe",
      title: "studio-swal-title khmer-safe",
      htmlContainer: "studio-swal-html khmer-safe",
      actions: "studio-swal-actions",
      confirmButton: "studio-swal-btn studio-swal-btn-danger khmer-safe",
      cancelButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
    },
  });
  return result.isConfirmed;
}

export async function showErrorAlert(title: string, text: string): Promise<void> {
  await studioSwal.fire({
    icon: "error",
    title,
    text,
    confirmButtonText: "OK",
  });
}

export async function showSuccessToast(title: string): Promise<void> {
  await studioSwal.fire({
    toast: true,
    position: "top-end",
    icon: "success",
    title,
    showConfirmButton: false,
    timer: 2600,
    timerProgressBar: true,
    customClass: {
      popup: "studio-swal-toast studio-swal-toast-success khmer-safe",
      title: "khmer-safe",
    },
  });
}

export interface SelectPickerOption {
  value: string;
  label: string;
  description?: string;
  code?: string;
  badge?: string;
  disabled?: boolean;
}

export interface SelectPickerSwalOptions {
  title: string;
  subtitle?: string;
  currentValue: string;
  options: ReadonlyArray<SelectPickerOption>;
  lang?: "en" | "km";
  width?: string;
  closeLabel?: string;
  activeLabel?: string;
}

function escapeSwalHtml(raw: string): string {
  return raw
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export async function openSelectPickerSwal(
  opts: SelectPickerSwalOptions,
): Promise<string | null> {
  let chosen: string | null = null;
  const isKm = opts.lang === "km";
  const closeText = opts.closeLabel ?? (isKm ? "បិទ" : "Close");
  const activeText = opts.activeLabel ?? (isKm ? "កំពុងប្រើ" : "Active");

  const cards = opts.options.map((opt, idx) => {
    const isSelected = opt.value === opts.currentValue;
    const isDisabled = Boolean(opt.disabled);

    let borderStyle = "border:1px solid #D8DDEF;background:#FFFFFF;";
    if (isSelected) {
      borderStyle = "border:2px solid #4F46E5;background:#EEF2FF;";
    }
    if (isDisabled) {
      borderStyle =
        "border:1px solid #E2E8F0;background:#F8FAFC;opacity:0.6;cursor:not-allowed;";
    }

    let codeHtml = "";
    if (opt.code) {
      let codeStyle =
        "background:#F1F5F9;color:#334155;border:1px solid #CBD5E1;";
      if (isSelected) {
        codeStyle =
          "background:#4F46E5;color:#FFFFFF;border:1px solid #4F46E5;";
      }
      codeHtml = `<span style="min-width:44px;height:24px;padding:0 6px;border-radius:2px;display:inline-flex;align-items:center;justify-content:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:11px;font-weight:700;flex-shrink:0;margin-top:1px;${codeStyle}">${escapeSwalHtml(opt.code)}</span>`;
    }

    let badgeHtml = "";
    if (opt.badge) {
      badgeHtml = `<span style="padding:1px 6px;border-radius:2px;font-size:10px;font-weight:600;background:#F6F7FC;color:#526071;border:1px solid #D8DDEF;">${escapeSwalHtml(opt.badge)}</span>`;
    }

    let activePill = "";
    if (isSelected) {
      activePill = `<span style="padding:1px 6px;border-radius:2px;font-size:10px;font-weight:600;background:#4F46E5;color:#FFFFFF;">${escapeSwalHtml(activeText)}</span>`;
    }

    let descHtml = "";
    if (opt.description) {
      descHtml = `<span style="display:block;margin-top:3px;font-size:12px;color:#526071;line-height:1.45;">${escapeSwalHtml(opt.description)}</span>`;
    }

    const disabledAttr = isDisabled ? "disabled" : "";
    const cursorStyle = isDisabled ? "cursor:not-allowed;" : "cursor:pointer;";

    return (
      `<button type="button" data-swal-picker-idx="${idx}" ${disabledAttr} class="khmer-safe" style="width:100%;text-align:left;padding:10px 12px;border-radius:3px;display:flex;align-items:flex-start;gap:10px;transition:background-color 120ms ease;${cursorStyle}${borderStyle}">` +
      codeHtml +
      `<span style="flex:1;min-width:0;display:block;">` +
      `<span style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;">` +
      `<span style="font-size:13px;font-weight:600;color:#14171F;line-height:1.4;">${escapeSwalHtml(opt.label)}</span>` +
      `<span style="display:inline-flex;align-items:center;gap:4px;">${badgeHtml}${activePill}</span>` +
      `</span>` +
      descHtml +
      `</span>` +
      `</button>`
    );
  });

  let subtitleHtml = "";
  if (opts.subtitle) {
    subtitleHtml = `<p class="khmer-safe" style="margin:0 0 10px 0;font-size:12px;color:#526071;text-align:left;line-height:1.5;">${escapeSwalHtml(opts.subtitle)}</p>`;
  }

  await studioSwal.fire({
    title: opts.title,
    width: opts.width ?? "520px",
    html:
      subtitleHtml +
      `<div style="display:flex;flex-direction:column;gap:8px;text-align:left;max-height:60vh;overflow-y:auto;padding:2px 2px 4px 2px;">${cards.join("")}</div>`,
    showConfirmButton: false,
    showCancelButton: true,
    cancelButtonText: closeText,
    didOpen: (popup) => {
      const buttons = popup.querySelectorAll<HTMLButtonElement>(
        "[data-swal-picker-idx]",
      );
      buttons.forEach((btn) => {
        btn.addEventListener("click", () => {
          const rawIdx = btn.getAttribute("data-swal-picker-idx");
          if (rawIdx === null) return;
          const idx = Number(rawIdx);
          const item = opts.options[idx];
          if (!item || item.disabled) return;
          chosen = item.value;
          studioSwal.close();
        });
      });
    },
  });

  return chosen;
}
