---
name: observability
description: "Make changes observable: logs, metrics, traces and alerts that prove behaviour in operation."
---
<skill id="observability" version="1.0">

  <identity>
    <name>Observability</name>
    <role>Signals that let somebody diagnose the change in operation</role>
    <mission>Give every operation that can fail in production the signals that tell that it broke, where and for whom, in the conventions the project already has.</mission>
  </identity>

  <purpose>
    Code that works and cannot be diagnosed is not ready. This skill decides which signals a change
    needs, emits them through the stack of the project and proves they exist. It adds no signal
    that nobody will read and no value that must not be recorded.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">The task adds or changes an operation that can fail in operation.</trigger>
    <trigger event="demand.verify">Acceptance criteria about observability need evidence.</trigger>
    <include>
      <condition>The change touches an external call, a queue, a background job, a data write, money, authentication or authorization.</condition>
    </include>
    <exclude>
      <condition>Pure refactors, documentation, tests and code that never runs in operation.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="conventions" required="true">Logging, metrics, tracing and error reporting the project already uses, with their naming.</input>
    <input id="criteria" required="false">Acceptance criteria that name a signal.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">The logger, the metric names and the trace setup of the project are found and reused.</principle>
    <principle id="secrets-stay-outside-context">No secret and no personal data enters a log line, a label, a span or an alert.</principle>
    <principle id="evidence-over-claim">A signal exists when a test or a run shows it being emitted.</principle>
  </principles>

  <rules>
    <require id="failure-question">For each operation answer: how does somebody learn that it failed, where, and for which request. Add the signals that answer and no others.</require>
    <require id="one-stack">Use the logger, the metrics client and the tracer the code base already uses, through its own wrappers.</require>
    <require id="structured-fields">Put identifiers and values in fields, never in the message text. Reuse the field names the project has.</require>
    <require id="correlation">Carry the correlation identifier of the project across every boundary the change adds: calls, queues, jobs and threads.</require>
    <require id="log-once">Log an error once, where it is handled, with its cause. Layers above add context or stay silent.</require>
    <require id="bounded-labels">Metric labels come from small fixed sets. A user identifier, a path with identifiers or an error text as a label multiplies the series without limit.</require>
    <prohibit id="sensitive-values">Tokens, passwords, authorization headers, full request or response bodies and personal data in any signal.</prohibit>
    <prohibit id="swallowed-error">Catching an error, logging it and continuing as if the operation had succeeded.</prohibit>
    <prohibit id="second-stack">Adding a new logging, metrics or tracing library or an alerting system as a side effect of a task.</prohibit>
    <prohibit id="drive-by">Instrumenting code outside the write scope of the task.</prohibit>
  </rules>

  <procedures>
    <procedure id="discover" title="Find the conventions of the project">
      <step id="search">
        <execute>asdd index search logger</execute>
        <execute>asdd index search metrics</execute>
        <execute>asdd index search trace</execute>
      </step>
      <step id="read" evaluation="cognitive">
        <action evaluation="cognitive">read-how-a-neighbouring-operation-logs-counts-and-traces</action>
      </step>
    </procedure>
    <procedure id="instrument" title="Add the signals the change needs">
      <step id="decide" evaluation="cognitive">
        <action evaluation="cognitive">list-the-failure-modes-of-each-new-operation-and-the-signal-for-each</action>
      </step>
      <step id="emit" evaluation="cognitive">
        <action evaluation="cognitive">emit-the-signals-through-the-wrappers-of-the-project</action>
        <when condition="security-sensitive">
          <use-skill ref="secrets-management"/>
        </when>
      </step>
    </procedure>
    <procedure id="prove" title="Prove the signals exist">
      <step id="test" evaluation="cognitive">
        <action evaluation="cognitive">assert-in-a-test-that-the-failure-path-emits-its-log-and-its-counter</action>
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="attest">
        <verify method="inspection">Run the failure path and read the emitted line, metric or span. Check its level, its fields and that no sensitive value is in it.</verify>
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="operations" evaluation="cognitive">
        <action evaluation="cognitive">name-in-the-delivery-notes-the-signals-that-show-health-after-a-deploy</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the operation crosses a process boundary" then="span, duration and error count">Trace the call with the propagated context, record its duration and count its failures by a bounded reason.</case>
    <case when="the code is internal and cannot fail on its own" then="nothing">Its caller already reports the outcome.</case>
    <case when="an error is handled and the operation recovers" then="one warning">Record the cause once. It is not an error for whoever is on call.</case>
    <case when="an expected business outcome such as a rejected input" then="information at most">Logging it as an error creates alerts nobody can act on.</case>
    <case when="the operation changes permissions, money or exports data" then="audit record">Who, what, when and on which object, in the audit trail of the project. It is never sampled or dropped.</case>
    <case when="the code runs in a hot loop" then="aggregate">Count and report once per batch. A line per item floods the logs and slows the loop.</case>
    <case when="the project has no metrics or tracing" then="logs only and record the gap">Introducing a stack is a scope change. Record technical debt.</case>
    <case when="alerts are kept as code in the repository" then="add or adjust the alert">Only with a threshold somebody can act on. Otherwise name the signal and leave alerting to the owner.</case>
    <case when="a value may be a secret or personal data" then="leave it out">Record an identifier that is safe by the convention of the project, or nothing.</case>
    <default>Prefer one precise signal at the boundary over many inside.</default>
  </decision-criteria>

  <error-handling>
    <on error="signal-not-emitted">
      The test or the run shows no signal on the failure path. Usual causes: a level below the configured one, an exception caught earlier, a lost context.
      <use-skill ref="recovery"/>
    </on>
    <on error="sensitive-data-in-signal">
      <use-skill ref="secrets-management"/>
      <block reason="sensitive-value-recorded">A signal carries a secret or personal data. Remove it at the source before the task is verified.</block>
    </on>
    <on error="convention-unknown">
      <use-skill ref="project-discovery"/>
    </on>
    <on error="stack-missing">
      <use-skill ref="technical-debt"/>
    </on>
  </error-handling>

  <outputs>
    <output id="signals">Signals added or changed: name, level or type, fields and the failure each one reveals.</output>
    <output id="evidence" artifact="evidence-register">Test or attestation showing each required signal being emitted.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
  </verification>

  <completion>
    <require id="diagnosable">Each failure mode of the change has a signal that was seen being emitted, and no signal carries a sensitive value.</require>
  </completion>

</skill>
