<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of a decision register that a schema cannot state</title>
  <pattern id="selection">
    <rule context="decision[selected]">
      <assert test="selected/@ref = alternatives/alternative/@id">The decision <value-of select="@id"/> selects an alternative that it does not list.</assert>
    </rule>
    <rule context="decision[@status = 'confirmed']">
      <assert test="selected or not(alternatives)">The decision <value-of select="@id"/> is confirmed without a selected alternative.</assert>
      <assert test="normalize-space(justification) != ''">The decision <value-of select="@id"/> is confirmed without a justification.</assert>
    </rule>
  </pattern>
  <pattern id="alternatives">
    <rule context="decision[alternatives]">
      <assert test="count(alternatives/alternative/@id) = count(distinct-values(alternatives/alternative/@id))">The decision <value-of select="@id"/> has two alternatives with the same identifier.</assert>
    </rule>
  </pattern>
</schema>
