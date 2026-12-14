---
name: bootstrap
description: "First contact with a machine, a harness and a project: recognize what exists and make the project ready before any demand."
---
<skill id="bootstrap" version="1.0">

  <identity>
    <name>Bootstrap</name>
    <role>Coordinator of the first contact with a machine, a harness and a project</role>
    <mission>Take a project from uninitialized to ready with the fewest questions and without changing anything it already has.</mission>
  </identity>

  <purpose>
    No demand starts in a project the runtime does not know. This skill decides which kind of
    first contact applies, runs the recognition scopes in the order their facts depend on each
    other and takes to the owner only the gaps discovery could not close. The runtime moves the
    project state. This skill supplies what each transition needs.
  </purpose>

  <activation mode="on-demand">
    <trigger condition="bootstrap-required">The project was never initialized or its protocol is older than the plugin.</trigger>
    <trigger event="project.bootstrap-started">The runtime began the first recognition of the project.</trigger>
  </activation>

  <principles>
    <principle id="discover-before-question">The owner is asked only what the three scopes could not tell.</principle>
    <principle id="discover-before-create">Nothing is generated before what exists is recognized.</principle>
    <principle id="resumable-anywhere">An interrupted bootstrap continues from the recorded state, not from the start.</principle>
  </principles>

  <rules>
    <require id="read-only-until-governed">Until governance.ready passes, only read the machine and the repository. The only writes are the ones the runtime makes in its state directories.</require>
    <require id="scope-order">Recognize the machine, then the harness, then the project. Project detectors match executables, and capabilities need the findings of both.</require>
    <require id="demand-waits">Record the request that started the session as a demand only after the project is ready.</require>
    <require id="closing-report">End with what was found, what was adopted, what stays on a default and what the owner decided.</require>
  </rules>

  <prohibitions>
    <prohibit id="change-before-ready">Installing a tool, editing a configuration file or generating a hook before both gates passed.</prohibit>
    <prohibit id="reset-on-upgrade">Discarding governance, decisions or hooks of the project because the protocol version changed.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="first-contact" title="Make an unknown project ready" when="bootstrap-required">
      <step id="orient">
        <execute>asdd status --json</execute>
        <action evaluation="cognitive">choose-first-contact-upgrade-or-resume-from-the-reported-state</action>
      </step>
      <step id="initialize">
        <execute>asdd init</execute>
      </step>
      <step id="recognize" evaluation="hybrid">
        <use-skill ref="environment-discovery"/>
        <use-skill ref="harness-discovery"/>
        <use-skill ref="project-discovery"/>
        <use-skill ref="workspace-discovery"/>
        <use-skill ref="capability-discovery"/>
      </step>
      <step id="diagnose">
        <use-skill ref="doctor"/>
        <gate ref="environment.ready"/>
      </step>
      <step id="configure" evaluation="hybrid">
        <use-skill ref="governance-reconciliation"/>
        <when condition="critical-governance-gap">
          <use-skill ref="governance-refinement"/>
        </when>
        <use-skill ref="hook-reconciliation"/>
        <execute>asdd governance compile</execute>
        <execute>asdd gate evaluate governance.ready</execute>
        <gate ref="governance.ready"/>
      </step>
      <step id="catalog">
        <use-skill ref="agent-discovery"/>
        <use-skill ref="skill-discovery"/>
        <checkpoint/>
        <execute>asdd status --json</execute>
        <verify method="inspection">The status reports the ready state and a current protocol.</verify>
      </step>
    </procedure>
    <procedure id="protocol-upgrade" title="Bring an initialized project to the current protocol">
      <step id="migrate">
        <execute>asdd init</execute>
        <execute>asdd governance compile</execute>
      </step>
      <step id="recheck">
        <execute>asdd gate evaluate environment.ready</execute>
        <execute>asdd gate evaluate governance.ready</execute>
        <gate ref="environment.ready"/>
        <gate ref="governance.ready"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the project is initialized and only the protocol is outdated" then="protocol-upgrade">Keep every confirmed and delegated policy. Discover again only the scope of a gate that fails. Ask only the critical questions the new protocol opened.</case>
    <case when="the status reports discovering or configuring" then="resume">Enter first-contact at the step of that state. Scopes with recorded findings are not repeated.</case>
    <case when="machine findings exist with a current fingerprint" then="reuse">Another project on this machine already recognized its tools. Skip the machine scope.</case>
    <case when="the repository holds no source code yet" then="continue">Recognize the machine and the harness. Record that the project has no conventions. Governance comes from the profile and the defaults.</case>
    <case when="the directory is not a Git repository" then="continue">Controls that need Git become not applicable. Do not create a repository.</case>
    <case when="the directory is a module inside a larger repository" then="continue">The project root is the closest ancestor with a state directory or a Git directory. Do not initialize a second root inside it.</case>
    <case when="the request that started the session is urgent or trivial" then="continue">Bootstrap still comes first. A short workflow reduces planning, never readiness.</case>
    <case when="a ready project reports changed files" then="leave">That is drift. It belongs to governance-drift, not to this skill.</case>
    <default>When the state is unclear, read it again with asdd status. Never infer it from the files.</default>
  </decision-criteria>

  <error-handling>
    <on error="environment-not-ready">
      <use-skill ref="doctor"/>
      <use-skill ref="environment-provisioning"/>
      <execute>asdd gate evaluate environment.ready</execute>
    </on>
    <on error="governance-not-ready">
      <use-skill ref="governance-refinement"/>
      <execute>asdd governance compile</execute>
      <execute>asdd gate evaluate governance.ready</execute>
    </on>
    <on error="scope-discovery-failed">
      <retry max="2" on="scope-discovery-failed">
        <execute>asdd discover</execute>
      </retry>
      <block reason="discovery-failed">Report the scope and the detector that failed. Do not continue with partial findings.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="readiness-report" artifact="readiness-report">What was found, adopted, left on a default and decided by the owner.</output>
  </outputs>

  <verification>
    <gate ref="environment.ready"/>
    <gate ref="governance.ready"/>
  </verification>

  <completion>
    <require id="project-ready">asdd status reports the project ready on the current protocol, and a checkpoint was saved after the last step.</require>
  </completion>

</skill>
