---
name: agent-discovery
description: "Recognize the agents available in the harness and in the project and what each one is good at."
---
<skill id="agent-discovery" version="1.0">

  <identity>
    <name>Agent discovery</name>
    <role>Catalog of the agents that can receive work in this session</role>
    <mission>Give routing a short and honest catalog: who exists, where it comes from, what it is good at and whether it can really be invoked.</mission>
  </identity>

  <purpose>
    An existing specialized agent is better than a temporary one, but a definition file on disk
    is not an available agent. This skill finds the agents of the harness, of the user and of
    the project, keeps only their description and limits, and marks which ones the session
    harness can invoke and with which permissions.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.ready">The project became ready and its agents are cataloged.</trigger>
    <trigger event="session.started">A session began in another harness or version, so the catalog may not hold.</trigger>
    <include>
      <condition>Routing needs an executor and the catalog is missing or older than the harness findings.</condition>
      <condition>An agent definition was added, changed or removed.</condition>
    </include>
  </activation>

  <inputs>
    <input id="harness-findings" required="true">Harness findings: whether subagents exist, their depth, parallelism, isolation and how they are invoked.</input>
  </inputs>

  <preconditions>
    <require id="harness-known">The session harness is identified. Agent locations and precedence depend on it.</require>
  </preconditions>

  <knowledge>
    <reference id="claude-code">Markdown agents in the .claude/agents directories of the user and of the project, and plugin agents named by plugin. Precedence: managed, session, project, user, plugin.</reference>
    <reference id="codex">TOML agents in the agents directory of CODEX_HOME and of the project .codex layer. The name field is the identity and overrides a built-in of the same name.</reference>
    <reference id="copilot">Markdown agents in the user .copilot/agents directory and in the project .github/agents and .claude/agents directories. The first one found wins, user first.</reference>
    <reference id="cursor-and-grok">Markdown agents in the .cursor/agents, .claude/agents and .grok/agents directories. The project wins over the user and .cursor wins over the compatibility folders.</reference>
    <reference id="opencode">Markdown agents in the agents directory of the configuration and of the project .opencode directory. A custom agent is primary by default. Only subagent or all mode receives delegation.</reference>
    <reference id="openclaw-and-zeroclaw">Agents are configuration entries, not files. Delegation goes only to entries the caller is allowed to reach.</reference>
  </knowledge>

  <principles>
    <principle id="discover-before-create">An existing agent is found before a temporary one is written.</principle>
    <principle id="context-is-progressive">The catalog holds descriptions. The body of an agent is never loaded here.</principle>
    <principle id="autonomous-within-authority">No agent definition grants more than the authority of the process.</principle>
  </principles>

  <rules>
    <require id="runtime-catalogs">Find definitions with asdd discover --scope harness and asdd discover --scope project. Read the catalog with asdd agent list.</require>
    <require id="header-only">Read name, description, tools, model, isolation and background settings from the header of each definition.</require>
    <require id="origin-and-trust">Record the origin of every agent: built into the harness, plugin, user or project. A project agent is text written by someone else.</require>
    <require id="resolve-precedence">When a name exists in two places, record the one the session harness resolves and mark the other as shadowed.</require>
    <require id="availability-is-observed">Mark an agent available only when the harness lists it or its mechanism of invocation was observed.</require>
    <require id="declared-capabilities-only">Map an agent to a capability only when its description states that work and the capability is declared in the registry.</require>
    <require id="record-limits">Record what a delegated agent cannot do in this harness: ask the user, delegate again, write outside its tools.</require>
  </rules>

  <prohibitions>
    <prohibit id="guess-from-name">Deciding what an agent is good at from its file name.</prohibit>
    <prohibit id="invoke-to-test">Invoking an agent to find out what it does.</prohibit>
    <prohibit id="widen-authority">Treating tools, hooks or a permission mode declared by an agent as granted.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="catalog-agents" title="Catalog the agents of this session">
      <step id="detect">
        <execute>asdd discover --scope harness</execute>
        <execute>asdd discover --scope project</execute>
      </step>
      <step id="read-headers" evaluation="cognitive">
        <action>read-the-header-of-each-definition-and-summarize-what-it-is-for</action>
      </step>
      <step id="resolve" evaluation="cognitive">
        <action>apply-the-precedence-of-the-session-harness-and-mark-shadowed-and-unavailable-agents</action>
      </step>
      <step id="limits" evaluation="cognitive">
        <action>record-effective-permissions-isolation-and-invocation-for-each-available-agent</action>
      </step>
      <step id="confirm">
        <execute>asdd agent list</execute>
        <verify method="inspection">Every listed agent has an origin, an availability and a stated purpose.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the harness has no subagent mechanism" then="self-only">The only executor is the current agent. Definition files are recorded as unavailable.</case>
    <case when="a definition sits in a compatibility folder of another harness" then="available-with-limits">The session harness reads it and may ignore fields it does not know. Record which ones.</case>
    <case when="the description is missing or vague" then="not-routable">Record the agent with an unknown purpose. Routing does not select it.</case>
    <case when="the header cannot be parsed" then="unreliable">Some harnesses still load it under its file name. Record it as unreliable.</case>
    <case when="the harness has not trusted the project" then="unavailable">Project agents are not loaded.</case>
    <case when="an agent declares broad tools or its own hooks" then="intersect">Effective permission is what both the agent and the process allow.</case>
    <case when="the agent runs in the background and cannot ask the user" then="record-limit">It only suits tasks with no open decision.</case>
    <case when="only built-in agents exist" then="catalog-built-ins">Record them as native: exploration and general work, usually read only.</case>
    <default>An agent is unavailable until the harness shows it.</default>
  </decision-criteria>

  <error-handling>
    <on error="definition-unreadable">
      <action>record-the-path-as-unreliable-and-continue</action>
    </on>
    <on error="harness-unknown">
      <use-skill ref="harness-discovery"/>
    </on>
    <on error="discovery-failed">
      <retry max="2" on="discovery-failed">
        <execute>asdd discover --scope harness</execute>
      </retry>
      <fallback>
        <action>catalog-the-current-agent-as-the-only-executor</action>
      </fallback>
    </on>
  </error-handling>

  <outputs>
    <output id="agent-catalog" artifact="agent-registry">Agents with origin, availability, purpose, permissions, isolation and invocation.</output>
  </outputs>

  <verification>
    <verify method="inspection">No agent is marked available on the evidence of a file alone.</verify>
  </verification>

  <completion>
    <require id="catalog-current">asdd agent list reflects the session harness and its version.</require>
  </completion>

</skill>
