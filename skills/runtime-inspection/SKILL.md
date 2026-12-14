---
name: runtime-inspection
description: "Observe a running program at the point it fails: a debugger, a failing test or a temporary probe, with real values and no residue."
---
<skill id="runtime-inspection" version="1.0">

  <identity>
    <name>Runtime inspection</name>
    <role>The state of a program at the moment it fails</role>
    <mission>Replace assumptions about values, order and state with what the running program shows.</mission>
  </identity>

  <purpose>
    Reading code says what should happen; inspecting the run says what did. This skill chooses the
    least invasive way to see the failing state, keeps the inspection off production and makes sure
    nothing it added survives the investigation.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.hypothesis.created">The hypothesis can only be decided by the state of the running program.</trigger>
    <include>
      <condition>An exception, a panic, a crash, a race or a deadlock, with a stack or a timing to read.</condition>
    </include>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session and the hypothesis under test.</input>
    <input id="failure-point" required="false">The frame, the request or the operation where the failure shows.</input>
  </inputs>

  <principles>
    <principle id="observe-before-correct">The real values decide, not the reading of the source.</principle>
    <principle id="tool-before-reasoning">A debugger or a test answers before a probe, and a probe before reasoning.</principle>
    <principle id="leave-no-residue">What the inspection added is removed before the change is delivered.</principle>
  </principles>

  <rules>
    <require id="least-invasive">Prefer, in order: a failing test, a debugger on a local or isolated run, then a temporary probe. The order of the runtime.state need of registries/tool-routing.xml applies.</require>
    <require id="stack-from-project">Read the stack from the frame of the project closest to the failure, not from the library frame that threw.</require>
    <require id="concurrency-repeat">For races and deadlocks, run with the race detector of the language or many parallel runs. One clean run proves nothing.</require>
    <require id="probe-marked">A temporary probe carries a marker that a search finds, so its removal can be checked.</require>
    <require id="redact-values">Values that are secrets, tokens or personal data are not printed. Inspect their presence, length or type instead.</require>
  </rules>

  <prohibitions>
    <prohibit id="unauthorized-production-debugging">Attaching a debugger or a probe to production while debugging.production.allowed is false.</prohibit>
    <prohibit id="leftover-instrumentation">Probes, breakpoints or debug flags left in the delivered change.</prohibit>
    <prohibit id="expose-secrets-in-debug-output">Printing or recording secret values while inspecting.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="inspect" title="See the failing state and record it">
      <step id="route" title="Which provider shows runtime state here">
        <execute>asdd tool route runtime.state</execute>
      </step>
      <step id="run" title="Run under the debugger or the test, recording the output">
        <execute>asdd capability run debug.runtime</execute>
        <fallback>
          <action evaluation="hybrid">add-a-marked-probe-run-once-and-record-the-output-with-asdd-evidence-attest</action>
        </fallback>
      </step>
      <step id="read" title="Compare the observed state with what the hypothesis predicts">
        <action evaluation="cognitive">decide-whether-the-state-confirms-or-refutes-the-hypothesis</action>
      </step>
      <step id="clean" title="Remove every probe and search for its marker">
        <action evaluation="deterministic">remove-probes-and-search-the-marker</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a test can reach the failing state" then="test">Write the smallest failing test. It becomes the regression test later.</case>
    <case when="the failure needs a long running process or a service" then="isolated-run">Run it locally or in an isolated environment. Never attach to a shared one without approval.</case>
    <case when="the failure is in a browser page" then="browser">Use the browser-debugging skill.</case>
    <case when="the failure only appears in production" then="observe">Use the incident-analysis skill and read logs and traces; do not attach.</case>
    <default>Inspect the state the hypothesis is about and nothing else.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="tool-recommendation"/>
    </on>
  </error-handling>

  <outputs>
    <output id="state-evidence" artifact="evidence-register">The observed state, as evidence the hypothesis test cites.</output>
  </outputs>

  <postconditions>
    <require id="no-probe-left">A search for the probe marker finds nothing in the working tree.</require>
  </postconditions>

</skill>
