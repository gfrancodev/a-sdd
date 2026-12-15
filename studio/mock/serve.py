#!/usr/bin/env python3
"""DEVELOPMENT ONLY. Serve the Studio against the captured mock data.

It mirrors the real server where the contract is fixed: same headers, same error body, the
interface at every path without an extension, documents only when listed, writes only with the
session token. The runtime now serves every route; with --older-runtime the routes an earlier
runtime lacked (and every write) answer 404 STUDIO_ROUTE_UNKNOWN, to prove the views tolerate a
server that does not have an endpoint yet.

Usage:
  python3 studio/mock/serve.py [--port 18778] [--older-runtime] [--tick 0]
"""
import argparse
import json
import mimetypes
import os
import posixpath
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, unquote, urlsplit

HERE = os.path.dirname(os.path.abspath(__file__))
STUDIO = os.path.dirname(HERE)
DATA = os.path.join(HERE, "data")
TOKEN_HEADER = "X-ASDD-Token"
POLICY = ("default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; "
          "connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")

# Endpoints the runtime serves today (runtime/internal/presentation/studio/routes.go).
RUNTIME_PREFIXES = ("/api/v1/status", "/api/v1/demands", "/api/v1/metrics", "/api/v1/governance",
                    "/api/v1/hooks", "/api/v1/gates", "/api/v1/capabilities", "/api/v1/evaluations",
                    "/api/v1/documents", "/api/v1/glossary", "/api/v1/renderers", "/api/v1/session",
                    "/api/v1/events")
# Routes an earlier runtime lacked, kept to test tolerance of a missing endpoint.
NOT_IN_RUNTIME = ("/decisions", "/trace", "/checkpoint", "/api/v1/governance/questions", "/api/v1/skills",
                  "/api/v1/agents", "/api/v1/environment", "/api/v1/workspace", "/api/v1/audit",
                  "/api/v1/network", "/debug", "/api/v1/mcp")

parser = argparse.ArgumentParser()
parser.add_argument("--port", type=int, default=18778)
parser.add_argument("--older-runtime", dest="runtime_only", action="store_true",
                    help="answer 404 for the routes runtimes before 2026-12-14 did not serve")
parser.add_argument("--tick", type=float, default=0, help="seconds between replayed lifecycle events, 0 for none")
args = parser.parse_args()

with open(os.path.join(DATA, "routes.json"), encoding="utf-8") as handle:
    ROUTES = json.load(handle)

LOCK = threading.Lock()
MEMORY = {}


def load(relative):
    with LOCK:
        if relative not in MEMORY:
            with open(os.path.join(DATA, relative), encoding="utf-8") as handle:
                MEMORY[relative] = json.load(handle)
        return MEMORY[relative]


def session_token():
    return load("api/session.json")["token"]


def served_by_runtime(path):
    if any(marker in path for marker in NOT_IN_RUNTIME):
        return False
    return path.startswith(RUNTIME_PREFIXES)


class Handler(BaseHTTPRequestHandler):
    server_version = "asdd-studio-mock"

    def log_message(self, fmt, *values):
        return

    def headers_common(self, content, length=None, cache="no-store"):
        self.send_header("Content-Type", content)
        self.send_header("Content-Security-Policy", POLICY)
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("Cross-Origin-Opener-Policy", "same-origin")
        self.send_header("Cache-Control", cache)
        if length is not None:
            self.send_header("Content-Length", str(length))

    def answer(self, status, payload, content="application/json; charset=utf-8"):
        body = payload
        if isinstance(payload, str):
            body = payload.encode("utf-8")
        if not isinstance(body, bytes):
            body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.headers_common(content, len(body))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def fail(self, status, identifier, message, detail=""):
        self.answer(status, {"error": {"identifier": identifier, "code": 0, "message": message,
                                       "detail": detail, "severity": "error"}})

    # Static interface
    def asset(self, path):
        name = posixpath.normpath(unquote(path)).lstrip("/")
        if name in ("", "."):
            name = "index.html"
        if name == "mock" or name.startswith("mock/") or name.startswith(".."):
            return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)
        if not posixpath.splitext(name)[1]:
            name = "index.html"
        target = os.path.join(STUDIO, name)
        if not os.path.isfile(target):
            return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)
        with open(target, "rb") as handle:
            body = handle.read()
        kind = mimetypes.guess_type(target)[0] or "application/octet-stream"
        if target.endswith(".js"):
            kind = "text/javascript"
        if kind.startswith("text/") or kind.endswith("json") or kind.endswith("javascript"):
            kind += "; charset=utf-8"
        self.send_response(200)
        self.headers_common(kind, len(body), cache="no-cache")
        self.end_headers()
        self.wfile.write(body)

    def do_HEAD(self):
        self.do_GET()

    def do_GET(self):
        parts = urlsplit(self.path)
        path, query = parts.path, parse_qs(parts.query)
        if path in ("/healthz", "/readyz"):
            return self.answer(200, "ok", "text/plain; charset=utf-8")
        if not path.startswith("/api/"):
            return self.asset(path)
        if args.runtime_only and not served_by_runtime(path):
            return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)
        if path == "/api/v1/events":
            return self.events()
        if path == "/api/v1/documents":
            scope = (query.get("scope") or [""])[0]
            if scope not in ("project", "plugin"):
                return self.fail(400, "STUDIO_SCOPE_INVALID", "The scope is project or plugin.", scope)
            return self.answer(200, load(f"api/documents-{scope}.json"))
        if path == "/api/v1/documents/content":
            return self.document((query.get("scope") or [""])[0], (query.get("path") or [""])[0])
        # The comparison is the only route that selects by query: its answers are keyed with it.
        relative = ROUTES.get(f"{path}?{parts.query}" if path == "/api/v1/network/compare" else path)
        if relative is None:
            return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)
        payload = load(relative)
        if isinstance(payload, dict) and "error" in payload:
            return self.answer(409, payload)
        return self.answer(200, payload)

    def document(self, scope, path):
        if scope not in ("project", "plugin"):
            return self.fail(400, "STUDIO_SCOPE_INVALID", "The scope is project or plugin.", scope)
        listed = {item["path"] for item in load(f"api/documents-{scope}.json")["documents"]}
        if path not in listed:
            return self.fail(404, "STUDIO_DOCUMENT_NOT_FOUND", "The document is not listed.", path)
        target = os.path.join(DATA, "documents", scope, path)
        with open(target, "rb") as handle:
            body = handle.read()
        if target.endswith(".md"):
            text = body.decode("utf-8")
            # Only the XML body of a Markdown skill is served; text before it is dropped.
            body = text[text.find("<"):].encode("utf-8") if "<" in text else b""
        self.answer(200, body, "application/xml; charset=utf-8")

    def events(self):
        self.send_response(200)
        self.headers_common("text/event-stream")
        self.end_headers()
        backlog = load("api/events.json")["events"]
        index, sequence, last = 0, 10_000, time.monotonic()
        try:
            self.wfile.write(b": connected\n\n")
            self.wfile.flush()
            while True:
                time.sleep(1)
                now = time.monotonic()
                if args.tick and backlog and now - last >= args.tick:
                    item = dict(backlog[index % len(backlog)])
                    sequence += 1
                    item["sequence"] = sequence
                    item["at"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
                    self.wfile.write(f"event: lifecycle\ndata: {json.dumps(item)}\n\n".encode("utf-8"))
                    self.wfile.flush()
                    index, last = index + 1, now
                    continue
                if now - last >= 20:
                    self.wfile.write(b": keep-alive\n\n")
                    self.wfile.flush()
                    last = now
        except (BrokenPipeError, ConnectionResetError):
            return

    def do_POST(self):
        path = urlsplit(self.path).path
        if self.headers.get(TOKEN_HEADER) != session_token():
            return self.fail(403, "STUDIO_TOKEN_REQUIRED", "A write needs the session token.", path)
        length = min(int(self.headers.get("Content-Length") or 0), 64 << 10)
        try:
            body = json.loads(self.rfile.read(length) or b"{}")
        except ValueError:
            return self.fail(400, "STUDIO_BODY_INVALID", "The body is not JSON.", path)
        segments = path.strip("/").split("/")
        if args.runtime_only:
            return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)
        if len(segments) == 6 and segments[2:4] == ["governance", "questions"]:
            return self.question(segments[4], segments[5], body)
        if len(segments) == 7 and segments[2] == "demands" and segments[4] == "decisions" and segments[6] == "resolve":
            return self.resolve(segments[3], segments[5], body)
        return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", path)

    def question(self, identifier, action, body):
        catalog = load("api/questions.json")
        groups = ("ask", "later", "delegated_by_threshold", "deferred", "waiting", "others")
        with LOCK:
            item = next((q for group in groups for q in catalog[group] if q["id"] == identifier), None)
            if item is None:
                return self.fail(404, "QUESTION_NOT_FOUND", "The question does not exist.", identifier)
            if action not in ("answer", "delegate"):
                return self.fail(404, "STUDIO_ROUTE_UNKNOWN", "The route does not exist.", action)
            value = str(body.get("value", item["delegated"]["value"]))
            if not any(option["value"] == value for option in item["options"]) and not item.get("allow_custom"):
                return self.fail(422, "ANSWER_NOT_ALLOWED", "The value is not one of the options.", value)
            # Answered or delegated, the question leaves its group and its policy holds the value.
            status = {"answer": "confirmed", "delegate": "inferred"}[action]
            item.update(state="skip", reason="already answered", current_value=value, policy_status=status,
                        policy_layer=item["persistence"])
            for group in groups:
                catalog[group] = [q for q in catalog[group] if q["id"] != identifier]
            catalog["others"].append(item)
            catalog["open_questions"] = [q["id"] for q in catalog["ask"] + catalog["later"]]
            catalog["open_critical_questions"] = sum(1 for q in catalog["ask"] + catalog["later"] if q["severity"] == "critical")
        return self.answer(200, {"question": identifier, "policy": item["policy"], "value": value, "status": status,
                                 "layer": item["persistence"], "authority": "user"})

    def resolve(self, demand, identifier, body):
        relative = ROUTES.get(f"/api/v1/demands/{demand}/decisions")
        if relative is None:
            return self.fail(404, "DEMAND_NOT_FOUND", "The demand does not exist.", demand)
        register = load(relative)
        with LOCK:
            item = next((d for d in register["decisions"] if d["id"] == identifier), None)
            if item is None:
                return self.fail(404, "DECISION_NOT_FOUND", "The decision does not exist.", identifier)
            option = str(body.get("option", ""))
            if not any(alternative["id"] == option for alternative in item["alternatives"]):
                return self.fail(422, "DECISION_OPTION_UNKNOWN", "The option is not an alternative.", option)
            item.update(status="confirmed", selected=option, provisional=False, authority="user",
                        justification=str(body.get("rationale", "")) or item.get("justification", ""))
            register["open_critical_decisions"] = sum(1 for d in register["decisions"]
                                                      if d["status"] in ("unresolved", "conflicting") and d.get("severity") == "critical")
        return self.answer(200, item)


if __name__ == "__main__":
    server = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
    server.daemon_threads = True
    mode = {True: "older runtime", False: "full mock"}[args.runtime_only]
    print(f"A-SDD Studio mock ({mode}) at http://127.0.0.1:{args.port}/", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
