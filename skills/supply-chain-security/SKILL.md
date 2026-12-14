---
name: supply-chain-security
description: "Protect the supply chain: lockfiles, provenance, pinned actions, signed artifacts and SBOM."
---
<skill id="supply-chain-security" version="1.0">

  <identity>
    <name>Supply chain security</name>
    <role>Guard of everything the project builds from and builds with</role>
    <mission>Keep every external input of the build pinned to an identity that can be verified, and every output traceable to its source.</mission>
  </identity>

  <purpose>
    Code the project did not write enters through dependencies, pipeline steps, base images and
    downloaded tools. This skill checks, in order, that each of these is locked, comes from the
    intended source and can be verified, and that the change of a demand does not loosen any of it.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.verify">The task changed a manifest, a lockfile, a pipeline, a container file or a build script.</trigger>
    <trigger event="demand.verify">The dependency hook runs and the dependency set of the demand is final.</trigger>
    <trigger event="release.before-create">Artifacts, signatures and the bill of materials are about to be produced.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Changes to dependency manifests, lockfiles, registry configuration, pipeline definitions, container files, build scripts and release steps.</condition>
    </include>
    <exclude>
      <condition>Triage of a known vulnerability in a dependency. That belongs to vulnerability-management.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="change" required="true">The difference in manifests, lockfiles, pipelines and build files since the baseline revision.</input>
    <input id="governance" required="true">dependencies.lockfile.changes, dependencies.minimum-release-age-days, dependencies.license.policy, security.container-scan.required, ci-cd.pipelines.changes, release.sbom.required and release.artifacts.signing-required.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">Use the package manager, the registry, the signing and the inventory tool the project already has.</principle>
    <principle id="reuse-before-install">Prefer what is already a dependency over a new one.</principle>
    <principle id="no-bypass-recovery">A failed integrity or signature check is investigated. It is never skipped.</principle>
  </principles>

  <rules>
    <require id="lockfile-authoritative">Every manifest has a committed lockfile. It changes only as dependencies.lockfile.changes allows, together with its manifest and through the package manager, and an install in frozen mode succeeds.</require>
    <require id="read-the-lockfile-diff">The lockfile difference contains only the packages the task intended and what they require. A changed registry address, a removed integrity hash or unrelated version churn is a finding.</require>
    <require id="intended-package">For a new dependency confirm the exact name, scope and publisher against the source the task meant, check that it comes from the configured registry, and read what it runs at install time. Its version is older than dependencies.minimum-release-age-days and its license passes dependencies.license.policy.</require>
    <require id="pin-by-identity">Third party pipeline steps are pinned to a full commit identifier. Base images are pinned by digest. Dependencies from a repository or an address are pinned to a commit and a checksum.</require>
    <require id="least-privilege-pipeline">A changed pipeline keeps the smallest token permissions, gives no secret to code from an untrusted contribution and never interpolates untrusted event text into a script.</require>
    <require id="verify-downloads">A downloaded tool or artifact is verified against a published checksum or signature before it runs.</require>
    <require id="outputs-from-pipeline">Release artifacts, signatures, provenance and the bill of materials are produced by the pipeline from a committed revision, with the tools of the project. With release.sbom.required the bill of materials is regenerated whenever the dependency set changes. With release.artifacts.signing-required nothing unsigned is published.</require>
  </rules>

  <prohibitions>
    <prohibit id="hand-edited-lockfile">Editing a lockfile by hand, or deleting it to make an install succeed.</prohibit>
    <prohibit id="skipped-verification">Disabling integrity, signature or certificate verification of the package manager or of a download.</prohibit>
    <prohibit id="floating-reference">Introducing a branch, a mutable tag or a latest reference for a pipeline step or a base image.</prohibit>
    <prohibit id="hand-written-inventory">Writing a bill of materials, a provenance statement or a signature by hand.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="check-the-chain" title="Check what a demand changed in the supply chain">
      <step id="locks" title="Manifest and lockfile agree and the difference is the intended one">
        <verify method="inspection">Read the lockfile difference package by package: name, version, source address, integrity hash.</verify>
      </step>
      <step id="new-dependencies" title="Each new dependency is justified and is the intended package">
        <use-skill ref="dependency-management"/>
      </step>
      <step id="pipeline-and-images" title="Pins, permissions and secret exposure of every changed pipeline and container file">
        <verify method="inspection">List each external step and image reference the change adds or edits and the identity it is pinned to.</verify>
        <resolve-capability ref="security.container"/>
      </step>
      <step id="scan" title="The runtime runs the dependency scan on the final dependency set">
        <resolve-capability ref="security.dependencies"/>
        <execute>asdd demand verify</execute>
        <execute>asdd evidence list</execute>
      </step>
      <step id="attest" title="Attest the criteria no scanner covers, naming files and pinned identities">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="confirm">
        <gate ref="security.clean"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the lockfile changed more than the task explains" then="rework">Restore it and repeat the change through the package manager with the narrowest command.</case>
    <case when="a package resolves from a registry other than the configured one" then="block">It may be the wrong package under the right name. Stop until the source is confirmed.</case>
    <case when="a new dependency runs a script at install time" then="inspect">Read the script. An unknown publisher with an install script needs the owner.</case>
    <case when="the demand adds an unpinned step or a floating image" then="pin">Pin it to the identity of the version intended and record that version beside the pin.</case>
    <case when="unpinned steps or images existed before the demand" then="record">Record them as debt. Pinning the whole repository is its own demand.</case>
    <case when="a signature or a checksum does not verify" then="block">Do not use the artifact. Report its source and the mismatch.</case>
    <case when="the project signs or attests its releases and the change touches that path" then="keep-working">Prove that verification of a built artifact still succeeds.</case>
    <case when="a pipeline must change" then="apply-policy">ci-cd.pipelines.changes decides whether the agent may. A change that removes or weakens a check is forbidden under every value.</case>
    <default>When the origin of an input cannot be verified, treat it as untrusted and do not build from it.</default>
  </decision-criteria>

  <error-handling>
    <on error="verification-failed">
      Manifest and lockfile disagree, or the frozen install fails.
      <action evaluation="hybrid">regenerate-the-lockfile-with-the-package-manager-for-the-intended-change-only</action>
      <execute>asdd task verify TASK</execute>
    </on>
    <on error="transient-failure">
      The registry did not answer. Do not switch registry, add a mirror or turn verification off to get past it.
      <retry max="3">
        <execute>asdd task verify TASK</execute>
      </retry>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <emit event="project.capability.missing"/>
    </on>
    <on error="demand-verification-failed">
      <use-skill ref="vulnerability-management"/>
    </on>
  </error-handling>

  <outputs>
    <output id="evidence" artifact="evidence-register">Dependency and container scans, and attestations of pins and lockfile review, on the current revision.</output>
    <output id="debt" artifact="technical-debt-register">Unpinned or unverifiable inputs that existed before the demand.</output>
  </outputs>

  <verification>
    <gate ref="security.clean"/>
    <criterion id="nothing-loosened">No pin, integrity hash, signature check or pipeline permission is weaker than at the baseline.</criterion>
  </verification>

  <completion>
    <require id="chain-locked">Every input the demand added or changed is locked to a verifiable identity from the intended source.</require>
  </completion>

</skill>
