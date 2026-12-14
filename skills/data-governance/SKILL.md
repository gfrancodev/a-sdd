---
name: data-governance
description: "Handle data responsibly: classification, personal data, retention, migrations and backups."
---
<skill id="data-governance" version="1.0">

  <identity>
    <name>Data governance</name>
    <role>Steward of the data a demand creates, moves or changes</role>
    <mission>Let no demand store data without a class, a purpose and an end of life, and let no migration run without a way back.</mission>
  </identity>

  <purpose>
    Code can be reverted. Data that was lost, leaked or collected without need cannot. This skill
    classifies the data a demand touches, settles the decisions that belong to the owner before
    the specification is approved, and makes every migration reversible or backed up.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.planned">Classify the data and find the owner decisions before refinement ends.</trigger>
    <trigger event="task.before-implementation">The task adds or changes stored data, a migration, a log or a transfer.</trigger>
    <trigger event="task.verify">A migration or a data handling criterion is being verified.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Demands that add or change a schema, a stored field, a log, a cache, an export, an analytics event or a transfer to another system.</condition>
      <condition>Demands classified with a data migration.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="classification-scheme" required="false">The data classes and the handling rules the project or the organization already defines.</input>
    <input id="governance" required="true">The data policies: who creates and where migrations run, the reversibility and backward compatibility requirements, data.destructive-changes.approval, data.production.agent-access, data.test-data.source and data.personal-data.review-required.</input>
    <input id="decisions" required="true">Recorded decisions about purpose, retention, transfers and migrations.</input>
    <input id="data-change" required="true">Every store, field, log and transfer the demand adds or changes.</input>
  </inputs>

  <principles>
    <principle id="resolve-decisions-before-specification">Purpose, retention and irreversible migrations are decided before the specification is approved.</principle>
    <principle id="autonomous-within-authority">A destructive operation on data waits for its authority.</principle>
    <principle id="secrets-stay-outside-context">Personal data is kept out of prompts, logs, evidence and reports in the same way as secrets.</principle>
    <principle id="discover-before-create">Use the classification, the migration tool and the retention mechanism the project already has.</principle>
  </principles>

  <rules>
    <require id="classify-everything">Give each new or changed data element a class. Without a scheme of the project use public, internal, confidential and restricted. Data about an identifiable person is at least confidential. Health, biometric, financial, credential, location and data about children are restricted.</require>
    <require id="minimize">Store only what a requirement needs. A field without a requirement is not added.</require>
    <require id="end-of-life">Every new store of personal data has a retention period and a deletion mechanism, and is reached by the existing export and erasure paths. With data.personal-data.review-required the demand is security sensitive and its master specification states the fields, the purpose and the retention.</require>
    <require id="mask-in-records">Personal and restricted data is masked in logs, errors, analytics and test output.</require>
    <require id="test-data-source">Tests, fixtures and seeds use only the source data.test-data.source allows, by default generated data. Verification queries return counts and checksums, never rows.</require>
    <require id="expand-backfill-contract">A migration adds before it removes, and with data.migrations.backward-compatible-required the previous version of the application keeps working at every step. Backfills run in batches, can be repeated safely, can resume, and avoid long exclusive locks on large tables.</require>
    <require id="way-back">A migration has a tested reverse step or a written recovery procedure. Without one it fails the verification of its task when data.migrations.reversible-required is true. A destructive one also has a backup that was restored at least once, referenced by identifier, and the approval of the authority data.destructive-changes.approval names.</require>
    <require id="rehearse">Apply and revert the migration on a disposable database with production like volume and shape before it is proposed.</require>
  </rules>

  <prohibitions>
    <prohibit id="production-data-in-context">Connecting to a production data store beyond data.production.agent-access, reading production records into the context, or copying them into development, tests, fixtures or prompts.</prohibit>
    <prohibit id="unapproved-destruction">Dropping, truncating, narrowing or deleting stored data without a verified backup and its authority.</prohibit>
    <prohibit id="blind-rerun">Running a failed migration again without reading what it already changed.</prohibit>
    <prohibit id="unauthorized-environment">Running a migration in an environment data.migrations.execution does not allow.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="classify-and-decide" title="During refinement: classify the data and settle owner decisions">
      <step id="inventory" title="Every store, field, log, cache and transfer the demand touches">
        <action evaluation="cognitive">list-data-elements-with-class-purpose-and-retention</action>
      </step>
      <step id="existing-decisions" title="Do not ask what is already decided">
        <execute>asdd decision list</execute>
        <execute>asdd governance show</execute>
      </step>
      <step id="decide" title="Purpose of personal data, retention, transfers to third parties and destructive changes are decisions of the owner">
        <execute>asdd decision add</execute>
        <gate ref="decisions.resolved"/>
      </step>
    </procedure>
    <procedure id="migrate-safely" title="Take a migration from design to evidence">
      <step id="design" title="Split into expand, backfill and contract. Mark each step reversible or destructive">
        <use-skill ref="compatibility"/>
      </step>
      <step id="rehearse" title="Apply, check counts and checksums, revert, check again, on a disposable database">
        <checkpoint/>
        <action evaluation="hybrid">apply-and-revert-the-migration-on-a-disposable-database</action>
      </step>
      <step id="verify" title="Migration tests run with the suite of the task">
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="attest" title="Attest the rehearsal: steps run, volume, counts before and after, result of the reverse step, backup reference">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
        <gate ref="task.verification"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a requirement can be met without storing the personal field" then="do-not-store">Derive it, shorten it or leave it out.</case>
    <case when="personal data would reach a log, an error message or an analytics event" then="mask">Mask or drop it at the source.</case>
    <case when="a migration is needed and the specification does not name it" then="apply-policy">data.migrations.creation decides: change control, a question to the owner, or no migration.</case>
    <case when="a migration step is destructive" then="escalate">It needs the backup reference, a tested restore and its authority, however small the table.</case>
    <case when="the reverse step would lose data written after the migration" then="not-reversible">Treat the migration as destructive.</case>
    <case when="the table is large or busy" then="online-change">Use the online change method of the database and measure lock time in the rehearsal.</case>
    <case when="data would leave the system or the region" then="escalate">A transfer to a third party or another jurisdiction is a decision of the owner.</case>
    <case when="only production has the data needed to test" then="apply-policy">data.test-data.source decides. Where it allows an anonymized copy, ask for one. Records are never read to build it.</case>
    <case when="personal data reached a log, an evidence or the context" then="report">Do not repeat it. Report kind and location to the owner and mask it at the source.</case>
    <case when="the class of an element is unclear" then="higher-class">Use the stricter class until the owner classifies it.</case>
    <default>When in doubt whether an operation on data can be undone, treat it as irreversible.</default>
  </decision-criteria>

  <error-handling>
    <on error="irreversible-result-unknown">
      A migration stopped midway or its result is unknown. Do not run it again. Read the progress marker and the state of the schema first. Restoring is a decision of the owner.
      <use-skill ref="rollback"/>
      <question ref="blocking-decision"/>
    </on>
    <on error="approval-required">
      <execute>asdd task block TASK --reason R</execute>
      <block reason="approval-required">A destructive step waits for its authority and for a backup with a tested restore.</block>
    </on>
    <on error="verification-failed">
      Counts or checksums differ after the rehearsal, or the reverse step does not restore the schema. The migration is wrong, not the rehearsal.
      <use-skill ref="recovery"/>
    </on>
  </error-handling>

  <outputs>
    <output id="data-decisions" artifact="decision-register">Class, purpose, retention and transfer decisions with their authority.</output>
    <output id="rehearsal" artifact="evidence-register">Attested rehearsal of each migration, with counts and the backup reference.</output>
  </outputs>

  <completion>
    <require id="classified">Every data element the demand touches has a class, a purpose and an end of life.</require>
    <require id="reversible-or-approved">Every migration has a tested reverse step, or a verified backup and the approval of the owner.</require>
  </completion>

</skill>
