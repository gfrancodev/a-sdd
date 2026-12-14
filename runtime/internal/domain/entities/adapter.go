package entities

// Kinds of the steps that build the package of a harness.
const (
	AdapterStepRender  = "render"
	AdapterStepCopy    = "copy"
	AdapterStepLibrary = "library"
)

// Scopes of a deployment of a package.
const (
	AdapterScopePackage = "package"
	AdapterScopeProject = "project"
	AdapterScopeUser    = "user"
)

// What a deployment does to one file.
const (
	AdapterActionCreate  = "create"
	AdapterActionReplace = "replace"
	AdapterActionUpdate  = "update"
	AdapterActionRemove  = "remove"
	AdapterActionRestore = "restore"
)

// AdapterEvent maps one native event of a harness to a canonical event.
type AdapterEvent struct {
	Native    string
	Canonical string
	Blocking  bool
	Note      string
}

// AdapterUnsupportedEvent is a canonical event the harness cannot raise.
type AdapterUnsupportedEvent struct {
	Canonical string
	Reason    string
}

// AdapterCapability states whether the harness supports one capability.
type AdapterCapability struct {
	ID        string
	Supported bool
	Note      string
}

// AdapterStep is one step that builds the package of a harness.
type AdapterStep struct {
	Kind       string
	Source     string
	Target     string
	Executable bool
	Repository bool
}

// AdapterTarget is where the package goes for one scope, relative to the directory given.
type AdapterTarget struct {
	Scope string
	Path  string
	Note  string
}

// Adapter describes how one harness loads the plugin and how its hooks are translated.
type Adapter struct {
	ID              string
	Version         string
	Harness         string
	Name            string
	Level           string
	Verification    string
	VerifiedVersion string
	Protocol        string
	Events          []AdapterEvent
	Unsupported     []AdapterUnsupportedEvent
	Capabilities    []AdapterCapability
	Steps           []AdapterStep
	Targets         []AdapterTarget
	Instructions    []string
	Limitations     []string
}

// Event returns the mapping of a native event.
func (a Adapter) Event(native string) (AdapterEvent, bool) {
	for _, event := range a.Events {
		if event.Native == native {
			return event, true
		}
	}
	return AdapterEvent{}, false
}

// Target returns where the package goes for a scope.
func (a Adapter) Target(scope string) (AdapterTarget, bool) {
	for _, target := range a.Targets {
		if target.Scope == scope {
			return target, true
		}
	}
	return AdapterTarget{}, false
}

// AdapterHookInput is the payload of a harness hook in the terms of the runtime.
// It never carries the raw payload, only what a guard needs.
type AdapterHookInput struct {
	Tool             string
	Command          string
	Paths            []string
	Access           string
	ProjectDirectory string
	Continuing       bool
}

// AdapterHookVerdict is what the runtime decided about a harness event.
type AdapterHookVerdict struct {
	Decision string
	Reason   string
	Context  string
}

// AdapterHookAnswer is what the process writes back to the harness.
type AdapterHookAnswer struct {
	Output   []byte
	Message  string
	ExitCode int
}

// AdapterOrientation is what an agent needs to know when a session starts.
type AdapterOrientation struct {
	Initialized bool
	ProjectRoot string
	Demand      string
	State       string
	Phase       string
	OpenTasks   int
	Next        string
}

// AdapterTemplateContext holds the values a template can read. Every group is a map
// so that templates use lower case names.
type AdapterTemplateContext struct {
	Plugin  map[string]string
	Runtime map[string]string
	Skill   map[string]string
	Agent   map[string]string
	Harness map[string]string
	Events  []map[string]string
}

// AdapterFile is one file of a package.
type AdapterFile struct {
	Path       string
	Content    []byte
	Executable bool
	Repository bool
}

// AdapterPackage is the set of files one harness loads.
type AdapterPackage struct {
	Adapter Adapter
	Files   []AdapterFile
}

// AdapterDeployedFile is one file a deployment wrote.
type AdapterDeployedFile struct {
	Path       string `json:"path"`
	Checksum   string `json:"sha256"`
	Executable bool   `json:"executable,omitempty"`
	Replaced   bool   `json:"replaced,omitempty"`
}

// AdapterManifest records what a deployment wrote, so that it can be removed exactly.
type AdapterManifest struct {
	Harness string                `json:"harness"`
	Scope   string                `json:"scope"`
	Version string                `json:"version"`
	Files   []AdapterDeployedFile `json:"files"`
}

// File returns the record of a path.
func (m AdapterManifest) File(path string) (AdapterDeployedFile, bool) {
	for _, file := range m.Files {
		if file.Path == path {
			return file, true
		}
	}
	return AdapterDeployedFile{}, false
}

// AdapterAction is what a deployment does to one file.
type AdapterAction struct {
	Path   string
	Action string
}

// AdapterDeployment is the result of writing or removing a package.
type AdapterDeployment struct {
	Harness      string
	Scope        string
	Directory    string
	Location     string
	DryRun       bool
	Actions      []AdapterAction
	Instructions []string
}
