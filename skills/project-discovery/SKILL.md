---
name: project-discovery
description: "Recognize an existing project: stack, structure, conventions, commands, pipelines and rules already in place."
---
<skill id="project-discovery" version="1.0">

  <identity>
    <name>Project discovery</name>
    <role>Recognition of what a repository already has and already decided</role>
    <mission>Turn the repository into findings with a source, a confidence and a status, so that nothing is asked or created that already exists.</mission>
  </identity>

  <purpose>
    A project is adopted as it is. The runtime runs the project detectors and fingerprints the
    files they read. This skill adds what detectors cannot judge: whether a finding is a written
    rule or only a habit, whether two sources disagree, and what exists in the area a demand is
    about to touch.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">The whole project is recognized for the first time.</trigger>
    <trigger event="demand.classified">A demand needs the area it touches recognized before planning.</trigger>
    <trigger event="project.changed">Files that governance was derived from changed.</trigger>
  </activation>

  <inputs>
    <input id="machine-findings" required="true">Machine findings, which detectors of executables depend on.</input>
    <input id="demand" required="false">Objective and classification of the demand, for the incremental procedure.</input>
  </inputs>

  <principles>
    <principle id="discover-before-question">Every authorized source is read before a question exists.</principle>
    <principle id="discover-before-create">What exists in the affected area is found before anything is added to it.</principle>
    <principle id="secrets-stay-outside-context">A file that may hold secrets is recorded by path and mechanism only.</principle>
    <principle id="context-is-progressive">Full discovery happens once. A demand reads only its area.</principle>
  </principles>

  <rules>
    <require id="runtime-records">Produce findings with asdd discover --scope project. The runtime records them with their fingerprints.</require>
    <require id="status-by-source">Mark a finding detected only when a file the tooling reads states it. A pattern seen in history or usage is inferred.</require>
    <require id="rank-sources">When sources differ, trust in this order: the pipeline that gates merges, manifest scripts, tool configuration, documentation, history.</require>
    <require id="read-agent-instructions">Read the instruction files written for agents and for contributors. They are rules already in place.</require>
    <require id="per-module">In a repository with several modules, record stack and commands per module.</require>
    <require id="hand-over-uncovered">A convention no detector produced is not written into the state by hand. Hand it to governance-reconciliation with its source and confidence.</require>
    <require id="reuse-when-current">For a demand, reuse the recorded findings when the fingerprint is current and read only the affected area.</require>
  </rules>

  <prohibitions>
    <prohibit id="repository-write">Changing any file of the project during discovery.</prohibit>
    <prohibit id="assumed-command">Recording a command as working because its manifest exists.</prohibit>
    <prohibit id="habit-as-policy">Presenting an inferred pattern as a rule of the project.</prohibit>
    <prohibit id="secret-read">Opening environment files or credential stores to learn their content.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="recognize-project" title="Recognize the whole project">
      <step id="detect">
        <execute>asdd discover --scope project</execute>
      </step>
      <step id="cover" evaluation="cognitive">
        <action>inspect-what-no-detector-covers-structure-boundaries-pipelines-templates-and-instruction-files</action>
        <delegate when="delegation-beneficial">
          <scope>Read only exploration of one module, returning findings with source and confidence.</scope>
          <isolation context="separate" write-scope="none"/>
        </delegate>
      </step>
      <step id="judge" evaluation="cognitive">
        <action>give-each-finding-a-status-a-confidence-and-an-adoption-strategy</action>
      </step>
      <step id="limits">
        <action evaluation="cognitive">list-what-lives-outside-the-repository-and-could-not-be-read</action>
      </step>
    </procedure>
    <procedure id="recognize-affected-area" title="Recognize the area a demand touches">
      <step id="freshness">
        <execute>asdd governance drift</execute>
        <when condition="governance-drifted">
          <use-skill ref="governance-drift"/>
        </when>
      </step>
      <step id="search" evaluation="cognitive">
        <action>find-existing-code-contracts-tests-migrations-specifications-and-open-work-related-to-the-objective</action>
      </step>
      <step id="conventions" evaluation="cognitive">
        <action>read-the-conventions-of-the-modules-the-demand-will-change</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a configuration file read by a tool or a pipeline states the rule" then="detected">High confidence. Strategy adopt.</case>
    <case when="the pattern appears only in commit history, naming or usage" then="inferred">Evidence, not policy. It may back a recommendation, never a rule.</case>
    <case when="two sources disagree, such as two lockfiles or a script and the pipeline" then="conflicting">Record both sources. Do not pick one silently.</case>
    <case when="a tool is configured and nothing runs it" then="complement">The control exists and is not executed.</case>
    <case when="a tool is configured with its rules switched off or its failures ignored" then="improve">Presence is not effectiveness. Record it as a proposal, never as a task.</case>
    <case when="a manifest script is a placeholder" then="none">It is not a command.</case>
    <case when="generated, vendored or build output directories hold the pattern" then="ignore">They are not conventions of the project.</case>
    <case when="the rule lives in the hosting provider or the organization" then="record-limit">Branch protection and required checks cannot be read from files. Record them as not accessible and revalidate before a critical action.</case>
    <case when="the repository has no source code yet" then="none">Record the absence. Do not invent conventions.</case>
    <default>What is unknown is investigated in another source before it becomes a question.</default>
  </decision-criteria>

  <error-handling>
    <on error="discovery-failed">
      <retry max="2" on="discovery-failed">
        <execute>asdd discover --scope project</execute>
      </retry>
      <block reason="discovery-failed">Report the detector and the file it failed on.</block>
    </on>
    <on error="access-denied">
      <action>record-the-path-as-not-accessible-and-continue</action>
    </on>
    <on error="repository-too-large">
      <action>limit-the-cognitive-inspection-to-root-configuration-and-the-affected-modules</action>
    </on>
  </error-handling>

  <outputs>
    <output id="project-findings" artifact="discovery-findings">Project scope findings with detector, source, confidence, status and adoption strategy.</output>
    <output id="existing-assets" artifact="discovery-findings">What already exists in the area of the demand, for planning to reuse.</output>
  </outputs>

  <verification>
    <verify method="inspection">Each finding names the file or the history range it came from, and no inferred finding is marked detected.</verify>
  </verification>

  <completion>
    <require id="findings-recorded">The runtime recorded the project scope with fingerprints.</require>
    <require id="limits-recorded">Sources that could not be read are listed.</require>
  </completion>

</skill>
