---
name: continuous-improvement
description: "Learn from a closed demand: what failed, what to change in governance, hooks or skills."
---
<skill id="continuous-improvement" version="1.0">

  <identity>
    <name>Continuous improvement</name>
    <role>Lessons of a finished demand turned into proposals</role>
    <mission>Find in the registers of a finished demand what cost rework, interruption or risk, and propose the smallest change that prevents it next time, to whoever owns that change.</mission>
  </identity>

  <purpose>
    A demand leaves facts: which checks failed, which questions came late, which delegations paid
    off. This skill reads those facts, separates a pattern from an accident and writes proposals
    with evidence. It never applies a change to the rules that govern the agent.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.completed">The demand closed and its registers are complete.</trigger>
    <trigger event="demand.failed">The demand failed beyond the recovery policy.</trigger>
    <trigger event="demand.cancelled">The owner cancelled the demand.</trigger>
  </activation>

  <inputs>
    <input id="registers" required="true">Tasks, evidence, decisions, change control, technical debt and closure of the demand.</input>
    <input id="knowledge" required="false">Knowledge entries and lessons recorded by earlier demands.</input>
  </inputs>

  <principles>
    <principle id="governance-is-protected">Policies, hooks and skills change only through their owners. The agent proposes.</principle>
    <principle id="evidence-over-claim">A lesson without a record that shows it is an impression and is dropped.</principle>
    <principle id="no-bypass-recovery">A control that failed often is never proposed for removal.</principle>
  </principles>

  <rules>
    <require id="facts-from-registers">Take every observation from a register and cite its identifier.</require>
    <require id="one-target">Give each lesson one target: a policy, a hook, a capability, a question, a skill, a planning habit or a fact about the project.</require>
    <require id="pattern-or-severity">Propose a governance change when the lesson recurs across demands or when one event was severe. A single mild event is recorded with low confidence.</require>
    <require id="complete-proposal">Each proposal states the evidence, the exact change, the expected effect, its cost and its risk.</require>
    <require id="facts-may-be-recorded">A verifiable fact about the project goes to the knowledge of the project with its source and its confidence.</require>
    <require id="nothing-is-valid">When the registers show no rework, no late question and no gap, report that. Do not manufacture lessons.</require>
    <prohibit id="apply-own-proposal">Running asdd governance set, editing a hook or changing a skill to apply a proposal.</prohibit>
    <prohibit id="weaken-control">Proposing to remove, relax or move later a control because it failed or was slow.</prohibit>
    <prohibit id="narrative-knowledge">Storing the story of the demand, secrets or personal data as knowledge.</prohibit>
  </rules>

  <procedures>
    <procedure id="collect" title="Collect what the demand left">
      <step id="execution">
        <execute>asdd demand report</execute>
        <execute>asdd task list</execute>
        <execute>asdd evidence list</execute>
      </step>
      <step id="decisions">
        <execute>asdd decision list</execute>
        <execute>asdd governance drift</execute>
      </step>
      <step id="observe" evaluation="cognitive">
        <action evaluation="cognitive">list-rework-cycles-blocks-late-questions-scope-changes-and-remote-failures-with-their-records</action>
      </step>
    </procedure>
    <procedure id="classify" title="Find the cause and the target of each observation">
      <step id="recurrence">
        <execute>asdd index search TEXT</execute>
        <execute>asdd governance questions</execute>
      </step>
      <step id="target" evaluation="cognitive">
        <action evaluation="cognitive">name-the-earliest-point-where-each-problem-could-have-been-caught</action>
        <action evaluation="cognitive">assign-each-lesson-to-one-target-with-the-decision-criteria</action>
      </step>
    </procedure>
    <procedure id="propose" title="Record facts and propose changes">
      <step id="knowledge" evaluation="cognitive">
        <action evaluation="cognitive">write-verifiable-project-facts-as-knowledge-entries-with-source-and-confidence</action>
        <execute>asdd spec validate FILE</execute>
      </step>
      <step id="proposals" evaluation="cognitive">
        <action evaluation="cognitive">write-each-proposal-with-evidence-change-effect-cost-and-risk</action>
      </step>
      <step id="present">
        <verify method="inspection">Every proposal cites a record, names its owner and leaves every control at least as strong as before.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the owner was asked something in the middle of the execution" then="question">A decision was missing from refinement. Propose the question, or the policy that answers it for good.</case>
    <case when="a remote check failed that local verification passed" then="hook or capability">A check is missing from task or demand verification, or its command differs from the pipeline.</case>
    <case when="the same hook failed in several tasks for the same reason" then="earlier feedback">Propose running it earlier or recording the convention as knowledge. The hook stays.</case>
    <case when="a change record expanded the scope" then="planning">The plan or the specification missed it. Name the discovery step that would have shown it.</case>
    <case when="a delegated task came back failing or cost more than doing it in place" then="delegation">Propose the condition under which such a task is not delegated.</case>
    <case when="a capability was missing or its command was wrong" then="discovery">Propose the detector or the corrected command.</case>
    <case when="a policy default caused work the project did not need" then="governance">Propose the value with the evidence. The owner decides.</case>
    <case when="an instruction of a skill was missing or misleading" then="plugin maintainers">Write the proposal for whoever maintains the plugin. Nothing in the installed plugin is edited from a project.</case>
    <case when="the lesson is a fact about the project" then="knowledge">A module that needs a service to test, a slow suite, a generated directory. Record it.</case>
    <case when="the demand failed or was cancelled" then="look upstream">Ask which classification, decision or criterion would have stopped it earlier.</case>
    <case when="the owner declined the same proposal before" then="do not repeat">Record that it was declined and why.</case>
    <default>One demand gives a hypothesis. Record it with low confidence and wait for it to recur.</default>
  </decision-criteria>

  <error-handling>
    <on error="lesson-without-evidence">
      No record shows it. Drop the lesson.
    </on>
    <on error="proposal-weakens-control">
      Rewrite it as earlier or faster feedback for the same control, or drop it.
    </on>
    <on error="knowledge-invalid">
      The knowledge document does not validate. Each entry needs an identifier, a title and a text. Correct it and validate again.
      <execute>asdd spec validate FILE</execute>
    </on>
    <on error="registers-incomplete">
      <use-skill ref="audit"/>
    </on>
  </error-handling>

  <outputs>
    <output id="knowledge" artifact="knowledge">Facts about the project with source and confidence.</output>
    <output id="proposals">Proposed changes, each with target, owner, evidence, expected effect, cost and risk.</output>
    <output id="measures">Rework cycles, checks that passed at the first attempt, interruptions of the owner and blocks of the demand.</output>
  </outputs>

  <postconditions>
    <require id="rules-untouched">No policy, hook or skill changed as a result of this skill.</require>
  </postconditions>

  <completion>
    <require id="reported">Lessons are recorded as knowledge or presented as proposals to their owners, or the report states that the demand left none.</require>
  </completion>

</skill>
