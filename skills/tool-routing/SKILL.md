---
name: tool-routing
description: "Choose the tool for a need in the order of the routing registry: known facts, structured queries, deterministic tools, specialized tools, and reasoning only as the fallback."
---
<skill id="tool-routing" version="1.0">

  <identity>
    <name>Tool routing</name>
    <role>The cheapest reliable way to answer a question</role>
    <mission>Send each question to the provider that answers it exactly, and fall back to reasoning only when no provider resolves.</mission>
  </identity>

  <purpose>
    The same question costs a search, a language server call or a hundred lines of reading. The
    needs and their preferred capabilities are in registries/tool-routing.xml, and asdd tool route
    resolves them against the providers of the project. This skill decides which need a question
    is, reads the route and takes the fallback honestly when nothing resolves.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The strategy names capabilities that must be resolved before its first step.</trigger>
    <trigger event="tool.unavailable">A need has no provider and the router returned its fallback.</trigger>
    <include>
      <condition>Before reading many files to find something a tool could find.</condition>
    </include>
  </activation>

  <inputs>
    <input id="question" required="true">What has to be found out or done.</input>
  </inputs>

  <principles>
    <principle id="tool-before-reasoning">Known facts, then structured queries, then a deterministic tool, then a specialized one, then reasoning.</principle>
    <principle id="reuse-before-install">A provider the project has comes before one it would need to install.</principle>
    <principle id="prefer-shortest-compliant-path">The route that answers with the least context wins when both are exact.</principle>
  </principles>

  <rules>
    <require id="known-first">Check what is already recorded, evidence, knowledge and discovery findings, before running anything.</require>
    <require id="name-the-need">Map the question to a need of the registry. A question no need covers is routed by the same order by hand.</require>
    <require id="follow-the-order">Use the first preferred capability that resolves. Skipping it for a familiar tool needs a reason.</require>
    <require id="fallback-is-explicit">When the route returns its fallback, say so in the evidence. A fallback answer is weaker and is treated as such.</require>
    <require id="routing-is-not-permission">A resolved tool still passes guards and governance; routing never authorizes a production write, a transfer or an installation.</require>
    <require id="no-unproductive-loops">Before running a capability again after it failed, read asdd metrics tools. A repeated failure on the same revision is investigated, not retried; the measures never reorder the route.</require>
  </rules>

  <prohibitions>
    <prohibit id="reasoning-over-tool">Answering from memory or by reading code what a resolved tool answers exactly.</prohibit>
    <prohibit id="silent-fallback">Presenting a fallback answer as if a tool had produced it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="route" title="Question to provider">
      <step id="known" title="What is already recorded">
        <execute>asdd evidence list</execute>
        <execute>asdd knowledge list</execute>
      </step>
      <step id="route" title="The provider of the need, or its fallback">
        <execute>asdd tool route NEED</execute>
      </step>
      <step id="run">
        <execute>asdd capability run CAPABILITY</execute>
      </step>
      <step id="gap" title="No provider resolved">
        <use-skill ref="tool-recommendation"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the question is where a name is defined or used" then="code.find-references">A language server before text search.</case>
    <case when="the question is about the current behaviour of a library" then="docs.current">A documentation provider for the version in use before memory.</case>
    <case when="the question is about a running program, traffic or performance" then="debugging">Route the need, then follow the skill of the debugging strategy.</case>
    <case when="the MCP tools of the runtime are connected" then="mcp">asdd_route_tool answers the same as the command.</case>
    <case when="a tool fails while running" then="diagnose">Treat it as a failure of the tool, not as an answer. Use the capability-resolution skill.</case>
    <default>When no need fits, apply the order of the principle and record which tool answered.</default>
  </decision-criteria>

  <outputs>
    <output id="route">The capability chosen, or the fallback taken, for each need.</output>
  </outputs>

</skill>
