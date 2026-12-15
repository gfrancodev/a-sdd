---
name: harness-discovery
description: "Recognize the harness in use, its version, its extension points and what it can enforce."
---
<skill id="harness-discovery" version="1.0">

  <identity>
    <name>Harness discovery</name>
    <role>Recognition of the agent platform that runs this session</role>
    <mission>Record which harness is really in use and which controls it can enforce, so the process never assumes a capability that is not there.</mission>
  </identity>

  <purpose>
    The same project is opened in different harnesses, and each one offers different skills,
    agents, hooks and isolation. This skill separates the harness of the session from the ones
    that are merely installed, records the extension points that were observed and states what
    the runtime cannot enforce here.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">A project is being recognized and the harness scope follows the machine scope.</trigger>
    <trigger event="session.started">A session began in a harness or a version that differs from the recorded one.</trigger>
    <include>
      <condition>The doctor reports a harness integration failure.</condition>
    </include>
  </activation>

  <inputs>
    <input id="machine-findings" required="true">Machine findings, which list the harness binaries that run.</input>
    <input id="harness-findings" required="false">Harness findings of an earlier session, with the version they were taken on.</input>
  </inputs>

  <knowledge>
    <reference id="antigravity">One configuration home, .gemini/config, for the app, the command line agy and the IDE, and .agents in the workspace. Probe with agy plugin list in JSON. Hooks block before a tool call and at stop, and a hook that fails or times out lets the action through.</reference>
    <reference id="claude-code">Session markers CLAUDECODE and CLAUDE_CODE_SESSION_ID. Configuration in the .claude directories. Hooks block tool calls. Subagents nest three layers and can run in worktrees.</reference>
    <reference id="codex">Configuration under CODEX_HOME. Probe with codex features list. Hooks stay inactive until trusted in the harness, an untrusted project skips its .codex layer and delegation depth is one.</reference>
    <reference id="copilot">Configuration under COPILOT_HOME. Probe with copilot plugin list and copilot skill list in JSON. A crashed tool guard denies the call and a timed out one lets it through.</reference>
    <reference id="cursor">Configuration in the .cursor directories. Probe with cursor-agent inspect in JSON. A hook fails closed only when it is configured to.</reference>
    <reference id="grok-build">Two surfaces with different hook formats. The terminal reads the .grok directories, probes with grok inspect in JSON, blocks only before a tool call and at prompt submission and needs project hooks trusted.</reference>
    <reference id="opencode">Probe with opencode debug paths. Hooks exist only as plugin code in the process, not as scripts. Delegation depth is one.</reference>
    <reference id="openclaw">State in the .openclaw directory. Typed plugin hooks can block, file based hooks only observe. Agents are configuration entries.</reference>
    <reference id="zeroclaw">State in the .zeroclaw directory, which can exist without the runtime installed. Hooks are compiled in, so a plugin enforces nothing.</reference>
  </knowledge>

  <principles>
    <principle id="adapters-only-translate">A missing extension point is recorded as missing. It is never simulated.</principle>
    <principle id="unknown-mandatory-control-blocks">A control that depends on an extension point that was not observed cannot be assumed to run.</principle>
    <principle id="secrets-stay-outside-context">Harness credential files are never opened.</principle>
  </principles>

  <rules>
    <require id="runtime-records">Produce findings with asdd discover --scope harness.</require>
    <require id="session-not-installation">Identify the harness of the session from what its own process exposes. An installed binary or a configuration directory only proves installation.</require>
    <require id="observe-each-point">Record skills, subagents and their depth, parallel execution, native hooks and which events block, external tool servers, worktree isolation and background execution, each as observed or not observed.</require>
    <require id="prefer-native-probe">When the harness has a machine readable probe, use it instead of parsing its files.</require>
    <require id="state-enforcement">State which lifecycle events reach the runtime and which guards are only advisory in this harness.</require>
    <require id="version-bound">Bind findings to the harness version. A new version means a new discovery.</require>
  </rules>

  <prohibitions>
    <prohibit id="credential-read">Reading authentication files or account state of any harness, or logging the commands and addresses of its tool servers.</prohibit>
    <prohibit id="assumed-parity">Assuming that an extension point of one harness or surface exists in another.</prohibit>
    <prohibit id="harness-config-write">Changing harness settings, trust or hooks from this skill.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="recognize-harness" title="Recognize the harness of this session">
      <step id="detect">
        <execute>asdd discover --scope harness</execute>
      </step>
      <step id="identify" evaluation="cognitive">
        <action>confirm-the-session-harness-and-its-version-from-what-the-process-exposes</action>
      </step>
      <step id="observe" evaluation="cognitive">
        <action>mark-each-extension-point-as-observed-or-not-observed</action>
      </step>
      <step id="bindings">
        <execute>asdd hook list</execute>
        <action evaluation="cognitive">list-the-lifecycle-events-without-a-native-binding-in-this-harness</action>
      </step>
      <step id="prove">
        <execute>asdd doctor</execute>
        <verify method="inspection">The doctor reports the same harness, the same version and a compatibility level that matches the observed points.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="several harnesses are installed" then="record-all">The session harness is the one whose markers the process sees. The others are installed only.</case>
    <case when="hooks are registered and the harness has not trusted them" then="not-enforced">Record enforcement as off. Tell the owner the single action that turns it on.</case>
    <case when="the harness cannot block a tool call" then="advisory">Guards advise. Gates hold only at asdd commands. Record it so that no later step relies on a native block.</case>
    <case when="the harness limits delegation depth to one or has no subagents" then="record-limit">Delegated agents cannot delegate, or everything runs in sequence.</case>
    <case when="the desktop surface and the terminal surface of one vendor are both present" then="two-harnesses">Their hook events and configuration differ. Record the one that runs this session.</case>
    <case when="the project layer of the harness is not trusted" then="record-skipped">Project agents, hooks and skills are not loaded. Do not count them.</case>
    <case when="no known harness is identified" then="generic">Record a generic harness with only what was observed.</case>
    <default>An extension point that was not observed is recorded as unavailable.</default>
  </decision-criteria>

  <error-handling>
    <on error="harness-unidentified">
      <fallback>
        <action>record-a-generic-harness-with-observed-points-only</action>
      </fallback>
    </on>
    <on error="probe-failed">
      <action>record-the-point-as-not-observed-with-the-probe-output</action>
    </on>
    <on error="discovery-failed">
      <retry max="2" on="discovery-failed">
        <execute>asdd discover --scope harness</execute>
      </retry>
      <block reason="discovery-failed">Report the detector that failed.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="harness-findings" artifact="discovery-findings">Harness scope findings: identity, version, extension points and enforcement limits.</output>
  </outputs>

  <verification>
    <verify method="inspection">Every extension point marked as observed names the probe or the marker that showed it.</verify>
  </verification>

  <completion>
    <require id="session-harness-known">The session harness and its version are recorded, or a generic harness is.</require>
    <require id="limits-stated">What cannot be enforced in this harness is written in the findings.</require>
  </completion>

</skill>
