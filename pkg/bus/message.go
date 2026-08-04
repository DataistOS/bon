package bus

type Event struct {
	Type      string      `json:"type"`
	Version   string      `json:"version"`
	Sender    string      `json:"sender"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}