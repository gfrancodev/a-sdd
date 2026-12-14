package xmlstore

type questionCatalogModel struct {
	modelMarker
	References []struct {
		ID    string `xml:"id,attr"`
		Path  string `xml:"path,attr"`
		Scope string `xml:"scope,attr"`
		Order int    `xml:"order,attr"`
		Text  string `xml:",chardata"`
	} `xml:"questionnaire-ref"`
}

type questionOptionModel struct {
	ID        string   `xml:"id,attr"`
	Value     string   `xml:"value,attr"`
	Label     string   `xml:"label"`
	Benefits  []string `xml:"benefit"`
	TradeOffs []string `xml:"trade-off"`
}

type questionModel struct {
	ID            string `xml:"id,attr"`
	Policy        string `xml:"policy,attr"`
	Severity      string `xml:"severity,attr"`
	Persistence   string `xml:"persistence,attr"`
	Authority     string `xml:"authority,attr"`
	Title         string `xml:"title"`
	Context       string `xml:"context"`
	Applicability []struct {
		When string `xml:"when,attr"`
		Text string `xml:",chardata"`
	} `xml:"applicability>require"`
	Inspect      []string `xml:"discovery>inspect"`
	SkipWhen     []string `xml:"skip-when>condition"`
	Alternatives struct {
		AllowCustom bool                  `xml:"allow-custom,attr"`
		Options     []questionOptionModel `xml:"option"`
	} `xml:"alternatives"`
	Recommendation struct {
		Strategy string `xml:"strategy,attr"`
		Option   string `xml:"option,attr"`
		Text     string `xml:",chardata"`
	} `xml:"recommendation"`
	Impact    []string `xml:"impact>policy-ref"`
	FollowUps []struct {
		ID         string `xml:"id,attr"`
		WhenOption string `xml:"when-option,attr"`
	} `xml:"follow-up>question-ref"`
}

type questionnaireModel struct {
	modelMarker
	ID        string          `xml:"id,attr"`
	Scope     string          `xml:"scope,attr"`
	Domain    string          `xml:"domain,attr"`
	Questions []questionModel `xml:"question"`
}

type questionDependenciesModel struct {
	modelMarker
	Dependencies []struct {
		Question   string `xml:"question,attr"`
		Requires   string `xml:"requires,attr"`
		WhenOption string `xml:"when-option,attr"`
		Text       string `xml:",chardata"`
	} `xml:"dependency"`
}
