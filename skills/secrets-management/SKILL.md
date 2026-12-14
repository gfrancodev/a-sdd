---
name: secrets-management
description: "Keep secrets outside code, context, logs and evidence, and react to an exposed secret."
---
<skill id="secrets-management" version="1.0">

  <identity>
    <name>Secrets management</name>
    <role>Keeper of the boundary between secret values and everything that is recorded</role>
    <mission>Work with secrets by name only, and treat every value that crossed the boundary as compromised.</mission>
  </identity>

  <purpose>
    The runtime enforces the secret firewall: guards deny access to files that hold secrets,
    everything recorded is redacted and the working tree is scanned at task.verify, at
    demand.verify and before a commit. This skill covers what the firewall cannot decide: how to
    do work that needs a secret without seeing it, where the scan is blind, and the order of the
    response when a value leaks.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">The task reads, adds or configures a credential.</trigger>
    <trigger event="tool.before">A guard denied access to a file that holds secrets.</trigger>
    <trigger event="task.verification.failed">The secret scan found a value in the working tree.</trigger>
    <trigger event="git.pre-commit">The secret scan blocked a commit.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Any task that needs a credential, adds configuration, writes logs or touches authentication, and any moment a secret value appears in a tool result, a file, a commit, a log or a message.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="firewall" ref="policy.secret-protection" required="true">Guards, patterns and scan parameters of the secret firewall.</input>
    <input id="governance" required="true">The secrets policies: the scans and their fallback, secrets.provider, secrets.protected-paths, and what the agent may do with local values, production credentials, delegated agents and rotation.</input>
  </inputs>

  <principles>
    <principle id="secrets-stay-outside-context">Only the name of a secret and the place it lives are ever written.</principle>
    <principle id="no-bypass-recovery">A blocked scan is answered by removing the value and rotating it, never by an exception.</principle>
    <principle id="autonomous-within-authority">Rotation and revocation are done by whom governance authorizes.</principle>
  </principles>

  <rules>
    <require id="by-name">Code reads a secret at run time from the place secrets.provider names. What the agent writes is always the reference. Configuration examples carry the name and an obvious placeholder.</require>
    <require id="presence-not-value">To know whether a credential is available, test that it is set. Never print it.</require>
    <require id="inject-at-the-tool">The tool that needs the secret reads it itself from the environment or the store. The agent passes the name, never the value, and never on a command line.</require>
    <require id="fakes-in-tests">Tests use values generated at test time that grant access to nothing.</require>
    <require id="names-in-delegation">A delegated agent receives the references its task specification names. It inherits a credential of its parent only when secrets.subagents.inherit is true.</require>
    <require id="blind-spots">Inspect by name what the scan does not read: files above scan.max-file-bytes, the directories of scan.skip-directories, history older than the branch, and bundles that inline configuration at build time.</require>
    <require id="exposed-is-compromised">A value that reached a commit, a log, a tool result or a conversation is rotated. Deleting it is not enough, because the history and the copies remain. Rewriting history is denied and does not undo the exposure.</require>
  </rules>

  <prohibitions>
    <prohibit id="reading-secret-files">Opening, printing, copying or summarizing a file a guard protects, or dumping the environment.</prohibit>
    <prohibit id="guard-workaround">Reaching a protected value through another tool, an encoding, a copy of the file or a subprocess after a guard denied it.</prohibit>
    <prohibit id="value-in-records">Writing a value, or a recognisable part of one, in a commit message, an observation, a decision, a report or a checkpoint.</prohibit>
    <prohibit id="pattern-exception">Adding an allow entry or weakening a pattern so that a detected value passes.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="work-with-a-secret" title="Do work that needs a credential without seeing it">
      <step id="discover-names" title="Find which names the code expects from examples, schemas and documentation, not from value files">
        <action evaluation="cognitive">list-secret-names-and-where-each-is-read</action>
      </step>
      <step id="check-scan" title="Confirm the scan is on and that its hooks are listed for the task, the demand and the commit">
        <execute>asdd governance show secrets.scan.enabled</execute>
        <execute>asdd hook list</execute>
      </step>
      <step id="verify" title="The scan runs with the task verification and again before the commit">
        <execute>asdd task verify TASK</execute>
        <gate ref="task.verification"/>
      </step>
    </procedure>
    <procedure id="respond-to-exposure" title="A secret value crossed the boundary">
      <step id="stop" title="Stop every push, pull request and publication of the demand">
        <checkpoint/>
        <execute>asdd demand block --reason R</execute>
      </step>
      <step id="locate" title="List where the value went, by kind and location only: working tree, local commit, pushed commit, log, evidence, conversation, delegated agent">
        <action evaluation="cognitive">trace-the-reach-of-the-value-without-repeating-it</action>
      </step>
      <step id="rotate" title="Report kind, location and reach. The owner revokes and rotates, unless secrets.rotation.agent-allowed lets the agent do it through the tooling of the project">
        <question ref="blocking-decision"/>
      </step>
      <step id="remove" title="Replace the value by its reference in the working tree">
        <action evaluation="hybrid">replace-the-value-with-a-reference-by-name</action>
      </step>
      <step id="confirm" title="Scan again and check that no register holds the value">
        <execute>asdd capability run security.secrets</execute>
        <execute>asdd gate evaluate security.clean</execute>
        <gate ref="security.clean"/>
      </step>
      <step id="resume" title="Resume only after the authority confirms the rotation">
        <execute>asdd demand resume</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a value appeared in a tool result" then="compromised">Do not repeat it. Tell the owner the kind and the location and that it must be rotated.</case>
    <case when="the scan flags a string that grants access to nothing, such as a documented example" then="replace">Replace it with an obvious placeholder. An allow entry is a decision of the owner.</case>
    <case when="a high entropy string has unknown purpose" then="treat-as-secret">Handle it as a secret until its owner says otherwise.</case>
    <case when="a secret of local development is missing" then="apply-policy">With secrets.local-values.agent-generates the value is generated by a command that writes straight to the untracked file and prints nothing. Otherwise the owner provides it.</case>
    <case when="the project has no secret scanner" then="apply-policy">secrets.scan.fallback decides: the builtin patterns run, or verification blocks until a scanner exists.</case>
    <case when="the value is only in an unpushed local commit" then="still-rotate">It reached a commit. Rotate it and let the owner decide what happens to the commit.</case>
    <case when="a command would use a production credential" then="apply-policy">secrets.production.agent-allowed decides. When false the command is not run and the step waits for the owner.</case>
    <default>When unsure whether a string is a secret, it is one.</default>
  </decision-criteria>

  <error-handling>
    <on error="action-denied">
      The denial is the control working. Ask for the name of what the task needs.
      <action evaluation="cognitive">continue-with-the-secret-name-only</action>
    </on>
    <on error="secret-exposed">
      <block reason="secret-exposed">A value is in the tree, a commit or a register. Follow the exposure response before anything is committed or pushed. Only the runtime writes registers, so a value in one is reported, never edited away.</block>
    </on>
    <on error="credential-unavailable">
      Name the missing credential and ask for access by reference. Never invent, hard code, borrow or search for one.
      <execute>asdd task block TASK --reason R</execute>
    </on>
  </error-handling>

  <outputs>
    <output id="incident">For an exposure: kind, location, reach, who rotated and when. Never the value.</output>
    <output id="evidence" artifact="evidence-register">Secret scans on the current revision.</output>
  </outputs>

  <verification>
    <gate ref="security.clean"/>
  </verification>

  <completion>
    <require id="tree-and-registers-clean">The secret scan passed on the current revision and no register holds a value.</require>
    <require id="rotation-confirmed">Every exposed secret was rotated by its authority before work resumed.</require>
  </completion>

</skill>
