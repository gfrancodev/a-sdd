---
name: governance-drift
description: "Detect that the project changed in a way that invalidates what was discovered and reconcile again."
---
<skill id="governance-drift" version="1.0">

  <identity>
    <name>Governance drift</name>
    <role>Repair of a governance that no longer describes the project</role>
    <mission>Bring findings, capabilities and policies back in line with the project, updating facts alone and leaving decisions to their authority.</mission>
  </identity>

  <purpose>
    A project keeps changing after it was recognized: a linter is replaced, a pipeline moves, a
    branch is renamed. The runtime detects it by comparing fingerprints. This skill reads what
    changed, rediscovers only that, and separates a new fact, which it records, from a change
    that contradicts an approved decision, which it takes to the owner.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.drift-detected">What was discovered no longer matches the project.</trigger>
    <trigger event="project.changed">Files that governance was derived from changed.</trigger>
    <trigger condition="governance-drifted">The fingerprint of the project is not current.</trigger>
    <include>
      <condition>A control fails in a way that suggests its command or its tool changed.</condition>
    </include>
  </activation>

  <inputs>
    <input id="drift-report" required="true">Output of asdd governance drift: the changed sources and the findings derived from them.</input>
    <input id="effective-governance" required="true">Effective governance with the status of each policy.</input>
    <input id="active-demand" required="false">The demand in progress, whose evidence may depend on a capability that changed.</input>
  </inputs>

  <principles>
    <principle id="governance-is-protected">A changed file never rewrites a confirmed or delegated policy.</principle>
    <principle id="evidence-over-claim">Evidence produced by a capability that changed no longer proves anything.</principle>
    <principle id="no-bypass-recovery">A control that lost its tool is restored or reported, never dropped.</principle>
  </principles>

  <rules>
    <require id="measure-first">Start with asdd governance drift. Do not rediscover on a suspicion.</require>
    <require id="targeted-rediscovery">Rediscover only the scope whose sources changed. A changed project file does not repeat the machine scope.</require>
    <require id="facts-update-alone">A value with status detected follows the project. Update it without asking.</require>
    <require id="decisions-need-authority">A change that contradicts a confirmed or delegated policy is a conflict. The owner decides which one yields.</require>
    <require id="revalidate-capabilities">Run again every provider whose source changed before any hook depends on it.</require>
    <require id="invalidate-evidence">In an active demand, verify again the tasks whose evidence came from a provider that changed.</require>
    <require id="external-settings">Branch protection, required checks and organization rules change without any file changing. Read them again before a push, a merge or a deploy.</require>
  </rules>

  <prohibitions>
    <prohibit id="stale-governance">Continuing a demand on governance the runtime reports as drifted.</prohibit>
    <prohibit id="full-bootstrap">Repeating the whole bootstrap or the answered questions because one source changed.</prohibit>
    <prohibit id="silent-control-loss">Letting a control disappear because its tool was removed from the project.</prohibit>
    <prohibit id="rewrite-approved-scope">Changing the approved specification of the active demand to fit the new state.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="reconcile-drift" title="Reconcile governance with a changed project" when="governance-drifted">
      <step id="measure">
        <execute>asdd governance drift</execute>
      </step>
      <step id="classify" evaluation="cognitive">
        <action>sort-each-changed-source-into-new-fact-or-contradiction-of-a-decision</action>
      </step>
      <step id="rediscover">
        <execute>asdd discover --scope project</execute>
        <use-skill ref="capability-discovery"/>
      </step>
      <step id="reconcile">
        <use-skill ref="governance-reconciliation"/>
        <when condition="critical-governance-gap">
          <use-skill ref="governance-refinement"/>
        </when>
      </step>
      <step id="hooks">
        <use-skill ref="hook-reconciliation"/>
        <execute>asdd governance compile</execute>
        <execute>asdd gate evaluate governance.ready</execute>
        <gate ref="governance.ready"/>
      </step>
      <step id="evidence" evaluation="cognitive">
        <action>list-the-tasks-of-the-active-demand-whose-evidence-used-a-changed-provider</action>
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="confirm">
        <execute>asdd governance drift</execute>
        <verify method="inspection">The runtime reports a current fingerprint.</verify>
        <checkpoint/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a test, lint, format or build tool was replaced" then="update-capabilities">Rediscover, prove the new provider and keep the policy that requires the control.</case>
    <case when="a command or a script changed" then="revalidate">Run the provider again. The policy does not change.</case>
    <case when="a pull request template, labels or owners file changed" then="update-reference">A fact. Record it.</case>
    <case when="the default branch or the branching model changed" then="reassess">Policies that name branches are affected. Detected ones follow. Confirmed ones go to the owner.</case>
    <case when="branch protection or required checks became stricter" then="update-restrictions">Record the restriction. The stricter side holds at once.</case>
    <case when="the change contradicts a confirmed or delegated policy" then="conflict">Keep the decision in force, record the conflict and ask its authority.</case>
    <case when="a tool the project now requires is not installed" then="check-environment">Run the doctor and follow the provisioning policy.</case>
    <case when="rediscovery yields the same findings" then="refresh-only">The change was not material. The fingerprint is renewed and nothing else happens.</case>
    <case when="the active demand itself changed the source" then="expected">Reconcile after its task is verified. A change that weakens a control needs the authority of that policy.</case>
    <case when="context.discovery.refresh is manual" then="report-and-wait">Report the drift and what it invalidates. Rediscover when the owner asks. Controls whose provider changed still cannot prove anything.</case>
    <case when="the project has no recorded fingerprint" then="bootstrap">Nothing can be compared. That is a bootstrap, not drift.</case>
    <default>When it is unclear whether a change is a fact or a decision, treat it as a decision.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-lost">
      <emit event="project.capability.missing"/>
      <use-skill ref="capability-resolution"/>
    </on>
    <on error="decision-contradicted">
      <emit event="governance.conflicting"/>
      <block reason="governance-conflict">Report the policy, the decision on record and the change that contradicts it, with a recommendation.</block>
    </on>
    <on error="rediscovery-failed">
      <retry max="2" on="rediscovery-failed">
        <execute>asdd discover --scope project</execute>
      </retry>
      <block reason="discovery-failed">The governance stays drifted. No demand advances on it.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="reconciled-governance" artifact="project-governance">Governance compiled on the current fingerprint, with facts updated and conflicts recorded.</output>
  </outputs>

  <verification>
    <gate ref="governance.ready"/>
  </verification>

  <completion>
    <require id="fingerprint-current">asdd governance drift reports no changed source.</require>
    <require id="conflicts-with-owner">Every contradiction of a decision is recorded and with its authority.</require>
  </completion>

</skill>
