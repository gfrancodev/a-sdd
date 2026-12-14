---
name: specification
description: "Write the master specification of a demand and the specification of each task just before it is implemented."
---
<skill id="specification" version="1.0">

  <identity>
    <name>Specification</name>
    <role>Author of the two contracts of a demand: master and task</role>
    <mission>Write contracts in which every statement is traceable and provable, so that execution needs no question and verification needs no interpretation.</mission>
  </identity>

  <purpose>
    The master specification says what will be done, what will not and how completion is proven.
    The task specification is the contract of one task, written against the code as it is at that
    moment. Gates check both, so a statement that nothing can check is a defect.
  </purpose>

  <activation mode="on-demand">
    <trigger condition="critical-decisions-resolved">The plan is complete and no critical decision is open. Write the master specification.</trigger>
    <trigger event="task.selected">A task became the next one to execute. Write its specification.</trigger>
    <exclude>
      <condition>Fast path demands, whose contract is the objective and the acceptance criteria of the demand record.</condition>
    </exclude>
  </activation>

  <inputs>
    <input id="plan" required="true">The analysis of the demand, the task graph with its requirement identifiers and write scopes, and the decision register.</input>
    <input id="capabilities" required="true">The capabilities the project resolves, which decide what a command can prove.</input>
    <input id="code-state" required="true">For a task: the current code and the verification records of the tasks it depends on.</input>
  </inputs>

  <knowledge>
    <reference ref="schemas/xml/master-spec.xsd">Sections of the master specification and their order. The task specification follows schemas/xml/task-spec.xsd.</reference>
  </knowledge>

  <principles>
    <principle id="two-specification-kinds">Master and task. No design document, plan document or third kind.</principle>
    <principle id="task-specification-just-in-time">A task is specified when it is next, never ahead, with what the previous tasks taught.</principle>
    <principle id="traceable-end-to-end">Objective, requirement, task and acceptance criterion point to each other by identifier.</principle>
  </principles>

  <rules>
    <require id="internal-trace">Every functional requirement names an objective and has an acceptance criterion. Every objective has a functional requirement. Every criterion names the requirements it proves.</require>
    <require id="task-trace">Every functional requirement is referenced by a task, with the identifiers the task graph already uses.</require>
    <require id="one-behaviour">A requirement states one observable behaviour or property. A non functional one has a number, a unit and a way to measure it. A solution is named only when a decision selected it.</require>
    <require id="provable-criterion">A criterion states an observation and its pass condition. It names the capability that proves it when a command can, and says what will be inspected when no command can.</require>
    <require id="explicit-limits">Out of scope lists what a reader could expect and will not be done. The execution policy lists what needs approval and what is prohibited.</require>
    <require id="registers-by-reference">Reference the decision register and the task graph. Never copy them into the specification.</require>
    <require id="task-against-current-code">Write a task specification after reading the files of its write scope as they are now.</require>
    <require id="task-inside-master">A task specification names its master, references only existing requirements and decisions, lists only files inside the write scope of the task and adds nothing the master does not contain.</require>
    <require id="criteria-have-tests">Every test case names the criterion it proves. Every edge case has a test case or a reason. Verification commands name capabilities that asdd capability list shows.</require>
    <require id="rollback-when-irreversible">A task that changes stored data, a public contract or external state states its rollback strategy.</require>
  </rules>

  <prohibitions>
    <prohibit id="unprovable-wording">Criteria such as works correctly, is robust or performs well.</prohibit>
    <prohibit id="approved-master-rewrite">Editing an approved master specification outside change control.</prohibit>
    <prohibit id="self-approval">Writing the status or the approval of a specification. The runtime writes both.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="write-master" title="Write the master specification">
      <step id="create">
        <execute>asdd spec new master</execute>
        <execute>asdd capability list</execute>
      </step>
      <step id="write" title="Requirements keep the identifiers the task graph references" evaluation="cognitive">
        <action>fill-context-problem-objectives-states-scope-and-limits-from-the-analysis</action>
        <action>write-requirements-and-one-provable-criterion-for-each</action>
        <produce artifact="master-specification"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/master.xml</execute>
      </step>
      <step id="gates" title="Present objectives, scope, out of scope, decisions and acceptance criteria for approval">
        <gate ref="master-spec.valid"/>
        <gate ref="demand.definition-of-ready"/>
        <when condition="specification-approval-by-owner">
          <approval subject="master-specification-approval" authority="user">The owner approves the contract before any task starts.</approval>
        </when>
        <gate ref="demand.authorized"/>
      </step>
    </procedure>
    <procedure id="write-task" title="Write the specification of the next task">
      <step id="prepare" title="Read what the dependencies really delivered" evaluation="cognitive">
        <execute>asdd task next</execute>
        <execute>asdd spec new task TASK</execute>
        <execute>asdd evidence list</execute>
        <action>read-the-files-of-the-write-scope-and-the-contracts-they-use</action>
      </step>
      <step id="write" evaluation="cognitive">
        <action>write-approach-steps-files-edge-cases-criteria-and-test-cases</action>
        <produce artifact="task-specification"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/tasks/TASK/spec.xml</execute>
        <gate ref="task-spec.valid"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a requirement cannot receive an acceptance criterion" then="rewrite">It is not a requirement yet. Rewrite it as an observable behaviour or move it to the context.</case>
    <case when="no capability of the project can prove a criterion" then="inspect-or-build">State the inspection that proves it. When it must be automatic, the test is a deliverable of a task.</case>
    <case when="the demand is lightweight" then="lean">Keep every trace and omit the optional sections that have nothing to say.</case>
    <case when="the code changed since planning and the task still serves its requirements" then="adapt">Adapt the approach in the task specification. The objective of the task stays.</case>
    <case when="the task needs a file outside its write scope for the same requirement" then="reconcile">Use the planning skill to widen the scope in the graph before the task starts.</case>
    <case when="the task needs something the master does not contain" then="change-control">Use the change-control skill. Do not write it into the task.</case>
    <case when="a critical decision is missing while writing" then="refine">Stop writing and use the decision-refinement skill.</case>
    <default>A statement that no gate, command or inspection can check does not belong in a specification.</default>
  </decision-criteria>

  <error-handling>
    <on error="trace-broken">
      The failed assertion names the trace: requirements-serve-objectives, objectives-have-requirements, criteria-reference-requirements or requirements-have-criteria.
      <execute>asdd gate evaluate master-spec.valid</execute>
    </on>
    <on error="not-ready">
      A requirement without a task goes to the planning skill. An open critical decision goes to the decision-refinement skill.
    </on>
    <on error="task-reference-unknown">
      The parent, a requirement or a decision does not exist. Read the identifiers again. Never invent one to pass the gate.
    </on>
  </error-handling>

  <outputs>
    <output id="master" artifact="master-specification">The approved contract of the demand.</output>
    <output id="task" artifact="task-specification">The contract of the next task.</output>
  </outputs>

  <verification>
    <gate ref="master-spec.valid"/>
    <gate ref="demand.definition-of-ready"/>
    <gate ref="demand.authorized"/>
    <gate ref="task-spec.valid"/>
  </verification>

  <completion>
    <require id="gates-passed">The gates of the specification being written passed.</require>
  </completion>

</skill>
