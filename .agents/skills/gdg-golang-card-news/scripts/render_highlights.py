#!/usr/bin/env python3
"""Render blog highlight excerpts (dark/light/editorial) and code highlight cards via Headless Chrome."""

from __future__ import annotations

import argparse
import html
import json
import os
import re
import shutil
import struct
import subprocess
import sys
import tempfile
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

PALETTES = {
    "dark": {
        "bg": "#131417",
        "surface": "#1B1D22",
        "ink": "#ECEEF1",
        "muted": "#9AA0A6",
        "accent": "#FDE047",
        "accent2": "#8AB4F8",
        "border": "#2B2F36",
        "hl_bg": "#FDE047",
        "hl_ink": "#111214",
        "link": "#8AB4F8",
        "code_inline_bg": "#23262D",
        "code_inline_border": "#343942",
        "code_default": "dark",
    },
    "light": {
        "bg": "#FAF9F6",
        "surface": "#F1EFEA",
        "ink": "#171717",
        "muted": "#5C5953",
        "accent": "#007D9C",
        "accent2": "#D94F30",
        "border": "#D8D4CA",
        "hl_bg": "#FEF08A",
        "hl_ink": "#171717",
        "link": "#007D9C",
        "code_inline_bg": "#ECE9E2",
        "code_inline_border": "#D5D0C5",
        "code_default": "dark",
    },
    "editorial": {
        "bg": "#F4F0E8",
        "surface": "#EAE4D7",
        "ink": "#1C1B19",
        "muted": "#66615A",
        "accent": "#007D9C",
        "accent2": "#B84A32",
        "border": "#CFC7B8",
        "hl_bg": "#F7E479",
        "hl_ink": "#1C1B19",
        "link": "#007D9C",
        "code_inline_bg": "#E7E0D2",
        "code_inline_border": "#CEC5B4",
        "code_default": "dark",
    },
    "risograph": {
        "bg": "#F7F3EA",
        "surface": "#EDE6D8",
        "ink": "#1C1B19",
        "muted": "#655E56",
        "accent": "#007D9C",
        "accent2": "#C84B31",
        "border": "#D2C9B8",
        "hl_bg": "#F7E26B",
        "hl_ink": "#1C1B19",
        "link": "#007D9C",
        "code_inline_bg": "#EAE2D3",
        "code_inline_border": "#CFC5B2",
        "code_default": "dark",
    },
    "risograph-cobalt": {
        "bg": "#F6F2E9",
        "surface": "#ECE6D8",
        "ink": "#1D1C1A",
        "muted": "#66615A",
        "accent": "#1D4E89",
        "accent2": "#D4881A",
        "border": "#CFC8B8",
        "hl_bg": "#F6E27A",
        "hl_ink": "#1D1C1A",
        "link": "#1D4E89",
        "code_inline_bg": "#EAE3D4",
        "code_inline_border": "#CEC6B6",
        "code_default": "dark",
    },
    "swiss": {
        "bg": "#FAF9F6",
        "surface": "#F0EFEA",
        "ink": "#171717",
        "muted": "#6B6862",
        "accent": "#007D9C",
        "accent2": "#D94F30",
        "border": "#D4D0C7",
        "hl_bg": "#FEF08A",
        "hl_ink": "#171717",
        "link": "#007D9C",
        "code_inline_bg": "#ECE9E2",
        "code_inline_border": "#D5D0C5",
        "code_default": "dark",
    },
    "craft": {
        "bg": "#F3EFE6",
        "surface": "#E9E3D5",
        "ink": "#221F1D",
        "muted": "#6D665E",
        "accent": "#2F5D50",
        "accent2": "#C65D3B",
        "border": "#CFC6B5",
        "hl_bg": "#F5DF73",
        "hl_ink": "#221F1D",
        "link": "#2F5D50",
        "code_inline_bg": "#E7E0D1",
        "code_inline_border": "#CFC5B2",
        "code_default": "dark",
    },
    "blueprint": {
        "bg": "#1B365D",
        "surface": "#162C4D",
        "ink": "#F5F3EC",
        "muted": "#C9D6E6",
        "accent": "#E6C77A",
        "accent2": "#76D1E8",
        "border": "#3A5A87",
        "hl_bg": "#E6C77A",
        "hl_ink": "#142642",
        "link": "#76D1E8",
        "code_inline_bg": "#142A4A",
        "code_inline_border": "#345482",
        "code_default": "dark",
    },
}

GO_KEYWORDS = {
    "package", "import", "func", "return", "var", "const", "type", "struct",
    "interface", "map", "chan", "go", "defer", "select", "case", "default",
    "if", "else", "for", "range", "switch", "break", "continue", "fallthrough",
}

RUST_KEYWORDS = {
    "fn", "let", "mut", "pub", "struct", "enum", "impl", "trait", "for", "in",
    "if", "else", "match", "return", "use", "mod", "crate", "self", "Self",
    "async", "await", "move", "where", "const", "static", "ref", "loop", "while",
}

TYPE_WORDS = {
    "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16",
    "uint32", "uint64", "uintptr", "float32", "float64", "string", "bool",
    "byte", "rune", "error", "any", "comparable", "true", "false", "nil",
    "make", "new", "len", "cap", "append", "copy", "close", "delete",
    "clear", "min", "max", "panic", "recover",
    "String", "str", "usize", "isize", "i32", "i64", "u32", "u64", "f64",
    "Vec", "Option", "Result", "Some", "None", "Ok", "Err", "Box", "Arc",
    "Mutex", "tokio",
}

CODE_TOKEN_RE = re.compile(
    r'(?P<comment>//[^\n]*|#[^\n]*|/\*.*?\*/)'
    r'|(?P<string>"(?:\\.|[^"\\])*"|`[^`]*`|\'(?:\\.|[^\'\\])*\')'
    r'|(?P<word>\b[A-Za-z_][A-Za-z0-9_]*\b)'
    r'|(?P<num>\b\d[\d_]*(?:\.[\d_]+)?\b)'
)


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


def render_inline_markup(text: str) -> str:
    """Safely render ==highlight== (allowing nested `code`), `code`, [link](url), and **bold**."""
    out: list[str] = []
    pos = 0
    for m in re.finditer(r"==(.+?)==", text):
        if m.start() > pos:
            out.append(_format_inline_no_hl(text[pos : m.start()]))
        inner = _format_inline_no_hl(m.group(1))
        out.append(f'<mark class="hl">{inner}</mark>')
        pos = m.end()
    if pos < len(text):
        out.append(_format_inline_no_hl(text[pos:]))
    return "".join(out)


def _format_inline_no_hl(text: str) -> str:
    parts: list[str] = []
    pos = 0
    for m in re.finditer(r"`([^`]+)`", text):
        if m.start() > pos:
            parts.append(_format_non_code(text[pos : m.start()]))
        parts.append(f'<code class="inline-code">{html.escape(m.group(1), quote=False)}</code>')
        pos = m.end()
    if pos < len(text):
        parts.append(_format_non_code(text[pos:]))
    return "".join(parts)


def _format_non_code(segment: str) -> str:
    escaped = html.escape(segment, quote=False)
    escaped = re.sub(
        r"\[([^\]]+)\]\((https?://[^)\s]+)\)",
        r'<span class="fake-link">\1</span>',
        escaped,
    )
    escaped = re.sub(r"\*\*([^*]+)\*\*", r"<strong>\1</strong>", escaped)
    return escaped


def highlight_code_line(line: str, lang: str, phrases: list[str]) -> str:
    """Highlight Go/Rust/Shell tokens and optional inline phrases in one line."""
    keywords = GO_KEYWORDS if lang == "go" else (RUST_KEYWORDS if lang == "rust" else set())
    if lang == "sh":
        keywords = {"go", "build", "test", "run", "cargo", "export"}

    if not line:
        return "&nbsp;"

    n = len(line)
    tok_cls: list[str] = [""] * n
    for m in CODE_TOKEN_RE.finditer(line):
        kind = m.lastgroup
        val = m.group(0)
        cls = ""
        if kind == "comment":
            cls = "tok-comment"
        elif kind == "string":
            cls = "tok-str"
        elif kind == "num":
            cls = "tok-num"
        elif kind == "word":
            if val in keywords:
                cls = "tok-kw"
            elif val in TYPE_WORDS:
                cls = "tok-type"
        if cls:
            for i in range(m.start(), m.end()):
                tok_cls[i] = cls

    hl_mask = [False] * n
    for phrase in phrases:
        if not phrase:
            continue
        start = 0
        while True:
            idx = line.find(phrase, start)
            if idx == -1:
                break
            for i in range(idx, idx + len(phrase)):
                hl_mask[i] = True
            start = idx + len(phrase)

    out: list[str] = []
    i = 0
    while i < n:
        if hl_mask[i]:
            j = i + 1
            while j < n and hl_mask[j]:
                j += 1
            out.append(f'<mark class="code-hl">{html.escape(line[i:j], quote=False)}</mark>')
            i = j
            continue
        cur_cls = tok_cls[i]
        j = i + 1
        while j < n and not hl_mask[j] and tok_cls[j] == cur_cls:
            j += 1
        chunk = html.escape(line[i:j], quote=False)
        if cur_cls:
            out.append(f'<span class="{cur_cls}">{chunk}</span>')
        else:
            out.append(chunk)
        i = j

    return "".join(out)


def build_common_css(palette_name: str, is_card: bool, width: int) -> str:
    p = PALETTES.get(palette_name, PALETTES["editorial"])
    is_blueprint = palette_name == "blueprint"
    blueprint_bg = (
        "background-image: linear-gradient(to right, rgba(255,255,255,0.06) 1px, transparent 1px), "
        "linear-gradient(to bottom, rgba(255,255,255,0.06) 1px, transparent 1px); "
        "background-size: 36px 36px;"
        if is_blueprint
        else ""
    )
    root_sizing = (
        f"width: {width}px; height: 1350px; padding: 48px 72px; display: flex; flex-direction: column;"
        if is_card
        else f"width: {width}px; padding: 48px 60px;"
    )
    return f"""
    :root {{
      --bg: {p["bg"]};
      --surface: {p["surface"]};
      --ink: {p["ink"]};
      --muted: {p["muted"]};
      --accent: {p["accent"]};
      --accent2: {p["accent2"]};
      --border: {p["border"]};
      --hl-bg: {p["hl_bg"]};
      --hl-ink: {p["hl_ink"]};
      --link: {p["link"]};
      --code-inline-bg: {p["code_inline_bg"]};
      --code-inline-border: {p["code_inline_border"]};
    }}
    * {{ box-sizing: border-box; }}
    html, body {{
      margin: 0;
      padding: 0;
      background: var(--bg);
      color: var(--ink);
      font-family: 'Pretendard Variable', 'Pretendard', 'Apple SD Gothic Neo', 'Noto Sans KR', -apple-system, BlinkMacSystemFont, sans-serif;
      -webkit-font-smoothing: antialiased;
      font-variant-numeric: tabular-nums;
      word-break: keep-all;
    }}
    #root {{
      {root_sizing}
      background-color: var(--bg);
      {blueprint_bg}
    }}
    .folio-top {{
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding-bottom: 14px;
      border-bottom: 1px solid var(--border);
      font-size: 16px;
      font-weight: 700;
      letter-spacing: 0.08em;
      color: var(--ink);
    }}
    .folio-bottom {{
      margin-top: auto;
      padding-top: 14px;
      border-top: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 16px;
      font-weight: 600;
      color: var(--muted);
    }}
    .folio-bottom .folio-right {{
      color: var(--ink);
      font-weight: 700;
    }}
    .card-head {{
      margin-top: 28px;
      margin-bottom: 22px;
    }}
    .card-tag {{
      font-size: 16px;
      font-weight: 800;
      letter-spacing: 0.06em;
      color: var(--accent2);
      text-transform: uppercase;
      margin-bottom: 10px;
    }}
    .card-title {{
      margin: 0;
      font-size: 42px;
      line-height: 1.2;
      font-weight: 800;
      letter-spacing: -0.025em;
      color: var(--ink);
    }}
    .card-subtitle {{
      margin: 10px 0 0;
      font-size: 20px;
      line-height: 1.45;
      color: var(--muted);
      font-weight: 500;
    }}
    mark.hl {{
      background: var(--hl-bg);
      color: var(--hl-ink);
      padding: 1px 6px;
      border-radius: 3px;
      box-decoration-break: clone;
      -webkit-box-decoration-break: clone;
    }}
    mark.hl code.inline-code {{
      background: rgba(17, 18, 20, 0.11);
      border-color: rgba(17, 18, 20, 0.24);
      color: var(--hl-ink);
      padding: 0 5px;
    }}
    .fake-link {{
      color: var(--link);
      text-decoration: underline;
      text-underline-offset: 4px;
      text-decoration-thickness: 2px;
    }}
    code.inline-code {{
      font-family: 'JetBrains Mono', 'SF Mono', Menlo, monospace;
      font-variant-ligatures: none;
      font-feature-settings: "liga" 0, "calt" 0;
      font-size: 0.88em;
      padding: 2px 7px;
      border-radius: 4px;
      background: var(--code-inline-bg);
      border: 1px solid var(--code-inline-border);
    }}
    /* Excerpt styles */
    .excerpt-header {{
      margin-bottom: 20px;
      padding-bottom: 14px;
      border-bottom: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      align-items: baseline;
      gap: 16px;
    }}
    .excerpt-kicker {{
      font-size: 15px;
      font-weight: 700;
      letter-spacing: 0.06em;
      text-transform: uppercase;
      color: var(--accent2);
    }}
    .excerpt-source {{
      font-size: 15px;
      color: var(--muted);
      font-family: 'JetBrains Mono', Menlo, monospace;
    }}
    .excerpt-list {{
      margin: 0;
      padding: 0;
      list-style: none;
      display: flex;
      flex-direction: column;
      gap: 24px;
    }}
    .excerpt-bullet {{
      position: relative;
      padding-left: 28px;
      font-size: 27px;
      line-height: 1.56;
      color: var(--ink);
    }}
    .excerpt-bullet::before {{
      content: "•";
      position: absolute;
      left: 0;
      top: 0;
      color: var(--ink);
      font-weight: 700;
    }}
    .excerpt-para {{
      margin: 0;
      font-size: 27px;
      line-height: 1.58;
      color: var(--ink);
    }}
    .excerpt-heading {{
      margin: 4px 0 -8px;
      font-size: 22px;
      font-weight: 800;
      color: var(--accent);
      letter-spacing: -0.01em;
    }}
    .excerpt-lead {{
      font-weight: 700;
      color: var(--ink);
    }}
    .excerpt-footer {{
      margin-top: 26px;
      padding-top: 14px;
      border-top: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 15px;
      color: var(--muted);
    }}
    /* Code card styles */
    .code-main {{
      flex: 1;
      display: flex;
      flex-direction: column;
      justify-content: space-evenly;
      gap: 20px;
    }}
    .code-stack {{
      display: flex;
      flex-direction: column;
      gap: 20px;
    }}
    .code-panel {{
      border-radius: 10px;
      overflow: hidden;
      border: 1px solid #2A2F3A;
      background: #161920;
      color: #E6EDF3;
    }}
    .code-panel.is-light {{
      border: 1px solid var(--border);
      background: #FFFFFF;
      color: #1F2328;
    }}
    .code-bar {{
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 12px 20px;
      background: #1E232D;
      border-bottom: 1px solid #2A2F3A;
      font-family: 'JetBrains Mono', Menlo, monospace;
      font-size: 14px;
      color: #9AA4B2;
    }}
    .code-panel.is-light .code-bar {{
      background: var(--surface);
      border-bottom: 1px solid var(--border);
      color: var(--muted);
    }}
    .code-lang {{
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: #76D1E8;
    }}
    .code-panel.is-light .code-lang {{
      color: var(--accent);
    }}
    .code-body {{
      padding: 18px 0;
      font-family: 'JetBrains Mono', 'SF Mono', Menlo, monospace;
      font-variant-ligatures: none;
      font-feature-settings: "liga" 0, "calt" 0;
      tab-size: 4;
      font-size: 20px;
      line-height: 1.65;
    }}
    .code-stack.is-single .code-body {{
      padding: 24px 0;
      font-size: 22px;
      line-height: 1.72;
    }}
    .code-line {{
      display: flex;
      align-items: baseline;
      padding: 2px 20px 2px 16px;
      border-left: 4px solid transparent;
      white-space: pre-wrap;
      word-break: break-word;
    }}
    .code-line.is-hl {{
      background: rgba(253, 224, 71, 0.16);
      border-left-color: #FDE047;
    }}
    .code-panel.is-light .code-line.is-hl {{
      background: #FEF3A7;
      border-left-color: #D4881A;
    }}
    .ln {{
      width: 34px;
      flex-shrink: 0;
      user-select: none;
      color: #5E6775;
      font-size: 15px;
      text-align: right;
      margin-right: 16px;
    }}
    .code-panel.is-light .ln {{
      color: #8C877E;
    }}
    .lc {{
      flex: 1;
      min-width: 0;
    }}
    .tok-kw {{ color: #7DD3FC; font-weight: 600; }}
    .tok-type {{ color: #93C5FD; }}
    .tok-str {{ color: #A7F3D0; }}
    .tok-num {{ color: #FDBA74; }}
    .tok-comment {{ color: #8B949E; font-style: italic; }}
    .code-panel.is-light .tok-kw {{ color: #0550AE; font-weight: 700; }}
    .code-panel.is-light .tok-type {{ color: #0A7B83; }}
    .code-panel.is-light .tok-str {{ color: #116329; }}
    .code-panel.is-light .tok-num {{ color: #953800; }}
    .code-panel.is-light .tok-comment {{ color: #6E7781; }}
    mark.code-hl {{
      background: #FDE047;
      color: #111214;
      padding: 0 4px;
      border-radius: 3px;
      font-weight: 600;
    }}
    .takeaway-box {{
      margin-top: 22px;
      margin-bottom: 22px;
      padding: 4px 0 4px 18px;
      border-left: 4px solid var(--accent);
      font-size: 21px;
      line-height: 1.5;
      color: var(--ink);
      font-weight: 500;
    }}
    """


def render_excerpt_html(item: dict) -> str:
    theme = item.get("theme", "dark")
    fmt = item.get("format", "clip")
    is_card = fmt == "card"
    width = int(item.get("width", 1080 if is_card else 1200))
    css = build_common_css(theme, is_card, width)

    header_html = ""
    if is_card:
        top_l = html.escape(item.get("folio_top_left", "GDG GOLANG KOREA"))
        top_r = html.escape(item.get("folio_top_right", ""))
        header_html += f'<div class="folio-top"><span>{top_l}</span><span>{top_r}</span></div>'
        if item.get("tag") or item.get("title"):
            tag = html.escape(item.get("tag", ""))
            title = render_inline_markup(item.get("title", ""))
            subtitle = render_inline_markup(item.get("subtitle", ""))
            header_html += '<div class="card-head">'
            if tag:
                header_html += f'<div class="card-tag">{tag}</div>'
            if title:
                header_html += f'<h1 class="card-title">{title}</h1>'
            if subtitle:
                header_html += f'<p class="card-subtitle">{subtitle}</p>'
            header_html += "</div>"
    elif item.get("kicker") or item.get("source_label"):
        kicker = html.escape(item.get("kicker", ""))
        src = html.escape(item.get("source_label", ""))
        header_html += f'<div class="excerpt-header"><span class="excerpt-kicker">{kicker}</span><span class="excerpt-source">{src}</span></div>'

    body_parts: list[str] = ['<div class="excerpt-list">']
    for entry in item.get("items", []):
        kind = entry.get("kind", "paragraph")
        lead = entry.get("lead", "")
        text = render_inline_markup(entry.get("text", ""))
        lead_html = f'<span class="excerpt-lead">{html.escape(lead)}</span> ' if lead else ""
        if kind == "bullet":
            body_parts.append(f'<div class="excerpt-bullet">{lead_html}{text}</div>')
        elif kind == "heading":
            body_parts.append(f'<h2 class="excerpt-heading">{text}</h2>')
        else:
            body_parts.append(f'<p class="excerpt-para">{lead_html}{text}</p>')
    body_parts.append("</div>")

    footer_html = ""
    if is_card:
        if item.get("callout"):
            footer_html += f'<div class="takeaway-box">{render_inline_markup(item["callout"])}</div>'
        bot_l = html.escape(item.get("folio_bottom_left", "@golang.korea"))
        bot_r = html.escape(item.get("folio_bottom_right", ""))
        footer_html += f'<div class="folio-bottom"><span>{bot_l}</span><span class="folio-right">{bot_r}</span></div>'
    elif item.get("footer_note") or item.get("footer_handle"):
        note = html.escape(item.get("footer_note", ""))
        handle = html.escape(item.get("footer_handle", ""))
        footer_html += f'<div class="excerpt-footer"><span>{note}</span><span>{handle}</span></div>'

    wrap_style = "flex: 1; display: flex; flex-direction: column; justify-content: center;" if is_card else ""
    body_inner = f'<div style="{wrap_style}">{"".join(body_parts)}</div>'

    return f"""<!DOCTYPE html>
<html lang="ko">
<head>
<meta charset="utf-8" />
<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin />
<link rel="preconnect" href="https://fonts.googleapis.com" />
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
<link rel="stylesheet" href="https://cdn.jsdelivr.net/gh/orioncactus/pretendard@v1.3.9/dist/web/variable/pretendardvariable-dynamic-subset.min.css" />
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;600;700&display=swap" />
<style>{css}</style>
</head>
<body>
<div id="root">
{header_html}
{body_inner}
{footer_html}
</div>
<script>
window.__measureHeight = function() {{
  var el = document.getElementById('root');
  var h = el ? Math.ceil(el.getBoundingClientRect().height) : 760;
  document.documentElement.setAttribute('data-render-height', String(h));
}};
if (document.fonts && document.fonts.ready) {{
  document.fonts.ready.then(window.__measureHeight);
}} else {{
  window.__measureHeight();
}}
</script>
</body>
</html>"""


def render_code_html(item: dict) -> str:
    palette = item.get("palette", "editorial")
    fmt = item.get("format", "card")
    is_card = fmt == "card"
    width = int(item.get("width", 1080 if is_card else 1200))
    css = build_common_css(palette, is_card, width)

    top_l = html.escape(item.get("folio_top_left", "GDG GOLANG KOREA"))
    top_r = html.escape(item.get("folio_top_right", ""))
    folio_top = f'<div class="folio-top"><span>{top_l}</span><span>{top_r}</span></div>' if is_card else ""

    tag = html.escape(item.get("tag", ""))
    title = render_inline_markup(item.get("title", ""))
    subtitle = render_inline_markup(item.get("subtitle", ""))
    head_html = '<div class="card-head">'
    if tag:
        head_html += f'<div class="card-tag">{tag}</div>'
    if title:
        head_html += f'<h1 class="card-title">{title}</h1>'
    if subtitle:
        head_html += f'<p class="card-subtitle">{subtitle}</p>'
    head_html += "</div>"

    raw_blocks = item.get("code_blocks", [])
    stack_cls = "code-stack is-single" if len(raw_blocks) == 1 else "code-stack"
    blocks_html: list[str] = [f'<div class="{stack_cls}">']
    for blk in raw_blocks:
        lang = blk.get("lang", "go")
        filename = html.escape(blk.get("filename", ""))
        code_theme = blk.get("code_theme", PALETTES.get(palette, PALETTES["editorial"])["code_default"])
        panel_cls = "code-panel is-light" if code_theme == "light" else "code-panel"
        hl_lines = set(int(n) for n in blk.get("highlight_lines", []))
        phrases = list(blk.get("highlight_phrases", []))
        lines = blk.get("code", "").splitlines()

        bar = ""
        if filename or lang:
            bar = f'<div class="code-bar"><span>{filename}</span><span class="code-lang">{html.escape(lang)}</span></div>'
        line_divs: list[str] = []
        for idx, raw_line in enumerate(lines, start=1):
            cls = "code-line is-hl" if idx in hl_lines else "code-line"
            highlighted = highlight_code_line(raw_line, lang, phrases)
            line_divs.append(f'<div class="{cls}"><span class="ln">{idx}</span><span class="lc">{highlighted}</span></div>')

        blocks_html.append(f'<div class="{panel_cls}">{bar}<div class="code-body">{"".join(line_divs)}</div></div>')
    blocks_html.append("</div>")

    takeaway_html = ""
    if item.get("takeaway"):
        takeaway_html = f'<div class="takeaway-box">{render_inline_markup(item["takeaway"])}</div>'

    folio_bot = ""
    if is_card:
        bot_l = html.escape(item.get("folio_bottom_left", "@golang.korea"))
        bot_r = html.escape(item.get("folio_bottom_right", ""))
        folio_bot = f'<div class="folio-bottom"><span>{bot_l}</span><span class="folio-right">{bot_r}</span></div>'

    return f"""<!DOCTYPE html>
<html lang="ko">
<head>
<meta charset="utf-8" />
<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin />
<link rel="preconnect" href="https://fonts.googleapis.com" />
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
<link rel="stylesheet" href="https://cdn.jsdelivr.net/gh/orioncactus/pretendard@v1.3.9/dist/web/variable/pretendardvariable-dynamic-subset.min.css" />
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;600;700&display=swap" />
<style>{css}</style>
</head>
<body>
<div id="root">
{folio_top}
{head_html}
<div class="code-main">
{"".join(blocks_html)}
{takeaway_html}
</div>
{folio_bot}
</div>
<script>
window.__measureHeight = function() {{
  var el = document.getElementById('root');
  var h = el ? Math.ceil(el.getBoundingClientRect().height) : 760;
  document.documentElement.setAttribute('data-render-height', String(h));
}};
if (document.fonts && document.fonts.ready) {{
  document.fonts.ready.then(window.__measureHeight);
}} else {{
  window.__measureHeight();
}}
</script>
</body>
</html>"""


def measure_clip_height(chrome: str, html_path: Path, width: int, wait_ms: int) -> int:
    cmd = [
        chrome,
        "--headless=new",
        "--disable-gpu",
        "--no-sandbox",
        "--hide-scrollbars",
        f"--window-size={width},2600",
        f"--virtual-time-budget={wait_ms}",
        "--dump-dom",
        html_path.resolve().as_uri(),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode == 0:
        m = re.search(r'data-render-height="(\d+)"', res.stdout)
        if m:
            h = int(m.group(1))
            if 120 <= h <= 4000:
                return h
    return 760


def screenshot_html(
    chrome: str,
    html_path: Path,
    png_path: Path,
    width: int,
    height: int,
    scale: int,
    wait_ms: int,
) -> tuple[int, int]:
    png_path.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        chrome,
        "--headless=new",
        "--disable-gpu",
        "--no-sandbox",
        "--hide-scrollbars",
        f"--window-size={width},{height}",
        f"--force-device-scale-factor={scale}",
        f"--virtual-time-budget={wait_ms}",
        f"--screenshot={png_path.resolve()}",
        html_path.resolve().as_uri(),
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    if res.returncode != 0 or not png_path.exists():
        raise RuntimeError(f"Chrome screenshot failed for {png_path.name}: {res.stderr}")
    return png_dimensions(png_path)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Render highlighted blog excerpts and code highlight cards to PNG."
    )
    parser.add_argument("--spec", required=True, help="Path to JSON spec (array or {items: [...]})")
    parser.add_argument("--out", required=True, help="Output directory for PNG files")
    parser.add_argument("--wait-ms", type=int, default=3500, help="Virtual time budget (ms)")
    args = parser.parse_args()

    raw = json.loads(Path(args.spec).read_text(encoding="utf-8"))
    items = raw["items"] if isinstance(raw, dict) else raw
    if not isinstance(items, list) or not items:
        print("Spec JSON must contain a non-empty list of highlight items", file=sys.stderr)
        return 1

    out_dir = Path(args.out)
    out_dir.mkdir(parents=True, exist_ok=True)
    chrome = find_chrome()

    with tempfile.TemporaryDirectory() as tmp:
        tmp_dir = Path(tmp)
        for idx, item in enumerate(items, start=1):
            filename = item.get("filename") or f"{idx:02d}_highlight.png"
            if not filename.endswith(".png"):
                filename += ".png"
            kind = item.get("type", "excerpt")
            fmt = item.get("format", "card" if kind == "code" else "clip")
            width = int(item.get("width", 1080 if fmt == "card" else 1200))

            if kind == "code":
                doc = render_code_html(item)
            elif kind == "excerpt":
                doc = render_excerpt_html(item)
            else:
                raise ValueError(f"Unsupported item type {kind!r} for {filename}")

            html_path = tmp_dir / f"{idx:02d}.html"
            html_path.write_text(doc, encoding="utf-8")

            if fmt == "card":
                height = int(item.get("height", 1350))
                scale = 1
            else:
                height = int(item.get("height") or measure_clip_height(chrome, html_path, width, args.wait_ms))
                scale = int(item.get("scale", 2))

            png_path = out_dir / filename
            actual_w, actual_h = screenshot_html(
                chrome, html_path, png_path, width, height, scale, args.wait_ms
            )
            size_kb = png_path.stat().st_size / 1024
            print(f"  ✓ {filename} ({kind}/{fmt}) -> {actual_w}x{actual_h}, {size_kb:.1f} KB")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
