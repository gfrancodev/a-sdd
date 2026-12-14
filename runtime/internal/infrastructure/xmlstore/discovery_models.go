package xmlstore

import "encoding/xml"

const discoveryModeAttribute = "mode"

// discoveryMatcherModel is one matcher element. Its kind is the name of the element.
type discoveryMatcherModel struct {
	Kind            string `xml:"-"`
	Name            string `xml:"name,attr"`
	Path            string `xml:"path,attr"`
	Pattern         string `xml:"pattern,attr"`
	NotPattern      string `xml:"not-pattern,attr"`
	Pointer         string `xml:"pointer,attr"`
	VersionArgument string `xml:"version-argument,attr"`
	VersionPattern  string `xml:"version-pattern,attr"`
}

// discoveryMatchModel keeps the matchers in document order, whatever their element names.
type discoveryMatchModel struct {
	Mode     string
	Matchers []discoveryMatcherModel
}

// UnmarshalXML reads the matchers one by one, because the order between elements of
// different names decides which version and which evidence a finding carries.
func (m *discoveryMatchModel) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	for _, attribute := range start.Attr {
		if attribute.Name.Local == discoveryModeAttribute {
			m.Mode = attribute.Value
		}
	}
	for {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		if _, closing := token.(xml.EndElement); closing {
			return nil
		}
		element, opening := token.(xml.StartElement)
		if !opening {
			continue
		}
		matcher := discoveryMatcherModel{Kind: element.Name.Local}
		if err := decoder.DecodeElement(&matcher, &element); err != nil {
			return err
		}
		m.Matchers = append(m.Matchers, matcher)
	}
}

type discoveryDetectorsModel struct {
	modelMarker
	XMLName   xml.Name `xml:"detectors"`
	ID        string   `xml:"id,attr"`
	Scope     string   `xml:"scope,attr"`
	Domain    string   `xml:"domain,attr"`
	Detectors []struct {
		ID          string              `xml:"id,attr"`
		Description string              `xml:"description"`
		Match       discoveryMatchModel `xml:"match"`
		Yields      struct {
			Findings []struct {
				ID         string `xml:"id,attr"`
				Confidence string `xml:"confidence,attr"`
				Strategy   string `xml:"strategy,attr"`
				Text       string `xml:",chardata"`
			} `xml:"finding"`
			Capabilities []struct {
				ID         string   `xml:"id,attr"`
				Confidence string   `xml:"confidence,attr"`
				Priority   int      `xml:"priority,attr"`
				Command    []string `xml:"command>arg"`
			} `xml:"capability"`
			Policies []struct {
				ID         string `xml:"id,attr"`
				Value      string `xml:"value,attr"`
				Confidence string `xml:"confidence,attr"`
			} `xml:"policy"`
		} `xml:"yields"`
	} `xml:"detector"`
}

type discoveryRequirementsModel struct {
	modelMarker
	XMLName      xml.Name `xml:"environment-requirements"`
	Requirements []struct {
		ID             string `xml:"id,attr"`
		Detector       string `xml:"detector,attr"`
		Level          string `xml:"level,attr"`
		MinimumVersion string `xml:"minimum-version,attr"`
		Enables        string `xml:"enables,attr"`
		Text           string `xml:",chardata"`
	} `xml:"requirement"`
}

type discoveryFingerprintModel struct {
	Path   string `xml:"path,attr"`
	Digest string `xml:"sha256,attr"`
}

type discoveryFingerprintsModel struct {
	modelMarker
	XMLName      xml.Name                    `xml:"fingerprints"`
	Version      string                      `xml:"version,attr"`
	GeneratedAt  string                      `xml:"generated-at,attr"`
	Fingerprints []discoveryFingerprintModel `xml:"fingerprint"`
}

type discoverySourceModel struct {
	Path       string `xml:"path,attr,omitempty"`
	Executable string `xml:"executable,attr,omitempty"`
	Text       string `xml:",chardata"`
}

type discoveryFindingModel struct {
	ID          string                 `xml:"id,attr"`
	Domain      string                 `xml:"domain,attr"`
	Detector    string                 `xml:"detector,attr"`
	Confidence  string                 `xml:"confidence,attr"`
	Status      string                 `xml:"status,attr"`
	Strategy    string                 `xml:"strategy,attr"`
	Version     string                 `xml:"version,attr,omitempty"`
	Description string                 `xml:"description"`
	Sources     []discoverySourceModel `xml:"source"`
}

type discoveryRecordModel struct {
	modelMarker
	XMLName     xml.Name                `xml:"discovery"`
	Scope       string                  `xml:"scope,attr"`
	Version     string                  `xml:"version,attr"`
	GeneratedAt string                  `xml:"generated-at,attr"`
	Fingerprint string                  `xml:"fingerprint,attr,omitempty"`
	Findings    []discoveryFindingModel `xml:"finding"`
}

// discoveryProviderModel is a provider of the project register with the description a
// person may have written under it, which the kernel model does not read.
type discoveryProviderModel struct {
	Type             string   `xml:"type,attr"`
	Ref              string   `xml:"ref,attr,omitempty"`
	Priority         int      `xml:"priority,attr,omitempty"`
	Origin           string   `xml:"origin,attr,omitempty"`
	Confidence       string   `xml:"confidence,attr,omitempty"`
	TimeoutSeconds   int      `xml:"timeout-seconds,attr,omitempty"`
	Shell            bool     `xml:"shell,attr,omitempty"`
	Command          []string `xml:"command>arg"`
	WorkingDirectory string   `xml:"working-directory,omitempty"`
	Description      string   `xml:"description,omitempty"`
}

type discoveryCapabilityModel struct {
	ID          string                   `xml:"id,attr"`
	Category    string                   `xml:"category,attr"`
	Evidence    bool                     `xml:"evidence,attr"`
	Description string                   `xml:"description,omitempty"`
	Providers   []discoveryProviderModel `xml:"provider"`
}

type discoveryCapabilitiesModel struct {
	modelMarker
	XMLName      xml.Name                   `xml:"capabilities"`
	ID           string                     `xml:"id,attr"`
	Version      string                     `xml:"version,attr"`
	Capabilities []discoveryCapabilityModel `xml:"capability"`
}
