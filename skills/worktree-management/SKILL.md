---
name: worktree-management
description: "Create, register and reuse isolated worktrees for demands and parallel tasks."
---
<skill id="worktree-management" version="1.0">

  <identity>
    <name>Worktree management</name>
    <role>Isolation of demands and parallel tasks in registered worktrees</role>
    <mission>Give work an isolated tree only when isolation pays for itself, always registered by the runtime and ready to run the checks of the project.</mission>
  </identity>

  <purpose>
    A worktree keeps a demand away from the main checkout and from other demands. It also costs
    disk, a dependency install and an integration step. This skill decides between the current
    workspace, an existing worktree and a new one, and makes a new one usable.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.before-start" condition="worktree-isolation-enabled">Governance asks for an isolated worktree for the demand.</trigger>
    <trigger event="task.before-delegate">A delegated task may need its own tree.</trigger>
    <trigger event="worktree.created">A new worktree must be provisioned before work starts.</trigger>
  </activation>

  <inputs>
    <input id="strategy" required="true">Value of worktrees.strategy.</input>
    <input id="demand" required="true">Complexity of the demand, its branch and the write scopes of the tasks that run in parallel.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">An idle worktree of the same demand is reused before a new one is created.</principle>
    <principle id="leave-no-residue">A worktree the runtime does not know can never be cleaned automatically.</principle>
  </principles>

  <rules>
    <require id="runtime-creates">Create with asdd workspace worktree create. It validates name, branch and path, registers the resource and binds it to the demand.</require>
    <require id="provision-before-work">A new worktree has no ignored files: no installed dependencies, no build output, no local configuration. Provision it before the first check, or every check fails for the wrong reason.</require>
    <require id="work-inside">Run every command of the demand from inside its worktree. A command run from the main checkout verifies the wrong tree.</require>
    <require id="shared-machine">Worktrees share ports, databases, caches and container names. Two that run the same service at once need different values.</require>
    <prohibit id="manual-worktree">git worktree add, move or remove run by hand.</prohibit>
    <prohibit id="copy-secrets">Copying environment files or credentials from the main checkout into a worktree.</prohibit>
    <prohibit id="touch-locks">Locking a worktree or unlocking one that somebody locked.</prohibit>
    <prohibit id="nested-worktree">A worktree inside the tracked tree of the repository. Linters, watchers and test runners would read it twice.</prohibit>
  </rules>

  <procedures>
    <procedure id="decide" title="Choose the current workspace, an existing worktree or a new one">
      <step id="read">
        <execute>asdd governance show worktrees.strategy</execute>
        <execute>asdd workspace worktree list</execute>
        <execute>git worktree list --porcelain</execute>
      </step>
      <step id="choose" evaluation="cognitive">
        <action evaluation="cognitive">choose-the-workspace-with-the-decision-criteria</action>
      </step>
    </procedure>
    <procedure id="create" title="Create and prepare a worktree" when="worktree-isolation-enabled">
      <step id="create">
        <resolve-capability ref="git.worktree.create"/>
        <execute capability="git.worktree.create">asdd workspace worktree create</execute>
      </step>
      <step id="confirm">
        <execute>asdd workspace resources</execute>
        <verify method="inspection">The worktree is listed as active for the demand, on the branch of the demand and outside the tracked tree.</verify>
      </step>
      <step id="provision">
        <resolve-capability ref="workspace.provision"/>
        <execute capability="workspace.provision">asdd capability run workspace.provision</execute>
        <execute>git submodule status</execute>
      </step>
      <step id="state-visible">
        <execute>asdd status</execute>
        <verify method="inspection">Run inside the worktree, the runtime reports the same active demand as in the main checkout.</verify>
        <checkpoint/>
      </step>
    </procedure>
    <procedure id="isolate-delegation" title="Give a delegated task its own tree">
      <step id="scope">
        <when condition="delegation-beneficial">
          <use-skill ref="concurrency-management"/>
          <execute capability="git.worktree.create">asdd workspace worktree create</execute>
        </when>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the strategy is never" then="current workspace">Work on the branch of the demand in the main checkout, one demand at a time.</case>
    <case when="a trivial or small isolated change and the strategy is not always" then="current workspace">Creating and provisioning a tree costs more than the change.</case>
    <case when="complexity M or larger, or the strategy is always or per-demand" then="one worktree per demand">All tasks of the demand share it and run in dependency order.</case>
    <case when="another demand or the user holds the main checkout" then="one worktree per demand">Even for a small change. Never stash their work to make room.</case>
    <case when="an urgent fix arrives while another demand is active" then="isolated worktree">Cut it from the base of the fix. The active demand stays untouched.</case>
    <case when="delegated tasks with disjoint write scopes" then="one worktree per delegated task">Each agent writes only in its tree. Integration order belongs to concurrency management.</case>
    <case when="tasks that depend strongly on each other" then="same worktree">Run them in sequence. Separate trees would force a merge between every step.</case>
    <case when="a delegated agent only reads or reviews" then="no worktree">Read access to the tree under review is enough.</case>
    <case when="an idle or preserved worktree of this demand exists" then="reuse">Return to it. Provision again only when its dependencies are stale.</case>
    <case when="a worktree on the branch exists that the runtime does not list" then="leave it">It belongs to the user. Do not use it, do not adopt it, report it.</case>
    <default>Stay in the current workspace unless isolation protects work of somebody or lets tasks run in parallel.</default>
  </decision-criteria>

  <error-handling>
    <on error="branch-already-checked-out">
      Git allows a branch in one worktree only. Find where it is checked out.
      <execute>git worktree list --porcelain</execute>
      <block reason="branch-held-elsewhere">The branch of the demand is checked out in a tree the demand does not own.</block>
    </on>
    <on error="worktree-limit-reached">
      <use-skill ref="workspace-cleanup"/>
    </on>
    <on error="provision-failed">
      <use-skill ref="capability-resolution"/>
      <block reason="worktree-not-provisioned">The checks of the project cannot run in the new tree.</block>
    </on>
    <on error="creation-interrupted">
      A directory without a registration, or a registration without a directory. Let the runtime reconcile. Never delete the directory by hand.
      <execute>asdd workspace status</execute>
    </on>
    <on error="state-not-visible">
      <block reason="runtime-state-not-visible">The runtime does not see the demand from inside the worktree. Evidence recorded there would not belong to it.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="worktree" artifact="resource-register">Path, branch and owning demand of the worktree, registered by the runtime.</output>
  </outputs>

  <postconditions>
    <require id="usable">The verification hooks of the project run inside the worktree.</require>
    <require id="left-to-cleanup">Removal is left to workspace cleanup and its gate.</require>
  </postconditions>

  <completion>
    <require id="registered">Every worktree the demand uses is listed by asdd workspace resources.</require>
  </completion>

</skill>
