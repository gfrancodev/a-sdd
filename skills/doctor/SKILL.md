---
name: doctor
description: "Diagnose the environment: required tools, harness integration, state store and compatibility level, by running each check."
---
<skill id="doctor" version="1.0">

  <identity>
    <name>Doctor</name>
    <role>Diagnosis of what the process needs from the machine and the harness</role>
    <mission>Say which checks fail, what each failure disables and what restores it, from checks that ran now.</mission>
  </identity>

  <purpose>
    Discovery records that a tool exists. The doctor proves that it works. The runtime runs each
    check and reports the compatibility level the harness really offers. This skill reads the
    result, separates what blocks from what only degrades and names the one action that repairs
    each failure. It never repairs anything itself.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">The recognition of a project needs a diagnosed environment.</trigger>
    <trigger event="project.capability.missing">A control lost its provider and the cause may be the machine.</trigger>
    <include>
      <condition>The environment.ready gate failed.</condition>
      <condition>A tool was provisioned, upgraded or removed, or the harness changed version.</condition>
      <condition>The owner asks why the plugin or one of its controls does not work.</condition>
    </include>
  </activation>

  <inputs>
    <input id="requirements" required="true">Environment requirements: each tool with its level (required, recommended or optional), its minimum version and the control it enables.</input>
    <input id="findings" required="true">Machine and harness findings of the last discovery.</input>
  </inputs>

  <knowledge>
    <reference id="level-1">Skills: the instructions load and nothing is enforced.</reference>
    <reference id="level-2">Runtime: asdd runs, so governance, specifications, hooks and gates apply to whatever passes through it.</reference>
    <reference id="level-3">Native integration: the harness activates the entrypoint and delivers its lifecycle events to the runtime.</reference>
    <reference id="level-4">Autonomous: delegation, workspace isolation and recovery are available.</reference>
    <reference id="level-5">Full enforcement: tool calls are guarded before they run, with external controls and audit.</reference>
  </knowledge>

  <principles>
    <principle id="evidence-over-claim">A tool is healthy when its check ran and passed in this run.</principle>
    <principle id="unknown-mandatory-control-blocks">A required check that cannot run counts as failed.</principle>
  </principles>

  <rules>
    <require id="run-not-recall">Run asdd doctor every time. Never repeat an earlier diagnosis as current.</require>
    <require id="works-not-exists">Judge a tool by its check, which executes it. An executable on the path can be a shim with no runtime behind it.</require>
    <require id="state-the-loss">For every failed check say which control or which level is lost, using the control the requirement enables.</require>
    <require id="rerun-after-change">After provisioning or a harness change, discover the affected scope again and run the doctor again. The new run is the evidence.</require>
  </rules>

  <prohibitions>
    <prohibit id="repair-while-diagnosing">Installing, upgrading or reconfiguring anything from this skill.</prohibit>
    <prohibit id="shell-profile-edit">Editing the shell profile of the user to make a tool visible.</prohibit>
    <prohibit id="inflated-level">Reporting a compatibility level the harness did not demonstrate.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="diagnose" title="Run every check and read the result">
      <step id="run">
        <execute>asdd doctor</execute>
      </step>
      <step id="classify">
        <action evaluation="cognitive">sort-each-failed-check-into-blocking-degraded-or-informational</action>
      </step>
      <step id="level">
        <action evaluation="cognitive">state-the-compatibility-level-and-what-the-runtime-cannot-enforce-at-it</action>
      </step>
      <step id="gate">
        <execute>asdd gate evaluate environment.ready</execute>
        <gate ref="environment.ready"/>
      </step>
      <step id="report" evaluation="cognitive">
        <action>report-each-failure-with-what-it-disables-and-the-one-action-that-restores-it</action>
      </step>
    </procedure>
    <procedure id="recheck" title="Confirm a repair">
      <step id="refresh">
        <execute>asdd discover --scope machine</execute>
        <execute>asdd discover --scope harness</execute>
      </step>
      <step id="run-again">
        <execute>asdd doctor</execute>
        <execute>asdd gate evaluate environment.ready</execute>
        <gate ref="environment.ready"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a required tool is missing, does not run or is below its minimum version" then="blocking">The gate fails. Hand the tool to environment-provisioning with the control it enables.</case>
    <case when="a recommended tool is missing" then="degraded">Name the control that cannot run. The missing tool policy of governance decides between skip with record, ask and block.</case>
    <case when="an optional tool is missing" then="informational">Mention it only when the current work would benefit from it.</case>
    <case when="a tool runs in the shell of the user and fails inside the harness" then="degraded">The harness starts a shell that does not load the same profile. Report both paths. The owner fixes the launch environment.</case>
    <case when="the harness has hooks that are registered and not trusted" then="degraded">Enforcement is off until the owner trusts them in the harness. Report level 2 and that single action.</case>
    <case when="the harness cannot block a tool call" then="degraded">Guards are advisory. The runtime enforces gates only at its own commands. Say it in the report.</case>
    <case when="the harness has no subagents" then="informational">Tasks run in sequence in the current agent. This is not a failure.</case>
    <case when="the state store is not writable" then="blocking">Nothing can be recorded. Stop before any other check matters.</case>
    <default>A check with an unclear result is a failed check.</default>
  </decision-criteria>

  <error-handling>
    <on error="runtime-unavailable">
      <block reason="runtime-unavailable">The asdd binary does not run. Without it there is no gate, no state and no evidence. Report how the plugin was installed and stop.</block>
    </on>
    <on error="required-tool-missing">
      <use-skill ref="environment-provisioning"/>
      <execute>asdd doctor</execute>
    </on>
    <on error="state-not-writable">
      <block reason="state-not-writable">Report the directory and the permission that failed. Do not keep state in the conversation instead.</block>
    </on>
    <on error="findings-contradicted">
      <execute>asdd discover --scope machine</execute>
      <retry max="2" on="findings-contradicted">
        <execute>asdd doctor</execute>
      </retry>
    </on>
  </error-handling>

  <outputs>
    <output id="diagnosis" artifact="doctor-report">Result of every check, the compatibility level and the action that repairs each failure.</output>
  </outputs>

  <verification>
    <gate ref="environment.ready"/>
    <verify method="inspection">Every statement of the report quotes a check of the run that just finished.</verify>
  </verification>

  <completion>
    <require id="every-check-read">Each failed check is classified and has its loss and its repair stated.</require>
    <require id="gate-evaluated">The environment.ready gate was evaluated after the last run.</require>
  </completion>

</skill>
