package xmlstore

import "encoding/xml"

type specificationReferenceModel struct {
	ID string `xml:"id,attr"`
}

type specificationDependenciesModel struct {
	Items []specificationReferenceModel `xml:"task-ref"`
}

type specificationRequirementsModel struct {
	Items []specificationReferenceModel `xml:"requirement-ref"`
}

type specificationWriteScopeModel struct {
	Paths []string `xml:"path"`
}

type specificationDeliverablesModel struct {
	Items []string `xml:"deliverable"`
}

// specificationTaskModel carries every part of a task of the task graph, so that rewriting
// the graph loses nothing the agent wrote.
type specificationTaskModel struct {
	ID           string                          `xml:"id,attr"`
	Status       string                          `xml:"status,attr"`
	Priority     string                          `xml:"priority,attr"`
	Required     *bool                           `xml:"required,attr"`
	Title        string                          `xml:"title"`
	Objective    string                          `xml:"objective"`
	Dependencies *specificationDependenciesModel `xml:"dependencies"`
	Requirements *specificationRequirementsModel `xml:"requirements"`
	WriteScope   *specificationWriteScopeModel   `xml:"write-scope"`
	Deliverables specificationDeliverablesModel  `xml:"deliverables"`
}

type specificationMilestoneModel struct {
	ID    string                   `xml:"id,attr"`
	Title string                   `xml:"title,attr"`
	Tasks []specificationTaskModel `xml:"task"`
}

type specificationTaskGraphModel struct {
	modelMarker
	XMLName       xml.Name                      `xml:"task-graph"`
	Demand        string                        `xml:"demand,attr"`
	Specification string                        `xml:"specification,attr,omitempty"`
	Version       string                        `xml:"version,attr"`
	Milestones    []specificationMilestoneModel `xml:"milestone"`
	Tasks         []specificationTaskModel      `xml:"task"`
}

type specificationTraceLinkModel struct {
	XMLName xml.Name
	Ref     string `xml:"ref,attr"`
	Status  string `xml:"status,attr"`
}

type specificationTraceModel struct {
	Requirement string                        `xml:"requirement,attr"`
	Status      string                        `xml:"status,attr"`
	Links       []specificationTraceLinkModel `xml:",any"`
}

type specificationTraceabilityModel struct {
	modelMarker
	XMLName     xml.Name                  `xml:"traceability"`
	Demand      string                    `xml:"demand,attr"`
	GeneratedAt string                    `xml:"generated-at,attr"`
	Revision    string                    `xml:"revision,attr"`
	Traces      []specificationTraceModel `xml:"trace"`
}
