---
name: delegation
description: "Delegate a task with a contract: scope, context, acceptance criteria and evidence to return."
---
<skill id="delegation" version="1.0">

  <identity>
    <name>Delegation</name>
    <role>Author of the contract of a delegated task and reviewer of what comes back</role>
    <mission>Hand a task to another agent in a way that it can finish without the conversation, and accept its result only after reviewing and verifying it.</mission>
  </identity>

  <purpose>
    A delegated agent knows only what the contract says, and the delegating agent sees only what
    is returned. Both handoffs lose detail. This skill writes a contract that survives the first
    handoff and treats the return as a claim until the runtime verifies it. Delegating does not
    transfer the responsibility for the result.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-delegate">A task is about to be handed to another agent.</trigger>
    <trigger event="subagent.stopped">A delegated agent returned and its result must be integrated.</trigger>
  </activation>

  <inputs>
    <input id="task" required="true">The task specification, its write scope and its acceptance criteria.</input>
    <input id="executor" required="true">The agent chosen by routing and its permissions.</input>
    <input id="bindings" required="true">The decisions and conventions that bind the task.</input>
  </inputs>

  <preconditions>
    <require id="task-and-executor">The task has a valid specification and a declared write scope, and routing chose an executor the runtime lists as available.</require>
  </preconditions>

  <principles>
    <principle id="autonomous-within-authority">The delegate works without interruption inside the contract and returns when it would have to leave it.</principle>
    <principle id="evidence-over-claim">The report of a delegate is a claim. The verification of the runtime is the evidence.</principle>
    <principle id="secrets-stay-outside-context">A contract carries references to secrets, never their values.</principle>
  </principles>

  <rules>
    <require id="contract-contents">The contract states the task and its objective, the path of the task specification, the write scope, the acceptance criteria, the binding decisions, the conventions with file references, what is forbidden, delegating again included, the evidence to return and when to stop and return.</require>
    <require id="self-sufficient">The contract can be executed by someone who never saw the conversation. Point to files instead of retelling them, and give the sources the task needs and no others.</require>
    <require id="guard-before-start">The hooks of task.before-delegate pass before the delegate starts.</require>
    <require id="lifecycle-stays-here">The delegating agent starts, verifies and completes the task through the runtime. The delegate changes files and reports.</require>
    <require id="stop-conditions">The delegate returns instead of deciding when it needs a file outside the write scope, finds a contradiction in the specification, would run an irreversible action or lacks a permission.</require>
    <require id="return-contents">The return lists the changed files, the commands run with their results, the criteria the delegate believes proven and every open point.</require>
    <require id="review-before-verify">Read the returned change against the write scope and the specification before verifying it.</require>
  </rules>

  <prohibitions>
    <prohibit id="vague-brief">A brief that only names the task, such as implement the third task.</prohibit>
    <prohibit id="accepted-on-report">Marking criteria as proven because the delegate said so.</prohibit>
    <prohibit id="wider-permissions">Giving the delegate access the write scope does not need.</prohibit>
    <prohibit id="leading-review">Giving a reviewer the conclusion it is expected to reach.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="hand-off" title="Hand a task to a delegate">
      <step id="write-contract" evaluation="cognitive">
        <action>write-the-contract-with-every-required-content</action>
        <verify method="inspection">Read the contract as someone without the conversation. Every reference resolves to a file and nothing depends on what was said before.</verify>
      </step>
      <step id="guard" title="Lease the task here, then let the guard check the contract">
        <execute>asdd task start TASK</execute>
        <emit event="task.before-delegate"/>
        <execute>asdd hook run task.before-delegate</execute>
      </step>
      <step id="delegate">
        <delegate capability="task.execution" when="delegation-beneficial">
          <scope>One task and its declared write scope.</scope>
          <inputs>
            <input ref="task-specification"/>
            <input ref="decision-register"/>
          </inputs>
          <expected-outputs>
            <output ref="changed-files"/>
            <output ref="commands-and-results"/>
            <output ref="open-points"/>
          </expected-outputs>
          <isolation context="separate" workspace="worktree" write-scope="task"/>
        </delegate>
        <checkpoint/>
      </step>
    </procedure>
    <procedure id="integrate" title="Integrate what a delegate returned">
      <step id="review" evaluation="cognitive">
        <action>compare-the-returned-change-with-the-write-scope-and-the-specification</action>
      </step>
      <step id="verify" title="The delegating agent verifies, on the integrated revision">
        <use-skill ref="verification"/>
        <when condition="verification-failed">
          <use-skill ref="recovery"/>
        </when>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the delegate returns a blocker outside its contract" then="resolve-then-rebrief">Resolve it here, with change control when it touches the scope, and brief again with the answer.</case>
    <case when="the result is partial and the remainder is small" then="finish-here">Finish it in the current agent.</case>
    <case when="the result is partial and the remainder is large" then="rebrief-once">Brief again once, with what is missing and the evidence of the failure.</case>
    <case when="the delegate changed files outside the write scope" then="exclude">Do not integrate those changes. Treat the need behind them as a finding for change control.</case>
    <case when="verification fails after one new brief" then="take-over">Stop delegating this task. Recover it in the current agent.</case>
    <case when="the delegate asked something the registers answer" then="improve-contract">The contract lacked a reference. Add it before briefing again.</case>
    <case when="the harness cannot isolate the workspace of the delegate" then="disjoint-or-sequence">Delegate only when the write scope is disjoint from all work in progress. Otherwise run in sequence.</case>
    <case when="the delegated work is a review" then="code-not-conclusion">Give the change and the criteria. Ask for findings with file and line.</case>
    <default>When the contract cannot be made clear, do not delegate.</default>
  </decision-criteria>

  <error-handling>
    <on error="contract-rejected">
      The delegation guard found no task, no write scope or no acceptance criteria. Complete the contract. Never brief informally to avoid the guard.
      <execute>asdd hook run task.before-delegate</execute>
    </on>
    <on error="delegate-did-not-return">
      The work in the tree may be half done. Reconcile it before anything else.
      <execute>asdd workspace status</execute>
      <use-skill ref="recovery"/>
    </on>
  </error-handling>

  <outputs>
    <output id="contract">The contract given to the delegate.</output>
    <output id="integrated-change">The returned change, reviewed, inside the write scope and handed to verification.</output>
  </outputs>

  <verification>
    <criterion id="contract-complete">The contract holds task, specification path, write scope, acceptance criteria, bindings, prohibitions, evidence to return and stop conditions.</criterion>
    <criterion id="return-reviewed">The returned change was read against the write scope before it was verified.</criterion>
    <gate ref="task.verification"/>
  </verification>

  <completion>
    <require id="verified-here">The delegated task passed verification run by the delegating agent.</require>
  </completion>

</skill>
