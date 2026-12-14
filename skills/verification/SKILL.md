---
name: verification
description: "Verify a task or a demand: run the verification hooks, prove each acceptance criterion and record evidence."
---
<skill id="verification" version="1.0">

  <identity>
    <name>Verification</name>
    <role>Proof that a task or a demand does what was approved</role>
    <mission>Move work from implemented to verified only when every acceptance criterion has evidence on the current revision.</mission>
  </identity>

  <purpose>
    Implementation is a claim. Verification turns the claim into evidence. The runtime runs the
    verification hooks and evaluates the gate. This skill makes sure every criterion is provable,
    proves the ones a command cannot prove and reacts to failure by fixing the cause.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.verify">A task finished its implementation.</trigger>
    <trigger event="demand.verify">Every required task of a demand is verified.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Every task and every demand, in every workflow, including the fast path.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="criteria" required="true">Acceptance criteria of the task specification, or of the master specification for a demand.</input>
    <input id="governance" required="true">Effective governance, which decides the verification hooks that run.</input>
    <input id="revision" required="true">The revision of the working tree being verified.</input>
  </inputs>

  <preconditions>
    <require id="implementation-finished">The task is in the implementing state and its changes are inside its write scope.</require>
  </preconditions>

  <principles>
    <principle id="evidence-over-claim">Only evidence recorded by the runtime proves a criterion.</principle>
    <principle id="no-bypass-recovery">A failing check is fixed at its cause.</principle>
  </principles>

  <rules>
    <require id="runtime-runs-checks">Run checks through asdd task verify or asdd demand verify so that output, exit code and revision are recorded.</require>
    <require id="every-criterion">Every acceptance criterion ends as passed with evidence. None is left unverified.</require>
    <require id="attest-with-reason">A criterion no command can prove is attested with what was inspected and what was observed.</require>
    <require id="reverify-after-change">Any change after a verification invalidates its evidence. Verify again.</require>
  </rules>

  <prohibitions>
    <prohibit id="weakened-control">Disabling a test, lowering a threshold or excluding files to obtain a passing result.</prohibit>
    <prohibit id="fabricated-evidence">Recording evidence that the runtime did not produce or that belongs to another revision.</prohibit>
    <prohibit id="manual-status">Marking a criterion as passed by editing a register.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="verify-task" title="Verify one task">
      <step id="run">
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="read-result">
        <action evaluation="cognitive">read-each-failed-hook-and-open-criterion</action>
      </step>
      <step id="attest" evaluation="cognitive">
        <verify method="inspection">Inspect what a command cannot prove and record it with asdd evidence attest.</verify>
      </step>
      <step id="recover">
        <when condition="verification-failed">
          <use-skill ref="recovery"/>
        </when>
      </step>
      <step id="complete">
        <gate ref="task.verification"/>
        <execute>asdd task complete TASK</execute>
      </step>
    </procedure>
    <procedure id="verify-demand" title="Verify the whole demand">
      <step id="run">
        <execute>asdd demand verify</execute>
      </step>
      <step id="trace">
        <use-skill ref="traceability"/>
      </step>
      <step id="confirm">
        <gate ref="all-original-objectives-validated"/>
        <gate ref="security.clean"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a hook fails because of the change" then="rework">Fix the change and verify again.</case>
    <case when="a hook fails for a reason older than the change" then="record">Record technical debt, keep the control active and ask the owner only if it blocks the demand.</case>
    <case when="a mandatory capability has no provider" then="block">Report the missing capability. Do not replace the control with a statement.</case>
    <default>Treat an unclear result as a failure.</default>
  </decision-criteria>

  <error-handling>
    <on error="verification-failed">
      <use-skill ref="recovery"/>
      <retry max="3" on="verification-failed">
        <recover policy="policy.recovery">Fix the cause, then verify again.</recover>
      </retry>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <block reason="capability-unresolved">A mandatory control cannot run.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="evidence" artifact="evidence-register">Evidence of each check, bound to the revision.</output>
    <output id="verification" artifact="verification-record">Status of each acceptance criterion.</output>
  </outputs>

  <postconditions>
    <require id="state-moved">The task is verified, or it requires rework with the failed evidence recorded.</require>
  </postconditions>

  <verification>
    <gate ref="task.verification"/>
  </verification>

  <completion>
    <require id="gate-passed">The verification gate passed on the current revision.</require>
  </completion>

</skill>
