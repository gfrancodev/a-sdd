---
name: branch-synchronization
description: "Keep branches current by fetching and fast forwarding, without unexpected merges or rebases."
---
<skill id="branch-synchronization" version="1.0">

  <identity>
    <name>Branch synchronization</name>
    <role>Safe update of local branches from their remotes</role>
    <mission>Keep the main branches equal to their remotes by fetch and fast forward, and preserve every branch that cannot be fast forwarded.</mission>
  </identity>

  <purpose>
    Being current never justifies a merge, a rebase or a reset that nobody asked for. The runtime
    fast forwards what is safe. This skill judges every branch the runtime left alone and decides
    when the branch of the demand must take in a base that moved.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.before-start">The base branch must be current before the demand branches from it.</trigger>
    <trigger event="pr.before-create">The branch of the demand is compared with its base before it is proposed.</trigger>
    <trigger event="pr.before-merge">Divergence and conflicts are checked on the revision to merge.</trigger>
    <trigger event="pr.after-merge">Local main branches take in the merged revision.</trigger>
  </activation>

  <inputs>
    <input id="branches" required="true">Value of git.protected-branches and the base branch of the demand.</input>
    <input id="pull-request" required="false">State and merged revision of the pull request, after a merge.</input>
  </inputs>

  <rules>
    <require id="fetch-then-fast-forward">Synchronize with asdd workspace sync. It fetches, prunes stale remote references and fast forwards only.</require>
    <require id="judge-the-rest">Classify every branch the runtime did not fast forward with the decision criteria before anything else touches it.</require>
    <require id="pull-request-is-truth">After a squash or rebase merge the commits of the demand are not ancestors of the target. Read integration from the pull request state, never from ancestry.</require>
    <require id="reverify-after-update">Taking the base into the branch of the demand creates a new revision. Its evidence is stale until asdd demand verify runs again.</require>
    <prohibit id="pull">git pull, git merge without --ff-only and git rebase as a way to get current.</prohibit>
    <prohibit id="reset-to-remote">Resetting a local branch to its remote to make them equal. Local commits are preserved and reported.</prohibit>
    <prohibit id="rebase-published">Rebasing a branch that is on the remote. It needs a force push that governance denies.</prohibit>
  </rules>

  <procedures>
    <procedure id="synchronize" title="Fast forward what is safe and judge the rest">
      <step id="run">
        <resolve-capability ref="git.branch.synchronize"/>
        <execute capability="git.branch.synchronize">asdd workspace sync</execute>
      </step>
      <step id="classify">
        <execute>git for-each-ref --format="%(refname:short) %(upstream:short) %(upstream:track)" refs/heads</execute>
        <execute>git worktree list --porcelain</execute>
        <action evaluation="cognitive">classify-each-branch-that-is-not-current-with-the-decision-criteria</action>
      </step>
      <step id="confirm">
        <execute>git rev-list --left-right --count BRANCH...origin/BRANCH</execute>
        <verify method="inspection">Every protected branch prints 0 0, or it is reported as preserved with its reason.</verify>
      </step>
    </procedure>
    <procedure id="check-base" title="Compare the branch of the demand with its base">
      <step id="contained">
        <execute>git merge-base --is-ancestor origin/BASE HEAD</execute>
        <verify method="inspection">Exit code 0 means the branch already contains the base. Nothing else to do.</verify>
      </step>
      <step id="predict">
        <execute>git merge-tree --write-tree --name-only HEAD origin/BASE</execute>
        <verify method="inspection">Exit code 1 lists the files that would conflict. The command touches neither the index nor the tree.</verify>
      </step>
      <step id="decide" evaluation="cognitive">
        <action evaluation="cognitive">decide-whether-the-branch-must-take-in-the-base-now</action>
      </step>
    </procedure>
    <procedure id="after-merge" title="Synchronize after the pull request merged">
      <step id="confirm-merge">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
      </step>
      <step id="update">
        <execute capability="git.branch.synchronize">asdd workspace sync</execute>
        <execute>git merge-base --is-ancestor MERGED-REVISION origin/BASE</execute>
        <verify method="inspection">The local base branch contains the revision the pull request reports as merged.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the local branch is behind its remote" then="fast forward">The runtime already did it. Nothing else.</case>
    <case when="the local branch equals its remote" then="none">No action.</case>
    <case when="the local branch is ahead of its remote" then="preserve">Keep the commits. On a protected branch report them: they must leave through a branch and a pull request.</case>
    <case when="local and remote diverged" then="block">Never merge, rebase or reset a protected branch to reconcile it. Report both tips and the commits on each side.</case>
    <case when="the worktree of the branch has uncommitted changes" then="skip">Do not update it. The fast forward would move the branch under uncommitted work, or fail where it touches a changed file. Report the branch as not synchronized.</case>
    <case when="the branch is checked out in another worktree" then="coordinate">Git refuses to move it from here. It is synchronized from that worktree, when it is clean and no task holds a lease on it.</case>
    <case when="the upstream is gone" then="leave to cleanup">The remote branch was deleted, usually after a merge. Workspace cleanup checks the pull request before the local branch goes.</case>
    <case when="the base moved and no conflict is predicted" then="update only when required">Take the base in when the provider requires a current branch or a check needs the new base code. Merge the base in, then verify again.</case>
    <case when="the base moved and conflicts are predicted" then="hand over">Conflict resolution decides, and only when authorized.</case>
    <case when="the pull request was squash merged" then="trust the pull request">The local branch looks ahead and unmerged. That is expected. Never merge it into the target to make ancestry agree.</case>
    <default>Preserve the branch as it is and report its state.</default>
  </decision-criteria>

  <error-handling>
    <on error="fetch-failed">
      <retry max="2" on="fetch-failed">
        <execute capability="git.branch.synchronize">asdd workspace sync</execute>
      </retry>
      Before a merge, an unreachable remote blocks: the comparison would use stale references. At other moments record that the synchronization did not run and continue.
      <block reason="remote-unreachable">The state of the target branch is unknown.</block>
    </on>
    <on error="conflict-predicted">
      <emit event="pr.conflict.detected"/>
      <use-skill ref="conflict-resolution"/>
    </on>
    <on error="merge-tree-unsupported">
      Git older than 2.38 has no --write-tree mode. Do not start a real merge to find out. Report that conflicts could not be predicted and read them from the pull request after the push.
    </on>
    <on error="branch-diverged">
      <block reason="branch-diverged">A protected branch has local commits the remote does not have and remote commits the local branch does not have.</block>
    </on>
    <on error="merge-not-confirmed">
      The pull request does not report a merge. Do not treat the branch of the demand as integrated and do not start cleanup.
      <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
    </on>
  </error-handling>

  <outputs>
    <output id="synchronization">For each branch: fast forwarded, already current, or preserved with the reason.</output>
  </outputs>

  <postconditions>
    <require id="no-surprise">No merge commit, rebase or reset happened on a branch that was only meant to get current.</require>
    <require id="reported">Every branch left behind or ahead is reported with both revisions.</require>
  </postconditions>

  <completion>
    <require id="main-current">Every protected branch equals its remote or is reported as preserved.</require>
  </completion>

</skill>
