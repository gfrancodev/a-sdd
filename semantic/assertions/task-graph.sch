<?xml version="1.0" encoding="UTF-8"?>
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xpath3">
  <title>Rules of a task graph that a schema cannot state</title>
  <pattern id="dependencies">
    <rule context="task">
      <assert test="not(dependencies/task-ref/@id = @id)">The task <value-of select="@id"/> depends on itself.</assert>
      <assert test="every $dependency in dependencies/task-ref/@id satisfies $dependency = ancestor::task-graph//task/@id">The task <value-of select="@id"/> depends on a task that the graph does not hold.</assert>
      <assert test="count(dependencies/task-ref/@id) = count(distinct-values(dependencies/task-ref/@id))">The task <value-of select="@id"/> lists the same dependency twice.</assert>
    </rule>
  </pattern>
  <pattern id="identity">
    <rule context="task-graph">
      <assert test="count(.//task/@id) = count(distinct-values(.//task/@id))">Two tasks of the graph have the same identifier.</assert>
    </rule>
  </pattern>
</schema>
