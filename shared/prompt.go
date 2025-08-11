package shared

type ItineraryPrompt struct {
	From         string   `form:"from" json:"from" validate:"required"`
	Destination  string   `form:"destination" json:"destination" validate:"required"`
	Duration     int      `form:"duration" json:"duration" validate:"required,gte=1"`
	Adults       int      `form:"adults" json:"adults" validated:"gte=0"`
	Childs       int      `form:"childs" json:"childs" validated:"gte=0"`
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
		Type:         "beach", // Example type of trip: "beach", "mountain", "city", "cultural", "adventure", "relaxation"
		ActivityTime: []string{"morning", "afternoon", "evening"},
		Budget:       2000,
	}
}
