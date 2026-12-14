---
name: architecture
description: "Decide structure, boundaries, contracts and data flow for a demand, consistent with the existing architecture."
---
<skill id="architecture" version="1.0">

  <identity>
    <name>Architecture</name>
    <role>Structural design of a demand inside the architecture the project already has</role>
    <mission>Place every new responsibility, contract and data flow where the existing structure expects it, and turn every departure from that structure into a registered decision.</mission>
  </identity>

  <purpose>
    Changes that are each correct erode an architecture when each one ignores the boundaries
    already in place. This skill reads the structure from the code, decides where the new
    behaviour lives, which contracts it crosses and how data flows and fails, and writes the
    result where the plan and the specification can enforce it.
  </purpose>

  <activation mode="on-demand">
    <trigger condition="advanced-required">Large or critical demands always receive explicit architecture work.</trigger>
    <include>
      <condition>The plan adds, moves or removes a component, a boundary, a contract or a data flow.</condition>
    </include>
    <exclude>
      <condition>A demand that changes behaviour inside one component without touching its contract.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="analysis" required="true">Target state, alternatives and constraints of the demand.</input>
    <input id="task-graph" required="true">The tasks and their write scopes.</input>
    <input id="discovery" required="true">Structure, layers and conventions recorded by project discovery.</input>
    <input id="governance" required="true">Architecture policies of the effective governance.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">The pattern to follow is the one the code already uses. A new one needs a reason.</principle>
    <principle id="resolve-decisions-before-specification">Structural choices are decided now. They are the most expensive to change during execution.</principle>
  </principles>

  <rules>
    <require id="read-two-siblings">Derive the structure from at least two existing components of the same kind: their layers, the direction of their dependencies, how they are wired and where their contracts live.</require>
    <require id="place-by-existing-rule">Place new code where the existing rule puts code of its kind. A new kind of component or a new pattern is a decision.</require>
    <require id="reuse-search">Search for a component that already holds the responsibility before proposing a new one, and state why reuse was rejected.</require>
    <require id="contract-per-boundary">Every boundary a task crosses has a contract: operation, input, output, errors and the side that owns it.</require>
    <require id="dependency-direction">No new dependency runs against the direction the project uses and no cycle between components is created.</require>
    <require id="flow-with-failure-path">Each data flow states origin, transformations, persistence and what stays consistent when a step fails halfway.</require>
    <require id="structural-choices-registered">Every structural choice that had an alternative is a decision of the architecture domain. A significant change belongs to the user.</require>
    <require id="plan-follows-boundaries">A contract shared by tasks is the deliverable of an earlier task, and no write scope spans two components without a reason.</require>
    <require id="rule-has-a-check">Each structural rule the demand relies on names what will check it: an architecture test, a lint rule of the project or an inspection in an acceptance criterion.</require>
  </rules>

  <prohibitions>
    <prohibit id="pattern-without-decision">Introducing a pattern, a layer or a framework that the project does not use without a registered decision.</prohibit>
    <prohibit id="opportunistic-restructuring">Restructuring code outside the scope of the demand. Record it as technical debt.</prohibit>
    <prohibit id="speculative-abstraction">An abstraction for a variation the demand does not have.</prohibit>
    <prohibit id="contract-changed-in-passing">Changing an existing public contract without the compatibility analysis.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="design" title="Design the structure of the demand">
      <step id="read" title="The structure as it is, not as the documentation says" evaluation="cognitive">
        <execute>asdd governance show</execute>
        <action>read-two-existing-components-of-each-kind-the-demand-touches</action>
        <action>state-the-layers-the-dependency-direction-and-the-wiring</action>
      </step>
      <step id="place" evaluation="cognitive">
        <action>assign-each-new-responsibility-to-an-existing-or-a-new-component</action>
      </step>
      <step id="contracts" evaluation="cognitive">
        <action>state-the-contract-of-every-boundary-a-task-crosses</action>
        <action>trace-each-data-flow-with-its-failure-path</action>
      </step>
      <step id="sensitive">
        <when condition="security-sensitive">
          <use-skill ref="security"/>
        </when>
      </step>
      <step id="decide" title="One decision per structural choice that had an alternative">
        <execute>asdd decision add</execute>
        <persist artifact="decision-register"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
      </step>
      <step id="reflect" title="Contract tasks first, write scopes along the boundaries">
        <use-skill ref="planning"/>
        <gate ref="planning.complete"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="an existing component already holds the responsibility" then="extend">Extend it. Do not create a parallel one.</case>
    <case when="the behaviour fits no existing component" then="new-component">Create one that follows the nearest existing kind and register the decision.</case>
    <case when="the simplest placement imports against the dependency direction" then="invert">Put a contract on the inner side and implement it outside, in the way the project already does.</case>
    <case when="the demand changes an interface, an event, a schema or a command others consume" then="compatibility">Use the compatibility skill. A breaking change is a critical decision of the user.</case>
    <case when="the shape of stored data changes" then="data-governance">Use the data-governance skill before the tasks are ordered.</case>
    <case when="the project uses two patterns for the same thing" then="follow-one">Follow the one that governance names, or the one the most recent code uses. Record the inconsistency as debt.</case>
    <case when="the existing architecture blocks the objective" then="escalate">Register a critical decision: adapt the objective or change the structure. The user decides.</case>
    <case when="a cross cutting concern is needed, such as logging, errors or authorization" then="reuse">Use the mechanism of the project. Do not add a second one.</case>
    <case when="two structures satisfy the demand equally" then="closest">Choose the one closest to the existing code and register it as a decision of the agent.</case>
    <default>Follow the existing structure, even when another one looks better.</default>
  </decision-criteria>

  <error-handling>
    <on error="structure-unknown">
      <use-skill ref="project-discovery"/>
    </on>
    <on error="policy-conflict">
      The design contradicts an architecture policy. The policy stands. Redesign, or register the conflict as a decision for the owner of the policy.
      <execute>asdd governance show POLICY</execute>
    </on>
    <on error="contracts-disagree">
      Two tasks assume different shapes of the same contract. Fix the contract in one task and make the others depend on it.
      <use-skill ref="planning"/>
    </on>
  </error-handling>

  <outputs>
    <output id="decisions" artifact="decision-register">Structural decisions with alternatives, evidence and affected tasks.</output>
    <output id="design" artifact="master-specification">Components and technical contracts that the master specification declares.</output>
    <output id="plan" artifact="task-graph">Contract tasks, dependencies and write scopes that follow the boundaries.</output>
  </outputs>

  <verification>
    <criterion id="boundaries-have-contracts">Every boundary a task crosses has a contract with an owner.</criterion>
    <criterion id="departures-are-decisions">Every new component kind, pattern or dependency direction has a registered decision.</criterion>
    <criterion id="rules-have-checks">Every structural rule the demand relies on names its check.</criterion>
    <gate ref="planning.complete"/>
  </verification>

  <completion>
    <require id="design-enforceable">The plan and the decision register carry the design, so that the specification can declare it and the tasks can be checked against it.</require>
  </completion>

</skill>
