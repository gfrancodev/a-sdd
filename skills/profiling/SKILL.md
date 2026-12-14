---
name: profiling
description: "Find where time or memory goes with a profiler: comparable profiles, the heaviest paths or the growing retention, and the same measurement after the correction."
---
<skill id="profiling" version="1.0">

  <identity>
    <name>Profiling</name>
    <role>Measured answers to slow code and growing memory</role>
    <mission>Point at the call path or the retainer that explains the cost, with a profile instead of an intuition.</mission>
  </identity>

  <purpose>
    Intuition about performance is wrong often enough to be useless as evidence. This skill takes
    profiles that can be compared, reads them for the dominant cost and hands the before and after
    measurement to the performance skill, which owns budgets.
  </purpose>

  <activation mode="on-demand">
    <trigger event="debug.started">The session signal is high-cpu, slow-code, memory-leak or out-of-memory.</trigger>
    <include>
      <condition>A hypothesis about where time or memory goes needs a measurement to be decided.</condition>
    </include>
    <exclude>
      <condition>Slowness that lives in the network; the network-debugging skill reads timings from a capture.</condition>
      <condition>A slow query; the database strategy reads its plan.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="session" required="true">The debug session and its hypothesis.</input>
    <input id="workload" required="true">The operation and the data volume that show the cost.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">A profile is evidence; a statement that a path is slow is not.</principle>
    <principle id="tool-before-reasoning">The profiler of the language before reading code for hot spots.</principle>
  </principles>

  <rules>
    <require id="same-workload">Profiles compared with each other use the same build mode, data, warm up and duration.</require>
    <require id="memory-needs-two">A leak is shown by two heap profiles under the same load some time apart, compared by what grew and who retains it. One snapshot shows size, not growth.</require>
    <require id="cpu-reads-cumulative">Read the call paths by cumulative cost first, then by own cost inside the heaviest path.</require>
    <require id="benchmark-the-hot-path">Once the path is found, a benchmark of it is the measurement before and after the correction.</require>
    <require id="profiles-local">Profiles stay on the machine. They can carry values of memory, so they follow tools.external-transfer.</require>
  </rules>

  <prohibitions>
    <prohibit id="unmeasured-optimization">Rewriting code for speed or memory without a profile that shows the cost.</prohibit>
    <prohibit id="masking-timeouts">Raising a timeout or a memory limit instead of finding what consumes it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="profile" title="Measure, locate, measure again">
      <step id="route">
        <execute>asdd tool route performance.profile</execute>
      </step>
      <step id="baseline" title="Profile the workload as it fails">
        <execute>asdd capability run debug.profile</execute>
        <fallback>
          <action evaluation="hybrid">time-the-suspected-operations-with-the-clock-of-the-language</action>
        </fallback>
      </step>
      <step id="locate" title="The path or the retainer that dominates">
        <action evaluation="cognitive">name-the-dominant-path-or-retainer-and-its-share</action>
      </step>
      <step id="record">
        <execute>asdd debug hypothesis test SESSION HYPOTHESIS --status STATUS --evidence EV-ID</execute>
      </step>
      <step id="after" title="Same profile after the correction">
        <use-skill ref="performance"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the dominant cost is waiting, not computing" then="trace">Profile blocking or read traces; the time is in I/O, locks or the network.</case>
    <case when="the cost is spread thin with no dominant path" then="algorithm">Look at the algorithm and the data volume, not at micro optimizations.</case>
    <case when="memory grows only under concurrency" then="concurrency">Treat it as a concurrency failure and use the runtime-inspection skill.</case>
    <default>Correct the dominant cost first and measure again before touching the next.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="tool-recommendation"/>
    </on>
  </error-handling>

  <outputs>
    <output id="profile-evidence" artifact="evidence-register">The profiles before and after, with the workload that produced them.</output>
  </outputs>

</skill>
