#!/usr/bin/env python3
"""DEVELOPMENT ONLY. Rebuild studio/mock/data from a fixture project and the plugin sources.

Real endpoints are captured from the runtime (`asdd ... --json`). Endpoints whose commands do not
exist yet are derived from the XML sources and marked provisional in data/manifest.json.
Nothing here ships in the binary.

Usage:
  python3 studio/mock/build_mock.py --asdd /path/to/asdd --fixture /path/to/fixture \
      --home /path/to/asdd-home [--plugin-root .]
"""
import argparse
import glob
import json
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import xml.etree.ElementTree as ET


def refuse_declarations(data):
    """No plugin document declares a document type, so one that does is refused unparsed:
    no entity can be expanded (Semgrep use-defused-xml-parse, standard library only)."""
    if b"<!DOCTYPE" in data or b"<!ENTITY" in data:
        raise ET.ParseError("document type declarations are refused")
    return data


def xml_from_text(text):
    return ET.fromstring(refuse_declarations(text.encode("utf-8")))


def xml_from_file(path):
    with open(path, "rb") as handle:
        return ET.fromstring(refuse_declarations(handle.read()))


HERE = os.path.dirname(os.path.abspath(__file__))
DATA = os.path.join(HERE, "data")
PUBLIC_ROOT = "/work/fixture"

parser = argparse.ArgumentParser()
parser.add_argument("--asdd", required=True)
parser.add_argument("--fixture", required=True)
parser.add_argument("--home", required=True)
parser.add_argument("--plugin-root", default=os.path.abspath(os.path.join(HERE, "..", "..")))
args = parser.parse_args()
FIXTURE = os.path.abspath(args.fixture)
PLUGIN = os.path.abspath(args.plugin_root)
SDD = os.path.join(FIXTURE, ".sdd")
SCRATCH = os.path.dirname(FIXTURE)

routes = {}
manifest = []


def scrub(text):
    """Replace machine paths of the fixture with a neutral one."""
    text = text.replace(FIXTURE, PUBLIC_ROOT)
    return text.replace(SCRATCH, "/work").replace(os.path.expanduser("~"), "~")


def run(*command):
    environment = dict(os.environ, ASDD_HOME=args.home)
    # --json goes before a "--" separator, where the command still reads it as a flag.
    separator = command.index("--") if "--" in command else len(command)
    arguments = [*command[:separator], "--json", *command[separator:]]
    done = subprocess.run([args.asdd, "--project", FIXTURE, *arguments],
                          capture_output=True, text=True, env=environment, cwd=FIXTURE)
    if not done.stdout.strip():
        # A catalogued error is a real answer of the endpoint: keep it as the runtime printed it.
        try:
            return json.loads(scrub(done.stderr))
        except ValueError:
            raise SystemExit(f"asdd {' '.join(command)} printed nothing: {done.stderr}")
    return json.loads(scrub(done.stdout))


def write(relative, payload):
    target = os.path.join(DATA, relative)
    os.makedirs(os.path.dirname(target), exist_ok=True)
    with open(target, "w", encoding="utf-8") as handle:
        if isinstance(payload, str):
            handle.write(payload)
            return
        json.dump(payload, handle, indent=1, ensure_ascii=True)
        handle.write("\n")


def endpoint(url, relative, payload, source, provisional=False):
    write(relative, payload)
    routes[url] = relative
    manifest.append({"endpoint": url, "file": relative, "provisional": provisional, "source": source})


def text_of(node, name, default=""):
    child = node.find(name) if node is not None else None
    return " ".join((child.text or "").split()) if child is not None else default


def clean(value):
    return " ".join((value or "").split())


shutil.rmtree(DATA, ignore_errors=True)

# ---------------------------------------------------------------- real captures
status = run("status")
endpoint("/api/v1/status", "api/status.json", status, "asdd status --json")
demand_list = run("demand", "list")
endpoint("/api/v1/demands", "api/demands.json", demand_list, "asdd demand list --json")
demand_ids = [d["id"] for d in demand_list["demands"]]
capabilities = run("capability", "list")
endpoint("/api/v1/capabilities", "api/capabilities.json", capabilities, "asdd capability list --json")
endpoint("/api/v1/governance", "api/governance.json", run("governance", "show"), "asdd governance show --json")
endpoint("/api/v1/hooks", "api/hooks.json", run("hook", "list"), "asdd hook list --json")
endpoint("/api/v1/gates", "api/gates.json", run("gate", "list"), "asdd gate list --json")
endpoint("/api/v1/metrics", "api/metrics.json", run("metrics", "show", "--all"), "asdd metrics show --all --json")

views = {}
tasks_by_demand = {}
evidence_by_demand = {}
for demand in demand_ids:
    base = f"/api/v1/demands/{demand}"
    views[demand] = run("demand", "next", "--demand", demand)
    endpoint(base, f"api/demands/{demand}/view.json", views[demand], f"asdd demand next --demand {demand} --json")
    tasks_by_demand[demand] = run("task", "list", "--demand", demand)
    endpoint(f"{base}/tasks", f"api/demands/{demand}/tasks.json", tasks_by_demand[demand],
             f"asdd task list --demand {demand} --json")
    evidence_by_demand[demand] = run("evidence", "list", "--demand", demand)
    endpoint(f"{base}/evidence", f"api/demands/{demand}/evidence.json", evidence_by_demand[demand],
             f"asdd evidence list --demand {demand} --json")
    for entry in evidence_by_demand[demand].get("evidence", []):
        detail = run("evidence", "show", entry["id"], "--demand", demand)
        write(f"api/demands/{demand}/evidence/{entry['id']}.json", detail)
        routes[f"{base}/evidence/{entry['id']}"] = f"api/demands/{demand}/evidence/{entry['id']}.json"
    manifest.append({"endpoint": f"{base}/evidence/{{evidence}}", "file": f"api/demands/{demand}/evidence/*.json",
                     "provisional": False, "source": f"asdd evidence show <id> --demand {demand} --json"})
    metrics = run("metrics", "show", "--demand", demand)
    endpoint(f"{base}/metrics", f"api/demands/{demand}/metrics.json", (metrics.get("demands") or [metrics])[0],
             f"first item of asdd metrics show --demand {demand} --json")

# ---------------------------------------------------------------- documents
ARTIFACTS = [
    (r"^project\.xml$", "project-record"),
    (r"^capabilities\.xml$", "project-capabilities"),
    (r"^governance/.+\.xml$", "project-governance"),
    (r"^demands/[^/]+/demand\.xml$", "demand-record"),
    (r"^demands/[^/]+/decisions\.xml$", "decision-register"),
    (r"^demands/[^/]+/master\.xml$", "master-specification"),
    (r"^demands/[^/]+/tasks\.xml$", "task-graph"),
    (r"^demands/[^/]+/tasks/[^/]+/spec\.xml$", "task-specification"),
    (r"^demands/[^/]+/baseline\.xml$", "baseline"),
    (r"^demands/[^/]+/evidence/index\.xml$", "evidence-register"),
    (r"^demands/[^/]+/(tasks/[^/]+/)?verification\.xml$", "verification-record"),
    (r"^demands/[^/]+/traceability\.xml$", "traceability-matrix"),
    (r"^demands/[^/]+/checkpoint\.xml$", "checkpoint"),
]


def describe(scope, relative, text):
    root = xml_from_text(text)
    entry = {"path": relative, "root": root.tag}
    artifact = next((name for pattern, name in ARTIFACTS if re.match(pattern, relative)), None) if scope == "project" else None
    if artifact:
        entry["artifact"] = artifact
    title = root.findtext("metadata/title") or root.findtext("title") or root.findtext("identity/name") or root.findtext("name")
    title = clean(title) or root.get("title") or root.get("id") or relative
    task = re.search(r"/tasks/([^/]+)/", relative)
    if task:
        title = f"{task.group(1)} {root.tag}"
        entry["task"] = task.group(1)
    entry["title"] = title
    demand = re.match(r"^demands/([^/]+)/", relative)
    if demand:
        entry["demand"] = demand.group(1)
    return entry


project_documents = []
for folder, _, files in sorted(os.walk(SDD)):
    for name in sorted(files):
        if not name.endswith(".xml"):
            continue
        absolute = os.path.join(folder, name)
        relative = os.path.relpath(absolute, SDD)
        text = scrub(open(absolute, encoding="utf-8").read())
        write(f"documents/project/{relative}", text)
        project_documents.append(describe("project", relative, text))
endpoint("/api/v1/documents?scope=project", "api/documents-project.json", {"documents": project_documents},
         "fixture .sdd/ documents; listing shape from the contract", provisional=True)

PLUGIN_GLOBS = ["gates", "hooks", "governance/defaults", "governance/profiles", "registries"]
PLUGIN_FILES = ["glossary/index.xml", "glossary/decisions.xml", "glossary/security.xml",
                "questionnaires/onboarding/agents.xml", "questionnaires/onboarding/git.xml",
                "questionnaires/demand/architecture.xml", "protocol/index.xml"]
SKILLS = ["a-sdd", "verification", "evidence", "planning", "specification", "decision-refinement", "governance",
          "implementation", "commit-management", "security"]
plugin_documents = []
for group in PLUGIN_GLOBS:
    for folder, _, files in sorted(os.walk(os.path.join(PLUGIN, group))):
        for name in sorted(files):
            if not name.endswith(".xml"):
                continue
            absolute = os.path.join(folder, name)
            relative = os.path.relpath(absolute, PLUGIN)
            text = open(absolute, encoding="utf-8").read()
            try:
                plugin_documents.append(describe("plugin", relative, text))
            except ET.ParseError:
                continue
            write(f"documents/plugin/{relative}", text)
for relative in PLUGIN_FILES:
    absolute = os.path.join(PLUGIN, relative)
    if not os.path.exists(absolute):
        continue
    text = open(absolute, encoding="utf-8").read()
    plugin_documents.append(describe("plugin", relative, text))
    write(f"documents/plugin/{relative}", text)
for skill in SKILLS:
    absolute = os.path.join(PLUGIN, "skills", skill, "SKILL.md")
    if not os.path.exists(absolute):
        continue
    body = open(absolute, encoding="utf-8").read().split("---", 2)[-1].strip() + "\n"
    relative = f"skills/{skill}/SKILL.md"
    try:
        plugin_documents.append(describe("plugin", relative, body))
    except ET.ParseError:
        continue
    write(f"documents/plugin/{relative}", body)
endpoint("/api/v1/documents?scope=plugin", "api/documents-plugin.json", {"documents": plugin_documents},
         "plugin XML sources and the XML body of ten skills; listing shape from the contract", provisional=True)

# ---------------------------------------------------------------- glossary and renderers
elements, concepts = [], []
for name in sorted(os.listdir(os.path.join(PLUGIN, "glossary"))):
    if not name.endswith(".xml"):
        continue
    root = xml_from_file(os.path.join(PLUGIN, "glossary", name))
    for node in root.findall("element"):
        item = {"name": node.get("name"), "category": node.get("category", ""),
                "context": (node.get("context") or "").split(),
                "definition": text_of(node, "definition"), "semantics": text_of(node, "semantics"),
                "attributes": [{"name": a.get("name"), "type": a.get("type", ""),
                                "required": a.get("required") == "true", "description": clean(a.text)}
                               for a in node.findall("attributes/attribute")]}
        for extra in ("evaluation", "enforcement"):
            if node.find(extra) is not None:
                item[extra] = text_of(node, extra)
        if node.get("secret") == "true":
            item["secret"] = True
        elements.append(item)
    for node in root.findall("concept"):
        concepts.append({"id": node.get("id"), "category": node.get("category", ""),
                         "definition": text_of(node, "definition") or clean("".join(node.itertext()))})
endpoint("/api/v1/glossary", "api/glossary.json", {"elements": elements, "concepts": concepts},
         "glossary/*.xml; shape from the contract, plus evaluation and enforcement when present", provisional=True)

RENDERERS = [
    ("specification", "specification-document", "specifications"),
    ("demand", "demand-record", "specifications"),
    ("task-graph", "task-graph", "planning"),
    ("decision-register", "decision-register", "decisions"),
    ("decision", "decision-card", "decisions"),
    ("governance", "governance-document", "governance"),
    ("evidence-register", "evidence-register", "evidence"),
    ("verification", "verification-record", "evidence"),
    ("traceability", "traceability-matrix", "traceability"),
    ("baseline", "baseline-record", "audit"),
    ("checkpoint", "checkpoint-record", "audit"),
    ("hooks", "hook-registry", "hooks"),
    ("lifecycle", "lifecycle-events", "hooks"),
    ("gates", "gate-set", "gates"),
    ("gate", "gate-status", "gates"),
    ("glossary", "glossary-document", "glossary"),
    ("questionnaire", "questionnaire-document", "questionnaires"),
    ("capabilities", "capability-list", "environment"),
    ("capability-registry", "capability-list", "environment"),
    ("skill", "skill-document", "skills"),
    ("skill-registry", "registry-list", "skills"),
    ("agent-registry", "registry-list", "agents"),
    ("artifact-registry", "registry-list", "glossary"),
    ("project", "project-record", "projects"),
]
endpoint("/api/v1/renderers", "api/renderers.json",
         {"renderers": [{"element": e, "component": c, "view": v} for e, c, v in RENDERERS],
          "fallback": "generic-xml-tree"},
         "the mapping the interface needs; registries/renderers.xml is written by the owner of the registries",
         provisional=True)

# ---------------------------------------------------------------- provisional: questions
policies = {p["id"]: p for p in json.load(open(os.path.join(DATA, "api/governance.json")))["policies"]}
questions = []
for name in sorted(os.listdir(os.path.join(PLUGIN, "questionnaires", "onboarding"))):
    root = xml_from_file(os.path.join(PLUGIN, "questionnaires", "onboarding", name))
    for node in root.findall("question"):
        policy = policies.get(node.get("policy"), {})
        resolved = policy.get("status") in ("confirmed", "detected", "inferred", "delegated") and policy.get("layer") != "plugin"
        recommendation = node.find("recommendation")
        alternatives = node.find("alternatives")
        question = {
            "id": node.get("id"), "questionnaire": root.get("id"), "domain": root.get("domain"),
            "scope": root.get("scope"), "policy": node.get("policy"), "severity": node.get("severity"),
            "persistence": node.get("persistence"), "authority": node.get("authority"),
            "title": text_of(node, "title"), "context": text_of(node, "context"),
            "status": policy.get("status", "unresolved") if resolved else "unresolved",
            "allow_custom": alternatives is not None and alternatives.get("allow-custom") == "true",
            "options": [{"id": o.get("id"), "value": o.get("value"), "label": text_of(o, "label"),
                         "benefits": [clean(b.text) for b in o.findall("benefit")],
                         "trade_offs": [clean(t.text) for t in o.findall("trade-off")]}
                        for o in (alternatives.findall("option") if alternatives is not None else [])],
            "impact": [clean(r.text) for r in node.findall("impact/policy-ref")],
        }
        if recommendation is not None:
            question["recommendation"] = {"option": recommendation.get("option"),
                                          "strategy": recommendation.get("strategy"),
                                          "text": clean(recommendation.text)}
        if resolved:
            question["answer"] = {"value": policy["value"], "layer": policy["layer"],
                                  "authority": "user" if policy["status"] == "confirmed" else "agent"}
        questions.append(question)
SEVERITY = ["critical", "high", "medium", "low", "informational"]
questions.sort(key=lambda q: (SEVERITY.index(q["severity"]) if q["severity"] in SEVERITY else 9, q["id"]))
resolved_count = sum(1 for q in questions if q["status"] != "unresolved")
endpoint("/api/v1/governance/questions", "api/questions.json",
         {"total": len(questions), "resolved": resolved_count,
          "critical_open": sum(1 for q in questions if q["status"] == "unresolved" and q["severity"] == "critical"),
          "questions": questions},
         "questionnaires/onboarding/*.xml joined with the real policy status of the fixture", provisional=True)

# ---------------------------------------------------------------- provisional: decisions, trace, checkpoint
RESOLVED_DECISION = ("confirmed", "delegated", "detected", "inferred", "not-applicable")


def read_xml(relative):
    path = os.path.join(SDD, relative)
    return xml_from_file(path) if os.path.exists(path) else None


def criteria_status(demand):
    """Criterion id -> verification entry, from the verification records of the demand and its tasks."""
    found = {}
    base = os.path.join(SDD, "demands", demand)
    records = [os.path.join(base, "verification.xml")]
    tasks_dir = os.path.join(base, "tasks")
    if os.path.isdir(tasks_dir):
        records += [os.path.join(tasks_dir, t, "verification.xml") for t in sorted(os.listdir(tasks_dir))]
    for record in records:
        if not os.path.exists(record):
            continue
        root = xml_from_file(record)
        for node in root.findall("criterion"):
            key = (root.get("task") or "", node.get("id"))
            found[key] = {"status": node.get("status"), "method": text_of(node, "method"),
                          "evidence": [e.get("ref") for e in node.findall("evidence")],
                          "notes": text_of(node, "notes"), "revision": root.get("revision")}
    return found


for demand in demand_ids:
    base = f"/api/v1/demands/{demand}"
    register = read_xml(f"demands/{demand}/decisions.xml")
    decisions = []
    for node in (register.findall("decision") if register is not None else []):
        selected = node.find("selected")
        decisions.append({
            "id": node.get("id"), "domain": node.get("domain"), "severity": node.get("severity"),
            "status": node.get("status"), "authority": node.get("authority"),
            "title": text_of(node, "title"), "context": text_of(node, "context"),
            "alternatives": [{"id": a.get("id"), "name": text_of(a, "name"),
                              "benefits": [clean(b.text) for b in a.findall("benefit")],
                              "trade_offs": [clean(t.text) for t in a.findall("trade-off")]}
                             for a in node.findall("alternatives/alternative")],
            "selected": selected.get("ref") if selected is not None else None,
            "provisional": selected is not None and selected.get("provisional") == "true",
            "justification": text_of(node, "justification"),
            "evidence": [clean(e.text) for e in node.findall("evidence")],
            "affects": {"tasks": [t.get("id") for t in node.findall("affects/task-ref")],
                        "policies": [clean(p.text) for p in node.findall("affects/policy-ref")]},
        })
    decisions.sort(key=lambda d: (d["status"] in RESOLVED_DECISION, SEVERITY.index(d["severity"]), d["id"]))
    endpoint(f"{base}/decisions", f"api/demands/{demand}/decisions.json",
             {"demand": demand, "total": len(decisions),
              "resolved": sum(1 for d in decisions if d["status"] in RESOLVED_DECISION),
              "critical_open": sum(1 for d in decisions if d["status"] not in RESOLVED_DECISION and d["severity"] == "critical"),
              "decisions": decisions},
             f".sdd/demands/{demand}/decisions.xml of the fixture", provisional=True)

    master = read_xml(f"demands/{demand}/master.xml")
    record = read_xml(f"demands/{demand}/demand.xml")
    statuses = criteria_status(demand)
    task_states = {t["id"]: t["state"] for t in tasks_by_demand[demand].get("tasks", [])}
    evidence_status = {e["id"]: e["status"] for e in evidence_by_demand[demand].get("evidence", [])}
    traces = []
    if master is not None:
        graph = read_xml(f"demands/{demand}/tasks.xml")
        objectives = {o.get("id"): clean(o.text) for o in master.findall("objectives/objective")}
        planned = {}
        for task in graph.iter("task"):
            for reference in task.findall("requirements/requirement-ref"):
                planned.setdefault(reference.get("id"), []).append(task.get("id"))
        for requirement in master.findall("requirements/*/requirement"):
            identifier = requirement.get("id")
            criteria = [c for c in master.findall("acceptance-criteria/criterion")
                        if identifier in (c.get("requirement") or "").split()]
            task_links = [{"ref": t, "status": task_states.get(t, "pending")} for t in planned.get(identifier, [])]
            criterion_links, evidence_links = [], []
            for criterion in criteria:
                entry = statuses.get(("", criterion.get("id")), {"status": "not-verified", "evidence": []})
                criterion_links.append({"ref": criterion.get("id"), "status": entry["status"], "text": clean(criterion.text)})
                evidence_links += [{"ref": e, "status": evidence_status.get(e, "")} for e in entry["evidence"]]
            state = "pending"
            if not task_links and not criterion_links:
                state = "uncovered"
            if criterion_links and all(c["status"] == "passed" for c in criterion_links):
                state = "verified"
            if any(c["status"] == "failed" for c in criterion_links):
                state = "failed"
            trace = {"requirement": identifier, "text": clean(requirement.text), "status": state,
                     "tasks": task_links, "criteria": criterion_links, "evidence": evidence_links}
            if requirement.get("objective"):
                trace["objective"] = {"ref": requirement.get("objective"),
                                      "text": objectives.get(requirement.get("objective"), "")}
            traces.append(trace)
    criteria = []
    for node in (record.findall("acceptance-criteria/criterion") if record is not None else []):
        entry = next((v for (task, key), v in sorted(statuses.items(), reverse=True) if key == node.get("id")),
                     {"status": "not-verified", "evidence": [], "method": "", "notes": "no evidence on the current revision"})
        item = {"ref": node.get("id"), "text": clean(node.text), "status": entry["status"],
                "method": entry.get("method", ""), "notes": entry.get("notes", ""),
                "evidence": [{"ref": e, "status": evidence_status.get(e, "")} for e in entry["evidence"]]}
        if node.get("capability"):
            item["capability"] = node.get("capability")
        criteria.append(item)
    endpoint(f"{base}/trace", f"api/demands/{demand}/trace.json",
             {"demand": demand, "revision": views[demand].get("revision", ""),
              "objective": views[demand]["demand"].get("objective", ""), "criteria": criteria, "traces": traces},
             "master.xml, tasks.xml, demand.xml and the verification records of the fixture; mirrors traceability.xsd",
             provisional=True)

    view = views[demand]
    leases = view.get("leases") or []
    failing = [{"gate": g["id"], "check": c["id"], "message": c["message"]}
               for g in view.get("exit_gates") or [] for c in g["checks"] if c["status"] == "failed"]
    endpoint(f"{base}/checkpoint", f"api/demands/{demand}/checkpoint.json",
             {"demand": demand, "sequence": 1, "state": view["demand"]["state"], "workflow": view.get("workflow", ""),
              "phase": (view.get("phase") or {}).get("id", ""), "open_tasks": view.get("open_tasks", 0),
              "revision": next((e["revision"] for e in evidence_by_demand[demand].get("evidence", [])), ""),
              "created_at": next((e["started_at"] for e in evidence_by_demand[demand].get("evidence", [])), ""),
              "harness": "claude-code",
              "next_step": "resolve the failing checks, then run asdd demand advance" if failing else
                           "run asdd demand next and follow the phase",
              "in_progress": [{"task": lease["task"], "owner": lease["owner"]} for lease in leases],
              "blocking": failing},
             "derived from the real demand view and the checkpoint attributes of the glossary", provisional=True)

# ---------------------------------------------------------------- provisional: skills, agents
registry = xml_from_file(os.path.join(PLUGIN, "registries", "skills.xml"))
endpoint("/api/v1/skills", "api/skills.json",
         {"skills": [{"id": s.get("id"), "path": s.get("path"), "category": s.get("category", ""),
                      "visibility": s.get("visibility", ""), "when": s.get("when", ""),
                      "description": text_of(s, "description"),
                      "keywords": [clean(k.text) for k in s.findall("keywords/keyword")]}
                     for s in registry.findall("skill")]},
         "registries/skills.xml", provisional=True)
registry = xml_from_file(os.path.join(PLUGIN, "registries", "agents.xml"))
lease_owners = {}
for demand, view in views.items():
    for lease in view.get("leases") or []:
        lease_owners.setdefault(lease["owner"], []).append({"demand": demand, "task": lease["task"],
                                                            "expires_at": lease["expires_at"]})
endpoint("/api/v1/agents", "api/agents.json",
         {"agents": [{"id": a.get("id"), "type": a.get("type", ""), "path": a.get("path", ""),
                      "origin": a.get("origin", ""), "description": text_of(a, "description"),
                      "capabilities": [clean(c.text) for c in a.findall("capabilities/capability")]}
                     for a in registry.findall("agent")],
          "active": [{"owner": owner, "leases": held} for owner, held in sorted(lease_owners.items())]},
         "registries/agents.xml plus the lease owners of the real demand views", provisional=True)

# ---------------------------------------------------------------- provisional: workspace, environment


def shell(*command, cwd=FIXTURE):
    done = subprocess.run(command, capture_output=True, text=True, cwd=cwd)
    return done.stdout.strip() if done.returncode == 0 else ""


protected = (policies.get("git.protected-branches", {}).get("value") or "").split()
current = shell("git", "branch", "--show-current")
branches = []
for line in shell("git", "for-each-ref", "--format=%(refname:short)|%(objectname:short)|%(upstream:short)", "refs/heads").splitlines():
    name, revision, upstream = line.split("|")
    demand = re.search(r"(DEMAND-\d+)", name)
    task = re.search(r"task-(\d+)", name)
    branches.append({"name": name, "revision": revision, "upstream": upstream or None, "ahead": 0, "behind": 0,
                     "current": name == current, "protected": name in protected,
                     "origin": "adopted" if name == current else "created",
                     "demand": demand.group(1) if demand else None,
                     "task": f"TASK-{task.group(1)}" if task else None})
worktrees = []
block = {}
for line in shell("git", "worktree", "list", "--porcelain").splitlines() + [""]:
    if line.startswith("worktree "):
        block = {"path": scrub(line[9:])}
    if line.startswith("HEAD "):
        block["revision"] = line[5:12]
    if line.startswith("branch "):
        block["branch"] = line[7:].replace("refs/heads/", "")
    if not line and block:
        linked = next((b for b in branches if b["name"] == block.get("branch")), {})
        owner = next((o for o, held in lease_owners.items()
                      if any(h["task"] == linked.get("task") and h["demand"] == linked.get("demand") for h in held)), None)
        block.update({"main": block["path"] == PUBLIC_ROOT, "demand": linked.get("demand"), "task": linked.get("task"),
                      "owner": owner, "tree_state": "dirty" if block["path"] == PUBLIC_ROOT else "clean",
                      "state": "active"})
        worktrees.append(block)
        block = {}
changed = [line[3:] for line in shell("git", "status", "--porcelain").splitlines() if len(line) > 3]
upstream = shell("git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
endpoint("/api/v1/workspace", "api/workspace.json",
         {"repository": True, "root": PUBLIC_ROOT, "branch": current, "head": shell("git", "rev-parse", "HEAD"),
          "upstream": upstream, "ahead": 0, "behind": 0, "dirty": bool(changed), "changed": changed, "remote": "",
          "worktrees": [{"path": tree["path"], "branch": tree.get("branch", ""), "head": tree.get("revision", ""),
                         "main": tree["main"], "registered": not tree["main"],
                         "owner": tree["owner"] or ("project" if tree["main"] else ""),
                         "dirty": tree["main"] and bool(changed), "changed_files": len(changed) if tree["main"] else 0,
                         "locked": False, "prunable": False, "stale": False} for tree in worktrees],
          "open_resources": [], "missing_resources": []},
         "shape of asdd workspace status --json (served by the runtime); values from the fixture's git")


def probe(identifier, category, required, *command):
    path = shutil.which(command[0])
    output = ""
    if path:
        done = subprocess.run(command, capture_output=True, text=True)
        lines = (done.stdout or done.stderr).strip().splitlines()
        output = lines[0] if lines else ""
    check = {"id": identifier, "category": category, "required": required,
             "status": "passed" if path else ("failed" if required else "skipped"),
             "found": output, "path": scrub(path or "")}
    if not path:
        check["message"] = f"{command[0]} is not on the PATH"
        check["repair"] = f"install {command[0]} or configure a provider for the capabilities that need it"
    return check


checks = [probe("tool.git", "tool", True, "git", "--version"),
          probe("tool.go", "runtime", False, "go", "version"),
          probe("tool.node", "runtime", False, "node", "--version"),
          probe("tool.python", "runtime", False, "python3", "--version"),
          probe("tool.gofmt", "quality", False, "gofmt", "-h"),
          probe("tool.golangci-lint", "quality", False, "golangci-lint", "--version"),
          probe("tool.gitleaks", "security", False, "gitleaks", "version"),
          probe("tool.trivy", "security", False, "trivy", "--version"),
          probe("tool.gh", "delivery", False, "gh", "--version")]
for check in checks:
    if check["id"] == "tool.gofmt" and check["path"]:
        check["found"] = "gofmt on the PATH"
checks.append({"id": "state.store", "category": "state", "required": True, "status": "passed",
               "found": ".sdd/state/asdd.db", "path": ""})
checks.append({"id": "governance.compiles", "category": "governance", "required": True,
               "status": "passed" if status["project"]["governance_valid"] else "failed",
               "found": status["project"]["governance_hash"][:12], "path": ""})
HARNESS_BINARIES = {"antigravity": "agy", "claude-code": "claude", "codex": "codex", "copilot": "copilot", "cursor": "cursor-agent",
                    "grok-build": "grok", "opencode": "opencode", "openclaw": "openclaw", "zeroclaw": "zeroclaw"}
harnesses = []
for descriptor in sorted(glob.glob(os.path.join(PLUGIN, "adapters", "*", "adapter.xml"))):
    adapter = xml_from_file(descriptor)
    identifier = adapter.findtext("identity/harness")
    compatibility = adapter.find("compatibility")
    capabilities = adapter.findall("capabilities/capability")
    harnesses.append({"id": identifier, "name": adapter.findtext("identity/name"),
                      "detected": bool(shutil.which(HARNESS_BINARIES.get(identifier, identifier))),
                      "integration": compatibility.get("level"), "verification": compatibility.get("verification"),
                      "enforces": [item.get("id") for item in capabilities if item.get("supported") == "true"],
                      "missing": [item.get("id") for item in capabilities if item.get("supported") != "true"],
                      "limitations": [" ".join((item.text or "").split()) for item in adapter.findall("limitations/limitation")]})
endpoint("/api/v1/environment", "api/environment.json",
         {"compatibility": {"level": "full" if all(c["status"] != "failed" for c in checks) else "degraded",
                            "summary": f"{sum(1 for c in checks if c['status'] == 'passed')} of {len(checks)} checks passed"},
          "machine": {"os": sys.platform, "arch": os.uname().machine, "shell": os.path.basename(os.environ.get("SHELL", ""))},
          "checks": checks, "harnesses": harnesses},
         "real probes of this machine (tool --version); shape assumed", provisional=True)

# ---------------------------------------------------------------- provisional: audit and the event backlog
database = sqlite3.connect(f"file:{os.path.join(SDD, 'state', 'asdd.db')}?mode=ro", uri=True)
events = [{"sequence": s, "event": e, "demand": d, "task": t, "at": at} if t else
          {"sequence": s, "event": e, "demand": d, "at": at}
          for s, e, d, t, at in database.execute("select sequence, event, demand, task, at from event_log order by sequence")]
write("api/events.json", {"events": events})
manifest.append({"endpoint": "/api/v1/events", "file": "api/events.json", "provisional": False,
                 "source": "event_log of the fixture state store, replayed by the mock as the backlog of the stream"})
transitions = []
for sequence, entity, scope, identifier, origin, target, name, actor, at in database.execute(
        "select sequence, entity, scope, id, from_state, to_state, transition, actor, at from transition_log order by sequence"):
    row = {"sequence": sequence, "entity": entity, "id": identifier, "from": origin, "to": target,
           "transition": name, "actor": actor, "at": at}
    row["demand"] = scope if entity == "task" else identifier
    transitions.append(row)
endpoint("/api/v1/audit", "api/audit.json",
         {"transitions": sorted(transitions, key=lambda row: -row["sequence"]),
          "events": sorted(events, key=lambda row: -row["sequence"])},
         "shape of asdd audit --json (served by the runtime): transition_log and event_log, newest first")

# ---------------------------------------------------------------- network captures and debug sessions
captures = run("har", "list")
endpoint("/api/v1/network/captures", "api/network/captures.json", captures, "asdd har list --json")
capture_ids = [capture["id"] for capture in captures.get("captures", [])]
for capture in capture_ids:
    base = f"/api/v1/network/captures/{capture}"
    endpoint(base, f"api/network/{capture}/summary.json", run("har", "summary", "--", capture), f"asdd har summary {capture} --json")
    selection = run("har", "query", "--limit=500", "--", capture)
    endpoint(f"{base}/requests", f"api/network/{capture}/requests.json", selection, f"asdd har query --limit=500 {capture} --json")
    endpoint(f"{base}/waterfall", f"api/network/{capture}/waterfall.json", run("har", "waterfall", "--", capture), f"asdd har waterfall {capture} --json")
    for request in selection.get("requests", []):
        endpoint(f"{base}/requests/{request['id']}", f"api/network/{capture}/requests/{request['id']}.json",
                 run("har", "request", "--", capture, request["id"]), f"asdd har request {capture} {request['id']} --json")
for before in capture_ids:
    for after in capture_ids:
        if before != after:
            endpoint(f"/api/v1/network/compare?before={before}&after={after}", f"api/network/compare-{before}-{after}.json",
                     run("har", "compare", "--", before, after), f"asdd har compare {before} {after} --json")
endpoint("/api/v1/debug/strategies", "api/debug/strategies.json", run("debug", "strategy"), "asdd debug strategy --json")
for demand in demand_ids:
    sessions = run("debug", "list", "--demand", demand)
    endpoint(f"/api/v1/demands/{demand}/debug", f"api/demands/{demand}/debug.json", sessions, f"asdd debug list --demand {demand} --json")
    for session in sessions.get("sessions", []):
        endpoint(f"/api/v1/demands/{demand}/debug/{session['id']}", f"api/demands/{demand}/debug/{session['id']}.json",
                 run("debug", "show", "--demand", demand, "--", session["id"]), f"asdd debug show --demand {demand} {session['id']} --json")

endpoint("/api/v1/session", "api/session.json",
         {"token": "mock-session-token", "project": status["project"]["name"], "version": open(os.path.join(PLUGIN, "VERSION")).read().strip()},
         "shape from the contract; the token is a fixed development value", provisional=True)

write("routes.json", routes)
write("manifest.json", {"note": "DEVELOPMENT ONLY. Mock of the Studio API built by studio/mock/build_mock.py.",
                        "endpoints": manifest})
size = sum(os.path.getsize(os.path.join(folder, name)) for folder, _, files in os.walk(DATA) for name in files)
print(f"{len(routes)} routes, {len(project_documents)} project documents, {len(plugin_documents)} plugin documents, "
      f"{len(questions)} questions, {len(events)} events, {len(transitions)} transitions, {size // 1024} KiB")

# The runtime now serves every route; bring the answers written above to its exact shapes.
import runtime_shapes  # noqa: E402

runtime_shapes.main()
