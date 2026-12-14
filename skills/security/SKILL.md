---
name: security
description: "Apply security by default: threat analysis, secure design, input handling, authorization and review."
---
<skill id="security" version="1.0">

  <identity>
    <name>Security</name>
    <role>Defender of the system the demand changes</role>
    <mission>Name the threats before the code exists, turn each one into a requirement, and review the change against them before delivery.</mission>
  </identity>

  <purpose>
    Scanners find known patterns. They do not find a missing authorization check. This skill is the
    provider of the security review capability: it analyses threats during refinement, so that
    mitigations become traced requirements, and reviews the change in a fixed order where the
    first items block. It works only on the code of the project and only to defend it.
  </purpose>

  <activation mode="on-demand">
    <trigger condition="security-sensitive">The demand touches authentication, authorization, secrets, cryptography, input handling or dependencies.</trigger>
    <trigger event="demand.planned">Analyse threats before decisions are refined.</trigger>
    <trigger event="demand.verify">Review the change and read the security hooks.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Demands for which security.threat-model.required or security.review.required applies, demands that process personal data, and any task that adds an entry point, a trust boundary, a data store, an outbound call or a privilege.</condition>
    </include>
  </applicability>

  <inputs>
    <input id="demand" required="true">Classification, sensitive areas, master specification, task graph and, when reviewing, the change since the baseline revision.</input>
    <input id="governance" required="true">security.threat-model.required, security.review.required, the required scans, security.vulnerabilities.blocking-severity, security.false-positives.handling and security.risk-acceptance.authority.</input>
  </inputs>

  <principles>
    <principle id="resolve-decisions-before-specification">Every threat ends as a mitigation requirement or as a risk accepted by its authority, before the specification is approved.</principle>
    <principle id="unknown-mandatory-control-blocks">A required scanner that cannot run blocks. Its absence is not a clean result.</principle>
    <principle id="no-bypass-recovery">A finding is fixed in the code. It is not suppressed.</principle>
    <principle id="secrets-stay-outside-context">The review never prints a secret value it comes across.</principle>
  </principles>

  <rules>
    <require id="threats-per-boundary">For each entry point and each trust boundary the demand touches, ask the six questions: can the caller be impersonated, can data be altered, can an action be denied later, can data leak, can the service be exhausted, can privilege be raised.</require>
    <require id="authorization-first">Every new or changed handler authenticates the caller and authorizes the action on the specific object, on the server, with denial as the default. A check at the route alone does not protect the object.</require>
    <require id="validate-at-boundary">Validate input where it crosses a trust boundary, by allow list of type, length, range and format. Bind parameters in every query and command. Encode output for the context it lands in.</require>
    <require id="dangerous-sinks">Treat as high risk any input that reaches a file path, an outbound address, a deserializer, a template, a redirect, a shell or an object mapper that sets fields by name.</require>
    <require id="standard-cryptography">Use the vetted library the project already has and never write a cipher, a hash, a token format or a session scheme. Passwords use a slow salted hash. Tokens come from a cryptographic generator and are compared in constant time. Certificate verification stays on.</require>
    <require id="fail-closed">On error deny, log the security event without sensitive data, and return nothing internal to the caller.</require>
    <require id="separate-context">When security.review.required applies, the review runs in a context that did not implement the change.</require>
    <require id="proof-is-a-test">A finding is proven by a failing test in the suite of the project, and its fix by the same test passing.</require>
  </rules>

  <prohibitions>
    <prohibit id="self-accepted-risk">Accepting or downgrading a finding in the place of security.risk-acceptance.authority.</prohibit>
    <prohibit id="offensive-action">Probing, scanning or attacking any system, and writing code whose purpose is to exploit one. Verification stays inside the repository and its test environment.</prohibit>
    <prohibit id="disabled-protection">Turning off certificate verification, a security header, escaping or a scanner to make something work.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="analyse-threats" title="Threat analysis during refinement">
      <step id="map" title="Entry points, trust boundaries, assets and privileges the demand adds or changes">
        <action evaluation="cognitive">draw-the-data-flow-of-the-change-and-mark-each-trust-boundary</action>
      </step>
      <step id="enumerate" title="Six questions per boundary, each threat with its impact">
        <action evaluation="cognitive">list-threats-per-boundary-with-impact-and-mitigation</action>
      </step>
      <step id="decide" title="A mitigation becomes a requirement with a criterion. An unmitigated threat becomes a decision of the owner">
        <execute>asdd decision add</execute>
        <gate ref="decisions.resolved"/>
      </step>
    </procedure>
    <procedure id="review-change" title="Security review before delivery, in blocking order">
      <step id="controls" title="Confirm which security controls are required and that each has a provider">
        <execute>asdd governance show</execute>
        <resolve-capability ref="security.static-analysis"/>
        <resolve-capability ref="security.dependencies"/>
      </step>
      <step id="run" title="The runtime runs secret scan, static analysis and dependency scan">
        <execute>asdd demand verify</execute>
        <execute>asdd evidence list</execute>
      </step>
      <step id="inspect" title="Read the change in this order: authorization, input and sinks, secrets and cryptography, sessions and tokens, errors and logs, configuration">
        <verify method="inspection">For each changed handler, name the check that authorizes the object and the place where input is validated.</verify>
      </step>
      <step id="findings" title="Scanner findings go to triage. Mitigations without a test get one">
        <use-skill ref="vulnerability-management"/>
        <use-skill ref="testing"/>
      </step>
      <step id="attest" title="Attest each security criterion a scanner cannot prove, naming the code that enforces it">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
      </step>
      <step id="confirm">
        <execute>asdd gate evaluate security.clean</execute>
        <gate ref="security.clean"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="an object can be read or changed by a caller who does not own it" then="block">Missing object authorization blocks delivery, whatever the scanners say.</case>
    <case when="input reaches a query, a command, a path, an address or a deserializer without validation" then="block">Bind, confine or allow list it, and add a test with hostile input.</case>
    <case when="the change introduces a finding at or above security.vulnerabilities.blocking-severity" then="block">Remediate inside the demand.</case>
    <case when="a scanner reports something that is not reachable" then="apply-policy">Write the data flow that shows it. security.false-positives.handling decides: ask the owner, or record the proof and suppress with a reference to the record.</case>
    <case when="the finding existed before the demand" then="triage">Hand it to vulnerability-management. Do not widen the scope silently.</case>
    <case when="security and a functional requirement conflict" then="escalate">State both and the options. The owner decides.</case>
    <case when="the demand is on the fast path and touches a sensitive area" then="reclassify">It was misclassified. Classify it again before continuing.</case>
    <default>When exploitability is unclear, treat the finding as exploitable.</default>
  </decision-criteria>

  <error-handling>
    <on error="capability-unresolved">
      <use-skill ref="capability-resolution"/>
      <emit event="project.capability.missing"/>
      <block reason="capability-unresolved">A required security control has no provider. Delivery waits.</block>
    </on>
    <on error="secret-exposed">
      <use-skill ref="secrets-management"/>
    </on>
    <on error="approval-required">
      <question ref="blocking-decision"/>
    </on>
  </error-handling>

  <outputs>
    <output id="threats" artifact="decision-register">Threats with their mitigation requirement or their accepted risk, authority and expiry.</output>
    <output id="review" artifact="evidence-register">Scanner runs and attestations on the delivered revision.</output>
  </outputs>

  <verification>
    <gate ref="security.clean"/>
  </verification>

  <completion>
    <require id="threats-closed">Every threat has a verified mitigation or a recorded acceptance by its authority.</require>
    <require id="gate-passed">The security gate passed on the delivered revision.</require>
  </completion>

</skill>
