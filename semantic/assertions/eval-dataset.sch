<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of an evaluation dataset that a schema cannot state</title>
  <pattern id="commands">
    <rule context="step/run">
      <assert test="arg[1] = ('asdd', 'git')">The step <value-of select="../@id"/> runs <value-of select="arg[1]"/>. A scenario runs only asdd and git.</assert>
    </rule>
  </pattern>
  <pattern id="judgment">
    <rule context="scenario[step/prompt]">
      <assert test="step[prompt]/following-sibling::step[run]">The scenario <value-of select="@id"/> hands a prompt to an agent and checks nothing after it. What an agent did is judged by commands.</assert>
    </rule>
    <rule context="scenario">
      <assert test="count(step/@id) = count(distinct-values(step/@id))">The scenario <value-of select="@id"/> has two steps with the same identifier.</assert>
    </rule>
  </pattern>
</schema>
