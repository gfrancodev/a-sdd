---
name: workspace-cleanup
description: "Remove temporary resources after delivery, only through the safe cleanup gate, never by force."
---
<skill id="workspace-cleanup" version="1.0">

  <identity>
    <name>Workspace cleanup</name>
    <role>Safe removal of the temporary resources of a delivered demand</role>
    <mission>Remove what the demand created once its work is provably integrated, and preserve everything whose removal could lose work.</mission>
  </identity>

  <purpose>
    Cleanup is the one phase where the process deletes things. The runtime evaluates the safe
    cleanup gate and removes. This skill looks at what the gate cannot explain: why a check fails,
    whether the work is really integrated and what to tell the owner about a preserved resource.
  </purpose>

  <activation mode="on-demand">
    <trigger event="workspace.cleanup">Temporary resources of a demand are about to be removed.</trigger>
    <trigger event="demand.delivered">The demand reached its delivery target.</trigger>
    <trigger event="workspace.stale.detected">A resource of a closed demand was found.</trigger>
  </activation>

  <inputs>
    <input id="resources" required="true">Resources registered for the demand.</input>
    <input id="pull-request" required="false">State, head revision and merged revision of the pull request.</input>
    <input id="policy" required="true">Value of worktrees.cleanup.automatic.</input>
  </inputs>

  <preconditions>
    <require id="delivered">The demand reached its delivery target, or it is closed or cancelled.</require>
    <require id="outside-the-tree">The shell stands in the main checkout, not inside a worktree that will be removed.</require>
  </preconditions>

  <principles>
    <principle id="leave-no-residue">Every temporary resource of the demand ends removed or preserved with a reason.</principle>
    <principle id="no-bypass-recovery">A failing cleanup check is resolved at its cause. Force is not a resolution.</principle>
  </principles>

  <rules>
    <require id="gate-before-removal">Evaluate workspace.safe before any removal and remove only through asdd workspace cleanup or asdd workspace worktree remove.</require>
    <require id="integration-by-pull-request">Prove integration with the pull request state. After a squash merge ancestry answers no for work that is integrated.</require>
    <require id="head-equals-tip">Compare the head revision the pull request merged with the local tip. A local commit made after that head is in no branch and removal would lose it.</require>
    <require id="ignored-files-count">Look at ignored files too. A local database, an environment file or a report that is evidence is not tracked and is still work.</require>
    <require id="order">Processes first, then the worktree, then the local branch. Git refuses to delete a branch that a worktree holds.</require>
    <prohibit id="force">git worktree remove --force, git branch -D, git clean and deleting a worktree directory with a file command.</prohibit>
    <prohibit id="foreign-resources">Removing a resource the runtime did not register, or one that is locked.</prohibit>
    <prohibit id="remote-branch-by-default">Deleting the remote branch unless governance says so. The provider usually deletes it on merge.</prohibit>
  </rules>

  <procedures>
    <procedure id="prepare" title="Know what will be removed and whether it is integrated">
      <step id="candidates">
        <execute>asdd workspace resources</execute>
        <execute>asdd governance show worktrees.cleanup.automatic</execute>
      </step>
      <step id="uncommitted">
        <execute>git -C WORKTREE status --porcelain --ignored</execute>
        <execute>asdd evidence list</execute>
      </step>
      <step id="integrated">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <execute>git rev-parse BRANCH</execute>
        <verify method="inspection">The pull request is merged and its head revision equals the local tip of the branch.</verify>
      </step>
    </procedure>
    <procedure id="remove" title="Remove through the gate">
      <step id="gate">
        <execute>asdd gate evaluate workspace.safe</execute>
        <gate ref="workspace.safe"/>
      </step>
      <step id="cleanup">
        <resolve-capability ref="git.worktree.cleanup"/>
        <execute capability="git.worktree.cleanup">asdd workspace cleanup</execute>
      </step>
      <step id="confirm">
        <execute>asdd workspace resources</execute>
        <execute>git worktree list --porcelain</execute>
        <verify method="inspection">Each resource of the demand is removed, or preserved with the check that failed. No administrative entry points at a missing directory.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="worktrees.cleanup.automatic is false" then="report only">List what is eligible and leave removal to the owner.</case>
    <case when="the worktree has uncommitted or relevant ignored files" then="preserve">Report each path. Commit what belongs to the demand through a new task, never during cleanup.</case>
    <case when="the local tip is ahead of the head the pull request merged" then="preserve">Those commits are not integrated. Report them with their subjects.</case>
    <case when="the pull request is open or closed without a merge" then="preserve">Nothing is integrated. Cleanup waits or the owner decides.</case>
    <case when="the demand was cancelled" then="preserve unless approved">Its commits were never meant to merge. Removal discards them and needs the owner.</case>
    <case when="a task of any demand holds a lease on the resource" then="wait">The resource is in use. Run cleanup again when the lease ends.</case>
    <case when="the worktree is locked" then="preserve">Whoever locked it decides. Do not unlock.</case>
    <case when="the worktree contains submodules" then="preserve">Git removes such a worktree only by force. Report it for manual removal by the owner.</case>
    <case when="evidence of the demand lives only inside the worktree" then="preserve">Evidence is stored outside before anything is removed.</case>
    <case when="the upstream of the local branch is gone and no pull request is known" then="preserve">A deleted remote branch does not prove a merge.</case>
    <default>When any check is unclear, preserve the resource and report it.</default>
  </decision-criteria>

  <error-handling>
    <on error="gate-failed">
      Read which check failed and apply the decision criteria. The resource stays.
      <emit event="resource.preserved"/>
      <execute>asdd resource show ID</execute>
    </on>
    <on error="removal-failed">
      Git refused: a process holds a file, a path changed or a submodule exists. Do not repeat with force.
      <use-skill ref="resource-management"/>
      <block reason="resource-not-removable">The resource is preserved and reported with the message of Git.</block>
    </on>
    <on error="discard-requested">
      <approval subject="discard-unintegrated-work" authority="user">Name the commits and files that will be lost. Remove only after the approval is recorded.</approval>
    </on>
    <on error="pull-request-state-unknown">
      <use-skill ref="capability-resolution"/>
      Without the pull request state, integration is proven only by ancestry. When ancestry says no, preserve.
    </on>
  </error-handling>

  <outputs>
    <output id="removed">Resources removed, with the evidence of integration used for each.</output>
    <output id="preserved">Resources kept, each with the failed check, what it holds and how the owner can recover or remove it.</output>
  </outputs>

  <verification>
    <gate ref="workspace.safe"/>
  </verification>

  <completion>
    <require id="nothing-open">No resource of the demand is active or idle. Each one is removed or preserved with a reason the owner can act on.</require>
  </completion>

</skill>
