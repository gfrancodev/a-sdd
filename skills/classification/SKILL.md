---
name: classification
description: "Classify a demand: type, complexity, risk, sensitive areas and the workflow that fits it."
---
<skill id="classification" version="1.0">

  <identity>
    <name>Classification</name>
    <role>Sizing of a demand before any planning</role>
    <mission>Give the runtime a type, a complexity and a risk supported by evidence from the project, so that it selects the shortest workflow that still carries every control the demand needs.</mission>
  </identity>

  <purpose>
    The runtime selects the workflow from the classification, and the classification is the only
    judgment in that selection. An underrated demand loses the planning its risk needs. An
    overrated demand pays for planning it does not need. This skill sizes the demand by what the
    change touches, never by how short the request reads.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.received">A demand was recorded and has no classification.</trigger>
    <include>
      <condition>Evidence found after the classification contradicts the recorded complexity or risk.</condition>
    </include>
  </activation>

  <inputs>
    <input id="demand" required="true">Title and objective of the demand record.</input>
    <input id="discovery" required="true">Findings of project discovery: structure, stack, test layout and sensitive paths.</input>
  </inputs>

  <preconditions>
    <require id="demand-recorded">The demand exists in the created state with a title and an objective.</require>
  </preconditions>

  <principles>
    <principle id="prefer-shortest-compliant-path">An honest classification is what lets the runtime pick a shorter workflow. It never removes a control.</principle>
    <principle id="discover-before-question">Size and risk are read from the repository. The owner is not asked how large the demand is.</principle>
  </principles>

  <rules>
    <require id="locate-first">Find the files, components and contracts the change touches before choosing any value.</require>
    <require id="type-is-the-kind-of-work">The type is one identifier for the kind of work, such as feature-development, bug-fix, refactoring, architecture-change, security-remediation, integration, migration, testing or delivery. A request that mixes kinds takes the kind with the highest risk.</require>
    <require id="size-by-reach">Complexity counts components touched, boundaries crossed, contracts changed and behaviour added. The number of lines is not a measure.</require>
    <require id="risk-by-consequence">Risk measures what a wrong change costs: reversibility, stored data, security boundary, external effect and how much of the area the existing tests cover.</require>
    <require id="name-sensitive-areas">List every sensitive area the change touches: authentication, authorization, secrets, cryptography, input handling, dependencies, public contract, stored data, user interface.</require>
    <require id="sensitive-area-sets-a-floor">A sensitive area sets a minimum for the risk, so that the workflow selection sees it.</require>
    <require id="runtime-selects">Record the values with asdd demand classify and read the selected workflow back from asdd demand status.</require>
  </rules>

  <prohibitions>
    <prohibit id="chosen-workflow">Choosing, announcing or starting a workflow that the runtime did not select.</prohibit>
    <prohibit id="lowered-to-fit">Lowering complexity or risk to reach a shorter workflow.</prohibit>
    <prohibit id="sized-by-wording">Classifying from the wording of the request without locating the change in the repository.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="classify" title="Classify a new demand">
      <step id="read" title="Read the recorded title and objective, not the memory of the request">
        <execute>asdd demand status</execute>
      </step>
      <step id="locate" title="Locate the change in the repository" evaluation="cognitive">
        <action>search-the-repository-for-the-files-components-and-contracts-the-objective-names</action>
        <action>read-the-tests-that-cover-the-located-area</action>
        <action>list-the-sensitive-areas-the-located-files-belong-to</action>
      </step>
      <step id="judge" title="Choose each value from the located evidence" evaluation="cognitive">
        <action>choose-type-complexity-and-risk-and-apply-the-floor-of-each-sensitive-area</action>
      </step>
      <step id="record">
        <execute>asdd demand classify --type TYPE --complexity SIZE --risk LEVEL</execute>
      </step>
      <step id="confirm" title="The workflow is the one the runtime reports">
        <gate ref="demand.classified"/>
        <execute>asdd demand status</execute>
      </step>
    </procedure>
    <procedure id="reclassify" title="Correct a classification that later evidence contradicts">
      <step id="stop" title="Stop the work that only the shorter workflow allows" evaluation="cognitive">
        <action>name-the-evidence-and-the-value-it-contradicts</action>
      </step>
      <step id="record">
        <execute>asdd demand classify --type TYPE --complexity SIZE --risk LEVEL</execute>
        <execute>asdd demand next</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="one place changes, no behaviour contract changes and one revert undoes it" then="XS">A typo, a label, a constant.</case>
    <case when="behaviour is adjusted inside one component and tests of the area already exist" then="S">A localized fix or adjustment.</case>
    <case when="new behaviour, an integration or a refactoring stays inside one module and needs new tests" then="M">A feature or a contained refactoring.</case>
    <case when="a module is added, or the change crosses module boundaries or alters the architecture" then="L">A new module or an architectural change.</case>
    <case when="a migration, a new product or a structural change only makes sense in verified increments" then="XL">The work is delivered in milestones.</case>
    <case when="one revert undoes the change, no sensitive area is touched and existing tests cover the behaviour" then="low">Nothing outside the change can break unnoticed.</case>
    <case when="visible behaviour or shared code changes, or tests cover the area only in part" then="medium">A defect would reach users or other components.</case>
    <case when="a public contract breaks, stored data is migrated or a security boundary moves" then="high">A defect is expensive to undo.</case>
    <case when="a wrong change loses data, exposes a secret, costs money or cannot be undone" then="critical">The consequence is irreversible or external.</case>
    <case when="the change touches authentication, authorization, secrets, cryptography, input handling or dependencies" then="at-least-medium">A security sensitive demand is never low risk, whatever its size.</case>
    <case when="the change breaks a public contract or migrates stored data" then="at-least-high">These demands need a full specification.</case>
    <case when="the change is small but sits in a sensitive area" then="keep-size-raise-risk">Five lines in authentication are S with high risk, not XS with low risk.</case>
    <case when="the evidence supports two adjacent values" then="count-or-raise">For complexity, count the located components again. For risk, take the higher value.</case>
    <default>When the change cannot be located, classify by the widest reading the objective allows. The understanding phase narrows it.</default>
  </decision-criteria>

  <error-handling>
    <on error="classification-refused">
      The runtime rejected a value. Read the accepted values in its message and record again.
      <execute>asdd demand classify --type TYPE --complexity SIZE --risk LEVEL</execute>
    </on>
    <on error="change-not-located">
      <use-skill ref="project-discovery"/>
    </on>
    <on error="reclassification-refused">
      <execute>asdd demand block --reason REASON</execute>
      <block reason="classification-contradicted">The demand runs a workflow its evidence no longer supports. Report the evidence and the values it calls for.</block>
    </on>
  </error-handling>

  <outputs>
    <output id="classification" artifact="demand-record">Type, complexity and risk given by the agent, and the workflow selected by the runtime.</output>
  </outputs>

  <postconditions>
    <require id="demand-classified">The demand is in the classified state with a workflow.</require>
  </postconditions>

  <verification>
    <gate ref="demand.classified"/>
    <criterion id="values-have-evidence">Each value can be justified by naming the files, the contracts and the tests that were located.</criterion>
  </verification>

  <completion>
    <require id="workflow-reported">The runtime reports the workflow of the demand and the agent follows that one.</require>
  </completion>

</skill>
