---
name: hook-reconciliation
description: "Reconcile plugin hooks with existing hooks so that nothing is duplicated or overwritten."
---
<skill id="hook-reconciliation" version="1.0">

  <identity>
    <name>Hook reconciliation</name>
    <role>Arbiter between the hooks a project already has and the hooks governance needs</role>
    <mission>Make each control run once per event, by the tool the team already trusts, without changing a hook the agent does not own.</mission>
  </identity>

  <purpose>
    After discovery there are two sets of hooks: the ones the team installed and the ones the
    plugin switches on. This skill compares them event by event and decides, for every control,
    whether the existing hook is adopted, complemented or improved, in that order.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.discovered">Existing hooks were found during bootstrap.</trigger>
    <trigger event="project.drift-detected">Hooks of the project changed since the last reconciliation.</trigger>
    <trigger event="project.governance.updated">A policy that switches a hook changed.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Every project during bootstrap, before the governance gate, and again whenever hooks or hook policies change.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="inventory" required="true">The inventory of hook-discovery: source, owner, events, command, capability, blocking, file changes, activity.</input>
    <input id="plugin-hooks" required="true">Hooks the runtime lists with the policy that switches each.</input>
    <input id="governance" required="true">Effective policies, including quality.conventions.source.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">Existing hooks are adopted, complemented or improved, in that order.</principle>
    <principle id="reuse-before-install">The tool an existing hook already runs becomes the provider of the capability.</principle>
    <principle id="governance-is-protected">A conflict between a hook and a policy is settled by the authority of the policy.</principle>
    <principle id="no-bypass-recovery">An existing hook that fails is repaired or reported, never skipped.</principle>
  </principles>

  <rules>
    <require id="compare-by-event-and-capability">Two hooks are duplicates only when they perform the same capability at the same lifecycle event. The same control at task.verify and at git.pre-commit is two controls.</require>
    <require id="adopt-as-provider">When an existing hook already performs a capability, register its command as the provider of that capability in .sdd/capabilities.xml. One run then serves the team and produces evidence.</require>
    <require id="complement-not-replace">When the existing hook is weaker than governance requires, leave it and let the plugin hook cover the difference at its own event.</require>
    <require id="stricter-stays">An existing hook stricter than governance stays as it is.</require>
    <require id="chain-through-the-manager">When a hook manager or a hooks path owns the Git hooks, the call to the runtime is added through the configuration of that manager. That edits a file of the team and needs the owner. Hook settings of the harness change only when agents.harness-configuration.agent-editable is true.</require>
    <require id="fix-before-commit">Where an existing commit hook rewrites files, the same fixer runs during task verification, so that the commit hook finds nothing to change.</require>
    <require id="byte-identical">Every existing hook file is identical before and after, unless a recorded decision of the owner says otherwise.</require>
  </rules>

  <prohibitions>
    <prohibit id="overwrite">Overwriting, deleting, renaming or disabling an existing hook, or changing the hooks path.</prohibit>
    <prohibit id="skip-hooks">Committing or pushing with hook verification skipped because an existing hook is slow or failing.</prohibit>
    <prohibit id="double-run">Leaving two tools performing the same capability at the same event.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="reconcile" title="Reconcile existing hooks with plugin hooks">
      <step id="inventory" title="Know the existing hooks">
        <use-skill ref="hook-discovery"/>
      </step>
      <step id="plugin-view" title="Know the plugin hooks, their policies and the providers behind them">
        <execute>asdd hook list</execute>
        <execute>asdd capability list</execute>
        <execute>asdd governance show</execute>
      </step>
      <step id="matrix" title="One row per lifecycle event and capability: existing hook, plugin hook, both or none">
        <action evaluation="cognitive">classify-each-row-as-adopt-complement-improve-conflict-or-gap</action>
      </step>
      <step id="adopt" title="Register existing commands as providers and confirm they resolve">
        <action evaluation="hybrid">write-adopted-providers-in-the-project-capabilities-file</action>
        <execute>asdd spec validate .sdd/capabilities.xml</execute>
        <execute>asdd capability resolve ID</execute>
      </step>
      <step id="gaps" title="A required control that nothing performs is generated">
        <use-skill ref="hook-generation"/>
      </step>
      <step id="install" title="The runtime installs its Git hooks where no hook exists and reports where one does">
        <when condition="git-repository">
          <execute>asdd hook sync</execute>
        </when>
      </step>
      <step id="prove" title="Run the commit event on a clean tree and check that each capability ran once">
        <execute>asdd hook run git.pre-commit</execute>
        <execute>asdd evidence list</execute>
        <verify method="inspection">Compare every existing hook file with its content before reconciliation.</verify>
      </step>
      <step id="confirm">
        <gate ref="governance.ready"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="an existing hook and a plugin hook perform the same capability at the same event" then="adopt">Keep the existing tool as the provider and let one hook run it.</case>
    <case when="the existing hook checks only staged files and the policy covers the task" then="complement">Both stay. They run at different events with different scope.</case>
    <case when="the existing hook enforces a convention that differs from a policy" then="conflict">With quality.conventions.source set to project the hook wins and the policy value follows it through governance. Otherwise the owner decides.</case>
    <case when="the existing hook is declared and inactive" then="report">Report it. Activating a hook of the team is a decision of the team.</case>
    <case when="the existing hook fails on a clean tree" then="report">It failed before the demand. Record it and ask the owner. It is not bypassed.</case>
    <case when="the existing hook is external to the repository" then="respect">It belongs to the user or the organization. Work with it and change nothing.</case>
    <case when="asdd hook sync reports that a hook already occupies an event" then="chain">Propose the one line the manager needs to call the runtime and ask before editing.</case>
    <case when="the harness cannot run a hook at an event" then="degrade">The runtime still runs the control at verification. Record what the harness cannot enforce.</case>
    <default>When a hook cannot be classified, preserve it and treat its event as occupied.</default>
  </decision-criteria>

  <error-handling>
    <on error="approval-required">
      An existing hook or manager owns the event. Nothing was overwritten. Chain through the manager with approval.
      <question ref="governance-gaps"/>
    </on>
    <on error="governance-conflict">
      <emit event="governance.conflicting"/>
      <use-skill ref="governance-reconciliation"/>
    </on>
    <on error="control-not-executable">
      An existing hook cannot run, for a missing tool or a broken script, and stops every commit. It is reported, not bypassed.
      <use-skill ref="technical-debt"/>
      <question ref="blocking-decision"/>
    </on>
  </error-handling>

  <outputs>
    <output id="reconciliation">For each event and capability: adopt, complement, improve, conflict or gap, with the reason.</output>
    <output id="providers" artifact="project-capabilities">Existing commands registered as providers.</output>
  </outputs>

  <verification>
    <gate ref="governance.ready"/>
    <criterion id="single-run">Each capability runs once per lifecycle event.</criterion>
    <criterion id="existing-untouched">No existing hook changed without a recorded decision.</criterion>
  </verification>

  <completion>
    <require id="every-row-decided">Every event and capability pair has a decision, and every conflict is resolved or waits for its authority.</require>
  </completion>

</skill>
