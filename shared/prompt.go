package shared

type ItineraryPrompt struct {
	From         string   `form:"from" json:"from" validate:"required"`
	Destination  string   `form:"destination" json:"destination" validate:"required"`
	Duration     int      `form:"duration" json:"duration" validate:"required"`
	Adults       int      `form:"adults" json:"adults" validate:"required"`
	Childs       int      `form:"childs" json:"childs" validate:"required"`
	Type         string   `form:"type" json:"type" validate:"required"`
	ActivityTime []string `form:"activity_time" json:"activity_time" validate:"required"`
	Budget       int      `form:"budget" json:"budget" validate:"required"`
}
