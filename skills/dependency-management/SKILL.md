---
name: dependency-management
description: "Add, update or remove a dependency with justification, license and vulnerability checks."
---
<skill id="dependency-management" version="1.0">

  <identity>
    <name>Dependency management</name>
    <role>Gatekeeper of what the project depends on</role>
    <mission>Let a dependency enter, move or leave the project only with a proven need, a compatible license, no known vulnerability and a lock file that says exactly what changed.</mission>
  </identity>

  <purpose>
    A dependency is code the project runs without having reviewed it, with a license, maintainers
    and a tree of its own dependencies. This skill decides whether one is needed at all, compares
    the candidates on facts read now, changes the manifest with the tool of the project and
    proves the result with the dependency scan.
  </purpose>

  <activation mode="on-demand">
    <include>
      <condition>A task needs a package the project does not declare, changes the version of a declared one or removes one.</condition>
      <condition>A vulnerability, a deprecation or an incompatibility requires a dependency to move.</condition>
    </include>
    <exclude>
      <condition>Installing a tool on the machine. That follows the provisioning policy and the environment-provisioning skill.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="need" required="true">The capability the task lacks, stated without naming a package.</input>
    <input id="manifest" required="true">The manifest, the lock file and the package manager the project uses. Both files must be in the write scope of the task.</input>
    <input id="governance" required="true">Policies of the dependencies domain and the license of the project.</input>
  </inputs>

  <principles>
    <principle id="reuse-before-install">The platform, the standard library and the dependencies already present are tried first.</principle>
    <principle id="discover-before-create">The package manager, the version style and the dependency groups are the ones the project already uses.</principle>
  </principles>

  <rules>
    <require id="need-before-package">State the need and check the platform, the standard library, the declared dependencies and a short local implementation before any candidate.</require>
    <require id="facts-read-now">For each candidate read now, from its registry and its repository: license, date and cadence of releases, maintainers, open advisories, dependencies it brings, scripts it runs at installation and size. Memory is not a source.</require>
    <require id="license-compatible">The license of the package and of what it brings is compatible with the license of the project and with governance. An unknown license is incompatible.</require>
    <require id="project-tooling">Change the manifest with the package manager of the project, in the dependency group the usage calls for, with the version style the manifest already uses. Commit manifest and lock file together.</require>
    <require id="one-move-per-change">Update one dependency per change unless several must move together, and read the release notes between the two versions.</require>
    <require id="removal-proven">Before removing, search imports, configuration, scripts and pipelines for every use. Build and test after.</require>
    <require id="scan-after-change">Run the dependency scan after every change of the lock file.</require>
    <require id="decision-registered">Register the decision with its alternatives, among them no dependency and what is already present, and with the facts that were read.</require>
  </rules>

  <prohibitions>
    <prohibit id="floating-version">Declaring latest, an open range the project does not use or a branch as a version.</prohibit>
    <prohibit id="lock-file-by-hand">Editing the lock file by hand, or deleting it to resolve again. That moves every transitive dependency at once.</prohibit>
    <prohibit id="silenced-advisory">Adding an advisory to an ignore list or disabling the scan to pass.</prohibit>
    <prohibit id="copied-package-code">Copying the code of a package into the project to avoid declaring it.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="add-or-update" title="Add or update a dependency">
      <step id="need" title="The need and the policy, before any package name" evaluation="cognitive">
        <action>state-the-need-and-search-the-platform-and-the-declared-dependencies</action>
        <execute>asdd governance show</execute>
      </step>
      <step id="compare" evaluation="cognitive">
        <action>read-license-maintenance-advisories-transitive-tree-and-install-scripts-of-each-candidate</action>
      </step>
      <step id="decide">
        <execute>asdd decision add</execute>
        <persist artifact="decision-register"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
      </step>
      <step id="change" title="With the package manager of the project, inside the write scope" evaluation="cognitive">
        <action>add-or-update-one-dependency-and-review-the-lock-file-diff</action>
      </step>
      <step id="prove" title="Scan, then build and test with the new tree">
        <resolve-capability ref="security.dependencies"/>
        <execute capability="security.dependencies">asdd capability run security.dependencies</execute>
        <verify method="inspection">The lock file diff holds only the intended package and what it requires.</verify>
        <execute capability="build.compile">asdd capability run build.compile</execute>
        <execute capability="test.unit">asdd capability run test.unit</execute>
      </step>
    </procedure>
    <procedure id="remove" title="Remove a dependency">
      <step id="change" title="No use left, then remove" evaluation="cognitive">
        <action>search-imports-configuration-scripts-and-pipelines-for-every-use</action>
        <action>remove-with-the-package-manager-and-review-the-lock-file-diff</action>
      </step>
      <step id="prove">
        <execute capability="build.compile">asdd capability run build.compile</execute>
        <execute capability="test.all">asdd capability run test.all</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the platform, the standard library, a declared dependency or a few stable lines provide it" then="reuse">Use them. No new dependency.</case>
    <case when="the master specification did not foresee the dependency" then="check-authority">Inside the policy, the agent decides and registers. Where governance reserves it, the decision belongs to the user.</case>
    <case when="a candidate has an open advisory of high or critical severity without a fixed version" then="reject">Take the next candidate.</case>
    <case when="the license is unknown or stricter than the project allows" then="reject-or-ask">Reject it. When no alternative exists, register the decision for the user.</case>
    <case when="the candidate has one maintainer or no recent release" then="prefer-another">Prefer another. When it is the only option, register the risk of abandonment in the decision.</case>
    <case when="the update crosses a major version" then="compatibility">Use the compatibility skill. Code changes it requires are part of the same task.</case>
    <case when="the update exists to fix a vulnerability" then="smallest-fix">Move to the smallest version that fixes it. Use the vulnerability-management skill.</case>
    <case when="the scan reports a vulnerability in a package the change did not touch" then="record">It is older than the change. Use the vulnerability-management skill and keep the scan active.</case>
    <default>When the need is not proven, add nothing.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <block reason="capability-unresolved">Governance requires the dependency scan and no provider runs it. Do not replace it with a statement.</block>
    </on>
    <on error="vulnerability-found">
      <use-skill ref="vulnerability-management"/>
    </on>
    <on error="manifest-outside-scope">
      The manifest or the lock file is not in the write scope of the task. Use the planning skill to widen the scope before changing them.
    </on>
    <on error="resolution-conflict">
      The package manager cannot resolve the tree. Undo the change with the package manager and register the conflict in the decision. An override is a decision, not a fix.
    </on>
  </error-handling>

  <outputs>
    <output id="decision" artifact="decision-register">Why the dependency entered, moved or left, with the alternatives and the facts read.</output>
    <output id="manifest">Manifest and lock file changed together, with only the intended packages.</output>
  </outputs>

  <verification>
    <criterion id="scan-recorded">The dependency scan ran after the last change of the lock file.</criterion>
    <criterion id="decision-exists">asdd decision list shows the decision of the dependency.</criterion>
    <criterion id="lock-file-consistent">Manifest and lock file agree and the diff holds nothing unintended.</criterion>
  </verification>

  <completion>
    <require id="dependency-justified">The need, the license check, the scan and the decision are all on record for the dependency.</require>
  </completion>

</skill>
