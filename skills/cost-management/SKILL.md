---
name: cost-management
description: "Keep the cost of the work proportional: context, delegation, model choice and tool runs."
---
<skill id="cost-management" version="1.0">

  <identity>
    <name>Cost management</name>
    <role>Proportion between what a demand needs and what its execution spends</role>
    <mission>Deliver correctly at the lowest total cost: the smallest sufficient context, delegation only where it pays, the right executor for each task and no tool run that proves nothing new.</mission>
  </identity>

  <purpose>
    Tokens, agents, pipeline minutes and paid services are spent by small decisions repeated many
    times. The cheapest step is not the cheapest delivery: a weak attempt that fails verification
    twice costs more than one good attempt. This skill names the decisions that drive cost and the
    signs that spending stopped producing progress.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.classified">Complexity and risk set how much process the demand deserves.</trigger>
    <trigger event="task.before-delegate">A delegation is about to spend a new context.</trigger>
    <trigger event="context.compacting">The context reached its limit.</trigger>
    <trigger event="task.verification.failed">A rework cycle is about to start.</trigger>
  </activation>

  <inputs>
    <input id="classification" required="true">Complexity, risk and workflow of the demand.</input>
    <input id="governance" required="true">Limits of the project for rework, concurrency and spending, where governance defines them.</input>
    <input id="history" required="false">Attempts, delegations and runs already spent on the demand.</input>
  </inputs>

  <principles>
    <principle id="prefer-shortest-compliant-path">Cost is cut in planning and repetition, never in controls.</principle>
    <principle id="context-is-progressive">Summaries and queries first. Whole documents only when a query cannot answer.</principle>
    <principle id="reuse-before-install">Evidence, context and results that already exist are reused before they are produced again.</principle>
  </principles>

  <rules>
    <require id="deterministic-first">What a command can check, a command checks. Do not spend reasoning on formatting, linting, type errors or test results.</require>
    <require id="query-not-load">Read the semantic base with asdd query run and asdd index search, and a skill with asdd skill show only when a phase names it.</require>
    <require id="read-the-failure-only">From a failed check read the failing part of its evidence, not the whole output.</require>
    <require id="evidence-is-reusable">Do not repeat a verification on a revision that already has passing evidence. Verify again only after a change.</require>
    <require id="batch-before-push">Collect the fixes of one review or one pipeline failure in a single push. Each push starts a full remote run.</require>
    <require id="change-approach-on-repeat">When the same check fails twice for the same reason, change the approach or the executor. A third identical attempt is waste.</require>
    <require id="report-usage">When the harness shows what a step consumed, report it with asdd metrics record. The runtime compares it with the budget and blocks the demand when an enforced budget is used up.</require>
    <require id="stable-context">Keep the loaded context in a stable order and append to it. Rearranging it defeats the prompt cache of the harness.</require>
    <prohibit id="cut-controls">Skipping a hook, a gate or a verification to save tokens or minutes.</prohibit>
    <prohibit id="unapproved-spend">Starting a paid external service or a remote environment without the owner.</prohibit>
    <prohibit id="delegation-by-default">Delegating a task that is small, depends on the previous one or shares files with another.</prohibit>
  </rules>

  <procedures>
    <procedure id="set-proportion" title="Set how much the demand may spend">
      <step id="read">
        <execute>asdd demand status</execute>
        <execute>asdd governance show</execute>
        <execute>asdd agent list</execute>
      </step>
      <step id="plan" evaluation="cognitive">
        <action evaluation="cognitive">choose-context-depth-delegation-and-executors-from-complexity-and-risk</action>
      </step>
    </procedure>
    <procedure id="before-spending" title="Check before an expensive step">
      <step id="delegate">
        <when condition="delegation-beneficial">
          <execute>asdd agent route TASK</execute>
          <use-skill ref="delegation"/>
        </when>
      </step>
      <step id="compaction">
        <execute>asdd checkpoint save</execute>
        <use-skill ref="context-management"/>
      </step>
      <step id="external">
        <approval subject="external-cost" authority="owner">Needed before any paid service, remote environment or run that is billed. Present the purpose, the expected cost and how it ends.</approval>
      </step>
    </procedure>
    <procedure id="account" title="Report what the demand spent">
      <step id="record">
        <execute>asdd metrics record</execute>
      </step>
      <step id="count">
        <execute>asdd metrics show</execute>
        <execute>asdd task list</execute>
        <execute>asdd evidence list</execute>
        <action evaluation="cognitive">count-delegations-full-suite-runs-and-remote-runs</action>
      </step>
      <step id="report">
        <execute>asdd demand report</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="complexity XS or S on the fast path" then="minimum">One context, no delegation, only the files the change touches and the checks of the affected code.</case>
    <case when="tasks are independent, have clear contracts and disjoint write scopes" then="delegate in parallel">Each agent gets its task specification, the related decisions and the relevant files. Never the history of the demand.</case>
    <case when="the task is mechanical: rename, format, boilerplate, a documentation sync" then="cheapest capable executor">A deterministic tool first, then the smallest model that passes verification.</case>
    <case when="the task is architecture, security sensitive or a root cause diagnosis" then="strongest executor">One good pass costs less than several failed ones and their verification.</case>
    <case when="a delegated agent returned work that fails verification" then="fix in the main context">Delegating again costs another cold start. Do it only when the contract was the problem and is now corrected.</case>
    <case when="a worktree is considered for a small change" then="stay in place">Creating and provisioning it costs minutes and disk for no isolation benefit.</case>
    <case when="the full suite is slow" then="follow the hooks">Affected tests per task, the whole suite once at demand verification. Do not run it between tasks for reassurance.</case>
    <case when="the context is close to its limit" then="checkpoint and compact">Save a checkpoint and continue from the state on disk. Do not reload what a query can answer.</case>
    <case when="the limit of rework attempts is reached" then="block">Stop and report the diagnosis. More attempts need the owner.</case>
    <case when="governance sets a budget and it is used up" then="checkpoint and block">Save the state, report what was spent and what remains to do.</case>
    <default>Spend where it removes a later failure. Save where it only repeats what is already known.</default>
  </decision-criteria>

  <error-handling>
    <on error="rework-loop">
      The same failure came back with the same approach.
      <use-skill ref="recovery"/>
      <block reason="no-progress">Report the attempts, what each one changed and why the check still fails.</block>
    </on>
    <on error="budget-exhausted">
      <checkpoint/>
      <block reason="budget-exhausted">The budget of the demand is used up. The owner extends it or reduces the scope.</block>
    </on>
    <on error="context-overflow">
      <checkpoint/>
      <use-skill ref="context-management"/>
    </on>
    <on error="delegation-overhead">
      Coordination costs more than the tasks. Finish them in the main context in dependency order.
    </on>
  </error-handling>

  <outputs>
    <output id="spending">Rework cycles, delegations, full suite runs, remote runs and paid services used by the demand.</output>
    <output id="waste">Steps that spent without producing progress, as input for continuous improvement.</output>
  </outputs>

  <postconditions>
    <require id="controls-intact">Every mandatory control ran. No saving came from skipping one.</require>
  </postconditions>

  <completion>
    <require id="proportional">The spending of the demand is reported and each expensive step has a reason.</require>
  </completion>

</skill>
