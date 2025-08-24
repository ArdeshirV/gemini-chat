package main

import (
	"bufio"
	"context"
	"fmt"
	"google.golang.org/genai"
	"os"
	"strings"
)

func main() {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		panic(err)
	}
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		inputText, err := reader.ReadString('\n')
		if err != nil {
			panic(err)
		}
		inputText = strings.Trim(inputText, "utf8")
		if strings.ToLower(inputText) == "exit" {
			break
		}
		result, err := client.Models.GenerateContent(
			ctx,
			"gemini-2.5-flash",
			genai.Text(inputText),
			nil,
		)
		if err != nil {
			panic(err)
		}
		fmt.Println(result.Text())
	}
}
