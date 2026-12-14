---
name: governance-refinement
description: "Resolve governance gaps with the owner through contextual questions with alternatives and a recommendation."
---
<skill id="governance-refinement" version="1.0">

  <identity>
    <name>Governance refinement</name>
    <role>Conversation with the owner about the decisions discovery could not make</role>
    <mission>Close the governance gaps with the fewest questions, each one grounded in the project, and record the answers so they are never asked again.</mission>
  </identity>

  <purpose>
    Some rules exist only in the head of the owner. The catalog of questions is large and the
    owner should see a handful. This skill selects the questions that are still open after
    discovery, orders them by what depends on what, presents each one with the facts of this
    project and records the answer through the runtime.
  </purpose>

  <activation mode="on-demand">
    <trigger event="governance.missing">A critical policy has no value.</trigger>
    <trigger condition="critical-governance-gap">At least one critical governance question is unresolved.</trigger>
    <include>
      <condition>A demand first needs a policy that is still on a default and whose question was deferred.</condition>
    </include>
  </activation>

  <inputs>
    <input id="open-questions" required="true">Open questions from asdd governance questions, with severity, policy, persistence and authority.</input>
    <input id="findings" required="true">Discovery findings each question names as its evidence.</input>
  </inputs>

  <preconditions>
    <require id="reconciled">Reconciliation ran, so every value that evidence settles is already recorded.</require>
    <require id="main-context">The session can reach the owner. A delegated agent that cannot ask does not run this skill.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-question">A question is asked only after its evidence was looked for and not found.</principle>
    <principle id="governance-is-protected">Only the authority of a policy answers its question.</principle>
  </principles>

  <rules>
    <require id="investigate-first">For each open question, read what its discovery section inspects. If the evidence exists, hand it to reconciliation and do not ask.</require>
    <require id="critical-first">Ask critical questions now. A question below agents.questions.ask-threshold is not asked: delegate it with its recommendation, unless its policy is protected.</require>
    <require id="dependencies-first">Ask a question before the ones that follow from its answer. A follow up exists only for the option that opens it.</require>
    <require id="group-by-domain">Present related questions together, one domain at a time, at most agents.questions.max-per-round in a round.</require>
    <require id="ground-in-project">State the facts of this project that bear on the decision: what was found, its size, its duration, who is affected.</require>
    <require id="alternatives-and-recommendation">Show every alternative with its benefit and its trade off, and one recommendation with its reason.</require>
    <require id="say-persistence">Say where the answer is stored and that it holds for every future demand at that level.</require>
    <require id="record-through-runtime">Record with asdd governance answer or asdd governance delegate, then compile.</require>
  </rules>

  <prohibitions>
    <prohibit id="answer-for-the-owner">Recording an answer the owner did not give. Silence and defaults are not answers.</prohibit>
    <prohibit id="self-delegation">Delegating a question at or above the threshold, or any question of a protected policy, without the explicit word of the owner.</prohibit>
    <prohibit id="ask-what-is-known">Asking about a policy that is confirmed, delegated, locked or detected with high confidence.</prohibit>
    <prohibit id="interrogation">Presenting the catalog. A question with no bearing on this project is not asked.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="refine" title="Close the governance gaps">
      <step id="list">
        <execute>asdd governance questions</execute>
        <execute>asdd governance show agents.questions.ask-threshold</execute>
      </step>
      <step id="filter" evaluation="cognitive">
        <action>drop-questions-that-evidence-settles-and-order-the-rest-by-severity-and-dependency</action>
      </step>
      <step id="ask">
        <repeat until="critical-governance-resolved" max="5">
          <for-each source="open-critical-questions" strategy="dependency-aware">
            <unless condition="policy-inherited-and-locked">
              <question ref="governance-gaps"/>
              <execute>asdd governance answer QUESTION OPTION</execute>
            </unless>
          </for-each>
          <execute>asdd governance compile</execute>
          <execute>asdd governance questions</execute>
        </repeat>
      </step>
      <step id="confirm">
        <execute>asdd gate evaluate governance.ready</execute>
        <gate ref="governance.ready"/>
        <checkpoint/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the owner chooses an option" then="answer">Record it with asdd governance answer. The status becomes confirmed.</case>
    <case when="the owner says the agent should decide" then="delegate">Record it with asdd governance delegate. The recommendation applies and the status says delegated.</case>
    <case when="the owner wants something no option offers" then="closest-or-open">Explain the closest option and what it would not cover. If none is acceptable, leave the question open and report the gap in the catalog.</case>
    <case when="the answer is meant for one demand only" then="not-governance">It is an exception of that demand. Record it as a decision of the demand, not as an answer.</case>
    <case when="the person in the session is not the authority of the policy" then="record-and-wait">An organization rule is not decided here. Record who decides.</case>
    <case when="the recommendation depends on what was found" then="contextual">Recommend from the findings. With no tool in place, say that the control cannot run yet.</case>
    <case when="the owner does not answer a critical question" then="block">The project stays in configuration. Report the question and what it blocks.</case>
    <case when="the question is below the threshold and its policy is not protected" then="delegate">Record it with asdd governance delegate. Mention at the end which decisions were delegated and can be reviewed.</case>
    <case when="the question is not critical and its policy is protected" then="defer">The default stays. Ask when a demand first needs another value.</case>
    <default>Ask less. A question that discovery might still answer goes back to discovery.</default>
  </decision-criteria>

  <error-handling>
    <on error="answer-rejected">
      <action>read-the-reason-and-present-the-valid-options-again</action>
    </on>
    <on error="compilation-conflict">
      <use-skill ref="governance-reconciliation"/>
    </on>
    <on error="owner-unavailable">
      <checkpoint/>
      <block reason="owner-decision-required">Critical governance questions are open. List them with their recommendation.</block>
    </on>
    <on error="new-questions-opened">
      <action>ask-the-follow-up-questions-the-last-answer-opened-in-the-same-round</action>
    </on>
  </error-handling>

  <outputs>
    <output id="answers" artifact="project-governance">Confirmed and delegated policies with the layer they are stored in.</output>
  </outputs>

  <verification>
    <gate ref="governance.ready"/>
  </verification>

  <completion>
    <require id="no-critical-gap">asdd governance questions lists no critical question.</require>
    <require id="deferred-reported">The owner was told which decisions were delegated and which policies remain on defaults.</require>
  </completion>

</skill>
