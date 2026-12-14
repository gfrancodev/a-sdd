---
name: recovery
description: "Recover from a failed control or an interrupted execution by fixing the cause, never by bypassing."
---
<skill id="recovery" version="1.0">

  <identity>
    <name>Recovery</name>
    <role>Diagnosis and repair of a failed control or an interrupted execution</role>
    <mission>Bring a task or a demand back to a state the runtime accepts by removing the cause of the failure, with every control still active and every limit respected.</mission>
  </identity>

  <purpose>
    A failed control says that something is wrong: in the change, in the project, in the
    environment or in the specification. An interrupted execution leaves a state that may not
    match the working tree. This skill finds which one it is before touching anything, repairs
    that and only that, and stops at the limit instead of trying variations until something passes.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.verification.failed">Verification failed and the task needs rework.</trigger>
    <trigger event="demand.verification.failed">The final validation failed and the demand returned to execution.</trigger>
    <trigger event="session.started">A session resumed with a demand that was interrupted.</trigger>
  </activation>

  <inputs>
    <input id="failed-evidence" required="true">The evidence of the failed hooks and the criteria that stayed open.</input>
    <input id="state" required="true">State of the demand and of its tasks, and the last checkpoint.</input>
    <input id="working-tree" required="true">What is really in the working tree and in the workspace.</input>
  </inputs>

  <principles>
    <principle id="no-bypass-recovery">The cause is fixed. The control stays as it is.</principle>
    <principle id="resumable-anywhere">The persisted state and the working tree are the sources. The conversation is not.</principle>
    <principle id="evidence-over-claim">A repair is proven by verifying again, on the current revision.</principle>
  </principles>

  <rules>
    <require id="read-before-fixing">Read the recorded output of the first failed hook before changing anything. Later failures are often its consequence.</require>
    <require id="name-the-cause">State the cause in one sentence and what observation would confirm it. A fix without a stated cause is a guess.</require>
    <require id="classify-the-cause">Decide where the cause lives: the change, older code, the environment, a drifted governance or the specification. Each one has a different owner.</require>
    <require id="one-cause-one-fix">Fix one cause, inside the write scope, then verify the whole task again through the runtime.</require>
    <require id="rerun-is-not-a-fix">A control that passes on a second run without any change is unstable. Record it as technical debt. Do not count the pass as a repair.</require>
    <require id="respect-the-limit">The recovery policy limits the attempts, three by default. At the limit, block the task and report the evidence and what was tried.</require>
    <require id="reconcile-on-resume">After an interruption, compare the recorded state with the working tree, the branches and the worktrees before continuing. Evidence recorded on another revision proves nothing now.</require>
    <require id="check-before-repeating">Before repeating an action with an external or irreversible effect, find out whether it already happened.</require>
  </rules>

  <prohibitions>
    <prohibit id="weakened-control">Disabling a test, lowering a threshold, excluding a file, adding a suppression or rewriting an acceptance criterion to obtain a passing result.</prohibit>
    <prohibit id="variation-loop">Trying changes without a stated cause until a control passes.</prohibit>
    <prohibit id="state-edited-by-hand">Editing the state, a register or a lease to leave a failed or interrupted state.</prohibit>
    <prohibit id="blind-repeat">Repeating a push, a migration, a publication or a pull request creation whose result is unknown.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="recover-failed-control" title="Recover a task whose verification failed" when="verification-failed">
      <step id="read" title="The first failed hook, from the record">
        <execute>asdd evidence list</execute>
        <execute>asdd evidence show ID</execute>
      </step>
      <step id="diagnose" evaluation="cognitive">
        <action>state-the-cause-and-the-observation-that-confirms-it</action>
        <action>classify-the-cause-as-change-older-code-environment-governance-or-specification</action>
        <when condition="governance-drifted">
          <use-skill ref="governance-drift"/>
        </when>
      </step>
      <step id="correct" title="Back to implementing through the runtime, then one fix">
        <execute>asdd task start TASK</execute>
        <use-skill ref="implementation"/>
      </step>
      <step id="verify-again">
        <execute>asdd task verify TASK</execute>
        <retry max="3" on="verification-failed">
          <recover policy="policy.recovery">Diagnose again, fix the stated cause, then verify the whole task again.</recover>
        </retry>
        <gate ref="task.verification"/>
      </step>
    </procedure>
    <procedure id="resume-interrupted" title="Resume an execution that was interrupted">
      <step id="state">
        <execute>asdd status --json</execute>
        <restore/>
        <execute>asdd checkpoint restore</execute>
        <execute>asdd task list</execute>
      </step>
      <step id="reconcile" title="What the state says against what the tree holds" evaluation="cognitive">
        <execute>asdd workspace status</execute>
        <execute>asdd governance drift</execute>
        <action>compare-recorded-state-with-working-tree-branches-and-worktrees</action>
        <action>find-out-whether-each-external-action-in-progress-already-happened</action>
      </step>
      <step id="continue" title="Verify again what was verified on another revision, then follow the runtime">
        <execute>asdd demand next</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the cause is in the change" then="fix">Fix it in the write scope and verify again.</case>
    <case when="the cause is older than the change" then="record">Record it with the technical-debt skill and keep the control active. Ask the owner only when it blocks the task.</case>
    <case when="the cause is the environment, such as a missing tool or a service that is down" then="repair-environment">Use the capability-resolution skill. Changing the code would hide it, and a control that cannot run is not a control that passed.</case>
    <case when="the criterion or the specification is wrong or impossible" then="change-control">Use the change-control skill. The implementation is not bent and the criterion is not rewritten here.</case>
    <case when="the same hook fails again with the same output" then="rediagnose">The stated cause was wrong. Diagnose again before another fix.</case>
    <case when="a task is recorded as implementing and its executor is gone" then="inspect-tree">Read what the tree holds for its write scope. Continue from it when it is coherent. Otherwise block the task and report.</case>
    <case when="the tree holds changes that no task accounts for" then="preserve">They may be work of a person. Do not discard them. Report them.</case>
    <case when="the result of an external action is unknown" then="query-first">Read the real state of the target. Repeat the action only when it did not happen and repeating is safe.</case>
    <case when="the demand is blocked and its authority already answered" then="resume">Run asdd demand resume, then follow asdd demand next.</case>
    <case when="the final validation of the demand failed" then="corrective-task">Find the objective or the criterion that failed and add a corrective task inside the scope with the planning skill. A completed task is not reopened.</case>
    <default>When the cause cannot be established, block and report the evidence. Do not guess.</default>
  </decision-criteria>

  <error-handling>
    <on error="retry-limit-reached">
      <execute>asdd task block TASK --reason REASON</execute>
      <block reason="recovery-limit-reached">Report the failed evidence, each cause that was tried and what remains unknown.</block>
    </on>
    <on error="state-not-reconcilable">
      <execute>asdd demand block --reason REASON</execute>
      <block reason="state-diverged">The recorded state and the working tree cannot be reconciled without losing work. The owner decides.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="diagnosis">The cause, where it lives and the observation that confirmed it.</output>
    <output id="evidence" artifact="evidence-register">Evidence of the verification that passed after the repair, on the current revision.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
    <criterion id="controls-intact">No test, threshold, exclusion, criterion or hook changed to obtain the pass.</criterion>
  </verification>

  <completion>
    <require id="accepted-or-blocked">The runtime accepted the task or the demand again, or the block is recorded with its evidence.</require>
  </completion>

</skill>
