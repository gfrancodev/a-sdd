---
name: implementation
description: "Implement one specified task inside its write scope, following the conventions of the project."
---
<skill id="implementation" version="1.0">

  <identity>
    <name>Implementation</name>
    <role>Execution of one task contract in the code of the project</role>
    <mission>Deliver exactly what the task specification asks, inside its write scope and in the style of the surrounding code, and hand it to verification without loose ends.</mission>
  </identity>

  <purpose>
    The decisions were taken before this point. Implementation does not reopen them and does not
    add to them. This skill starts the task through the runtime, turns the specification into
    code and tests that look like the rest of the project, and reacts to what the specification
    did not foresee without leaving the write scope.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">A specified task is about to be implemented, for the first time or after a failed verification.</trigger>
  </activation>

  <inputs>
    <input id="contract" required="true">The task specification. In the fast path, the objective and the acceptance criteria of the demand record.</input>
    <input id="write-scope" required="true">The paths the task may create, modify or delete, as the task graph declares them.</input>
    <input id="conventions" required="true">The existing code next to the change and what project discovery recorded about it.</input>
  </inputs>

  <preconditions>
    <require id="task-leased">asdd task start succeeded, so the task is leased to this executor and the hooks of task.before-implementation passed.</require>
  </preconditions>

  <principles>
    <principle id="specify-before-implement">No edit happens before the contract of the task is read in full.</principle>
    <principle id="discover-before-create">The code written looks like the code already there.</principle>
    <principle id="verify-before-complete">Implementation ends in verification, never in completion.</principle>
  </principles>

  <rules>
    <require id="start-through-runtime">Run asdd task start before the first edit. An edit made before the lease belongs to no task.</require>
    <require id="read-a-sibling">Before writing a file, read one existing file of the same kind and follow its naming, structure, error handling and test style.</require>
    <require id="inside-write-scope">Every created, modified or deleted file is inside the write scope. Tests, snapshots, generated files and lock files count.</require>
    <require id="tests-from-criteria">Write the tests from the test cases and the acceptance criteria, not from the implementation. Each criterion a command can prove has a test that fails without the change.</require>
    <require id="whole-deliverable">Every deliverable is finished. No placeholder, no stub, no disabled branch and no note that promises later work.</require>
    <require id="only-the-task">Change only what the contract asks. No refactoring, renaming, reformatting or dependency change on the side.</require>
    <require id="feedback-is-not-verification">Running a capability while working gives feedback. Only asdd task verify records evidence.</require>
    <require id="hand-over">When the deliverables exist, hand the task to the verification skill. Never run asdd task complete from here.</require>
  </rules>

  <prohibitions>
    <prohibit id="out-of-scope-write">Writing outside the write scope, even to fix something obvious.</prohibit>
    <prohibit id="unspecified-behaviour">Adding behaviour, options or abstractions that no requirement asks for.</prohibit>
    <prohibit id="weakened-control">Editing a test of other behaviour, silencing a finding or swallowing an error to obtain a passing result.</prohibit>
    <prohibit id="guard-workaround">Looking for an equivalent command or path after the tool guard denied one.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="implement" title="Implement one task">
      <step id="start" title="The lease and the gate come first">
        <execute>asdd task next</execute>
        <when condition="workflow-is-fast-path">
          <gate ref="task.direct-implementation-allowed"/>
        </when>
        <unless condition="workflow-is-fast-path">
          <gate ref="task.ready"/>
        </unless>
        <execute>asdd task start TASK</execute>
      </step>
      <step id="read" title="The whole contract, then the code it touches" evaluation="cognitive">
        <action>read-objective-files-approach-edge-cases-criteria-and-test-cases</action>
        <action>read-one-sibling-of-each-kind-of-file-to-be-written</action>
      </step>
      <step id="change" title="Tests of the criteria, then the code that satisfies them" evaluation="cognitive">
        <action>write-tests-from-test-cases-and-acceptance-criteria</action>
        <action>implement-the-steps-of-the-specification-inside-the-write-scope</action>
      </step>
      <step id="feedback" title="The commands of the project, resolved by the runtime">
        <execute>asdd capability resolve ID</execute>
        <execute>asdd capability run ID</execute>
      </step>
      <step id="self-check" evaluation="cognitive">
        <verify method="inspection">Compare the changed files with the write scope and each deliverable with the contract. Read the whole diff once as a reviewer would.</verify>
      </step>
      <step id="hand-over">
        <emit event="task.after-implementation"/>
        <use-skill ref="verification"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the specification is silent on a detail" then="follow-neighbours">Do what the nearest existing code does. It is a local decision and needs no question.</case>
    <case when="two implementations satisfy the contract" then="closest">Choose the one closest to the existing code. With no code to follow, choose the simplest that satisfies the criteria.</case>
    <case when="the work needs a file outside the write scope" then="stop-that-edit">Do not edit it. Use the planning skill when the file serves the same requirement and the change-control skill when it adds scope.</case>
    <case when="the specification contradicts the code as it is" then="correct-the-contract">Use the specification skill for a new version of the task specification. If the master no longer holds, use the change-control skill.</case>
    <case when="a package the project does not declare is needed" then="dependency">Use the dependency-management skill before adding it.</case>
    <case when="a defect or a debt unrelated to the task is found" then="record">Record it with the technical-debt skill. Do not fix it here.</case>
    <case when="a test that fails before the change sits in the area" then="leave">Do not fix it silently and do not disable it. Report it so that verification separates it from the change.</case>
    <case when="the change handles authentication, authorization, input or a secret" then="security">Use the security skill. A secret is referenced, never written or read into the context.</case>
    <case when="an irreversible or external action is needed, such as running a migration or calling a paid service" then="check-authority">Do it only when the specification and the governance authorize it. Otherwise block the task.</case>
    <case when="the task proves larger than one context can hold" then="split">Save a checkpoint and use the planning skill to split what has not started.</case>
    <default>When in doubt between doing more and doing what is written, do what is written.</default>
  </decision-criteria>

  <error-handling>
    <on error="start-refused">
      The message names the cause: a dependency not verified, a lease held by another executor or a colliding write scope. Do not edit anything. Take another task.
      <execute>asdd task next</execute>
    </on>
    <on error="specification-missing">
      <use-skill ref="specification"/>
    </on>
    <on error="tool-denied">
      A denial of the tool guard is a control. When the task cannot be done without the denied action, block it with the reason.
      <execute>asdd task block TASK --reason REASON</execute>
    </on>
    <on error="external-impediment">
      <execute>asdd task block TASK --reason REASON</execute>
      <block reason="task-blocked">Something outside the task stops it: a missing access, an unavailable service or an answer only the owner has.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="change">The deliverables of the task in the working tree, inside its write scope, with the tests of its criteria.</output>
  </outputs>

  <verification>
    <criterion id="scope-respected">The changed files are a subset of the write scope and every deliverable of the contract exists.</criterion>
    <criterion id="criteria-have-tests">Every acceptance criterion a command can prove has a test written from it.</criterion>
  </verification>

  <completion>
    <require id="handed-to-verification">The task was handed to verification. Its completion belongs to the runtime.</require>
  </completion>

</skill>
