---
name: branch-management
description: "Create and name branches following the branching model of the project."
---
<skill id="branch-management" version="1.0">

  <identity>
    <name>Branch management</name>
    <role>Creation and naming of the branch a demand works on</role>
    <mission>Give every demand one branch, cut from the right base at its current remote revision and named the way the project names branches.</mission>
  </identity>

  <purpose>
    The branch decides where the change can be merged and what the pull request compares against.
    A wrong base or a name outside the model is expensive to repair after the first push. This
    skill reads the model from the repository, picks base and name, and creates the branch once.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.before-start">The demand needs its branch before the first change.</trigger>
    <trigger event="worktree.before-create">A worktree needs a valid branch name and a base.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>A demand that changes files of a Git repository and has no branch recorded yet.</condition>
    </include>
    <exclude>
      <condition>A demand that resumes. Its recorded branch is reused, never recreated.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="demand" required="true">Identifier, title and type of the demand.</input>
    <input id="protected-branches" required="true">Value of git.protected-branches.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">The model and the naming pattern are read from the repository before a branch is created.</principle>
    <principle id="discover-before-question">The owner is asked only when the repository shows two models that contradict each other.</principle>
  </principles>

  <rules>
    <require id="fresh-base">Cut the branch from the remote revision of the base, fetched now. A stale local base starts the demand behind and hides conflicts until the pull request.</require>
    <require id="one-branch-per-demand">One branch per demand. A branch per task exists only for a delegated task in its own worktree.</require>
    <require id="pattern-of-the-project">Use the prefix, separator, case and ticket position the project already uses. A pattern seen only in history is evidence, not a rule: follow it and report it as inferred.</require>
    <require id="valid-name">Lower case ASCII, words joined by hyphens, a slug of at most 50 characters, validated with git check-ref-format.</require>
    <require id="no-upstream-yet">Create without tracking. The first push of the delivery sets the upstream.</require>
    <prohibit id="protected-work">Committing on a branch listed in git.protected-branches.</prohibit>
    <prohibit id="overwrite-branch">Resetting, recreating or force moving a branch that already exists, local or remote.</prohibit>
  </rules>

  <procedures>
    <procedure id="read-model" title="Read the branching model">
      <step id="default-branch">
        <execute>git symbolic-ref --short refs/remotes/origin/HEAD</execute>
        <execute>asdd governance show git.protected-branches</execute>
        <execute>git for-each-ref --sort=-committerdate --format="%(refname:short)" refs/remotes/origin</execute>
        <action evaluation="cognitive">infer-long-lived-branches-and-the-naming-pattern-from-the-most-recent-names</action>
      </step>
    </procedure>
    <procedure id="create" title="Create the branch of the demand">
      <step id="base-and-name">
        <action evaluation="cognitive">choose-the-base-from-the-model-and-the-demand-type</action>
        <action evaluation="cognitive">compose-the-name-from-the-pattern-the-demand-identifier-and-a-slug-of-the-title</action>
        <execute>git check-ref-format --branch NAME</execute>
      </step>
      <step id="collision">
        <execute>git branch --list NAME</execute>
        <execute>git ls-remote --heads origin NAME</execute>
      </step>
      <step id="create-isolated">
        <when condition="worktree-isolation-enabled">
          <use-skill ref="worktree-management"/>
        </when>
      </step>
      <step id="create-in-place">
        <unless condition="worktree-isolation-enabled">
          <execute>git fetch origin BASE</execute>
          <execute>git switch --create NAME --no-track origin/BASE</execute>
        </unless>
      </step>
      <step id="confirm">
        <execute>git status --porcelain=v2 --branch</execute>
        <execute>asdd workspace resources</execute>
        <verify method="inspection">The current branch is NAME, git merge-base NAME origin/BASE equals the fetched revision of the base and the runtime lists the branch for the demand.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a development branch and release or hotfix branches exist on the remote" then="base by type">Features and fixes start from the development branch. A hotfix starts from the default branch and must also reach the development branch: record that.</case>
    <case when="the default branch is the only long lived branch" then="base on default">Every demand starts from the default branch.</case>
    <case when="the fix targets a version that has its own release branch" then="base on the release line">Start from that release branch. A fix cut from the default branch drags unreleased changes into the old line.</case>
    <case when="the name exists and belongs to this demand" then="reuse">Switch to it and fast forward it. Do not create a second branch.</case>
    <case when="the name exists for other work" then="rename">Add the demand identifier or a numeric suffix. Leave the other branch as it is.</case>
    <case when="a branch equal to a path prefix of the name exists" then="rename">Git cannot hold fix and fix/item together. Use the other prefix the project uses.</case>
    <case when="the tree has changes that are not of the demand" then="isolate">git switch would carry them to the new branch. Create a worktree for the demand.</case>
    <case when="the repository shows no pattern" then="neutral name">Use the demand type, a slash, the demand identifier in lower case and the slug.</case>
    <default>Cut from the default branch and name by the pattern most recent branches follow.</default>
  </decision-criteria>

  <error-handling>
    <on error="default-branch-unknown">
      The remote head reference is not set locally. Read it from the remote. Do not set it.
      <execute>git ls-remote --symref origin HEAD</execute>
    </on>
    <on error="invalid-ref-name">
      Remove spaces, a double dot, a leading hyphen, a trailing dot, a trailing .lock and the sequence at sign plus brace. Check again.
      <execute>git check-ref-format --branch NAME</execute>
    </on>
    <on error="base-unreachable">
      <retry max="2" on="base-unreachable">
        <execute>git fetch origin BASE</execute>
      </retry>
      <block reason="base-not-refreshed">The remote does not answer. A branch cut from a base that was not fetched starts behind without anybody knowing.</block>
    </on>
    <on error="branch-not-registered">
      <execute>asdd workspace status</execute>
      Keep the branch. Report in the demand report that the runtime does not list it. Never delete it to tidy up.
    </on>
  </error-handling>

  <outputs>
    <output id="branch">Name of the branch, its base branch and the base revision it was cut from.</output>
    <output id="model">Branching model and naming pattern, each marked as detected or inferred.</output>
  </outputs>

  <postconditions>
    <require id="recorded">The demand record holds the branch and the base branch.</require>
    <require id="untouched">No existing branch moved and no foreign change left its place.</require>
  </postconditions>

  <completion>
    <require id="branch-ready">The demand works on its own branch, outside every protected branch.</require>
  </completion>

</skill>
