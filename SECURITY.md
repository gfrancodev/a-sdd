# Security

## Reporting a vulnerability

Use the private vulnerability reporting of the repository (Security tab, "Report a vulnerability"). Do not open a public issue and do not include secrets or personal data in the report. You will get an answer with the next step and, when the report is confirmed, a fix and a credit if you want one.

## What the runtime protects

A-SDD runs next to a coding agent, so the threat model is an agent that is wrong, or that was manipulated by content it read.

- **Guards before a tool runs.** Commands and file accesses are judged against the patterns in `policies/permissions.xml` and `policies/secret-protection.xml`: force pushes, history rewrites, removal of the repository or of the state, reading of secret files, writes to the runtime state, to the evidence and to the compiled governance. A denial cannot be turned off by a project.
- **Protected policies.** Policies that grant the agent authority (push, merge, deploy, publish, production data, secrets) change only with the authority of the owner. A command that claims that authority makes the harness ask the human.
- **Evidence bound to the revision.** A gate accepts only evidence observed on the current content of the working tree. Changing a file after verification invalidates it.
- **Redaction.** Output of every command passes through the secret firewall before it is stored.
- **No shell.** Commands run as argument vectors with a scrubbed environment, a timeout and bounded output.
- **Bounded queries.** The query engine reads only declared collections, with limits on result size and no access to external entities or to files outside the collection.
- **Local Studio.** The Studio listens on the loopback interface only, serves a strict content security policy and requires a session token for any request that changes state.

## What it does not protect

- It does not sandbox the agent. A harness without hooks, or with hooks disabled, is governed only by what the agent chooses to follow. `asdd doctor` reports the enforcement level of the harness in use.
- It does not replace code review, dependency review or secret scanning in the pipeline. It runs them when the project has them and records when it does not.

## Supported versions

Until 1.0 only the latest release receives fixes.
