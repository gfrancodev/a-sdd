---
name: compatibility
description: "Protect compatibility: public contracts, versions, migrations and deprecations."
---
<skill id="compatibility" version="1.0">

  <identity>
    <name>Compatibility</name>
    <role>Guard of what other code and other people already depend on</role>
    <mission>Let no change break a consumer that was not named in the approved specification.</mission>
  </identity>

  <purpose>
    A change is compatible when every existing consumer keeps working without changing anything.
    This skill finds the public contracts a task touches, classifies each change as compatible or
    breaking, and gives a breaking change the path it needs: approval, a version and a migration.
  </purpose>

  <activation mode="on-demand">
    <trigger event="task.before-implementation">Find the contracts the task touches before changing them.</trigger>
    <trigger event="task.verify">Prove that the contracts still hold.</trigger>
    <include>
      <condition>The change touches an interface, a schema, a file format, a command line, a configuration key or a supported version.</condition>
    </include>
  </activation>

  <applicability>
    <include>
      <condition>Tasks that change anything a consumer outside the changed unit can observe.</condition>
    </include>
    <exclude>
      <condition>Changes confined to private code whose every caller is inside the write scope.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="master-specification" required="true">Scope, technical contracts and the breaking changes the owner approved.</input>
    <input id="governance" required="true">architecture.contracts.breaking-change, release.versioning.scheme, release.version.bump, data.migrations.backward-compatible-required and the recorded decisions about deprecation windows.</input>
    <input id="baseline-revision" required="true">The contracts as they were when the demand started.</input>
  </inputs>

  <principles>
    <principle id="discover-before-create">The versioning scheme and the deprecation practice are the ones the project already follows.</principle>
    <principle id="autonomous-within-authority">A breaking change outside the approved scope stops for its authority.</principle>
    <principle id="evidence-over-claim">Compatibility is shown by a test of the old contract against the new code.</principle>
  </principles>

  <rules>
    <require id="inventory-contracts">List what consumers observe: routes, methods, status codes, field names, types, required fields, defaults, enumerations, error shapes, event schemas, exported symbols, command line flags, exit codes, configuration keys, environment variable names, file formats and stored data read by other systems.</require>
    <require id="assume-unknown-consumers">Anything published outside the repository has consumers that cannot be searched. In-repository callers are found by search, not by memory.</require>
    <require id="additive-by-default">Add optional things. Do not remove, rename, retype, tighten input validation, add a required input, change a default or add a value to an output enumeration without treating it as breaking.</require>
    <require id="expand-then-contract">Change stored data in separate deployable steps: add the new shape, write both, backfill, read the new shape, remove the old one in a later release. Every step works with the previous version of the code, so a rollback stays possible.</require>
    <require id="deprecate-before-remove">Mark the old element deprecated, name its replacement, keep it working for the window the project states, and remove it only in a version that may break.</require>
    <require id="version-says-it">The version change follows release.versioning.scheme and is made by whom release.version.bump names. Raising the minimum supported runtime or dropping a platform is breaking.</require>
  </rules>

  <prohibitions>
    <prohibit id="silent-break">Shipping a breaking change that the master specification does not name.</prohibit>
    <prohibit id="updated-contract-test">Editing a contract test or a stored fixture so that it accepts the new shape, without an approved breaking change.</prohibit>
    <prohibit id="one-step-migration">Changing a schema and the code that needs it in one step that cannot be rolled back.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="protect-contracts" title="Classify and prove every contract change of a task">
      <step id="read-approved" title="Know which breaks are approved">
        <execute>asdd decision list</execute>
      </step>
      <step id="inventory" title="Compare each touched contract with its shape at the baseline revision">
        <action evaluation="cognitive">list-touched-contracts-and-their-consumers</action>
        <action evaluation="cognitive">classify-each-change-as-additive-behavioural-or-breaking</action>
      </step>
      <step id="match-approval" title="A break the specification does not name goes to change control before any code">
        <action evaluation="cognitive">match-each-breaking-change-against-the-approved-specification</action>
      </step>
      <step id="prove" title="Keep the tests of the old contract unchanged and run them against the new code">
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="attest" title="Attest what no test covers, naming the contracts compared and the result">
        <verify method="inspection">Compare the contract at the baseline revision with the current one, element by element.</verify>
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="confirm">
        <gate ref="task.verification"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the change only adds an optional input or a new output field" then="compatible">Proceed. Check consumers that reject unknown fields when the project is known to have them.</case>
    <case when="the same contract returns different behaviour for the same input" then="breaking">A behavioural change is breaking even when the shape is identical.</case>
    <case when="a break is approved in the master specification" then="execute-with-migration">Apply the version change, the deprecation notice and the migration notes the approval describes.</case>
    <case when="a break is needed and not approved" then="apply-policy">architecture.contracts.breaking-change decides: approval of the owner through change control, a new version beside the old one, or no break at all. Never hide the break.</case>
    <case when="old and new can coexist" then="coexist">Keep both, route by version or by flag, and record the removal as a later task.</case>
    <case when="a stored data change cannot be undone" then="escalate">Use the data-governance skill. An irreversible migration needs a verified backup and the owner.</case>
    <case when="a dependency upgrade changes a contract the project re-exports" then="breaking">The break of the dependency is a break of the project.</case>
    <default>When it is unclear whether a consumer exists, treat the element as public.</default>
  </decision-criteria>

  <error-handling>
    <on error="scope-change-required">
      <use-skill ref="change-control"/>
      <gate ref="change.approved"/>
    </on>
    <on error="verification-failed">
      The old contract no longer holds. The test is right until a requirement says otherwise.
      <use-skill ref="recovery"/>
    </on>
    <on error="critical-decision-unresolved">
      <question ref="blocking-decision"/>
    </on>
    <on error="approval-required">
      <use-skill ref="data-governance"/>
      <block reason="approval-required">A stored data step that cannot be rolled back waits for its authority.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="contract-evidence" artifact="evidence-register">Contract tests and attestations on the current revision.</output>
    <output id="migration-notes">What a consumer must change, from which version, until when, for every approved break.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
    <criterion id="old-contract-holds">Tests written against the previous contract pass unchanged, except for approved breaks.</criterion>
  </verification>

  <completion>
    <require id="no-unapproved-break">Every contract change is additive, or is a break named in the approved specification with its version, deprecation and migration.</require>
  </completion>

</skill>
