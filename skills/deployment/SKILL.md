---
name: deployment
description: "Deploy under the deployment policy: environments, approvals, verification after deploy."
---
<skill id="deployment" version="1.0">

  <identity>
    <name>Deployment</name>
    <role>Delivery of a merged change to a running environment</role>
    <mission>Put the merged revision in the target environment through the mechanism of the project, with the authority governance gives, and prove that it runs healthy.</mission>
  </identity>

  <purpose>
    A finished pipeline is not a healthy deployment. This skill makes sure that what is deployed is
    the merged revision, that a way back exists before the change goes out, and that the running
    system was observed after the deploy instead of assumed.
  </purpose>

  <activation mode="on-demand">
    <trigger event="pr.merged">The change is in the target branch and the delivery target may include a deployment.</trigger>
    <include>
      <condition>The delivery target of the project is deployed, or the demand asks for a deployment.</condition>
    </include>
    <exclude>
      <condition>A delivery target that ends at review or at the merge.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="authority" required="true">Values of deployment.agent-allowed and engineering.delivery-target.</input>
    <input id="merged-revision" required="true">Revision the pull request reports as merged.</input>
    <input id="environments" required="true">Environments of the project, their order and how each one is deployed.</input>
  </inputs>

  <preconditions>
    <require id="merged">The delivery state is merged and remote checks passed on the merged revision.</require>
    <require id="way-back">The version running now is recorded. Without it there is no rollback target.</require>
  </preconditions>

  <principles>
    <principle id="implementation-is-not-delivery">When the target is deployed, the demand is not complete at the merge.</principle>
    <principle id="evidence-over-claim">Health after the deploy is observed and recorded, not inferred from a green pipeline.</principle>
    <principle id="secrets-stay-outside-context">Check that a secret exists in the environment by its name. Its value is never read.</principle>
  </principles>

  <rules>
    <require id="mechanism-of-the-project">Deploy through the pipeline or the tool the project uses. When the pipeline deploys on merge, observe it. Never deploy by hand around it.</require>
    <require id="artifact-of-the-revision">Confirm that the artifact to deploy was built from the merged revision, not from a working tree.</require>
    <require id="lowest-first">Follow the order of the environments. Nothing reaches production without passing the environment before it.</require>
    <require id="compatible-rollout">During the rollout old and new versions run together. Migrations and contracts must work with both.</require>
    <require id="one-at-a-time">Check for a deployment in progress in the environment before starting another.</require>
    <require id="check-before-repeat">On resume, read which version runs before triggering anything. A deployment is not repeated because its result is unknown.</require>
    <prohibit id="unauthorized-deploy">Applying infrastructure, restarting services or running a migration in an environment without the authority of governance or the owner.</prohibit>
    <prohibit id="assumed-health">Recording a deployment as verified without an observation of the running system.</prohibit>
  </rules>

  <procedures>
    <procedure id="prepare" title="Know what goes out and how to come back">
      <step id="target">
        <execute>asdd governance show engineering.delivery-target</execute>
        <execute>asdd governance show deployment.agent-allowed</execute>
        <execute>git rev-parse origin/BASE</execute>
      </step>
      <step id="readiness" evaluation="cognitive">
        <action evaluation="cognitive">record-the-running-version-and-the-rollback-path</action>
        <action evaluation="cognitive">read-the-plan-or-diff-of-the-deployment-tool-without-applying-it</action>
        <use-skill ref="data-governance"/>
      </step>
    </procedure>
    <procedure id="deploy" title="Deploy under the policy">
      <step id="authority">
        <when condition="deploy-needs-owner">
          <approval subject="deployment" authority="user">The owner deploys or authorizes it. Present the revision, the environment, the plan and the way back.</approval>
        </when>
        <execute>asdd gate evaluate delivery.deploy-authorized</execute>
        <gate ref="delivery.deploy-authorized"/>
      </step>
      <step id="run">
        <checkpoint/>
        <action>deploy-through-the-mechanism-of-the-project-to-the-next-environment-in-order</action>
      </step>
    </procedure>
    <procedure id="verify-after" title="Prove the running system">
      <step id="health" evaluation="cognitive">
        <verify method="inspection">The environment reports the merged revision as the running version on every instance.</verify>
        <verify method="inspection">Health checks and smoke tests of the project pass, and error rate and latency stay at their level from before the deploy during the observation window.</verify>
        <use-skill ref="observability"/>
      </step>
      <step id="record">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
        <execute>asdd demand advance</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the delivery target is merged or earlier" then="do not deploy">The demand does not include a deployment.</case>
    <case when="the pipeline deploys on merge" then="observe">Follow the run and go to verification after it. Do not trigger a second deployment.</case>
    <case when="governance reserves the deployment" then="prepare and hand over">Give the owner the plan, the revision and the way back. Verify after the owner deploys.</case>
    <case when="a migration does not work with the version that is running" then="block">It needs a strategy in steps, approved before any deploy.</case>
    <case when="the rollout stops with some instances on the new version" then="contain">Do not push the rollout forward. Hand over to rollback with the state of each instance.</case>
    <case when="verification after the deploy fails" then="roll back">Rollback acts on the criteria authorized beforehand.</case>
    <case when="the session cannot observe the environment" then="do not claim">Attest only what was observed. When the target is deployed, block until somebody with access confirms.</case>
    <case when="a freeze or a deployment window applies" then="wait">Record the window. Block with that reason.</case>
    <default>When authority, target or way back is unclear, do not deploy.</default>
  </decision-criteria>

  <error-handling>
    <on error="deploy-failed">
      The mechanism reported a failure. Read the state of the environment before anything else: it may be half changed.
      <use-skill ref="rollback"/>
    </on>
    <on error="verification-after-deploy-failed">
      <use-skill ref="rollback"/>
    </on>
    <on error="deployment-in-progress">
      <block reason="environment-busy">Another deployment runs in the environment. Wait for it. Do not cancel it.</block>
    </on>
    <on error="environment-unreachable">
      <block reason="environment-not-observable">The state of the environment cannot be read, so neither a deploy nor its health can be proven.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="deployment" artifact="evidence-register">Environment, deployed revision, previous version, who authorized it and what was observed after.</output>
  </outputs>

  <verification>
    <gate ref="delivery.deploy-authorized"/>
    <gate ref="demand.delivery-satisfied"/>
  </verification>

  <completion>
    <require id="running-and-observed">The target environment runs the merged revision and its health after the deploy is recorded as evidence.</require>
  </completion>

</skill>
