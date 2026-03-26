package domain

type Event struct {
	Type    string  `json:"type"`
	Repo    Repo    `json:"repo"`
	Payload Payload `json:"payload"`
}

type Repo struct {
	Name string `json:"name"`
}

type Payload struct {
	Action  string   `json:"action"`
	Commits []Commit `json:"commits"`
	RefType string   `json:"ref_type"`
	Size    int      `json:"size"`
}

type Commit struct {
	Message string `json:"message"`
}
