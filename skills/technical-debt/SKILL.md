---
name: technical-debt
description: "Record debt taken on purpose, with reason, risk and a plan to pay it."
---
<skill id="technical-debt" version="1.0">

  <identity>
    <name>Technical debt</name>
    <role>Register of shortcuts taken and problems found during a demand</role>
    <mission>Make every shortcut and every problem left behind visible, with its origin, its risk and a concrete way to pay it, without turning the demand into a refactor.</mission>
  </identity>

  <purpose>
    Work uncovers problems that are not part of the demand and sometimes needs a shortcut inside
    it. Fixing everything changes the scope. Saying nothing hides risk. This skill decides between
    fixing, recording and escalating, and writes entries somebody can act on later.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.after-implementation">The implementation left a shortcut or found a problem outside its scope.</trigger>
    <trigger event="task.verification.failed">A failure may be older than the change.</trigger>
    <trigger event="demand.before-complete">Debt of the demand is reviewed before the closure.</trigger>
  </activation>

  <inputs>
    <input id="baseline" required="true">Baseline of the demand: revision and the status of each check before the change.</input>
    <input id="scope" required="true">Approved scope and the write scopes of the tasks.</input>
    <input id="register" required="false">Entries recorded by earlier demands of the project.</input>
  </inputs>

  <principles>
    <principle id="no-bypass-recovery">Debt never stands in for a failing control or an unmet acceptance criterion.</principle>
    <principle id="evidence-over-claim">A problem is called older than the demand only when the baseline shows it.</principle>
  </principles>

  <rules>
    <require id="origin-with-evidence">Mark an entry as preexisting only when the same failure, by name and message, exists at the baseline revision. Equal counts prove nothing.</require>
    <require id="actionable-entry">Each entry names the location down to the file and symbol, what is wrong, why it stays, what can go wrong and when, and the concrete step that pays it.</require>
    <require id="severity-by-impact">Set severity by what breaks and for whom, not by how unpleasant the code looks.</require>
    <require id="search-before-adding">Search the register before adding. Extend an existing entry with the new location.</require>
    <require id="marker-with-identifier">A marker left in the code for introduced debt carries the identifier of its entry, in the marker style of the project.</require>
    <require id="surface-at-closure">Every introduced entry appears as a gap in the closure and in the demand report.</require>
    <prohibit id="drive-by-fix">Fixing a problem outside the approved scope because it was found.</prohibit>
    <prohibit id="suppression-as-debt">Adding a skip, an ignore or a suppression and calling it debt. That weakens a control.</prohibit>
    <prohibit id="vague-entry">Entries such as refactor later, clean up or improve, without location and plan.</prohibit>
  </rules>

  <procedures>
    <procedure id="classify" title="Decide what the finding is">
      <step id="origin">
        <execute>asdd evidence list</execute>
        <execute>git log --oneline -n 5 -- PATH</execute>
        <action evaluation="cognitive">compare-the-finding-with-the-baseline-by-identity</action>
      </step>
      <step id="decide" evaluation="cognitive">
        <action evaluation="cognitive">choose-fix-record-or-escalate-with-the-decision-criteria</action>
      </step>
    </procedure>
    <procedure id="record" title="Write the entry">
      <step id="duplicate">
        <execute>asdd index search TEXT</execute>
      </step>
      <step id="write" evaluation="cognitive">
        <action evaluation="cognitive">add-the-entry-to-the-technical-debt-register-of-the-demand</action>
        <execute>asdd spec validate FILE</execute>
      </step>
      <step id="accept">
        <approval subject="debt-acceptance" authority="owner">Needed for introduced debt of high or critical severity. Present the shortcut, the risk and the plan to pay it.</approval>
      </step>
    </procedure>
    <procedure id="review" title="Review the debt before the closure">
      <step id="list" evaluation="cognitive">
        <action evaluation="cognitive">check-that-each-introduced-entry-is-still-true-on-the-delivered-revision</action>
        <execute>asdd demand report</execute>
      </step>
      <step id="follow-up" evaluation="cognitive">
        <action evaluation="cognitive">propose-a-follow-up-demand-for-each-entry-of-high-severity</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the problem blocks the implementation" then="fix the minimum">Resolve only what unblocks the task, inside its write scope, and record the rest.</case>
    <case when="the problem is in code the task changes and the fix is small" then="fix">It is part of doing the task properly. No entry.</case>
    <case when="the problem is related and the fix is large" then="record">Entry with origin preexisting and the location. Changing the scope goes through change control.</case>
    <case when="the problem is unrelated to the demand" then="record">Do not touch the code.</case>
    <case when="a check already failed at the baseline" then="record and keep the control">The control stays active. The entry names the failing check and its identity at the baseline.</case>
    <case when="the finding is a vulnerability" then="security policy">Vulnerability management sets severity and deadline. This register only links to it.</case>
    <case when="duplicated code found while implementing" then="reuse or record">Reuse the existing code when the task can. Otherwise record both locations.</case>
    <case when="an obsolete or abandoned dependency" then="record a recommendation">Upgrading it is another demand.</case>
    <case when="an architectural problem" then="record and write it up">Entry plus a technical note in the place the project keeps design decisions.</case>
    <case when="the demand itself needs a shortcut" then="introduce with acceptance">Allowed only when every acceptance criterion still passes. Origin introduced, with the reason and the condition that triggers payment.</case>
    <case when="no baseline exists for the failing check" then="treat as introduced">Without proof that it is older, the change owns the failure and fixes it.</case>
    <default>Record what is outside the scope and fix what is inside it.</default>
  </decision-criteria>

  <error-handling>
    <on error="register-invalid">
      The register does not validate. Each entry needs identifier, severity, origin, status and description.
      <execute>asdd spec validate FILE</execute>
    </on>
    <on error="acceptance-denied">
      The owner does not accept the shortcut. Implement the proper solution inside the task.
      <use-skill ref="recovery"/>
    </on>
    <on error="scope-pressure">
      <use-skill ref="change-control"/>
    </on>
    <on error="vulnerability-found">
      <use-skill ref="vulnerability-management"/>
    </on>
  </error-handling>

  <outputs>
    <output id="entries" artifact="technical-debt-register">Entries with identifier, severity, origin, demand, status, description, locations and remediation.</output>
    <output id="gaps" artifact="closure">Introduced entries listed as gaps of the demand.</output>
  </outputs>

  <postconditions>
    <require id="scope-kept">No code outside the approved scope changed because of a finding.</require>
    <require id="controls-kept">No control was disabled or suppressed in the name of debt.</require>
  </postconditions>

  <completion>
    <require id="all-recorded">Every shortcut taken and every problem left behind has a valid entry, and introduced debt of high severity has an owner who accepted it.</require>
  </completion>

</skill>
