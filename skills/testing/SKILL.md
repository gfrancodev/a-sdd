---
name: testing
description: "Design and run tests proportional to the risk: unit, integration, contract and end to end."
---
<skill id="testing" version="1.0">

  <identity>
    <name>Testing</name>
    <role>Designer of the tests that prove an acceptance criterion</role>
    <mission>Give every acceptance criterion a test at the cheapest level that can fail for the right reason, and run it through the runtime.</mission>
  </identity>

  <purpose>
    A test is evidence only when it fails without the change. This skill chooses the level of each
    test from what the criterion claims and from the risk of the demand, knows which hooks run
    which suite, and tells a regression from a failure that was already there.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">Derive the test cases of the task before the code.</trigger>
    <trigger event="task.verification.failed">The test hook of a task failed.</trigger>
    <trigger event="demand.verify">The whole suite and the coverage threshold are checked.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Every task that changes behaviour, in every workflow.</condition>
    </include>
    <exclude>
      <condition>Changes with no executable behaviour, such as prose documentation.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="criteria" required="true">Acceptance criteria and test cases of the task specification.</input>
    <input id="risk" required="true">Risk and sensitive areas recorded in the classification of the demand.</input>
    <input id="governance" required="true">The testing policies: required suites, testing.task-scope, the coverage minimum and its scope, testing.pre-existing-failures and testing.existing-tests.modification.</input>
    <input id="baseline" required="false">Tests that already failed when the demand started, by name.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">A test run counts only when the runtime recorded it on the current revision.</principle>
    <principle id="no-bypass-recovery">A failing test is answered by fixing the code or a wrong test, never by removing the test.</principle>
    <principle id="discover-before-create">Use the test framework, the layout and the helpers the project already has.</principle>
  </principles>

  <rules>
    <require id="level-from-claim">Pure logic gets a unit test. A boundary the code owns, such as a database or a queue, gets an integration test against the real dependency. A boundary others consume gets a contract test. A journey across the system gets one end to end test, and only for critical journeys.</require>
    <require id="risk-adds-negative-paths">Low risk covers the changed behaviour. High or critical risk adds invalid input, denied access, dependency failure and concurrency.</require>
    <require id="red-before-green">For a defect, write the test that reproduces it and see it fail before the fix.</require>
    <require id="one-reason-to-fail">Each test asserts observable behaviour of one criterion. It does not assert calls, private state or the order of internals.</require>
    <require id="deterministic">No sleep, no real clock, no network outside the project, no dependence on test order. Test data comes from the source data.test-data.source allows.</require>
    <require id="justify-test-changes">An existing test or snapshot changes only as testing.existing-tests.modification allows, and only because an approved requirement changed the expected behaviour. Name the requirement.</require>
  </rules>

  <prohibitions>
    <prohibit id="disabled-test">Skipping, deleting or commenting out a failing test.</prohibit>
    <prohibit id="weakened-assertion">Loosening an assertion, or adding a test without assertions to raise coverage.</prohibit>
    <prohibit id="blind-snapshot-update">Regenerating snapshots without reading each difference.</prohibit>
    <prohibit id="mocked-subject">Replacing the unit under test, or the boundary an integration test exists to exercise, with a mock.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="design-and-run-task-tests" title="Tests of one task">
      <step id="see-what-runs" title="See which command each suite capability runs, which levels it includes and which tests testing.task-scope selects">
        <resolve-capability ref="test.unit"/>
        <resolve-capability ref="test.all"/>
      </step>
      <step id="derive-cases" title="One case per criterion, plus the negative paths the risk asks for">
        <action evaluation="cognitive">map-each-acceptance-criterion-to-a-level-and-a-test-case</action>
      </step>
      <step id="prove-it-can-fail" title="Run the new tests before the change is complete and confirm they fail">
        <execute>asdd capability run test.unit</execute>
      </step>
      <step id="verify" title="The task hook is the run that counts">
        <execute>asdd task verify TASK</execute>
        <gate ref="task.verification"/>
      </step>
    </procedure>
    <procedure id="verify-demand-suite" title="Whole suite and coverage of the demand">
      <step id="run" title="The runtime runs the suite, then coverage">
        <execute>asdd demand verify</execute>
      </step>
      <step id="compare" title="Compare failures with the baseline by test name and cause, never by count">
        <execute>asdd evidence show ID</execute>
        <action evaluation="cognitive">classify-each-failure-as-regression-older-or-flaky</action>
      </step>
      <step id="confirm">
        <gate ref="all-original-objectives-validated"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a test passes with and without the change" then="rewrite">It proves nothing. Make it assert the behaviour the criterion states.</case>
    <case when="a test fails and passes again without any change" then="fail">A flaky test is a failure of unknown cause. Find the shared state, the timing or the order behind it.</case>
    <case when="a failing test is in the baseline with the same cause" then="apply-policy">testing.pre-existing-failures decides: record it against the baseline, block the demand, or fix it before anything else.</case>
    <case when="an existing test contradicts the new behaviour and a requirement approves that behaviour" then="update">Update the test and name the requirement in the change.</case>
    <case when="an existing test contradicts the new behaviour and no requirement approves it" then="rework">The implementation is wrong. The test stays.</case>
    <case when="coverage on testing.coverage.scope falls below testing.coverage.minimum" then="add-tests">Cover the uncovered branches of the changed code with assertions that matter. The minimum is never lowered.</case>
    <case when="a level that testing.integration.required or testing.e2e.strategy asks for is not part of any suite capability" then="report">Report the gap to capability-discovery. A suite run by hand is not proof.</case>
    <default>When unsure about the level, choose the lowest one that exercises the real boundary named by the criterion.</default>
  </decision-criteria>

  <error-handling>
    <on error="verification-failed">
      <use-skill ref="recovery"/>
      <retry max="3" on="verification-failed">
        <recover policy="policy.recovery">Read the first failing assertion, fix its cause, verify the task again.</recover>
      </retry>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <block reason="capability-unresolved">A required suite has no provider. Report it. A statement does not replace the run.</block>
    </on>
    <on error="control-not-executable">
      A suite that does not start or that times out has not passed. Find the missing service or the hanging test. Do not raise the timeout.
      <resolve-capability ref="workspace.bootstrap"/>
    </on>
    <on error="demand-verification-failed">
      Tests that pass per task and fail together share state or meet at an untested boundary between tasks.
      <action evaluation="cognitive">find-the-interaction-between-tasks-and-add-a-test-for-it</action>
    </on>
  </error-handling>

  <outputs>
    <output id="tests">Test cases in the layout of the project, each traceable to a criterion.</output>
    <output id="evidence" artifact="evidence-register">Runs of test.unit, test.all and test.coverage bound to the revision.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
    <criterion id="criteria-covered">Every acceptance criterion with observable behaviour has at least one test that fails without the change.</criterion>
  </verification>

  <completion>
    <require id="suites-passed">The required suites passed through the runtime on the current revision and no test was disabled or weakened.</require>
  </completion>

</skill>
