package xmlstore

import "encoding/xml"

const documentVersion = "1.0"

type projectModel struct {
	modelMarker
	XMLName       xml.Name `xml:"project"`
	ID            string   `xml:"id,attr"`
	Version       string   `xml:"version,attr"`
	Protocol      string   `xml:"protocol,attr"`
	Profile       string   `xml:"profile,attr"`
	State         string   `xml:"state,attr"`
	InitializedAt string   `xml:"initialized-at,attr"`
	Name          string   `xml:"name"`
	Repository    struct {
		VCS           string `xml:"vcs,attr"`
		DefaultBranch string `xml:"default-branch,attr,omitempty"`
		Provider      string `xml:"provider,attr,omitempty"`
	} `xml:"repository"`
	Maturity *struct {
		Level string `xml:"level,attr"`
	} `xml:"maturity"`
}

type specificationOutlineModel struct {
	modelMarker
	ID         string `xml:"id,attr"`
	Status     string `xml:"status,attr"`
	Objectives []struct {
		ID string `xml:"id,attr"`
	} `xml:"objectives>objective"`
	Functional []struct {
		ID        string `xml:"id,attr"`
		Objective string `xml:"objective,attr"`
	} `xml:"requirements>functional>requirement"`
	Criteria []criterionModel `xml:"acceptance-criteria>criterion"`
}

type traceLinkModel struct {
	XMLName xml.Name
	Ref     string `xml:"ref,attr"`
	Status  string `xml:"status,attr,omitempty"`
}

type traceModel struct {
	Requirement string           `xml:"requirement,attr"`
	Status      string           `xml:"status,attr"`
	Links       []traceLinkModel `xml:",any"`
}

type traceabilityModel struct {
	modelMarker
	XMLName     xml.Name     `xml:"traceability"`
	Demand      string       `xml:"demand,attr"`
	Version     string       `xml:"version,attr"`
	GeneratedAt string       `xml:"generated-at,attr"`
	Revision    string       `xml:"revision,attr,omitempty"`
	Traces      []traceModel `xml:"trace"`
}

type closureObjectiveModel struct {
	Ref    string `xml:"ref,attr"`
	Status string `xml:"status,attr"`
	Text   string `xml:",chardata"`
}

type closureGateModel struct {
	Ref    string `xml:"ref,attr"`
	Status string `xml:"status,attr"`
}

type closureGapModel struct {
	ID       string `xml:"id,attr"`
	Severity string `xml:"severity,attr"`
	Text     string `xml:",chardata"`
}

type closureModel struct {
	modelMarker
	XMLName    xml.Name                `xml:"closure"`
	Demand     string                  `xml:"demand,attr"`
	Version    string                  `xml:"version,attr"`
	Delivery   string                  `xml:"delivery,attr"`
	Revision   string                  `xml:"revision,attr"`
	ClosedAt   string                  `xml:"closed-at,attr"`
	Summary    string                  `xml:"summary"`
	Objectives []closureObjectiveModel `xml:"objective"`
	Gates      []closureGateModel      `xml:"gate"`
	Gaps       []closureGapModel       `xml:"gap"`
}

type classificationFieldModel struct {
	ID    string `xml:"id,attr"`
	Value string `xml:"value,attr"`
}

type criterionModel struct {
	ID          string `xml:"id,attr"`
	Requirement string `xml:"requirement,attr,omitempty"`
	Capability  string `xml:"capability,attr,omitempty"`
	Text        string `xml:",chardata"`
}

type demandModel struct {
	modelMarker
	XMLName        xml.Name             `xml:"demand"`
	ID             string               `xml:"id,attr"`
	Version        string               `xml:"version,attr"`
	State          string               `xml:"state,attr"`
	Delivery       string               `xml:"delivery,attr"`
	DeliveryTarget string               `xml:"delivery-target,attr"`
	CreatedAt      string               `xml:"created-at,attr"`
	UpdatedAt      string               `xml:"updated-at,attr"`
	Title          string               `xml:"title"`
	Request        string               `xml:"request"`
	Classification *classificationModel `xml:"classification"`
	Objective      string               `xml:"objective,omitempty"`
	Criteria       *criteriaModel       `xml:"acceptance-criteria"`
	Workspace      *workspaceModel      `xml:"workspace"`
}

type classificationModel struct {
	Type       string                     `xml:"type,attr"`
	Complexity string                     `xml:"complexity,attr"`
	Risk       string                     `xml:"risk,attr"`
	Workflow   string                     `xml:"workflow,attr"`
	Fields     []classificationFieldModel `xml:"field"`
	Rationale  string                     `xml:"rationale,omitempty"`
}

type criteriaModel struct {
	Items []criterionModel `xml:"criterion"`
}

type workspaceModel struct {
	Branch     string `xml:"branch,attr,omitempty"`
	BaseBranch string `xml:"base-branch,attr,omitempty"`
	Worktree   string `xml:"worktree,attr,omitempty"`
}

type taskModel struct {
	ID           string `xml:"id,attr"`
	Status       string `xml:"status,attr"`
	Priority     string `xml:"priority,attr"`
	Required     *bool  `xml:"required,attr"`
	Title        string `xml:"title"`
	Objective    string `xml:"objective"`
	Dependencies *struct {
		Items []struct {
			ID string `xml:"id,attr"`
		} `xml:"task-ref"`
	} `xml:"dependencies"`
	Requirements *struct {
		Items []struct {
			ID string `xml:"id,attr"`
		} `xml:"requirement-ref"`
	} `xml:"requirements"`
	WriteScope *struct {
		Paths []string `xml:"path"`
	} `xml:"write-scope"`
	Deliverables struct {
		Items []string `xml:"deliverable"`
	} `xml:"deliverables"`
}

type taskGraphModel struct {
	modelMarker
	XMLName       xml.Name `xml:"task-graph"`
	Demand        string   `xml:"demand,attr"`
	Specification string   `xml:"specification,attr,omitempty"`
	Version       string   `xml:"version,attr"`
	Milestones    []struct {
		ID    string      `xml:"id,attr"`
		Title string      `xml:"title,attr"`
		Tasks []taskModel `xml:"task"`
	} `xml:"milestone"`
	Tasks []taskModel `xml:"task"`
}

type specificationCriteriaModel struct {
	modelMarker
	Status   string           `xml:"status,attr"`
	Criteria []criterionModel `xml:"acceptance-criteria>criterion"`
}

type baselineModel struct {
	modelMarker
	XMLName        xml.Name `xml:"baseline"`
	Demand         string   `xml:"demand,attr"`
	Version        string   `xml:"version,attr"`
	Revision       string   `xml:"revision,attr"`
	Branch         string   `xml:"branch,attr"`
	TreeState      string   `xml:"tree-state,attr"`
	GovernanceHash string   `xml:"governance-hash,attr"`
	CapturedAt     string   `xml:"captured-at,attr"`
}

type evidenceModel struct {
	ID         string    `xml:"id,attr"`
	Type       string    `xml:"type,attr"`
	Status     string    `xml:"status,attr"`
	Task       string    `xml:"task,attr,omitempty"`
	Event      string    `xml:"event,attr,omitempty"`
	Hook       string    `xml:"hook,attr,omitempty"`
	Capability string    `xml:"capability,attr,omitempty"`
	Subject    string    `xml:"subject,attr,omitempty"`
	Authority  string    `xml:"authority,attr,omitempty"`
	ExitCode   *int      `xml:"exit-code,attr"`
	Attempt    int       `xml:"attempt,attr,omitempty"`
	StartedAt  string    `xml:"started-at,attr"`
	DurationMS int64     `xml:"duration-ms,attr"`
	Revision   string    `xml:"revision,attr"`
	TreeState  string    `xml:"tree-state,attr"`
	Output     string    `xml:"output,attr,omitempty"`
	Digest     string    `xml:"sha256,attr,omitempty"`
	Command    *[]string `xml:"command>arg"`
	Summary    string    `xml:"summary,omitempty"`
}

type evidenceRegisterModel struct {
	modelMarker
	XMLName xml.Name        `xml:"evidence-register"`
	Demand  string          `xml:"demand,attr"`
	Version string          `xml:"version,attr"`
	Items   []evidenceModel `xml:"evidence"`
}

type verificationCriterionModel struct {
	ID       string `xml:"id,attr"`
	Status   string `xml:"status,attr"`
	Method   string `xml:"method"`
	Evidence []struct {
		Ref string `xml:"ref,attr"`
	} `xml:"evidence"`
	Notes string `xml:"notes,omitempty"`
}

type verificationModel struct {
	modelMarker
	XMLName  xml.Name                     `xml:"verification"`
	Demand   string                       `xml:"demand,attr"`
	Task     string                       `xml:"task,attr,omitempty"`
	Version  string                       `xml:"version,attr"`
	Revision string                       `xml:"revision,attr"`
	Criteria []verificationCriterionModel `xml:"criterion"`
}
