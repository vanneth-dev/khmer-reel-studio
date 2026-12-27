#!/usr/bin/env python3
"""
Self-Learning Hook Analyzer for khmer-video.

Reads a CSV of published videos (hook, views, optional likes/saves/shares/platform/style/date),
computes median view benchmarks, word-count bucket medians, keyword/tool-name lift multipliers,
and top/bottom performers so you can audit and update studio/analytics/my-winning-hooks.md.
"""

import argparse
import csv
import os
import re
import statistics
import sys
from collections import defaultdict
from datetime import date


DEFAULT_KEYWORDS = [
    "claude",
    "gemini",
    "chatgpt",
    "gpt",
    "ai",
    "github",
    "git",
    "docker",
    "python",
    "go",
    "golang",
    "c++",
    "api",
    "sql",
    "redis",
    "react",
    "nextjs",
    "linux",
    "free",
    "tool",
    "skill",
    "agent",
    "automation",
    "khqr",
    "youtube",
    "tiktok",
    "reels",
]


STARTER_CSV = """hook,views,likes,saves,shares,platform,style,date
"Tool ឥតគិតថ្លៃនេះ ជំនួសកម្មវិធីកាត់តវីដេអូខ្ញុំបាត់",12500,620,310,95,reels,R7,2026-12-20
"កុំប្រើ Docker បែបនេះទៀត បើមិនចង់ឱ្យ Server ផ្ទុះ",8900,410,240,60,reels,R1,2026-12-22
"ថ្ងៃនេះយើងមករៀនអំពីការសរសេរកូដឱ្យស្អាត",2100,80,15,5,reels,R7,2026-12-24
"""


STARTER_RULES = """# My Winning Hooks (Data-Backed Rules)

> Auto-updated from `my-reels.csv` via `skills/khmer-video/scripts/analyze_hooks.py`.
> Always check these rules before drafting new hooks.

## Active Rules
1. Lead with a concrete tool name, bug, or specific outcome in the first 1.5 seconds.
2. Follow the 8-Beat Retention Formula (Hook -> Promise -> Value 1 -> Open Loop 1 -> Value 2 -> Open Loop 2 -> Value 3 -> Single CTA).
3. Never ask for likes/comments/follows before delivering Value 1-3.
4. Run the Humanizer pass to remove AI fluff and stiff textbook Khmer before TTS.

## Watchlist / Hypotheses to Test
- Test optimal hook length (`<=12` vs `13-16` words) once 15+ videos are logged.
- Track median lift when naming an AI model/tool in the opening line vs. generic tech hooks.
"""


def parse_int(val: str) -> int:
    if val is None:
        return 0
    cleaned = re.sub(r"[^\d.]", "", str(val).strip())
    if not cleaned:
        return 0
    try:
        return int(float(cleaned))
    except ValueError:
        return 0


def word_count(text: str) -> int:
    # Split on whitespace and Khmer punctuation separators
    tokens = [t for t in re.split(r"[\s។៕,;:!?()\[\]\"']+", text.strip()) if t]
    return len(tokens)


def load_rows(csv_path: str):
    rows = []
    with open(csv_path, "r", encoding="utf-8-sig", newline="") as f:
        reader = csv.DictReader(f)
        if not reader.fieldnames:
            raise ValueError(f"Empty CSV: {csv_path}")
        norm_fields = {name.strip().lower(): name for name in reader.fieldnames}
        if "hook" not in norm_fields or "views" not in norm_fields:
            raise ValueError(
                f"CSV must include 'hook' and 'views' columns. Found: {reader.fieldnames}"
            )
        for r in reader:
            hook = (r.get(norm_fields["hook"]) or "").strip()
            views = parse_int(r.get(norm_fields["views"], "0"))
            if not hook:
                continue
            rows.append(
                {
                    "hook": hook,
                    "views": views,
                    "likes": parse_int(r.get(norm_fields.get("likes", ""), "0")),
                    "saves": parse_int(r.get(norm_fields.get("saves", ""), "0")),
                    "shares": parse_int(r.get(norm_fields.get("shares", ""), "0")),
                    "platform": (r.get(norm_fields.get("platform", ""), "") or "").strip(),
                    "style": (r.get(norm_fields.get("style", ""), "") or "").strip(),
                    "date": (r.get(norm_fields.get("date", ""), "") or "").strip(),
                    "words": word_count(hook),
                }
            )
    return rows


def bucket_word_count(n: int) -> str:
    if n <= 12:
        return "<= 12 words"
    if n <= 16:
        return "13-16 words"
    return "17+ words"


def format_report(rows, keywords, rules_path=None) -> str:
    views_all = [r["views"] for r in rows]
    med_all = statistics.median(views_all)
    mean_all = statistics.mean(views_all)

    lines = [
        f"# Hook Performance Audit ({date.today().isoformat()})",
        "",
        f"- **Videos analyzed:** {len(rows)}",
        f"- **Median views:** {med_all:,.0f} (Mean: {mean_all:,.0f})",
        "",
        "## 1. Word-Count Buckets",
        "",
        "| Hook Length | Count | Median Views | vs Overall |",
        "| :--- | ---: | ---: | ---: |",
    ]

    buckets = defaultdict(list)
    for r in rows:
        buckets[bucket_word_count(r["words"])].append(r["views"])

    for label in ["<= 12 words", "13-16 words", "17+ words"]:
        vals = buckets.get(label, [])
        if vals:
            m = statistics.median(vals)
            ratio = (m / med_all) if med_all > 0 else 0.0
            lines.append(f"| {label} | {len(vals)} | {m:,.0f} | {ratio:.2f}x |")

    # Keyword / tool-name lift
    kw_stats = []
    for kw in keywords:
        pat = re.compile(r"(?i)(?<![a-z0-9])" + re.escape(kw) + r"(?![a-z0-9])")
        with_kw = [r["views"] for r in rows if pat.search(r["hook"])]
        without_kw = [r["views"] for r in rows if not pat.search(r["hook"])]
        if len(with_kw) >= 2 and len(without_kw) >= 2:
            m_with = statistics.median(with_kw)
            m_without = statistics.median(without_kw)
            lift = (m_with / m_without) if m_without > 0 else 0.0
            kw_stats.append((lift, kw, len(with_kw), m_with, len(without_kw), m_without))

    if kw_stats:
        kw_stats.sort(key=lambda x: x[0], reverse=True)
        lines.extend(
            [
                "",
                "## 2. Keyword & Tool-Name Lift (min 2 videos each)",
                "",
                "| Keyword | With (n) | Median With | Without (n) | Median Without | Lift |",
                "| :--- | ---: | ---: | ---: | ---: | ---: |",
            ]
        )
        for lift, kw, nw, mw, nwo, mwo in kw_stats[:12]:
            lines.append(
                f"| `{kw}` | {nw} | {mw:,.0f} | {nwo} | {mwo:,.0f} | **{lift:.2f}x** |"
            )

    # Style breakdown if present
    style_groups = defaultdict(list)
    for r in rows:
        if r["style"]:
            style_groups[r["style"]].append(r["views"])
    if style_groups:
        lines.extend(
            [
                "",
                "## 3. Performance by Style",
                "",
                "| Style | Count | Median Views |",
                "| :--- | ---: | ---: |",
            ]
        )
        for st, vals in sorted(
            style_groups.items(), key=lambda kv: statistics.median(kv[1]), reverse=True
        ):
            lines.append(f"| `{st}` | {len(vals)} | {statistics.median(vals):,.0f} |")

    sorted_rows = sorted(rows, key=lambda r: r["views"], reverse=True)
    top_n = sorted_rows[:5]
    bot_n = sorted_rows[-5:][::-1] if len(sorted_rows) > 5 else []

    lines.extend(["", "## 4. Top Performing Hooks", ""])
    for i, r in enumerate(top_n, 1):
        meta = f" [{r['style']}]" if r["style"] else ""
        lines.append(f"{i}. **{r['views']:,} views**{meta} ({r['words']}w) - {r['hook']}")

    if bot_n:
        lines.extend(["", "## 5. Lowest Performing Hooks (Review Why)", ""])
        for i, r in enumerate(bot_n, 1):
            meta = f" [{r['style']}]" if r["style"] else ""
            lines.append(f"{i}. **{r['views']:,} views**{meta} ({r['words']}w) - {r['hook']}")

    if rules_path and os.path.exists(rules_path):
        lines.extend(
            [
                "",
                f"## 6. Existing Rules File (`{rules_path}`)",
                "",
                "Compare the metrics above against your current rules below and rewrite any outdated threshold or rule:",
                "",
                "```markdown",
                open(rules_path, "r", encoding="utf-8").read().strip(),
                "```",
            ]
        )

    return "\n".join(lines) + "\n"


def init_analytics_dir(target_dir: str):
    os.makedirs(target_dir, exist_ok=True)
    csv_path = os.path.join(target_dir, "my-reels.csv")
    rules_path = os.path.join(target_dir, "my-winning-hooks.md")
    created = []
    if not os.path.exists(csv_path):
        with open(csv_path, "w", encoding="utf-8", newline="") as f:
            f.write(STARTER_CSV)
        created.append(csv_path)
    if not os.path.exists(rules_path):
        with open(rules_path, "w", encoding="utf-8") as f:
            f.write(STARTER_RULES)
        created.append(rules_path)
    if created:
        print("Initialized:")
        for p in created:
            print(f"  - {p}")
    else:
        print(f"Already initialized in {target_dir} (no files overwritten).")


def main():
    parser = argparse.ArgumentParser(
        description="Analyze published video hooks and views for self-learning hook rules."
    )
    parser.add_argument("--init", action="store_true", help="Create starter my-reels.csv and my-winning-hooks.md")
    parser.add_argument("--dir", default="studio/analytics", help="Target directory for --init")
    parser.add_argument("--csv", help="Path to CSV with hook,views columns")
    parser.add_argument("--rules", help="Optional path to existing my-winning-hooks.md")
    parser.add_argument("--keywords", help="Comma-separated extra keywords to measure lift for")
    parser.add_argument("--out", help="Optional path to write markdown report")
    args = parser.parse_args()

    if args.init:
        init_analytics_dir(args.dir)
        if not args.csv:
            return

    if not args.csv:
        parser.error("Provide --csv <path> or --init")

    rows = load_rows(args.csv)
    if not rows:
        print("No valid rows found in CSV.", file=sys.stderr)
        sys.exit(1)

    keywords = list(DEFAULT_KEYWORDS)
    if args.keywords:
        for kw in args.keywords.split(","):
            k = kw.strip().lower()
            if k and k not in keywords:
                keywords.append(k)

    report = format_report(rows, keywords, rules_path=args.rules)
    if args.out:
        os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
        with open(args.out, "w", encoding="utf-8") as f:
            f.write(report)
        print(f"Wrote hook audit report to {args.out}")
    else:
        print(report)


if __name__ == "__main__":
    main()
