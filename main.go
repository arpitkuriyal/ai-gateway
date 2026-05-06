package main

import (
	"ai-backend/config"
	"ai-backend/provider"
	"fmt"
)

func main() {
	cfg := config.LoadConfig()

	prompt := "explain LLM model under 200 words"
	ans, err := provider.CallGroq(prompt, cfg.GroqAPIKey)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(ans)

}
