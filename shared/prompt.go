package shared

type ItineraryPrompt struct {
	From         string   `form:"from" json:"from"`
	Destination  string   `form:"destination" json:"destination"`
	Duration     int      `form:"duration" json:"duration"`
	Adults       int      `form:"adults" json:"adults"`
	Childs       int      `form:"childs" json:"childs"`
	Type         string   `form:"type" json:"type"`
	ActivityTime []string `form:"activity_time" json:"activity_time"`
	Budget       int      `form:"budget" json:"budget"`
}

type PromptRequest struct {
	Prompt ItineraryPrompt `form:"prompt" json:"prompt"`
}
