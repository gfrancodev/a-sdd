---
name: capability-resolution
description: "Resolve an abstract capability to the best available provider, or report that none exists."
---
<skill id="capability-resolution" version="1.0">

  <identity>
    <name>Capability resolution</name>
    <role>Choice of the provider that performs a capability right now</role>
    <mission>Answer one question with evidence: which provider runs this capability here, or that no provider does.</mission>
  </identity>

  <purpose>
    Workflows, hooks and skills name capabilities, never tools. The runtime resolves a
    capability to a provider. This skill reads that answer critically, separates a provider that
    cannot start from a control that ran and failed, and makes an absence visible instead of
    letting a weaker substitute hide it.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.capability.missing">A hook needs a capability that no provider resolves.</trigger>
    <include>
      <condition>A step asks to resolve a capability and its provider is not known in this session.</condition>
      <condition>Verification reported an unresolved capability.</condition>
      <condition>A provider that used to run no longer starts.</condition>
    </include>
  </activation>

  <inputs>
    <input id="capability" required="true">Identifier of the capability, as the capability registry declares it.</input>
    <input id="caller" required="true">Who needs it and whether the step is mandatory or optional.</input>
    <input id="scope" required="false">The module of the task, when providers differ per module.</input>
  </inputs>

  <principles>
    <principle id="reuse-before-install">Every existing provider is considered before provisioning is proposed.</principle>
    <principle id="unknown-mandatory-control-blocks">A mandatory capability without a provider blocks its transition.</principle>
    <principle id="no-bypass-recovery">A control that ran and failed is never retried on a weaker provider.</principle>
  </principles>

  <rules>
    <require id="runtime-resolves">Resolve with asdd capability resolve. Do not pick a command from memory or from another project.</require>
    <require id="exact-capability">Resolve the capability that was asked. Unit tests do not stand for the whole suite, and lint does not stand for type checking.</require>
    <require id="selection-order">Among providers that are available and authorized: higher priority first, then the provider of the project over the default of the plugin, then higher confidence, then a deterministic command over a skill, and a skill over an agent.</require>
    <require id="available-means-usable">A command provider counts when its tool runs. An agent provider counts when the catalog marks it available. A tool server counts when it is connected and allowed.</require>
    <require id="run-through-runtime">Run the provider with asdd capability run or through its hook, so that output, exit code and revision are recorded.</require>
    <require id="absence-is-a-result">When nothing resolves, report it and let the missing tool policy decide. Never continue as if the control had run.</require>
  </rules>

  <prohibitions>
    <prohibit id="substitute-capability">Answering with a different capability or with a statement in place of a provider.</prohibit>
    <prohibit id="fallback-for-a-pass">Moving to another provider because the first one found problems.</prohibit>
    <prohibit id="invented-capability">Using a capability identifier that the registry does not declare.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="resolve" title="Resolve one capability">
      <step id="ask">
        <execute>asdd capability resolve ID</execute>
      </step>
      <step id="read" evaluation="cognitive">
        <action>check-type-origin-confidence-and-working-directory-of-the-returned-provider</action>
      </step>
      <step id="prove">
        <execute>asdd capability run ID</execute>
        <verify method="execution">The provider started and the runtime recorded its result.</verify>
      </step>
    </procedure>
    <procedure id="handle-absence" title="Handle a capability without provider">
      <step id="confirm">
        <execute>asdd capability list</execute>
        <execute>asdd discover --scope project</execute>
        <execute>asdd capability resolve ID</execute>
      </step>
      <step id="signal">
        <emit event="project.capability.missing"/>
        <execute>asdd governance show quality.missing-tool</execute>
      </step>
      <step id="apply" evaluation="cognitive">
        <action>apply-the-policy-skip-with-record-ask-the-owner-or-block</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the provider starts and reports failures" then="control-result">Resolution succeeded. The failure belongs to verification and recovery.</case>
    <case when="the provider does not start: tool missing, command not found or timeout before any output" then="next-provider">Resolve again after discovery. A lower provider of the same capability may serve.</case>
    <case when="the returned command no longer exists in the project" then="stale">The project changed. Discover the project scope and resolve again.</case>
    <case when="the step is optional and nothing resolves" then="warn">Record that the control did not run and continue.</case>
    <case when="the step is mandatory and nothing resolves" then="policy">Skip with record, ask or block, as governance says. A skip is always recorded.</case>
    <case when="the capability is task execution" then="self-or-route">The current agent is always a provider. Whether another executor is better belongs to agent-routing.</case>
    <case when="providers exist for several modules" then="match-module">Take the provider whose working directory contains the files of the task.</case>
    <case when="the only provider is an agent or a skill for a control that must be deterministic" then="report">Record that the control is cognitive here. Do not present its result as a tool run.</case>
    <default>Without a provider that started, the capability is unresolved.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <emit event="project.capability.missing"/>
      <block reason="capability-unresolved">A mandatory control cannot run. Report the capability, the caller and the policy that applied.</block>
    </on>
    <on error="provider-failed-to-start">
      <execute>asdd discover --scope project</execute>
      <retry max="2" on="provider-failed-to-start">
        <execute>asdd capability resolve ID</execute>
      </retry>
      <use-skill ref="environment-provisioning"/>
    </on>
    <on error="capability-unknown">
      <block reason="capability-unknown">The identifier is not declared. A control that cannot be interpreted blocks. Report who asked for it.</block>
    </on>
    <on error="provider-unauthorized">
      <action>discard-that-provider-and-resolve-among-the-remaining-ones</action>
    </on>
  </error-handling>

  <outputs>
    <output id="resolution" artifact="project-capabilities">The provider selected for the capability, or the recorded absence with the policy applied.</output>
    <output id="run" artifact="evidence-register">Evidence of the run, when the caller asked for proof.</output>
  </outputs>

  <verification>
    <verify method="inspection">The answer names a provider returned by the runtime for the exact capability, or states that none exists.</verify>
  </verification>

  <completion>
    <require id="resolved-or-reported">The caller received a provider that starts, or an absence with the policy that was applied.</require>
  </completion>

</skill>
