package xmlstore

import (
	"encoding/xml"
	"strings"
)

// xmlModel marks the persistence models this package decodes and encodes.
type xmlModel interface{ isModel() }

type modelMarker struct{}

func (modelMarker) isModel() {}

type referenceModel struct {
	Ref string `xml:"ref,attr"`
}

type stateMachineModel struct {
	modelMarker
	Entity string `xml:"entity,attr"`
	States []struct {
		ID          string `xml:"id,attr"`
		Initial     bool   `xml:"initial,attr"`
		Terminal    bool   `xml:"terminal,attr"`
		Exceptional bool   `xml:"exceptional,attr"`
	} `xml:"states>state"`
	Transitions []struct {
		ID        string           `xml:"id,attr"`
		From      string           `xml:"from,attr"`
		To        string           `xml:"to,attr"`
		Authority string           `xml:"authority,attr"`
		Gates     []referenceModel `xml:"gate"`
		Events    []struct {
			Event string `xml:"event,attr"`
		} `xml:"emit"`
	} `xml:"transitions>transition"`
}

type workflowModel struct {
	modelMarker
	ID            string `xml:"id,attr"`
	Entity        string `xml:"entity,attr"`
	EntersFrom    string `xml:"enters-from,attr"`
	ContinuesWith string `xml:"continues-with,attr"`
	Description   string `xml:"description"`
	Applicability struct {
		Condition string `xml:"condition,attr"`
	} `xml:"applicability"`
	Phases []struct {
		ID    string           `xml:"id,attr"`
		Title string           `xml:"title,attr"`
		State string           `xml:"state,attr"`
		Gates []referenceModel `xml:"gate"`
		Inner string           `xml:",innerxml"`
	} `xml:"phase"`
}

type workflowIndexModel struct {
	modelMarker
	Cases []struct {
		Condition string `xml:"condition,attr"`
		Workflow  string `xml:"workflow,attr"`
	} `xml:"selection>case"`
	Default struct {
		Workflow string `xml:"workflow,attr"`
	} `xml:"selection>default"`
}

type conditionNodeModel struct {
	XMLName  xml.Name
	Field    string               `xml:"field,attr"`
	Value    string               `xml:"value,attr"`
	Values   string               `xml:"values,attr"`
	Pattern  string               `xml:"pattern,attr"`
	Ref      string               `xml:"ref,attr"`
	Children []conditionNodeModel `xml:",any"`
}

type conditionsModel struct {
	modelMarker
	Conditions []struct {
		ID          string               `xml:"id,attr"`
		Evaluation  string               `xml:"evaluation,attr"`
		Description string               `xml:"description"`
		Operators   []conditionNodeModel `xml:",any"`
	} `xml:"condition"`
}

type gateCheckModel struct {
	XMLName    xml.Name
	ID         string `xml:"id,attr"`
	When       string `xml:"when,attr"`
	Collection string `xml:"collection,attr"`
	Bind       string `xml:"bind,attr"`
	Test       string `xml:"test,attr"`
	Event      string `xml:"event,attr"`
	Subject    string `xml:"subject,attr"`
	Authority  string `xml:"authority,attr"`
	Entity     string `xml:"entity,attr"`
	In         string `xml:"in,attr"`
	Ref        string `xml:"ref,attr"`
	Equals     string `xml:"equals,attr"`
	Resolved   bool   `xml:"resolved,attr"`
	Probe      string `xml:"probe,attr"`
	Text       string `xml:",chardata"`
}

type gatesModel struct {
	modelMarker
	Gates []struct {
		ID          string `xml:"id,attr"`
		Scope       string `xml:"scope,attr"`
		Evaluation  string `xml:"evaluation,attr"`
		Enforcement string `xml:"enforcement,attr"`
		Title       string `xml:"title"`
		Description string `xml:"description"`
		Checks      struct {
			Items []gateCheckModel `xml:",any"`
		} `xml:"checks"`
		OnFailure []string `xml:"on-failure>action"`
	} `xml:"gate"`
}

type lifecycleModel struct {
	modelMarker
	Events []struct {
		ID       string `xml:"id,attr"`
		Scope    string `xml:"scope,attr"`
		Source   string `xml:"source,attr"`
		Blocking bool   `xml:"blocking,attr"`
	} `xml:"event"`
}

type hooksModel struct {
	modelMarker
	Hooks []struct {
		ID          string `xml:"id,attr"`
		Event       string `xml:"event,attr"`
		Order       int    `xml:"order,attr"`
		Blocking    bool   `xml:"blocking,attr"`
		Origin      string `xml:"origin,attr"`
		Description string `xml:"description"`
		When        []struct {
			Policy    string `xml:"policy,attr"`
			Equals    string `xml:"equals,attr"`
			Condition string `xml:"condition,attr"`
		} `xml:"when"`
		Steps []struct {
			Capability string `xml:"capability,attr"`
			Optional   bool   `xml:"optional,attr"`
		} `xml:"steps>execute"`
		OnFailure struct {
			Action     string `xml:"action,attr"`
			MaxRetries int    `xml:"max-retries,attr"`
		} `xml:"on-failure"`
	} `xml:"hook"`
}

type providerModel struct {
	Type             string   `xml:"type,attr"`
	Ref              string   `xml:"ref,attr,omitempty"`
	Priority         int      `xml:"priority,attr,omitempty"`
	Origin           string   `xml:"origin,attr,omitempty"`
	Confidence       string   `xml:"confidence,attr,omitempty"`
	TimeoutSeconds   int      `xml:"timeout-seconds,attr,omitempty"`
	Shell            bool     `xml:"shell,attr,omitempty"`
	Command          []string `xml:"command>arg"`
	WorkingDirectory string   `xml:"working-directory,omitempty"`
}

type capabilityModel struct {
	ID          string          `xml:"id,attr"`
	Category    string          `xml:"category,attr"`
	Evidence    bool            `xml:"evidence,attr"`
	Description string          `xml:"description,omitempty"`
	Providers   []providerModel `xml:"provider"`
}

type capabilitiesModel struct {
	modelMarker
	XMLName      xml.Name          `xml:"capabilities"`
	ID           string            `xml:"id,attr"`
	Version      string            `xml:"version,attr"`
	Capabilities []capabilityModel `xml:"capability"`
}

type policyCatalogModel struct {
	modelMarker
	Domain      string `xml:"domain,attr"`
	Definitions []struct {
		ID          string `xml:"id,attr"`
		Type        string `xml:"type,attr"`
		Default     string `xml:"default,attr"`
		Protected   bool   `xml:"protected,attr"`
		Minimum     *int   `xml:"minimum,attr"`
		Maximum     *int   `xml:"maximum,attr"`
		Description string `xml:"description"`
		Options     []struct {
			Value string `xml:"value,attr"`
			Text  string `xml:",chardata"`
		} `xml:"option"`
	} `xml:"policy-definition"`
}

type policyValueModel struct {
	ID       string `xml:"id,attr"`
	Value    string `xml:"value,attr"`
	Locked   bool   `xml:"locked,attr,omitempty"`
	Status   string `xml:"status,attr,omitempty"`
	Origin   string `xml:"origin,attr,omitempty"`
	Decision string `xml:"decision,attr,omitempty"`
	Text     string `xml:",chardata"`
}

type profileModel struct {
	modelMarker
	ID       string             `xml:"id,attr"`
	Policies []policyValueModel `xml:"policy"`
}

type governanceDomainModel struct {
	ID       string             `xml:"id,attr"`
	Policies []policyValueModel `xml:"policy"`
}

type governanceModel struct {
	modelMarker
	XMLName    xml.Name                `xml:"governance"`
	ID         string                  `xml:"id,attr,omitempty"`
	Layer      string                  `xml:"layer,attr"`
	Version    string                  `xml:"version,attr"`
	Profile    string                  `xml:"profile,attr,omitempty"`
	Hash       string                  `xml:"hash,attr,omitempty"`
	CompiledAt string                  `xml:"compiled-at,attr,omitempty"`
	Domains    []governanceDomainModel `xml:"domain"`
}

type protocolPolicyModel struct {
	modelMarker
	ID         string `xml:"id,attr"`
	Parameters []struct {
		ID    string `xml:"id,attr"`
		Value string `xml:"value,attr"`
	} `xml:"parameters>parameter"`
	Guards []struct {
		ID           string `xml:"id,attr"`
		Target       string `xml:"target,attr"`
		Pattern      string `xml:"pattern,attr"`
		Decision     string `xml:"decision,attr"`
		UnlessPolicy string `xml:"unless-policy,attr"`
		Equals       string `xml:"equals,attr"`
		Reason       string `xml:",chardata"`
	} `xml:"guards>guard"`
	Patterns []struct {
		ID         string `xml:"id,attr"`
		Kind       string `xml:"kind,attr"`
		Expression string `xml:",chardata"`
	} `xml:"patterns>pattern"`
}

func clean(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
