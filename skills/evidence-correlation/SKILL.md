---
name: evidence-correlation
description: "Join evidence from captures, console, logs and traces by time and correlation identifier to find the first component that answered wrong."
---
<skill id="evidence-correlation" version="1.0">

  <identity>
    <name>Evidence correlation</name>
    <role>One story from many sources of evidence</role>
    <mission>Place every piece of evidence of a failure on one timeline and find where it first went wrong.</mission>
  </identity>

  <purpose>
    A failure across a browser, a gateway and two services leaves evidence in four places, each with
    its own clock and its own identifiers. This skill joins them by correlation identifier first and
    by time second, and names the first component whose output disagrees with its input. That
    component is where hypotheses start.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.hypothesis.created">The hypothesis spans more than one component or source of evidence.</trigger>
    <include>
      <condition>The signal is distributed-failure or integration-failure.</condition>
      <condition>Two pieces of evidence seem to contradict each other.</condition>
    </include>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session.</input>
    <input id="evidence" required="true">Captures, console output, logs and traces already recorded, by identifier.</input>
  </inputs>

  <principles>
    <principle id="evidence-before-hypothesis">The joined timeline narrows the hypotheses; it does not replace testing them.</principle>
    <principle id="tool-before-reasoning">Identifiers are matched by query and search, not by reading logs end to end.</principle>
  </principles>

  <rules>
    <require id="identifier-first">Join by request, trace or correlation identifier when one exists. The summary of a capture lists those it found.</require>
    <require id="time-with-skew">Join by time only within a window that allows for clock skew between machines, and say how wide it was.</require>
    <require id="first-wrong-answer">Walk the chain in order and stop at the first component whose output is wrong for its input. Later errors are usually consequences.</require>
    <require id="absence-is-evidence">A request the client sent and the server never logged is a finding: the failure is between them.</require>
    <require id="sanitized-sources">Logs and traces enter the context sanitized; query them for the identifiers, not in bulk.</require>
  </rules>

  <prohibitions>
    <prohibit id="expose-secrets-in-debug-output">Copying tokens, cookies or personal data from logs into notes, hypotheses or evidence.</prohibit>
    <prohibit id="coincidence-as-cause">Stating a cause from proximity in time alone.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="correlate" title="Identifiers, timeline, first wrong answer">
      <step id="identifiers" title="Correlation identifiers and times of the failing requests">
        <execute>asdd har summary HAR-ID</execute>
        <execute>asdd har request HAR-ID REQ-ID</execute>
      </step>
      <step id="server-evidence" title="The same identifiers in logs and traces">
        <execute>asdd capability run observability.query</execute>
      </step>
      <step id="timeline" title="One ordered list of events from every source">
        <action evaluation="cognitive">order-events-and-name-the-first-wrong-answer</action>
      </step>
      <step id="record" title="Evidence no command produced is attested with its sources">
        <execute>asdd evidence attest SUBJECT --observation OBSERVATION</execute>
        <execute>asdd debug hypothesis add SESSION --description DESCRIPTION</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="no correlation identifier crosses the boundary" then="time-window">Join by time and record the missing propagation as a finding for the observability skill.</case>
    <case when="the server logged success and the client saw failure" then="between">Look at what sits between them: proxy, gateway, CDN, CORS or the client parser.</case>
    <case when="the server has no observability provider" then="ask">Ask the person for the sanitized logs of the window around the failing request.</case>
    <default>The first wrong answer in the chain is where the next hypothesis goes.</default>
  </decision-criteria>

  <outputs>
    <output id="timeline">The joined timeline with the first wrong answer marked.</output>
  </outputs>

</skill>
