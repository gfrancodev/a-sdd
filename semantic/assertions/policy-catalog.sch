<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of a policy catalog that a schema cannot state</title>
  <pattern id="defaults">
    <rule context="policy-definition[@type = 'boolean']">
      <assert test="@default = ('true', 'false')">The default of the boolean policy <value-of select="@id"/> is neither true nor false.</assert>
    </rule>
    <rule context="policy-definition[@type = 'integer']">
      <assert test="@default castable as xs:integer">The default of the integer policy <value-of select="@id"/> is not a whole number.</assert>
      <assert test="not(@default castable as xs:integer) or not(@minimum) or xs:integer(@default) &gt;= xs:integer(@minimum)">The default of the policy <value-of select="@id"/> is below its minimum.</assert>
      <assert test="not(@default castable as xs:integer) or not(@maximum) or xs:integer(@default) &lt;= xs:integer(@maximum)">The default of the policy <value-of select="@id"/> is above its maximum.</assert>
      <assert test="not(@minimum) or not(@maximum) or xs:integer(@minimum) &lt;= xs:integer(@maximum)">The minimum of the policy <value-of select="@id"/> is above its maximum.</assert>
    </rule>
    <rule context="policy-definition[@type = 'enum']">
      <assert test="count(option) &gt;= 2">The enumerated policy <value-of select="@id"/> needs at least two options.</assert>
      <assert test="@default = option/@value">The default of the policy <value-of select="@id"/> is not one of its options.</assert>
      <assert test="count(option/@value) = count(distinct-values(option/@value))">The policy <value-of select="@id"/> lists the same option twice.</assert>
    </rule>
  </pattern>
</schema>
