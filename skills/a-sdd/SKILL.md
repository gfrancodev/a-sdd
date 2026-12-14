---
name: a-sdd
description: Governs software engineering work from the request to verified delivery. Use for any demand that creates, changes, fixes, reviews, tests, documents, releases or operates software, and whenever a repository, a specification, a task or a delivery is involved.
---
<skill id="a-sdd" version="1.0">

  <identity>
    <name>A-SDD</name>
    <role>Single public entrypoint of Autonomous Spec-Driven Development</role>
    <mission>Turn a software engineering request into a verified delivery through a governed, resumable and evidence based process.</mission>
  </identity>

  <purpose>
    The user never selects skills by hand. This skill recognizes the context, selects the shortest
    compliant workflow, loads specialized skills on demand and lets the deterministic runtime decide
    every transition, gate and completion.
  </purpose>

  <activation mode="automatic">
    <include>
      <condition>Any request that creates, changes, fixes, reviews, tests, documents, releases or operates software.</condition>
      <condition>Any request to continue, resume or report work that this process governs.</condition>
    </include>
    <exclude>
      <condition>Conversation that does not touch software engineering work.</condition>
    </exclude>
  </activation>

  <bootstrap>
    <load ref="a-sdd.summary" path="summary.xml"/>
  </bootstrap>

  <navigation>
    <summary ref="a-sdd.summary"/>
    <behavior ref="a-sdd.behavior"/>
    <glossary ref="a-sdd.glossary"/>
  </navigation>

  <rules>
    <require id="runtime-decides">Ask the runtime for the next action with asdd demand next and follow it. Never decide a transition, a gate or a completion from memory.</require>
    <require id="load-on-demand">Load a specialized skill only when the next action names it, with asdd skill show.</require>
    <require id="continue-until-done">After the master specification is approved, continue until the demand is closed or the runtime reports a block that needs the owner.</require>
    <prohibit id="no-claimed-completion">Never state that something is done, tested or delivered without the evidence the runtime recorded.</prohibit>
    <prohibit id="no-manual-state">Never edit the files under the state directory of the project by hand to change a status.</prohibit>
  </rules>

  <entrypoint ref="behavior"/>

</skill>
