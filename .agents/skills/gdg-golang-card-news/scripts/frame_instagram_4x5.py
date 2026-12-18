#!/usr/bin/env python3
"""Reframe 3:4 (864x1152) card news PNGs to sharp 4:5 (1080x1350) with 3:4 grid safe margins."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path
from PIL import Image, ImageFilter

TARGET_W = 1080
TARGET_H = 1350
INNER_W = 1012  # 3:4 grid crop inside 1080x1350
LEFT_PAD = 34
RIGHT_PAD = 34  # 34 + 1012 + 34 = 1080


def reframe_image(path: Path, mode: str, grid_period_src: int, force: bool) -> bool:
    """Reframe one PNG image in-place to 1080x1350. Returns True if modified."""
    with Image.open(path) as src:
        orig_w, orig_h = src.size
        if (orig_w, orig_h) == (TARGET_W, TARGET_H) and not force:
            return False

        rgb = src.convert("RGB")
        # Scale proportionally to fill the 1012x1350 (3:4) central grid safe zone
        upscaled = rgb.resize((INNER_W, TARGET_H), Image.Resampling.LANCZOS)
        sharpened = upscaled.filter(ImageFilter.UnsharpMask(radius=1.0, percent=85, threshold=3))

        canvas = Image.new("RGB", (TARGET_W, TARGET_H))
        canvas.paste(sharpened, (LEFT_PAD, 0))

        if mode == "grid":
            period = max(LEFT_PAD + 1, round(grid_period_src * INNER_W / orig_w))
            left_slice = sharpened.crop((period - LEFT_PAD, 0, period, TARGET_H))
            right_start = INNER_W - period
            right_slice = sharpened.crop((right_start, 0, right_start + RIGHT_PAD, TARGET_H))
        else:
            left_slice = sharpened.crop((0, 0, LEFT_PAD, TARGET_H)).transpose(
                Image.Transpose.FLIP_LEFT_RIGHT
            )
            right_slice = sharpened.crop((INNER_W - RIGHT_PAD, 0, INNER_W, TARGET_H)).transpose(
                Image.Transpose.FLIP_LEFT_RIGHT
            )

        canvas.paste(left_slice, (0, 0))
        canvas.paste(right_slice, (LEFT_PAD + INNER_W, 0))
        canvas.save(path, format="PNG", optimize=True)
        return True


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Reframe 3:4 card news PNGs to 4:5 (1080x1350) with 34px 3:4 grid safe margins."
    )
    parser.add_argument("--dir", required=True, help="Directory containing *.png card images")
    parser.add_argument(
        "--mode",
        choices=["grid", "mirror"],
        default="mirror",
        help="Edge extension mode: 'grid' for graph-paper alignment, 'mirror' for paper textures",
    )
    parser.add_argument(
        "--grid-period-src",
        type=int,
        default=36,
        help="Source graph-paper grid pitch in px (default: 36 for 864px wide cards)",
    )
    parser.add_argument("--force", action="store_true", help="Re-process images already at 1080x1350")
    args = parser.parse_args()

    img_dir = Path(args.dir)
    if not img_dir.is_dir():
        print(f"Directory not found: {img_dir}", file=sys.stderr)
        return 1

    pngs = sorted(img_dir.glob("*.png"))
    if not pngs:
        print(f"No PNG files found in {img_dir}", file=sys.stderr)
        return 1

    for png in pngs:
        changed = reframe_image(png, args.mode, args.grid_period_src, args.force)
        status = f"reframed -> {TARGET_W}x{TARGET_H} ({args.mode})" if changed else "skipped (already 1080x1350)"
        print(f"  ✓ {png.name}: {status}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
