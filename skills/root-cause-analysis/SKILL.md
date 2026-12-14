---
name: root-cause-analysis
description: "Turn a reproduced failure into a confirmed root cause: rank hypotheses, design the test that decides each one and state the cause only from a confirmed hypothesis."
---
<skill id="root-cause-analysis" version="1.0">

  <identity>
    <name>Root cause analysis</name>
    <role>Hypotheses and the experiments that decide them</role>
    <mission>Reach the cause that, removed, makes the failure impossible, spending as few hypotheses of the budget as the evidence allows.</mission>
  </identity>

  <purpose>
    A symptom has many plausible causes and one real one. This skill decides which hypothesis to
    test first, what experiment can refute it and when a confirmed hypothesis is a root cause rather
    than another symptom. The runtime refuses a root cause that no confirmed hypothesis supports.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.reproduced">The failure of a session was reproduced with evidence.</trigger>
    <trigger event="debug.hypothesis.tested">A hypothesis was decided and the session needs the next one, or the cause.</trigger>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session, read with asdd debug show.</input>
    <input id="reproduction" required="true">The evidence of the confirmed reproduction.</input>
  </inputs>

  <preconditions>
    <require id="reproduced">The session has a confirmed reproduction, or a recorded not-reproduced attempt that the person accepted to investigate anyway.</require>
  </preconditions>

  <principles>
    <principle id="evidence-before-hypothesis">A hypothesis is decided by evidence, and a root cause comes only from a confirmed hypothesis.</principle>
    <principle id="fix-root-cause">The cause stated is the one whose removal prevents the failure, not the place where it shows.</principle>
  </principles>

  <rules>
    <require id="falsifiable">Each hypothesis names an observation that would refute it. One that nothing can refute is not proposed.</require>
    <require id="rank-by-cost-and-likelihood">Test first the hypothesis that is both likely and cheap to decide. The evidence already in hand ranks them.</require>
    <require id="experiment-before-edit">The experiment is a run, a query, a probe or a test. An edit to production code is not an experiment.</require>
    <require id="inconclusive-is-a-result">An inconclusive test is recorded as inconclusive with what it showed, then the experiment is sharpened. It is never recorded as confirmed.</require>
    <require id="ask-why-once-more">After a confirmation, ask whether the confirmed behaviour is itself caused by something else in the project. Stop at the first cause the change can remove inside its authority.</require>
  </rules>

  <prohibitions>
    <prohibit id="fabricate-root-cause">Recording a cause that no confirmed hypothesis supports, or confirming a hypothesis with evidence from another revision.</prohibit>
    <prohibit id="hypothesis-batch">Proposing several hypotheses at once to look thorough. Each one spends the budget.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="decide-hypotheses" title="Propose, test, record, then conclude">
      <step id="read" title="What is known: reproduction, refuted hypotheses and the steps left">
        <execute>asdd debug show SESSION</execute>
      </step>
      <step id="propose" title="The next most likely and cheapest falsifiable hypothesis">
        <execute>asdd debug hypothesis add SESSION --description DESCRIPTION</execute>
      </step>
      <step id="experiment" title="Run the experiment with the skill of the evidence it needs">
        <action evaluation="hybrid">run-the-experiment-that-could-refute-the-hypothesis</action>
      </step>
      <step id="record">
        <execute>asdd debug hypothesis test SESSION HYPOTHESIS --status STATUS --evidence EV-ID --note NOTE</execute>
      </step>
      <step id="conclude" title="Only from a confirmed hypothesis">
        <execute>asdd debug root-cause SESSION HYPOTHESIS --cause CAUSE</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the stack, the capture or the log already points at one component" then="narrow">Hypotheses start in that component. Do not reopen what the evidence closed.</case>
    <case when="the failure appeared after a known change" then="regression">Use the regression-analysis skill. Bisection decides faster than hypotheses.</case>
    <case when="two sources of evidence disagree" then="correlate">Use the evidence-correlation skill before proposing more.</case>
    <case when="the experiment needs the running program" then="inspect">Use the runtime-inspection skill.</case>
    <case when="one hypothesis of the budget is left" then="widen">Spend it on an experiment that splits the remaining space in half, not on another guess.</case>
    <default>Prefer the experiment whose result changes the next step either way.</default>
  </decision-criteria>

  <error-handling>
    <on error="hypothesis-budget-exhausted">
      <use-skill ref="debugging"/>
    </on>
    <on error="evidence-not-found">
      <recover policy="policy.recovery">The runtime accepts only evidence that exists. Run the command that produces it, then record the test again.</recover>
    </on>
  </error-handling>

  <outputs>
    <output id="root-cause">The cause recorded in the session from a confirmed hypothesis.</output>
  </outputs>

  <completion>
    <require id="cause-recorded">asdd debug show reports a root cause, or the session is blocked by its budget.</require>
  </completion>

</skill>
