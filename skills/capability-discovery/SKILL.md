---
name: capability-discovery
description: "Derive capabilities from what was found: which command formats, lints, tests, builds and scans this project."
---
<skill id="capability-discovery" version="1.0">

  <identity>
    <name>Capability discovery</name>
    <role>Derivation of the commands that run each control in this project</role>
    <mission>Give every capability the real command of the project, proven by a run, or a recorded absence.</mission>
  </identity>

  <purpose>
    A policy says that tests run. A capability says how. Detectors propose providers from the
    findings. This skill judges each proposal: whether it is the command the project itself
    uses, whether it only checks, whether it ends, how long it takes and whether it already
    fails before any change.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">Machine and project findings exist and capabilities are derived from them.</trigger>
    <trigger event="project.changed">Files that providers were derived from changed.</trigger>
    <trigger event="project.capability.missing">A hook needs a capability that has no provider.</trigger>
  </activation>

  <inputs>
    <input id="machine-findings" required="true">Tools that run on the machine.</input>
    <input id="project-findings" required="true">Manifests, scripts, tool configuration and pipelines of the project.</input>
  </inputs>

  <preconditions>
    <require id="findings-current">Machine and project findings are recorded with a current fingerprint.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-create">The command the project already runs is the provider. No parallel command is invented.</principle>
    <principle id="reuse-before-install">A missing provider is a recorded absence, not a reason to install.</principle>
    <principle id="evidence-over-claim">A provider is valid when the runtime ran it.</principle>
  </principles>

  <rules>
    <require id="runtime-records">Providers enter the project registry through asdd discover. Read them with asdd capability list.</require>
    <require id="prove-by-running">Validate every provider with asdd capability run before a hook depends on it.</require>
    <require id="project-entry-first">Prefer the entry the project defines: a manifest script, a task runner target or a pipeline step. It carries flags and configuration the bare tool does not.</require>
    <require id="check-mode">A verification provider reports and does not rewrite files. Use the check form of a formatter.</require>
    <require id="must-terminate">A provider ends by itself with a meaningful exit code. Watch modes and interactive prompts are not providers.</require>
    <require id="unit-versus-all">The provider of unit tests is fast enough for every task. The whole suite belongs to the demand. One command may serve both, with lower confidence for the second.</require>
    <require id="record-baseline">Record how each provider behaves on the untouched tree: duration and failures that already exist.</require>
    <require id="per-module">In a repository with several modules, keep one provider per module with its working directory, unless a root command covers all.</require>
  </rules>

  <prohibitions>
    <prohibit id="assumed-provider">Accepting a command because its manifest or its tool exists.</prohibit>
    <prohibit id="hand-written-registry">Writing a provider into the project state by hand.</prohibit>
    <prohibit id="fix-the-baseline">Repairing failures that already exist in order to get a clean first run.</prohibit>
    <prohibit id="start-infrastructure">Starting databases, containers or services so that a provider can run.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="derive-capabilities" title="Derive and prove the providers">
      <step id="list">
        <execute>asdd capability list</execute>
      </step>
      <step id="judge" evaluation="cognitive">
        <action>compare-each-provider-with-the-command-the-project-and-its-pipeline-really-run</action>
      </step>
      <step id="prove">
        <for-each source="capabilities-with-a-provider">
          <execute>asdd capability run ID</execute>
        </for-each>
      </step>
      <step id="read-runs" evaluation="cognitive">
        <action>record-duration-exit-behaviour-and-existing-failures-of-each-run</action>
      </step>
      <step id="absences" evaluation="cognitive">
        <action>list-each-capability-without-a-provider-and-the-policy-that-needs-it</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the provider runs and exits zero on the untouched tree" then="valid">Record its duration as the base for the timeout.</case>
    <case when="the provider runs and reports failures that already exist" then="valid-with-baseline">The capability is available. The failures are the baseline. Governance decides whether they block.</case>
    <case when="the provider does not start" then="invalid">Tool missing, script missing or wrong directory. Discover again or record the absence.</case>
    <case when="the command exits zero while it reports problems" then="not-a-control">It cannot gate anything. Look for the flag or the script that fails on findings.</case>
    <case when="the command rewrites files" then="not-a-check">It would change the tree after verification. Look for its check form.</case>
    <case when="the pipeline runs a different command than the local script" then="prefer-pipeline">The pipeline decides what is merged. Record the difference as a conflict.</case>
    <case when="the provider needs a service, the network or a secret" then="conditional">Record the requirement. It is available only where that exists.</case>
    <case when="the whole suite takes long" then="inform-governance">Record the time. It feeds the question of what runs per task and what runs per demand.</case>
    <case when="an existing Git hook or pipeline already runs the same control" then="same-provider">Use that command. Do not create a second one.</case>
    <case when="the project runs the control through a command no detector yields" then="report-gap">Report the command, its source file and what it does. The capability stays without a provider until a detector yields it.</case>
    <default>A provider that was not run is not valid.</default>
  </decision-criteria>

  <error-handling>
    <on error="provider-timeout">
      <action>record-the-capability-as-too-slow-for-task-verification-with-the-observed-time</action>
    </on>
    <on error="capability-unresolved">
      <emit event="project.capability.missing"/>
      <use-skill ref="capability-resolution"/>
    </on>
    <on error="registry-invalid">
      <execute>asdd discover --scope project</execute>
      <block reason="capabilities-not-recorded">The governance.ready gate needs a valid capability record. Report what the runtime rejected.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="capabilities" artifact="project-capabilities">Providers of each capability with origin, confidence, working directory and timeout.</output>
    <output id="baseline" artifact="evidence-register">First run of each provider on the untouched tree.</output>
  </outputs>

  <verification>
    <verify method="inspection">Every provider in asdd capability list has a recorded run, and every capability without one is listed as absent.</verify>
  </verification>

  <completion>
    <require id="providers-proven">Each provider ran through the runtime at least once.</require>
    <require id="absences-recorded">Each capability without a provider is recorded with the policy that needs it.</require>
  </completion>

</skill>
