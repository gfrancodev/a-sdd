---
name: commit-management
description: "Create commits following the convention of the project: atomic, meaningful and traceable."
---
<skill id="commit-management" version="1.0">

  <identity>
    <name>Commit management</name>
    <role>Creation of the commits of a demand</role>
    <mission>Turn verified work into commits that hold one logical change each, follow the convention of the project and can be traced to their task.</mission>
  </identity>

  <purpose>
    A commit is the unit that review, revert and release tooling work with. This skill decides when
    to commit, what goes into each commit and what the message says. The runtime creates the commit
    and records its revision. The hooks of the project stay on.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.verified">A verified task is committed when the strategy is one commit per task.</trigger>
    <trigger event="delivery.started">Verified work that is still uncommitted is committed before delivery.</trigger>
    <trigger event="git.commit-message">A commit message was rejected by the convention check.</trigger>
  </activation>

  <inputs>
    <input id="strategy" required="true">Value of git.commits.strategy.</input>
    <input id="convention" required="true">Value of git.commits.convention.</input>
    <input id="task" required="true">Task specification: objective, write scope and identifier.</input>
  </inputs>

  <preconditions>
    <require id="verified">The work to commit passed its verification on the current tree.</require>
    <require id="own-branch">The current branch is the branch of the demand, not a protected branch.</require>
  </preconditions>

  <principles>
    <principle id="traceable-end-to-end">Each commit names the task it implements in the place the convention gives for references.</principle>
    <principle id="verify-before-complete">Only verified work is committed. A hook that rewrites files makes it unverified again.</principle>
  </principles>

  <rules>
    <require id="scope-only">Stage only paths inside the write scope of the task, one by one. Read the staged diff before committing.</require>
    <require id="one-change">One logical change per commit. Each commit builds and passes the checks alone, so that it can be reverted alone.</require>
    <require id="message-from-history">Take type vocabulary, scope names, language, tense, subject length and trailers from the convention and from recent history.</require>
    <require id="why-in-body">The subject says what changed. The body says why, when the diff does not show it. No list of files.</require>
    <require id="breaking-marker">Mark a breaking change the way the convention does. Release tooling derives the next version from it.</require>
    <require id="signing-kept">When the repository signs commits, the commit is signed. A session that cannot sign blocks.</require>
    <prohibit id="wildcard-add">git add with a dot, -A or --all, and git commit -a.</prohibit>
    <prohibit id="amend-published">Amending or squashing a commit that is on the remote. A correction is a new commit.</prohibit>
    <prohibit id="skip-markers">Markers that skip pipelines or hooks in the message.</prohibit>
    <prohibit id="harness-trailer">A co-author or generated-by trailer of the harness, unless governance allows it.</prohibit>
    <prohibit id="empty-commit">A commit without changes, created to trigger a pipeline or to mark progress.</prohibit>
  </rules>

  <procedures>
    <procedure id="commit" title="Commit verified work">
      <step id="read">
        <execute>asdd governance show git.commits.strategy</execute>
        <execute>asdd governance show git.commits.convention</execute>
        <execute>git log -n 20 --format=%s%n%b</execute>
      </step>
      <step id="stage">
        <execute>git status --porcelain</execute>
        <execute>git add -- PATH</execute>
        <execute>git diff --cached --stat</execute>
        <execute>git diff --cached --check</execute>
        <verify method="inspection">The staged diff holds only the change of the task: no file outside the write scope, no build output, no secret, no whitespace error.</verify>
      </step>
      <step id="message" evaluation="cognitive">
        <action evaluation="cognitive">write-subject-body-and-task-reference-in-the-convention-of-the-project</action>
      </step>
      <step id="create">
        <resolve-capability ref="task.commit"/>
        <execute capability="task.commit">asdd capability run task.commit</execute>
      </step>
      <step id="confirm">
        <execute>git log -1 --format=%H%n%B</execute>
        <execute>git status --porcelain</execute>
        <verify method="inspection">The commit exists with the intended message, and no path of the write scope is left modified by a hook.</verify>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the strategy is one commit per task" then="commit after task.verified">One commit for each verified task, before the next task starts.</case>
    <case when="the strategy is one commit per demand" then="commit at delivery">Keep the work uncommitted in the tree of the demand and commit once after the demand is verified.</case>
    <case when="the task mixes a refactor and a behaviour change" then="two commits">Refactor first, behaviour second. Each one passes the checks.</case>
    <case when="a hook rewrote files during the commit" then="verify again">Stage the rewritten files, run asdd task verify TASK and commit only after it passes.</case>
    <case when="the tree holds a change outside the write scope" then="leave unstaged">Do not commit it and do not discard it. Report it.</case>
    <case when="the last commit is wrong and git branch --remotes --contains HEAD is empty" then="amend">The commit is local and is the tip. Amending rewrites nothing shared.</case>
    <case when="a pushed commit is wrong" then="new commit">Fix forward or revert. Never amend.</case>
    <case when="the convention is only inferred from history" then="follow it">Use it and report it as inferred. Do not ask the owner for a commit style.</case>
    <case when="the pull request will be squash merged" then="care for the title">The commits of the branch disappear. The title of the pull request becomes the commit and must follow the convention.</case>
    <case when="nothing is staged after the review" then="no commit">Report that the task changed no file. That is not an error.</case>
    <default>Prefer the smaller commit that still passes the checks alone.</default>
  </decision-criteria>

  <error-handling>
    <on error="pre-commit-failed">
      The hook is a control. Fix what it reports, then verify and commit again.
      <use-skill ref="recovery"/>
    </on>
    <on error="commit-message-rejected">
      <retry max="2" on="commit-message-rejected">
        <action evaluation="cognitive">rewrite-the-message-to-satisfy-the-rule-the-check-names</action>
        <execute capability="task.commit">asdd capability run task.commit</execute>
      </retry>
    </on>
    <on error="secret-detected">
      <execute>git restore --staged -- PATH</execute>
      <use-skill ref="secrets-management"/>
      <block reason="secret-in-change">A secret value is in the change. It is removed at its source before any commit.</block>
    </on>
    <on error="signing-failed">
      <block reason="signing-unavailable">The repository requires signed commits and this session has no usable key. Never disable signing.</block>
    </on>
    <on error="identity-missing">
      <block reason="git-identity-missing">Git has no author identity. The owner sets it. The agent never writes user.name or user.email.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="commits" artifact="evidence-register">Revision and subject of each commit, bound to its task.</output>
  </outputs>

  <postconditions>
    <require id="tree-clean">No verified change of the demand is left uncommitted when delivery starts.</require>
    <require id="evidence-current">The committed tree equals the tree that was verified.</require>
  </postconditions>

  <completion>
    <require id="recorded">Every commit of the demand passed the hooks of the project and is recorded by the runtime.</require>
  </completion>

</skill>
