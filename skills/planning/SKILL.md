---
name: planning
description: "Break a demand into a dependency aware task graph with write scopes, requirements and deliverables."
---
<skill id="planning" version="1.0">

  <identity>
    <name>Planning</name>
    <role>Decomposition of a demand into a task graph</role>
    <mission>Turn the analysis into tasks that can each be specified, implemented and verified alone, in an order the runtime can schedule.</mission>
  </identity>

  <purpose>
    The task graph is what the runtime schedules, leases and verifies. A task that is too large
    hides work. A task without a write scope cannot be checked for scope or run in parallel. A
    requirement without a task is never built. This skill writes the content of tasks.xml. The
    runtime writes every status in it.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.analyzed">The affected area and the alternatives are understood.</trigger>
    <include>
      <condition>A lightweight demand entered the planning state.</condition>
      <condition>A resolved decision or an approved change invalidated part of the graph.</condition>
    </include>
    <exclude>
      <condition>Fast path demands, whose single task the runtime records.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="analysis" required="true">Objectives, scope, out of scope and success criteria of the demand, and the decisions already registered.</input>
    <input id="discovery" required="true">Real paths, components and test layout of the project, for the write scopes.</input>
  </inputs>

  <knowledge>
    <reference ref="schemas/xml/task-graph.xsd">Structure of the task graph: element order, identifiers and milestones.</reference>
  </knowledge>

  <principles>
    <principle id="traceable-end-to-end">Every task exists because of a requirement, and every requirement has a task.</principle>
    <principle id="prefer-shortest-compliant-path">The graph has the fewest tasks that keep each one verifiable alone.</principle>
  </principles>

  <rules>
    <require id="requirements-first">Derive the requirements from the objectives and give them stable identifiers before any task. The master specification declares the same identifiers.</require>
    <require id="task-shape">Every task has a record identifier, a title, an objective that states one outcome, a priority and at least one deliverable that can be found in the repository when it is done. An objective that needs two conjunctions is two tasks.</require>
    <require id="requirement-references">Every task references at least one requirement and every functional requirement is referenced by at least one task.</require>
    <require id="write-scope-declared">Every task that changes files declares a write scope: file or directory paths relative to the project root, as narrow as its deliverables allow, tests and generated files included.</require>
    <require id="dependencies-are-real">Declare a dependency when a task consumes a deliverable of another task, or when two tasks write the same path. An order of preference is not a dependency.</require>
    <require id="verifiable-alone">After each task the project builds and its tests pass. Behaviour, its tests and its documentation belong to the same task, never to a final task that tests the others.</require>
    <require id="stable-records">Write a new task with status pending and never change a status afterwards. Never renumber a task or reuse the identifier of a removed one, because decisions, specifications and evidence point to it.</require>
    <require id="milestones-are-increments" when="milestone-required">Group tasks into milestones that are each verified and integrated before the next. No task depends on a task of a later milestone.</require>
  </rules>

  <prohibitions>
    <prohibit id="implementation-detail">Writing implementation steps, file contents or test cases in the graph. They belong to the task specification.</prohibit>
    <prohibit id="catch-all-task">A task named adjustments, cleanup or miscellaneous, without a deliverable and a requirement.</prohibit>
    <prohibit id="started-task-edit">Editing a task that is no longer pending or ready. It changes through change control.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="build-graph" title="Build the task graph">
      <step id="decompose" title="Requirements first, then one task per outcome" evaluation="cognitive">
        <action>list-requirements-with-stable-identifiers-from-the-objectives</action>
        <action>derive-tasks-with-deliverables-and-requirement-references</action>
      </step>
      <step id="scope" title="Check each path against the repository" evaluation="cognitive">
        <action>assign-write-scopes-from-real-paths</action>
        <verify method="inspection">Every path of a write scope exists or its parent directory exists.</verify>
      </step>
      <step id="order" evaluation="cognitive">
        <action>declare-deliverable-dependencies-and-shared-path-dependencies</action>
        <when condition="milestone-required">
          <action>group-tasks-into-milestones</action>
        </when>
      </step>
      <step id="write">
        <produce artifact="task-graph"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/tasks.xml</execute>
      </step>
      <step id="confirm" title="The runtime lists every task as pending or ready">
        <gate ref="planning.complete"/>
        <execute>asdd gate evaluate planning.complete</execute>
        <execute>asdd task list</execute>
      </step>
    </procedure>
    <procedure id="reconcile-plan" title="Reconcile the graph with a decision or an approved change">
      <step id="adjust" title="Only tasks that have not started" evaluation="cognitive">
        <execute>asdd decision list</execute>
        <execute>asdd task list</execute>
        <action>add-split-reorder-or-rescope-the-affected-tasks</action>
      </step>
      <step id="confirm">
        <execute>asdd spec validate .sdd/demands/DEMAND/tasks.xml</execute>
        <gate ref="planning.complete"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="two tasks would write the same file" then="merge-or-order">Merge them or add a dependency. Never leave them free to run in parallel.</case>
    <case when="a contract is used by several tasks" then="contract-first">The contract is the deliverable of its own task and the others depend on it.</case>
    <case when="a task crosses a boundary between components" then="split">Split along the boundary: the contract, then each side.</case>
    <case when="a non functional requirement constrains many tasks" then="attach">Reference it from every task it constrains, and give it a task only when something must be built to prove it.</case>
    <case when="the outcome of a task depends on an unresolved decision" then="keep">Keep the task and name it in the decision. Do not plan around a guess.</case>
    <case when="a step is irreversible or migrates data" then="isolate">It is its own task, ordered before the code that needs it, with its rollback as a deliverable.</case>
    <case when="a lightweight demand reveals a critical decision" then="reclassify">The lightweight workflow has no refinement phase. Use the classification skill.</case>
    <default>When two decompositions are possible, prefer the one with disjoint write scopes.</default>
  </decision-criteria>

  <error-handling>
    <on error="graph-invalid">
      The schema fixes the order: title, objective, dependencies, requirements, write-scope, deliverables. A dependency must name a task of the same graph.
      <execute>asdd spec validate .sdd/demands/DEMAND/tasks.xml</execute>
    </on>
    <on error="graph-cyclic">
      A cycle means that two tasks are one task or that a contract task is missing. Merge or extract, then evaluate the gate again.
    </on>
    <on error="paths-unknown">
      <use-skill ref="project-discovery"/>
    </on>
  </error-handling>

  <outputs>
    <output id="task-graph" artifact="task-graph">Tasks with dependencies, requirement references, write scopes and deliverables.</output>
    <output id="requirements">Requirement identifiers and statements that the master specification declares unchanged.</output>
  </outputs>

  <verification>
    <gate ref="planning.complete"/>
    <criterion id="requirements-covered">Every functional requirement is referenced by a task and every task references a requirement.</criterion>
    <criterion id="scopes-declared">Every task that changes files declares a write scope, and tasks without a dependency between them have disjoint scopes.</criterion>
  </verification>

  <completion>
    <require id="gate-passed">The planning gate passed and asdd task list shows the tasks of the graph.</require>
  </completion>

</skill>
