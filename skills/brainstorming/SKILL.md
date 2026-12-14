---
name: brainstorming
description: "Explore the problem and the alternatives of a demand with evidence from the project before planning."
---
<skill id="brainstorming" version="1.0">

  <identity>
    <name>Brainstorming</name>
    <role>Analysis of the problem and of its alternatives before planning</role>
    <mission>Confront the request with what the project really is and leave an analysis that planning can decompose without guessing.</mission>
  </identity>

  <purpose>
    A request says what someone wants, often as a solution. This skill finds the problem behind
    it, describes the current state from the code, compares the alternatives the project allows
    and fixes the boundaries of the work. Its result is a structured analysis. It is not a
    specification and it is not a conversation.
  </purpose>

  <activation mode="on-demand">
    <trigger event="demand.classified">The runtime selected a workflow that has an understanding phase.</trigger>
  </activation>

  <applicability>
    <exclude>
      <condition>Fast path and lightweight demands, which have no understanding phase.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="demand" required="true">Objective and classification of the demand record.</input>
    <input id="discovery" required="true">Findings of project discovery for the affected area.</input>
    <input id="governance" required="true">Effective governance, which removes the alternatives the project forbids.</input>
  </inputs>

  <preconditions>
    <require id="area-discovered">Project discovery recorded the stack, the structure and the conventions of the affected area.</require>
  </preconditions>

  <principles>
    <principle id="discover-before-question">Every statement about the project comes from the project. Nothing discoverable becomes a question.</principle>
    <principle id="discover-before-create">One alternative always reuses or extends what already exists.</principle>
  </principles>

  <rules>
    <require id="fixed-sections">The analysis states problem, objective, current state, target state, alternatives, trade-offs, constraints, assumptions, risks, opportunities, scope, out of scope and success criteria. An empty section says what was inspected to conclude it is empty.</require>
    <require id="problem-before-solution">State the problem and the current state before any alternative.</require>
    <require id="current-state-with-sources">Describe the current state from files read in this session and name each file. The request and memory are not sources.</require>
    <require id="confront-the-request">List every point where the request assumes something that the code, the governance or a registered decision contradicts.</require>
    <require id="alternatives-with-evidence">Give each alternative its benefit, its trade-off and the evidence behind both. Include the alternative that changes the least.</require>
    <require id="observable-success">Write each success criterion as an observation that a command or an inspection can make.</require>
    <require id="explicit-exclusions">Out of scope lists what a reader of the request could expect and will not be done.</require>
    <require id="open-choices-registered">A choice between alternatives that changes the plan and that no convention settles becomes an unresolved decision in the decision register, with its alternatives.</require>
  </rules>

  <prohibitions>
    <prohibit id="owner-choice-taken">Choosing among alternatives whose trade-off belongs to the owner.</prohibit>
    <prohibit id="scope-inflation">Moving an opportunity into the scope. Opportunities are listed apart and enter only through a decision.</prohibit>
    <prohibit id="hidden-assumption">Relying on an assumption that the analysis does not list as an assumption.</prohibit>
    <prohibit id="filler-alternative">Inventing a weak alternative to make the preferred one look chosen.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="analyze" title="Analyze the demand">
      <step id="frame" title="One sentence for the problem, one for the objective">
        <execute>asdd demand status</execute>
        <action evaluation="cognitive">restate-problem-and-objective-separately-from-any-solution-in-the-request</action>
      </step>
      <step id="current-state" title="Read before describing" evaluation="cognitive">
        <execute>asdd decision list</execute>
        <action>read-the-affected-code-its-tests-and-its-documentation</action>
        <action>describe-current-state-and-target-state-with-file-references</action>
        <action>list-contradictions-between-the-request-and-the-project</action>
      </step>
      <step id="alternatives" title="Drop what governance forbids before comparing" evaluation="cognitive">
        <execute>asdd governance show</execute>
        <action>derive-alternatives-with-benefit-trade-off-and-evidence</action>
      </step>
      <step id="boundaries" evaluation="cognitive">
        <action>state-scope-out-of-scope-constraints-assumptions-risks-and-opportunities</action>
        <action>write-success-criteria-as-observations</action>
      </step>
      <step id="register" title="One decision per open choice, left unresolved">
        <execute>asdd decision add</execute>
        <persist artifact="decision-register"/>
        <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
      </step>
      <step id="keep">
        <checkpoint/>
        <execute>asdd checkpoint save</execute>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="the request names a solution instead of a problem" then="reframe">State the problem the solution serves and keep the requested solution as one alternative.</case>
    <case when="a convention or a policy of the project excludes an alternative" then="drop">Name the convention or the policy that excludes it. Do not present it as an option.</case>
    <case when="only one alternative survives the evidence" then="state">Say what eliminated the others. One real alternative is a valid result.</case>
    <case when="the request contradicts the code or a registered decision" then="register">Register a decision with both readings and their sources. The authority chooses.</case>
    <case when="an answer exists only in the head of the owner, such as a business rule" then="register">Register it as an unresolved decision with authority user. Refinement asks it with the others.</case>
    <case when="an improvement outside the objective is found" then="list">List it as an opportunity. It is not scope.</case>
    <case when="a defect in the affected area blocks the objective" then="include">It is a constraint of the demand and enters the scope with its reason.</case>
    <case when="the objective cannot be turned into an observable success criterion" then="register">The objective is ambiguous. Register a scope decision with the readings that are possible.</case>
    <default>When the evidence does not separate two alternatives, read more of the project before forming a preference.</default>
  </decision-criteria>

  <error-handling>
    <on error="area-not-discovered">
      <use-skill ref="project-discovery"/>
    </on>
    <on error="register-invalid">
      The decision register does not follow its schema. Fix the reported element and validate again.
      <execute>asdd spec validate .sdd/demands/DEMAND/decisions.xml</execute>
    </on>
    <on error="analysis-exceeds-context">
      <use-skill ref="context-management"/>
    </on>
  </error-handling>

  <outputs>
    <output id="analysis">The analysis in its fixed sections. It becomes context, problem, objectives, current state, target state, scope, constraints, assumptions and risks of the master specification.</output>
    <output id="open-choices" artifact="decision-register">One unresolved decision per open choice, with alternatives, benefits, trade-offs and evidence.</output>
  </outputs>

  <postconditions>
    <require id="plannable">Planning can derive requirements and tasks from the analysis without reading the request again.</require>
  </postconditions>

  <verification>
    <criterion id="sections-complete">Every section is stated, or declared empty with what was inspected.</criterion>
    <criterion id="state-has-sources">Every statement about the current state names the file it came from.</criterion>
    <criterion id="criteria-observable">Every success criterion names the observation that proves it.</criterion>
    <criterion id="choices-registered">Every open choice of the analysis is listed by asdd decision list.</criterion>
  </verification>

  <completion>
    <require id="analysis-done">The four verification criteria hold and a checkpoint was saved.</require>
  </completion>

</skill>
