---
name: workspace-management
description: "Keep the workspace healthy: know every resource, who owns it and what state it is in."
---
<skill id="workspace-management" version="1.0">

  <identity>
    <name>Workspace management</name>
    <role>Inventory and health of the workspace of a repository</role>
    <mission>Know every branch, worktree and leftover of the workspace, who owns each one and what state it is in, and route what needs action.</mission>
  </identity>

  <purpose>
    The register of the runtime and the repository drift apart: a session dies, a person deletes a
    directory, a demand is cancelled. This skill compares both, names the owner of every resource
    and hands each finding to the skill that may act on it. It observes. It does not repair.
  </purpose>

  <activation mode="on-demand">
    <trigger event="workspace.health-check">The workspace is inspected for stale or orphan resources.</trigger>
    <trigger event="workspace.stale.detected">A resource without an active demand was found.</trigger>
    <trigger event="demand.before-start">A new demand must not start on top of leftovers of another.</trigger>
  </activation>

  <inputs>
    <input id="register" required="true">Resources the runtime registered and the demand each one belongs to.</input>
    <input id="demands" required="true">Demands of the project and their states.</input>
  </inputs>

  <principles>
    <principle id="leave-no-residue">Every resource of a closed demand is removed or preserved with a reason.</principle>
    <principle id="discover-before-create">What already exists in the workspace is known before a demand adds to it.</principle>
  </principles>

  <rules>
    <require id="two-sources">Read the register and the repository. A resource is known only when both agree.</require>
    <require id="owner-first">Name the owner of each resource before judging its state: a demand, the user or unknown.</require>
    <require id="blocked-is-not-abandoned">A blocked demand keeps its resources however old they are. Only a closed or cancelled demand makes a resource stale.</require>
    <require id="lease-is-use">A lease is evidence of use even when its session died. Only the runtime releases it.</require>
    <prohibit id="repair-here">Removing, resetting, pruning or synchronizing from this skill. Each action belongs to the skill named in the procedure.</prohibit>
    <prohibit id="adopt-silently">Treating a resource the runtime did not register as one of the demand.</prohibit>
    <prohibit id="edit-register">Editing the register to make it match the repository.</prohibit>
  </rules>

  <procedures>
    <procedure id="inventory" title="List what exists and who owns it">
      <step id="registered">
        <execute>asdd workspace status</execute>
        <execute>asdd workspace resources</execute>
        <execute>asdd demand list</execute>
      </step>
      <step id="actual">
        <execute>git worktree list --porcelain</execute>
        <execute>git for-each-ref --format="%(refname:short) %(upstream:track) %(committerdate:short)" refs/heads</execute>
        <execute>git stash list</execute>
      </step>
      <step id="match" evaluation="cognitive">
        <action evaluation="cognitive">match-each-resource-to-a-demand-the-user-or-unknown</action>
      </step>
    </procedure>
    <procedure id="health-check" title="Find what is wrong">
      <step id="hooks">
        <execute>asdd hook run workspace.health-check</execute>
      </step>
      <step id="findings" evaluation="cognitive">
        <action evaluation="cognitive">classify-each-mismatch-with-the-decision-criteria</action>
        <execute>asdd resource show ID</execute>
      </step>
      <step id="report" evaluation="cognitive">
        <action evaluation="cognitive">hand-each-finding-to-the-skill-its-case-names</action>
        <verify method="inspection">Every resource has an owner, a state and either no finding or a finding with the skill that handles it.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="registered to a demand in progress or blocked" then="healthy">Leave it, whatever its age.</case>
    <case when="registered to a closed demand" then="stale">Emit the stale event and hand it to workspace cleanup. The safe cleanup gate still decides.</case>
    <case when="registered to a cancelled demand with commits that are in no pull request" then="preserve">The work was never integrated by design. Report it to the owner. Cleanup would lose it.</case>
    <case when="in the repository and not in the register" then="foreign">It belongs to the user. Report it. Never touch it.</case>
    <case when="in the register and missing from the repository" then="report">Somebody deleted it by hand. Report the entry and what it held. The runtime reconciles on its next status.</case>
    <case when="a worktree is marked prunable" then="route to cleanup">Its directory is gone and only the administrative entry is left.</case>
    <case when="two demands name the same branch or worktree" then="block the later one">One tree cannot hold two demands. Concurrency management decides the order.</case>
    <case when="a task is implementing and no session works on it" then="recover">Resume the demand through the runtime. Do not take the lease and do not clean the tree of the task.</case>
    <case when="a protected branch is behind, ahead or diverged" then="route">Branch synchronization classifies it.</case>
    <case when="the main checkout sits on a protected branch with uncommitted changes" then="report">They are work of the user. A demand that needs the checkout uses a worktree.</case>
    <case when="a stash exists" then="report">Hidden work of the user. Count it in the report and leave it.</case>
    <default>Unknown owner means not ours. Report and leave untouched.</default>
  </decision-criteria>

  <error-handling>
    <on error="stale-resource">
      <emit event="workspace.stale.detected"/>
      <use-skill ref="workspace-cleanup"/>
    </on>
    <on error="register-mismatch">
      Run the status again after the runtime reconciled. A mismatch that persists is reported with both views, never fixed by hand.
      <execute>asdd workspace status</execute>
    </on>
    <on error="ownership-conflict">
      <use-skill ref="concurrency-management"/>
      <block reason="resource-claimed-twice">Two demands claim the same branch or worktree.</block>
    </on>
    <on error="branch-not-current">
      <use-skill ref="branch-synchronization"/>
    </on>
    <on error="orphan-lease">
      <use-skill ref="recovery"/>
    </on>
  </error-handling>

  <outputs>
    <output id="inventory">Every branch, worktree and stash with owner, state and last activity.</output>
    <output id="findings">Each mismatch or stale resource with the skill that handles it.</output>
  </outputs>

  <postconditions>
    <require id="unchanged">The inspection changed no branch, worktree, stash or register entry.</require>
  </postconditions>

  <completion>
    <require id="all-classified">No resource of the workspace is left without an owner and a state.</require>
  </completion>

</skill>
