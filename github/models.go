package github

import "encoding/json"

type User struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	AvatarURL   string `json:"avatar_url"`
	HTMLURL     string `json:"html_url"`
	Bio         string `json:"bio,omitempty"`
	PublicRepos int    `json:"public_repos"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
}

type Repo struct {
	Name     string `json:"name"`
	HTMLURL  string `json:"html_url"`
	Language string `json:"language"`
}

func (u *User) HasBio() bool {
	return u.Bio != ""
}

func (r *Repo) IsGo() bool {
	return r.Language == "Go"
}

func (c *Client) GetUser(username string) (*User, error) {
	url := baseURL + username
	body, err := c.get(url)
	if err != nil {
		return nil, err
	}
	var user User
	err = json.Unmarshal(body, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) GetRepos(username string) ([]Repo, error) {
	body, err := c.get(baseURL + username + "/repos")
	if err != nil {
		return nil, err
	}

	var repos []Repo
	if err := json.Unmarshal(body, &repos); err != nil {
		return nil, err
	}

	return repos, nil
}
