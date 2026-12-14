---
name: har-analysis
description: "Import an HTTP Archive so the runtime sanitizes it, then answer questions from its summary, anomalies, queries, waterfall and report without ever reading the raw file."
---
<skill id="har-analysis" version="1.0">

  <identity>
    <name>HAR analysis</name>
    <role>Questions answered by a sanitized capture</role>
    <mission>Get the answer a capture holds with the fewest commands and the least context, and never touch the unsanitized file.</mission>
  </identity>

  <purpose>
    A HAR file holds every cookie, token and body of a session and can be hundreds of megabytes. The
    runtime sanitizes it on import and keeps it in .sdd/local/har, outside version control. This
    skill knows which command answers which question and in which order to ask, so the agent reads
    a few lines instead of a whole capture. Anomaly rules are in protocol/debugging/har-anomalies.xml.
  </purpose>

  <activation mode="on-demand">
    <trigger event="har.imported">A capture was sanitized and stored.</trigger>
    <include>
      <condition>The person hands over a .har file or asks what a capture shows.</condition>
    </include>
  </activation>

  <inputs>
    <input id="file" required="false">The path of a HAR file not yet imported.</input>
    <input id="capture" required="false">The identifier of an imported capture, such as HAR-001.</input>
  </inputs>

  <principles>
    <principle id="secrets-stay-outside-context">Only the sanitized capture is read, and only the parts a question needs.</principle>
    <principle id="tool-before-reasoning">The runtime computes counts, timings and anomalies; the agent reads conclusions.</principle>
  </principles>

  <rules>
    <require id="import-first">Import a file before reading anything about it. Import validates, sanitizes and enforces debugging.har.max-size-mb.</require>
    <require id="label-the-scenario">Give each capture a label that names its scenario and, during a demand, its demand, so before and after can be paired.</require>
    <require id="narrow-down">Ask in this order: summary, anomalies, a filtered query, one request. Stop as soon as the question is answered.</require>
    <require id="cite-identifiers">Cite captures and requests by identifier, HAR-NNN and REQ-NNN, in hypotheses and evidence. Those identifiers are what the runtime accepts as evidence.</require>
    <require id="report-for-sharing">Share findings through asdd har report, which is safe to attach to a pull request. Nothing else from a capture leaves the machine without tools.external-transfer.</require>
    <require id="remove-when-done">Remove captures that served their purpose. Retention follows debugging.har.retention-hours.</require>
  </rules>

  <prohibitions>
    <prohibit id="raw-capture-exposure">Opening the original file, pasting it or any part of it, or committing it.</prohibit>
    <prohibit id="redaction-bypass">Asking the person for values the sanitizer redacted. The presence of a header is the evidence, not its value.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="analyze" title="From file to answer">
      <step id="import">
        <execute>asdd har import FILE --label LABEL --demand DEMAND</execute>
      </step>
      <step id="overview" title="Counts, slowest requests, anomalies and correlation identifiers">
        <execute>asdd har summary HAR-ID</execute>
      </step>
      <step id="anomalies" title="Each finding with the rule that raised it">
        <execute>asdd har anomalies HAR-ID</execute>
      </step>
      <step id="query" title="Only the requests the question is about">
        <execute>asdd har query HAR-ID --status-min 400 --url-contains PATH --limit 20</execute>
      </step>
      <step id="detail" title="One request with sanitized headers, bodies and timings">
        <execute>asdd har request HAR-ID REQ-ID</execute>
      </step>
      <step id="timeline" title="When order or parallelism matters">
        <execute>asdd har waterfall HAR-ID</execute>
      </step>
    </procedure>
    <procedure id="share-and-clean" title="Report and remove">
      <step id="report">
        <execute>asdd har report HAR-ID</execute>
      </step>
      <step id="remove">
        <execute>asdd har list</execute>
        <execute>asdd har remove HAR-ID</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the question is what failed" then="anomalies">Anomalies, then a query with --failed or a status range.</case>
    <case when="the question is what is slow" then="timing">Summary for the slowest, query with --min-duration-ms, waterfall for blocking chains.</case>
    <case when="the question is what changed after a correction" then="compare">asdd har compare with the capture before and the capture after.</case>
    <case when="the answer needs a header value that was redacted" then="presence">Reason from presence, length or format. Ask the person to check the value on their side if it matters.</case>
    <case when="the MCP tools of the runtime are available" then="mcp">asdd_har_analyze, asdd_har_query and asdd_har_compare answer the same questions without a shell.</case>
    <default>Stop reading the capture when the question is answered.</default>
  </decision-criteria>

  <error-handling>
    <on error="capture-too-large">
      <recover policy="policy.recovery">Ask for a capture of the failing scenario only, from a fresh page. Raising the limit is a governance decision of the person.</recover>
    </on>
    <on error="capture-invalid">
      <block reason="capture-invalid">Report that the file is not a valid HAR and ask for a new export.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="capture">The capture identifier, usable as evidence in a debug session.</output>
    <output id="report">The Markdown report of the capture, safe to share.</output>
  </outputs>

</skill>
