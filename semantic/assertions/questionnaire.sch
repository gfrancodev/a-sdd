<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of a questionnaire that a schema cannot state</title>
  <pattern id="recommendation">
    <rule context="question[recommendation/@option]">
      <assert test="recommendation/@option = alternatives/option/@id">The question <value-of select="@id"/> recommends an option that it does not offer.</assert>
    </rule>
  </pattern>
  <pattern id="options">
    <rule context="question[alternatives]">
      <assert test="count(alternatives/option/@id) = count(distinct-values(alternatives/option/@id))">The question <value-of select="@id"/> has two options with the same identifier.</assert>
      <assert test="count(alternatives/option/@value) = count(distinct-values(alternatives/option/@value))">The question <value-of select="@id"/> has two options that set the same value.</assert>
      <assert test="count(alternatives/option) &gt;= 2 or alternatives/@allow-custom = 'true'">The question <value-of select="@id"/> offers no choice: it needs two options or a custom answer.</assert>
    </rule>
  </pattern>
</schema>
