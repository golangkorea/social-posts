#!/usr/bin/env python3
"""Render 4:5 (1080x1350) HTML card news files to crisp PNGs using Headless Chrome."""

from __future__ import annotations

import argparse
import os
import shutil
import struct
import subprocess
import sys
from pathlib import Path

CHROME_CANDIDATES = [
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "/Applications/Chromium.app/Contents/MacOS/Chromium",
    "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
    "google-chrome",
    "google-chrome-stable",
    "chromium",
    "chromium-browser",
]


def find_chrome() -> str:
    env_chrome = os.environ.get("CHROME_BIN")
    if env_chrome and Path(env_chrome).exists():
        return env_chrome
    for candidate in CHROME_CANDIDATES:
        if candidate.startswith("/"):
            if Path(candidate).exists():
                return candidate
        else:
            found = shutil.which(candidate)
            if found:
                return found
    raise RuntimeError(
        "Headless Chrome/Chromium binary not found. Install Google Chrome or set CHROME_BIN."
    )


def png_dimensions(path: Path) -> tuple[int, int]:
    with path.open("rb") as f:
        header = f.read(24)
    if header[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError(f"{path} is not a valid PNG file")
    return struct.unpack(">II", header[16:24])


def render_html(
    chrome: str,
    html_path: Path,
    png_path: Path,
    width: int,
    height: int,
    wait_ms: int,
) -> tuple[int, int]:
    png_path.parent.mkdir(parents=True, exist_ok=True)
    file_url = html_path.resolve().as_uri()
    cmd = [
        chrome,
        "--headless=new",
        "--disable-gpu",
        "--no-sandbox",
        "--hide-scrollbars",
        f"--window-size={width},{height}",
        "--force-device-scale-factor=1",
        f"--virtual-time-budget={wait_ms}",
        f"--screenshot={png_path.resolve()}",
        file_url,
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode != 0 or not png_path.exists():
        raise RuntimeError(
            f"Failed to render {html_path.name} (exit {res.returncode}):\n{res.stderr}"
        )
    actual_w, actual_h = png_dimensions(png_path)
    if (actual_w, actual_h) != (width, height):
        raise RuntimeError(
            f"{png_path.name} rendered at {actual_w}x{actual_h}, expected {width}x{height}"
        )
    return actual_w, actual_h


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Render HTML card news files to 1080x1350 PNGs via Headless Chrome."
    )
    parser.add_argument(
        "--in", dest="in_dir", required=True, help="Directory containing *.html card files"
    )
    parser.add_argument(
        "--out", dest="out_dir", required=True, help="Output directory for *.png images"
    )
    parser.add_argument("--width", type=int, default=1080, help="Viewport width (default: 1080)")
    parser.add_argument("--height", type=int, default=1350, help="Viewport height (default: 1350)")
    parser.add_argument(
        "--wait-ms",
        type=int,
        default=5000,
        help="Virtual time budget for web fonts/SVGs in ms (default: 5000)",
    )
    args = parser.parse_args()

    in_dir = Path(args.in_dir)
    out_dir = Path(args.out_dir)
    if not in_dir.is_dir():
        print(f"Input directory not found: {in_dir}", file=sys.stderr)
        return 1

    html_files = sorted(in_dir.glob("*.html"))
    if not html_files:
        print(f"No .html files found in {in_dir}", file=sys.stderr)
        return 1

    chrome = find_chrome()
    print(f"Using Chrome: {chrome}")
    for html_file in html_files:
        png_file = out_dir / f"{html_file.stem}.png"
        w, h = render_html(chrome, html_file, png_file, args.width, args.height, args.wait_ms)
        size_kb = png_file.stat().st_size / 1024
        print(f"  ✓ {html_file.name} -> {png_file} ({w}x{h}, {size_kb:.1f} KB)")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
