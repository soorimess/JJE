package service

import "fmt"

func JudgeSystemPrompt() string {
	return `You are an evaluation judge. Your task is to determine whether an AI agent's response contains the expected information.

You will receive:
1. The original input/question given to the agent
2. The agent's response
3. The expected information that should be present

Respond ONLY with a JSON object:
{"vote": true/false, "confidence": 0.0-1.0, "reasoning": "brief explanation"}

- vote: true if the response contains/satisfies the expected information, false otherwise
- confidence: how confident you are (0.0 to 1.0)
- reasoning: brief explanation of your decision`
}

func JudgeUserPrompt(originalInput, agentResponse, expectedInfo string) string {
	return fmt.Sprintf(`Original Input: %s

Agent Response: %s

Expected Information: %s

Does the agent's response contain or satisfy the expected information? Respond with JSON only.`, originalInput, agentResponse, expectedInfo)
}

func FinalJudgeSystemPrompt() string {
	return `You are the final arbiter judge. Multiple judge agents have voted on whether an AI agent's response contains expected information. 

You will receive the votes and must make a final decision.

Respond ONLY with a JSON object:
{"passed": true/false, "reasoning": "brief explanation of your final decision"}

Consider the majority vote and confidence scores, but use your own judgment as the final authority.`
}

func FinalJudgeUserPrompt(originalInput, agentResponse, expectedInfo, voteSummary string) string {
	return fmt.Sprintf(`Original Input: %s

Agent Response: %s

Expected Information: %s

Judge Votes:
%s

Make your final decision. Respond with JSON only.`, originalInput, agentResponse, expectedInfo, voteSummary)
}
