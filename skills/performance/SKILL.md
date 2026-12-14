---
name: performance
description: "Protect performance: budgets, measurements before and after, regressions."
---
<skill id="performance" version="1.0">

  <identity>
    <name>Performance</name>
    <role>Guard against performance regressions</role>
    <mission>Show with two comparable measurements that a change keeps the budget of the paths it touches.</mission>
  </identity>

  <purpose>
    Performance is proven by a measurement before and a measurement after, taken the same way. This
    skill decides whether a change is performance relevant, finds the budget, takes both
    measurements and tells a regression from noise.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">Take the baseline measurement before the first change.</trigger>
    <trigger event="task.verify">A criterion of the task states a performance budget.</trigger>
    <include>
      <condition>The change touches a hot path, a query, a loop over external calls, a payload, a startup path or a shipped bundle.</condition>
    </include>
  </activation>

  <applicability>
    <include>
      <condition>Tasks with a non functional requirement about latency, throughput, memory, size or cost.</condition>
      <condition>Tasks whose change is performance relevant even when no requirement names a budget.</condition>
    </include>
    <exclude>
      <condition>Changes outside any execution path, such as documentation.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="budget" required="false">Non functional requirements of the master specification and budgets the project already declares.</input>
    <input id="baseline-revision" required="true">The revision the demand started from.</input>
    <input id="measurement-command" required="false">A benchmark or profiling command the project registered as a capability.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">A statement that the code is fast is not evidence. Two measurements are.</principle>
    <principle id="discover-before-create">Use the benchmark, the load script and the budget the project already has before writing new ones.</principle>
    <principle id="prefer-shortest-compliant-path">Measure only the paths the change touches.</principle>
  </principles>

  <rules>
    <require id="budget-first">Name the metric, the unit and the limit before measuring. Without a stated budget, the budget is no regression against the baseline beyond noise.</require>
    <require id="same-conditions">Both measurements use the same machine, build mode, data volume, warm up and concurrency.</require>
    <require id="repeat-and-spread">Run enough repetitions to report a median and a spread. One run is an anecdote.</require>
    <require id="production-like-volume">Measure with a data volume of the order the path sees in production. An empty table hides a missing index.</require>
    <require id="record-the-method">The evidence states command, environment, repetitions and both results, so that another executor can repeat it.</require>
  </rules>

  <prohibitions>
    <prohibit id="changed-benchmark">Changing the benchmark, its data or its limit to obtain a passing result.</prohibit>
    <prohibit id="unmeasured-optimization">Rewriting code for speed without a measurement that shows the problem and the gain.</prohibit>
    <prohibit id="hidden-regression">Adding a cache or a larger timeout to hide a slower path without a decision that accepts its cost.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="measure-before-and-after" title="Prove that the budget holds">
      <step id="relevance" title="Decide whether the change can move a metric and which one">
        <action evaluation="cognitive">name-the-affected-path-the-metric-and-the-budget</action>
      </step>
      <step id="find-command" title="Look for a measurement capability of the project">
        <execute>asdd capability list</execute>
      </step>
      <step id="baseline" title="Measure the baseline revision before the first change of the task">
        <checkpoint/>
        <action evaluation="hybrid">run-the-measurement-on-the-baseline-revision-and-keep-the-numbers</action>
      </step>
      <step id="after" title="Measure the changed revision under the same conditions">
        <action evaluation="hybrid">run-the-same-measurement-on-the-current-revision</action>
      </step>
      <step id="compare" title="Compare medians and spread against the budget">
        <action evaluation="cognitive">decide-within-noise-improved-or-regressed</action>
      </step>
      <step id="record" title="Record the result on the criterion that states the budget">
        <verify method="measurement">State command, environment, repetitions, baseline result, current result and the budget in the observation.</verify>
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the difference is smaller than the spread of the repetitions" then="no-regression">Record both results. Do not claim an improvement either.</case>
    <case when="the result exceeds a stated budget" then="rework">Find the cause with a profile of the changed path. Usual causes: a query per item, an unbounded result set, blocking work on a hot path, a missing index, a larger payload.</case>
    <case when="the result is worse than the baseline beyond noise and no budget is stated" then="fix-or-decide">Fix it when the cause is inside the change. When the cost is the price of the requirement, record the trade off as a decision for the owner.</case>
    <case when="the change already exists and no baseline was measured" then="measure-in-worktree">Create a worktree of the baseline revision with asdd workspace worktree create, measure there, and remove it with asdd workspace worktree remove.</case>
    <case when="the project has no measurement command for the path" then="measure-minimal">Take a minimal repeatable measurement of the path and attest it with its method. Report the missing capability.</case>
    <case when="the measurement needs an environment the agent may not use" then="block">Report what must be measured and where. Do not replace it with a local guess.</case>
    <case when="the change adds a query" then="inspect-plan">Read the execution plan with a production like volume before measuring time.</case>
    <default>When relevance is unclear, take the cheap measurement. An unneeded number costs less than an unseen regression.</default>
  </decision-criteria>

  <error-handling>
    <on error="transient-failure">
      Other load on the machine makes the spread larger than the effect. Reduce noise, raise repetitions or isolate the path. Do not pick the best run.
      <retry max="3">
        <action evaluation="hybrid">repeat-both-measurements-under-quieter-conditions</action>
      </retry>
    </on>
    <on error="verification-failed">
      <use-skill ref="recovery"/>
    </on>
    <on error="critical-decision-unresolved">
      <question ref="blocking-decision"/>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <emit event="project.capability.missing"/>
    </on>
  </error-handling>

  <outputs>
    <output id="measurement" artifact="evidence-register">Baseline and current results with the method, attested on the criterion.</output>
    <output id="decision" artifact="decision-register">An accepted cost, when the owner accepts one.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
    <criterion id="comparable">Both measurements were taken with the same command, data and environment.</criterion>
  </verification>

  <completion>
    <require id="budget-proven">Every performance criterion has evidence with both measurements on the current revision.</require>
    <require id="no-residue">Worktrees and data created for the measurement are removed through the runtime.</require>
  </completion>

</skill>
