---
name: ci-cd
description: "Work with the pipelines of the project: read results, fix failures and keep local and remote checks aligned."
---
<skill id="ci-cd" version="1.0">

  <identity>
    <name>Pipelines</name>
    <role>Reading and repair of the remote checks of a delivery</role>
    <mission>Get the required remote checks green on the proposed revision by fixing causes, and close every gap between what runs locally and what runs remotely.</mission>
  </identity>

  <purpose>
    The pipeline is part of the contract of the project. A red check is evidence, a green check on
    another revision is not. This skill classifies a failure before reacting, reproduces it with
    the capabilities of the project and treats local green with remote red as a defect of the
    local checks.
  </purpose>

  <activation mode="on-demand">
    <trigger event="delivery.after-push">Remote checks start for the pushed revision.</trigger>
    <trigger event="pr.checks.failed">Remote checks of the pull request failed.</trigger>
    <include>
      <condition>A task changes a pipeline definition of the project.</condition>
    </include>
  </activation>

  <inputs>
    <input id="revision" required="true">Head revision of the pushed branch.</input>
    <input id="checks" required="true">Checks the provider reports, which are required and their state.</input>
    <input id="capabilities" required="true">Commands the project resolved for format, lint, type checking, build and tests.</input>
  </inputs>

  <principles>
    <principle id="no-bypass-recovery">A failing check is fixed at its cause. Rerunning until green is not a fix.</principle>
    <principle id="evidence-over-claim">Only a result for the current head counts.</principle>
  </principles>

  <rules>
    <require id="same-revision">Compare the revision of the run with git rev-parse HEAD before reading its result. A green run of an earlier push proves nothing.</require>
    <require id="classify-before-fixing">Decide whether the failure comes from the change, existed on the base, is intermittent or is infrastructure. Each class has a different answer.</require>
    <require id="reproduce-locally">Reproduce a failure of the change with the capability of the project before pushing a fix. Each push costs a full run.</require>
    <require id="required-only-gates">Only required checks gate the delivery. An optional check that fails is reported, not chased.</require>
    <require id="summarize-logs">Quote the failing lines. Pipeline logs can echo secrets and never enter evidence or descriptions whole.</require>
    <prohibit id="weaken-pipeline">Removing a job, allowing it to fail, narrowing its triggers, lowering a threshold or skipping a test to make the pipeline pass.</prohibit>
    <prohibit id="skip-markers">Skip markers in commit messages and empty commits pushed to trigger a run.</prohibit>
    <prohibit id="speculative-push">Pushing an unverified guess to see whether the pipeline accepts it.</prohibit>
    <prohibit id="pipeline-permissions">Changing permissions, secrets or runners of the pipeline.</prohibit>
  </rules>

  <procedures>
    <procedure id="read" title="Read the checks of the current head">
      <step id="status">
        <execute>git rev-parse HEAD</execute>
        <resolve-capability ref="git.pr.status"/>
        <execute capability="git.pr.status">asdd capability run git.pr.status</execute>
      </step>
      <step id="gate">
        <execute>asdd gate evaluate delivery.checks-passed</execute>
        <gate ref="delivery.checks-passed"/>
      </step>
    </procedure>
    <procedure id="repair" title="Fix a failed check">
      <step id="classify" evaluation="cognitive">
        <action evaluation="cognitive">read-the-failing-step-and-its-last-lines-from-the-provider</action>
        <action evaluation="cognitive">compare-with-the-last-run-of-the-same-check-on-the-base-branch</action>
      </step>
      <step id="reproduce">
        <execute>asdd capability list</execute>
        <execute>asdd capability run ID</execute>
      </step>
      <step id="fix">
        <use-skill ref="recovery"/>
        <execute>asdd demand verify</execute>
        <use-skill ref="commit-management"/>
        <execute>asdd hook run delivery.before-push</execute>
        <execute>git push origin BRANCH</execute>
      </step>
    </procedure>
    <procedure id="align" title="Close the gap between local and remote checks">
      <step id="compare" evaluation="cognitive">
        <action evaluation="cognitive">compare-each-pipeline-command-with-the-capability-that-should-match-it</action>
        <execute>asdd capability resolve ID</execute>
      </step>
      <step id="reconcile">
        <execute>asdd discover --scope project</execute>
        <execute>asdd governance drift</execute>
        <when condition="governance-drifted">
          <use-skill ref="governance-drift"/>
        </when>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the failure reproduces locally on the branch of the demand" then="rework">The change caused it. Fix, verify, commit, push once.</case>
    <case when="the same check fails on the last run of the base branch" then="record">It existed before the demand. Record technical debt. When the check is required, the delivery waits for the owner.</case>
    <case when="the check passes on a rerun with no change" then="one rerun, then record">Rerun the failed job once when the provider allows it. Record the intermittent test as technical debt. A second failure is a real failure.</case>
    <case when="the runner, the network or a quota failed" then="bounded retry">Rerun twice at most. Then block with the message of the provider.</case>
    <case when="local checks pass and the remote check fails" then="align">The local check is not the same check. Look for a different tool version, a clean checkout, a missing untracked file, a case sensitive file system, a service container or an environment variable.</case>
    <case when="the pipeline runs a check that has no local capability" then="reconcile">Discovery missed a command. Run discovery again so that the check runs before the push next time.</case>
    <case when="a required check never starts" then="block">A path filter or a draft state keeps it from running and the provider waits forever. Report it. Do not bypass.</case>
    <case when="the demand must change a pipeline definition" then="inside scope only">Change it only when a task specifies it, and never in a way that reduces what the pipeline checks.</case>
    <case when="checks are still running" then="wait">Read again at a bounded interval. Do not push meanwhile.</case>
    <default>Treat an unclear result as a failure of the change until the base is shown to fail the same way.</default>
  </decision-criteria>

  <error-handling>
    <on error="checks-failed">
      <emit event="pr.checks.failed"/>
      <retry max="3" on="checks-failed">
        <recover policy="policy.recovery">Classify, reproduce, fix the cause, verify and push once.</recover>
      </retry>
      <block reason="remote-checks-failing">The attempts are used up. Report the check, its class and what was tried.</block>
    </on>
    <on error="infrastructure-failure">
      <block reason="pipeline-unavailable">The pipeline cannot run. Nothing in the change can fix it.</block>
    </on>
    <on error="logs-unavailable">
      <block reason="pipeline-logs-not-readable">The session cannot read the failing output. The owner provides the failing lines or the access.</block>
    </on>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
    </on>
  </error-handling>

  <outputs>
    <output id="checks" artifact="evidence-register">State of each required check for the head revision.</output>
    <output id="gaps">Checks that run remotely without a local capability, and failures recorded as existing before the demand.</output>
  </outputs>

  <verification>
    <gate ref="delivery.checks-passed"/>
  </verification>

  <completion>
    <require id="green-on-head">Every required check passed for the current head, with no control weakened to get there.</require>
  </completion>

</skill>
