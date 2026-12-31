# UI Select Box Rule — Always Use SweetAlert2 (`studioSwal`)

Whenever creating any new select box, option picker, or dropdown selector in `frontend/src/`, do **not** use a native HTML `<select>` element.

## Required Pattern

1. Use `openSelectPickerSwal` from `frontend/src/shared/utils/swal.ts` (or a domain-specific `studioSwal` modal following `NewsStylePickerSwal.ts`).
2. Render a clean trigger button in the form showing the currently selected option label (and optional badge/code + `ChevronDown` icon), matching `.studio-card` minimal styling (`2–4px` radius, soft neutral border, `khmer-safe` class).
3. Clicking the trigger button opens `openSelectPickerSwal` with:
   - Bilingual `title` and `subtitle` (`km` + `en` via `translations.ts`)
   - Clear option cards (`value`, `label`, optional `code`, `badge`, `description`)
   - Active selection highlight (`currentValue`) and one-click selection that closes the modal cleanly
4. Never inject unescaped dynamic text into SweetAlert2 HTML — always escape strings or use `openSelectPickerSwal` directly.
