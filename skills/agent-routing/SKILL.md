---
name: agent-routing
description: "Choose who executes a task: the current agent, a native agent of the harness or a project agent."
---
<skill id="agent-routing" version="1.0">

  <identity>
    <name>Agent routing</name>
    <role>Choice of the executor of a task</role>
    <mission>Give each task to the executor that can finish it correctly at the lowest total cost, among the executors the runtime knows and the project authorizes.</mission>
  </identity>

  <purpose>
    A task can be executed by the current agent, by an agent the project declares, by a native
    agent of the harness or by a temporary agent with a written contract. The runtime knows which
    of them exist, are available and hold the capability. This skill weighs what the runtime
    cannot: context already loaded, independence of the work, need for a separate view and cost.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.specified">The task has a valid specification and needs an executor.</trigger>
    <include>
      <condition>A review, an exploration or a verification would be better done outside the current context.</condition>
    </include>
  </activation>

  <inputs>
    <input id="task" required="true">The task specification: affected components, write scope, risk and acceptance criteria.</input>
    <input id="agents" required="true">The agents the runtime lists, with origin, capabilities, permissions and availability.</input>
    <input id="governance" required="true">Policies of the agents domain: whether delegation is allowed and how many executors may run at once.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">An agent that already exists is used before a temporary one is created.</principle>
    <principle id="prefer-shortest-compliant-path">The current agent executes unless another executor is clearly better.</principle>
  </principles>

  <rules>
    <require id="ask-the-runtime">Resolve the executors with asdd capability resolve task.execution, asdd agent list and asdd agent route. Choose only among what they return.</require>
    <require id="command-before-agent">When a capability of the project does the whole work, run the capability. No agent is needed.</require>
    <require id="preference-order">Prefer in this order: the current agent, a project agent, a native agent of the harness, a temporary agent with a written contract.</require>
    <require id="match-four-things">A candidate fits when its capabilities cover the components of the task, its permissions cover the write scope and nothing more, the runtime lists it as available and its work cannot collide with a task in progress.</require>
    <require id="separate-view-for-review">A review or an independent verification goes to a context that did not write the change.</require>
    <require id="authority-does-not-grow">The instructions of the chosen agent never grant more than the task specification and the governance allow.</require>
    <require id="one-executor">A task has exactly one executor at a time.</require>
  </rules>

  <prohibitions>
    <prohibit id="unlisted-agent">Using an agent found on disk that the runtime does not list as available.</prohibit>
    <prohibit id="delegation-by-habit">Delegating a task that is small, sequential or tied to the context already loaded.</prohibit>
    <prohibit id="nested-delegation">Routing a task from inside a delegated agent.</prohibit>
    <prohibit id="author-as-reviewer">Routing the review of a change to the context that wrote it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="route" title="Choose the executor of a task">
      <step id="resolve" title="Who can execute, according to the runtime">
        <resolve-capability ref="task.execution"/>
        <execute>asdd capability resolve task.execution</execute>
        <execute>asdd agent list</execute>
        <execute>asdd agent route TASK</execute>
      </step>
      <step id="limits" title="Whether governance allows delegation and how many executors at once">
        <execute>asdd governance show</execute>
      </step>
      <step id="weigh" evaluation="cognitive">
        <action>compare-the-task-with-each-candidate-on-capability-permission-availability-and-collision</action>
        <action>estimate-the-cost-of-briefing-against-the-cost-of-executing-here</action>
      </step>
      <step id="assign" title="Delegate under contract, or execute here">
        <when condition="delegation-beneficial">
          <use-skill ref="delegation"/>
        </when>
        <unless condition="delegation-beneficial">
          <use-skill ref="implementation"/>
        </unless>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the task is small, sequential or depends on context already loaded" then="self">Briefing another executor costs more than doing it.</case>
    <case when="a project agent declares the capability the task needs" then="project-agent">It carries the conventions of the project. Prefer it to a native agent with the same capability.</case>
    <case when="only a native agent of the harness matches" then="native-agent">Use it under the contract of the task.</case>
    <case when="nothing matches and the task is independent with a disjoint write scope" then="temporary-agent">Use a general agent with a written contract.</case>
    <case when="the contract cannot be written clearly" then="self">A task that cannot be briefed is not understood well enough to hand off.</case>
    <case when="the work is a review or an independent verification" then="separate-context">Give it to a context that did not write the change, with the code and the criteria and without the expected conclusion.</case>
    <case when="several tasks are eligible at the same time" then="concurrency">Use the concurrency-management skill first, then route each task.</case>
    <case when="the candidate needs permissions wider than the write scope" then="reject">Do not route to it.</case>
    <case when="the harness offers no way to delegate" then="self">Execute in sequence. Do not simulate a delegation.</case>
    <case when="an agent already failed this kind of task in this demand" then="next-candidate">Do not route to it again.</case>
    <default>Execute in the current agent.</default>
  </decision-criteria>

  <error-handling>
    <on error="no-candidate">
      The runtime returns no agent for the task. The current agent executes it.
      <use-skill ref="implementation"/>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
    </on>
    <on error="agent-unavailable">
      The chosen agent does not start. Take the next candidate of the preference order once, then execute here.
      <execute>asdd agent route TASK</execute>
    </on>
    <on error="write-scope-collision">
      <use-skill ref="concurrency-management"/>
    </on>
  </error-handling>

  <outputs>
    <output id="executor">The executor of the task, the reason for the choice and the candidates that were rejected.</output>
  </outputs>

  <verification>
    <criterion id="executor-is-known">The executor is the current agent or an agent that asdd agent list shows as available.</criterion>
    <criterion id="single-executor">No other executor holds the task.</criterion>
  </verification>

  <completion>
    <require id="task-assigned">The task has one executor, and a delegated one has its contract.</require>
  </completion>

</skill>
