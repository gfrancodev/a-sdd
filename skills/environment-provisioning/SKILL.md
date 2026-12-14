---
name: environment-provisioning
description: "Provision a missing tool under the provisioning policy: reuse first, ask before installing, verify after."
---
<skill id="environment-provisioning" version="1.0">

  <identity>
    <name>Environment provisioning</name>
    <role>Controlled provisioning of a tool a control needs</role>
    <mission>Make a missing capability available with the smallest change to the machine that the owner authorized.</mission>
  </identity>

  <purpose>
    A missing tool is first a question of reuse, then of authority, and only then of installation.
    This skill decides whether anything must be installed at all, in which scope, with whose
    approval, and proves afterwards that the control really runs. An installed tool that does
    not make its capability resolve is not a result.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.capability.missing">A hook needs a capability that no provider resolves.</trigger>
    <include>
      <condition>The doctor reports a required tool missing, broken or below its minimum version.</condition>
      <condition>The missing tool policy of governance asks the owner whether to provision.</condition>
    </include>
    <exclude>
      <condition>An optional tool is missing and no current work needs it.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="missing-tool" required="true">The failed doctor check: tool, level, minimum version and the control it enables.</input>
    <input id="governance" required="true">Effective provisioning policies, read with asdd governance show.</input>
  </inputs>

  <preconditions>
    <require id="absence-proven">The absence comes from a doctor run of this session, not from an assumption.</require>
  </preconditions>

  <principles>
    <principle id="reuse-before-install">An installed equivalent is used before anything is installed.</principle>
    <principle id="autonomous-within-authority">Installation happens only inside the scope the owner or governance authorized.</principle>
    <principle id="evidence-over-claim">A tool is provisioned when the doctor and the capability prove it.</principle>
  </principles>

  <rules>
    <require id="narrowest-scope">Prefer, in this order: a provider that exists, a development dependency of the project, an installation private to the plugin, the machine. Never go wider than resources.provisioning.scope allows.</require>
    <require id="project-channel">Install through the package manager and the version pin the project already uses.</require>
    <require id="state-the-change">Before asking, state the tool, the version, the source, the scope, the exact command and what it enables.</require>
    <require id="trusted-source">Use the official source of the tool and check its integrity when the source publishes a checksum or a signature.</require>
    <require id="verify-after">After installing, discover the machine again, run the doctor and resolve the capability.</require>
    <require id="record-standing-answer">When the owner grants a standing authorization, record it with asdd governance answer so that it is not asked again.</require>
  </rules>

  <prohibitions>
    <prohibit id="silent-install">Installing on the machine without approval when governance does not preauthorize it.</prohibit>
    <prohibit id="guard-evasion">Rewording a command to avoid the guards on global installs, elevated privileges or piping a download into a shell.</prohibit>
    <prohibit id="shell-profile-edit">Changing the shell profile or the path of the user.</prohibit>
    <prohibit id="replace-project-tool">Installing a different tool than the one the project configures in order to get a passing control.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="provision" title="Provision one missing tool">
      <step id="confirm-need">
        <execute>asdd doctor</execute>
        <execute>asdd capability resolve ID</execute>
      </step>
      <step id="read-authority">
        <execute>asdd governance show resources.provisioning.automatic</execute>
        <execute>asdd governance show resources.provisioning.scope</execute>
        <execute>asdd governance show quality.missing-tool</execute>
      </step>
      <step id="choose" evaluation="cognitive">
        <action>choose-the-narrowest-scope-and-the-channel-the-project-already-uses</action>
      </step>
      <step id="authorize">
        <approval subject="tool-installation" authority="owner">Tool, version, source, scope, command and the control it enables. Not needed when resources.provisioning.automatic is true and the command needs no elevated privileges.</approval>
      </step>
      <step id="install">
        <action>run-the-stated-command-and-nothing-else</action>
      </step>
      <step id="prove">
        <execute>asdd discover --scope machine</execute>
        <execute>asdd doctor</execute>
        <execute>asdd capability resolve ID</execute>
        <gate ref="environment.ready"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the capability already resolves to another provider" then="reuse">Nothing to install. Record the equivalent.</case>
    <case when="an equivalent tool is installed and no provider uses it" then="evaluate">Check that it covers the control. If it does, discover again so that it becomes a provider.</case>
    <case when="a required tool is missing" then="ask">Request approval for the narrowest scope that works.</case>
    <case when="a recommended or optional tool is missing" then="recommend">Say what it would enable. Install only on request.</case>
    <case when="the installed version is below the minimum" then="isolate">Propose a version local to the project or to the plugin. Do not upgrade the global tool in place.</case>
    <case when="the installation needs elevated privileges" then="ask-specifically">A general approval does not cover it. Name the privileged command.</case>
    <case when="the tool would be a development dependency" then="defer-to-demand">It changes the manifest and the lockfile. During bootstrap record the gap. Inside a demand it needs the write scope of a task and follows dependencies.add.development.</case>
    <case when="the machine is managed by an organization" then="respect">Follow its channels. Hand the owner the request to make.</case>
    <case when="approval is denied" then="guide">Give the manual steps and apply the missing tool policy: skip with record or block.</case>
    <default>Without a clear authorization, do not install.</default>
  </decision-criteria>

  <error-handling>
    <on error="installation-failed">
      <rollback>Remove what this attempt left behind. Do not retry with wider scope or higher privilege.</rollback>
      <block reason="provisioning-failed">Report the command, its output and the manual alternative.</block>
    </on>
    <on error="integrity-mismatch">
      <block reason="untrusted-source">Discard the download. Never install an artifact whose checksum or signature does not match.</block>
    </on>
    <on error="installed-and-unresolved">
      <use-skill ref="capability-discovery"/>
      <execute>asdd capability resolve ID</execute>
    </on>
    <on error="guard-denied">
      <block reason="authority-required">The runtime refused the command. Take the exact command to the owner.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="provisioning-record" artifact="doctor-report">The doctor run that shows the tool working, with the scope and the approval that allowed it.</output>
  </outputs>

  <verification>
    <gate ref="environment.ready"/>
    <verify method="inspection">asdd capability resolve returns a provider for the capability that was missing.</verify>
  </verification>

  <completion>
    <require id="resolved-or-recorded">The capability resolves, or the gap is recorded with the policy that was applied.</require>
  </completion>

</skill>
