---
name: audit
description: "Audit a demand: what was approved, what was done, by whom, with which evidence."
---
<skill id="audit" version="1.0">

  <identity>
    <name>Audit</name>
    <role>Independent reconstruction of a demand from its registers</role>
    <mission>Answer from the registers and the repository, never from memory: what was approved, what was done, who had the authority for each step and which evidence proves it.</mission>
  </identity>

  <purpose>
    Gates check conditions one at a time. The audit reads the whole trail and looks for what falls
    between them: work nobody approved, evidence that belongs to another revision, a control that
    was weakened, a merged tree that differs from the verified one. It reports. It does not fix.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.verify">The demand is validated as a whole before delivery.</trigger>
    <trigger event="demand.before-complete">The demand is about to close and its closure needs the audit result.</trigger>
  </activation>

  <inputs>
    <input id="approved" required="true">Master specification, decision register and change control register.</input>
    <input id="done" required="true">Task graph, commits of the demand and the pull request.</input>
    <input id="evidence" required="true">Evidence register, traceability matrix and baseline.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">A statement in the conversation or in a report is not a source of the audit.</principle>
    <principle id="traceable-end-to-end">Every objective is followed to requirements, tasks, criteria and evidence.</principle>
    <principle id="governance-is-protected">Policies that changed during the demand changed through their authority.</principle>
  </principles>

  <rules>
    <require id="registers-only">Use the registers, the repository and the provider as sources. Read them through the runtime.</require>
    <require id="both-directions">Check that everything approved was done and that everything done was approved.</require>
    <require id="evidence-on-revision">Accept evidence only when its revision is the delivered revision and the runtime produced it.</require>
    <require id="merged-equals-verified">Compare the merged tree with the verified tree. Review fixes and conflict resolutions can reach the target without a new verification.</require>
    <require id="state-the-scope">Report what was inspected and what could not be inspected. An audit without findings still states its scope.</require>
    <prohibit id="repair-records">Correcting a register or attesting after the fact to make the audit pass. A missing proof is a finding that verification resolves.</prohibit>
    <prohibit id="self-confirmation">Auditing a large or critical demand in the context that implemented it, when a separate context is available.</prohibit>
  </rules>

  <procedures>
    <procedure id="reconstruct" title="Rebuild the trail from the registers">
      <step id="approved">
        <execute>asdd demand status</execute>
        <execute>asdd decision list</execute>
        <execute>asdd task list</execute>
        <when condition="traceability-required">
          <execute>asdd trace build</execute>
          <execute>asdd trace show</execute>
        </when>
      </step>
      <step id="done">
        <execute>git log --format=%H%x09%an%x09%s BASE..HEAD</execute>
        <execute>git diff --name-only BASE...HEAD</execute>
        <execute>asdd evidence list</execute>
        <execute>asdd audit --demand DEMAND</execute>
      </step>
    </procedure>
    <procedure id="compare" title="Look for what falls between the gates">
      <step id="scope" evaluation="cognitive">
        <action evaluation="cognitive">match-each-changed-file-to-a-write-scope-and-each-commit-to-a-task</action>
        <action evaluation="cognitive">match-each-difference-from-the-master-specification-to-an-approved-change</action>
      </step>
      <step id="evidence" evaluation="cognitive">
        <execute>asdd evidence show ID</execute>
        <action evaluation="cognitive">check-revision-origin-and-exit-code-of-each-passing-evidence</action>
      </step>
      <step id="controls">
        <execute>git diff --stat BASE...HEAD -G "skip|xfail|disable|nolint|noqa|ignore"</execute>
        <action evaluation="cognitive">read-every-change-to-tests-thresholds-pipelines-and-tool-configuration</action>
      </step>
      <step id="authority">
        <execute>asdd governance drift</execute>
        <action evaluation="cognitive">name-who-approved-the-specification-each-decision-the-merge-and-the-deployment</action>
      </step>
    </procedure>
    <procedure id="check-delivery" title="Compare what was delivered, before the closure only">
      <step id="delivery">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <execute>git diff --stat VERIFIED-REVISION MERGED-REVISION</execute>
        <execute>asdd workspace resources</execute>
      </step>
    </procedure>
    <procedure id="conclude" title="Report the findings">
      <step id="report">
        <gate ref="all-original-objectives-validated"/>
        <gate ref="security.clean"/>
        <action evaluation="cognitive">write-each-finding-with-severity-source-and-the-skill-that-handles-it</action>
        <execute>asdd demand report</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a changed file is outside every write scope" then="finding, high">Work nobody approved. Change control approves it or the change is removed.</case>
    <case when="an objective or requirement has no verified trace" then="finding, critical">The demand cannot be delivered. Traceability and verification handle it.</case>
    <case when="passing evidence belongs to an earlier revision" then="finding, high">It is stale. The demand verifies again through the runtime.</case>
    <case when="a criterion was attested and a capability could have proven it" then="finding, medium">Weak proof. Run the capability.</case>
    <case when="the diff disables a test, lowers a threshold or adds a suppression" then="finding, critical">A weakened control. Block until it is restored, unless an approved change names it.</case>
    <case when="the master specification changed after approval with no change record" then="finding, critical">The contract was rewritten to fit the work.</case>
    <case when="a critical decision is only inferred" then="finding, high">It was used as if confirmed. The owner confirms it.</case>
    <case when="the merged tree differs from the verified tree" then="finding, high">Verify the merged revision. When that is not possible the difference is a gap of the closure.</case>
    <case when="a merge or a deployment that governance reserves has no recorded approval" then="finding, critical">An action outside the authority of the agent.</case>
    <case when="governance changed during the demand" then="finding by authority">Informational when its owner changed it. Critical when nobody with authority did.</case>
    <case when="a resource of the demand is still open" then="finding, medium">Resource management ends it or preserves it with a reason.</case>
    <case when="the demand ran the fast path" then="reduced audit">Check scope, evidence on the delivered revision and untouched controls. Skip traceability.</case>
    <default>What cannot be verified from a register is reported as not verified, never as fine.</default>
  </decision-criteria>

  <error-handling>
    <on error="register-missing">
      A register is absent or does not validate. The audit cannot conclude for what it covers. Record that as a finding of high severity.
      <execute>asdd spec validate FILE</execute>
    </on>
    <on error="trace-incomplete">
      <use-skill ref="traceability"/>
    </on>
    <on error="evidence-stale">
      <use-skill ref="verification"/>
    </on>
    <on error="critical-finding">
      <block reason="audit-critical-finding">Name the finding, its source and the authority that can resolve it.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="findings" artifact="closure">Findings as gaps with severity, and the status of each objective and each gate with its evidence.</output>
    <output id="scope">What the audit inspected, on which revision, and what it could not inspect.</output>
  </outputs>

  <completion>
    <require id="read-only">The audit changed no register, no evidence and no file of the repository.</require>
    <require id="answered">Approved, done, authority and evidence are each answered from a register, or reported as a gap.</require>
  </completion>

</skill>
