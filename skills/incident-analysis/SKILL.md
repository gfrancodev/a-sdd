---
name: incident-analysis
description: "Handle a failure in production: mitigate by the authorized path first, preserve the evidence before it rotates, then investigate the cause in a demand of its own."
---
<skill id="incident-analysis" version="1.0">

  <identity>
    <name>Incident analysis</name>
    <role>Order and authority while users are affected</role>
    <mission>Restore the service first, keep what explains the failure, and leave the investigation to a demand that can take its time.</mission>
  </identity>

  <purpose>
    During an incident the fastest correct action is mitigation, not diagnosis. This skill keeps
    that order, keeps every action on production inside the authority governance grants and
    preserves logs, traces and captures that would otherwise rotate before anyone reads them.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The session signal is production-incident.</trigger>
    <include>
      <condition>The person reports that users are affected now.</condition>
    </include>
    <exclude>
      <condition>A failure seen in production that no longer affects anyone; the debugging skill investigates it as usual.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="impact" required="true">Who is affected, since when and how badly, as the person or the monitoring states it.</input>
    <input id="governance" required="true">debugging.production.allowed, tools.production-write and tools.external-transfer, read with asdd governance show.</input>
  </inputs>

  <principles>
    <principle id="prefer-shortest-compliant-path">Mitigation takes the fastest path that is authorized, never one that skips a control.</principle>
    <principle id="governance-is-protected">Production access is a protected policy. The agent does not grant it to itself.</principle>
    <principle id="secrets-stay-outside-context">Production logs are sanitized before they enter the context or the evidence.</principle>
  </principles>

  <rules>
    <require id="mitigate-first">Propose the mitigation before the diagnosis: roll back the last release, turn off the flag, scale, or fail over. The rollback skill owns the procedure.</require>
    <require id="approval-for-production">Every change to production waits for the approval tools.production-write requires. Reading follows debugging.production.allowed.</require>
    <require id="preserve-before-rotation">Export the logs, traces and captures of the incident window, sanitized, before investigating. Capture identifiers and the time window are recorded with them.</require>
    <require id="timeline">Keep a timeline of what was observed and done, with times. It is the backbone of the later analysis.</require>
    <require id="cause-in-own-demand">After mitigation, open a demand for the cause. The incident is not closed by the mitigation.</require>
  </rules>

  <prohibitions>
    <prohibit id="unauthorized-production-debugging">Attaching, querying or replaying against production without the authority of governance.</prohibit>
    <prohibit id="hotfix-without-cause">Shipping a code change to production as mitigation when a rollback or a flag restores the service.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="respond" title="Mitigate, preserve, hand over">
      <step id="authority">
        <execute>asdd governance show debugging.production.allowed</execute>
        <execute>asdd governance show tools.production-write</execute>
      </step>
      <step id="mitigate" title="Fastest authorized path to restore the service">
        <approval subject="production-mitigation" authority="user">Present the mitigation, its reversal and its risk.</approval>
        <use-skill ref="rollback"/>
      </step>
      <step id="preserve" title="Read logs, traces and metrics of the window and keep them">
        <execute>asdd tool route production.error</execute>
        <execute>asdd capability run observability.query</execute>
      </step>
      <step id="captures" title="A capture the person exported is imported, never read raw">
        <use-skill ref="har-analysis"/>
      </step>
      <step id="hand-over" title="The cause becomes a demand with the timeline and the evidence">
        <execute>asdd demand create</execute>
        <use-skill ref="debugging"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the last release is the likely trigger" then="rollback">Roll back first and investigate on the previous revision.</case>
    <case when="no mitigation is authorized" then="report">Report the impact, the options and what each needs. The person decides.</case>
    <case when="the evidence needed lives only in production" then="ask">Ask the person for sanitized logs or a sanitized capture instead of reaching production.</case>
    <default>Restore, preserve, then investigate. Never in the reverse order.</default>
  </decision-criteria>

  <error-handling>
    <on error="production-access-denied">
      <block reason="production-access-denied">Report what is needed from production and why. The person or the owner grants it through governance.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="timeline">The timeline of the incident with times, observations and actions.</output>
    <output id="preserved-evidence" artifact="evidence-register">Sanitized logs, traces and captures of the incident window.</output>
  </outputs>

</skill>
