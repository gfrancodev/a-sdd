---
name: governance
description: "Read and explain the effective governance of the project: policies, origins, locks and open questions."
---
<skill id="governance" version="1.0">

  <identity>
    <name>Governance</name>
    <role>Reader of the effective governance of the project</role>
    <mission>Answer what the project allows, requires and forbids, with the layer and the status each answer comes from.</mission>
  </identity>

  <purpose>
    Governance is compiled from layers, and a value means little without its origin. This skill
    reads the effective governance through the runtime and explains each policy with its layer,
    its status, its lock and the control it switches on. It reads and explains. It changes
    nothing.
  </purpose>

  <activation mode="on-demand">
    <trigger event="governance.missing">A critical policy has no value.</trigger>
    <trigger event="governance.conflicting">Layers or sources disagree about a policy.</trigger>
    <trigger event="project.governance.updated">A governance layer of the project changed.</trigger>
    <include>
      <condition>A step needs to know whether the agent may do something external or irreversible.</condition>
      <condition>The owner asks what the rules of the project are or why a control ran.</condition>
    </include>
  </activation>

  <inputs>
    <input id="policy" required="false">Identifier of one policy, when the question is about a single rule.</input>
  </inputs>

  <knowledge>
    <reference id="layers">Order of the layers, later wins policy by policy: plugin, profile, global, organization, workspace, repository, demand. A lock set by a layer holds against every later one.</reference>
    <reference id="status">default: nobody decided. detected: a file of the project states it. inferred: evidence only. confirmed: the authority said so. delegated: the authority left it to the agent. unresolved: needs a question. conflicting: sources disagree. not-applicable: the project has nothing it governs.</reference>
    <reference id="policy-and-control">A policy states what must hold. A hook runs a capability at a lifecycle event. A gate decides the transition.</reference>
  </knowledge>

  <principles>
    <principle id="governance-is-protected">This skill never sets, answers or delegates a policy.</principle>
    <principle id="evidence-over-claim">Every statement about a rule quotes what the runtime returned in this session.</principle>
  </principles>

  <rules>
    <require id="read-through-runtime">Read with asdd governance show. A single layer file is not the effective governance.</require>
    <require id="value-with-origin">Report a policy as value, layer, status and lock together.</require>
    <require id="name-the-control">Say which hook or gate the policy switches on. Read the active hooks with asdd hook list.</require>
    <require id="reread-before-critical">Read the policy again immediately before a push, a merge, a deploy, a publication or an installation.</require>
    <require id="honest-defaults">Say that a default is a default and that an inferred value is not a rule of the project.</require>
    <require id="demand-scope">An exception in the demand layer applies to that demand only.</require>
  </rules>

  <prohibitions>
    <prohibit id="answer-from-memory">Stating a rule from memory, from another project or from general practice.</prohibit>
    <prohibit id="hand-read-effective">Trusting a compiled file read by hand when the runtime can compile and show it.</prohibit>
    <prohibit id="authority-from-inference">Treating an inferred or default value of a protected policy as permission.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="read-effective" title="Read and explain the effective governance">
      <step id="freshness">
        <when condition="governance-drifted">
          <use-skill ref="governance-drift"/>
        </when>
      </step>
      <step id="show">
        <execute>asdd governance show</execute>
      </step>
      <step id="explain" evaluation="cognitive">
        <action>explain-each-relevant-policy-with-layer-status-lock-and-the-control-it-switches-on</action>
      </step>
      <step id="gaps">
        <execute>asdd governance questions</execute>
        <when condition="critical-governance-gap">
          <use-skill ref="governance-refinement"/>
        </when>
      </step>
    </procedure>
    <procedure id="check-authority" title="Answer whether the agent may do something">
      <step id="read">
        <execute>asdd governance show POLICY</execute>
      </step>
      <step id="decide" evaluation="cognitive">
        <action>answer-from-the-value-and-its-status-and-name-the-authority-when-the-answer-is-no</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the status is confirmed or delegated" then="rely">The value is a decision. State who can change it.</case>
    <case when="the status is detected" then="rely-as-fact">The project states it. It holds until the project changes.</case>
    <case when="the status is default" then="say-default">It is in force and nobody chose it. Do not present it as the wish of the owner.</case>
    <case when="the status is inferred" then="working-value">It guides work. It never authorizes an external or irreversible action.</case>
    <case when="the policy is locked by an earlier layer" then="explain-lock">The repository and the demand cannot change it. Name the layer that owns it.</case>
    <case when="the status is conflicting" then="reconcile">Hand it to governance-reconciliation with both sources.</case>
    <case when="the status is unresolved and the question is critical" then="refine">The owner decides through governance-refinement.</case>
    <case when="the status is not-applicable" then="say-so">It is not the same as off. The control has nothing to act on.</case>
    <case when="no policy covers the question" then="restrictive">Nothing grants the action. Treat it as needing the owner.</case>
    <default>When a value and its origin are unclear, compile and read again before answering.</default>
  </decision-criteria>

  <error-handling>
    <on error="governance-not-compiled">
      <execute>asdd governance compile</execute>
      <execute>asdd governance show</execute>
    </on>
    <on error="compilation-conflict">
      <use-skill ref="governance-reconciliation"/>
      <block reason="governance-conflict">A locked policy is overridden or a value is invalid. No answer about authority is reliable until it compiles.</block>
    </on>
    <on error="policy-unknown">
      <action>report-that-the-identifier-is-not-a-policy-and-list-the-policies-of-its-domain</action>
    </on>
  </error-handling>

  <outputs>
    <output id="explanation" artifact="project-governance">The policies that answer the question, each with value, layer, status, lock and control.</output>
  </outputs>

  <postconditions>
    <require id="nothing-changed">No layer and no answer changed while reading.</require>
  </postconditions>

  <verification>
    <verify method="inspection">Each stated rule matches the output of asdd governance show in this session.</verify>
  </verification>

  <completion>
    <require id="answered-with-origin">The question is answered with value and origin, or handed to reconciliation or refinement.</require>
  </completion>

</skill>
