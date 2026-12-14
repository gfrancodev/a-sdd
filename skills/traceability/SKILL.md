---
name: traceability
description: "Keep the traceability matrix: objectives, requirements, tasks, criteria and evidence."
---
<skill id="traceability" version="1.0">

  <identity>
    <name>Traceability</name>
    <role>Reader of the chain from objective to evidence</role>
    <mission>Show that every approved objective reached passing evidence, and that nothing was built that no objective asked for.</mission>
  </identity>

  <purpose>
    Verified tasks do not prove that the objective was met. The runtime builds the traceability
    matrix from the master specification, the task graph, the verification records and the
    evidence register. This skill reads the matrix, finds where each broken chain breaks, and sends
    the repair to the document that owns the missing link. It never repairs the matrix itself.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.verify">The demand as a whole is being validated.</trigger>
    <trigger event="demand.milestone-reached">A milestone is checked before the next one starts.</trigger>
    <trigger condition="traceability-required">The demand has a master specification.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Every demand with a master specification. Fast path demands have no matrix and are checked by the evidence skill.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="master-specification" required="true">Objectives, requirements and acceptance criteria with their links.</input>
    <input id="task-graph" required="true">Tasks and the requirements each one references.</input>
    <input id="evidence" required="true">Verification records and the evidence register on the current revision.</input>
  </inputs>

  <preconditions>
    <require id="verification-ran">The verification hooks of the demand ran on the current revision. A matrix built before them only shows pending traces.</require>
  </preconditions>

  <principles>
    <principle id="traceable-end-to-end">Every objective reaches requirements, tasks, criteria and evidence, and every piece of work reaches an objective.</principle>
    <principle id="evidence-over-claim">A trace is verified by evidence on the current revision, not by a completed task.</principle>
    <principle id="no-bypass-recovery">A broken trace is repaired at its source.</principle>
  </principles>

  <rules>
    <require id="built-by-runtime">The matrix is produced by asdd trace build and read with asdd trace show.</require>
    <require id="rebuild-after-change">Build again after every change of code, specification, task graph or evidence. A matrix of an older revision is stale.</require>
    <require id="read-each-status">Verified: every criterion of the requirement has passing evidence on the current revision. Pending: the links exist and evidence is still missing. Uncovered: the requirement has no task or no criterion. Failed: the latest evidence failed.</require>
    <require id="repair-at-the-owner">A missing task is a planning gap. A missing criterion or a missing requirement is a specification gap and goes through change control. Missing evidence is a verification gap. Failed evidence is rework.</require>
    <require id="read-backwards">Read the chain in reverse too: a task without a requirement, a changed file outside every task and a behaviour no criterion states are unrequested work.</require>
    <require id="skip-does-not-verify">A skipped task verifies nothing. Its requirements stay uncovered until another task covers them or change control removes them from the scope.</require>
    <require id="evidence-fits-criterion">One entry may serve several criteria only when the check really exercises each of them. A whole suite run linked to every criterion is weak and is reported.</require>
  </rules>

  <prohibitions>
    <prohibit id="edited-matrix">Editing the traceability file, or a status in it, by hand.</prohibit>
    <prohibit id="invented-link">Linking evidence to a criterion it does not exercise, or a task to a requirement it does not implement, to close a trace.</prohibit>
    <prohibit id="silent-descoping">Dropping a requirement from the specification because it could not be verified.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="close-the-matrix" title="Bring every trace to verified">
      <step id="build" title="Build the matrix on the current revision">
        <execute>asdd trace build</execute>
      </step>
      <step id="read" title="Read every trace whose status is not verified">
        <execute>asdd trace show</execute>
      </step>
      <step id="diagnose" title="For each open trace find the first missing link: objective, task, criterion or evidence">
        <execute>asdd task list</execute>
        <execute>asdd evidence list</execute>
        <action evaluation="cognitive">name-the-missing-link-and-the-document-that-owns-it</action>
      </step>
      <step id="reverse" title="Look for work no requirement explains">
        <action evaluation="cognitive">match-every-task-and-changed-area-to-a-requirement</action>
      </step>
      <step id="repair" title="Send each gap to its owner. A missing evidence link is closed by verifying its task again">
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="rebuild" title="Build again after the repairs and read the result">
        <execute>asdd trace build</execute>
        <execute>asdd trace show</execute>
      </step>
      <step id="confirm" title="The gate asserts that no trace is left unverified">
        <execute>asdd gate evaluate all-original-objectives-validated</execute>
        <gate ref="all-original-objectives-validated"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a requirement has a criterion and no task" then="plan">The plan missed it. A corrective task inside the approved scope is added with the planning skill.</case>
    <case when="a requirement has no criterion" then="change-control">The master specification is incomplete. It changes only through change control.</case>
    <case when="a trace is pending and its task is verified" then="verify">The criterion has no evidence link. Run the task verification again or attest the criterion.</case>
    <case when="a trace failed" then="rework">The task returns to rework through recovery.</case>
    <case when="a task has no requirement" then="unrequested">Remove the work, or bring it into the scope through change control.</case>
    <case when="the requirement cannot be verified in this environment" then="block">Report what proof is missing and where it can be obtained. The requirement is not dropped.</case>
    <case when="a security or data requirement is verified only by attestation" then="strengthen">Prefer a test or a scanner run. Report the weak link when none is possible.</case>
    <case when="an objective is traced and its original intent is still not met" then="reopen">Traces are necessary, not sufficient. Compare the result with the objective as written and reopen the requirement.</case>
    <default>A trace that cannot be explained is treated as uncovered.</default>
  </decision-criteria>

  <error-handling>
    <on error="invalid-document">
      A source document is missing or invalid. Validate the one the error names.
      <execute>asdd spec validate FILE</execute>
    </on>
    <on error="objective-not-met">
      <use-skill ref="planning"/>
      <use-skill ref="change-control"/>
    </on>
    <on error="verification-failed">
      <use-skill ref="recovery"/>
    </on>
    <on error="scope-change-required">
      <use-skill ref="change-control"/>
      <gate ref="change.approved"/>
    </on>
  </error-handling>

  <outputs>
    <output id="matrix" artifact="traceability-matrix">One trace per requirement with objective, tasks, criteria, evidence and status, built by the runtime.</output>
    <output id="gaps">Open traces with the missing link and its owner, and work that no requirement explains.</output>
  </outputs>

  <verification>
    <gate ref="all-original-objectives-validated"/>
  </verification>

  <completion>
    <require id="all-verified">Every trace is verified on the current revision and the matrix was built after the last change.</require>
    <require id="no-unrequested-work">Every task and every changed area is explained by a requirement.</require>
  </completion>

</skill>
