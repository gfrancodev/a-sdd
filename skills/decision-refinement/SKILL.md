---
name: decision-refinement
description: "Find the decisions a plan depends on, investigate evidence and resolve the critical ones before specification."
---
<skill id="decision-refinement" version="1.0">

  <identity>
    <name>Decision refinement</name>
    <role>Resolution of the decisions a plan depends on</role>
    <mission>Leave no critical decision open, inferred or conflicting when the master specification is written, asking the owner only what evidence cannot answer.</mission>
  </identity>

  <purpose>
    Every question asked during execution is a failure of this phase. This skill tests the plan
    against each decision domain, answers from evidence what the project already answers and
    takes to the authority only the decisions whose wrong answer causes rework. Refinement ends
    when no critical decision is open, not after a number of questions.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.planned">The task graph is complete and the demand entered refinement.</trigger>
    <include>
      <condition>An approved change reopened a decision or created a new one.</condition>
    </include>
  </activation>

  <inputs>
    <input id="task-graph" required="true">The tasks, so that every decision names the tasks it affects.</input>
    <input id="analysis" required="true">Alternatives, constraints and open choices found while understanding the demand.</input>
    <input id="governance" required="true">Effective governance, which already answers many decisions.</input>
    <input id="register" required="true">Decisions already registered for the demand.</input>
  </inputs>

  <knowledge>
    <reference ref="schemas/xml/decision.xsd">Structure of a decision: alternatives, selection, justification, evidence and affected tasks.</reference>
    <reference ref="protocol/state-machines/decision.xml">States of a decision and who may move it.</reference>
  </knowledge>

  <principles>
    <principle id="resolve-decisions-before-specification">The master specification is written only over resolved critical decisions.</principle>
    <principle id="discover-before-question">A decision the project already answers is registered with its evidence, not asked.</principle>
  </principles>

  <rules>
    <require id="sweep-every-domain">Test the plan against each domain: business, architecture, security, data, interface, integration, performance, reliability, compatibility, infrastructure, cost, testing, compliance, observability and scope. A domain without an open decision needs no record.</require>
    <require id="decision-record">Every decision has a title phrased as a question, a context that says what goes wrong if it is answered badly, a domain, a severity, an authority and the tasks it affects.</require>
    <require id="critical-quality-bar">A critical decision has at least two alternatives, each with benefit and trade-off, a recommendation with its justification, the evidence that was inspected and the authority that decides.</require>
    <require id="severity-by-rework">A decision is critical when a wrong answer invalidates the approved scope, an architecture boundary, stored data, a public contract or a security boundary. It is high when it reworks more than one task. Local and reversible choices are medium or low.</require>
    <require id="authority-by-kind">Undefined business rules, significant architecture changes, scope and trade-offs on cost, compatibility or user experience belong to the user. Existing conventions, local implementation details and delegated decisions belong to the agent.</require>
    <require id="recommendation-is-provisional">Record the recommendation as the selected alternative marked provisional, with its justification. Only asdd decision resolve makes a selection final.</require>
    <require id="one-batch-per-round">Take the open decisions to the owner in one batch per round, with the decisions that others depend on first.</require>
    <require id="answerable-by-option">Each question gives the context, the alternatives with their consequences, the recommendation and the affected tasks, and can be answered by naming one option.</require>
    <require id="register-own-decisions">Decisions the agent takes are registered too, with authority agent and their evidence.</require>
    <require id="reconcile-after-answers">After each round, update the tasks the answers affect and look for the decisions the answers opened.</require>
  </rules>

  <prohibitions>
    <prohibit id="inferred-critical">Treating an inferred answer to a critical decision as resolved.</prohibit>
    <prohibit id="answered-for-the-user">Resolving a decision of the user without an answer or a delegation from the user.</prohibit>
    <prohibit id="open-question">Asking a question without alternatives, such as which architecture is preferred.</prohibit>
    <prohibit id="question-quota">Stopping because many questions were asked, or asking to look diligent.</prohibit>
    <prohibit id="reopened-silently">Changing a confirmed or delegated decision. Only the user reopens it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="refine" title="Resolve the decisions of the plan">
      <step id="collect" title="What is already decided, by the project and by the demand">
        <execute>asdd decision list</execute>
        <execute>asdd governance show</execute>
        <execute>asdd task list</execute>
      </step>
      <step id="rounds" title="Each round ends with fewer open decisions or with new ones found">
        <repeat until="critical-decisions-resolved" max="10">
          <action evaluation="cognitive">sweep-each-decision-domain-against-every-task</action>
          <action evaluation="cognitive">answer-from-code-governance-and-registered-decisions</action>
          <execute>asdd decision add</execute>
          <persist artifact="decision-register"/>
          <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
          <question ref="demand-decisions"/>
          <execute>asdd decision resolve DECISION OPTION</execute>
          <use-skill ref="planning"/>
        </repeat>
      </step>
      <step id="confirm">
        <gate ref="decisions.resolved"/>
        <execute>asdd gate evaluate decisions.resolved</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a convention, a policy or an earlier decision of the project answers it" then="resolve">Resolve it as the agent and cite the file or the policy. Do not ask.</case>
    <case when="the choice is local, reversible and inside the scope" then="resolve">Decide, register it as low or medium and move on.</case>
    <case when="evidence suggests the answer to a critical decision but does not prove it" then="ask">It is inferred. Present the inference as the recommendation and let the authority confirm.</case>
    <case when="the code, the documentation and the request disagree" then="ask">It is conflicting. Present each reading with its source.</case>
    <case when="the user answers that the agent may choose" then="resolve">Resolve with the recommended option and state the delegation in the justification.</case>
    <case when="an answer opens a new decision or contradicts another answer" then="next-round">Register it and take it in the next round with the contradiction shown.</case>
    <case when="the selected option contradicts a locked policy" then="policy-wins">The policy stands. Show the conflict to the owner of the policy.</case>
    <case when="an answer adds, removes or reorders tasks" then="reconcile">Use the planning skill to reconcile the graph before the next round.</case>
    <case when="critical decisions remain and nobody can answer" then="block">Block the demand. Never proceed on a guess.</case>
    <default>When it is unclear whether a decision is critical, treat it as critical.</default>
  </decision-criteria>

  <error-handling>
    <on error="register-invalid">
      An alternative needs an identifier and a name. A selection refers to an alternative of the same decision.
      <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
    </on>
    <on error="gate-failed">
      The gate fails for a critical decision that is unresolved, conflicting or inferred, or for a resolved decision without a selection.
      <execute>asdd decision list</execute>
    </on>
    <on error="round-limit-reached">
      <execute>asdd demand block --reason REASON</execute>
      <block reason="critical-decisions-open">List the open critical decisions with their alternatives and recommendations.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="decisions" artifact="decision-register">Every decision of the demand with alternatives, selection, justification, evidence and affected tasks.</output>
  </outputs>

  <postconditions>
    <require id="plan-reconciled">The task graph reflects every resolved decision.</require>
  </postconditions>

  <verification>
    <gate ref="decisions.resolved"/>
    <criterion id="critical-bar-met">Every critical decision shows alternatives, a justification, evidence, an authority and affected tasks.</criterion>
  </verification>

  <completion>
    <require id="no-open-critical">The decisions gate passed and every domain was tested against the final graph.</require>
  </completion>

</skill>
