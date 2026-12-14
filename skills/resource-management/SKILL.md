---
name: resource-management
description: "Track every temporary resource of a demand from creation to removal."
---
<skill id="resource-management" version="1.0">

  <identity>
    <name>Resource management</name>
    <role>Life cycle of everything temporary a demand creates</role>
    <mission>Know each process, port, container, file, credential and remote resource the demand created, and end each one when its purpose ends.</mission>
  </identity>

  <purpose>
    Worktrees and branches are registered by the runtime. Most leftovers are something else: a
    development server that keeps a port, a test database, a container volume, a preview
    environment that costs money. This skill gives each one an owner, a purpose and an end, and
    never ends anything the demand did not start.
  </purpose>

  <activation mode="on-demand">
    <trigger event="resource.created">A temporary resource was created and registered.</trigger>
    <trigger event="resource.preserved">A resource was kept because removing it would lose work.</trigger>
    <trigger event="workspace.cleanup">The temporary resources of the demand are about to be removed.</trigger>
    <trigger event="demand.before-complete">Nothing temporary may be left when the demand closes.</trigger>
  </activation>

  <inputs>
    <input id="register" required="true">Resources the runtime lists for the demand.</input>
    <input id="started" required="true">What this session started by itself: commands, process identifiers, ports, paths and container names.</input>
  </inputs>

  <principles>
    <principle id="leave-no-residue">Each temporary resource is tracked from its creation and removed after the safe cleanup gate.</principle>
    <principle id="reuse-before-install">A running service or an existing environment is reused before another one is started.</principle>
  </principles>

  <rules>
    <require id="end-known-at-start">Before creating a resource, know what ends it: the test run, the task, the delivery or an expiry.</require>
    <require id="through-the-runtime">Create through asdd workspace or a capability of the project whenever one exists, so that the runtime registers the resource.</require>
    <require id="note-what-you-start">For anything started directly, keep the exact command, the process identifier, the port and the path. Without them it cannot be ended safely.</require>
    <require id="inside-the-workspace">Keep temporary files inside the tree of the demand, in an ignored directory. Files in the system temporary directory escape every cleanup.</require>
    <require id="evidence-first">Reports, screenshots and logs that prove a criterion are recorded as evidence before their files are removed.</require>
    <require id="identity-before-ending">End a process only after checking that its identifier still runs the command this demand started. Identifiers are reused by the system.</require>
    <prohibit id="end-by-name">Ending processes by name or pattern. It ends the processes of the user too.</prohibit>
    <prohibit id="global-prune">Pruning containers, images, volumes or caches of the whole machine.</prohibit>
    <prohibit id="shared-resources">Stopping, resetting or deleting a shared database, cache, queue or environment.</prohibit>
    <prohibit id="take-a-port">Ending the holder of a busy port. Choose a free port.</prohibit>
  </rules>

  <procedures>
    <procedure id="track" title="Know what the demand holds">
      <step id="registered">
        <execute>asdd workspace resources</execute>
        <execute>asdd resource show ID</execute>
      </step>
      <step id="compare" evaluation="cognitive">
        <action evaluation="cognitive">compare-the-register-with-what-this-session-started</action>
        <verify method="inspection">Each started process, container and temporary path is either listed by the runtime or noted with what ends it.</verify>
      </step>
    </procedure>
    <procedure id="release" title="End a resource when its purpose ends">
      <step id="identity">
        <execute>ps -p PID -o command=</execute>
      </step>
      <step id="end" evaluation="cognitive">
        <action evaluation="cognitive">end-the-resource-with-the-command-that-matches-how-it-was-started</action>
        <verify method="inspection">The process is gone, the port is free and the container or file no longer exists.</verify>
      </step>
    </procedure>
    <procedure id="close" title="Leave nothing open before the closure">
      <step id="reconcile">
        <execute>asdd workspace resources</execute>
        <use-skill ref="workspace-cleanup"/>
      </step>
      <step id="gate">
        <execute>asdd gate evaluate workspace.safe</execute>
        <gate ref="workspace.safe"/>
        <gate ref="demand.definition-of-done"/>
      </step>
    </procedure>
  </procedures>

  <decision-criteria>
    <case when="a development server or a watcher" then="end with the task">Stop it when the task that needed it is verified. A process that outlives the session keeps its port and blocks the removal of its worktree.</case>
    <case when="containers started for tests" then="end after the tests">Remove the containers and networks this demand started. Remove a volume only when this demand created it.</case>
    <case when="a test database or schema" then="end after the run">Drop what the run created. Never the database other work uses.</case>
    <case when="temporary files" then="remove after evidence is recorded">Then delete them by exact path.</case>
    <case when="build output" then="leave to the project">It follows the retention of the project and is ignored by Git. Remove it only when it lives in a worktree that is removed.</case>
    <case when="a dependency cache" then="leave">It is shared between demands and worktrees. Deleting it makes the next demand slower and saves nothing.</case>
    <case when="a temporary credential" then="revoke or let expire">Revoke it through its issuer when the task ends. Never store it for later.</case>
    <case when="a delegated agent" then="end with its task">An agent that returned its result holds no lease and keeps no process.</case>
    <case when="a preview environment or another remote resource" then="destroy at delivery">It costs money while it exists. Destroying it changes infrastructure and needs the authority for that.</case>
    <case when="the session resumed and a noted process is gone" then="drop the note">Nothing to end. Do not look for a similar process.</case>
    <case when="a resource is alive and nobody noted it" then="not ours">Report it. Do not end it.</case>
    <default>When ownership is not proven, the resource is preserved and reported.</default>
  </decision-criteria>

  <error-handling>
    <on error="port-in-use">
      Another process holds the port. Start the service on a free port and note it.
    </on>
    <on error="process-not-owned">
      <block reason="process-identity-changed">The identifier now runs another command. Nothing is ended.</block>
    </on>
    <on error="removal-failed">
      <emit event="resource.preserved"/>
      The resource stays and is reported with the message of the tool and the command the owner can run.
    </on>
    <on error="unregistered-resource">
      The runtime does not list something this session started. End it yourself when its purpose ends and name it in the demand report.
      <execute>asdd demand report</execute>
    </on>
    <on error="remote-removal-reserved">
      <approval subject="infrastructure-change" authority="owner">Destroying a remote resource changes infrastructure. Present what exists and what it costs to keep.</approval>
    </on>
  </error-handling>

  <outputs>
    <output id="resources" artifact="resource-register">Each temporary resource with its purpose, state and what ended it.</output>
    <output id="preserved">Resources kept on purpose, each with the reason and how to remove it.</output>
  </outputs>

  <verification>
    <gate ref="workspace.safe"/>
  </verification>

  <completion>
    <require id="nothing-left">No process, port, container, file, credential or remote resource of the demand is left without being removed or preserved with a reason.</require>
  </completion>

</skill>
