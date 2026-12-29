#!/usr/bin/env python3
"""TranslateKH (MPTC) REST API helper for Khmer Reel Studio & khmer-video.

Supports:
  - Single or multiple text strings:
      python3 translate_kh.py --text "Good morning!" "Welcome to Cambodia."
  - Plain text / Markdown script files (preserves blank lines & structure):
      python3 translate_kh.py --file assets/research_en.txt --out assets/research_kh.txt
  - SRT subtitle files (preserves cue numbers & timestamps):
      python3 translate_kh.py --srt captions_en.srt --out captions_kh.srt
  - Reverse direction (Khmer -> English):
      python3 translate_kh.py --src kh --tgt eng --text "សួស្តី"

Credentials:
  Set TRANSLATEKH_USER and TRANSLATEKH_PASS in your environment or repo .env file.
  Optional: TRANSLATEKH_API_URL (default: https://translatekh.mptc.gov.kh/api).
  Request API access from MPTC TranslateKH via Telegram @translatekh_mptc.
"""

from __future__ import annotations

import argparse
import base64
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path
from typing import Iterable, List, Tuple

DEFAULT_API_URL = "https://translatekh.mptc.gov.kh/api"
SRT_TIMECODE_RE = re.compile(
    r"^\d{2}:\d{2}:\d{2}[,\.]\d{3}\s*-->\s*\d{2}:\d{2}:\d{2}[,\.]\d{3}"
)


def load_dotenv_fallback() -> None:
    """Populate missing env vars from the nearest .env file without external deps."""
    if os.environ.get("TRANSLATEKH_USER") and os.environ.get("TRANSLATEKH_PASS"):
        return

    search_roots = [Path.cwd(), Path(__file__).resolve().parent]
    checked = set()
    for root in search_roots:
        for parent in [root, *root.parents]:
            env_file = parent / ".env"
            if env_file in checked:
                continue
            checked.add(env_file)
            if not env_file.is_file():
                continue
            try:
                for raw_line in env_file.read_text(encoding="utf-8").splitlines():
                    line = raw_line.strip()
                    if not line or line.startswith("#") or "=" not in line:
                        continue
                    key, val = line.split("=", 1)
                    key = key.strip()
                    val = val.strip().strip('"').strip("'")
                    if key in ("TRANSLATEKH_USER", "TRANSLATEKH_PASS", "TRANSLATEKH_API_URL"):
                        os.environ.setdefault(key, val)
            except OSError:
                continue
            if os.environ.get("TRANSLATEKH_USER") and os.environ.get("TRANSLATEKH_PASS"):
                return


def chunked(items: List[str], size: int) -> Iterable[List[str]]:
    for i in range(0, len(items), size):
        yield items[i : i + size]


def call_translate_api(
    texts: List[str],
    src_lang: str,
    tgt_lang: str,
    api_url: str,
    username: str,
    password: str,
    timeout: int = 30,
    retries: int = 2,
) -> List[str]:
    if not texts:
        return []

    token = base64.b64encode(f"{username}:{password}".encode("utf-8")).decode("ascii")
    payload = json.dumps(
        {
            "input_text": texts,
            "src_lang": src_lang,
            "tgt_lang": tgt_lang,
        },
        ensure_ascii=False,
    ).encode("utf-8")

    req = urllib.request.Request(
        api_url,
        data=payload,
        method="POST",
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Basic {token}",
            "User-Agent": "KhmerReelStudio/1.0",
        },
    )

    last_err: Exception | None = None
    for attempt in range(retries + 1):
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                raw = resp.read().decode("utf-8")
                data = json.loads(raw)
                translated = data.get("translate_text")
                if not isinstance(translated, list) or len(translated) != len(texts):
                    raise RuntimeError(f"Unexpected TranslateKH response shape: {raw[:300]}")
                return [str(x) for x in translated]
        except urllib.error.HTTPError as e:
            body = e.read().decode("utf-8", errors="replace")[:300]
            if e.code == 401:
                raise SystemExit(
                    "TranslateKH authentication failed (401). Check TRANSLATEKH_USER / "
                    "TRANSLATEKH_PASS in .env (request credentials via Telegram @translatekh_mptc)."
                ) from e
            last_err = RuntimeError(f"TranslateKH HTTP {e.code}: {body}")
            if e.code in (429, 500, 502, 503, 504) and attempt < retries:
                time.sleep(1.5 * (attempt + 1))
                continue
            raise last_err from e
        except (urllib.error.URLError, TimeoutError) as e:
            last_err = e
            if attempt < retries:
                time.sleep(1.5 * (attempt + 1))
                continue
            raise RuntimeError(f"TranslateKH network error: {e}") from e

    raise RuntimeError(f"TranslateKH request failed: {last_err}")


def translate_batch(
    texts: List[str],
    src_lang: str,
    tgt_lang: str,
    api_url: str,
    username: str,
    password: str,
    batch_size: int,
) -> List[str]:
    out: List[str] = []
    for batch in chunked(texts, max(1, batch_size)):
        out.extend(call_translate_api(batch, src_lang, tgt_lang, api_url, username, password))
    return out


def parse_srt(content: str) -> List[Tuple[str, str, List[str]]]:
    """Parse SRT into list of (index_line, timecode_line, text_lines)."""
    blocks = re.split(r"\r?\n\s*\r?\n", content.strip())
    cues: List[Tuple[str, str, List[str]]] = []
    for block in blocks:
        lines = [ln.rstrip("\r") for ln in block.splitlines()]
        if len(lines) < 2:
            continue
        if SRT_TIMECODE_RE.match(lines[1]):
            cues.append((lines[0], lines[1], lines[2:]))
        elif SRT_TIMECODE_RE.match(lines[0]):
            cues.append(("", lines[0], lines[1:]))
    return cues


def translate_srt_file(
    in_path: Path,
    out_path: Path | None,
    src_lang: str,
    tgt_lang: str,
    api_url: str,
    username: str,
    password: str,
    batch_size: int,
) -> str:
    cues = parse_srt(in_path.read_text(encoding="utf-8-sig"))
    cue_texts = [" ".join(ln.strip() for ln in text_lines if ln.strip()) for _, _, text_lines in cues]
    non_empty_indices = [i for i, t in enumerate(cue_texts) if t]
    translated_non_empty = translate_batch(
        [cue_texts[i] for i in non_empty_indices],
        src_lang,
        tgt_lang,
        api_url,
        username,
        password,
        batch_size,
    )
    translated_map = dict(zip(non_empty_indices, translated_non_empty))

    rendered_blocks: List[str] = []
    for i, (idx, tc, orig_lines) in enumerate(cues):
        text = translated_map.get(i, "\n".join(orig_lines))
        parts = [p for p in (idx, tc, text) if p != ""]
        rendered_blocks.append("\n".join(parts))

    result = "\n\n".join(rendered_blocks) + "\n"
    if out_path:
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(result, encoding="utf-8")
    return result


def translate_text_file(
    in_path: Path,
    out_path: Path | None,
    src_lang: str,
    tgt_lang: str,
    api_url: str,
    username: str,
    password: str,
    batch_size: int,
) -> str:
    lines = in_path.read_text(encoding="utf-8-sig").splitlines()
    non_empty_indices = [i for i, ln in enumerate(lines) if ln.strip()]
    translated_non_empty = translate_batch(
        [lines[i].strip() for i in non_empty_indices],
        src_lang,
        tgt_lang,
        api_url,
        username,
        password,
        batch_size,
    )
    out_lines = list(lines)
    for i, tr in zip(non_empty_indices, translated_non_empty):
        out_lines[i] = tr

    result = "\n".join(out_lines) + "\n"
    if out_path:
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(result, encoding="utf-8")
    return result


def main() -> int:
    load_dotenv_fallback()

    parser = argparse.ArgumentParser(
        description="Translate English <-> Khmer via MPTC TranslateKH REST API."
    )
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--text", nargs="+", help="One or more strings to translate.")
    mode.add_argument("--file", type=Path, help="Plain text or Markdown file to translate.")
    mode.add_argument("--srt", type=Path, help="SRT subtitle file to translate (keeps timestamps).")

    parser.add_argument("--src", default="eng", choices=("eng", "kh"), help="Source language (default: eng).")
    parser.add_argument("--tgt", default="kh", choices=("eng", "kh"), help="Target language (default: kh).")
    parser.add_argument("--out", type=Path, help="Output file path (prints to stdout if omitted).")
    parser.add_argument("--batch-size", type=int, default=20, help="Strings per API request (default: 20).")
    parser.add_argument("--json", action="store_true", help="Print JSON output when using --text.")
    args = parser.parse_args()

    if args.src == args.tgt:
        parser.error("--src and --tgt must be different ('eng' vs 'kh').")

    api_url = os.environ.get("TRANSLATEKH_API_URL", DEFAULT_API_URL).strip() or DEFAULT_API_URL
    username = os.environ.get("TRANSLATEKH_USER", "").strip()
    password = os.environ.get("TRANSLATEKH_PASS", "").strip()

    if not username or not password:
        print(
            "Missing TRANSLATEKH_USER or TRANSLATEKH_PASS.\n"
            "Add them to .env (or export them in your shell).\n"
            "Request API credentials from MPTC TranslateKH on Telegram: @translatekh_mptc",
            file=sys.stderr,
        )
        return 2

    if args.text:
        translated = translate_batch(
            args.text, args.src, args.tgt, api_url, username, password, args.batch_size
        )
        if args.json:
            output = json.dumps({"translate_text": translated}, ensure_ascii=False, indent=2)
        else:
            output = "\n".join(translated)
        if args.out:
            args.out.parent.mkdir(parents=True, exist_ok=True)
            args.out.write_text(output + "\n", encoding="utf-8")
        else:
            print(output)
        return 0

    if args.srt:
        result = translate_srt_file(
            args.srt, args.out, args.src, args.tgt, api_url, username, password, args.batch_size
        )
        if not args.out:
            sys.stdout.write(result)
        else:
            print(f"Wrote translated SRT: {args.out}")
        return 0

    if args.file:
        result = translate_text_file(
            args.file, args.out, args.src, args.tgt, api_url, username, password, args.batch_size
        )
        if not args.out:
            sys.stdout.write(result)
        else:
            print(f"Wrote translated file: {args.out}")
        return 0

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
