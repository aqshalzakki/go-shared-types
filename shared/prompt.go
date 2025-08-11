package shared

type ItineraryPrompt struct {
	From         string   `form:"from" json:"from" validate:"required"`
	Destination  string   `form:"destination" json:"destination" validate:"required"`
	Duration     int      `form:"duration" json:"duration" validate:"required"`
	Adults       int      `form:"adults" json:"adults"`
	Childs       int      `form:"childs" json:"childs"`
	Type         string   `form:"type" json:"type" validate:"required"`
	ActivityTime []string `form:"activity_time" json:"activity_time" validate:"required"`
	Budget       int      `form:"budget" json:"budget" validate:"required"`
}

func GenerateItineraryPromptExample() ItineraryPrompt {
	return ItineraryPrompt{
		From:         "New York",
		Destination:  "Los Angeles",
		Duration:     7,
		Adults:       2,
		Childs:       1,
		Type:         "beach",
		ActivityTime: []string{"morning", "afternoon", "evening"},
		Budget:       2000,
	}
}
