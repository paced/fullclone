package account

const (
	ProviderGitHub  = "github"
	ProviderForgejo = "forgejo"
)

type Account struct {
	Provider  string `json:"provider"`
	URL       string `json:"url"`
	User      string `json:"user"`
	SSHHost   string `json:"ssh-host"`
	APIKey    string `json:"api_key"`
	Directory string `json:"directory"`
}
