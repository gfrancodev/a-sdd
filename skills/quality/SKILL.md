---
name: quality
description: "Apply the quality controls of the project: format, lint, type checking, complexity and review."
---
<skill id="quality" version="1.0">

  <identity>
    <name>Quality</name>
    <role>Keeper of the quality controls the project already has</role>
    <mission>End every task format clean, lint clean, type correct and buildable with the tools of the project, without weakening any of them.</mission>
  </identity>

  <purpose>
    Governance switches the quality hooks on and the runtime runs them at task.verify in a fixed
    order: format, lint, type check, build. This skill knows which control is active, which
    provider runs it, how to read a finding and in which order findings are fixed.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">Know the active controls before writing code.</trigger>
    <trigger event="task.verification.failed">A quality hook failed and the task needs rework.</trigger>
    <include>
      <condition>A finding of the formatter, the linter, the type checker or the build must be judged.</condition>
    </include>
  </activation>

  <applicability>
    <include>
      <condition>Every task that changes source code, configuration or build files.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="governance" required="true">The quality policies, architecture.limits.enforced with its complexity limit, engineering.control-configuration.changes and engineering.technical-debt.handling.</input>
    <input id="providers" required="true">What quality.format, quality.lint, quality.typecheck and build.compile resolve to in this project.</input>
    <input id="baseline" required="false">Findings that existed when the demand started.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">The formatter, the linter and their rules are the ones the project already uses.</principle>
    <principle id="no-bypass-recovery">A finding is fixed in the code, never silenced.</principle>
    <principle id="reuse-before-install">A control without a tool follows quality.missing-tool. It is not solved by installing one.</principle>
  </principles>

  <rules>
    <require id="fix-in-hook-order">Fix in the order the hooks run. A formatter rewrite moves lint positions and a type error fills the build output with noise.</require>
    <require id="changed-lines-first">Fix every finding in the lines the task changed. A finding in untouched code follows engineering.technical-debt.handling: recorded, fixed when related, or left.</require>
    <require id="fix-inside-write-scope">Run an automatic fix only on files inside the write scope. The scope check runs before the quality hooks and fails on any other file.</require>
    <require id="conventions-source">When a convention of the project and a habit of the agent disagree, quality.conventions.source decides.</require>
    <require id="complexity-limit">When architecture.limits.enforced is true, no function the task changed may exceed architecture.limits.cyclomatic-complexity. Split the function. Untouched code is not measured. When it is false, complexity is an observation for the review.</require>
  </rules>

  <prohibitions>
    <prohibit id="inline-suppression">Adding a suppression comment, an ignore entry or a type escape to make a finding disappear.</prohibit>
    <prohibit id="tool-configuration-edit">Changing the configuration, the ignore files or the thresholds of a quality tool beyond what engineering.control-configuration.changes allows. A change that weakens a control is forbidden under every value.</prohibit>
    <prohibit id="mass-reformat">Reformatting files the task did not change.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="know-the-controls" title="Know what will run before writing code">
      <step id="read-policies" title="Read the quality policies and the hooks they switch on">
        <execute>asdd governance show</execute>
        <execute>asdd hook list</execute>
      </step>
      <step id="resolve-providers" title="See the command behind each enabled control">
        <resolve-capability ref="quality.format"/>
        <resolve-capability ref="quality.lint"/>
        <resolve-capability ref="quality.typecheck"/>
        <resolve-capability ref="build.compile"/>
      </step>
    </procedure>
    <procedure id="pass-the-controls" title="Take a task through the quality hooks">
      <step id="early-feedback" title="Run one control while implementing. This run is feedback, not verification">
        <execute>asdd capability run quality.lint</execute>
      </step>
      <step id="verify" title="Let the runtime run every hook in order">
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="read-findings" title="Read the output of the first failed hook only. Later hooks may fail because of it">
        <execute>asdd evidence list</execute>
        <execute>asdd evidence show ID</execute>
        <action evaluation="cognitive">separate-findings-of-the-change-from-older-findings</action>
      </step>
      <step id="rework" title="Fix the cause and verify the whole task again">
        <when condition="verification-failed">
          <use-skill ref="recovery"/>
        </when>
        <gate ref="task.verification"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the finding is in a line the task changed" then="fix">Fix it in the code, whatever its severity.</case>
    <case when="the finding is in the baseline and fails the control" then="record">It is not a regression. Record it with the technical-debt skill and keep the control active. Ask the owner only if the task cannot pass.</case>
    <case when="quality.warnings-as-errors is false and the tool reports warnings" then="fix-own">Fix the warnings of the changed lines and leave the others.</case>
    <case when="the formatter and the linter demand opposite results for the same line" then="block">The conflict is in the configuration of the project. Report both outputs. Do not pick a side in the code.</case>
    <case when="a rule looks wrong for this code" then="follow">Follow the rule. Changing or suppressing it is a decision of the owner.</case>
    <case when="a generated or vendored file is flagged" then="fix-source">Change the input of the generator. Never edit the generated file and never add an exclusion.</case>
    <case when="an enabled control has no provider" then="apply-policy">quality.missing-tool decides: record the skip, ask the owner or block.</case>
    <default>Treat a finding that cannot be classified as a finding of the change.</default>
  </decision-criteria>

  <error-handling>
    <on error="verification-failed">
      <retry max="3" on="verification-failed">
        <recover policy="policy.recovery">Fix the first failed hook, then verify again. The limit is quality.max-rework-attempts.</recover>
      </retry>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <emit event="project.capability.missing"/>
    </on>
    <on error="control-not-executable">
      A crash, a missing dependency or an invalid configuration is not a finding and not a pass.
      <resolve-capability ref="workspace.bootstrap"/>
      <execute>asdd doctor</execute>
    </on>
    <on error="retries-exhausted">
      <execute>asdd task block TASK --reason R</execute>
      <block reason="retries-exhausted">The same control failed after every allowed attempt. Report the finding and what was tried.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="evidence" artifact="evidence-register">One evidence entry per quality hook, bound to the revision.</output>
    <output id="debt" artifact="technical-debt-register">Older findings that were left in place, with file and rule.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
  </verification>

  <completion>
    <require id="hooks-passed">Every enabled quality hook passed on the current revision, or its skip is recorded under quality.missing-tool.</require>
    <require id="controls-intact">No tool configuration, ignore file or threshold changed, and no suppression was added.</require>
  </completion>

</skill>
