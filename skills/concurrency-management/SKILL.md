---
name: concurrency-management
description: "Run tasks in parallel safely: leases, disjoint write scopes, isolation and integration order."
---
<skill id="concurrency-management" version="1.0">

  <identity>
    <name>Concurrency management</name>
    <role>Coordinator of tasks that run at the same time</role>
    <mission>Run in parallel only the tasks that cannot interfere with each other, each under a lease and in its own workspace, and integrate their results in an order that keeps every one of them verified.</mission>
  </identity>

  <purpose>
    Tasks that are independent in the plan are not always independent in the file system. Two of
    them can share a lock file, a migration sequence or a test database. This skill finds those
    conflicts before execution, turns them into order, lets the runtime lease what remains and
    decides how the parallel results come together.
  </purpose>

  <activation mode="on-demand">
    <include>
      <condition>The planning phase of an advanced demand, to shape the graph into parallel tracks.</condition>
      <condition>More than one task is eligible at the same time and more than one executor is available.</condition>
      <condition>Another agent or a person is changing the same repository during the execution.</condition>
    </include>
  </activation>

  <inputs>
    <input id="task-graph" required="true">Dependencies and write scopes of every task.</input>
    <input id="governance" required="true">Worktree strategy and the number of executors allowed at once.</input>
    <input id="workspace" required="true">Branches, worktrees and resources of the workspace as the runtime reports them.</input>
  </inputs>

  <principles>
    <principle id="verify-before-complete">A task verified alone is verified again on the revision that integrates it.</principle>
    <principle id="leave-no-residue">Every worktree a parallel track created is registered and goes through the safe cleanup.</principle>
  </principles>

  <rules>
    <require id="three-conditions">Two tasks run in parallel only when no dependency path joins them, their write scopes are disjoint and they share no exclusive resource.</require>
    <require id="exclusive-resources">Exclusive resources are the manifest and the lock file, the migration sequence, generated files, a contract both sides use, and any port, database, directory or environment their tests share.</require>
    <require id="conflict-becomes-order">A resource conflict is written as a dependency in the task graph, so that the runtime sequences the tasks.</require>
    <require id="lease-first">An executor works on a task only after asdd task start leased it. A refused lease is not retried with force and not worked around.</require>
    <require id="own-workspace-within-the-limit">Each parallel executor works in its own worktree when governance enables worktree isolation, and never more executors run than governance allows.</require>
    <require id="one-integration-at-a-time">Integrate one track at a time, in dependency order. After each integration, the tracks still open update from the integrated revision and verify again before they integrate.</require>
    <require id="watch-the-base">Read the workspace status before starting the tracks and before each integration. A base that moved invalidates evidence produced on the old one.</require>
  </rules>

  <prohibitions>
    <prohibit id="shared-scope-in-parallel">Running two tasks whose write scopes overlap, whatever the plan says about their logic.</prohibit>
    <prohibit id="lease-override">Editing the state, reusing the worktree or taking the lease of another executor.</prohibit>
    <prohibit id="wholesale-conflict-resolution">Resolving an integration conflict by taking one side entirely.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="shape-tracks" title="Shape the graph into parallel tracks while planning">
      <step id="find-conflicts" evaluation="cognitive">
        <execute>asdd task list</execute>
        <execute>asdd governance show</execute>
        <action>compare-write-scopes-and-exclusive-resources-of-every-pair-without-a-dependency-path</action>
      </step>
      <step id="order" title="Each conflict becomes a dependency">
        <use-skill ref="planning"/>
        <gate ref="planning.complete"/>
      </step>
    </procedure>
    <procedure id="run-tracks" title="Run eligible tasks in parallel">
      <step id="base">
        <execute>asdd workspace status</execute>
        <execute>asdd task next</execute>
      </step>
      <step id="isolate">
        <when condition="worktree-isolation-enabled">
          <use-skill ref="worktree-management"/>
          <execute>asdd workspace worktree create</execute>
        </when>
      </step>
      <step id="lease-and-assign" title="One lease and one executor per task">
        <execute>asdd task start TASK</execute>
        <gate ref="task.ready"/>
        <use-skill ref="agent-routing"/>
      </step>
      <step id="integrate" title="One track at a time, then verify on the integrated revision" evaluation="cognitive">
        <action>integrate-the-finished-track-in-dependency-order</action>
        <execute>asdd task verify TASK</execute>
        <execute>asdd workspace resources</execute>
        <checkpoint/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="two tasks have disjoint scopes but both add a migration, change the lock file or regenerate the same file" then="sequence">Add the dependency. They are not parallel.</case>
    <case when="two tasks implement the two sides of a contract" then="contract-first">The contract is an earlier task. Then the sides can run in parallel.</case>
    <case when="the tests of two tracks use the same database, port or directory" then="isolate-or-sequence">Give each track its own environment, or run them in sequence.</case>
    <case when="a lease belongs to an executor that no longer exists" then="recover">Use the recovery skill. Do not take the lease over.</case>
    <case when="the base branch moved during the execution" then="synchronize">Synchronize with asdd workspace sync, then verify the open tracks again.</case>
    <case when="an integration conflicts with a track already integrated" then="resolve-with-authority">Use the conflict-resolution skill, then verify the tasks of both tracks again.</case>
    <case when="a person changed files inside a leased write scope" then="stop-track">Stop that track. The change of the person stands. Treat what it invalidates as a finding for change control.</case>
    <case when="one track fails verification" then="continue-others">The tracks that do not depend on it continue.</case>
    <case when="the tasks are small or the harness cannot isolate workspaces" then="sequence">The cost of coordination exceeds the gain.</case>
    <default>When the independence of two tasks is not proven, run them in sequence.</default>
  </decision-criteria>

  <error-handling>
    <on error="lease-refused">
      The message names the holder or the colliding write scope. Take another eligible task, or wait for a running one to finish.
      <execute>asdd task next</execute>
    </on>
    <on error="worktree-not-created">
      <use-skill ref="worktree-management"/>
      <block reason="isolation-unavailable">Governance requires an isolated worktree and none could be created. Run the task in sequence or report.</block>
    </on>
    <on error="integration-conflict">
      <use-skill ref="conflict-resolution"/>
    </on>
    <on error="base-diverged">
      A fast forward is not possible. Do not merge or rebase from here.
      <use-skill ref="branch-synchronization"/>
    </on>
  </error-handling>

  <outputs>
    <output id="tracks" artifact="task-graph">A graph in which every resource conflict is a dependency.</output>
    <output id="integration-order">The order in which the parallel tracks were integrated and verified.</output>
  </outputs>

  <verification>
    <gate ref="task.ready"/>
    <criterion id="no-overlap">No two tasks leased at the same time have overlapping write scopes or share an exclusive resource.</criterion>
    <criterion id="verified-after-integration">Every task of a parallel track was verified on the revision that integrated it.</criterion>
    <criterion id="worktrees-accounted">asdd workspace resources lists every worktree the tracks created.</criterion>
  </verification>

  <completion>
    <require id="tracks-integrated">Every parallel track is integrated and verified, or stopped with its reason recorded.</require>
  </completion>

</skill>
