package xmlstore

import "encoding/xml"

type recordCheckpointTaskModel struct {
	ID    string `xml:"id,attr"`
	State string `xml:"state,attr"`
}

type recordCheckpointLeaseModel struct {
	Task      string `xml:"task,attr"`
	Owner     string `xml:"owner,attr"`
	ExpiresAt string `xml:"expires-at,attr"`
}

type recordCheckpointModel struct {
	modelMarker
	XMLName       xml.Name                     `xml:"checkpoint"`
	Demand        string                       `xml:"demand,attr"`
	Version       string                       `xml:"version,attr"`
	Sequence      int                          `xml:"sequence,attr"`
	State         string                       `xml:"state,attr"`
	Revision      string                       `xml:"revision,attr"`
	CreatedAt     string                       `xml:"created-at,attr"`
	Harness       string                       `xml:"harness,attr,omitempty"`
	Workflow      string                       `xml:"workflow,attr,omitempty"`
	Phase         string                       `xml:"phase,attr,omitempty"`
	OpenTasks     int                          `xml:"open-tasks,attr"`
	OpenDecisions int                          `xml:"open-decisions,attr"`
	OpenQuestions int                          `xml:"open-questions,attr"`
	LastEvidence  string                       `xml:"last-evidence,attr,omitempty"`
	NextAction    string                       `xml:"next-action"`
	Tasks         []recordCheckpointTaskModel  `xml:"task"`
	Leases        []recordCheckpointLeaseModel `xml:"lease"`
	Notes         []string                     `xml:"note"`
}

type recordChangeModel struct {
	ID          string `xml:"id,attr"`
	Type        string `xml:"type,attr"`
	Status      string `xml:"status,attr"`
	Authority   string `xml:"authority,attr"`
	CreatedAt   string `xml:"created-at,attr"`
	Description string `xml:"description"`
	Impact      string `xml:"impact"`
	Resolution  string `xml:"resolution,omitempty"`
}

type recordChangeRegisterModel struct {
	modelMarker
	XMLName xml.Name            `xml:"change-control-register"`
	Demand  string              `xml:"demand,attr"`
	Version string              `xml:"version,attr"`
	Changes []recordChangeModel `xml:"change"`
}

type recordDebtModel struct {
	ID          string   `xml:"id,attr"`
	Severity    string   `xml:"severity,attr"`
	Origin      string   `xml:"origin,attr"`
	Demand      string   `xml:"demand,attr,omitempty"`
	Status      string   `xml:"status,attr"`
	Description string   `xml:"description"`
	Locations   []string `xml:"location"`
	Remediation string   `xml:"remediation,omitempty"`
}

type recordDebtRegisterModel struct {
	modelMarker
	XMLName xml.Name          `xml:"technical-debt-register"`
	Version string            `xml:"version,attr"`
	Items   []recordDebtModel `xml:"debt"`
}

type recordKnowledgeEntryModel struct {
	ID         string `xml:"id,attr"`
	Title      string `xml:"title,attr"`
	Source     string `xml:"source,attr,omitempty"`
	Confidence string `xml:"confidence,attr,omitempty"`
	Text       string `xml:",chardata"`
}

type recordKnowledgeModel struct {
	modelMarker
	XMLName xml.Name                    `xml:"knowledge"`
	ID      string                      `xml:"id,attr"`
	Version string                      `xml:"version,attr"`
	Domain  string                      `xml:"domain,attr"`
	Entries []recordKnowledgeEntryModel `xml:"entry"`
}
