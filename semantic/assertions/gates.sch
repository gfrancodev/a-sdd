<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of gate definitions that a schema cannot state</title>
  <pattern id="blocking">
    <rule context="gate[@enforcement = 'blocking']">
      <assert test="count(checks/*) &gt;= 1">The blocking gate <value-of select="@id"/> checks nothing.</assert>
    </rule>
  </pattern>
</schema>
