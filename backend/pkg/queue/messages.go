package queue

const (
	StreamName    = "EVALUATIONS"
	SubjectSingle = "eval.single"
	SubjectChain  = "eval.chain"
)

type TaskMessage struct {
	EvaluationID string `json:"evaluation_id"`
	Type         string `json:"type"`
}
