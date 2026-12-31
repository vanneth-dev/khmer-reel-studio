#!/usr/bin/env python3
"""Render a 2D-Card-in-3D-World cartoon video from storyboard.json + timings.json."""

import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path


def find_kit_dir() -> Path:
    env_kit = os.environ.get("CARTOON_KIT_DIR")
    if env_kit and Path(env_kit).is_dir():
        return Path(env_kit).resolve()
    here = Path(__file__).resolve()
    for parent in here.parents:
        candidate = parent / "studio" / "cartoon-shorts-kit"
        if candidate.is_dir():
            return candidate
    raise FileNotFoundError(
        "Could not find studio/cartoon-shorts-kit. Set CARTOON_KIT_DIR or run from workspace."
    )


def run_cmd(cmd: list[str], cwd: Path) -> None:
    proc = subprocess.run(cmd, cwd=str(cwd))
    if proc.returncode != 0:
        sys.exit(proc.returncode)


def find_ffmpeg() -> str:
    ffmpeg = shutil.which("ffmpeg")
    if ffmpeg:
        return ffmpeg
    here = Path(__file__).resolve()
    for parent in here.parents:
        for name in ("ffmpeg.exe", "ffmpeg"):
            cand = parent / "studio" / "bin" / name
            if cand.is_file():
                return str(cand)
    raise RuntimeError("ffmpeg not found on PATH or studio/bin.")


def build_contact_sheet(video_path: Path, out_jpg: Path, cols: int = 4, rows: int = 4) -> None:
    ffmpeg = find_ffmpeg()
    total = cols * rows
    out_jpg.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        ffmpeg,
        "-y",
        "-i",
        str(video_path),
        "-vf",
        f"fps=1/max(0.5\\,1),scale=320:-1,tile={cols}x{rows}",
        "-frames:v",
        "1",
        "-q:v",
        "3",
        str(out_jpg),
    ]
    # Use thumbnail/select filter based on probed duration for exact evenly-spaced grid
    ffprobe = shutil.which("ffprobe")
    if not ffprobe:
        probe_cand = Path(ffmpeg).with_name("ffprobe.exe" if ffmpeg.endswith(".exe") else "ffprobe")
        if probe_cand.is_file():
            ffprobe = str(probe_cand)
    if ffprobe:
        probe = subprocess.run(
            [ffprobe, "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", str(video_path)],
            capture_output=True,
            text=True,
        )
        try:
            dur = max(1.0, float(probe.stdout.strip()))
            fps_val = total / dur
            cmd[5] = f"fps={fps_val:.4f},scale=320:-1,tile={cols}x{rows}"
        except ValueError:
            pass
    run_cmd(cmd, video_path.parent)
    print(f"Saved contact sheet: {out_jpg}")


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Render 2D-Card-in-3D-World short via Remotion + Three.js engine (with native25d articulated fallback)."
    )
    parser.add_argument("--storyboard", required=True, help="Path to storyboard.json")
    parser.add_argument("--timings", help="Path to timings.json (captions + lip-sync)")
    parser.add_argument("--audio", help="Path to voice.wav or mixed audio to mux into MP4")
    parser.add_argument("--out", required=True, help="Output .mp4 (or .png with --still / --preview-3panel)")
    parser.add_argument("--still", type=int, default=None, help="Render single frame PNG")
    parser.add_argument("--preview-3panel", action="store_true", help="Render 3 key frames side-by-side as a style preview PNG")
    parser.add_argument("--contact-sheet", default=None, help="Optional path to save a 4x4 visual QA contact sheet JPG after render")
    parser.add_argument("--draft", action="store_true", help="Fast 540x960 preview (--scale=0.5)")
    parser.add_argument("--no-captions", action="store_true", help="Disable captions overlay")
    parser.add_argument("--skeleton", action="store_true", help="Show IK skeleton debug")
    parser.add_argument("--gl", default="angle", choices=["angle", "swangle"], help="WebGL backend")
    parser.add_argument("--concurrency", type=int, default=2, help="Remotion render concurrency")
    parser.add_argument("--crf", type=int, default=16, help="H.264 CRF quality")
    parser.add_argument(
        "--engine",
        default="auto",
        choices=["auto", "remotion", "native25d"],
        help="Animation backend: auto (Remotion 3D -> native25d articulated fallback if Chromium is sandbox-blocked), remotion, or native25d.",
    )
    args = parser.parse_args()

    def run_native_25d(still_override: int | None = None, out_override: Path | None = None) -> None:
        native_script = Path(__file__).resolve().parent / "render_folktale_25d.py"
        if not native_script.exists():
            raise FileNotFoundError(f"Native 2.5D animator not found: {native_script}")
        target_out = out_override or Path(args.out).resolve()
        target_still = still_override if still_override is not None else args.still
        ncmd = [
            sys.executable,
            str(native_script),
            "--storyboard",
            str(Path(args.storyboard).resolve()),
            "--out",
            str(target_out),
            "--crf",
            str(args.crf),
        ]
        if args.timings:
            ncmd.extend(["--timings", str(Path(args.timings).resolve())])
        if args.audio and target_still is None:
            ncmd.extend(["--audio", str(Path(args.audio).resolve())])
        if target_still is not None:
            ncmd.extend(["--still", str(target_still)])
        if args.draft:
            ncmd.append("--draft")
        if args.no_captions:
            ncmd.append("--no-captions")
        run_cmd(ncmd, Path(__file__).resolve().parent)

    sb_path = Path(args.storyboard).resolve()
    out_path = Path(args.out).resolve()
    out_path.parent.mkdir(parents=True, exist_ok=True)
    storyboard = json.loads(sb_path.read_text(encoding="utf-8"))
    timings = json.loads(Path(args.timings).resolve().read_text(encoding="utf-8")) if args.timings else None

    if args.preview_3panel:
        fps = int(storyboard.get("fps") or (timings or {}).get("fps") or 30)
        scenes = storyboard.get("scenes") or []
        if len(scenes) >= 3:
            picks = [scenes[0], scenes[len(scenes) // 2], scenes[-1]]
            frames = [max(0, int(((s.get("startSec", 0) + s.get("endSec", 2)) / 2) * fps)) for s in picks]
        else:
            total_f = int((timings or {}).get("totalFrames") or (fps * 6))
            frames = [max(0, int(total_f * r)) for r in (0.15, 0.5, 0.85)]
        with tempfile.TemporaryDirectory(prefix="preview3_") as tmp:
            panel_paths = []
            for idx, frame in enumerate(frames):
                p = Path(tmp) / f"p{idx}.png"
                if args.engine == "native25d":
                    run_native_25d(still_override=frame, out_override=p)
                else:
                    sub = [
                        sys.executable,
                        str(Path(__file__).resolve()),
                        "--storyboard", str(sb_path),
                        "--out", str(p),
                        "--still", str(frame),
                        "--engine", args.engine,
                        "--gl", args.gl,
                    ]
                    if args.timings:
                        sub.extend(["--timings", str(Path(args.timings).resolve())])
                    if args.draft:
                        sub.append("--draft")
                    if args.no_captions:
                        sub.append("--no-captions")
                    run_cmd(sub, Path(__file__).resolve().parent)
                panel_paths.append(p)
            ffmpeg = find_ffmpeg()
            run_cmd(
                [ffmpeg, "-y", "-i", str(panel_paths[0]), "-i", str(panel_paths[1]), "-i", str(panel_paths[2]),
                 "-filter_complex", "hstack=inputs=3", str(out_path)],
                out_path.parent,
            )
        print(f"Rendered 3-panel style preview: {out_path}")
        return

    if args.engine == "native25d":
        run_native_25d()
        if args.contact_sheet and args.still is None and out_path.exists():
            build_contact_sheet(out_path, Path(args.contact_sheet).resolve())
        return

    kit_dir = find_kit_dir()

    props = {
        "storyboard": storyboard,
        "timings": timings,
        "captions": not args.no_captions,
        "skeleton": args.skeleton,
    }

    def run_remotion_or_fallback(cmd: list[str]) -> bool:
        proc = subprocess.run(cmd, cwd=str(kit_dir))
        if proc.returncode == 0:
            return True
        if args.engine == "auto":
            print(
                "[render_cartoon3d] Remotion Chromium exited non-zero (likely sandboxed). "
                "Switching automatically to native25d articulated 2.5D character animator (real walk, lip-sync, gestures)...",
                file=sys.stderr,
            )
            run_native_25d()
            return False
        sys.exit(proc.returncode)

    with tempfile.TemporaryDirectory(prefix="cartoon3d_") as tmp:
        tmp_dir = Path(tmp)
        props_file = tmp_dir / "props.json"
        props_file.write_text(json.dumps(props, ensure_ascii=False), encoding="utf-8")

        if args.still is not None:
            cmd = [
                "npx",
                "remotion",
                "still",
                "engine/index.ts",
                "CartoonShort",
                str(out_path),
                f"--frame={args.still}",
                f"--props={props_file}",
                f"--gl={args.gl}",
                "--timeout=120000",
            ]
            if args.draft:
                cmd.append("--scale=0.5")
            if run_remotion_or_fallback(cmd):
                print(f"Rendered still: {out_path}")
            return

        raw_mp4 = tmp_dir / "video_silent.mp4" if args.audio else out_path
        cmd = [
            "npx",
            "remotion",
            "render",
            "engine/index.ts",
            "CartoonShort",
            str(raw_mp4),
            f"--props={props_file}",
            f"--crf={args.crf}",
            f"--gl={args.gl}",
            f"--concurrency={args.concurrency}",
            "--pixel-format=yuv420p",
            "--timeout=120000",
        ]
        if args.draft:
            cmd.append("--scale=0.5")
        if not run_remotion_or_fallback(cmd):
            if args.contact_sheet and out_path.exists():
                build_contact_sheet(out_path, Path(args.contact_sheet).resolve())
            return

        if args.audio:
            audio_path = Path(args.audio).resolve()
            ffmpeg = find_ffmpeg()
            fps = int(storyboard.get("fps") or (timings or {}).get("fps") or 30)
            total_frames = (timings or {}).get("totalFrames")
            if not total_frames:
                dur_sec = (timings or {}).get("durationSec") or max(
                    (s.get("endSec", 4) for s in storyboard.get("scenes", [])),
                    default=4,
                )
                total_frames = max(1, int(-(-float(dur_sec) * fps // 1)))
            target_dur = f"{total_frames / fps:.6f}"
            mux_cmd = [
                ffmpeg,
                "-y",
                "-i",
                str(raw_mp4),
                "-i",
                str(audio_path),
                "-map",
                "0:v:0",
                "-map",
                "1:a:0",
                "-c:v",
                "copy",
                "-af",
                f"apad=whole_dur={target_dur}",
                "-c:a",
                "aac",
                "-ar",
                "48000",
                "-b:a",
                "192k",
                str(out_path),
            ]
            run_cmd(mux_cmd, kit_dir)
        print(f"Rendered video: {out_path}")
        if args.contact_sheet and out_path.exists():
            build_contact_sheet(out_path, Path(args.contact_sheet).resolve())


if __name__ == "__main__":
    main()
