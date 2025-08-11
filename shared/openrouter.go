package shared

type OpenRouterMessage struct {
	Role    string `json:"role"`    // The role of the message sender (e.g., "system", "user", "assistant")
	Content string `json:"content"` // The content of the message
}
type OpenRouterPrompt struct {
	Model       string              `json:"model"` // The model to use for the AI agent
	Messages    []OpenRouterMessage `json:"messages"`
	Temperature float64             `json:"temperature"` // The temperature setting for the AI model, controlling randomness
}

type OpenRouterResponse struct {
	Id       string `json:"id"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Object   string `json:"object"`
	Created  int    `json:"created"`
	Choices  []struct {
		Logprobs           interface{} `json:"logprobs"`
		FinishReason       string      `json:"finish_reason"`
		NativeFinishReason string      `json:"native_finish_reason"`
		Index              int         `json:"index"`
		Message            struct {
			Role      string      `json:"role"`
			Content   string      `json:"content"`
			Refusal   interface{} `json:"refusal"`
			Reasoning interface{} `json:"reasoning"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type OpenRouterError struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Param   string `json:"param"`
		Code    int    `json:"code"`
	} `json:"error"`
}
