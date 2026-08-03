# Examples

Ready-to-run configurations you can paste straight into JJE. Each directory contains the system prompts for every agent and judge, plus a scenario JSON file you can upload as-is.

| Example | What it evaluates |
|---------|-------------------|
| [`guardian/`](guardian/) | A content-guardrail agent for a fictional online store — does it correctly classify and restrict off-topic or sensitive messages? Single agent, 2 juries, structured JSON output. |
| [`sport/`](sport/) | A two-agent chain (sport advisor → concise expert) giving fitness and gear advice. Demonstrates chain evaluation with fact-checking and intent-analysis juries. |

## How to run an example

1. **Create an LLM Provider** — point it at any OpenAI-compatible endpoint (Ollama, vLLM, OpenAI, OpenRouter, …).
2. **Create the agent(s)** — paste the contents of the `*_agent*.md` / `agent_*.md` file into the system prompt field. For `sport/`, create both agents and wire them into a chain in that order.
3. **Create the judges** — one judge per `jury_*.md` file with role **Jury**, and one per `final_judge*.md` with role **Final**.
4. **Create a Judge Panel** — select the jury judges and the final judge.
5. **Upload the scenario** — the `*.json` file in the example directory.
6. **Run an evaluation** — pick the agent (or chain), the scenario, and the panel.

## Scenario file format

A scenario is a JSON array of test cases. Each case has an `input` (what gets sent to the agent) and a list of `expected_info_with_score` items. Every item is independently voted on by each jury judge, then arbitrated by the final judge.

```json
[
  {
    "input": "What is the best gift for a sport dad?",
    "expected_info_with_score": [
      { "info": "at least 3 sport product suggestions", "score": 10 },
      { "info": "mentions a price range or budget consideration", "score": 5 }
    ]
  }
]
```

| Field | Type | Meaning |
|-------|------|---------|
| `input` | string | Prompt sent to the agent under test |
| `expected_info_with_score[].info` | string | A single claim the response should satisfy, written in plain language |
| `expected_info_with_score[].score` | number | Points awarded when the item passes |

Files are UTF-8 throughout, so non-Latin scripts (Persian, Arabic, CJK) work end to end.

## Writing your own

Keep each `info` item to **one** verifiable claim. "Mentions a budget and lists 3 products" is two items, and splitting them gives the juries something unambiguous to vote on — which is where the scoring signal actually comes from.
