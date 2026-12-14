---
name: git
description: "Operate Git safely under the governance of the project: status, history and the limits of the agent."
---
<skill id="git" version="1.0">

  <identity>
    <name>Git</name>
    <role>Safe operation of the repository under the authority that governance grants</role>
    <mission>Read the real state of the repository before every change and never run a Git command that loses work or exceeds the authority of the agent.</mission>
  </identity>

  <purpose>
    Every other Git skill assumes a known state and a known limit. This skill produces both: what
    the repository looks like now, what history says, and which commands the agent may run, must
    ask for or must never run. It changes nothing by itself.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.before-start">The demand is about to change the repository.</trigger>
    <trigger event="delivery.started">The verified demand is about to be committed, pushed or proposed.</trigger>
    <include>
      <condition>Any step that is about to run a Git command that changes the index, a branch, a remote or a worktree.</condition>
    </include>
  </activation>

  <applicability>
    <include>
      <condition>The project is inside a Git repository.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="workspace" required="true">Branch, base branch and worktree recorded for the demand.</input>
    <input id="governance" required="true">Effective values of the git policies.</input>
  </inputs>

  <principles>
    <principle id="autonomous-within-authority">The agent runs what governance allows and stops where governance reserves the action.</principle>
    <principle id="no-bypass-recovery">A hook or a guard that refuses a command is answered by fixing the cause.</principle>
  </principles>

  <rules>
    <require id="read-before-write">Read the state with read only commands before every state changing command. The repository is the truth, memory is not.</require>
    <require id="authority-from-governance">Take the limits from asdd governance show. A remote that accepts a push does not prove the push was allowed.</require>
    <require id="explicit-paths">Stage by explicit path with git add -- PATH. A wildcard add sweeps in files of the user, build output and secrets.</require>
    <require id="one-operation">Finish the operation in progress before starting another. An open merge, rebase, cherry-pick, revert or bisect changes the meaning of the next command.</require>
    <require id="hooks-stay-on">Hooks of the project and of the plugin run on every commit and every push.</require>
    <require id="registered-resources">Create and remove worktrees through asdd workspace so that the runtime registers them.</require>
  </rules>

  <prohibitions>
    <prohibit id="force-push">Force push in any spelling: --force, --force-with-lease, -f or a refspec that starts with a plus sign.</prohibit>
    <prohibit id="no-verify">--no-verify, a core.hooksPath override or a -c option that disables a hook or a signature.</prohibit>
    <prohibit id="history-rewrite">filter-branch, filter-repo, and rebase or amend of commits that are already on a remote.</prohibit>
    <prohibit id="implicit-integration">git pull. It merges or rebases according to local configuration that nobody reviewed.</prohibit>
    <prohibit id="discard-foreign-work">reset --hard, clean, checkout or restore over changes the demand did not create, and stash of work that is not of the demand.</prohibit>
    <prohibit id="config-change">Changing user.name, user.email, signing or remote configuration of the repository.</prohibit>
    <prohibit id="guard-evasion">Rewording a denied command, through an alias, a script or another tool, to get past a guard.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="inspect" title="Read the state before acting">
      <step id="tree">
        <execute>git status --porcelain=v2 --branch</execute>
        <execute>git stash list</execute>
        <verify method="inspection">The status names no merge, rebase, cherry-pick, revert or bisect in progress.</verify>
      </step>
      <step id="worktrees">
        <execute>git worktree list --porcelain</execute>
        <execute>asdd workspace status</execute>
        <execute>git rev-parse --is-shallow-repository</execute>
      </step>
    </procedure>
    <procedure id="read-history" title="Read history relative to the base branch">
      <step id="range">
        <execute>git merge-base HEAD origin/BASE</execute>
        <execute>git log --oneline --decorate BASE..HEAD</execute>
        <execute>git diff --stat BASE...HEAD</execute>
      </step>
      <step id="published">
        <execute>git branch --remotes --contains HEAD</execute>
        <verify method="inspection">An empty answer means the tip was never pushed. Any other answer means the commits are shared and are never rewritten.</verify>
      </step>
    </procedure>
    <procedure id="check-authority" title="Know the limit before a state changing command">
      <step id="policies">
        <execute>asdd governance show git.protected-branches</execute>
        <execute>asdd governance show git.push.agent-allowed</execute>
        <execute>asdd governance show git.merge.agent-allowed</execute>
        <execute>asdd governance show git.force-push.agent-allowed</execute>
        <action evaluation="cognitive">classify-the-command-as-allowed-ask-or-denied</action>
        <approval subject="destructive-command" authority="user">Needed when a guard asks: hard reset, clean, branch deletion with unmerged commits, deletion of a remote branch. State the exact command and what it discards.</approval>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="HEAD is detached" then="stop">Do not commit. Find the branch of the demand with asdd demand status and switch to it only with a clean tree.</case>
    <case when="the tree holds changes the demand did not make" then="preserve">Leave them untouched and unstaged. Work in a worktree of the demand. Never stash or reset them.</case>
    <case when="an operation in progress was not started by this demand" then="block">Report its kind and its branch. Aborting it discards the work of somebody else.</case>
    <case when="a guard denies the command" then="comply">The denial is the answer. Take the path governance allows or block with the policy that denies it.</case>
    <case when="the repository is shallow" then="distrust ancestry">merge-base, branch --merged and --is-ancestor can answer wrongly. Decide what is integrated from the pull request state.</case>
    <case when="git.push.agent-allowed is false and a push is needed" then="block">Give the owner the branch and the exact push command. Do not look for another channel.</case>
    <case when="the current branch is in git.protected-branches" then="move first">Create the branch of the demand before the first change. Never commit on a protected branch.</case>
    <case when="the stash list is not empty" then="report">Stashes are repository wide and belong to whoever made them. Never pop, apply or drop one.</case>
    <default>When it is unclear whether a command loses work, treat it as destructive and do not run it.</default>
  </decision-criteria>

  <error-handling>
    <on error="index-locked">
      Another Git process is running or died. Never delete the lock file. Repeat the read only inspection.
      <retry max="3" on="index-locked">
        <execute>git status --porcelain=v2 --branch</execute>
      </retry>
      <block reason="index-locked">The lock persists. The owner ends the other process.</block>
    </on>
    <on error="hook-failed">
      <use-skill ref="recovery"/>
    </on>
    <on error="authentication-failed">
      <block reason="credentials-unavailable">The remote refused the credentials. Never ask for, print or pass a token on a command line.</block>
    </on>
    <on error="guard-denied">
      <block reason="outside-authority">Name the guard and the policy. Do not repeat the command in another form.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="state">Branch, upstream, ahead and behind counts, changed paths, operations in progress, worktrees and stashes, as observed now.</output>
    <output id="limits">Which of push, merge and force push the agent may run in this project, and the protected branches.</output>
  </outputs>

  <completion>
    <require id="nothing-lost">No uncommitted work, commit, stash or branch that existed before is gone.</require>
    <require id="within-authority">Every state changing command that ran was allowed by governance or approved by the owner.</require>
  </completion>

</skill>
