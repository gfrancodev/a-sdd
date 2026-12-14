<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of an evaluation matrix that a schema cannot state</title>
  <pattern id="harness">
    <rule context="harness">
      <assert test="some $argument in command/arg satisfies contains($argument, '{prompt}')">The command of the harness <value-of select="@id"/> has no place for the prompt.</assert>
      <assert test="not(model-arguments) or (some $argument in model-arguments/arg satisfies contains($argument, '{model}'))">The model arguments of the harness <value-of select="@id"/> have no place for the model.</assert>
    </rule>
  </pattern>
</schema>
