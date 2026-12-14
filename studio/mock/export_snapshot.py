#!/usr/bin/env python3
"""Write the Studio as one self contained HTML report with a snapshot of the API.

The interface modules are joined into one classic script (each module becomes a function
scope), styles and fonts are inlined, and the snapshot travels in a JSON block the script reads
first. The content security policy is a meta element that allows the inline blocks by hash and
nothing else: no request leaves the file.

`asdd studio export` does the same in the runtime and is what a person uses; this script stays
for the mock, which has no runtime behind it.

Usage:
  python3 studio/mock/export_snapshot.py --mock --output report.html
  python3 studio/mock/export_snapshot.py --server http://127.0.0.1:18777 --output report.html
"""
import argparse
import base64
import hashlib
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
STUDIO = os.path.dirname(HERE)
DATA = os.path.join(HERE, "data")
ENTRY = "core/app.js"
STYLES = ["styles/tokens.css", "styles/reset.css", "styles/themes/light.css", "styles/themes/dark.css",
          "styles/layout.css", "styles/components.css", "styles/utilities.css"]

parser = argparse.ArgumentParser()
source = parser.add_mutually_exclusive_group(required=True)
source.add_argument("--mock", action="store_true", help="snapshot of studio/mock/data")
source.add_argument("--server", help="address of a running Studio to read the snapshot from")
parser.add_argument("--output", required=True)
args = parser.parse_args()

IMPORT_NAMED = re.compile(r"^import\s*\{([^}]*)\}\s*from\s*'([^']+)';\s*$", re.M)
IMPORT_ALL = re.compile(r"^import\s+\*\s+as\s+(\w+)\s+from\s*'([^']+)';\s*$", re.M)
IMPORT_BARE = re.compile(r"^import\s+'([^']+)';\s*$", re.M)
EXPORT_DECLARATION = re.compile(r"^export\s+((?:async\s+)?function\*?|const|let|class)\s+([A-Za-z0-9_$]+)", re.M)
EXPORT_LIST = re.compile(r"^export\s*\{([^}]*)\};?\s*$", re.M)


def read(relative):
    with open(os.path.join(STUDIO, relative), encoding="utf-8") as handle:
        return handle.read()


def resolve(base, specifier):
    return os.path.normpath(os.path.join(os.path.dirname(base), specifier)).replace(os.sep, "/")


def dependencies(relative, text):
    found = [m.group(2) for m in IMPORT_NAMED.finditer(text)]
    found += [m.group(2) for m in IMPORT_ALL.finditer(text)]
    found += [m.group(1) for m in IMPORT_BARE.finditer(text)]
    return [resolve(relative, item) for item in found]


def order_modules():
    ordered, state = [], {}

    def visit(relative, trail):
        if state.get(relative) == "done":
            return
        if state.get(relative) == "visiting":
            raise SystemExit(f"import cycle: {' -> '.join(trail + [relative])}")
        state[relative] = "visiting"
        for dependency in dependencies(relative, read(relative)):
            visit(dependency, trail + [relative])
        state[relative] = "done"
        ordered.append(relative)

    visit(ENTRY, [])
    return ordered


def transform(relative, text):
    names = []

    def named(match):
        target = resolve(relative, match.group(2))
        parts = []
        for item in match.group(1).split(","):
            item = item.strip()
            if not item:
                continue
            pieces = re.split(r"\s+as\s+", item)
            parts.append(pieces[0] if len(pieces) == 1 else f"{pieces[0]}: {pieces[1]}")
        return f"const {{ {', '.join(parts)} }} = __modules[{json.dumps(target)}];"

    def every(match):
        return f"const {match.group(1)} = __modules[{json.dumps(resolve(relative, match.group(2)))}];"

    def declaration(match):
        names.append(match.group(2))
        return f"{match.group(1)} {match.group(2)}"

    def listed(match):
        for item in match.group(1).split(","):
            item = item.strip()
            if item:
                pieces = re.split(r"\s+as\s+", item)
                names.append(f"{pieces[-1]}: {pieces[0]}" if len(pieces) == 2 else pieces[0])
        return ""

    text = IMPORT_NAMED.sub(named, text)
    text = IMPORT_ALL.sub(every, text)
    text = IMPORT_BARE.sub("", text)
    text = EXPORT_DECLARATION.sub(declaration, text)
    text = EXPORT_LIST.sub(listed, text)
    if re.search(r"^\s*(import|export)\b", text, re.M):
        raise SystemExit(f"{relative}: a module form the exporter does not know")
    return (f"__modules[{json.dumps(relative)}] = (() => {{\n{text}\nreturn {{ {', '.join(names)} }};\n}})();\n")


def bundle():
    parts = ["'use strict';",
             "globalThis.__ASDD_SNAPSHOT__ = JSON.parse(document.getElementById('asdd-snapshot').textContent);",
             "const __modules = {};"]
    parts += [transform(relative, read(relative)) for relative in order_modules()]
    return "\n".join(parts)


def data_url(relative, kind):
    with open(os.path.join(STUDIO, relative), "rb") as handle:
        return f"data:{kind};base64,{base64.b64encode(handle.read()).decode('ascii')}"


def style(relative):
    text = read(relative)
    return re.sub(r'url\("\.\./assets/fonts/([^"]+)"\)',
                  lambda match: f'url("{data_url("assets/fonts/" + match.group(1), "font/woff2")}")', text)


def digest(text):
    return "'sha256-" + base64.b64encode(hashlib.sha256(text.encode("utf-8")).digest()).decode("ascii") + "'"


# Snapshot sources
def snapshot_from_mock():
    with open(os.path.join(DATA, "routes.json"), encoding="utf-8") as handle:
        routes = json.load(handle)
    result = {}
    for endpoint, relative in routes.items():
        if endpoint in ("/api/v1/events", "/api/v1/session"):
            continue
        with open(os.path.join(DATA, relative), encoding="utf-8") as handle:
            result[endpoint] = json.load(handle)
    for scope in ("project", "plugin"):
        listing = result.get(f"/api/v1/documents?scope={scope}")
        for item in (listing or {}).get("documents", []):
            with open(os.path.join(DATA, "documents", scope, item["path"]), encoding="utf-8") as handle:
                text = handle.read()
            if item["path"].endswith(".md"):
                text = text[text.find("<"):] if "<" in text else ""
            result[f"/api/v1/documents/content?scope={scope}&path={item['path']}"] = text
    return result


def fetch(base, path, text=False):
    request = urllib.request.Request(base.rstrip("/") + path, headers={"Accept": "application/xml" if text else "application/json"})
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            body = response.read().decode("utf-8")
            return body if text else json.loads(body)
    except urllib.error.HTTPError as failure:
        if failure.code in (404, 405, 501):
            return None
        return json.loads(failure.read().decode("utf-8") or "{}") or None


def snapshot_from_server(base):
    result = {}

    def keep(path, text=False):
        value = fetch(base, path, text)
        if value is not None:
            result[path] = value
        return value

    for path in ("/api/v1/status", "/api/v1/metrics", "/api/v1/governance", "/api/v1/governance/questions", "/api/v1/hooks",
                 "/api/v1/gates", "/api/v1/capabilities", "/api/v1/skills", "/api/v1/agents", "/api/v1/workspace",
                 "/api/v1/environment", "/api/v1/glossary", "/api/v1/renderers", "/api/v1/audit"):
        keep(path)
    for demand in (keep("/api/v1/demands") or {}).get("demands", []):
        prefix = f"/api/v1/demands/{urllib.parse.quote(demand['id'])}"
        for suffix in ("", "/tasks", "/metrics", "/decisions", "/trace", "/checkpoint"):
            keep(prefix + suffix)
        for record in (keep(prefix + "/evidence") or {}).get("evidence", []):
            keep(f"{prefix}/evidence/{urllib.parse.quote(record['id'])}")
    for scope in ("project", "plugin"):
        for item in (keep(f"/api/v1/documents?scope={scope}") or {}).get("documents", []):
            value = fetch(base, f"/api/v1/documents/content?scope={scope}&path={urllib.parse.quote(item['path'], safe='/')}", True)
            if isinstance(value, str):
                result[f"/api/v1/documents/content?scope={scope}&path={item['path']}"] = value
    return result


LOOPBACK_HOSTS = ("127.0.0.1", "localhost", "::1")


def loopback_server(base):
    """Accept only the Studio of this machine over http, so no other scheme or host is read."""
    parsed = urllib.parse.urlsplit(base or "")
    if parsed.scheme != "http" or parsed.hostname not in LOOPBACK_HOSTS:
        raise SystemExit(f"--server must be http on the loopback address, for example http://127.0.0.1:47600, got {base!r}")
    return base


def main():
    snapshot = snapshot_from_mock() if args.mock else snapshot_from_server(loopback_server(args.server))
    script = bundle()
    light_styles = "\n".join(style(relative) for relative in STYLES if not relative.endswith("dark.css"))
    dark_style = style("styles/themes/dark.css")
    # The JSON block is data, never executed: it needs no hash. "</" is escaped so no string ends it.
    payload = json.dumps(snapshot, separators=(",", ":")).replace("</", "<\\/")
    policy = (f"default-src 'none'; script-src {digest(script)}; style-src {digest(light_styles)} {digest(dark_style)}; "
              "font-src data:; img-src data:; base-uri 'none'; form-action 'none'")
    page = read("index.html")
    page = re.sub(r'\s*<link rel="(stylesheet|preload|modulepreload|manifest)"[^>]*>', "", page)
    page = re.sub(r'\s*<script type="module"[^>]*></script>', "", page)
    page = page.replace('<link rel="icon" href="assets/icons/mark.svg" type="image/svg+xml">',
                        f'<link rel="icon" href="{data_url("assets/icons/mark.svg", "image/svg+xml")}">')
    page = page.replace('src="assets/icons/mark.svg"', f'src="{data_url("assets/icons/mark.svg", "image/svg+xml")}"')
    page = page.replace("<title>A-SDD Studio</title>", "<title>A-SDD Studio report</title>")
    head = (f'  <meta http-equiv="Content-Security-Policy" content="{policy}">\n'
            f"  <style>{light_styles}</style>\n"
            f'  <style media="(prefers-color-scheme: dark)" id="theme-dark">{dark_style}</style>\n')
    page = page.replace('<meta charset="utf-8">\n', '<meta charset="utf-8">\n' + head, 1)
    body = (f'  <script type="application/json" id="asdd-snapshot">{payload}</script>\n'
            f"  <script>{script}</script>\n</body>")
    page = page.replace("</body>", body, 1)
    with open(args.output, "w", encoding="utf-8") as handle:
        handle.write(page)
    print(f"{args.output}: {len(page) // 1024} KiB, {len(snapshot)} endpoints", file=sys.stderr)


if __name__ == "__main__":
    main()
