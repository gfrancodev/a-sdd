package xmlstore

import "encoding/xml"

type decisionAlternativeModel struct {
	ID        string   `xml:"id,attr"`
	Name      string   `xml:"name"`
	Benefits  []string `xml:"benefit"`
	TradeOffs []string `xml:"trade-off"`
}

type decisionAlternativesModel struct {
	Items []decisionAlternativeModel `xml:"alternative"`
}

type decisionSelectedModel struct {
	Ref         string `xml:"ref,attr,omitempty"`
	Provisional bool   `xml:"provisional,attr,omitempty"`
	Text        string `xml:",chardata"`
}

type decisionTaskReferenceModel struct {
	ID string `xml:"id,attr"`
}

type decisionAffectsModel struct {
	Tasks    []decisionTaskReferenceModel `xml:"task-ref"`
	Policies []string                     `xml:"policy-ref"`
}

type decisionModel struct {
	ID            string                     `xml:"id,attr"`
	Domain        string                     `xml:"domain,attr"`
	Severity      string                     `xml:"severity,attr"`
	Status        string                     `xml:"status,attr"`
	Authority     string                     `xml:"authority,attr"`
	Question      string                     `xml:"question,attr,omitempty"`
	DecidedAt     string                     `xml:"decided-at,attr,omitempty"`
	Title         string                     `xml:"title"`
	Context       string                     `xml:"context"`
	Alternatives  *decisionAlternativesModel `xml:"alternatives"`
	Selected      *decisionSelectedModel     `xml:"selected"`
	Justification string                     `xml:"justification,omitempty"`
	Evidence      []string                   `xml:"evidence"`
	Affects       *decisionAffectsModel      `xml:"affects"`
}

type decisionRegisterModel struct {
	modelMarker
	XMLName   xml.Name        `xml:"decision-register"`
	Demand    string          `xml:"demand,attr,omitempty"`
	Version   string          `xml:"version,attr"`
	Decisions []decisionModel `xml:"decision"`
}
