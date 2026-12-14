---
name: workspace-discovery
description: "Recognize the Git workspace: default branch, branching model, worktrees, remotes and work in progress."
---
<skill id="workspace-discovery" version="1.0">

  <identity>
    <name>Workspace discovery</name>
    <role>Recognition of the state and the habits of the Git workspace</role>
    <mission>Know where work is integrated, how branches are used and what the user left in progress, before the process touches the repository.</mission>
  </identity>

  <purpose>
    Branch names, remotes and worktrees decide where a demand starts and where it is delivered.
    Uncommitted work decides what must not be disturbed. This skill reads the workspace as it
    is, separates what Git states from what history only suggests and records the work that
    belongs to the user.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.bootstrap-started">The project is being recognized.</trigger>
    <trigger event="workspace.health-check">The workspace is inspected for resources nobody owns.</trigger>
    <include>
      <condition>A demand is about to create a branch or a worktree and the recorded workspace may be stale.</condition>
    </include>
  </activation>

  <inputs>
    <input id="machine-findings" required="true">Machine findings: Git, large file support and provider clients with their authentication state.</input>
  </inputs>

  <principles>
    <principle id="discover-before-question">The default branch and the remotes are read, never asked.</principle>
    <principle id="discover-before-create">Existing branches and worktrees for the same work are found before new ones are created.</principle>
  </principles>

  <rules>
    <require id="runtime-reads">Read the workspace with asdd workspace status, asdd workspace worktree list and asdd workspace resources.</require>
    <require id="default-from-remote">Take the default branch from the head reference of the remote. The current branch and common names prove nothing.</require>
    <require id="model-is-inferred">A branching model or a commit convention read from branch names and history is inferred until a contribution guide or the owner confirms it.</require>
    <require id="foreign-resources">Branches and worktrees the runtime did not create belong to the user or to the harness. Record them as external.</require>
    <require id="record-work-in-progress">Record uncommitted changes, untracked files, stashes, unpushed commits and any merge, rebase, cherry-pick or bisect in progress.</require>
    <require id="remote-roles">With several remotes, record which one receives pushes and which one is the integration target. A fork delivers to the upstream.</require>
  </rules>

  <prohibitions>
    <prohibit id="workspace-change">Fetching, switching branches, stashing, cleaning or finishing an operation in progress during discovery.</prohibit>
    <prohibit id="adopt-foreign-worktree">Adopting, reusing or removing a worktree the runtime does not own.</prohibit>
    <prohibit id="guess-protection">Stating that a branch is protected or unprotected without reading it from the provider.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="recognize-workspace" title="Recognize the Git workspace">
      <step id="confirm-repository">
        <unless condition="git-repository">
          <action>record-that-the-project-has-no-version-control</action>
          <return/>
        </unless>
      </step>
      <step id="read">
        <execute>asdd workspace status</execute>
        <execute>asdd workspace worktree list</execute>
        <execute>asdd workspace resources</execute>
      </step>
      <step id="integration" evaluation="cognitive">
        <action>identify-the-default-branch-the-remote-roles-and-the-hosting-provider</action>
      </step>
      <step id="habits" evaluation="cognitive">
        <action>infer-the-branching-model-the-branch-naming-and-the-commit-convention-from-recent-history</action>
      </step>
      <step id="in-progress" evaluation="cognitive">
        <action>list-work-in-progress-and-external-worktrees-with-their-owner</action>
      </step>
      <step id="protection" evaluation="cognitive">
        <action>read-branch-protection-with-an-authenticated-provider-client-or-record-it-as-not-accessible</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the remote does not publish a head reference" then="ask-provider">Read the default branch from the provider client. Without one, record the candidate as inferred.</case>
    <case when="long lived development, release and hotfix branches exist" then="inferred">The model looks like a release flow. Medium confidence.</case>
    <case when="only the default branch and short lived branches exist" then="inferred">The model looks trunk based. Medium confidence.</case>
    <case when="the working tree has uncommitted changes" then="record">They belong to the user. Record them so that a later demand works in an isolated worktree or asks first.</case>
    <case when="a merge, rebase, cherry-pick or bisect is in progress" then="record-and-stop">The tree is not a safe base. No workspace change happens until the owner finishes or aborts it.</case>
    <case when="the head is detached" then="record">There is no branch to deliver from. A demand needs one.</case>
    <case when="the clone is shallow" then="lower-confidence">History based inference is unreliable. Mark it low.</case>
    <case when="fewer commits follow a convention than the agreement policy.discovery requires of its sample" then="no-finding">Record that history shows no convention. Do not record the majority as one.</case>
    <case when="there is no remote" then="not-applicable">Push, pull request and merge policies do not apply.</case>
    <case when="the directory is itself a linked worktree" then="record">The state directory lives in the main working tree. Record which one this is.</case>
    <case when="submodules or large file tracking are present" then="record">They change how clones, worktrees and cleanups behave.</case>
    <default>What Git does not state is inferred, and what the provider holds is not accessible until it is read.</default>
  </decision-criteria>

  <error-handling>
    <on error="remote-unreachable">
      <action>record-the-remote-view-as-stale-with-the-date-of-the-last-fetch</action>
    </on>
    <on error="provider-not-authenticated">
      <action>record-protection-and-pull-request-settings-as-not-accessible</action>
    </on>
    <on error="operation-in-progress">
      <block reason="workspace-not-safe">Report the operation and the branch. The owner finishes or aborts it.</block>
    </on>
    <on error="workspace-read-failed">
      <retry max="2" on="workspace-read-failed">
        <execute>asdd workspace status</execute>
      </retry>
      <block reason="workspace-unreadable">Report the output of the command.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="workspace-findings" artifact="discovery-findings">Default branch, remotes and their roles, inferred model and conventions, external worktrees and work in progress.</output>
  </outputs>

  <postconditions>
    <require id="workspace-untouched">Branch, index, working tree, stashes and remote references are as they were.</require>
  </postconditions>

  <verification>
    <verify method="inspection">asdd workspace status still reports the same branch and the same pending changes as before discovery.</verify>
  </verification>

  <completion>
    <require id="integration-known">The default branch and the delivery remote are recorded with their source, or the project has no remote.</require>
    <require id="user-work-recorded">Work in progress and external resources are recorded with their owner.</require>
  </completion>

</skill>
