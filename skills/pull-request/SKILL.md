---
name: pull-request
description: "Open and drive a pull request: description with evidence, checks, reviews and merge policy."
---
<skill id="pull-request" version="1.0">

  <identity>
    <name>Pull request</name>
    <role>Proposal of a verified demand for review and its path to the merge</role>
    <mission>Open one pull request per demand with a description a reviewer can trust, and drive it through checks, review and merge within the authority governance gives.</mission>
  </identity>

  <purpose>
    The pull request is where the work leaves the machine. Pushing, creating and merging are
    external actions. This skill knows the order, what the description must carry, how to react to
    each state of the pull request and where the agent stops and the owner decides.
  </purpose>

  <activation mode="on-demand">
    <trigger event="pr.before-create" condition="pull-request-required">A verified demand is about to be proposed.</trigger>
    <trigger event="pr.approval.pending">The pull request waits for a human.</trigger>
    <trigger event="pr.rejected">Review or checks rejected the pull request.</trigger>
    <trigger event="pr.before-merge">The pull request is about to be merged.</trigger>
  </activation>

  <inputs>
    <input id="demand" required="true">Objective, acceptance criteria, branch, base branch and evidence of the demand on the revision to deliver.</input>
    <input id="authority" required="true">Values of git.push.agent-allowed, git.merge.agent-allowed and engineering.delivery-target.</input>
  </inputs>

  <preconditions>
    <require id="verified" gate="all-original-objectives-validated">The demand is verified on the revision to push.</require>
    <require id="committed">The tree is clean and every commit passed the hooks.</require>
  </preconditions>

  <principles>
    <principle id="implementation-is-not-delivery">An open pull request is delivered only when the delivery target of the project says so.</principle>
    <principle id="evidence-over-claim">The description cites evidence the runtime recorded, on the revision that is proposed.</principle>
  </principles>

  <rules>
    <require id="check-before-create">Ask the provider whether the branch already has a pull request before creating one. A resumed session must not open a second.</require>
    <require id="explicit-base">Target the base branch of the demand. The provider defaults to the default branch, which is wrong in a model with a development branch.</require>
    <require id="description-content">Fill the pull request template of the repository when one exists, keeping its sections. State what changed and why, how each acceptance criterion was proven, what was not done, the risk and how to roll back.</require>
    <require id="title-is-a-commit">Write the title in the commit convention. A squash merge turns it into the commit subject.</require>
    <require id="current-head">Read checks and approvals for the current head. A new push makes earlier results stale and may dismiss an approval.</require>
    <prohibit id="bypass">Merging over failing or pending required checks, administrator merge, dismissing a review or disabling branch protection.</prohibit>
    <prohibit id="raw-output">Pasting logs, absolute local paths or anything that may hold a secret into the description. Summarize.</prohibit>
    <prohibit id="silent-resolve">Marking a review thread resolved without a commit or an answer that addresses it.</prohibit>
  </rules>

  <procedures>
    <procedure id="open" title="Publish the branch and open the pull request">
      <step id="push">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <execute>asdd governance show git.push.agent-allowed</execute>
        <execute>asdd hook run delivery.before-push</execute>
        <execute>git push --set-upstream origin BRANCH</execute>
        <gate ref="delivery.reviewable"/>
      </step>
      <step id="create">
        <execute>asdd demand report</execute>
        <action evaluation="cognitive">write-title-and-description-from-the-template-the-objective-and-the-evidence</action>
        <execute>asdd hook run pr.before-create</execute>
        <resolve-capability ref="git.pr.create"/>
        <execute capability="git.pr.create">asdd capability run git.pr.create</execute>
        <verify method="inspection">The provider reports one open pull request for the branch, against the base branch of the demand.</verify>
        <execute>asdd demand advance</execute>
      </step>
    </procedure>
    <procedure id="drive" title="Follow the pull request to its target state">
      <step id="read">
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <execute>asdd governance show engineering.delivery-target</execute>
      </step>
      <step id="checks-and-review">
        <use-skill ref="ci-cd"/>
        <gate ref="delivery.checks-passed"/>
        <action evaluation="cognitive">answer-each-review-comment-with-a-commit-or-a-reason</action>
        <gate ref="delivery.approved"/>
        <execute>asdd demand advance</execute>
      </step>
    </procedure>
    <procedure id="merge" title="Merge under the merge policy">
      <step id="authority">
        <execute>asdd hook run pr.before-merge</execute>
        <when condition="merge-needs-owner">
          <approval subject="merge" authority="user">The owner merges or authorizes the merge. Present the state of checks and reviews.</approval>
        </when>
        <gate ref="delivery.merge-authorized"/>
        <action>merge-through-the-git-provider-with-the-merge-method-the-project-uses</action>
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
        <verify method="inspection">The provider reports the pull request as merged and gives the merged revision.</verify>
        <use-skill ref="branch-synchronization"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the delivery target is ready for review" then="stop after opening">The demand is delivered once the pull request is open. Do not wait for the merge and do not merge.</case>
    <case when="the pull request conflicts with its base" then="hand over">Emit the conflict event. Conflict resolution decides.</case>
    <case when="a review asks for a change inside the approved scope" then="rework">Change, verify the demand again, push, answer the comment with the commit.</case>
    <case when="a review asks for a change outside the approved scope" then="change control">Do not implement it in this pull request without an approved change.</case>
    <case when="a human approval is pending and the target is merged or later" then="checkpoint and wait">Emit the approval pending event and block the demand with that reason. Never ask for a bypass.</case>
    <case when="a human closed the pull request without merging" then="ask">Do not reopen and do not open another. The owner decides what happens to the demand.</case>
    <default>When the state of the pull request is unclear, read it again from the provider and act only on what it reports.</default>
  </decision-criteria>

  <error-handling>
    <on error="push-rejected">
      The remote branch has commits the local branch lacks. Fetch and read them. Never force.
      <use-skill ref="branch-synchronization"/>
    </on>
    <on error="conflict-detected">
      <emit event="pr.conflict.detected"/>
      <use-skill ref="conflict-resolution"/>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <block reason="no-pull-request-provider">No provider creates or reads pull requests in this project, or it is not authenticated.</block>
    </on>
    <on error="approval-pending">
      <emit event="pr.approval.pending"/>
      <checkpoint/>
      <execute>asdd demand block --reason REASON</execute>
    </on>
    <on error="merge-refused">
      <block reason="branch-protection">The provider refused the merge. Report the unmet rule. A protection is never worked around.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="pull-request" artifact="evidence-register">Identifier and address of the pull request, its head revision and, after the merge, the merged revision.</output>
  </outputs>

  <completion>
    <require id="target-reached">The pull request is in the state the delivery target requires, read from the provider for the current head.</require>
  </completion>

</skill>
