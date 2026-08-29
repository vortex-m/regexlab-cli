package api

type RegexTestRequest struct {
	Pattern string   `json:"pattern"`
	Text    string   `json:"text"`
	Flags   []string `json:"flags"`
}

type MatchResponse struct {
	Value       string            `json:"value"`
	Start       int               `json:"start"`
	End         int               `json:"end"`
	Groups      []string          `json:"groups"`
	NamedGroups map[string]string `json:"namedGroups"`
}

type RegexTestResponse struct {
	Success         bool            `json:"success"`
	MatchCount      int             `json:"matchCount"`
	ExecutionTimeMs int64           `json:"executionTimeMs"`
	Matches         []MatchResponse `json:"matches"`
}

type RegexReplaceRequest struct {
	Pattern     string   `json:"pattern"`
	Text        string   `json:"text"`
	Replacement string   `json:"replacement"`
	Flags       []string `json:"flags"`
}

type RegexReplaceResponse struct {
	Success          bool   `json:"success"`
	Result           string `json:"result"`
	ReplacementCount int    `json:"replacementCount"`
	ExecutionTimeMs  int64  `json:"executionTimeMs"`
}

func (c *Client) TestRegex(
	request RegexTestRequest,
	result *RegexTestResponse,
) error {

	return c.Do(
		"POST",
		"/api/v1/regex/test",
		request,
		result,
	)
}

func (c *Client) ReplaceRegex(
	request RegexReplaceRequest,
	result *RegexReplaceResponse,
) error {

	return c.Do(
		"POST",
		"/api/v1/regex/replace",
		request,
		result,
	)
}
