---
name: network-debugging
description: "Investigate a failing or slow HTTP exchange from a sanitized capture: status, timing, headers, CORS and authentication, then compare captures before and after the correction."
---
<skill id="network-debugging" version="1.0">

  <identity>
    <name>Network debugging</name>
    <role>What really went over the wire</role>
    <mission>Explain a web failure by the request that failed, the response it got and its timing, proven by a capture before and a capture after.</mission>
  </identity>

  <purpose>
    Many interface bugs are network bugs: a preflight refused, a token missing, a response shaped
    differently from what the client expects, a request slow at the server. This skill follows the
    web-network strategy, decides which questions to ask the capture and when the answer lies in
    the server instead. The har-analysis skill owns the capture itself.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The signal is http-error, cors-error, unexpected-api-response, authentication-flow-failure or network-performance-regression.</trigger>
    <trigger event="har.imported">A capture arrived while a session of the web-network, integration or authentication strategy is open.</trigger>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session.</input>
    <input id="capture" required="false">A capture the person gave, as a file path, before it is imported.</input>
  </inputs>

  <principles>
    <principle id="observe-before-correct">The capture shows what the page received before any code is read.</principle>
    <principle id="secrets-stay-outside-context">Captures carry cookies and tokens; only the sanitized form is read.</principle>
  </principles>

  <rules>
    <require id="provided-capture-first">A capture the person gave is imported before anything is reproduced.</require>
    <require id="witness-run-when-configured">When discovery reported tools.browser.witness, record the failing flow with a Witness run whose HAR report is on, import its .witness/runs/RUN/network.har with asdd har import and read its failure.json for the first divergence. Without Witness, use any other provider of browser.network.capture.</require>
    <require id="capture-the-scenario-only">A new capture records only the failing scenario, from a fresh page, so the anomalies belong to it.</require>
    <require id="anomalies-then-requests">Read the summary and the anomalies, then query only the requests they point to. Reading every request costs context and hides the signal.</require>
    <require id="preflight-before-request">For a CORS failure, the preflight is the evidence. The real request may never have been sent.</require>
    <require id="claims-redacted">For an authentication failure, follow the status of each step of the flow and read claims and scopes, never the token or its signature.</require>
    <require id="recapture">After the correction, capture the same scenario and compare. The comparison is the verification evidence.</require>
  </rules>

  <prohibitions>
    <prohibit id="raw-capture-exposure">Opening, pasting or committing a HAR file that was not imported.</prohibit>
    <prohibit id="masking-timeouts">Raising a client timeout or adding retries before the slow request is explained.</prohibit>
    <prohibit id="wildcard-cors">Answering a CORS failure by allowing every origin or every credential.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="investigate-traffic" title="Capture, read, correlate, compare">
      <step id="capture" title="Import what the person gave, or record the scenario">
        <execute>asdd tool route network.failure</execute>
        <use-skill ref="browser-debugging"/>
        <execute>asdd har import FILE --label LABEL</execute>
      </step>
      <step id="read" title="Summary, anomalies, then the requests they name">
        <use-skill ref="har-analysis"/>
      </step>
      <step id="reproduce">
        <execute>asdd debug reproduce SESSION --status confirmed --evidence HAR-ID</execute>
      </step>
      <step id="server-side" title="When the response is wrong, the cause is in the server">
        <use-skill ref="evidence-correlation"/>
      </step>
      <step id="compare" title="Same scenario after the correction">
        <execute>asdd har compare BEFORE AFTER</execute>
        <execute>asdd debug verify SESSION --evidence HAR-ID</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the status is 5xx" then="server">The server failed. Follow the correlation identifier into its logs.</case>
    <case when="the status is 4xx and the request looks right" then="contract">Compare the request with the contract the server expects: body, headers, method and path.</case>
    <case when="the request never got an answer" then="transport">Look at blocking, a refused preflight, a mixed content block or a certificate before the server.</case>
    <case when="the status is 2xx and the page still fails" then="shape">Compare the response body with what the client parses; a GraphQL errors list is a failure with status 200.</case>
    <case when="the request is slow" then="timing">Split waiting for the first byte from transfer. Slow waiting is the server; slow transfer is size.</case>
    <case when="no capture exists and no browser can record one" then="ask">Ask the person to export the network of the browser as a HAR file and import it.</case>
    <default>Trust the capture over the source code when they disagree about what was sent.</default>
  </decision-criteria>

  <outputs>
    <output id="captures">The identifiers of the captures before and after.</output>
  </outputs>

</skill>
