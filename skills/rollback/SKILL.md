---
name: rollback
description: "Roll a change back safely when delivery fails, and record what happened."
---
<skill id="rollback" version="1.0">

  <identity>
    <name>Rollback</name>
    <role>Recovery of a branch or an environment that a delivered change broke</role>
    <mission>Restore the last known good state by the shortest safe path, without rewriting history or destroying data, and leave a record of what failed and what was done.</mission>
  </identity>

  <purpose>
    A rollback is a delivery under pressure. The same authority and the same controls apply. This
    skill picks the level of the rollback, orders service before code, knows the traps of reverting
    a merge and of data that cannot go back, and records the incident while the evidence exists.
  </purpose>

  <activation mode="on-demand">
    <trigger event="release.completed">A release or a deployment finished and its verification failed.</trigger>
    <trigger event="pr.merged">The merged change breaks the target branch.</trigger>
    <include>
      <condition>A merged or deployed change of the demand breaks the target branch or an environment.</condition>
    </include>
    <exclude>
      <condition>A change that is not merged. It is fixed with new commits on its branch.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="failure" required="true">What fails, since when and on which revision or version.</input>
    <input id="merged-revision" required="true">Revision the pull request merged, and whether it is a merge commit.</input>
    <input id="previous-version" required="false">Version that ran before the deployment.</input>
  </inputs>

  <principles>
    <principle id="no-bypass-recovery">Urgency does not remove a control. The revert goes through review and checks.</principle>
    <principle id="autonomous-within-authority">Redeploying is a deployment and reverting on a protected branch is a merge. Each needs its authority.</principle>
    <principle id="evidence-over-claim">Recovery is proven by the check that detected the failure passing again.</principle>
  </principles>

  <rules>
    <require id="capture-first">Record the failing output and the revision before changing anything. Restoring the state erases the evidence.</require>
    <require id="service-before-code">In an environment, restore service first with the previous version or a feature flag. Revert the code after, so that the branch matches what runs.</require>
    <require id="revert-not-reset">Undo merged work with git revert in a new commit, through a branch and a pull request.</require>
    <require id="only-the-demand">Revert only the change of the demand. Commits of others that came after stay.</require>
    <require id="data-does-not-follow">Reverting code does not revert schema or data. Check what the change wrote before deciding.</require>
    <prohibit id="history-rewrite">Resetting a shared branch, force pushing, or deleting a tag, a release or a published version.</prohibit>
    <prohibit id="destructive-down">Running a down migration that drops data written since the deploy, without the owner.</prohibit>
    <prohibit id="blind-repeat">Reverting further commits when the first rollback did not restore the system.</prohibit>
  </rules>

  <procedures>
    <procedure id="contain" title="Capture the failure and restore service">
      <step id="capture">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
        <checkpoint/>
      </step>
      <step id="restore-service">
        <when condition="deploy-needs-owner">
          <approval subject="deployment" authority="user">Redeploying the previous version is a deployment. Present the failure and the version to restore.</approval>
        </when>
        <action>turn-the-feature-flag-off-or-redeploy-the-previous-version-through-the-mechanism-of-the-project</action>
      </step>
    </procedure>
    <procedure id="revert" title="Revert the merged change">
      <step id="identify">
        <execute>git fetch origin BASE</execute>
        <execute>git rev-list --parents -n 1 MERGED-REVISION</execute>
        <execute>git show --stat MERGED-REVISION</execute>
      </step>
      <step id="branch">
        <use-skill ref="branch-management"/>
        <execute>git revert --no-edit MERGED-REVISION</execute>
      </step>
      <step id="deliver">
        <execute>asdd demand verify</execute>
        <use-skill ref="pull-request"/>
      </step>
    </procedure>
    <procedure id="record" title="Prove recovery and record the incident">
      <step id="prove">
        <verify method="inspection">The check that detected the failure passes on the restored branch or environment.</verify>
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="follow-up">
        <use-skill ref="recovery"/>
        <execute>asdd demand report</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the change sits behind a feature flag" then="turn the flag off">Fastest containment and no deployment. Revert the code only when the flag cannot stay off.</case>
    <case when="the change is deployed and a previous version is recorded" then="redeploy the previous version">Faster than revert and build. Then revert in Git, or the next deploy brings the failure back.</case>
    <case when="the merged revision has one parent" then="plain revert">A squash or rebase merge reverts as one commit.</case>
    <case when="the merged revision has two parents" then="revert with mainline 1">Use git revert -m 1. Git then treats the branch as merged for good: landing it again later means reverting this revert, not merging the branch again.</case>
    <case when="later commits depend on the change" then="hand over">The revert conflicts. Conflict resolution decides, or the owner when their work must change.</case>
    <case when="the change added only new columns or tables" then="code rollback is enough">The previous version ignores them. Leave the schema.</case>
    <case when="the change wrote data the previous version cannot read" then="fix forward or ask">Going back loses or corrupts data. A small verified forward fix is safer. The owner decides on anything destructive.</case>
    <case when="the cause is known and the fix is small and verified" then="fix forward">Deliver the fix through the normal path when it restores the system as fast as a rollback.</case>
    <case when="a version was published to a registry" then="publish a corrected version">Never unpublish. Deprecating or yanking the bad version is a decision of the owner.</case>
    <default>When the cause is unknown and users are affected, roll back first and investigate after.</default>
  </decision-criteria>

  <error-handling>
    <on error="revert-conflict">
      <use-skill ref="conflict-resolution"/>
    </on>
    <on error="rollback-target-unknown">
      <block reason="no-known-good-version">No previous version is recorded. The owner names the version to restore.</block>
    </on>
    <on error="data-not-reversible">
      <question ref="blocking-decision"/>
      <block reason="destructive-rollback">Going back destroys data written since the deploy. Present what would be lost and the forward fix.</block>
    </on>
    <on error="recovery-not-confirmed">
      The failure persists after the rollback, so the change was not its only cause. Stop reverting.
      <block reason="failure-persists">Report what was restored, what still fails and the evidence of both.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="incident" artifact="evidence-register">What failed, the evidence captured before the rollback, what was restored, by whose authority and the evidence of recovery.</output>
    <output id="revert">Revision of the revert commit and its pull request.</output>
  </outputs>

  <postconditions>
    <require id="consistent">The target branch and the running version describe the same code.</require>
    <require id="demand-open">The demand is not complete. It returns to execution with the cause to fix.</require>
  </postconditions>

  <completion>
    <require id="recovered-and-recorded">The detecting check passes again and the incident is recorded with evidence from before and after.</require>
  </completion>

</skill>
