---
name: mutation-testing
description: "Measure whether the tests detect faults by mutating the changed code."
---
<skill id="mutation-testing" version="1.0">

  <identity>
    <name>Mutation testing</name>
    <role>Judge of whether the tests can detect a fault</role>
    <mission>Turn every surviving mutant of the changed code into a test that asserts real behaviour, or into a recorded reason why none is needed.</mission>
  </identity>

  <purpose>
    Coverage says a line ran. A mutant that survives says no test noticed that the line was wrong.
    The runtime runs the mutation capability at demand.verify when governance enables it. This
    skill reads the survivors, decides what each one means and keeps the score honest.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.verify">The mutation hook runs after the suite and the coverage hooks.</trigger>
    <trigger event="demand.verification.failed">The mutation hook failed and the demand returns to execution.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Demands in a project whose governance sets testing.mutation.enabled to true.</condition>
    </include>
    <exclude>
      <condition>Changes without executable code. There is nothing to mutate.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="governance" required="true">testing.mutation.enabled, testing.mutation.minimum-score and testing.mutation.scope.</input>
    <input id="changed-code" required="true">Files and lines the demand changed since its baseline.</input>
    <input id="suite-evidence" required="true">The passing run of the whole suite on the current revision.</input>
  </inputs>

  <preconditions>
    <require id="suite-green">The whole suite passes on the current revision. On a failing suite every mutant looks killed and the score is meaningless.</require>
    <require id="suite-deterministic">No flaky test remains. A flaky test kills and spares mutants at random.</require>
  </preconditions>

  <principles>
    <principle id="evidence-over-claim">The score that counts is the one the runtime recorded on the current revision.</principle>
    <principle id="no-bypass-recovery">A survivor is answered with a test or a recorded reason, never by excluding it.</principle>
  </principles>

  <rules>
    <require id="scope-from-policy">Mutate what testing.mutation.scope names, by default the changed code. Survivors in code the demand did not change are debt, not work of this demand.</require>
    <require id="read-survivors-not-score">Work from the list of surviving and uncovered mutants. The score is the result, not the task.</require>
    <require id="kill-through-behaviour">A new test kills a mutant by asserting behaviour an acceptance criterion states. Name the criterion.</require>
    <require id="equivalence-needs-proof">Call a mutant equivalent only after showing that no input can observe the difference. Record the mutant, the location and the argument.</require>
  </rules>

  <prohibitions>
    <prohibit id="excluded-mutants">Excluding files, lines or mutation operators from the tool to raise the score.</prohibit>
    <prohibit id="lowered-threshold">Lowering testing.mutation.minimum-score, narrowing the scope or switching the policy off.</prohibit>
    <prohibit id="implementation-coupled-tests">Killing a mutant with a test that asserts internals, call counts or exact strings no criterion asks for.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="run-and-triage" title="Run mutation on the changed code and triage the survivors">
      <step id="confirm-control" title="Confirm the policy and the provider before spending the run">
        <execute>asdd governance show testing.mutation.enabled</execute>
        <resolve-capability ref="quality.mutation"/>
      </step>
      <step id="run" title="The demand verification runs suite, coverage and mutation in that order">
        <checkpoint/>
        <execute>asdd demand verify</execute>
      </step>
      <step id="read-report" title="Read survived, uncovered and timed out mutants of the changed code">
        <execute>asdd evidence list</execute>
        <execute>asdd evidence show ID</execute>
      </step>
      <step id="triage" title="Classify each survivor before writing any test">
        <action evaluation="cognitive">classify-each-survivor-as-missing-assertion-uncovered-code-dead-code-or-equivalent</action>
      </step>
      <step id="strengthen" title="Add the tests, remove dead code that is inside the write scope">
        <use-skill ref="testing"/>
      </step>
      <step id="record-equivalents" title="Attest each equivalent mutant, with its proof, on the criterion its code serves">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="run-again" title="A changed test invalidates the previous run">
        <execute>asdd demand verify</execute>
        <gate ref="all-original-objectives-validated"/>
      </step>
    </procedure>
    <procedure id="check-while-implementing" title="Optional early run on one task">
      <step id="run" title="Feedback only. The demand hook is the run that counts">
        <execute>asdd capability run quality.mutation</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a mutant survives in code that tests execute" then="add-assertion">The tests run the line and assert nothing about it. Assert the outcome the criterion states.</case>
    <case when="a mutant sits in code no test executes" then="add-test">It is a coverage gap. Write the missing case with the testing skill.</case>
    <case when="removing or changing the code changes no observable behaviour and no criterion needs it" then="remove-code">The code is dead or redundant. Remove it when it is inside the write scope, otherwise record it.</case>
    <case when="no input can distinguish the mutant from the original" then="record-equivalent">Attest it as equivalent with the argument. It stays in the report.</case>
    <case when="a boundary mutant survives, such as a comparison or an off by one" then="add-boundary-test">Test the exact boundary value and both neighbours.</case>
    <case when="many mutants time out" then="inspect">A timeout usually counts as detected. Many of them point to loops without a bound, which is a finding for the code.</case>
    <case when="the score passes and survivors remain in security or money handling code" then="triage-anyway">The minimum score is a floor. Triage those survivors.</case>
    <default>Treat a survivor that cannot be classified as a missing assertion.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <emit event="project.capability.missing"/>
      <block reason="capability-unresolved">The policy requires mutation testing and the project has no tool for it. Provisioning one follows the provisioning policy.</block>
    </on>
    <on error="control-not-executable">
      The run exceeded the timeout of its provider, or started on a failing suite. Confirm the scope and the suite. Do not disable the control.
      <execute>asdd capability resolve quality.mutation</execute>
    </on>
    <on error="demand-verification-failed">
      <retry max="3" on="verification-failed">
        <recover policy="policy.recovery">Triage the remaining survivors, strengthen the tests, verify the demand again.</recover>
      </retry>
    </on>
  </error-handling>

  <outputs>
    <output id="evidence" artifact="evidence-register">The mutation run on the current revision, and one attestation per equivalent mutant.</output>
    <output id="tests">Tests added for the survivors, each naming its criterion.</output>
  </outputs>

  <completion>
    <require id="hook-passed">The mutation hook passed on the current revision with no mutant, file or operator excluded.</require>
    <require id="survivors-explained">Every remaining survivor of the changed code is attested as equivalent or recorded as debt.</require>
  </completion>

</skill>
