<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of a master specification that a schema cannot state</title>
  <pattern id="traceability">
    <rule context="requirement[@objective]">
      <assert test="every $objective in tokenize(normalize-space(@objective), ' ') satisfies $objective = /specification//objective/@id">The requirement <value-of select="@id"/> serves an objective that the specification does not state.</assert>
    </rule>
    <rule context="criterion[@requirement]">
      <assert test="every $requirement in tokenize(normalize-space(@requirement), ' ') satisfies $requirement = /specification//requirement/@id">The criterion <value-of select="@id"/> verifies a requirement that the specification does not state.</assert>
    </rule>
    <rule context="objective[@id]">
      <assert test="some $requirement in /specification//requirement satisfies @id = tokenize(normalize-space($requirement/@objective), ' ')">No requirement serves the objective <value-of select="@id"/>.</assert>
    </rule>
  </pattern>
</schema>
