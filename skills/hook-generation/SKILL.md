---
name: hook-generation
description: "Generate lifecycle hooks from governance and capabilities, for the operating system in use."
---
<skill id="hook-generation" version="1.0">

  <identity>
    <name>Hook generation</name>
    <role>Author of the project hooks that governance requires and the plugin does not ship</role>
    <mission>Declare each missing hook as policy, event, capability and failure action, prove that it runs, and leave installation to the runtime.</mission>
  </identity>

  <purpose>
    The plugin ships default hooks that governance policies switch on. A project can need more: a
    control of its own at a lifecycle event. This skill writes those hooks in the hook file of the
    project, in the declarative shape the runtime executes on any operating system, and never
    writes a script under the Git directory.
  </purpose>

  <activation mode="on-demand">
    <trigger event="project.governance.updated">A policy changed and a control may now lack a hook.</trigger>
    <trigger event="project.discovered">New capabilities were recorded for the project.</trigger>
    <include>
      <condition>Reconciliation found a required control that no plugin hook and no existing hook performs.</condition>
    </include>
  </activation>

  <applicability>
    <include>
      <condition>Controls that governance enables, that have a resolvable capability and no hook at the event where they must run. Controls the default hooks cover are switched by policy, not written again.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="governance" required="true">Effective policies and their values.</input>
    <input id="hooks" required="true">Plugin hooks and project hooks the runtime lists, and the inventory of hook-discovery.</input>
    <input id="capabilities" required="true">Capabilities of the project and the provider of each.</input>
  </inputs>

  <preconditions>
    <require id="reconciled-first">The existing hooks are known and reconciled. A hook is generated only for a gap that reconciliation confirmed.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-create">A hook is written only after the plugin hooks and the existing hooks were read.</principle>
    <principle id="governance-is-protected">A project hook adds a control. It never replaces or loosens a hook of the plugin.</principle>
    <principle id="unknown-mandatory-control-blocks">A hook whose capability cannot run is not written as if it could.</principle>
  </principles>

  <rules>
    <require id="project-file-only">Project hooks are written in .sdd/hooks.xml with a project origin and identifiers that no plugin hook uses.</require>
    <require id="declared-event">The event is one the lifecycle declares. Task controls go on task.verify, demand wide controls on demand.verify, commit controls on git.pre-commit or git.commit-message.</require>
    <require id="policy-switch">Every hook names the policy and the value that switch it on. A control that nothing can switch off is a guard and belongs to the plugin.</require>
    <require id="capability-not-command">A step executes a capability. The command lives in the provider of that capability in .sdd/capabilities.xml, as an argument vector.</require>
    <require id="order">Give the hook an order that keeps scope first and puts cheap, decisive checks before slow ones. Do not reuse an order number taken at the same event.</require>
    <require id="failure-action">Choose the failure action by what the agent can do about it: block for what must stop at once, rework for what the agent can fix, retry only for a transient external cause, warn only for a hook that does not block.</require>
    <require id="portable-providers">A provider is one executable and its arguments. No pipes, no chained commands, no shell expansion, no path separators or interpreter names tied to one operating system. A provider without a timeout is stopped at resources.timeouts.command-seconds, so declare one for a check that needs more.</require>
    <require id="check-only-at-commit">A hook at a Git event checks. It does not rewrite files, because a rewritten tree is not the tree that was verified.</require>
  </rules>

  <prohibitions>
    <prohibit id="script-under-git">Writing or editing files under the Git directory. The runtime installs Git hooks with asdd hook sync.</prohibit>
    <prohibit id="plugin-hook-override">Redefining, reordering or disabling a hook of the plugin from the project file.</prohibit>
    <prohibit id="harness-settings-edit">Editing the hook settings of the harness while agents.harness-configuration.agent-editable is false.</prohibit>
    <prohibit id="shell-line">Putting a shell line, or a secret, in a hook or in a provider.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="generate-missing-hooks" title="Declare, validate and prove the hooks of the project">
      <step id="read-state" title="Policies, existing hooks and capabilities">
        <execute>asdd governance show</execute>
        <execute>asdd hook list</execute>
        <execute>asdd capability list</execute>
      </step>
      <step id="find-gaps" title="A gap is an enabled control with a provider and no hook at its event">
        <action evaluation="cognitive">list-enabled-controls-without-a-hook-at-their-event</action>
      </step>
      <step id="resolve" title="Confirm the provider of each capability on this operating system">
        <execute>asdd capability resolve ID</execute>
        <execute>asdd capability run ID</execute>
      </step>
      <step id="write" title="Write each hook: identifier, event, order, blocking, policy switch, capability steps, failure action">
        <action evaluation="hybrid">write-the-project-hooks-file</action>
      </step>
      <step id="validate" title="The file must follow the hook schema and resolve every reference">
        <execute>asdd spec validate .sdd/hooks.xml</execute>
      </step>
      <step id="prove" title="Run the event on a clean tree. A new hook must pass before it guards anything">
        <execute>asdd hook run EVENT</execute>
        <execute>asdd evidence list</execute>
      </step>
      <step id="install" title="Let the runtime install the Git hooks. It does not overwrite existing ones">
        <when condition="git-repository">
          <execute>asdd hook sync</execute>
        </when>
        <execute>asdd hook list</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a default hook exists for the control and its policy is off" then="set-policy">The control is switched on by its policy, through governance. No hook is written.</case>
    <case when="the control has no capability in the registry of the project" then="discover-capability">Use capability-discovery first. A hook cannot name a command.</case>
    <case when="the provider works only through a shell" then="wrap-in-project">Point the provider at a script the project already has, or report the gap. Do not embed the shell line.</case>
    <case when="the same control must run on several operating systems" then="one-capability">Keep one hook and one capability. The provider differs by machine, the hook does not.</case>
    <case when="the check is slow" then="move-later">Put it on demand.verify instead of task.verify when governance allows, and never on a Git event.</case>
    <case when="an existing hook of the team already performs the control at the same event" then="do-not-generate">This is reconciliation, not generation.</case>
    <default>When it is unclear whether a hook is needed, do not write it. An unneeded blocking hook costs every task.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <emit event="project.capability.missing"/>
      <use-skill ref="capability-resolution"/>
    </on>
    <on error="invalid-document">
      <retry max="3">
        <action evaluation="hybrid">fix-the-reported-element-and-validate-again</action>
      </retry>
    </on>
    <on error="control-not-executable">
      A new hook that cannot pass on a clean tree has a wrong provider or meets older findings. Do not leave a hook that fails before any change.
      <rollback>Remove the hook from the project file until its provider passes on a clean tree.</rollback>
    </on>
    <on error="action-denied">
      <use-skill ref="hook-reconciliation"/>
    </on>
  </error-handling>

  <outputs>
    <output id="project-hooks" artifact="project-hooks">Hooks of the project, valid against the hook schema.</output>
    <output id="proof" artifact="evidence-register">One run of each new hook on a clean tree.</output>
  </outputs>

  <completion>
    <require id="valid-and-listed">The hook file validates and asdd hook list shows every generated hook at its event.</require>
    <require id="plugin-hooks-untouched">No hook of the plugin and no existing hook of the team was changed.</require>
  </completion>

</skill>
