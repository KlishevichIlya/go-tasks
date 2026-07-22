package dto

type TodoCreate struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
}
