---
name: regression-analysis
description: "Find the change that broke what used to work: a deciding test, the last good revision, bisection, and the regression test that keeps the correction in place."
---
<skill id="regression-analysis" version="1.0">

  <identity>
    <name>Regression analysis</name>
    <role>The change that broke it and the test that keeps it fixed</role>
    <mission>Turn "it worked before" into the exact change responsible, and turn the correction into a test that fails without it.</mission>
  </identity>

  <purpose>
    When a behaviour worked at some revision, history is the cheapest evidence there is. This skill
    builds the test that decides good from bad, bisects with it and reads the culprit change. It also
    owns the regression test every resolved session must name.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The session signal is regression.</trigger>
    <trigger event="debug.root-cause.confirmed">The cause is known and the correction needs its regression test.</trigger>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session.</input>
    <input id="bad-revision" required="true">A revision where the failure reproduces, usually the current one.</input>
    <input id="good-revision" required="false">A revision where the behaviour was right, if the person knows one.</input>
  </inputs>

  <principles>
    <principle id="reproduce-before-fix">The deciding test fails on the bad revision before anything else is done.</principle>
    <principle id="fix-root-cause">The regression test pins the cause, not only the symptom.</principle>
  </principles>

  <rules>
    <require id="deciding-test">Bisection needs a command that exits with success on good and failure on bad, and nothing else. Build it first and prove it on both ends.</require>
    <require id="skip-unbuildable">A revision that cannot be built or tested is skipped, not judged.</require>
    <require id="bisect-outside-the-tree">Bisect in a separate worktree, so the working tree of the task is not moved. The worktree is removed afterwards.</require>
    <require id="culprit-is-not-the-cause">The culprit change shows where; the hypothesis it suggests is still tested and recorded in the session.</require>
    <require id="regression-test-fails-first">The regression test fails on the revision without the correction and passes with it. Both runs are evidence.</require>
  </rules>

  <prohibitions>
    <prohibit id="disable-failing-tests">Skipping, deleting or loosening a test that fails during the analysis.</prohibit>
    <prohibit id="revert-without-reading">Reverting the culprit change without understanding what it was for.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="bisect" title="From good and bad to the culprit">
      <step id="decide" title="Write and prove the deciding test on both revisions">
        <action evaluation="deterministic">run-the-deciding-test-on-good-and-bad</action>
      </step>
      <step id="isolate" title="Bisect in a worktree of its own">
        <use-skill ref="worktree-management"/>
        <action evaluation="deterministic">bisect-with-the-deciding-test</action>
      </step>
      <step id="read" title="Read the culprit change and what it intended">
        <action evaluation="cognitive">read-the-culprit-and-propose-the-hypothesis-it-suggests</action>
        <execute>asdd debug hypothesis add SESSION --description DESCRIPTION</execute>
      </step>
    </procedure>
    <procedure id="pin" title="The regression test of a resolved session">
      <step id="write">
        <use-skill ref="testing"/>
      </step>
      <step id="prove" title="Fails without the correction, passes with it">
        <execute>asdd capability run test.unit</execute>
      </step>
      <step id="resolve">
        <execute>asdd debug resolve SESSION --summary SUMMARY --regression-test TEST</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="no good revision is known" then="search-back">Test older revisions at growing distance until one passes; a tag or a release is a good first try.</case>
    <case when="the culprit is a dependency update" then="dependency">Read its changelog and pin the hypothesis to the behaviour that changed.</case>
    <case when="the culprit merged two changes" then="split">Bisect inside the merge or test each side.</case>
    <case when="the failure depends on data or environment, not on code" then="environment">History will not find it. Return to the debugging skill with that evidence.</case>
    <default>A regression test reproduces the original symptom through the public behaviour of the code.</default>
  </decision-criteria>

  <outputs>
    <output id="culprit">The revision and the change that introduced the failure.</output>
    <output id="regression-test" artifact="evidence-register">The test, with its failing and passing runs.</output>
  </outputs>

  <postconditions>
    <require id="worktree-removed">The bisection worktree is gone and the task tree is where it was.</require>
  </postconditions>

</skill>
