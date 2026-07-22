package dto

type TodoUpdate struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
}
