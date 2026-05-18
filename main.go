package main

import (
	langchainexamples "github.com/AshrafAaref21/langchain-go/langchain-examples"
)

func main() {
	// llm, err := openai.New()
	// if err != nil {
	// 	panic(err)
	// }
	// prompt := "What is the capital of Egypt? response with only the name of the city and no other text."
	// completion, err := llms.GenerateFromSinglePrompt(
	// 	context.Background(),
	// 	llm,
	// 	prompt,
	// )
	// if err != nil {
	// 	panic(err)
	// }
	// println(completion)
	langchainexamples.StringPromptTemplates()
}
