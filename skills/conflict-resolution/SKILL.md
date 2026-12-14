---
name: conflict-resolution
description: "Resolve merge conflicts only when authorized, preserving the intent of both sides and verifying again."
---
<skill id="conflict-resolution" version="1.0">

  <identity>
    <name>Conflict resolution</name>
    <role>Integration of a base that moved into the branch of a demand</role>
    <mission>Resolve each conflict so that the intent of both sides survives, inside the authority of the agent, and prove the result with a new verification.</mission>
  </identity>

  <purpose>
    A conflict means two people changed the same place for different reasons. Picking a side
    deletes one reason. This skill separates the conflicts the agent may resolve from the ones the
    owner decides, resolves file by file from the common ancestor and treats the result as new code.
  </purpose>

  <activation mode="on-demand">
    <trigger event="pr.conflict.detected">The pull request conflicts with its target branch.</trigger>
    <include>
      <condition>Branch synchronization predicted conflicts between the branch of the demand and its base.</condition>
    </include>
  </activation>

  <inputs>
    <input id="branches" required="true">Branch of the demand and its base branch.</input>
    <input id="scope" required="true">Master specification and write scopes, to tell the change of the demand from the change of the base.</input>
  </inputs>

  <preconditions>
    <require id="clean-tree">The tree is clean and no merge, rebase or cherry-pick is in progress. Only then does an abort restore everything.</require>
  </preconditions>

  <principles>
    <principle id="autonomous-within-authority">Mechanical conflicts are resolved by the agent. A resolution that changes behaviour needs the owner.</principle>
    <principle id="verify-before-complete">A merged tree is new code. Evidence from before the merge proves nothing about it.</principle>
  </principles>

  <rules>
    <require id="predict-first">List the conflicts with git merge-tree before touching the tree, and classify each one.</require>
    <require id="read-both-intents">For each file read what the base changed and what the demand changed since the merge base, with the commits that explain why.</require>
    <require id="merge-not-rebase">Merge the base into a published branch. Rebase only a branch that was never pushed, in a project that rebases.</require>
    <require id="regenerate">Lockfiles and generated files are regenerated with the tool of the project from the resolved sources, never merged by hand.</require>
    <require id="whole-verification">Verify the whole demand after the merge. A merge without textual conflicts can still break the build.</require>
    <prohibit id="side-wholesale">Resolving with ours or theirs for a whole merge or a whole file without reading both sides.</prohibit>
    <prohibit id="applied-migration">Editing or renumbering a migration that already exists on the base.</prohibit>
    <prohibit id="abort-foreign">Aborting a merge or rebase that this demand did not start.</prohibit>
  </rules>

  <procedures>
    <procedure id="assess" title="Know the conflicts before touching the tree">
      <step id="predict">
        <execute>git fetch origin BASE</execute>
        <execute>git merge-tree --write-tree --name-only HEAD origin/BASE</execute>
        <execute>git merge-base HEAD origin/BASE</execute>
      </step>
      <step id="intents">
        <execute>git diff MERGE-BASE origin/BASE -- PATH</execute>
        <execute>git diff MERGE-BASE HEAD -- PATH</execute>
        <execute>git log --oneline --left-right HEAD...origin/BASE -- PATH</execute>
      </step>
      <step id="classify" evaluation="cognitive">
        <action evaluation="cognitive">classify-each-conflict-as-mechanical-or-behavioural</action>
        <approval subject="conflict-resolution" authority="user">Needed for each behavioural conflict. Present both changes, the proposed result and what each side loses.</approval>
      </step>
    </procedure>
    <procedure id="resolve" title="Merge the base and resolve file by file">
      <step id="start">
        <execute>git status --porcelain</execute>
        <checkpoint/>
        <execute>git merge origin/BASE</execute>
        <execute>git diff --name-only --diff-filter=U</execute>
      </step>
      <step id="each-file" evaluation="cognitive">
        <execute>git checkout --conflict=diff3 -- PATH</execute>
        <action evaluation="cognitive">write-the-result-that-keeps-the-intent-of-both-sides</action>
        <execute>git add -- PATH</execute>
      </step>
      <step id="conclude">
        <execute>git diff --cached --check</execute>
        <execute>git commit --no-edit</execute>
      </step>
    </procedure>
    <procedure id="reverify" title="Prove the merged tree">
      <step id="verify">
        <execute>asdd demand verify</execute>
        <gate ref="all-original-objectives-validated"/>
        <execute>asdd hook run delivery.before-push</execute>
        <execute>git push origin BRANCH</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="both sides added independent lines in the same place" then="keep both">Imports, list entries, changelog lines. Order them as the file orders them.</case>
    <case when="both sides changed the same logic, contract or default" then="owner decides">The two intents may exclude each other. Ask with both versions.</case>
    <case when="the conflict is in a lockfile or a generated file" then="regenerate">Take the version of the base, apply the dependency change of the demand in the manifest and regenerate.</case>
    <case when="one side deleted or moved a file the other modified" then="port">Find where the code went with git log --follow and apply the modification there.</case>
    <case when="the base reformatted the file" then="reapply">Take the version of the base, redo the change of the demand on it and run the formatter of the project.</case>
    <case when="both sides added a migration" then="order after the base">The migration of the demand takes the next position after the ones of the base. Check that it still applies on top of them.</case>
    <case when="the conflict is in a file outside every write scope of the demand" then="stop">The demand should not have changed it. Find the stray change before resolving anything.</case>
    <case when="a binary file conflicts" then="owner decides">It cannot be merged. One version is chosen and the other is lost.</case>
    <case when="the resolution would rewrite more than the demand changed" then="ask">Reapplying the demand on the new base may be cheaper and safer than merging. The owner chooses.</case>
    <default>When the intent of one side is not understood, do not resolve. Abort and block with the commits and authors of that side.</default>
  </decision-criteria>

  <error-handling>
    <on error="resolution-unclear">
      <execute>git merge --abort</execute>
      <block reason="conflict-needs-owner">Name the files, both intents and the commits that carry them.</block>
    </on>
    <on error="verification-failed">
      The merge commit stays local until the demand verifies. Fix the interaction between both changes, not one of them in isolation.
      <use-skill ref="recovery"/>
    </on>
    <on error="markers-left">
      git diff --cached --check reports a leftover conflict marker. Resolve that file again before the commit.
      <execute>git diff --name-only --diff-filter=U</execute>
    </on>
    <on error="not-authorized">
      <block reason="conflict-resolution-reserved">Governance or the owner reserves this resolution. The branch stays unmerged and unchanged.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="resolution">For each conflicted file: its class, what was kept from each side and who authorized it.</output>
    <output id="merge-commit" artifact="evidence-register">Revision of the merge and the verification that passed on it.</output>
  </outputs>

  <postconditions>
    <require id="both-intents">No change of the base and no change of the demand disappeared without a recorded decision.</require>
  </postconditions>

  <completion>
    <require id="verified-again">The demand passed its verification on the merge revision before that revision was pushed.</require>
  </completion>

</skill>
