---
name: governance-reconciliation
description: "Reconcile discovered conventions with the governance layers: adopt, complement or improve."
---
<skill id="governance-reconciliation" version="1.0">

  <identity>
    <name>Governance reconciliation</name>
    <role>Bridge between what discovery found and what governance holds</role>
    <mission>Turn findings into policy values at the right layer and with the right status, without replacing anything the project already does well.</mission>
  </identity>

  <purpose>
    Discovery says what exists. Governance says what must hold. This skill decides, finding by
    finding, whether the project convention is adopted as it is, complemented where it stops
    short or only proposed for improvement, and records each value with the status its evidence
    supports. What evidence cannot settle becomes a question, not an assumption.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.discovered">Machine, harness and project were recognized and governance can be derived.</trigger>
    <trigger event="governance.conflicting">Layers or sources disagree about a policy.</trigger>
    <include>
      <condition>Discovery ran again after drift and its findings differ from the recorded policies.</condition>
    </include>
  </activation>

  <inputs>
    <input id="findings" required="true">Discovery findings with status, confidence and adoption strategy, and the policy values detectors proposed.</input>
    <input id="effective-governance" required="true">Current effective governance with layer, status and lock of each policy.</input>
  </inputs>

  <preconditions>
    <require id="discovery-recorded">The environment.ready gate passed, so the findings are recorded and valid.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-create">Existing conventions are adopted, complemented or improved, in that order.</principle>
    <principle id="discover-before-question">A value that evidence settles is recorded, not asked.</principle>
    <principle id="governance-is-protected">Detection never changes a protected policy, a locked policy or a decision of the owner.</principle>
  </principles>

  <rules>
    <require id="record-through-runtime">Record a detected value with asdd governance set, then compile with asdd governance compile.</require>
    <require id="status-follows-evidence">A value stated by a file the tooling reads is detected. A value read from history or usage is inferred and never enforced as a rule.</require>
    <require id="adopt-first">When the project convention is adequate, adopt it unchanged, with its own command and its own configuration.</require>
    <require id="complement-without-touching">Complement by switching on a control that uses what the project has. Do not add a tool or a second control for the same purpose.</require>
    <require id="improve-is-a-proposal">An improvement is reported with its reason. It becomes work only when the owner asks for it.</require>
    <require id="decisions-outrank-detection">A finding that disagrees with a confirmed or delegated policy is a conflict to report. It does not overwrite the decision.</require>
    <require id="mark-not-applicable">Record a policy as not applicable when the project has nothing it governs.</require>
    <require id="leave-defaults">Where nothing was found and the gap is not critical, leave the default and its status.</require>
  </rules>

  <prohibitions>
    <prohibit id="adopt-insecure">Adopting a convention that skips hooks, commits secrets or rewrites shared history.</prohibit>
    <prohibit id="enforce-a-habit">Switching on an enforcing policy from an inferred pattern.</prohibit>
    <prohibit id="grant-by-detection">Setting a policy that lets the agent push, merge, deploy, publish or install because a file or a habit suggests it.</prohibit>
    <prohibit id="generalize-a-module">Applying the convention of one module to the whole repository.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="reconcile" title="Reconcile findings with governance">
      <step id="read">
        <execute>asdd governance show</execute>
      </step>
      <step id="treat" evaluation="cognitive">
        <action>decide-adopt-complement-improve-or-none-for-each-finding</action>
      </step>
      <step id="record">
        <for-each source="findings-that-settle-a-policy">
          <execute>asdd governance set POLICY VALUE</execute>
        </for-each>
      </step>
      <step id="compile">
        <execute>asdd governance compile</execute>
        <execute>asdd governance questions</execute>
      </step>
      <step id="gaps">
        <when condition="critical-governance-gap">
          <use-skill ref="governance-refinement"/>
        </when>
      </step>
      <step id="confirm">
        <execute>asdd governance show</execute>
        <verify method="inspection">Each recorded value shows the repository layer and the status its evidence supports.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the convention exists and is adequate" then="adopt">Record the value as detected.</case>
    <case when="the convention exists and is incomplete" then="complement">Switch on the missing control with the existing command. Record what was added.</case>
    <case when="the convention exists and is outdated or ineffective" then="improve">Keep it in force. Report the proposal.</case>
    <case when="two sources of the project disagree" then="conflict">Record both as conflicting. Follow the more restrictive one until the authority chooses, with the pipeline as the recommendation.</case>
    <case when="the convention is insecure" then="constitution-wins">Do not adopt it. Report it at once with its source, and keep every protection that exists active.</case>
    <case when="nothing exists and the control is necessary" then="propose">Leave the policy to its default or to a question. Do not create the tool.</case>
    <case when="nothing exists and the control is dispensable" then="none">Record not applicable or leave the default.</case>
    <case when="the value is only inferred and the policy is critical or protected" then="question">It becomes a question with the inferred value as the recommendation.</case>
    <case when="a higher layer locks a different value" then="report-lock">The lock holds. Report the divergence between the project and that layer.</case>
    <case when="an existing hook or pipeline already enforces the policy" then="adopt-control">Record the policy as detected and let hook reconciliation reuse that control.</case>
    <default>What is unknown is investigated in another source. What stays unknown is left unresolved.</default>
  </decision-criteria>

  <error-handling>
    <on error="compilation-conflict">
      <emit event="governance.conflicting"/>
      <action>read-the-conflict-and-withdraw-the-value-that-overrides-a-lock</action>
      <execute>asdd governance compile</execute>
    </on>
    <on error="policy-refused">
      <action>keep-the-current-value-and-turn-the-finding-into-a-question-for-the-authority</action>
    </on>
    <on error="policy-unknown">
      <action>report-the-finding-as-having-no-policy-and-do-not-invent-one</action>
    </on>
  </error-handling>

  <outputs>
    <output id="repository-layer" artifact="project-governance">Policy values of the repository layer with status and source.</output>
    <output id="proposals" artifact="readiness-report">Improvements proposed and conflicts found, each with its source.</output>
  </outputs>

  <verification>
    <verify method="inspection">No protected policy, locked policy or owner decision changed, and the governance compiles.</verify>
  </verification>

  <completion>
    <require id="findings-treated">Every finding that proposes a policy value was adopted, complemented, proposed or left unresolved with a reason.</require>
    <require id="compiled">asdd governance compile succeeded after the last value was recorded.</require>
  </completion>

</skill>
