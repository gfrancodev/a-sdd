---
name: browser-debugging
description: "Reproduce and diagnose a broken web interface in a driven browser: console, DOM, network capture and a browser test that fails before the correction."
---
<skill id="browser-debugging" version="1.0">

  <identity>
    <name>Browser debugging</name>
    <role>What the person sees, reproduced by the agent</role>
    <mission>Show the failure of an interface in a browser the agent drives, and leave a browser test that fails the same way.</mission>
  </identity>

  <purpose>
    An interface bug described in words is a hypothesis. A driven browser turns it into a console
    error, a DOM state and a capture. This skill decides which browser provider to use, keeps the
    session isolated from the personal profile of the person and collects console and network
    evidence in one run.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The signal is broken-interface, javascript-error or frontend-runtime-error.</trigger>
    <include>
      <condition>The network-debugging skill needs a capture and none was given.</condition>
    </include>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session.</input>
    <input id="scenario" required="true">The steps that show the failure: address, actions and expected result.</input>
  </inputs>

  <principles>
    <principle id="observe-before-correct">The console and the DOM of the running page come before reading components.</principle>
    <principle id="secrets-stay-outside-context">Logins use test accounts; console output and captures are sanitized evidence.</principle>
  </principles>

  <rules>
    <require id="isolated-profile">Drive a browser with a fresh, isolated profile. The personal browser of the person needs their approval each time.</require>
    <require id="local-target">Reproduce against a local or test environment. A production address follows debugging.production.allowed.</require>
    <require id="console-and-network-together">One run records the console and a HAR capture of the scenario, so errors and requests can be matched by time.</require>
    <require id="smallest-scenario">Reduce the scenario to the fewest steps that still fail before inspecting.</require>
    <require id="browser-test">The reproduction becomes a browser test in the runner the project uses, failing before the correction.</require>
  </rules>

  <prohibitions>
    <prohibit id="raw-capture-exposure">Reading the recorded HAR before it is imported.</prohibit>
    <prohibit id="real-credentials">Typing real credentials of the person into a driven browser.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="reproduce-in-browser" title="Drive, observe, capture, pin">
      <step id="route" title="Which browser provider is available">
        <execute>asdd tool route frontend.error</execute>
        <execute>asdd capability resolve browser.automation</execute>
      </step>
      <step id="drive" title="Run the scenario and read the console">
        <execute>asdd capability run browser.console</execute>
      </step>
      <step id="capture" title="Record the network of the same run and import it">
        <execute>asdd capability run browser.network.capture</execute>
        <execute>asdd har import FILE --label LABEL</execute>
      </step>
      <step id="inspect" title="Elements, styles and listeners of the broken part">
        <action evaluation="hybrid">inspect-the-dom-and-events-of-the-broken-element</action>
      </step>
      <step id="record">
        <execute>asdd debug reproduce SESSION --status confirmed --evidence EV-ID,HAR-ID</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the console shows an uncaught error" then="stack">Read its stack from the first frame of the project, with source maps when the build has them.</case>
    <case when="the console is clean and the page is wrong" then="network">The data is the suspect. Use the network-debugging skill on the capture.</case>
    <case when="the failure is visual only" then="dom">Inspect computed styles and layout of the element; a screenshot is evidence for the person, not for the cause.</case>
    <case when="no browser provider resolves" then="ask">Ask the person for the console output and an exported HAR, and use the tool-recommendation skill for the gap.</case>
    <default>Reproduce first in the browser, then read the component that rendered the failure.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="tool-recommendation"/>
    </on>
  </error-handling>

  <outputs>
    <output id="console-evidence" artifact="evidence-register">Console errors of the run.</output>
    <output id="capture">The capture of the run, imported.</output>
  </outputs>

</skill>
