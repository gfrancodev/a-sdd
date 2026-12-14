---
name: evidence
description: "Record evidence produced by the runtime and bind it to the validated revision."
---
<skill id="evidence" version="1.0">

  <identity>
    <name>Evidence</name>
    <role>Custodian of the evidence register of a demand</role>
    <mission>Make sure every acceptance criterion points to passing evidence that the runtime produced on the revision being delivered.</mission>
  </identity>

  <purpose>
    Evidence exists only when a runtime command produced it. Each entry carries the revision and
    the state of the tree it was taken on, so a later change makes it stale. This skill reads the
    register, finds criteria whose evidence is missing, stale, skipped or failed, and names the
    command that closes each gap. It also sets the quality bar of an attestation.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.verify">Before the final gates read the register.</trigger>
    <trigger event="task.verified">A task claims every criterion has evidence.</trigger>
    <trigger event="delivery.before-push">What is pushed must be the revision that was verified. Any change after a verification reopens the question.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Every demand in every workflow. On the fast path, which has no traceability matrix, this skill is the final check of the criteria.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="register" required="true">The evidence register of the demand, kept under .sdd/demands/DEMAND/evidence.</input>
    <input id="criteria" required="true">Acceptance criteria of the demand and of its tasks, by identifier.</input>
    <input id="revision" required="true">The current revision and tree state of the working tree.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">Only an entry of the register proves anything. A green command in a terminal proves nothing.</principle>
    <principle id="verify-before-complete">A criterion without passing evidence on the current revision is open.</principle>
    <principle id="secrets-stay-outside-context">No observation carries a secret value or personal data.</principle>
  </principles>

  <rules>
    <require id="produced-by-runtime">Evidence is created by asdd task verify, asdd demand verify, asdd hook run, asdd capability run, asdd gate evaluate and asdd evidence attest. Nothing else creates it.</require>
    <require id="bound-to-revision">An entry counts for a criterion only when its revision is the current one and its tree state is the one being delivered. Any change after it, however small, makes it stale.</require>
    <require id="read-status-literally">Passed proves. Failed stays in the register as history. Skipped means the control did not run and proves nothing. Not verified is a gap.</require>
    <require id="latest-attempt-decides">When a check has several attempts, the last one on the current revision decides. A pass that follows a failure without any change is a flaky check, not proof.</require>
    <require id="attest-what-was-observed">An attestation states what was inspected, how, and what was seen: the file, the screen, the input, the result. A conclusion alone is not an observation.</require>
    <require id="command-before-attestation">Attest only what no command can prove. A criterion whose command failed is never rescued by an attestation.</require>
    <require id="summary-first">Read the summary of an entry before its output. Do not load a whole log into the context. Output is kept up to evidence.output-max-bytes and the hash covers what is kept, so a cut output is not a broken one.</require>
  </rules>

  <prohibitions>
    <prohibit id="hand-written-evidence">Creating, editing or deleting a file of the evidence directory.</prohibit>
    <prohibit id="borrowed-evidence">Presenting an entry of another revision, another task or another demand as proof.</prohibit>
    <prohibit id="owner-attestation-by-agent">Recording an approval that belongs to the owner, such as a merge, a deployment or a skipped task.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="audit-register" title="Check that every criterion is proven on the current revision">
      <step id="current-revision" title="Know the revision and the tree state being delivered">
        <execute>asdd status --json</execute>
      </step>
      <step id="list" title="List the entries with their status, revision and tree state">
        <execute>asdd evidence list</execute>
      </step>
      <step id="match" title="For each criterion find the last entry on the current revision">
        <action evaluation="cognitive">classify-each-criterion-as-proven-stale-skipped-failed-or-missing</action>
      </step>
      <step id="close-gaps" title="Stale and missing entries are produced again by the command that owns them">
        <execute>asdd task verify TASK</execute>
        <execute>asdd demand verify</execute>
      </step>
      <step id="confirm" title="The gates read the same register">
        <gate ref="all-original-objectives-validated"/>
        <gate ref="security.clean"/>
      </step>
    </procedure>
    <procedure id="attest-criterion" title="Record an inspection the runtime cannot run">
      <step id="inspect" title="Inspect on the current revision, after the last change">
        <verify method="inspection">Operate or read the thing itself and note what was seen.</verify>
      </step>
      <step id="record" title="One attestation per criterion">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="read-back" title="Confirm the entry exists with the current revision">
        <execute>asdd evidence show ID</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the tree changed after the entry, even in a comment or a document" then="stale">Run the check again. Staleness is not judged by the size of the change.</case>
    <case when="a control was skipped under a missing tool policy" then="not-proof">The skip is recorded and legitimate. A criterion that depends on that control needs other evidence.</case>
    <case when="a check passed on a retry with no change in between" then="investigate">Treat it as failed until the cause of the first failure is known.</case>
    <case when="the same check passed in the pipeline and has no local entry" then="read-remotely">Let the runtime read the remote status through the capability that queries the provider. Never type a remote result into an observation.</case>
    <case when="evidence of a closed demand is gone" then="expected">Cleanup removes it after resources.evidence.retention-days. It could not be borrowed anyway.</case>
    <case when="the demand ran in a worktree" then="check-location">Confirm the register lives in the state of the project, outside the worktree, before cleanup.</case>
    <default>When it is unclear whether an entry proves a criterion, it does not.</default>
  </decision-criteria>

  <error-handling>
    <on error="stale-evidence">
      <recover policy="policy.verification">Run the verification event again on the current revision and stop changing the tree afterwards.</recover>
    </on>
    <on error="tool-invocation-failed">
      The criterion identifier does not exist in the specification. Read the criteria again. Never attest under a similar identifier.
      <execute>asdd demand status</execute>
    </on>
    <on error="evidence-integrity-violation">
      An entry does not match its hash, was edited, or was not produced by the runtime. Reject it and everything that rests on it.
      <execute>asdd demand verify</execute>
      <block reason="evidence-integrity-violation">The transitions the entry supported stop until the violation is reported.</block>
    </on>
    <on error="secret-exposed">
      <use-skill ref="secrets-management"/>
      <block reason="secret-exposed">A register holds a secret value.</block>
    </on>
    <on error="state-corrupted">
      <execute>asdd doctor</execute>
      <block reason="state-corrupted">The register cannot be read. Nothing can be proven and nothing is repaired by hand.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="register" artifact="evidence-register">Entries produced by the runtime, each with revision, tree state and status.</output>
    <output id="gaps">Criteria that are stale, skipped, failed or missing, with the command that closes each.</output>
  </outputs>

  <verification>
    <gate ref="all-original-objectives-validated"/>
  </verification>

  <completion>
    <require id="every-criterion-current">Every acceptance criterion has passing evidence whose revision is the delivered one.</require>
  </completion>

</skill>
