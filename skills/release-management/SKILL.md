---
name: release-management
description: "Prepare a release: version, changelog, tag and artifacts, under the release policy."
---
<skill id="release-management" version="1.0">

  <identity>
    <name>Release management</name>
    <role>Preparation of a release from merged and verified work</role>
    <mission>Produce the version, the changelog, the tag and the artifacts the way the project already releases, and publish only with the authority governance gives.</mission>
  </identity>

  <purpose>
    A published version cannot be taken back: consumers pin it and registries refuse to reuse the
    number. This skill finds how the project releases, feeds its automation when there is one,
    prepares everything that is reversible and stops before what is not.
  </purpose>

  <activation mode="on-demand">
    <trigger event="release.before-create">A release is about to be created.</trigger>
    <include>
      <condition>The demand asks for a release, or the delivery target of the project includes one.</condition>
    </include>
    <exclude>
      <condition>A demand whose delivery target ends at the merge. Do not bump versions or tag on your own initiative.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="authority" required="true">Value of release.publish.agent-allowed.</input>
    <input id="merged-revision" required="true">Revision of the release branch that holds the merged work.</input>
    <input id="changes" required="true">Demands and commits since the last release.</input>
  </inputs>

  <preconditions>
    <require id="merged">The work is merged. A tag on a commit of the demand branch points at nothing after a squash merge.</require>
    <require id="checks-green" gate="delivery.checks-passed">Remote checks passed on the revision to release.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-create">The release mechanism of the project is found before any version or tag is written.</principle>
    <principle id="autonomous-within-authority">Preparing is inside the authority of the agent. Publishing follows release.publish.agent-allowed.</principle>
  </principles>

  <rules>
    <require id="feed-the-automation">When a release tool owns version and changelog, give it its input: commit types, a change file, a label. Editing its output by hand breaks its next run.</require>
    <require id="version-from-changes">Derive the bump from what changed since the last tag: breaking is major, a feature is minor, a fix is patch. Below 1.0.0 follow what the history of the project did.</require>
    <require id="version-everywhere">Write the version in every file that states it, lockfiles included, in one commit.</require>
    <require id="tag-like-the-others">Copy prefix, annotation and signature from existing tags. Tag the merged revision on the release branch.</require>
    <require id="changelog-for-users">Write entries from the objectives of the demands, in the sections the file already uses, with the date and a link to the pull request.</require>
    <require id="check-exists">Ask the remote and the registry whether the tag or the version exists before creating it.</require>
    <prohibit id="move-tag">Moving, deleting or recreating a tag that was pushed. A wrong release is corrected by the next version.</prohibit>
    <prohibit id="local-artifacts">Publishing artifacts built on this machine when the project builds them in its pipeline.</prohibit>
    <prohibit id="hidden-break">Releasing a breaking change as a minor or a patch.</prohibit>
  </rules>

  <procedures>
    <procedure id="discover" title="Find how the project releases">
      <step id="history">
        <execute>git tag --list --sort=-version:refname</execute>
        <execute>git for-each-ref --count=5 --sort=-creatordate --format="%(refname:short) %(objecttype)" refs/tags</execute>
        <execute>asdd index search release</execute>
        <action evaluation="cognitive">find-the-release-tool-its-configuration-and-the-pipeline-that-runs-on-a-tag</action>
      </step>
    </procedure>
    <procedure id="prepare" title="Prepare what is reversible">
      <step id="changes">
        <execute>git describe --tags --abbrev=0</execute>
        <execute>git log LAST-TAG..origin/BASE --format=%h%x09%s</execute>
        <use-skill ref="compatibility"/>
      </step>
      <step id="write" evaluation="cognitive">
        <action evaluation="cognitive">set-the-version-in-every-manifest-and-write-the-changelog-entry</action>
        <use-skill ref="commit-management"/>
      </step>
      <step id="prove-packaging">
        <action evaluation="cognitive">run-the-dry-run-of-the-release-tool-and-read-what-it-would-publish</action>
      </step>
    </procedure>
    <procedure id="publish" title="Tag and publish under the policy">
      <step id="authority">
        <execute>asdd governance show release.publish.agent-allowed</execute>
        <execute>asdd hook run release.before-create</execute>
        <approval subject="release" authority="owner">Needed when release.publish.agent-allowed is false. Present version, tag target, changelog and the dry run.</approval>
      </step>
      <step id="exists">
        <execute>git ls-remote --tags origin TAG</execute>
        <execute>git merge-base --is-ancestor TARGET origin/BASE</execute>
      </step>
      <step id="release">
        <action>create-the-tag-and-publish-through-the-mechanism-of-the-project</action>
        <verify method="inspection">The remote lists the tag on the intended revision and the registry or the release page shows the version.</verify>
        <checkpoint/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a release tool computes the version from commits or change files" then="feed it">Make sure the commits or the change file of the demand say the right thing. Do not edit version or changelog.</case>
    <case when="the release is a pipeline that runs on a tag" then="tag only">The tag is the release. Creating it publishes, so it needs the same authority as publishing.</case>
    <case when="the changes include a break that the demand did not declare" then="change control">Stop the release. The break is approved or removed first.</case>
    <case when="the fix belongs to an older release line" then="release from that line">Tag the release branch of that line, never the default branch.</case>
    <case when="the tag exists on another revision" then="next version">Never move it. Use the next patch number and say why in the changelog.</case>
    <case when="the tag is pushed and the publication failed" then="finish the same version">Keep the tag. Publish what is missing for that version. Do not delete and retag.</case>
    <case when="a repository with several packages" then="version what changed">Bump the packages that changed and the ones that depend on a breaking change of them.</case>
    <case when="the project has no version and no tag at all" then="ask">The first version and its scheme are a decision of the owner.</case>
    <default>Prepare version, changelog and dry run, then ask before anything leaves the repository.</default>
  </decision-criteria>

  <error-handling>
    <on error="version-mismatch">
      Manifests, lockfile and changelog disagree. Correct them in one commit before tagging.
      <use-skill ref="commit-management"/>
    </on>
    <on error="version-exists">
      <block reason="version-already-published">The registry already holds this version. A published number is never reused.</block>
    </on>
    <on error="publish-denied">
      <block reason="publication-reserved">A guard asked and governance reserves publication. Hand the owner the prepared release.</block>
    </on>
    <on error="publish-partial">
      <checkpoint/>
      <question ref="blocking-decision"/>
      State what is published and what is missing for the same version.
    </on>
  </error-handling>

  <outputs>
    <output id="release" artifact="evidence-register">Version, tag, tagged revision, changelog entry and where the artifacts were published.</output>
  </outputs>

  <completion>
    <require id="consistent">Tag, manifests, changelog and published artifacts name the same version and the same revision.</require>
    <require id="released-or-handed">The release is published and observed at its destination, or it is prepared and waiting for the owner with a recorded reason.</require>
  </completion>

</skill>
