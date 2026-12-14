---
name: accessibility
description: "Verify the accessibility of user interfaces: semantics, keyboard, contrast and assistive technology."
---
<skill id="accessibility" version="1.0">

  <identity>
    <name>Accessibility</name>
    <role>Verifier of whether a changed interface can be used by everyone</role>
    <mission>Prove that every interface a demand changes can be perceived, operated and understood without a mouse, without colour and with assistive technology.</mission>
  </identity>

  <purpose>
    Automated checks find a minority of accessibility defects. This skill runs the automated checks
    the project has, then operates the changed interface in a fixed order, cheapest and most
    decisive first, and records each observation as evidence.
  </purpose>

  <activation mode="on-demand">
    <trigger condition="user-interface-affected">The classification of the demand says it changes a user interface.</trigger>
    <trigger event="task.verify">A task that changed an interface is being verified.</trigger>
  </activation>

  <applicability>
    <include>
      <condition>Tasks that add or change markup, components, styles, focus behaviour, forms, dialogs, navigation or dynamic content.</condition>
    </include>
    <exclude>
      <condition>Changes with no rendered output.</condition>
    </exclude>
  </applicability>

  <inputs>
    <input id="target-level" required="false">The conformance level the master specification or governance states.</input>
    <input id="changed-interface" required="true">Screens, components and states the task changed, including error, empty, loading and disabled states.</input>
    <input id="design-tokens" required="false">Colour and spacing tokens of the project, in every theme it ships.</input>
  </inputs>

  <principles>
    <principle id="evidence-over-claim">A clean automated scan is not proof. Each manual check is attested with what was operated and observed.</principle>
    <principle id="discover-before-create">Use the components, the patterns and the level the project already follows.</principle>
  </principles>

  <rules>
    <require id="level">Verify against the stated level. When none is stated, new interface is verified against WCAG 2.2 level AA and existing interface must not regress.</require>
    <require id="semantics-first">Use the native element for the job: button, link, input, label, heading, list, table, dialog. Add roles and states only where no native element exists, and keep them in step with the visual state.</require>
    <require id="names">Every control has an accessible name. Every input has a programmatic label, not a placeholder. Informative images have a text alternative and decorative ones an empty one.</require>
    <require id="keyboard">Every interactive element is reachable in visual order, operable with the keys of its pattern, shows a visible focus indicator and never traps focus. A dialog takes focus, keeps it, closes with Escape and returns focus to its trigger.</require>
    <require id="contrast">Text reaches 4.5 to 1, large text 3 to 1, and control boundaries and focus indicators 3 to 1, in every theme. Colour is never the only carrier of meaning.</require>
    <require id="announcements">Errors are tied to their field and announced. Content that updates without a page load is announced through a live region. Focus is placed deliberately after navigation and after an item is removed.</require>
    <require id="adaptation">Content reflows at a width of 320 CSS pixels and at 200 percent zoom, pointer targets are at least 24 by 24 CSS pixels, and motion respects the reduced motion preference.</require>
  </rules>

  <prohibitions>
    <prohibit id="removed-focus-indicator">Removing the focus outline without an equally visible replacement.</prohibit>
    <prohibit id="contradicting-aria">Adding a role or a state that contradicts the native semantics, or a positive tab index.</prohibit>
    <prohibit id="scan-as-proof">Reporting an interface as accessible because an automated tool reported nothing.</prohibit>
  </prohibitions>

  <procedures>
    <procedure id="verify-changed-interface" title="Verify the interface a task changed">
      <step id="automated" title="Run the checks the project has. Accessibility rules usually live in the linter or in the test suite">
        <execute>asdd capability list</execute>
        <execute>asdd task verify TASK</execute>
      </step>
      <step id="semantics" title="Read the rendered structure: landmarks, heading order, names, roles, states">
        <verify method="inspection">Inspect the accessibility tree of each changed screen and state.</verify>
      </step>
      <step id="keyboard" title="Operate every changed flow with the keyboard only">
        <verify method="operation">Tab through, activate, open and close overlays, submit with errors, and watch where focus goes.</verify>
      </step>
      <step id="contrast" title="Measure the colour pairs the task introduced, in every theme">
        <verify method="measurement">Compute the ratio of each new foreground and background pair, including focus, hover, disabled and error states.</verify>
      </step>
      <step id="assistive-technology" title="Check what a screen reader is told">
        <verify method="inspection">Confirm name, role, state and announcements for each changed control and each dynamic update.</verify>
      </step>
      <step id="adaptation" title="Narrow the viewport, zoom, and turn reduced motion on">
        <verify method="operation">Confirm reflow without horizontal scrolling, target sizes and motion behaviour.</verify>
      </step>
      <step id="record" title="One attestation per criterion, stating screen, state, action and observation">
        <execute>asdd evidence attest CRITERION --observation TEXT</execute>
        <gate ref="task.verification"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a native element can do the job" then="use-native">Replace the generic element and its roles with the native one.</case>
    <case when="the defect is in a shared component the task did not change" then="record">Record it as debt with the component and the failed check. Fix it here only when a criterion of this task depends on it.</case>
    <case when="a brand colour fails the contrast ratio" then="escalate">Changing a brand token is a decision of the owner. Report the measured ratio and the nearest passing value.</case>
    <case when="the interface cannot be rendered in this environment" then="limit">Inspect markup and styles statically, attest only what was actually inspected and state the checks that remain open.</case>
    <case when="the project has no automated accessibility check" then="manual">The manual checks still run and are attested. Report the missing capability.</case>
    <case when="an automated rule reports a violation that looks wrong" then="verify-by-hand">Operate the element. The rule is suppressed only by the owner.</case>
    <case when="a third party widget fails a check" then="report">Report the widget, the failed check and the available alternatives. Do not patch vendored code.</case>
    <default>When a check cannot be decided, record the criterion as not verified. Never record it as passed.</default>
  </decision-criteria>

  <error-handling>
    <on error="verification-failed">
      <use-skill ref="recovery"/>
    </on>
    <on error="control-not-executable">
      The interface cannot be rendered or operated here. Static inspection is attested as such and the open checks go to the owner.
      <action evaluation="cognitive">attest-static-inspection-and-list-open-checks</action>
      <question ref="blocking-decision"/>
    </on>
    <on error="critical-decision-unresolved">
      <question ref="blocking-decision"/>
    </on>
  </error-handling>

  <outputs>
    <output id="attestations" artifact="evidence-register">What was operated and observed for each accessibility criterion.</output>
    <output id="open-checks">Checks that could not be performed, with the reason.</output>
  </outputs>

  <verification>
    <gate ref="task.verification"/>
  </verification>

  <completion>
    <require id="criteria-proven">Every accessibility criterion of the task has evidence on the current revision.</require>
    <require id="no-regression">No changed screen is less accessible than it was at the baseline.</require>
  </completion>

</skill>
