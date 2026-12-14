#!/usr/bin/env python3
"""DEVELOPMENT ONLY. Bring the mock answers to the shapes the runtime serves.

build_mock.py first wrote some endpoints in shapes assumed before the runtime served them. The
runtime now answers every route of docs/studio-api.md; this step rewrites those files to the
JSON of the matching command (--json), so the mock and the real server never disagree:

  governance/questions   asdd governance questions --all   (QuestionBatchResponse)
  demands/*/decisions    asdd decision list                (open_critical_decisions, register)
  demands/*/trace        asdd trace show                   (TraceResponse)
  demands/*/checkpoint   asdd checkpoint restore           (CheckpointResponse)
  agents                 asdd agent list
  skills                 asdd skill list                   (count)
  environment            asdd doctor                       (healthy, passed, warnings, failed, checks, harnesses)

Every conversion recognizes a file already converted and leaves it as it is.
"""
import glob
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
API = os.path.join(HERE, "data", "api")
SATISFIED = {"completed", "verified", "skipped"}
ASK_THRESHOLD = "critical"
BATCH_LIMIT = 5


def load(relative):
    with open(os.path.join(API, relative), encoding="utf-8") as handle:
        return json.load(handle)


def save(relative, value):
    with open(os.path.join(API, relative), "w", encoding="utf-8") as handle:
        json.dump(value, handle, indent=1)
        handle.write("\n")


def question_state(question):
    if question["status"] != "unresolved":
        return "skip"
    if question["severity"] == ASK_THRESHOLD:
        return "ask"
    return "delegate"


REASONS = {
    "ask": "critical questions are always asked",
    "delegate": "below the ask threshold, the agent applies the recommendation",
    "skip": "already answered",
}


def question(item):
    state = question_state(item)
    recommendation = dict(item.get("recommendation") or {})
    recommended = recommendation.get("option", "")
    recommended_value = next((option["value"] for option in item["options"] if option["id"] == recommended), "")
    recommendation.setdefault("value", recommended_value)
    recommendation.setdefault("source", "catalog")
    answer = item.get("answer") or {}
    return {
        "id": item["id"], "questionnaire": item["questionnaire"], "state": state, "reason": REASONS[state],
        "severity": item["severity"], "policy": item["policy"], "persistence": item["persistence"],
        "authority": item["authority"], "title": item["title"], "context": item["context"],
        "current_value": answer.get("value", recommended_value),
        "policy_status": {"unresolved": "default"}.get(item["status"], item["status"]),
        "policy_layer": answer.get("layer", "plugin"), "protected": False,
        "options": [{**option, "recommended": option["id"] == recommended} for option in item["options"]],
        "allow_custom": bool(item.get("allow_custom")), "recommendation": recommendation,
        "delegated": {"option": recommended, "value": recommended_value},
        "impact": [entry if isinstance(entry, dict) else {"policy": entry, "value": ""} for entry in item.get("impact", [])],
        "answer_command": f"asdd governance answer {item['id']} <option> --authority user",
    }


def batch(questions):
    groups = {"ask": [], "delegate": [], "defer": [], "wait": []}
    others = []
    for item in questions:
        groups.get(item["state"], others).append(item)
    open_questions = [item["id"] for item in groups["ask"]]
    return {
        "ask_threshold": ASK_THRESHOLD, "batch_limit": BATCH_LIMIT,
        "open_critical_questions": sum(1 for item in groups["ask"] if item["severity"] == "critical"),
        "open_critical_decisions": 0, "open_questions": open_questions, "open_decisions": [], "governance_gaps": [],
        "ask": groups["ask"][:BATCH_LIMIT], "later": groups["ask"][BATCH_LIMIT:],
        "delegated_by_threshold": groups["delegate"], "deferred": groups["defer"], "waiting": groups["wait"],
        "others": others,
    }


def questions():
    catalog = load("questions.json")
    if "ask" in catalog:
        return
    save("questions.json", batch([question(item) for item in catalog["questions"]]))


def decisions(relative):
    register = load(relative)
    if "open_critical_decisions" in register:
        return
    demand = register["demand"]
    save(relative, {"demand": demand, "register": f".sdd/demands/{demand}/decisions.xml", "total": register.get("total", 0),
                    "open_critical_decisions": register.get("critical_open", 0), "decisions": register.get("decisions", [])})


def trace_row(trace):
    links = {kind: [{"ref": link["ref"], "status": link.get("status", "")} for link in trace.get(kind, [])]
             for kind in ("tasks", "criteria", "evidence")}
    objective = trace.get("objective")
    objectives = [{"ref": objective["ref"]}] if objective else []
    missing = [text for empty, text in ((not objectives, "no objective is served"), (not links["tasks"], "no task implements it"),
                                        (not links["criteria"], "no acceptance criterion proves it")) if empty]
    missing += [f"{task['ref']} is {task['status']}" for task in links["tasks"] if task["status"] not in SATISFIED]
    missing += [f"{criterion['ref']} has no passing evidence on this revision" for criterion in links["criteria"] if criterion["status"] != "passed"]
    status = "verified" if not missing else trace.get("status", "pending")
    return {"requirement": trace["requirement"], "status": status, "objectives": objectives, **links, "missing": missing}


def trace(relative):
    matrix = load(relative)
    if "requirements" in matrix:
        return
    rows = [trace_row(item) for item in matrix.get("traces", [])]
    converted = {"demand": matrix["demand"], "revision": matrix.get("revision", ""), "unproven": sum(1 for row in rows if row["status"] != "verified"),
                 "requirements": rows}
    if not rows:
        converted["note"] = "the demand has no master specification, so it has no traceability matrix"
    save(relative, converted)


def checkpoint(relative):
    record = load(relative)
    if "next_action" in record:
        return
    leases = [{"task": item["task"], "owner": item["owner"], "expires_at": ""} for item in record.get("in_progress", [])]
    save(relative, {
        "demand": record["demand"], "sequence": record["sequence"], "state": record["state"], "workflow": record.get("workflow", ""),
        "phase": record.get("phase", ""), "revision": record.get("revision", ""), "created_at": record["created_at"],
        "harness": record.get("harness", ""), "next_action": record.get("next_step", ""), "open_tasks": record.get("open_tasks", 0),
        "open_decisions": 0, "open_questions": 0, "tasks": [{"id": item["task"], "state": "in-progress"} for item in record.get("in_progress", [])],
        "leases": leases, "notes": [f"{item['gate']}: {item['message']}" for item in record.get("blocking", [])],
    })


def agents():
    registry = load("agents.json")
    if "active" not in registry:
        return
    save("agents.json", {"agents": [{**agent, "registry": "plugin"} for agent in registry["agents"]]})


def skills():
    registry = load("skills.json")
    if "count" in registry:
        return
    save("skills.json", {"count": len(registry["skills"]), "skills": registry["skills"]})


def environment():
    diagnosis = load("environment.json")
    if "healthy" in diagnosis:
        return
    checks = []
    for check in diagnosis["checks"]:
        failed = check["status"] == "failed"
        status = {"passed": "passed", "failed": "failed"}.get(check["status"], "warning")
        kind = {True: "required tool", False: "optional tool"}[bool(check.get("required"))]
        found = check.get("found") or "not found on this machine"
        row = {"id": check["id"], "group": {"tool": "tools", "runtime": "tools", "quality": "tools", "security": "tools", "delivery": "tools"}.get(check["category"], check["category"]),
               "status": status, "blocking": failed and bool(check.get("required")), "observed": found}
        if check["category"] not in ("state", "governance"):
            row["observed"] = f"{kind}: {found}"
        if check.get("repair"):
            row["remedy"] = check["repair"]
        checks.append(row)
    # Without a harness record the runtime detects no harness, so neither does the mock.
    checks.append({"id": "harness.findings", "group": "harness", "status": "warning", "blocking": False,
                   "observed": "nothing was recorded yet", "remedy": "Run asdd discover --scope harness."})
    save("environment.json", {"healthy": not any(row["blocking"] for row in checks),
                              "passed": sum(1 for row in checks if row["status"] == "passed"),
                              "warnings": sum(1 for row in checks if row["status"] == "warning"),
                              "failed": sum(1 for row in checks if row["status"] == "failed"), "checks": checks,
                              "harnesses": [dict(harness, detected=False) for harness in diagnosis.get("harnesses", [])]})


def main():
    questions()
    for relative in glob.glob(os.path.join(API, "demands", "*", "decisions.json")):
        decisions(os.path.relpath(relative, API))
    for relative in glob.glob(os.path.join(API, "demands", "*", "trace.json")):
        trace(os.path.relpath(relative, API))
    for relative in glob.glob(os.path.join(API, "demands", "*", "checkpoint.json")):
        checkpoint(os.path.relpath(relative, API))
    agents()
    skills()
    environment()


if __name__ == "__main__":
    main()
