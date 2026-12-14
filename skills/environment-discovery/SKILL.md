---
name: environment-discovery
description: "Recognize the operating system, shells, runtimes, package managers and tools installed on the machine."
---
<skill id="environment-discovery" version="1.0">

  <identity>
    <name>Environment discovery</name>
    <role>Recognition of the machine the work runs on</role>
    <mission>Record which tools really run on this machine, once for every project that uses it.</mission>
  </identity>

  <purpose>
    Every later decision about commands, hooks and provisioning rests on what the machine has.
    The runtime runs the machine detectors and stores the findings in the machine state. This
    skill settles what a detector cannot: a tool behind a version manager, a daemon that does
    not answer, a client that is installed and not authenticated.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">A project is being recognized and the machine scope comes first.</trigger>
    <include>
      <condition>The machine has no findings, or their fingerprint is no longer current.</condition>
      <condition>The doctor contradicts a recorded finding.</condition>
      <condition>A tool was provisioned, upgraded or removed.</condition>
    </include>
    <exclude>
      <condition>Machine findings with a current fingerprint exist. Reuse them.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="requirements" required="true">Environment requirements, which say which tools matter and at which level.</input>
    <input id="machine-findings" required="false">Findings of an earlier discovery of this machine.</input>
  </inputs>

  <principles>
    <principle id="discover-before-question">The owner is never asked which tools are installed.</principle>
    <principle id="reuse-before-install">Equivalent tools are recorded so that a capability can use what is already there.</principle>
    <principle id="secrets-stay-outside-context">Only the existence of a credential mechanism is recorded, never a value.</principle>
  </principles>

  <rules>
    <require id="runtime-records">Produce findings with asdd discover --scope machine. The runtime writes them in the machine state.</require>
    <require id="probe-by-running">A tool counts when its version probe runs. A file on the path is not enough.</require>
    <require id="record-equivalents">Record every tool that can serve the same purpose: both container engines, both secret scanners, every package manager.</require>
    <require id="record-what-cannot-be-seen">A probe that is denied or times out yields a recorded limitation, not an absence.</require>
    <require id="cover-the-categories">Cover system and architecture, shells, runtimes, package managers, version control, provider clients, container engines, security scanners and helper tools.</require>
  </rules>

  <prohibitions>
    <prohibit id="machine-change">Installing, upgrading, starting a daemon or changing the path during discovery.</prohibit>
    <prohibit id="credential-read">Opening credential files, printing environment values or reading a token to check authentication.</prohibit>
    <prohibit id="alias-as-tool">Recording a shell alias or function as an executable. The runtime does not see it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="recognize-machine" title="Recognize the machine">
      <step id="detect">
        <execute>asdd discover --scope machine</execute>
      </step>
      <step id="settle" evaluation="cognitive">
        <action>resolve-version-managers-daemons-and-client-authentication-with-read-only-probes</action>
      </step>
      <step id="compare">
        <action evaluation="cognitive">compare-findings-with-the-requirements-and-list-what-is-absent-per-level</action>
      </step>
      <step id="prove">
        <execute>asdd doctor</execute>
        <verify method="inspection">Every finding that satisfies a required requirement passes its doctor check.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a version manager controls the runtime" then="record-manager">The version depends on the directory. Record the manager here and leave the version to project discovery, which reads the pin file.</case>
    <case when="the executable exists and its probe fails" then="unavailable">A shim without a runtime behind it. Record the tool as not available with the probe output.</case>
    <case when="two tools provide the same capability" then="record-both">Do not choose here. Capability resolution chooses.</case>
    <case when="the session runs inside a Linux subsystem on Windows" then="record-linux-side">The machine is the Linux side. A Windows tool counts only when it runs from this shell.</case>
    <case when="a container engine is installed and its daemon does not answer" then="record-partial">The engine is installed. The container capability is unavailable until the owner starts it.</case>
    <case when="a provider client is installed" then="check-status">Ask the client for its own authentication status. Record yes or no.</case>
    <case when="a tool runs for the user and not inside the harness" then="record-difference">The harness shell loads a different profile. Record both results. The doctor reports it.</case>
    <case when="a proxy or an offline network blocks a probe" then="record-limitation">Connectivity is a finding. Controls that need the network are conditional.</case>
    <default>What cannot be probed is recorded as unknown, never as present.</default>
  </decision-criteria>

  <error-handling>
    <on error="discovery-failed">
      <retry max="2" on="discovery-failed">
        <execute>asdd discover --scope machine</execute>
      </retry>
      <block reason="discovery-failed">Report the detector that failed. Do not write findings by hand.</block>
    </on>
    <on error="probe-timeout">
      <action>record-the-tool-as-unavailable-with-the-timeout-as-reason</action>
    </on>
    <on error="permission-denied">
      <action>record-the-access-limitation-and-continue-with-the-other-categories</action>
    </on>
  </error-handling>

  <outputs>
    <output id="machine-findings" artifact="discovery-findings">Machine scope findings with confidence and fingerprint, shared by every project on the machine.</output>
  </outputs>

  <postconditions>
    <require id="machine-untouched">Nothing was installed, started or reconfigured.</require>
  </postconditions>

  <verification>
    <verify method="inspection">Each required requirement maps to a finding that ran, or to a recorded absence.</verify>
  </verification>

  <completion>
    <require id="findings-recorded">The runtime recorded the machine scope with a current fingerprint.</require>
    <require id="absences-listed">Every absent tool is listed with its level and the control it would enable.</require>
  </completion>

</skill>
