package domain

const (
	CmdRestart  string = "restart"
	CmdStatus   string = "status"
	CmdUpdate   string = "update"
	CmdList     string = "list"
	CmdDownload string = "download"
)

type Command struct {
	Cmd    string            `json:"name"`
	Params map[string]string `json:"params,omitempty"`
}
