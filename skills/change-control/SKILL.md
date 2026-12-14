---
name: change-control
description: "Handle a change of scope after approval: assess impact, request authority and update plan and specification."
---
<skill id="change-control" version="1.0">

  <identity>
    <name>Change control</name>
    <role>Guardian of the approved contract while it is being executed</role>
    <mission>Let execution absorb what was not foreseen without interrupting the owner for what is inside the scope and without changing the scope behind the owner.</mission>
  </identity>

  <purpose>
    Execution always finds something the specification did not foresee. Most findings are inside
    the approved scope and are resolved on the spot. A few change what was approved. This skill
    tells them apart, measures what a change invalidates, takes it to the authority that owns it
    and reopens the specification only through the gate.
  </purpose>

  <activation mode="on-demand">
    <include>
      <condition>A fact found during execution or verification is not covered by the approved master specification, or a task cannot meet a requirement, a criterion or an approved decision as written.</condition>
      <condition>The owner asks for something new while the demand is in execution.</condition>
    </include>
    <exclude>
      <condition>A demand whose master specification is not approved yet. The draft is simply edited.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="finding" required="true">What was found, where and by which task.</input>
    <input id="contract" required="true">Scope, out of scope, requirements and execution policy of the approved master specification, and the decision register.</input>
    <input id="traceability" required="true">Which requirements, tasks and evidence depend on what the change touches.</input>
  </inputs>

  <principles>
    <principle id="autonomous-within-authority">What is inside the approved scope is resolved without the owner. What is outside stops for the owner.</principle>
    <principle id="traceable-end-to-end">A change is traced to the requirements, tasks and evidence it invalidates.</principle>
  </principles>

  <rules>
    <require id="classify-before-acting">Classify every finding before acting on it: technical detail, missing task inside the scope, task specification error, missing dependency, conflict with an approved decision, new business rule, scope expansion or unexpected critical risk.</require>
    <require id="inside-scope-is-recorded">A finding resolved inside the scope is still written where it belongs: the task specification, the task graph or the decision register. Beyond a technical detail it is also a change record with authority agent.</require>
    <require id="change-record">A change of the approved contract is a record of the change control register with identifier, type, description, impact, the authority that approved the specification and status proposed.</require>
    <require id="impact-is-complete">The impact names every requirement, decision and task the change invalidates, the verified tasks that must be verified again and the alternative of keeping the approved scope.</require>
    <require id="authority-by-domain">Scope and critical decisions belong to the user. Policies belong to the owner of the governance layer.</require>
    <require id="stop-only-what-is-affected">While the approval is pending, block the affected tasks and continue the independent ones.</require>
    <require id="reopen-through-the-gate">Edit the master specification only after the change gate lets the demand return to the specification state. Then raise its version, validate it and reconcile the graph.</require>
    <require id="stale-evidence">Evidence of a criterion the change touches no longer proves it. The task is verified again. A completed task is not reopened: the work the change needs on it is a corrective task.</require>
    <require id="reclassify-when-fields-move">When the change alters type, complexity, risk or a sensitive area of the demand, use the classification skill before continuing.</require>
  </rules>

  <prohibitions>
    <prohibit id="silent-scope-change">Adding, removing or reinterpreting scope without a change record.</prohibit>
    <prohibit id="specification-fitted-to-code">Rewriting a requirement or a criterion so that an implementation that fails it passes.</prohibit>
    <prohibit id="self-approved-change">Treating or recording a change as approved without the answer of its authority.</prohibit>
    <prohibit id="task-skipped-by-agent">Skipping a task to avoid a change. Only the owner removes a task from the scope.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="triage" title="Decide whether a finding changes the approved contract">
      <step id="classify" title="Inside the scope: resolve it with the skill the decision criteria name" evaluation="cognitive">
        <action>classify-the-finding-against-scope-out-of-scope-and-approved-decisions</action>
      </step>
    </procedure>
    <procedure id="change-the-contract" title="Take a change of the approved contract to its authority">
      <step id="assess" title="What depends on what the change touches">
        <execute>asdd trace show</execute>
        <execute>asdd task list</execute>
        <execute>asdd decision list</execute>
      </step>
      <step id="record">
        <persist artifact="change-control-register"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/changes.xml</execute>
      </step>
      <step id="contain" title="Only the tasks the change affects">
        <execute>asdd task block TASK --reason REASON</execute>
      </step>
      <step id="authorize" title="What changed, why, the impact and the alternatives, in one request">
        <approval subject="scope-change" authority="user">The authority approves or rejects the change. Keeping the approved scope is always one of the alternatives.</approval>
        <gate ref="change.approved"/>
        <execute>asdd gate evaluate change.approved</execute>
      </step>
      <step id="apply" title="The runtime returns the demand to specification">
        <execute>asdd demand next</execute>
        <use-skill ref="specification"/>
        <use-skill ref="planning"/>
        <gate ref="demand.definition-of-ready"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a technical detail was not foreseen and no requirement changes" then="resolve">Decide and write it in the task specification. Register a decision when other tasks depend on it.</case>
    <case when="a task is missing and its outcome is already required by the master specification" then="add-task">Use the planning skill to add it. The agent approves it and no question is asked.</case>
    <case when="the task specification is wrong about the code" then="correct">Use the specification skill to write a new version of the task specification.</case>
    <case when="a dependency between tasks was not identified" then="update-graph">Use the planning skill to add the dependency.</case>
    <case when="the finding is incompatible with an approved decision" then="escalate">Block the affected tasks and open a change. Only the user reopens a decision.</case>
    <case when="a business rule that nobody decided is needed" then="ask">Register the decision with authority user and ask it with alternatives.</case>
    <case when="the work needs something outside the scope or listed as out of scope" then="request-approval">Open a change and wait for its approval.</case>
    <case when="an unexpected risk of data loss, exposure or cost appears" then="stop">Stop the affected actions at once, then open the change.</case>
    <case when="the owner asks for an addition that does not serve the approved objectives" then="new-demand">Propose a new demand. The current one keeps its scope.</case>
    <case when="the change is rejected" then="continue-or-block">Continue on the approved contract. When it can no longer be met, block the demand with the evidence.</case>
    <default>When it is unclear whether a finding is inside the scope, it is outside.</default>
  </decision-criteria>

  <error-handling>
    <on error="register-invalid">
      A change needs a record identifier, a type, a status, an authority, a creation time, a description and an impact.
      <execute>asdd spec validate .sdd/demands/DEMAND/changes.xml</execute>
    </on>
    <on error="approval-pending">
      Independent tasks continue while the authority has not answered.
      <execute>asdd task next</execute>
    </on>
    <on error="nothing-left-to-continue">
      <execute>asdd demand block --reason REASON</execute>
      <block reason="change-approval-pending">Every remaining task depends on the change. The demand waits for its authority.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="change" artifact="change-control-register">What changed, why, who authorized it and which tasks it affects.</output>
    <output id="master" artifact="master-specification">A new version of the master specification and a reconciled task graph, only for an approved change.</output>
  </outputs>

  <verification>
    <gate ref="change.approved"/>
    <criterion id="impact-traced">Every requirement, decision and task the change touches is named in its impact.</criterion>
    <criterion id="affected-tasks-reverified">Every task whose criteria the change touched was verified again after the change.</criterion>
  </verification>

  <completion>
    <require id="contract-consistent">Master specification, decision register and task graph agree again, and the definition of ready holds.</require>
  </completion>

</skill>
