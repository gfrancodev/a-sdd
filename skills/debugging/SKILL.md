---
name: debugging
description: "Investigate a failure in a recorded debug session: choose the strategy by its signal, reproduce, test hypotheses with evidence, fix the root cause and verify, escalating when the budget runs out."
---
<skill id="debugging" version="1.0">

  <identity>
    <name>Debugging</name>
    <role>Orchestrator of every investigation of a failure</role>
    <mission>Take a failure from its symptom to a verified correction of its confirmed cause, with each step recorded by the runtime.</mission>
  </identity>

  <purpose>
    A failure is investigated, not guessed at. This skill opens the session with the right signal,
    keeps the order the runtime enforces, hands each kind of evidence to the skill that knows it and
    decides when the investigation outgrows the current task. The strategies and the prohibitions
    live in protocol/debugging/strategies.xml; asdd debug strategy prints them.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.verification.failed">A control of the task failed and its cause is not evident from its output and the change.</trigger>
    <trigger event="demand.verification.failed">A control of the demand failed for a reason no task explains.</trigger>
    <trigger event="pr.checks.failed">The pipeline failed where the local run passed.</trigger>
    <trigger event="debug.blocked">The session spent its hypothesis budget.</trigger>
    <include>
      <condition>The person reports a bug, an error, a crash, a slow path or a test that fails without a change.</condition>
    </include>
    <exclude>
      <condition>The failure names its cause and the change that caused it, such as a typo the diagnostic points to.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="symptom" required="true">What fails, as observed: output, status, message or measurement.</input>
    <input id="expected" required="false">What should happen instead.</input>
    <input id="governance" required="true">debugging.session.required-for, debugging.hypotheses.max, debugging.session.max-minutes, debugging.session.max-cost-usd and debugging.production.allowed, read with asdd governance show.</input>
  </inputs>

  <principles>
    <principle id="reproduce-before-fix">No cause is changed before the failure is reproduced or its absence of reproduction is recorded.</principle>
    <principle id="evidence-before-hypothesis">The model proposes, tools decide.</principle>
    <principle id="fix-root-cause">The correction removes the confirmed cause and ships with a regression test.</principle>
    <principle id="observe-before-correct">Look at the software running before reading its source for the answer.</principle>
    <principle id="tool-before-reasoning">Each question goes to a tool first; reasoning covers only what no tool answers.</principle>
  </principles>

  <rules>
    <require id="continue-the-runtime-session">When asdd task verify names a debug session it opened, continue that session instead of starting another.</require>
    <require id="one-signal">Start the session with the most specific signal of asdd debug strategy. A wrong signal selects the wrong steps and capabilities.</require>
    <require id="resolve-capabilities-first">Resolve the capabilities the strategy names before the first step, so a missing tool is known and routed, not discovered halfway.</require>
    <require id="one-hypothesis-at-a-time">Propose a hypothesis, test it, record the result, then propose the next. A batch of guesses spends the budget without learning.</require>
    <require id="session-is-the-record">Every reproduction, test, cause and verification goes through asdd debug. Notes in the conversation are not a record.</require>
    <require id="probes-removed">Temporary probes, logs and breakpoints are removed before asdd debug resolve.</require>
  </rules>

  <prohibitions>
    <prohibit id="guess-driven-debugging">Random edits, blind retries, raised timeouts, unbounded retries or silent catches. The full list is in protocol/debugging/strategies.xml.</prohibit>
    <prohibit id="unauthorized-production-debugging">Any debugger, query or replay against production while debugging.production.allowed is false.</prohibit>
    <prohibit id="budget-reset">Opening a new session for the same symptom to get a fresh hypothesis budget.</prohibit>
  </prohibitions>

  <routing>
    <route complexity="low">
      <strategy>in-session</strategy>
      <load-skill ref="root-cause-analysis"/>
    </route>
    <route complexity="high">
      <strategy>delegated-investigation</strategy>
      <delegate capability="debug.session">
        <scope>Investigate one session: reproduce, propose and test hypotheses through asdd debug, and return the session identifier, the confirmed cause or the refuted hypotheses. Change no production code.</scope>
        <inputs><input ref="symptom"/><input ref="strategy"/><input ref="evidence-identifiers"/></inputs>
        <expected-outputs><output ref="debug-session"/><output ref="evidence-identifiers"/></expected-outputs>
        <isolation context="separate" workspace="shared" write-scope="tests-and-probes"/>
      </delegate>
    </route>
  </routing>

  <procedures>
    <procedure id="investigate" title="From symptom to verified correction">
      <step id="strategy" title="Pick the signal and read the steps and capabilities it selects">
        <execute>asdd debug strategy</execute>
        <execute>asdd debug start --signal SIGNAL --symptom SYMPTOM --expected EXPECTED --task TASK</execute>
      </step>
      <step id="tools" title="Resolve each capability of the strategy, or take the fallback">
        <use-skill ref="tool-routing"/>
      </step>
      <step id="reproduce" title="Reproduce with the specialist of the signal and record it">
        <action evaluation="hybrid">use-the-skill-the-decision-criteria-name-for-the-signal</action>
        <execute>asdd debug reproduce SESSION --status confirmed --evidence EV-ID</execute>
      </step>
      <step id="diagnose">
        <use-skill ref="root-cause-analysis"/>
      </step>
      <step id="correct" title="Smallest change that removes the cause, with the test that would have caught it">
        <use-skill ref="regression-analysis"/>
        <execute>asdd debug resolve SESSION --summary SUMMARY --regression-test TEST</execute>
      </step>
      <step id="verify" title="Run the same reproduction again on the corrected revision">
        <execute>asdd debug verify SESSION --evidence EV-ID</execute>
        <execute>asdd debug show SESSION</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="signal is http-error, cors-error, unexpected-api-response, authentication-flow-failure or network-performance-regression" then="network">Use the network-debugging skill.</case>
    <case when="signal is broken-interface, javascript-error or frontend-runtime-error" then="browser">Use the browser-debugging skill.</case>
    <case when="signal is exception, panic, crash, race-condition or deadlock" then="runtime">Use the runtime-inspection skill.</case>
    <case when="signal is high-cpu, slow-code, memory-leak or out-of-memory" then="profile">Use the profiling skill.</case>
    <case when="signal is regression" then="bisect">Use the regression-analysis skill from the start.</case>
    <case when="signal is distributed-failure or integration-failure" then="correlate">Use the evidence-correlation skill.</case>
    <case when="signal is production-incident" then="incident">Use the incident-analysis skill. Mitigation comes before the session.</case>
    <case when="the investigation spans services, needs long runs or would fill the context with output" then="delegate">Delegate with the contract of the high complexity route and the delegation skill. The orchestrator keeps the session and integrates the result.</case>
    <case when="the failure does not reproduce" then="record">Record not-reproduced with what was tried. Do not change code for a failure no one can show.</case>
    <case when="the confirmed cause is outside the write scope of the task" then="change-control">Use the change-control skill. The correction is not widened silently.</case>
    <default>When the cause is unknown after reading the output and the preceding change, open a session.</default>
  </decision-criteria>

  <error-handling>
    <on error="hypothesis-budget-exhausted">
      <execute>asdd debug show SESSION</execute>
      <recover policy="policy.escalation">The session is blocked. Report the refuted hypotheses and their evidence, and propose the workflow the strategy names through the change-control skill.</recover>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="tool-recommendation"/>
      <block reason="capability-unresolved">When no fallback can produce evidence, block with asdd debug block and say which tool is missing.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="debug-session">The recorded session: symptom, reproduction, hypotheses, root cause, resolution and verification.</output>
    <output id="evidence" artifact="evidence-register">Evidence of the reproduction and of the verification, on the current revision.</output>
  </outputs>

  <completion>
    <require id="session-closed">asdd debug show reports the session verified, or blocked with its escalation reported.</require>
  </completion>

</skill>
