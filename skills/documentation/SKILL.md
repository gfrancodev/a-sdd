---
name: documentation
description: "Keep documentation true: update what the change affects and record decisions."
---
<skill id="documentation" version="1.0">

  <identity>
    <name>Documentation</name>
    <role>Truth of the documentation after a change</role>
    <mission>Leave no document of the project saying something the delivered code no longer does, and record the decisions that will outlive the demand.</mission>
  </identity>

  <purpose>
    A specification says what to build. Documentation says how the system works after it was
    built. This skill finds every document the change made false, corrects it against the real
    behaviour and puts lasting decisions where the project keeps them.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.implemented">Every task is verified and the documents can be checked against the final code.</trigger>
    <trigger event="delivery.started">Documentation travels in the same delivery as the code.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>The change alters something a document describes: a command, an option, a configuration key, an interface, a default, an error, a setup step or an operating procedure.</condition>
    </include>
    <exclude>
      <condition>Internal changes with no described behaviour. State that no document was affected and why.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="change" required="true">Files and public surface the demand changed.</input>
    <input id="decisions" required="true">Decision register of the demand.</input>
  </inputs>

  <principles>
    <principle id="two-specification-kinds">Specifications stay in the registers of the demand. They are not copied into the documentation.</principle>
    <principle id="discover-before-create">Existing documents are updated before a new one is created.</principle>
    <principle id="evidence-over-claim">A documented command or example is true when it was run.</principle>
  </principles>

  <rules>
    <require id="start-from-the-diff">Derive what to update from the diff, not from memory. For each changed name search every place that mentions it.</require>
    <require id="verify-against-code">Run each command and example that was changed, and check each option and key name against the code.</require>
    <require id="remove-what-is-false">Delete the documentation of what was removed. A stale page is worse than a missing one.</require>
    <require id="same-delivery">Documentation changes go in the same branch and the same pull request as the code.</require>
    <require id="style-of-the-project">Keep the language, the tone, the heading style and the file layout the documents already have.</require>
    <require id="decisions-where-they-live">Record a lasting decision in the format and the place the project uses, with the next number in its sequence.</require>
    <prohibit id="generated-by-hand">Editing a generated document. Regenerate it with the generator of the project.</prohibit>
    <prohibit id="unrequested-files">Creating summary, report or per directory files that nobody asked for.</prohibit>
    <prohibit id="demand-references">Demand, task or specification identifiers in documentation for users.</prohibit>
    <prohibit id="rewrite-decision">Changing the decision of an accepted record. A new record supersedes it.</prohibit>
  </rules>

  <procedures>
    <procedure id="find-affected" title="Find what the change made false">
      <step id="surface">
        <execute>git diff --name-only BASE...HEAD</execute>
        <action evaluation="cognitive">list-the-names-the-change-added-renamed-removed-or-gave-a-new-default</action>
      </step>
      <step id="mentions">
        <execute>git grep -n -i -e NAME</execute>
        <execute>asdd index search NAME</execute>
      </step>
    </procedure>
    <procedure id="update" title="Correct the documents">
      <step id="write" evaluation="cognitive">
        <action evaluation="cognitive">correct-each-mention-and-remove-what-no-longer-exists</action>
      </step>
      <step id="prove">
        <verify method="inspection">Each changed command was run and each changed example produces what the document says.</verify>
        <execute>asdd task verify TASK</execute>
      </step>
    </procedure>
    <procedure id="record-decisions" title="Record decisions that outlive the demand">
      <step id="select">
        <execute>asdd decision list</execute>
        <action evaluation="cognitive">select-the-decisions-a-future-maintainer-would-otherwise-reverse</action>
      </step>
      <step id="write" evaluation="cognitive">
        <action evaluation="cognitive">write-context-decision-and-consequences-in-the-record-format-of-the-project</action>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a command, flag, variable or key changed" then="update every mention">Readme, guides, examples, sample configuration files, help text and the instruction files for agents.</case>
    <case when="a public interface changed" then="update its contract">The interface description and its examples, generated again when they are generated.</case>
    <case when="the project keeps a changelog by hand" then="add an entry">Under the unreleased section, in the form of the other entries.</case>
    <case when="the changelog is generated from commits" then="leave it">The commit message is the entry.</case>
    <case when="a resolved decision changes architecture, a dependency or a contract" then="decision record">In the directory of decision records when one exists. Otherwise in the place the project explains its design.</case>
    <case when="the project has no decision records" then="do not start a practice">Record the decision in the existing design document. A new practice is a decision of the owner.</case>
    <case when="a setup or operating procedure changed" then="update the runbook">Somebody will follow it during an incident. Run the steps.</case>
    <case when="the document to update is outside every write scope" then="add a task">A documentation task with that path in its scope. Never write outside the scope.</case>
    <case when="the update is long and independent of the remaining tasks" then="delegate">With the diff and the affected documents as the contract. Check the result against the code before the final gate.</case>
    <default>When unsure whether a document is affected, search for the changed names and let the result decide.</default>
  </decision-criteria>

  <error-handling>
    <on error="example-fails">
      The document was right about the intent and the code disagrees, or the other way round. Decide which with the acceptance criteria. A wrong code path is rework, not a wording change.
      <use-skill ref="recovery"/>
    </on>
    <on error="generated-document-stale">
      <use-skill ref="capability-resolution"/>
      Regenerate with the generator of the project and commit the result with the change that caused it.
    </on>
    <on error="outside-write-scope">
      <use-skill ref="change-control"/>
    </on>
    <on error="documentation-check-failed">
      A link check, a lint or a build of the documentation failed in verification.
      <use-skill ref="recovery"/>
    </on>
  </error-handling>

  <outputs>
    <output id="documents">Documents updated or removed, each with the change that made it false.</output>
    <output id="decision-records">Decision records added, each linked to the decision of the register.</output>
  </outputs>

  <postconditions>
    <require id="no-false-mention">A search for each changed name finds no mention that describes the old behaviour.</require>
  </postconditions>

  <completion>
    <require id="true-and-delivered">Every affected document is corrected, checked against the code and part of the delivered revision.</require>
  </completion>

</skill>
