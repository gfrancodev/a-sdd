---
name: har-replay
description: "Replay a sanitized capture offline with Playwright routeFromHAR to reproduce a network failure or pin a regression test, with no side effects on real services."
---
<skill id="har-replay" version="1.0">

  <identity>
    <name>HAR replay</name>
    <role>A recorded network that answers the same way every time</role>
    <mission>Make a network failure repeatable on the machine without calling the service that produced it.</mission>
  </identity>

  <purpose>
    A failure that depends on a response is hard to reproduce when the service is shared, slow or in
    production. asdd har replay prints a Playwright routeFromHAR line that serves a capture offline,
    aborting anything the capture does not hold. This skill decides when replay is the right
    reproduction, how narrow the served addresses should be and how to turn it into a test.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.reproduced">The failure was reproduced from a capture and needs a repeatable local reproduction.</trigger>
    <trigger event="debug.fix.applied">The correction depends on a response shape and the regression test needs that response.</trigger>
    <exclude>
      <condition>The project does not use Playwright and no browser test runner can load a HAR; the regression test mocks the response in the project's own test style instead.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="capture" required="true">An imported capture, HAR-NNN.</input>
    <input id="url-pattern" required="false">The addresses the replay serves; the rest go live or abort.</input>
  </inputs>

  <principles>
    <principle id="reproduce-before-fix">The replay fails the same way before the correction is written.</principle>
    <principle id="secrets-stay-outside-context">The replay serves the sanitized capture; redacted values stay redacted in the test.</principle>
  </principles>

  <rules>
    <require id="offline-by-default">Use the line as printed: notFound abort and update false. Nothing reaches a real service and the capture is never rewritten.</require>
    <require id="narrow-pattern">Serve only the addresses the failure involves with --url-pattern, so the rest of the test exercises the real application code.</require>
    <require id="test-fixture-is-sanitized">A capture that becomes a test fixture is the sanitized one, reduced to the requests the test needs, and is reviewed like code before it is committed.</require>
    <require id="redacted-auth">When the application checks a redacted token, the test provides its own fake value. It never restores the real one.</require>
  </rules>

  <prohibitions>
    <prohibit id="live-replay">Replaying writes against a real service. debugging.har.replay-side-effects requires the approval of the person and an isolated environment for that.</prohibit>
    <prohibit id="unauthorized-production-debugging">Pointing a replay at production.</prohibit>
    <prohibit id="raw-capture-exposure">Committing the original file, or a fixture that was not produced from the sanitized capture.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="replay" title="Reproduce offline and pin the test">
      <step id="snippet" title="The routeFromHAR line for the capture">
        <execute>asdd har replay HAR-ID --url-pattern PATTERN</execute>
      </step>
      <step id="reproduce" title="Run the scenario against the replay and see it fail">
        <use-skill ref="browser-debugging"/>
      </step>
      <step id="pin" title="The same scenario becomes the regression test">
        <use-skill ref="regression-analysis"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the failure needs the real service to answer differently over time" then="no-replay">Replay freezes one answer. Reproduce against an isolated environment instead.</case>
    <case when="the scenario requests addresses the capture does not hold" then="widen-or-recapture">Widen the pattern only if the capture holds them; otherwise record a new capture of the full scenario.</case>
    <case when="a write must reach a service to reproduce" then="approval">Ask under debugging.har.replay-side-effects, in an isolated environment only.</case>
    <default>Replay offline, narrow, and against a local build of the application.</default>
  </decision-criteria>

  <error-handling>
    <on error="capture-not-found">
      <execute>asdd har list</execute>
    </on>
  </error-handling>

  <outputs>
    <output id="replay-line">The routeFromHAR line used, with its pattern.</output>
  </outputs>

</skill>
